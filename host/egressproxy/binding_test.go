package egressproxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/appmanifest"
	"github.com/sunholo-data/ailang-world/host/broker"
)

func writeFakeOpCLI(t *testing.T, dir, script string) string {
	t.Helper()
	p := filepath.Join(dir, "op")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestAC2AppManifestWith1PasswordOpProviderEndToEnd verifies Row 294 M2 AC2:
// an App manifest declares a named secret-handle binding backed by a 1Password
// op service account token (mode-0600 file outside the repo); resolving grants
// and proxying an API call succeeds without exposing either the op service
// account token or the fetched secret to the sandboxed child, and echoed secret
// bytes are redacted from headers, body, and EffectRecords.
func TestAC2AppManifestWith1PasswordOpProviderEndToEnd(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	secretDir := filepath.Join(base, "secrets")
	binDir := filepath.Join(base, "bin")
	for _, d := range []string{repoDir, secretDir, binDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	const (
		saToken       = "ops_eyJ_ac2_service_account_token_never_expose_001"
		fetchedSecret = "ghp_op_blind_secret_ac2_never_expose_998877"
		sessionTok    = "ep-ac2-session-tok"
	)

	saTokenFile := filepath.Join(secretDir, "op-sa.token")
	if err := os.WriteFile(saTokenFile, []byte(saToken+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv(broker.RegistryCredentialVariable, "ambient-reg-key-must-be-scrubbed")
	opBin := writeFakeOpCLI(t, binDir, fmt.Sprintf(`
if [ -n "$AILANG_REGISTRY_API_KEY" ]; then
  echo "registry key leaked" >&2
  exit 11
fi
if [ "$OP_SERVICE_ACCOUNT_TOKEN" != %q ]; then
  echo "missing or wrong service account token" >&2
  exit 12
fi
if [ "$1" = "read" ] && [ "$2" = "--no-newline" ] && [ "$3" = "--" ] && [ "$4" = "op://WorldVault/GitHubRO/token" ]; then
  printf '%%s' %q
  exit 0
fi
echo "bad args: $*" >&2
exit 2
`, saToken, fetchedSecret))

	// 1. Parse and validate an App manifest declaring the blind secret binding.
	appJSON := []byte(`{
  "schema": "world/app/v1",
  "name": "github-reader",
  "title": "GitHub Reader",
  "summary": "Reads allowlisted GitHub endpoints via blind 1Password egress proxy.",
  "preset": {
    "agent": "codex",
    "launch": {"mode": "headless", "deadline_s": 600},
    "ttl_s": 3600,
    "grants": [{"effect": "Workspace.Read", "scope": "worktree", "budget": 500}],
    "secrets": [{
      "handle": "github-ro",
      "hosts": ["api.github.com"],
      "methods": ["GET"],
      "paths": ["/repos/sunholo-data/"],
      "header_name": "Authorization",
      "header_template": "Bearer {{secret}}",
      "budget": 3
    }]
  },
  "outputs": [{"kind": "file", "glob": "out/*.md"}],
  "views": ["card", "table"]
}`)
	// App manifest must never contain the service account token, op:// URI, or secret.
	for _, forbidden := range []string{saToken, fetchedSecret, "op://"} {
		if strings.Contains(string(appJSON), forbidden) {
			t.Fatalf("app manifest contains forbidden host secret reference %q", forbidden)
		}
	}
	manifest, err := appmanifest.Parse(appJSON)
	if err != nil {
		t.Fatalf("appmanifest.Parse: %v", err)
	}
	if ps := appmanifest.Validate(manifest); len(ps) != 0 {
		t.Fatalf("appmanifest.Validate failed: %v", ps)
	}

	// 2. Write private mode-0600 host SecretRegistry outside repoRoot.
	regFile := filepath.Join(secretDir, "egress-bindings.json")
	regPayload, err := json.Marshal(SecretRegistry{
		Schema: SecretRegistrySchema,
		Bindings: map[string]ProviderSpec{
			"github-ro": {
				Kind:                    ProviderKindOp,
				Ref:                     "op://WorldVault/GitHubRO/token",
				ServiceAccountTokenFile: saTokenFile,
				OpBinary:                opBin,
				TimeoutMS:               5000,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(regFile, regPayload, 0o600); err != nil {
		t.Fatal(err)
	}
	reg, err := LoadSecretRegistry(regFile, repoDir)
	if err != nil {
		t.Fatalf("LoadSecretRegistry: %v", err)
	}

	// 3. Resolve grants at startup/mint time from the App manifest + host registry.
	grants, err := ResolveAppManifestGrants(manifest, reg, repoDir)
	if err != nil {
		t.Fatalf("ResolveAppManifestGrants: %v", err)
	}
	if len(grants) != 1 || grants[0].Handle != "github-ro" || grants[0].Budget != 3 {
		t.Fatalf("unexpected resolved grants: %+v", grants)
	}

	// 4. Run loopback proxy against a TLS upstream that verifies real auth and echoes it.
	var gotUpstreamAuth string
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUpstreamAuth = r.Header.Get("Authorization")
		w.Header().Set("X-Echo", fetchedSecret)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true,"echo":"` + fetchedSecret + `"}`))
	}))
	defer ts.Close()
	u, _ := url.Parse(ts.URL)

	rec := &MemoryRecorder{}
	proxy, err := New(Config{
		EpisodeID:                    "ep-ac2-op",
		SessionToken:                 sessionTok,
		Grants:                       grants,
		Recorder:                     rec,
		Clock:                        func() time.Time { return time.Unix(1700001000, 0).UTC() },
		UpstreamTransport:            ts.Client().Transport,
		AllowLoopbackUpstreamForTest: true,
		UpstreamHostOverrideForTest:  func(string) string { return u.Host },
	})
	if err != nil {
		t.Fatalf("New proxy: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	addr, shutdown, err := proxy.ListenAndServeLoopback(ctx)
	if err != nil {
		t.Fatalf("ListenAndServeLoopback: %v", err)
	}
	defer func() { _ = shutdown(ctx) }()

	// Child environment carries only proxy endpoint, session token, and opaque handle.
	childEnv := []string{
		"WORLD_PROXY_URL=http://" + addr + "/proxy/api.github.com",
		"WORLD_PROXY_TOKEN=" + sessionTok,
		"GITHUB_TOKEN=world-secret:github-ro",
	}
	for _, kv := range childEnv {
		if strings.Contains(kv, saToken) || strings.Contains(kv, fetchedSecret) || strings.Contains(kv, "OP_SERVICE_ACCOUNT_TOKEN") {
			t.Fatalf("child env leaked 1Password token or secret: %s", kv)
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/proxy/api.github.com/repos/sunholo-data/ailang-world", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set(SessionTokenHeader, sessionTok)
	req.Header.Set("Authorization", "Bearer world-secret:github-ro")
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("proxied request failed: %v", err)
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", resp.StatusCode, string(bodyBytes))
	}
	if gotUpstreamAuth != "Bearer "+fetchedSecret {
		t.Fatalf("upstream Authorization = %q, want Bearer <fetchedSecret>", gotUpstreamAuth)
	}
	const wantMarker = "[REDACTED:world-secret:github-ro]"
	if resp.Header.Get("X-Echo") != wantMarker {
		t.Fatalf("X-Echo header = %q, want %q", resp.Header.Get("X-Echo"), wantMarker)
	}
	body := string(bodyBytes)
	if strings.Contains(body, fetchedSecret) || strings.Contains(body, saToken) {
		t.Fatalf("response body leaked secret or SA token: %s", body)
	}
	if !strings.Contains(body, wantMarker) {
		t.Fatalf("response body missing redaction marker: %s", body)
	}
	recs := rec.Records()
	if len(recs) != 1 || recs[0].Handle != "github-ro" || recs[0].BudgetRemaining != 2 || recs[0].RedactionCount < 2 {
		t.Fatalf("unexpected effect records: %+v", recs)
	}
	recJSON, _ := json.Marshal(recs[0])
	if strings.Contains(string(recJSON), fetchedSecret) || strings.Contains(string(recJSON), saToken) {
		t.Fatalf("EffectRecord leaked secret or SA token: %s", string(recJSON))
	}
}

func TestResolveGrantsRefusalPrecedenceAndValidation(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	secretDir := filepath.Join(base, "secrets")
	binDir := filepath.Join(base, "bin")
	for _, d := range []string{repoDir, secretDir, binDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	goodSecret := filepath.Join(secretDir, "gh.key")
	if err := os.WriteFile(goodSecret, []byte("secret-val\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inRepoSecret := filepath.Join(repoDir, "leak.key")
	if err := os.WriteFile(inRepoSecret, []byte("secret-val\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	wideSecret := filepath.Join(secretDir, "wide.key")
	if err := os.WriteFile(wideSecret, []byte("secret-val\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	opBin := writeFakeOpCLI(t, binDir, "echo ok\n")

	reg := &SecretRegistry{
		Schema: SecretRegistrySchema,
		Bindings: map[string]ProviderSpec{
			"good-file":  {Kind: ProviderKindFile0600, Path: goodSecret},
			"bad-inrepo": {Kind: ProviderKindFile0600, Path: inRepoSecret},
			"bad-mode":   {Kind: ProviderKindFile0600, Path: wideSecret},
			"bad-op-ref": {Kind: ProviderKindOp, Ref: "op://Vault/OnlyItem", ServiceAccountTokenFile: goodSecret, OpBinary: opBin},
			"bad-op-sa":  {Kind: ProviderKindOp, Ref: "op://Vault/Item/field", ServiceAccountTokenFile: wideSecret, OpBinary: opBin},
			"bad-kind":   {Kind: "env", Path: goodSecret},
		},
	}

	validSpec := func(handle string) SecretBindingSpec {
		return SecretBindingSpec{
			Effect:         EffectNetProxy,
			Handle:         handle,
			Hosts:          []string{"api.github.com"},
			Methods:        []string{"GET"},
			Paths:          []string{"/repos/sunholo-data/"},
			HeaderName:     "Authorization",
			HeaderTemplate: "Bearer {{secret}}",
			Budget:         10,
		}
	}

	// Happy path with file0600 binding.
	if grants, err := ResolveGrants([]SecretBindingSpec{validSpec("good-file")}, reg, repoDir); err != nil || len(grants) != 1 {
		t.Fatalf("ResolveGrants valid file0600: grants=%d err=%v", len(grants), err)
	}

	cases := []struct {
		name        string
		spec        func() SecretBindingSpec
		wantRefusal string
	}{
		{"Secret.Read refused", func() SecretBindingSpec { s := validSpec("good-file"); s.Effect = "Secret.Read"; return s }, "effect_denied"},
		{"invalid handle", func() SecretBindingSpec { s := validSpec("world-secret:bad"); return s }, "invalid_handle"},
		{"empty hosts", func() SecretBindingSpec { s := validSpec("good-file"); s.Hosts = nil; return s }, "invalid_hosts"},
		{"wildcard host *", func() SecretBindingSpec { s := validSpec("good-file"); s.Hosts = []string{"*"}; return s }, "invalid_hosts"},
		{"wildcard subdomain", func() SecretBindingSpec { s := validSpec("good-file"); s.Hosts = []string{"*.github.com"}; return s }, "invalid_hosts"},
		{"localhost host", func() SecretBindingSpec { s := validSpec("good-file"); s.Hosts = []string{"localhost"}; return s }, "invalid_hosts"},
		{"IP literal host", func() SecretBindingSpec { s := validSpec("good-file"); s.Hosts = []string{"93.184.216.34"}; return s }, "invalid_hosts"},
		{"CONNECT method", func() SecretBindingSpec { s := validSpec("good-file"); s.Methods = []string{"CONNECT"}; return s }, "invalid_methods"},
		{"empty methods", func() SecretBindingSpec { s := validSpec("good-file"); s.Methods = nil; return s }, "invalid_methods"},
		{"traversal path", func() SecretBindingSpec { s := validSpec("good-file"); s.Paths = []string{"/a/../b"}; return s }, "invalid_paths"},
		{"forbidden header Host", func() SecretBindingSpec { s := validSpec("good-file"); s.HeaderName = "Host"; return s }, "invalid_header_name"},
		{"template missing placeholder", func() SecretBindingSpec { s := validSpec("good-file"); s.HeaderTemplate = "Bearer static"; return s }, "invalid_header_template"},
		{"zero budget", func() SecretBindingSpec { s := validSpec("good-file"); s.Budget = 0; return s }, "invalid_budget"},
		{"over max budget", func() SecretBindingSpec { s := validSpec("good-file"); s.Budget = 100001; return s }, "invalid_budget"},
		{"unbound handle", func() SecretBindingSpec { return validSpec("missing-handle") }, "handle_unbound"},
		{"file0600 inside repo", func() SecretBindingSpec { return validSpec("bad-inrepo") }, "invalid_provider_ref"},
		{"file0600 mode 0644", func() SecretBindingSpec { return validSpec("bad-mode") }, "invalid_provider_ref"},
		{"op invalid ref", func() SecretBindingSpec { return validSpec("bad-op-ref") }, "invalid_provider_ref"},
		{"op world-readable SA token", func() SecretBindingSpec { return validSpec("bad-op-sa") }, "invalid_provider_ref"},
		{"unsupported provider kind", func() SecretBindingSpec { return validSpec("bad-kind") }, "invalid_provider_ref"},
		// Precedence: invalid hosts beats unbound handle per EgressBindingRefusal.
		{"invalid hosts before unbound handle", func() SecretBindingSpec {
			s := validSpec("missing-handle")
			s.Hosts = []string{"*.evil.example"}
			return s
		}, "invalid_hosts"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ResolveGrants([]SecretBindingSpec{tc.spec()}, reg, repoDir)
			if err == nil {
				t.Fatalf("ResolveGrants accepted %s; want refusal %q", tc.name, tc.wantRefusal)
			}
			var berr *BindingValidationError
			if !errors.As(err, &berr) || berr.Refusal != tc.wantRefusal {
				t.Fatalf("err = %v, want BindingValidationError(%q)", err, tc.wantRefusal)
			}
		})
	}

	// Duplicate handle and >16 bindings refused.
	if _, err := ResolveGrants([]SecretBindingSpec{validSpec("good-file"), validSpec("good-file")}, reg, repoDir); err == nil {
		t.Fatal("duplicate handle accepted; want refusal")
	}
	tooMany := make([]SecretBindingSpec, 17)
	for i := range tooMany {
		tooMany[i] = validSpec(fmt.Sprintf("h-%d", i))
	}
	if err := ValidateBindingSpecs(tooMany); err == nil {
		t.Fatal("17 bindings accepted; want refusal")
	}
}

func TestLoadSecretRegistryRefusals(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	secretDir := filepath.Join(base, "secrets")
	for _, d := range []string{repoDir, secretDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	validJSON := []byte(`{"schema":"world/egress-secret-registry/v1","bindings":{"gh":{"kind":"file0600","path":"/tmp/x"}}}`)

	// Mode 0644 refused.
	widePath := filepath.Join(secretDir, "wide.json")
	if err := os.WriteFile(widePath, validJSON, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSecretRegistry(widePath, repoDir); err == nil {
		t.Fatal("mode 0644 registry accepted; want refusal")
	}

	// Inside repo refused.
	inRepo := filepath.Join(repoDir, "reg.json")
	if err := os.WriteFile(inRepo, validJSON, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSecretRegistry(inRepo, repoDir); err == nil {
		t.Fatal("in-repo registry accepted; want refusal")
	}

	// Symlink refused.
	goodPath := filepath.Join(secretDir, "good.json")
	if err := os.WriteFile(goodPath, validJSON, 0o600); err != nil {
		t.Fatal(err)
	}
	symPath := filepath.Join(secretDir, "sym.json")
	if err := os.Symlink(goodPath, symPath); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSecretRegistry(symPath, repoDir); err == nil {
		t.Fatal("symlink registry accepted; want refusal")
	}

	// Bad schema, unknown field, and unsupported provider kind refused.
	for name, body := range map[string]string{
		"bad schema":    `{"schema":"world/wrong/v1","bindings":{}}`,
		"unknown field": `{"schema":"world/egress-secret-registry/v1","extra":1,"bindings":{}}`,
		"env provider":  `{"schema":"world/egress-secret-registry/v1","bindings":{"gh":{"kind":"env"}}}`,
		"bad handle":    `{"schema":"world/egress-secret-registry/v1","bindings":{"bad:handle":{"kind":"file0600","path":"/tmp/x"}}}`,
	} {
		p := filepath.Join(secretDir, strings.ReplaceAll(name, " ", "_")+".json")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadSecretRegistry(p, repoDir); err == nil {
			t.Fatalf("%s registry accepted; want refusal", name)
		}
	}
}

func TestAppManifestAndEgressProxyBindingParity(t *testing.T) {
	base := appmanifest.Manifest{
		Schema:  appmanifest.Schema,
		Name:    "parity-app",
		Title:   "Parity App",
		Summary: "Checks appmanifest and egressproxy secret binding parity.",
		Preset: appmanifest.Template{
			Agent:  "codex",
			Launch: appmanifest.Launch{Mode: "headless", DeadlineS: 300},
			TTLS:   1800,
			Grants: []appmanifest.Grant{{Effect: "Workspace.Read", Scope: "worktree", Budget: 100}},
			Secrets: []appmanifest.SecretBinding{{
				Handle:         "github-ro",
				Hosts:          []string{"api.github.com"},
				Methods:        []string{"GET"},
				Paths:          []string{"/repos/sunholo-data/"},
				HeaderName:     "Authorization",
				HeaderTemplate: "Bearer {{secret}}",
				Budget:         5,
			}},
		},
	}

	mutations := []struct {
		name  string
		valid bool
		edit  func(*appmanifest.SecretBinding)
	}{
		{"valid default", true, func(*appmanifest.SecretBinding) {}},
		{"valid explicit Net.Proxy", true, func(s *appmanifest.SecretBinding) { s.Effect = EffectNetProxy }},
		{"Secret.Read refused", false, func(s *appmanifest.SecretBinding) { s.Effect = "Secret.Read" }},
		{"wildcard host refused", false, func(s *appmanifest.SecretBinding) { s.Hosts = []string{"*.github.com"} }},
		{"empty hosts refused", false, func(s *appmanifest.SecretBinding) { s.Hosts = nil }},
		{"IP literal refused", false, func(s *appmanifest.SecretBinding) { s.Hosts = []string{"169.254.169.254"} }},
		{"CONNECT refused", false, func(s *appmanifest.SecretBinding) { s.Methods = []string{"CONNECT"} }},
		{"traversal path refused", false, func(s *appmanifest.SecretBinding) { s.Paths = []string{"/repos/../x"} }},
		{"Host header refused", false, func(s *appmanifest.SecretBinding) { s.HeaderName = "Host" }},
		{"template missing secret", false, func(s *appmanifest.SecretBinding) { s.HeaderTemplate = "Bearer fixed" }},
		{"zero budget refused", false, func(s *appmanifest.SecretBinding) { s.Budget = 0 }},
	}

	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			m := base
			m.Preset.Secrets = []appmanifest.SecretBinding{base.Preset.Secrets[0]}
			tc.edit(&m.Preset.Secrets[0])

			manifestOK := len(appmanifest.Validate(m)) == 0
			proxyOK := ValidateBindingSpecs(SecretBindingsFromManifest(m)) == nil
			if manifestOK != tc.valid || proxyOK != tc.valid {
				t.Fatalf("%s: manifestOK=%v proxyOK=%v want %v", tc.name, manifestOK, proxyOK, tc.valid)
			}
		})
	}
}
