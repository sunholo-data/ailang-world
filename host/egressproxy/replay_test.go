package egressproxy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type panicTransport struct {
	t *testing.T
}

func (pt panicTransport) RoundTrip(*http.Request) (*http.Response, error) {
	pt.t.Helper()
	pt.t.Fatal("upstream network RoundTrip called during offline replay")
	return nil, nil
}

func TestRecordAndOfflineReplayZeroNetworkZeroCredentialLoads(t *testing.T) {
	const rawSecret = "ghp_ReplaySecret_XYZ_987654"
	liveSpy := &spyProvider{secret: []byte(rawSecret)}
	var upstreamHits atomic.Int64

	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamHits.Add(1)
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/repos/sunholo-data/ailang-world":
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Echo", rawSecret)
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, `{"ok":true,"echo":"`+rawSecret+`"}`)
		case r.Method == http.MethodPost && r.URL.Path == "/repos/sunholo-data/ailang-world/issues":
			body, _ := io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write(append([]byte(`{"created":true,"req":`), append(body, '}')...))
		case r.Method == http.MethodGet && r.URL.Path == "/repos/sunholo-data/redirect":
			w.Header().Set("Location", "https://evil.example/steal")
			w.WriteHeader(http.StatusFound)
			_, _ = io.WriteString(w, "moved")
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	u, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatal(err)
	}

	var jsonlBuf bytes.Buffer
	liveRec := NewJSONLRecorder(&jsonlBuf)
	liveProxy, err := New(Config{
		EpisodeID:    "ep-replay-1",
		SessionToken: "tok-ep-1",
		Grants: []Grant{{
			Effect:         EffectNetProxy,
			Handle:         "github-ro",
			Hosts:          []string{"api.github.com"},
			Methods:        []string{"GET", "POST"},
			PathPrefixes:   []string{"/repos/sunholo-data/"},
			HeaderName:     "Authorization",
			HeaderTemplate: "Bearer {{secret}}",
			Budget:         5,
			Provider:       liveSpy,
		}},
		Recorder:                     liveRec,
		Clock:                        func() time.Time { return time.Unix(1700000100, 0).UTC() },
		UpstreamTransport:            ts.Client().Transport,
		AllowLoopbackUpstreamForTest: true,
		UpstreamHostOverrideForTest:  func(string) string { return u.Host },
	})
	if err != nil {
		t.Fatalf("New live proxy: %v", err)
	}

	// 1. Live GET (with secret echo in header + body).
	req1 := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/ailang-world?page=1", nil)
	req1.Header.Set(SessionTokenHeader, "tok-ep-1")
	req1.Header.Set("Authorization", "Bearer world-secret:github-ro")
	req1.Header.Set("Accept", "application/json")
	w1 := httptest.NewRecorder()
	liveProxy.Handler().ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Fatalf("live GET status = %d, want 200; body=%s", w1.Code, w1.Body.String())
	}

	// 2. Live policy refusal (must be skipped cleanly when loading replay fixtures).
	refusedReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/proxy/evil.example/repos/sunholo-data/ailang-world", nil)
	refusedReq.Header.Set(SessionTokenHeader, "tok-ep-1")
	refusedReq.Header.Set(HandleHeader, "github-ro")
	wRef := httptest.NewRecorder()
	liveProxy.Handler().ServeHTTP(wRef, refusedReq)
	if wRef.Code != http.StatusForbidden {
		t.Fatalf("live refused status = %d, want 403", wRef.Code)
	}

	// 3. Live POST with JSON body.
	req2 := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/ailang-world/issues", strings.NewReader(`{"title":"hello"}`))
	req2.Header.Set(SessionTokenHeader, "tok-ep-1")
	req2.Header.Set("Authorization", "Bearer world-secret:github-ro")
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	liveProxy.Handler().ServeHTTP(w2, req2)
	if w2.Code != http.StatusCreated {
		t.Fatalf("live POST status = %d, want 201", w2.Code)
	}

	// 4. Live 302 redirect (D-PROXY-4 = A: recorded verbatim).
	req3 := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/redirect", nil)
	req3.Header.Set(SessionTokenHeader, "tok-ep-1")
	req3.Header.Set(HandleHeader, "github-ro")
	w3 := httptest.NewRecorder()
	liveProxy.Handler().ServeHTTP(w3, req3)
	if w3.Code != http.StatusFound || w3.Header().Get("Location") != "https://evil.example/steal" {
		t.Fatalf("live 302 = %d loc=%q", w3.Code, w3.Header().Get("Location"))
	}

	// Shut down the upstream server completely — offline replay must never touch network.
	ts.Close()
	if upstreamHits.Load() != 3 {
		t.Fatalf("upstreamHits = %d, want 3", upstreamHits.Load())
	}

	// Persist JSONL to disk and verify zero raw secret bytes exist on disk.
	dir := t.TempDir()
	jsonlPath := filepath.Join(dir, "ep-replay-1.egress.jsonl")
	if err := os.WriteFile(jsonlPath, jsonlBuf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(jsonlBuf.String(), rawSecret) {
		t.Fatalf("JSONL recording leaked raw secret: %s", jsonlBuf.String())
	}

	loaded, err := LoadRecordsJSONL(jsonlPath, 0)
	if err != nil {
		t.Fatalf("LoadRecordsJSONL: %v", err)
	}
	if len(loaded) != 4 {
		t.Fatalf("loaded %d records, want 4 (3 calls + 1 refusal)", len(loaded))
	}

	// Build offline replay proxy with trap provider, trap DNS, and trap transport.
	replaySpy := &spyProvider{secret: []byte("must-never-be-loaded")}
	replayRec := &MemoryRecorder{}
	replayProxy, err := New(Config{
		EpisodeID:     "ep-replay-1",
		SessionToken:  "tok-ep-1",
		Mode:          ModeReplay,
		ReplayRecords: loaded,
		Grants: []Grant{{
			Effect:         EffectNetProxy,
			Handle:         "github-ro",
			Hosts:          []string{"api.github.com"},
			Methods:        []string{"GET", "POST"},
			PathPrefixes:   []string{"/repos/sunholo-data/"},
			HeaderName:     "Authorization",
			HeaderTemplate: "Bearer {{secret}}",
			Budget:         5,
			Provider:       replaySpy,
		}},
		Recorder: replayRec,
		Clock:    func() time.Time { return time.Unix(1700000200, 0).UTC() },
		ResolveIP: func(context.Context, string) ([]net.IP, error) {
			t.Fatal("DNS ResolveIP called during offline replay")
			return nil, nil
		},
		UpstreamTransport: panicTransport{t: t},
	})
	if err != nil {
		t.Fatalf("New replay proxy: %v", err)
	}

	// Replay call 1 using the equivalent X-World-Secret form (same canonical redacted headers).
	rReq1 := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/ailang-world?page=1", nil)
	rReq1.Header.Set(SessionTokenHeader, "tok-ep-1")
	rReq1.Header.Set(HandleHeader, "github-ro")
	rReq1.Header.Set("Accept", "application/json")
	rw1 := httptest.NewRecorder()
	replayProxy.Handler().ServeHTTP(rw1, rReq1)
	if rw1.Code != http.StatusOK {
		t.Fatalf("replay GET status = %d, want 200; body=%s", rw1.Code, rw1.Body.String())
	}
	if rw1.Body.String() != w1.Body.String() {
		t.Fatalf("replay GET body mismatch:\ngot:  %s\nwant: %s", rw1.Body.String(), w1.Body.String())
	}
	if rw1.Header().Get("X-Echo") != "[REDACTED:world-secret:github-ro]" {
		t.Fatalf("replay X-Echo header = %q, want redacted marker", rw1.Header().Get("X-Echo"))
	}

	// Replay call 2 (POST).
	rReq2 := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/ailang-world/issues", strings.NewReader(`{"title":"hello"}`))
	rReq2.Header.Set(SessionTokenHeader, "tok-ep-1")
	rReq2.Header.Set("Authorization", "Bearer world-secret:github-ro")
	rReq2.Header.Set("Content-Type", "application/json")
	rw2 := httptest.NewRecorder()
	replayProxy.Handler().ServeHTTP(rw2, rReq2)
	if rw2.Code != http.StatusCreated || rw2.Body.String() != w2.Body.String() {
		t.Fatalf("replay POST = %d body=%s, want 201 %s", rw2.Code, rw2.Body.String(), w2.Body.String())
	}

	// Replay call 3 (302 redirect preserved verbatim).
	rReq3 := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/redirect", nil)
	rReq3.Header.Set(SessionTokenHeader, "tok-ep-1")
	rReq3.Header.Set(HandleHeader, "github-ro")
	rw3 := httptest.NewRecorder()
	replayProxy.Handler().ServeHTTP(rw3, rReq3)
	if rw3.Code != http.StatusFound || rw3.Header().Get("Location") != "https://evil.example/steal" {
		t.Fatalf("replay 302 = %d loc=%q", rw3.Code, rw3.Header().Get("Location"))
	}

	// Assert zero credential loads in replay mode.
	if replaySpy.loads.Load() != 0 {
		t.Fatalf("replay credential provider loads = %d, want 0", replaySpy.loads.Load())
	}

	// Assert replay records preserve RedactionCount, Replayed=true, and BudgetRemaining.
	rRecs := replayRec.Records()
	if len(rRecs) != 3 {
		t.Fatalf("replay recorded %d entries, want 3", len(rRecs))
	}
	if !rRecs[0].Replayed || rRecs[0].RedactionCount != 2 || rRecs[0].BudgetRemaining != 4 || rRecs[0].Handle != "github-ro" {
		t.Fatalf("unexpected replay record[0]: %+v", rRecs[0])
	}
	if !rRecs[1].Replayed || rRecs[1].BudgetRemaining != 3 {
		t.Fatalf("unexpected replay record[1]: %+v", rRecs[1])
	}
	if !rRecs[2].Replayed || rRecs[2].BudgetRemaining != 2 || rRecs[2].StatusCode != http.StatusFound {
		t.Fatalf("unexpected replay record[2]: %+v", rRecs[2])
	}

	// Divergent requests MUST fail loudly with replay_fixture_miss (HTTP 502).
	divergences := []struct {
		name string
		req  func() *http.Request
	}{
		{"different query", func() *http.Request {
			r := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/ailang-world?page=2", nil)
			r.Header.Set("Accept", "application/json")
			return r
		}},
		{"different header", func() *http.Request {
			r := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/ailang-world?page=1", nil)
			r.Header.Set("Accept", "text/plain")
			return r
		}},
		{"different body", func() *http.Request {
			r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/ailang-world/issues", strings.NewReader(`{"title":"diverged"}`))
			r.Header.Set("Content-Type", "application/json")
			return r
		}},
	}
	for _, tc := range divergences {
		t.Run("divergence/"+tc.name, func(t *testing.T) {
			// Fresh replay proxy with budget so each divergence reaches Lookup.
			dp, err := New(Config{
				EpisodeID:     "ep-div",
				SessionToken:  "tok-ep-1",
				Mode:          ModeReplay,
				ReplayRecords: loaded,
				Grants: []Grant{{
					Handle:       "github-ro",
					Hosts:        []string{"api.github.com"},
					Methods:      []string{"GET", "POST"},
					PathPrefixes: []string{"/repos/sunholo-data/"},
					Budget:       2,
				}},
				Recorder: &MemoryRecorder{},
			})
			if err != nil {
				t.Fatal(err)
			}
			req := tc.req()
			req.Header.Set(SessionTokenHeader, "tok-ep-1")
			req.Header.Set(HandleHeader, "github-ro")
			rw := httptest.NewRecorder()
			dp.Handler().ServeHTTP(rw, req)
			if rw.Code != http.StatusBadGateway {
				t.Fatalf("%s: status = %d, want 502; body=%s", tc.name, rw.Code, rw.Body.String())
			}
			var payload map[string]string
			if err := json.Unmarshal(rw.Body.Bytes(), &payload); err != nil || payload["error"] != ErrReplayFixtureMiss {
				t.Fatalf("%s: body = %s, want error=%s", tc.name, rw.Body.String(), ErrReplayFixtureMiss)
			}
		})
	}
}

func TestReplaySequentialResponsesAndExhaustion(t *testing.T) {
	hdrs := canonicalRequestHeaders(http.Header{"Accept": {"application/json"}}, "gh", nil)
	digest := computeRequestDigest(http.MethodGet, "api.github.com", "/repos/sunholo-data/x", "", hdrs, nil)
	b1 := []byte(`{"step":1}`)
	b2 := []byte(`{"step":2}`)
	fixtures := []EffectRecord{
		{
			Schema:         RecordSchema,
			Effect:         EffectNetProxy,
			Handle:         "gh",
			Host:           "api.github.com",
			Method:         http.MethodGet,
			Path:           "/repos/sunholo-data/x",
			StatusCode:     200,
			RequestDigest:  digest,
			ResponseDigest: sha256Digest(b1),
			ResponseBody:   b1,
		},
		{
			Schema:         RecordSchema,
			Effect:         EffectNetProxy,
			Handle:         "gh",
			Host:           "api.github.com",
			Method:         http.MethodGet,
			Path:           "/repos/sunholo-data/x",
			StatusCode:     200,
			RequestDigest:  digest,
			ResponseDigest: sha256Digest(b2),
			ResponseBody:   b2,
		},
	}

	p, err := New(Config{
		Mode:          ModeReplay,
		ReplayRecords: fixtures,
		Grants: []Grant{{
			Handle:       "gh",
			Hosts:        []string{"api.github.com"},
			Methods:      []string{"GET"},
			PathPrefixes: []string{"/repos/sunholo-data/"},
			Budget:       5,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	call := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/proxy/api.github.com/repos/sunholo-data/x", nil)
		req.Header.Set(HandleHeader, "gh")
		req.Header.Set("Accept", "application/json")
		w := httptest.NewRecorder()
		p.Handler().ServeHTTP(w, req)
		return w
	}

	if w := call(); w.Code != 200 || w.Body.String() != `{"step":1}` {
		t.Fatalf("call 1: %d %s", w.Code, w.Body.String())
	}
	if w := call(); w.Code != 200 || w.Body.String() != `{"step":2}` {
		t.Fatalf("call 2: %d %s", w.Code, w.Body.String())
	}
	if w := call(); w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), ErrReplayFixtureExhaust) {
		t.Fatalf("call 3 should fail exhausted: %d %s", w.Code, w.Body.String())
	}
}

func TestReplayStoreIntegrityAndModeValidation(t *testing.T) {
	body := []byte(`{"ok":true}`)
	valid := EffectRecord{
		Schema:         RecordSchema,
		Effect:         EffectNetProxy,
		Handle:         "gh",
		Host:           "api.github.com",
		Method:         http.MethodGet,
		Path:           "/repos/a",
		StatusCode:     200,
		RequestDigest:  "sha256:" + strings.Repeat("a", 64),
		ResponseDigest: sha256Digest(body),
		ResponseBody:   body,
	}

	// Bad proxy mode refused.
	if _, err := New(Config{
		Mode:   "record",
		Grants: []Grant{{Handle: "gh", Hosts: []string{"api.github.com"}, Methods: []string{"GET"}, PathPrefixes: []string{"/"}, Budget: 1}},
	}); err == nil {
		t.Fatal("New accepted invalid mode")
	}

	// Tampered fixtures refused.
	cases := []struct {
		name   string
		mutate func(*EffectRecord)
	}{
		{"wrong schema", func(r *EffectRecord) { r.Schema = "world/other/v1" }},
		{"Secret.Read effect", func(r *EffectRecord) { r.Effect = "Secret.Read" }},
		{"missing request digest", func(r *EffectRecord) { r.RequestDigest = "" }},
		{"bad request digest", func(r *EffectRecord) { r.RequestDigest = "sha256:short" }},
		{"tampered body", func(r *EffectRecord) { r.ResponseBody = []byte(`{"ok":false}`) }},
		{"invalid status", func(r *EffectRecord) { r.StatusCode = 99 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := valid
			tc.mutate(&rec)
			if _, err := NewReplayStore([]EffectRecord{rec}); err == nil {
				t.Fatalf("NewReplayStore accepted invalid record (%s)", tc.name)
			}
		})
	}

	// Symlink JSONL refused.
	dir := t.TempDir()
	realFile := filepath.Join(dir, "real.jsonl")
	if err := os.WriteFile(realFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.jsonl")
	if err := os.Symlink(realFile, link); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadRecordsJSONL(link, 0); err == nil {
		t.Fatal("LoadRecordsJSONL accepted symlink")
	}
}

func TestValidateAuditRecordAndRedactionBadge(t *testing.T) {
	okRec := EffectRecord{
		Schema:          RecordSchema,
		Effect:          EffectNetProxy,
		Handle:          "github-ro",
		Host:            "api.github.com",
		Method:          "GET",
		Path:            "/repos/sunholo-data/ailang-world",
		StatusCode:      200,
		BudgetRemaining: 4,
		RedactionCount:  0,
	}
	if got := ValidateAuditRecord(okRec); got != "allow" {
		t.Fatalf("ValidateAuditRecord(valid) = %q, want allow", got)
	}
	if got := AuditRedactionBadge(okRec); got != "clean" {
		t.Fatalf("AuditRedactionBadge(0) = %q, want clean", got)
	}
	okRec.RedactionCount = 3
	if got := AuditRedactionBadge(okRec); got != "redacted" {
		t.Fatalf("AuditRedactionBadge(3) = %q, want redacted", got)
	}

	bad := okRec
	bad.Effect = "Secret.Read"
	if got := ValidateAuditRecord(bad); got != "effect_denied" {
		t.Fatalf("ValidateAuditRecord(Secret.Read) = %q, want effect_denied", got)
	}
	bad = okRec
	bad.Host = "localhost"
	if got := ValidateAuditRecord(bad); got != "invalid_host" {
		t.Fatalf("ValidateAuditRecord(localhost) = %q, want invalid_host", got)
	}
	bad = okRec
	bad.RedactionCount = -1
	if got := ValidateAuditRecord(bad); got != "invalid_redaction_count" {
		t.Fatalf("ValidateAuditRecord(-1) = %q, want invalid_redaction_count", got)
	}
}
