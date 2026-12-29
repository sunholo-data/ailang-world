package swarm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/acp"
)

func TestSwarmSpecValidate(t *testing.T) {
	baseSpec := func(workers ...WorkerSpec) SwarmSpec {
		return SwarmSpec{
			Schema:      SchemaV1,
			EpisodeID:   "ep-swarm-01",
			WorktreeDir: "/tmp/worktree",
			WorldURL:    "http://127.0.0.1:7644",
			ParentToken: "parent-tok",
			BoardPath:   "/tmp/ep-swarm-01.swarm-board.jsonl",
			Workers:     workers,
		}
	}

	tests := []struct {
		name    string
		spec    SwarmSpec
		wantErr string
	}{
		{
			name: "valid disjoint siblings a/b and a/b2",
			spec: baseSpec(
				WorkerSpec{Name: "codex-worker", Agent: "codex", PackageDir: "a/b", Task: "implement alpha"},
				WorkerSpec{Name: "agy-worker", Agent: "agy", PackageDir: "a/b2", Task: "implement beta"},
				WorkerSpec{Name: "oma-worker", Agent: "oma", PackageDir: "packages/oma-pkg", Task: "implement oma"},
				WorkerSpec{Name: "motoko-explicit", Agent: "motoko", Command: []string{"motoko-acp", "--stdio"}, PackageDir: "packages/motoko-pkg", Task: "implement motoko"},
				WorkerSpec{Name: "custom_1", Agent: "pi", Command: []string{"pi", "acp"}, PackageDir: "packages/gamma", Task: "verify"},
			),
		},
		{
			name: "rejects motoko without explicit ACP command",
			spec: baseSpec(
				WorkerSpec{Name: "m1", Agent: "motoko", PackageDir: "packages/m", Task: "t1"},
			),
			wantErr: "does not yet support ACP",
		},
		{
			name: "rejects identical package dirs",
			spec: baseSpec(
				WorkerSpec{Name: "w1", Agent: "agy", PackageDir: "packages/alpha", Task: "t1"},
				WorkerSpec{Name: "w2", Agent: "codex", PackageDir: "packages/alpha/", Task: "t2"},
			),
			wantErr: "overlapping package_dir",
		},
		{
			name: "rejects nested package dir a/b inside a",
			spec: baseSpec(
				WorkerSpec{Name: "w1", Agent: "agy", PackageDir: "a", Task: "t1"},
				WorkerSpec{Name: "w2", Agent: "claude", PackageDir: "a/b", Task: "t2"},
			),
			wantErr: "overlapping package_dir",
		},
		{
			name: "rejects deeply nested package dir",
			spec: baseSpec(
				WorkerSpec{Name: "w1", Agent: "agy", PackageDir: "pkg/a/sub/deep", Task: "t1"},
				WorkerSpec{Name: "w2", Agent: "codex", PackageDir: "pkg/a", Task: "t2"},
			),
			wantErr: "overlapping package_dir",
		},
		{
			name: "rejects parent traversal ..",
			spec: baseSpec(
				WorkerSpec{Name: "w1", Agent: "agy", PackageDir: "packages/../secret", Task: "t1"},
			),
			wantErr: "invalid path segment",
		},
		{
			name: "rejects leading slash",
			spec: baseSpec(
				WorkerSpec{Name: "w1", Agent: "agy", PackageDir: "/packages/alpha", Task: "t1"},
			),
			wantErr: "must be a relative path",
		},
		{
			name: "rejects dot package dir",
			spec: baseSpec(
				WorkerSpec{Name: "w1", Agent: "agy", PackageDir: ".", Task: "t1"},
			),
			wantErr: "invalid path segment",
		},
		{
			name: "rejects duplicate worker names",
			spec: baseSpec(
				WorkerSpec{Name: "dup", Agent: "agy", PackageDir: "packages/a", Task: "t1"},
				WorkerSpec{Name: "dup", Agent: "codex", PackageDir: "packages/b", Task: "t2"},
			),
			wantErr: "duplicate worker name",
		},
		{
			name: "rejects invalid worker name uppercase",
			spec: baseSpec(
				WorkerSpec{Name: "BadName", Agent: "agy", PackageDir: "packages/a", Task: "t1"},
			),
			wantErr: "must match",
		},
		{
			name: "rejects unknown agent without explicit command",
			spec: baseSpec(
				WorkerSpec{Name: "w1", Agent: "mystery", PackageDir: "packages/a", Task: "t1"},
			),
			wantErr: "unknown agent",
		},
		{
			name: "rejects non-positive budget override",
			spec: baseSpec(
				WorkerSpec{
					Name:            "w1",
					Agent:           "agy",
					PackageDir:      "packages/a",
					Task:            "t1",
					BudgetOverrides: map[string]int64{"Workspace.Write": 0},
				},
			),
			wantErr: "must be > 0",
		},
		{
			name: "rejects wrong schema",
			spec: func() SwarmSpec {
				s := baseSpec(WorkerSpec{Name: "w1", Agent: "agy", PackageDir: "packages/a", Task: "t1"})
				s.Schema = "world/swarm/v99"
				return s
			}(),
			wantErr: "unsupported schema",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.spec.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Validate() err = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestDefaultAgentCommandOmaAndMotoko(t *testing.T) {
	got, err := DefaultAgentCommand("oma")
	if err != nil {
		t.Fatalf("DefaultAgentCommand(oma): %v", err)
	}
	want := []string{"oma", "--acp", "--mcp-only"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("DefaultAgentCommand(oma) = %q, want %q", got, want)
	}
	if _, err := DefaultAgentCommand("motoko"); err == nil || !strings.Contains(err.Error(), "does not yet support ACP") {
		t.Fatalf("DefaultAgentCommand(motoko) err = %v, want ACP unsupported error", err)
	}
}

func TestBoardPersistenceAndRead(t *testing.T) {
	dir := t.TempDir()
	boardPath := filepath.Join(dir, "ep-1.swarm-board.jsonl")

	b, err := OpenBoard(boardPath)
	if err != nil {
		t.Fatalf("OpenBoard: %v", err)
	}

	m1, err := b.Post(BoardMessage{From: "coordinator", Kind: KindCheckout, PackageDir: "packages/a", Body: "start a"})
	if err != nil {
		t.Fatalf("Post 1: %v", err)
	}
	m2, err := b.Post(BoardMessage{From: "worker-a", Kind: KindPost, PackageDir: "packages/a", Body: "progress"})
	if err != nil {
		t.Fatalf("Post 2: %v", err)
	}
	if m1.Seq != 1 || m2.Seq != 2 {
		t.Fatalf("seqs = (%d, %d), want (1, 2)", m1.Seq, m2.Seq)
	}

	since1 := b.Read(1)
	if len(since1) != 1 || since1[0].Seq != 2 || since1[0].Body != "progress" {
		t.Fatalf("Read(1) = %+v, want only seq 2", since1)
	}

	if _, err := b.Post(BoardMessage{From: "worker-a", Kind: "bogus", Body: "x"}); err == nil {
		t.Fatal("expected error for invalid board kind")
	}

	// Re-open from disk and verify sequence numbers continue monotonically.
	b2, err := OpenBoard(boardPath)
	if err != nil {
		t.Fatalf("re-open board: %v", err)
	}
	m3, err := b2.Post(BoardMessage{From: "coordinator", Kind: KindCheckin, PackageDir: "packages/a", Body: "done"})
	if err != nil {
		t.Fatalf("Post 3: %v", err)
	}
	if m3.Seq != 3 {
		t.Fatalf("reopened seq = %d, want 3", m3.Seq)
	}
	snap := b2.Snapshot()
	if len(snap) != 3 {
		t.Fatalf("Snapshot len = %d, want 3", len(snap))
	}
}

type roundTripHandler struct {
	handler http.Handler
}

func (rt roundTripHandler) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	rt.handler.ServeHTTP(rec, req)
	return rec.Result(), nil
}

func TestHTTPNarrower(t *testing.T) {
	var gotNarrowAuth string
	var gotNarrowReq wireSessionNarrowRequest
	var gotRevokeReq wireSessionRevokeChildRequest

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/session/narrow":
			gotNarrowAuth = r.Header.Get("Authorization")
			dec := json.NewDecoder(r.Body)
			dec.DisallowUnknownFields()
			if err := dec.Decode(&gotNarrowReq); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(wireSessionNarrowResponse{
				Episode:            "ep-http",
				ParentCredentialID: "parent-id",
				ChildCredentialID:  "child-id-1",
				Token:              "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
				PackageDir:         "packages/alpha",
				ExpiresAt:          1800000000,
				EventRef:           "sha256:evt1",
			})
		case "/v1/session/revoke-child":
			dec := json.NewDecoder(r.Body)
			dec.DisallowUnknownFields()
			if err := dec.Decode(&gotRevokeReq); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"episode":"ep-http","child_credential_id":"child-id-1"}`))
		default:
			http.NotFound(w, r)
		}
	})

	narrower := &HTTPNarrower{Client: &http.Client{Transport: roundTripHandler{handler: handler}}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	child, err := narrower.Narrow(ctx, NarrowRequest{
		WorldURL:        "http://127.0.0.1:7644",
		ParentToken:     "secret-parent-token",
		PackageDir:      "packages/alpha",
		BudgetOverrides: map[string]int64{"Workspace.Write": 25},
		TTLSeconds:      300,
	})
	if err != nil {
		t.Fatalf("Narrow: %v", err)
	}
	if gotNarrowAuth != "Bearer secret-parent-token" {
		t.Fatalf("Authorization = %q, want Bearer secret-parent-token", gotNarrowAuth)
	}
	if len(gotNarrowReq.Grants) != 2 {
		t.Fatalf("grants len = %d, want 2: %+v", len(gotNarrowReq.Grants), gotNarrowReq.Grants)
	}
	if gotNarrowReq.Grants[0].Effect != "Workspace.Write" || gotNarrowReq.Grants[0].Scope != "package:packages/alpha" || gotNarrowReq.Grants[0].Budget != 25 {
		t.Fatalf("write grant = %+v", gotNarrowReq.Grants[0])
	}
	if child.ChildCredentialID != "child-id-1" || child.PackageDir != "packages/alpha" {
		t.Fatalf("unexpected child = %+v", child)
	}

	if err := narrower.Revoke(ctx, RevokeRequest{
		WorldURL:          "http://127.0.0.1:7644",
		ParentToken:       "secret-parent-token",
		ChildCredentialID: child.ChildCredentialID,
		Reclaim:           true,
	}); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if gotRevokeReq.ChildCredentialID != "child-id-1" || gotRevokeReq.Reclaim == nil || !*gotRevokeReq.Reclaim {
		t.Fatalf("revoke req = %+v", gotRevokeReq)
	}
}

// mockNarrower records Narrow/Revoke calls in memory for concurrent tests.
type mockNarrower struct {
	mu           sync.Mutex
	nextID       int
	failOnPkg    string
	narrowedByID map[string]NarrowedChild
	revokedIDs   map[string]int
	revokedOrder []string
}

func newMockNarrower() *mockNarrower {
	return &mockNarrower{
		narrowedByID: make(map[string]NarrowedChild),
		revokedIDs:   make(map[string]int),
	}
}

func (m *mockNarrower) Narrow(ctx context.Context, req NarrowRequest) (NarrowedChild, error) {
	if err := ctx.Err(); err != nil {
		return NarrowedChild{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failOnPkg != "" && req.PackageDir == m.failOnPkg {
		return NarrowedChild{}, fmt.Errorf("z3 narrow denied for %s", req.PackageDir)
	}
	m.nextID++
	credID := fmt.Sprintf("cred-%d-%s", m.nextID, strings.ReplaceAll(req.PackageDir, "/", "_"))
	tok := fmt.Sprintf("child-token-%d-%s", m.nextID, strings.ReplaceAll(req.PackageDir, "/", "_"))
	child := NarrowedChild{
		Episode:           "ep-test",
		ChildCredentialID: credID,
		Token:             tok,
		PackageDir:        req.PackageDir,
	}
	m.narrowedByID[credID] = child
	return child, nil
}

func (m *mockNarrower) Revoke(ctx context.Context, req RevokeRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.revokedIDs[req.ChildCredentialID]++
	m.revokedOrder = append(m.revokedOrder, req.ChildCredentialID)
	return nil
}

// mockACPServer handles ACP JSON-RPC 2.0 over an io.Pipe pair in-process.
type mockACPServer struct {
	workerName string
	in         io.Reader
	out        io.Writer

	mu         sync.Mutex
	initParams *acp.InitializeParams
	newParams  *acp.SessionNewParams
	canceled   atomic.Bool

	onPrompt func(sessionID string, sendUpdate func(acp.SessionUpdate)) (string, *acp.RPCError)
}

type rawRPCMsg struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *acp.RPCError   `json:"error,omitempty"`
}

func (s *mockACPServer) serve() {
	br := bufio.NewReader(s.in)
	var writeMu sync.Mutex
	writeMsg := func(m rawRPCMsg) {
		b, _ := json.Marshal(m)
		b = append(b, '\n')
		writeMu.Lock()
		_, _ = s.out.Write(b)
		writeMu.Unlock()
	}

	for {
		line, err := br.ReadBytes('\n')
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			var req rawRPCMsg
			if json.Unmarshal(trimmed, &req) == nil {
				switch req.Method {
				case acp.MethodInitialize:
					var p acp.InitializeParams
					_ = json.Unmarshal(req.Params, &p)
					s.mu.Lock()
					s.initParams = &p
					s.mu.Unlock()
					res, _ := json.Marshal(acp.InitializeResult{
						ProtocolVersion: acp.ProtocolVersion,
						AgentInfo:       &acp.Implementation{Name: s.workerName, Version: "test"},
					})
					writeMsg(rawRPCMsg{JSONRPC: acp.JSONRPCVersion, ID: req.ID, Result: res})

				case acp.MethodSessionNew:
					var p acp.SessionNewParams
					_ = json.Unmarshal(req.Params, &p)
					s.mu.Lock()
					s.newParams = &p
					s.mu.Unlock()
					res, _ := json.Marshal(acp.SessionNewResult{SessionID: "sess-" + s.workerName})
					writeMsg(rawRPCMsg{JSONRPC: acp.JSONRPCVersion, ID: req.ID, Result: res})

				case acp.MethodSessionPrompt:
					var p acp.SessionPromptParams
					_ = json.Unmarshal(req.Params, &p)
					go func(id json.RawMessage, sessionID string) {
						sendUpdate := func(u acp.SessionUpdate) {
							rawParams, _ := json.Marshal(acp.SessionUpdateParams{
								SessionID: sessionID,
								Update:    u,
							})
							writeMsg(rawRPCMsg{
								JSONRPC: acp.JSONRPCVersion,
								Method:  acp.MethodSessionUpdate,
								Params:  rawParams,
							})
						}
						stopReason := "end_turn"
						var rpcErr *acp.RPCError
						if s.onPrompt != nil {
							stopReason, rpcErr = s.onPrompt(sessionID, sendUpdate)
						}
						if rpcErr != nil {
							writeMsg(rawRPCMsg{JSONRPC: acp.JSONRPCVersion, ID: id, Error: rpcErr})
							return
						}
						res, _ := json.Marshal(acp.SessionPromptResult{StopReason: stopReason})
						writeMsg(rawRPCMsg{JSONRPC: acp.JSONRPCVersion, ID: id, Result: res})
					}(req.ID, p.SessionID)

				case acp.MethodSessionCancel:
					s.canceled.Store(true)
				}
			}
		}
		if err != nil {
			return
		}
	}
}

func startMockACPClient(srv *mockACPServer, opts acp.Options) (*acp.Client, func() error) {
	c2sR, c2sW := io.Pipe()
	s2cR, s2cW := io.Pipe()
	srv.in = c2sR
	srv.out = s2cW

	done := make(chan struct{})
	go func() {
		defer close(done)
		srv.serve()
	}()

	client := acp.NewClient(s2cR, c2sW, opts)
	cleanup := func() error {
		_ = c2sW.Close()
		_ = s2cW.Close()
		_ = c2sR.Close()
		_ = s2cR.Close()
		<-done
		return nil
	}
	return client, cleanup
}

func TestSwarmConcurrentHeterogeneousWorkers(t *testing.T) {
	sessionsDir := t.TempDir()
	boardPath := filepath.Join(sessionsDir, "ep-swarm.swarm-board.jsonl")

	narrower := newMockNarrower()

	// Barrier ensures BOTH heterogeneous workers are inside session/prompt
	// simultaneously before either completes, proving true concurrency.
	var arrived atomic.Int32
	bothRunning := make(chan struct{})

	var serversMu sync.Mutex
	servers := make(map[string]*mockACPServer)

	driver := &ACPWorkerDriver{
		StartClient: func(launch WorkerLaunch, opts acp.Options) (*acp.Client, func() error, error) {
			srv := &mockACPServer{
				workerName: launch.Worker.Name,
				onPrompt: func(sessionID string, sendUpdate func(acp.SessionUpdate)) (string, *acp.RPCError) {
					if arrived.Add(1) == 2 {
						close(bothRunning)
					}
					select {
					case <-bothRunning:
					case <-time.After(3 * time.Second):
						return "", &acp.RPCError{Code: acp.ErrCodeInternal, Message: "workers did not execute concurrently"}
					}
					sendUpdate(acp.SessionUpdate{
						SessionUpdate: acp.UpdateAgentMessageChunk,
						Content:       &acp.ContentBlock{Type: "text", Text: "working on " + launch.PackageDir},
					})
					return "end_turn", nil
				},
			}
			serversMu.Lock()
			servers[launch.Worker.Name] = srv
			serversMu.Unlock()
			c, cleanup := startMockACPClient(srv, opts)
			return c, cleanup, nil
		},
	}

	runner := NewRunner(narrower, driver)
	spec := SwarmSpec{
		Schema:      SchemaV1,
		EpisodeID:   "ep-swarm",
		WorktreeDir: "/tmp/worktree",
		WorldURL:    "http://127.0.0.1:7644",
		ParentToken: "parent-bearer-token",
		BoardPath:   boardPath,
		SessionsDir: sessionsDir,
		Workers: []WorkerSpec{
			{Name: "codex-worker", Agent: "codex", PackageDir: "packages/alpha", Task: "implement alpha"},
			{Name: "agy-worker", Agent: "agy", PackageDir: "packages/beta", Task: "implement beta"},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := runner.Run(ctx, spec)
	if err != nil {
		t.Fatalf("Runner.Run failed: %v", err)
	}
	if len(res.Workers) != 2 {
		t.Fatalf("Workers len = %d, want 2", len(res.Workers))
	}

	// Verify each worker got its own narrowed child token in session/new mcpServers,
	// advertised fs=false/terminal=false, emitted acp.session_update transcript, and was revoked.
	seenTokens := make(map[string]string)
	for _, wr := range res.Workers {
		if wr.Err != nil {
			t.Fatalf("worker %s err: %v", wr.Name, wr.Err)
		}
		if wr.StopReason != "end_turn" {
			t.Fatalf("worker %s stop_reason = %q, want end_turn", wr.Name, wr.StopReason)
		}
		if !wr.Revoked {
			t.Fatalf("worker %s was not revoked", wr.Name)
		}
		if narrower.revokedIDs[wr.ChildCredentialID] != 1 {
			t.Fatalf("worker %s revoke count = %d, want 1", wr.Name, narrower.revokedIDs[wr.ChildCredentialID])
		}

		srv := servers[wr.Name]
		if srv.initParams == nil || srv.initParams.ClientCapabilities.FS.ReadTextFile || srv.initParams.ClientCapabilities.FS.WriteTextFile || srv.initParams.ClientCapabilities.Terminal {
			t.Fatalf("worker %s unexpected clientCapabilities: %+v", wr.Name, srv.initParams)
		}
		if srv.newParams == nil || len(srv.newParams.MCPServers) != 1 {
			t.Fatalf("worker %s unexpected session/new params: %+v", wr.Name, srv.newParams)
		}
		mcpSrv := srv.newParams.MCPServers[0]
		if mcpSrv.Name != "world" || len(mcpSrv.Env) != 1 || mcpSrv.Env[0].Name != "WORLD_SESSION" {
			t.Fatalf("worker %s unexpected mcpServer: %+v", wr.Name, mcpSrv)
		}
		childTok := mcpSrv.Env[0].Value
		wantTok := narrower.narrowedByID[wr.ChildCredentialID].Token
		if childTok != wantTok {
			t.Fatalf("worker %s WORLD_SESSION = %q, want %q", wr.Name, childTok, wantTok)
		}
		if prev, dup := seenTokens[childTok]; dup {
			t.Fatalf("workers %s and %s shared child token %q", prev, wr.Name, childTok)
		}
		seenTokens[childTok] = wr.Name

		// Verify per-worker transcript file contains canonical acp.session_update JSONL.
		data, err := os.ReadFile(wr.TranscriptPath)
		if err != nil {
			t.Fatalf("read transcript %s: %v", wr.TranscriptPath, err)
		}
		var evt acp.TranscriptEvent
		if err := json.Unmarshal(bytes.TrimSpace(data), &evt); err != nil {
			t.Fatalf("parse transcript %s: %v", wr.TranscriptPath, err)
		}
		if evt.Type != acp.TranscriptEventType || evt.SessionID != "sess-"+wr.Name {
			t.Fatalf("unexpected transcript event for %s: %+v", wr.Name, evt)
		}
	}

	// Verify shared board has 2 checkouts + 2 checkins.
	var checkouts, checkins int
	for _, msg := range res.Board {
		switch msg.Kind {
		case KindCheckout:
			checkouts++
		case KindCheckin:
			checkins++
		}
	}
	if checkouts != 2 || checkins != 2 {
		t.Fatalf("board checkouts=%d checkins=%d, want 2 and 2; board=%+v", checkouts, checkins, res.Board)
	}
}

func TestSwarmFailClosedRevocationOnMidwayNarrowFailure(t *testing.T) {
	sessionsDir := t.TempDir()
	boardPath := filepath.Join(sessionsDir, "ep-fail-narrow.swarm-board.jsonl")

	narrower := newMockNarrower()
	narrower.failOnPkg = "packages/gamma"

	var launched atomic.Int32
	driver := &ACPWorkerDriver{
		StartClient: func(launch WorkerLaunch, opts acp.Options) (*acp.Client, func() error, error) {
			launched.Add(1)
			return nil, nil, errors.New("should not launch any worker when narrow fails")
		},
	}

	runner := NewRunner(narrower, driver)
	spec := SwarmSpec{
		Schema:      SchemaV1,
		EpisodeID:   "ep-fail-narrow",
		WorktreeDir: "/tmp/worktree",
		WorldURL:    "http://127.0.0.1:7644",
		ParentToken: "parent-tok",
		BoardPath:   boardPath,
		Workers: []WorkerSpec{
			{Name: "w1", Agent: "agy", PackageDir: "packages/alpha", Task: "t1"},
			{Name: "w2", Agent: "codex", PackageDir: "packages/beta", Task: "t2"},
			{Name: "w3", Agent: "claude", PackageDir: "packages/gamma", Task: "t3"},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := runner.Run(ctx, spec)
	if err == nil {
		t.Fatal("expected error when narrow fails halfway through")
	}
	if launched.Load() != 0 {
		t.Fatalf("launched %d workers despite narrow failure, want 0", launched.Load())
	}
	if len(narrower.narrowedByID) != 2 {
		t.Fatalf("narrowed count = %d, want 2", len(narrower.narrowedByID))
	}
	for id := range narrower.narrowedByID {
		if narrower.revokedIDs[id] != 1 {
			t.Fatalf("already-narrowed child %s was not revoked fail-closed (count=%d)", id, narrower.revokedIDs[id])
		}
	}
	if len(res.Board) != 1 || res.Board[0].Kind != KindError {
		t.Fatalf("expected 1 board error entry, got %+v", res.Board)
	}
}

func TestSwarmFailClosedRevocationOnWorkerErrorAndCancel(t *testing.T) {
	t.Run("worker RPC failure revokes all child tokens", func(t *testing.T) {
		sessionsDir := t.TempDir()
		boardPath := filepath.Join(sessionsDir, "ep-worker-err.swarm-board.jsonl")
		narrower := newMockNarrower()

		driver := &ACPWorkerDriver{
			StartClient: func(launch WorkerLaunch, opts acp.Options) (*acp.Client, func() error, error) {
				srv := &mockACPServer{
					workerName: launch.Worker.Name,
					onPrompt: func(sessionID string, _ func(acp.SessionUpdate)) (string, *acp.RPCError) {
						if launch.Worker.Name == "w-fail" {
							return "", &acp.RPCError{Code: acp.ErrCodeInternal, Message: "boom"}
						}
						return "end_turn", nil
					},
				}
				c, cleanup := startMockACPClient(srv, opts)
				return c, cleanup, nil
			},
		}

		runner := NewRunner(narrower, driver)
		spec := SwarmSpec{
			Schema:      SchemaV1,
			EpisodeID:   "ep-worker-err",
			WorktreeDir: "/tmp/worktree",
			WorldURL:    "http://127.0.0.1:7644",
			ParentToken: "parent-tok",
			BoardPath:   boardPath,
			Workers: []WorkerSpec{
				{Name: "w-ok", Agent: "agy", PackageDir: "packages/alpha", Task: "t1"},
				{Name: "w-fail", Agent: "codex", PackageDir: "packages/beta", Task: "t2"},
			},
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		res, err := runner.Run(ctx, spec)
		if err == nil {
			t.Fatal("expected error from failing worker")
		}
		for _, wr := range res.Workers {
			if !wr.Revoked || narrower.revokedIDs[wr.ChildCredentialID] != 1 {
				t.Fatalf("worker %s not revoked cleanly: revoked=%v count=%d", wr.Name, wr.Revoked, narrower.revokedIDs[wr.ChildCredentialID])
			}
		}
		var checkins, errs int
		for _, m := range res.Board {
			if m.Kind == KindCheckin {
				checkins++
			}
			if m.Kind == KindError {
				errs++
			}
		}
		if checkins != 1 || errs != 1 {
			t.Fatalf("board checkins=%d errs=%d, want 1 and 1", checkins, errs)
		}
	})

	t.Run("context cancel sends session/cancel and still revokes child token", func(t *testing.T) {
		sessionsDir := t.TempDir()
		boardPath := filepath.Join(sessionsDir, "ep-cancel.swarm-board.jsonl")
		narrower := newMockNarrower()

		promptStarted := make(chan struct{})
		var srvRef *mockACPServer

		driver := &ACPWorkerDriver{
			StartClient: func(launch WorkerLaunch, opts acp.Options) (*acp.Client, func() error, error) {
				srv := &mockACPServer{
					workerName: launch.Worker.Name,
					onPrompt: func(sessionID string, _ func(acp.SessionUpdate)) (string, *acp.RPCError) {
						close(promptStarted)
						// Block until canceled or timeout.
						deadline := time.Now().Add(2 * time.Second)
						for time.Now().Before(deadline) {
							if srvRef.canceled.Load() {
								return "cancelled", nil
							}
							time.Sleep(5 * time.Millisecond)
						}
						return "timeout", nil
					},
				}
				srvRef = srv
				c, cleanup := startMockACPClient(srv, opts)
				return c, cleanup, nil
			},
		}

		runner := NewRunner(narrower, driver)
		spec := SwarmSpec{
			Schema:      SchemaV1,
			EpisodeID:   "ep-cancel",
			WorktreeDir: "/tmp/worktree",
			WorldURL:    "http://127.0.0.1:7644",
			ParentToken: "parent-tok",
			BoardPath:   boardPath,
			Workers: []WorkerSpec{
				{Name: "w-slow", Agent: "agy", PackageDir: "packages/alpha", Task: "long task"},
			},
		}

		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			<-promptStarted
			cancel()
		}()

		res, err := runner.Run(ctx, spec)
		if err == nil {
			t.Fatal("expected context cancellation error")
		}
		if !srvRef.canceled.Load() {
			t.Fatal("expected session/cancel notification to be sent on ctx cancel")
		}
		if len(res.Workers) != 1 || !res.Workers[0].Revoked {
			t.Fatalf("expected worker token revoked even after ctx cancel: %+v", res.Workers)
		}
	})
}
