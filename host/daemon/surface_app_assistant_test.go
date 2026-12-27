package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/store"
)

func newSameOriginAssistantRequest(t *testing.T, body string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/assistant/run", strings.NewReader(body))
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestSurfaceAssistantRefusals(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	h := d.Handler()

	t.Run("query_params_rejected", func(t *testing.T) {
		req := newSameOriginAssistantRequest(t, `{"prompt":"status","engine":"instant"}`)
		req.URL.RawQuery = "extra=1"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("cookie_rejected", func(t *testing.T) {
		req := newSameOriginAssistantRequest(t, `{"prompt":"status","engine":"instant"}`)
		req.Header.Set("Cookie", "sid=abc")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("authorization_rejected", func(t *testing.T) {
		req := newSameOriginAssistantRequest(t, `{"prompt":"status","engine":"instant"}`)
		req.Header.Set("Authorization", "Bearer tok")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("cross_origin_rejected", func(t *testing.T) {
		req := newSameOriginAssistantRequest(t, `{"prompt":"status","engine":"instant"}`)
		req.Header.Set("Origin", "https://evil.example")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("cross_site_fetch_rejected", func(t *testing.T) {
		req := newSameOriginAssistantRequest(t, `{"prompt":"status","engine":"instant"}`)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("non_json_content_type_rejected", func(t *testing.T) {
		req := newSameOriginAssistantRequest(t, `{"prompt":"status","engine":"instant"}`)
		req.Header.Set("Content-Type", "text/plain")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("status = %d, want 415: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("unknown_field_rejected", func(t *testing.T) {
		req := newSameOriginAssistantRequest(t, `{"prompt":"status","engine":"instant","sneaky":true}`)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("empty_prompt_rejected", func(t *testing.T) {
		req := newSameOriginAssistantRequest(t, `{"prompt":"   ","engine":"instant"}`)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("invalid_engine_rejected", func(t *testing.T) {
		req := newSameOriginAssistantRequest(t, `{"prompt":"status","engine":"bash"}`)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
		}
	})
}

func seedAssistantLiveState(t *testing.T, d *Daemon) {
	t.Helper()
	worldDir := filepath.Dir(filepath.Clean(d.cfg.DBPath))
	presetsDir := filepath.Join(worldDir, "presets")
	if err := os.MkdirAll(presetsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	d.presetsDir = presetsDir

	// Preset 1: stale-preset (preset file content differs from allowance SHA-256)
	stalePresetRaw := []byte(`{"name":"world-ui-polish","repo":"ailang-world","agent":"claude","profile":"ailang-world","grants":[{"effect":"Workspace.Read","scope":"worktree","budget":10}]}`)
	if err := os.WriteFile(filepath.Join(presetsDir, "world-ui-polish.json"), stalePresetRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	// Preset 2: fresh-preset (covered by active non-stale allowance)
	freshPresetRaw := []byte(`{"name":"world-docs-sync","repo":"ailang-docs","agent":"codex","grants":[{"effect":"Workspace.Read","scope":"worktree","budget":10}]}`)
	if err := os.WriteFile(filepath.Join(presetsDir, "world-docs-sync.json"), freshPresetRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	freshSum := sha256.Sum256(freshPresetRaw)

	// Seed credentials.db with one live session + one stale allowance + one fresh allowance.
	credPath := filepath.Join(worldDir, "credentials.db")
	d.credentialsPath = credPath
	wr, err := store.OpenCredentials(credPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = wr.Close() }()

	ctx := boundedTestContext(t)
	now := d.approveNow()
	if err := wr.MintSessionWithStart(ctx, store.SessionRow{
		CredentialID: strings.Repeat("a", 64),
		EpisodeID:    "ep-live-assistant-test",
		GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":10}]`,
		CreatedAt:    now - 60,
		ExpiresAt:    now + 3600,
	}, &store.EpisodeStart{
		Schema:    "world/episode-start/v1",
		Episode:   "ep-live-assistant-test",
		StartedAt: time.Unix(now-60, 0).UTC().Format(time.RFC3339),
		Preset:    store.StartPreset{Name: "world-docs-sync", Bytes: `{}`},
		Repo:      "ailang-docs",
		Branch:    "world/ep-live-assistant-test",
		Agent:     "codex",
		Task:      &store.StartTask{Title: "Sync docs", SHA256: "sha256:" + strings.Repeat("b", 64)},
		TTLS:      3600,
	}); err != nil {
		t.Fatal(err)
	}
	if err := wr.BeginEpisodeLaunch(ctx, "ep-live-assistant-test"); err != nil {
		t.Fatal(err)
	}
	if err := wr.GrantAllowance(ctx, store.StandingAllowanceRow{
		AllowanceID:  "sa-0000000000000001",
		PresetName:   "world-ui-polish",
		PresetSHA256: strings.Repeat("0", 64), // mismatched => stale!
		Payload:      []byte(`{"repos":["ailang-world"]}`),
		Digest:       strings.Repeat("1", 64),
		Challenge:    strings.Repeat("c", 64),
		MaxPerDay:    4,
		TTLS:         3600,
		ApprovedAt:   now - 3600,
		ExpiresAt:    now + 86400,
		ApprovedBy:   "passkey",
		Artifact:     []byte(`{}`),
	}); err != nil {
		t.Fatal(err)
	}
	if err := wr.GrantAllowance(ctx, store.StandingAllowanceRow{
		AllowanceID:  "sa-0000000000000002",
		PresetName:   "world-docs-sync",
		PresetSHA256: hex.EncodeToString(freshSum[:]),
		Payload:      []byte(`{"repos":["ailang-docs"]}`),
		Digest:       strings.Repeat("2", 64),
		Challenge:    strings.Repeat("d", 64),
		MaxPerDay:    4,
		TTLS:         3600,
		ApprovedAt:   now - 3600,
		ExpiresAt:    now + 86400,
		ApprovedBy:   "passkey",
		Artifact:     []byte(`{}`),
	}); err != nil {
		t.Fatal(err)
	}

	// Seed schedules: one paused schedule + one active schedule.
	st, err := schedule.Open(d.schedulesPath())
	if err != nil {
		t.Fatal(err)
	}
	d.schedules = st
	base := time.Unix(now, 0).UTC()
	if _, err := st.Upsert(approval.ScheduleSpec{
		Schema:       approval.ScheduleSchema,
		ID:           "world-ui-polish",
		Name:         "World UI Polish",
		Preset:       "world-ui-polish",
		Task:         "Polish Surface UI",
		TriggerKind:  "interval",
		EverySeconds: 3600,
	}, base); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetPaused("world-ui-polish", true, "circuit breaker tripped", base); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Upsert(approval.ScheduleSpec{
		Schema:       approval.ScheduleSchema,
		ID:           "docs-nightly",
		Name:         "Docs Nightly",
		Preset:       "world-docs-sync",
		Task:         "Sync docs",
		TriggerKind:  "interval",
		EverySeconds: 86400,
	}, base); err != nil {
		t.Fatal(err)
	}

	// Seed open UI feedback note.
	fbLine, _ := json.Marshal(surfaceUIFeedbackItem{
		ID:        "fb-1",
		CreatedAt: base.Format(time.RFC3339),
		Status:    "open",
		Sentiment: "bad",
		Comment:   "Header spacing feels cramped on mobile",
		Selector:  ".apps-view-header",
	})
	if err := os.WriteFile(d.uiFeedbackPath(), append(fbLine, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}

	// Seed UI telemetry error event.
	telLine, _ := json.Marshal(uiTelemetryEvent{
		Kind:    "http_error",
		At:      base.Format(time.RFC3339),
		Route:   "/surface/schedules",
		Status:  500,
		Message: "temporary store lock",
	})
	if err := os.WriteFile(d.uiTelemetryPath(), append(telLine, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSurfaceAssistantInstantSynthesisAndActionCards(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	seedAssistantLiveState(t, d)
	h := d.Handler()

	body := `{"prompt":"Status? Also launch world-docs-sync episode, run docs-nightly, help me parse a pdf and search agentq sessions","engine":"instant"}`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, newSameOriginAssistantRequest(t, body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	var resp surfaceAssistantReply
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode reply: %v", err)
	}
	if resp.Schema != SurfaceAssistantReplySchema {
		t.Fatalf("schema = %q, want %q", resp.Schema, SurfaceAssistantReplySchema)
	}
	if resp.EngineUsed != "instant" {
		t.Fatalf("engine_used = %q, want instant", resp.EngineUsed)
	}
	if resp.Summary.ActiveEpisodes != 1 || resp.Summary.PausedSchedules != 1 || resp.Summary.StaleAllowances != 1 || resp.Summary.OpenUINotes != 1 || resp.Summary.RecentErrors != 1 || resp.Summary.InstalledPresets != 2 {
		t.Fatalf("unexpected health summary: %+v", resp.Summary)
	}

	// Verify expected Action Cards are all present.
	hasKind := func(kind, match string) bool {
		for _, a := range resp.Actions {
			if a.Kind == kind && (a.ScheduleID == match || a.Preset == match || a.URL == match || a.Hash == match) {
				return true
			}
		}
		return false
	}
	if !hasKind("schedule_resume", "world-ui-polish") {
		t.Fatalf("missing schedule_resume card for world-ui-polish: %+v", resp.Actions)
	}
	if !hasKind("schedule_run_now", "docs-nightly") {
		t.Fatalf("missing schedule_run_now card for docs-nightly: %+v", resp.Actions)
	}
	if !hasKind("open_url", "/surface/repos") {
		t.Fatalf("missing open_url Passkey renewal card: %+v", resp.Actions)
	}
	if !hasKind("episode_launch", "world-docs-sync") {
		t.Fatalf("missing episode_launch card for world-docs-sync: %+v", resp.Actions)
	}
	if !hasKind("open_hash", "#docparse") {
		t.Fatalf("missing open_hash #docparse card: %+v", resp.Actions)
	}
	if !hasKind("open_hash", "#agentq") {
		t.Fatalf("missing open_hash #agentq card: %+v", resp.Actions)
	}

	// Verify persistence in world/app-run/v1 via GET /surface/app-runs.json?app=assistant
	listReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/app-runs.json?app=assistant", nil)
	listReq.Host = "localhost:7644"
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET app-runs status = %d: %s", listRec.Code, listRec.Body.String())
	}
	var listResp surfaceAppRunsResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode app-runs: %v", err)
	}
	if len(listResp.Runs) != 1 || listResp.Runs[0].ID != resp.Run.ID || listResp.Runs[0].App != "assistant" {
		t.Fatalf("unexpected persisted runs: %+v", listResp.Runs)
	}
	if len(resp.Run.Outputs) != 2 || resp.Run.Outputs[0].Name != "reply.md" || resp.Run.Outputs[1].Name != "snapshot.json" {
		t.Fatalf("unexpected outputs: %+v", resp.Run.Outputs)
	}

	// Verify blob download + SHA-256 matches for snapshot.json
	snapArt := resp.Run.Outputs[1]
	blobReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644"+snapArt.DownloadURL, nil)
	blobReq.Host = "localhost:7644"
	blobRec := httptest.NewRecorder()
	h.ServeHTTP(blobRec, blobReq)
	if blobRec.Code != http.StatusOK {
		t.Fatalf("GET snapshot blob status = %d: %s", blobRec.Code, blobRec.Body.String())
	}
	sum := sha256.Sum256(blobRec.Body.Bytes())
	if got := hex.EncodeToString(sum[:]); got != snapArt.SHA256 {
		t.Fatalf("snapshot sha = %q, want %q", got, snapArt.SHA256)
	}
	var persistedSnap AssistantSnapshot
	if err := json.Unmarshal(blobRec.Body.Bytes(), &persistedSnap); err != nil {
		t.Fatalf("decode snapshot.json: %v", err)
	}
	if len(persistedSnap.Presets) != 2 {
		t.Fatalf("persisted snapshot presets = %+v, want 2", persistedSnap.Presets)
	}
}

func TestSurfaceAssistantLLMRunnerSuccessAndFallback(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	seedAssistantLiveState(t, d)
	h := d.Handler()

	// 1. Success path via assistantRunner seam
	var capturedEngine, capturedPrompt string
	d.assistantRunner = func(_ context.Context, engine, prompt string) (string, error) {
		capturedEngine = engine
		capturedPrompt = prompt
		return "All systems checked: `world-ui-polish` is paused and its standing allowance is stale.", nil
	}

	reqBody := `{"prompt":"What needs attention?","engine":"auto","history":[{"role":"user","content":"Hi"},{"role":"assistant","content":"Hello"}]}`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, newSameOriginAssistantRequest(t, reqBody))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	var resp surfaceAssistantReply
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode reply: %v", err)
	}
	if resp.EngineUsed != "agy" || capturedEngine != "agy" {
		t.Fatalf("engine_used=%q captured=%q, want agy", resp.EngineUsed, capturedEngine)
	}
	if resp.FallbackNote != "" {
		t.Fatalf("unexpected fallback_note: %q", resp.FallbackNote)
	}
	if !strings.Contains(resp.ReplyMarkdown, "world-ui-polish") {
		t.Fatalf("unexpected reply_markdown: %q", resp.ReplyMarkdown)
	}
	// Verify operator primer + live snapshot + presets were injected into LLM prompt
	for _, want := range []string{"Operator Primer", "auto_merge_on_green_ci", "world-docs-sync", "ep-live-assistant-test", "Recent conversation:"} {
		if !strings.Contains(capturedPrompt, want) {
			t.Fatalf("LLM prompt missing %q", want)
		}
	}
	// Action cards still come from verified deterministic live-state synthesizer
	if len(resp.Actions) < 2 {
		t.Fatalf("expected verified action cards alongside LLM reply, got %+v", resp.Actions)
	}

	// 2. Fallback-to-instant when LLM runner fails
	d.assistantRunner = func(_ context.Context, engine, _ string) (string, error) {
		return "", errors.New(engine + " unavailable in test")
	}
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, newSameOriginAssistantRequest(t, `{"prompt":"Any paused schedules?","engine":"auto"}`))
	if rec2.Code != http.StatusOK {
		t.Fatalf("fallback status = %d, want 200: %s", rec2.Code, rec2.Body.String())
	}
	var resp2 surfaceAssistantReply
	if err := json.Unmarshal(rec2.Body.Bytes(), &resp2); err != nil {
		t.Fatalf("decode fallback reply: %v", err)
	}
	if resp2.EngineUsed != "instant" {
		t.Fatalf("fallback engine_used = %q, want instant", resp2.EngineUsed)
	}
	if !strings.Contains(resp2.FallbackNote, "codex unavailable in test") {
		t.Fatalf("unexpected fallback_note: %q", resp2.FallbackNote)
	}
	if !strings.Contains(resp2.ReplyMarkdown, "world-ui-polish") {
		t.Fatalf("fallback reply missing live schedule info: %q", resp2.ReplyMarkdown)
	}
}

type writeDeadlineRecorder struct {
	*httptest.ResponseRecorder
	deadlineSet bool
	deadline    time.Time
}

func (r *writeDeadlineRecorder) SetWriteDeadline(t time.Time) error {
	r.deadlineSet = true
	r.deadline = t
	return nil
}

func TestSurfaceAssistantExtendsWriteDeadlineAndUses60sLLMTimeout(t *testing.T) {
	if assistantLLMTimeout != 60*time.Second {
		t.Fatalf("assistantLLMTimeout = %v, want 60s", assistantLLMTimeout)
	}
	if surfaceAppWriteDeadline != 95*time.Second {
		t.Fatalf("surfaceAppWriteDeadline = %v, want 95s", surfaceAppWriteDeadline)
	}

	d := newAppRunsTestDaemon(t)
	seedAssistantLiveState(t, d)
	h := d.Handler()

	rec := &writeDeadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
	before := time.Now()
	h.ServeHTTP(rec, newSameOriginAssistantRequest(t, `{"prompt":"status?","engine":"instant"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if !rec.deadlineSet {
		t.Fatal("expected handleSurfaceAssistantRun to extend per-request write deadline")
	}
	if remaining := rec.deadline.Sub(before); remaining < 90*time.Second || remaining > 100*time.Second {
		t.Fatalf("extended write deadline offset = %v, want ~95s", remaining)
	}
}

func TestSurfaceAssistantViewContextScreenshotAndInputPersistence(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	seedAssistantLiveState(t, d)
	h := d.Handler()

	// Minimal valid 1x1 PNG bytes (magic header + IHDR stub is enough for header check, use real 1x1 PNG).
	pngBytes := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
		0xde, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e,
		0x44, 0xae, 0x42, 0x60, 0x82,
	}
	pngB64 := base64.StdEncoding.EncodeToString(pngBytes)

	// 1. Instant mode with view_context + screenshot_png_b64 (with data URI prefix)
	reqPayload := map[string]any{
		"prompt": "What am I looking at on this page?",
		"engine": "instant",
		"view_context": map[string]any{
			"url":              "http://localhost:7644/surface/repos?preset=world-ui-polish",
			"pathname":         "/surface/repos",
			"hash":             "",
			"title":            "AILANG World — Repos, Presets & Exec Profiles",
			"active_angle":     "repos",
			"selected_preset":  "world-ui-polish",
			"visible_headings": []string{"Launch Presets & Standing Allowances", "Scheduled Tasks"},
			"visible_alerts":   []string{"STALE allowance"},
			"viewport":         map[string]int{"w": 1440, "h": 900},
		},
		"screenshot_png_b64": "data:image/png;base64," + pngB64,
	}
	reqBytes, err := json.Marshal(reqPayload)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, newSameOriginAssistantRequest(t, string(reqBytes)))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	var resp surfaceAssistantReply
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode reply: %v", err)
	}
	for _, want := range []string{"Current View", "/surface/repos", "world-ui-polish", "1440x900", "STALE allowance"} {
		if !strings.Contains(resp.ReplyMarkdown, want) {
			t.Fatalf("instant reply missing view_context detail %q:\n%s", want, resp.ReplyMarkdown)
		}
	}

	// Verify inputs/prompt.txt, inputs/view_context.json, inputs/screenshot.png persisted in runDir.
	runDir := filepath.Join(d.appRunsRoot(), "assistant", resp.Run.ID)
	gotPrompt, err := os.ReadFile(filepath.Join(runDir, "inputs", "prompt.txt"))
	if err != nil {
		t.Fatalf("read inputs/prompt.txt: %v", err)
	}
	if strings.TrimSpace(string(gotPrompt)) != "What am I looking at on this page?" {
		t.Fatalf("inputs/prompt.txt = %q", string(gotPrompt))
	}
	gotVC, err := os.ReadFile(filepath.Join(runDir, "inputs", "view_context.json"))
	if err != nil {
		t.Fatalf("read inputs/view_context.json: %v", err)
	}
	if !strings.Contains(string(gotVC), `"world-ui-polish"`) {
		t.Fatalf("inputs/view_context.json missing preset: %s", string(gotVC))
	}
	gotPNG, err := os.ReadFile(filepath.Join(runDir, "inputs", "screenshot.png"))
	if err != nil {
		t.Fatalf("read inputs/screenshot.png: %v", err)
	}
	if !bytes.Equal(gotPNG, pngBytes) {
		t.Fatalf("inputs/screenshot.png bytes mismatch: got %d bytes, want %d", len(gotPNG), len(pngBytes))
	}

	// 2. LLM prompt includes view_context + screenshot notice; auto prefers codex first when screenshot attached.
	var capturedPrompt, capturedAutoShotEngine string
	d.assistantRunner = func(_ context.Context, engine string, prompt string) (string, error) {
		capturedAutoShotEngine = engine
		capturedPrompt = prompt
		return "You are viewing `/surface/repos` filtered to `world-ui-polish`.", nil
	}
	reqPayload["engine"] = "auto"
	reqBytes2, _ := json.Marshal(reqPayload)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, newSameOriginAssistantRequest(t, string(reqBytes2)))
	if rec2.Code != http.StatusOK {
		t.Fatalf("auto+screenshot status = %d, want 200: %s", rec2.Code, rec2.Body.String())
	}
	if capturedAutoShotEngine != "codex" {
		t.Fatalf("auto with screenshot should try codex first, got %q", capturedAutoShotEngine)
	}
	for _, want := range []string{"Current Operator View Context:", "selected_preset=world-ui-polish", "Attached Viewport Screenshot:"} {
		if !strings.Contains(capturedPrompt, want) {
			t.Fatalf("LLM prompt missing %q", want)
		}
	}

	// Verify buildAssistantLLMArgs for agy, codex (-i <path>), and claude (-p <prompt> before --tools).
	agyBin, agyArgs, err := buildAssistantLLMArgs("agy", "hello", "/tmp/shot.png")
	if err != nil || agyBin != "agy" {
		t.Fatalf("buildAssistantLLMArgs(agy) = %q, %v", agyBin, err)
	}
	wantAgyArgs := []string{"-p", "hello", "--effort", "low", "--disable-slash-commands", "--output-format", "text", "--print-timeout", "55s"}
	if len(agyArgs) != len(wantAgyArgs) {
		t.Fatalf("agy args = %v, want %v", agyArgs, wantAgyArgs)
	}
	for i := range wantAgyArgs {
		if agyArgs[i] != wantAgyArgs[i] {
			t.Fatalf("agy args[%d] = %q, want %q (all: %v)", i, agyArgs[i], wantAgyArgs[i], agyArgs)
		}
	}
	// Verify ExecNode bin dir is included in assistantFallbackDirs so nvm-installed codex/claude are found under launchd.
	dNode := &Daemon{cfg: Config{ExecNode: "/Users/operator/.nvm/versions/node/v25.5.0/bin/node"}}
	fbDirs := dNode.assistantFallbackDirs()
	if len(fbDirs) == 0 || fbDirs[0] != "/Users/operator/.nvm/versions/node/v25.5.0/bin" {
		t.Fatalf("assistantFallbackDirs() = %v, want ExecNode dir first", fbDirs)
	}
	bin, codexArgs, err := buildAssistantLLMArgs("codex", "hello", "/tmp/shot.png")
	if err != nil || bin != "codex" {
		t.Fatalf("buildAssistantLLMArgs(codex) = %q, %v", bin, err)
	}
	foundImageFlag := false
	for i := 0; i+1 < len(codexArgs); i++ {
		if codexArgs[i] == "-i" && codexArgs[i+1] == "/tmp/shot.png" {
			foundImageFlag = true
			break
		}
	}
	if !foundImageFlag {
		t.Fatalf("codex args missing -i /tmp/shot.png: %v", codexArgs)
	}
	_, claudeArgs, err := buildAssistantLLMArgs("claude", "hello", "/tmp/shot.png")
	if err != nil {
		t.Fatalf("buildAssistantLLMArgs(claude) err = %v", err)
	}
	for _, a := range claudeArgs {
		if a == "-i" {
			t.Fatalf("claude args should not include -i: %v", claudeArgs)
		}
	}
	// Verify claude places prompt right after -p and NEVER after variadic --tools.
	promptIdx, toolsIdx, pIdx := -1, -1, -1
	for i, a := range claudeArgs {
		switch a {
		case "-p":
			pIdx = i
		case "hello":
			promptIdx = i
		case "--tools":
			toolsIdx = i
		}
	}
	if pIdx < 0 || promptIdx != pIdx+1 {
		t.Fatalf("claude args must place prompt immediately after -p: %v", claudeArgs)
	}
	if toolsIdx < 0 || promptIdx > toolsIdx {
		t.Fatalf("claude args must NOT place prompt after variadic --tools: %v", claudeArgs)
	}

	// 3. Validation refusals for bad view_context / screenshot_png_b64
	t.Run("view_context_non_object_rejected", func(t *testing.T) {
		r := httptest.NewRecorder()
		h.ServeHTTP(r, newSameOriginAssistantRequest(t, `{"prompt":"hi","engine":"instant","view_context":["not-an-object"]}`))
		if r.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", r.Code, r.Body.String())
		}
	})
	t.Run("view_context_too_large_rejected", func(t *testing.T) {
		big := strings.Repeat("a", maxAssistantViewContextBytes+64)
		r := httptest.NewRecorder()
		h.ServeHTTP(r, newSameOriginAssistantRequest(t, `{"prompt":"hi","engine":"instant","view_context":{"blob":"`+big+`"}}`))
		if r.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", r.Code, r.Body.String())
		}
	})
	t.Run("screenshot_invalid_png_header_rejected", func(t *testing.T) {
		notPNG := base64.StdEncoding.EncodeToString([]byte("not a png file at all"))
		r := httptest.NewRecorder()
		h.ServeHTTP(r, newSameOriginAssistantRequest(t, `{"prompt":"hi","engine":"instant","screenshot_png_b64":"`+notPNG+`"}`))
		if r.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", r.Code, r.Body.String())
		}
	})
}

func TestSurfaceAssistantWatchAndLearnActionCards(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	seedAssistantLiveState(t, d)
	h := d.Handler()

	body := `{"prompt":"Status? Launch world-docs-sync episode, run docs-nightly, parse a pdf, search agentq","engine":"instant"}`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, newSameOriginAssistantRequest(t, body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var resp surfaceAssistantReply
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode reply: %v", err)
	}
	if len(resp.Actions) < 6 {
		t.Fatalf("expected at least 6 deterministic action cards, got %d", len(resp.Actions))
	}
	for _, a := range resp.Actions {
		if strings.TrimSpace(a.HowTo) == "" {
			t.Fatalf("action %q (%s) missing how_to", a.Label, a.Kind)
		}
		if a.UITarget == nil || strings.TrimSpace(a.UITarget.Selector) == "" || strings.TrimSpace(a.UITarget.Route) == "" {
			t.Fatalf("action %q (%s) missing ui_target route/selector: %+v", a.Label, a.Kind, a.UITarget)
		}
	}
}

func TestSurfaceAssistantConversationalInstantSummaryAndConciseFallback(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	seedAssistantLiveState(t, d)
	h := d.Handler()

	// 1. Conversational prompt in instant mode returns a short, calm summary without dumping full lists.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, newSameOriginAssistantRequest(t, `{"prompt":"Hey there, how does this work?","engine":"instant"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var resp surfaceAssistantReply
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode reply: %v", err)
	}
	for _, want := range []string{"**Daemon:**", "1 active episode", "1 paused schedule", "1 stale allowance", "1 recent UI error"} {
		if !strings.Contains(resp.ReplyMarkdown, want) {
			t.Fatalf("conversational instant reply missing %q:\n%s", want, resp.ReplyMarkdown)
		}
	}
	for _, unwanted := range []string{"#### Schedules", "#### Open UI Notes", "#### Recent UI Errors", "#### Stale Standing Allowances", "Header spacing feels cramped"} {
		if strings.Contains(resp.ReplyMarkdown, unwanted) {
			t.Fatalf("conversational instant reply should not dump %q:\n%s", unwanted, resp.ReplyMarkdown)
		}
	}

	// 2. Explicit status prompt still returns full detailed breakdown.
	recFull := httptest.NewRecorder()
	h.ServeHTTP(recFull, newSameOriginAssistantRequest(t, `{"prompt":"Give me a live status summary","engine":"instant"}`))
	if recFull.Code != http.StatusOK {
		t.Fatalf("full status = %d, want 200: %s", recFull.Code, recFull.Body.String())
	}
	var respFull surfaceAssistantReply
	if err := json.Unmarshal(recFull.Body.Bytes(), &respFull); err != nil {
		t.Fatalf("decode full reply: %v", err)
	}
	for _, want := range []string{"#### Schedules", "#### Stale Standing Allowances", "#### Open UI Notes", "#### Recent UI Errors"} {
		if !strings.Contains(respFull.ReplyMarkdown, want) {
			t.Fatalf("explicit status reply missing %q:\n%s", want, respFull.ReplyMarkdown)
		}
	}

	// 3. Concise, actionable fallbackNote when agy/codex/claude fail.
	d.assistantRunner = func(_ context.Context, engine, _ string) (string, error) {
		if engine == "agy" {
			return "", errors.New("agy binary not found on PATH")
		}
		if engine == "codex" {
			return "", errors.New("exit status 1: ERROR: HTTP 401 token_expired: Your refresh token was revoked\nraw stack trace line 2")
		}
		return "", errors.New("context deadline exceeded")
	}
	recFB := httptest.NewRecorder()
	h.ServeHTTP(recFB, newSameOriginAssistantRequest(t, `{"prompt":"Hello!","engine":"auto"}`))
	if recFB.Code != http.StatusOK {
		t.Fatalf("fallback status = %d, want 200: %s", recFB.Code, recFB.Body.String())
	}
	var respFB surfaceAssistantReply
	if err := json.Unmarshal(recFB.Body.Bytes(), &respFB); err != nil {
		t.Fatalf("decode fallback reply: %v", err)
	}
	if respFB.EngineUsed != "instant" {
		t.Fatalf("engine_used = %q, want instant", respFB.EngineUsed)
	}
	if !strings.Contains(respFB.FallbackNote, "Agy CLI not found") {
		t.Fatalf("fallback_note should normalize agy not found, got: %q", respFB.FallbackNote)
	}
	if !strings.Contains(respFB.FallbackNote, "Codex auth expired (run codex login)") {
		t.Fatalf("fallback_note should normalize codex 401 to actionable message, got: %q", respFB.FallbackNote)
	}
	if !strings.Contains(respFB.FallbackNote, "Claude timed out") {
		t.Fatalf("fallback_note should normalize claude timeout, got: %q", respFB.FallbackNote)
	}
	if strings.Contains(respFB.FallbackNote, "raw stack trace") {
		t.Fatalf("fallback_note leaked raw stderr: %q", respFB.FallbackNote)
	}

	// 4. Direct engine="agy" selection succeeds via assistantRunner.
	d.assistantRunner = func(_ context.Context, engine, _ string) (string, error) {
		if engine != "agy" {
			t.Fatalf("expected direct engine agy, got %q", engine)
		}
		return "OK from Agy.", nil
	}
	recAgy := httptest.NewRecorder()
	h.ServeHTTP(recAgy, newSameOriginAssistantRequest(t, `{"prompt":"Reply with OK","engine":"agy"}`))
	if recAgy.Code != http.StatusOK {
		t.Fatalf("agy status = %d, want 200: %s", recAgy.Code, recAgy.Body.String())
	}
	var respAgy surfaceAssistantReply
	if err := json.Unmarshal(recAgy.Body.Bytes(), &respAgy); err != nil {
		t.Fatalf("decode agy reply: %v", err)
	}
	if respAgy.EngineUsed != "agy" || respAgy.ReplyMarkdown != "OK from Agy." {
		t.Fatalf("unexpected agy response: engine=%q reply=%q", respAgy.EngineUsed, respAgy.ReplyMarkdown)
	}
}

func newSameOriginAssistantCLIRequest(t *testing.T, body string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/assistant/cli", strings.NewReader(body))
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestSurfaceAssistantCLIAllowlistAndEndpoint(t *testing.T) {
	// 1. Strict allowlist & argument validation (zero shell injection)
	validCases := []struct {
		cmd      string
		arg      string
		wantArgs []string
	}{
		{"service_status", "", []string{"service", "status"}},
		{"allowance_list", "", []string{"allowance", "list"}},
		{"schedule_list", "", []string{"schedule", "list"}},
		{"app_list", "", []string{"app", "list"}},
		{"doctor", "", []string{"doctor"}},
		{"episode_report", "ep-live-123", []string{"episode", "report", "ep-live-123"}},
		{"why", "ep-live-123", []string{"why", "ep-live-123"}},
		{"why", "pr:42/check_1.ok", []string{"why", "pr:42/check_1.ok"}},
	}
	for _, tc := range validCases {
		got, _, err := buildAssistantCLIArgs(tc.cmd, tc.arg)
		if err != nil {
			t.Fatalf("buildAssistantCLIArgs(%q, %q) unexpected err: %v", tc.cmd, tc.arg, err)
		}
		if strings.Join(got, " ") != strings.Join(tc.wantArgs, " ") {
			t.Fatalf("buildAssistantCLIArgs(%q, %q) = %v, want %v", tc.cmd, tc.arg, got, tc.wantArgs)
		}
	}

	invalidCases := []struct {
		cmd string
		arg string
	}{
		{"service_upgrade", ""},
		{"bash", "-c id"},
		{"doctor", "--verbose"},
		{"service_status", "extra"},
		{"episode_report", ""},
		{"episode_report", "../etc/passwd"},
		{"episode_report", "ep;rm -rf /"},
		{"episode_report", "UPPERCASE"},
		{"why", ""},
		{"why", "--help"},
		{"why", "-v"},
		{"why", "foo..bar"},
		{"why", "ep-1; id"},
		{"why", "ep-1 $(whoami)"},
	}
	for _, tc := range invalidCases {
		if _, _, err := buildAssistantCLIArgs(tc.cmd, tc.arg); err == nil {
			t.Fatalf("buildAssistantCLIArgs(%q, %q) expected error, got nil", tc.cmd, tc.arg)
		}
	}

	// 2. Endpoint security refusals & execution + 16 KiB output truncation
	d := newAppRunsTestDaemon(t)
	var capturedArgs []string
	d.assistantCLIRunner = func(_ context.Context, args []string) (string, error) {
		capturedArgs = append([]string(nil), args...)
		return strings.Repeat("ok-line\n", 3000), nil // > 16 KiB
	}
	h := d.Handler()

	// Refusals
	for _, tc := range []struct {
		name string
		req  func() *http.Request
		want int
	}{
		{"cookie", func() *http.Request {
			r := newSameOriginAssistantCLIRequest(t, `{"command":"doctor"}`)
			r.Header.Set("Cookie", "sid=1")
			return r
		}, http.StatusForbidden},
		{"cross_origin", func() *http.Request {
			r := newSameOriginAssistantCLIRequest(t, `{"command":"doctor"}`)
			r.Header.Set("Origin", "https://evil.example")
			return r
		}, http.StatusForbidden},
		{"disallowed_cmd", func() *http.Request {
			return newSameOriginAssistantCLIRequest(t, `{"command":"service_upgrade"}`)
		}, http.StatusBadRequest},
		{"flag_injection_why", func() *http.Request {
			return newSameOriginAssistantCLIRequest(t, `{"command":"why","arg":"--help"}`)
		}, http.StatusBadRequest},
		{"unknown_field", func() *http.Request {
			return newSameOriginAssistantCLIRequest(t, `{"command":"doctor","shell":true}`)
		}, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, tc.req())
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}

	// Success + bounded 16 KiB truncation
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, newSameOriginAssistantCLIRequest(t, `{"command":"episode_report","arg":"ep-live-123"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var cliResp surfaceAssistantCLIReply
	if err := json.Unmarshal(rec.Body.Bytes(), &cliResp); err != nil {
		t.Fatalf("decode cli reply: %v", err)
	}
	if cliResp.Schema != SurfaceAssistantCLISchema || !cliResp.Result.OK {
		t.Fatalf("unexpected cli reply: %+v", cliResp)
	}
	if strings.Join(capturedArgs, " ") != "episode report ep-live-123" {
		t.Fatalf("capturedArgs = %v", capturedArgs)
	}
	if !cliResp.Result.Truncated || !strings.HasSuffix(cliResp.Result.Output, "... [truncated]") {
		t.Fatalf("expected truncated output, got truncated=%v len=%d", cliResp.Result.Truncated, len(cliResp.Result.Output))
	}
	if len(cliResp.Result.Output) > maxAssistantCLIOutputBytes+32 {
		t.Fatalf("output exceeded 16 KiB bound: %d", len(cliResp.Result.Output))
	}
}

func TestSurfaceAssistantCLIIntentEnrichmentAndPersistence(t *testing.T) {
	// Conversational "why is..." must NOT trigger CLI why command.
	if cmds := detectAssistantCLIIntents("Why is my schedule paused?"); len(cmds) != 0 {
		t.Fatalf("conversational why question should not trigger CLI: %+v", cmds)
	}
	// Explicit CLI-style why ref DOES trigger.
	if cmds := detectAssistantCLIIntents("ailang-worldd why ep-live-123"); len(cmds) != 1 || cmds[0].Command != "why" || cmds[0].Arg != "ep-live-123" {
		t.Fatalf("explicit why ref not detected: %+v", cmds)
	}

	d := newAppRunsTestDaemon(t)
	seedAssistantLiveState(t, d)
	var ran [][]string
	d.assistantCLIRunner = func(_ context.Context, args []string) (string, error) {
		ran = append(ran, append([]string(nil), args...))
		return "CLI_OK: " + strings.Join(args, " "), nil
	}
	h := d.Handler()

	// 1. Instant mode with intent-driven doctor + episode report persists outputs/cli_*.txt and includes in reply
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, newSameOriginAssistantRequest(t, `{"prompt":"Please run doctor and episode report ep-live-assistant-test","engine":"instant"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var resp surfaceAssistantReply
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode reply: %v", err)
	}
	if len(resp.CLIResults) != 2 {
		t.Fatalf("expected 2 CLI results, got %+v", resp.CLIResults)
	}
	if !strings.Contains(resp.ReplyMarkdown, "CLI_OK: doctor") || !strings.Contains(resp.ReplyMarkdown, "CLI_OK: episode report ep-live-assistant-test") {
		t.Fatalf("instant reply missing CLI output:\n%s", resp.ReplyMarkdown)
	}
	// Verify cli_doctor.txt & cli_episode_report.txt persisted in world/app-run/v1 outputs
	outputNames := map[string]bool{}
	for _, o := range resp.Run.Outputs {
		outputNames[o.Name] = true
	}
	if !outputNames["cli_doctor.txt"] || !outputNames["cli_episode_report.txt"] {
		t.Fatalf("expected cli_doctor.txt and cli_episode_report.txt in run outputs, got %+v", resp.Run.Outputs)
	}
	// Verify cli_inspect Action Cards present and have Watch & Learn how_to + ui_target
	hasCLIAction := false
	for _, a := range resp.Actions {
		if a.Kind == "cli_inspect" && a.Command == "doctor" {
			hasCLIAction = true
			if a.HowTo == "" || a.UITarget == nil || a.UITarget.Selector == "" {
				t.Fatalf("cli_inspect action missing how_to or ui_target: %+v", a)
			}
		}
	}
	if !hasCLIAction {
		t.Fatalf("missing cli_inspect doctor action card: %+v", resp.Actions)
	}

	// 2. LLM prompt receives bounded CLI outputs & A2UI instructions
	var capturedPrompt string
	d.assistantRunner = func(_ context.Context, _ string, prompt string) (string, error) {
		capturedPrompt = prompt
		return "Doctor looks healthy.", nil
	}
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, newSameOriginAssistantRequest(t, `{"prompt":"Check health","engine":"agy","cli_commands":[{"command":"service_status"}]}`))
	if rec2.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec2.Code, rec2.Body.String())
	}
	for _, want := range []string{"Read-Only World CLI Inspection Outputs:", "CLI_OK: service status", "world-a2ui"} {
		if !strings.Contains(capturedPrompt, want) {
			t.Fatalf("LLM prompt missing %q", want)
		}
	}
}

func TestSurfaceAssistantA2UICardExtractionAndStripping(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	seedAssistantLiveState(t, d)
	d.assistantRunner = func(_ context.Context, _ string, _ string) (string, error) {
		return "Here is the live breakdown:\n\n```world-a2ui\n" +
			`{"title":"Schedule Audit","subtitle":"Live snapshot","badge":"world/a2ui-view/v1","kpis":[{"label":"Paused","value":"1","tone":"warn"},{"label":"Active","value":"1","tone":"ok"}],"checklist":[{"label":"Resume world-ui-polish","status":"warn","detail":"circuit breaker tripped"}],"table":{"columns":["ID","State"],"rows":[["world-ui-polish","paused"],["docs-nightly","active"]]}}` +
			"\n```\n\nLet me know if you want to resume it.", nil
	}
	h := d.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, newSameOriginAssistantRequest(t, `{"prompt":"Audit schedules","engine":"agy"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var resp surfaceAssistantReply
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode reply: %v", err)
	}
	if strings.Contains(resp.ReplyMarkdown, "world-a2ui") || strings.Contains(resp.ReplyMarkdown, `"Schedule Audit"`) {
		t.Fatalf("raw world-a2ui fence was not stripped from reply_markdown:\n%s", resp.ReplyMarkdown)
	}
	if !strings.Contains(resp.ReplyMarkdown, "Here is the live breakdown:") || !strings.Contains(resp.ReplyMarkdown, "Let me know if you want to resume it.") {
		t.Fatalf("prose around world-a2ui fence was lost:\n%s", resp.ReplyMarkdown)
	}
	if len(resp.A2UICards) != 1 {
		t.Fatalf("expected 1 parsed A2UI card, got %+v", resp.A2UICards)
	}
	card := resp.A2UICards[0]
	if card.Title != "Schedule Audit" || len(card.KPIs) != 2 || len(card.Checklist) != 1 || card.Table == nil || len(card.Table.Rows) != 2 {
		t.Fatalf("unexpected parsed A2UI card: %+v", card)
	}
}

func TestSurfaceAssistantBuildNewWorldAppLauncher(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	seedAssistantLiveState(t, d)
	h := d.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, newSameOriginAssistantRequest(t, `{"prompt":"Build a new world app for release notes","engine":"instant"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var resp surfaceAssistantReply
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode reply: %v", err)
	}

	var buildCard *AssistantAction
	for i := range resp.Actions {
		a := &resp.Actions[i]
		if a.Kind == "episode_launch" && strings.Contains(a.Label, "Build a New World App") {
			buildCard = a
			break
		}
	}
	if buildCard == nil {
		t.Fatalf("missing Build a New World App episode_launch action card: %+v", resp.Actions)
	}
	if buildCard.Preset != "world-ui-polish" {
		t.Fatalf("expected ailang-world repo preset world-ui-polish, got %q", buildCard.Preset)
	}
	for _, want := range []string{"world/app-run/v1", "#apps", "w-mcp-app-marketplace-and-browser-confinement.md", "release notes"} {
		if !strings.Contains(buildCard.Task, want) {
			t.Fatalf("build app task brief missing %q:\n%s", want, buildCard.Task)
		}
	}
	if buildCard.HowTo == "" || buildCard.UITarget == nil || buildCard.UITarget.Selector == "" {
		t.Fatalf("build app card missing Watch & Learn how_to/ui_target: %+v", buildCard)
	}
	if len(resp.A2UICards) == 0 || resp.A2UICards[0].Title != "New World App Blueprint" {
		t.Fatalf("expected New World App Blueprint A2UI card, got %+v", resp.A2UICards)
	}
}

func TestAssistantClaudeToken(t *testing.T) {
	for _, tc := range []struct {
		name, engine, screen, success, order, used string
		absent                                     bool
	}{
		{"claude", "claude", "", "claude", "claude:no\n", "claude", false},
		{"absent", "claude", "", "", "", "instant", true},
		{"codex", "codex", "", "codex", "codex:no\n", "codex", false},
		{"agy", "agy", "", "agy", "agy:no\n", "agy", false},
		{"auto", "auto", "", "claude", "agy:no\ncodex:no\nclaude:no\n", "claude", false},
		{"screenshot", "auto", "fixture.png", "claude", "codex:yes\nagy:no\nclaude:no\n", "claude", false},
		{"auto-absent", "auto", "", "", "agy:no\ncodex:no\n", "instant", true},
		{"screenshot-absent", "auto", "fixture.png", "", "codex:yes\nagy:no\n", "instant", true},
		{"first-agy", "auto", "", "agy", "agy:no\n", "agy", false},
		{"first-codex", "auto", "fixture.png", "codex", "codex:yes\n", "codex", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newAppRunsTestDaemon(t)
			root := t.TempDir()
			t.Setenv("HOME", root)
			t.Setenv("PATH", root)
			t.Setenv(claudeTokenKey, "")
			t.Setenv("FIXTURE_LOG", filepath.Join(root, "observed"))
			t.Setenv("FIXTURE_SUCCESS", tc.success)
			for _, engine := range []string{"claude", "codex", "agy"} {
				script := `#!/bin/sh
engine=${0##*/}
image=no
for arg in "$@"; do [ "$arg" = "-i" ] && image=yes; done
printf '%s:%s\n' "$engine" "$image" >> "$FIXTURE_LOG"
if [ "$engine" = claude ]; then
    [ "$CLAUDE_CODE_OAUTH_TOKEN" = fake-token.fixture ] || exit 1
else
    [ -z "$CLAUDE_CODE_OAUTH_TOKEN" ] || exit 1
fi
[ "$engine" = "$FIXTURE_SUCCESS" ] || exit 1
printf success
`
				scheduleTestOK(t, os.WriteFile(filepath.Join(root, engine), []byte(script), 0700))
			}
			lookups := 0
			d.claudeTokenLookup = func() (string, string) {
				lookups++
				if !strings.HasPrefix(tc.used, "claude") && !tc.absent {
					t.Fatal("unexpected lookup")
				}
				if tc.absent {
					return "", "absent"
				}
				return fixtureClaudeToken()
			}
			if tc.name == "claude" {
				t.Setenv(claudeTokenKey, "fake-inherited")
			}
			reply, used, note := d.runAssistantEngine(boundedTestContext(t), validatedAssistantRequest{Engine: tc.engine, Prompt: "check"}, AssistantSnapshot{}, nil, nil, "instant fixture", tc.screen)
			raw, err := os.ReadFile(os.Getenv("FIXTURE_LOG"))
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if string(raw) != tc.order || used != tc.used {
				t.Fatal("assistant engine sequence mismatch")
			}
			if tc.absent {
				if reply != "instant fixture" || !strings.HasSuffix(note, absentClaudeRemedy+")") || lookups != 1 {
					t.Fatal("complete fallback remedy required")
				}
			} else {
				wantLookups := 0
				if tc.used == "claude" {
					wantLookups = 1
				}
				if reply != "success" || note != "" || lookups != wantLookups {
					t.Fatal("assistant child or lookup mismatch")
				}
			}
		})
	}
	err := fmt.Errorf("wrapped: %w", &claudeTokenError{state: "insecure"})
	want := strings.Replace(absentClaudeRemedy, "is absent", "is insecure", 1) + "; chmod 600 ~/.config/ailang/secrets.env"
	if formatAssistantFallbackError("claude", err) != want {
		t.Fatal("wrapped remedy truncated")
	}
}

func TestSurfaceAssistantSnapshotIncludesScheduleAutonomy(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	d.approveNow = func() int64 { return now.Unix() }

	st, err := d.scheduleStore()
	if err != nil {
		t.Fatalf("scheduleStore: %v", err)
	}
	spec := approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "nightly-docs",
		Name:            "Nightly Docs",
		Preset:          "world-agy",
		Task:            "Update docs",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    3600,
		DeliveryMode:    approval.DeliveryModeAutoDraftPR,
		AllowAutonomous: true,
	}
	if _, err := st.Upsert(spec, now.Add(-24*time.Hour)); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	for i := 0; i < 10; i++ {
		ts := now.Add(-time.Duration(11-i) * time.Hour)
		ep := fmt.Sprintf("ep-doc-%d", i)
		if err := st.RecordStart("nightly-docs", ep, ts); err != nil {
			t.Fatal(err)
		}
		if err := st.RecordFinish("nightly-docs", ep, true, 0.1, "ok", ts.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
	}

	snap := d.collectAssistantSnapshot(boundedTestContext(t))
	if len(snap.Schedules) != 1 {
		t.Fatalf("expected 1 schedule in snapshot, got %+v", snap.Schedules)
	}
	aut := snap.Schedules[0].Autonomy
	if aut.CountH0 != 10 || aut.CleanStreakH0 != 10 || aut.Hint != "promote_ready" || aut.ActionType != approval.DeliveryModeAutoDraftPR {
		t.Fatalf("unexpected assistant snapshot autonomy: %+v", aut)
	}

	md, _, _, _ := synthesizeAssistantResponse("check harm grades and autonomy readiness", snap, nil, nil)
	if !strings.Contains(md, "harm(30d): H0:10/H1:0/H2:0/H3:0 (streak 10)") || !strings.Contains(md, "promote_ready") {
		t.Fatalf("assistant instant markdown missing harm summary/hint:\n%s", md)
	}
}

func TestSurfaceAssistantPromptCLICommandsMatchAllowlist(t *testing.T) {
	prompt := buildAssistantLLMPrompt(
		validatedAssistantRequest{Prompt: "what is running?"},
		AssistantSnapshot{Daemon: assistantDaemonSnapshot{Status: "running", ActiveEpisodes: []string{}, Episodes: []AssistantEpisodeSummary{}}},
		nil, nil, false, "",
	)

	re := regexp.MustCompile(`"kind":"cli_inspect","command":"([^"]+)"`)
	m := re.FindStringSubmatch(prompt)
	if len(m) != 2 {
		t.Fatalf("could not find cli_inspect command list in prompt:\n%s", prompt)
	}
	commands := strings.Split(m[1], "|")
	if len(commands) == 0 {
		t.Fatal("empty cli_inspect command list in prompt")
	}

	sampleArg := func(cmd string) string {
		switch cmd {
		case "episode_report":
			return "ep-live-123"
		case "why":
			return "ep-live-123"
		default:
			return ""
		}
	}

	seenEpisodeList := false
	for _, cmd := range commands {
		if cmd == "session_list" {
			t.Fatalf("prompt must not advertise unsupported session_list command: %v", commands)
		}
		if cmd == "episode_list" {
			seenEpisodeList = true
		}
		if _, _, err := buildAssistantCLIArgs(cmd, sampleArg(cmd)); err != nil {
			t.Errorf("prompt-advertised cli_inspect command %q rejected by buildAssistantCLIArgs: %v", cmd, err)
		}
		if !assistantail.CLICommandAllowed(cmd) {
			t.Errorf("prompt-advertised cli_inspect command %q rejected by assistantail.CLICommandAllowed", cmd)
		}
	}
	if !seenEpisodeList {
		t.Fatalf("expected episode_list in prompt cli_inspect commands, got %v", commands)
	}

	// Verify session_list is rejected by both Go allowlist and AILANG policy mirror.
	if _, _, err := buildAssistantCLIArgs("session_list", ""); err == nil {
		t.Fatal("expected buildAssistantCLIArgs to reject session_list")
	}
	if assistantail.CLICommandAllowed("session_list") {
		t.Fatal("expected assistantail.CLICommandAllowed to reject session_list")
	}
	if _, _, err := buildAssistantCLIArgs("episode_list", "extra"); err == nil {
		t.Fatal("expected buildAssistantCLIArgs to reject episode_list with argument")
	}

	// Verify prompt instructs assistant to answer directly from episode info and not launch merely to inspect.
	for _, want := range []string{
		"Do NOT propose an `episode_launch` merely to look up",
		"Never hand the operator `cli_inspect` cards for information that is already present",
		"an unexpired session credential does NOT mean an episode is running",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("LLM prompt missing guidance %q", want)
		}
	}
}

func TestSurfaceAssistantEnrichedEpisodeSnapshotAndEpisodeListTool(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	now := time.Date(2026, 12, 26, 23, 0, 0, 0, time.UTC)
	d.approveNow = func() int64 { return now.Unix() }

	worldDir := filepath.Dir(filepath.Clean(d.cfg.DBPath))
	credPath := filepath.Join(worldDir, "credentials.db")
	d.credentialsPath = credPath
	wr, err := store.OpenCredentials(credPath)
	if err != nil {
		t.Fatal(err)
	}
	ctx := boundedTestContext(t)

	// 1. Running episode (app pinned, BeginEpisodeLaunch called, no ended launch yet).
	appPresetBytes := `{"name":"email-preset","app":{"name":"email","version":2}}`
	if err := wr.MintSessionWithStart(ctx, store.SessionRow{
		CredentialID: "secret-cred-token-running-0001",
		EpisodeID:    "ep-running",
		GrantsJSON:   `[{"effect":"Workspace.Read","scope":"secret-grant-scope","budget":500}]`,
		CreatedAt:    now.Add(-5 * time.Minute).Unix(),
		ExpiresAt:    now.Add(1 * time.Hour).Unix(),
	}, &store.EpisodeStart{
		Schema:    "world/episode-start/v1",
		Episode:   "ep-running",
		StartedAt: now.Add(-5 * time.Minute).Format(time.RFC3339),
		Preset:    store.StartPreset{Name: "email-preset", Bytes: appPresetBytes},
		Agent:     "claude",
		Task:      &store.StartTask{Title: "Add table view", SHA256: "sha256:" + strings.Repeat("1", 64)},
		TTLS:      3600,
	}); err != nil {
		t.Fatal(err)
	}
	if err := wr.BeginEpisodeLaunch(ctx, "ep-running"); err != nil {
		t.Fatal(err)
	}

	// 2. Awaiting review episode (clean exit 0, unexpired session, no finish record).
	if err := wr.MintSessionWithStart(ctx, store.SessionRow{
		CredentialID: "secret-cred-token-review-0002",
		EpisodeID:    "ep-awaiting-review",
		GrantsJSON:   `[{"effect":"Workspace.Write","scope":"secret-grant-scope","budget":500}]`,
		CreatedAt:    now.Add(-15 * time.Minute).Unix(),
		ExpiresAt:    now.Add(1 * time.Hour).Unix(),
	}, &store.EpisodeStart{
		Schema:    "world/episode-start/v1",
		Episode:   "ep-awaiting-review",
		StartedAt: now.Add(-15 * time.Minute).Format(time.RFC3339),
		Preset:    store.StartPreset{Name: "ailang-world", Bytes: `{}`},
		Agent:     "agy",
		Task:      &store.StartTask{Title: "Fix launch binding", SHA256: "sha256:" + strings.Repeat("2", 64)},
		TTLS:      3600,
	}); err != nil {
		t.Fatal(err)
	}
	if err := wr.BeginEpisodeLaunch(ctx, "ep-awaiting-review"); err != nil {
		t.Fatal(err)
	}
	if err := wr.AppendEpisodeLaunch(ctx, "ep-awaiting-review", store.EpisodeLaunch{
		Mode:         "headless",
		StartedAt:    now.Add(-15 * time.Minute).Format(time.RFC3339),
		EndedAt:      now.Add(-10 * time.Minute).Format(time.RFC3339),
		Exit:         0,
		FinishReason: "exit",
	}); err != nil {
		t.Fatal(err)
	}

	// 3. Failed episode (non-zero exit, unexpired session).
	if err := wr.MintSessionWithStart(ctx, store.SessionRow{
		CredentialID: "secret-cred-token-failed-0003",
		EpisodeID:    "ep-failed",
		GrantsJSON:   `[]`,
		CreatedAt:    now.Add(-20 * time.Minute).Unix(),
		ExpiresAt:    now.Add(1 * time.Hour).Unix(),
	}, &store.EpisodeStart{
		Schema:    "world/episode-start/v1",
		Episode:   "ep-failed",
		StartedAt: now.Add(-20 * time.Minute).Format(time.RFC3339),
		Preset:    store.StartPreset{Name: "ailang-world", Bytes: `{}`},
		Agent:     "codex",
		Task:      &store.StartTask{Title: "Broken build task", SHA256: "sha256:" + strings.Repeat("3", 64)},
		TTLS:      3600,
	}); err != nil {
		t.Fatal(err)
	}
	if err := wr.BeginEpisodeLaunch(ctx, "ep-failed"); err != nil {
		t.Fatal(err)
	}
	if err := wr.AppendEpisodeLaunch(ctx, "ep-failed", store.EpisodeLaunch{
		Mode:         "headless",
		StartedAt:    now.Add(-20 * time.Minute).Format(time.RFC3339),
		EndedAt:      now.Add(-18 * time.Minute).Format(time.RFC3339),
		Exit:         2,
		FinishReason: "exit",
	}); err != nil {
		t.Fatal(err)
	}

	// 4. Finished episode (operator finish record present).
	if err := wr.MintSessionWithStart(ctx, store.SessionRow{
		CredentialID: "secret-cred-token-finished-0004",
		EpisodeID:    "ep-finished",
		GrantsJSON:   `[]`,
		CreatedAt:    now.Add(-30 * time.Minute).Unix(),
		ExpiresAt:    now.Add(1 * time.Hour).Unix(),
	}, &store.EpisodeStart{
		Schema:    "world/episode-start/v1",
		Episode:   "ep-finished",
		StartedAt: now.Add(-30 * time.Minute).Format(time.RFC3339),
		Preset:    store.StartPreset{Name: "ailang-world", Bytes: `{}`},
		Agent:     "claude",
		Task:      &store.StartTask{Title: "Landed PR task", SHA256: "sha256:" + strings.Repeat("4", 64)},
		TTLS:      3600,
	}); err != nil {
		t.Fatal(err)
	}
	if err := wr.BeginEpisodeLaunch(ctx, "ep-finished"); err != nil {
		t.Fatal(err)
	}
	if err := wr.AppendEpisodeLaunch(ctx, "ep-finished", store.EpisodeLaunch{
		Mode:         "headless",
		StartedAt:    now.Add(-30 * time.Minute).Format(time.RFC3339),
		EndedAt:      now.Add(-25 * time.Minute).Format(time.RFC3339),
		Exit:         0,
		FinishReason: "exit",
	}); err != nil {
		t.Fatal(err)
	}

	// 5. Bare unexpired session with NO launch record and NO activity -> MUST be "unknown", NOT "running".
	if err := wr.MintSession(ctx, store.SessionRow{
		CredentialID: "secret-cred-token-unknown-0005",
		EpisodeID:    "ep-bare-unexpired",
		GrantsJSON:   `[{"effect":"Workspace.Read","scope":"secret-grant-scope","budget":500}]`,
		CreatedAt:    now.Add(-2 * time.Minute).Unix(),
		ExpiresAt:    now.Add(1 * time.Hour).Unix(),
	}); err != nil {
		t.Fatal(err)
	}
	_ = wr.Close()

	// Write trusted finish record for ep-finished into the world store.
	putFinish(t, d, EpisodeFinish{
		Episode:    "ep-finished",
		Commit:     strings.Repeat("f", 40),
		Outcome:    "done",
		FinishedAt: now.Add(-24 * time.Minute).Format(time.RFC3339),
	}, finishProvenance)

	snap := d.collectAssistantSnapshot(ctx)

	// Existing active_episodes field stays []string and includes ONLY running episodes.
	if len(snap.Daemon.ActiveEpisodes) != 1 || snap.Daemon.ActiveEpisodes[0] != "ep-running" {
		t.Fatalf("ActiveEpisodes = %v, want [ep-running]", snap.Daemon.ActiveEpisodes)
	}
	if snap.Daemon.ActiveSessions != 5 {
		t.Fatalf("ActiveSessions = %d, want 5", snap.Daemon.ActiveSessions)
	}

	byID := map[string]AssistantEpisodeSummary{}
	for _, ep := range snap.Daemon.Episodes {
		byID[ep.ID] = ep
	}
	if len(byID) != 5 {
		t.Fatalf("expected 5 episode summaries, got %+v", snap.Daemon.Episodes)
	}

	if ep := byID["ep-running"]; ep.Status != "running" || ep.Preset != "email-preset" || ep.App != "email" || ep.Agent != "claude" || ep.TaskTitle != "Add table view" || ep.TaskSHA256 != "sha256:"+strings.Repeat("1", 64) || ep.ExitCode != nil || ep.EndedAt != "" {
		t.Fatalf("unexpected ep-running summary: %+v", ep)
	}
	if ep := byID["ep-awaiting-review"]; ep.Status != "awaiting_review" || ep.ExitCode == nil || *ep.ExitCode != 0 || ep.EndedAt == "" {
		t.Fatalf("unexpected ep-awaiting-review summary: %+v", ep)
	}
	if ep := byID["ep-failed"]; ep.Status != "failed" || ep.ExitCode == nil || *ep.ExitCode != 2 || ep.EndedAt == "" {
		t.Fatalf("unexpected ep-failed summary: %+v", ep)
	}
	if ep := byID["ep-finished"]; ep.Status != "finished" || ep.ExitCode == nil || *ep.ExitCode != 0 {
		t.Fatalf("unexpected ep-finished summary: %+v", ep)
	}
	if ep := byID["ep-bare-unexpired"]; ep.Status != "unknown" {
		t.Fatalf("bare unexpired session status = %q, want unknown", ep.Status)
	}

	// Never expose tokens, credential IDs, or full grants in snapshot JSON.
	rawSnap, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"secret-cred-token", "secret-grant-scope"} {
		if strings.Contains(string(rawSnap), forbidden) {
			t.Fatalf("snapshot leaked secret/grant %q:\n%s", forbidden, string(rawSnap))
		}
	}

	// Verify POST /surface/apps/assistant/cli {"command":"episode_list"} returns item 1 details and no secrets.
	h := d.Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, newSameOriginAssistantCLIRequest(t, `{"command":"episode_list"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("episode_list status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var cliResp surfaceAssistantCLIReply
	if err := json.Unmarshal(rec.Body.Bytes(), &cliResp); err != nil {
		t.Fatal(err)
	}
	if !cliResp.Result.OK {
		t.Fatalf("episode_list result not OK: %+v", cliResp.Result)
	}
	for _, want := range []string{"ep-running", "status=running", "app=email", "ep-awaiting-review", "status=awaiting_review", "ep-failed", "status=failed", "exit_code=2", "ep-finished", "status=finished", "ep-bare-unexpired", "status=unknown"} {
		if !strings.Contains(cliResp.Result.Output, want) {
			t.Errorf("episode_list output missing %q:\n%s", want, cliResp.Result.Output)
		}
	}
	if strings.Contains(cliResp.Result.Output, "secret-cred-token") || strings.Contains(cliResp.Result.Output, "secret-grant-scope") {
		t.Fatalf("episode_list output leaked secrets:\n%s", cliResp.Result.Output)
	}
}

func TestSurfaceAssistantLookBeforeAnsweringAndBackgroundRegression(t *testing.T) {
	// 1. Natural status/duplicate questions trigger read-only episode_list intent.
	for _, q := range []string{
		"is this already running?",
		"what is running?",
		"did that finish?",
		"will this duplicate?",
		"isn't this already running? I see a new launch button but worried it will duplicate",
	} {
		cmds := detectAssistantCLIIntents(q)
		found := false
		for _, c := range cmds {
			if c.Command == "episode_list" {
				found = true
			}
		}
		if !found {
			t.Errorf("detectAssistantCLIIntents(%q) = %+v, want episode_list", q, cmds)
		}
	}

	// 2. Regression test for the 2026-12-26 Background incident:
	// Phase A: Two episodes with a byte-identical task are running on the same preset.
	// Phase B: Both agents end cleanly, while both session credentials remain unexpired.
	d := newAppRunsTestDaemon(t)
	now := time.Date(2026, 12, 26, 23, 10, 0, 0, time.UTC)
	d.approveNow = func() int64 { return now.Unix() }

	worldDir := filepath.Dir(filepath.Clean(d.cfg.DBPath))
	presetsDir := filepath.Join(worldDir, "presets")
	if err := os.MkdirAll(presetsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	d.presetsDir = presetsDir
	if err := os.WriteFile(filepath.Join(presetsDir, "ailang-world.json"), []byte(`{"name":"ailang-world","repo":"ailang-world","agent":"agy","grants":[{"effect":"Workspace.Read","scope":"worktree","budget":10}]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	credPath := filepath.Join(worldDir, "credentials.db")
	d.credentialsPath = credPath
	wr, err := store.OpenCredentials(credPath)
	if err != nil {
		t.Fatal(err)
	}
	ctx := boundedTestContext(t)
	identicalTask := "Make Recent App Runs scale cleanly"
	identicalDigest, _ := surfaceTaskDigests(identicalTask)

	for i, epID := range []string{"ailang-world-2612262301", "ailang-world-2612262302"} {
		start := &store.EpisodeStart{
			Schema:    "world/episode-start/v1",
			Episode:   epID,
			StartedAt: now.Add(-time.Duration(2-i) * time.Minute).Format(time.RFC3339),
			Preset:    store.StartPreset{Name: "ailang-world", Bytes: `{}`},
			Agent:     "agy",
			Task:      &store.StartTask{Title: identicalTask, SHA256: identicalDigest},
			TTLS:      3600,
		}
		if err := wr.MintSessionWithStart(ctx, store.SessionRow{
			CredentialID: fmt.Sprintf("%064d", i+1),
			EpisodeID:    epID,
			GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":10}]`,
			CreatedAt:    now.Add(-time.Duration(2-i) * time.Minute).Unix(),
			ExpiresAt:    now.Add(1 * time.Hour).Unix(),
		}, start); err != nil {
			t.Fatal(err)
		}
		if err := wr.BeginEpisodeLaunch(ctx, epID); err != nil {
			t.Fatal(err)
		}
	}
	_ = wr.Close()

	h := d.Handler()

	// Phase A: Operator asks the exact Background question while both identical episodes are running.
	recA := httptest.NewRecorder()
	h.ServeHTTP(recA, newSameOriginAssistantRequest(t, `{"prompt":"isn't this already running? I see a new launch button for ailang-world but worried it will duplicate","engine":"instant"}`))
	if recA.Code != http.StatusOK {
		t.Fatalf("phase A status = %d: %s", recA.Code, recA.Body.String())
	}
	var respA surfaceAssistantReply
	if err := json.Unmarshal(recA.Body.Bytes(), &respA); err != nil {
		t.Fatal(err)
	}
	if respA.Summary.ActiveEpisodes != 2 {
		t.Fatalf("phase A ActiveEpisodes = %d, want 2", respA.Summary.ActiveEpisodes)
	}
	if len(respA.CLIResults) == 0 || respA.CLIResults[0].Command != "episode_list" || !respA.CLIResults[0].OK {
		t.Fatalf("phase A expected pre-answer episode_list CLIResult, got %+v", respA.CLIResults)
	}
	for _, want := range []string{"ailang-world-2612262301", "ailang-world-2612262302", "Duplicate running task detected", identicalDigest} {
		if !strings.Contains(respA.ReplyMarkdown, want) {
			t.Errorf("phase A reply missing %q:\n%s", want, respA.ReplyMarkdown)
		}
	}
	for _, act := range respA.Actions {
		if act.Kind == "episode_launch" || act.Kind == "cli_inspect" {
			t.Errorf("phase A read-only duplicate question should not emit %q card: %+v", act.Kind, act)
		}
	}

	// Also verify LLM mode receives both the enriched snapshot AND pre-fetched episode_list output before replying.
	var capturedLLMPrompt string
	d.assistantRunner = func(_ context.Context, _ string, prompt string) (string, error) {
		capturedLLMPrompt = prompt
		return "Yes — two identical episodes are already running.", nil
	}
	recLLM := httptest.NewRecorder()
	h.ServeHTTP(recLLM, newSameOriginAssistantRequest(t, `{"prompt":"is this already running?","engine":"agy"}`))
	if recLLM.Code != http.StatusOK {
		t.Fatalf("phase A LLM status = %d: %s", recLLM.Code, recLLM.Body.String())
	}
	for _, want := range []string{"Read-Only World CLI Inspection Outputs:", "world episode list (read-only)", "ailang-world-2612262301", "ailang-world-2612262302", identicalDigest} {
		if !strings.Contains(capturedLLMPrompt, want) {
			t.Errorf("LLM prompt missing pre-fetched episode info %q", want)
		}
	}
	d.assistantRunner = nil

	// Phase B: Both agents end cleanly, while both session credentials remain unexpired (+1h).
	wr2, err := store.OpenCredentials(credPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, epID := range []string{"ailang-world-2612262301", "ailang-world-2612262302"} {
		if err := wr2.AppendEpisodeLaunch(ctx, epID, store.EpisodeLaunch{
			Mode:         "headless",
			StartedAt:    now.Add(-2 * time.Minute).Format(time.RFC3339),
			EndedAt:      now.Add(-10 * time.Second).Format(time.RFC3339),
			Exit:         0,
			FinishReason: "exit",
		}); err != nil {
			t.Fatal(err)
		}
	}
	_ = wr2.Close()

	recB := httptest.NewRecorder()
	h.ServeHTTP(recB, newSameOriginAssistantRequest(t, `{"prompt":"did that finish? what is running?","engine":"instant"}`))
	if recB.Code != http.StatusOK {
		t.Fatalf("phase B status = %d: %s", recB.Code, recB.Body.String())
	}
	var respB surfaceAssistantReply
	if err := json.Unmarshal(recB.Body.Bytes(), &respB); err != nil {
		t.Fatal(err)
	}
	if respB.Summary.ActiveEpisodes != 0 {
		t.Fatalf("phase B ActiveEpisodes = %d, want 0 after both agents ended (even with unexpired sessions)", respB.Summary.ActiveEpisodes)
	}
	if !strings.Contains(respB.ReplyMarkdown, "None running right now") {
		t.Errorf("phase B reply should say none running right now:\n%s", respB.ReplyMarkdown)
	}
	if !strings.Contains(respB.ReplyMarkdown, "awaiting_review") {
		t.Errorf("phase B reply should report awaiting_review status:\n%s", respB.ReplyMarkdown)
	}
	if strings.Contains(respB.ReplyMarkdown, "Duplicate running task detected") {
		t.Errorf("phase B reply must not claim ended episodes are running duplicates:\n%s", respB.ReplyMarkdown)
	}
}
