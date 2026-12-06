package github

import (
	"context"
	"fmt"
	"time"
)

// TimelineEvent is the subset of an issue timeline event osc-radar uses.
type TimelineEvent struct {
	Event     string    `json:"event"`
	CreatedAt time.Time `json:"created_at"`
	// User and Body are set on commented events.
	User *User  `json:"user"`
	Body string `json:"body"`
	// Source is set on cross-referenced events.
	Source *struct {
		Issue *struct {
			Number      int    `json:"number"`
			State       string `json:"state"`
			HTMLURL     string `json:"html_url"`
			PullRequest *struct {
				MergedAt *time.Time `json:"merged_at"`
			} `json:"pull_request"`
		} `json:"issue"`
	} `json:"source"`
}

// IssueTimeline returns every event on an issue's timeline, oldest first.
func (c *Client) IssueTimeline(ctx context.Context, owner, repo string, number int) ([]TimelineEvent, error) {
	const perPage = 100
	var events []TimelineEvent
	for page := 1; ; page++ {
		var batch []TimelineEvent
		path := fmt.Sprintf("/repos/%s/%s/issues/%d/timeline?per_page=%d&page=%d", owner, repo, number, perPage, page)
		if err := c.get(ctx, path, &batch); err != nil {
			return nil, err
		}
		events = append(events, batch...)
		if len(batch) < perPage {
			return events, nil
		}
	}
}
