package acp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

// mockACPServer is an in-process ACP JSON-RPC 2.0 server over io.Pipe for
// deterministic, zero-subprocess unit tests.
type mockACPServer struct {
	r       io.Reader
	w       io.Writer
	writeMu sync.Mutex

	onInit   func(raw json.RawMessage, p InitializeParams) (InitializeResult, *RPCError)
	onNew    func(p SessionNewParams) (SessionNewResult, *RPCError)
	onPrompt func(s *mockACPServer, p SessionPromptParams) (SessionPromptResult, *RPCError)
	onCancel func(p SessionCancelParams)

	pendingMu sync.Mutex
	pending   map[int64]chan rpcMessage
	nextID    int64
	done      chan struct{}
}

func newMockACPServer(t *testing.T, opts Options) (*Client, *mockACPServer) {
	t.Helper()
	clientToSrvR, clientToSrvW := io.Pipe()
	srvToClientR, srvToClientW := io.Pipe()

	srv := &mockACPServer{
		r:       clientToSrvR,
		w:       srvToClientW,
		pending: make(map[int64]chan rpcMessage),
		done:    make(chan struct{}),
	}
	go srv.serve()

	client := NewClient(srvToClientR, clientToSrvW, opts)
	t.Cleanup(func() {
		_ = client.Close()
		_ = clientToSrvR.Close()
		_ = srvToClientW.Close()
		<-srv.done
	})
	return client, srv
}

func (s *mockACPServer) writeMsg(msg rpcMessage) error {
	b, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err = s.w.Write(b)
	return err
}

func (s *mockACPServer) notify(method string, params any) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	return s.writeMsg(rpcMessage{
		JSONRPC: JSONRPCVersion,
		Method:  method,
		Params:  raw,
	})
}

func (s *mockACPServer) requestPermission(ctx context.Context, req RequestPermissionParams) (RequestPermissionResult, error) {
	s.pendingMu.Lock()
	s.nextID++
	id := s.nextID
	ch := make(chan rpcMessage, 1)
	s.pending[id] = ch
	s.pendingMu.Unlock()

	rawParams, err := json.Marshal(req)
	if err != nil {
		return RequestPermissionResult{}, err
	}
	rawID, _ := json.Marshal(id)
	if err := s.writeMsg(rpcMessage{
		JSONRPC: JSONRPCVersion,
		ID:      rawID,
		Method:  MethodSessionRequestPermission,
		Params:  rawParams,
	}); err != nil {
		return RequestPermissionResult{}, err
	}

	select {
	case resp := <-ch:
		if resp.Error != nil {
			return RequestPermissionResult{}, resp.Error
		}
		var out RequestPermissionResult
		if err := json.Unmarshal(resp.Result, &out); err != nil {
			return RequestPermissionResult{}, err
		}
		return out, nil
	case <-ctx.Done():
		return RequestPermissionResult{}, ctx.Err()
	}
}

func (s *mockACPServer) serve() {
	defer close(s.done)
	br := bufio.NewReader(s.r)
	for {
		line, err := br.ReadBytes('\n')
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			var msg rpcMessage
			if json.Unmarshal(trimmed, &msg) == nil {
				s.dispatch(msg)
			}
		}
		if err != nil {
			return
		}
	}
}

func (s *mockACPServer) dispatch(msg rpcMessage) {
	if msg.Method == "" && len(msg.ID) > 0 {
		id, err := parseNumericID(msg.ID)
		if err != nil {
			return
		}
		s.pendingMu.Lock()
		ch, ok := s.pending[id]
		if ok {
			delete(s.pending, id)
		}
		s.pendingMu.Unlock()
		if ok {
			ch <- msg
		}
		return
	}

	switch msg.Method {
	case MethodInitialize:
		var p InitializeParams
		_ = json.Unmarshal(msg.Params, &p)
		var res InitializeResult
		var rpcErr *RPCError
		if s.onInit != nil {
			res, rpcErr = s.onInit(msg.Params, p)
		} else {
			res = InitializeResult{ProtocolVersion: ProtocolVersion}
		}
		s.reply(msg.ID, res, rpcErr)

	case MethodSessionNew:
		var p SessionNewParams
		_ = json.Unmarshal(msg.Params, &p)
		var res SessionNewResult
		var rpcErr *RPCError
		if s.onNew != nil {
			res, rpcErr = s.onNew(p)
		} else {
			res = SessionNewResult{SessionID: "sess-1"}
		}
		s.reply(msg.ID, res, rpcErr)

	case MethodSessionPrompt:
		var p SessionPromptParams
		_ = json.Unmarshal(msg.Params, &p)
		// Run prompt handler concurrently so the mock server can keep reading
		// permission responses and session/cancel notifications while Prompt is
		// in flight.
		go func(id json.RawMessage, params SessionPromptParams) {
			var res SessionPromptResult
			var rpcErr *RPCError
			if s.onPrompt != nil {
				res, rpcErr = s.onPrompt(s, params)
			} else {
				res = SessionPromptResult{StopReason: "end_turn"}
			}
			s.reply(id, res, rpcErr)
		}(msg.ID, p)

	case MethodSessionCancel:
		var p SessionCancelParams
		_ = json.Unmarshal(msg.Params, &p)
		if s.onCancel != nil {
			s.onCancel(p)
		}
	}
}

func (s *mockACPServer) reply(id json.RawMessage, res any, rpcErr *RPCError) {
	if rpcErr != nil {
		_ = s.writeMsg(rpcMessage{JSONRPC: JSONRPCVersion, ID: id, Error: rpcErr})
		return
	}
	raw, _ := json.Marshal(res)
	_ = s.writeMsg(rpcMessage{JSONRPC: JSONRPCVersion, ID: id, Result: raw})
}

func TestInitializeAdvertisesConfinedCapabilities(t *testing.T) {
	client, srv := newMockACPServer(t, Options{})

	var gotRaw json.RawMessage
	var gotParams InitializeParams
	srv.onInit = func(raw json.RawMessage, p InitializeParams) (InitializeResult, *RPCError) {
		gotRaw = raw
		gotParams = p
		return InitializeResult{
			ProtocolVersion: ProtocolVersion,
			AgentInfo:       &Implementation{Name: "mock-agy", Version: "1.0.0"},
		}, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := client.Initialize(ctx)
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if res.ProtocolVersion != ProtocolVersion {
		t.Fatalf("ProtocolVersion = %d, want %d", res.ProtocolVersion, ProtocolVersion)
	}
	if res.AgentInfo == nil || res.AgentInfo.Name != "mock-agy" {
		t.Fatalf("AgentInfo = %+v, want mock-agy", res.AgentInfo)
	}
	if gotParams.ClientCapabilities.FS.ReadTextFile || gotParams.ClientCapabilities.FS.WriteTextFile {
		t.Fatalf("FS capabilities must be false, got %+v", gotParams.ClientCapabilities.FS)
	}
	if gotParams.ClientCapabilities.Terminal {
		t.Fatalf("Terminal capability must be false, got true")
	}

	// Verify explicit false fields are present on the JSON wire (not omitted).
	rawStr := string(gotRaw)
	for _, want := range []string{`"readTextFile":false`, `"writeTextFile":false`, `"terminal":false`} {
		if !strings.Contains(rawStr, want) {
			t.Fatalf("initialize wire payload missing %s: %s", want, rawStr)
		}
	}
}

func TestNewSessionPassesWorldMCPServersSynchronouslyBeforePrompt(t *testing.T) {
	client, srv := newMockACPServer(t, Options{})

	var mu sync.Mutex
	var order []string
	var attached []MCPServerConfig

	srv.onNew = func(p SessionNewParams) (SessionNewResult, *RPCError) {
		mu.Lock()
		order = append(order, "session/new")
		attached = append([]MCPServerConfig(nil), p.MCPServers...)
		mu.Unlock()
		if p.Cwd != "/workspace/repo" {
			return SessionNewResult{}, &RPCError{Code: ErrCodeInvalidArgs, Message: "unexpected cwd"}
		}
		return SessionNewResult{SessionID: "sess-world-42"}, nil
	}
	srv.onPrompt = func(_ *mockACPServer, p SessionPromptParams) (SessionPromptResult, *RPCError) {
		mu.Lock()
		order = append(order, "session/prompt")
		hasMCP := len(attached) == 1 && attached[0].Name == "world"
		mu.Unlock()
		if !hasMCP {
			return SessionPromptResult{}, &RPCError{Code: ErrCodeInternal, Message: "mcpServers not attached before prompt"}
		}
		if p.SessionID != "sess-world-42" {
			return SessionPromptResult{}, &RPCError{Code: ErrCodeInvalidArgs, Message: "wrong sessionId"}
		}
		return SessionPromptResult{StopReason: "end_turn"}, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := client.Initialize(ctx); err != nil {
		t.Fatalf("Initialize: %v", err)
	}
	sess, err := client.NewSession(ctx, "/workspace/repo", []MCPServerConfig{
		{
			Name:    "world",
			Command: "/usr/local/bin/ailang-worldd",
			Args:    []string{"mcp", "--session", "ep-1"},
			Env:     []EnvVariable{{Name: "WORLD_SESSION", Value: "ep-1"}},
		},
	})
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	if sess.SessionID != "sess-world-42" {
		t.Fatalf("SessionID = %q, want sess-world-42", sess.SessionID)
	}

	promptRes, err := client.Prompt(ctx, sess.SessionID, "Read README.md via World MCP")
	if err != nil {
		t.Fatalf("Prompt: %v", err)
	}
	if promptRes.StopReason != "end_turn" {
		t.Fatalf("StopReason = %q, want end_turn", promptRes.StopReason)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(order) != 2 || order[0] != "session/new" || order[1] != "session/prompt" {
		t.Fatalf("call order = %v, want [session/new session/prompt]", order)
	}
	if len(attached) != 1 || attached[0].Command != "/usr/local/bin/ailang-worldd" {
		t.Fatalf("attached mcpServers = %+v", attached)
	}
}

func TestPromptStreamsUpdatesToCallbackAndCanonicalTranscript(t *testing.T) {
	fixedTime := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	var transcript bytes.Buffer
	var mu sync.Mutex
	var gotUpdates []SessionUpdateParams

	client, srv := newMockACPServer(t, Options{
		TranscriptWriter: &transcript,
		Now:              func() time.Time { return fixedTime },
		OnUpdate: func(u SessionUpdateParams) {
			mu.Lock()
			gotUpdates = append(gotUpdates, u)
			mu.Unlock()
		},
	})

	srv.onPrompt = func(s *mockACPServer, p SessionPromptParams) (SessionPromptResult, *RPCError) {
		_ = s.notify(MethodSessionUpdate, SessionUpdateParams{
			SessionID: p.SessionID,
			Update: SessionUpdate{
				SessionUpdate: UpdateAgentMessageChunk,
				Content:       &ContentBlock{Type: "text", Text: "Inspecting repository..."},
			},
		})
		_ = s.notify(MethodSessionUpdate, SessionUpdateParams{
			SessionID: p.SessionID,
			Update: SessionUpdate{
				SessionUpdate: UpdateToolCall,
				ToolCallID:    "tc-1",
				Title:         "ailang-world_world/ailang-read",
				Kind:          "read",
				Status:        "in_progress",
				RawInput:      json.RawMessage(`{"path":"go.mod"}`),
			},
		})
		_ = s.notify(MethodSessionUpdate, SessionUpdateParams{
			SessionID: p.SessionID,
			Update: SessionUpdate{
				SessionUpdate: UpdateToolCallUpdate,
				ToolCallID:    "tc-1",
				Status:        "completed",
				RawOutput:     json.RawMessage(`{"bytes":512}`),
			},
		})
		return SessionPromptResult{StopReason: "end_turn"}, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := client.Prompt(ctx, "sess-stream", "Inspect go.mod")
	if err != nil {
		t.Fatalf("Prompt: %v", err)
	}
	if res.StopReason != "end_turn" {
		t.Fatalf("StopReason = %q, want end_turn", res.StopReason)
	}

	mu.Lock()
	if len(gotUpdates) != 3 {
		t.Fatalf("OnUpdate received %d updates, want 3", len(gotUpdates))
	}
	if gotUpdates[0].Update.SessionUpdate != UpdateAgentMessageChunk || gotUpdates[0].Update.Content.Text != "Inspecting repository..." {
		t.Fatalf("unexpected update[0]: %+v", gotUpdates[0])
	}
	if gotUpdates[1].Update.SessionUpdate != UpdateToolCall || gotUpdates[1].Update.Title != "ailang-world_world/ailang-read" {
		t.Fatalf("unexpected update[1]: %+v", gotUpdates[1])
	}
	if gotUpdates[2].Update.SessionUpdate != UpdateToolCallUpdate || gotUpdates[2].Update.Status != "completed" {
		t.Fatalf("unexpected update[2]: %+v", gotUpdates[2])
	}
	mu.Unlock()

	lines := strings.Split(strings.TrimSpace(transcript.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("transcript has %d lines, want 3:\n%s", len(lines), transcript.String())
	}
	for i, line := range lines {
		var evt TranscriptEvent
		if err := json.Unmarshal([]byte(line), &evt); err != nil {
			t.Fatalf("transcript line %d invalid JSON: %v", i, err)
		}
		if evt.Type != TranscriptEventType {
			t.Fatalf("line %d Type = %q, want %q", i, evt.Type, TranscriptEventType)
		}
		if evt.SessionID != "sess-stream" {
			t.Fatalf("line %d SessionID = %q, want sess-stream", i, evt.SessionID)
		}
		if evt.Timestamp != "2026-12-10T12:00:00Z" {
			t.Fatalf("line %d Timestamp = %q, want 2026-12-10T12:00:00Z", i, evt.Timestamp)
		}
	}
}

func TestRequestPermissionAllowsWorldMCPAndHardDeniesNativeTools(t *testing.T) {
	client, srv := newMockACPServer(t, Options{})

	stdOptions := []PermissionOption{
		{OptionID: "opt-allow", Name: "Allow once", Kind: PermissionAllowOnce},
		{OptionID: "opt-reject", Name: "Reject once", Kind: PermissionRejectOnce},
	}

	cases := []struct {
		title      string
		wantOption string
	}{
		{title: "ailang-world_world/ailang-read", wantOption: "opt-allow"},
		{title: "mcp(world/ailang-edit)", wantOption: "opt-allow"},
		{title: "mcp(ailang-world_world/ailang-exec)", wantOption: "opt-allow"},
		{title: "world__ailang-read", wantOption: "opt-allow"},
		{title: "ailang-world_world__ailang-read", wantOption: "opt-allow"},
		{title: "run_command", wantOption: "opt-reject"},
		{title: "write_file", wantOption: "opt-reject"},
		{title: "read_file", wantOption: "opt-reject"},
		{title: "mcp(github/create_issue)", wantOption: "opt-reject"},
		{title: "", wantOption: "opt-reject"},
	}

	srv.onPrompt = func(s *mockACPServer, p SessionPromptParams) (SessionPromptResult, *RPCError) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for i, tc := range cases {
			permRes, err := s.requestPermission(ctx, RequestPermissionParams{
				SessionID: p.SessionID,
				ToolCall: PermissionToolCall{
					ToolCallID: "tc-perm",
					Title:      tc.title,
				},
				Options: stdOptions,
			})
			if err != nil {
				return SessionPromptResult{}, &RPCError{Code: ErrCodeInternal, Message: err.Error()}
			}
			if permRes.Outcome.Outcome != OutcomeSelected || permRes.Outcome.OptionID != tc.wantOption {
				return SessionPromptResult{}, &RPCError{
					Code:    ErrCodeInternal,
					Message: "case " + tc.title + " (" + string(rune('0'+i)) + "): got " + permRes.Outcome.OptionID + " want " + tc.wantOption,
				}
			}
		}
		return SessionPromptResult{StopReason: "end_turn"}, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := client.Prompt(ctx, "sess-perm", "Test permissions")
	if err != nil {
		t.Fatalf("Prompt permission enforcement failed: %v", err)
	}
	if res.StopReason != "end_turn" {
		t.Fatalf("StopReason = %q, want end_turn", res.StopReason)
	}
}

func TestCancelSendsNotificationAndRespectsContextCancellation(t *testing.T) {
	client, srv := newMockACPServer(t, Options{})

	cancelSeen := make(chan string, 1)
	promptStarted := make(chan struct{})
	srv.onCancel = func(p SessionCancelParams) {
		cancelSeen <- p.SessionID
	}
	srv.onPrompt = func(_ *mockACPServer, p SessionPromptParams) (SessionPromptResult, *RPCError) {
		close(promptStarted)
		// Block until cancelled or server closes.
		select {
		case <-srv.done:
			return SessionPromptResult{StopReason: "cancelled"}, nil
		case <-time.After(5 * time.Second):
			return SessionPromptResult{StopReason: "timeout"}, nil
		}
	}

	promptCtx, promptCancel := context.WithCancel(context.Background())
	promptErrCh := make(chan error, 1)
	go func() {
		_, err := client.Prompt(promptCtx, "sess-cancel", "Long running task")
		promptErrCh <- err
	}()

	select {
	case <-promptStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for prompt to start")
	}

	if err := client.Cancel(context.Background(), "sess-cancel"); err != nil {
		t.Fatalf("Cancel: %v", err)
	}

	select {
	case gotID := <-cancelSeen:
		if gotID != "sess-cancel" {
			t.Fatalf("session/cancel sessionId = %q, want sess-cancel", gotID)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for session/cancel notification")
	}

	promptCancel()
	select {
	case err := <-promptErrCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Prompt error = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for Prompt to return on context cancellation")
	}

	// Cancel with an already-canceled context returns context.Canceled immediately.
	canceledCtx, cancelFn := context.WithCancel(context.Background())
	cancelFn()
	if err := client.Cancel(canceledCtx, "sess-cancel"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Cancel with canceled ctx = %v, want context.Canceled", err)
	}
}

func TestWorldOnlyPermissionPolicyAgyCallMCPToolWrapper(t *testing.T) {
	opts := []PermissionOption{
		{OptionID: "allow", Name: "Allow once", Kind: PermissionAllowOnce},
		{OptionID: "reject", Name: "Reject once", Kind: PermissionRejectOnce},
	}
	cases := []struct {
		name       string
		tc         PermissionToolCall
		wantOption string
	}{
		{
			name: "agy world call_mcp_tool allowed",
			tc: PermissionToolCall{
				ToolCallID: "c1",
				Name:       "call_mcp_tool",
				Title:      "MCP Tool episode-summary",
				Args:       json.RawMessage(`{"ServerName":"world","ToolName":"episode-summary","Arguments":{}}`),
			},
			wantOption: "allow",
		},
		{
			name: "agy ailang-world_world rawInput allowed",
			tc: PermissionToolCall{
				ToolCallID: "c2",
				Name:       "call_mcp_tool",
				Title:      "MCP Tool workspace-restore",
				RawInput:   json.RawMessage(`{"serverName":"ailang-world_world","toolName":"workspace-restore"}`),
			},
			wantOption: "allow",
		},
		{
			name: "non-world MCP server denied",
			tc: PermissionToolCall{
				ToolCallID: "c3",
				Name:       "call_mcp_tool",
				Title:      "MCP Tool read_file",
				Args:       json.RawMessage(`{"ServerName":"filesystem","ToolName":"read_file"}`),
			},
			wantOption: "reject",
		},
		{
			name: "world server with traversal toolName denied",
			tc: PermissionToolCall{
				ToolCallID: "c4",
				Name:       "call_mcp_tool",
				Title:      "MCP Tool evil",
				Args:       json.RawMessage(`{"ServerName":"world","ToolName":"../exec"}`),
			},
			wantOption: "reject",
		},
		{
			name: "malformed args denied",
			tc: PermissionToolCall{
				ToolCallID: "c5",
				Name:       "call_mcp_tool",
				Title:      "MCP Tool episode-summary",
				Args:       json.RawMessage(`{not-json`),
			},
			wantOption: "reject",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := WorldOnlyPermissionPolicy(context.Background(), RequestPermissionParams{
				SessionID: "s1",
				ToolCall:  tc.tc,
				Options:   opts,
			})
			if res.Outcome.Outcome != OutcomeSelected || res.Outcome.OptionID != tc.wantOption {
				t.Fatalf("got outcome=%+v, want optionId=%q", res.Outcome, tc.wantOption)
			}
		})
	}
}
