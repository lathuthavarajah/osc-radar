package radar

import (
	"slices"
	"strings"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

// Size is a rough estimate of how much work an issue is.
type Size int

const (
	SizeUnknown Size = iota
	SizeXS
	SizeS
	SizeM
	SizeL
	SizeXL
)

var sizeNames = [...]string{"?", "xs", "s", "m", "l", "xl"}

func (s Size) String() string { return sizeNames[s] }

// EstimateSize returns the size from a size/* label when the repo uses them,
// and otherwise guesses from the body length relative to medianBody, the
// median body length of the repo's issues. The bool reports whether a label
// set it.
func EstimateSize(is github.Issue, medianBody int) (Size, bool) {
	for _, l := range is.Labels {
		name, ok := strings.CutPrefix(strings.ToLower(l.Name), "size/")
		if !ok {
			continue
		}
		for s := SizeXS; s <= SizeXL; s++ {
			if name == s.String() {
				return s, true
			}
		}
	}
	return guessSize(is, medianBody), false
}

// guessSize uses body length as a proxy: long issues usually describe large
// changes or hard to reproduce bugs. Repos write issues very differently, so
// length is compared to the repo's own median rather than fixed cutoffs.
// Feature requests get bumped one size, since they tend to touch more code
// than the text suggests.
func guessSize(is github.Issue, medianBody int) Size {
	ratio := float64(len(strings.TrimSpace(is.Body))) / float64(max(medianBody, 1))
	var s Size
	switch {
	case ratio < 0.4:
		s = SizeXS
	case ratio < 0.75:
		s = SizeS
	case ratio < 1.35:
		s = SizeM
	case ratio < 2:
		s = SizeL
	default:
		s = SizeXL
	}
	if s < SizeXL && isFeatureRequest(is) {
		s++
	}
	return s
}

// MedianBodyLength returns the median trimmed body length of issues.
func MedianBodyLength(issues []github.Issue) int {
	if len(issues) == 0 {
		return 0
	}
	lengths := make([]int, len(issues))
	for i, is := range issues {
		lengths[i] = len(strings.TrimSpace(is.Body))
	}
	slices.Sort(lengths)
	return lengths[len(lengths)/2]
}

func isFeatureRequest(is github.Issue) bool {
	title := strings.ToLower(is.Title)
	if strings.HasPrefix(title, "[feature") || strings.HasPrefix(title, "feature request") {
		return true
	}
	for _, l := range is.Labels {
		switch strings.ToLower(l.Name) {
		case "enhancement", "feature", "feature request":
			return true
		}
	}
	return false
}
