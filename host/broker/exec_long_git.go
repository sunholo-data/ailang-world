package broker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// A linked worktree's .git file resolves outside the snapshot. Only the
// broker's probes get an explicit git directory. The child keeps its fence.
type snapshotGitBase struct {
	common, sha string
}

func captureSnapshotGitBase(ctx context.Context, root string) (snapshotGitBase, error) {
	info, err := os.Lstat(filepath.Join(root, ".git"))
	if errors.Is(err, os.ErrNotExist) || (err == nil && !info.Mode().IsRegular()) {
		return snapshotGitBase{}, nil
	}
	if err != nil {
		return snapshotGitBase{}, err
	}
	git, err := worktreeGit()
	if err != nil {
		return snapshotGitBase{}, err
	}
	dirs, err := runWorktreeGit(ctx, git, root, "rev-parse", "--path-format=absolute", "--absolute-git-dir", "--git-common-dir")
	if err != nil {
		return snapshotGitBase{}, err
	}
	lines := strings.Split(strings.TrimSuffix(string(dirs), "\n"), "\n")
	if len(lines) != 2 || !filepath.IsAbs(lines[0]) || !filepath.IsAbs(lines[1]) {
		return snapshotGitBase{}, fmt.Errorf("git returned invalid worktree directories: %q", dirs)
	}
	out, err := runWorktreeGit(ctx, git, root, "rev-parse", "--verify", "HEAD")
	sha := strings.TrimSpace(string(out))
	if err != nil {
		if code, exited := handlerExitStatus(err); !exited || code != 128 {
			return snapshotGitBase{}, err
		}
		ref, refErr := runWorktreeGit(ctx, git, root, "symbolic-ref", "-q", "HEAD")
		if refErr != nil || !strings.HasPrefix(string(ref), "refs/heads/") {
			return snapshotGitBase{}, err
		}
		sha = ""
	} else if !protectedBaseHash.MatchString(sha) {
		return snapshotGitBase{}, fmt.Errorf("git returned invalid HEAD: %q", sha)
	}
	return snapshotGitBase{common: lines[1], sha: sha}, nil
}

func (b snapshotGitBase) init(ctx context.Context, scope gitScope) error {
	if err := os.MkdirAll(filepath.Dir(scope.gitDir), 0o700); err != nil {
		return err
	}
	if err := os.Mkdir(scope.gitDir, 0o700); err != nil {
		return err
	}
	head := b.sha
	if head == "" {
		head = "ref: refs/world-exec/unborn"
	}
	if err := os.WriteFile(filepath.Join(scope.gitDir, "commondir"), []byte(b.common+"\n"), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(scope.gitDir, "HEAD"), []byte(head+"\n"), 0o600); err != nil {
		return err
	}
	if b.sha == "" {
		return nil
	}
	git, err := worktreeGit()
	if err != nil {
		return err
	}
	_, err = runWorktreeGit(scope.withContext(ctx), git, scope.root, "read-tree", b.sha)
	return err
}
