package cloudrunner

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/worktree"
)

func runTestGit(t *testing.T, ctx context.Context, dir string, args ...string) string {
	t.Helper()
	fullArgs := append([]string{"-C", dir, "-c", "user.name=Test User", "-c", "user.email=test@invalid"}, args...)
	out, err := worktree.Output(ctx, "git", fullArgs)
	if err != nil {
		t.Fatalf("git %v in %s: %v", args, dir, err)
	}
	return strings.TrimSpace(out)
}

func initTestRepoPair(t *testing.T, ctx context.Context) (originDir, cloneA, cloneB, baseSHA string) {
	t.Helper()
	root := t.TempDir()
	originDir = filepath.Join(root, "origin.git")
	cloneA = filepath.Join(root, "clone-a")
	cloneB = filepath.Join(root, "clone-b")

	if _, err := worktree.Output(ctx, "git", []string{"init", "--bare", "-b", "dev", originDir}); err != nil {
		t.Fatalf("git init --bare: %v", err)
	}
	if _, err := worktree.Output(ctx, "git", []string{"clone", originDir, cloneA}); err != nil {
		t.Fatalf("git clone A: %v", err)
	}
	runTestGit(t, ctx, cloneA, "checkout", "-B", "dev")
	if err := os.WriteFile(filepath.Join(cloneA, "README.md"), []byte("line 1\nline 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, ctx, cloneA, "add", "README.md")
	runTestGit(t, ctx, cloneA, "commit", "-m", "initial commit")
	runTestGit(t, ctx, cloneA, "push", "-u", "origin", "dev")
	baseSHA = runTestGit(t, ctx, cloneA, "rev-parse", "HEAD")

	if _, err := worktree.Output(ctx, "git", []string{"clone", "--branch", "dev", originDir, cloneB}); err != nil {
		t.Fatalf("git clone B: %v", err)
	}
	return originDir, cloneA, cloneB, baseSHA
}

func TestBundleRoundTripVerifyAndUnbundle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, cloneA, cloneB, baseSHA := initTestRepoPair(t, ctx)

	// Make a commit on a target branch in cloneA.
	targetBranch := "world/sched-20261229t120000z-aabbccdd"
	runTestGit(t, ctx, cloneA, "checkout", "-b", targetBranch)
	if err := os.WriteFile(filepath.Join(cloneA, "README.md"), []byte("line 1\nline 2 updated\nline 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(cloneA, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cloneA, "docs", "notes.md"), []byte("hello\nworld\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, ctx, cloneA, "add", "-A")
	runTestGit(t, ctx, cloneA, "commit", "-m", "mission commit")
	headSHA := runTestGit(t, ctx, cloneA, "rev-parse", "HEAD")

	// Create bundle in cloneA.
	bundlePath := filepath.Join(t.TempDir(), "diff.bundle")
	info, err := CreateBundle(ctx, cloneA, baseSHA, targetBranch, bundlePath)
	if err != nil {
		t.Fatalf("CreateBundle: %v", err)
	}
	if info.Empty {
		t.Fatal("CreateBundle reported Empty=true for non-empty commit")
	}
	if info.BaseSHA != baseSHA || info.HeadSHA != headSHA {
		t.Fatalf("CreateBundle SHAs = (%s, %s), want (%s, %s)", info.BaseSHA, info.HeadSHA, baseSHA, headSHA)
	}
	if !IsValidHex64(info.BundleSHA256) {
		t.Fatalf("invalid BundleSHA256 %q", info.BundleSHA256)
	}
	wantFiles := []string{"README.md", "docs/notes.md"}
	if !reflect.DeepEqual(info.ChangedFiles, wantFiles) {
		t.Fatalf("CreateBundle ChangedFiles = %v, want %v", info.ChangedFiles, wantFiles)
	}
	// README.md: 1 deletion ("line 2") + 2 additions ("line 2 updated", "line 3") = 3; docs/notes.md: +2 -> total 5.
	if info.DiffLines != 5 {
		t.Fatalf("CreateBundle DiffLines = %d, want 5", info.DiffLines)
	}

	// Put an uncommitted operator file in cloneB to prove working tree & HEAD stay untouched.
	opDirtyPath := filepath.Join(cloneB, "operator_wip.txt")
	if err := os.WriteFile(opDirtyPath, []byte("do not touch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cloneBHeadBefore := runTestGit(t, ctx, cloneB, "rev-parse", "HEAD")
	cloneBBranchBefore := runTestGit(t, ctx, cloneB, "symbolic-ref", "--short", "HEAD")

	bundleBytes, err := os.ReadFile(bundlePath)
	if err != nil {
		t.Fatal(err)
	}
	unbundled, err := VerifyAndUnbundle(ctx, cloneB, bundleBytes, info.BundleSHA256, baseSHA, targetBranch)
	if err != nil {
		t.Fatalf("VerifyAndUnbundle: %v", err)
	}
	if unbundled.BaseSHA != baseSHA || unbundled.HeadSHA != headSHA {
		t.Fatalf("UnbundleInfo SHAs = (%s, %s), want (%s, %s)", unbundled.BaseSHA, unbundled.HeadSHA, baseSHA, headSHA)
	}
	if !reflect.DeepEqual(unbundled.ChangedFiles, wantFiles) {
		t.Fatalf("UnbundleInfo ChangedFiles = %v, want %v", unbundled.ChangedFiles, wantFiles)
	}
	if unbundled.DiffLines != 5 {
		t.Fatalf("UnbundleInfo DiffLines = %d, want 5", unbundled.DiffLines)
	}

	// Verify targetBranch ref exists in cloneB and points to headSHA.
	gotRef := runTestGit(t, ctx, cloneB, "rev-parse", "refs/heads/"+targetBranch)
	if gotRef != headSHA {
		t.Fatalf("refs/heads/%s = %s, want %s", targetBranch, gotRef, headSHA)
	}
	// Verify operator's HEAD, branch, and working tree are completely untouched!
	if got := runTestGit(t, ctx, cloneB, "rev-parse", "HEAD"); got != cloneBHeadBefore {
		t.Fatalf("cloneB HEAD changed from %s to %s", cloneBHeadBefore, got)
	}
	if got := runTestGit(t, ctx, cloneB, "symbolic-ref", "--short", "HEAD"); got != cloneBBranchBefore {
		t.Fatalf("cloneB checked-out branch changed from %s to %s", cloneBBranchBefore, got)
	}
	wipData, err := os.ReadFile(opDirtyPath)
	if err != nil || string(wipData) != "do not touch\n" {
		t.Fatalf("cloneB operator working tree file altered: %q (%v)", string(wipData), err)
	}
}

func TestBundleTamperAndInvalidBranchRefusals(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, cloneA, cloneB, baseSHA := initTestRepoPair(t, ctx)

	runTestGit(t, ctx, cloneA, "checkout", "-b", "world/ep-tamper")
	if err := os.WriteFile(filepath.Join(cloneA, "x.txt"), []byte("payload\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, ctx, cloneA, "add", "x.txt")
	runTestGit(t, ctx, cloneA, "commit", "-m", "add x")

	bundlePath := filepath.Join(t.TempDir(), "diff.bundle")
	info, err := CreateBundle(ctx, cloneA, baseSHA, "world/ep-tamper", bundlePath)
	if err != nil {
		t.Fatalf("CreateBundle: %v", err)
	}
	bundleBytes, err := os.ReadFile(bundlePath)
	if err != nil {
		t.Fatal(err)
	}

	// Tampered bundle bytes must fail SHA-256 verification before git runs.
	tampered := append([]byte(nil), bundleBytes...)
	tampered[len(tampered)-1] ^= 0xff
	if _, err := VerifyAndUnbundle(ctx, cloneB, tampered, info.BundleSHA256, baseSHA, "world/ep-tamper"); err == nil || !strings.Contains(err.Error(), "sha256 mismatch") {
		t.Fatalf("expected sha256 mismatch error, got %v", err)
	}

	// Protected / invalid branch names must be refused.
	for _, badBranch := range []string{"main", "dev", "master", "HEAD", "--evil", "-flag", "world/../dev", "world/a..b", "feature/not-world", "world/bad.lock", ""} {
		if _, err := VerifyAndUnbundle(ctx, cloneB, bundleBytes, info.BundleSHA256, baseSHA, badBranch); err == nil {
			t.Errorf("VerifyAndUnbundle accepted invalid/unsafe targetBranch %q", badBranch)
		}
	}

	// Non-ancestor expectedBaseSHA must be refused without mutating target branch.
	runTestGit(t, ctx, cloneB, "checkout", "-b", "unrelated")
	if err := os.WriteFile(filepath.Join(cloneB, "unrelated.txt"), []byte("diverged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, ctx, cloneB, "add", "unrelated.txt")
	runTestGit(t, ctx, cloneB, "commit", "-m", "unrelated commit")
	unrelatedSHA := runTestGit(t, ctx, cloneB, "rev-parse", "HEAD")
	runTestGit(t, ctx, cloneB, "checkout", "dev")

	if _, err := VerifyAndUnbundle(ctx, cloneB, bundleBytes, info.BundleSHA256, unrelatedSHA, "world/ep-bad-base"); err == nil || !strings.Contains(err.Error(), "not an ancestor") {
		t.Fatalf("expected ancestry error, got %v", err)
	}
	if _, err := worktree.Output(ctx, "git", []string{"-C", cloneB, "show-ref", "--verify", "refs/heads/world/ep-bad-base"}); err == nil {
		t.Fatal("target branch world/ep-bad-base should not exist after failed ancestry check")
	}
}

func TestBundleEmptyDiffHandledCleanly(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, cloneA, _, baseSHA := initTestRepoPair(t, ctx)

	bundlePath := filepath.Join(t.TempDir(), "empty.bundle")
	info, err := CreateBundle(ctx, cloneA, baseSHA, "world/ep-empty", bundlePath)
	if err != nil {
		t.Fatalf("CreateBundle empty: %v", err)
	}
	if !info.Empty || info.BaseSHA != baseSHA || info.HeadSHA != baseSHA || info.BundleSHA256 != "" || len(info.ChangedFiles) != 0 || info.DiffLines != 0 {
		t.Fatalf("unexpected empty BundleInfo: %+v", info)
	}
	if _, err := os.Stat(bundlePath); !os.IsNotExist(err) {
		t.Fatalf("expected no bundle file written on empty diff, stat err=%v", err)
	}
}
