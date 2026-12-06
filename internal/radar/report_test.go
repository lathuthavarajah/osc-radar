package radar

import (
	"testing"
	"time"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

func TestBuildRepoReportOutsideShare(t *testing.T) {
	now := time.Now()
	pr := func(login, typ, assoc string, merged bool) github.PullRequest {
		p := github.PullRequest{User: github.User{Login: login, Type: typ}, AuthorAssociation: assoc}
		if merged {
			p.MergedAt = &now
		}
		return p
	}
	prs := []github.PullRequest{
		pr("dependabot[bot]", "Bot", "NONE", true),
		pr("dependabot[bot]", "Bot", "NONE", true),
		pr("staff", "User", "MEMBER", true),
		pr("regular", "User", "CONTRIBUTOR", true),
		pr("regular", "User", "CONTRIBUTOR", false),
		pr("newbie", "User", "NONE", false),
	}
	r := BuildRepoReport("o/r", prs, NewClassifier("o", StaffSignals{}), 10)

	// Bots merged two PRs but must not count toward either side.
	if r.OutsideShare != 0.5 {
		t.Fatalf("OutsideShare = %v, want 0.5", r.OutsideShare)
	}
	if got := r.Classes["first-timer"]; got.Closed != 1 || got.Merged != 0 {
		t.Fatalf("first-timer stats = %+v", got)
	}
	if len(r.TopOutside) != 2 || r.TopOutside[0].Login != "regular" {
		t.Fatalf("TopOutside = %+v, want regular first", r.TopOutside)
	}
}
