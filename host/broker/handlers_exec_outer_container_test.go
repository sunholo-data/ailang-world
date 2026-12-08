package broker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testOuterContainerProfile(t *testing.T, scriptPath string) *ExecProfile {
	t.Helper()
	raw, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	digest := hex.EncodeToString(sum[:])

	return &ExecProfile{
		Project:   "ple-test",
		Root:      ".",
		Digest:    "sha256:" + strings.Repeat("ab", 32),
		TimeoutMS: 5000,
		Path:      []string{"/usr/bin", "/bin"},
		DenyRead:  []string{"secret/**", "*.secret"},
		Commands: map[string]ExecProfileCommand{
			"run": {
				ExecCommand: ExecCommand{
					Argv:       []string{scriptPath},
					Positional: ExecPositionalRelpath,
					MaxArgs:    4,
				},
				Argv0:       scriptPath,
				Argv0SHA256: digest,
			},
		},
	}
}

func TestOuterContainerRefusedInHostMode(t *testing.T) {
	tmp := t.TempDir()
	realTmp, err := filepath.EvalSymlinks(tmp)
	if err != nil {
		t.Fatal(err)
	}
	worktree := filepath.Join(realTmp, "ws", "ep1")
	state := filepath.Join(realTmp, "state")
	home := filepath.Join(realTmp, "home")
	for _, d := range []string{worktree, state, home} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	script := filepath.Join(realTmp, "tool.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho hi\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	prof := testOuterContainerProfile(t, script)

	// 1. NewExecHandler MUST refuse outer-container when EphemeralContainer == false.
	_, err = NewExecHandler(ExecHandlerConfig{
		Profile:            prof,
		Sandbox:            nil,
		Episode:            "ep1",
		Worktree:           worktree,
		WorkspaceRoot:      filepath.Join(realTmp, "ws"),
		StateDir:           state,
		OperatorHome:       home,
		EphemeralContainer: false,
		ExecSandboxMode:    ExecSandboxOuterContainer,
	})
	if err == nil || !strings.Contains(err.Error(), "ephemeral-container") {
		t.Fatalf("NewExecHandler(host mode + outer-container) = %v, want ephemeral-container refusal", err)
	}

	// 2. StartExec MUST refuse --exec-sandbox=outer-container when EphemeralContainer == false.
	profFile := filepath.Join(realTmp, "ple-test.json")
	profJSON := map[string]any{
		"profile":    "world/exec-profile/v1",
		"project":    "ple-test",
		"root":       ".",
		"timeout_ms": 5000,
		"path":       []string{"/usr/bin", "/bin"},
		"commands": map[string]any{
			"run": map[string]any{
				"argv":     []string{script},
				"max_args": 2,
			},
		},
		"probe": []string{script},
	}
	b, _ := json.Marshal(profJSON)
	if err := os.WriteFile(profFile, b, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = StartExec(context.Background(), ExecStartupConfig{
		ProfileFiles:       []string{profFile},
		SandboxDir:         ExecSandboxOuterContainer,
		Paths:              ExecHostPaths{StateDir: state, WorkspaceRoot: filepath.Join(realTmp, "ws"), OperatorHome: home},
		EphemeralContainer: false,
	})
	if err == nil || !strings.Contains(err.Error(), "ephemeral-container") {
		t.Fatalf("StartExec(host mode + outer-container) = %v, want ephemeral-container refusal", err)
	}
}

func TestOuterContainerExecutesCleanly(t *testing.T) {
	tmp := t.TempDir()
	realTmp, err := filepath.EvalSymlinks(tmp)
	if err != nil {
		t.Fatal(err)
	}
	wsRoot := filepath.Join(realTmp, "ws")
	worktree := filepath.Join(wsRoot, "ep1")
	state := filepath.Join(realTmp, "state")
	home := filepath.Join(realTmp, "home")
	for _, d := range []string{worktree, state, home} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	// Script writes a file in worktree and prints its arg, verifying execution & worktree_delta.
	script := filepath.Join(realTmp, "tool.sh")
	scriptBody := "#!/bin/sh\necho \"arg=$1\"\necho created > out.txt\n"
	if err := os.WriteFile(script, []byte(scriptBody), 0o755); err != nil {
		t.Fatal(err)
	}
	prof := testOuterContainerProfile(t, script)

	h, err := NewExecHandler(ExecHandlerConfig{
		Profile:            prof,
		Sandbox:            nil,
		Episode:            "ep1",
		Worktree:           worktree,
		WorkspaceRoot:      wsRoot,
		StateDir:           state,
		OperatorHome:       home,
		EphemeralContainer: true,
		ExecSandboxMode:    ExecSandboxOuterContainer,
	})
	if err != nil {
		t.Fatalf("NewExecHandler(outer-container): %v", err)
	}

	// 1. deny_read path check refuses BEFORE spawning.
	payloadDeny, _ := json.Marshal(map[string]any{"command": "run", "args": []string{"secret/key.txt"}})
	outDeny, err := h.Execute(context.Background(), EffectRequest{Effect: EffectWorkspaceExec, Scope: WorkspaceScope}, payloadDeny)
	if err != nil {
		t.Fatalf("Execute(deny_read): unexpected error %v", err)
	}
	var denyResp map[string]any
	if err := json.Unmarshal(outDeny, &denyResp); err != nil {
		t.Fatal(err)
	}
	if denyResp["ok"] != false || !strings.Contains(denyResp["refused"].(string), "deny_read") {
		t.Fatalf("Execute(deny_read) = %s, want ok:false with deny_read refusal", outDeny)
	}
	if h.Spawns() != 0 {
		t.Fatalf("deny_read refusal spawned %d processes, want 0", h.Spawns())
	}

	// 2. Allowed command runs directly through runBounded and records honest outer-container metadata.
	payloadOK, _ := json.Marshal(map[string]any{"command": "run", "args": []string{"ok"}})
	outOK, err := h.Execute(context.Background(), EffectRequest{Effect: EffectWorkspaceExec, Scope: WorkspaceScope}, payloadOK)
	if err != nil {
		t.Fatalf("Execute(ok): %v", err)
	}
	var res execResult
	if err := json.Unmarshal(outOK, &res); err != nil {
		t.Fatalf("unmarshal execResult: %v (%s)", err, outOK)
	}
	if res.ExitCode == nil || *res.ExitCode != 0 {
		t.Fatalf("exit_code = %v, stderr=%q, want 0", res.ExitCode, res.Stderr)
	}
	if strings.TrimSpace(res.Stdout) != "arg=ok" {
		t.Fatalf("stdout = %q, want arg=ok", res.Stdout)
	}
	if res.Sandbox.Runtime != ExecSandboxOuterContainer {
		t.Fatalf("sandbox.runtime = %q, want %q", res.Sandbox.Runtime, ExecSandboxOuterContainer)
	}
	if res.Sandbox.ReadFence {
		t.Fatalf("sandbox.read_fence = true, want false")
	}
	if res.Sandbox.Node != "" || res.Sandbox.SettingsDigest != "" {
		t.Fatalf("sandbox claimed node/settings in outer-container mode: %+v", res.Sandbox)
	}
	if res.WorktreeDelta == nil || res.WorktreeDelta.Total == 0 {
		t.Fatalf("expected non-empty worktree_delta for created out.txt, got %+v", res.WorktreeDelta)
	}

	// 3. Tampered argv0 fails verifyFileDigest before spawning.
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho tampered\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	spawnsBefore := h.Spawns()
	if _, err := h.Execute(context.Background(), EffectRequest{Effect: EffectWorkspaceExec, Scope: WorkspaceScope}, payloadOK); err == nil {
		t.Fatalf("expected verifyFileDigest failure after tampering argv0")
	}
	if h.Spawns() != spawnsBefore {
		t.Fatalf("tampered argv0 spawned a process")
	}
}

func TestStartExecOuterContainerEphemeral(t *testing.T) {
	tmp := t.TempDir()
	realTmp, err := filepath.EvalSymlinks(tmp)
	if err != nil {
		t.Fatal(err)
	}
	wsRoot := filepath.Join(realTmp, "ws")
	state := filepath.Join(realTmp, "state")
	home := filepath.Join(realTmp, "home")
	for _, d := range []string{wsRoot, state, home} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	script := filepath.Join(realTmp, "tool.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho hi\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	profFile := filepath.Join(realTmp, "ple-test.json")
	profJSON := map[string]any{
		"profile":    "world/exec-profile/v1",
		"project":    "ple-test",
		"root":       ".",
		"timeout_ms": 5000,
		"path":       []string{"/usr/bin", "/bin"},
		"commands": map[string]any{
			"run": map[string]any{
				"argv":     []string{script},
				"max_args": 2,
			},
		},
		"probe": []string{script},
	}
	b, _ := json.Marshal(profJSON)
	if err := os.WriteFile(profFile, b, 0o600); err != nil {
		t.Fatal(err)
	}

	st, err := StartExec(context.Background(), ExecStartupConfig{
		ProfileFiles:       []string{profFile},
		SandboxDir:         ExecSandboxOuterContainer,
		Paths:              ExecHostPaths{StateDir: state, WorkspaceRoot: wsRoot, OperatorHome: home},
		EphemeralContainer: true,
	})
	if err != nil {
		t.Fatalf("StartExec(ephemeral + outer-container): %v", err)
	}
	if !st.OuterContainer || st.Sandbox != nil || st.Only == nil || st.Only.Project != "ple-test" {
		t.Fatalf("unexpected ExecStartup: OuterContainer=%v Sandbox=%v Only=%v", st.OuterContainer, st.Sandbox, st.Only)
	}
}
