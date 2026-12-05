package radar

import (
	"testing"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

func TestSummarizeOrgOrder(t *testing.T) {
	report := func(name string, maintainerMerged, returningMerged int, share float64) RepoReport {
		return RepoReport{Repo: name, OutsideShare: share, Classes: map[string]ClassStats{
			Maintainer.String(): {Merged: maintainerMerged},
			Returning.String():  {Merged: returningMerged},
		}}
	}
	reports := []RepoReport{
		{Repo: "mirror", PRsDisabled: true},
		report("closed", 50, 0, 0),
		report("open", 10, 10, 0.5),
		report("idle", 0, 0, 0),
		report("busier-closed", 90, 0, 0),
	}
	rows := SummarizeOrg(make([]github.Repo, len(reports)), reports)

	// Most open first; among equal shares the busier repo; repos with no
	// merged human PRs, including disabled ones, last in input order.
	want := []string{"open", "busier-closed", "closed", "mirror", "idle"}
	for i, row := range rows {
		if row.Repo != want[i] {
			var got []string
			for _, r := range rows {
				got = append(got, r.Repo)
			}
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}
