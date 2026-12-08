package broker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/taskbridge"
)

type fakeTaskBridge struct {
	execCalls int
	lastArgv  []string
	lastMS    int
	execRes   taskbridge.ExecResult
	execErr   error

	httpCalls  int
	lastPort   int
	lastMethod string
	lastPath   string
	lastBody   string
	httpRes    taskbridge.HTTPResult
	httpErr    error
}

func (f *fakeTaskBridge) Exec(_ context.Context, argv []string, timeoutMS int) (taskbridge.ExecResult, error) {
	f.execCalls++
	f.lastArgv = append([]string(nil), argv...)
	f.lastMS = timeoutMS
	if f.execErr != nil {
		return taskbridge.ExecResult{}, f.execErr
	}
	return f.execRes, nil
}

func (f *fakeTaskBridge) HTTP(_ context.Context, port int, method, reqPath string, _ map[string]string, body string) (taskbridge.HTTPResult, error) {
	f.httpCalls++
	f.lastPort = port
	f.lastMethod = method
	f.lastPath = reqPath
	f.lastBody = body
	if f.httpErr != nil {
		return taskbridge.HTTPResult{}, f.httpErr
	}
	return f.httpRes, nil
}

func testTaskBridgeProfile() *ExecProfile {
	return &ExecProfile{
		Project:   "ple-remote",
		Root:      ".",
		Digest:    "sha256:" + strings.Repeat("cd", 32),
		TimeoutMS: 9000,
		Path:      []string{"/usr/bin", "/bin"},
		DenyRead:  []string{"secret/**", "*.secret"},
		Commands: map[string]ExecProfileCommand{
			"py": {
				ExecCommand: ExecCommand{
					Argv:       []string{".venv/bin/python"},
					Positional: ExecPositionalRelpath,
					MaxArgs:    4,
				},
				Argv0: ".venv/bin/python",
			},
		},
	}
}

func TestTaskBridgeRefusedInHostMode(t *testing.T) {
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
	fb := &fakeTaskBridge{}
	prof := testTaskBridgeProfile()

	// 1. ExecHandler refuses TaskBridge when EphemeralContainer == false.
	if _, err := NewExecHandler(ExecHandlerConfig{
		Profile:            prof,
		Episode:            "ep1",
		Worktree:           worktree,
		WorkspaceRoot:      wsRoot,
		StateDir:           state,
		OperatorHome:       home,
		EphemeralContainer: false,
		ExecSandboxMode:    ExecSandboxOuterContainer,
		TaskBridge:         fb,
	}); err == nil || !strings.Contains(err.Error(), "ephemeral-container") {
		t.Fatalf("NewExecHandler(host mode + taskbridge) = %v, want ephemeral-container refusal", err)
	}

	// 2. ExecHandler refuses TaskBridge when ExecSandboxMode != outer-container.
	if _, err := NewExecHandler(ExecHandlerConfig{
		Profile:            prof,
		Sandbox:            &ExecSandbox{},
		Episode:            "ep1",
		Worktree:           worktree,
		WorkspaceRoot:      wsRoot,
		StateDir:           state,
		OperatorHome:       home,
		EphemeralContainer: true,
		ExecSandboxMode:    "",
		TaskBridge:         fb,
	}); err == nil || !strings.Contains(err.Error(), "taskbridge") {
		t.Fatalf("NewExecHandler(non-outer-container + taskbridge) = %v, want taskbridge refusal", err)
	}

	// 3. TaskHTTPHandler refuses when EphemeralContainer == false.
	if _, err := NewTaskHTTPHandler(TaskHTTPHandlerConfig{
		Bridge:             fb,
		AllowedPorts:       []int{8001},
		EphemeralContainer: false,
	}); err == nil || !strings.Contains(err.Error(), "ephemeral-container") {
		t.Fatalf("NewTaskHTTPHandler(host mode) = %v, want ephemeral-container refusal", err)
	}
}

func TestTaskBridgeExecDispatchesAndAccountsDigests(t *testing.T) {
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

	zero := 0
	sz := int64(12)
	outSum := sha256.Sum256([]byte("emitted ok\n"))
	errSum := sha256.Sum256([]byte(""))
	fb := &fakeTaskBridge{
		execRes: taskbridge.ExecResult{
			ExitCode:     &zero,
			DurationMS:   42,
			Stdout:       "emitted ok\n",
			StdoutBytes:  11,
			StdoutSHA256: "sha256:" + hex.EncodeToString(outSum[:]),
			Stderr:       "",
			StderrBytes:  0,
			StderrSHA256: "sha256:" + hex.EncodeToString(errSum[:]),
			WorktreeDelta: &taskbridge.RemoteDelta{
				Changes: []taskbridge.RemoteChange{
					{Path: "output/deliverable.xlsx", Op: "create", Size: &sz, SHA256: "sha256:deadbeef"},
				},
				Total: 1,
				Basis: "taskbridge",
			},
		},
	}

	h, err := NewExecHandler(ExecHandlerConfig{
		Profile:            testTaskBridgeProfile(),
		Episode:            "ep1",
		Worktree:           worktree,
		WorkspaceRoot:      wsRoot,
		StateDir:           state,
		OperatorHome:       home,
		EphemeralContainer: true,
		ExecSandboxMode:    ExecSandboxOuterContainer,
		TaskBridge:         fb,
	})
	if err != nil {
		t.Fatalf("NewExecHandler(taskbridge): %v", err)
	}

	// 1. Unknown command refused before touching bridge.
	badCmd, _ := json.Marshal(map[string]any{"command": "rm", "args": []string{"work/a.py"}})
	out, err := h.Execute(context.Background(), EffectRequest{Effect: EffectWorkspaceExec, Scope: WorkspaceScope}, badCmd)
	if err != nil {
		t.Fatalf("Execute(unknown cmd): %v", err)
	}
	if !strings.Contains(string(out), `"ok":false`) || fb.execCalls != 0 {
		t.Fatalf("expected refusal with 0 bridge calls, got %s (calls=%d)", out, fb.execCalls)
	}

	// 2. deny_read path refused before touching bridge.
	denyPayload, _ := json.Marshal(map[string]any{"command": "py", "args": []string{"secret/creds.py"}})
	out, err = h.Execute(context.Background(), EffectRequest{Effect: EffectWorkspaceExec, Scope: WorkspaceScope}, denyPayload)
	if err != nil {
		t.Fatalf("Execute(deny_read): %v", err)
	}
	if !strings.Contains(string(out), "deny_read") || fb.execCalls != 0 {
		t.Fatalf("expected deny_read refusal with 0 bridge calls, got %s (calls=%d)", out, fb.execCalls)
	}

	// 3. Valid command dispatches normalized argv over taskbridge.
	okPayload, _ := json.Marshal(map[string]any{"command": "py", "args": []string{"work/emit.py"}})
	out, err = h.Execute(context.Background(), EffectRequest{Effect: EffectWorkspaceExec, Scope: WorkspaceScope}, okPayload)
	if err != nil {
		t.Fatalf("Execute(py): %v", err)
	}
	if fb.execCalls != 1 {
		t.Fatalf("bridge execCalls = %d, want 1", fb.execCalls)
	}
	if len(fb.lastArgv) != 2 || fb.lastArgv[0] != ".venv/bin/python" || fb.lastArgv[1] != "work/emit.py" {
		t.Fatalf("dispatched argv = %v, want [.venv/bin/python work/emit.py]", fb.lastArgv)
	}
	if h.Spawns() != 0 {
		t.Fatalf("local spawns = %d, want 0", h.Spawns())
	}

	var res execResult
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("unmarshal execResult: %v (%s)", err, out)
	}
	if res.ExitCode == nil || *res.ExitCode != 0 {
		t.Fatalf("exit_code = %v, want 0", res.ExitCode)
	}
	if res.Sandbox.Runtime != ExecSandboxTaskBridge || res.Sandbox.ReadFence {
		t.Fatalf("sandbox = %+v, want runtime=taskbridge read_fence=false", res.Sandbox)
	}
	if !strings.HasPrefix(res.StdoutSHA256, "sha256:") || !strings.HasPrefix(res.StderrSHA256, "sha256:") {
		t.Fatalf("missing digests: out=%q err=%q", res.StdoutSHA256, res.StderrSHA256)
	}
	if res.WorktreeDelta == nil || res.WorktreeDelta.Total != 1 || res.WorktreeDelta.Basis != "taskbridge" {
		t.Fatalf("unexpected worktree_delta: %+v", res.WorktreeDelta)
	}

	// 4. Transport error returns classified HandlerFailure.
	fb.execErr = errors.New("websocket disconnected")
	_, err = h.Execute(context.Background(), EffectRequest{Effect: EffectWorkspaceExec, Scope: WorkspaceScope}, okPayload)
	var hf *HandlerFailure
	if !errors.As(err, &hf) || hf.Class != FailSandboxStart {
		t.Fatalf("expected FailSandboxStart HandlerFailure, got %v", err)
	}
}

func TestTaskHTTPHandlerValidationAndDispatch(t *testing.T) {
	bodySum := sha256.Sum256([]byte(`{"issues":[]}`))
	fb := &fakeTaskBridge{
		httpRes: taskbridge.HTTPResult{
			Status:     200,
			Headers:    map[string]string{"Content-Type": "application/json"},
			Body:       `{"issues":[]}`,
			BodyBytes:  13,
			BodySHA256: "sha256:" + hex.EncodeToString(bodySum[:]),
			DurationMS: 15,
		},
	}

	h, err := NewTaskHTTPHandler(TaskHTTPHandlerConfig{
		Bridge:              fb,
		AllowedPorts:        []int{8001, 8002},
		EphemeralContainer:  true,
		MaxRequestBodyBytes: 64,
	})
	if err != nil {
		t.Fatalf("NewTaskHTTPHandler: %v", err)
	}

	req := EffectRequest{Effect: EffectTaskHTTP, Scope: WorkspaceScope}

	// 1. Disallowed port refused without bridge call.
	pBadPort, _ := json.Marshal(map[string]any{"port": 9999, "method": "GET", "path": "/api/v1/repos"})
	out, err := h.Execute(context.Background(), req, pBadPort)
	if err != nil || !strings.Contains(string(out), `"ok":false`) || fb.httpCalls != 0 {
		t.Fatalf("bad port: out=%s err=%v calls=%d", out, err, fb.httpCalls)
	}

	// 2. Disallowed method refused.
	pBadMethod, _ := json.Marshal(map[string]any{"port": 8001, "method": "TRACE", "path": "/api/v1/repos"})
	out, err = h.Execute(context.Background(), req, pBadMethod)
	if err != nil || !strings.Contains(string(out), `"ok":false`) || fb.httpCalls != 0 {
		t.Fatalf("bad method: out=%s err=%v calls=%d", out, err, fb.httpCalls)
	}

	// 3. Invalid path refused.
	pBadPath, _ := json.Marshal(map[string]any{"port": 8001, "method": "GET", "path": "/api/../secret"})
	out, err = h.Execute(context.Background(), req, pBadPath)
	if err != nil || !strings.Contains(string(out), `"ok":false`) || fb.httpCalls != 0 {
		t.Fatalf("bad path: out=%s err=%v calls=%d", out, err, fb.httpCalls)
	}

	// 4. Oversized body refused.
	pBigBody, _ := json.Marshal(map[string]any{"port": 8001, "method": "POST", "path": "/mcp", "body": strings.Repeat("a", 65)})
	out, err = h.Execute(context.Background(), req, pBigBody)
	if err != nil || !strings.Contains(string(out), `"ok":false`) || fb.httpCalls != 0 {
		t.Fatalf("oversized body: out=%s err=%v calls=%d", out, err, fb.httpCalls)
	}

	// 5. Allowed call dispatches and returns full digest accounting.
	pOK, _ := json.Marshal(map[string]any{
		"port":    8001,
		"method":  "POST",
		"path":    "/mcp/gitea",
		"headers": map[string]string{"Content-Type": "application/json"},
		"body":    `{"op":"list"}`,
	})
	out, err = h.Execute(context.Background(), req, pOK)
	if err != nil {
		t.Fatalf("Execute(valid task-http): %v", err)
	}
	if fb.httpCalls != 1 || fb.lastPort != 8001 || fb.lastMethod != "POST" || fb.lastPath != "/mcp/gitea" {
		t.Fatalf("unexpected bridge dispatch: calls=%d port=%d method=%q path=%q", fb.httpCalls, fb.lastPort, fb.lastMethod, fb.lastPath)
	}
	var res taskHTTPResult
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("unmarshal taskHTTPResult: %v (%s)", err, out)
	}
	if !res.OK || res.Status != 200 || res.Body != `{"issues":[]}` || !strings.HasPrefix(res.BodySHA256, "sha256:") {
		t.Fatalf("unexpected taskHTTPResult: %+v", res)
	}

	// 6. Unconfigured handler returns refusal cleanly.
	unconfOut, err := (TaskHTTPUnconfiguredHandler{}).Execute(context.Background(), req, pOK)
	if err != nil || !strings.Contains(string(unconfOut), NoTaskHTTPRefusal) {
		t.Fatalf("unconfigured handler: out=%s err=%v", unconfOut, err)
	}
}
