package connector

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type panicTransport struct{}

func (panicTransport) RoundTrip(*http.Request) (*http.Response, error) {
	panic("network transport must never be dialed in offline replay mode")
}

func TestGatewayOfflineReplayZeroUpstreamAndZeroSecrets(t *testing.T) {
	// Connector declares a nonexistent secret file and a transport that panics
	// if dialed — proving offline replay touches neither secrets nor network.
	cfgJSON := []byte(`{
		"schema": "world/connector/v1",
		"name": "github-read",
		"transport": "http",
		"url": "https://api.example.invalid/mcp",
		"secrets": {
			"GITHUB_TOKEN": {
				"provider": "file0600",
				"path": "/nonexistent/offline-replay-secret.token"
			}
		},
		"tools": {
			"list_issues": {
				"mode": "read",
				"pin_args": {
					"owner": "${episode.repo_owner}",
					"repo": "${episode.repo_name}"
				}
			}
		}
	}`)
	cfg, err := ParseConfig(cfgJSON)
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}

	epCtx := EpisodeContext{
		EpisodeID: "ep-replay-1",
		RepoOwner: "sunholo-data",
		RepoName:  "ailang-world",
	}

	// Record a live-equivalent provenance entry (already redacted).
	liveRec := &CallRecord{
		Connector:       cfg.Name,
		ConnectorDigest: cfg.Digest,
		Tool:            "list_issues",
		Mode:            ModeRead,
		EffectiveArgs: map[string]any{
			"owner": "sunholo-data",
			"repo":  "ailang-world",
			"state": "open",
		},
		RequestSHA256:  sha256TextDigest(`{"owner":"sunholo-data","repo":"ailang-world","state":"open"}`),
		Response:       `{"issues":[{"number":42,"title":"Recorded offline issue","token":"[REDACTED]"}]}`,
		ResponseSHA256: sha256TextDigest(`{"issues":[{"number":42,"title":"Recorded offline issue","token":"[REDACTED]"}]}`),
		Truth:          TruthClaimed,
		DurationMS:     18,
	}
	prov := BuildProvenanceRecord(epCtx.EpisodeID, liveRec, 1735800000)
	if verdict := ValidateAuditRecord(prov); verdict != "allow" {
		t.Fatalf("ValidateAuditRecord = %q, want allow", verdict)
	}

	// Round-trip through a JSONL file on disk (matching sessions/<ep>.connectors.jsonl).
	line, err := EncodeProvenanceJSONL(prov)
	if err != nil {
		t.Fatalf("EncodeProvenanceJSONL: %v", err)
	}
	// Also append a refused record to verify NewReplayStore skips refusals cleanly.
	refused := BuildRefusedProvenanceRecord(epCtx.EpisodeID, cfg.Name, cfg.Digest, "delete_repo", ModeWrite, "", "tool not allowlisted", 1, 1735800001)
	refusedLine, err := EncodeProvenanceJSONL(refused)
	if err != nil {
		t.Fatalf("EncodeProvenanceJSONL(refused): %v", err)
	}
	jsonlPath := filepath.Join(t.TempDir(), "ep-replay-1.connectors.jsonl")
	if err := os.WriteFile(jsonlPath, append(line, refusedLine...), 0o600); err != nil {
		t.Fatal(err)
	}

	rs, err := LoadReplayStoreFile(jsonlPath)
	if err != nil {
		t.Fatalf("LoadReplayStoreFile: %v", err)
	}

	gw, err := NewReplayGateway([]*Config{cfg}, []Grant{{Scope: "connector:github-read:read", Budget: 3}}, rs)
	if err != nil {
		t.Fatalf("NewReplayGateway: %v", err)
	}
	gw.SetHTTPTransport(panicTransport{})

	ctx := context.Background()
	got, err := gw.Call(ctx, epCtx, "github-read", "list_issues", map[string]any{"state": "open"})
	if err != nil {
		t.Fatalf("offline replay Call failed: %v", err)
	}
	if !got.Replayed {
		t.Fatal("expected Replayed=true on offline replay CallRecord")
	}
	if got.Truth != TruthClaimed {
		t.Fatalf("Truth = %q, want %q", got.Truth, TruthClaimed)
	}
	if got.Response != liveRec.Response {
		t.Fatalf("Response = %q, want %q", got.Response, liveRec.Response)
	}
	if got.ResponseSHA256 != liveRec.ResponseSHA256 {
		t.Fatalf("ResponseSHA256 = %q, want %q", got.ResponseSHA256, liveRec.ResponseSHA256)
	}

	// Single-response bucket replays idempotently within grant budget.
	got2, err := gw.Call(ctx, epCtx, "github-read", "list_issues", map[string]any{"state": "open"})
	if err != nil || !got2.Replayed || got2.Response != liveRec.Response {
		t.Fatalf("second idempotent replay failed: rec=%+v err=%v", got2, err)
	}

	// Policy gates (pin_args mismatch) still refuse in replay mode without debiting budget.
	if _, err := gw.Call(ctx, epCtx, "github-read", "list_issues", map[string]any{"owner": "evil-org"}); err == nil {
		t.Fatal("expected pin_args mismatch refusal in replay mode")
	}

	// Unrecorded arguments fail closed with ErrReplayFixtureMiss (never fall back to live).
	_, err = gw.Call(ctx, epCtx, "github-read", "list_issues", map[string]any{"state": "closed"})
	if !errors.Is(err, ErrReplayFixtureMiss) {
		t.Fatalf("unrecorded args err = %v, want ErrReplayFixtureMiss", err)
	}

	// Budget is now exhausted (2 hits + 1 miss = 3 calls); 4th call fails closed on budget.
	_, err = gw.Call(ctx, epCtx, "github-read", "list_issues", map[string]any{"state": "open"})
	if !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("4th call err = %v, want ErrBudgetExhausted", err)
	}
}

func TestReplayStoreMultiResponseFIFOAndExhaustion(t *testing.T) {
	cfgJSON := []byte(`{
		"schema": "world/connector/v1",
		"name": "svc",
		"transport": "stdio",
		"command": ["/nonexistent/binary"],
		"tools": {
			"ping": {"mode": "read"}
		}
	}`)
	cfg, err := ParseConfig(cfgJSON)
	if err != nil {
		t.Fatal(err)
	}
	reqHash := sha256TextDigest(`{}`)
	rec1 := ProvenanceRecord{
		Schema:          CallProvenanceSchema,
		Effect:          EffectMcpCall,
		Connector:       "svc",
		ConnectorDigest: cfg.Digest,
		Tool:            "ping",
		Mode:            ModeRead,
		RequestSHA256:   reqHash,
		Response:        `{"seq":1}`,
		ResponseSHA256:  sha256TextDigest(`{"seq":1}`),
		Truth:           TruthClaimed,
		Status:          "ok",
	}
	rec2 := rec1
	rec2.Response = `{"seq":2}`
	rec2.ResponseSHA256 = sha256TextDigest(`{"seq":2}`)

	rs, err := NewReplayStore([]ProvenanceRecord{rec1, rec2})
	if err != nil {
		t.Fatalf("NewReplayStore: %v", err)
	}
	gw, err := NewReplayGateway([]*Config{cfg}, []Grant{{Scope: "connector:svc:read", Budget: 5}}, rs)
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	r1, err := gw.Call(ctx, EpisodeContext{EpisodeID: "ep-fifo"}, "svc", "ping", nil)
	if err != nil || r1.Response != `{"seq":1}` || !r1.Replayed {
		t.Fatalf("first FIFO replay = (%+v, %v)", r1, err)
	}
	r2, err := gw.Call(ctx, EpisodeContext{EpisodeID: "ep-fifo"}, "svc", "ping", nil)
	if err != nil || r2.Response != `{"seq":2}` || !r2.Replayed {
		t.Fatalf("second FIFO replay = (%+v, %v)", r2, err)
	}
	_, err = gw.Call(ctx, EpisodeContext{EpisodeID: "ep-fifo"}, "svc", "ping", nil)
	if !errors.Is(err, ErrReplayFixtureExhausted) {
		t.Fatalf("third FIFO replay err = %v, want ErrReplayFixtureExhausted", err)
	}
}

func TestReplayStoreRejectsTamperedOrInvalidRecords(t *testing.T) {
	reqHash := sha256TextDigest(`{"q":"test"}`)
	respBody := `{"ok":true}`
	respHash := sha256TextDigest(respBody)
	valid := ProvenanceRecord{
		Schema:         CallProvenanceSchema,
		Effect:         EffectMcpCall,
		Connector:      "github-read",
		Tool:           "list_issues",
		Mode:           ModeRead,
		RequestSHA256:  reqHash,
		Response:       respBody,
		ResponseSHA256: respHash,
		Truth:          TruthClaimed,
		Status:         "ok",
	}

	cases := []struct {
		name   string
		mutate func(r *ProvenanceRecord)
		want   string
	}{
		{"wrong_schema", func(r *ProvenanceRecord) { r.Schema = "world/wrong/v1" }, "invalid schema"},
		{"wrong_effect", func(r *ProvenanceRecord) { r.Effect = "Secret.Read" }, "refused effect"},
		{"non_claimed_truth", func(r *ProvenanceRecord) { r.Truth = "VERIFIED" }, "invalid truth"},
		{"empty_connector", func(r *ProvenanceRecord) { r.Connector = "" }, "invalid connector"},
		{"empty_tool", func(r *ProvenanceRecord) { r.Tool = "" }, "invalid tool"},
		{"bad_mode", func(r *ProvenanceRecord) { r.Mode = "sudo" }, "invalid mode"},
		{"bad_req_digest", func(r *ProvenanceRecord) { r.RequestSHA256 = "md5:123" }, "invalid request_sha256"},
		{"tampered_response", func(r *ProvenanceRecord) { r.Response = `{"ok":false}` }, "response_sha256 mismatch"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := valid
			tc.mutate(&rec)
			_, err := NewReplayStore([]ProvenanceRecord{rec})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("NewReplayStore(%s) err = %v, want substring %q", tc.name, err, tc.want)
			}
		})
	}
}

func TestReplayConfigDigestChangeFailsClosed(t *testing.T) {
	cfgA, err := ParseConfig([]byte(`{"schema":"world/connector/v1","name":"gh","transport":"stdio","command":["/bin/echo"],"tools":{"list":{"mode":"read"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	cfgB, err := ParseConfig([]byte(`{"schema":"world/connector/v1","name":"gh","transport":"stdio","command":["/bin/true"],"tools":{"list":{"mode":"read"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	rec := ProvenanceRecord{
		Schema:          CallProvenanceSchema,
		Effect:          EffectMcpCall,
		Connector:       "gh",
		ConnectorDigest: cfgA.Digest,
		Tool:            "list",
		Mode:            ModeRead,
		RequestSHA256:   sha256TextDigest(`{}`),
		Response:        `{"ok":true}`,
		ResponseSHA256:  sha256TextDigest(`{"ok":true}`),
		Truth:           TruthClaimed,
		Status:          "ok",
	}
	rs, err := NewReplayStore([]ProvenanceRecord{rec})
	if err != nil {
		t.Fatal(err)
	}
	gw, err := NewReplayGateway([]*Config{cfgB}, []Grant{{Scope: "connector:gh:read", Budget: 2}}, rs)
	if err != nil {
		t.Fatal(err)
	}
	_, err = gw.Call(context.Background(), EpisodeContext{EpisodeID: "ep-dig"}, "gh", "list", nil)
	if !errors.Is(err, ErrReplayFixtureMiss) {
		t.Fatalf("config digest change err = %v, want ErrReplayFixtureMiss", err)
	}
}
