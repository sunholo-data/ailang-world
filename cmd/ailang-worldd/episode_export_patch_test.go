package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/worktree"
)

func initTestEpisodeGitRepo(t *testing.T, wsRoot, episode string) (string, string) {
	t.Helper()
	wt := filepath.Join(wsRoot, episode)
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatalf("mkdir worktree: %v", err)
	}
	ctx := context.Background()
	runGit := func(args ...string) string {
		t.Helper()
		full := append([]string{"-C", wt}, args...)
		out, err := worktree.Output(ctx, "git", full)
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(out)
	}

	runGit("init", "-b", "main")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "Test User")
	runGit("config", "commit.gpgsign", "false")

	if err := os.WriteFile(filepath.Join(wt, "hello.txt"), []byte("hello world\n"), 0o644); err != nil {
		t.Fatalf("write hello.txt: %v", err)
	}
	if err := os.WriteFile(filepath.Join(wt, ".gitignore"), []byte("ignored.log\n"), 0o644); err != nil {
		t.Fatalf("write .gitignore: %v", err)
	}
	runGit("add", "hello.txt", ".gitignore")
	runGit("commit", "-m", "initial commit")
	headSHA := runGit("rev-parse", "HEAD")
	return wt, headSHA
}

func TestEpisodeExportPatch_ModifiedTrackedStdoutAndOutFile(t *testing.T) {
	wsRoot := t.TempDir()
	ep := "ep-patch-1"
	wt, headSHA := initTestEpisodeGitRepo(t, wsRoot, ep)

	if err := os.WriteFile(filepath.Join(wt, "hello.txt"), []byte("hello world\nsecond line\n"), 0o644); err != nil {
		t.Fatalf("modify hello.txt: %v", err)
	}

	// 1. Export to stdout (raw patch).
	var stdout, stderr bytes.Buffer
	code := run([]string{"episode", "export-patch", ep, "--workspace-root", wsRoot}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("stdout export exit = %d, want %d (stderr: %s)", code, exitOK, stderr.String())
	}
	rawPatch := stdout.String()
	if !strings.Contains(rawPatch, "diff --git a/hello.txt b/hello.txt") || !strings.Contains(rawPatch, "+second line") {
		t.Fatalf("unexpected raw patch:\n%s", rawPatch)
	}

	// 2. Export to --out file and check mode 0600 and exact bytes.
	outPath := filepath.Join(t.TempDir(), "nested", "ep.patch")
	stdout.Reset()
	stderr.Reset()
	code = run([]string{"episode", "export-patch", ep, "--workspace-root", wsRoot, "--out", outPath}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("--out export exit = %d, want %d (stderr: %s)", code, exitOK, stderr.String())
	}
	info, err := os.Stat(outPath)
	if err != nil {
		t.Fatalf("stat out file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("out file mode = %04o, want 0600", perm)
	}
	gotBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read out file: %v", err)
	}
	if string(gotBytes) != rawPatch {
		t.Fatalf("out file content mismatch:\ngot:\n%s\nwant:\n%s", string(gotBytes), rawPatch)
	}
	if !strings.Contains(stdout.String(), ep) || !strings.Contains(stdout.String(), outPath) {
		t.Fatalf("unexpected --out stdout summary: %q", stdout.String())
	}

	// 3. Export with --json (without --out) and verify metadata.
	stdout.Reset()
	stderr.Reset()
	code = run([]string{"episode", "export-patch", ep, "--workspace-root", wsRoot, "--json"}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("--json export exit = %d, want %d (stderr: %s)", code, exitOK, stderr.String())
	}
	var res exportPatchResult
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal json: %v (raw: %s)", err, stdout.String())
	}
	wantSum := sha256.Sum256([]byte(rawPatch))
	wantSHA := "sha256:" + hex.EncodeToString(wantSum[:])
	if res.Schema != episodeExportPatchSchema {
		t.Errorf("schema = %q, want %q", res.Schema, episodeExportPatchSchema)
	}
	if res.Episode != ep {
		t.Errorf("episode = %q, want %q", res.Episode, ep)
	}
	if res.Worktree != wt {
		t.Errorf("worktree = %q, want %q", res.Worktree, wt)
	}
	if res.Base != "HEAD" {
		t.Errorf("base = %q, want HEAD", res.Base)
	}
	if res.HeadSHA != headSHA {
		t.Errorf("head_sha = %q, want %q", res.HeadSHA, headSHA)
	}
	if res.PatchBytes != len(rawPatch) {
		t.Errorf("patch_bytes = %d, want %d", res.PatchBytes, len(rawPatch))
	}
	if res.PatchSHA256 != wantSHA {
		t.Errorf("patch_sha256 = %q, want %q", res.PatchSHA256, wantSHA)
	}
	if !strings.Contains(res.DiffStat, "hello.txt") {
		t.Errorf("diff_stat = %q, want mention of hello.txt", res.DiffStat)
	}
	if res.Patch != rawPatch {
		t.Errorf("json patch mismatch")
	}
	if res.OutFile != "" {
		t.Errorf("out_file = %q, want empty", res.OutFile)
	}

	// 4. Export with --json AND --out: out_file set, patch omitted from json.
	outPath2 := filepath.Join(t.TempDir(), "ep2.patch")
	stdout.Reset()
	stderr.Reset()
	code = run([]string{"episode", "export-patch", ep, "--workspace-root", wsRoot, "--out", outPath2, "--json"}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("--out --json exit = %d, want %d (stderr: %s)", code, exitOK, stderr.String())
	}
	var res2 exportPatchResult
	if err := json.Unmarshal(stdout.Bytes(), &res2); err != nil {
		t.Fatalf("unmarshal json 2: %v", err)
	}
	if res2.OutFile != outPath2 {
		t.Errorf("out_file = %q, want %q", res2.OutFile, outPath2)
	}
	if res2.Patch != "" {
		t.Errorf("patch should be omitted when --out is given, got %d bytes", len(res2.Patch))
	}
	if res2.PatchSHA256 != wantSHA || res2.PatchBytes != len(rawPatch) {
		t.Errorf("metadata mismatch: sha=%q bytes=%d", res2.PatchSHA256, res2.PatchBytes)
	}
}

func TestEpisodeExportPatch_CleanWorktree(t *testing.T) {
	wsRoot := t.TempDir()
	ep := "ep-clean-1"
	_, headSHA := initTestEpisodeGitRepo(t, wsRoot, ep)

	var stdout, stderr bytes.Buffer
	code := run([]string{"episode", "export-patch", ep, "--workspace-root", wsRoot}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("clean worktree exit = %d, want %d (stderr: %s)", code, exitOK, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("clean worktree stdout = %q, want empty", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"episode", "export-patch", ep, "--workspace-root", wsRoot, "--json"}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("clean worktree --json exit = %d, want %d (stderr: %s)", code, exitOK, stderr.String())
	}
	var res exportPatchResult
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal json: %v", err)
	}
	emptySum := sha256.Sum256(nil)
	wantEmptySHA := "sha256:" + hex.EncodeToString(emptySum[:])
	if res.PatchBytes != 0 {
		t.Errorf("patch_bytes = %d, want 0", res.PatchBytes)
	}
	if res.PatchSHA256 != wantEmptySHA {
		t.Errorf("patch_sha256 = %q, want %q", res.PatchSHA256, wantEmptySHA)
	}
	if res.HeadSHA != headSHA {
		t.Errorf("head_sha = %q, want %q", res.HeadSHA, headSHA)
	}
}

func TestEpisodeExportPatch_IncludeUntrackedReadOnly(t *testing.T) {
	wsRoot := t.TempDir()
	ep := "ep-untracked-1"
	wt, _ := initTestEpisodeGitRepo(t, wsRoot, ep)

	if err := os.WriteFile(filepath.Join(wt, "newfile.txt"), []byte("line one\nline two\n"), 0o644); err != nil {
		t.Fatalf("write newfile.txt: %v", err)
	}
	if err := os.WriteFile(filepath.Join(wt, "ignored.log"), []byte("should be ignored\n"), 0o644); err != nil {
		t.Fatalf("write ignored.log: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"episode", "export-patch", ep, "--workspace-root", wsRoot, "--include-untracked", "--json"}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("--include-untracked exit = %d, want %d (stderr: %s)", code, exitOK, stderr.String())
	}
	var res exportPatchResult
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal json: %v", err)
	}
	if len(res.UntrackedFiles) != 1 || res.UntrackedFiles[0] != "newfile.txt" {
		t.Fatalf("untracked_files = %v, want [newfile.txt]", res.UntrackedFiles)
	}
	if !strings.Contains(res.Patch, "diff --git a/newfile.txt b/newfile.txt") || !strings.Contains(res.Patch, "+line two") {
		t.Fatalf("patch missing untracked file content:\n%s", res.Patch)
	}
	if strings.Contains(res.Patch, "ignored.log") {
		t.Fatalf("patch must not include ignored files:\n%s", res.Patch)
	}

	// Verify git index was NOT mutated (newfile.txt is still untracked "??").
	status, err := worktree.Output(context.Background(), "git", []string{"-C", wt, "status", "--porcelain"})
	if err != nil {
		t.Fatalf("git status: %v", err)
	}
	if strings.TrimSpace(status) != "?? newfile.txt" {
		t.Fatalf("worktree index was mutated: status = %q, want %q", strings.TrimSpace(status), "?? newfile.txt")
	}
}

func TestEpisodeExportPatch_CustomBaseRev(t *testing.T) {
	wsRoot := t.TempDir()
	ep := "ep-base-1"
	wt, firstSHA := initTestEpisodeGitRepo(t, wsRoot, ep)

	if err := os.WriteFile(filepath.Join(wt, "hello.txt"), []byte("committed change\n"), 0o644); err != nil {
		t.Fatalf("write hello.txt: %v", err)
	}
	ctx := context.Background()
	if _, err := worktree.Output(ctx, "git", []string{"-C", wt, "add", "hello.txt"}); err != nil {
		t.Fatalf("git add: %v", err)
	}
	if _, err := worktree.Output(ctx, "git", []string{"-C", wt, "commit", "-m", "second commit"}); err != nil {
		t.Fatalf("git commit: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"episode", "export-patch", ep, "--workspace-root", wsRoot, "--base", firstSHA, "--json"}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("--base exit = %d, want %d (stderr: %s)", code, exitOK, stderr.String())
	}
	var res exportPatchResult
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal json: %v", err)
	}
	if res.Base != firstSHA {
		t.Errorf("base = %q, want %q", res.Base, firstSHA)
	}
	if !strings.Contains(res.Patch, "+committed change") {
		t.Errorf("patch missing diff from base %s:\n%s", firstSHA, res.Patch)
	}
}

func TestEpisodeExportPatch_RefusalsAndHelp(t *testing.T) {
	wsRoot := t.TempDir()
	ep := "ep-valid-1"
	initTestEpisodeGitRepo(t, wsRoot, ep)

	// Non-git directory inside workspace root.
	nonGitEp := "ep-nongit-1"
	if err := os.MkdirAll(filepath.Join(wsRoot, nonGitEp), 0o755); err != nil {
		t.Fatalf("mkdir non-git: %v", err)
	}

	cases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "path traversal episode",
			args: []string{"episode", "export-patch", "../escape", "--workspace-root", wsRoot},
			want: "invalid episode id",
		},
		{
			name: "slash in episode",
			args: []string{"episode", "export-patch", "a/b", "--workspace-root", wsRoot},
			want: "invalid episode id",
		},
		{
			name: "uppercase episode",
			args: []string{"episode", "export-patch", "BAD-EP", "--workspace-root", wsRoot},
			want: "invalid episode id",
		},
		{
			name: "invalid base leading dash",
			args: []string{"episode", "export-patch", ep, "--workspace-root", wsRoot, "--base", "-evil"},
			want: "invalid --base",
		},
		{
			name: "invalid base double dash option",
			args: []string{"episode", "export-patch", ep, "--workspace-root", wsRoot, "--base", "--no-index"},
			want: "invalid --base",
		},
		{
			name: "missing worktree",
			args: []string{"episode", "export-patch", "ep-does-not-exist", "--workspace-root", wsRoot},
			want: "does not exist",
		},
		{
			name: "non-git worktree",
			args: []string{"episode", "export-patch", nonGitEp, "--workspace-root", wsRoot},
			want: "not a git repository",
		},
		{
			name: "missing episode positional",
			args: []string{"episode", "export-patch", "--workspace-root", wsRoot},
			want: "usage: ailang-worldd episode export-patch",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, &stdout, &stderr)
			if code != exitUsage {
				t.Fatalf("exit = %d, want %d (stdout=%q stderr=%q)", code, exitUsage, stdout.String(), stderr.String())
			}
			if stdout.Len() != 0 {
				t.Errorf("expected empty stdout on refusal, got %q", stdout.String())
			}
			if !strings.Contains(stderr.String(), tc.want) {
				t.Errorf("stderr = %q, want substring %q", stderr.String(), tc.want)
			}
		})
	}

	// --help exits 0 and prints help.
	var stdout, stderr bytes.Buffer
	code := run([]string{"episode", "export-patch", "--help"}, &stdout, &stderr)
	if code != exitOK || !strings.Contains(stdout.String(), "usage: ailang-worldd episode export-patch") {
		t.Fatalf("--help: code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}
