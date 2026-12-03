package broker

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const WorktreeDiffDefaultMaxChars = defaultReadMaxChars

var (
	ErrWorktreeDiffBadBase     = errors.New("BadEpisodeBaseRefusal")
	ErrWorktreeDiffBadPath     = errors.New("InvalidWorkspacePath")
	ErrWorktreeDiffFilter      = errors.New(WorktreeFilterRefused)
	ErrWorktreeDiffPatchCap    = errors.New("WorkspacePatchOverCap")
	ErrWorktreeDiffUntracked   = errors.New("UntrackedPatchUnavailable")
	ErrWorktreeDiffMissing     = errors.New("PathNotInBaseOrWorktreeRefusal")
	ErrWorktreeDiffUnavailable = errors.New("WorkspaceDiffUnavailable")
)

type WorktreeDiffCaps struct {
	MaxChars int
}

type WorktreeDiffChange struct {
	Path      string `json:"path"`
	Status    string `json:"status"`
	Untracked bool   `json:"untracked"`
}

type WorktreeDiffList struct {
	Changes   []WorktreeDiffChange `json:"changes"`
	Total     int                  `json:"total"`
	Truncated bool                 `json:"truncated"`
}

type WorktreeDiffResult struct {
	Basis string `json:"basis"`
	*WorktreeDiffList
	Path  string  `json:"path,omitempty"`
	Patch *string `json:"patch,omitempty"`
}

var worktreeBaseHex = regexp.MustCompile(`^[0-9a-f]{40}$`)

func worktreeDiffBaseOK(s string) bool {
	return worktreeDiffBaseShapeOK(s) && worktreeBaseHex.MatchString(s)
}

func worktreeDiffBaseShapeOK(s string) bool { return len(s) == 40 && !strings.HasPrefix(s, "-") }

func worktreeDiffPathOK(p string) bool {
	return execPathOk(p) && filepath.IsLocal(p) && filepath.Clean(p) != "." && !strings.ContainsRune(p, 0)
}

func worktreeDiffMaxCharsOK(n int) bool    { return n >= 1000 && n <= 200000 }
func worktreeDiffChangeCountOK(n int) bool { return n >= 0 && n <= WorktreeDeltaMaxChanges }

// WorktreeDiff compares the recorded commit with the index and worktree.
// A nil path requests the list. A present path requests exactly one patch.
func WorktreeDiff(ctx context.Context, root, baseSHA string, path *string, caps WorktreeDiffCaps) (WorktreeDiffResult, error) {
	if !worktreeDiffBaseOK(baseSHA) {
		return WorktreeDiffResult{}, ErrWorktreeDiffBadBase
	}
	if path != nil && !worktreeDiffPathOK(*path) {
		return WorktreeDiffResult{}, ErrWorktreeDiffBadPath
	}
	if !worktreeDiffMaxCharsOK(caps.MaxChars) {
		return WorktreeDiffResult{}, ErrWorktreeDiffPatchCap
	}
	git, err := worktreeGit()
	if err != nil {
		return WorktreeDiffResult{}, ErrWorktreeDiffUnavailable
	}
	prefix, err := runWorktreeGit(ctx, git, root, "rev-parse", "--show-prefix")
	if err != nil || len(strings.TrimSpace(string(prefix))) != 0 {
		return WorktreeDiffResult{}, ErrWorktreeDiffUnavailable
	}
	filters, err := configuredGitFilters(ctx, git, root)
	if err != nil {
		return WorktreeDiffResult{}, ErrWorktreeDiffUnavailable
	}
	if len(filters) != 0 {
		return WorktreeDiffResult{}, ErrWorktreeDiffFilter
	}

	// -- terminates option parsing. Literal pathspecs also disable Git's
	// glob and magic syntax for a request that names exactly one path.
	diff := []string{"diff", "--no-ext-diff", "--no-textconv", "--no-renames", "--no-color"}
	if path != nil {
		return worktreeDiffPatch(ctx, git, root, baseSHA, filepath.ToSlash(filepath.Clean(*path)), append([]string{"--literal-pathspecs"}, diff...), caps.MaxChars)
	}
	names, err := runWorktreeGit(ctx, git, root, append(diff, "--name-status", "-z", baseSHA, "--")...)
	if err != nil {
		return WorktreeDiffResult{}, ErrWorktreeDiffUnavailable
	}
	untracked, err := runWorktreeGit(ctx, git, root, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return WorktreeDiffResult{}, ErrWorktreeDiffUnavailable
	}
	return worktreeDiffList(baseSHA, names, untracked)
}

func worktreeDiffList(base string, names, untracked []byte) (WorktreeDiffResult, error) {
	records := nulGitRecords(names)
	if len(records)%2 != 0 {
		return WorktreeDiffResult{}, ErrWorktreeDiffUnavailable
	}
	changes := make(map[string]WorktreeDiffChange, len(records)/2)
	for i := 0; i < len(records); i += 2 {
		status, name := records[i], records[i+1]
		switch status {
		case "A", "M", "D":
		case "T":
			status = "M"
		default:
			return WorktreeDiffResult{}, ErrWorktreeDiffUnavailable
		}
		changes[name] = WorktreeDiffChange{Path: name, Status: status}
	}
	for _, name := range nulGitRecords(untracked) {
		status := "A"
		if changes[name].Status == "D" {
			// Removed from the index and recreated in the worktree.
			status = "M"
		}
		changes[name] = WorktreeDiffChange{Path: name, Status: status, Untracked: true}
	}
	paths := make([]string, 0, len(changes))
	for name := range changes {
		paths = append(paths, name)
	}
	slices.Sort(paths)
	out := &WorktreeDiffList{Total: len(paths), Truncated: !worktreeDiffChangeCountOK(len(paths))}
	paths = paths[:min(len(paths), WorktreeDeltaMaxChanges)]
	out.Changes = make([]WorktreeDiffChange, 0, len(paths))
	for _, name := range paths {
		out.Changes = append(out.Changes, changes[name])
	}
	return WorktreeDiffResult{Basis: base, WorktreeDiffList: out}, nil
}

func nulGitRecords(raw []byte) []string {
	if len(raw) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(raw), "\x00"), "\x00")
}

func worktreeDiffPatch(ctx context.Context, git, root, base, path string, diff []string, cap int) (WorktreeDiffResult, error) {
	untracked, err := runWorktreeGit(ctx, git, root, "--literal-pathspecs", "ls-files", "--others", "--exclude-standard", "-z", "--", path)
	if err != nil {
		return WorktreeDiffResult{}, ErrWorktreeDiffUnavailable
	}
	if slices.Contains(nulGitRecords(untracked), path) {
		return WorktreeDiffResult{}, ErrWorktreeDiffUntracked
	}
	// A directory pathspec can match descendants even in literal mode.
	// Require the exact leaf in one of the two Git trees before exposing it.
	tracked, err := runWorktreeGit(ctx, git, root, "--literal-pathspecs", "ls-files", "--cached", "-z", "--", path)
	if err != nil {
		return WorktreeDiffResult{}, ErrWorktreeDiffUnavailable
	}
	old, err := runWorktreeGit(ctx, git, root, "--literal-pathspecs", "ls-tree", "--full-tree", "--name-only", "-r", "-z", base, "--", path)
	if err != nil {
		return WorktreeDiffResult{}, ErrWorktreeDiffUnavailable
	}
	inBase := slices.Contains(nulGitRecords(old), path)
	for _, names := range [][]byte{tracked, old} {
		for _, name := range nulGitRecords(names) {
			if name != path {
				return WorktreeDiffResult{}, ErrWorktreeDiffBadPath
			}
		}
	}
	patch, err := runWorktreeGit(ctx, git, root, append(diff, "-U3", base, "--", path)...)
	if err != nil {
		return WorktreeDiffResult{}, ErrWorktreeDiffUnavailable
	}
	if !inBase && len(patch) == 0 {
		return WorktreeDiffResult{}, ErrWorktreeDiffMissing
	}
	if utf8.RuneCount(patch) > cap {
		return WorktreeDiffResult{}, ErrWorktreeDiffPatchCap
	}
	text := string(patch)
	return WorktreeDiffResult{Basis: base, Path: path, Patch: &text}, nil
}
