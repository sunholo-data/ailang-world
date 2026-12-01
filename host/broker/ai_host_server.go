package broker

// Row 286 (design_docs/planned/w-app-ai-actions.md, D-WORLD-140 = B):
// Unix-socket NDJSON v1 AI host-handler server for `ailang run --ai-host <socket>`.
//
// Wire types match upstream AILANG `internal/effects/ai_host.go` (version 1)
// byte-for-byte so an `ailang` child process forwards every `AI` effect op to
// World without holding provider credentials or outbound network access.
// World enforces the operator model allowlist and the run's `Ailang.RunAI` call
// budget before any backend call, records every call deterministically with
// media digests only (never raw media bytes), and replays recorded calls
// deterministically with zero provider invocations.

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// AIHostProtocolVersion is the NDJSON v1 wire protocol version shared with
// upstream `ailang run --ai-host`.
const AIHostProtocolVersion = 1

// EffectAilangRunAI is the row 286 grant authorizing an ailang-run action to
// invoke AI effects through World's host-handler socket.
const EffectAilangRunAI = "Ailang.RunAI"

// Semantic object IDs for content-addressed AI call records and responses.
const (
	AIHostCallRecordV1 = "world/ai-host-call/v1"
	AIHostResponseV1   = "world/ai-host-response/v1"
)

// Structured error codes returned in HostAIResponse.ErrorCode.
const (
	AIHostErrModelNotAllowed   = "model_not_allowed"
	AIHostErrBudgetExhausted   = "budget_exhausted"
	AIHostErrReplayFixtureMiss = "replay_fixture_miss"
	AIHostErrProtocolError     = "protocol_error"
	AIHostErrBackendError      = "backend_error"
)

const (
	defaultAIHostMaxRequestBytes = 64 * 1024 * 1024 // 64 MiB (matches upstream defaultHostAIMaxBytes)
	defaultAIHostReadTimeout     = 30 * time.Second
	defaultAIHostWriteTimeout    = 30 * time.Second
	defaultAIHostSocketName      = "ai.sock"
)

// validAIHostOps enumerates every v1 AI effect op emitted by upstream
// `internal/effects/ai_host.go`.
var validAIHostOps = map[string]bool{
	"call":                        true,
	"call_json":                   true,
	"call_media":                  true,
	"call_image":                  true,
	"call_image_base64":           true,
	"call_image_with_refs":        true,
	"call_image_base64_with_refs": true,
	"call_speech":                 true,
	"step":                        true,
	"step_with_cache":             true,
	"step_with_stream":            true,
}

// HostAIRequest is the version 1 NDJSON request sent from AILANG to World.
// Field names and JSON tags match upstream `internal/effects/ai_host.go`.
type HostAIRequest struct {
	Version          int                   `json:"version"`
	Op               string                `json:"op"`
	Model            string                `json:"model,omitempty"`
	Prompt           string                `json:"prompt,omitempty"`
	Schema           string                `json:"schema,omitempty"`
	Options          string                `json:"options,omitempty"`
	OutputPath       string                `json:"output_path,omitempty"`
	Voice            string                `json:"voice,omitempty"`
	Style            string                `json:"style,omitempty"`
	Media            []HostAIMediaPart     `json:"media,omitempty"`
	Refs             []HostAIImagePart     `json:"refs,omitempty"`
	Messages         []HostAIMessage       `json:"messages,omitempty"`
	Tools            []HostAIToolSchema    `json:"tools,omitempty"`
	CacheBreakpoints []HostCacheBreakpoint `json:"cache_breakpoints,omitempty"`
}

// HostAIMediaPart describes one media input attachment forwarded to the host.
type HostAIMediaPart struct {
	Kind       string `json:"kind,omitempty"`
	Source     string `json:"source,omitempty"`
	Path       string `json:"path,omitempty"`
	Mime       string `json:"mime,omitempty"`
	SHA256     string `json:"sha256,omitempty"`
	BytesB64   string `json:"bytes_b64,omitempty"`
	Resolution string `json:"resolution,omitempty"`
	Options    string `json:"options,omitempty"`
}

// HostAIImagePart describes one reference image attachment forwarded to the host.
type HostAIImagePart struct {
	Source   string `json:"source,omitempty"`
	Path     string `json:"path,omitempty"`
	Mime     string `json:"mime,omitempty"`
	SHA256   string `json:"sha256,omitempty"`
	BytesB64 string `json:"bytes_b64,omitempty"`
}

// HostAIMessage is one multi-turn conversation entry for step* ops.
type HostAIMessage struct {
	Role       string            `json:"role"`
	Content    string            `json:"content,omitempty"`
	ToolCalls  []HostAIToolCall  `json:"tool_calls,omitempty"`
	ToolCallID string            `json:"tool_call_id,omitempty"`
	Media      []HostAIMediaPart `json:"media,omitempty"`
}

// HostAIToolSchema advertises a tool to the model for step* ops.
type HostAIToolSchema struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Parameters  string `json:"parameters,omitempty"`
}

// HostAIToolCall is a model-emitted tool call in a step* request or response.
type HostAIToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// HostCacheBreakpoint carries a prompt-cache hint for step_with_cache/stream.
type HostCacheBreakpoint struct {
	Position string `json:"position"`
	TTL      string `json:"ttl,omitempty"`
}

// HostAIResponse is the version 1 NDJSON final response returned to AILANG.
// Field names and JSON tags match upstream `internal/effects/ai_host.go`.
type HostAIResponse struct {
	OK                       bool             `json:"ok"`
	Output                   string           `json:"output,omitempty"`
	OutputPath               string           `json:"output_path,omitempty"`
	Base64                   string           `json:"base64,omitempty"`
	MimeType                 string           `json:"mime_type,omitempty"`
	PCMBase64                string           `json:"pcm_base64,omitempty"`
	Reasoning                string           `json:"reasoning,omitempty"`
	FinishReason             string           `json:"finish_reason,omitempty"`
	Model                    string           `json:"model,omitempty"`
	ToolCalls                []HostAIToolCall `json:"tool_calls,omitempty"`
	TokensIn                 int              `json:"tokens_in,omitempty"`
	TokensOut                int              `json:"tokens_out,omitempty"`
	TotalTokens              int              `json:"total_tokens,omitempty"`
	ReasonTokens             int              `json:"reason_tokens,omitempty"`
	CacheReadInputTokens     int              `json:"cache_read_input_tokens,omitempty"`
	CacheCreationInputTokens int              `json:"cache_creation_input_tokens,omitempty"`
	CostUSD                  string           `json:"cost_usd,omitempty"`
	ErrorCode                string           `json:"error_code,omitempty"`
	Error                    string           `json:"error,omitempty"`
	Retryable                *bool            `json:"retryable,omitempty"`
}

// AIHostMediaDigest records a media input strictly by content digest and MIME
// type. Raw media bytes are never persisted in AIHostCallRecord.
type AIHostMediaDigest struct {
	SHA256 string `json:"sha256"`
	Mime   string `json:"mime,omitempty"`
}

// AIHostCallRecord is the deterministic audit, content-addressed storage, and
// replay record for one AI host-handler call.
type AIHostCallRecord struct {
	Seq             int                 `json:"seq"`
	Op              string              `json:"op"`
	Model           string              `json:"model"`
	PromptSHA256    string              `json:"prompt_sha256"`
	MediaDigests    []AIHostMediaDigest `json:"media_digests,omitempty"`
	RequestDigest   string              `json:"request_digest"`
	ResponseDigest  string              `json:"response_digest"`
	TokensIn        int                 `json:"tokens_in,omitempty"`
	TokensOut       int                 `json:"tokens_out,omitempty"`
	CostUSD         string              `json:"cost_usd,omitempty"`
	OK              bool                `json:"ok"`
	ErrorCode       string              `json:"error_code,omitempty"`
	ResponsePayload json.RawMessage     `json:"response_payload"`
}

// AIHostBackend executes sanitized, policy-admitted, budgeted AI requests on
// behalf of AIHostServer. Live backends hold provider credentials inside the
// World host; ReplayAIHostBackend serves recorded responses offline.
type AIHostBackend interface {
	Call(ctx context.Context, req HostAIRequest) (HostAIResponse, error)
}

// AIHostBackendFunc adapts a function to AIHostBackend.
type AIHostBackendFunc func(ctx context.Context, req HostAIRequest) (HostAIResponse, error)

// Call invokes f(ctx, req).
func (f AIHostBackendFunc) Call(ctx context.Context, req HostAIRequest) (HostAIResponse, error) {
	return f(ctx, req)
}

// AIHostServerConfig configures a per-run AIHostServer.
type AIHostServerConfig struct {
	// SocketDir is the private (0700) directory in which the Unix domain socket
	// is created. When empty, a short temporary directory (0700) is created and
	// removed on Close.
	SocketDir string
	// SocketName is the socket filename inside SocketDir (default "ai.sock").
	SocketName string
	// AllowedModels is the operator allowlist of permitted model identifiers.
	// An empty allowlist refuses every model (fail closed).
	AllowedModels []string
	// DefaultModel is applied when a request omits model (still checked against
	// AllowedModels before invoking Backend).
	DefaultModel string
	// Budget is the remaining Ailang.RunAI call budget for this run (>= 0).
	// A budget of 0 refuses every call with budget_exhausted (fail closed).
	Budget int
	// Backend handles admitted, budgeted requests.
	Backend AIHostBackend
	// OnRecord, when non-nil, is called after each call record is appended.
	OnRecord func(AIHostCallRecord)
	// MaxRequestBytes caps a single NDJSON request line (default 64 MiB).
	MaxRequestBytes int
	// ReadTimeout caps reading a request from a client connection (default 30s).
	ReadTimeout time.Duration
	// WriteTimeout caps writing a response to a client connection (default 30s).
	WriteTimeout time.Duration
	// RunTimeout bounds the server's lifetime context (default 1h).
	RunTimeout time.Duration
}

const defaultAIHostRunTimeout = time.Hour

// AIHostServer serves the NDJSON v1 AI host-handler protocol over a per-run
// Unix domain socket (0600 inside a 0700 directory).
type AIHostServer struct {
	socketDir       string
	socketPath      string
	ownedDir        bool
	ln              net.Listener
	allowedModels   map[string]bool
	defaultModel    string
	backend         AIHostBackend
	onRecord        func(AIHostCallRecord)
	maxRequestBytes int
	readTimeout     time.Duration
	writeTimeout    time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	mu              sync.Mutex
	budgetRemaining int
	callsUsed       int
	records         []AIHostCallRecord

	wg        sync.WaitGroup
	closeOnce sync.Once
	closeErr  error
}

// NewAIHostServer creates and starts an AIHostServer listening on a per-run
// Unix domain socket with mode 0600 inside a private 0700 directory.
func NewAIHostServer(cfg AIHostServerConfig) (*AIHostServer, error) {
	if cfg.Backend == nil {
		return nil, fmt.Errorf("broker: AIHostServer requires a non-nil Backend")
	}
	if cfg.Budget < 0 {
		return nil, fmt.Errorf("broker: AIHostServer budget %d must be >= 0", cfg.Budget)
	}

	sockName := strings.TrimSpace(cfg.SocketName)
	if sockName == "" {
		sockName = defaultAIHostSocketName
	}
	if strings.ContainsRune(sockName, filepath.Separator) || strings.ContainsRune(sockName, '/') || sockName == "." || sockName == ".." {
		return nil, fmt.Errorf("broker: AIHostServer invalid socket name %q", cfg.SocketName)
	}

	var (
		sockDir  string
		ownedDir bool
		err      error
	)
	if strings.TrimSpace(cfg.SocketDir) == "" {
		sockDir, err = os.MkdirTemp("", "w-ai-*")
		if err != nil {
			return nil, fmt.Errorf("broker: AIHostServer create socket dir: %w", err)
		}
		ownedDir = true
	} else {
		sockDir = filepath.Clean(cfg.SocketDir)
		if err := os.MkdirAll(sockDir, 0o700); err != nil {
			return nil, fmt.Errorf("broker: AIHostServer create socket dir %q: %w", sockDir, err)
		}
	}
	if err := os.Chmod(sockDir, 0o700); err != nil {
		if ownedDir {
			_ = os.RemoveAll(sockDir)
		}
		return nil, fmt.Errorf("broker: AIHostServer chmod socket dir %q: %w", sockDir, err)
	}

	sockPath := filepath.Join(sockDir, sockName)
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		if ownedDir {
			_ = os.RemoveAll(sockDir)
		}
		return nil, fmt.Errorf("broker: AIHostServer listen %q: %w", sockPath, err)
	}
	if err := os.Chmod(sockPath, 0o600); err != nil {
		_ = ln.Close()
		_ = os.Remove(sockPath)
		if ownedDir {
			_ = os.RemoveAll(sockDir)
		}
		return nil, fmt.Errorf("broker: AIHostServer chmod socket %q: %w", sockPath, err)
	}

	allowed := make(map[string]bool, len(cfg.AllowedModels))
	for _, m := range cfg.AllowedModels {
		if trimmed := strings.TrimSpace(m); trimmed != "" {
			allowed[trimmed] = true
		}
	}

	maxBytes := cfg.MaxRequestBytes
	if maxBytes <= 0 {
		maxBytes = defaultAIHostMaxRequestBytes
	}
	readTimeout := cfg.ReadTimeout
	if readTimeout <= 0 {
		readTimeout = defaultAIHostReadTimeout
	}
	writeTimeout := cfg.WriteTimeout
	if writeTimeout <= 0 {
		writeTimeout = defaultAIHostWriteTimeout
	}

	runTimeout := cfg.RunTimeout
	if runTimeout <= 0 {
		runTimeout = defaultAIHostRunTimeout
	}

	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	srv := &AIHostServer{
		socketDir:       sockDir,
		socketPath:      sockPath,
		ownedDir:        ownedDir,
		ln:              ln,
		allowedModels:   allowed,
		defaultModel:    strings.TrimSpace(cfg.DefaultModel),
		backend:         cfg.Backend,
		onRecord:        cfg.OnRecord,
		maxRequestBytes: maxBytes,
		readTimeout:     readTimeout,
		writeTimeout:    writeTimeout,
		ctx:             ctx,
		cancel:          cancel,
		budgetRemaining: cfg.Budget,
	}

	srv.wg.Add(1)
	go srv.acceptLoop()
	return srv, nil
}

// SocketPath returns the Unix domain socket path for `--ai-host`.
func (s *AIHostServer) SocketPath() string {
	return s.socketPath
}

// BudgetRemaining returns the unspent Ailang.RunAI call budget.
func (s *AIHostServer) BudgetRemaining() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.budgetRemaining
}

// CallsUsed returns the number of budgeted backend calls debited so far.
func (s *AIHostServer) CallsUsed() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.callsUsed
}

// Records returns a deep copy of all AIHostCallRecords recorded by the server.
func (s *AIHostServer) Records() []AIHostCallRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]AIHostCallRecord, len(s.records))
	for i, r := range s.records {
		out[i] = cloneAIHostCallRecord(r)
	}
	return out
}

// Close stops accepting new connections, drains in-flight connections, and
// removes the socket file (and temporary socket directory if server-owned).
func (s *AIHostServer) Close() error {
	s.closeOnce.Do(func() {
		var errs []error
		if err := s.ln.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			errs = append(errs, err)
		}
		s.wg.Wait()
		s.cancel()
		if err := os.Remove(s.socketPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
		if s.ownedDir {
			if err := os.RemoveAll(s.socketDir); err != nil && !errors.Is(err, os.ErrNotExist) {
				errs = append(errs, err)
			}
		}
		s.closeErr = errors.Join(errs...)
	})
	return s.closeErr
}

func (s *AIHostServer) acceptLoop() {
	defer s.wg.Done()
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			// Transient error or listener closed during shutdown.
			if s.ctx.Err() != nil {
				return
			}
			return
		}
		s.wg.Add(1)
		go func(c net.Conn) {
			defer s.wg.Done()
			s.handleConn(c)
		}(conn)
	}
}

func (s *AIHostServer) handleConn(conn net.Conn) {
	defer func() { _ = conn.Close() }()

	if s.readTimeout > 0 {
		_ = conn.SetReadDeadline(time.Now().Add(s.readTimeout))
	}

	reader := bufio.NewReader(io.LimitReader(conn, int64(s.maxRequestBytes)+1))
	line, readErr := reader.ReadBytes('\n')
	if len(line) > s.maxRequestBytes {
		s.writeResponse(conn, errorHostAIResponse(AIHostErrProtocolError, fmt.Sprintf("request exceeded %d bytes", s.maxRequestBytes), false))
		return
	}
	trimmed := strings.TrimSpace(string(line))
	if trimmed == "" {
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			s.writeResponse(conn, errorHostAIResponse(AIHostErrProtocolError, fmt.Sprintf("read request: %v", readErr), false))
		}
		return
	}
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		s.writeResponse(conn, errorHostAIResponse(AIHostErrProtocolError, fmt.Sprintf("read request: %v", readErr), false))
		return
	}

	var rawReq HostAIRequest
	if err := json.Unmarshal([]byte(trimmed), &rawReq); err != nil {
		s.writeResponse(conn, errorHostAIResponse(AIHostErrProtocolError, fmt.Sprintf("malformed JSON request: %v", err), false))
		return
	}

	sanitized, promptSHA, mediaDigests, reqDigest, err := sanitizeAIHostRequest(rawReq, s.defaultModel)
	if err != nil {
		s.writeResponse(conn, errorHostAIResponse(AIHostErrProtocolError, err.Error(), false))
		return
	}

	// Gate 1: operator model allowlist — checked BEFORE budget debit or backend call.
	if !s.allowedModels[sanitized.Model] {
		resp := errorHostAIResponse(
			AIHostErrModelNotAllowed,
			fmt.Sprintf("model %q is not in the operator allowlist", sanitized.Model),
			false,
		)
		payload, _ := s.recordAndMarshal(sanitized, promptSHA, mediaDigests, reqDigest, resp)
		s.writeRawResponse(conn, payload)
		return
	}

	// Gate 2: Ailang.RunAI call budget — atomically checked & debited BEFORE backend call.
	s.mu.Lock()
	if s.budgetRemaining <= 0 {
		s.mu.Unlock()
		resp := errorHostAIResponse(
			AIHostErrBudgetExhausted,
			"Ailang.RunAI call budget exhausted",
			false,
		)
		payload, _ := s.recordAndMarshal(sanitized, promptSHA, mediaDigests, reqDigest, resp)
		s.writeRawResponse(conn, payload)
		return
	}
	s.budgetRemaining--
	s.callsUsed++
	s.mu.Unlock()

	// Clear read deadline while backend runs; apply write deadline before responding.
	_ = conn.SetReadDeadline(time.Time{})

	resp, callErr := s.backend.Call(s.ctx, sanitized)
	resp = normalizeHostAIResponse(resp, callErr, sanitized.Model)

	payload, _ := s.recordAndMarshal(sanitized, promptSHA, mediaDigests, reqDigest, resp)
	s.writeRawResponse(conn, payload)
}

func (s *AIHostServer) recordAndMarshal(
	req HostAIRequest,
	promptSHA string,
	mediaDigests []AIHostMediaDigest,
	reqDigest string,
	resp HostAIResponse,
) ([]byte, AIHostCallRecord) {
	payload, err := json.Marshal(resp)
	if err != nil {
		resp = errorHostAIResponse(AIHostErrBackendError, fmt.Sprintf("marshal response: %v", err), false)
		payload, _ = json.Marshal(resp)
	}
	respDigest := aiHostSHA256Hex(payload)

	rec := AIHostCallRecord{
		Op:              req.Op,
		Model:           req.Model,
		PromptSHA256:    promptSHA,
		MediaDigests:    cloneMediaDigests(mediaDigests),
		RequestDigest:   reqDigest,
		ResponseDigest:  respDigest,
		TokensIn:        resp.TokensIn,
		TokensOut:       resp.TokensOut,
		CostUSD:         resp.CostUSD,
		OK:              resp.OK,
		ErrorCode:       resp.ErrorCode,
		ResponsePayload: append(json.RawMessage(nil), payload...),
	}

	s.mu.Lock()
	rec.Seq = len(s.records) + 1
	s.records = append(s.records, cloneAIHostCallRecord(rec))
	hook := s.onRecord
	s.mu.Unlock()

	if hook != nil {
		hook(cloneAIHostCallRecord(rec))
	}
	return payload, rec
}

func (s *AIHostServer) writeResponse(conn net.Conn, resp HostAIResponse) {
	payload, err := json.Marshal(resp)
	if err != nil {
		return
	}
	s.writeRawResponse(conn, payload)
}

func (s *AIHostServer) writeRawResponse(conn net.Conn, payload []byte) {
	if s.writeTimeout > 0 {
		_ = conn.SetWriteDeadline(time.Now().Add(s.writeTimeout))
	}
	line := make([]byte, len(payload)+1)
	copy(line, payload)
	line[len(payload)] = '\n'
	_, _ = conn.Write(line)
}

// ReplayAIHostBackend replays previously recorded AIHostCallRecords
// deterministically by request_digest (sha256 of op, model, prompt_sha256,
// media_digests, and any structured call parameters) with zero provider or
// network calls. Any unrecorded request fails loudly with replay_fixture_miss.
type ReplayAIHostBackend struct {
	mu       sync.Mutex
	fixtures map[string]*replayFixtureBucket
}

type replayFixtureBucket struct {
	responses []HostAIResponse
	next      int
}

// NewReplayAIHostBackend builds a deterministic offline replay backend from
// recorded AIHostCallRecords. Host-side policy/protocol refusals are ignored
// when loading fixtures; corrupted or mismatched response payloads fail loudly.
func NewReplayAIHostBackend(records []AIHostCallRecord) (*ReplayAIHostBackend, error) {
	fixtures := make(map[string]*replayFixtureBucket, len(records))
	for i, rec := range records {
		switch rec.ErrorCode {
		case AIHostErrModelNotAllowed, AIHostErrBudgetExhausted, AIHostErrProtocolError, AIHostErrReplayFixtureMiss:
			continue
		}
		digest := strings.TrimSpace(rec.RequestDigest)
		if digest == "" {
			return nil, fmt.Errorf("broker: replay record[%d] missing request_digest", i)
		}
		if len(rec.ResponsePayload) == 0 {
			return nil, fmt.Errorf("broker: replay record[%d] (digest=%s) missing response_payload", i, digest)
		}
		if rec.ResponseDigest != "" {
			actual := aiHostSHA256Hex(rec.ResponsePayload)
			if !strings.EqualFold(actual, rec.ResponseDigest) {
				return nil, fmt.Errorf("broker: replay record[%d] response_digest mismatch (got %s, want %s)", i, actual, rec.ResponseDigest)
			}
		}
		var resp HostAIResponse
		if err := json.Unmarshal(rec.ResponsePayload, &resp); err != nil {
			return nil, fmt.Errorf("broker: replay record[%d] decode response_payload: %w", i, err)
		}
		bucket := fixtures[digest]
		if bucket == nil {
			bucket = &replayFixtureBucket{}
			fixtures[digest] = bucket
		}
		// Deduplicate identical consecutive/duplicate responses for the same digest
		// so a single fixture remains order-independent and concurrent-safe.
		if len(bucket.responses) == 1 && hostResponsesEqual(bucket.responses[0], resp) {
			continue
		}
		bucket.responses = append(bucket.responses, cloneHostAIResponse(resp))
	}
	return &ReplayAIHostBackend{fixtures: fixtures}, nil
}

// Call serves the recorded HostAIResponse for req's deterministic request
// digest, or returns a hard non-retryable replay_fixture_miss error.
func (r *ReplayAIHostBackend) Call(_ context.Context, req HostAIRequest) (HostAIResponse, error) {
	sanitized, _, _, digest, err := sanitizeAIHostRequest(req, "")
	if err != nil {
		return errorHostAIResponse(AIHostErrProtocolError, err.Error(), false), nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	bucket, ok := r.fixtures[digest]
	if !ok || len(bucket.responses) == 0 {
		return errorHostAIResponse(
			AIHostErrReplayFixtureMiss,
			fmt.Sprintf("replay fixture miss for op=%s model=%s request_digest=%s", sanitized.Op, sanitized.Model, digest),
			false,
		), nil
	}
	if len(bucket.responses) == 1 {
		return cloneHostAIResponse(bucket.responses[0]), nil
	}
	if bucket.next >= len(bucket.responses) {
		return errorHostAIResponse(
			AIHostErrReplayFixtureMiss,
			fmt.Sprintf("replay fixture exhausted for op=%s model=%s request_digest=%s", sanitized.Op, sanitized.Model, digest),
			false,
		), nil
	}
	resp := bucket.responses[bucket.next]
	bucket.next++
	return cloneHostAIResponse(resp), nil
}

// sanitizeAIHostRequest validates v1 wire structure, deep-copies slices so the
// backend receives an isolated request, verifies/computes media SHA-256 digests,
// and computes the deterministic request digest without persisting raw media bytes.
func sanitizeAIHostRequest(req HostAIRequest, defaultModel string) (HostAIRequest, string, []AIHostMediaDigest, string, error) {
	if req.Version != AIHostProtocolVersion {
		return HostAIRequest{}, "", nil, "", fmt.Errorf("unsupported ai-host protocol version %d (want %d)", req.Version, AIHostProtocolVersion)
	}
	op := strings.TrimSpace(req.Op)
	if !validAIHostOps[op] {
		return HostAIRequest{}, "", nil, "", fmt.Errorf("unsupported ai-host op %q", req.Op)
	}

	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = strings.TrimSpace(defaultModel)
	}

	sanitized := HostAIRequest{
		Version:    AIHostProtocolVersion,
		Op:         op,
		Model:      model,
		Prompt:     req.Prompt,
		Schema:     req.Schema,
		Options:    req.Options,
		OutputPath: req.OutputPath,
		Voice:      req.Voice,
		Style:      req.Style,
	}

	var allMediaDigests []AIHostMediaDigest

	if len(req.Media) > 0 {
		sanitized.Media = make([]HostAIMediaPart, len(req.Media))
		for i, part := range req.Media {
			cleanPart, md, err := sanitizeMediaPart(part)
			if err != nil {
				return HostAIRequest{}, "", nil, "", fmt.Errorf("media[%d]: %w", i, err)
			}
			sanitized.Media[i] = cleanPart
			allMediaDigests = append(allMediaDigests, md)
		}
	}

	if len(req.Refs) > 0 {
		sanitized.Refs = make([]HostAIImagePart, len(req.Refs))
		for i, ref := range req.Refs {
			cleanRef, md, err := sanitizeImagePart(ref)
			if err != nil {
				return HostAIRequest{}, "", nil, "", fmt.Errorf("refs[%d]: %w", i, err)
			}
			sanitized.Refs[i] = cleanRef
			allMediaDigests = append(allMediaDigests, md)
		}
	}

	var digestMessages []aiHostDigestMessage
	if len(req.Messages) > 0 {
		sanitized.Messages = make([]HostAIMessage, len(req.Messages))
		digestMessages = make([]aiHostDigestMessage, len(req.Messages))
		for i, msg := range req.Messages {
			cleanMsg := HostAIMessage{
				Role:       msg.Role,
				Content:    msg.Content,
				ToolCallID: msg.ToolCallID,
			}
			if len(msg.ToolCalls) > 0 {
				cleanMsg.ToolCalls = append([]HostAIToolCall(nil), msg.ToolCalls...)
			}
			var msgMediaDigests []AIHostMediaDigest
			if len(msg.Media) > 0 {
				cleanMsg.Media = make([]HostAIMediaPart, len(msg.Media))
				msgMediaDigests = make([]AIHostMediaDigest, len(msg.Media))
				for j, part := range msg.Media {
					cleanPart, md, err := sanitizeMediaPart(part)
					if err != nil {
						return HostAIRequest{}, "", nil, "", fmt.Errorf("messages[%d].media[%d]: %w", i, j, err)
					}
					cleanMsg.Media[j] = cleanPart
					msgMediaDigests[j] = md
					allMediaDigests = append(allMediaDigests, md)
				}
			}
			sanitized.Messages[i] = cleanMsg
			digestMessages[i] = aiHostDigestMessage{
				Role:         cleanMsg.Role,
				Content:      cleanMsg.Content,
				ToolCalls:    cleanMsg.ToolCalls,
				ToolCallID:   cleanMsg.ToolCallID,
				MediaDigests: msgMediaDigests,
			}
		}
	}

	if len(req.Tools) > 0 {
		sanitized.Tools = append([]HostAIToolSchema(nil), req.Tools...)
	}
	if len(req.CacheBreakpoints) > 0 {
		sanitized.CacheBreakpoints = append([]HostCacheBreakpoint(nil), req.CacheBreakpoints...)
	}

	promptSHA := aiHostSHA256Hex([]byte(sanitized.Prompt))
	reqDigest := computeAIHostRequestDigest(sanitized, promptSHA, allMediaDigests, digestMessages)
	return sanitized, promptSHA, allMediaDigests, reqDigest, nil
}

func sanitizeMediaPart(part HostAIMediaPart) (HostAIMediaPart, AIHostMediaDigest, error) {
	clean := HostAIMediaPart{
		Kind:       strings.TrimSpace(part.Kind),
		Source:     part.Source,
		Path:       part.Path,
		Mime:       strings.TrimSpace(part.Mime),
		SHA256:     strings.ToLower(strings.TrimSpace(part.SHA256)),
		BytesB64:   strings.TrimSpace(part.BytesB64),
		Resolution: strings.TrimSpace(part.Resolution),
		Options:    part.Options,
	}
	digest, normB64, err := resolveMediaDigest(clean.SHA256, clean.BytesB64, clean.Path, clean.Source)
	if err != nil {
		return HostAIMediaPart{}, AIHostMediaDigest{}, err
	}
	clean.SHA256 = digest
	clean.BytesB64 = normB64
	return clean, AIHostMediaDigest{SHA256: digest, Mime: clean.Mime}, nil
}

func sanitizeImagePart(part HostAIImagePart) (HostAIImagePart, AIHostMediaDigest, error) {
	clean := HostAIImagePart{
		Source:   part.Source,
		Path:     part.Path,
		Mime:     strings.TrimSpace(part.Mime),
		SHA256:   strings.ToLower(strings.TrimSpace(part.SHA256)),
		BytesB64: strings.TrimSpace(part.BytesB64),
	}
	digest, normB64, err := resolveMediaDigest(clean.SHA256, clean.BytesB64, clean.Path, clean.Source)
	if err != nil {
		return HostAIImagePart{}, AIHostMediaDigest{}, err
	}
	clean.SHA256 = digest
	clean.BytesB64 = normB64
	return clean, AIHostMediaDigest{SHA256: digest, Mime: clean.Mime}, nil
}

func resolveMediaDigest(claimedSHA, bytesB64, path, source string) (digest string, normB64 string, err error) {
	if bytesB64 != "" {
		raw, decErr := decodeBase64Flexible(bytesB64)
		if decErr != nil {
			return "", "", fmt.Errorf("invalid base64 media payload: %w", decErr)
		}
		computed := aiHostSHA256Hex(raw)
		if claimedSHA != "" && claimedSHA != computed {
			return "", "", fmt.Errorf("media sha256 mismatch (claimed %s, computed %s)", claimedSHA, computed)
		}
		return computed, base64.StdEncoding.EncodeToString(raw), nil
	}

	trimmedSource := strings.TrimSpace(source)
	if strings.HasPrefix(trimmedSource, "data:") {
		if comma := strings.IndexByte(trimmedSource, ','); comma > 0 {
			header := trimmedSource[:comma]
			body := trimmedSource[comma+1:]
			if strings.Contains(strings.ToLower(header), ";base64") {
				raw, decErr := decodeBase64Flexible(body)
				if decErr != nil {
					return "", "", fmt.Errorf("invalid base64 data URI media payload: %w", decErr)
				}
				computed := aiHostSHA256Hex(raw)
				if claimedSHA != "" && claimedSHA != computed {
					return "", "", fmt.Errorf("media sha256 mismatch (claimed %s, computed %s)", claimedSHA, computed)
				}
				return computed, base64.StdEncoding.EncodeToString(raw), nil
			}
		}
	}

	if claimedSHA != "" {
		if !isHexSHA256(claimedSHA) {
			return "", "", fmt.Errorf("invalid media sha256 %q", claimedSHA)
		}
		return claimedSHA, "", nil
	}
	if path != "" {
		return aiHostSHA256Hex([]byte(path)), "", nil
	}
	if trimmedSource != "" {
		return aiHostSHA256Hex([]byte(trimmedSource)), "", nil
	}
	return "", "", fmt.Errorf("media part missing bytes_b64, sha256, path, and source")
}

type aiHostDigestMessage struct {
	Role         string              `json:"role"`
	Content      string              `json:"content,omitempty"`
	ToolCalls    []HostAIToolCall    `json:"tool_calls,omitempty"`
	ToolCallID   string              `json:"tool_call_id,omitempty"`
	MediaDigests []AIHostMediaDigest `json:"media_digests,omitempty"`
}

type aiHostRequestDigestInput struct {
	Op                string              `json:"op"`
	Model             string              `json:"model"`
	PromptSHA256      string              `json:"prompt_sha256"`
	MediaDigests      []AIHostMediaDigest `json:"media_digests,omitempty"`
	SchemaSHA256      string              `json:"schema_sha256,omitempty"`
	OptionsSHA256     string              `json:"options_sha256,omitempty"`
	Voice             string              `json:"voice,omitempty"`
	Style             string              `json:"style,omitempty"`
	MessagesSHA256    string              `json:"messages_sha256,omitempty"`
	ToolsSHA256       string              `json:"tools_sha256,omitempty"`
	BreakpointsSHA256 string              `json:"cache_breakpoints_sha256,omitempty"`
}

func computeAIHostRequestDigest(
	req HostAIRequest,
	promptSHA string,
	mediaDigests []AIHostMediaDigest,
	digestMessages []aiHostDigestMessage,
) string {
	in := aiHostRequestDigestInput{
		Op:           req.Op,
		Model:        req.Model,
		PromptSHA256: promptSHA,
		MediaDigests: mediaDigests,
		Voice:        req.Voice,
		Style:        req.Style,
	}
	if req.Schema != "" {
		in.SchemaSHA256 = aiHostSHA256Hex([]byte(req.Schema))
	}
	if req.Options != "" {
		in.OptionsSHA256 = aiHostSHA256Hex([]byte(req.Options))
	}
	if len(digestMessages) > 0 {
		b, _ := json.Marshal(digestMessages)
		in.MessagesSHA256 = aiHostSHA256Hex(b)
	}
	if len(req.Tools) > 0 {
		b, _ := json.Marshal(req.Tools)
		in.ToolsSHA256 = aiHostSHA256Hex(b)
	}
	if len(req.CacheBreakpoints) > 0 {
		b, _ := json.Marshal(req.CacheBreakpoints)
		in.BreakpointsSHA256 = aiHostSHA256Hex(b)
	}
	canonical, _ := json.Marshal(in)
	return aiHostSHA256Hex(canonical)
}

func normalizeHostAIResponse(resp HostAIResponse, callErr error, model string) HostAIResponse {
	if callErr != nil {
		if resp.ErrorCode == "" {
			resp.ErrorCode = AIHostErrBackendError
		}
		if resp.Error == "" {
			resp.Error = callErr.Error()
		}
		resp.OK = false
		if resp.Retryable == nil {
			resp.Retryable = boolPtr(false)
		}
		return resp
	}
	if resp.OK {
		if resp.Model == "" {
			resp.Model = model
		}
		if resp.TotalTokens == 0 && (resp.TokensIn > 0 || resp.TokensOut > 0) {
			resp.TotalTokens = resp.TokensIn + resp.TokensOut
		}
		return resp
	}
	if resp.ErrorCode == "" {
		resp.ErrorCode = AIHostErrBackendError
	}
	if resp.Error == "" {
		resp.Error = "backend rejected AI request"
	}
	if resp.Retryable == nil {
		resp.Retryable = boolPtr(false)
	}
	return resp
}

func errorHostAIResponse(code, msg string, retryable bool) HostAIResponse {
	return HostAIResponse{
		OK:        false,
		ErrorCode: code,
		Error:     msg,
		Retryable: boolPtr(retryable),
	}
}

func boolPtr(b bool) *bool {
	return &b
}

func aiHostSHA256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func isHexSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func decodeBase64Flexible(s string) ([]byte, error) {
	if raw, err := base64.StdEncoding.DecodeString(s); err == nil {
		return raw, nil
	}
	return base64.RawStdEncoding.DecodeString(s)
}

func cloneMediaDigests(in []AIHostMediaDigest) []AIHostMediaDigest {
	if len(in) == 0 {
		return nil
	}
	out := make([]AIHostMediaDigest, len(in))
	copy(out, in)
	return out
}

func cloneAIHostCallRecord(r AIHostCallRecord) AIHostCallRecord {
	r.MediaDigests = cloneMediaDigests(r.MediaDigests)
	if len(r.ResponsePayload) > 0 {
		r.ResponsePayload = append(json.RawMessage(nil), r.ResponsePayload...)
	}
	return r
}

func cloneHostAIResponse(resp HostAIResponse) HostAIResponse {
	if len(resp.ToolCalls) > 0 {
		resp.ToolCalls = append([]HostAIToolCall(nil), resp.ToolCalls...)
	}
	if resp.Retryable != nil {
		v := *resp.Retryable
		resp.Retryable = &v
	}
	return resp
}

func hostResponsesEqual(a, b HostAIResponse) bool {
	ab, errA := json.Marshal(a)
	bb, errB := json.Marshal(b)
	if errA != nil || errB != nil {
		return false
	}
	return string(ab) == string(bb)
}
