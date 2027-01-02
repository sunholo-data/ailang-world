package connector

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"
)

// TruthClaimed is the honest truth label attached to every external connector
// result: World verified what was sent and returned, not what the external
// service did internally (w-world-app-model.md §14).
const TruthClaimed = "CLAIMED"

// Grant authorizes Mcp.Call invocations against one scope (either
// "connector:<name>:read", "connector:<name>:write", or "connector:<name>:<tool>") up to Budget calls.
type Grant struct {
	Scope  string
	Budget int
}

// ProjectedTool describes one MCP tool projected into an episode's tool list.
type ProjectedTool struct {
	FullName    string            `json:"name"`
	Connector   string            `json:"connector"`
	Tool        string            `json:"tool"`
	Mode        string            `json:"mode"`
	Description string            `json:"description,omitempty"`
	PinArgs     map[string]string `json:"pin_args,omitempty"`
}

// DraftProposal is returned instead of invoking upstream when a tool has
// mode == "draft", ready to be surfaced in #review/<id> (Row 295 / Row 273 S3).
type DraftProposal struct {
	Connector       string         `json:"connector"`
	ConnectorDigest string         `json:"connector_sha256"`
	Tool            string         `json:"tool"`
	EffectiveArgs   map[string]any `json:"args_effective"`
	EpisodeID       string         `json:"episode_id"`
	DraftRef        string         `json:"draft_ref,omitempty"`
	TitleSHA256     string         `json:"title_sha256,omitempty"`
	BodySHA256      string         `json:"body_sha256,omitempty"`
	CreatedAt       int64          `json:"created_at,omitempty"`
	ExpiresAt       int64          `json:"expires_at,omitempty"`
}

// MessagesCallPreview summarizes a TransportAilangMessages call before budget
// debit or runner dispatch so the daemon can persist a world/messages-call/v1
// intent first (Row 273 Phase 3 S3).
type MessagesCallPreview struct {
	Connector       string
	ConnectorDigest string
	Tool            string
	Mode            string
	Scope           string
	RequestSHA256   string
}

// CallRecord is the redacted provenance record of one connector invocation.
type CallRecord struct {
	Connector         string             `json:"connector"`
	ConnectorDigest   string             `json:"connector_sha256"`
	Tool              string             `json:"tool"`
	Mode              string             `json:"mode"`
	EffectiveArgs     map[string]any     `json:"args_effective"`
	RequestSHA256     string             `json:"request_sha256"`
	ResponseSHA256    string             `json:"response_sha256"`
	Response          string             `json:"response"`
	Truth             string             `json:"truth"`
	DurationMS        int64              `json:"duration_ms"`
	Replayed          bool               `json:"replayed,omitempty"`
	Draft             *DraftProposal     `json:"draft,omitempty"`
	AppRunID          string             `json:"app_run_id,omitempty"`
	AppRunRef         string             `json:"app_run_ref,omitempty"`
	Artifacts         []ArtifactRef      `json:"artifacts,omitempty"`
	CapturedArtifacts []CapturedArtifact `json:"-"`
}

// Gateway mediates all Mcp.Call invocations for one episode session.
type Gateway struct {
	mu             sync.Mutex
	connectors     map[string]*Config
	budgets        map[string]int // scope -> remaining calls
	ghRunner       GHRunner
	messagesRunner MessagesRunner
	messagesBinary string
	inspectRunner  InspectRunner
	inspectHTTP    InspectHTTP
	docparseRunner DocparseRunner
	docparseBridge DocparseBridge
	docparseCache  *docparseCache
	httpTransport  http.RoundTripper
	stdioSessions  *stdioSessionPool
	replayStore    *ReplayStore
}

// NewGateway constructs a Gateway from pinned connector configs and grants.
func NewGateway(configs []*Config, grants []Grant) (*Gateway, error) {
	conns := make(map[string]*Config, len(configs))
	for _, c := range configs {
		if c == nil {
			continue
		}
		if _, dup := conns[c.Name]; dup {
			return nil, fmt.Errorf("connector: duplicate connector %q", c.Name)
		}
		conns[c.Name] = c
	}
	budgets := make(map[string]int, len(grants))
	for _, g := range grants {
		if g.Budget < 0 {
			return nil, fmt.Errorf("connector: negative budget for scope %q", g.Scope)
		}
		budgets[g.Scope] += g.Budget
	}
	return &Gateway{
		connectors:    conns,
		budgets:       budgets,
		docparseCache: newDocparseCache(maxDocparseCacheEntries),
		stdioSessions: newStdioSessionPool(),
	}, nil
}

// UpdateConfigs replaces the Gateway's active connector configs in place for
// zero-restart reload (e.g. after updating allowed_domains on disk or via the
// Passkey-gated Surface allow-domain flow). Session-scoped stdio child
// processes are evicted only when a connector is removed or its process-level
// settings (transport, command, env, secrets) changed; allowlist-only updates
// take effect immediately on the warm session without restarting it.
func (g *Gateway) UpdateConfigs(configs []*Config) {
	next := make(map[string]*Config, len(configs))
	for _, c := range configs {
		if c == nil {
			continue
		}
		next[c.Name] = c
	}

	g.mu.Lock()
	var evictNames []string
	for name, prev := range g.connectors {
		cur, exists := next[name]
		if !exists || stdioProcessConfigChanged(prev, cur) {
			evictNames = append(evictNames, name)
		}
	}
	g.connectors = next
	pool := g.stdioSessions
	g.mu.Unlock()

	if pool != nil {
		for _, name := range evictNames {
			pool.evict(name)
		}
	}
}

func stdioProcessConfigChanged(a, b *Config) bool {
	if a == nil || b == nil {
		return true
	}
	if a.Transport != b.Transport || a.SessionScoped != b.SessionScoped {
		return true
	}
	if len(a.Command) != len(b.Command) {
		return true
	}
	for i := range a.Command {
		if a.Command[i] != b.Command[i] {
			return true
		}
	}
	if len(a.Env) != len(b.Env) {
		return true
	}
	for k, v := range a.Env {
		if bv, ok := b.Env[k]; !ok || bv != v {
			return true
		}
	}
	if len(a.Secrets) != len(b.Secrets) {
		return true
	}
	for k, v := range a.Secrets {
		if bv, ok := b.Secrets[k]; !ok || bv != v {
			return true
		}
	}
	return false
}

// Close shuts down any warm session-scoped stdio MCP child processes owned by
// this Gateway, cleanly closing stdin and reaping every child process.
func (g *Gateway) Close() error {
	g.mu.Lock()
	pool := g.stdioSessions
	g.mu.Unlock()
	if pool == nil {
		return nil
	}
	return pool.Close()
}

func (g *Gateway) getStdioSessionPool() *stdioSessionPool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.stdioSessions == nil {
		g.stdioSessions = newStdioSessionPool()
	}
	return g.stdioSessions
}

// SetGHRunner overrides the host `gh` executor (for unit tests).
func (g *Gateway) SetGHRunner(r GHRunner) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.ghRunner = r
}

// SetMessagesRunner overrides the host `ailang messages` executor (for unit tests).
func (g *Gateway) SetMessagesRunner(r MessagesRunner) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.messagesRunner = r
}

// SetMessagesBinary sets the archived tool path for the built-in messages connector.
func (g *Gateway) SetMessagesBinary(bin string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.messagesBinary = bin
}

// SetInspectRunner overrides the host subprocess executor for world-inspect (for unit tests).
func (g *Gateway) SetInspectRunner(r InspectRunner) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.inspectRunner = r
}

// SetInspectHTTP overrides the loopback HTTP executor for world-inspect (for unit tests).
func (g *Gateway) SetInspectHTTP(h InspectHTTP) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.inspectHTTP = h
}

// SetDocparseRunner overrides the host `docparse` executor (for unit tests).
func (g *Gateway) SetDocparseRunner(r DocparseRunner) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.docparseRunner = r
}

// SetDocparseBridge configures an optional split-container file bridge (such as
// host/taskbridge.Client) for staging remote episode files through docparse.
func (g *Gateway) SetDocparseBridge(b DocparseBridge) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.docparseBridge = b
}

// SetHTTPTransport overrides the http.RoundTripper used by `transport: "http"`
// connectors (for unit tests without loopback TCP).
func (g *Gateway) SetHTTPTransport(rt http.RoundTripper) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.httpTransport = rt
}

// SetReplayStore switches this Gateway into deterministic offline replay mode
// (Row 277 M3). While non-nil, Call enforces all allowlist, grant, pin_args,
// and budget policies and returns recorded redacted responses from rs without
// loading secrets, spawning upstream MCP servers, or making network calls.
func (g *Gateway) SetReplayStore(rs *ReplayStore) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.replayStore = rs
}

// NewReplayGateway constructs a Gateway locked to offline recorded replay
// using rs (zero upstream connectivity or secret access).
func NewReplayGateway(configs []*Config, grants []Grant, rs *ReplayStore) (*Gateway, error) {
	if rs == nil {
		return nil, errors.New("connector: replay store is required")
	}
	gw, err := NewGateway(configs, grants)
	if err != nil {
		return nil, err
	}
	gw.SetReplayStore(rs)
	return gw, nil
}

// ProjectedTools returns the sorted list of allowlisted tools visible to this
// session under its Mcp.Call grants.
func (g *Gateway) ProjectedTools() []ProjectedTool {
	g.mu.Lock()
	defer g.mu.Unlock()

	names := make([]string, 0, len(g.connectors))
	for name := range g.connectors {
		names = append(names, name)
	}
	sort.Strings(names)

	var out []ProjectedTool
	for _, name := range names {
		cfg := g.connectors[name]
		toolNames := make([]string, 0, len(cfg.Tools))
		for tn := range cfg.Tools {
			toolNames = append(toolNames, tn)
		}
		sort.Strings(toolNames)
		for _, tn := range toolNames {
			spec := cfg.Tools[tn]
			visible, inboxes := g.toolProjectedLocked(name, tn, spec.Mode)
			if !visible {
				continue
			}
			description := messagesToolDescription(tn, spec, inboxes)
			if messagesStoreUnset(cfg, tn) {
				// The MCP surface replaces call errors with a generic one, so the listing names the setting.
				description = MessagesStoreUnset.Error()
			}
			out = append(out, ProjectedTool{
				FullName:    fmt.Sprintf("connector:%s:%s", name, tn),
				Connector:   name,
				Tool:        tn,
				Mode:        spec.Mode,
				Description: description,
				PinArgs:     spec.PinArgs,
			})
		}
	}
	return out
}

func (g *Gateway) matchingScopeLocked(connName, toolName, mode string) string {
	exact := fmt.Sprintf("connector:%s:%s", connName, toolName)
	if _, ok := g.budgets[exact]; ok {
		return exact
	}
	if mode == ModeRead {
		readScope := fmt.Sprintf("connector:%s:read", connName)
		if _, ok := g.budgets[readScope]; ok {
			return readScope
		}
	}
	if mode == ModeWrite {
		writeScope := fmt.Sprintf("connector:%s:write", connName)
		if _, ok := g.budgets[writeScope]; ok {
			return writeScope
		}
	}
	return ""
}

// ErrBudgetExhausted is returned when a connector scope's call budget reaches 0.
var ErrBudgetExhausted = errors.New("connector: grant budget exhausted")

// PreviewMessagesCall inspects a candidate connector call without mutating
// budgets or running any subprocess. It returns ok=true only when connName is a
// configured TransportAilangMessages connector.
func (g *Gateway) PreviewMessagesCall(epCtx EpisodeContext, connName, toolName string, rawArgs map[string]any) (MessagesCallPreview, bool) {
	g.mu.Lock()
	cfg, ok := g.connectors[connName]
	if !ok || cfg.Transport != TransportAilangMessages {
		g.mu.Unlock()
		return MessagesCallPreview{}, false
	}
	spec := cfg.Tools[toolName]
	prefix := namedMessagesPrefix(cfg, toolName, spec.Mode)
	var broadScope string
	if prefix == "" {
		broadScope = g.matchingScopeLocked(connName, toolName, spec.Mode)
	}
	g.mu.Unlock()

	effectiveArgs, err := cfg.ResolveArgs(toolName, epCtx, rawArgs)
	if err != nil {
		effectiveArgs = make(map[string]any, len(rawArgs))
		for k, v := range rawArgs {
			effectiveArgs[k] = v
		}
	} else if prefix != "" && spec.Mode == ModeDraft && validateMessagesDraftFields(effectiveArgs) == nil {
		effectiveArgs["from"] = SenderStamp(epCtx.EpisodeID)
	}

	reqJSON, err := json.Marshal(effectiveArgs)
	if err != nil {
		reqJSON = []byte("{}")
	}
	reqSum := sha256.Sum256(reqJSON)
	reqHash := "sha256:" + hex.EncodeToString(reqSum[:])

	scope := broadScope
	if prefix != "" {
		if inbox, ok := effectiveArgs["inbox"].(string); ok && inbox != "" {
			scope = prefix + inbox
		}
	}
	return MessagesCallPreview{
		Connector:       cfg.Name,
		ConnectorDigest: cfg.Digest,
		Tool:            toolName,
		Mode:            spec.Mode,
		Scope:           scope,
		RequestSHA256:   reqHash,
	}, true
}

// Call enforces allowlist, grant, budget, pin_args (D-CONN-1 = A), blind secret
// loading, and response redaction for a single connector tool invocation.
func (g *Gateway) Call(ctx context.Context, epCtx EpisodeContext, connName, toolName string, rawArgs map[string]any) (*CallRecord, error) {
	g.mu.Lock()
	cfg, ok := g.connectors[connName]
	if !ok {
		g.mu.Unlock()
		return nil, fmt.Errorf("connector: unknown connector %q", connName)
	}
	spec, ok := cfg.Tools[toolName]
	if cfg.Transport == TransportAilangMessages {
		if err := messagesCallRefusal(toolName, spec.Mode); err != nil {
			g.mu.Unlock()
			return nil, fmt.Errorf("connector %s: %w", connName, err)
		}
	}
	if !ok {
		g.mu.Unlock()
		return nil, fmt.Errorf("connector %s: tool %q is not allowlisted", connName, toolName)
	}
	named := cfg.Transport == TransportAilangMessages && namedMessagesPrefix(cfg, toolName, spec.Mode) != ""
	var scope string
	if !named {
		scope = g.matchingScopeLocked(connName, toolName, spec.Mode)
	}
	if scope == "" && !named {
		g.mu.Unlock()
		return nil, fmt.Errorf("connector %s/%s: not granted by session Mcp.Call scopes", connName, toolName)
	}
	if !named && messagesStoreUnset(cfg, toolName) {
		g.mu.Unlock()
		return nil, fmt.Errorf("connector %s/%s: %w", connName, toolName, MessagesStoreUnset)
	}
	if scope != "" && g.budgets[scope] <= 0 {
		g.mu.Unlock()
		return nil, fmt.Errorf("%w (%s)", ErrBudgetExhausted, scope)
	}
	ghRunner := g.ghRunner
	messagesRunner, messagesBinary := g.messagesRunner, g.messagesBinary
	inspectRunner := g.inspectRunner
	inspectHTTP := g.inspectHTTP
	docparseRunner := g.docparseRunner
	docparseBridge := g.docparseBridge
	docparseCache := g.docparseCache
	httpTransport := g.httpTransport
	replayStore := g.replayStore
	g.mu.Unlock()

	effectiveArgs, err := cfg.ResolveArgs(toolName, epCtx, rawArgs)
	if err != nil {
		return nil, err
	}
	if err := validateBrowserArgs(cfg, toolName, effectiveArgs); err != nil {
		return nil, err
	}
	if named {
		if err := g.authorizeMessagesCall(cfg, toolName, spec.Mode, effectiveArgs); err != nil {
			return nil, fmt.Errorf("connector %s/%s: %w", connName, toolName, err)
		}
		if spec.Mode == ModeDraft {
			effectiveArgs["from"] = SenderStamp(epCtx.EpisodeID)
		}
	}

	reqJSON, err := json.Marshal(effectiveArgs)
	if err != nil {
		return nil, fmt.Errorf("connector %s/%s: marshal args: %w", connName, toolName, err)
	}
	reqSum := sha256.Sum256(reqJSON)
	reqHash := "sha256:" + hex.EncodeToString(reqSum[:])

	// Debit budget fail-closed before dispatching upstream.
	if !named {
		g.mu.Lock()
		if g.budgets[scope] <= 0 {
			g.mu.Unlock()
			return nil, fmt.Errorf("%w (%s)", ErrBudgetExhausted, scope)
		}
		g.budgets[scope]--
		g.mu.Unlock()
	}

	if spec.Mode == ModeDraft {
		draft := &DraftProposal{
			Connector:       cfg.Name,
			ConnectorDigest: cfg.Digest,
			Tool:            toolName,
			EffectiveArgs:   effectiveArgs,
			EpisodeID:       epCtx.EpisodeID,
		}
		draftBytes, _ := json.Marshal(draft)
		respSum := sha256.Sum256(draftBytes)
		return &CallRecord{
			Connector:       cfg.Name,
			ConnectorDigest: cfg.Digest,
			Tool:            toolName,
			Mode:            spec.Mode,
			EffectiveArgs:   effectiveArgs,
			RequestSHA256:   reqHash,
			ResponseSHA256:  "sha256:" + hex.EncodeToString(respSum[:]),
			Response:        string(draftBytes),
			Truth:           TruthClaimed,
			Draft:           draft,
		}, nil
	}

	// Deterministic offline replay (Row 277 M3): never read secrets, never run
	// readiness probes, and never spawn/dial upstream. Fail closed on miss.
	if replayStore != nil {
		entry, _, rerr := replayStore.Lookup(cfg.Name, cfg.Digest, toolName, reqHash)
		if rerr != nil {
			return nil, fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, rerr)
		}
		if err := validateBrowserPage(cfg, toolName, entry.Response); err != nil {
			return nil, err
		}
		return &CallRecord{
			Connector:       cfg.Name,
			ConnectorDigest: cfg.Digest,
			Tool:            toolName,
			Mode:            spec.Mode,
			EffectiveArgs:   effectiveArgs,
			RequestSHA256:   reqHash,
			ResponseSHA256:  entry.ResponseSHA256,
			Response:        entry.Response,
			Truth:           TruthClaimed,
			DurationMS:      0,
			Replayed:        true,
		}, nil
	}

	// Enforce shared readiness check before resolving secrets or making any
	// upstream call (detects empty/placeholder values in secrets, env, headers,
	// URLs, and command args without ever revealing secret contents).
	if cfg.Transport == TransportStdio || cfg.Transport == TransportHTTP {
		rep, rerr := EvaluateReadiness(cfg, ReadinessOptions{RepoRoot: epCtx.RepoRoot})
		if rerr != nil {
			return nil, fmt.Errorf("connector %s: readiness check failed: %w", cfg.Name, rerr)
		}
		if !rep.Ready {
			return nil, rep.NotReadyError()
		}
	}

	secrets, err := cfg.ResolveSecrets(epCtx.RepoRoot)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	var resp string
	var captured []CapturedArtifact
	switch cfg.Transport {
	case TransportStdio:
		if cfg.SessionScoped {
			resp, captured, err = g.getStdioSessionPool().Call(ctx, cfg, toolName, effectiveArgs, secrets)
		} else {
			resp, captured, err = callStdioMCP(ctx, cfg, toolName, effectiveArgs, secrets)
		}
	case TransportGHRead:
		resp, err = callGHRead(ctx, cfg, ghRunner, toolName, effectiveArgs, secrets)
	case TransportGHTriage:
		resp, err = callGHTriage(ctx, cfg, ghRunner, toolName, effectiveArgs, secrets)
	case TransportAilangMessages:
		resp, err = callAilangMessages(ctx, cfg, messagesRunner, messagesBinary, toolName, effectiveArgs, secrets)
	case TransportWorldInspect:
		resp, err = callWorldInspect(ctx, cfg, epCtx, inspectRunner, inspectHTTP, toolName, effectiveArgs, secrets)
	case TransportDocparse:
		resp, err = callDocparse(ctx, cfg, epCtx, docparseRunner, docparseBridge, docparseCache, toolName, effectiveArgs, secrets)
	case TransportHTTP:
		resp, err = callHTTPMCP(ctx, cfg, httpTransport, toolName, effectiveArgs, secrets)
	default:
		err = fmt.Errorf("connector %s: unsupported transport %q", cfg.Name, cfg.Transport)
	}
	durMS := time.Since(start).Milliseconds()
	if err != nil {
		return nil, err
	}
	if err := validateBrowserPage(cfg, toolName, resp); err != nil {
		return nil, err
	}

	respSum := sha256.Sum256([]byte(resp))
	return &CallRecord{
		Connector:         cfg.Name,
		ConnectorDigest:   cfg.Digest,
		Tool:              toolName,
		Mode:              spec.Mode,
		EffectiveArgs:     effectiveArgs,
		RequestSHA256:     reqHash,
		ResponseSHA256:    "sha256:" + hex.EncodeToString(respSum[:]),
		Response:          resp,
		Truth:             TruthClaimed,
		DurationMS:        durMS,
		CapturedArtifacts: captured,
	}, nil
}
