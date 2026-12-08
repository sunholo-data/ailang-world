package main

// `ailang-worldd episode export-patch <episode>` exports a read-only unified
// git patch from an episode's worktree without modifying the worktree, pushing
// to any remote, or prompting `/dev/tty` (safe for unattended mission-loop
// handoff). All git invocations route through `worktree.Output`.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sunholo-data/ailang-world/host/verbs"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

const episodeExportPatchSchema = "world/episode-export-patch/v1"

const episodeExportPatchHelp = `usage: ailang-worldd episode export-patch <episode> [--out <file>] [--base <rev>] [--workspace-root <dir>] [--include-untracked] [--json]

Exports a unified git patch from an episode's worktree. Purely read-only and
unattended: never modifies the worktree or git index, never pushes to any
remote, and never prompts /dev/tty.

  --out <file>           write the patch atomically (mode 0600) to <file>
  --base <rev>           base git revision to diff against (default HEAD)
  --workspace-root <dir> workspace root holding <episode> (default ~/.ailang/world-ws)
  --include-untracked    also include untracked non-ignored files without mutating the index
  --json                 print JSON metadata summary to stdout

Exits 0 even when the patch is empty (patch_bytes: 0).
`

type exportPatchResult struct {
	Schema         string   `json:"schema"`
	Episode        string   `json:"episode"`
	Worktree       string   `json:"worktree"`
	Base           string   `json:"base"`
	HeadSHA        string   `json:"head_sha"`
	PatchBytes     int      `json:"patch_bytes"`
	PatchSHA256    string   `json:"patch_sha256"`
	DiffStat       string   `json:"diff_stat"`
	UntrackedFiles []string `json:"untracked_files,omitempty"`
	OutFile        string   `json:"out_file,omitempty"`
	Patch          string   `json:"patch,omitempty"`
}

func runEpisodeExportPatch(args []string, stdout, stderr io.Writer) int {
	def := defaultWorldPaths()
	fs := flag.NewFlagSet("ailang-worldd episode export-patch", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}

	outFile := fs.String("out", "", "write patch atomically (mode 0600) to this file")
	base := fs.String("base", "HEAD", "base git revision to diff against")
	wsRoot := fs.String("workspace-root", def.workspaceRoot, "workspace root")
	includeUntracked := fs.Bool("include-untracked", false, "include untracked non-ignored files without mutating index")
	asJSON := fs.Bool("json", false, "print JSON summary to stdout")

	positional, err := verbs.ParseInterleaved(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, episodeExportPatchHelp)
			return exitOK
		}
		fmt.Fprint(stderr, episodeExportPatchHelp)
		return exitUsage
	}
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "ailang-worldd episode export-patch: "+format+"\n", a...)
		return exitUsage
	}

	if len(positional) != 1 || positional[0] == "" {
		fmt.Fprint(stderr, episodeExportPatchHelp)
		return exitUsage
	}
	ep := positional[0]
	if !workspaceEpisodePattern.MatchString(ep) {
		return fail("invalid episode id %q (must match %s)", ep, workspaceEpisodePattern)
	}

	baseRev := *base
	if baseRev == "" {
		baseRev = "HEAD"
	}
	if strings.HasPrefix(baseRev, "-") || strings.ContainsAny(baseRev, "\x00\r\n") || strings.TrimSpace(baseRev) != baseRev {
		return fail("invalid --base revision %q", baseRev)
	}

	if *wsRoot == "" {
		return fail("--workspace-root must not be empty")
	}
	wsRootAbs, err := filepath.Abs(*wsRoot)
	if err != nil {
		return fail("--workspace-root: %v", err)
	}
	wt := filepath.Join(wsRootAbs, ep)
	relCheck, err := filepath.Rel(wsRootAbs, wt)
	if err != nil || relCheck != ep || strings.HasPrefix(relCheck, "..") {
		return fail("invalid episode worktree path for %q", ep)
	}
	info, err := os.Stat(wt)
	if err != nil || !info.IsDir() {
		return fail("worktree %s does not exist", wt)
	}
	if _, err := os.Stat(filepath.Join(wt, ".git")); err != nil {
		return fail("worktree %s is not a git repository", wt)
	}

	ctx, cancel := context.WithTimeout(context.Background(), worktree.Timeout)
	defer cancel()

	headOut, err := worktree.Output(ctx, "git", []string{"-C", wt, "-c", "core.fsmonitor=false", "rev-parse", "HEAD"})
	if err != nil {
		return fail("resolve HEAD in %s: %v", wt, err)
	}
	headSHA := strings.TrimSpace(headOut)

	patch, err := worktree.Output(ctx, "git", []string{"-C", wt, "-c", "core.fsmonitor=false", "diff", "--binary", baseRev, "--"})
	if err != nil {
		return fail("git diff %s in %s: %v", baseRev, wt, err)
	}

	diffStatOut, err := worktree.Output(ctx, "git", []string{"-C", wt, "-c", "core.fsmonitor=false", "diff", "--stat", baseRev, "--"})
	if err != nil {
		return fail("git diff --stat %s in %s: %v", baseRev, wt, err)
	}
	diffStat := strings.TrimRight(diffStatOut, "\r\n")

	var untrackedFiles []string
	if *includeUntracked {
		untrackedOut, err := worktree.Output(ctx, "git", []string{"-C", wt, "-c", "core.fsmonitor=false", "ls-files", "--others", "--exclude-standard", "-z"})
		if err != nil {
			return fail("list untracked files in %s: %v", wt, err)
		}
		for _, entry := range strings.Split(untrackedOut, "\x00") {
			if entry == "" {
				continue
			}
			untrackedFiles = append(untrackedFiles, entry)
		}
		sort.Strings(untrackedFiles)
		if len(untrackedFiles) > 0 {
			var extra strings.Builder
			for _, rel := range untrackedFiles {
				section, err := formatUntrackedUnifiedDiff(wt, rel)
				if err != nil {
					return fail("read untracked file %q: %v", rel, err)
				}
				if section == "" {
					continue
				}
				extra.WriteString(section)
			}
			if extra.Len() > 0 {
				if patch != "" && !strings.HasSuffix(patch, "\n") {
					patch += "\n"
				}
				patch += extra.String()
			}
		}
	}

	patchBytes := []byte(patch)
	sum := sha256.Sum256(patchBytes)
	patchSHA := "sha256:" + hex.EncodeToString(sum[:])

	outPath := ""
	if *outFile != "" {
		outPath, err = filepath.Abs(*outFile)
		if err != nil {
			return fail("--out: %v", err)
		}
		if err := writePatchAtomic0600(outPath, patchBytes); err != nil {
			return fail("%v", err)
		}
	}

	if *asJSON {
		res := exportPatchResult{
			Schema:         episodeExportPatchSchema,
			Episode:        ep,
			Worktree:       wt,
			Base:           baseRev,
			HeadSHA:        headSHA,
			PatchBytes:     len(patchBytes),
			PatchSHA256:    patchSHA,
			DiffStat:       diffStat,
			UntrackedFiles: untrackedFiles,
			OutFile:        outPath,
		}
		if outPath == "" {
			res.Patch = patch
		}
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(res); err != nil {
			return fail("encode json: %v", err)
		}
		return exitOK
	}

	if outPath != "" {
		fmt.Fprintf(stdout, "exported patch for %s (%d bytes, %s) -> %s\n", ep, len(patchBytes), patchSHA, outPath)
		return exitOK
	}

	if len(patchBytes) > 0 {
		if _, err := stdout.Write(patchBytes); err != nil {
			return fail("write stdout: %v", err)
		}
	}
	return exitOK
}

// formatUntrackedUnifiedDiff constructs a read-only git-style unified diff for
// an untracked regular file without mutating the git index.
func formatUntrackedUnifiedDiff(worktreeDir, relSlash string) (string, error) {
	fullPath := filepath.Join(worktreeDir, filepath.FromSlash(relSlash))
	info, err := os.Lstat(fullPath)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", nil
	}
	if info.Size() > int64(worktree.MaxStdout) {
		return "", fmt.Errorf("file size %d exceeds bound %d", info.Size(), worktree.MaxStdout)
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return "", err
	}

	mode := "100644"
	if info.Mode().Perm()&0o111 != 0 {
		mode = "100755"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "diff --git a/%s b/%s\n", relSlash, relSlash)
	fmt.Fprintf(&b, "new file mode %s\n", mode)
	if len(data) == 0 {
		return b.String(), nil
	}
	sample := data
	if len(sample) > 8000 {
		sample = sample[:8000]
	}
	if bytes.IndexByte(sample, 0) >= 0 {
		fmt.Fprintf(&b, "Binary files /dev/null and b/%s differ\n", relSlash)
		return b.String(), nil
	}

	b.WriteString("--- /dev/null\n")
	fmt.Fprintf(&b, "+++ b/%s\n", relSlash)

	hasTrailingNL := data[len(data)-1] == '\n'
	text := string(data)
	if hasTrailingNL {
		text = text[:len(text)-1]
	}
	lines := strings.Split(text, "\n")
	if len(lines) == 1 {
		b.WriteString("@@ -0,0 +1 @@\n")
	} else {
		fmt.Fprintf(&b, "@@ -0,0 +1,%d @@\n", len(lines))
	}
	for _, line := range lines {
		b.WriteByte('+')
		b.WriteString(line)
		b.WriteByte('\n')
	}
	if !hasTrailingNL {
		b.WriteString("\\ No newline at end of file\n")
	}
	return b.String(), nil
}

// writePatchAtomic0600 writes data to a temporary file beside path with mode
// 0600, syncs it, and renames it atomically over path.
func writePatchAtomic0600(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if err := os.Chmod(name, 0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		return fmt.Errorf("chmod %s: %w", path, err)
	}
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(name, path)
	}
	if err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
