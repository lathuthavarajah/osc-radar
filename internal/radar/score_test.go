package radar

import (
	"strings"
	"testing"
	"time"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

var now = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

func issue(number int, author string, age time.Duration, body string, labels ...string) Candidate {
	is := github.Issue{
		Number:    number,
		Title:     "bug",
		Body:      body,
		User:      github.User{Login: author},
		CreatedAt: now.Add(-age),
	}
	for _, l := range labels {
		is.Labels = append(is.Labels, github.Label{Name: l})
	}
	return Candidate{Issue: is}
}

func TestRankOrder(t *testing.T) {
	in := ScoreInput{OS: "macos", SelfFixers: map[string]string{"prolific": "regular contributor"}, Now: now}
	day := 24 * time.Hour
	ranked := Rank([]Candidate{
		issue(1, "someone", day, "", "size/xl"),
		issue(2, "prolific", day, "", "size/xs"),
		issue(3, "someone", day, "", "size/xs", "os:Windows"),
		issue(4, "someone", 3*day, "", "size/s", "os:macos"),
		issue(5, "someone", 2*day, "", "size/xs"),
		issue(6, "someone", day, "", "size/xs"),
	}, in)

	// 6, 5 and 4 tie (xs, or s plus a platform match), so newest wins. A
	// self-fixer's tiny issue and an other-platform issue sink below them, and
	// extra large is last.
	want := []int{6, 5, 4, 2, 3, 1}
	var got []int
	for _, r := range ranked {
		got = append(got, r.Issue.Number)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}

func TestScoreSelfFixerIsCaseInsensitive(t *testing.T) {
	in := ScoreInput{OS: "macos", SelfFixers: map[string]string{"pr1p": "regular contributor"}, Now: now}
	r := Score(issue(1, "Pr1p", 24*time.Hour, "", "size/s"), in)
	if !hasReason(r, "usually fixes it") {
		t.Fatalf("reasons = %v, want a self-fixer penalty", r.Reasons)
	}
}

func TestSelfFixers(t *testing.T) {
	merged := time.Now()
	pr := func(login, assoc string, isMerged bool) github.PullRequest {
		p := github.PullRequest{User: github.User{Login: login, Type: "User"}, AuthorAssociation: assoc}
		if isMerged {
			p.MergedAt = &merged
		}
		return p
	}
	prs := []github.PullRequest{
		pr("staff", "MEMBER", false),
		pr("regular", "CONTRIBUTOR", true), pr("regular", "CONTRIBUTOR", true), pr("regular", "CONTRIBUTOR", true),
		pr("occasional", "CONTRIBUTOR", true), pr("occasional", "CONTRIBUTOR", true),
		pr("closer", "CONTRIBUTOR", false), pr("closer", "CONTRIBUTOR", false), pr("closer", "CONTRIBUTOR", false),
	}
	got := SelfFixers(prs, NewClassifier("o", StaffSignals{}))
	if got["staff"] != "maintainer" || got["regular"] != "regular contributor" {
		t.Fatalf("SelfFixers = %v", got)
	}
	// Two merged PRs is below the bar, and unmerged PRs don't count at all.
	if _, ok := got["occasional"]; ok {
		t.Fatal("occasional contributor flagged")
	}
	if _, ok := got["closer"]; ok {
		t.Fatal("author with only unmerged prs flagged")
	}
}

func TestEstimateSize(t *testing.T) {
	body := strings.Repeat("x", 2000)
	if s, labeled := EstimateSize(issue(1, "a", 0, body, "Size/XS").Issue, 1000); s != SizeXS || !labeled {
		t.Fatalf("EstimateSize = %v %v, want xs from label", s, labeled)
	}
	// The same body is extra large in a repo of terse issues and small in a
	// repo where everyone writes long ones.
	if s, _ := EstimateSize(issue(1, "a", 0, body).Issue, 800); s != SizeXL {
		t.Fatalf("terse repo: EstimateSize = %v, want xl", s)
	}
	if s, _ := EstimateSize(issue(1, "a", 0, body).Issue, 4000); s != SizeS {
		t.Fatalf("verbose repo: EstimateSize = %v, want s", s)
	}
}

func hasReason(r Ranked, sub string) bool {
	for _, why := range r.Reasons {
		if strings.Contains(why, sub) {
			return true
		}
	}
	return false
}

func TestScoreOfferRecency(t *testing.T) {
	in := ScoreInput{OS: "macos", Now: now}
	base := Score(issue(1, "a", 3*24*time.Hour, "", "size/s"), in).Score

	fresh := issue(1, "a", 3*24*time.Hour, "", "size/s")
	fresh.Offer = &Offer{Login: "dev", At: now.Add(-2 * 24 * time.Hour)}
	stale := issue(1, "a", 3*24*time.Hour, "", "size/s")
	stale.Offer = &Offer{Login: "dev", At: now.Add(-60 * 24 * time.Hour)}

	// A recent offer sinks the issue; one with no PR after a month barely
	// matters, since most of those were dropped.
	if got := Score(fresh, in).Score; got != base-4 {
		t.Fatalf("fresh offer score = %d, want %d", got, base-4)
	}
	if got := Score(stale, in).Score; got != base-1 {
		t.Fatalf("stale offer score = %d, want %d", got, base-1)
	}
}
