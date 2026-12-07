package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/store"
)

const packageWriteSpec = "Workspace.Write=package:packages/san:20"

func packageReuseFixture(t *testing.T) (episodeFixture, mintOptions) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatal(err)
	}
	// The physical review refuses symlinked ancestors, and macOS's default
	// TMPDIR (/var/folders) sits under the /var -> /private/var link.
	tmp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", tmp)
	f := newEpisodeFixture(t)
	var stderr bytes.Buffer
	if rc := runSessionNew(f.args("ep1", "--grant", "Workspace.Read=worktree:1"),
		io.Discard, &stderr, testMintEnv("y\n", 1000)); rc != exitOK {
		t.Fatalf("seed linked episode: rc %d, %s", rc, &stderr)
	}
	if err := os.Mkdir(filepath.Join(f.ws, "ep1", "packages"), 0o700); err != nil {
		t.Fatal(err)
	}
	outDir := t.TempDir()
	if err := os.Chmod(outDir, 0o700); err != nil {
		t.Fatal(err)
	}
	return f, mintOptions{verb: "session new", db: f.db, wsRoot: f.ws, episode: "ep1",
		outPath: filepath.Join(outDir, "worker.session"), ttl: 60}
}

func countingPackageTerminal() (sessionEnv, *int) {
	opens := 0
	env := testMintEnv("y\n", 1000)
	open := env.openTerminal
	env.openTerminal = func() (io.ReadWriteCloser, error) {
		opens++
		return open()
	}
	return env, &opens
}

func TestPackageGrantCutCLIFence(t *testing.T) {
	t.Run("actual-session-new", func(t *testing.T) {
		f, o := packageReuseFixture(t)
		specs := []string{"Workspace.Read=worktree:50", packageWriteSpec}
		req, err := preparePackageSessionNew(o, "", specs, "")
		if err != nil || len(req.grants) != 2 || req.dir != filepath.Join(f.ws, o.episode) ||
			req.episode != o.episode || req.outPath != o.outPath || req.ttl != o.ttl {
			t.Fatalf("valid staged reuse: request %+v, error %v", req, err)
		}
		ro, err := store.OpenCredentialsReadOnly(req.credPath)
		if err != nil {
			t.Fatal(err)
		}
		defer ro.Close()
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		reservations := func() []store.PackageReservation {
			rows, err := ro.ListPackageReservations(ctx, o.episode)
			if err != nil {
				t.Fatal(err)
			}
			return rows
		}
		beforeSessions, beforeReservations := f.rows(t), reservations()
		base := []string{o.episode, "--db", f.db, "--workspace-root", f.ws, "--out", o.outPath, "--ttl", "60"}
		args := append(slices.Clone(base), "--grant", specs[0], "--grant", specs[1])
		env, opens := countingPackageTerminal()
		var stdout, stderr bytes.Buffer
		want := fmt.Sprintf("ailang-worldd session new: invalid --grant %q: reserved scope cannot be issued\n", packageWriteSpec)
		for _, flags := range [][]string{args, append(slices.Clone(args), "--preset", "se-tools")} {
			stdout.Reset()
			stderr.Reset()
			rc := runSessionNew(flags, &stdout, &stderr, env)
			if rc != exitUsage || stderr.String() != want || *opens != 0 || stdout.Len() != 0 {
				t.Fatalf("want exact reserved-scope refusal and zero terminal opens: rc=%d opens=%d stderr=%q stdout=%q", rc, *opens, &stderr, &stdout)
			}
			for _, path := range []string{o.outPath, filepath.Join(req.dir, "packages", "san")} {
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Fatalf("CLI fence changed %s: stat error %v", path, err)
				}
			}
			if !slices.Equal(f.rows(t), beforeSessions) || !slices.Equal(reservations(), beforeReservations) {
				t.Fatal("CLI fence changed credentials or reservations")
			}
		}
		stderr.Reset()
		rc := runSessionNew(append(base, "--grant", specs[0]), &stdout, &stderr, env)
		token, err := os.ReadFile(o.outPath)
		if rc != exitOK || *opens != 1 || err != nil || !isHex64(string(token)) || len(f.rows(t)) != len(beforeSessions)+1 {
			t.Fatalf("ordinary reuse: rc=%d opens=%d token file error=%v stderr=%s", rc, *opens, err, &stderr)
		}
	})
}

func TestAttendedPackageMintReuse(t *testing.T) {
	f, o := packageReuseFixture(t)
	specs := []string{"Workspace.Read=worktree:50", packageWriteSpec}
	refusedBeforeTerminal := func(t *testing.T, o mintOptions, specs []string, want string) {
		t.Helper()
		env, opens := countingPackageTerminal()
		req, err := preparePackageSessionNew(o, "", specs, "")
		// In the staged assembly, only successful preparation reaches the tty.
		if err == nil {
			term, openErr := env.openTerminal()
			if openErr != nil {
				t.Fatal(openErr)
			}
			defer term.Close()
		}
		if req != nil || err == nil || !strings.Contains(err.Error(), want) || *opens != 0 {
			t.Errorf("want %q before tty; err=%v opens=%d prepared=%t", want, err, *opens, req != nil)
		}
	}
	t.Run("duplicate-raw-spec", func(t *testing.T) {
		for _, duplicate := range []string{"Workspace.Write=package:packages/san:21", "Workspace.Read=worktree:51"} {
			refusedBeforeTerminal(t, o, append(slices.Clone(specs), duplicate), "duplicate explicit --grant")
		}
	})
	t.Run("new-and-non-git", func(t *testing.T) {
		if err := os.MkdirAll(filepath.Join(f.ws, "plain", "packages"), 0o700); err != nil {
			t.Fatal(err)
		}
		for _, episode := range []string{"new", "plain"} {
			opts := o
			opts.episode, opts.repo = episode, f.repo
			refusedBeforeTerminal(t, opts, specs, "reuse-only")
		}
		opts := o
		opts.episode, opts.allowNonGit = "plain", true
		refusedBeforeTerminal(t, opts, specs, "reuse-only")
	})
	t.Run("missing-private-out", func(t *testing.T) {
		public := filepath.Join(t.TempDir(), "public")
		if err := os.Mkdir(public, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(public, 0o755); err != nil {
			t.Fatal(err)
		}
		opts := o
		opts.outPath = ""
		refusedBeforeTerminal(t, opts, specs, "requires a private --out")
		opts.outPath = filepath.Join(public, "worker.session")
		refusedBeforeTerminal(t, opts, specs, "must be private")
	})
	for _, tc := range []struct{ name, answer, refusal string }{
		{"declined", "n\n", "aborted (not confirmed)"},
		{"terminal-closed", "y", "aborted (not confirmed)"},
		{"review-and-approve", "y\n", ""},
		{"review-lock-held", "n\n", "aborted (not confirmed)"},
		{"parent-changed-during-review", "y\n", "approved package review changed"},
		{"incompatible-daemon-root", "y\n", "module-root"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, o := packageReuseFixture(t)
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			credPath, err := store.DefaultCredentialsPath(f.db)
			must(err)
			ro, err := store.OpenCredentialsReadOnly(credPath)
			must(err)
			defer ro.Close()
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			before := f.rows(t)
			dir := filepath.Join(f.ws, o.episode)
			parent, leaf := filepath.Join(dir, "packages"), filepath.Join(dir, "packages", "san")
			info, err := os.Stat(parent)
			must(err)
			parentID := info.Sys().(*syscall.Stat_t)
			term := &hookTerm{lockedTerm: lockedTerm{in: strings.NewReader(tc.answer)}}
			now := int64(1000)
			term.hook = func() {
				switch tc.name {
				case "review-and-approve":
					for _, fact := range []string{fmt.Sprintf("physical parent %q (device %d, inode %d)", parent, uint64(parentID.Dev), parentID.Ino),
						fmt.Sprintf("package root %q, leaf missing", leaf), "module root unresolved", "reservations []",
						dir, "episode ep1", strings.Join(specs, " "), "expiry +60s? [y/N]"} {
						if !strings.Contains(term.Output(), fact) {
							t.Fatalf("terminal missing reviewed fact %q before answer: %q", fact, term.Output())
						}
					}
					now = 2000
				case "review-lock-held":
					other, err := terminalEpisodeLock(credPath, o.episode, nil)
					if err == nil {
						other.Close()
						t.Fatal("competing episode lock succeeded during terminal review")
					}
					if !strings.Contains(err.Error(), "episode lock held") {
						t.Fatal(err)
					}
				case "parent-changed-during-review":
					must(os.Rename(parent, parent+"-old"))
					must(os.Mkdir(parent, 0o700))
				}
			}
			moduleRoot, opens := "", 0
			if tc.name == "incompatible-daemon-root" {
				moduleRoot = f.repo
			}
			env := sessionEnv{now: func() int64 { return now }, openTerminal: func() (io.ReadWriteCloser, error) {
				opens++
				return term, nil
			}}
			var stdout bytes.Buffer
			err = runStagedPackageSessionNew(o, "", specs, moduleRoot, &stdout, env)
			reservations, readErr := ro.ListPackageReservations(ctx, o.episode)
			must(readErr)
			rows := f.rows(t)
			if tc.refusal != "" {
				if moduleRoot != "" && opens != 0 {
					t.Fatal("incompatible module root reached the terminal")
				}
				if err == nil || !strings.Contains(err.Error(), tc.refusal) || stdout.Len() != 0 {
					t.Fatalf("want refusal %q and empty stdout, got error %v and %d stdout bytes", tc.refusal, err, stdout.Len())
				}
				if !slices.Equal(rows, before) || len(reservations) != 0 {
					t.Fatal("refused review created a credential or reservation")
				}
				for _, path := range []string{leaf, o.outPath, filepath.Join(parent+"-old", "san")} {
					if _, err := os.Lstat(path); !os.IsNotExist(err) {
						t.Fatalf("refused review created %q: stat error %v", path, err)
					}
				}
				return
			}
			must(err)
			token, err := os.ReadFile(o.outPath)
			must(err)
			outInfo, err := os.Stat(o.outPath)
			must(err)
			if outInfo.Mode().Perm() != 0o600 || !isHex64(string(token)) || bytes.Contains(stdout.Bytes(), token) || strings.Contains(term.Output(), string(token)) {
				t.Fatal("expected the token only in a 0600 output file")
			}
			leafInfo, err := os.Stat(leaf)
			must(err)
			rootID := leafInfo.Sys().(*syscall.Stat_t)
			want := store.PackageReservation{Scope: "package:packages/san", ParentDev: uint64(parentID.Dev), ParentIno: parentID.Ino,
				RootDev: uint64(rootID.Dev), RootIno: rootID.Ino}
			if !slices.Equal(reservations, []store.PackageReservation{want}) {
				t.Fatalf("committed identity differs from reviewed parent and created leaf: %+v", reservations)
			}
			if len(rows) != len(before)+1 || !slices.ContainsFunc(rows, func(row store.SessionRow) bool {
				return row.EpisodeID == o.episode && row.CreatedAt == 2000 && row.ExpiresAt == 2060
			}) {
				t.Fatalf("expected one worker minted on the post-confirmation clock: %+v", rows)
			}
		})
	}
}
