package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

// connect serves a fake GitHub with one unclaimed issue whose body is longer
// than the preview, and returns an MCP client session for the server.
func connect(t *testing.T) *mcp.ClientSession {
	t.Helper()
	longBody := strings.Repeat("a", 3*bodyPreview)
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/pulls", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`[]`)) })
	mux.HandleFunc("/orgs/o/public_members", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`[]`)) })
	mux.HandleFunc("/repos/o/r/issues", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]map[string]any{{
			"number": 7, "title": "a bug", "body": longBody, "created_at": "2026-11-01T00:00:00Z",
			"user": map[string]any{"login": "someone"},
		}})
	})
	mux.HandleFunc("/repos/o/r/issues/7/timeline", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`[]`)) })
	gh := httptest.NewServer(mux)
	t.Cleanup(gh.Close)

	ctx := context.Background()
	serverT, clientT := mcp.NewInMemoryTransports()
	if _, err := New(github.NewClient("t", github.WithBaseURL(gh.URL)), "test").Connect(ctx, serverT, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "test"}, nil).Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func TestUnclaimedIssuesTool(t *testing.T) {
	cs := connect(t)
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "unclaimed_issues",
		Arguments: map[string]any{"repo": "o/r"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("tool error: %+v", res.Content)
	}
	raw, _ := json.Marshal(res.StructuredContent)
	var out struct {
		Unclaimed int `json:"unclaimed"`
		Issues    []struct {
			Issue struct {
				Number int    `json:"number"`
				Body   string `json:"body"`
			} `json:"issue"`
		} `json:"issues"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if out.Unclaimed != 1 || len(out.Issues) != 1 || out.Issues[0].Issue.Number != 7 {
		t.Fatalf("result = %s", raw)
	}
	// Bodies are capped so a list of issues doesn't flood the agent's context.
	if n := len([]rune(out.Issues[0].Issue.Body)); n > bodyPreview+1 {
		t.Fatalf("body has %d runes, want at most %d", n, bodyPreview+1)
	}
}

func TestBadRepoIsAToolError(t *testing.T) {
	cs := connect(t)
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "repo_report",
		Arguments: map[string]any{"repo": "just-a-name"},
	})
	// A bad argument should come back to the agent as a tool error it can
	// read and fix, not as a protocol failure.
	if err != nil {
		t.Fatalf("protocol error: %v", err)
	}
	if !res.IsError {
		t.Fatal("IsError = false for a repo without an owner")
	}
}
