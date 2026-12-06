package radar

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const baseScore = 10

// ScoreInput is the context an issue is scored against.
type ScoreInput struct {
	OS         string            // from OSName
	SelfFixers map[string]string // from SelfFixers
	MedianBody int               // from MedianBodyLength, over all open issues sampled
	Now        time.Time
}

// Ranked is a candidate with its score and the reasons behind it.
type Ranked struct {
	Candidate
	Score   int      `json:"score"`
	Size    string   `json:"size"`
	Reasons []string `json:"reasons"`
}

// Score rates how good a pick an unclaimed issue is for an outside
// contributor. Every adjustment is recorded as a reason like "+2 small".
func Score(c Candidate, in ScoreInput) Ranked {
	r := Ranked{Candidate: c, Score: baseScore, Reasons: []string{}}
	add := func(delta int, why string) {
		r.Score += delta
		r.Reasons = append(r.Reasons, fmt.Sprintf("%+d %s", delta, why))
	}

	size, labeled := EstimateSize(c.Issue, in.MedianBody)
	r.Size = size.String()
	source := "guessed from length"
	if labeled {
		source = "labeled"
	}
	switch size {
	case SizeXS:
		add(+3, "extra small ("+source+")")
	case SizeS:
		add(+2, "small ("+source+")")
	case SizeL:
		add(-2, "large ("+source+")")
	case SizeXL:
		add(-4, "extra large ("+source+")")
	}

	switch CheckPlatform(c.Issue, in.OS) {
	case PlatformMatch:
		add(+1, "reproducible on "+in.OS)
	case PlatformOther:
		add(-4, "needs another platform")
	}

	if why, ok := in.SelfFixers[strings.ToLower(c.Issue.User.Login)]; ok {
		add(-3, "opened by a "+why+" who usually fixes it")
	}

	for _, l := range c.Issue.Labels {
		switch strings.ToLower(l.Name) {
		case "good first issue", "good-first-issue", "help wanted", "help-wanted":
			add(+2, l.Name)
		case "question", "duplicate", "invalid", "wontfix", "waiting-user-response",
			"pending-user-response", "pending_repro", "needs-repro", "needs triage":
			add(-3, l.Name)
		}
	}

	if n := len(c.Abandoned); n > 0 {
		why := "abandoned pr"
		if n > 1 {
			why += "s"
		}
		add(-1, fmt.Sprintf("%d %s", n, why))
	}
	if c.Issue.Comments > 8 {
		add(-1, "long discussion")
	}
	if o := c.Offer; o != nil {
		days := int(in.Now.Sub(o.At).Hours() / 24)
		if days < offerFreshDays {
			add(-4, fmt.Sprintf("@%s offered to work on it %s", o.Login, daysAgo(days)))
		} else {
			add(-1, fmt.Sprintf("@%s offered to work on it %s, no pr since", o.Login, daysAgo(days)))
		}
	}

	switch age := in.Now.Sub(c.Issue.CreatedAt); {
	case age < 2*time.Hour:
		add(-1, "just opened, may still be triaged")
	case age > 365*24*time.Hour:
		add(-2, "over a year old")
	case age > 90*24*time.Hour:
		add(-1, "over 90 days old")
	}
	return r
}

// Rank scores candidates and sorts them best first, newest first on ties.
func Rank(candidates []Candidate, in ScoreInput) []Ranked {
	out := make([]Ranked, len(candidates))
	for i, c := range candidates {
		out[i] = Score(c, in)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Issue.CreatedAt.After(out[j].Issue.CreatedAt)
	})
	return out
}

// offerFreshDays is how long an offer to work on an issue is assumed to be
// live. After that with no linked PR, the offer has usually been dropped.
const offerFreshDays = 30

func daysAgo(days int) string {
	switch days {
	case 0:
		return "today"
	case 1:
		return "yesterday"
	}
	return fmt.Sprintf("%d days ago", days)
}
