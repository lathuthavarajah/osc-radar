// Package radar turns raw GitHub data into contribution signals.
package radar

import (
	"strings"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

// Class is the kind of author behind a pull request.
type Class int

const (
	Bot Class = iota
	Maintainer
	Returning
	FirstTimer
)

func (c Class) String() string {
	switch c {
	case Bot:
		return "bot"
	case Maintainer:
		return "maintainer"
	case Returning:
		return "returning"
	default:
		return "first-timer"
	}
}

// Outside reports whether the class is a human outside the project's team.
func (c Class) Outside() bool { return c == Returning || c == FirstTimer }

// StaffSignals are the ways osc-radar can tell an author works on the project
// even when GitHub's author association doesn't say so.
type StaffSignals struct {
	// Members are the owner org's public members.
	Members []string
	// Companies maps a login to its profile company field.
	Companies map[string]string
	// Mergers are logins seen merging pull requests, which takes write access.
	Mergers map[string]bool
}

// Classifier sorts pull request authors into classes for one repo owner.
type Classifier struct {
	owner     string
	members   map[string]bool
	companies map[string]string
	mergers   map[string]bool
}

// NewClassifier builds a classifier for owner from whatever staff signals
// are known so far.
func NewClassifier(owner string, s StaffSignals) *Classifier {
	m := make(map[string]bool, len(s.Members))
	for _, login := range s.Members {
		m[strings.ToLower(login)] = true
	}
	mergers := make(map[string]bool, len(s.Mergers))
	for login := range s.Mergers {
		mergers[strings.ToLower(login)] = true
	}
	return &Classifier{owner: strings.ToLower(owner), members: m, companies: s.Companies, mergers: mergers}
}

// Classify returns the author's class. Checks run in order: bot, then any
// maintainer signal, then GitHub's author association.
func (c *Classifier) Classify(pr github.PullRequest) Class {
	if IsBot(pr.User) {
		return Bot
	}
	if c.isMaintainer(pr) {
		return Maintainer
	}
	if pr.AuthorAssociation == "CONTRIBUTOR" {
		return Returning
	}
	return FirstTimer
}

// NeedsProfile reports whether the author's class depends on their profile
// company, so callers only fetch profiles that can change the answer.
func (c *Classifier) NeedsProfile(pr github.PullRequest) bool {
	return !IsBot(pr.User) && !c.isMaintainerByAssociation(pr)
}

// IsBot reports whether u is an app or bot account.
func IsBot(u github.User) bool {
	return u.Type == "Bot" || strings.HasSuffix(u.Login, "[bot]")
}

func (c *Classifier) isMaintainerByAssociation(pr github.PullRequest) bool {
	switch pr.AuthorAssociation {
	case "OWNER", "MEMBER", "COLLABORATOR":
		return true
	}
	return c.members[strings.ToLower(pr.User.Login)]
}

func (c *Classifier) isMaintainer(pr github.PullRequest) bool {
	if c.isMaintainerByAssociation(pr) || c.mergers[strings.ToLower(pr.User.Login)] {
		return true
	}
	return companyNamesOwner(c.companies[pr.User.Login], c.owner)
}

// companyNamesOwner matches "@stablyai", "stablyai" and "@stablyai, @other"
// against owner "stablyai", case-insensitively. A bare substring like
// "stablyai-fan" does not match.
func companyNamesOwner(company, owner string) bool {
	for _, field := range strings.FieldsFunc(strings.ToLower(company), func(r rune) bool {
		return r == ',' || r == ' ' || r == '/' || r == '|'
	}) {
		if strings.TrimPrefix(field, "@") == owner {
			return true
		}
	}
	return false
}
