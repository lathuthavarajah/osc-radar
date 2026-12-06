package radar

import (
	"context"
	"errors"
	"strings"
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
	// Offer is the latest comment from someone saying they'll work on the
	// issue. It doesn't hide the issue, since many offers go nowhere, but it
	// lowers the score.
	Offer *Offer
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

// Offer is a comment volunteering to work on an issue.
type Offer struct {
	Login string    `json:"login"`
	At    time.Time `json:"at"`
}

// offerPhrases are how people usually volunteer for an issue. They are
// matched near the start of a comment, where the offer normally is, so a
// long comment quoting someone else doesn't count.
var offerPhrases = []string{
	"i'd like to work on", "i would like to work on", "i'd love to work on",
	"i want to work on", "can i work on", "could i work on", "may i work on",
	"i'll work on", "i will work on", "let me work on", "i'm working on",
	"i am working on", "i can work on", "i'll take this", "i can take this",
	"i'll pick this up", "can i take this", "assign me", "assign this to me",
	"assign it to me", "i'll give this a try", "i'll give it a shot",
}

const offerWindow = 200

// offersToWork reports whether a comment volunteers to work on the issue.
func offersToWork(body string) bool {
	s := strings.ToLower(strings.ReplaceAll(body, "’", "'"))
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > offerWindow {
		s = string(r[:offerWindow])
	}
	for _, p := range offerPhrases {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}

// ReadClaims extracts claims from an issue timeline. A PR referenced more
// than once is counted once, a later disconnect cancels a connect, and the
// latest offer to work on the issue from a person (not a bot) is kept.
func ReadClaims(events []github.TimelineEvent) Claims {
	var c Claims
	seen := make(map[string]bool)
	links := 0
	for _, e := range events {
		switch e.Event {
		case "commented":
			if e.User != nil && !IsBot(*e.User) && offersToWork(e.Body) {
				c.Offer = &Offer{Login: e.User.Login, At: e.CreatedAt}
			}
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
	// Offer is set when someone has commented that they'll work on it.
	Offer *Offer `json:"offer,omitempty"`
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
			scan.Candidates = append(scan.Candidates, Candidate{Issue: is, Abandoned: c.Abandoned(), Offer: c.Offer})
		}
	}
	scan.Checked = len(issues) - scan.Skipped
	return scan, nil
}
