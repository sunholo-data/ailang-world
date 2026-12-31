package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/archive"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/container"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

func TestDaemonEphemeralContainerRefusesBeforeOpeningDB(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "never-created.db")
	wsRoot := filepath.Join(tmp, "ws")
	if err := os.MkdirAll(wsRoot, 0o700); err != nil {
		t.Fatal(err)
	}

	// Explicitly inject a failing gate (and on darwin the real gate also refuses).
	orig := containerGateCheck
	containerGateCheck = func(addr, db, creds, ws string) error {
		return container.CheckGate(container.ContainerEnv{
			GOOS:            "darwin",
			Addr:            addr,
			RootReadOnly:    false,
			DBPath:          db,
			CredentialsPath: creds,
			WorkspaceRoot:   ws,
		})
	}
	t.Cleanup(func() { containerGateCheck = orig })

	_, err := New(context.Background(), Config{
		DBPath:             dbPath,
		BindHost:           "127.0.0.1",
		BindPort:           0,
		WorkspaceRoot:      wsRoot,
		EphemeralContainer: true,
	})
	if err == nil {
		t.Fatalf("daemon.New(EphemeralContainer=true) succeeded, want refusal")
	}
	if !errors.Is(err, container.ErrContainerGateRefused) {
		t.Fatalf("err = %v, want ErrContainerGateRefused", err)
	}
	// Prove refusal happened BEFORE opening/creating any DB file.
	if _, statErr := os.Stat(dbPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("DB file %s was created/touched despite container gate refusal (statErr=%v)", dbPath, statErr)
	}
}

func TestDaemonTaskBridgeRefusesWithoutEphemeralContainerBeforeDB(t *testing.T) {
	tmp := t.TempDir()
	wsRoot := filepath.Join(tmp, "ws")
	if err := os.MkdirAll(wsRoot, 0o700); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		cfg  Config
	}{
		{
			name: "taskbridge-ws without ephemeral-container",
			cfg: Config{
				DBPath:        filepath.Join(tmp, "db1.db"),
				BindHost:      "127.0.0.1",
				BindPort:      0,
				WorkspaceRoot: wsRoot,
				TaskBridgeWS:  "ws://127.0.0.1:8765/bridge",
			},
		},
		{
			name: "taskbridge-mcp-ports without ephemeral-container",
			cfg: Config{
				DBPath:             filepath.Join(tmp, "db2.db"),
				BindHost:           "127.0.0.1",
				BindPort:           0,
				WorkspaceRoot:      wsRoot,
				TaskBridgeMCPPorts: []int{8001, 8002},
			},
		},
		{
			name: "invalid non-loopback taskbridge-ws",
			cfg: Config{
				DBPath:             filepath.Join(tmp, "db3.db"),
				BindHost:           "127.0.0.1",
				BindPort:           0,
				WorkspaceRoot:      wsRoot,
				EphemeralContainer: true,
				TaskBridgeWS:       "ws://192.168.1.5:8765/bridge",
			},
		},
		{
			name: "taskbridge-mcp-ports without taskbridge-ws",
			cfg: Config{
				DBPath:             filepath.Join(tmp, "db4.db"),
				BindHost:           "127.0.0.1",
				BindPort:           0,
				WorkspaceRoot:      wsRoot,
				EphemeralContainer: true,
				TaskBridgeMCPPorts: []int{8001},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := New(context.Background(), tc.cfg); err == nil {
				t.Fatalf("daemon.New(%s) unexpectedly succeeded", tc.name)
			}
			if _, statErr := os.Stat(tc.cfg.DBPath); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("DB file %s was created/touched despite refusal (statErr=%v)", tc.cfg.DBPath, statErr)
			}
		})
	}
}

// TestDaemonEphemeralContainerCloudRunMCPToolsList boots a real loopback daemon
// in --ephemeral-container + --exec-sandbox=outer-container mode under simulated
// Cloud Run Job container facts, mints the full Cloud Run grant set, and asserts:
//  1. MCP tools/list exposes workspace-checkpoint, workspace-restore,
//     workspace-checkpoint-diff, episode-summary, world-status, world-history,
//     ailang-read, ailang-write, ailang-check, ailang-verify, ailang-run, and
//     workspace-exec.
//  2. Calling workspace-checkpoint via MCP commits cleanly and is surfaced by
//     GET /v1/episodes/<ep>/report.
func TestDaemonEphemeralContainerCloudRunMCPToolsList(t *testing.T) {
	ctx := boundedTestContext(t)
	tmpRoot, err := os.MkdirTemp("/tmp", "world-cr-mcp-test-*")
	if err != nil {
		t.Fatalf("mkdirtemp under /tmp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(tmpRoot) })

	stateDir := filepath.Join(tmpRoot, "state")
	wsRoot := filepath.Join(tmpRoot, "ws")
	profilesDir := filepath.Join(tmpRoot, "profiles")
	originDir := filepath.Join(tmpRoot, "origin")
	for _, dir := range []string{stateDir, wsRoot, profilesDir, originDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	ep := "sched-cloud-mcp-test"
	epDir := filepath.Join(wsRoot, ep)
	gitEnv := append(
		worktree.Env(os.Environ()),
		"GIT_AUTHOR_NAME=tester",
		"GIT_AUTHOR_EMAIL=tester@example.com",
		"GIT_COMMITTER_NAME=tester",
		"GIT_COMMITTER_EMAIL=tester@example.com",
	)
	runGit := func(args ...string) {
		t.Helper()
		if _, err := worktree.RunIsolated(ctx, "git", args, gitEnv, nil); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	runGit("-C", originDir, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(originDir, "README.md"), []byte("hello\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit("-C", originDir, "add", "-A")
	runGit("-C", originDir, "commit", "-m", "initial")
	runGit("-C", originDir, "checkout", "--detach", "HEAD")
	runGit("-C", originDir, "worktree", "add", "-B", "world/"+ep, epDir, "HEAD")

	// Write a minimal valid outer-container exec profile outside stateDir and wsRoot.
	gitBin, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("git not found: %v", err)
	}
	profRaw, err := json.Marshal(map[string]any{
		"profile":    broker.ExecProfileVersion,
		"project":    "cloud-container",
		"root":       ".",
		"path":       []string{filepath.Dir(gitBin), "/usr/bin", "/bin"},
		"timeout_ms": broker.ExecMaxTimeoutMS,
		"commands": map[string]any{
			"git-status": map[string]any{"argv": []string{"git", "status"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	prof, err := broker.ParseExecProfile(profRaw)
	if err != nil {
		t.Fatalf("ParseExecProfile: %v", err)
	}
	if err := os.WriteFile(filepath.Join(profilesDir, "cloud-container.json"), profRaw, 0o600); err != nil {
		t.Fatal(err)
	}

	// Simulate Linux Cloud Run Job container facts through CheckGate (without
	// bypassing CheckGate — every other condition is still enforced). On macOS,
	// resolveCredentialsPath resolves /tmp -> /private/tmp; normalize that macOS
	// symlink prefix inside this test shim to mirror Linux /tmp/.
	origGate := containerGateCheck
	containerGateCheck = func(addr, db, creds, ws string) error {
		norm := func(p string) string { return strings.TrimPrefix(p, "/private") }
		return container.CheckGate(container.ContainerEnv{
			GOOS:              "linux",
			Addr:              addr,
			RootReadOnly:      false,
			CloudRunJob:       "ailang-agent-executor-codex-go",
			CloudRunExecution: "ailang-agent-executor-codex-go-test1",
			DBPath:            norm(db),
			CredentialsPath:   norm(creds),
			WorkspaceRoot:     norm(ws),
		})
	}
	t.Cleanup(func() { containerGateCheck = origGate })

	// Locate a real ailang binary if present so we can publish full se-tools.
	ailangBin := strings.TrimSpace(os.Getenv("AILANG_BIN"))
	if ailangBin == "" {
		if home, err := os.UserHomeDir(); err == nil {
			cand := filepath.Join(home, ".pinned-ailang", "v1.8.0", "ailang")
			if _, err := os.Stat(cand); err == nil {
				ailangBin = cand
			}
		}
	}
	if ailangBin == "" {
		if p, err := exec.LookPath("ailang"); err == nil {
			ailangBin = p
		}
	}

	dbPath := filepath.Join(stateDir, "world.db")
	credPath := filepath.Join(stateDir, "credentials.db")
	d, err := New(ctx, Config{
		DBPath:             dbPath,
		CredentialsPath:    credPath,
		BindHost:           "127.0.0.1",
		BindPort:           0,
		WorkspaceRoot:      wsRoot,
		AilangBin:          ailangBin,
		ToolAilangBin:      ailangBin,
		ExecSandbox:        broker.ExecSandboxOuterContainer,
		ExecProfilesDir:    profilesDir,
		EphemeralContainer: true,
		ErrorLog:           io.Discard,
	})
	if err != nil {
		t.Fatalf("daemon.New(CloudRun EphemeralContainer): %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })

	publishedSeTools := false
	if ailangBin != "" {
		if arch := archive.New(dbPath); arch != nil {
			publishSeTools(t, d, dbPath)
			publishedSeTools = true
		}
	}

	now := time.Now().Unix()
	exp := now + 3600
	grants := []broker.Capability{
		{Effect: broker.EffectWorkspaceRead, Scope: "worktree", Budget: 500, ExpiresAt: exp},
		{Effect: broker.EffectWorkspaceWrite, Scope: "worktree", Budget: 500, ExpiresAt: exp},
		{Effect: broker.EffectWorkspaceDelete, Scope: "worktree", Budget: 500, ExpiresAt: exp},
		{Effect: broker.EffectWorkspaceRead, Scope: "episode", Budget: 500, ExpiresAt: exp},
		{Effect: broker.EffectWorkspaceRead, Scope: "history", Budget: 500, ExpiresAt: exp},
		{Effect: broker.EffectAilangCheck, Scope: "worktree", Budget: 500, ExpiresAt: exp},
		{Effect: broker.EffectAilangRun, Scope: "worktree", Budget: 500, ExpiresAt: exp},
		{Effect: broker.EffectAilangDiscover, Scope: "worktree", Budget: 500, ExpiresAt: exp},
		{Effect: broker.EffectAilangCLI, Scope: "worktree", Budget: 500, ExpiresAt: exp},
		{Effect: broker.EffectWorkspaceExec, Scope: "worktree", Budget: 500, ExpiresAt: exp},
	}
	creds := testCreds(t, d)
	token, _, _, err := authority.MintBound(ctx, creds, ep, authority.ProfileBinding{Project: prof.Project, Digest: prof.Digest}, grants, 3600, now, nil)
	if err != nil {
		t.Fatalf("MintBound: %v", err)
	}

	gotTools := contextMCPNames(t, d, token)
	mustHave := []string{
		"workspace-checkpoint",
		"workspace-restore",
		"workspace-checkpoint-diff",
		"episode-summary",
	}
	if publishedSeTools {
		mustHave = append(mustHave,
			"world-status",
			"world-history",
			"ailang-read",
			"ailang-write",
			"ailang-check",
			"ailang-verify",
			"ailang-run",
			"workspace-exec",
		)
	}
	for _, want := range mustHave {
		if !slices.Contains(gotTools, want) {
			t.Fatalf("ephemeral Cloud Run MCP tools/list missing %q; got %v (publishedSeTools=%v)", want, gotTools, publishedSeTools)
		}
	}

	// Call workspace-checkpoint via MCP and assert GET /v1/episodes/<ep>/report records it.
	wire := contextMCP(t, d, token, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"workspace-checkpoint","arguments":{"label":"before-refactor"}}}`)
	if wire.Error != nil || wire.Result.IsError {
		t.Fatalf("workspace-checkpoint MCP call failed: err=%+v result=%+v", wire.Error, wire.Result)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/episodes/"+ep+"/report", nil)
	d.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/episodes/%s/report status=%d body=%s", ep, rec.Code, rec.Body.String())
	}
	var rep EpisodeReport
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if rep.TotalCalls < 1 || rep.CallsByTool["workspace-checkpoint"] != 1 {
		t.Fatalf("unexpected episode report after checkpoint call: total=%d byTool=%v", rep.TotalCalls, rep.CallsByTool)
	}
}

func TestArchiveToolBinaryEphemeralContainerAcceptsNewerAilang(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "world.db")
	arch := archive.New(dbPath)

	v110 := filepath.Join(dir, "ailang-v110")
	if err := os.WriteFile(v110, []byte("#!/bin/sh\necho 'AILANG v1.10.0'\necho 'Commit: abc123'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := archiveToolBinary(arch, v110, false); err == nil || !strings.Contains(err.Error(), "only") {
		t.Fatalf("host mode should reject non-pinned AILANG v1.10.0, got err=%v", err)
	}
	path, ref, err := archiveToolBinary(arch, v110, true)
	if err != nil || path == "" || ref.IsZero() {
		t.Fatalf("ephemeral container mode should accept AILANG v1.10.0, got path=%q ref=%s err=%v", path, ref, err)
	}

	bogus := filepath.Join(dir, "not-ailang")
	if err := os.WriteFile(bogus, []byte("#!/bin/sh\necho 'python 3.14'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := archiveToolBinary(arch, bogus, true); err == nil || !strings.Contains(err.Error(), "expected an AILANG v* release") {
		t.Fatalf("ephemeral container mode should reject non-AILANG binary, got err=%v", err)
	}
}
