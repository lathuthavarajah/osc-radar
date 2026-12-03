package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/lathuthavarajah/osc-radar/internal/github"
	"github.com/lathuthavarajah/osc-radar/internal/radar"
)

func runRepo(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("repo", flag.ContinueOnError)
	limit := fs.Int("limit", 500, "closed PRs to sample")
	top := fs.Int("top", 10, "outside contributors to list")
	asJSON := fs.Bool("json", false, "print the report as json")
	// Accept the repo before or after flags.
	var target string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		target, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if target == "" {
		target = fs.Arg(0)
	}
	owner, name, ok := strings.Cut(target, "/")
	if !ok || owner == "" || name == "" {
		return errors.New("usage: osc-radar repo <owner/name>")
	}

	token := github.ResolveToken(ctx)
	if token == "" {
		fmt.Fprintln(os.Stderr, "warning: no github token; limited to 60 requests an hour")
	}
	client := github.NewClient(token)

	prs, err := client.ClosedPullRequests(ctx, owner, name, *limit)
	if err != nil {
		return err
	}
	members, err := client.PublicMembers(ctx, owner)
	if err != nil {
		return err
	}
	companies, err := radar.FetchCompanies(ctx, client, radar.NewClassifier(owner, members, nil), prs)
	if err != nil {
		return err
	}
	report := radar.BuildRepoReport(target, prs, radar.NewClassifier(owner, members, companies), *top)

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}
	printRepoReport(os.Stdout, report)
	return nil
}

func printRepoReport(w io.Writer, r radar.RepoReport) {
	fmt.Fprintf(w, "%s  (last %d closed prs)\n\n", r.Repo, r.Sampled)

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "class\tauthors\tmerged/closed\tmerge rate")
	for _, c := range []radar.Class{radar.Maintainer, radar.Returning, radar.FirstTimer, radar.Bot} {
		s := r.Classes[c.String()]
		fmt.Fprintf(tw, "%s\t%d\t%d/%d\t%s\n", c, s.Authors, s.Merged, s.Closed, pct(s.MergeRate(), s.Closed))
	}
	tw.Flush()

	fmt.Fprintf(w, "\noutside share of merged human prs: %.0f%%\n", r.OutsideShare*100)
	ft := r.Classes[radar.FirstTimer.String()]
	fmt.Fprintf(w, "first-timer merge rate: %s\n", pct(ft.MergeRate(), ft.Closed))

	if len(r.TopOutside) == 0 {
		return
	}
	fmt.Fprintln(w, "\ntop outside contributors:")
	tw = tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, a := range r.TopOutside {
		fmt.Fprintf(tw, "  %s\t%s\t%d/%d merged\n", a.Login, a.Class, a.Merged, a.Closed)
	}
	tw.Flush()
}

func pct(rate float64, n int) string {
	if n == 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", rate*100)
}
