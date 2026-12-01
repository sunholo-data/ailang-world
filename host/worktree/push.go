package worktree

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sunholo-data/ailang-world/host/childenv"
)

// ErrPushRejected means Git reported a definitive refusal of the specified ref.
var ErrPushRejected = errors.New("worktree: git rejected the push")

type pushRefKey struct{}
type pushRef struct{ sha, branch string }

// Git's non-porcelain report emits the ref status on stderr. Match only the
// local status record for this exact refspec. Remote hook messages are prefixed
// with "remote:" and cannot supply the client status record.
func (r pushRef) rejected(stderr string) bool {
	ref := r.sha + " -> " + r.branch
	for line := range strings.SplitSeq(stderr, "\n") {
		if status, ok := strings.CutPrefix(line, " ! [rejected] "); ok &&
			strings.TrimLeft(status, " ") == ref+" (non-fast-forward)" {
			return true
		}
		if status, ok := strings.CutPrefix(line, " ! [remote rejected] "); ok &&
			strings.TrimLeft(status, " ") == ref+" (pre-receive hook declined)" {
			return true
		}
	}
	return false
}

// Push sends exactly sha to branch without force, through the bounded git site.
func Push(ctx context.Context, git, dir, remote, sha, branch string) error {
	return push(ctx, git, nil, dir, remote, sha, branch)
}

// PushIsolated is Push through RunIsolated's scrubbed environment, with config (leading -c
// options, the operator runner's credential boundary) before the push: the same validation,
// argv and non-force refspec.
func PushIsolated(ctx context.Context, git string, config, env []string, dir, remote, sha, branch string) error {
	ctx = context.WithValue(ctx, pushRefKey{}, pushRef{sha: sha, branch: branch})
	return push(context.WithValue(ctx, isolatedGitEnvKey{}, isolatedGitInput{env: childenv.Scrubbed(env)}), git, config, dir, remote, sha, branch)
}

func push(ctx context.Context, git string, config []string, dir, remote, sha, branch string) error {
	if remote == "" || strings.HasPrefix(remote, "-") || !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(sha) ||
		branch == "" || strings.ContainsAny(branch, " :+~^?*[\\\r\n") || strings.HasPrefix(branch, "-") {
		return fmt.Errorf("worktree: invalid push destination")
	}
	return runGit(ctx, git, append(slices.Clone(config), "-C", dir, "-c", "core.hooksPath=/dev/null", "push", remote, sha+":refs/heads/"+branch), nil)
}
