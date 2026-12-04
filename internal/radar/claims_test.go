package radar

import (
	"encoding/json"
	"fmt"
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
