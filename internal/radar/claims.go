package radar

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

// LinkedPR is a pull request that references an issue.
type LinkedPR struct {
	Number int    `json:"number"`
	URL    string `json:"url"`
	State  string `json:"state"`
	Merged bool   `json:"merged"`
}

// Live reports whether the pull request is still a claim on its issue: open,
// or merged. A PR closed without merging was abandoned.
func (p LinkedPR) Live() bool { return p.State == "open" || p.Merged }

// Claims is what an issue's timeline says about who is working on it.
type Claims struct {
	PRs []LinkedPR
	// Connected is set when a PR is linked through the issue's development
	// sidebar. The timeline doesn't say which PR, only that one is linked.
	Connected bool
}

// Claimed reports whether someone is already working on the issue.
func (c Claims) Claimed() bool {
	if c.Connected {
		return true
	}
	for _, pr := range c.PRs {
		if pr.Live() {
			return true
		}
	}
	return false
}

// Abandoned returns linked PRs that were closed without merging.
func (c Claims) Abandoned() []LinkedPR {
	var out []LinkedPR
	for _, pr := range c.PRs {
		if !pr.Live() {
			out = append(out, pr)
		}
	}
	return out
}

// ReadClaims extracts claims from an issue timeline. A PR referenced more
// than once is counted once, and a later disconnect cancels a connect.
func ReadClaims(events []github.TimelineEvent) Claims {
	var c Claims
	seen := make(map[string]bool)
	links := 0
	for _, e := range events {
		switch e.Event {
		case "connected":
			links++
		case "disconnected":
			links--
		case "cross-referenced":
			if e.Source == nil || e.Source.Issue == nil || e.Source.Issue.PullRequest == nil {
				continue
			}
			src := e.Source.Issue
			if seen[src.HTMLURL] {
				continue
			}
			seen[src.HTMLURL] = true
			c.PRs = append(c.PRs, LinkedPR{
				Number: src.Number,
				URL:    src.HTMLURL,
				State:  src.State,
				Merged: src.PullRequest.MergedAt != nil,
			})
		}
	}
	c.Connected = links > 0
	return c
}

// Candidate is an open issue nobody appears to be working on.
type Candidate struct {
	Issue github.Issue `json:"issue"`
	// Abandoned lists earlier PRs for this issue that were closed unmerged.
	Abandoned []LinkedPR `json:"abandoned,omitempty"`
}

// Scan is the result of checking a batch of open issues for claims.
type Scan struct {
	Checked  int
	Assigned int
	// FromBots counts issues opened by bots, such as dependency dashboards,
	// which aren't tasks for a contributor.
	FromBots   int
	Claimed    int
	Candidates []Candidate
	// Skipped counts unassigned issues left unchecked because the rate limit
	// ran low; RateReset is when it refills. Skipped issues are the oldest
	// ones, since issues are checked in the order given.
	Skipped   int
	RateReset time.Time
}

const (
	// timelineBatch is how many timelines are fetched between rate checks.
	timelineBatch = 4 * fetchWorkers
	// rateReserve is left unspent so other tools sharing the token, and the
	// rest of this run, still have requests to work with.
	rateReserve = 50
)

// FindUnclaimed keeps issues that are unassigned and have no live linked PR,
// preserving input order. Assigned issues are dropped before any timeline is
// fetched, since that check is free. Timelines are fetched in batches, and the
// scan stops early with partial results when the rate limit drops to the
// reserve or runs out mid-batch.
func FindUnclaimed(ctx context.Context, client *github.Client, owner, repo string, issues []github.Issue) (Scan, error) {
	var scan Scan
	var unassigned []github.Issue
	for _, is := range issues {
		switch {
		case IsBot(is.User):
			scan.FromBots++
		case len(is.Assignees) > 0:
			scan.Assigned++
		default:
			unassigned = append(unassigned, is)
		}
	}

	claims := make(map[int]Claims, len(unassigned))
	var mu sync.Mutex
	fetch := func(ctx context.Context, is github.Issue) error {
		events, err := client.IssueTimeline(ctx, owner, repo, is.Number)
		if err != nil {
			return err
		}
		mu.Lock()
		claims[is.Number] = ReadClaims(events)
		mu.Unlock()
		return nil
	}

	for start := 0; start < len(unassigned); start += timelineBatch {
		if remaining, reset, ok := client.RateLimit(); ok && remaining <= rateReserve {
			scan.RateReset = reset
			break
		}
		batch := unassigned[start:min(start+timelineBatch, len(unassigned))]
		err := forEach(ctx, fetchWorkers, batch, fetch)
		var limited *github.RateLimitError
		if errors.As(err, &limited) {
			scan.RateReset = limited.Reset
			break
		}
		if err != nil {
			return scan, err
		}
	}

	for _, is := range unassigned {
		c, fetched := claims[is.Number]
		switch {
		case !fetched:
			scan.Skipped++
		case c.Claimed():
			scan.Claimed++
		default:
			scan.Candidates = append(scan.Candidates, Candidate{Issue: is, Abandoned: c.Abandoned()})
		}
	}
	scan.Checked = len(issues) - scan.Skipped
	return scan, nil
}
