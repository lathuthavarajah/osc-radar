package radar

import (
	"sort"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

// ClassStats counts closed and merged pull requests for one class.
type ClassStats struct {
	Closed  int `json:"closed"`
	Merged  int `json:"merged"`
	Authors int `json:"authors"`
}

// MergeRate is merged over closed, or 0 with nothing closed.
func (s ClassStats) MergeRate() float64 {
	if s.Closed == 0 {
		return 0
	}
	return float64(s.Merged) / float64(s.Closed)
}

// Author is one outside contributor's record in the sample.
type Author struct {
	Login  string `json:"login"`
	Class  string `json:"class"`
	Closed int    `json:"closed"`
	Merged int    `json:"merged"`
}

// RepoReport summarizes how open a repo is to outside contributors.
type RepoReport struct {
	Repo    string                `json:"repo"`
	Sampled int                   `json:"sampled"`
	Classes map[string]ClassStats `json:"classes"`
	// OutsideShare is the fraction of merged human PRs written by outside authors.
	OutsideShare float64  `json:"outside_share"`
	TopOutside   []Author `json:"top_outside"`
	// PRsDisabled is set when the repo has pull requests turned off.
	PRsDisabled bool `json:"prs_disabled,omitempty"`
}

// BuildRepoReport aggregates prs using c. topN caps TopOutside.
func BuildRepoReport(repo string, prs []github.PullRequest, c *Classifier, topN int) RepoReport {
	classes := make(map[string]ClassStats, 4)
	authorsByClass := make(map[string]map[string]bool, 4)
	outside := make(map[string]*Author)

	for _, pr := range prs {
		class := c.Classify(pr)
		key := class.String()
		s := classes[key]
		s.Closed++
		if pr.Merged() {
			s.Merged++
		}
		classes[key] = s

		if authorsByClass[key] == nil {
			authorsByClass[key] = make(map[string]bool)
		}
		authorsByClass[key][pr.User.Login] = true

		if class.Outside() {
			a := outside[pr.User.Login]
			if a == nil {
				a = &Author{Login: pr.User.Login, Class: key}
				outside[pr.User.Login] = a
			}
			a.Closed++
			if pr.Merged() {
				a.Merged++
			}
		}
	}
	for key, logins := range authorsByClass {
		s := classes[key]
		s.Authors = len(logins)
		classes[key] = s
	}

	report := RepoReport{Repo: repo, Sampled: len(prs), Classes: classes}
	humanMerged := classes[Maintainer.String()].Merged + classes[Returning.String()].Merged + classes[FirstTimer.String()].Merged
	if humanMerged > 0 {
		outsideMerged := classes[Returning.String()].Merged + classes[FirstTimer.String()].Merged
		report.OutsideShare = float64(outsideMerged) / float64(humanMerged)
	}

	report.TopOutside = make([]Author, 0, len(outside))
	for _, a := range outside {
		report.TopOutside = append(report.TopOutside, *a)
	}
	sort.Slice(report.TopOutside, func(i, j int) bool {
		a, b := report.TopOutside[i], report.TopOutside[j]
		if a.Merged != b.Merged {
			return a.Merged > b.Merged
		}
		return a.Login < b.Login
	})
	if len(report.TopOutside) > topN {
		report.TopOutside = report.TopOutside[:topN]
	}
	return report
}
