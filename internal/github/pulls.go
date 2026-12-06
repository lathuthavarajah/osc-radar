package github

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// PullRequest is the subset of a pull request osc-radar uses.
type PullRequest struct {
	Number            int        `json:"number"`
	Title             string     `json:"title"`
	User              User       `json:"user"`
	AuthorAssociation string     `json:"author_association"`
	CreatedAt         time.Time  `json:"created_at"`
	ClosedAt          *time.Time `json:"closed_at"`
	MergedAt          *time.Time `json:"merged_at"`
	// MergedBy is only filled in by PullRequest, not by list endpoints.
	MergedBy *User `json:"merged_by"`
}

// Merged reports whether the pull request was merged rather than just closed.
func (p PullRequest) Merged() bool { return p.MergedAt != nil }

// ClosedPullRequests returns up to limit closed pull requests, newest first.
func (c *Client) ClosedPullRequests(ctx context.Context, owner, repo string, limit int) ([]PullRequest, error) {
	const perPage = 100
	prs := make([]PullRequest, 0, limit)
	for page := 1; len(prs) < limit; page++ {
		q := url.Values{
			"state":     {"closed"},
			"sort":      {"created"},
			"direction": {"desc"},
			"per_page":  {strconv.Itoa(perPage)},
			"page":      {strconv.Itoa(page)},
		}
		var batch []PullRequest
		if err := c.get(ctx, fmt.Sprintf("/repos/%s/%s/pulls?%s", owner, repo, q.Encode()), &batch); err != nil {
			return nil, err
		}
		prs = append(prs, batch...)
		if len(batch) < perPage {
			break
		}
	}
	if len(prs) > limit {
		prs = prs[:limit]
	}
	return prs, nil
}

// PullRequest returns a single pull request, including who merged it.
func (c *Client) PullRequest(ctx context.Context, owner, repo string, number int) (PullRequest, error) {
	var pr PullRequest
	err := c.get(ctx, fmt.Sprintf("/repos/%s/%s/pulls/%d", owner, repo, number), &pr)
	return pr, err
}
