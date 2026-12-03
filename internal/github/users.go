package github

import (
	"context"
	"errors"
	"fmt"
	"net/url"
)

// User is the subset of a GitHub account osc-radar uses.
type User struct {
	Login   string `json:"login"`
	Type    string `json:"type"`
	Company string `json:"company"`
	Bio     string `json:"bio"`
}

// User returns a single account's profile.
func (c *Client) User(ctx context.Context, login string) (User, error) {
	var u User
	err := c.get(ctx, "/users/"+url.PathEscape(login), &u)
	return u, err
}

// PublicMembers returns the logins of an organization's public members. It
// returns an empty slice when owner is a user account rather than an org.
func (c *Client) PublicMembers(ctx context.Context, org string) ([]string, error) {
	const perPage = 100
	var logins []string
	for page := 1; ; page++ {
		var batch []User
		err := c.get(ctx, fmt.Sprintf("/orgs/%s/public_members?per_page=%d&page=%d", url.PathEscape(org), perPage, page), &batch)
		var nf *NotFoundError
		if errors.As(err, &nf) {
			return logins, nil
		}
		if err != nil {
			return nil, err
		}
		for _, u := range batch {
			logins = append(logins, u.Login)
		}
		if len(batch) < perPage {
			return logins, nil
		}
	}
}
