package broker

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Row 317 (design_docs/world-mission.md, w-schedule-stall-and-delivery-hygiene):
// Go mirrors of the Z3-verified laws in design_docs/sketches/worktreegit.ail
// (bound by TestWorktreeGitLawDrift in worktree_git_test.go), plus read-only
// host-side git inspection (status, diff, log) for confined episodes.
// Every invocation runs exclusively through runWorktreeGit (scrubbed env,
// GIT_CONFIG_NOSYSTEM=1, GIT_CONFIG_GLOBAL=/dev/null, GIT_OPTIONAL_LOCKS=0,
// core.fsmonitor=false) after refusing configured git filters.

const (
	WorktreeGitDefaultLogLimit = 20
	WorktreeGitMaxLogLimit     = 100
	WorktreeGitDefaultMaxChars = 32768
	WorktreeGitMinMaxChars     = 256
	WorktreeGitMaxMaxChars     = 200000
)

// GitOpAllowed mirrors sketches/worktreegit :: gitOpAllowed.
func GitOpAllowed(op string) bool {
	return op == "status" || op == "diff" || op == "log"
}

// GitLimitOk mirrors sketches/worktreegit :: gitLimitOk.
func GitLimitOk(limit int) bool {
	return limit >= 1 && limit <= WorktreeGitMaxLogLimit
}

// GitMaxCharsOk mirrors sketches/worktreegit :: gitMaxCharsOk.
func GitMaxCharsOk(n int) bool {
	return n >= WorktreeGitMinMaxChars && n <= WorktreeGitMaxMaxChars
}

// GitPathOk mirrors sketches/worktreegit :: gitPathOk.
func GitPathOk(p string) bool {
	return len(p) >= 1 &&
		len(p) <= 512 &&
		!strings.HasPrefix(p, "/") &&
		!strings.HasPrefix(p, "-") &&
		p != ".." &&
		!strings.HasPrefix(p, "../") &&
		!strings.HasSuffix(p, "/..") &&
		!strings.Contains(p, "/../") &&
		!strings.Contains(p, ":")
}

// GitRevOk mirrors sketches/worktreegit :: gitRevOk.
func GitRevOk(rev string) bool {
	return len(rev) >= 1 &&
		len(rev) <= 128 &&
		!strings.HasPrefix(rev, "-") &&
		!strings.HasPrefix(rev, ".") &&
		!strings.Contains(rev, " ") &&
		!strings.Contains(rev, "@{") &&
		!strings.Contains(rev, ":") &&
		!strings.Contains(rev, "\\")
}

// GitArgKeyAllowed mirrors sketches/worktreegit :: gitArgKeyAllowed.
func GitArgKeyAllowed(op, key string) bool {
	switch op {
	case "status":
		return key == "op" || key == "path"
	case "diff":
		return key == "op" || key == "path" || key == "base" || key == "stat_only" || key == "max_chars"
	case "log":
		return key == "op" || key == "limit" || key == "path" || key == "rev" || key == "stat" || key == "max_chars"
	default:
		return false
	}
}

// GitRequestRefusal mirrors sketches/worktreegit :: gitRequestRefusal.
func GitRequestRefusal(opOk, argsOk, pathOk, revOk, limitOk, maxCharsOk bool) string {
	switch {
	case !opOk:
		return "invalid_op"
	case !argsOk:
		return "unknown_arg"
	case !pathOk:
		return "invalid_path"
	case !revOk:
		return "invalid_rev"
	case !limitOk:
		return "invalid_limit"
	case !maxCharsOk:
		return "invalid_max_chars"
	default:
		return "allow"
	}
}

// ProfileLongTimeoutAdmitted mirrors sketches/worktreegit :: profileLongTimeoutAdmitted.
func ProfileLongTimeoutAdmitted(cmdKind string, timeoutMS int) bool {
	switch cmdKind {
	case "test", "build", "check":
		return timeoutMS >= 60000 && timeoutMS <= ExecLongMaxTimeoutMS
	case "fast":
		return timeoutMS >= 0 && timeoutMS <= ExecLongMaxTimeoutMS
	default:
		return false
	}
}

var (
	ErrWorktreeGitBadOp      = errors.New("InvalidGitOp")
	ErrWorktreeGitBadPath    = errors.New("InvalidGitPath")
	ErrWorktreeGitBadRev     = errors.New("InvalidGitRev")
	ErrWorktreeGitBadLimit   = errors.New("InvalidGitLimit")
	ErrWorktreeGitBadCap     = errors.New("InvalidGitMaxChars")
	ErrWorktreeGitFilter     = errors.New(WorktreeFilterRefused)
	ErrWorktreeGitUnavailable = errors.New("WorktreeGitUnavailable")
)

// WorktreeGitStatusEntry is one file entry from `git status --porcelain=v1`.
type WorktreeGitStatusEntry struct {
	Path      string `json:"path"`
	XY        string `json:"xy"`
	Staged    bool   `json:"staged"`
	Unstaged  bool   `json:"unstaged"`
	Untracked bool   `json:"untracked"`
}

// WorktreeGitStatusResult is the structured result of op="status".
type WorktreeGitStatusResult struct {
	OK        bool                     `json:"ok"`
	Op        string                   `json:"op"`
	Branch    string                   `json:"branch"`
	HeadOID   string                   `json:"head_oid,omitempty"`
	Clean     bool                     `json:"clean"`
	Staged    int                      `json:"staged"`
	Unstaged  int                      `json:"unstaged"`
	Untracked int                      `json:"untracked"`
	Total     int                      `json:"total"`
	Truncated bool                     `json:"truncated"`
	Changes   []WorktreeGitStatusEntry `json:"changes"`
}

// WorktreeGitDiffRequest configures op="diff".
type WorktreeGitDiffRequest struct {
	Base     string // optional revision/range (defaults to "HEAD")
	Path     string // optional worktree-relative literal path filter
	StatOnly bool   // if true, returns --stat only
	MaxChars int    // output cap (defaults to WorktreeGitDefaultMaxChars)
}

// WorktreeGitDiffResult is the structured result of op="diff".
type WorktreeGitDiffResult struct {
	OK        bool   `json:"ok"`
	Op        string `json:"op"`
	Base      string `json:"base"`
	Path      string `json:"path,omitempty"`
	StatOnly  bool   `json:"stat_only"`
	Stat      string `json:"stat,omitempty"`
	Diff      string `json:"diff,omitempty"`
	Truncated bool   `json:"truncated"`
}

// WorktreeGitLogRequest configures op="log".
type WorktreeGitLogRequest struct {
	Limit    int    // 1..100 (defaults to WorktreeGitDefaultLogLimit)
	Rev      string // optional revision or range (defaults to "HEAD")
	Path     string // optional worktree-relative literal path filter
	Stat     bool   // include per-commit --stat summary
	MaxChars int    // total output cap when Stat is true (defaults to WorktreeGitDefaultMaxChars)
}

// WorktreeGitCommit is one commit returned by op="log".
type WorktreeGitCommit struct {
	SHA      string `json:"sha"`
	ShortSHA string `json:"short_sha"`
	Date     string `json:"date"`
	Author   string `json:"author"`
	Subject  string `json:"subject"`
	Stat     string `json:"stat,omitempty"`
}

// WorktreeGitLogResult is the structured result of op="log".
type WorktreeGitLogResult struct {
	OK        bool                `json:"ok"`
	Op        string              `json:"op"`
	Rev       string              `json:"rev"`
	Path      string              `json:"path,omitempty"`
	Count     int                 `json:"count"`
	Truncated bool                `json:"truncated"`
	Commits   []WorktreeGitCommit `json:"commits"`
}

func validateGitPath(p string) (string, error) {
	if p == "" {
		return "", nil
	}
	if strings.ContainsRune(p, 0) || !GitPathOk(p) || !filepath.IsLocal(p) {
		return "", ErrWorktreeGitBadPath
	}
	clean := filepath.ToSlash(filepath.Clean(p))
	if clean == "." || !GitPathOk(clean) {
		return "", ErrWorktreeGitBadPath
	}
	return clean, nil
}

func validateGitRev(rev string) error {
	if rev == "" {
		return nil
	}
	if strings.ContainsAny(rev, "\x00\r\n\t") || !GitRevOk(rev) {
		return ErrWorktreeGitBadRev
	}
	return nil
}

func prepareWorktreeGit(ctx context.Context, root string) (string, error) {
	git, err := worktreeGit()
	if err != nil {
		return "", ErrWorktreeGitUnavailable
	}
	prefix, err := runWorktreeGit(ctx, git, root, "rev-parse", "--show-prefix")
	if err != nil || len(strings.TrimSpace(string(prefix))) != 0 {
		return "", ErrWorktreeGitUnavailable
	}
	filters, err := configuredGitFilters(ctx, git, root)
	if err != nil {
		return "", ErrWorktreeGitUnavailable
	}
	if len(filters) != 0 {
		return "", ErrWorktreeGitFilter
	}
	return git, nil
}

func truncateGitRunes(s string, maxChars int) (string, bool) {
	if utf8.RuneCountInString(s) <= maxChars {
		return s, false
	}
	n := 0
	for i := range s {
		if n == maxChars {
			return s[:i], true
		}
		n++
	}
	return s, false
}

// WorktreeGitStatus returns read-only branch, HEAD OID, and working tree status.
func WorktreeGitStatus(ctx context.Context, root, pathFilter string) (WorktreeGitStatusResult, error) {
	cleanPath, err := validateGitPath(pathFilter)
	if err != nil {
		return WorktreeGitStatusResult{}, err
	}
	git, err := prepareWorktreeGit(ctx, root)
	if err != nil {
		return WorktreeGitStatusResult{}, err
	}

	branchOut, err := runWorktreeGit(ctx, git, root, "rev-parse", "--abbrev-ref", "HEAD")
	branch := strings.TrimSpace(string(branchOut))
	if err != nil {
		// Unborn HEAD (fresh repo with no commits yet).
		if sym, symErr := runWorktreeGit(ctx, git, root, "symbolic-ref", "--short", "-q", "HEAD"); symErr == nil {
			branch = strings.TrimSpace(string(sym))
		} else {
			branch = "(unborn)"
		}
	}
	headOID := ""
	if oidOut, oidErr := runWorktreeGit(ctx, git, root, "rev-parse", "--verify", "-q", "HEAD"); oidErr == nil {
		headOID = strings.TrimSpace(string(oidOut))
	}

	args := []string{"status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignored=no"}
	if cleanPath != "" {
		args = append([]string{"--literal-pathspecs"}, args...)
		args = append(args, "--", cleanPath)
	}
	raw, err := runWorktreeGit(ctx, git, root, args...)
	if err != nil {
		return WorktreeGitStatusResult{}, ErrWorktreeGitUnavailable
	}

	res := WorktreeGitStatusResult{
		OK:      true,
		Op:      "status",
		Branch:  branch,
		HeadOID: headOID,
		Changes: []WorktreeGitStatusEntry{},
	}

	records := nulGitRecords(raw)
	for i := 0; i < len(records); i++ {
		rec := records[i]
		if len(rec) < 4 || rec[2] != ' ' {
			continue
		}
		xy := rec[:2]
		filePath := rec[3:]
		// Rename/copy porcelain v1 -z emits the source path as the next NUL record.
		if xy[0] == 'R' || xy[0] == 'C' || xy[1] == 'R' || xy[1] == 'C' {
			i++
		}
		untracked := xy == "??"
		staged := !untracked && xy[0] != ' '
		unstaged := !untracked && xy[1] != ' '
		if untracked {
			res.Untracked++
		}
		if staged {
			res.Staged++
		}
		if unstaged {
			res.Unstaged++
		}
		res.Total++
		if len(res.Changes) < WorktreeDeltaMaxChanges {
			res.Changes = append(res.Changes, WorktreeGitStatusEntry{
				Path:      filePath,
				XY:        xy,
				Staged:    staged,
				Unstaged:  unstaged,
				Untracked: untracked,
			})
		} else {
			res.Truncated = true
		}
	}
	res.Clean = res.Total == 0
	return res, nil
}

// WorktreeGitDiff returns a read-only --stat summary and/or bounded unified diff.
func WorktreeGitDiff(ctx context.Context, root string, req WorktreeGitDiffRequest) (WorktreeGitDiffResult, error) {
	cleanPath, err := validateGitPath(req.Path)
	if err != nil {
		return WorktreeGitDiffResult{}, err
	}
	base := strings.TrimSpace(req.Base)
	if base == "" {
		base = "HEAD"
	}
	if err := validateGitRev(base); err != nil {
		return WorktreeGitDiffResult{}, err
	}
	maxChars := req.MaxChars
	if maxChars == 0 {
		maxChars = WorktreeGitDefaultMaxChars
	}
	if !GitMaxCharsOk(maxChars) {
		return WorktreeGitDiffResult{}, ErrWorktreeGitBadCap
	}
	git, err := prepareWorktreeGit(ctx, root)
	if err != nil {
		return WorktreeGitDiffResult{}, err
	}

	baseArgs := []string{"--literal-pathspecs", "diff", "--no-ext-diff", "--no-textconv", "--no-renames", "--no-color"}
	statArgs := append(append([]string(nil), baseArgs...), "--stat", base, "--")
	if cleanPath != "" {
		statArgs = append(statArgs, cleanPath)
	}
	statRaw, err := runWorktreeGit(ctx, git, root, statArgs...)
	if err != nil {
		return WorktreeGitDiffResult{}, ErrWorktreeGitUnavailable
	}
	statStr, statTrunc := truncateGitRunes(string(statRaw), maxChars)
	res := WorktreeGitDiffResult{
		OK:        true,
		Op:        "diff",
		Base:      base,
		Path:      cleanPath,
		StatOnly:  req.StatOnly,
		Stat:      statStr,
		Truncated: statTrunc,
	}
	if req.StatOnly {
		return res, nil
	}

	patchArgs := append(append([]string(nil), baseArgs...), "-U3", base, "--")
	if cleanPath != "" {
		patchArgs = append(patchArgs, cleanPath)
	}
	patchRaw, err := runWorktreeGit(ctx, git, root, patchArgs...)
	if err != nil {
		return WorktreeGitDiffResult{}, ErrWorktreeGitUnavailable
	}
	patchStr, patchTrunc := truncateGitRunes(string(patchRaw), maxChars)
	res.Diff = patchStr
	res.Truncated = res.Truncated || patchTrunc
	return res, nil
}

// WorktreeGitLog returns read-only commit history from the episode worktree.
func WorktreeGitLog(ctx context.Context, root string, req WorktreeGitLogRequest) (WorktreeGitLogResult, error) {
	cleanPath, err := validateGitPath(req.Path)
	if err != nil {
		return WorktreeGitLogResult{}, err
	}
	rev := strings.TrimSpace(req.Rev)
	if rev == "" {
		rev = "HEAD"
	}
	if err := validateGitRev(rev); err != nil {
		return WorktreeGitLogResult{}, err
	}
	limit := req.Limit
	if limit == 0 {
		limit = WorktreeGitDefaultLogLimit
	}
	if !GitLimitOk(limit) {
		return WorktreeGitLogResult{}, ErrWorktreeGitBadLimit
	}
	maxChars := req.MaxChars
	if maxChars == 0 {
		maxChars = WorktreeGitDefaultMaxChars
	}
	if !GitMaxCharsOk(maxChars) {
		return WorktreeGitLogResult{}, ErrWorktreeGitBadCap
	}
	git, err := prepareWorktreeGit(ctx, root)
	if err != nil {
		return WorktreeGitLogResult{}, err
	}

	// Record separator \x1e + 5 NUL-delimited fields per commit; optional --stat follows.
	args := []string{
		"--literal-pathspecs",
		"log",
		"--no-color",
		"-n", strconv.Itoa(limit),
		"--format=%x1e%H%x00%h%x00%aI%x00%an%x00%s%x00",
	}
	if req.Stat {
		args = append(args, "--stat")
	}
	args = append(args, rev, "--")
	if cleanPath != "" {
		args = append(args, cleanPath)
	}
	raw, err := runWorktreeGit(ctx, git, root, args...)
	if err != nil {
		return WorktreeGitLogResult{}, ErrWorktreeGitUnavailable
	}

	res := WorktreeGitLogResult{
		OK:      true,
		Op:      "log",
		Rev:     rev,
		Path:    cleanPath,
		Commits: []WorktreeGitCommit{},
	}

	chunks := strings.Split(string(raw), "\x1e")
	remaining := maxChars
	for _, chunk := range chunks {
		if chunk == "" {
			continue
		}
		fields := strings.SplitN(chunk, "\x00", 6)
		if len(fields) < 5 {
			continue
		}
		c := WorktreeGitCommit{
			SHA:      fields[0],
			ShortSHA: fields[1],
			Date:     fields[2],
			Author:   fields[3],
			Subject:  fields[4],
		}
		if req.Stat && len(fields) == 6 {
			stat := strings.TrimSpace(fields[5])
			if stat != "" {
				if remaining <= 0 {
					res.Truncated = true
				} else {
					trimmed, trunc := truncateGitRunes(stat, remaining)
					c.Stat = trimmed
					remaining -= utf8.RuneCountInString(trimmed)
					if trunc {
						res.Truncated = true
					}
				}
			}
		}
		res.Commits = append(res.Commits, c)
	}
	res.Count = len(res.Commits)
	return res, nil
}
