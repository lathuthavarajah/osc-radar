package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/lathuthavarajah/osc-radar/internal/cache"
	"github.com/lathuthavarajah/osc-radar/internal/github"
	"github.com/lathuthavarajah/osc-radar/internal/radar"
)

// parseRepoArgs parses fs and returns owner and name, accepting the
// owner/name argument before or after the flags.
func parseRepoArgs(fs *flag.FlagSet, args []string) (owner, name string, err error) {
	var target string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		target, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return "", "", err
	}
	if target == "" {
		target = fs.Arg(0)
	}
	owner, name, ok := strings.Cut(target, "/")
	if !ok || owner == "" || name == "" {
		return "", "", fmt.Errorf("usage: osc-radar %s <owner/name>", fs.Name())
	}
	return owner, name, nil
}

// session is a GitHub client plus the cache it reads from.
type session struct {
	*github.Client
	store *cache.Store
}

// cacheFlag registers --no-cache on fs.
func cacheFlag(fs *flag.FlagSet) *bool {
	return fs.Bool("no-cache", false, "skip the local response cache")
}

// newSession builds a client that uses the response cache unless noCache is
// set. A cache that fails to open is reported and skipped, not fatal.
func newSession(ctx context.Context, noCache bool) *session {
	token := github.ResolveToken(ctx)
	if token == "" {
		fmt.Fprintln(os.Stderr, "warning: no github token; limited to 60 requests an hour")
	}
	s := &session{}
	var opts []github.Option
	if !noCache {
		path, err := cache.DefaultPath()
		if err == nil {
			s.store, err = cache.Open(path)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "warning: cache unavailable:", err)
		} else {
			opts = append(opts, github.WithCache(s.store))
		}
	}
	s.Client = github.NewClient(token, opts...)
	return s
}

// close prints request stats to stderr and closes the cache.
func (s *session) close() {
	requests, hits := s.Stats()
	if s.store != nil {
		fmt.Fprintf(os.Stderr, "github: %d requests, %d unchanged since last run\n", requests, hits)
		s.store.Close()
		return
	}
	fmt.Fprintf(os.Stderr, "github: %d requests\n", requests)
}

// loadContributors samples closed PRs and builds a classifier that knows the
// repo's staff, including those only identifiable by profile company.
func loadContributors(ctx context.Context, client *github.Client, owner, name string, limit int) ([]github.PullRequest, *radar.Classifier, error) {
	prs, err := client.ClosedPullRequests(ctx, owner, name, limit)
	if err != nil {
		return nil, nil, err
	}
	members, err := client.PublicMembers(ctx, owner)
	if err != nil {
		return nil, nil, err
	}
	companies, err := radar.FetchCompanies(ctx, client, radar.NewClassifier(owner, members, nil), prs)
	var limited *github.RateLimitError
	if errors.As(err, &limited) {
		// Without every profile, some private staff may count as outsiders;
		// that's better than no report.
		fmt.Fprintf(os.Stderr, "warning: %v; %d of the needed profiles fetched, so some staff may be counted as outside contributors\n", err, len(companies))
	} else if err != nil {
		return nil, nil, err
	}
	return prs, radar.NewClassifier(owner, members, companies), nil
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
