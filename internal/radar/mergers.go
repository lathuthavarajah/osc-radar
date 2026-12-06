package radar

import (
	"context"
	"sync"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

// mergeChecksPerAuthor caps how many of one author's merged PRs are opened
// to see who merged them. Staff usually merge their own work, so a few
// recent PRs are enough to catch them.
const mergeChecksPerAuthor = 3

// FetchMergers returns everyone seen merging the recent merged PRs of
// authors c currently counts as outside contributors. Merging takes write
// access, so these are staff whatever their profile says. List endpoints
// don't include merged_by, so this costs one request per PR checked. On an
// error, such as an exhausted rate limit, the mergers found so far are
// returned with it.
func FetchMergers(ctx context.Context, client *github.Client, owner, repo string, c *Classifier, prs []github.PullRequest) (map[string]bool, error) {
	perAuthor := make(map[string]int)
	var check []int
	for _, pr := range prs {
		if !pr.Merged() || !c.Classify(pr).Outside() || perAuthor[pr.User.Login] >= mergeChecksPerAuthor {
			continue
		}
		perAuthor[pr.User.Login]++
		check = append(check, pr.Number)
	}

	var mu sync.Mutex
	mergers := make(map[string]bool)
	err := forEach(ctx, fetchWorkers, check, func(ctx context.Context, number int) error {
		pr, err := client.PullRequest(ctx, owner, repo, number)
		if err != nil {
			return err
		}
		if pr.MergedBy != nil && !IsBot(*pr.MergedBy) {
			mu.Lock()
			mergers[pr.MergedBy.Login] = true
			mu.Unlock()
		}
		return nil
	})
	return mergers, err
}
