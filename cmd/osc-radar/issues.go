package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/lathuthavarajah/osc-radar/internal/radar"
)

type issuesReport struct {
	Repo      string `json:"repo"`
	Checked   int    `json:"checked"`
	Assigned  int    `json:"assigned"`
	Claimed   int    `json:"claimed"`
	Unclaimed int    `json:"unclaimed"`
	// Skipped is how many issues went unchecked because the rate limit ran
	// low; RateReset is when it refills.
	Skipped   int            `json:"skipped,omitempty"`
	RateReset *time.Time     `json:"rate_reset,omitempty"`
	Issues    []radar.Ranked `json:"issues"`
}

func runIssues(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("issues", flag.ContinueOnError)
	limit := fs.Int("limit", 300, "newest open issues to check")
	prLimit := fs.Int("prs", 300, "closed PRs to sample for spotting maintainers and regulars")
	top := fs.Int("top", 15, "issues to list")
	osName := fs.String("os", radar.OSName(runtime.GOOS), "platform you can test on (macos, linux, windows)")
	asJSON := fs.Bool("json", false, "print the ranked issues as json")
	noCache := cacheFlag(fs)
	owner, name, err := parseRepoArgs(fs, args)
	if err != nil {
		return err
	}
	client := newSession(ctx, *noCache)
	defer client.close()

	prs, classifier, err := loadContributors(ctx, client.Client, owner, name, *prLimit)
	if err != nil {
		return err
	}
	open, err := client.OpenIssues(ctx, owner, name, *limit)
	if err != nil {
		return err
	}
	scan, err := radar.FindUnclaimed(ctx, client.Client, owner, name, open)
	if err != nil {
		return err
	}
	ranked := radar.Rank(scan.Candidates, radar.ScoreInput{
		OS:         strings.ToLower(*osName),
		SelfFixers: radar.SelfFixers(prs, classifier),
		MedianBody: radar.MedianBodyLength(open),
		Now:        time.Now(),
	})
	if len(ranked) > *top {
		ranked = ranked[:*top]
	}

	report := issuesReport{
		Repo:      owner + "/" + name,
		Checked:   scan.Checked,
		Assigned:  scan.Assigned,
		Claimed:   scan.Claimed,
		Unclaimed: len(scan.Candidates),
		Issues:    ranked,
	}
	if scan.Skipped > 0 {
		report.Skipped = scan.Skipped
		report.RateReset = &scan.RateReset
	}
	if *asJSON {
		return printJSON(report)
	}
	printIssues(os.Stdout, report)
	return nil
}

func printIssues(w io.Writer, r issuesReport) {
	fmt.Fprintf(w, "%s  (newest %d open issues: %d assigned, %d with a pr, %d unclaimed)\n\n",
		r.Repo, r.Checked, r.Assigned, r.Claimed, r.Unclaimed)
	if r.Skipped > 0 {
		fmt.Fprintf(w, "stopped early to stay under the rate limit: %d older issues unchecked, limit resets at %s\n\n",
			r.Skipped, r.RateReset.Local().Format(time.Kitchen))
	}
	if len(r.Issues) == 0 {
		fmt.Fprintln(w, "nothing unclaimed in this sample.")
		return
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "score\tsize\tissue\ttitle")
	for _, is := range r.Issues {
		fmt.Fprintf(tw, "%d\t%s\t#%d\t%s\n", is.Score, is.Size, is.Issue.Number, truncate(is.Issue.Title, 70))
		if len(is.Reasons) > 0 {
			fmt.Fprintf(tw, "\t\t\t%s\n", strings.Join(is.Reasons, ", "))
		}
	}
	tw.Flush()
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
