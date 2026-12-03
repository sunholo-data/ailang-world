package broker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func diffFixture(t *testing.T, files map[string]string) (root, base string) {
	t.Helper()
	root = canonicalTempDir(t)
	fixtureGit(t, root, "init", "-q")
	for path, content := range files {
		mustWrite(t, filepath.Join(root, path), content)
	}
	fixtureGit(t, root, "add", ".")
	fixtureGit(t, root, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-qm", "base", "--allow-empty")
	git, err := worktreeGit()
	if err != nil {
		t.Fatal(err)
	}
	sha, err := runWorktreeGit(boundedTestContext(t), git, root, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	return root, strings.TrimSpace(string(sha))
}

func diffCall(t *testing.T, root, base string, path *string) WorktreeDiffResult {
	t.Helper()
	out, err := WorktreeDiff(boundedTestContext(t), root, base, path, WorktreeDiffCaps{MaxChars: WorktreeDiffDefaultMaxChars})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func diffGitState(t *testing.T, root string) []string {
	t.Helper()
	git, err := worktreeGit()
	if err != nil {
		t.Fatal(err)
	}
	state := make([]string, 0, 3)
	for _, args := range [][]string{{"rev-parse", "HEAD"}, {"ls-files", "--stage", "-z"}, {"status", "--porcelain=v1", "-z"}} {
		body, err := runWorktreeGit(boundedTestContext(t), git, root, args...)
		if err != nil {
			t.Fatal(err)
		}
		state = append(state, string(body))
	}
	return state
}

func diffRefuses(t *testing.T, root, base string, path *string, caps int, want error) {
	t.Helper()
	before := diffGitState(t, root)
	out, err := WorktreeDiff(boundedTestContext(t), root, base, path, WorktreeDiffCaps{MaxChars: caps})
	if !errors.Is(err, want) || out != (WorktreeDiffResult{}) {
		t.Fatalf("refusal got %+v and %v, want zero result and %v", out, err, want)
	}
	if after := diffGitState(t, root); !reflect.DeepEqual(before, after) {
		t.Fatalf("refusal changed git state: %q -> %q", before, after)
	}
}

func TestWorktreeDiffListsAddedModifiedDeletedAndUntracked(t *testing.T) {
	root, base := diffFixture(t, map[string]string{"mod": "base\n", "gone": "old\n", ".gitignore": "ignored\n"})
	mustWrite(t, filepath.Join(root, "new"), "staged\n")
	fixtureGit(t, root, "add", "new")
	mustWrite(t, filepath.Join(root, "mod"), "after\n")
	mustWrite(t, filepath.Join(root, "u\ttracked"), "new\n")
	mustWrite(t, filepath.Join(root, "ignored"), "hidden\n")
	if err := os.Remove(filepath.Join(root, "gone")); err != nil {
		t.Fatal(err)
	}
	before := diffGitState(t, root)
	got := diffCall(t, root, base, nil)
	want := []WorktreeDiffChange{{"gone", "D", false}, {"mod", "M", false}, {"new", "A", false}, {"u\ttracked", "A", true}}
	if got.Basis != base || got.Total != len(want) || got.Truncated || !reflect.DeepEqual(got.Changes, want) {
		t.Fatalf("list = %+v, changes = %+v", got, got.Changes)
	}
	p := "gone"
	deleted := diffCall(t, root, base, &p)
	if deleted.Patch == nil || !strings.Contains(*deleted.Patch, "-old\n") || deleted.WorktreeDiffList != nil {
		t.Fatalf("deleted patch = %+v", deleted)
	}
	if after := diffGitState(t, root); !reflect.DeepEqual(before, after) {
		t.Fatalf("diff changed git state: %q -> %q", before, after)
	}
}

func TestWorktreeDiffRefusesConfiguredFilter(t *testing.T) {
	root, base := diffFixture(t, map[string]string{"a": "original"})
	fixtureGit(t, root, "config", "filter.fixture.clean", "false")
	diffRefuses(t, root, base, nil, 40000, ErrWorktreeDiffFilter)
}

func TestWorktreeDiffRunsNoExternalDiffOrTextconv(t *testing.T) {
	for _, cfg := range []string{"diff.fixture.command", "diff.fixture.textconv"} {
		t.Run(cfg, func(t *testing.T) {
			root, base := diffFixture(t, map[string]string{".gitattributes": "a diff=fixture\n", "a": "original\n"})
			marker := filepath.Join(root, "marker")
			driver := filepath.Join(root, "driver")
			if err := os.WriteFile(driver, []byte("#!/bin/sh\n: > "+fmt.Sprintf("%q", marker)+"\nprintf 'driver ran\\n'\n"), 0700); err != nil {
				t.Fatal(err)
			}
			fixtureGit(t, root, "config", cfg, driver)
			mustWrite(t, filepath.Join(root, "a"), "changed\n")
			p := "a"
			out, err := WorktreeDiff(boundedTestContext(t), root, base, &p, WorktreeDiffCaps{MaxChars: 40000})
			if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("configured %s ran: %v", cfg, err)
			}
			if err != nil || out.Patch == nil || !strings.Contains(*out.Patch, "+changed\n") {
				t.Fatalf("patch = %+v, %v", out, err)
			}
		})
	}
}

func TestWorktreeDiffRefusesBadBase(t *testing.T) {
	root, base := diffFixture(t, nil)
	for _, bad := range []string{"dev", "--output=/tmp/x", base[:39], strings.Repeat("A", 40), strings.Repeat("g", 40)} {
		t.Run(bad, func(t *testing.T) {
			before := diffGitState(t, root)
			func() {
				realGit := worktreeGit
				defer func() { worktreeGit = realGit }()
				worktreeGit = func() (string, error) {
					t.Fatal("bad base reached git")
					return "", nil
				}
				out, err := WorktreeDiff(boundedTestContext(t), root, bad, nil, WorktreeDiffCaps{MaxChars: 40000})
				if !errors.Is(err, ErrWorktreeDiffBadBase) || out != (WorktreeDiffResult{}) {
					t.Fatalf("bad base returned %+v (%v)", out, err)
				}
			}()
			if after := diffGitState(t, root); !reflect.DeepEqual(before, after) {
				t.Fatalf("bad base refusal changed git state: %q -> %q", before, after)
			}
		})
	}
}

func TestWorktreeDiffRefusesTraversalPaths(t *testing.T) {
	root, base := diffFixture(t, nil)
	for _, path := range []string{"../x", "/etc/hosts", "-p", "", "a/../b", ".", "a\x00b"} {
		t.Run(path, func(t *testing.T) {
			diffRefuses(t, root, base, &path, 40000, ErrWorktreeDiffBadPath)
		})
	}
}

func TestWorktreeDiffCapsAndFlagsTruncation(t *testing.T) {
	root, base := diffFixture(t, nil)
	for i := 256; i >= 0; i-- {
		mustWrite(t, filepath.Join(root, fmt.Sprintf("change-%03d", i)), "new")
	}
	out := diffCall(t, root, base, nil)
	if len(out.Changes) != 256 || out.Total != 257 || !out.Truncated ||
		out.Changes[0].Path != "change-000" || out.Changes[255].Path != "change-255" {
		t.Fatalf("cap: listed=%d total=%d truncated=%v", len(out.Changes), out.Total, out.Truncated)
	}
}

func TestWorktreeDiffPatchOverCapRefuses(t *testing.T) {
	root, base := diffFixture(t, map[string]string{"a": "base\n"})
	mustWrite(t, filepath.Join(root, "a"), strings.Repeat("é", 1100)+"\n")
	p := "a"
	diffRefuses(t, root, base, &p, 1000, ErrWorktreeDiffPatchCap)
}

func TestWorktreeDiffLiteralPathAndSymlink(t *testing.T) {
	root, base := diffFixture(t, map[string]string{"*.secret": "base\n", "other.secret": "other\n"})
	mustWrite(t, filepath.Join(root, "other.secret"), "must not appear\n")
	outside := filepath.Join(t.TempDir(), "outside")
	mustWrite(t, outside, "outside file bytes must not appear")
	p := "*.secret"
	if err := os.Remove(filepath.Join(root, p)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, p)); err != nil {
		t.Fatal(err)
	}
	out := diffCall(t, root, base, &p)
	if out.Patch == nil || !strings.Contains(*out.Patch, outside) || strings.Contains(*out.Patch, "must not appear") {
		t.Fatalf("single symlink patch = %+v %v", out, out.Patch)
	}
	child := filepath.Join(root, "non-repo")
	mustMkdir(t, child)
	diffRefuses(t, child, base, nil, 40000, ErrWorktreeDiffUnavailable)
}

func TestWorktreeDiffHonorsCanceledCall(t *testing.T) {
	root, base := diffFixture(t, nil)
	before := diffGitState(t, root)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	out, err := WorktreeDiff(ctx, root, base, nil, WorktreeDiffCaps{MaxChars: 40000})
	if !errors.Is(err, ErrWorktreeDiffUnavailable) || out != (WorktreeDiffResult{}) || !reflect.DeepEqual(before, diffGitState(t, root)) {
		t.Fatalf("canceled diff changed state or returned wrong refusal: %+v %v", out, err)
	}
}
