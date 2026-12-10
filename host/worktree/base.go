package worktree

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// FreshBaseTimeout bounds the fail-soft remote fetch performed by
// ResolveFreshBase so an unreachable or slow remote never blocks episode start.
const FreshBaseTimeout = 5 * time.Second

// BaseResolution describes the resolved start-point commit for a new episode
// worktree branched from a base branch.
type BaseResolution struct {
	// SHA is the 40-hex commit SHA to branch from.
	SHA string
	// Ref is the git ref that supplied SHA ("refs/remotes/<remote>/<base>" or "refs/heads/<base>").
	Ref string
	// FromRemote is true when SHA came from refs/remotes/<remote>/<base>
	// because it was strictly ahead of refs/heads/<base>.
	FromRemote bool
	// Fetched is true when `git fetch <remote> <base>` succeeded.
	Fetched bool
}

// ResolveFreshBase resolves the freshest commit to branch a new worktree from
// for base in repo, without touching repo's working tree or local branch refs.
//
// It performs a read-only, fail-soft `git fetch` of base from remote (default
// "origin") into refs/remotes/<remote>/<base> under a bounded timeout derived
// from ctx. If remote is absent or unreachable, it falls back gracefully to
// any already-fetched remote tracking ref or to local refs/heads/<base>.
//
// Deterministic fast-forward start-point rule:
//   - If refs/heads/<base> is a strict ancestor of refs/remotes/<remote>/<base>
//     (`git merge-base --is-ancestor`), ResolveFreshBase returns the remote SHA.
//   - If local refs/heads/<base> is equal to, ahead of, or diverged from
//     refs/remotes/<remote>/<base>, ResolveFreshBase preserves local
//     refs/heads/<base> so unpushed local commits are never silently dropped.
func ResolveFreshBase(ctx context.Context, git, repo, remote, base string) (BaseResolution, error) {
	if base == "" || strings.HasPrefix(base, "-") {
		return BaseResolution{}, fmt.Errorf("worktree: invalid base branch %q", base)
	}
	localRef := "refs/heads/" + base
	if _, err := Output(ctx, git, []string{"-C", repo, "check-ref-format", localRef}); err != nil {
		return BaseResolution{}, fmt.Errorf("worktree: invalid base branch %q: %w", base, err)
	}
	localOut, err := Output(ctx, git, []string{"-C", repo, "rev-parse", "--verify", localRef + "^{commit}"})
	if err != nil {
		return BaseResolution{}, fmt.Errorf("worktree: base branch %q is not a commit in %s: %w", base, repo, err)
	}
	localSHA := strings.TrimSpace(localOut)
	res := BaseResolution{SHA: localSHA, Ref: localRef}

	if remote == "" {
		remote = "origin"
	}
	if strings.HasPrefix(remote, "-") || strings.ContainsAny(remote, " \t\r\n:") {
		return res, nil
	}

	remotesOut, err := Output(ctx, git, []string{"-C", repo, "remote"})
	if err != nil {
		return res, nil
	}
	hasRemote := false
	for line := range strings.SplitSeq(remotesOut, "\n") {
		if strings.TrimSpace(line) == remote {
			hasRemote = true
			break
		}
	}
	if !hasRemote {
		return res, nil
	}

	remoteRef := "refs/remotes/" + remote + "/" + base
	fetchCtx, cancel := context.WithTimeout(ctx, FreshBaseTimeout)
	defer cancel()
	if _, err := Output(fetchCtx, git, []string{
		"-C", repo,
		"-c", "credential.interactive=never",
		"-c", "core.hooksPath=/dev/null",
		"fetch", "--no-tags", "--quiet",
		remote, "+" + localRef + ":" + remoteRef,
	}); err == nil {
		res.Fetched = true
	}

	remoteOut, err := Output(ctx, git, []string{"-C", repo, "rev-parse", "--verify", remoteRef + "^{commit}"})
	if err != nil {
		return res, nil
	}
	remoteSHA := strings.TrimSpace(remoteOut)
	if remoteSHA == "" || remoteSHA == localSHA {
		return res, nil
	}

	// Only advance the start point when local base is an ancestor of remote base,
	// so unpushed local commits (ahead or diverged) are never dropped.
	if _, err := Output(ctx, git, []string{"-C", repo, "merge-base", "--is-ancestor", localSHA, remoteSHA}); err != nil {
		return res, nil
	}

	res.SHA = remoteSHA
	res.Ref = remoteRef
	res.FromRemote = true
	return res, nil
}
