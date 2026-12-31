package githubapp

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func generateTestRSAKey(t *testing.T) (*rsa.PrivateKey, []byte, []byte) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	pkcs1 := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	})
	der8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal PKCS8: %v", err)
	}
	pkcs8 := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: der8,
	})
	return key, pkcs1, pkcs8
}

func TestParseGitHubRemote(t *testing.T) {
	cases := []struct {
		raw       string
		wantOwner string
		wantRepo  string
		wantOK    bool
	}{
		{"https://github.com/sunholo-data/ailang-world.git", "sunholo-data", "ailang-world", true},
		{"https://github.com/MarkEdmondson1234/TwilightGame", "MarkEdmondson1234", "TwilightGame", true},
		{"git@github.com:sunholo-voight-kampff/motoko_agent.git", "sunholo-voight-kampff", "motoko_agent", true},
		{"ssh://git@github.com/sunholo-data/stapledons-godot.git", "sunholo-data", "stapledons-godot", true},
		{"http://github.com/sunholo-data/ailang-world.git", "", "", false},
		{"https://gitlab.com/sunholo-data/ailang-world.git", "", "", false},
		{"https://github.com/sunholo-data/ailang-world/extra", "", "", false},
		{"https://github.com/sunholo-data/../evil", "", "", false},
		{"/tmp/local-bare-repo.git", "", "", false},
		{"", "", "", false},
	}
	for _, tc := range cases {
		owner, repo, ok := ParseGitHubRemote(tc.raw)
		if ok != tc.wantOK || owner != tc.wantOwner || repo != tc.wantRepo {
			t.Errorf("ParseGitHubRemote(%q) = (%q, %q, %v), want (%q, %q, %v)",
				tc.raw, owner, repo, ok, tc.wantOwner, tc.wantRepo, tc.wantOK)
		}
	}
}

func TestParseRSAPrivateKeyPEMAndJWT(t *testing.T) {
	key, pkcs1, pkcs8 := generateTestRSAKey(t)
	singleLine := []byte(strings.Join(strings.Fields(string(pkcs1)), " "))
	for name, raw := range map[string][]byte{"pkcs1": pkcs1, "pkcs8": pkcs8, "single_line": singleLine} {
		parsed, err := ParseRSAPrivateKeyPEM(raw)
		if err != nil {
			t.Fatalf("ParseRSAPrivateKeyPEM(%s): %v", name, err)
		}
		if parsed.N.Cmp(key.N) != 0 {
			t.Fatalf("ParseRSAPrivateKeyPEM(%s): modulus mismatch", name)
		}
	}

	now := time.Date(2026, 12, 31, 22, 0, 0, 0, time.UTC)
	tok, err := SignAppJWT("987654", key, now)
	if err != nil {
		t.Fatalf("SignAppJWT: %v", err)
	}
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		t.Fatalf("JWT parts = %d, want 3", len(parts))
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatalf("decode signature: %v", err)
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, digest[:], sig); err != nil {
		t.Fatalf("RS256 signature verification failed: %v", err)
	}
	claimsRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode claims: %v", err)
	}
	var claims struct {
		Iss string `json:"iss"`
		Iat int64  `json:"iat"`
		Exp int64  `json:"exp"`
	}
	if err := json.Unmarshal(claimsRaw, &claims); err != nil {
		t.Fatalf("unmarshal claims: %v", err)
	}
	if claims.Iss != "987654" || claims.Iat != now.Add(-60*time.Second).Unix() || claims.Exp != now.Add(9*time.Minute).Unix() {
		t.Fatalf("unexpected JWT claims: %+v", claims)
	}
}

func TestLoadConfigRejectsWorldReadableKey(t *testing.T) {
	_, pkcs1, _ := generateTestRSAKey(t)
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "app.pem")
	if err := os.WriteFile(keyPath, pkcs1, 0o644); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(dir, "github-app.json")
	cfgBytes, _ := json.Marshal(Config{
		Schema:         Schema,
		AppID:          "12345",
		PrivateKeyPath: keyPath,
	})
	if err := os.WriteFile(cfgPath, cfgBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LoadConfig(cfgPath); err == nil || !strings.Contains(err.Error(), "too open") {
		t.Fatalf("LoadConfig with 0644 key = %v, want too-open error", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestTokenForRepoMintsSingleRepoScopedTokenAndCaches(t *testing.T) {
	_, pkcs1, _ := generateTestRSAKey(t)
	var lookupCalls atomic.Int32
	var mintCalls atomic.Int32
	var lastPerms map[string]string
	var lastRepos []string

	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			return jsonResponse(http.StatusUnauthorized, `{"message":"unauthorized"}`), nil
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/repos/MarkEdmondson1234/TwilightGame/installation":
			lookupCalls.Add(1)
			return jsonResponse(http.StatusOK, `{"id":777001,"permissions":{"contents":"write","pull_requests":"write","checks":"read","metadata":"read"}}`), nil

		case r.Method == http.MethodGet && r.URL.Path == "/repos/sunholo-data/stapledons-godot/installation":
			lookupCalls.Add(1)
			return jsonResponse(http.StatusOK, `{"id":777001,"permissions":{"contents":"write","pull_requests":"write","metadata":"read"}}`), nil

		case r.Method == http.MethodGet && r.URL.Path == "/repos/sunholo-data/uninstalled-repo/installation":
			lookupCalls.Add(1)
			return jsonResponse(http.StatusNotFound, `{"message":"Not Found"}`), nil

		case r.Method == http.MethodPost && r.URL.Path == "/app/installations/777001/access_tokens":
			mintCalls.Add(1)
			var body struct {
				Repositories []string          `json:"repositories"`
				Permissions  map[string]string `json:"permissions"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode mint request: %v", err)
				return jsonResponse(http.StatusBadRequest, `{"message":"bad request"}`), nil
			}
			lastRepos = body.Repositories
			lastPerms = body.Permissions
			exp := time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC).Format(time.RFC3339)
			return jsonResponse(http.StatusCreated, `{"token":"ghs_single_repo_tok","expires_at":"`+exp+`"}`), nil

		default:
			return jsonResponse(http.StatusNotFound, `{"message":"not found"}`), nil
		}
	})

	dir := t.TempDir()
	keyPath := filepath.Join(dir, "app.pem")
	if err := os.WriteFile(keyPath, pkcs1, 0o600); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(dir, "github-app.json")
	writeCfg := func(fallback *bool) {
		cfgBytes, _ := json.Marshal(Config{
			Schema:              Schema,
			AppID:               "424242",
			PrivateKeyPath:      keyPath,
			APIBaseURL:          "https://api.github.test",
			FallbackToAmbientGH: fallback,
		})
		if err := os.WriteFile(cfgPath, cfgBytes, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeCfg(nil)

	client := NewClient(cfgPath)
	client.httpClient = &http.Client{Transport: transport}
	now := time.Date(2026, 12, 31, 22, 10, 0, 0, time.UTC)
	client.now = func() time.Time { return now }

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. Write token mints single-repo scoped installation token.
	tok, ok, err := client.TokenForRepo(ctx, "MarkEdmondson1234", "TwilightGame", true)
	if err != nil || !ok || tok != "ghs_single_repo_tok" {
		t.Fatalf("TokenForRepo(write) = (%q, %v, %v), want ghs_single_repo_tok", tok, ok, err)
	}
	if len(lastRepos) != 1 || lastRepos[0] != "TwilightGame" {
		t.Fatalf("mint repositories = %v, want [TwilightGame]", lastRepos)
	}
	if lastPerms["contents"] != "write" || lastPerms["pull_requests"] != "write" || lastPerms["checks"] != "read" {
		t.Fatalf("mint write permissions = %v", lastPerms)
	}

	// 2. Second call hits cache with zero extra HTTP requests.
	tok2, ok2, err2 := client.TokenForRepo(ctx, "MarkEdmondson1234", "TwilightGame", true)
	if err2 != nil || !ok2 || tok2 != tok {
		t.Fatalf("cached TokenForRepo = (%q, %v, %v)", tok2, ok2, err2)
	}
	if lookupCalls.Load() != 1 || mintCalls.Load() != 1 {
		t.Fatalf("expected 1 lookup & 1 mint call, got %d & %d", lookupCalls.Load(), mintCalls.Load())
	}

	// 3. Read-only token reuses installation cache and requests read-only scopes.
	_, ok3, err3 := client.TokenForRepo(ctx, "MarkEdmondson1234", "TwilightGame", false)
	if err3 != nil || !ok3 {
		t.Fatalf("TokenForRepo(read) = (%v, %v)", ok3, err3)
	}
	if lookupCalls.Load() != 1 || mintCalls.Load() != 2 {
		t.Fatalf("expected cached lookup (1) & second mint (2), got %d & %d", lookupCalls.Load(), mintCalls.Load())
	}
	if lastPerms["contents"] != "read" || lastPerms["pull_requests"] != "read" {
		t.Fatalf("mint read permissions = %v", lastPerms)
	}

	// 3b. Repo whose installation lacks checks:read omits checks so GitHub does not 422.
	_, okNoChecks, errNoChecks := client.TokenForRepo(ctx, "sunholo-data", "stapledons-godot", true)
	if errNoChecks != nil || !okNoChecks {
		t.Fatalf("TokenForRepo(no checks perm) = (%v, %v)", okNoChecks, errNoChecks)
	}
	if _, requestedChecks := lastPerms["checks"]; requestedChecks {
		t.Fatalf("must omit checks when installation lacks checks permission; got %v", lastPerms)
	}

	// 4. Uninstalled repo falls back cleanly by default.
	tok4, ok4, err4 := client.TokenForRepo(ctx, "sunholo-data", "uninstalled-repo", true)
	if err4 != nil || ok4 || tok4 != "" {
		t.Fatalf("uninstalled repo default fallback = (%q, %v, %v), want (\"\", false, nil)", tok4, ok4, err4)
	}

	// 5. With fallback_to_ambient_gh=false, uninstalled repo returns an error.
	f := false
	writeCfg(&f)
	// Bump mtime so lazy reload picks up the updated config immediately.
	future := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(cfgPath, future, future)
	_, ok5, err5 := client.TokenForRepo(ctx, "sunholo-data", "uninstalled-repo", true)
	if err5 == nil || ok5 || !strings.Contains(err5.Error(), "not installed") {
		t.Fatalf("uninstalled repo with fallback=false = (%v, %v), want not-installed error", ok5, err5)
	}
}

func TestEnvHelpersScrubAmbientTokens(t *testing.T) {
	base := []string{
		"PATH=/usr/bin",
		"GH_TOKEN=old_pat",
		"GITHUB_TOKEN=old_pat2",
		"GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=credential.helper",
		"GIT_CONFIG_VALUE_0=store",
	}
	gitEnv := GitEnvWithToken(base, "ghs_minted_123")
	joined := strings.Join(gitEnv, "\n")
	if strings.Contains(joined, "old_pat") {
		t.Fatalf("GitEnvWithToken leaked ambient token: %s", joined)
	}
	wantHeader := "GIT_CONFIG_VALUE_1=AUTHORIZATION: basic " + base64.StdEncoding.EncodeToString([]byte("x-access-token:ghs_minted_123"))
	if !strings.Contains(joined, wantHeader) || !strings.Contains(joined, "GIT_CONFIG_VALUE_0=") {
		t.Fatalf("GitEnvWithToken missing expected GIT_CONFIG_* entries:\n%s", joined)
	}

	ghEnv := GHEnvWithToken(base, "ghs_minted_123")
	joinedGH := strings.Join(ghEnv, "\n")
	if strings.Contains(joinedGH, "old_pat") || !strings.Contains(joinedGH, "GH_TOKEN=ghs_minted_123") {
		t.Fatalf("GHEnvWithToken unexpected env:\n%s", joinedGH)
	}
}
