package radar

import (
	"context"
	"sync"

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
	Checked    int
	Assigned   int
	Claimed    int
	Candidates []Candidate
}

// FindUnclaimed keeps issues that are unassigned and have no live linked PR,
// preserving input order. Assigned issues are dropped before any timeline is
// fetched, since that check is free.
func FindUnclaimed(ctx context.Context, client *github.Client, owner, repo string, issues []github.Issue) (Scan, error) {
	scan := Scan{Checked: len(issues)}
	var unassigned []github.Issue
	for _, is := range issues {
		if len(is.Assignees) > 0 {
			scan.Assigned++
			continue
		}
		unassigned = append(unassigned, is)
	}

	claims := make(map[int]Claims, len(unassigned))
	var mu sync.Mutex
	err := forEach(ctx, fetchWorkers, unassigned, func(ctx context.Context, is github.Issue) error {
		events, err := client.IssueTimeline(ctx, owner, repo, is.Number)
		if err != nil {
			return err
		}
		mu.Lock()
		claims[is.Number] = ReadClaims(events)
		mu.Unlock()
		return nil
	})
	if err != nil {
		return scan, err
	}

	for _, is := range unassigned {
		c := claims[is.Number]
		if c.Claimed() {
			scan.Claimed++
			continue
		}
		scan.Candidates = append(scan.Candidates, Candidate{Issue: is, Abandoned: c.Abandoned()})
	}
	return scan, nil
}
