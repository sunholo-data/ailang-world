package cloudrunner

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/sunholo-data/ailang-world/host/worktree"
)

var (
	// safeGitBranchRe restricts target branch names to safe ASCII git ref chars.
	safeGitBranchRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]{0,127}$`)
	// safeGitRevRe allows commit SHAs or simple safe ref names without flags/metachars.
	safeGitRevRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]{0,127}$`)
	// fullHex40Re matches a 40-char lowercase commit SHA.
	fullHex40Re = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// BundleInfo describes a git bundle produced from an episode's commits.
type BundleInfo struct {
	BaseSHA      string   `json:"base_sha"`
	HeadSHA      string   `json:"head_sha"`
	BundleSHA256 string   `json:"bundle_sha256,omitempty"`
	BundlePath   string   `json:"bundle_path,omitempty"`
	ChangedFiles []string `json:"changed_files,omitempty"`
	DiffLines    int      `json:"diff_lines"`
	Empty        bool     `json:"empty"`
}

// UnbundleInfo describes the verified commits unbundled into a local repository.
type UnbundleInfo struct {
	BaseSHA      string   `json:"base_sha"`
	HeadSHA      string   `json:"head_sha"`
	ChangedFiles []string `json:"changed_files,omitempty"`
	DiffLines    int      `json:"diff_lines"`
}

// ValidateTargetBranch checks that branch is a safe git branch name and never a
// protected default branch (main, master, dev, HEAD). When requireWorldPrefix is
// true, branch must also start with "world/".
func ValidateTargetBranch(branch string, requireWorldPrefix bool) error {
	if !safeGitBranchRe.MatchString(branch) {
		return fmt.Errorf("cloudrunner: invalid target branch %q", branch)
	}
	if strings.HasPrefix(branch, "-") || strings.HasPrefix(branch, "/") || strings.HasSuffix(branch, "/") {
		return fmt.Errorf("cloudrunner: unsafe target branch %q", branch)
	}
	if strings.Contains(branch, "..") || strings.Contains(branch, "//") || strings.Contains(branch, "@{") || strings.HasSuffix(branch, ".lock") {
		return fmt.Errorf("cloudrunner: unsafe target branch %q", branch)
	}
	for _, seg := range strings.Split(branch, "/") {
		if seg == "" || strings.HasPrefix(seg, ".") || strings.HasSuffix(seg, ".") {
			return fmt.Errorf("cloudrunner: invalid segment in target branch %q", branch)
		}
	}
	lower := strings.ToLower(strings.TrimPrefix(branch, "refs/heads/"))
	switch lower {
	case "main", "master", "dev", "head":
		return fmt.Errorf("cloudrunner: protected target branch %q is forbidden", branch)
	}
	if requireWorldPrefix && !strings.HasPrefix(branch, "world/") {
		return fmt.Errorf("cloudrunner: unbundle target branch %q must have world/ prefix", branch)
	}
	return nil
}

func validateGitRev(rev string) error {
	if !safeGitRevRe.MatchString(rev) || strings.HasPrefix(rev, "-") || strings.Contains(rev, "..") || strings.Contains(rev, "@{") {
		return fmt.Errorf("cloudrunner: unsafe git revision %q", rev)
	}
	return nil
}

// CreateBundle packages commits in baseSHA..HEAD from repoDir into a git bundle
// at outPath and computes its SHA-256 digest, changed file list, and diff line count.
// When HEAD equals baseSHA (no new commits), it returns BundleInfo{Empty: true} without error.
func CreateBundle(ctx context.Context, repoDir, baseSHA, targetBranch, outPath string) (BundleInfo, error) {
	if strings.TrimSpace(repoDir) == "" {
		return BundleInfo{}, errors.New("cloudrunner: repoDir is required")
	}
	if err := validateGitRev(baseSHA); err != nil {
		return BundleInfo{}, err
	}
	if targetBranch != "" {
		if err := ValidateTargetBranch(targetBranch, false); err != nil {
			return BundleInfo{}, err
		}
	}
	if strings.TrimSpace(outPath) == "" {
		return BundleInfo{}, errors.New("cloudrunner: outPath is required")
	}

	resolvedBaseOut, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "-c", "core.fsmonitor=false", "rev-parse", "--verify", baseSHA + "^{commit}"})
	if err != nil {
		return BundleInfo{}, fmt.Errorf("cloudrunner: resolve baseSHA %q: %w", baseSHA, err)
	}
	resolvedBase := strings.TrimSpace(resolvedBaseOut)

	headOut, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "-c", "core.fsmonitor=false", "rev-parse", "--verify", "HEAD^{commit}"})
	if err != nil {
		return BundleInfo{}, fmt.Errorf("cloudrunner: resolve HEAD: %w", err)
	}
	headSHA := strings.TrimSpace(headOut)

	if headSHA == resolvedBase {
		return BundleInfo{
			BaseSHA: resolvedBase,
			HeadSHA: headSHA,
			Empty:   true,
		}, nil
	}

	if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "-c", "core.fsmonitor=false", "merge-base", "--is-ancestor", resolvedBase, headSHA}); err != nil {
		return BundleInfo{}, fmt.Errorf("cloudrunner: baseSHA %s is not an ancestor of HEAD %s: %w", resolvedBase, headSHA, err)
	}

	absOut, err := filepath.Abs(outPath)
	if err != nil {
		return BundleInfo{}, fmt.Errorf("cloudrunner: resolve outPath: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absOut), 0o700); err != nil {
		return BundleInfo{}, fmt.Errorf("cloudrunner: mkdir bundle dir: %w", err)
	}
	_ = os.Remove(absOut)

	revSpec := resolvedBase + ".." + "HEAD"
	if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "-c", "core.fsmonitor=false", "bundle", "create", absOut, revSpec}); err != nil {
		return BundleInfo{}, fmt.Errorf("cloudrunner: git bundle create: %w", err)
	}

	raw, err := os.ReadFile(absOut)
	if err != nil {
		return BundleInfo{}, fmt.Errorf("cloudrunner: read created bundle: %w", err)
	}
	sum := sha256.Sum256(raw)
	shaHex := hex.EncodeToString(sum[:])

	changedFiles, diffLines, err := gitDiffStats(ctx, repoDir, resolvedBase, headSHA)
	if err != nil {
		return BundleInfo{}, err
	}

	return BundleInfo{
		BaseSHA:      resolvedBase,
		HeadSHA:      headSHA,
		BundleSHA256: shaHex,
		BundlePath:   absOut,
		ChangedFiles: changedFiles,
		DiffLines:    diffLines,
		Empty:        false,
	}, nil
}

// VerifyAndUnbundle verifies bundleBytes against expectedSHA256 in constant time,
// runs `git bundle verify` against localRepoDir, fetches the bundle's HEAD into
// refs/heads/<targetBranch> (only world/* branches, never modifying the checked-out
// working tree or HEAD), verifies expectedBaseSHA ancestry when provided, and
// returns authoritative changed files and diff line counts computed locally.
func VerifyAndUnbundle(ctx context.Context, localRepoDir string, bundleBytes []byte, expectedSHA256, expectedBaseSHA, targetBranch string) (UnbundleInfo, error) {
	if strings.TrimSpace(localRepoDir) == "" {
		return UnbundleInfo{}, errors.New("cloudrunner: localRepoDir is required")
	}
	if len(bundleBytes) == 0 {
		return UnbundleInfo{}, errors.New("cloudrunner: empty bundle bytes")
	}
	if !IsValidHex64(expectedSHA256) {
		return UnbundleInfo{}, fmt.Errorf("cloudrunner: invalid expectedSHA256 %q", expectedSHA256)
	}
	actualSum := sha256.Sum256(bundleBytes)
	actualHex := hex.EncodeToString(actualSum[:])
	if subtle.ConstantTimeCompare([]byte(actualHex), []byte(expectedSHA256)) != 1 {
		return UnbundleInfo{}, fmt.Errorf("cloudrunner: bundle sha256 mismatch (got %s, want %s)", actualHex, expectedSHA256)
	}
	if err := ValidateTargetBranch(targetBranch, true); err != nil {
		return UnbundleInfo{}, err
	}
	if expectedBaseSHA != "" {
		if err := validateGitRev(expectedBaseSHA); err != nil {
			return UnbundleInfo{}, err
		}
	}

	// Refuse updating the operator's currently checked-out branch so working tree / HEAD is never touched.
	if curHead, err := worktree.Output(ctx, "git", []string{"-C", localRepoDir, "-c", "core.fsmonitor=false", "symbolic-ref", "-q", "HEAD"}); err == nil {
		if strings.TrimSpace(curHead) == "refs/heads/"+targetBranch {
			return UnbundleInfo{}, fmt.Errorf("cloudrunner: refusing to overwrite checked-out branch %q", targetBranch)
		}
	}

	tmpFile, err := os.CreateTemp("", "world-cloud-bundle-*.bundle")
	if err != nil {
		return UnbundleInfo{}, fmt.Errorf("cloudrunner: create temp bundle file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer func() { _ = os.Remove(tmpPath) }()
	if err := tmpFile.Chmod(0o600); err != nil {
		_ = tmpFile.Close()
		return UnbundleInfo{}, fmt.Errorf("cloudrunner: chmod temp bundle file: %w", err)
	}
	if _, err := tmpFile.Write(bundleBytes); err != nil {
		_ = tmpFile.Close()
		return UnbundleInfo{}, fmt.Errorf("cloudrunner: write temp bundle file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return UnbundleInfo{}, fmt.Errorf("cloudrunner: close temp bundle file: %w", err)
	}

	verifyOut, err := worktree.Output(ctx, "git", []string{"-C", localRepoDir, "-c", "core.fsmonitor=false", "bundle", "verify", tmpPath})
	if err != nil {
		return UnbundleInfo{}, fmt.Errorf("cloudrunner: git bundle verify failed: %w", err)
	}

	var nonce [8]byte
	_, _ = rand.Read(nonce[:])
	stagingRef := "refs/world-unbundle-staging/" + hex.EncodeToString(nonce[:])
	defer func() {
		_, _ = worktree.Output(ctx, "git", []string{"-C", localRepoDir, "-c", "core.fsmonitor=false", "update-ref", "-d", stagingRef})
	}()

	if _, err := worktree.Output(ctx, "git", []string{"-C", localRepoDir, "-c", "core.fsmonitor=false", "fetch", "--no-tags", tmpPath, "+HEAD:" + stagingRef}); err != nil {
		return UnbundleInfo{}, fmt.Errorf("cloudrunner: git fetch bundle failed: %w", err)
	}

	headOut, err := worktree.Output(ctx, "git", []string{"-C", localRepoDir, "-c", "core.fsmonitor=false", "rev-parse", "--verify", stagingRef + "^{commit}"})
	if err != nil {
		return UnbundleInfo{}, fmt.Errorf("cloudrunner: resolve unbundled HEAD: %w", err)
	}
	headSHA := strings.TrimSpace(headOut)

	var resolvedBase string
	if expectedBaseSHA != "" {
		baseOut, err := worktree.Output(ctx, "git", []string{"-C", localRepoDir, "-c", "core.fsmonitor=false", "rev-parse", "--verify", expectedBaseSHA + "^{commit}"})
		if err != nil {
			return UnbundleInfo{}, fmt.Errorf("cloudrunner: resolve expectedBaseSHA %q: %w", expectedBaseSHA, err)
		}
		resolvedBase = strings.TrimSpace(baseOut)
		if _, err := worktree.Output(ctx, "git", []string{"-C", localRepoDir, "-c", "core.fsmonitor=false", "merge-base", "--is-ancestor", resolvedBase, headSHA}); err != nil {
			return UnbundleInfo{}, fmt.Errorf("cloudrunner: expectedBaseSHA %s is not an ancestor of unbundled HEAD %s: %w", resolvedBase, headSHA, err)
		}
	} else {
		resolvedBase = extractBundlePrereqSHA(verifyOut)
		if resolvedBase == "" {
			if pOut, err := worktree.Output(ctx, "git", []string{"-C", localRepoDir, "-c", "core.fsmonitor=false", "rev-parse", "--verify", headSHA + "^"}); err == nil {
				resolvedBase = strings.TrimSpace(pOut)
			}
		}
	}

	if _, err := worktree.Output(ctx, "git", []string{"-C", localRepoDir, "-c", "core.fsmonitor=false", "update-ref", "refs/heads/" + targetBranch, headSHA}); err != nil {
		return UnbundleInfo{}, fmt.Errorf("cloudrunner: update-ref refs/heads/%s: %w", targetBranch, err)
	}

	var changedFiles []string
	var diffLines int
	if resolvedBase != "" {
		changedFiles, diffLines, err = gitDiffStats(ctx, localRepoDir, resolvedBase, headSHA)
		if err != nil {
			return UnbundleInfo{}, err
		}
	}

	return UnbundleInfo{
		BaseSHA:      resolvedBase,
		HeadSHA:      headSHA,
		ChangedFiles: changedFiles,
		DiffLines:    diffLines,
	}, nil
}

func extractBundlePrereqSHA(verifyOutput string) string {
	for _, line := range strings.Split(verifyOutput, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) > 0 && fullHex40Re.MatchString(fields[0]) {
			return fields[0]
		}
	}
	return ""
}

func gitDiffStats(ctx context.Context, repoDir, baseSHA, headSHA string) ([]string, int, error) {
	namesOut, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "-c", "core.fsmonitor=false", "diff", "--name-only", baseSHA + ".." + headSHA})
	if err != nil {
		return nil, 0, fmt.Errorf("cloudrunner: git diff --name-only: %w", err)
	}
	var files []string
	for _, line := range strings.Split(strings.TrimSpace(namesOut), "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			files = append(files, trimmed)
		}
	}
	sort.Strings(files)

	numstatOut, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "-c", "core.fsmonitor=false", "diff", "--numstat", baseSHA + ".." + headSHA})
	if err != nil {
		return nil, 0, fmt.Errorf("cloudrunner: git diff --numstat: %w", err)
	}
	totalLines := 0
	for _, line := range strings.Split(strings.TrimSpace(numstatOut), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		if parts[0] != "-" {
			if n, err := strconv.Atoi(parts[0]); err == nil && n > 0 {
				totalLines += n
			}
		}
		if parts[1] != "-" {
			if n, err := strconv.Atoi(parts[1]); err == nil && n > 0 {
				totalLines += n
			}
		}
	}
	return files, totalLines, nil
}
