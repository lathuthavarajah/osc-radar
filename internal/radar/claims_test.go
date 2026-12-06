package radar

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

func crossRef(number int, state string, merged bool, isPR bool) string {
	pr := "null"
	if isPR {
		pr = `{"merged_at": null}`
		if merged {
			pr = `{"merged_at": "2026-12-01T00:00:00Z"}`
		}
	}
	b, _ := json.Marshal(map[string]any{
		"event": "cross-referenced",
		"source": map[string]any{"issue": map[string]any{
			"number":       number,
			"state":        state,
			"html_url":     fmt.Sprintf("https://github.com/o/r/pull/%d", number),
			"pull_request": json.RawMessage(pr),
		}},
	})
	return string(b)
}

func events(t *testing.T, raw ...string) []github.TimelineEvent {
	t.Helper()
	var out []github.TimelineEvent
	for _, r := range raw {
		var e github.TimelineEvent
		if err := json.Unmarshal([]byte(r), &e); err != nil {
			t.Fatal(err)
		}
		out = append(out, e)
	}
	return out
}

func TestReadClaims(t *testing.T) {
	tests := []struct {
		name          string
		events        []string
		wantClaimed   bool
		wantAbandoned int
	}{
		{"no events", nil, false, 0},
		{"open pr claims", []string{crossRef(1, "open", false, true)}, true, 0},
		{"merged pr claims", []string{crossRef(1, "closed", true, true)}, true, 0},
		{"closed unmerged pr is abandoned", []string{crossRef(1, "closed", false, true)}, false, 1},
		{"abandoned then reopened by a new pr", []string{
			crossRef(1, "closed", false, true),
			crossRef(2, "open", false, true),
		}, true, 1},
		{"reference from another issue is not a claim", []string{crossRef(1, "open", false, false)}, false, 0},
		{"same pr referenced twice counts once", []string{
			crossRef(1, "closed", false, true),
			crossRef(1, "closed", false, true),
		}, false, 1},
		{"sidebar link claims", []string{`{"event":"connected"}`}, true, 0},
		{"sidebar link then unlink", []string{`{"event":"connected"}`, `{"event":"disconnected"}`}, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := ReadClaims(events(t, tt.events...))
			if c.Claimed() != tt.wantClaimed {
				t.Fatalf("Claimed() = %v, want %v", c.Claimed(), tt.wantClaimed)
			}
			if got := len(c.Abandoned()); got != tt.wantAbandoned {
				t.Fatalf("len(Abandoned()) = %d, want %d", got, tt.wantAbandoned)
			}
		})
	}
}

func comment(login, typ, body, at string) string {
	b, _ := json.Marshal(map[string]any{
		"event": "commented", "created_at": at, "body": body,
		"user": map[string]any{"login": login, "type": typ},
	})
	return string(b)
}

func TestReadClaimsOffers(t *testing.T) {
	long := strings.Repeat("some context about the bug. ", 20)
	tests := []struct {
		name      string
		events    []string
		wantLogin string
	}{
		{"plain offer", []string{comment("dev", "User", "hi, i'd like to work on this.", "2026-11-01T00:00:00Z")}, "dev"},
		{"curly apostrophe and caps", []string{comment("dev", "User", "Hey! I’d like to work on this one", "2026-11-01T00:00:00Z")}, "dev"},
		{"assign me", []string{comment("dev", "User", "Can you assign me?", "2026-11-01T00:00:00Z")}, "dev"},
		{"bot comments don't count", []string{comment("stale[bot]", "Bot", "I'll work on closing this", "2026-11-01T00:00:00Z")}, ""},
		{"ordinary comment", []string{comment("dev", "User", "same bug here on 1.50", "2026-11-01T00:00:00Z")}, ""},
		{"phrase buried deep in a long comment", []string{comment("dev", "User", long+"i'd like to work on this", "2026-11-01T00:00:00Z")}, ""},
		{"latest offer wins", []string{
			comment("first", "User", "i'll take this", "2026-10-01T00:00:00Z"),
			comment("second", "User", "can i work on this?", "2026-11-01T00:00:00Z"),
		}, "second"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := ReadClaims(events(t, tt.events...))
			got := ""
			if c.Offer != nil {
				got = c.Offer.Login
			}
			if got != tt.wantLogin {
				t.Fatalf("Offer login = %q, want %q", got, tt.wantLogin)
			}
			// An offer alone never hides the issue.
			if c.Claimed() {
				t.Fatal("an offer made the issue count as claimed")
			}
		})
	}
}
