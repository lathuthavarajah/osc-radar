package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/lathuthavarajah/osc-radar/internal/reports"
)

func runOrg(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("org", flag.ContinueOnError)
	maxRepos := fs.Int("repos", 10, "most recently pushed repos to report on")
	days := fs.Int("days", 90, "skip repos with no push in this many days")
	limit := fs.Int("limit", 200, "closed PRs to sample per repo")
	asJSON := fs.Bool("json", false, "print the summary as json")
	noCache := cacheFlag(fs)
	var owner string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		owner, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if owner == "" {
		owner = fs.Arg(0)
	}
	if owner == "" || strings.Contains(owner, "/") {
		return errors.New("usage: osc-radar org <owner>")
	}
	client := newSession(ctx, *noCache)
	defer client.close()

	report, err := reports.BuildOrg(ctx, client.Client, owner, reports.OrgOptions{
		Repos: *maxRepos,
		Days:  *days,
		Limit: *limit,
		Progress: func(i, n int, repo string) {
			fmt.Fprintf(os.Stderr, "[%d/%d] %s\n", i+1, n, repo)
		},
	})
	if err != nil {
		return err
	}
	printWarnings(report.Warnings)
	if *asJSON {
		return printJSON(report)
	}
	printOrg(os.Stdout, report)
	return nil
}

func printOrg(w io.Writer, r reports.Org) {
	fmt.Fprintf(w, "%s  (%d active repos, up to %d closed prs each)\n\n", r.Owner, len(r.Rows), r.Limit)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "repo\tstars\tmerged\toutside share\treturning merged\tfirst-timers merged")
	for _, row := range r.Rows {
		share := "-"
		switch {
		case row.PRsDisabled:
			share = "prs off"
		case row.HumanMerged > 0:
			share = fmt.Sprintf("%.0f%%", row.OutsideShare*100)
		}
		fmt.Fprintf(tw, "%s\t%d\t%d\t%s\t%d\t%d/%d\n", row.Repo, row.Stars, row.HumanMerged, share,
			row.ReturningMerged, row.FirstTimerMerged, row.FirstTimerClosed)
	}
	tw.Flush()
	if r.Stopped != "" {
		fmt.Fprintf(w, "\nstopped early: %s\n", r.Stopped)
	}
}
