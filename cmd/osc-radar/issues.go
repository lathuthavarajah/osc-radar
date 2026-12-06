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
	"github.com/lathuthavarajah/osc-radar/internal/reports"
)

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

	report, err := reports.BuildIssues(ctx, client.Client, owner, name, reports.IssuesOptions{
		Limit: *limit,
		PRs:   *prLimit,
		Top:   *top,
		OS:    *osName,
	})
	if err != nil {
		return err
	}
	printWarnings(report.Warnings)
	if *asJSON {
		return printJSON(report)
	}
	printIssues(os.Stdout, report)
	return nil
}

func printIssues(w io.Writer, r reports.Issues) {
	fmt.Fprintf(w, "%s  (newest %d open issues: %d assigned, %d with a pr, %d from bots, %d unclaimed)\n\n",
		r.Repo, r.Checked, r.Assigned, r.Claimed, r.FromBots, r.Unclaimed)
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
