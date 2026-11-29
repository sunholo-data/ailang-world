package worktree

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sunholo-data/ailang-world/host/childenv"
)

// Push sends exactly sha to branch without force, through the bounded git site.
func Push(ctx context.Context, git, dir, remote, sha, branch string) error {
	return push(ctx, git, nil, dir, remote, sha, branch)
}

// PushIsolated is Push through RunIsolated's scrubbed environment, with config (leading -c
// options, the operator runner's credential boundary) before the push: the same validation,
// argv and non-force refspec.
func PushIsolated(ctx context.Context, git string, config, env []string, dir, remote, sha, branch string) error {
	return push(context.WithValue(ctx, isolatedGitEnvKey{}, isolatedGitInput{env: childenv.Scrubbed(env)}), git, config, dir, remote, sha, branch)
}

func push(ctx context.Context, git string, config []string, dir, remote, sha, branch string) error {
	if remote == "" || strings.HasPrefix(remote, "-") || !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(sha) ||
		branch == "" || strings.ContainsAny(branch, " :+~^?*[\\\r\n") || strings.HasPrefix(branch, "-") {
		return fmt.Errorf("worktree: invalid push destination")
	}
	return runGit(ctx, git, append(slices.Clone(config), "-C", dir, "-c", "core.hooksPath=/dev/null", "push", remote, sha+":refs/heads/"+branch), nil)
}
