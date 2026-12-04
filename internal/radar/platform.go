package radar

import (
	"strings"

	"github.com/lathuthavarajah/osc-radar/internal/github"
)

// Platform is whether an issue can be reproduced on the contributor's machine.
type Platform int

const (
	// PlatformAny means the issue carries no platform labels.
	PlatformAny Platform = iota
	// PlatformMatch means a platform label names the contributor's os.
	PlatformMatch
	// PlatformOther means every platform label names a different os.
	PlatformOther
)

// OSName maps a runtime.GOOS value to the word repos use in labels.
func OSName(goos string) string {
	switch goos {
	case "darwin":
		return "macos"
	default:
		return goos
	}
}

// platformAliases are label spellings that mean the same os.
var platformAliases = map[string]string{
	"mac":     "macos",
	"osx":     "macos",
	"darwin":  "macos",
	"win":     "windows",
	"android": "mobile",
	"ios":     "mobile",
}

// CheckPlatform compares an issue's os:* and platform labels against os, as
// returned by OSName. A bare "mobile" label counts as a platform label too.
func CheckPlatform(is github.Issue, os string) Platform {
	found := false
	for _, l := range is.Labels {
		name := strings.ToLower(l.Name)
		p, ok := strings.CutPrefix(name, "os:")
		if !ok {
			p, ok = strings.CutPrefix(name, "platform:")
		}
		if !ok && name == "mobile" {
			p, ok = "mobile", true
		}
		if !ok {
			continue
		}
		if alias, ok := platformAliases[p]; ok {
			p = alias
		}
		if p == os {
			return PlatformMatch
		}
		found = true
	}
	if found {
		return PlatformOther
	}
	return PlatformAny
}
