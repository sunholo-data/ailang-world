package broker

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestExecMktempUnderWorldTMPDIR verifies Row 317's TMPDIR/mktemp contract:
// 1. `mktemp` and `mktemp -d` inside Workspace.Exec create temp files strictly
//    under the episode's canonical <cache>/tmp directory, never /tmp.
// 2. A symlinked StateDir is canonicalized so TMPDIR resolves cleanly.
// 3. A pre-existing non-writable (0500) <cache>/tmp is restored to 0700 before
//    execution so mktemp still succeeds.
// 4. A symlinked <cache>/tmp is refused fail-closed before any child runs.
func TestExecMktempUnderWorldTMPDIR(t *testing.T) {
	if _, err := exec.LookPath("mktemp"); err != nil {
		t.Skip("mktemp unavailable")
	}
	tmp := t.TempDir()
	realTmp, err := filepath.EvalSymlinks(tmp)
	if err != nil {
		t.Fatal(err)
	}
	worktree := filepath.Join(realTmp, "ws", "ep-mktemp")
	stateReal := filepath.Join(realTmp, "state-real")
	stateLink := filepath.Join(realTmp, "state-link")
	home := filepath.Join(realTmp, "home")
	for _, d := range []string{worktree, stateReal, home} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(stateReal, stateLink); err != nil {
		t.Fatal(err)
	}

	script := filepath.Join(realTmp, "use_mktemp.sh")
	body := "#!/bin/sh\nset -eu\nf=$(mktemp)\nd=$(mktemp -d)\necho \"TMPDIR=$TMPDIR\"\necho \"FILE=$f\"\necho \"DIR=$d\"\nprintf ok > \"$f\"\nprintf ok > \"$d/probe\"\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	prof := testOuterContainerProfile(t, script)

	h, err := NewExecHandler(ExecHandlerConfig{
		Profile:            prof,
		Episode:            "ep-mktemp",
		Worktree:           worktree,
		WorkspaceRoot:      filepath.Join(realTmp, "ws"),
		StateDir:           stateLink, // symlinked StateDir must canonicalize
		OperatorHome:       home,
		EphemeralContainer: true,
		ExecSandboxMode:    ExecSandboxOuterContainer,
	})
	if err != nil {
		t.Fatalf("NewExecHandler: %v", err)
	}
	wantTmpDir := filepath.Join(stateReal, "exec-cache", "ep-mktemp", prof.Project, "tmp")

	// Pre-create <cache>/tmp with 0500 to prove ensureExecTmpDir restores 0700.
	if err := os.MkdirAll(wantTmpDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(wantTmpDir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(wantTmpDir, 0o700) })

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	payload, _ := json.Marshal(map[string]any{"command": "run"})
	out, err := h.Execute(ctx, EffectRequest{Effect: EffectWorkspaceExec, Scope: WorkspaceScope}, payload)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	var res execResult
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("unmarshal execResult: %v (%s)", err, out)
	}
	if res.ExitCode == nil || *res.ExitCode != 0 {
		t.Fatalf("mktemp script exited %v, stderr=%q stdout=%q", res.ExitCode, res.Stderr, res.Stdout)
	}
	if !strings.Contains(res.Stdout, "TMPDIR="+wantTmpDir+"\n") {
		t.Fatalf("expected canonical TMPDIR=%s, got stdout:\n%s", wantTmpDir, res.Stdout)
	}
	if !strings.Contains(res.Stdout, "FILE="+wantTmpDir+"/") || !strings.Contains(res.Stdout, "DIR="+wantTmpDir+"/") {
		t.Fatalf("mktemp did not place outputs inside %s:\n%s", wantTmpDir, res.Stdout)
	}

	// Replace <cache>/tmp with a symlink -> both prepareCache and prepareExecLongCache refuse fail-closed.
	if err := os.RemoveAll(wantTmpDir); err != nil {
		t.Fatal(err)
	}
	escape := filepath.Join(realTmp, "escape")
	if err := os.MkdirAll(escape, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(escape, wantTmpDir); err != nil {
		t.Fatal(err)
	}
	beforeSpawns := h.Spawns()
	if _, err := h.Execute(ctx, EffectRequest{Effect: EffectWorkspaceExec, Scope: WorkspaceScope}, payload); err == nil {
		t.Fatal("expected refusal for symlinked <cache>/tmp, got nil")
	}
	if h.Spawns() != beforeSpawns {
		t.Fatalf("symlinked <cache>/tmp spawned a child: %d -> %d", beforeSpawns, h.Spawns())
	}
	if err := prepareExecLongCache(filepath.Dir(wantTmpDir), prof); err == nil {
		t.Fatal("prepareExecLongCache accepted symlinked <cache>/tmp")
	}
}
