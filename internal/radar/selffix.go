package radar

import (
	"strings"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

// selfFixMinMerged is how many merged PRs an outside author needs in the
// sample before their own issues are assumed to be on their own to-do list.
const selfFixMinMerged = 3

// SelfFixers returns the authors likely to fix the issues they open: the
// project's maintainers, and outside contributors who land PRs regularly.
// Keys are lowercased logins; values say why.
func SelfFixers(prs []github.PullRequest, c *Classifier) map[string]string {
	merged := make(map[string]int)
	out := make(map[string]string)
	for _, pr := range prs {
		login := strings.ToLower(pr.User.Login)
		switch c.Classify(pr) {
		case Maintainer:
			out[login] = "maintainer"
		case Returning, FirstTimer:
			if pr.Merged() {
				merged[login]++
			}
		}
	}
	for login, n := range merged {
		if n >= selfFixMinMerged {
			if _, ok := out[login]; !ok {
				out[login] = "regular contributor"
			}
		}
	}
	return out
}
