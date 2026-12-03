package radar

import (
	"context"
	"sync"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

const profileWorkers = 8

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

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		mu        sync.Mutex
		companies = make(map[string]string, len(logins))
		firstErr  error
		wg        sync.WaitGroup
		jobs      = make(chan string)
	)
	for range profileWorkers {
		wg.Go(func() {
			for login := range jobs {
				u, err := client.User(ctx, login)
				mu.Lock()
				if err != nil {
					if firstErr == nil {
						firstErr = err
						cancel()
					}
				} else {
					companies[login] = u.Company
				}
				mu.Unlock()
			}
		})
	}
	for _, login := range logins {
		select {
		case jobs <- login:
		case <-ctx.Done():
		}
	}
	close(jobs)
	wg.Wait()
	return companies, firstErr
}
