package daemon

import (
	"encoding/json"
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

func postSurfaceSchedules(a approvalRig, body []byte, extraHeaders ...string) *httptest.ResponseRecorder {
	headers := append([]string{
		"Origin", apOrigin,
		"Sec-Fetch-Site", "same-origin",
		"Content-Type", "application/json",
	}, extraHeaders...)
	return a.serve(http.MethodPost, "/surface/schedules", apLoopback, body, headers...)
}

func getSurfaceSchedules(a approvalRig, extraHeaders ...string) *httptest.ResponseRecorder {
	return a.serve(http.MethodGet, "/surface/schedules.json", apLoopback, nil, extraHeaders...)
}

func TestSurfaceSchedulesGetAndUsage(t *testing.T) {
	a, _, presetSHA := setupEpisodeLaunchRig(t)
	base := time.Unix(a.d.approveNow(), 0).UTC()

	spec := approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "morning-digest",
		Name:            "Morning Digest",
		Preset:          "demo-preset",
		PresetSHA256:    presetSHA,
		Task:            "Summarize unread messages",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    3600,
		AllowAutonomous: true,
		Quotas: approval.QuotaPolicy{
			Daily:   approval.QuotaWindow{MaxRuns: 4, MaxCostUSD: 5.0},
			Weekly:  approval.QuotaWindow{MaxRuns: 15, MaxCostUSD: 20.0},
			Monthly: approval.QuotaWindow{MaxRuns: 50, MaxCostUSD: 60.0},
		},
	}
	if _, err := a.d.schedules.Upsert(spec, base); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	// Seed one run today ($1.25) and one run 3 days ago ($2.50).
	_ = a.d.schedules.RecordStart("morning-digest", "ep-old", base.Add(-72*time.Hour))
	_ = a.d.schedules.RecordFinish("morning-digest", "ep-old", true, 2.50, "", base.Add(-72*time.Hour+time.Minute))
	_ = a.d.schedules.RecordStart("morning-digest", "ep-today", base.Add(-5*time.Minute))
	_ = a.d.schedules.RecordFinish("morning-digest", "ep-today", true, 1.25, "", base.Add(-4*time.Minute))

	// Cookie and Authorization headers must be refused on GET as well.
	requireRefusal(t, "get cookie", getSurfaceSchedules(a, "Cookie", "sid=abc"), http.StatusForbidden, "Forbidden")
	requireRefusal(t, "get auth", getSurfaceSchedules(a, "Authorization", "Bearer tok"), http.StatusForbidden, "Forbidden")

	rec := getSurfaceSchedules(a)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	var resp surfaceSchedulesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Schema != SurfaceSchedulesSchema {
		t.Fatalf("schema = %q, want %q", resp.Schema, SurfaceSchedulesSchema)
	}
	if len(resp.Schedules) != 1 {
		t.Fatalf("schedules len = %d, want 1", len(resp.Schedules))
	}
	item := resp.Schedules[0]
	if item.Spec.ID != "morning-digest" || !item.Spec.AllowAutonomous {
		t.Fatalf("unexpected spec: %+v", item.Spec)
	}
	if item.Usage.DailyRuns != 1 || item.Usage.WeeklyRuns != 2 || item.Usage.MonthlyRuns != 2 {
		t.Fatalf("unexpected run usage: %+v", item.Usage)
	}
	if item.Usage.DailyCostUSD != 1.25 || item.Usage.WeeklyCostUSD != 3.75 || item.Usage.MonthlyCostUSD != 3.75 {
		t.Fatalf("unexpected cost usage: %+v", item.Usage)
	}
}

func TestSurfaceSchedulesPostGuardsAndCRUD(t *testing.T) {
	a, _, presetSHA := setupEpisodeLaunchRig(t)
	now := a.d.approveNow()

	upsertBody, _ := json.Marshal(map[string]any{
		"v":      1,
		"action": "upsert",
		"spec": map[string]any{
			"id":           "hourly-check",
			"name":         "Hourly Check",
			"preset":       "demo-preset",
			"task":         "Run health checks",
			"trigger_kind": "interval",
			"every_seconds": 3600,
			"quotas": map[string]any{
				"daily": map[string]any{"max_runs": 1, "max_cost_usd": 5.0},
			},
		},
	})

	// Cookie and Authorization refusal -> 403.
	requireRefusal(t, "post cookie", postSurfaceSchedules(a, upsertBody, "Cookie", "sid=1"), http.StatusForbidden, "Forbidden")
	requireRefusal(t, "post auth", postSurfaceSchedules(a, upsertBody, "Authorization", "Bearer x"), http.StatusForbidden, "Forbidden")

	// Cross-origin refusal -> 403.
	recBadOrigin := a.serve(http.MethodPost, "/surface/schedules", apLoopback, upsertBody,
		"Origin", "https://evil.example", "Sec-Fetch-Site", "cross-site", "Content-Type", "application/json")
	requireRefusal(t, "cross origin", recBadOrigin, http.StatusForbidden, "CrossOrigin")

	// 1. Upsert (omitting preset_sha256 -> auto-resolved from presetsDir).
	recUpsert := postSurfaceSchedules(a, upsertBody)
	if recUpsert.Code != http.StatusOK {
		t.Fatalf("upsert status = %d, want 200; body=%s", recUpsert.Code, recUpsert.Body.String())
	}
	stored, ok := a.d.schedules.Get("hourly-check")
	if !ok {
		t.Fatal("schedule hourly-check not found after upsert")
	}
	if stored.Spec.PresetSHA256 != presetSHA {
		t.Fatalf("PresetSHA256 = %q, want %q", stored.Spec.PresetSHA256, presetSHA)
	}

	// 2. Pause.
	recPause := postSurfaceSchedules(a, []byte(`{"v":1,"action":"pause","id":"hourly-check","reason":"maintenance"}`))
	if recPause.Code != http.StatusOK {
		t.Fatalf("pause status = %d, want 200; body=%s", recPause.Code, recPause.Body.String())
	}
	stored, _ = a.d.schedules.Get("hourly-check")
	if !stored.Paused || stored.PauseReason != "maintenance" {
		t.Fatalf("expected paused with reason maintenance, got %+v", stored)
	}

	// 3. Resume.
	recResume := postSurfaceSchedules(a, []byte(`{"v":1,"action":"resume","id":"hourly-check"}`))
	if recResume.Code != http.StatusOK {
		t.Fatalf("resume status = %d, want 200; body=%s", recResume.Code, recResume.Body.String())
	}
	stored, _ = a.d.schedules.Get("hourly-check")
	if stored.Paused || stored.PauseReason != "" {
		t.Fatalf("expected resumed, got %+v", stored)
	}

	// 4. Run-now without allowance -> 403 AllowanceRequired.
	var launched []episodeLaunchExec
	a.d.episodeLauncher = func(req episodeLaunchExec) error {
		launched = append(launched, req)
		return nil
	}
	recNoAl := postSurfaceSchedules(a, []byte(`{"v":1,"action":"run-now","id":"hourly-check"}`))
	requireRefusal(t, "run-now without allowance", recNoAl, http.StatusForbidden, "AllowanceRequired")
	if len(launched) != 0 {
		t.Fatal("launcher must not be called without active standing allowance")
	}

	// 5. Grant standing allowance, run-now succeeds -> 202 Accepted.
	seedStandingAllowance(t, a, "demo-preset", presetSHA, 5, now+86400)
	recRun := postSurfaceSchedules(a, []byte(`{"v":1,"action":"run-now","id":"hourly-check"}`))
	if recRun.Code != http.StatusAccepted {
		t.Fatalf("run-now status = %d, want 202; body=%s", recRun.Code, recRun.Body.String())
	}
	if len(launched) != 1 {
		t.Fatalf("launched count = %d, want 1", len(launched))
	}
	stored, _ = a.d.schedules.Get("hourly-check")
	if stored.ActiveEpisode == "" || stored.LastOutcome != schedule.OutcomeRunning {
		t.Fatalf("expected recorded start, got %+v", stored)
	}

	// 6. Second run-now hits daily quota (max_runs=1) -> 403 QuotaExceeded.
	recQuota := postSurfaceSchedules(a, []byte(`{"v":1,"action":"run-now","id":"hourly-check"}`))
	requireRefusal(t, "run-now quota exceeded", recQuota, http.StatusForbidden, "QuotaExceeded")

	// 7. Remove.
	recRemove := postSurfaceSchedules(a, []byte(`{"v":1,"action":"remove","id":"hourly-check"}`))
	if recRemove.Code != http.StatusOK {
		t.Fatalf("remove status = %d, want 200; body=%s", recRemove.Code, recRemove.Body.String())
	}
	if _, ok := a.d.schedules.Get("hourly-check"); ok {
		t.Fatal("schedule should be removed")
	}
}

func TestSchedulerTickBehavior(t *testing.T) {
	a, presetsDir, presetSHA := setupEpisodeLaunchRig(t)
	base := time.Unix(a.d.approveNow(), 0).UTC()
	seedStandingAllowance(t, a, "demo-preset", presetSHA, 10, base.Unix()+86400*7)

	var launched []episodeLaunchExec
	a.d.episodeLauncher = func(req episodeLaunchExec) error {
		launched = append(launched, req)
		return nil
	}

	makeSpec := func(id string, maxDaily int) approval.ScheduleSpec {
		return approval.ScheduleSpec{
			Schema:       approval.ScheduleSchema,
			ID:           id,
			Name:         "Sched " + id,
			Preset:       "demo-preset",
			PresetSHA256: presetSHA,
			Task:         "Automated check for " + id,
			TriggerKind:  approval.TriggerInterval,
			EverySeconds: 600,
			Quotas: approval.QuotaPolicy{
				Daily: approval.QuotaWindow{MaxRuns: maxDaily},
			},
			CircuitBreaker: approval.CircuitBreakerPolicy{
				MaxConsecutiveFailures: 2,
				PauseOnDrift:           true,
			},
		}
	}

	// 1. Due schedule fires on tick.
	if _, err := a.d.schedules.Upsert(makeSpec("due-ok", 5), base); err != nil {
		t.Fatal(err)
	}
	// 2. Paused schedule is skipped.
	if _, err := a.d.schedules.Upsert(makeSpec("paused-one", 5), base); err != nil {
		t.Fatal(err)
	}
	if _, err := a.d.schedules.SetPaused("paused-one", true, "operator paused", base); err != nil {
		t.Fatal(err)
	}
	// 3. Quota-exhausted schedule is skipped.
	if _, err := a.d.schedules.Upsert(makeSpec("quota-hit", 1), base); err != nil {
		t.Fatal(err)
	}
	_ = a.d.schedules.RecordStart("quota-hit", "ep-q1", base.Add(1*time.Minute))
	_ = a.d.schedules.RecordFinish("quota-hit", "ep-q1", true, 0.1, "", base.Add(2*time.Minute))

	// 4. Overlapping schedule with live session in credentials.db is skipped.
	if _, err := a.d.schedules.Upsert(makeSpec("overlap-live", 5), base); err != nil {
		t.Fatal(err)
	}
	_ = a.d.schedules.RecordStart("overlap-live", "ep-live-1", base.Add(1*time.Minute))
	wr, err := store.OpenCredentials(a.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	dueAt := base.Add(20 * time.Minute)
	if err := wr.MintSession(boundedTestContext(t), store.SessionRow{
		CredentialID: strings.Repeat("2", 64),
		EpisodeID:    "ep-live-1",
		GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":10}]`,
		CreatedAt:    base.Unix(),
		ExpiresAt:    dueAt.Add(time.Hour).Unix(),
	}); err != nil {
		_ = wr.Close()
		t.Fatal(err)
	}
	_ = wr.Close()

	// Run tick at dueAt: only due-ok should launch.
	a.d.runSchedulerTick(boundedTestContext(t), dueAt)
	if len(launched) != 1 {
		t.Fatalf("launched = %d, want 1 (only due-ok); got %+v", len(launched), launched)
	}
	recDue, _ := a.d.schedules.Get("due-ok")
	if recDue.ActiveEpisode == "" || recDue.LastOutcome != schedule.OutcomeRunning {
		t.Fatalf("due-ok should be recorded running, got %+v", recDue)
	}

	// On next tick after due-ok's episode is no longer live (no session in credentials.db),
	// due-ok should reconcile to finished, then fire again if due.
	// First test drift: modify preset file on disk so currentSHA != presetSHA -> auto-pauses due-ok!
	if err := os.WriteFile(filepath.Join(presetsDir, "demo-preset.json"), []byte(testLaunchPresetJSON+"\n// drifted"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.d.runSchedulerTick(boundedTestContext(t), dueAt.Add(20*time.Minute))
	if len(launched) != 1 {
		t.Fatalf("expected no launch after preset drift, got %d launches", len(launched))
	}
	recDrifted, _ := a.d.schedules.Get("due-ok")
	if !recDrifted.Paused || !strings.Contains(recDrifted.PauseReason, "drift") {
		t.Fatalf("expected due-ok auto-paused on drift, got %+v", recDrifted)
	}
	if recDrifted.LastOutcome != schedule.OutcomeOK || recDrifted.ActiveEpisode != "" {
		t.Fatalf("expected previous active episode reconciled to ok, got %+v", recDrifted)
	}
}
