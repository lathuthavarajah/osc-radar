package github

import (
	"context"
	"os"
	"os/exec"
	"strings"
)

// ResolveToken returns GITHUB_TOKEN, then GH_TOKEN, then the token of the
// logged-in gh CLI. It returns "" when none is available.
func ResolveToken(ctx context.Context) string {
	for _, key := range []string{"GITHUB_TOKEN", "GH_TOKEN"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
	}
	out, err := exec.CommandContext(ctx, "gh", "auth", "token").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
