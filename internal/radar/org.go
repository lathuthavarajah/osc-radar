package radar

import (
	"sort"
	"time"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

// ActiveRepos keeps repos that aren't archived or forks and were pushed to
// after since, in input order, up to max.
func ActiveRepos(repos []github.Repo, since time.Time, max int) []github.Repo {
	var out []github.Repo
	for _, r := range repos {
		if r.Archived || r.Fork || r.PushedAt.Before(since) {
			continue
		}
		out = append(out, r)
		if len(out) == max {
			break
		}
	}
	return out
}

// OrgRow is one repo's line in an org summary.
type OrgRow struct {
	Repo  string `json:"repo"`
	Stars int    `json:"stars"`
	// HumanMerged is merged PRs by maintainers and outside authors; bots are
	// left out.
	HumanMerged      int     `json:"human_merged"`
	OutsideShare     float64 `json:"outside_share"`
	ReturningMerged  int     `json:"returning_merged"`
	FirstTimerMerged int     `json:"first_timer_merged"`
	FirstTimerClosed int     `json:"first_timer_closed"`
	// PRsDisabled is set when the repo doesn't accept pull requests at all,
	// usually a mirror of a private repo.
	PRsDisabled bool `json:"prs_disabled,omitempty"`
}

// SummarizeOrg turns repo reports into rows, most open to outsiders first.
// Repos with no merged human PRs in the sample sort last, since their share
// says nothing.
func SummarizeOrg(repos []github.Repo, reports []RepoReport) []OrgRow {
	rows := make([]OrgRow, len(reports))
	for i, rep := range reports {
		ret := rep.Classes[Returning.String()]
		ft := rep.Classes[FirstTimer.String()]
		rows[i] = OrgRow{
			Repo:             rep.Repo,
			Stars:            repos[i].Stars,
			HumanMerged:      rep.Classes[Maintainer.String()].Merged + ret.Merged + ft.Merged,
			OutsideShare:     rep.OutsideShare,
			ReturningMerged:  ret.Merged,
			FirstTimerMerged: ft.Merged,
			FirstTimerClosed: ft.Closed,
			PRsDisabled:      rep.PRsDisabled,
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if (a.HumanMerged == 0) != (b.HumanMerged == 0) {
			return b.HumanMerged == 0
		}
		if a.OutsideShare != b.OutsideShare {
			return a.OutsideShare > b.OutsideShare
		}
		return a.HumanMerged > b.HumanMerged
	})
	return rows
}
