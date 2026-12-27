package daemon

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/ailworker"
	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/store"
)

type allowDomainPrep struct {
	Domains   []string `json:"domains"`
	Digest    string   `json:"digest"`
	Challenge string   `json:"challenge"`
	ExpiresAt int64    `json:"expires_at"`
}

func newAllowDomainRig(t *testing.T) (approvalRig, string) {
	t.Helper()
	ailworker.SetDefaultBin("")
	a := newApprovalRig(t)
	a.enrolPasskey("mark", apPasskey, apOrigin)
	dir := t.TempDir()
	path := writeTestConnectorJSON(t, dir, "browser.connector.json", map[string]any{
		"schema": connector.SchemaV1, "name": "browser", "transport": connector.TransportStdio,
		"session_scoped": true, "allowed_domains": []string{"localhost"}, "command": []string{"/bin/cat"}, "timeout_ms": 5000,
		"tools": map[string]any{"browser_snapshot": map[string]any{"mode": connector.ModeRead}},
	})
	a.d.cfg.ConnectorsDir = dir
	a.d.connectors = newDaemonConnectors(dir, nil, nil)
	return a, path
}

func (a approvalRig) allowDomain(body map[string]any, hdr ...string) *httptest.ResponseRecorder {
	a.t.Helper()
	body["v"] = 1
	raw, _ := json.Marshal(body)
	return a.serve("POST", "/surface/apps/connectors/allow-domain", apLoopback, raw,
		append([]string{"Origin", apOrigin, "Sec-Fetch-Site", "same-origin", "Content-Type", "application/json"}, hdr...)...)
}

func (a approvalRig) prepareAllow(domain string, wildcard bool) allowDomainPrep {
	a.t.Helper()
	rec := a.allowDomain(map[string]any{"action": "prepare", "connector": "browser", "domain": domain, "wildcard": wildcard})
	var p allowDomainPrep
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &p) != nil {
		a.t.Fatalf("prepare %s: %d %s", domain, rec.Code, rec.Body)
	}
	return p
}

func (p allowDomainPrep) assertion(t *testing.T, pk *approvaltest.Passkey, n uint32) json.RawMessage {
	return assertionFor(t, pk, store.MintRequestRow{Digest: p.Digest, Challenge: p.Challenge, ExpiresAt: p.ExpiresAt}, n)
}

func fileDomains(t *testing.T, path string) []string {
	t.Helper()
	cfg, err := connector.LoadConfig(path, "")
	if err != nil {
		t.Fatal(err)
	}
	return cfg.AllowedDomains
}

func TestAllowDomainNeedsThePasskeyAndAppliesWithoutRestart(t *testing.T) {
	a, path := newAllowDomainRig(t)
	gw, err := connector.NewGateway(a.d.connectors.configs, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.d.connectors.gateways["running-session"] = gw

	p := a.prepareAllow("www.sunholo.com", true)
	if want := []string{"sunholo.com", "*.sunholo.com"}; !reflect.DeepEqual(p.Domains, want) {
		t.Fatalf("prepared %v, want %v", p.Domains, want)
	}
	if got := fileDomains(t, path); !reflect.DeepEqual(got, []string{"localhost"}) {
		t.Fatalf("prepare alone changed the file: %v", got)
	}
	confirm := map[string]any{"action": "confirm", "challenge": p.Challenge, "webauthn": p.assertion(t, apPasskey, 5)}
	if rec := a.allowDomain(confirm); rec.Code != 200 {
		t.Fatalf("confirm: %d %s", rec.Code, rec.Body)
	}
	want := []string{"localhost", "sunholo.com", "*.sunholo.com"}
	if got := fileDomains(t, path); !reflect.DeepEqual(got, want) {
		t.Fatalf("file allows %v, want %v", got, want)
	}
	if got := a.d.connectors.configs[0].AllowedDomains; !reflect.DeepEqual(got, want) {
		t.Fatalf("the running daemon allows %v, want %v", got, want)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("config mode = %v, %v; want 0600", info.Mode(), err)
	}
	// A challenge is used once.
	if rec := a.allowDomain(confirm); rec.Code != 409 {
		t.Fatalf("replay: %d %s, want 409", rec.Code, rec.Body)
	}
}

func TestAllowDomainRefusals(t *testing.T) {
	a, path := newAllowDomainRig(t)
	prep := func(domain string, wild bool) map[string]any {
		return map[string]any{"action": "prepare", "connector": "browser", "domain": domain, "wildcard": wild}
	}
	for _, c := range []struct {
		name string
		body map[string]any
		hdr  []string
		code int
	}{
		{"public suffix", prep("co.uk", true), nil, 400},
		{"metadata host", prep("169.254.169.254", false), nil, 400},
		{"already allowed", prep("localhost", false), nil, 409},
		{"unknown connector", map[string]any{"action": "prepare", "connector": "nope", "domain": "a.com"}, nil, 404},
		{"cross origin", prep("a.com", false), []string{"Origin", "http://evil.example"}, 403},
		{"cookie", prep("a.com", false), []string{"Cookie", "a=b"}, 403},
		{"never prepared", map[string]any{"action": "confirm", "challenge": strings.Repeat("ab", 32), "webauthn": json.RawMessage(`{}`)}, nil, 409},
	} {
		if rec := a.allowDomain(c.body, c.hdr...); rec.Code != c.code {
			t.Errorf("%s: %d %s, want %d", c.name, rec.Code, rec.Body, c.code)
		}
	}

	// Another Passkey, and a signature for a different prepared domain.
	p := a.prepareAllow("a.com", false)
	stranger := approvaltest.NewPasskey(approval.AlgEdDSA, 72)
	if rec := a.allowDomain(map[string]any{"action": "confirm", "challenge": p.Challenge, "webauthn": p.assertion(t, stranger, 5)}); rec.Code != 422 {
		t.Errorf("unenrolled passkey: %d %s, want 422", rec.Code, rec.Body)
	}
	p, other := a.prepareAllow("a.com", false), a.prepareAllow("b.com", false)
	if rec := a.allowDomain(map[string]any{"action": "confirm", "challenge": p.Challenge, "webauthn": other.assertion(t, apPasskey, 5)}); rec.Code != 422 || strings.Contains(rec.Body.String(), "counter") {
		t.Errorf("assertion for another domain: %d %s, want 422", rec.Code, rec.Body)
	}
	if got := fileDomains(t, path); !reflect.DeepEqual(got, []string{"localhost"}) {
		t.Fatalf("a refusal changed the file: %v", got)
	}

	// The file changed after the person reviewed it.
	p = a.prepareAllow("a.com", false)
	raw, _ := os.ReadFile(path)
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), "5000", "6000", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if rec := a.allowDomain(map[string]any{"action": "confirm", "challenge": p.Challenge, "webauthn": p.assertion(t, apPasskey, 5)}); rec.Code != 409 {
		t.Errorf("changed config: %d %s, want 409", rec.Code, rec.Body)
	}
}

// Connector files are re-read when they change; the verification record beside them is not one.
func TestConnectorReloadOnlyOnConnectorFiles(t *testing.T) {
	a, path := newAllowDomainRig(t)
	dir := filepath.Dir(path)
	if a.d.connectors.reloadIfChanged() {
		t.Fatal("reloaded with nothing changed")
	}
	if err := os.WriteFile(filepath.Join(dir, ".verify-state.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if a.d.connectors.reloadIfChanged() {
		t.Fatal("a verification record triggered a reload")
	}
	raw, _ := os.ReadFile(path)
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), `"localhost"`, `"localhost", "a.com"`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if !a.d.connectors.reloadIfChanged() || !reflect.DeepEqual(a.d.connectors.configs[0].AllowedDomains, []string{"localhost", "a.com"}) {
		t.Fatalf("an edited file was not applied: %v", a.d.connectors.configs[0].AllowedDomains)
	}
}

func TestBrowserCaptureKeepsOneImageAndTheText(t *testing.T) {
	got := mergeBrowserSnapshotAndScreenshot("https://a.com", `{"content":[{"type":"text","text":"tree"}]}`,
		`{"content":[{"type":"text","text":"saved"},{"type":"image","mimeType":"image/png","data":"iVBORw0KGgo="}]}`, nil)
	if n := strings.Count(got, "iVBORw0KGgo="); n != 1 {
		t.Errorf("the image appears %d times, want 1: %s", n, got)
	}
	if _, ext, ok := extractFirstMCPImageBytes(got); !ok || ext != ".png" {
		t.Errorf("no image extracted from %s", got)
	}
	preview := string(withoutMCPImageData([]byte(got)))
	if strings.Contains(preview, "iVBORw0KGgo=") || !strings.Contains(preview, "tree") {
		t.Errorf("preview = %s, want the text without the image", preview)
	}
	long := mergeBrowserSnapshotAndScreenshot("", `{"content":[{"type":"text","text":"`+strings.Repeat("é", maxAppRunPreviewBytes)+`"}]}`, "", nil)
	if p := withoutMCPImageData([]byte(long)); len(p) > maxAppRunPreviewBytes || !json.Valid(p) {
		t.Errorf("a long page's preview is %d bytes, valid JSON %v", len(p), json.Valid(p))
	}
}
