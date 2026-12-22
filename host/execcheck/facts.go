package execcheck

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/worktree"
)

type Inputs struct{ PresetsDir, Home, StateDir, WorkspaceRoot string }
type fact struct {
	command, preset, path                                               string
	known, absolute, underHome, covered, inBaseTree, inCheckout, linked bool
}

func within(path, root string) bool {
	if root == "" {
		return false
	}
	path, root = filepath.Clean(path), filepath.Clean(root)
	if runtime.GOOS == "darwin" {
		path, root = strings.ToLower(path), strings.ToLower(root)
	}
	return path == root || strings.HasPrefix(path, strings.TrimSuffix(root, "/")+"/")
}

// DisplayPath shortens HOME spellings using the same containment as the scan.
func DisplayPath(path, home string) string {
	if !filepath.IsAbs(path) {
		return path
	}
	real, _ := filepath.EvalSymlinks(home)
	for _, root := range []string{home, real} {
		if within(path, root) {
			// Count components so case-folding cannot change the byte offset.
			suffix := strings.Split(filepath.Clean(path), "/")[strings.Count(strings.TrimSuffix(filepath.Clean(root), "/"), "/")+1:]
			if len(suffix) == 0 || suffix[0] == "" {
				return "~"
			}
			return "~/" + strings.Join(suffix, "/")
		}
	}
	return path
}

func withinAny(path string, roots []string) bool {
	return slices.ContainsFunc(roots, func(root string) bool {
		real, err := filepath.EvalSymlinks(root)
		return within(path, root) || (err == nil && within(path, real))
	})
}

func absoluteFact(path string, roots []string, in Inputs) fact {
	f := fact{path: path, absolute: true, covered: true}
	home, err := filepath.EvalSymlinks(in.Home)
	if in.Home == "" || err != nil {
		return f
	}
	hops, err := PathHops(path)
	if err != nil && !os.IsNotExist(err) {
		return f
	}
	for _, hop := range hops {
		if withinAny(hop, []string{in.StateDir, in.WorkspaceRoot}) {
			return f
		}
		if within(hop, in.Home) || within(hop, home) {
			f.underHome = true
			if f.covered && !withinAny(hop, roots) {
				f.path, f.covered = hop, false
			}
		}
	}
	f.known = true
	return f
}

func fillTree(ctx context.Context, repo, base string, rows []*fact) error {
	var paths []string
	for _, row := range rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		paths = append(paths, row.path)
	}
	if len(paths) == 0 {
		return ctx.Err()
	}
	slices.Sort(paths)
	paths = slices.Compact(paths)
	bounded := ctx
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining <= 10*time.Millisecond {
			return context.DeadlineExceeded
		}
		bounded = worktree.WithCommandTimeout(ctx, remaining*9/10)
	}
	out, err := worktree.Output(bounded, "git", append([]string{"--no-lazy-fetch", "--literal-pathspecs", "-C", repo, "ls-tree", "-t", "-z", "--name-only", "refs/heads/" + base, "--"}, paths...))
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return err
	}
	if err != nil {
		return ctx.Err()
	}
	tree := strings.Split(out, "\x00")
	for _, row := range rows {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		_, err := os.Lstat(filepath.Join(repo, row.path))
		if ctx.Err() != nil {
			return ctx.Err()
		}
		row.known = err == nil || os.IsNotExist(err)
		row.inCheckout = err == nil
		row.inBaseTree = slices.Contains(tree, row.path)
	}
	return ctx.Err()
}
