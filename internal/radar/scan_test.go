package radar

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

// fakeTimelines serves empty timelines, reporting start minus requests made
// as the remaining rate limit. After cutoff requests it answers 403 with
// nothing remaining, like GitHub does when the limit is exhausted.
func fakeTimelines(t *testing.T, start, cutoff int64) *github.Client {
	t.Helper()
	var served atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := served.Add(1)
		w.Header().Set("X-RateLimit-Reset", "1900000000")
		if n > cutoff {
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(start-n, 10))
		w.Write([]byte("[]"))
	}))
	t.Cleanup(srv.Close)
	return github.NewClient("t", github.WithBaseURL(srv.URL))
}

func openIssues(n int) []github.Issue {
	issues := make([]github.Issue, n)
	for i := range issues {
		issues[i] = github.Issue{Number: i + 1}
	}
	issues[0].Assignees = []github.User{{Login: "someone"}}
	issues[1].User = github.User{Login: "renovate[bot]", Type: "Bot"}
	return issues
}

func checkPartial(t *testing.T, scan Scan, total int) {
	t.Helper()
	if scan.Skipped == 0 || scan.RateReset.IsZero() {
		t.Fatalf("scan was not cut short: %+v", scan)
	}
	if scan.Checked+scan.Skipped != total {
		t.Fatalf("checked %d + skipped %d != %d issues", scan.Checked, scan.Skipped, total)
	}
	// Only fetched timelines may produce candidates, and every checked issue
	// must be accounted for exactly once.
	if got := scan.FromBots + scan.Assigned + scan.Claimed + len(scan.Candidates); got != scan.Checked {
		t.Fatalf("bots+assigned+claimed+candidates = %d, want checked %d", got, scan.Checked)
	}
	if scan.FromBots != 1 {
		t.Fatalf("FromBots = %d, want 1", scan.FromBots)
	}
	for _, c := range scan.Candidates {
		if IsBot(c.Issue.User) {
			t.Fatalf("bot-opened issue #%d is a candidate", c.Issue.Number)
		}
	}
}

func TestFindUnclaimedStopsAtReserve(t *testing.T) {
	// The first batch leaves the limit at the reserve, so no second batch runs.
	client := fakeTimelines(t, rateReserve+timelineBatch, 1<<30)
	issues := openIssues(3 * timelineBatch)
	scan, err := FindUnclaimed(context.Background(), client, "o", "r", issues)
	if err != nil {
		t.Fatal(err)
	}
	checkPartial(t, scan, len(issues))
	if len(scan.Candidates) != timelineBatch {
		t.Fatalf("candidates = %d, want one batch of %d", len(scan.Candidates), timelineBatch)
	}
}

func TestFindUnclaimedStopsOnExhaustedLimit(t *testing.T) {
	// Plenty reported remaining, but the server cuts off mid-batch.
	client := fakeTimelines(t, 1<<20, timelineBatch+5)
	issues := openIssues(3 * timelineBatch)
	scan, err := FindUnclaimed(context.Background(), client, "o", "r", issues)
	if err != nil {
		t.Fatalf("rate limit should end the scan early, not fail it: %v", err)
	}
	checkPartial(t, scan, len(issues))
}
