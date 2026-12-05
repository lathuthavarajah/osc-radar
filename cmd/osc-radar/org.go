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
	"time"

	"github.com/lathuthavarajah/osc-radar/internal/github"
	"github.com/lathuthavarajah/osc-radar/internal/radar"
)

type orgReport struct {
	Owner string         `json:"owner"`
	Rows  []radar.OrgRow `json:"repos"`
	// Stopped is set when the rate limit cut the run short.
	Stopped string `json:"stopped,omitempty"`
}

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

	// Archived repos and forks are filtered afterwards, so over-fetch.
	all, err := client.OwnerRepos(ctx, owner, 4*(*maxRepos))
	if err != nil {
		return err
	}
	repos := radar.ActiveRepos(all, time.Now().AddDate(0, 0, -*days), *maxRepos)
	if len(repos) == 0 {
		return fmt.Errorf("%s has no public repos pushed in the last %d days", owner, *days)
	}

	report := orgReport{Owner: owner}
	var reports []radar.RepoReport
	for i, repo := range repos {
		fmt.Fprintf(os.Stderr, "[%d/%d] %s\n", i+1, len(repos), repo.FullName)
		prs, classifier, err := loadContributors(ctx, client.Client, owner, repo.Name, *limit)
		var limited *github.RateLimitError
		if errors.As(err, &limited) {
			report.Stopped = fmt.Sprintf("%v; %d of %d repos reported", err, len(reports), len(repos))
			repos = repos[:i]
			break
		}
		var nf *github.NotFoundError
		if errors.As(err, &nf) {
			// The repo was just listed, so a 404 on its PRs means they're turned off.
			reports = append(reports, radar.RepoReport{Repo: repo.FullName, PRsDisabled: true})
			continue
		}
		if err != nil {
			return fmt.Errorf("%s: %w", repo.FullName, err)
		}
		reports = append(reports, radar.BuildRepoReport(repo.FullName, prs, classifier, 0))
	}
	report.Rows = radar.SummarizeOrg(repos, reports)

	if *asJSON {
		return printJSON(report)
	}
	printOrg(os.Stdout, report, *limit)
	return nil
}

func printOrg(w io.Writer, r orgReport, limit int) {
	fmt.Fprintf(w, "%s  (%d active repos, up to %d closed prs each)\n\n", r.Owner, len(r.Rows), limit)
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
