package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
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

	"github.com/sunholo-data/ailang-world/host/approval"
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
	if err := wr.MintSession(ctx, store.SessionRow{
		CredentialID: strings.Repeat("a", 64),
		EpisodeID:    "ep-live-assistant-test",
		GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":10}]`,
		CreatedAt:    now - 60,
		ExpiresAt:    now + 3600,
	}); err != nil {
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
	wantAgyArgs := []string{"-p", "hello", "--disable-slash-commands", "--output-format", "text", "--print-timeout", "55s"}
	if len(agyArgs) != len(wantAgyArgs) {
		t.Fatalf("agy args = %v, want %v", agyArgs, wantAgyArgs)
	}
	for i := range wantAgyArgs {
		if agyArgs[i] != wantAgyArgs[i] {
			t.Fatalf("agy args[%d] = %q, want %q (all: %v)", i, agyArgs[i], wantAgyArgs[i], agyArgs)
		}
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
