package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/lathuthavarajah/osc-radar/internal/radar"
	"github.com/lathuthavarajah/osc-radar/internal/reports"
)

func runRepo(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("repo", flag.ContinueOnError)
	limit := fs.Int("limit", 500, "closed PRs to sample")
	top := fs.Int("top", 10, "outside contributors to list")
	asJSON := fs.Bool("json", false, "print the report as json")
	noCache := cacheFlag(fs)
	owner, name, err := parseRepoArgs(fs, args)
	if err != nil {
		return err
	}
	client := newSession(ctx, *noCache)
	defer client.close()

	report, err := reports.BuildRepo(ctx, client.Client, owner, name, reports.RepoOptions{Limit: *limit, Top: *top})
	if err != nil {
		return err
	}
	printWarnings(report.Warnings)
	if *asJSON {
		return printJSON(report)
	}
	printRepoReport(os.Stdout, report.RepoReport)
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
