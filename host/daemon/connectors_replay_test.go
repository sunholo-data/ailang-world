package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/surface"
)

func TestDaemonConnectorsRecordAndOfflineReplayEndToEnd(t *testing.T) {
	connDir := t.TempDir()
	sessionsDir := t.TempDir()

	cfgBytes := []byte(`{
		"schema": "world/connector/v1",
		"name": "github-read",
		"transport": "gh-read",
		"tools": {
			"list_issues": {
				"mode": "read"
			}
		}
	}`)
	if err := os.WriteFile(filepath.Join(connDir, "github-read.json"), cfgBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	dc := newDaemonConnectors(connDir, nil, nil)
	dc.sessionsDir = sessionsDir
	dc.now = func() int64 { return 1735800000 }

	liveCalls := 0
	dc.setGHRunner(func(_ context.Context, args []string) (string, error) {
		liveCalls++
		return `[{"number":7,"title":"Connector M3 replay"}]`, nil
	})

	binding := &authority.SessionBinding{
		EpisodeID: "wa-conn-replay-1",
		CreatedAt: 1735800000,
		ExpiresAt: 1735803600,
		Caps: []broker.Capability{
			{Effect: EffectMcpCall, Scope: "connector:github-read:read", Budget: 3},
		},
	}

	ctx := boundedTestContext(t)
	liveRec, err := dc.Call(ctx, binding, "github-read", "list_issues", map[string]any{"owner": "sunholo-data", "repo": "ailang-world"})
	if err != nil {
		t.Fatalf("live connector call failed: %v", err)
	}
	if liveCalls != 1 {
		t.Fatalf("liveCalls = %d, want 1", liveCalls)
	}
	if liveRec.Replayed || liveRec.Truth != connector.TruthClaimed {
		t.Fatalf("unexpected live CallRecord: %+v", liveRec)
	}

	// Audit JSONL file must exist under sessionsDir with mode 0600 and load into ReplayStore.
	auditPath := filepath.Join(sessionsDir, binding.EpisodeID+".connectors.jsonl")
	rs, err := connector.LoadReplayStoreFile(auditPath)
	if err != nil {
		t.Fatalf("LoadReplayStoreFile(%s): %v", auditPath, err)
	}

	// Switch to offline replay with a runner that errors loudly if ever invoked.
	dc.setGHRunner(func(_ context.Context, _ []string) (string, error) {
		return "", errors.New("upstream gh must never be invoked during offline replay")
	})
	dc.setReplayStore(binding.EpisodeID, rs)

	repRec, err := dc.Call(ctx, binding, "github-read", "list_issues", map[string]any{"owner": "sunholo-data", "repo": "ailang-world"})
	if err != nil {
		t.Fatalf("offline replay call failed: %v", err)
	}
	if !repRec.Replayed {
		t.Fatal("expected Replayed=true on replayed CallRecord")
	}
	if repRec.Truth != connector.TruthClaimed {
		t.Fatalf("replayed Truth = %q, want %q", repRec.Truth, connector.TruthClaimed)
	}
	if repRec.Response != liveRec.Response || repRec.ResponseSHA256 != liveRec.ResponseSHA256 {
		t.Fatalf("replayed response mismatch: got %q (%s), want %q (%s)", repRec.Response, repRec.ResponseSHA256, liveRec.Response, liveRec.ResponseSHA256)
	}

	// Unrecorded arguments fail closed (never touch upstream).
	if _, err := dc.Call(ctx, binding, "github-read", "list_issues", map[string]any{"owner": "sunholo-data", "repo": "other-repo"}); !errors.Is(err, connector.ErrReplayFixtureMiss) {
		t.Fatalf("unrecorded replay err = %v, want ErrReplayFixtureMiss", err)
	}
}

func TestSurfaceTrajectoryAndConversationConnectorAuditProjection(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	cfg.SurfaceOrigins = []string{"http://localhost:7644"}
	d := newFollowDaemon(t, cfg)
	injectFollow(d, followSnapshotFor(t, "trajectory-connector", []string{"repo0"}, nil))
	start := overlayStart("wa1", d.follow.config.Repos[0].Repo, time.Now())
	mintSurfaceTaskStart(t, d, start)

	dir := filepath.Join(filepath.Dir(d.cfg.DBPath), "sessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	reqSum := sha256.Sum256([]byte(`{"owner":"sunholo-data","repo":"ailang-world"}`))
	respBody := `{"issues":[{"title":"opaque_connector_secret_marker"}]}`
	respSum := sha256.Sum256([]byte(respBody))
	nowUnix := time.Now().UTC().Unix()

	validRec := connector.ProvenanceRecord{
		Schema:          connector.CallProvenanceSchema,
		Effect:          connector.EffectMcpCall,
		EpisodeID:       "wa1",
		Connector:       "github-read",
		ConnectorDigest: "sha256:" + strings.Repeat("a", 64),
		Tool:            "list_issues",
		Mode:            connector.ModeRead,
		RequestSHA256:   "sha256:" + hex.EncodeToString(reqSum[:]),
		ResponseSHA256:  "sha256:" + hex.EncodeToString(respSum[:]),
		Response:        respBody,
		Truth:           connector.TruthClaimed,
		DurationMS:      21,
		Status:          "ok",
		Replayed:        true,
		TimestampUnix:   nowUnix,
	}
	foreignRec := validRec
	foreignRec.EpisodeID = "other-episode"
	foreignRec.Connector = "foreign-connector"

	nonClaimedRec := validRec
	nonClaimedRec.Connector = "forged-truth-connector"
	nonClaimedRec.Truth = "VERIFIED"

	badEffectRec := validRec
	badEffectRec.Connector = "forbidden-effect-connector"
	badEffectRec.Effect = "Secret.Read"

	var lines []byte
	for _, r := range []connector.ProvenanceRecord{validRec, foreignRec, nonClaimedRec, badEffectRec} {
		line, err := connector.EncodeProvenanceJSONL(r)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, line...)
	}
	if err := os.WriteFile(filepath.Join(dir, "wa1.connectors.jsonl"), lines, 0o600); err != nil {
		t.Fatal(err)
	}

	brane := "repo0:brane:" + start.Branch
	at, err := surface.QualifyID("repo0", "episode", "wa1")
	if err != nil {
		t.Fatal(err)
	}
	h := d.Handler()

	// 1. /surface/trajectory.json projects validated connector calls and drops foreign/invalid ones.
	req := httptest.NewRequest(http.MethodGet, "/surface/trajectory.json?brane="+brane+"&at="+at, nil)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("trajectory status = %d body=%s", res.Code, res.Body.String())
	}
	trajBody := res.Body.String()
	for _, forbidden := range []string{"opaque_connector_secret_marker", "foreign-connector", "forged-truth-connector", "forbidden-effect-connector"} {
		if strings.Contains(trajBody, forbidden) {
			t.Fatalf("trajectory leaked %q:\n%s", forbidden, trajBody)
		}
	}
	var traj surfaceTrajectory
	if err := json.Unmarshal([]byte(trajBody), &traj); err != nil {
		t.Fatal(err)
	}
	if traj.Connectors == nil || !traj.Connectors.Available || len(traj.Connectors.Calls) != 1 {
		t.Fatalf("unexpected connectors section: %+v", traj.Connectors)
	}
	c0 := traj.Connectors.Calls[0]
	if c0.Connector != "github-read" || c0.Tool != "list_issues" || c0.Mode != "read" ||
		c0.Truth != "CLAIMED" || c0.StatusBadge != "replayed" || !c0.Replayed || c0.DurationMS != 21 {
		t.Fatalf("unexpected trajectory connector item: %+v", c0)
	}

	// 2. /surface/conversation.json projects the same safe connector audit cards for #review/<id>.
	convReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/conversation.json?brane="+brane+"&at="+at, nil)
	convRes := httptest.NewRecorder()
	h.ServeHTTP(convRes, convReq)
	if convRes.Code != http.StatusOK {
		t.Fatalf("conversation status = %d body=%s", convRes.Code, convRes.Body.String())
	}
	convBody := convRes.Body.String()
	for _, forbidden := range []string{"opaque_connector_secret_marker", "foreign-connector", "forged-truth-connector", "forbidden-effect-connector"} {
		if strings.Contains(convBody, forbidden) {
			t.Fatalf("conversation leaked %q:\n%s", forbidden, convBody)
		}
	}
	var conv surfaceConversation
	if err := json.Unmarshal([]byte(convBody), &conv); err != nil {
		t.Fatal(err)
	}
	if len(conv.Connectors) != 1 {
		t.Fatalf("conversation connectors count = %d, want 1 (%+v)", len(conv.Connectors), conv.Connectors)
	}
	cc := conv.Connectors[0]
	if cc.Connector != "github-read" || cc.Tool != "list_issues" || cc.Truth != "CLAIMED" || !cc.Replayed || cc.StatusBadge != "replayed" {
		t.Fatalf("unexpected conversation connector item: %+v", cc)
	}
}
