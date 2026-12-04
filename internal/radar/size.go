package radar

import (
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
// and otherwise guesses from the body. The bool reports whether a label set it.
func EstimateSize(is github.Issue) (Size, bool) {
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
	return guessSize(is), false
}

// guessSize uses body length as a proxy: long issues usually describe large
// changes or hard to reproduce bugs. Feature requests get bumped one size,
// since they tend to touch more code than the text suggests.
func guessSize(is github.Issue) Size {
	n := len(strings.TrimSpace(is.Body))
	var s Size
	switch {
	case n < 600:
		s = SizeS
	case n < 1800:
		s = SizeM
	case n < 4000:
		s = SizeL
	default:
		s = SizeXL
	}
	if s < SizeXL && isFeatureRequest(is) {
		s++
	}
	return s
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
