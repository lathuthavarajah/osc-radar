package radar

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

func TestFetchMergers(t *testing.T) {
	// PR number -> who merged it.
	mergedBy := map[int]string{
		1: "staffer",       // staffer merges their own work
		2: "lead",          // an outsider's PR merged by the lead
		3: "renovate[bot]", // bots merging don't make anyone staff
	}
	for n := 10; n < 20; n++ {
		mergedBy[n] = "lead" // a prolific outsider, merged by the lead
	}
	var fetched atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetched.Add(1)
		n, _ := strconv.Atoi(r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:])
		login := mergedBy[n]
		typ := "User"
		if strings.HasSuffix(login, "[bot]") {
			typ = "Bot"
		}
		json.NewEncoder(w).Encode(map[string]any{"number": n, "merged_by": map[string]any{"login": login, "type": typ}})
	}))
	defer srv.Close()

	now := time.Now()
	pr := func(n int, login, assoc string, merged bool) github.PullRequest {
		p := github.PullRequest{Number: n, User: github.User{Login: login, Type: "User"}, AuthorAssociation: assoc}
		if merged {
			p.MergedAt = &now
		}
		return p
	}
	prs := []github.PullRequest{
		pr(1, "staffer", "CONTRIBUTOR", true),
		pr(2, "outsider", "CONTRIBUTOR", true),
		pr(3, "depbumper", "NONE", true),
		pr(4, "unmerged", "NONE", false),
		pr(5, "member", "MEMBER", true), // already staff, never fetched
	}
	for n := 10; n < 20; n++ {
		prs = append(prs, pr(n, "prolific", "CONTRIBUTOR", true))
	}

	client := github.NewClient("t", github.WithBaseURL(srv.URL))
	got, err := FetchMergers(context.Background(), client, "o", "r", NewClassifier("o", StaffSignals{}), prs)
	if err != nil {
		t.Fatal(err)
	}
	if !got["staffer"] || !got["lead"] {
		t.Fatalf("mergers = %v, want staffer and lead", got)
	}
	for _, login := range []string{"outsider", "prolific", "renovate[bot]"} {
		if got[login] {
			t.Fatalf("%s counted as a merger: %v", login, got)
		}
	}
	// staffer, outsider, depbumper, and prolific capped at mergeChecksPerAuthor.
	if want := int64(3 + mergeChecksPerAuthor); fetched.Load() != want {
		t.Fatalf("fetched %d prs, want %d", fetched.Load(), want)
	}
}
