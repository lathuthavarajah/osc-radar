package radar

import (
	"context"
	"errors"
	"sync"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

const fetchWorkers = 8

// FetchCompanies returns the profile company of every author whose class
// depends on it. The first error, such as an exhausted rate limit, stops
// remaining fetches and is returned.
func FetchCompanies(ctx context.Context, client *github.Client, c *Classifier, prs []github.PullRequest) (map[string]string, error) {
	seen := make(map[string]bool)
	var logins []string
	for _, pr := range prs {
		if c.NeedsProfile(pr) && !seen[pr.User.Login] {
			seen[pr.User.Login] = true
			logins = append(logins, pr.User.Login)
		}
	}

	var mu sync.Mutex
	companies := make(map[string]string, len(logins))
	err := forEach(ctx, fetchWorkers, logins, func(ctx context.Context, login string) error {
		u, err := client.User(ctx, login)
		var nf *github.NotFoundError
		if errors.As(err, &nf) {
			return nil // deleted account; it can't be staff anyway
		}
		if err != nil {
			return err
		}
		mu.Lock()
		companies[login] = u.Company
		mu.Unlock()
		return nil
	})
	return companies, err
}
