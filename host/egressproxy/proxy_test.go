package egressproxy

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
)

type spyProvider struct {
	secret []byte
	err    error
	loads  atomic.Int64
}

func (s *spyProvider) Credential() ([]byte, error) {
	s.loads.Add(1)
	if s.err != nil {
		return nil, s.err
	}
	cp := make([]byte, len(s.secret))
	copy(cp, s.secret)
	return cp, nil
}

type failingRoundTripper struct {
	secretToEcho string
}

func (f failingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return nil, errors.New("upstream TLS reset while sending " + req.Header.Get("Authorization") + " and " + f.secretToEcho)
}

func newTestProxyWithTLSUpstream(
	t *testing.T,
	ts *httptest.Server,
	grants []Grant,
	rec *MemoryRecorder,
	token string,
) *Proxy {
	t.Helper()
	u, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	p, err := New(Config{
		EpisodeID:                    "ep-test-1",
		SessionToken:                 token,
		Grants:                       grants,
		Recorder:                     rec,
		Clock:                        func() time.Time { return time.Unix(1700000000, 0).UTC() },
		UpstreamTransport:            ts.Client().Transport,
		AllowLoopbackUpstreamForTest: true,
		UpstreamHostOverrideForTest:  func(string) string { return u.Host },
	})
	if err != nil {
		t.Fatalf("New proxy: %v", err)
	}
	return p
}

func TestConfigValidationRefusesUnsafeGrants(t *testing.T) {
	spy := &spyProvider{secret: []byte("tok-123")}
	valid := func() Grant {
		return Grant{
			Effect:         EffectNetProxy,
			Handle:         "github-ro",
			Hosts:          []string{"api.github.com"},
			Methods:        []string{"GET"},
			PathPrefixes:   []string{"/repos/sunholo-data/"},
			HeaderName:     "Authorization",
			HeaderTemplate: "Bearer {{secret}}",
			Budget:         5,
			Provider:       spy,
		}
	}

	cases := []struct {
		name   string
		mutate func(*Grant)
	}{
		{"Secret.Read deprecated (D-PROXY-3)", func(g *Grant) { g.Effect = "Secret.Read" }},
		{"unknown effect", func(g *Grant) { g.Effect = "Fs.Read" }},
		{"wildcard host *", func(g *Grant) { g.Hosts = []string{"*"} }},
		{"wildcard subdomain", func(g *Grant) { g.Hosts = []string{"*.github.com"} }},
		{"localhost", func(g *Grant) { g.Hosts = []string{"localhost"} }},
		{"metadata IP", func(g *Grant) { g.Hosts = []string{"169.254.169.254"} }},
		{"raw public IP literal", func(g *Grant) { g.Hosts = []string{"93.184.216.34"} }},
		{"empty hosts", func(g *Grant) { g.Hosts = nil }},
		{"CONNECT method (D-PROXY-2)", func(g *Grant) { g.Methods = []string{"CONNECT"} }},
		{"TRACE method", func(g *Grant) { g.Methods = []string{"TRACE"} }},
		{"traversal path prefix", func(g *Grant) { g.PathPrefixes = []string{"/repos/../admin"} }},
		{"relative path prefix", func(g *Grant) { g.PathPrefixes = []string{"repos/"} }},
		{"bad handle colon", func(g *Grant) { g.Handle = "world-secret:foo" }},
		{"zero budget", func(g *Grant) { g.Budget = 0 }},
		{"nil provider", func(g *Grant) { g.Provider = nil }},
		{"forbidden Host header", func(g *Grant) { g.HeaderName = "Host" }},
		{"forbidden X-World-Secret header", func(g *Grant) { g.HeaderName = "X-World-Secret" }},
		{"template missing placeholder", func(g *Grant) { g.HeaderTemplate = "Bearer static" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := valid()
			tc.mutate(&g)
			if _, err := New(Config{Grants: []Grant{g}}); err == nil {
				t.Fatalf("New accepted invalid grant (%s); want refusal", tc.name)
			}
		})
	}
}

func TestSecretEchoRedactedAcrossHeadersBodyAndErrors(t *testing.T) {
	const rawSecret = "ghp_BlindSecret+A/B=C&D<E>12345"
	spy := &spyProvider{secret: []byte(rawSecret)}
	var gotUpstreamAuth string
	var gotUpstreamSecretHdr string
	var gotUpstreamTokenHdr string

	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUpstreamAuth = r.Header.Get("Authorization")
		gotUpstreamSecretHdr = r.Header.Get(HandleHeader)
		gotUpstreamTokenHdr = r.Header.Get(SessionTokenHeader)

		// Echo the injected secret in raw, base64, URL-encoded, and JSON-escaped forms
		// across BOTH response headers and response body.
		w.Header().Set("X-Echo-Raw", rawSecret)
		w.Header().Set("X-Echo-B64", base64.StdEncoding.EncodeToString([]byte(rawSecret)))
		w.Header().Set("X-Echo-URL", url.QueryEscape(rawSecret))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"raw":     rawSecret,
			"b64":     base64.StdEncoding.EncodeToString([]byte(rawSecret)),
			"raw_b64": base64.RawStdEncoding.EncodeToString([]byte(rawSecret)),
			"url":     url.QueryEscape(rawSecret),
			"path":    url.PathEscape(rawSecret),
		})
	}))
	defer ts.Close()

	rec := &MemoryRecorder{}
	p := newTestProxyWithTLSUpstream(t, ts, []Grant{{
		Effect:         EffectNetProxy,
		Handle:         "github-ro",
		Hosts:          []string{"api.github.com"},
		Methods:        []string{"GET"},
		PathPrefixes:   []string{"/repos/sunholo-data/"},
		HeaderName:     "Authorization",
		HeaderTemplate: "Bearer {{secret}}",
		Budget:         3,
		Provider:       spy,
	}}, rec, "ep-tok-secret")

	// Child sends plain HTTP to rewritten base URL with opaque handle placeholder.
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/ailang-world?page=1", nil)
	req.Header.Set(SessionTokenHeader, "ep-tok-secret")
	req.Header.Set("Authorization", "Bearer world-secret:github-ro")
	w := httptest.NewRecorder()
	p.Handler().ServeHTTP(w, req)

	resp := w.Result()
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	body := string(bodyBytes)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", resp.StatusCode, body)
	}
	if gotUpstreamAuth != "Bearer "+rawSecret {
		t.Fatalf("upstream Authorization = %q, want injected real secret", gotUpstreamAuth)
	}
	if gotUpstreamSecretHdr != "" || gotUpstreamTokenHdr != "" {
		t.Fatalf("proxy leaked internal headers upstream: secret=%q token=%q", gotUpstreamSecretHdr, gotUpstreamTokenHdr)
	}

	const wantMarker = "[REDACTED:world-secret:github-ro]"
	for _, hdr := range []string{"X-Echo-Raw", "X-Echo-B64", "X-Echo-URL"} {
		val := resp.Header.Get(hdr)
		if val != wantMarker {
			t.Errorf("header %s = %q, want %q", hdr, val, wantMarker)
		}
	}
	for _, forbidden := range []string{
		rawSecret,
		base64.StdEncoding.EncodeToString([]byte(rawSecret)),
		base64.RawStdEncoding.EncodeToString([]byte(rawSecret)),
		url.QueryEscape(rawSecret),
		url.PathEscape(rawSecret),
	} {
		if strings.Contains(body, forbidden) {
			t.Errorf("response body leaked secret variant %q:\n%s", forbidden, body)
		}
	}
	if !strings.Contains(body, wantMarker) {
		t.Fatalf("response body missing redaction marker %q: %s", wantMarker, body)
	}

	recs := rec.Records()
	if len(recs) != 1 {
		t.Fatalf("recorded %d entries, want 1", len(recs))
	}
	r0 := recs[0]
	if r0.Effect != EffectNetProxy || r0.Handle != "github-ro" || r0.Host != "api.github.com" ||
		r0.StatusCode != 200 || r0.BudgetRemaining != 2 || r0.RedactionCount < 8 {
		t.Fatalf("unexpected effect record: %+v", r0)
	}
	if r0.ResponseDigest != sha256Digest(bodyBytes) {
		t.Fatalf("response digest %q != post-redaction body digest %q", r0.ResponseDigest, sha256Digest(bodyBytes))
	}
	recJSON, _ := json.Marshal(r0)
	if strings.Contains(string(recJSON), rawSecret) {
		t.Fatalf("effect record JSON leaked raw secret: %s", string(recJSON))
	}

	// Transport error redaction: even if upstream transport error embeds the secret,
	// both HTTP response and EffectRecord must contain only the redaction marker.
	errRec := &MemoryRecorder{}
	errProxy, err := New(Config{
		EpisodeID:                    "ep-err",
		Grants:                       []Grant{{Handle: "github-ro", Hosts: []string{"api.github.com"}, Methods: []string{"GET"}, PathPrefixes: []string{"/"}, Budget: 2, Provider: spy}},
		Recorder:                     errRec,
		UpstreamTransport:            failingRoundTripper{secretToEcho: rawSecret},
		AllowLoopbackUpstreamForTest: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	errReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/proxy/api.github.com/repos", nil)
	errReq.Header.Set(HandleHeader, "github-ro")
	ew := httptest.NewRecorder()
	errProxy.Handler().ServeHTTP(ew, errReq)
	if ew.Code != http.StatusBadGateway {
		t.Fatalf("transport error status = %d, want 502", ew.Code)
	}
	if strings.Contains(ew.Body.String(), rawSecret) {
		t.Fatalf("error response leaked secret: %s", ew.Body.String())
	}
	if !strings.Contains(ew.Body.String(), wantMarker) {
		t.Fatalf("error response missing redaction marker: %s", ew.Body.String())
	}
	if erecs := errRec.Records(); len(erecs) != 1 || strings.Contains(erecs[0].Error, rawSecret) || erecs[0].RedactionCount == 0 {
		t.Fatalf("error record leaked secret or missed redaction count: %+v", erecs)
	}
}

func TestRefusalsFailClosedWithZeroProviderLoads(t *testing.T) {
	ghSpy := &spyProvider{secret: []byte("gh-secret-never-loaded")}
	anthSpy := &spyProvider{secret: []byte("anth-secret-never-loaded")}

	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer ts.Close()

	rec := &MemoryRecorder{}
	u, _ := url.Parse(ts.URL)
	p, err := New(Config{
		EpisodeID:    "ep-refuse",
		SessionToken: "good-token",
		Grants: []Grant{
			{
				Handle:       "github-ro",
				Hosts:        []string{"api.github.com"},
				Methods:      []string{"GET"},
				PathPrefixes: []string{"/repos/sunholo-data"},
				Budget:       2,
				Provider:     ghSpy,
			},
			{
				Handle:       "anthropic",
				Hosts:        []string{"api.anthropic.com"},
				Methods:      []string{"POST"},
				PathPrefixes: []string{"/v1/messages"},
				Budget:       2,
				Provider:     anthSpy,
			},
		},
		Recorder: rec,
		ResolveIP: func(_ context.Context, host string) ([]net.IP, error) {
			if host == "api.github.com" {
				// Simulate DNS rebinding / SSRF resolution to cloud metadata IP!
				return []net.IP{net.ParseIP("169.254.169.254")}, nil
			}
			return []net.IP{net.ParseIP("93.184.216.34")}, nil
		},
		UpstreamTransport:           ts.Client().Transport,
		UpstreamHostOverrideForTest: func(string) string { return u.Host },
	})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name        string
		method      string
		target      string
		token       string
		handleHdr   string
		authHdr     string
		wantStatus  int
		wantRefusal string
	}{
		{"wrong session token", "GET", "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/a", "bad-token", "github-ro", "", 401, "unauthorized_session"},
		{"CONNECT MITM refused", "CONNECT", "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/a", "good-token", "github-ro", "", 405, "method_denied"},
		{"disallowed method POST on GET grant", "POST", "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/a", "good-token", "github-ro", "", 405, "method_denied"},
		{"disallowed host", "GET", "http://127.0.0.1/proxy/evil.example/repos/sunholo-data/a", "good-token", "github-ro", "", 403, "host_denied"},
		{"SSRF literal 127.0.0.1", "GET", "http://127.0.0.1/proxy/127.0.0.1/repos/sunholo-data/a", "good-token", "github-ro", "", 400, "invalid_host"},
		{"SSRF literal metadata IP", "GET", "http://127.0.0.1/proxy/169.254.169.254/latest/meta-data", "good-token", "github-ro", "", 400, "invalid_host"},
		{"SSRF literal localhost", "GET", "http://127.0.0.1/proxy/localhost/admin", "good-token", "github-ro", "", 400, "invalid_host"},
		{"path traversal", "GET", "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/../secret", "good-token", "github-ro", "", 400, "invalid_path"},
		{"path prefix boundary bypass", "GET", "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data-evil/x", "good-token", "github-ro", "", 403, "path_denied"},
		{"missing handle", "GET", "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/x", "good-token", "", "", 400, "handle_missing"},
		{"ungranted handle", "GET", "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/x", "good-token", "unknown-key", "", 403, "handle_denied"},
		{"mismatched handle-to-host", "POST", "http://127.0.0.1/proxy/api.anthropic.com/v1/messages", "good-token", "github-ro", "", 403, "handle_host_mismatch"},
		{"ambiguous multiple handles", "GET", "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/x", "good-token", "github-ro", "Bearer world-secret:anthropic", 400, "handle_missing"},
		{"post-DNS SSRF metadata resolution", "GET", "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/x", "good-token", "github-ro", "", 403, "ssrf_blocked"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.target, nil)
			if tc.token != "" {
				req.Header.Set(SessionTokenHeader, tc.token)
			}
			if tc.handleHdr != "" {
				req.Header.Set(HandleHeader, tc.handleHdr)
			}
			if tc.authHdr != "" {
				req.Header.Set("Authorization", tc.authHdr)
			}
			w := httptest.NewRecorder()
			p.Handler().ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", w.Code, tc.wantStatus, w.Body.String())
			}
			var errResp map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
				t.Fatalf("decode error JSON: %v", err)
			}
			if errResp["error"] != tc.wantRefusal {
				t.Fatalf("refusal = %q, want %q", errResp["error"], tc.wantRefusal)
			}
		})
	}

	if ghSpy.loads.Load() != 0 || anthSpy.loads.Load() != 0 {
		t.Fatalf("refused requests consulted credential provider: gh=%d anth=%d, want 0/0",
			ghSpy.loads.Load(), anthSpy.loads.Load())
	}
	if rem, _ := p.BudgetRemaining("github-ro"); rem != 2 {
		t.Fatalf("refused requests debited budget: remaining=%d, want 2", rem)
	}
}

func TestRedirectNotFollowedAndNeverLeaksAuth(t *testing.T) {
	const rawSecret = "sec-redirect-987654"
	spy := &spyProvider{secret: []byte(rawSecret)}

	var evilHits atomic.Int64
	evil := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		evilHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer evil.Close()

	good := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// Return 302 pointing to evil host AND echoing the secret in Location.
		w.Header().Set("Location", evil.URL+"/steal?tok="+rawSecret)
		w.WriteHeader(http.StatusFound)
		_, _ = w.Write([]byte("redirecting with " + rawSecret))
	}))
	defer good.Close()

	rec := &MemoryRecorder{}
	p := newTestProxyWithTLSUpstream(t, good, []Grant{{
		Handle:       "github-ro",
		Hosts:        []string{"api.github.com"},
		Methods:      []string{"GET"},
		PathPrefixes: []string{"/"},
		Budget:       2,
		Provider:     spy,
	}}, rec, "")

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/proxy/api.github.com/repos/a/b", nil)
	req.Header.Set("Authorization", "Bearer world-secret:github-ro")
	w := httptest.NewRecorder()
	p.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302 verbatim (D-PROXY-4 = A)", w.Code)
	}
	if !EgressStatusIsRedirect(w.Code) {
		t.Fatalf("expected redirect status")
	}
	if evilHits.Load() != 0 {
		t.Fatalf("proxy followed 302 redirect to evil host (%d hits); want 0", evilHits.Load())
	}
	loc := w.Header().Get("Location")
	if strings.Contains(loc, rawSecret) {
		t.Fatalf("Location header leaked secret: %q", loc)
	}
	if !strings.Contains(loc, "[REDACTED:world-secret:github-ro]") {
		t.Fatalf("Location header missing redaction marker: %q", loc)
	}
	if strings.Contains(w.Body.String(), rawSecret) {
		t.Fatalf("302 body leaked secret: %q", w.Body.String())
	}
}

func TestBudgetExhaustionAndConcurrentRace(t *testing.T) {
	spy := &spyProvider{secret: []byte("sec-budget-tok")}
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer ts.Close()

	rec := &MemoryRecorder{}
	p := newTestProxyWithTLSUpstream(t, ts, []Grant{{
		Handle:       "github-ro",
		Hosts:        []string{"api.github.com"},
		Methods:      []string{"GET"},
		PathPrefixes: []string{"/"},
		Budget:       3,
		Provider:     spy,
	}}, rec, "")

	const workers = 10
	var okCount, deniedCount atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/proxy/api.github.com/items", nil)
			req.Header.Set(HandleHeader, "github-ro")
			w := httptest.NewRecorder()
			p.Handler().ServeHTTP(w, req)
			switch w.Code {
			case http.StatusOK:
				okCount.Add(1)
			case http.StatusTooManyRequests:
				deniedCount.Add(1)
			default:
				t.Errorf("unexpected status %d", w.Code)
			}
		}()
	}
	wg.Wait()

	if okCount.Load() != 3 || deniedCount.Load() != 7 {
		t.Fatalf("ok=%d denied=%d, want 3/7", okCount.Load(), deniedCount.Load())
	}
	if spy.loads.Load() != 3 {
		t.Fatalf("provider loads = %d, want 3 (zero loads on budget exhaustion)", spy.loads.Load())
	}
	if rem, _ := p.BudgetRemaining("github-ro"); rem != 0 {
		t.Fatalf("remaining budget = %d, want 0", rem)
	}
}

func TestEndToEndFileProviderLoopbackUnixAndChildEnvBlindness(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	secretDir := filepath.Join(base, "secrets")
	if err := os.MkdirAll(repoDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(secretDir, 0o700); err != nil {
		t.Fatal(err)
	}

	const fileSecret = "sk-ant-blind-file-secret-xyz987"
	secretFile := filepath.Join(secretDir, "anthropic.key")
	if err := os.WriteFile(secretFile, []byte(fileSecret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fp, err := broker.NewFileCredentialProvider(secretFile, repoDir)
	if err != nil {
		t.Fatalf("NewFileCredentialProvider: %v", err)
	}

	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != fileSecret {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true,"echo":"` + fileSecret + `"}`))
	}))
	defer ts.Close()

	rec := &MemoryRecorder{}
	const sessionTok = "ep-session-token-abc"
	p := newTestProxyWithTLSUpstream(t, ts, []Grant{{
		Effect:         EffectNetProxy,
		Handle:         "anthropic",
		Hosts:          []string{"api.anthropic.com"},
		Methods:        []string{"POST"},
		PathPrefixes:   []string{"/v1/messages"},
		HeaderName:     "X-Api-Key",
		HeaderTemplate: "{{secret}}",
		Budget:         4,
		Provider:       fp,
	}}, rec, sessionTok)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. Loopback listener with plain-HTTP forward proxy request.
	addr, shutdownLoopback, err := p.ListenAndServeLoopback(ctx)
	if err != nil {
		t.Fatalf("ListenAndServeLoopback: %v", err)
	}
	defer func() { _ = shutdownLoopback(ctx) }()

	// AC1 child-env assertion: sandboxed child env carries only proxy endpoint +
	// session token + opaque handle name, NEVER the secret bytes.
	childEnv := []string{
		"HTTP_PROXY=http://" + addr,
		"WORLD_PROXY_URL=http://" + addr + "/proxy/api.anthropic.com",
		"WORLD_PROXY_TOKEN=" + sessionTok,
		"ANTHROPIC_API_KEY=world-secret:anthropic",
	}
	for _, kv := range childEnv {
		if strings.Contains(kv, fileSecret) {
			t.Fatalf("child env contains raw secret bytes: %s", kv)
		}
	}

	proxyURL, err := url.Parse("http://" + addr)
	if err != nil {
		t.Fatal(err)
	}
	fwdClient := &http.Client{
		Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
		Timeout:   5 * time.Second,
	}
	fwdReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://api.anthropic.com/v1/messages", strings.NewReader(`{"hi":1}`))
	if err != nil {
		t.Fatal(err)
	}
	fwdReq.Header.Set(SessionTokenHeader, sessionTok)
	fwdReq.Header.Set("X-Api-Key", "world-secret:anthropic")
	fwdResp, err := fwdClient.Do(fwdReq)
	if err != nil {
		t.Fatalf("forward proxy request: %v", err)
	}
	fwdBody, _ := io.ReadAll(fwdResp.Body)
	_ = fwdResp.Body.Close()
	if fwdResp.StatusCode != http.StatusOK {
		t.Fatalf("forward status = %d, want 200; body=%s", fwdResp.StatusCode, string(fwdBody))
	}
	if strings.Contains(string(fwdBody), fileSecret) {
		t.Fatalf("forward body leaked file secret: %s", string(fwdBody))
	}
	if !strings.Contains(string(fwdBody), "[REDACTED:world-secret:anthropic]") {
		t.Fatalf("forward body missing marker: %s", string(fwdBody))
	}

	// 2. Mode-0600 Unix domain socket listener with rewritten base-URL request.
	sockPath := filepath.Join(base, "egress.sock")
	shutdownUnix, err := p.ListenAndServeUnix(ctx, sockPath)
	if err != nil {
		t.Fatalf("ListenAndServeUnix: %v", err)
	}
	defer func() { _ = shutdownUnix(ctx) }()

	info, err := os.Stat(sockPath)
	if err != nil {
		t.Fatalf("stat unix socket: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("unix socket mode = %#o, want 0600", info.Mode().Perm())
	}

	unixClient := &http.Client{
		Transport: &http.Transport{
			DialContext: func(dctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(dctx, "unix", sockPath)
			},
		},
		Timeout: 5 * time.Second,
	}
	uReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://world-egress/proxy/api.anthropic.com/v1/messages", strings.NewReader(`{"hi":2}`))
	if err != nil {
		t.Fatal(err)
	}
	uReq.Header.Set(SessionTokenHeader, sessionTok)
	uReq.Header.Set(HandleHeader, "anthropic")
	uResp, err := unixClient.Do(uReq)
	if err != nil {
		t.Fatalf("unix socket request: %v", err)
	}
	uBody, _ := io.ReadAll(uResp.Body)
	_ = uResp.Body.Close()
	if uResp.StatusCode != http.StatusOK || strings.Contains(string(uBody), fileSecret) {
		t.Fatalf("unix socket response invalid: status=%d body=%s", uResp.StatusCode, string(uBody))
	}
}

func TestIsPublicIPAndDialControl(t *testing.T) {
	blocked := []string{
		"127.0.0.1", "127.0.0.53", "10.0.0.1", "172.16.0.1", "192.168.1.1",
		"169.254.169.254", "100.64.0.1", "0.0.0.0", "224.0.0.1", "255.255.255.255",
		"192.0.2.1", "198.18.0.1", "::1", "::", "fc00::1", "fd12:3456::1",
		"fe80::1", "ff02::1", "2001:db8::1", "::ffff:127.0.0.1", "::ffff:169.254.169.254",
	}
	for _, s := range blocked {
		if IsPublicIP(net.ParseIP(s)) {
			t.Errorf("IsPublicIP(%q) = true, want false", s)
		}
		addr := net.JoinHostPort(s, "443")
		if err := ssrfSafeDialControl("tcp", addr, nil); !errors.Is(err, ErrSSRFBlocked) {
			t.Errorf("ssrfSafeDialControl(%q) = %v, want ErrSSRFBlocked", addr, err)
		}
	}

	allowed := []string{"93.184.216.34", "140.82.121.6", "1.1.1.1", "2606:2800:220:1:248:1893:25c8:1946"}
	for _, s := range allowed {
		if !IsPublicIP(net.ParseIP(s)) {
			t.Errorf("IsPublicIP(%q) = false, want true", s)
		}
		addr := net.JoinHostPort(s, "443")
		if err := ssrfSafeDialControl("tcp", addr, nil); err != nil {
			t.Errorf("ssrfSafeDialControl(%q) = %v, want nil", addr, err)
		}
	}
}
