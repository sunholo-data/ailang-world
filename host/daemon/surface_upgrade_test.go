package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

func TestUpgradeApprovalReceiptPreservesExactPayloadDigest(t *testing.T) {
	payload, err := json.Marshal(UpgradeApprovalPayload{
		Schema:     UpgradeApprovalPayloadSchema,
		FromSHA256: "sha256:aaaa",
		ToSHA256:   "sha256:bbbb",
		RepoCommit: "12345678",
		Pause:      false,
		CreatedAt:  100,
		ExpiresAt:  400,
	})
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(payload)
	digest := hex.EncodeToString(sum[:])
	rec := UpgradeApprovalReceipt{
		Schema:    UpgradeApprovalReceiptSchema,
		Payload:   payload,
		Digest:    digest,
		Challenge: strings.Repeat("b", 64),
		CreatedAt: 100,
		ExpiresAt: 400,
		WebAuthn:  json.RawMessage(`{"id":"cred"}`),
	}
	wire, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	var got UpgradeApprovalReceipt
	if err := json.Unmarshal(wire, &got); err != nil {
		t.Fatal(err)
	}
	gotSum := sha256.Sum256(got.Payload)
	if hex.EncodeToString(gotSum[:]) != got.Digest {
		t.Fatalf("receipt payload digest drifted after JSON round-trip")
	}
}

func TestUpgradeAdmitRefusalMatchesPolicyLaw(t *testing.T) {
	path := filepath.Join("..", "..", "design_docs", "sketches", "policylaw.ail")
	laws := sketchtest.Pick(t, sketchtest.Load(t, path, "sketches/policylaw"), "upgradeAdmitRefusal")
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"upgradeAdmitRefusal": func(tb testing.TB, a []any) any {
			return upgradeAdmitRefusal(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				int(sketchtest.Int(tb, a, 2)),
				sketchtest.Bool(tb, a, 3),
				sketchtest.Bool(tb, a, 4),
				sketchtest.Bool(tb, a, 5),
			)
		},
	}, 7)
	t.Logf("evaluated %d upgradeAdmitRefusal policy-law rows", n)
}

func TestSurfaceUpgradeStatusAndGuards(t *testing.T) {
	f := newOperatorHTTP(t, 0)
	resp := f.do(http.MethodGet, "/surface/upgrade-status.json", nil, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("GET /surface/upgrade-status.json = %d %s", resp.Code, resp.Body.String())
	}
	var st surfaceUpgradeStatus
	if err := json.Unmarshal(resp.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode upgrade status: %v", err)
	}
	if st.Schema != SurfaceUpgradeStatusSchema || st.State == "" {
		t.Fatalf("unexpected upgrade status: %+v", st)
	}

	// POST with bad action must return 400 BadRequest.
	bad := f.do(http.MethodPost, "/surface/upgrade", []byte(`{"v":1,"action":"nope"}`), nil)
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("POST bad action = %d %s, want 400", bad.Code, bad.Body.String())
	}
	// POST confirm with unknown challenge must return 409 Conflict.
	unknown := f.do(http.MethodPost, "/surface/upgrade", []byte(`{"v":1,"action":"confirm","challenge":"`+strings.Repeat("a", 64)+`","webauthn":{"id":"x"}}`), nil)
	if unknown.Code != http.StatusConflict {
		t.Fatalf("POST unknown challenge = %d %s, want 409", unknown.Code, unknown.Body.String())
	}
	// POST with Authorization header must be refused 403 Forbidden.
	withAuth := f.do(http.MethodPost, "/surface/upgrade", []byte(`{"v":1,"action":"prepare"}`), func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer secret")
	})
	if withAuth.Code != http.StatusForbidden {
		t.Fatalf("POST with Authorization = %d %s, want 403", withAuth.Code, withAuth.Body.String())
	}
}

func TestExtractConnectorItemsUnwrapsMCPFormats(t *testing.T) {
	mcpArray := json.RawMessage(`{"content":[{"type":"text","text":"[{\"number\":12,\"title\":\"Fix bug\",\"state\":\"open\"}]"}]}`)
	items := extractConnectorItems(mcpArray, "")
	if len(items) != 1 {
		t.Fatalf("expected 1 unwrapped item, got %d (%v)", len(items), items)
	}
	mcpObj := json.RawMessage(`{"content":[{"type":"text","text":"{\"issues\":[{\"id\":\"S-1\",\"title\":\"Panic\"}]}"}]}`)
	items2 := extractConnectorItems(mcpObj, "")
	if len(items2) != 1 {
		t.Fatalf("expected 1 unwrapped issue, got %d (%v)", len(items2), items2)
	}
}

func TestAppAILSearchDirsIncludesAppsDirAndPresetRepo(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	appsDir := filepath.Join(home, "custom-apps")
	repoDir := filepath.Join(home, "world-repo")
	if err := os.MkdirAll(filepath.Join(repoDir, "apps", "github"), 0o755); err != nil {
		t.Fatal(err)
	}
	presetsDir := filepath.Join(home, ".ailang-world", "presets")
	if err := os.MkdirAll(presetsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	presetJSON := `{"schema":"world/preset/v1","name":"ailang-world","repo":` + jsonQuote(repoDir) + `,"remote":"origin","base":"dev","agent":"agy","ttl_s":3600,"grants":[]}`
	if err := os.WriteFile(filepath.Join(presetsDir, "ailang-world.json"), []byte(presetJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &Daemon{appsDir: appsDir, presetsDir: presetsDir}
	dirs := d.appAILSearchDirs()
	if len(dirs) < 2 || dirs[0] != appsDir || dirs[1] != filepath.Join(repoDir, "apps") {
		t.Fatalf("appAILSearchDirs = %v, want [%s, %s]", dirs, appsDir, filepath.Join(repoDir, "apps"))
	}
	_ = context.Background()
}

func jsonQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
