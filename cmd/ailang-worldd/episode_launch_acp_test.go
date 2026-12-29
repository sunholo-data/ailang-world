package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/acp"
	"github.com/sunholo-data/ailang-world/host/schedule"
)

type mockACPRPCMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *acp.RPCError   `json:"error,omitempty"`
}

func TestResolveACPCommand(t *testing.T) {
	binDir := t.TempDir()
	for _, name := range []string{"agy", "claude", "codex", "oma", "motoko", "custom-acp"} {
		p := filepath.Join(binDir, name)
		if err := os.WriteFile(p, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", binDir)

	cases := []struct {
		name     string
		agent    string
		explicit string
		model    string
		wantBin  string
		wantArgs []string
	}{
		{"agy default", "agy", "", "", "agy", []string{"acp", "--stdio"}},
		{"claude default", "claude", "", "", "claude", []string{"acp"}},
		{"codex default", "codex", "", "", "codex", []string{"acp"}},
		{"oma default", "oma", "", "", "oma", []string{"--acp", "--mcp-only"}},
		{"oma with model", "oma", "", "claude-haiku-5-5", "oma", []string{"--acp", "--mcp-only", "-m", "claude-haiku-5-5"}},
		{"oma explicit cmd ignores model", "oma", "custom-acp --stdio", "claude-haiku-5-5", "custom-acp", []string{"--stdio"}},
		{"motoko explicit cmd", "motoko", "custom-acp --stdio", "", "custom-acp", []string{"--stdio"}},
		{"explicit cmd", "agy", "custom-acp --stdio --flag 'hello world'", "", "custom-acp", []string{"--stdio", "--flag", "hello world"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var (
				bin  string
				args []string
				err  error
			)
			if tc.model == "" {
				bin, args, err = resolveACPCommand(tc.agent, tc.explicit)
			} else {
				bin, args, err = resolveACPCommandWithModel(tc.agent, tc.explicit, tc.model)
			}
			if err != nil {
				t.Fatalf("resolveACPCommand(%q, %q, %q): %v", tc.agent, tc.explicit, tc.model, err)
			}
			if filepath.Base(bin) != tc.wantBin {
				t.Fatalf("bin base = %q, want %q (full %q)", filepath.Base(bin), tc.wantBin, bin)
			}
			if !reflect.DeepEqual(args, tc.wantArgs) {
				t.Fatalf("args = %q, want %q", args, tc.wantArgs)
			}
		})
	}

	if _, _, err := resolveACPCommand("agy", "nonexistent-acp-binary-xyz"); err == nil {
		t.Fatal("expected error for missing explicit --acp-cmd binary")
	}
	if _, _, err := resolveACPCommand("motoko", ""); err == nil || !strings.Contains(err.Error(), "motoko --headless") {
		t.Fatalf("resolveACPCommand(motoko) err = %v, want refusal mentioning motoko --headless", err)
	}
}

func TestWorldMCPServerConfig(t *testing.T) {
	cfg := worldMCPServerConfig("/opt/world/ailang-worldd", "127.0.0.1:7644", "tok-secret")
	if cfg.Name != "world" {
		t.Fatalf("Name = %q, want world", cfg.Name)
	}
	if cfg.Command != "/opt/world/ailang-worldd" {
		t.Fatalf("Command = %q", cfg.Command)
	}
	wantArgs := []string{"mcp-stdio", "--addr", "http://127.0.0.1:7644"}
	if !reflect.DeepEqual(cfg.Args, wantArgs) {
		t.Fatalf("Args = %q, want %q", cfg.Args, wantArgs)
	}
	wantEnv := []acp.EnvVariable{{Name: "WORLD_SESSION", Value: "tok-secret"}}
	if !reflect.DeepEqual(cfg.Env, wantEnv) {
		t.Fatalf("Env = %+v, want %+v", cfg.Env, wantEnv)
	}

	cfg2 := worldMCPServerConfig("/opt/world/ailang-worldd", "http://127.0.0.1:7644", "tok")
	if cfg2.Args[2] != "http://127.0.0.1:7644" {
		t.Fatalf("double http prefix: %q", cfg2.Args[2])
	}
}

func TestRunACPClientLifecycleAndTranscript(t *testing.T) {
	clientToAgentR, clientToAgentW := io.Pipe()
	agentToClientR, agentToClientW := io.Pipe()

	var transcriptBuf bytes.Buffer
	sw := &syncWriter{w: &transcriptBuf}
	fixedNow := func() time.Time { return time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC) }

	client := acp.NewClient(agentToClientR, clientToAgentW, acp.Options{
		TranscriptWriter: sw,
		PermissionPolicy: acp.WorldOnlyPermissionPolicy,
		Now:              fixedNow,
	})
	defer client.Close()

	var methodOrder []string
	var gotInitRaw map[string]any
	var gotNewParams acp.SessionNewParams
	var gotPromptParams acp.SessionPromptParams
	var worldPermOutcome, hostPermOutcome acp.PermissionOutcome

	serverErr := make(chan error, 1)
	go func() {
		defer close(serverErr)
		defer agentToClientW.Close()
		br := bufio.NewReader(clientToAgentR)
		writeMsg := func(m mockACPRPCMessage) error {
			b, err := json.Marshal(m)
			if err != nil {
				return err
			}
			_, err = agentToClientW.Write(append(b, '\n'))
			return err
		}
		readMsg := func() (mockACPRPCMessage, error) {
			line, err := br.ReadBytes('\n')
			if err != nil {
				return mockACPRPCMessage{}, err
			}
			var m mockACPRPCMessage
			if err := json.Unmarshal(bytes.TrimSpace(line), &m); err != nil {
				return mockACPRPCMessage{}, err
			}
			return m, nil
		}

		// 1. initialize
		m, err := readMsg()
		if err != nil {
			serverErr <- err
			return
		}
		methodOrder = append(methodOrder, m.Method)
		_ = json.Unmarshal(m.Params, &gotInitRaw)
		if err := writeMsg(mockACPRPCMessage{
			JSONRPC: "2.0",
			ID:      m.ID,
			Result:  json.RawMessage(`{"protocolVersion":1,"agentInfo":{"name":"mock-acp","version":"1.0"}}`),
		}); err != nil {
			serverErr <- err
			return
		}

		// 2. session/new
		m, err = readMsg()
		if err != nil {
			serverErr <- err
			return
		}
		methodOrder = append(methodOrder, m.Method)
		_ = json.Unmarshal(m.Params, &gotNewParams)
		if err := writeMsg(mockACPRPCMessage{
			JSONRPC: "2.0",
			ID:      m.ID,
			Result:  json.RawMessage(`{"sessionId":"sess-test-1"}`),
		}); err != nil {
			serverErr <- err
			return
		}

		// 3. session/prompt
		m, err = readMsg()
		if err != nil {
			serverErr <- err
			return
		}
		methodOrder = append(methodOrder, m.Method)
		_ = json.Unmarshal(m.Params, &gotPromptParams)

		// Ask permission for World MCP tool (must allow) and native host tool (must deny).
		if err := writeMsg(mockACPRPCMessage{
			JSONRPC: "2.0",
			ID:      json.RawMessage(`101`),
			Method:  acp.MethodSessionRequestPermission,
			Params:  json.RawMessage(`{"sessionId":"sess-test-1","toolCall":{"toolCallId":"tc-w","title":"world/ailang-read"},"options":[{"optionId":"opt-allow","name":"Allow","kind":"allow_once"},{"optionId":"opt-deny","name":"Deny","kind":"reject_once"}]}`),
		}); err != nil {
			serverErr <- err
			return
		}
		permResp1, err := readMsg()
		if err != nil {
			serverErr <- err
			return
		}
		var pr1 acp.RequestPermissionResult
		_ = json.Unmarshal(permResp1.Result, &pr1)
		worldPermOutcome = pr1.Outcome

		if err := writeMsg(mockACPRPCMessage{
			JSONRPC: "2.0",
			ID:      json.RawMessage(`102`),
			Method:  acp.MethodSessionRequestPermission,
			Params:  json.RawMessage(`{"sessionId":"sess-test-1","toolCall":{"toolCallId":"tc-h","title":"run_command"},"options":[{"optionId":"opt-allow","name":"Allow","kind":"allow_once"},{"optionId":"opt-deny","name":"Deny","kind":"reject_once"}]}`),
		}); err != nil {
			serverErr <- err
			return
		}
		permResp2, err := readMsg()
		if err != nil {
			serverErr <- err
			return
		}
		var pr2 acp.RequestPermissionResult
		_ = json.Unmarshal(permResp2.Result, &pr2)
		hostPermOutcome = pr2.Outcome

		// Stream canonical session/update notifications.
		updates := []string{
			`{"sessionId":"sess-test-1","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Reading file now."}}}`,
			`{"sessionId":"sess-test-1","update":{"sessionUpdate":"tool_call","toolCallId":"tc-1","title":"mcp__world__ailang-read","kind":"read","status":"in_progress"}}`,
			`{"sessionId":"sess-test-1","update":{"sessionUpdate":"tool_call_update","toolCallId":"tc-1","title":"mcp__world__ailang-read","status":"completed"}}`,
			`{"sessionId":"sess-test-1","update":{"sessionUpdate":"plan","entries":[{"content":"Inspect code","status":"completed"}]}}`,
			`{"sessionId":"sess-test-1","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"All done."}}}`,
		}
		for _, u := range updates {
			if err := writeMsg(mockACPRPCMessage{
				JSONRPC: "2.0",
				Method:  acp.MethodSessionUpdate,
				Params:  json.RawMessage(u),
			}); err != nil {
				serverErr <- err
				return
			}
		}

		if err := writeMsg(mockACPRPCMessage{
			JSONRPC: "2.0",
			ID:      m.ID,
			Result:  json.RawMessage(`{"stopReason":"end_turn"}`),
		}); err != nil {
			serverErr <- err
			return
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mcpServers := []acp.MCPServerConfig{worldMCPServerConfig("/usr/local/bin/ailang-worldd", "127.0.0.1:7644", "wld_token_123")}
	res, err := runACPClient(ctx, client, acpRunConfig{
		Cwd:              "/tmp/world/worktrees/ep-1",
		MCPServers:       mcpServers,
		Prompt:           "Add unit tests for foo",
		TranscriptWriter: sw,
		Now:              fixedNow,
	})
	if err != nil {
		t.Fatalf("runACPClient failed: %v", err)
	}
	_ = client.Close()
	if err := <-serverErr; err != nil {
		t.Fatalf("mock ACP server error: %v", err)
	}

	// Verify strict RPC ordering.
	wantOrder := []string{"initialize", "session/new", "session/prompt"}
	if !reflect.DeepEqual(methodOrder, wantOrder) {
		t.Fatalf("method order = %q, want %q", methodOrder, wantOrder)
	}

	// Verify initialize advertised fs=false, terminal=false.
	caps, _ := gotInitRaw["clientCapabilities"].(map[string]any)
	fsCap, _ := caps["fs"].(map[string]any)
	if fsCap["readTextFile"] != false || fsCap["writeTextFile"] != false || caps["terminal"] != false {
		t.Fatalf("unexpected clientCapabilities: %#v", caps)
	}

	// Verify session/new received cwd and World mcpServers synchronously.
	if gotNewParams.Cwd != "/tmp/world/worktrees/ep-1" {
		t.Fatalf("session/new cwd = %q", gotNewParams.Cwd)
	}
	if len(gotNewParams.MCPServers) != 1 || gotNewParams.MCPServers[0].Name != "world" {
		t.Fatalf("session/new mcpServers = %+v", gotNewParams.MCPServers)
	}
	if !reflect.DeepEqual(gotNewParams.MCPServers[0].Args, []string{"mcp-stdio", "--addr", "http://127.0.0.1:7644"}) {
		t.Fatalf("mcpServer args = %q", gotNewParams.MCPServers[0].Args)
	}

	// Verify permission policy outcomes.
	if worldPermOutcome.Outcome != acp.OutcomeSelected || worldPermOutcome.OptionID != "opt-allow" {
		t.Fatalf("world tool permission = %+v, want allow", worldPermOutcome)
	}
	if hostPermOutcome.Outcome != acp.OutcomeSelected || hostPermOutcome.OptionID != "opt-deny" {
		t.Fatalf("host tool permission = %+v, want deny", hostPermOutcome)
	}

	// Verify result.
	if res.SessionID != "sess-test-1" || res.StopReason != "end_turn" || res.Canceled {
		t.Fatalf("unexpected result: %+v", res)
	}

	// Verify canonical acp.session_update JSONL transcript events.
	lines := strings.Split(strings.TrimSpace(transcriptBuf.String()), "\n")
	if len(lines) != 6 {
		t.Fatalf("got %d transcript lines, want 6:\n%s", len(lines), transcriptBuf.String())
	}
	var gotKinds []string
	for i, line := range lines {
		var evt acp.TranscriptEvent
		if err := json.Unmarshal([]byte(line), &evt); err != nil {
			t.Fatalf("line %d invalid JSON: %v", i, err)
		}
		if evt.Type != acp.TranscriptEventType {
			t.Fatalf("line %d type = %q, want %q", i, evt.Type, acp.TranscriptEventType)
		}
		if evt.SessionID != "sess-test-1" {
			t.Fatalf("line %d sessionId = %q", i, evt.SessionID)
		}
		gotKinds = append(gotKinds, evt.Update.SessionUpdate)
	}
	wantKinds := []string{
		acp.UpdateUserMessageChunk,
		acp.UpdateAgentMessageChunk,
		acp.UpdateToolCall,
		acp.UpdateToolCallUpdate,
		acp.UpdatePlan,
		acp.UpdateAgentMessageChunk,
	}
	if !reflect.DeepEqual(gotKinds, wantKinds) {
		t.Fatalf("transcript update kinds = %q, want %q", gotKinds, wantKinds)
	}
}

func TestRunACPClientCancellationSendsCancel(t *testing.T) {
	clientToAgentR, clientToAgentW := io.Pipe()
	agentToClientR, agentToClientW := io.Pipe()

	client := acp.NewClient(agentToClientR, clientToAgentW, acp.Options{
		PermissionPolicy: acp.WorldOnlyPermissionPolicy,
	})
	defer client.Close()

	promptStarted := make(chan struct{})
	cancelSeen := make(chan string, 1)

	go func() {
		defer agentToClientW.Close()
		br := bufio.NewReader(clientToAgentR)
		writeMsg := func(m mockACPRPCMessage) {
			b, _ := json.Marshal(m)
			_, _ = agentToClientW.Write(append(b, '\n'))
		}
		for {
			line, err := br.ReadBytes('\n')
			if err != nil {
				return
			}
			var m mockACPRPCMessage
			if json.Unmarshal(bytes.TrimSpace(line), &m) != nil {
				continue
			}
			switch m.Method {
			case acp.MethodInitialize:
				writeMsg(mockACPRPCMessage{JSONRPC: "2.0", ID: m.ID, Result: json.RawMessage(`{"protocolVersion":1}`)})
			case acp.MethodSessionNew:
				writeMsg(mockACPRPCMessage{JSONRPC: "2.0", ID: m.ID, Result: json.RawMessage(`{"sessionId":"sess-cancel-1"}`)})
			case acp.MethodSessionPrompt:
				close(promptStarted)
			case acp.MethodSessionCancel:
				var p acp.SessionCancelParams
				_ = json.Unmarshal(m.Params, &p)
				cancelSeen <- p.SessionID
				return
			}
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-promptStarted
		cancel()
	}()

	res, err := runACPClient(ctx, client, acpRunConfig{
		Cwd:    "/tmp/wt",
		Prompt: "long task",
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if !res.Canceled || res.SessionID != "sess-cancel-1" {
		t.Fatalf("unexpected res = %+v", res)
	}
	select {
	case sid := <-cancelSeen:
		if sid != "sess-cancel-1" {
			t.Fatalf("cancel sessionId = %q, want sess-cancel-1", sid)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for session/cancel notification")
	}
}

// TestHelperACPSubprocess acts as a minimal stdio ACP agent subprocess when
// invoked with sentinel args ["--", "acp-helper"] by TestRunACPEpisodeSubprocess.
func TestHelperACPSubprocess(t *testing.T) {
	at := slices.Index(os.Args, "acp-helper")
	if at < 0 {
		return
	}
	failMethod, stop := "", "end_turn"
	for _, arg := range os.Args[at+1:] {
		if v, ok := strings.CutPrefix(arg, "fail="); ok {
			failMethod = v
		} else if v, ok := strings.CutPrefix(arg, "stop="); ok {
			stop = v
		}
	}
	br := bufio.NewReader(os.Stdin)
	writeMsg := func(m mockACPRPCMessage) {
		b, _ := json.Marshal(m)
		_, _ = os.Stdout.Write(append(b, '\n'))
	}
	for {
		line, err := br.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			var m mockACPRPCMessage
			if json.Unmarshal(bytes.TrimSpace(line), &m) == nil {
				if m.Method == failMethod {
					writeMsg(mockACPRPCMessage{JSONRPC: "2.0", ID: m.ID, Error: &acp.RPCError{Code: -32000, Message: "auth required"}})
					continue
				}
				switch m.Method {
				case acp.MethodInitialize:
					writeMsg(mockACPRPCMessage{JSONRPC: "2.0", ID: m.ID, Result: json.RawMessage(`{"protocolVersion":1}`)})
				case acp.MethodSessionNew:
					writeMsg(mockACPRPCMessage{JSONRPC: "2.0", ID: m.ID, Result: json.RawMessage(`{"sessionId":"sess-e2e-1"}`)})
				case acp.MethodSessionPrompt:
					writeMsg(mockACPRPCMessage{
						JSONRPC: "2.0",
						Method:  acp.MethodSessionUpdate,
						Params:  json.RawMessage(`{"sessionId":"sess-e2e-1","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Hello from subprocess ACP agent."}}}`),
					})
					writeMsg(mockACPRPCMessage{
						JSONRPC: "2.0",
						Method:  acp.MethodSessionUpdate,
						Params:  json.RawMessage(`{"sessionId":"sess-e2e-1","update":{"sessionUpdate":"tool_call","toolCallId":"tc-e2e","title":"mcp__world__ailang-read","kind":"read","status":"in_progress"}}`),
					})
					writeMsg(mockACPRPCMessage{
						JSONRPC: "2.0",
						ID:      m.ID,
						Result:  json.RawMessage(fmt.Sprintf(`{"stopReason":%q}`, stop)),
					})
				}
			}
		}
		if err != nil {
			os.Exit(0)
		}
	}
}

func TestRunACPEpisodeSubprocess(t *testing.T) {
	selfExe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	sessionsDir := t.TempDir()
	stageFile, err := os.CreateTemp(sessionsDir, ".ep-acp.stdout-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(stageFile.Name())
	defer stageFile.Close()

	var stderrBuf bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	acpRes, procRes, err := runACPEpisode(
		ctx,
		selfExe,
		[]string{"-test.run=^TestHelperACPSubprocess$", "--", "acp-helper"},
		acpRunConfig{
			Cwd:              t.TempDir(),
			MCPServers:       []acp.MCPServerConfig{worldMCPServerConfig("/bin/worldd", "127.0.0.1:7644", "tok-abc")},
			Prompt:           "Run E2E ACP check",
			TranscriptWriter: stageFile,
		},
		&stderrBuf,
	)
	if err != nil {
		t.Fatalf("runACPEpisode failed: %v (stderr: %s)", err, stderrBuf.String())
	}
	if acpRes.SessionID != "sess-e2e-1" || acpRes.StopReason != "end_turn" {
		t.Fatalf("unexpected acpRes: %+v", acpRes)
	}
	if procRes.ExitCode != 0 || procRes.Reason != "exit" {
		t.Fatalf("unexpected procRes: %+v", procRes)
	}

	transcriptPath := filepath.Join(sessionsDir, "ep-acp.transcript.jsonl")
	state, digest, err := keepLaunchStream(stageFile, transcriptPath, "tok-abc", 1)
	if err != nil {
		t.Fatalf("keepLaunchStream failed: %v", err)
	}
	if state != "kept" || !strings.HasPrefix(digest, "sha256:") {
		t.Fatalf("keepLaunchStream state=%q digest=%q", state, digest)
	}
	raw, err := os.ReadFile(transcriptPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"type":"acp.session_update"`) ||
		!strings.Contains(string(raw), `"user_message_chunk"`) ||
		!strings.Contains(string(raw), `"Hello from subprocess ACP agent."`) ||
		!strings.Contains(string(raw), `"mcp__world__ailang-read"`) {
		t.Fatalf("unexpected transcript contents:\n%s", string(raw))
	}
}

// A harness that exits 0 after a failed or unfinished turn is not a clean run.
func TestRunACPEpisodeFailureIsNotACleanExit(t *testing.T) {
	selfExe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		arg, reason, wantErr string
	}{
		{"stop=end_turn", "exit", ""},
		{"fail=" + acp.MethodInitialize, "error", "auth required"},
		{"fail=" + acp.MethodSessionNew, "error", "auth required"},
		{"fail=" + acp.MethodSessionPrompt, "error", "auth required"},
		{"stop=refusal", "incomplete", `stop reason "refusal"`},
		{"stop=max_tokens", "incomplete", `stop reason "max_tokens"`},
		{"stop=", "incomplete", `stop reason ""`},
	} {
		t.Run(tc.arg, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			var transcript, stderr bytes.Buffer
			_, res, err := runACPEpisode(ctx, selfExe,
				[]string{"-test.run=^TestHelperACPSubprocess$", "--", "acp-helper", tc.arg},
				acpRunConfig{Cwd: t.TempDir(), Prompt: "check", TranscriptWriter: &transcript}, &stderr)
			if (err != nil) != (tc.wantErr != "") || (err != nil && !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("err=%v wantErr=%q stderr=%s", err, tc.wantErr, stderr.String())
			}
			if res.ExitCode != 0 || res.Reason != tc.reason {
				t.Fatalf("exit=%d reason=%q, want 0 %q", res.ExitCode, res.Reason, tc.reason)
			}
			if got := schedule.EpisodeOutcome(true, res.ExitCode, res.Reason) == schedule.OutcomeOK; got != (tc.reason == "exit") {
				t.Fatalf("scheduler would record ok=%v for %q", got, tc.arg)
			}
		})
	}
}

func TestPresetLaunchProtocolValidation(t *testing.T) {
	var okPreset launchPreset
	rawOK := []byte(`{"schema":"world/preset/v1","name":"p","repo":"/tmp/r","remote":"origin","base":"dev","agent":"agy","ttl_s":3600,"grants":[{"set":"se-tools","budget":10}],"launch":{"mode":"headless","protocol":"acp","deadline_s":600}}`)
	if err := strictPresetJSON(rawOK, &okPreset); err != nil {
		t.Fatalf("strictPresetJSON with protocol=acp failed: %v", err)
	}
	if okPreset.Launch == nil || okPreset.Launch.Protocol != "acp" {
		t.Fatalf("parsed Launch = %+v", okPreset.Launch)
	}
	if !(acpLaunchOptions{}).active(okPreset) {
		t.Fatal("expected acpLaunchOptions.active to be true for protocol=acp preset")
	}
}

func TestRunACPEpisodeChildSeesToken(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, agent := range []string{"claude", "codex", "agy", "oma"} {
		t.Run(agent, func(t *testing.T) {
			t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "fake-acp-token")
			t.Setenv("AILANG_REGISTRY_API_KEY", "fake-registry")
			t.Setenv("AILANG_REGISTRY", "fake-origin")
			root := t.TempDir()
			obs, wantFile := filepath.Join(root, "observed"), filepath.Join(root, "expected")
			if err := os.WriteFile(wantFile, []byte("fake-acp-token\n"), 0600); err != nil {
				t.Fatal(err)
			}
			script := `umask 077
read -r expected < "$2"
match=false; present=false; registry=false; origin=false
[ "$CLAUDE_CODE_OAUTH_TOKEN" = "$expected" ] && match=true
[ "${CLAUDE_CODE_OAUTH_TOKEN+x}" = x ] && present=true
[ "${AILANG_REGISTRY_API_KEY+x}" = x ] && registry=true
[ "${AILANG_REGISTRY+x}" = x ] && origin=true
printf '%s %s %s %s' "$match" "$present" "$registry" "$origin" > "$1"
shift 2
exec "$@"`
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			var transcript, stderr bytes.Buffer
			res, proc, err := runACPEpisode(ctx, "/bin/sh", []string{"-c", script, "fixture", obs, wantFile, self, "-test.run=^TestHelperACPSubprocess$", "--", "acp-helper"}, acpRunConfig{Agent: agent, Cwd: root, Prompt: "check", TranscriptWriter: &transcript}, &stderr)
			if err != nil || res.StopReason != "end_turn" || proc.ExitCode != 0 || proc.Reason != "exit" {
				t.Fatal("ACP helper failed")
			}
			raw, err := os.ReadFile(obs)
			want := "false false false false"
			if agent == "claude" {
				want = "true true false false"
			}
			if err != nil || string(raw) != want || os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") != "fake-acp-token" || os.Getenv("AILANG_REGISTRY_API_KEY") != "fake-registry" || os.Getenv("AILANG_REGISTRY") != "fake-origin" {
				t.Fatal("ACP child or parent environment mismatch")
			}
		})
	}
}
