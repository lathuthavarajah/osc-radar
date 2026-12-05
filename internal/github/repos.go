package github

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"
)

// Repo is the subset of a repository osc-radar uses.
type Repo struct {
	Name       string    `json:"name"`
	FullName   string    `json:"full_name"`
	Archived   bool      `json:"archived"`
	Fork       bool      `json:"fork"`
	PushedAt   time.Time `json:"pushed_at"`
	Stars      int       `json:"stargazers_count"`
	OpenIssues int       `json:"open_issues_count"`
}

// OwnerRepos returns up to limit public repositories of an org or user,
// most recently pushed first.
func (c *Client) OwnerRepos(ctx context.Context, owner string, limit int) ([]Repo, error) {
	repos, err := c.listRepos(ctx, "/orgs/"+url.PathEscape(owner)+"/repos?type=public", limit)
	var nf *NotFoundError
	if errors.As(err, &nf) {
		return c.listRepos(ctx, "/users/"+url.PathEscape(owner)+"/repos?type=owner", limit)
	}
	return repos, err
}

func (c *Client) listRepos(ctx context.Context, base string, limit int) ([]Repo, error) {
	const perPage = 100
	var repos []Repo
	for page := 1; len(repos) < limit; page++ {
		var batch []Repo
		if err := c.get(ctx, fmt.Sprintf("%s&sort=pushed&direction=desc&per_page=%d&page=%d", base, perPage, page), &batch); err != nil {
			return nil, err
		}
		repos = append(repos, batch...)
		if len(batch) < perPage {
			break
		}
	}
	if len(repos) > limit {
		repos = repos[:limit]
	}
	return repos, nil
}
