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
}
