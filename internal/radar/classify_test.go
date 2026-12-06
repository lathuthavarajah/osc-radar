package radar

import (
	"testing"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

func TestClassify(t *testing.T) {
	c := NewClassifier("StablyAI", StaffSignals{
		Members: []string{"Public-Member"},
		Companies: map[string]string{
			"staffer":    "@stablyai",
			"multi":      "Google, @StablyAI",
			"lookalike":  "@stablyai-fans",
			"botstaffer": "@stablyai",
		},
		Mergers: map[string]bool{"Merger": true},
	})
	pr := func(login, typ, assoc string) github.PullRequest {
		return github.PullRequest{User: github.User{Login: login, Type: typ}, AuthorAssociation: assoc}
	}

	tests := []struct {
		name string
		pr   github.PullRequest
		want Class
	}{
		{"bot type beats member association", pr("renovate", "Bot", "MEMBER"), Bot},
		{"bot suffix without bot type", pr("orca-automation[bot]", "User", "CONTRIBUTOR"), Bot},
		{"bot beats staff company", pr("botstaffer", "Bot", "NONE"), Bot},
		{"collaborator is maintainer", pr("someone", "User", "COLLABORATOR"), Maintainer},
		{"public member matched case-insensitively", pr("public-member", "User", "NONE"), Maintainer},
		{"private staff found by company", pr("staffer", "User", "CONTRIBUTOR"), Maintainer},
		{"company list naming the org", pr("multi", "User", "NONE"), Maintainer},
		{"lookalike company is not staff", pr("lookalike", "User", "CONTRIBUTOR"), Returning},
		{"merging prs makes staff despite a blank profile", pr("merger", "User", "CONTRIBUTOR"), Maintainer},
		{"contributor is returning", pr("outsider", "User", "CONTRIBUTOR"), Returning},
		{"none is first-timer", pr("newbie", "User", "NONE"), FirstTimer},
		{"first time contributor is first-timer", pr("newbie", "User", "FIRST_TIME_CONTRIBUTOR"), FirstTimer},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.Classify(tt.pr); got != tt.want {
				t.Fatalf("Classify() = %v, want %v", got, tt.want)
			}
		})
	}
}
