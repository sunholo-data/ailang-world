package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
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

func packageWorkerArgs(o mintOptions, specs []string) []string {
	args := []string{o.episode, "--db", o.db, "--workspace-root", o.wsRoot, "--out", o.outPath, "--ttl", strconv.FormatInt(o.ttl, 10)}
	for _, spec := range specs {
		args = append(args, "--grant", spec)
	}
	return args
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

func retireGitMarkerOnRead(t *testing.T, marker string) func() {
	t.Helper()
	if err := os.Remove(marker); err != nil {
		t.Fatalf("remove Git marker: %v", err)
	}
	if err := syscall.Mkfifo(marker, 0o600); err != nil {
		t.Fatalf("mkfifo Git marker: %v", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	readDone, writerDone := make(chan struct{}), make(chan error, 1)
	go func() {
		retry := time.NewTicker(time.Millisecond)
		defer retry.Stop()
		// A nonblocking write-only open succeeds only once the real reader is opening the FIFO.
		var writer *os.File
		var err error
		for ctx.Err() == nil {
			writer, err = os.OpenFile(marker, os.O_WRONLY|syscall.O_NONBLOCK, 0)
			if !errors.Is(err, syscall.ENXIO) {
				break
			}
			select {
			case <-ctx.Done():
			case <-retry.C:
			}
		}
		header := "gitdir: "
		if writer == nil {
			// Release any reader arriving at the deadline with an invalid header.
			fallback, openErr := os.OpenFile(marker, os.O_RDWR|syscall.O_NONBLOCK, 0)
			writer, header, err = fallback, "invalid\n", errors.Join(ctx.Err(), err, openErr)
		}
		if removeErr := os.Remove(marker); removeErr != nil {
			header, err = "invalid\n", errors.Join(err, removeErr)
		}
		if writer != nil {
			_, writeErr := writer.WriteString(header)
			// Keep the writer open until the reader returns from open and read.
			select {
			case <-readDone:
			case <-time.After(5 * time.Second):
				err = errors.Join(err, errors.New("Git marker reader did not return"))
			}
			err = errors.Join(err, writeErr, writer.Close())
		}
		writerDone <- err
	}()
	return func() {
		t.Helper()
		close(readDone)
		cancel()
		select {
		case err := <-writerDone:
			if err != nil {
				t.Fatalf("serve one-read Git marker: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("Git marker writer did not finish")
		}
	}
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
	specs := []string{"Workspace.Read=worktree:50", packageWriteSpec, "Workspace.Delete=package:packages/san:5"}
	guide, err := os.ReadFile("../../docs/QUICKSTART.md")
	if err != nil {
		t.Fatal(err)
	}
	docOpts := mintOptions{episode: `"$PACKAGE_EPISODE"`, db: `"$WORLD_DB"`, wsRoot: `"$WORLD_WS"`, outPath: `"$WORKER_SESSION"`, ttl: o.ttl}
	command := "ailang-worldd session new " + strings.Join(packageWorkerArgs(docOpts, specs), " ")
	if !strings.Contains(strings.Join(strings.Fields(strings.ReplaceAll(string(guide), "\\\n", "")), " "), "```sh "+command+" ```") {
		t.Fatalf("Quickstart worker command differs from fixture: %s", command)
	}
	env, opens := countingPackageTerminal()
	var publicErr bytes.Buffer
	if rc := runSessionNew(packageWorkerArgs(o, specs), io.Discard, &publicErr, env); rc != exitUsage || *opens != 0 ||
		!strings.Contains(publicErr.String(), "reserved scope cannot be issued") {
		t.Fatalf("documented worker request escaped the public cut: rc=%d opens=%d stderr=%s", rc, *opens, &publicErr)
	}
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
		{"parent-changed-during-review", "y\n", "authority: approved package review changed"},
		{"incompatible-daemon-root", "y\n", "PackageScopeDenied: module-root"},
		{"census-changed-after-prompt", "y\n", "reviewed worktree or reservation census changed"},
		{"worktree-inode-changed", "y\n", "reviewed worktree or reservation census changed"},
		{"git-marker-lost-after-prompt", "y\n", "reviewed worktree or reservation census changed"},
		{"git-marker-lost-before-review", "n\n", ""},
		{"out-privacy-changed", "y\n", "the --out directory must be private"},
		{"preset-forbidden", "n\n", "package worker grants require explicit --grant specs without --preset"},
		{"explicit-package-required", "n\n", "package worker needs an explicit package scope"},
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
			var census []store.PackageReservation
			dir := filepath.Join(f.ws, o.episode)
			marker := filepath.Join(dir, ".git")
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
				case "census-changed-after-prompt":
					review, err := broker.ReviewPackageReservation(dir, "package:packages/other", "")
					must(err)
					other, _, err := review.Create()
					must(err)
					// Change only the durable reservation census, without minting another credential.
					db, err := sql.Open("sqlite", credPath)
					must(err)
					defer db.Close()
					_, err = db.ExecContext(ctx, `INSERT INTO package_reservations VALUES (?, ?, ?, ?, ?, ?)`,
						o.episode, other.Scope, other.ParentDev, other.ParentIno, other.RootDev, other.RootIno)
					must(err)
					census, err = ro.ListPackageReservations(ctx, o.episode)
					must(err)
				case "worktree-inode-changed":
					must(os.Rename(dir, dir+"-old"))
					must(os.Mkdir(dir, 0o700))
					must(os.Rename(filepath.Join(dir+"-old", ".git"), marker))
					must(os.Rename(filepath.Join(dir+"-old", "packages"), parent))
				case "git-marker-lost-after-prompt":
					must(os.Remove(marker))
				case "out-privacy-changed":
					must(os.Chmod(filepath.Dir(o.outPath), 0o755))
				}
			}
			moduleRoot, preset, grants := "", "", specs
			opens, wantOpens := 0, 1
			switch tc.name {
			case "incompatible-daemon-root":
				moduleRoot, wantOpens = f.repo, 0
			case "preset-forbidden":
				preset, wantOpens = "se-tools", 0
			case "explicit-package-required":
				grants, wantOpens = specs[:1], 0
			}
			env := sessionEnv{now: func() int64 { return now }, openTerminal: func() (io.ReadWriteCloser, error) {
				opens++
				return term, nil
			}}
			var stdout bytes.Buffer
			var joinMarkerWriter func()
			if tc.name == "git-marker-lost-before-review" {
				tc.refusal, wantOpens = fmt.Sprintf("cannot verify linked Git episode %q", dir), 0
				joinMarkerWriter = retireGitMarkerOnRead(t, marker)
			}
			err = runStagedPackageSessionNew(o, preset, grants, moduleRoot, &stdout, env)
			if joinMarkerWriter != nil {
				joinMarkerWriter()
				if _, err := os.Lstat(marker); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("review changed the retired Git marker: stat error %v", err)
				}
			}
			reservations, readErr := ro.ListPackageReservations(ctx, o.episode)
			must(readErr)
			rows := f.rows(t)
			retained := tc.name == "out-privacy-changed"
			if tc.refusal != "" {
				if err == nil || err.Error() != tc.refusal || opens != wantOpens || stdout.Len() != 0 {
					t.Fatalf("want refusal %q, %d tty opens and empty stdout; got error %v, %d opens and %d stdout bytes", tc.refusal, wantOpens, err, opens, stdout.Len())
				}
				if !slices.Equal(rows, before) || (!retained && !slices.Equal(reservations, census)) {
					t.Fatal("refusal changed credentials or the reservation census")
				}
				if tc.name == "worktree-inode-changed" || tc.name == "git-marker-lost-before-review" {
					current, err := os.Stat(parent)
					if err != nil || !os.SameFile(info, current) {
						t.Fatalf("package parent changed: %v", err)
					}
				}
				for _, path := range []string{leaf, o.outPath, filepath.Join(parent+"-old", "san")} {
					if retained && path == leaf {
						continue
					}
					if _, err := os.Lstat(path); !os.IsNotExist(err) {
						t.Fatalf("refused review created %q: stat error %v", path, err)
					}
				}
				if !retained {
					return
				}
			} else {
				must(err)
			}
			leafInfo, err := os.Lstat(leaf)
			must(err)
			if !leafInfo.IsDir() {
				t.Fatalf("committed leaf %q is not a directory", leaf)
			}
			rootID := leafInfo.Sys().(*syscall.Stat_t)
			want := store.PackageReservation{Scope: "package:packages/san", ParentDev: uint64(parentID.Dev), ParentIno: parentID.Ino,
				RootDev: uint64(rootID.Dev), RootIno: rootID.Ino}
			if !slices.Equal(reservations, []store.PackageReservation{want}) {
				t.Fatalf("committed identity differs from reviewed parent and created leaf: %+v", reservations)
			}
			if retained {
				return
			}
			token, err := os.ReadFile(o.outPath)
			must(err)
			outInfo, err := os.Stat(o.outPath)
			must(err)
			if outInfo.Mode().Perm() != 0o600 || !isHex64(string(token)) || bytes.Contains(stdout.Bytes(), token) || strings.Contains(term.Output(), string(token)) {
				t.Fatal("expected the token only in a 0600 output file")
			}
			if len(rows) != len(before)+1 || !slices.ContainsFunc(rows, func(row store.SessionRow) bool {
				return row.EpisodeID == o.episode && row.CreatedAt == 2000 && row.ExpiresAt == 2060
			}) {
				t.Fatalf("expected one worker minted on the post-confirmation clock: %+v", rows)
			}
		})
	}
}

func TestPackageTokenFileExclusive(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := writeTokenFileWith(root.OpenFile, "token", "original"); err != nil {
		t.Fatal(err)
	}
	if err := writeTokenFileWith(root.OpenFile, "token", "replacement"); !errors.Is(err, os.ErrExist) {
		t.Fatalf("occupied token path: want os.ErrExist, got %v", err)
	}
	got, err := root.ReadFile("token")
	info, statErr := root.Stat("token")
	if err != nil || statErr != nil || string(got) != "original" || info.Mode().Perm() != 0o600 {
		t.Fatalf("occupied token path changed: bytes %q, info %v, errors %v / %v", got, info, err, statErr)
	}
}
