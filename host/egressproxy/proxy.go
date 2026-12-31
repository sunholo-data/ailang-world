// Package egressproxy implements the host-side credential-injecting HTTP(S)
// egress proxy (queue row 294 / design_docs/planned/w-credential-egress-proxy.md,
// ratified 2026-12-17: D-PROXY-1..4 = A).
//
// Sandboxed children and World Apps talk plain HTTP to a local episode-scoped
// proxy endpoint (loopback or mode-0600 Unix socket), presenting an opaque
// handle (`world-secret:<name>` or `X-World-Secret: <name>`). The host proxy:
//  1. Authenticates the episode session token (when configured).
//  2. Evaluates all capability grants, handle-to-host bindings, path/method
//     allowlists, call budgets, and post-DNS SSRF guards BEFORE consulting any
//     CredentialProvider.
//  3. Debits the grant's call budget before upstream dispatch.
//  4. Loads the secret on demand, injects the configured auth header on the
//     upstream HTTPS request, never follows 3xx redirects (D-PROXY-4 = A), and
//     zeros the secret slice before returning.
//  5. Redacts any echoed secret bytes (raw, URL-encoded, base64, JSON-escaped)
//     from response headers, response body, and transport errors.
//  6. Records a provenance EffectRecord with handle name and post-redaction
//     SHA-256 digests, never secret bytes.
package egressproxy

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/textproto"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
)

const (
	EffectNetProxy          = "Net.Proxy"           // D-PROXY-3 = A; Secret.Read is refused
	SecretHandlePrefix      = "world-secret:"       // D-PROXY-1 = A opaque handle placeholder
	HandleHeader            = "X-World-Secret"      // explicit opaque handle header
	SessionTokenHeader      = "X-World-Proxy-Token" // episode-scoped listener auth header
	RecordSchema            = "world/egress-proxy-record/v1"
	ModeLive                = "live"
	ModeReplay              = "replay"
	ErrReplayFixtureMiss    = "replay_fixture_miss"
	ErrReplayFixtureExhaust = "replay_fixture_exhausted"
	DefaultMaxRequestBytes  = int64(4 << 20)
	DefaultMaxResponseBytes = int64(10 << 20)
	DefaultUpstreamTimeout  = 30 * time.Second
)

// Grant authorizes blind use of one named secret handle on exact origins,
// methods, and path prefixes up to a fixed call budget.
type Grant struct {
	Effect         string                    // must be "Net.Proxy" (or empty -> "Net.Proxy"); "Secret.Read" refused
	Handle         string                    // opaque handle name (e.g. "github-ro")
	Hosts          []string                  // exact lowercase allowlisted upstream hostnames (no wildcards)
	Methods        []string                  // allowlisted HTTP methods (CONNECT and TRACE refused)
	PathPrefixes   []string                  // allowlisted path prefixes matched on segment boundaries
	HeaderName     string                    // upstream header to inject (default "Authorization")
	HeaderTemplate string                    // header value template containing "{{secret}}" (default "Bearer {{secret}}")
	Budget         int                       // maximum number of proxied calls under this grant
	Provider       broker.CredentialProvider // called on demand only after all checks pass
}

// EffectRecord is the provenance/audit record emitted for every proxied or
// refused request. It records handle names and post-redaction digests, never
// secret bytes.
type EffectRecord struct {
	Schema          string              `json:"schema"`
	Effect          string              `json:"effect"`
	EpisodeID       string              `json:"episode_id,omitempty"`
	TimestampUnix   int64               `json:"timestamp_unix"`
	Handle          string              `json:"handle,omitempty"`
	Host            string              `json:"host,omitempty"`
	Method          string              `json:"method"`
	Path            string              `json:"path,omitempty"`
	StatusCode      int                 `json:"status_code"`
	Refusal         string              `json:"refusal,omitempty"`
	RequestDigest   string              `json:"request_digest,omitempty"`
	ResponseDigest  string              `json:"response_digest,omitempty"`
	ResponseHeaders map[string][]string `json:"response_headers,omitempty"`
	ResponseBody    []byte              `json:"response_body,omitempty"` // post-redaction bytes; sha256 == ResponseDigest
	LatencyMS       int64               `json:"latency_ms"`
	BudgetRemaining int                 `json:"budget_remaining"`
	RedactionCount  int                 `json:"redaction_count"`
	Replayed        bool                `json:"replayed,omitempty"`
	Error           string              `json:"error,omitempty"`
}

// Recorder persists or collects egress EffectRecords.
type Recorder interface {
	RecordEgress(ctx context.Context, rec EffectRecord) error
}

// MemoryRecorder is a thread-safe in-memory Recorder for tests and callers.
type MemoryRecorder struct {
	mu      sync.Mutex
	records []EffectRecord
}

// RecordEgress appends a copy of rec.
func (m *MemoryRecorder) RecordEgress(_ context.Context, rec EffectRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.records = append(m.records, rec)
	return nil
}

// Records returns a snapshot of recorded egress entries.
func (m *MemoryRecorder) Records() []EffectRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]EffectRecord, len(m.records))
	copy(out, m.records)
	return out
}

// Config configures one episode-scoped egress Proxy.
type Config struct {
	EpisodeID        string
	SessionToken     string
	Mode             string // "" or "live" (default), or "replay" (offline deterministic replay)
	Grants           []Grant
	Recorder         Recorder
	ReplayRecords    []EffectRecord // fixtures for ModeReplay (when ReplayStore is nil)
	ReplayStore      *ReplayStore   // pre-built replay fixture store for ModeReplay
	Clock            func() time.Time
	UpstreamTimeout  time.Duration
	MaxRequestBytes  int64
	MaxResponseBytes int64

	// ResolveIP overrides DNS lookup for pre-flight SSRF checks. Nil uses
	// net.DefaultResolver.LookupIP.
	ResolveIP func(ctx context.Context, host string) ([]net.IP, error)

	// UpstreamTransport overrides the upstream HTTPS transport (e.g. to trust
	// an httptest.NewTLSServer certificate in tests). Nil creates a hardened
	// HTTPS transport with ssrfSafeDialControl and TLS >= 1.2.
	UpstreamTransport http.RoundTripper

	// AllowLoopbackUpstreamForTest permits loopback/private IPs in pre-flight
	// checks for local httptest servers. Must remain false in production.
	AllowLoopbackUpstreamForTest bool

	// UpstreamHostOverrideForTest rewrites the dialed authority (host:port) in
	// tests while preserving logical host grant checks and HTTPS upstream mode.
	UpstreamHostOverrideForTest func(host string) string
}

type grantState struct {
	handle         string
	hosts          map[string]struct{}
	methods        map[string]struct{}
	pathPrefixes   []string
	headerName     string
	headerTemplate string
	provider       broker.CredentialProvider
	remaining      int
}

// Proxy is an episode-scoped host-side credential-injecting HTTP(S) egress proxy.
type Proxy struct {
	episodeID        string
	sessionToken     string
	mode             string
	recorder         Recorder
	replay           *ReplayStore
	clock            func() time.Time
	maxRequestBytes  int64
	maxResponseBytes int64
	resolveIP        func(ctx context.Context, host string) ([]net.IP, error)
	client           *http.Client
	allowLoopback    bool
	hostOverride     func(host string) string

	mu     sync.Mutex
	grants map[string]*grantState // handle -> state
}

// New validates cfg and constructs a Proxy. All grants are validated up front
// and fail closed on wildcard hosts, forbidden effects, invalid handles/headers,
// missing providers (in live mode), invalid replay fixtures, or non-positive budgets.
func New(cfg Config) (*Proxy, error) {
	mode := cfg.Mode
	if mode == "" {
		mode = ModeLive
	}
	if !EgressReplayModeOk(mode) {
		return nil, fmt.Errorf("egressproxy: invalid mode %q (want %q or %q)", cfg.Mode, ModeLive, ModeReplay)
	}
	if len(cfg.Grants) == 0 {
		return nil, errors.New("egressproxy: at least one grant is required")
	}
	grants := make(map[string]*grantState, len(cfg.Grants))
	for i, g := range cfg.Grants {
		eff := g.Effect
		if eff == "" {
			eff = EffectNetProxy
		}
		if !EgressEffectAllowed(eff) {
			return nil, fmt.Errorf("egressproxy: grant %d effect %q refused (want %q)", i, g.Effect, EffectNetProxy)
		}
		if !EgressHandleNameOk(g.Handle) || hasControlChar(g.Handle) {
			return nil, fmt.Errorf("egressproxy: grant %d invalid handle %q", i, g.Handle)
		}
		if _, dup := grants[g.Handle]; dup {
			return nil, fmt.Errorf("egressproxy: duplicate grant handle %q", g.Handle)
		}
		if mode == ModeLive && g.Provider == nil {
			return nil, fmt.Errorf("egressproxy: grant %q requires a CredentialProvider", g.Handle)
		}
		if g.Budget <= 0 {
			return nil, fmt.Errorf("egressproxy: grant %q budget must be > 0", g.Handle)
		}
		if len(g.Hosts) == 0 {
			return nil, fmt.Errorf("egressproxy: grant %q requires at least one allowlisted host", g.Handle)
		}
		hosts := make(map[string]struct{}, len(g.Hosts))
		for _, rawHost := range g.Hosts {
			h := strings.ToLower(strings.TrimSpace(rawHost))
			if !EgressHostOk(h) || hasControlChar(h) || net.ParseIP(h) != nil {
				return nil, fmt.Errorf("egressproxy: grant %q invalid host %q", g.Handle, rawHost)
			}
			hosts[h] = struct{}{}
		}
		if len(g.Methods) == 0 {
			return nil, fmt.Errorf("egressproxy: grant %q requires at least one allowlisted method", g.Handle)
		}
		methods := make(map[string]struct{}, len(g.Methods))
		for _, m := range g.Methods {
			if !EgressMethodAllowed(m) {
				return nil, fmt.Errorf("egressproxy: grant %q invalid method %q", g.Handle, m)
			}
			methods[m] = struct{}{}
		}
		if len(g.PathPrefixes) == 0 {
			return nil, fmt.Errorf("egressproxy: grant %q requires at least one path prefix", g.Handle)
		}
		prefixes := make([]string, 0, len(g.PathPrefixes))
		for _, pfx := range g.PathPrefixes {
			if !EgressPathSafe(pfx) || hasControlChar(pfx) {
				return nil, fmt.Errorf("egressproxy: grant %q invalid path prefix %q", g.Handle, pfx)
			}
			prefixes = append(prefixes, pfx)
		}
		headerName := g.HeaderName
		if headerName == "" {
			headerName = "Authorization"
		}
		canonHeader := textproto.CanonicalMIMEHeaderKey(headerName)
		if !EgressHeaderNameSafe(headerName) || !EgressHeaderNameSafe(canonHeader) || hasControlChar(headerName) {
			return nil, fmt.Errorf("egressproxy: grant %q invalid header name %q", g.Handle, headerName)
		}
		tmpl := g.HeaderTemplate
		if tmpl == "" {
			tmpl = "Bearer {{secret}}"
		}
		if !strings.Contains(tmpl, "{{secret}}") || hasControlChar(tmpl) {
			return nil, fmt.Errorf("egressproxy: grant %q header template must contain {{secret}} and no control chars", g.Handle)
		}
		grants[g.Handle] = &grantState{
			handle:         g.Handle,
			hosts:          hosts,
			methods:        methods,
			pathPrefixes:   prefixes,
			headerName:     canonHeader,
			headerTemplate: tmpl,
			provider:       g.Provider,
			remaining:      g.Budget,
		}
	}

	timeout := cfg.UpstreamTimeout
	if timeout <= 0 {
		timeout = DefaultUpstreamTimeout
	}
	maxReq := cfg.MaxRequestBytes
	if maxReq <= 0 {
		maxReq = DefaultMaxRequestBytes
	}
	maxResp := cfg.MaxResponseBytes
	if maxResp <= 0 {
		maxResp = DefaultMaxResponseBytes
	}
	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}
	var replayStore *ReplayStore
	var resolveIP func(ctx context.Context, host string) ([]net.IP, error)
	var client *http.Client
	if mode == ModeReplay {
		if cfg.ReplayStore != nil {
			replayStore = cfg.ReplayStore
		} else {
			var err error
			replayStore, err = NewReplayStore(cfg.ReplayRecords)
			if err != nil {
				return nil, err
			}
		}
		// Structurally enforce zero network and zero DNS in replay mode:
		// client and resolveIP stay nil.
	} else {
		resolveIP = cfg.ResolveIP
		if resolveIP == nil {
			resolveIP = func(ctx context.Context, host string) ([]net.IP, error) {
				return net.DefaultResolver.LookupIP(ctx, "ip", host)
			}
		}
		transport := cfg.UpstreamTransport
		if transport == nil {
			dialer := &net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}
			if !cfg.AllowLoopbackUpstreamForTest {
				dialer.Control = ssrfSafeDialControl
			}
			transport = &http.Transport{
				DialContext:           dialer.DialContext,
				ForceAttemptHTTP2:     true,
				MaxIdleConns:          16,
				IdleConnTimeout:       30 * time.Second,
				TLSHandshakeTimeout:   10 * time.Second,
				ResponseHeaderTimeout: timeout,
				TLSClientConfig: &tls.Config{
					MinVersion: tls.VersionTLS12,
				},
			}
		}
		client = &http.Client{
			Transport: transport,
			Timeout:   timeout,
			// D-PROXY-4 = A: never auto-follow redirects; return 3xx to the child
			// so every redirected destination is checked fresh against grants.
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}

	return &Proxy{
		episodeID:        cfg.EpisodeID,
		sessionToken:     cfg.SessionToken,
		mode:             mode,
		recorder:         cfg.Recorder,
		replay:           replayStore,
		clock:            clock,
		maxRequestBytes:  maxReq,
		maxResponseBytes: maxResp,
		resolveIP:        resolveIP,
		client:           client,
		allowLoopback:    cfg.AllowLoopbackUpstreamForTest,
		hostOverride:     cfg.UpstreamHostOverrideForTest,
		grants:           grants,
	}, nil
}

// Handler returns the http.Handler serving proxied requests.
func (p *Proxy) Handler() http.Handler {
	return http.HandlerFunc(p.serveHTTP)
}

// BudgetRemaining returns the remaining call budget for handle.
func (p *Proxy) BudgetRemaining(handle string) (int, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	gs, ok := p.grants[handle]
	if !ok {
		return 0, false
	}
	return gs.remaining, true
}

// ListenAndServeLoopback binds an ephemeral 127.0.0.1 TCP port and serves until
// ctx is cancelled or the returned shutdown function is called.
func (p *Proxy) ListenAndServeLoopback(ctx context.Context) (string, func(context.Context) error, error) {
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	return p.serveListener(ctx, ln, "")
}

// ListenAndServeUnix binds a mode-0600 Unix domain socket at socketPath and
// serves until ctx is cancelled or the returned shutdown function is called.
func (p *Proxy) ListenAndServeUnix(ctx context.Context, socketPath string) (func(context.Context) error, error) {
	_ = os.Remove(socketPath)
	ln, err := (&net.ListenConfig{}).Listen(ctx, "unix", socketPath)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(socketPath, 0o600); err != nil {
		_ = ln.Close()
		_ = os.Remove(socketPath)
		return nil, err
	}
	_, shutdown, err := p.serveListener(ctx, ln, socketPath)
	return shutdown, err
}

func (p *Proxy) serveListener(ctx context.Context, ln net.Listener, unlinkPath string) (string, func(context.Context) error, error) {
	srv := &http.Server{
		Handler:           p.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ln)
	}()
	var once sync.Once
	shutdown := func(sctx context.Context) error {
		var ret error
		once.Do(func() {
			ret = srv.Shutdown(sctx)
			if unlinkPath != "" {
				_ = os.Remove(unlinkPath)
			}
			<-errCh
		})
		return ret
	}
	return ln.Addr().String(), shutdown, nil
}

func (p *Proxy) serveHTTP(w http.ResponseWriter, r *http.Request) {
	start := p.clock()
	ctx := r.Context()

	// 1. Authenticate session token (if configured).
	sessionOk := true
	if p.sessionToken != "" {
		got := r.Header.Get(SessionTokenHeader)
		sessionOk = subtle.ConstantTimeCompare([]byte(got), []byte(p.sessionToken)) == 1
	}

	// 2. Method check (D-PROXY-2 = A refuses CONNECT and TRACE).
	method := r.Method
	methodAllowed := EgressMethodAllowed(method)

	// 3. Parse target host, path, and raw query (plain-HTTP rewritten or forward form).
	targetHost, targetPath, targetQuery, targetOk := parseTarget(r)
	hostValid := targetOk && EgressHostOk(targetHost) && !hasControlChar(targetHost) && net.ParseIP(targetHost) == nil
	pathSafe := targetOk && EgressPathSafe(targetPath) && !hasControlChar(targetPath)

	// 4. Extract opaque secret handle (D-PROXY-1 = A).
	handle, handleSources, handleAmbiguous := extractHandle(r.Header)
	handlePresent := handle != "" && !handleAmbiguous && EgressHandleNameOk(handle)

	// 5. Evaluate static grant membership and check DNS/SSRF before loading any secret.
	//    We first check everything except IP resolution; only if the request
	//    passes all capability checks up to budget do we resolve DNS (so
	//    disallowed hosts never even trigger outbound DNS queries).
	var (
		hostAllowed       bool
		pathAllowed       bool
		handleGranted     bool
		handleBoundToHost bool
		budgetRemaining   int
		ipPublic          bool
		gs                *grantState
		refusal           string
	)

	// Pre-evaluate non-IP capability predicates under lock.
	p.mu.Lock()
	hostAllowed, pathAllowed = p.anyGrantAllowsHostPathLocked(targetHost, method, targetPath)
	if handlePresent {
		if g, ok := p.grants[handle]; ok {
			handleGranted = true
			if _, okHost := g.hosts[targetHost]; okHost {
				handleBoundToHost = true
				// Bind method and path checks strictly to this handle's grant so
				// handle A cannot borrow handle B's method/path permissions on a
				// shared host.
				if _, methodForGrant := g.methods[method]; !methodForGrant {
					methodAllowed = false
				}
				pathAllowed = matchAnyPrefix(targetPath, g.pathPrefixes)
			}
			budgetRemaining = g.remaining
			gs = g
		}
	}
	preIPRefusal := EgressRequestRefusal(
		sessionOk, methodAllowed, hostValid, pathSafe,
		hostAllowed, pathAllowed, handlePresent, handleGranted,
		handleBoundToHost, budgetRemaining, true,
	)
	p.mu.Unlock()

	if preIPRefusal != "allow" {
		p.writeRefusal(ctx, w, start, method, targetHost, targetPath, handle, preIPRefusal, budgetRemaining)
		return
	}

	// 6. Post-DNS IP validation BEFORE debiting budget or loading credential.
	//    In offline replay mode, zero DNS/network calls occur.
	if p.mode == ModeReplay {
		ipPublic = true
	} else {
		ipPublic = p.checkTargetIPsPublic(ctx, targetHost)
	}

	// 7. Re-check under lock and atomically debit budget BEFORE any secret load.
	var (
		provider       broker.CredentialProvider
		headerName     string
		headerTemplate string
	)
	p.mu.Lock()
	budgetRemaining = gs.remaining
	refusal = EgressRequestRefusal(
		sessionOk, methodAllowed, hostValid, pathSafe,
		hostAllowed, pathAllowed, handlePresent, handleGranted,
		handleBoundToHost, budgetRemaining, ipPublic,
	)
	if refusal == "allow" {
		gs.remaining = EgressBudgetNext(gs.remaining)
		budgetRemaining = gs.remaining
		provider = gs.provider
		headerName = gs.headerName
		headerTemplate = gs.headerTemplate
	}
	p.mu.Unlock()

	if refusal != "allow" {
		p.writeRefusal(ctx, w, start, method, targetHost, targetPath, handle, refusal, budgetRemaining)
		return
	}

	// 8. Buffer bounded request body and compute canonical post-redaction request digest
	//    over (method, host, path, query, redacted-headers, body-sha256).
	reqBody, err := readBounded(r.Body, p.maxRequestBytes)
	if err != nil {
		rec := p.newRecord(start, handle, targetHost, method, targetPath, http.StatusRequestEntityTooLarge, budgetRemaining)
		rec.Refusal = "request_too_large"
		rec.Replayed = p.mode == ModeReplay
		rec.Error = err.Error()
		p.emitRecord(ctx, rec)
		writeJSONError(w, http.StatusRequestEntityTooLarge, "request_too_large", "request body exceeds proxy limit")
		return
	}
	canonHeaders := canonicalRequestHeaders(r.Header, handle, handleSources)
	reqDigest := computeRequestDigest(method, targetHost, targetPath, targetQuery, canonHeaders, reqBody)

	// 8b. Offline recorded replay path (Row 294 M3): zero network, zero credential loads.
	//     A fixture miss or exhaustion is a hard error.
	if p.mode == ModeReplay {
		p.serveReplay(ctx, w, start, handle, targetHost, method, targetPath, reqDigest, budgetRemaining)
		return
	}

	// 9. Load secret on demand (ONLY reached after all grant, SSRF, and budget checks pass).
	var secret []byte
	if cp, ok := provider.(broker.ContextCredentialProvider); ok {
		secret, err = cp.CredentialContext(ctx)
	} else {
		secret, err = provider.Credential()
	}
	if err != nil {
		rec := p.newRecord(start, handle, targetHost, method, targetPath, http.StatusBadGateway, budgetRemaining)
		rec.Refusal = "credential_unavailable"
		rec.RequestDigest = reqDigest
		rec.Error = "credential provider unavailable"
		p.emitRecord(ctx, rec)
		writeJSONError(w, http.StatusBadGateway, "credential_unavailable", "credential provider error")
		return
	}
	defer clear(secret)

	marker := fmt.Sprintf("[REDACTED:%s%s]", SecretHandlePrefix, handle)
	recordUpstreamErr := func(code string, uerr error) {
		redErr, redCount := broker.RedactSecret(uerr.Error(), secret, marker)
		rec := p.newRecord(start, handle, targetHost, method, targetPath, http.StatusBadGateway, budgetRemaining)
		rec.RequestDigest = reqDigest
		rec.RedactionCount = redCount
		rec.Error = redErr
		p.emitRecord(ctx, rec)
		writeJSONError(w, http.StatusBadGateway, code, redErr)
	}

	// 10. Build upstream HTTPS request (D-PROXY-2 = A: always HTTPS upstream).
	upstreamAuthority := targetHost
	if p.hostOverride != nil {
		if ov := p.hostOverride(targetHost); ov != "" {
			upstreamAuthority = ov
		}
	}
	upstreamURL := "https://" + upstreamAuthority + targetPath
	if targetQuery != "" {
		upstreamURL += "?" + targetQuery
	}
	upReq, err := http.NewRequestWithContext(ctx, method, upstreamURL, bytes.NewReader(reqBody))
	if err != nil {
		recordUpstreamErr("upstream_request_error", err)
		return
	}
	upReq.Host = targetHost

	// Copy safe non-hop-by-hop headers, stripping proxy-internal headers and
	// placeholder handle carriers.
	for k, vals := range r.Header {
		ck := textproto.CanonicalMIMEHeaderKey(k)
		if isHopByHopHeader(ck) || ck == HandleHeader || ck == SessionTokenHeader || handleSources[ck] {
			continue
		}
		for _, v := range vals {
			upReq.Header.Add(ck, v)
		}
	}
	// Inject real secret host-side.
	injectedVal := strings.ReplaceAll(headerTemplate, "{{secret}}", string(secret))
	upReq.Header.Set(headerName, injectedVal)

	// 11. Forward upstream (D-PROXY-4 = A: CheckRedirect returns ErrUseLastResponse).
	resp, err := p.client.Do(upReq)
	if err != nil {
		recordUpstreamErr("upstream_error", err)
		return
	}
	defer resp.Body.Close()

	// 12. Read bounded upstream body and redact headers + body.
	rawRespBody, err := readBounded(resp.Body, p.maxResponseBytes)
	if err != nil {
		recordUpstreamErr("upstream_read_error", err)
		return
	}

	totalRedactions := 0
	outHeaders := w.Header()
	recordedHeaders := make(map[string][]string)
	for k, vals := range resp.Header {
		ck := textproto.CanonicalMIMEHeaderKey(k)
		if isHopByHopHeader(ck) || ck == "Content-Length" {
			continue
		}
		for _, v := range vals {
			rv, n := broker.RedactSecret(v, secret, marker)
			totalRedactions += n
			outHeaders.Add(ck, rv)
			recordedHeaders[ck] = append(recordedHeaders[ck], rv)
		}
	}
	redBodyStr, bodyRedactions := broker.RedactSecret(string(rawRespBody), secret, marker)
	totalRedactions += bodyRedactions
	redBody := []byte(redBodyStr)

	// 13. Record provenance EffectRecord (post-redaction digests & replay payload, handle name only).
	rec := p.newRecord(start, handle, targetHost, method, targetPath, resp.StatusCode, budgetRemaining)
	rec.RequestDigest = reqDigest
	rec.ResponseDigest = sha256Digest(redBody)
	if len(recordedHeaders) > 0 {
		rec.ResponseHeaders = recordedHeaders
	}
	rec.ResponseBody = append([]byte(nil), redBody...)
	rec.RedactionCount = totalRedactions
	p.emitRecord(ctx, rec)

	// 14. Write redacted response verbatim (including 3xx per D-PROXY-4 = A).
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(redBody)
}

func (p *Proxy) newRecord(start time.Time, handle, host, method, path string, status, budgetRemaining int) EffectRecord {
	return EffectRecord{
		Schema:          RecordSchema,
		Effect:          EffectNetProxy,
		EpisodeID:       p.episodeID,
		TimestampUnix:   start.Unix(),
		Handle:          handle,
		Host:            host,
		Method:          method,
		Path:            path,
		StatusCode:      status,
		LatencyMS:       p.clock().Sub(start).Milliseconds(),
		BudgetRemaining: budgetRemaining,
	}
}

func (p *Proxy) anyGrantAllowsHostPathLocked(host, method, path string) (hostAllowed bool, pathAllowed bool) {
	for _, g := range p.grants {
		if _, ok := g.hosts[host]; ok {
			hostAllowed = true
			if _, okM := g.methods[method]; okM && matchAnyPrefix(path, g.pathPrefixes) {
				pathAllowed = true
			}
		}
	}
	return hostAllowed, pathAllowed
}

func (p *Proxy) checkTargetIPsPublic(ctx context.Context, host string) bool {
	if p.allowLoopback {
		return true
	}
	ips, err := p.resolveIP(ctx, host)
	if err != nil || len(ips) == 0 {
		return false
	}
	for _, ip := range ips {
		if !IsPublicIP(ip) {
			return false
		}
	}
	return true
}

func (p *Proxy) writeRefusal(
	ctx context.Context,
	w http.ResponseWriter,
	start time.Time,
	method, host, path, handle, refusal string,
	budgetRemaining int,
) {
	code := refusalHTTPStatus(refusal)
	rec := p.newRecord(start, handle, host, method, path, code, budgetRemaining)
	rec.Refusal = refusal
	rec.Replayed = p.mode == ModeReplay
	p.emitRecord(ctx, rec)
	writeJSONError(w, code, refusal, "egress proxy refused request: "+refusal)
}

func (p *Proxy) emitRecord(ctx context.Context, rec EffectRecord) {
	if p.recorder == nil {
		return
	}
	_ = p.recorder.RecordEgress(ctx, rec)
}

func refusalHTTPStatus(refusal string) int {
	switch refusal {
	case "unauthorized_session":
		return http.StatusUnauthorized
	case "method_denied":
		return http.StatusMethodNotAllowed
	case "invalid_host", "invalid_path", "handle_missing":
		return http.StatusBadRequest
	case "budget_exhausted":
		return http.StatusTooManyRequests
	default:
		return http.StatusForbidden
	}
}

func writeJSONError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error":   code,
		"message": msg,
	})
}

// parseTarget extracts (host, path, rawQuery) from either:
//   - Rewritten base-URL form: /proxy/<host>/<path>?<query>
//   - Plain-HTTP forward proxy form: http://<host>/<path>?<query>
func parseTarget(r *http.Request) (host, path, rawQuery string, ok bool) {
	if r.URL == nil {
		return "", "", "", false
	}
	rawPath := r.URL.EscapedPath()
	// Rewritten base-URL form: either origin-form (/proxy/<host>/...) or an
	// absolute URL targeting the local proxy listener itself (e.g. httptest or
	// local clients sending http://127.0.0.1:<port>/proxy/<host>/...).
	if strings.HasPrefix(rawPath, "/proxy/") && (!r.URL.IsAbs() || isLocalProxyAuthority(r.URL.Host)) {
		rest := strings.TrimPrefix(rawPath, "/proxy/")
		if rest == "" {
			return "", "", "", false
		}
		slash := strings.IndexByte(rest, '/')
		if slash < 0 {
			host = strings.ToLower(rest)
			path = "/"
		} else {
			host = strings.ToLower(rest[:slash])
			path = rest[slash:]
		}
		return host, path, r.URL.RawQuery, true
	}
	if r.URL.IsAbs() {
		// D-PROXY-2 = A: child speaks plain HTTP to the local proxy; proxy opens HTTPS upstream.
		if !strings.EqualFold(r.URL.Scheme, "http") {
			return "", "", "", false
		}
		if r.URL.User != nil {
			return "", "", "", false
		}
		host = strings.ToLower(r.URL.Host)
		path = rawPath
		if path == "" {
			path = "/"
		}
		return host, path, r.URL.RawQuery, true
	}
	return "", "", "", false
}

func isLocalProxyAuthority(authority string) bool {
	h := authority
	if splitHost, _, err := net.SplitHostPort(authority); err == nil {
		h = splitHost
	}
	h = strings.ToLower(strings.Trim(h, "[]"))
	return h == "127.0.0.1" || h == "::1" || h == "localhost" || h == "world-egress"
}

// extractHandle locates the opaque secret handle (`world-secret:<name>` in any
// header value or `X-World-Secret: <name>`) and records which canonical header
// names carried it so they are stripped before forwarding upstream.
func extractHandle(h http.Header) (handle string, sources map[string]bool, ambiguous bool) {
	sources = make(map[string]bool)
	record := func(k, name string) {
		if name == "" {
			return
		}
		sources[textproto.CanonicalMIMEHeaderKey(k)] = true
		if handle == "" {
			handle = name
		} else if handle != name {
			ambiguous = true
		}
	}

	if vals := h.Values(HandleHeader); len(vals) > 0 {
		for _, v := range vals {
			trimmed := strings.TrimSpace(v)
			trimmed = strings.TrimPrefix(trimmed, SecretHandlePrefix)
			record(HandleHeader, trimmed)
		}
	}

	for k, vals := range h {
		ck := textproto.CanonicalMIMEHeaderKey(k)
		if ck == HandleHeader || ck == SessionTokenHeader {
			continue
		}
		for _, v := range vals {
			idx := strings.Index(v, SecretHandlePrefix)
			if idx < 0 {
				continue
			}
			tail := v[idx+len(SecretHandlePrefix):]
			end := strings.IndexAny(tail, " \t\r\n,;")
			if end >= 0 {
				tail = tail[:end]
			}
			record(ck, tail)
		}
	}
	return handle, sources, ambiguous
}

func matchAnyPrefix(path string, prefixes []string) bool {
	for _, pfx := range prefixes {
		if EgressPathMatchesPrefix(path, pfx) {
			return true
		}
	}
	return false
}

func readBounded(rc io.ReadCloser, limit int64) ([]byte, error) {
	if rc == nil {
		return nil, nil
	}
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("payload exceeds %d byte limit", limit)
	}
	return data, nil
}

// canonicalRequestHeaders builds a deterministic sorted slice of safe,
// post-redaction request headers (excluding hop-by-hop headers, framing/transport
// headers, proxy auth headers, and secret-handle carrier headers), binding the
// opaque handle name explicitly without ever containing secret bytes.
func canonicalRequestHeaders(h http.Header, handle string, handleSources map[string]bool) [][2]string {
	pairs := make([][2]string, 0, len(h)+1)
	if handle != "" {
		pairs = append(pairs, [2]string{HandleHeader, SecretHandlePrefix + handle})
	}
	for k, vals := range h {
		ck := textproto.CanonicalMIMEHeaderKey(k)
		if isHopByHopHeader(ck) || ck == HandleHeader || ck == SessionTokenHeader ||
			handleSources[ck] || ck == "Host" || ck == "Content-Length" || ck == "Accept-Encoding" {
			continue
		}
		for _, v := range vals {
			pairs = append(pairs, [2]string{ck, v})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i][0] != pairs[j][0] {
			return pairs[i][0] < pairs[j][0]
		}
		return pairs[i][1] < pairs[j][1]
	})
	return pairs
}

// computeRequestDigest hashes the canonical tuple
// (method, host, path, query, redacted-headers, body-sha256).
func computeRequestDigest(method, host, path, rawQuery string, redactedHeaders [][2]string, body []byte) string {
	h := sha256.New()
	writeField := func(s string) {
		_, _ = fmt.Fprintf(h, "%d:%s\n", len(s), s)
	}
	writeField(method)
	writeField(host)
	writeField(path)
	writeField(rawQuery)
	_, _ = fmt.Fprintf(h, "headers:%d\n", len(redactedHeaders))
	for _, kv := range redactedHeaders {
		writeField(kv[0])
		writeField(kv[1])
	}
	writeField(sha256Digest(body))
	return "sha256:" + hex.EncodeToString(h.Sum(nil))
}

func sha256Digest(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func hasControlChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

func isHopByHopHeader(canonKey string) bool {
	switch canonKey {
	case "Connection", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization",
		"Te", "Trailers", "Transfer-Encoding", "Upgrade":
		return true
	default:
		return false
	}
}
