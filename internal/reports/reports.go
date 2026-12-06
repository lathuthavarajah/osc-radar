// Package reports builds the repo, issues and org reports. The CLI and the
// MCP server both call it, so they always agree.
package reports

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lathuthavarajah/osc-radar/internal/github"
	"github.com/lathuthavarajah/osc-radar/internal/radar"
)

// Repo is a contributor report for one repository.
type Repo struct {
	radar.RepoReport
	Warnings []string `json:"warnings,omitempty"`
}

// RepoOptions tunes BuildRepo.
type RepoOptions struct {
	Limit int // closed PRs to sample
	Top   int // outside contributors to list
}

// BuildRepo reports how open owner/name is to outside contributors.
func BuildRepo(ctx context.Context, client *github.Client, owner, name string, opts RepoOptions) (Repo, error) {
	prs, classifier, warnings, err := loadContributors(ctx, client, owner, name, opts.Limit)
	if err != nil {
		return Repo{}, err
	}
	return Repo{
		RepoReport: radar.BuildRepoReport(owner+"/"+name, prs, classifier, opts.Top),
		Warnings:   warnings,
	}, nil
}

// Issues is a ranked list of unclaimed issues for one repository.
type Issues struct {
	Repo      string `json:"repo"`
	Checked   int    `json:"checked"`
	Assigned  int    `json:"assigned"`
	FromBots  int    `json:"from_bots"`
	Claimed   int    `json:"claimed"`
	Unclaimed int    `json:"unclaimed"`
	// Skipped is how many issues went unchecked because the rate limit ran
	// low; RateReset is when it refills.
	Skipped   int            `json:"skipped,omitempty"`
	RateReset *time.Time     `json:"rate_reset,omitempty"`
	Issues    []radar.Ranked `json:"issues"`
	Warnings  []string       `json:"warnings,omitempty"`
}

// IssuesOptions tunes BuildIssues.
type IssuesOptions struct {
	Limit int    // newest open issues to check
	PRs   int    // closed PRs to sample for spotting maintainers and regulars
	Top   int    // issues to return
	OS    string // platform the contributor can test on, as from radar.OSName
}

// BuildIssues finds unclaimed issues in owner/name and ranks them.
func BuildIssues(ctx context.Context, client *github.Client, owner, name string, opts IssuesOptions) (Issues, error) {
	prs, classifier, warnings, err := loadContributors(ctx, client, owner, name, opts.PRs)
	if err != nil {
		return Issues{}, err
	}
	open, err := client.OpenIssues(ctx, owner, name, opts.Limit)
	if err != nil {
		return Issues{}, err
	}
	scan, err := radar.FindUnclaimed(ctx, client, owner, name, open)
	if err != nil {
		return Issues{}, err
	}
	ranked := radar.Rank(scan.Candidates, radar.ScoreInput{
		OS:         strings.ToLower(opts.OS),
		SelfFixers: radar.SelfFixers(prs, classifier),
		MedianBody: radar.MedianBodyLength(open),
		Now:        time.Now(),
	})
	if len(ranked) > opts.Top {
		ranked = ranked[:opts.Top]
	}

	r := Issues{
		Repo:      owner + "/" + name,
		Checked:   scan.Checked,
		Assigned:  scan.Assigned,
		FromBots:  scan.FromBots,
		Claimed:   scan.Claimed,
		Unclaimed: len(scan.Candidates),
		Issues:    ranked,
		Warnings:  warnings,
	}
	if scan.Skipped > 0 {
		r.Skipped = scan.Skipped
		r.RateReset = &scan.RateReset
	}
	return r, nil
}

// Org compares an owner's active repositories.
type Org struct {
	Owner string         `json:"owner"`
	Limit int            `json:"prs_per_repo"`
	Rows  []radar.OrgRow `json:"repos"`
	// Stopped is set when the rate limit cut the run short.
	Stopped  string   `json:"stopped,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

// OrgOptions tunes BuildOrg.
type OrgOptions struct {
	Repos int // most recently pushed repos to report on
	Days  int // skip repos with no push in this many days
	Limit int // closed PRs to sample per repo
	// Progress, if set, is called before each repo is fetched.
	Progress func(i, n int, repo string)
}

// BuildOrg runs the repo report across owner's active public repositories
// and sorts them by how open they are to outside contributors.
func BuildOrg(ctx context.Context, client *github.Client, owner string, opts OrgOptions) (Org, error) {
	// Archived repos and forks are filtered afterwards, so over-fetch.
	all, err := client.OwnerRepos(ctx, owner, 4*opts.Repos)
	if err != nil {
		return Org{}, err
	}
	repos := radar.ActiveRepos(all, time.Now().AddDate(0, 0, -opts.Days), opts.Repos)
	if len(repos) == 0 {
		return Org{}, fmt.Errorf("%s has no public repos pushed in the last %d days", owner, opts.Days)
	}

	org := Org{Owner: owner, Limit: opts.Limit}
	var reps []radar.RepoReport
	for i, repo := range repos {
		if opts.Progress != nil {
			opts.Progress(i, len(repos), repo.FullName)
		}
		prs, classifier, warnings, err := loadContributors(ctx, client, owner, repo.Name, opts.Limit)
		var limited *github.RateLimitError
		if errors.As(err, &limited) {
			org.Stopped = fmt.Sprintf("%v; %d of %d repos reported", err, len(reps), len(repos))
			repos = repos[:i]
			break
		}
		var nf *github.NotFoundError
		if errors.As(err, &nf) {
			// The repo was just listed, so a 404 on its PRs means they're turned off.
			reps = append(reps, radar.RepoReport{Repo: repo.FullName, PRsDisabled: true})
			continue
		}
		if err != nil {
			return Org{}, fmt.Errorf("%s: %w", repo.FullName, err)
		}
		org.Warnings = append(org.Warnings, warnings...)
		reps = append(reps, radar.BuildRepoReport(repo.FullName, prs, classifier, 0))
	}
	org.Rows = radar.SummarizeOrg(repos, reps)
	return org, nil
}

// loadContributors samples closed PRs and builds a classifier that knows the
// repo's staff, including those only identifiable by profile company or by
// having merged PRs. When those lookups hit the rate limit it carries on with
// a warning, since a report with a few staff counted as outsiders beats no
// report.
func loadContributors(ctx context.Context, client *github.Client, owner, name string, limit int) ([]github.PullRequest, *radar.Classifier, []string, error) {
	prs, err := client.ClosedPullRequests(ctx, owner, name, limit)
	if err != nil {
		return nil, nil, nil, err
	}
	members, err := client.PublicMembers(ctx, owner)
	if err != nil {
		return nil, nil, nil, err
	}
	signals := radar.StaffSignals{Members: members}

	var warnings []string
	partial := func(err error, what string, got int) error {
		var limited *github.RateLimitError
		if errors.As(err, &limited) {
			warnings = append(warnings, fmt.Sprintf("%s/%s: %v; only %d %s fetched, so some staff may be counted as outside contributors", owner, name, err, got, what))
			return nil
		}
		return err
	}

	signals.Companies, err = radar.FetchCompanies(ctx, client, radar.NewClassifier(owner, signals), prs)
	if err := partial(err, "profiles", len(signals.Companies)); err != nil {
		return nil, nil, nil, err
	}
	// Only authors still counted as outside need their merges checked.
	signals.Mergers, err = radar.FetchMergers(ctx, client, owner, name, radar.NewClassifier(owner, signals), prs)
	if err := partial(err, "mergers", len(signals.Mergers)); err != nil {
		return nil, nil, nil, err
	}
	return prs, radar.NewClassifier(owner, signals), warnings, nil
}
