package github

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// Label is a GitHub issue label.
type Label struct {
	Name string `json:"name"`
}

// Issue is the subset of an issue osc-radar uses.
type Issue struct {
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	HTMLURL   string    `json:"html_url"`
	User      User      `json:"user"`
	Labels    []Label   `json:"labels"`
	Assignees []User    `json:"assignees"`
	Comments  int       `json:"comments"`
	CreatedAt time.Time `json:"created_at"`
	// PullRequest is set when the item is a pull request; the issues
	// endpoint returns both.
	PullRequest *struct{} `json:"pull_request"`
}

// OpenIssues returns up to limit open issues, newest first, excluding pull requests.
func (c *Client) OpenIssues(ctx context.Context, owner, repo string, limit int) ([]Issue, error) {
	const perPage = 100
	issues := make([]Issue, 0, limit)
	for page := 1; len(issues) < limit; page++ {
		q := url.Values{
			"state":     {"open"},
			"sort":      {"created"},
			"direction": {"desc"},
			"per_page":  {strconv.Itoa(perPage)},
			"page":      {strconv.Itoa(page)},
		}
		var batch []Issue
		if err := c.get(ctx, fmt.Sprintf("/repos/%s/%s/issues?%s", owner, repo, q.Encode()), &batch); err != nil {
			return nil, err
		}
		for _, is := range batch {
			if is.PullRequest == nil {
				issues = append(issues, is)
			}
		}
		if len(batch) < perPage {
			break
		}
	}
	if len(issues) > limit {
		issues = issues[:limit]
	}
	return issues, nil
}
