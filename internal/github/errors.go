package github

import (
	"fmt"
	"time"
)

// RateLimitError reports an exhausted GitHub rate limit.
type RateLimitError struct {
	Reset time.Time
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("github rate limit exhausted; resets at %s", e.Reset.Local().Format(time.Kitchen))
}

// NotFoundError reports a 404, which GitHub also returns for private
// resources the token can't see.
type NotFoundError struct {
	Path string
}

func (e *NotFoundError) Error() string { return "github: not found: " + e.Path }
