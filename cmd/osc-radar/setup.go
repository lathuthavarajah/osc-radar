package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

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

func newClient(ctx context.Context) *github.Client {
	token := github.ResolveToken(ctx)
	if token == "" {
		fmt.Fprintln(os.Stderr, "warning: no github token; limited to 60 requests an hour")
	}
	return github.NewClient(token)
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
	if err != nil {
		return nil, nil, err
	}
	return prs, radar.NewClassifier(owner, members, companies), nil
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
