package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/container"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestEphemeralContainerServeRefusesOnHost(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "never-opened.db")
	wsRoot := filepath.Join(tmp, "ws")
	if err := os.MkdirAll(wsRoot, 0o700); err != nil {
		t.Fatal(err)
	}

	var out, errw bytes.Buffer
	code := run([]string{"serve", "--ephemeral-container", "--db", dbPath, "--workspace-root", wsRoot}, &out, &errw)
	if code == exitOK {
		t.Fatalf("serve --ephemeral-container unexpectedly succeeded on host")
	}
	if !strings.Contains(errw.String(), "ephemeral-container") {
		t.Fatalf("stderr = %q, want ephemeral-container refusal", errw.String())
	}
	if _, err := os.Stat(dbPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("serve --ephemeral-container touched %s before gate refusal (err=%v)", dbPath, err)
	}
}

func TestEphemeralContainerEpisodeStartRefusesBeforeDBOrTTY(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "never-opened.db")
	wsRoot := filepath.Join(tmp, "ws")
	if err := os.MkdirAll(wsRoot, 0o700); err != nil {
		t.Fatal(err)
	}

	ttyOpened := false
	env := sessionEnv{
		openTerminal: func() (io.ReadWriteCloser, error) {
			ttyOpened = true
			return nil, errors.New("terminal must not be opened")
		},
		now:   func() int64 { return 1700000000 },
		after: time.After,
	}

	// Ensure failing gate even if tests run inside a Linux container.
	orig := episodeContainerGate
	episodeContainerGate = func(addr, db, creds, ws string) error {
		return container.CheckGate(container.ContainerEnv{
			GOOS:            "darwin",
			Addr:            addr,
			RootReadOnly:    false,
			DBPath:          db,
			CredentialsPath: creds,
			WorkspaceRoot:   ws,
		})
	}
	t.Cleanup(func() { episodeContainerGate = orig })

	var out, errw bytes.Buffer
	code := runEpisodeStart([]string{
		"ep1", "--ephemeral-container",
		"--db", dbPath,
		"--workspace-root", wsRoot,
		"--addr", "127.0.0.1:7644",
	}, &out, &errw, env)
	if code == exitOK {
		t.Fatalf("episode start --ephemeral-container succeeded despite gate refusal")
	}
	if !strings.Contains(errw.String(), "ephemeral-container") {
		t.Fatalf("stderr = %q, want ephemeral-container refusal", errw.String())
	}
	if ttyOpened {
		t.Fatalf("episode start --ephemeral-container opened terminal despite gate refusal")
	}
	if _, err := os.Stat(dbPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("episode start --ephemeral-container touched %s despite gate refusal (err=%v)", dbPath, err)
	}
}

func TestInitSeed_BasicAndReplace(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "world-seed")
	var out, errw bytes.Buffer
	code := run([]string{"init-seed", "--out", outDir}, &out, &errw)
	if code != exitOK {
		t.Fatalf("init-seed exited %d: stderr=%s", code, errw.String())
	}
	dbPath := filepath.Join(outDir, "world.db")
	credPath := filepath.Join(outDir, "credentials.db")
	for _, p := range []string{dbPath, credPath} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatalf("expected seed file %s: %v", p, err)
		}
		if info.Mode().Perm() != 0o444 {
			t.Fatalf("seed file %s mode = %o, want 0444", p, info.Mode().Perm())
		}
	}
	// Verify credentials store is readable read-only.
	ro, err := store.OpenCredentialsReadOnly(credPath)
	if err != nil {
		t.Fatalf("OpenCredentialsReadOnly(%s): %v", credPath, err)
	}
	_ = ro.Close()

	// Running again without --replace must refuse.
	out.Reset()
	errw.Reset()
	if code := run([]string{"init-seed", "--out", outDir}, &out, &errw); code != exitUsage {
		t.Fatalf("second init-seed without --replace exited %d, want %d (stderr=%s)", code, exitUsage, errw.String())
	}

	// Running with --replace must succeed.
	out.Reset()
	errw.Reset()
	if code := run([]string{"init-seed", "--out", outDir, "--replace"}, &out, &errw); code != exitOK {
		t.Fatalf("init-seed --replace exited %d: stderr=%s", code, errw.String())
	}
}

func TestInitSeed_ManifestRequiresAilangBin(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "world-seed")
	var out, errw bytes.Buffer
	code := run([]string{"init-seed", "--out", outDir, "--manifest", "packages/se-tools/transitions.json"}, &out, &errw)
	if code != exitUsage {
		t.Fatalf("init-seed --manifest without --ailang-bin exited %d, want %d", code, exitUsage)
	}
	if !strings.Contains(errw.String(), "--ailang-bin") {
		t.Fatalf("stderr = %q, want mention of --ailang-bin", errw.String())
	}
}

func TestTaskBridgeServeRefusesWithoutEphemeralContainer(t *testing.T) {
	tmp := t.TempDir()
	wsRoot := filepath.Join(tmp, "ws")
	if err := os.MkdirAll(wsRoot, 0o700); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name string
		args []string
		db   string
	}{
		{
			name: "ws-flag",
			db:   filepath.Join(tmp, "never-ws.db"),
			args: []string{"serve", "--db", filepath.Join(tmp, "never-ws.db"), "--workspace-root", wsRoot, "--taskbridge-ws", "ws://127.0.0.1:8765/bridge"},
		},
		{
			name: "unix-flag",
			db:   filepath.Join(tmp, "never-unix.db"),
			args: []string{"serve", "--db", filepath.Join(tmp, "never-unix.db"), "--workspace-root", wsRoot, "--taskbridge-ws", "unix:///tmp/ple.sock"},
		},
		{
			name: "ports-flag",
			db:   filepath.Join(tmp, "never-ports.db"),
			args: []string{"serve", "--db", filepath.Join(tmp, "never-ports.db"), "--workspace-root", wsRoot, "--taskbridge-mcp-ports", "8001,8002"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errw bytes.Buffer
			code := run(tc.args, &out, &errw)
			if code == exitOK {
				t.Fatalf("serve %v unexpectedly succeeded without --ephemeral-container", tc.args)
			}
			if !strings.Contains(errw.String(), "ephemeral-container") {
				t.Fatalf("stderr = %q, want ephemeral-container refusal", errw.String())
			}
			if _, err := os.Stat(tc.db); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("serve touched DB %s before refusing taskbridge flag (err=%v)", tc.db, err)
			}
		})
	}
}
