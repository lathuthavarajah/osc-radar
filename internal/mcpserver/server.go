// Package mcpserver exposes the osc-radar reports as MCP tools, so coding
// agents can ask which projects and issues are worth contributing to.
package mcpserver

import (
	"context"
	"fmt"
	"runtime"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/lathuthavarajah/osc-radar/internal/github"
	"github.com/lathuthavarajah/osc-radar/internal/radar"
	"github.com/lathuthavarajah/osc-radar/internal/reports"
)

const instructions = `osc-radar answers whether an open source project merges outside contributions and which of its open issues are worth picking up.
Start with repo_report or org_report to see whether outsiders get merged at all, then use unclaimed_issues to find issues nobody is working on.
Scores start at 10 and every adjustment is listed in "reasons"; repeat calls are cheap because responses are cached.`

// bodyPreview caps issue bodies in tool results so a list of issues doesn't
// flood the agent's context; the issue URL has the rest.
const bodyPreview = 600

type RepoInput struct {
	Repo  string `json:"repo" jsonschema:"repository as owner/name, for example stablyai/orca"`
	Limit int    `json:"limit,omitempty" jsonschema:"closed pull requests to sample (default 500)"`
	Top   int    `json:"top,omitempty" jsonschema:"outside contributors to list (default 10)"`
}

type IssuesInput struct {
	Repo  string `json:"repo" jsonschema:"repository as owner/name, for example stablyai/orca"`
	Limit int    `json:"limit,omitempty" jsonschema:"newest open issues to check, one request each on the first scan (default 300)"`
	Top   int    `json:"top,omitempty" jsonschema:"ranked issues to return (default 15)"`
	OS    string `json:"os,omitempty" jsonschema:"platform the contributor can test on: macos, linux or windows (default: the machine running osc-radar)"`
}

type OrgInput struct {
	Owner string `json:"owner" jsonschema:"GitHub organization or user, for example supabase"`
	Repos int    `json:"repos,omitempty" jsonschema:"most recently pushed repositories to compare (default 10)"`
	Days  int    `json:"days,omitempty" jsonschema:"skip repositories with no push in this many days (default 90)"`
	Limit int    `json:"limit,omitempty" jsonschema:"closed pull requests to sample per repository (default 200)"`
}

// New returns a server whose tools read GitHub through client.
func New(client *github.Client, version string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "osc-radar", Version: version}, &mcp.ServerOptions{
		Instructions: instructions,
	})
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(s, &mcp.Tool{
		Name:        "repo_report",
		Description: "How open a GitHub repository is to outside contributors: merged/closed pull requests for maintainers, returning contributors, first-timers and bots, the share of merged human PRs written by outsiders, and the top outside contributors.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in RepoInput) (*mcp.CallToolResult, reports.Repo, error) {
		owner, name, err := splitRepo(in.Repo)
		if err != nil {
			return nil, reports.Repo{}, err
		}
		r, err := reports.BuildRepo(ctx, client, owner, name, reports.RepoOptions{
			Limit: or(in.Limit, 500),
			Top:   or(in.Top, 10),
		})
		return nil, r, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "unclaimed_issues",
		Description: "Open issues in a GitHub repository that nobody is working on (unassigned, with no open or merged pull request linked), ranked by how good a pick they are for an outside contributor: size, whether they can be tested on the contributor's platform, and whether the author usually fixes their own issues.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in IssuesInput) (*mcp.CallToolResult, reports.Issues, error) {
		owner, name, err := splitRepo(in.Repo)
		if err != nil {
			return nil, reports.Issues{}, err
		}
		r, err := reports.BuildIssues(ctx, client, owner, name, reports.IssuesOptions{
			Limit: or(in.Limit, 300),
			PRs:   300,
			Top:   or(in.Top, 15),
			OS:    orString(in.OS, radar.OSName(runtime.GOOS)),
		})
		for i := range r.Issues {
			r.Issues[i].Issue.Body = preview(r.Issues[i].Issue.Body)
		}
		return nil, r, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "org_report",
		Description: "Compares a GitHub organization's or user's recently active public repositories by how open each is to outside contributors. Repositories with pull requests turned off, usually mirrors of private code, are marked prs_disabled.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in OrgInput) (*mcp.CallToolResult, reports.Org, error) {
		if in.Owner == "" || strings.Contains(in.Owner, "/") {
			return nil, reports.Org{}, fmt.Errorf("owner must be an organization or user name, got %q", in.Owner)
		}
		r, err := reports.BuildOrg(ctx, client, in.Owner, reports.OrgOptions{
			Repos: or(in.Repos, 10),
			Days:  or(in.Days, 90),
			Limit: or(in.Limit, 200),
		})
		return nil, r, err
	})
	return s
}

func splitRepo(repo string) (owner, name string, err error) {
	owner, name, ok := strings.Cut(strings.TrimSpace(repo), "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return "", "", fmt.Errorf("repo must look like owner/name, got %q", repo)
	}
	return owner, name, nil
}

func or(v, def int) int {
	if v <= 0 {
		return def
	}
	return v
}

func orString(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func preview(body string) string {
	r := []rune(body)
	if len(r) <= bodyPreview {
		return body
	}
	return string(r[:bodyPreview]) + "…"
}
