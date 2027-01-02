package daemon

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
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

	_, err := a.d.schedules.SetBlocked(spec.ID, "quota", "daily", base)
	scheduleTestOK(t, err)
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
	if item.Blocked != (schedule.BlockState{Kind: "quota", Detail: "daily", SinceUnix: base.Unix()}) || !strings.Contains(rec.Body.String(), `"blocked"`) {
		t.Fatalf("blocked view: %s", rec.Body.String())
	}
	_, err = a.d.schedules.SetBlocked(spec.ID, "", "", base)
	scheduleTestOK(t, err)
	if strings.Contains(getSurfaceSchedules(a).Body.String(), `"blocked"`) {
		t.Fatal("zero blocked key emitted")
	}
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
			"id":            "hourly-check",
			"name":          "Hourly Check",
			"preset":        "demo-preset",
			"task":          "Run health checks",
			"trigger_kind":  "interval",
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
	scheduleTestOK(t, a.d.schedules.RecordFinish("hourly-check", stored.ActiveEpisode, true, 0, "episode completed", time.Unix(now, 0)))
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

	for _, id := range []string{"lowered-limit", "cooldown"} {
		spec := makeSpec(id, 5)
		if id == "cooldown" {
			spec.CircuitBreaker.CooldownSeconds = 3600
		}
		_, err := a.d.schedules.Upsert(spec, base)
		scheduleTestOK(t, err)
		scheduleTestOK(t, a.d.schedules.RecordStart(id, "ep-failed", base))
		scheduleTestOK(t, a.d.schedules.RecordFinish(id, "ep-failed", false, 0, "failure", base))
		if id == "lowered-limit" {
			spec.CircuitBreaker.MaxConsecutiveFailures = 1
			_, err = a.d.schedules.Upsert(spec, base)
			scheduleTestOK(t, err)
		}
	}

	// Run tick at dueAt: only due-ok should launch.
	a.d.runSchedulerTick(boundedTestContext(t), dueAt)
	if len(launched) != 1 {
		t.Fatalf("launched = %d, want 1 (only due-ok)", len(launched))
	}
	for id, want := range map[string]schedule.BlockState{
		"quota-hit":     {Kind: "quota", Detail: "daily", SinceUnix: dueAt.Unix()},
		"overlap-live":  {Kind: "overlap", Detail: "ep-live-1", SinceUnix: dueAt.Unix()},
		"lowered-limit": {Kind: "breaker_limit", Detail: "1", SinceUnix: dueAt.Unix()},
		"cooldown":      {Kind: "cooldown", Detail: fmt.Sprint(base.Unix() + 3600), SinceUnix: dueAt.Unix()},
	} {
		rec, _ := a.d.schedules.Get(id)
		if rec.Blocked != want {
			t.Fatalf("%s blocked=%+v want %+v", id, rec.Blocked, want)
		}
	}
	recDue, _ := a.d.schedules.Get("due-ok")
	if recDue.ActiveEpisode == "" || recDue.LastOutcome != schedule.OutcomeRunning {
		t.Fatalf("due-ok should be recorded running, got %+v", recDue)
	}

	// Seed an expired session for due-ok's active episode so reconciliation sees
	// it as a completed (minted + expired) episode rather than a pre-mint crash.
	wrDone, err := store.OpenCredentials(a.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := wrDone.MintSessionWithStart(boundedTestContext(t), store.SessionRow{
		CredentialID: strings.Repeat("3", 64),
		EpisodeID:    recDue.ActiveEpisode,
		GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":10}]`,
		CreatedAt:    dueAt.Unix(),
		ExpiresAt:    dueAt.Add(5 * time.Minute).Unix(),
	}, successfulScheduleStart(recDue.ActiveEpisode)); err != nil {
		_ = wrDone.Close()
		t.Fatal(err)
	}
	_ = wrDone.Close()

	// On next tick after due-ok's episode is no longer live (session expired),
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

func TestSchedulerTickAutoPresentsReviewBrief(t *testing.T) {
	a, _, presetSHA := setupEpisodeLaunchRig(t)
	base := time.Unix(a.d.approveNow(), 0).UTC()

	spec := approval.ScheduleSpec{
		Schema:       approval.ScheduleSchema,
		ID:           "nightly-audit",
		Name:         "Nightly Audit",
		Preset:       "demo-preset",
		PresetSHA256: presetSHA,
		Task:         "Audit repo health",
		TriggerKind:  approval.TriggerInterval,
		EverySeconds: 3600,
	}
	if _, err := a.d.schedules.Upsert(spec, base); err != nil {
		t.Fatal(err)
	}
	const epID = "sched-20261208t120000z-a1b2c3d4"
	if err := a.d.schedules.RecordStart("nightly-audit", epID, base); err != nil {
		t.Fatal(err)
	}

	// Seed an expired session row in credentials.db -> runSchedulerTick
	// reconciles epID as completed (ok) and synthesizes + persists a review-brief view.
	ctx := boundedTestContext(t)
	wr, err := store.OpenCredentials(a.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := wr.MintSessionWithStart(ctx, store.SessionRow{
		CredentialID: strings.Repeat("4", 64),
		EpisodeID:    epID,
		GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":10}]`,
		CreatedAt:    base.Unix(),
		ExpiresAt:    base.Add(30 * time.Second).Unix(),
	}, successfulScheduleStart(epID)); err != nil {
		_ = wr.Close()
		t.Fatal(err)
	}
	_ = wr.Close()

	a.d.runSchedulerTick(ctx, base.Add(2*time.Minute))

	rec, ok := a.d.schedules.Get("nightly-audit")
	if !ok {
		t.Fatal("schedule nightly-audit not found")
	}
	if rec.ActiveEpisode != "" || rec.LastOutcome != schedule.OutcomeOK {
		t.Fatalf("expected reconciled ok schedule, got %+v", rec)
	}

	views, err := a.d.readEpisodeViews(ctx, epID)
	if err != nil {
		t.Fatalf("readEpisodeViews: %v", err)
	}
	if len(views) != 1 {
		t.Fatalf("views len = %d, want 1", len(views))
	}
	rev := views[0]
	if rev.Purpose != "review-brief" {
		t.Fatalf("purpose = %q, want review-brief", rev.Purpose)
	}
	if rev.Revision != 1 {
		t.Fatalf("revision = %d, want 1", rev.Revision)
	}
	if rev.Actor != "scheduler" {
		t.Fatalf("actor = %q, want scheduler", rev.Actor)
	}
	if rev.View.Title != "Review Brief · Nightly Audit" {
		t.Fatalf("title = %q, want %q", rev.View.Title, "Review Brief · Nightly Audit")
	}

	raw, err := json.Marshal(rev.View)
	if err != nil {
		t.Fatalf("marshal view: %v", err)
	}
	if _, err := surface.ValidateA2UIView(raw); err != nil {
		t.Fatalf("ValidateA2UIView failed: %v", err)
	}

	// Verify expected components and export-patch hint.
	byID := map[string]surface.A2UIComponent{}
	for _, c := range rev.View.Components {
		byID[c.ID] = c
	}
	for _, id := range []string{"badge-outcome", "badge-calls", "badge-files", "badge-refusals", "checklist"} {
		if _, exists := byID[id]; !exists {
			t.Fatalf("missing expected component %q in review-brief", id)
		}
	}
	if tone, _ := byID["badge-outcome"].Props["tone"].(string); tone != "good" {
		t.Fatalf("badge-outcome tone = %q, want good", tone)
	}
	if !strings.Contains(string(raw), "ailang-worldd episode export-patch "+epID) {
		t.Fatalf("expected export-patch hint in review-brief payload: %s", string(raw))
	}

	// Calling presentFinishedScheduledEpisode again must skip (no duplicate rev 2).
	a.d.presentFinishedScheduledEpisode(ctx, rec, epID, schedule.OutcomeOK)
	viewsAfter, err := a.d.readEpisodeViews(ctx, epID)
	if err != nil {
		t.Fatalf("readEpisodeViews after dedup: %v", err)
	}
	if len(viewsAfter) != 1 || viewsAfter[0].Revision != 1 {
		t.Fatalf("expected review-brief to stay at revision 1, got %+v", viewsAfter)
	}
}

func TestSchedulerTickAutoPresentFailSoftWhenStoreNil(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	a, _, presetSHA := setupEpisodeLaunchRig(t)
	base := time.Unix(a.d.approveNow(), 0).UTC()

	spec := approval.ScheduleSpec{
		Schema:       approval.ScheduleSchema,
		ID:           "nil-store-sched",
		Name:         "Nil Store Check",
		Preset:       "demo-preset",
		PresetSHA256: presetSHA,
		Task:         "Check fail-soft behavior",
		TriggerKind:  approval.TriggerInterval,
		EverySeconds: 3600,
	}
	if _, err := a.d.schedules.Upsert(spec, base); err != nil {
		t.Fatal(err)
	}
	if err := a.d.schedules.RecordStart("nil-store-sched", "sched-20261208t120500z-deadbeef", base); err != nil {
		t.Fatal(err)
	}
	wrNil, err := store.OpenCredentials(a.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := wrNil.MintSessionWithStart(boundedTestContext(t), store.SessionRow{
		CredentialID: strings.Repeat("5", 64),
		EpisodeID:    "sched-20261208t120500z-deadbeef",
		GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":10}]`,
		CreatedAt:    base.Unix(),
		ExpiresAt:    base.Add(30 * time.Second).Unix(),
	}, successfulScheduleStart("sched-20261208t120500z-deadbeef")); err != nil {
		_ = wrNil.Close()
		t.Fatal(err)
	}
	_ = wrNil.Close()

	// The unavailable finish store holds the active episode until reads recover.
	origStore := a.d.store
	a.d.store = nil
	defer func() { a.d.store = origStore }()
	ctx := boundedTestContext(t)
	for _, offset := range []time.Duration{2 * time.Minute, 4 * time.Minute} {
		a.d.runSchedulerTick(ctx, base.Add(offset))
		rec, _ := a.d.schedules.Get("nil-store-sched")
		if rec.ActiveEpisode != "sched-20261208t120500z-deadbeef" || rec.LastOutcome != schedule.OutcomeRunning || rec.Breaker.ConsecutiveFailures != 0 {
			t.Fatalf("nil store changed running episode: %+v", rec)
		}
	}
	a.d.store = origStore
	a.d.runSchedulerTick(ctx, base.Add(5*time.Minute))

	rec, ok := a.d.schedules.Get("nil-store-sched")
	if !ok {
		t.Fatal("schedule nil-store-sched not found")
	}
	if rec.ActiveEpisode != "" || rec.LastOutcome != schedule.OutcomeOK {
		t.Fatalf("expected schedule reconciled after store recovery, got %+v", rec)
	}
}

func TestBuildScheduledReviewBriefViewFilesCapAndCost(t *testing.T) {
	rec := schedule.ScheduleRecord{
		Spec: approval.ScheduleSpec{
			ID:     "mission-loop",
			Name:   "Mission Loop",
			Preset: "demo-preset",
		},
	}
	written := make([]ReportWrite, 0, 15)
	for i := 1; i <= 15; i++ {
		written = append(written, ReportWrite{
			Path: "pkg/file_" + strings.Repeat("a", 2) + "_" + string(rune('a'+i-1)) + ".go",
			Op:   "edit",
		})
	}
	rep := EpisodeReport{
		Episode:    "sched-20261208t121000z-01020304",
		TotalCalls: 7,
		Writes:     ReportWrites{Written: written},
		PlanRefusals: ReportRefusals{
			Count: 1,
		},
		Cost: &OutcomeCost{
			TokensIn:     1200,
			TokensOut:    300,
			ModelCalls:   2,
			ListPriceUSD: 0.05,
		},
	}

	view := buildScheduledReviewBriefView(rec, rep, schedule.OutcomeFailed)
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if _, err := surface.ValidateA2UIView(raw); err != nil {
		t.Fatalf("ValidateA2UIView: %v", err)
	}

	byID := map[string]surface.A2UIComponent{}
	for _, c := range view.Components {
		byID[c.ID] = c
	}
	if tone, _ := byID["badge-outcome"].Props["tone"].(string); tone != "warn" {
		t.Fatalf("badge-outcome tone = %q, want warn", tone)
	}
	if tone, _ := byID["badge-refusals"].Props["tone"].(string); tone != "warn" {
		t.Fatalf("badge-refusals tone = %q, want warn", tone)
	}
	if _, hasCost := byID["badge-cost"]; !hasCost {
		t.Fatal("expected badge-cost when rep.Cost != nil")
	}
	filesComp, hasFiles := byID["files"]
	if !hasFiles {
		t.Fatal("expected files list component")
	}
	items, _ := filesComp.Props["items"].([]any)
	if len(items) != maxScheduledReviewBriefFiles+1 {
		t.Fatalf("files list len = %d, want %d (12 + '+3 more')", len(items), maxScheduledReviewBriefFiles+1)
	}
	if last, _ := items[len(items)-1].(string); last != "+3 more" {
		t.Fatalf("last files item = %q, want '+3 more'", last)
	}
}

func TestSchedulerTickZeroSessionLaunchMarkedFailedAndTripsBreaker(t *testing.T) {
	a, _, presetSHA := setupEpisodeLaunchRig(t)
	base := time.Unix(a.d.approveNow(), 0).UTC()
	ctx := boundedTestContext(t)

	spec := approval.ScheduleSpec{
		Schema:       approval.ScheduleSchema,
		ID:           "broken-launch",
		Name:         "Broken Launch",
		Preset:       "demo-preset",
		PresetSHA256: presetSHA,
		Task:         "Verify zero-session launch fails",
		TriggerKind:  approval.TriggerInterval,
		EverySeconds: 3600,
		CircuitBreaker: approval.CircuitBreakerPolicy{
			MaxConsecutiveFailures: 2,
		},
	}
	if _, err := a.d.schedules.Upsert(spec, base); err != nil {
		t.Fatal(err)
	}

	const ep1 = "sched-20261208t150000z-11111111"
	if err := a.d.schedules.RecordStart("broken-launch", ep1, base); err != nil {
		t.Fatal(err)
	}

	// Within the 120s startup grace window, 0 minted sessions must not prematurely fail.
	a.d.runSchedulerTick(ctx, base.Add(5*time.Second))
	rec, _ := a.d.schedules.Get("broken-launch")
	if rec.ActiveEpisode != ep1 || rec.LastOutcome != schedule.OutcomeRunning {
		t.Fatalf("expected schedule to remain running during startup grace window, got %+v", rec)
	}

	// After the grace window with still 0 minted sessions, reconcile as failed
	// (never false-green ok), increment breaker failures, and present a warn Review Brief.
	a.d.runSchedulerTick(ctx, base.Add(121*time.Second))
	rec, _ = a.d.schedules.Get("broken-launch")
	if rec.ActiveEpisode != "" || rec.LastOutcome != schedule.OutcomeFailed {
		t.Fatalf("expected failed outcome for zero-session launch, got %+v", rec)
	}
	if rec.Breaker.ConsecutiveFailures != 1 {
		t.Fatalf("ConsecutiveFailures = %d, want 1", rec.Breaker.ConsecutiveFailures)
	}
	views, err := a.d.readEpisodeViews(ctx, ep1)
	if err != nil {
		t.Fatalf("readEpisodeViews: %v", err)
	}
	if len(views) != 1 {
		t.Fatalf("views len = %d, want 1", len(views))
	}
	for _, c := range views[0].View.Components {
		if c.ID == "badge-outcome" {
			if tone, _ := c.Props["tone"].(string); tone != "warn" {
				t.Fatalf("badge-outcome tone = %q, want warn", tone)
			}
		}
	}

	// Second zero-session crash trips the circuit breaker (MaxConsecutiveFailures=2).
	const ep2 = "sched-20261208t150100z-22222222"
	t2 := base.Add(180 * time.Second)
	if err := a.d.schedules.RecordStart("broken-launch", ep2, t2); err != nil {
		t.Fatal(err)
	}
	a.d.runSchedulerTick(ctx, t2.Add(121*time.Second))
	rec, _ = a.d.schedules.Get("broken-launch")
	if rec.LastOutcome != schedule.OutcomeFailed || rec.Breaker.ConsecutiveFailures != 2 {
		t.Fatalf("expected 2 consecutive failures, got %+v", rec)
	}
	if !rec.Breaker.Paused || !rec.Paused {
		t.Fatalf("expected circuit breaker to pause schedule after 2 consecutive zero-session crashes, got paused=%v breaker=%+v", rec.Paused, rec.Breaker)
	}
}

func TestSchedulerTickPauseUntilFinished(t *testing.T) {
	a, _, presetSHA := setupEpisodeLaunchRig(t)
	base := time.Unix(a.d.approveNow(), 0).UTC()
	ctx := boundedTestContext(t)

	// Configure a workspace root so worktree existence can be checked.
	worktreesRoot := t.TempDir()
	a.d.cfg.WorkspaceRoot = worktreesRoot
	seedStandingAllowance(t, a, "demo-preset", presetSHA, 10, base.Unix()+86400*7)

	var launched []episodeLaunchExec
	a.d.episodeLauncher = func(req episodeLaunchExec) error {
		launched = append(launched, req)
		return nil
	}

	mintExpiredSession := func(credHexChar, epID string, createdAt, expiresAt time.Time) {
		t.Helper()
		wr, err := store.OpenCredentials(a.d.credentialsPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := wr.MintSessionWithStart(ctx, store.SessionRow{
			CredentialID: strings.Repeat(credHexChar, 64),
			EpisodeID:    epID,
			GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":10}]`,
			CreatedAt:    createdAt.Unix(),
			ExpiresAt:    expiresAt.Unix(),
		}, successfulScheduleStart(epID)); err != nil {
			_ = wr.Close()
			t.Fatal(err)
		}
		_ = wr.Close()
	}

	// 1. Default (pause_until_finished: false): keeps existing behavior even when worktree exists.
	defaultSpec := approval.ScheduleSpec{
		Schema:             approval.ScheduleSchema,
		ID:                 "default-loop",
		Name:               "Default Loop",
		Preset:             "demo-preset",
		PresetSHA256:       presetSHA,
		Task:               "Run check",
		TriggerKind:        approval.TriggerInterval,
		EverySeconds:       600,
		PauseUntilFinished: false,
	}
	if _, err := a.d.schedules.Upsert(defaultSpec, base); err != nil {
		t.Fatal(err)
	}
	const defaultEp = "sched-20261209t010000z-aaaaaaaa"
	if err := os.MkdirAll(filepath.Join(worktreesRoot, defaultEp), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := a.d.schedules.RecordStart("default-loop", defaultEp, base); err != nil {
		t.Fatal(err)
	}
	mintExpiredSession("a", defaultEp, base, base.Add(2*time.Minute))

	// At base+20m, default-loop reconciles as ok and immediately fires again (no awaiting_review_episode).
	a.d.runSchedulerTick(ctx, base.Add(20*time.Minute))
	recDefault, _ := a.d.schedules.Get("default-loop")
	if recDefault.AwaitingReviewEpisode != "" {
		t.Fatalf("default-loop AwaitingReviewEpisode = %q, want empty", recDefault.AwaitingReviewEpisode)
	}
	if len(launched) != 1 {
		t.Fatalf("default-loop launched = %d, want 1", len(launched))
	}
	// Remove default-loop so subsequent assertions focus purely on guarded-loop.
	if err := a.d.schedules.Remove("default-loop"); err != nil {
		t.Fatal(err)
	}

	// 2. pause_until_finished: true sets awaiting_review_episode after dirty OutcomeOK run,
	// skips subsequent due ticks while worktree exists, exposes it in GET /surface/schedules.json,
	// and automatically clears & resumes once the worktree is removed.
	guardedSpec := approval.ScheduleSpec{
		Schema:             approval.ScheduleSchema,
		ID:                 "guarded-loop",
		Name:               "Guarded Mission Loop",
		Preset:             "demo-preset",
		PresetSHA256:       presetSHA,
		Task:               "Work top mission item",
		TriggerKind:        approval.TriggerInterval,
		EverySeconds:       600,
		PauseUntilFinished: true,
	}
	if _, err := a.d.schedules.Upsert(guardedSpec, base); err != nil {
		t.Fatal(err)
	}
	const ep1 = "sched-20261209t020000z-bbbbbbbb"
	ep1Dir := filepath.Join(worktreesRoot, ep1)
	if err := os.MkdirAll(ep1Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := a.d.schedules.RecordStart("guarded-loop", ep1, base); err != nil {
		t.Fatal(err)
	}
	mintExpiredSession("b", ep1, base, base.Add(2*time.Minute))

	// Tick 1 at base+20m (past due): reconciles ep1 as ok, sets AwaitingReviewEpisode=ep1, skips launch!
	a.d.runSchedulerTick(ctx, base.Add(20*time.Minute))
	recGuarded, _ := a.d.schedules.Get("guarded-loop")
	if recGuarded.ActiveEpisode != "" || recGuarded.LastOutcome != schedule.OutcomeOK {
		t.Fatalf("expected guarded-loop reconciled ok, got %+v", recGuarded)
	}
	if recGuarded.AwaitingReviewEpisode != ep1 {
		t.Fatalf("AwaitingReviewEpisode = %q, want %q", recGuarded.AwaitingReviewEpisode, ep1)
	}
	if len(launched) != 1 {
		t.Fatalf("guarded-loop must not launch while awaiting review; launched = %d, want 1", len(launched))
	}

	// GET /surface/schedules.json exposes awaiting_review_episode and pause_until_finished.
	getRec := getSurfaceSchedules(a)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET schedules status = %d, want 200", getRec.Code)
	}
	var resp surfaceSchedulesResponse
	if err := json.Unmarshal(getRec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Schedules) != 1 || resp.Schedules[0].AwaitingReviewEpisode != ep1 || !resp.Schedules[0].Spec.PauseUntilFinished {
		t.Fatalf("GET schedules response mismatch: %+v", resp.Schedules)
	}

	// Tick 2 at base+40m (still due, worktree still exists): still skipped.
	a.d.runSchedulerTick(ctx, base.Add(40*time.Minute))
	if len(launched) != 1 {
		t.Fatalf("guarded-loop must remain paused while worktree exists; launched = %d, want 1", len(launched))
	}

	// Remove the worktree directory -> next tick automatically clears AwaitingReviewEpisode and launches!
	if err := os.RemoveAll(ep1Dir); err != nil {
		t.Fatal(err)
	}
	a.d.runSchedulerTick(ctx, base.Add(60*time.Minute))
	if len(launched) != 2 {
		t.Fatalf("guarded-loop should resume and launch after worktree removal; launched = %d, want 2", len(launched))
	}
	recAfterResume, _ := a.d.schedules.Get("guarded-loop")
	if recAfterResume.AwaitingReviewEpisode != "" || recAfterResume.ActiveEpisode == "" {
		t.Fatalf("expected cleared AwaitingReviewEpisode and new ActiveEpisode, got %+v", recAfterResume)
	}

	// 3. Operator resume via POST /surface/schedules clears AwaitingReviewEpisode even if worktree still exists.
	const ep2 = "sched-20261209t030000z-cccccccc"
	ep2Dir := filepath.Join(worktreesRoot, ep2)
	if err := os.MkdirAll(ep2Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := a.d.schedules.SetAwaitingReview("guarded-loop", ep2, base.Add(65*time.Minute)); err != nil {
		t.Fatal(err)
	}
	recResume := postSurfaceSchedules(a, []byte(`{"v":1,"action":"resume","id":"guarded-loop"}`))
	if recResume.Code != http.StatusOK {
		t.Fatalf("resume status = %d, want 200; body=%s", recResume.Code, recResume.Body.String())
	}
	recCleared, _ := a.d.schedules.Get("guarded-loop")
	if recCleared.AwaitingReviewEpisode != "" {
		t.Fatalf("expected operator resume to clear AwaitingReviewEpisode, got %q", recCleared.AwaitingReviewEpisode)
	}
}

func scheduleTestOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func blockedTickRig(t *testing.T) (approvalRig, time.Time, *int, *lockedLog) {
	t.Helper()
	a, _, sha := setupEpisodeLaunchRig(t)
	base := time.Unix(a.d.approveNow(), 0).UTC()
	_, err := a.d.schedules.Upsert(approval.ScheduleSpec{ID: "s", Name: "Schedule", Preset: "demo-preset", PresetSHA256: sha, Task: "check", TriggerKind: "interval", EverySeconds: 600}, base)
	scheduleTestOK(t, err)
	a.d.cfg.WorkspaceRoot = t.TempDir()
	launches := new(int)
	a.d.episodeLauncher = func(episodeLaunchExec) error { *launches++; return nil }
	log := &lockedLog{}
	a.d.errLog = log
	return a, base.Add(600 * time.Second), launches, log
}

const reviewEpisode = "sched-20261209t020000z-bbbbbbbb"

func TestSchedulerTickRecordsBlockedReason(t *testing.T) {
	const url = "https://github.com/org/repo/pull/42"
	for _, tc := range []struct{ status, pr, suffix string }{
		{"draft_pr", url, " " + url}, {"downgraded_to_draft", url, " " + url}, {"awaiting_ci", url, " " + url},
		{"auto_merge_armed", url, " " + url}, {"merged", url, " " + url}, {"delivery_failed", url, ""}, {"draft_pr", "", ""},
	} {
		a, due, launched, log := blockedTickRig(t)
		st := a.d.schedules
		ctx := boundedTestContext(t)
		rec, _ := st.Get("s")
		rec.Spec.PauseUntilFinished = true
		_, err := st.Upsert(rec.Spec, due.Add(-600*time.Second))
		scheduleTestOK(t, err)
		scheduleTestOK(t, os.MkdirAll(a.d.episodeWorktreeDir(reviewEpisode), 0700))
		_, err = st.SetAwaitingReview("s", reviewEpisode, due)
		scheduleTestOK(t, err)
		scheduleTestOK(t, st.RecordDelivery("s", "", tc.status, 0, tc.pr, "", due))
		before, err := os.Open(st.Path())
		scheduleTestOK(t, err)
		oldInfo, err := before.Stat()
		scheduleTestOK(t, err)
		a.d.runSchedulerTick(ctx, due)
		first, err := os.Open(st.Path())
		scheduleTestOK(t, err)
		firstInfo, err := first.Stat()
		scheduleTestOK(t, err)
		raw, err := os.ReadFile(st.Path())
		scheduleTestOK(t, err)
		if os.SameFile(oldInfo, firstInfo) {
			t.Fatal("first block did not replace file")
		}
		scheduleTestOK(t, before.Close())
		for i := 1; i <= 2; i++ {
			a.d.runSchedulerTick(ctx, due.Add(time.Duration(i)*time.Second))
			info, err := os.Stat(st.Path())
			scheduleTestOK(t, err)
			again, err := os.ReadFile(st.Path())
			scheduleTestOK(t, err)
			if !os.SameFile(firstInfo, info) || !bytes.Equal(raw, again) {
				t.Fatal("unchanged block rewrote file")
			}
		}
		scheduleTestOK(t, first.Close())
		rec, _ = st.Get("s")
		want := fmt.Sprintf("ailang-worldd: scheduler s not launched: awaiting_review %s (since %s)%s\n", reviewEpisode, due.Format(time.RFC3339), tc.suffix)
		if rec.Blocked != (schedule.BlockState{Kind: "awaiting_review", Detail: reviewEpisode, SinceUnix: due.Unix()}) || *launched != 0 || log.String() != want {
			t.Fatalf("%s: block=%+v launches=%d log=%q want %q", tc.status, rec.Blocked, *launched, log.String(), want)
		}
		_, err = st.Upsert(rec.Spec, due.Add(time.Second))
		scheduleTestOK(t, err)
		// Keep the review but seed a stale block on a now-future schedule.
		_, err = st.SetBlocked("s", "awaiting_review", reviewEpisode, due)
		scheduleTestOK(t, err)
		a.d.runSchedulerTick(ctx, due)
		rec, _ = st.Get("s")
		if rec.Blocked != (schedule.BlockState{}) || log.String() != want {
			t.Fatalf("future review retained block or logged clear: %+v %q", rec.Blocked, log.String())
		}
	}
	for _, quota := range []bool{false, true} {
		a, due, launched, _ := blockedTickRig(t)
		st := a.d.schedules
		rec, _ := st.Get("s")
		if quota {
			rec.Spec.Quotas.Daily.MaxRuns = 1
		}
		_, err := st.Upsert(rec.Spec, due)
		scheduleTestOK(t, err)
		if quota {
			scheduleTestOK(t, st.RecordStart("s", "ep", due))
			scheduleTestOK(t, st.RecordFinish("s", "ep", true, 0, "", due))
		}
		a.d.runSchedulerTick(boundedTestContext(t), due)
		rec, _ = st.Get("s")
		if rec.Blocked != (schedule.BlockState{}) || *launched != 0 {
			t.Fatalf("future quota=%v: %+v", quota, rec.Blocked)
		}
	}
}

func TestSchedulerTickClearsStaleBlock(t *testing.T) {
	for _, kind := range []string{"paused", "paused-review", "future", "event", "cleaned"} {
		a, due, _, _ := blockedTickRig(t)
		st := a.d.schedules
		other, err := schedule.Open(st.Path())
		scheduleTestOK(t, err)
		rec, _ := other.Get("s")
		if kind == "paused-review" || kind == "event" || kind == "cleaned" {
			rec.Spec.PauseUntilFinished = true
		}
		if kind == "future" || kind == "cleaned" {
			_, err = other.Upsert(rec.Spec, due)
			scheduleTestOK(t, err)
		} else if rec.Spec.PauseUntilFinished {
			_, err = other.Upsert(rec.Spec, due.Add(-600*time.Second))
			scheduleTestOK(t, err)
		}
		if kind == "paused" || kind == "paused-review" {
			_, err = other.SetPaused("s", true, "operator", due)
			scheduleTestOK(t, err)
		}
		if kind == "paused-review" || kind == "event" || kind == "cleaned" {
			if kind != "cleaned" {
				scheduleTestOK(t, os.MkdirAll(a.d.episodeWorktreeDir(reviewEpisode), 0700))
			}
			_, err = other.SetAwaitingReview("s", reviewEpisode, due)
			scheduleTestOK(t, err)
		}
		_, err = other.SetBlocked("s", "quota", "daily", due)
		scheduleTestOK(t, err)
		if kind == "event" {
			raw, err := os.ReadFile(st.Path())
			scheduleTestOK(t, err)
			scheduleTestOK(t, os.WriteFile(st.Path(), bytes.Replace(raw, []byte(`"trigger_kind": "interval"`), []byte(`"trigger_kind": "event"`), 1), 0600))
		}
		a.d.runSchedulerTick(boundedTestContext(t), due)
		reopened, err := schedule.Open(st.Path())
		scheduleTestOK(t, err)
		rec, _ = reopened.Get("s")
		if rec.Blocked != (schedule.BlockState{}) || (kind == "cleaned" && rec.AwaitingReviewEpisode != "") {
			t.Fatalf("%s: stale block/review: %+v", kind, rec)
		}
	}
}

func TestSchedulerTickLogsUnnamedRefusal(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		a, due, launched, log := blockedTickRig(t)
		st := a.d.schedules
		ctx := boundedTestContext(t)
		rec, _ := st.Get("s")
		rec.Spec.Quotas.Daily.MaxRuns = 1
		_, err := st.Upsert(rec.Spec, due.Add(-600*time.Second))
		scheduleTestOK(t, err)
		if corrupt {
			scheduleTestOK(t, st.RecordStart("s", "ep", due.Add(-600*time.Second)))
			scheduleTestOK(t, st.RecordFinish("s", "ep", true, 0, "", due.Add(-600*time.Second)))
		}
		_, err = st.SetBlocked("s", "overlap", "old", due)
		scheduleTestOK(t, err)
		valid, err := os.ReadFile(st.Path())
		scheduleTestOK(t, err)
		invalid := bytes.Replace(valid, []byte(`"circuit_breaker": {}`), []byte(`"circuit_breaker": {"max_consecutive_failures": -1}`), 1)
		message := "ailang-worldd: scheduler s not evaluated: " + fmt.Sprintf("%v: max_consecutive_failures is -1", approval.ErrBreakerInvalid)
		if corrupt {
			invalid = []byte("{")
			message = "ailang-worldd: scheduler record block s failed:"
		}
		if bytes.Equal(valid, invalid) {
			t.Fatal("invalid fixture unchanged")
		}
		scheduleTestOK(t, os.WriteFile(st.Path(), invalid, 0600))
		for i := 0; i < 3; i++ {
			a.d.runSchedulerTick(ctx, due.Add(time.Duration(i)*time.Second))
		}
		rec, _ = st.Get("s")
		if strings.Count(log.String(), message) != 1 || *launched != 0 || (!corrupt && rec.Blocked != (schedule.BlockState{})) {
			t.Fatalf("corrupt=%v block=%+v launches=%d log=%q", corrupt, rec.Blocked, *launched, log.String())
		}
		// Once the file is repaired, a distinct subsequent fault logs again.
		scheduleTestOK(t, os.WriteFile(st.Path(), valid, 0600))
		a.d.runSchedulerTick(ctx, due)
		scheduleTestOK(t, os.WriteFile(st.Path(), invalid, 0600))
		a.d.runSchedulerTick(ctx, due)
		if strings.Count(log.String(), message) != 2 {
			t.Fatalf("diagnostic did not re-arm: %q", log.String())
		}
		if !corrupt {
			scheduleTestOK(t, st.Remove("s"))
			a.d.runSchedulerTick(ctx, due)
			if strings.Count(log.String(), message) != 2 {
				t.Fatalf("removed schedule logged: %q", log.String())
			}
			scheduleTestOK(t, os.WriteFile(st.Path(), invalid, 0600))
			a.d.runSchedulerTick(ctx, due)
			if strings.Count(log.String(), message) != 3 {
				t.Fatalf("recreated schedule diagnostic suppressed: %q", log.String())
			}
		}
	}
	a, due, launched, _ := blockedTickRig(t)
	rec, _ := a.d.schedules.Get("s")
	seedStandingAllowance(t, a, rec.Spec.Preset, rec.Spec.PresetSHA256, 5, due.Unix()+86400)
	scheduleTestOK(t, os.WriteFile(a.d.schedules.Path(), []byte("{"), 0600))
	a.d.runSchedulerTick(boundedTestContext(t), due)
	if *launched != 1 {
		t.Fatal("corrupt file prevented cached due launch")
	}
}

func TestSchedulerTickRefusals(t *testing.T) {
	for _, class := range []string{"AllowanceRequired", "AllowanceDrift", "AllowanceExhausted", "Internal"} {
		a, due, launched, _ := blockedTickRig(t)
		rec, _ := a.d.schedules.Get("s")
		ctx := boundedTestContext(t)
		switch class {
		case "AllowanceDrift":
			seedStandingAllowance(t, a, rec.Spec.Preset, strings.Repeat("a", 64), 1, due.Unix()+86400)
		case "AllowanceExhausted":
			id := seedStandingAllowance(t, a, rec.Spec.Preset, rec.Spec.PresetSHA256, 1, due.Unix()+86400)
			wr, err := store.OpenCredentials(a.d.credentialsPath)
			scheduleTestOK(t, err)
			_, err = wr.MintSessionFromAllowance(ctx,
				store.SessionRow{CredentialID: strings.Repeat("1", 64), EpisodeID: "ep-prior-draw", GrantsJSON: "[]", CreatedAt: due.Unix() - 10, ExpiresAt: due.Unix() + 3600},
				store.EpisodeStart{Schema: "world/episode-start/v1", Episode: "ep-prior-draw", StartedAt: due.Format(time.RFC3339), Preset: store.StartPreset{Name: rec.Spec.Preset, SHA256: "sha256:" + rec.Spec.PresetSHA256, Bytes: "{}"}, Repo: "/tmp/demo-repo", Branch: "world/ep-prior-draw", Agent: "claude", TTLS: 3600},
				store.AllowanceDrawRow{DrawID: "ad-0000000000000001", AllowanceID: id, EpisodeID: "ep-prior-draw", CredentialID: strings.Repeat("1", 64), DayKey: approval.AllowanceDayKey(due.Unix()), Repo: "/tmp/demo-repo", DrawnAt: due.Unix() - 10, TTLS: 3600}, 1)
			scheduleTestOK(t, wr.Close())
			scheduleTestOK(t, err)
		case "Internal":
			a.d.credentialsPath = filepath.Join(t.TempDir(), "missing.db")
		}
		a.d.runSchedulerTick(ctx, due)
		got, _ := a.d.schedules.Get("s")
		if *launched != 0 || len(a.d.schedules.Runs("s")) != 0 || got.Blocked != (schedule.BlockState{Kind: "allowance", Detail: class, SinceUnix: due.Unix()}) {
			t.Fatalf("%s: launches=%d blocked=%+v", class, *launched, got.Blocked)
		}
	}
}

func TestSchedulerTickRunTransitions(t *testing.T) {
	ctx := boundedTestContext(t)
	(&Daemon{}).runSchedulerTick(ctx, time.Unix(100, 0))
	for _, fail := range []bool{false, true} {
		a, due, launched, _ := blockedTickRig(t)
		st := a.d.schedules
		rec, _ := st.Get("s")
		seedStandingAllowance(t, a, rec.Spec.Preset, rec.Spec.PresetSHA256, 5, due.Unix()+86400)
		_, err := st.SetBlocked("s", "quota", "daily", due)
		scheduleTestOK(t, err)
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		a.d.runSchedulerTick(cancelled, due)
		rec, _ = st.Get("s")
		if rec.Blocked.Kind != "quota" || *launched != 0 {
			t.Fatal("cancelled tick changed schedule")
		}
		if fail {
			a.d.episodeLauncher = func(episodeLaunchExec) error { *launched++; return fmt.Errorf("spawn failed") }
		}
		a.d.runSchedulerTick(ctx, due)
		rec, _ = st.Get("s")
		wantOutcome, wantFailures := schedule.OutcomeRunning, 0
		if fail {
			wantOutcome, wantFailures = schedule.OutcomeFailed, 1
		}
		if *launched != 1 || rec.Blocked != (schedule.BlockState{}) || rec.LastOutcome != wantOutcome || rec.Breaker.ConsecutiveFailures != wantFailures || strings.Contains(getSurfaceSchedules(a).Body.String(), `"blocked"`) {
			t.Fatalf("spawn fail=%v: launches=%d record=%+v", fail, *launched, rec)
		}
	}
	a, due, launched, _ := blockedTickRig(t)
	st := a.d.schedules
	rec, _ := st.Get("s")
	_, err := st.SetBlocked("s", "quota", "daily", due)
	scheduleTestOK(t, err)
	body := []byte(`{"v":1,"action":"run-now","id":"s"}`)
	requireRefusal(t, "manual refusal", postSurfaceSchedules(a, body), http.StatusForbidden, "AllowanceRequired")
	if rec, _ = st.Get("s"); rec.Blocked.Kind != "quota" || *launched != 0 {
		t.Fatalf("manual refusal mutated state: %+v", rec)
	}
	seedStandingAllowance(t, a, rec.Spec.Preset, rec.Spec.PresetSHA256, 5, due.Unix()+86400)
	if resp := postSurfaceSchedules(a, body); resp.Code != http.StatusAccepted {
		t.Fatalf("run-now: %s", resp.Body.String())
	}
	if rec, _ = st.Get("s"); rec.Blocked != (schedule.BlockState{}) || *launched != 1 {
		t.Fatalf("manual launch state: %+v", rec)
	}

	a, due, launched, _ = blockedTickRig(t)
	st = a.d.schedules
	rec, _ = st.Get("s")
	rec.Spec.EverySeconds = 1
	_, err = st.Upsert(rec.Spec, due)
	scheduleTestOK(t, err)
	scheduleTestOK(t, st.RecordStart("s", reviewEpisode, due))
	a.d.runSchedulerTick(ctx, due.Add(119*time.Second))
	rec, _ = st.Get("s")
	if rec.Blocked != (schedule.BlockState{Kind: "overlap", Detail: reviewEpisode, SinceUnix: due.Unix() + 119}) || rec.Breaker.ConsecutiveFailures != 0 {
		t.Fatalf("launch grace: %+v", rec)
	}
	a.d.runSchedulerTick(ctx, due.Add(120*time.Second))
	rec, _ = st.Get("s")
	if rec.Blocked.Kind != "allowance" || rec.Blocked.Detail != "AllowanceRequired" || rec.Breaker.ConsecutiveFailures != 1 || *launched != 0 {
		t.Fatalf("after grace: %+v", rec)
	}
}

// onTickContext runs a synchronous action after the tick snapshots its records.
type onTickContext struct {
	context.Context
	action func()
}

func (c *onTickContext) Err() error {
	if c.action != nil {
		action := c.action
		c.action = nil
		action()
		return nil
	}
	return c.Context.Err()
}

func TestSchedulerTickLogsBlockWriteFailure(t *testing.T) {
	a, due, _, log := blockedTickRig(t)
	dir := filepath.Dir(a.d.schedules.Path())
	scheduleTestOK(t, os.Chmod(dir, 0500))
	t.Cleanup(func() { scheduleTestOK(t, os.Chmod(dir, 0700)) })
	ctx := boundedTestContext(t)
	for i := 0; i < 3; i++ {
		a.d.runSchedulerTick(ctx, due)
	}
	if strings.Count(log.String(), "scheduler record block s failed:") != 1 || !strings.Contains(log.String(), ".schedules-") {
		t.Fatalf("expected one full temp file diagnostic: %q", log.String())
	}
}

func TestSchedulerTickLogsRemovedBlock(t *testing.T) {
	a, due, _, log := blockedTickRig(t)
	rec, _ := a.d.schedules.Get("s")
	seed := func() {
		a.d.schedulerLogReasons = map[string]string{"not evaluated s": "old", "record block failed s": "old"}
	}
	seed()
	scheduleTestOK(t, a.d.schedules.Remove("s"))
	a.d.recordScheduleBlock(boundedTestContext(t), rec, "allowance", "Internal", due)
	if log.String() != "" || len(a.d.schedulerLogReasons) != 0 {
		t.Fatalf("removed block logged or retained reasons: %q %v", log.String(), a.d.schedulerLogReasons)
	}
	seed()
	a.d.runSchedulerTick(boundedTestContext(t), due)
	if len(a.d.schedulerLogReasons) != 0 {
		t.Fatal("removed schedule retained reasons")
	}
}

func TestSchedulerTickRefusalsCancelledDuringTick(t *testing.T) {
	a, due, launched, log := blockedTickRig(t)
	ctx, cancel := context.WithCancel(boundedTestContext(t))
	defer cancel()
	a.d.runSchedulerTick(&onTickContext{Context: ctx, action: cancel}, due)
	rec, _ := a.d.schedules.Get("s")
	if rec.Blocked != (schedule.BlockState{}) || *launched != 0 || log.String() != "" {
		t.Fatalf("cancelled tick changed block or logged: %+v %q", rec.Blocked, log.String())
	}
}

func TestSchedulerTickLogsRemovedDuringTick(t *testing.T) {
	a, due, launched, log := blockedTickRig(t)
	a.d.schedulerLogReasons = map[string]string{"not evaluated s": "old", "record block failed s": "old"}
	ctx := &onTickContext{Context: boundedTestContext(t), action: func() { scheduleTestOK(t, a.d.schedules.Remove("s")) }}
	a.d.runSchedulerTick(ctx, due)
	if *launched != 0 || log.String() != "" || len(a.d.schedulerLogReasons) != 0 {
		t.Fatalf("removed during tick logged or retained reasons: %q %v", log.String(), a.d.schedulerLogReasons)
	}
}

func profileTickRig(t *testing.T, d *Daemon) (time.Time, *int) {
	t.Helper()
	return profileTickPreset(t, d, strings.Replace(testLaunchPresetJSON, `"daemon": "service"`, `"daemon": "service", "profile":"proj"`, 1))
}

func profileTickPreset(t *testing.T, d *Daemon, raw string) (time.Time, *int) {
	t.Helper()
	d.claudeTokenLookup = fixtureClaudeToken
	d.presetsDir = t.TempDir()
	writeFile(t, filepath.Join(d.presetsDir, "demo-preset.json"), raw)
	sha := d.presetSHA256("demo-preset")
	due := time.Unix(d.approveNow(), 0).UTC()
	_, err := d.schedules.Upsert(approval.ScheduleSpec{ID: "s", Name: "Schedule", Preset: "demo-preset", PresetSHA256: sha, Task: "check", TriggerKind: "interval", EverySeconds: 600, CircuitBreaker: approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 2}}, due.Add(-600*time.Second))
	scheduleTestOK(t, err)
	seedStandingAllowance(t, approvalRig{t: t, d: d}, "demo-preset", sha, 10, due.Unix()+7*86400)
	if d.cfg.WorkspaceRoot == "" {
		d.cfg.WorkspaceRoot = t.TempDir()
	}
	launches := new(int)
	d.episodeLauncher = func(episodeLaunchExec) error { *launches++; return nil }
	return due, launches
}

func pendingProfileForTick(d *Daemon, project string, deadline int64) *workspaceExec {
	x := broker.ExecProfileExclusion{Project: project, Reason: "load failed"}
	e := &workspaceExec{excluded: []broker.ExecProfileExclusion{x}, excludedWhy: map[string]string{project: x.Reason}, retryLoads: map[string]retryLoad{project: {x, deadline}}}
	d.workspace = &workspaceTools{exec: e}
	return e
}

func TestSchedulerTickBlocksOnExcludedExecProfile(t *testing.T) {
	for _, mode := range []string{"load", "startup", "allowance"} {
		t.Run(mode, func(t *testing.T) {
			a := newApprovalRig(t)
			d := a.d
			due, launches := profileTickRig(t, d)
			log := &lockedLog{}
			d.errLog = log
			e := pendingProfileForTick(d, "proj", due.Unix()+100)
			if mode == "startup" {
				e.retryLoads = nil
				e.outOfTimeProfiles = []*broker.ExecProfile{{Project: "proj"}}
				e.outOfTimeDeadlineUnix = due.Unix() + 100
			}
			if mode == "allowance" {
				a.write(func(ctx context.Context, c *store.Credentials) error {
					_, err := c.RevokeAllowance(ctx, "demo-preset", due.Unix(), "tty", "test")
					return err
				})
			}
			d.claudeTokenLookup = func() (string, string) { t.Fatal("profile or allowance must decide first"); return "", "" }
			ctx := boundedTestContext(t)
			d.runSchedulerTick(ctx, due)
			d.runSchedulerTick(ctx, due.Add(time.Second))
			rec, _ := d.schedules.Get("s")
			kind, detail := "exec_profile", "proj"
			if mode == "allowance" {
				kind, detail = "allowance", "AllowanceRequired"
			}
			if rec.Blocked != (schedule.BlockState{Kind: kind, Detail: detail, SinceUnix: due.Unix()}) || *launches != 0 || len(d.schedules.Runs("s")) != 0 || rec.Breaker.ConsecutiveFailures != 0 || strings.Count(log.String(), "not launched: "+kind+" "+detail) != 1 {
				t.Fatalf("block=%+v launches=%d log=%s", rec.Blocked, *launches, log.String())
			}
			if mode == "allowance" {
				return
			}
			d.claudeTokenLookup = fixtureClaudeToken
			e.excluded = nil
			e.excludedWhy = nil
			e.retryLoads = nil
			e.outOfTimeProfiles = nil
			e.byProject = map[string]*broker.ExecProfile{"proj": {Project: "proj"}}
			d.runSchedulerTick(ctx, due.Add(2*time.Second))
			rec, _ = d.schedules.Get("s")
			if *launches != 1 || rec.Blocked != (schedule.BlockState{}) || len(d.schedules.Runs("s")) != 1 {
				t.Fatal("promotion did not launch and clear block")
			}
		})
	}
}

func assertProfileCounted(t *testing.T, d *Daemon, due time.Time, launches *int) {
	t.Helper()
	ctx := boundedTestContext(t)
	d.runSchedulerTick(ctx, due)
	rec, _ := d.schedules.Get("s")
	if *launches != 1 || rec.Blocked != (schedule.BlockState{}) || len(d.schedules.Runs("s")) != 1 {
		t.Fatalf("wanted counted launch, got %d block=%+v", *launches, rec.Blocked)
	}
	d.runSchedulerTick(ctx, due.Add(119*time.Second))
	rec, _ = d.schedules.Get("s")
	if rec.LastOutcome != schedule.OutcomeRunning || rec.Breaker.ConsecutiveFailures != 0 || *launches != 1 {
		t.Fatal("failed during mint grace")
	}
	d.runSchedulerTick(ctx, due.Add(120*time.Second))
	rec, _ = d.schedules.Get("s")
	runs := d.schedules.Runs("s")
	if len(runs) != 1 || runs[0].Outcome != schedule.OutcomeFailed || rec.LastOutcome != schedule.OutcomeFailed || rec.Breaker.ConsecutiveFailures != 1 || rec.Blocked != (schedule.BlockState{}) || *launches != 1 {
		t.Fatal("pre-mint failure did not count")
	}
}

func TestSchedulerTickDoesNotBlockOnNonRetryableExclusion(t *testing.T) {
	for _, mode := range []string{"terminal", "pending-only", "off", "absent-dir", "unreadable", "malformed", "missing-profile", "path", "other", "loaded-only"} {
		t.Run(mode, func(t *testing.T) {
			d := newApprovalRig(t).d
			raw := `{"profile":"proj"}`
			if mode == "malformed" {
				raw = `{"profile":`
			}
			if mode == "missing-profile" {
				raw = `{}`
			}
			if mode == "path" {
				raw = `{"profile":"/tmp/proj.json"}`
			}
			due, launches := profileTickPreset(t, d, raw)
			e := pendingProfileForTick(d, "proj", due.Unix()+86400)
			switch mode {
			case "terminal":
				e.retryLoads = nil
			case "pending-only":
				e.excluded = nil
				e.excludedWhy = nil
			case "off":
				d.workspace = nil
			case "absent-dir":
				d.presetsDir = ""
			case "unreadable":
				p := filepath.Join(d.presetsDir, "demo-preset.json")
				scheduleTestOK(t, os.Remove(p))
				scheduleTestOK(t, os.Mkdir(p, 0700))
			case "path":
				pendingProfileForTick(d, "/tmp/proj.json", due.Unix()+86400)
			case "other":
				e.excluded[0].Project = "proj-long"
			case "loaded-only":
				e.excluded = nil
				e.excludedWhy = nil
				e.byProject = map[string]*broker.ExecProfile{"proj": {Project: "proj"}}
			}
			assertProfileCounted(t, d, due, launches)
			if mode == "terminal" {
				ctx := boundedTestContext(t)
				d.runSchedulerTick(ctx, due.Add(600*time.Second))
				d.runSchedulerTick(ctx, due.Add(720*time.Second))
				rec, _ := d.schedules.Get("s")
				if *launches != 2 || rec.Breaker.ConsecutiveFailures != 2 || !rec.Paused || !rec.Breaker.Paused {
					t.Fatal("second pre-mint failure did not trip breaker")
				}
			}
		})
	}
}

func TestSchedulerTickLaunchesPastDeadlineWithStalledRetry(t *testing.T) {
	for _, mode := range []string{"read", "probe", "startup", "short-load"} {
		t.Run(mode, func(t *testing.T) {
			oldMax := excludedLoadRetryMaxPending
			if mode == "short-load" {
				excludedLoadRetryMaxPending = 20 * time.Second
			}
			defer func() { excludedLoadRetryMaxPending = oldMax }()
			cfg, root, _ := retryConfig(t)
			var clock atomic.Int64
			clock.Store(1000)
			cfg.ApprovalClock = clock.Load
			d := manualRetryDaemon(t, cfg)
			e := d.workspace.exec
			load := e.retryLoads["proj"]
			deadline := load.deadlineUnix
			e.outOfTimeDeadlineUnix = 1000 + int64(outOfTimePendingMax/time.Second)
			scheduleTestOK(t, os.Mkdir(root, 0700))
			if mode == "startup" {
				p, source, err := broker.RetryExcluded(load.x, e.loadInputs, e.byProject)
				scheduleTestOK(t, err)
				if p == nil {
					t.Fatal("startup profile fixture missing")
				}
				e.retryLoads = nil
				e.outOfTimeProfiles = []*broker.ExecProfile{p}
				e.outOfTimeSources = map[string]string{"proj": source}
				deadline = e.outOfTimeDeadlineUnix
			}
			clock.Store(deadline - 1)
			_, launches := profileTickRig(t, d)
			entered, release, worker := make(chan struct{}), make(chan struct{}), make(chan struct{})
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			orig := e.retryOne
			if mode == "read" {
				e.retryOne = func(x broker.ExecProfileExclusion, in broker.ExecLoadInputs, loaded map[string]*broker.ExecProfile) (*broker.ExecProfile, string, error) {
					close(entered)
					<-release
					return orig(x, in, loaded)
				}
			}
			probes := 0
			e.probeEach = func(context.Context, broker.ExecProbeConfig, []*broker.ExecProfile) ([]error, error) {
				probes++
				if mode != "read" {
					close(entered)
					<-release
				}
				return []error{nil}, nil
			}
			var tickDone chan struct{}
			go func() {
				defer close(worker)
				if mode == "startup" {
					e.reprobeMu.Lock()
					defer e.reprobeMu.Unlock()
					d.reprobeOutOfTimeProfiles()
				} else {
					d.retryExcludedLoads()
				}
			}()
			defer func() {
				unblock()
				awaitRetry(t, worker)
				if tickDone != nil {
					awaitRetry(t, tickDone)
				}
			}()
			awaitRetry(t, entered)
			ctx := boundedTestContext(t)
			tick := func(unix int64) {
				clock.Store(unix)
				done := make(chan struct{})
				tickDone = done
				go func() { defer close(done); d.runSchedulerTick(ctx, time.Unix(unix, 0)) }()
				awaitRetry(t, done)
				tickDone = nil
			}
			tick(deadline - 1)
			rec, _ := d.schedules.Get("s")
			if *launches != 0 || rec.Blocked != (schedule.BlockState{Kind: "exec_profile", Detail: "proj", SinceUnix: deadline - 1}) || len(d.schedules.Runs("s")) != 0 {
				t.Fatal("did not wait before cutoff")
			}
			tick(deadline)
			rec, _ = d.schedules.Get("s")
			if *launches != 1 || rec.Blocked != (schedule.BlockState{}) || len(d.schedules.Runs("s")) != 1 {
				t.Fatal("did not launch at inclusive cutoff")
			}
			tick(deadline + 119)
			rec, _ = d.schedules.Get("s")
			if rec.LastOutcome != schedule.OutcomeRunning || rec.Breaker.ConsecutiveFailures != 0 {
				t.Fatal("failed in launch grace")
			}
			tick(deadline + 120)
			rec, _ = d.schedules.Get("s")
			if rec.LastOutcome != schedule.OutcomeFailed || rec.Breaker.ConsecutiveFailures != 1 || *launches != 1 {
				t.Fatal("late retry avoided counted failure")
			}
			healthStop, healthDone := make(chan struct{}), make(chan struct{})
			go func() {
				defer close(healthDone)
				for {
					select {
					case <-healthStop:
						return
					default:
						d.workspace.healthProfiles()
					}
				}
			}()
			defer func() { close(healthStop); awaitRetry(t, healthDone) }()
			unblock()
			awaitRetry(t, worker)
			loaded, excluded := d.workspace.healthProfiles()
			if len(e.retryLoads) != 0 || len(e.outOfTimeProfiles) != 0 || len(e.outOfTimeSources) != 0 || d.execProfileRetryPending("proj", clock.Load()) {
				t.Fatal("late retry left pending state")
			}
			if mode == "startup" {
				if probes != 1 || len(loaded) != 1 || len(excluded) != 0 || e.toolState.Accepted()["sh"] == "" {
					t.Fatal("late startup promotion lost")
				}
			} else {
				wantProbes := 1
				if mode == "read" {
					wantProbes = 0
				}
				if probes != wantProbes || len(loaded) != 0 || len(excluded) != 1 || e.toolState.Accepted()["sh"] != "" {
					t.Fatal("late load admitted or probed")
				}
			}
		})
	}
}

func TestSchedulerTickDoesNotBlockOnByteDeterminedLoadError(t *testing.T) {
	for _, mode := range []string{"malformed", "overlong"} {
		t.Run(mode, func(t *testing.T) {
			cfg, root, _ := retryConfig(t)
			file := filepath.Join(cfg.ExecProfilesDir, "proj.json")
			if mode == "malformed" {
				writeFile(t, file, "{")
			} else {
				raw, err := os.ReadFile(file)
				scheduleTestOK(t, err)
				writeFile(t, file, strings.Replace(string(raw), root, filepath.Join(filepath.Dir(root), strings.Repeat("x", 300)), 1))
			}
			d := manualRetryDaemon(t, cfg)
			e := d.workspace.exec
			if len(e.excluded) != 1 || e.excluded[0].Project != "proj" || len(e.retryLoads) != 0 || d.execProfileRetryPending("proj", d.approveNow()) {
				t.Fatal("byte-determined load failure queued")
			}
			due, launches := profileTickRig(t, d)
			assertProfileCounted(t, d, due, launches)
		})
	}
}

func successfulScheduleStart(ep string) *store.EpisodeStart {
	return &store.EpisodeStart{Schema: "world/episode-start/v1", Episode: ep, Launches: []store.EpisodeLaunch{
		{EndedAt: "2026-12-22T00:00:00Z", Exit: 0, FinishReason: "exit"},
	}}
}

func mintScheduleSession(a approvalRig, created, expires time.Time, start *store.EpisodeStart, revoke bool) {
	a.write(func(ctx context.Context, c *store.Credentials) error {
		id := strings.Repeat("a", 64)
		if err := c.MintSessionWithStart(ctx, store.SessionRow{
			CredentialID: id, EpisodeID: reviewEpisode, GrantsJSON: "[]",
			CreatedAt: created.Unix(), ExpiresAt: expires.Unix(),
		}, start); err != nil {
			return err
		}
		if revoke {
			return c.RevokeSession(ctx, id)
		}
		return nil
	})
}

func finishTickCase(t *testing.T, operator, revoke bool, start *store.EpisodeStart) (schedule.ScheduleRecord, schedule.RunRecord, int, int) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	a, due, launched, _ := blockedTickRig(t)
	st := a.d.schedules
	rec, _ := st.Get("s")
	rec.Spec.BranchMode, rec.Spec.DeliveryMode = approval.BranchModeContinue, approval.DeliveryModeWorktreeOnly
	_, err := st.Upsert(rec.Spec, due)
	scheduleTestOK(t, err)
	scheduleTestOK(t, os.MkdirAll(a.d.episodeWorktreeDir(reviewEpisode), 0700))
	scheduleTestOK(t, st.RecordStart("s", reviewEpisode, due))
	mintScheduleSession(a, due, due.Add(30*time.Second), start, revoke)
	if operator {
		putFinish(t, a.d, EpisodeFinish{Episode: reviewEpisode, Outcome: "done"}, "operator:episode-finish")
	}
	deliveries := 0
	a.d.schedulerDeliveryRunner = func(_ context.Context, got schedule.ScheduleRecord, ep string, _ time.Time) (schedulerDeliveryResult, error) {
		deliveries++
		fresh, _ := st.Get("s")
		if ep != reviewEpisode || got.LastOutcome != fresh.LastOutcome || got.ActiveEpisode != "" || got.ActiveEpisode != fresh.ActiveEpisode || got.Breaker != fresh.Breaker {
			t.Fatalf("delivery input: %+v, fresh: %+v", got, fresh)
		}
		return schedulerDeliveryResult{Status: "chained"}, nil
	}
	ctx := boundedTestContext(t)
	a.d.runSchedulerTick(ctx, due.Add(60*time.Second))
	rec, _ = st.Get("s")
	runs := st.Runs("s")
	if len(runs) != 1 || runs[0].Outcome != rec.LastOutcome || runs[0].FinishedAtUnix != due.Unix()+60 || rec.ActiveEpisode != "" || *launched != 0 {
		t.Fatalf("finish ledger=%+v record=%+v launches=%d", runs, rec, *launched)
	}
	views, err := a.d.readEpisodeViews(ctx, reviewEpisode)
	scheduleTestOK(t, err)
	if len(views) == 1 {
		tone := "warn"
		if rec.LastOutcome == "ok" {
			tone = "good"
		}
		found := false
		for _, c := range views[0].View.Components {
			if c.ID == "badge-outcome" {
				found = c.Props["tone"] == tone
			}
		}
		if !found {
			t.Fatalf("badge-outcome missing or wrong tone, want %s", tone)
		}
	}
	return rec, runs[0], deliveries, len(views)
}

func TestTickRecordsAgentOutcome(t *testing.T) {
	good := successfulScheduleStart(reviewEpisode).Launches[0]
	failed, signal, timeout := good, good, good
	failed.Exit, signal.Exit, signal.FinishReason, timeout.FinishReason = 1, -1, "signal", "timeout"
	for _, tc := range []struct {
		name, outcome, reason string
		entries               []store.EpisodeLaunch
		failures              int
	}{
		{"exit0", "ok", "episode completed", []store.EpisodeLaunch{good}, 0},
		{"exit1", "failed", "agent exit 1 (exit)", []store.EpisodeLaunch{failed}, 1},
		{"signal", "failed", "agent exit -1 (signal)", []store.EpisodeLaunch{signal}, 1},
		{"timeout", "failed", "agent exit 0 (timeout)", []store.EpisodeLaunch{timeout}, 1},
		{"no start", "failed", "a launch has no recorded end", nil, 1},
		{"empty launches", "failed", "a launch has no recorded end", []store.EpisodeLaunch{}, 1},
		{"good then unended", "failed", "a launch has no recorded end", []store.EpisodeLaunch{good, {}}, 1},
		{"good then failed", "failed", "agent exit 1 (exit)", []store.EpisodeLaunch{good, failed}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var start *store.EpisodeStart
			if tc.entries != nil {
				start = successfulScheduleStart(reviewEpisode)
				start.Launches = tc.entries
			}
			rec, run, deliveries, views := finishTickCase(t, false, false, start)
			if run.Outcome != tc.outcome || run.Reason != tc.reason || rec.Breaker.ConsecutiveFailures != tc.failures || deliveries != 1 || views != 1 {
				t.Fatalf("run=%+v breaker=%+v deliveries=%d views=%d", run, rec.Breaker, deliveries, views)
			}
		})
	}
}

func TestTickReconcilesOperatorFinished(t *testing.T) {
	good := successfulScheduleStart(reviewEpisode).Launches[0]
	failed := good
	failed.Exit = 1
	for _, tc := range []struct {
		name, outcome, reason string
		entries               []store.EpisodeLaunch
		failures              int
	}{
		{"exit0", "ok", "episode completed (finished by operator)", []store.EpisodeLaunch{good}, 0},
		{"exit1", "failed", "agent exit 1 (exit) (finished by operator)", []store.EpisodeLaunch{failed}, 1},
		{"unended", "failed", "a launch has no recorded end (finished by operator)", []store.EpisodeLaunch{{}}, 1},
		{"no launch", "ok", "finished by operator", nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := successfulScheduleStart(reviewEpisode)
			start.Launches = tc.entries
			// With and without the session row an operator finish may leave behind.
			for _, revoke := range []bool{true, false} {
				rec, run, deliveries, views := finishTickCase(t, true, revoke, start)
				if run.Outcome != tc.outcome || run.Reason != tc.reason || rec.Breaker.ConsecutiveFailures != tc.failures || deliveries != 0 || views != 0 {
					t.Fatalf("revoke=%v run=%+v breaker=%+v deliveries=%d views=%d", revoke, run, rec.Breaker, deliveries, views)
				}
			}
		})
	}
}

func TestTickWaitsForSlowMint(t *testing.T) {
	for _, mint := range []bool{false, true} {
		t.Run(fmt.Sprint(mint), func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			a, due, launched, _ := blockedTickRig(t)
			st := a.d.schedules
			ctx := boundedTestContext(t)
			rec, _ := st.Get("s")
			rec.Spec.BranchMode, rec.Spec.DeliveryMode, rec.Spec.AllowAutonomous = approval.BranchModeContinue, approval.DeliveryModeAutoMergeOnGreen, true
			_, err := st.Upsert(rec.Spec, due)
			scheduleTestOK(t, err)
			scheduleTestOK(t, os.MkdirAll(a.d.episodeWorktreeDir(reviewEpisode), 0700))
			scheduleTestOK(t, st.RecordStart("s", reviewEpisode, due))
			for _, offset := range []int{30, 119, 121} {
				if mint && offset == 119 {
					mintScheduleSession(a, due.Add(100*time.Second), due.Add(300*time.Second), nil, false)
				}
				a.d.runSchedulerTick(ctx, due.Add(time.Duration(offset)*time.Second))
				rec, _ := st.Get("s")
				runs := st.Runs("s")
				if len(runs) != 1 || *launched != 0 {
					t.Fatalf("runs=%+v launches=%d", runs, *launched)
				}
				if !mint && offset == 121 {
					if rec.LastOutcome != "failed" || rec.ActiveEpisode != "" || rec.Breaker.ConsecutiveFailures != 1 || rec.AwaitingReviewEpisode != "" || runs[0].Reason != "episode launch failed before session mint (check launch log)" {
						t.Fatalf("missing mint after grace: %+v run=%+v", rec, runs[0])
					}
				} else if rec.LastOutcome != "running" || rec.ActiveEpisode != reviewEpisode || rec.Breaker.ConsecutiveFailures != 0 || runs[0].Outcome != "running" {
					t.Fatalf("at %ds: %+v", offset, rec)
				}
			}
		})
	}
}

func TestTickHoldsOnUnreadStateUntilBound(t *testing.T) {
	const wantLog = "ailang-worldd: scheduler s episode " + reviewEpisode + " unread; retrying\n"
	for _, fault := range []string{"missing credentials", "list", "corrupt start", "closed world store"} {
		t.Run(fault, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			a, due, launched, log := blockedTickRig(t)
			d, ctx := a.d, boundedTestContext(t)
			st := d.schedules
			rec, _ := st.Get("s")
			rec.Spec.BranchMode, rec.Spec.DeliveryMode = approval.BranchModeFresh, approval.DeliveryModeAutoDraftPR
			_, err := st.Upsert(rec.Spec, due)
			scheduleTestOK(t, err)
			seedStandingAllowance(t, a, rec.Spec.Preset, rec.Spec.PresetSHA256, 5, due.Unix()+86400)
			scheduleTestOK(t, st.RecordStart("s", reviewEpisode, due))
			mintScheduleSession(a, due, due.Add(30*time.Second), successfulScheduleStart(reviewEpisode), false)
			deliveries := 0
			d.schedulerDeliveryRunner = func(context.Context, schedule.ScheduleRecord, string, time.Time) (schedulerDeliveryResult, error) {
				deliveries++
				return schedulerDeliveryResult{}, nil
			}
			oldPath, oldStore := d.credentialsPath, d.store
			defer func() { d.credentialsPath, d.store = oldPath, oldStore }()
			switch fault {
			case "missing credentials":
				d.credentialsPath = filepath.Join(t.TempDir(), "missing.db")
			case "list":
				setVersion(t, oldPath, "ALTER TABLE session_credentials RENAME COLUMN expires_at TO missing_expiry")
				ro, err := store.OpenCredentialsReadOnlyContext(ctx, oldPath)
				scheduleTestOK(t, err)
				_, err = ro.ListEpisodeSessions(ctx, reviewEpisode)
				scheduleTestOK(t, ro.Close())
				if err == nil {
					t.Fatal("damaged schema still lists episode sessions")
				}
			case "corrupt start":
				db, err := sql.Open("sqlite", oldPath)
				scheduleTestOK(t, err)
				result, err := db.Exec("UPDATE episode_starts SET start_json='{' WHERE episode=?", reviewEpisode)
				scheduleTestOK(t, err)
				n, err := result.RowsAffected()
				scheduleTestOK(t, err)
				scheduleTestOK(t, db.Close())
				if n != 1 {
					t.Fatalf("corrupted %d start rows, want 1", n)
				}
			case "closed world store":
				closed, err := store.Open(filepath.Join(t.TempDir(), "closed.db"))
				scheduleTestOK(t, err)
				scheduleTestOK(t, closed.Close())
				d.store = closed
			}
			before, err := os.ReadFile(st.Path())
			scheduleTestOK(t, err)
			for _, offset := range []int{600, 44999} {
				d.runSchedulerTick(ctx, due.Add(time.Duration(offset)*time.Second))
				after, err := os.ReadFile(st.Path())
				scheduleTestOK(t, err)
				if !bytes.Equal(before, after) || *launched != 0 || deliveries != 0 || log.String() != wantLog {
					t.Fatalf("at %ds: ledger changed=%v launches=%d deliveries=%d log=%q", offset, !bytes.Equal(before, after), *launched, deliveries, log.String())
				}
			}
			d.runSchedulerTick(ctx, due.Add(45000*time.Second))
			rec, _ = st.Get("s")
			runs := st.Runs("s")
			if len(runs) != 1 || runs[0].Outcome != "failed" || runs[0].Reason != "the episode's state could not be read" || runs[0].FinishedAtUnix != due.Unix()+45000 || rec.LastOutcome != "failed" || rec.ActiveEpisode != "" || rec.AwaitingReviewEpisode != "" || rec.Breaker.ConsecutiveFailures != 1 || *launched != 0 || deliveries != 0 {
				t.Fatalf("bound: record=%+v runs=%+v launches=%d deliveries=%d", rec, runs, *launched, deliveries)
			}
			d.credentialsPath, d.store = oldPath, oldStore
			switch fault {
			case "list":
				setVersion(t, oldPath, "ALTER TABLE session_credentials RENAME COLUMN missing_expiry TO expires_at")
			case "corrupt start":
				setVersion(t, oldPath, "UPDATE episode_starts SET start_json='{}'")
			}
			views, err := d.readEpisodeViews(ctx, reviewEpisode)
			scheduleTestOK(t, err)
			if len(views) != 0 {
				t.Fatalf("unread episode presented %d views", len(views))
			}
			d.runSchedulerTick(ctx, due.Add(45001*time.Second))
			if *launched != 1 || deliveries != 0 {
				t.Fatalf("next tick: launches=%d deliveries=%d", *launched, deliveries)
			}
		})
	}
	t.Run("recovery", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		a, due, launched, log := blockedTickRig(t)
		scheduleTestOK(t, a.d.schedules.RecordStart("s", reviewEpisode, due))
		orig := a.d.credentialsPath
		defer func() { a.d.credentialsPath = orig }()
		missing := filepath.Join(t.TempDir(), "missing.db")
		ctx := boundedTestContext(t)
		a.d.credentialsPath = missing
		a.d.runSchedulerTick(ctx, due.Add(time.Second))
		a.d.credentialsPath = orig
		a.d.runSchedulerTick(ctx, due.Add(2*time.Second))
		a.d.credentialsPath = missing
		a.d.runSchedulerTick(ctx, due.Add(3*time.Second))
		rec, _ := a.d.schedules.Get("s")
		if log.String() != wantLog+wantLog || *launched != 0 || rec.ActiveEpisode != reviewEpisode || rec.LastOutcome != "running" {
			t.Fatalf("recovery: log=%q launches=%d record=%+v", log.String(), *launched, rec)
		}
	})
}

func TestRunNowWaitsForTheTickToFinish(t *testing.T) {
	for _, tc := range []struct {
		name, class, reason string
		status              int
	}{
		{"zero rows", "PreviousFinishing", "the previous episode has ended and is being finished; try again in a minute", 409},
		{"live", "OverlapActive", "previous scheduled episode is still live", 409},
		{"unread", "Internal", "internal store failure", 500},
		{"expired", "PreviousFinishing", "the previous episode has ended and is being finished; try again in a minute", 409},
		{"expired allow", "PreviousFinishing", "the previous episode has ended and is being finished; try again in a minute", 409},
		{"operator", "PreviousFinishing", "the previous episode has ended and is being finished; try again in a minute", 409},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			a, due, launched, _ := blockedTickRig(t)
			d, ctx := a.d, boundedTestContext(t)
			st := d.schedules
			rec, _ := st.Get("s")
			rec.Spec.BranchMode, rec.Spec.DeliveryMode = approval.BranchModeContinue, approval.DeliveryModeWorktreeOnly
			_, err := st.Upsert(rec.Spec, due)
			scheduleTestOK(t, err)
			seedStandingAllowance(t, a, rec.Spec.Preset, rec.Spec.PresetSHA256, 5, due.Unix()+86400)
			scheduleTestOK(t, os.MkdirAll(d.episodeWorktreeDir(reviewEpisode), 0700))
			scheduleTestOK(t, st.RecordStart("s", reviewEpisode, due))
			now := due.Add(60 * time.Second)
			d.approveNow = func() int64 { return now.Unix() }
			if tc.name != "zero rows" {
				expiry := due.Add(30 * time.Second)
				if tc.name == "live" {
					expiry = due.Add(300 * time.Second)
				}
				mintScheduleSession(a, due, expiry, successfulScheduleStart(reviewEpisode), tc.name == "operator")
			}
			if tc.name == "operator" {
				putFinish(t, d, EpisodeFinish{Episode: reviewEpisode, Outcome: "done"}, "operator:episode-finish")
			}
			if tc.name == "unread" {
				orig := d.credentialsPath
				defer func() { d.credentialsPath = orig }()
				d.credentialsPath = filepath.Join(t.TempDir(), "missing.db")
			}
			if tc.name == "expired allow" {
				raw, err := os.ReadFile(st.Path())
				scheduleTestOK(t, err)
				patched := bytes.Replace(raw, []byte(`"overlap_policy": "skip"`), []byte(`"overlap_policy": "allow"`), 1)
				scheduleTestOK(t, os.WriteFile(st.Path(), patched, 0600))
				st, err = schedule.Open(st.Path())
				scheduleTestOK(t, err)
				d.schedules = st
				rec, _ = st.Get("s")
				if rec.Spec.OverlapPolicy != "allow" {
					t.Fatal("allow fixture did not load")
				}
			}
			deliveries := 0
			d.schedulerDeliveryRunner = func(context.Context, schedule.ScheduleRecord, string, time.Time) (schedulerDeliveryResult, error) {
				deliveries++
				return schedulerDeliveryResult{Status: "chained"}, nil
			}
			before, err := os.ReadFile(st.Path())
			scheduleTestOK(t, err)
			body := []byte(`{"v":1,"action":"run-now","id":"s"}`)
			ref := requireRefusal(t, tc.name, postSurfaceSchedules(a, body), tc.status, tc.class)
			after, err := os.ReadFile(st.Path())
			scheduleTestOK(t, err)
			views, err := d.readEpisodeViews(ctx, reviewEpisode)
			scheduleTestOK(t, err)
			if ref.Reason != tc.reason || !bytes.Equal(before, after) || *launched != 0 || deliveries != 0 || len(views) != 0 {
				t.Fatalf("refusal=%+v changed=%v launches=%d deliveries=%d views=%d", ref, !bytes.Equal(before, after), *launched, deliveries, len(views))
			}
			if tc.name == "expired" {
				d.runSchedulerTick(ctx, now)
				runs := st.Runs("s")
				if len(runs) != 1 || runs[0].Outcome != "ok" || deliveries != 1 || *launched != 0 {
					t.Fatalf("reconcile: runs=%+v deliveries=%d launches=%d", runs, deliveries, *launched)
				}
				resp := postSurfaceSchedules(a, body)
				if resp.Code != 202 || *launched != 1 || deliveries != 1 {
					t.Fatalf("after tick: %d %s launches=%d deliveries=%d", resp.Code, resp.Body.String(), *launched, deliveries)
				}
			}
		})
	}
}

func TestUnreadEpisodeBlocksContinueBranchUntilReview(t *testing.T) {
	// Both fixtures run the same tick/HTTP assertions with traced tools. The real
	// repository arm also exercises retention of an actual undelivered commit.
	for _, fixture := range []string{"trace-only", "git-repo"} {
		t.Run(fixture, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			a, due, launched, _ := blockedTickRig(t)
			d, ctx := a.d, boundedTestContext(t)
			st := d.schedules
			wt := d.episodeWorktreeDir(reviewEpisode)
			refPath := filepath.Join(wt, ".git", "refs", "heads", "main")
			if fixture == "git-repo" {
				scheduleTestOK(t, os.Rename(initTestGitRepoForDelivery(t), wt))
			} else {
				scheduleTestOK(t, os.MkdirAll(filepath.Dir(refPath), 0700))
				scheduleTestOK(t, os.WriteFile(refPath, []byte(tracedHEAD+"\n"), 0600))
			}
			refBefore, err := os.ReadFile(refPath)
			scheduleTestOK(t, err)
			repo := t.TempDir()
			raw := strings.Replace(testLaunchPresetJSON, "/tmp/demo-repo", repo, 1)
			scheduleTestOK(t, os.WriteFile(filepath.Join(d.presetsDir, "demo-preset.json"), []byte(raw), 0600))
			rec, _ := st.Get("s")
			rec.Spec.PresetSHA256 = d.presetSHA256(rec.Spec.Preset)
			rec.Spec.BranchMode, rec.Spec.DeliveryMode = approval.BranchModeContinue, approval.DeliveryModeAutoMergeOnGreen
			rec.Spec.AllowAutonomous, rec.Spec.PauseUntilFinished, rec.Spec.CircuitBreaker.MaxConsecutiveFailures = true, true, 0
			_, err = st.Upsert(rec.Spec, due)
			scheduleTestOK(t, err)
			seedStandingAllowance(t, a, rec.Spec.Preset, rec.Spec.PresetSHA256, 5, due.Unix()+86400)
			scheduleTestOK(t, st.RecordDelivery("s", tracedHEAD, "awaiting_ci", 42, "https://example.test/pull/42", "", due))
			scheduleTestOK(t, st.RecordStart("s", reviewEpisode, due))
			mintScheduleSession(a, due, due.Add(30*time.Second), successfulScheduleStart(reviewEpisode), false)
			toolsLog := traceScheduleTools(t, tracedOpenPR, false)
			deliveries := 0
			d.schedulerDeliveryRunner = func(context.Context, schedule.ScheduleRecord, string, time.Time) (schedulerDeliveryResult, error) {
				deliveries++
				return schedulerDeliveryResult{}, nil
			}
			orig := d.store
			defer func() { d.store = orig }()
			d.store = nil
			now := due.Add(45000 * time.Second)
			d.approveNow = func() int64 { return now.Unix() }
			d.runSchedulerTick(ctx, now)
			rec, _ = st.Get("s")
			runs := st.Runs("s")
			if len(runs) != 1 || runs[0].Outcome != "failed" || runs[0].Reason != "the episode's state could not be read" || rec.LastOutcome != "failed" || rec.ActiveEpisode != "" || rec.AwaitingReviewEpisode != reviewEpisode || rec.Breaker.ConsecutiveFailures != 1 || rec.LastDeliveryStatus != "awaiting_ci" || rec.LastPRNumber != 42 || deliveries != 0 || *launched != 0 {
				t.Fatalf("bound: record=%+v runs=%+v launches=%d deliveries=%d", rec, runs, *launched, deliveries)
			}
			d.store = orig
			now = now.Add(time.Second)
			d.runSchedulerTick(ctx, now)
			if trace := readFakeGHLog(t, toolsLog); len(trace) != 0 || *launched != 0 || deliveries != 0 {
				t.Fatalf("tick acted on held review: tools=%v launches=%d deliveries=%d", trace, *launched, deliveries)
			}
			body := []byte(`{"v":1,"action":"run-now","id":"s"}`)
			ref := requireRefusal(t, "unread review", postSurfaceSchedules(a, body), 409, "AwaitingReview")
			after, err := os.ReadFile(refPath)
			scheduleTestOK(t, err)
			if ref.Reason != "awaiting review of episode "+reviewEpisode || *launched != 0 || deliveries != 0 || len(readFakeGHLog(t, toolsLog)) != 0 || !bytes.Equal(refBefore, after) {
				t.Fatalf("review bypassed: refusal=%+v launches=%d deliveries=%d tools=%v", ref, *launched, deliveries, readFakeGHLog(t, toolsLog))
			}
			putFinish(t, d, EpisodeFinish{Episode: reviewEpisode, Outcome: "done"}, "operator:episode-finish")
			d.runSchedulerTick(ctx, now.Add(time.Second))
			rec, _ = st.Get("s")
			if *launched != 1 || rec.AwaitingReviewEpisode != "" || rec.ActiveEpisode == "" || rec.LastOutcome != "running" || deliveries != 0 {
				t.Fatalf("review resolution: %+v launches=%d deliveries=%d", rec, *launched, deliveries)
			}
		})
	}
	t.Run("priority", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		a, due, launched, _ := blockedTickRig(t)
		st := a.d.schedules
		rec, _ := st.Get("s")
		rec.Spec.BranchMode = approval.BranchModeContinue
		rec.Spec.PauseUntilFinished = true
		_, err := st.Upsert(rec.Spec, due)
		scheduleTestOK(t, err)
		scheduleTestOK(t, st.RecordStart("s", reviewEpisode, due))
		_, err = st.SetAwaitingReview("s", reviewEpisode, due)
		scheduleTestOK(t, err)
		_, err = st.SetPaused("s", true, "review", due)
		scheduleTestOK(t, err)
		before, err := os.ReadFile(st.Path())
		scheduleTestOK(t, err)
		orig := a.d.credentialsPath
		defer func() { a.d.credentialsPath = orig }()
		a.d.credentialsPath = filepath.Join(t.TempDir(), "missing.db")
		ref := requireRefusal(t, "review before unread active", postSurfaceSchedules(a, []byte(`{"v":1,"action":"run-now","id":"s"}`)), 409, "AwaitingReview")
		after, err := os.ReadFile(st.Path())
		scheduleTestOK(t, err)
		if ref.Reason != "awaiting review of episode "+reviewEpisode || *launched != 0 || !bytes.Equal(before, after) {
			t.Fatalf("review priority: refusal=%+v launches=%d changed=%v", ref, *launched, !bytes.Equal(before, after))
		}
	})
}

func TestParseMemoryReaders(t *testing.T) {
	vmSample := `Mach Virtual Memory Statistics: (page size of 16384 bytes)
Pages free:                                  131072.
Pages active:                                500000.
Pages inactive:                              65536.
Pages speculative:                           65536.
Pages wired down:                            200000.
`
	// (131072 + 65536 + 65536) * 16384 / (1024*1024) = 262144 * 16384 / 1048576 = 4096 MiB
	gotVM, err := parseVMStatFreeMB([]byte(vmSample))
	if err != nil || gotVM != 4096 {
		t.Fatalf("parseVMStatFreeMB = (%d, %v), want (4096, nil)", gotVM, err)
	}
	if _, err := parseVMStatFreeMB([]byte("garbage")); err == nil {
		t.Fatal("expected error on invalid vm_stat output")
	}

	memInfoSample := `MemTotal:       16384000 kB
MemFree:         1048576 kB
MemAvailable:    4194304 kB
Buffers:          524288 kB
Cached:          2097152 kB
`
	gotLinux, err := parseProcMemInfoAvailableMB([]byte(memInfoSample))
	if err != nil || gotLinux != 4096 {
		t.Fatalf("parseProcMemInfoAvailableMB = (%d, %v), want (4096, nil)", gotLinux, err)
	}

	memInfoFallback := `MemTotal:       16384000 kB
MemFree:         1048576 kB
Buffers:          524288 kB
Cached:           524288 kB
`
	gotFallback, err := parseProcMemInfoAvailableMB([]byte(memInfoFallback))
	if err != nil || gotFallback != 2048 {
		t.Fatalf("parseProcMemInfoAvailableMB fallback = (%d, %v), want (2048, nil)", gotFallback, err)
	}
	if _, err := parseProcMemInfoAvailableMB([]byte("no memory lines")); err == nil {
		t.Fatal("expected error on invalid /proc/meminfo")
	}
}

func TestSchedulerMemoryAdmissionGate(t *testing.T) {
	a, _, presetSHA := setupEpisodeLaunchRig(t)
	base := time.Unix(a.d.approveNow(), 0).UTC()
	seedStandingAllowance(t, a, "demo-preset", presetSHA, 5, base.Unix()+86400)

	var launched []episodeLaunchExec
	a.d.episodeLauncher = func(req episodeLaunchExec) error {
		launched = append(launched, req)
		return nil
	}
	availMB := int64(1024)
	a.d.freeMemoryMB = func(context.Context) (int64, error) {
		return availMB, nil
	}

	spec := approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "mem-gated",
		Name:            "Memory Gated",
		Preset:          "demo-preset",
		PresetSHA256:    presetSHA,
		MinFreeMemoryMB: 2048,
		Task:            "Bounded task",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    600,
		CircuitBreaker:  approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 2},
	}
	if _, err := a.d.schedules.Upsert(spec, base); err != nil {
		t.Fatal(err)
	}

	due := base.Add(15 * time.Minute)
	a.d.claudeTokenLookup = func() (string, string) { t.Fatal("memory must decide first"); return "", "" }
	ctx := boundedTestContext(t)
	a.d.runSchedulerTick(ctx, due)

	if len(launched) != 0 {
		t.Fatalf("launched = %d, want 0 when memory below gate", len(launched))
	}
	rec, _ := a.d.schedules.Get("mem-gated")
	if rec.Breaker.ConsecutiveFailures != 0 || rec.Paused {
		t.Fatalf("memory admission skip must not trip circuit breaker: %+v", rec)
	}
	if rec.Blocked.Kind != "admission" || rec.Blocked.Detail != "admission: free memory 1024MB < 2048MB" {
		t.Fatalf("unexpected block state: %+v", rec.Blocked)
	}
	runs := a.d.schedules.Runs("mem-gated")
	if len(runs) != 1 || runs[0].Outcome != schedule.OutcomeSkipped || runs[0].Reason != "admission: free memory 1024MB < 2048MB" {
		t.Fatalf("unexpected runs after admission skip: %+v", runs)
	}

	// Second tick with same low memory must not duplicate OutcomeSkipped or trip breaker.
	a.d.runSchedulerTick(ctx, due.Add(30*time.Second))
	if len(a.d.schedules.Runs("mem-gated")) != 1 {
		t.Fatalf("duplicate skip recorded on unchanged low memory: %+v", a.d.schedules.Runs("mem-gated"))
	}

	// Once memory recovers, next tick launches cleanly and clears block.
	a.d.claudeTokenLookup = fixtureClaudeToken
	availMB = 4096
	a.d.runSchedulerTick(ctx, due.Add(time.Minute))
	if len(launched) != 1 {
		t.Fatalf("launched = %d, want 1 after memory recovery", len(launched))
	}
	rec, _ = a.d.schedules.Get("mem-gated")
	if rec.Blocked != (schedule.BlockState{}) || rec.LastOutcome != schedule.OutcomeRunning {
		t.Fatalf("expected running and unblocked after recovery: %+v", rec)
	}
}

func seedStandingAllowanceWithID(t *testing.T, a approvalRig, allowanceID, presetName, presetSHA string, maxPerDay int, expiresAt int64) string {
	t.Helper()
	wr, err := store.OpenCredentials(a.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = wr.Close() }()

	al := approval.StandingAllowance{
		Schema:             approval.AllowanceSchema,
		PresetName:         presetName,
		PresetSHA256:       presetSHA,
		Repos:              []string{"/tmp/demo-repo"},
		Grants:             []approval.Grant{{Effect: "Workspace.Read", Scope: "worktree", Budget: 100}},
		TTLSeconds:         3600,
		MaxPerDay:          maxPerDay,
		ValidDays:          7,
		WorldDB:            filepath.Clean(a.d.cfg.DBPath),
		CredentialsDB:      filepath.Clean(a.d.credentialsPath),
		WorkspaceRoot:      filepath.Dir(a.d.cfg.DBPath),
		ExcludeMissionLoop: true,
	}
	payload, err := approval.CanonicalAllowance(al)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := approval.AllowanceDigest(al)
	if err != nil {
		t.Fatal(err)
	}
	now := a.d.approveNow()
	if err := wr.GrantAllowance(boundedTestContext(t), store.StandingAllowanceRow{
		AllowanceID:  allowanceID,
		PresetName:   presetName,
		PresetSHA256: presetSHA,
		Payload:      payload,
		Digest:       hex.EncodeToString(digest[:]),
		Challenge:    hex.EncodeToString(digest[:]),
		MaxPerDay:    maxPerDay,
		TTLS:         3600,
		ApprovedAt:   now - 60,
		ExpiresAt:    expiresAt,
		ApprovedBy:   "tty",
	}); err != nil {
		t.Fatal(err)
	}
	return allowanceID
}

func TestSchedulerFallbackPresetChain(t *testing.T) {
	a, presetsDir, primarySHA := setupEpisodeLaunchRig(t)
	base := time.Unix(a.d.approveNow(), 0).UTC()

	// Create two backup presets on disk with distinct contents & SHA-256 digests.
	fb1Bytes := []byte(strings.Replace(testLaunchPresetJSON, `"demo-preset"`, `"backup-one"`, 1) + "\n")
	fb2Bytes := []byte(strings.Replace(testLaunchPresetJSON, `"demo-preset"`, `"backup-two"`, 1) + "\n\n")
	if err := os.WriteFile(filepath.Join(presetsDir, "backup-one.json"), fb1Bytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(presetsDir, "backup-two.json"), fb2Bytes, 0o600); err != nil {
		t.Fatal(err)
	}
	fb1SHA := a.d.presetSHA256("backup-one")
	fb2SHA := a.d.presetSHA256("backup-two")
	if fb1SHA == "" || fb2SHA == "" || fb1SHA == primarySHA {
		t.Fatalf("unexpected preset SHAs: primary=%q fb1=%q fb2=%q", primarySHA, fb1SHA, fb2SHA)
	}

	var errLog bytes.Buffer
	a.d.errLog = &errLog
	var launched []episodeLaunchExec
	a.d.episodeLauncher = func(req episodeLaunchExec) error {
		launched = append(launched, req)
		return nil
	}

	spec := approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "fallback-mission",
		Name:            "Fallback Mission",
		Preset:          "demo-preset",
		PresetSHA256:    primarySHA,
		FallbackPresets: []string{"backup-one", "backup-two"},
		Task:            "Mission step",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    600,
		CircuitBreaker:  approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 2},
	}
	if _, err := a.d.schedules.Upsert(spec, base); err != nil {
		t.Fatal(err)
	}

	due := base.Add(15 * time.Minute)
	ctx := boundedTestContext(t)

	// Case 1: None of the presets have a standing allowance -> OutcomeSkipped, no circuit breaker trip.
	a.d.runSchedulerTick(ctx, due)
	if len(launched) != 0 {
		t.Fatalf("launched = %d, want 0 when all presets lack allowance", len(launched))
	}
	rec, _ := a.d.schedules.Get("fallback-mission")
	if rec.Breaker.ConsecutiveFailures != 0 || rec.Paused {
		t.Fatalf("all-unavailable skip must not trip circuit breaker: %+v", rec)
	}
	if rec.Blocked.Kind != "allowance" || !strings.Contains(rec.Blocked.Detail, "demo-preset: AllowanceRequired") || !strings.Contains(rec.Blocked.Detail, "backup-two: AllowanceRequired") {
		t.Fatalf("expected combined allowance block detail, got %+v", rec.Blocked)
	}
	runs := a.d.schedules.Runs("fallback-mission")
	if len(runs) != 1 || runs[0].Outcome != schedule.OutcomeSkipped || !strings.Contains(runs[0].Reason, "all presets unavailable") {
		t.Fatalf("expected OutcomeSkipped run record, got %+v", runs)
	}

	// Case 2: backup-one has a DRIFTED allowance (wrong SHA-256), backup-two has a VALID allowance.
	// Strict per-preset SHA-256 enforcement must skip backup-one and launch backup-two!
	seedStandingAllowanceWithID(t, a, "sa-1111111111111111", "backup-one", strings.Repeat("f", 64), 5, due.Unix()+86400)
	seedStandingAllowanceWithID(t, a, "sa-2222222222222222", "backup-two", fb2SHA, 5, due.Unix()+86400)

	a.d.runSchedulerTick(ctx, due.Add(time.Minute))
	if len(launched) != 1 || launched[0].Preset != "backup-two" {
		t.Fatalf("expected fallback launch with backup-two, got %d launches", len(launched))
	}
	runs = a.d.schedules.Runs("fallback-mission")
	if len(runs) != 2 || runs[1].Outcome != schedule.OutcomeRunning || runs[1].PresetUsed != "backup-two" {
		t.Fatalf("expected PresetUsed=backup-two in RunRecord, got %+v", runs)
	}
	if !strings.Contains(errLog.String(), "falling back from demo-preset to preset backup-two") {
		t.Fatalf("expected fallback log entry, got %q", errLog.String())
	}

	// Case 3: Provider launch refusal on primary falls back to backup-one (once valid allowance granted).
	a2, presetsDir2, primarySHA2 := setupEpisodeLaunchRig(t)
	if err := os.WriteFile(filepath.Join(presetsDir2, "backup-one.json"), fb1Bytes, 0o600); err != nil {
		t.Fatal(err)
	}
	seedStandingAllowanceWithID(t, a2, "sa-3333333333333333", "demo-preset", primarySHA2, 5, due.Unix()+86400)
	seedStandingAllowanceWithID(t, a2, "sa-4444444444444444", "backup-one", a2.d.presetSHA256("backup-one"), 5, due.Unix()+86400)

	var attempts []string
	a2.d.episodeLauncher = func(req episodeLaunchExec) error {
		attempts = append(attempts, req.Preset)
		if req.Preset == "demo-preset" {
			return fmt.Errorf("provider launch refused")
		}
		return nil
	}
	spec2 := spec
	spec2.ID = "launch-fallback"
	spec2.PresetSHA256 = primarySHA2
	spec2.FallbackPresets = []string{"backup-one"}
	if _, err := a2.d.schedules.Upsert(spec2, base); err != nil {
		t.Fatal(err)
	}
	a2.d.runSchedulerTick(ctx, due)
	if len(attempts) != 2 || attempts[0] != "demo-preset" || attempts[1] != "backup-one" {
		t.Fatalf("expected launch attempts [demo-preset backup-one], got %v", attempts)
	}
	runs2 := a2.d.schedules.Runs("launch-fallback")
	if len(runs2) != 1 || runs2[0].Outcome != schedule.OutcomeRunning || runs2[0].PresetUsed != "backup-one" {
		t.Fatalf("expected backup-one recorded after primary launch refusal, got %+v", runs2)
	}
}

// launchedEpisode imports the launcher-proven raw JSON fixture, preserving
// field absence and substituting only the fixture's placeholder values.
func launchedEpisode(t *testing.T, d *Daemon, counted bool, now time.Time) {
	t.Helper()
	raw, err := os.ReadFile("../schedule/testdata/killed_launch.json")
	scheduleTestOK(t, err)
	root := t.TempDir()
	scheduleTestOK(t, os.Mkdir(filepath.Join(root, "sessions"), 0700))
	raw = []byte(strings.NewReplacer(
		"START", now.Add(-300*time.Second).Format(time.RFC3339),
		"END", now.Add(-61*time.Second).Format(time.RFC3339),
		"DIR", root,
		"ep.transcript.jsonl", reviewEpisode+".transcript.jsonl",
		"HOST", "/fixture/codex", "ARGV", "codex",
	).Replace(string(raw)))
	var row map[string]json.RawMessage
	scheduleTestOK(t, json.Unmarshal(raw, &row))
	if !counted {
		delete(row, "launches_started")
	}
	row["schema"] = json.RawMessage(`"world/episode-start/v1"`)
	row["episode"], _ = json.Marshal(reviewEpisode)
	raw, err = json.Marshal(row)
	scheduleTestOK(t, err)
	d.credentialsPath = filepath.Join(t.TempDir(), store.CredentialsFileName)
	mintScheduleSession(approvalRig{t: t, d: d}, now.Add(-600*time.Second), now.Add(time.Hour), successfulScheduleStart(reviewEpisode), false)
	db, err := sql.Open("sqlite", d.credentialsPath)
	scheduleTestOK(t, err)
	defer db.Close()
	res, err := db.ExecContext(boundedTestContext(t), "UPDATE episode_starts SET start_json=? WHERE episode=?", string(raw), reviewEpisode)
	scheduleTestOK(t, err)
	n, err := res.RowsAffected()
	scheduleTestOK(t, err)
	if n != 1 {
		t.Fatalf("fixture wrote %d start rows", n)
	}
}

func TestLaunchedEpisodeDecision(t *testing.T) {
	for _, counted := range []bool{true, false} {
		t.Run(fmt.Sprint(counted), func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			a, now, _, _ := blockedTickRig(t)
			launchedEpisode(t, a.d, counted, now)
			last, release, why := a.d.probeEpisodeEnd(boundedTestContext(t), reviewEpisode, now)
			if counted {
				if last == nil || release == nil || why != "" || last.Exit != -1 || last.FinishReason != "signal" {
					t.Fatalf("killed record did not prove end: %v %q", last, why)
				}
				release()
			} else if last != nil || release != nil || why != "count_absent" {
				t.Fatalf("uncounted record: %v %q", last, why)
			}
			lock, err := store.OpenOperatorEpisodeLock(a.d.credentialsPath, reviewEpisode)
			scheduleTestOK(t, err)
			scheduleTestOK(t, lock.Close())
		})
	}
}

type earlyTickRig struct {
	t          *testing.T
	a          approvalRig
	now        time.Time
	launched   *int
	log        *lockedLog
	start      *store.EpisodeStart
	before     []store.SessionRow
	deliveries int
	guarded    bool
	fail       bool
}

func earlyTickCase(t *testing.T, arm string) *earlyTickRig {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	gc := debug.SetGCPercent(-1)
	t.Cleanup(func() { debug.SetGCPercent(gc) })
	a, now, launched, log := blockedTickRig(t)
	r := &earlyTickRig{t: t, a: a, now: now, launched: launched, log: log, guarded: true, fail: arm == "delivery error"}
	d, st := a.d, a.d.schedules
	d.approveNow = func() int64 { return now.Unix() }
	rec, _ := st.Get("s")
	rec.Spec.BranchMode, rec.Spec.DeliveryMode = approval.BranchModeFresh, approval.DeliveryModeAutoDraftPR
	rec.Spec.PauseUntilFinished = false
	rec.Spec.CircuitBreaker = approval.CircuitBreakerPolicy{}
	_, err := st.Upsert(rec.Spec, now)
	scheduleTestOK(t, err)
	startAt := now.Add(-400 * time.Second)
	r.start = successfulScheduleStart(reviewEpisode)
	r.start.LaunchesStarted = 1
	r.start.Launches[0].EndedAt = now.Add(-61 * time.Second).Format(time.RFC3339)
	r.start.Launches[0].Transcript = filepath.Join(t.TempDir(), reviewEpisode+".transcript.jsonl")
	switch arm {
	case "count_ahead":
		r.start.LaunchesStarted = 2
	case "count_absent":
		r.start.LaunchesStarted = 0
	case "resumed":
		r.start.Resumes = []store.EpisodeResume{{Failed: true}}
	case "count_below":
		r.start.Launches = append(r.start.Launches, r.start.Launches[0])
	case "exit_unproven":
		r.start.LaunchesStarted = 2
		r.start.Launches = append(r.start.Launches, r.start.Launches[0])
		r.start.Launches[0].ExitUnproven = true
	case "marker_unreadable":
		file := filepath.Join(t.TempDir(), "file")
		scheduleTestOK(t, os.WriteFile(file, nil, 0600))
		r.start.Launches[0].Transcript = filepath.Join(file, reviewEpisode+".transcript.jsonl")
	case "malformed_end":
		r.start.Launches[0].EndedAt = "bad timestamp"
	case "relative_transcript":
		r.start.Launches[0].Transcript = reviewEpisode + ".transcript.jsonl"
	case "wrong_basename":
		r.start.Launches[0].Transcript = filepath.Join(t.TempDir(), "other.transcript.jsonl")
	case "future_end":
		r.start.Launches[0].EndedAt = now.Add(time.Second).Format(time.RFC3339)
	case "boundary":
		r.start.Launches[0].EndedAt = now.Add(-59 * time.Second).Format(time.RFC3339)
	case "transition":
		r.start.Launches[0].EndedAt = now.Add(-55 * time.Second).Format(time.RFC3339)
	case "recent_call", "in_flight":
		r.start.Launches[0].EndedAt = now.Add(-300 * time.Second).Format(time.RFC3339)
	}
	switch arm {
	case "killed":
		startAt = now.Add(-600 * time.Second)
		launchedEpisode(t, d, true, now)
	case "uncounted":
		launchedEpisode(t, d, false, now)
	default:
		mintScheduleSession(a, startAt, now.Add(time.Hour), r.start, false)
	}
	scheduleTestOK(t, st.RecordStart("s", reviewEpisode, startAt))
	rec, _ = st.Get("s")
	if arm == "killed" && rec.NextRunAtUnix != now.Unix() {
		t.Fatalf("next fire %d want %d", rec.NextRunAtUnix, now.Unix())
	}
	seedStandingAllowance(t, a, rec.Spec.Preset, rec.Spec.PresetSHA256, 5, now.Unix()+86400)
	r.before = r.sessions()
	if len(r.before) == 0 {
		t.Fatal("no session rows")
	}
	d.episodeLauncher = func(episodeLaunchExec) error {
		r.assertReleased(now)
		*launched++
		return nil
	}
	d.schedulerDeliveryRunner = func(_ context.Context, _ schedule.ScheduleRecord, ep string, at time.Time) (schedulerDeliveryResult, error) {
		r.deliveries++
		if ep != reviewEpisode {
			t.Fatalf("delivery for %s", ep)
		}
		if r.guarded {
			if lock, err := store.OpenOperatorEpisodeLock(d.credentialsPath, ep); lock != nil || !errors.Is(err, syscall.EWOULDBLOCK) {
				t.Fatalf("delivery must hold episode lock: %v", err)
			}
			if done := d.activity.begin(ep, at.Unix()+3600, at.Unix()); done != nil {
				done()
				t.Fatal("delivery must refuse activity admission")
			}
		}
		if r.fail {
			return schedulerDeliveryResult{}, errors.New("forced delivery error")
		}
		return schedulerDeliveryResult{Status: "draft_pr"}, nil
	}
	return r
}

func (r *earlyTickRig) sessions() []store.SessionRow {
	r.t.Helper()
	ctx := boundedTestContext(r.t)
	ro, err := store.OpenCredentialsReadOnlyContext(ctx, r.a.d.credentialsPath)
	scheduleTestOK(r.t, err)
	defer ro.Close()
	rows, err := ro.ListEpisodeSessions(ctx, reviewEpisode)
	scheduleTestOK(r.t, err)
	return rows
}

func (r *earlyTickRig) tick(at time.Time) {
	r.a.d.approveNow = func() int64 { return at.Unix() }
	r.a.d.runSchedulerTick(boundedTestContext(r.t), at)
}

func (r *earlyTickRig) assertReleased(at time.Time) {
	r.t.Helper()
	d := r.a.d
	lock, err := store.OpenOperatorEpisodeLock(d.credentialsPath, reviewEpisode)
	scheduleTestOK(r.t, err)
	scheduleTestOK(r.t, lock.Close())
	done := d.activity.begin(reviewEpisode, at.Unix()+3600, at.Unix())
	if done == nil {
		r.t.Fatal("activity guard leaked")
	}
	done()
}

func (r *earlyTickRig) assertFinished(at time.Time, outcome, reason string, next bool) {
	r.t.Helper()
	t, d := r.t, r.a.d
	rec, _ := d.schedules.Get("s")
	runs := d.schedules.Runs("s")
	if len(runs) == 0 || runs[0].Outcome != outcome || runs[0].Reason != reason || runs[0].FinishedAtUnix != at.Unix() {
		t.Fatalf("finish ledger: %+v, want %s %s at %d", runs, outcome, reason, at.Unix())
	}
	status := "draft_pr"
	if r.fail {
		status = "delivery_failed"
	}
	if r.deliveries != 1 || rec.LastDeliveryStatus != status {
		t.Fatalf("deliveries=%d, status=%s want %s", r.deliveries, rec.LastDeliveryStatus, status)
	}
	if next {
		if len(runs) != 2 || runs[1].Outcome != "running" || runs[1].StartedAtUnix != at.Unix() || rec.ActiveEpisode == "" || rec.ActiveEpisode == reviewEpisode || rec.ActiveEpisode != runs[1].EpisodeID || *r.launched != 1 {
			t.Fatalf("next fire: %+v, active=%s launched=%d", runs, rec.ActiveEpisode, *r.launched)
		}
	} else if len(runs) != 1 || rec.ActiveEpisode != "" || rec.LastOutcome != outcome || *r.launched != 0 {
		t.Fatalf("unexpected next run: %+v, active=%s launched=%d", runs, rec.ActiveEpisode, *r.launched)
	}
	if outcome == "ok" && rec.Breaker.ConsecutiveFailures != 0 {
		t.Fatal("clean exit tripped breaker")
	}
	views, err := d.readEpisodeViews(boundedTestContext(t), reviewEpisode)
	scheduleTestOK(t, err)
	if len(views) != 1 {
		t.Fatalf("views=%d want 1", len(views))
	}
	if got := r.sessions(); !reflect.DeepEqual(got, r.before) {
		t.Fatal("early finish changed session rows")
	}
	r.assertReleased(at)
}

func TestTickEndsEarlyAfterKilledAgent(t *testing.T) {
	r := earlyTickCase(t, "killed")
	r.tick(r.now)
	r.assertFinished(r.now, "failed", "agent exit -1 (signal)", true)
}

func TestTickEarlyCleanExitIsOk(t *testing.T) {
	r := earlyTickCase(t, "clean")
	r.tick(r.now)
	r.assertFinished(r.now, "ok", "episode completed", false)
}

func TestEarlyFinishKeepsSessionRows(t *testing.T) { TestTickEarlyCleanExitIsOk(t) }

func TestTickHoldsLockThroughDelivery(t *testing.T) {
	for _, arm := range []string{"clean", "delivery error"} {
		t.Run(arm, func(t *testing.T) {
			r := earlyTickCase(t, arm)
			r.tick(r.now)
			r.assertFinished(r.now, "ok", "episode completed", false)
		})
	}
}

func TestTickReadsStartRecordUnderLock(t *testing.T) {
	r := earlyTickCase(t, "clean")
	calls := 0
	r.a.d.earlyEnd.openLock = func(path, ep string) (*store.OperatorEpisodeLock, error) {
		calls++
		holder, err := store.OpenOperatorEpisodeLock(path, ep)
		scheduleTestOK(t, err)
		r.a.write(func(ctx context.Context, c *store.Credentials) error {
			if err := c.BeginEpisodeLaunch(ctx, ep); err != nil {
				return err
			}
			last := r.start.Launches[0]
			last.Exit, last.FinishReason = -1, "signal"
			return c.AppendEpisodeLaunch(ctx, ep, last)
		})
		scheduleTestOK(t, holder.Close())
		return store.OpenOperatorEpisodeLock(path, ep)
	}
	r.tick(r.now)
	r.assertFinished(r.now, "failed", "agent exit -1 (signal)", false)
	if calls != 1 {
		t.Fatalf("lock opener called %d times", calls)
	}
}

func (r *earlyTickRig) assertWaiting() {
	r.t.Helper()
	t, d := r.t, r.a.d
	rec, _ := d.schedules.Get("s")
	runs := d.schedules.Runs("s")
	if len(runs) != 1 || runs[0].Outcome != "running" || runs[0].FinishedAtUnix != 0 || rec.ActiveEpisode != reviewEpisode || rec.LastOutcome != "running" || rec.Blocked != (schedule.BlockState{}) || r.deliveries != 0 || *r.launched != 0 {
		t.Fatalf("doubt must stay live: record=%+v runs=%+v deliveries=%d launches=%d", rec, runs, r.deliveries, *r.launched)
	}
	views, err := d.readEpisodeViews(boundedTestContext(t), reviewEpisode)
	scheduleTestOK(t, err)
	if len(views) != 0 || !reflect.DeepEqual(r.before, r.sessions()) {
		t.Fatal("doubt changed views or session rows")
	}
}

// earlyDoubtCase exercises the tick and the reason returned by the probe.
// The observer can also check the public surface over repeated observations.
func earlyDoubtCase(t *testing.T, arm string, observe func(*earlyTickRig, string, time.Time)) {
	t.Helper()
	r := earlyTickCase(t, arm)
	d, st, now := r.a.d, r.a.d.schedules, r.now
	world := d.store
	defer func() { d.store = world }()
	why := arm
	clear := func() {}
	switch arm {
	case "lock_held", "transition":
		lock, err := store.OpenOperatorEpisodeLock(d.credentialsPath, reviewEpisode)
		scheduleTestOK(t, err)
		defer lock.Close()
		clear = func() { scheduleTestOK(t, lock.Close()) }
		why = "lock_held"
	case "lock_error":
		canonical, err := store.CanonicalPath(d.credentialsPath)
		scheduleTestOK(t, err)
		scheduleTestOK(t, os.Mkdir(store.OperatorEpisodeLockPath(canonical, reviewEpisode), 0700))
	case "launch_lock_left":
		marker := filepath.Join(filepath.Dir(r.start.Launches[0].Transcript), reviewEpisode+".launch.lock")
		scheduleTestOK(t, os.Symlink("missing", marker))
		clear = func() { scheduleTestOK(t, os.Remove(marker)) }
	case "recent_call":
		d.activity.begin(reviewEpisode, now.Unix()+3600, now.Unix()-30)()
		why = "not_quiet"
	case "in_flight":
		clear = d.activity.begin(reviewEpisode, now.Unix()+3600, now.Unix()-90)
		defer clear()
	case "finish_record_present":
		putFinish(t, d, EpisodeFinish{Episode: reviewEpisode, Outcome: "done"}, "operator:episode-finish")
	case "uncounted":
		why = "count_absent"
	case "corrupt_start":
		db, err := sql.Open("sqlite", d.credentialsPath)
		scheduleTestOK(t, err)
		res, err := db.ExecContext(boundedTestContext(t), "UPDATE episode_starts SET start_json='{' WHERE episode=?", reviewEpisode)
		scheduleTestOK(t, err)
		n, err := res.RowsAffected()
		scheduleTestOK(t, err)
		scheduleTestOK(t, db.Close())
		if n != 1 {
			t.Fatalf("corrupted %d start rows, want 1", n)
		}
		why = "read_error"
	case "nil_store":
		d.store = nil
		why = "read_error"
	case "closed_store":
		closed, err := store.Open(filepath.Join(t.TempDir(), "closed.db"))
		scheduleTestOK(t, err)
		scheduleTestOK(t, closed.Close())
		d.store = closed
		why = "read_error"
	case "count_below", "malformed_end", "relative_transcript", "wrong_basename", "marker_unreadable":
		why = "read_error"
	case "boundary", "future_end":
		why = "not_quiet"
	}
	before := st.Runs("s")
	wait := func(at time.Time, reason string) {
		t.Helper()
		r.tick(at)
		faultStore := d.store
		d.store = world
		r.assertWaiting()
		if !reflect.DeepEqual(before, st.Runs("s")) {
			t.Fatal("doubt changed running ledger")
		}
		if observe != nil {
			observe(r, reason, at)
		}
		d.store = faultStore
		last, release, got := d.probeEpisodeEnd(boundedTestContext(t), reviewEpisode, at)
		if release != nil {
			release()
		}
		if last != nil || release != nil || got != reason {
			t.Fatalf("doubt %s: probe reason %q, want %q", arm, got, reason)
		}
		if reason != "lock_held" && reason != "lock_error" {
			lock, err := store.OpenOperatorEpisodeLock(d.credentialsPath, reviewEpisode)
			scheduleTestOK(t, err)
			scheduleTestOK(t, lock.Close())
		}
	}
	ticks := 3
	if arm == "boundary" {
		ticks = 1
	}
	for i := 0; i < ticks; i++ {
		wait(now.Add(time.Duration(i)*time.Second), why)
	}
	clear()
	d.store = world
	var finishAt time.Time
	switch arm {
	case "count_ahead", "count_absent", "resumed":
		_, err := st.SetPaused("s", true, "TTL fallback", now)
		scheduleTestOK(t, err)
		r.guarded = false
		finishAt = now.Add(time.Hour)
	case "launch_lock_left", "in_flight":
		finishAt = now.Add(3 * time.Second)
	case "recent_call":
		finishAt = now.Add(30 * time.Second)
	case "boundary":
		finishAt = now.Add(time.Second)
	case "transition":
		wait(now.Add(3*time.Second), "not_quiet")
		finishAt = now.Add(5 * time.Second)
	}
	if !finishAt.IsZero() {
		r.tick(finishAt)
		r.assertFinished(finishAt, "ok", "episode completed", false)
		if observe != nil {
			observe(r, "", finishAt)
		}
	}
}

func TestTickTreatsHeldLockAsLive(t *testing.T) {
	for _, arm := range []string{"lock_held", "lock_error", "transition"} {
		t.Run(arm, func(t *testing.T) { earlyDoubtCase(t, arm, nil) })
	}
}
func TestTickWaitsWhenCountExceedsEntries(t *testing.T) { earlyDoubtCase(t, "count_ahead", nil) }
func TestResumedRecordWaitsForTTL(t *testing.T)         { earlyDoubtCase(t, "resumed", nil) }

// A process group that may have survived its launcher can still write.
func TestUnprovenExitWaitsForTTL(t *testing.T) { earlyDoubtCase(t, "exit_unproven", nil) }

// A skipped trigger replaces LastOutcome while the episode is still live.
func TestSkippedTriggerKeepsLiveEpisode(t *testing.T) {
	r := earlyTickCase(t, "")
	st := r.a.d.schedules
	scheduleTestOK(t, st.RecordSkip("s", "fixture skip", r.now))
	rec, _ := st.Get("s")
	due := time.Unix(rec.NextRunAtUnix, 0).UTC()
	r.tick(due)
	rec, _ = st.Get("s")
	if rec.ActiveEpisode != reviewEpisode || *r.launched != 0 || r.deliveries != 0 {
		t.Fatalf("active=%s launched=%d deliveries=%d", rec.ActiveEpisode, *r.launched, r.deliveries)
	}
}

func TestLeftoverLaunchLockWaits(t *testing.T) { earlyDoubtCase(t, "launch_lock_left", nil) }

func TestOldRecordWaitsForTTL(t *testing.T) {
	for _, arm := range []string{"count_absent", "uncounted"} {
		t.Run(arm, func(t *testing.T) { earlyDoubtCase(t, arm, nil) })
	}
}

func TestTickProbeReadErrorIsLive(t *testing.T) {
	for _, arm := range []string{"corrupt_start", "nil_store", "closed_store", "count_below", "malformed_end", "relative_transcript", "wrong_basename", "marker_unreadable"} {
		t.Run(arm, func(t *testing.T) { earlyDoubtCase(t, arm, nil) })
	}
}

func TestTickWaitsForRecentActivity(t *testing.T) {
	for _, arm := range []string{"recent_call", "in_flight", "boundary", "future_end"} {
		t.Run(arm, func(t *testing.T) { earlyDoubtCase(t, arm, nil) })
	}
}

func scheduleWaitJSON(t *testing.T, a approvalRig) (json.RawMessage, bool) {
	t.Helper()
	w := getSurfaceSchedules(a)
	if w.Code != http.StatusOK {
		t.Fatalf("GET schedules: %d %s", w.Code, w.Body.String())
	}
	var resp struct {
		Schedules []map[string]json.RawMessage `json:"schedules"`
	}
	scheduleTestOK(t, json.Unmarshal(w.Body.Bytes(), &resp))
	if len(resp.Schedules) != 1 {
		t.Fatalf("schedules=%d want 1", len(resp.Schedules))
	}
	raw, found := resp.Schedules[0]["early_end_wait"]
	return raw, found
}

func TestTickReportsDoubtReason(t *testing.T) {
	for _, arm := range []string{
		"lock_held", "lock_error", "count_ahead", "count_absent", "uncounted", "resumed",
		"launch_lock_left", "finish_record_present", "corrupt_start", "nil_store", "closed_store",
		"count_below", "malformed_end", "relative_transcript", "wrong_basename", "marker_unreadable", "exit_unproven",
		"recent_call", "in_flight", "boundary", "future_end", "transition",
	} {
		t.Run(arm, func(t *testing.T) {
			var previous string
			var since int64
			earlyDoubtCase(t, arm, func(r *earlyTickRig, reason string, at time.Time) {
				raw, found := scheduleWaitJSON(t, r.a)
				if reason == "" {
					if found {
						t.Fatalf("finished episode still reports wait: %s", raw)
					}
					return
				}
				if !found {
					t.Fatalf("GET omitted early_end_wait for %s", reason)
				}
				if reason != previous {
					previous, since = reason, at.Unix()
				}
				var fields map[string]json.RawMessage
				scheduleTestOK(t, json.Unmarshal(raw, &fields))
				var wait earlyEndWait
				scheduleTestOK(t, json.Unmarshal(raw, &wait))
				if len(fields) != 2 || fields["reason"] == nil || fields["since_unix"] == nil || wait.Reason != reason || wait.SinceUnix != since {
					t.Fatalf("GET wait %s, want %s since %d", raw, reason, since)
				}
				line := fmt.Sprintf("ailang-worldd: scheduler s episode %s waiting: %s\n", reviewEpisode, reason)
				if n := strings.Count(r.log.String(), line); n != 1 {
					t.Fatalf("wait log repeated %d times, want exactly one %q", n, line)
				}
			})
		})
	}
	t.Run("concurrent item builds and removal", func(t *testing.T) {
		r := earlyTickCase(t, "count_ahead")
		r.tick(r.now)
		d, st := r.a.d, r.a.d.schedules
		rec, _ := st.Get("s")
		ready, done := make(chan struct{}), make(chan struct{})
		go func() {
			defer close(done)
			close(ready)
			for i := 0; i < 64; i++ {
				item := d.buildSurfaceScheduleItem(st, rec, r.now)
				if item.EarlyEndWait == nil || item.EarlyEndWait.Episode != reviewEpisode || (item.EarlyEndWait.Reason != "count_ahead" && item.EarlyEndWait.Reason != "lock_held") {
					t.Errorf("concurrent wait: %+v", item.EarlyEndWait)
				}
			}
		}()
		ctx := boundedTestContext(t)
		select {
		case <-ready:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		for i := 0; i < 64; i++ {
			why := "count_ahead"
			if i%2 == 0 {
				why = "lock_held"
			}
			d.noteEarlyEnd("s", reviewEpisode, why, r.now.Unix()+int64(i))
		}
		select {
		case <-done:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		scheduleTestOK(t, st.Remove("s"))
		r.tick(r.now)
		d.schedulerMu.Lock()
		n := len(d.earlyEnd.waits)
		d.schedulerMu.Unlock()
		if n != 0 || d.schedulerLogReasons["early end s"] != "" {
			t.Fatal("removed schedule retained wait or log dedupe")
		}
	})
	t.Run("unread, empty and next active", func(t *testing.T) {
		r := earlyTickCase(t, "count_ahead")
		d, st := r.a.d, r.a.d.schedules
		r.tick(r.now)
		requireOmitted := func() {
			t.Helper()
			if raw, found := scheduleWaitJSON(t, r.a); found {
				t.Fatalf("stale wait: %s", raw)
			}
		}
		path := d.credentialsPath
		d.credentialsPath = filepath.Join(t.TempDir(), "missing.db")
		r.tick(r.now.Add(time.Second))
		d.credentialsPath = path
		requireOmitted()
		r.tick(r.now.Add(2 * time.Second))
		if _, found := scheduleWaitJSON(t, r.a); !found {
			t.Fatal("wait did not return after readable state")
		}
		scheduleTestOK(t, st.RecordFinish("s", reviewEpisode, true, 0, "test finish", r.now))
		requireOmitted()
		r.tick(r.now)
		d.schedulerMu.Lock()
		n := len(d.earlyEnd.waits)
		d.schedulerMu.Unlock()
		if n != 0 {
			t.Fatal("empty active episode retained wait")
		}
		// An item can observe a new active episode before the next tick.
		d.noteEarlyEnd("s", reviewEpisode, "count_ahead", r.now.Unix())
		scheduleTestOK(t, st.RecordStart("s", "next-episode", r.now))
		requireOmitted()
		r.tick(r.now)
		requireOmitted()
	})
}

func TestUnreadablePresetNeedsToken(t *testing.T) {
	d := Daemon{presetsDir: t.TempDir(), claudeTokenLookup: func() (string, string) { return "", "absent" }}
	p := filepath.Join(d.presetsDir, "p.json")
	writeFile(t, p, "{\"agent\":\"codex\",\"profile\":\"proj\"}\n")
	raw, sha := d.readSchedulePreset("p")
	writeFile(t, p, `{"agent":"agy","profile":"other"}`)
	changed, _ := d.readSchedulePreset("p")
	for _, tc := range []struct {
		raw []byte
		sha string
	}{
		{changed, sha}, {nil, ""}, {[]byte("{"), ""}, {[]byte("{}"), ""}, {[]byte(`{"agent":123}`), ""},
	} {
		if tc.raw != nil && tc.sha == "" {
			writeFile(t, p, string(tc.raw))
			_, tc.sha = d.readSchedulePreset("p")
		}
		agent := presetAgent("", tc.raw, tc.sha)
		env, err := d.launchEnv(agent)
		if agent != "" || env != nil || err == nil || err.Error() != absentClaudeRemedy+" (the preset's agent could not be read)" {
			t.Fatal("unknown preset must require token")
		}
	}
	d.claudeTokenLookup = func() (string, string) { t.Fatal("known codex must not read"); return "", "" }
	agent := presetAgent("", raw, sha)
	if agent != "codex" || presetProfile(raw) != "proj" {
		t.Fatal("preset snapshot changed")
	}
	if env, err := d.launchEnv(agent); env != nil || err != nil {
		t.Fatal("known codex refused")
	}
}

const primaryTokenAllowance = "sa-1111111111111111"
const fallbackTokenAllowance = "sa-2222222222222222"

func tokenSchedule(t *testing.T, agent, override, fallback string) (approvalRig, time.Time, *lockedLog, *[]episodeLaunchExec) {
	t.Helper()
	a, due, _, log := blockedTickRig(t)
	d := a.d
	d.approveNow = func() int64 { return due.Unix() }
	rec, _ := d.schedules.Get("s")
	for i, entry := range []struct{ name, agent, id string }{{"demo-preset", agent, primaryTokenAllowance}, {"backup", fallback, fallbackTokenAllowance}} {
		if entry.agent == "" {
			continue
		}
		raw := strings.Replace(testLaunchPresetJSON, `"claude"`, `"`+strings.TrimSuffix(entry.agent, "/profile")+`"`, 1)
		raw = strings.Replace(raw, `"demo-preset"`, `"`+entry.name+`"`, 1)
		if strings.HasSuffix(entry.agent, "/profile") {
			raw = strings.Replace(raw, `"daemon": "service"`, `"daemon": "service", "profile":"proj"`, 1)
		}
		writeFile(t, filepath.Join(d.presetsDir, entry.name+".json"), raw)
		sha := d.presetSHA256(entry.name)
		seedStandingAllowanceWithID(t, a, entry.id, entry.name, sha, 5, due.Unix()+86400)
		if i == 0 {
			rec.Spec.PresetSHA256 = sha
		} else {
			rec.Spec.FallbackPresets = []string{entry.name}
		}
	}
	rec.Spec.Agent = override
	rec.Spec.CircuitBreaker.MaxConsecutiveFailures = 2
	_, err := d.schedules.Upsert(rec.Spec, due.Add(-600*time.Second))
	scheduleTestOK(t, err)
	d.claudeTokenLookup = func() (string, string) { return "", "absent" }
	calls := new([]episodeLaunchExec)
	d.episodeLauncher = func(req episodeLaunchExec) error { *calls = append(*calls, req); return nil }
	return a, due, log, calls
}

func assertTokenRefused(t *testing.T, a approvalRig, calls *[]episodeLaunchExec) {
	t.Helper()
	if len(*calls) != 0 {
		t.Fatal("refusal launched process")
	}
	for _, dir := range []string{"sessions", "launch"} {
		entries, err := os.ReadDir(filepath.Join(filepath.Dir(a.d.cfg.DBPath), dir))
		if len(entries) != 0 || (err != nil && !os.IsNotExist(err)) {
			t.Fatal("refusal created launch files")
		}
	}
	ctx := boundedTestContext(t)
	ro, err := store.OpenCredentialsReadOnlyContext(ctx, a.d.credentialsPath)
	scheduleTestOK(t, err)
	defer ro.Close()
	sessions, err := ro.ListSessions(ctx, "", 1)
	scheduleTestOK(t, err)
	if len(sessions) != 0 {
		t.Fatal("refusal minted session")
	}
	for _, id := range []string{primaryTokenAllowance, fallbackTokenAllowance} {
		n, err := ro.CountAllowanceDraws(ctx, id, approval.AllowanceDayKey(a.d.approveNow()))
		scheduleTestOK(t, err)
		if n != 0 {
			t.Fatal("refusal drew allowance")
		}
	}
}

func TestSchedulerClaudeTokenAbsent(t *testing.T) {
	a, due, log, calls := tokenSchedule(t, "claude", "", "")
	d := a.d
	ctx := boundedTestContext(t)
	var before []byte
	for i := 0; i < 2; i++ {
		d.runSchedulerTick(ctx, due.Add(time.Duration(i)*30*time.Second))
		assertTokenRefused(t, a, calls)
		reopened, err := schedule.Open(d.schedules.Path())
		scheduleTestOK(t, err)
		rec, _ := reopened.Get("s")
		if rec.Blocked != (schedule.BlockState{Kind: "claude_token", Detail: absentClaudeRemedy, SinceUnix: due.Unix()}) || rec.NextRunAtUnix != due.Unix() || rec.Breaker.ConsecutiveFailures != 0 || len(reopened.Runs("s")) != 0 {
			t.Fatal("refusal state mismatch")
		}
		raw, err := os.ReadFile(d.schedules.Path())
		scheduleTestOK(t, err)
		if i == 1 && !bytes.Equal(before, raw) {
			t.Fatal("duplicate tick rewrote block")
		}
		before = raw
		if strings.Count(log.String(), "not launched: claude_token "+absentClaudeRemedy) != 1 {
			t.Fatal("refusal log repeated or missing")
		}
	}
	d.claudeTokenLookup = fixtureClaudeToken
	d.runSchedulerTick(ctx, due.Add(time.Minute))
	rec, _ := d.schedules.Get("s")
	if len(*calls) != 1 || !reflect.DeepEqual((*calls)[0].Env, []string{claudeTokenKey + "=fake-token.fixture"}) || rec.LastOutcome != schedule.OutcomeRunning || rec.NextRunAtUnix <= due.Unix() || rec.Blocked != (schedule.BlockState{}) {
		t.Fatal("token recovery did not launch")
	}
}

func revokeTokenAllowance(t *testing.T, a approvalRig, preset string) {
	t.Helper()
	a.write(func(ctx context.Context, c *store.Credentials) error {
		_, err := c.RevokeAllowance(ctx, preset, a.d.approveNow(), "tty", "fixture")
		return err
	})
}

func TestSchedulerClaudeTokenFallback(t *testing.T) {
	for _, tc := range []struct {
		name, agent, override, fallback, revoke, kind, detail string
		spawnError                                            bool
	}{
		{"fallback", "claude", "", "codex", "", "", "", false},
		{"override", "claude", "claude", "codex", "", "claude_token", "demo-preset: " + absentClaudeRemedy + "; backup: " + absentClaudeRemedy, false},
		{"allowance-first", "claude", "", "claude", "demo-preset", "allowance", "demo-preset: AllowanceRequired; backup: " + absentClaudeRemedy, false},
		{"profile-first", "codex/profile", "", "claude", "", "allowance", "demo-preset: exec_profile(proj); backup: " + absentClaudeRemedy, false},
		{"legacy", "codex/profile", "", "codex", "backup", "allowance", "demo-preset: exec_profile(proj); backup: AllowanceRequired", false},
		{"spawn-error", "codex", "", "claude", "", "", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, due, _, calls := tokenSchedule(t, tc.agent, tc.override, tc.fallback)
			d := a.d
			if tc.revoke != "" {
				revokeTokenAllowance(t, a, tc.revoke)
			}
			if strings.HasSuffix(tc.agent, "/profile") {
				pendingProfileForTick(d, "proj", due.Unix()+100)
			}
			if tc.spawnError {
				d.episodeLauncher = func(req episodeLaunchExec) error {
					*calls = append(*calls, req)
					return errors.New("fixture spawn error")
				}
			}
			ctx := boundedTestContext(t)
			d.runSchedulerTick(ctx, due)
			rec, _ := d.schedules.Get("s")
			if tc.spawnError {
				if len(*calls) != 1 || (*calls)[0].Preset != "demo-preset" || rec.LastOutcome != schedule.OutcomeFailed || rec.Breaker.ConsecutiveFailures != 1 {
					t.Fatal("launch failure lost priority")
				}
				return
			}
			if tc.kind == "" {
				if len(*calls) != 1 || (*calls)[0].Preset != "backup" || (*calls)[0].Env != nil {
					t.Fatal("fallback did not launch codex")
				}
				return
			}
			d.runSchedulerTick(ctx, due.Add(30*time.Second))
			assertTokenRefused(t, a, calls)
			rec, _ = d.schedules.Get("s")
			runs := d.schedules.Runs("s")
			if rec.Blocked != (schedule.BlockState{Kind: tc.kind, Detail: tc.detail, SinceUnix: due.Unix()}) || rec.Breaker.ConsecutiveFailures != 0 || rec.NextRunAtUnix != due.Unix() || len(runs) != 1 || runs[0].Outcome != schedule.OutcomeSkipped || runs[0].Reason != "all presets unavailable: "+tc.detail {
				t.Fatal("combined refusal mismatch")
			}
		})
	}
}

const tokenRunNow = `{"v":1,"action":"run-now","id":"s"}`

func TestCodexLaunchNeverReadsToken(t *testing.T) {
	for _, httpRun := range []bool{false, true} {
		for _, tc := range []struct {
			agent, override string
			missing         bool
		}{{"codex", "", false}, {"agy", "", false}, {"claude", "codex", false}, {"claude", "codex", true}, {"claude", "agy", true}} {
			a, due, _, calls := tokenSchedule(t, tc.agent, tc.override, "")
			a.d.claudeTokenLookup = func() (string, string) { t.Fatal("non-Claude read token"); return "", "" }
			if tc.missing {
				scheduleTestOK(t, os.Remove(filepath.Join(a.d.presetsDir, "demo-preset.json")))
			}
			if httpRun {
				if r := postSurfaceSchedules(a, []byte(tokenRunNow)); r.Code != 202 {
					t.Fatal("run-now refused")
				}
			} else {
				a.d.runSchedulerTick(boundedTestContext(t), due)
			}
			if len(*calls) != 1 || (*calls)[0].Env != nil || (*calls)[0].Preset != "demo-preset" {
				t.Fatal("non-Claude launch mismatch")
			}
			if tc.override != "" && !strings.Contains(strings.Join((*calls)[0].Args, " "), "--agent "+tc.override) {
				t.Fatal("override missing")
			}
		}
	}
	a, due, _, calls := tokenSchedule(t, "claude", "", "")
	scheduleTestOK(t, os.Remove(filepath.Join(a.d.presetsDir, "demo-preset.json")))
	a.d.runSchedulerTick(boundedTestContext(t), due)
	assertTokenRefused(t, a, calls)
	rec, _ := a.d.schedules.Get("s")
	if rec.Blocked.Kind != "claude_token" || rec.Blocked.Detail != absentClaudeRemedy+" (the preset's agent could not be read)" {
		t.Fatal("missing preset must be unknown")
	}
}

func TestRunNowClaudeTokenAbsent(t *testing.T) {
	for _, tc := range []struct {
		name, agent, override, fallback, revoke, class, reason, preset string
		usable                                                         bool
		status                                                         int
	}{
		{"single", "claude", "", "", "", "ClaudeTokenUnavailable", absentClaudeRemedy, "", false, 409},
		{"token-first", "claude", "", "claude", "backup", "ClaudeTokenUnavailable", absentClaudeRemedy, "", false, 409},
		{"both-token", "claude", "claude", "codex", "", "ClaudeTokenUnavailable", absentClaudeRemedy, "", false, 409},
		{"allowance-first", "claude", "", "claude", "demo-preset", "AllowanceRequired", "all presets unavailable: demo-preset: AllowanceRequired; backup: ClaudeTokenUnavailable", "", false, 403},
		{"fallback", "claude", "", "codex", "", "", "", "backup", false, 202},
		{"recovered", "claude", "", "claude", "demo-preset", "", "", "backup", true, 202},
		{"profile", "claude/profile", "", "", "", "ClaudeTokenUnavailable", absentClaudeRemedy, "", false, 409},
		{"memory", "claude", "", "", "", "AdmissionRefused", "admission: free memory 1MB < 2048MB", "", false, 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, due, _, calls := tokenSchedule(t, tc.agent, tc.override, tc.fallback)
			if tc.revoke != "" {
				revokeTokenAllowance(t, a, tc.revoke)
			}
			if tc.usable {
				a.d.claudeTokenLookup = fixtureClaudeToken
			}
			if tc.name == "profile" {
				pendingProfileForTick(a.d, "proj", due.Unix()+100)
			}
			if tc.name == "memory" {
				rec, _ := a.d.schedules.Get("s")
				rec.Spec.MinFreeMemoryMB = 2048
				_, err := a.d.schedules.Upsert(rec.Spec, due.Add(-600*time.Second))
				scheduleTestOK(t, err)
				a.d.freeMemoryMB = func(context.Context) (int64, error) { return 1, nil }
				a.d.claudeTokenLookup = func() (string, string) { t.Fatal("memory must decide first"); return "", "" }
			}
			r := postSurfaceSchedules(a, []byte(tokenRunNow))
			if tc.status != 202 {
				if refusal := requireRefusal(t, tc.name, r, tc.status, tc.class); refusal.Reason != tc.reason {
					t.Fatal("wrong refusal reason")
				}
				assertTokenRefused(t, a, calls)
				rec, _ := a.d.schedules.Get("s")
				if rec.Blocked != (schedule.BlockState{}) {
					t.Fatal("run-now wrote block")
				}
				return
			}
			var want []string
			if tc.usable {
				want = []string{claudeTokenKey + "=fake-token.fixture"}
			}
			if r.Code != 202 || len(*calls) != 1 || (*calls)[0].Preset != tc.preset || !reflect.DeepEqual((*calls)[0].Env, want) || !strings.Contains(r.Body.String(), `"preset_used":"`+tc.preset+`"`) {
				t.Fatal("run-now fallback mismatch")
			}
		})
	}
}

func TestClaudeTokenNeverAppears(t *testing.T) {
	for _, surface := range []string{"tick", "run-now", "episode"} {
		for _, usable := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/%t", surface, usable), func(t *testing.T) {
				a, due, log, calls := tokenSchedule(t, "claude", "", "")
				root := t.TempDir()
				t.Setenv("HOME", root)
				t.Setenv(claudeTokenKey, "")
				canary := "fake-canary-" + rand.Text()
				path := filepath.Join(root, ".config/ailang/secrets.env")
				scheduleTestOK(t, os.MkdirAll(filepath.Dir(path), 0700))
				value := canary
				if !usable {
					value += "$"
				}
				scheduleTestOK(t, os.WriteFile(path, []byte(claudeTokenKey+"="+value), 0600))
				expected := filepath.Join(root, "expected")
				scheduleTestOK(t, os.WriteFile(expected, []byte(canary+"\n"), 0600))
				a.d.claudeTokenLookup = lookupClaudeToken
				a.d.episodeLauncher = func(req episodeLaunchExec) error {
					*calls = append(*calls, req)
					req.Binary = "/bin/sh"
					req.Args = []string{"-c", `read -r expected < "$1"; if [ "$CLAUDE_CODE_OAUTH_TOKEN" = "$expected" ]; then printf success; else printf failure; fi`, "fixture", expected}
					return defaultEpisodeLauncher(req)
				}
				var r *httptest.ResponseRecorder
				switch surface {
				case "tick":
					a.d.runSchedulerTick(boundedTestContext(t), due)
				case "run-now":
					r = postSurfaceSchedules(a, []byte(tokenRunNow))
				case "episode":
					r = postEpisodeLaunch(a, []byte(`{"preset":"demo-preset","task":"check"}`))
				}
				contains := func(s string) bool { return strings.Contains(s, canary) }
				check := func(s string) {
					t.Helper()
					if contains(s) {
						t.Fatal("token leaked")
					}
				}
				check(log.String())
				if r != nil {
					check(r.Body.String())
					var doc struct {
						Reason string `json:"reason"`
					}
					scheduleTestOK(t, json.Unmarshal(r.Body.Bytes(), &doc))
					check(doc.Reason)
				}
				check(getSurfaceSchedules(a).Body.String())
				raw, err := os.ReadFile(a.d.schedules.Path())
				scheduleTestOK(t, err)
				check(string(raw))
				if !usable {
					assertTokenRefused(t, a, calls)
					want := strings.Replace(absentClaudeRemedy, "is absent", "is malformed", 1)
					if r != nil {
						if ref := requireRefusal(t, surface, r, 409, "ClaudeTokenUnavailable"); ref.Reason != want {
							t.Fatal("incorrect malformed remedy")
						}
					} else {
						rec, _ := a.d.schedules.Get("s")
						if rec.Blocked.Kind != "claude_token" || rec.Blocked.Detail != want {
							t.Fatal("incorrect malformed block")
						}
					}
					return
				}
				if r != nil && r.Code != 202 {
					t.Fatal("usable POST refused")
				}
				if len(*calls) != 1 {
					t.Fatal("usable token did not launch")
				}
				req := (*calls)[0]
				if !contains(strings.Join(req.Env, "\n")) {
					t.Fatal("canary control missing")
				}
				check(strings.Join(req.Args, "\n"))
				task, err := os.ReadFile(req.TaskFile)
				scheduleTestOK(t, err)
				check(string(task))
				deadline := time.Now().Add(30 * time.Second)
				for {
					raw, err := os.ReadFile(req.LogPath)
					scheduleTestOK(t, err)
					check(string(raw))
					if string(raw) == "success" {
						break
					}
					if string(raw) == "failure" || time.Now().After(deadline) {
						t.Fatal("child did not see token")
					}
					time.Sleep(5 * time.Millisecond)
				}
			})
		}
	}
}

func TestProviderQuotaFailureDetection(t *testing.T) {
	paddedQuotaTail := strings.Repeat("ok line\n", 2048) + "Error: HTTP 429 Too Many Requests\n"
	staleQuotaHead := "Error: HTTP 429 Too Many Requests\n" + strings.Repeat("normal output line\n", 1024)

	cases := []struct {
		name         string
		exitCode     int
		finishReason string
		logTail      string
		want         bool
	}{
		{name: "http-429", exitCode: 1, finishReason: "exit", logTail: "API error: HTTP 429 Too Many Requests", want: true},
		{name: "json-code-429", exitCode: 1, finishReason: "exit", logTail: `{"error":{"code":429,"message":"slow down"}}`, want: true},
		{name: "rate-limit-space", exitCode: 1, finishReason: "exit", logTail: "Error: rate limit reached for model", want: true},
		{name: "rate-limit-underscore", exitCode: 1, finishReason: "exit", logTail: `{"type":"rate_limit_error"}`, want: true},
		{name: "quota-exceeded", exitCode: 1, finishReason: "exit", logTail: "Billing error: Quota Exceeded for project", want: true},
		{name: "insufficient-quota", exitCode: 1, finishReason: "exit", logTail: "code: insufficient_quota", want: true},
		{name: "overloaded", exitCode: 1, finishReason: "exit", logTail: "Anthropic API is temporarily Overloaded", want: true},
		{name: "resource-exhausted", exitCode: 1, finishReason: "exit", logTail: "rpc error: code = RESOURCE_EXHAUSTED", want: true},
		{name: "token-expired", exitCode: 1, finishReason: "exit", logTail: "oauth error: token_expired", want: true},
		{name: "refresh-token-revoked", exitCode: 1, finishReason: "exit", logTail: "Refresh token was revoked by user", want: true},
		{name: "401-unauthorized", exitCode: 1, finishReason: "exit", logTail: "401 Unauthorized: invalid credentials", want: true},
		{name: "usage-limit", exitCode: 1, finishReason: "exit", logTail: "You have hit your usage limit", want: true},
		{name: "finish-reason-signal", exitCode: 1, finishReason: "rate_limit", logTail: "", want: true},
		{name: "signal-within-8k-tail", exitCode: 1, finishReason: "exit", logTail: paddedQuotaTail, want: true},
		{name: "signal-outside-8k-tail", exitCode: 1, finishReason: "exit", logTail: staleQuotaHead, want: false},
		{name: "normal-test-failure-line-429", exitCode: 1, finishReason: "exit", logTail: "--- FAIL: TestFoo (0.02s)\n    foo_test.go:429: expected 1, got 2\nFAIL\n", want: false},
		{name: "compile-error-line-429", exitCode: 1, finishReason: "exit", logTail: "host/daemon/surface_schedules.go:429:12: undefined: bar\n", want: false},
		{name: "duration-429ms", exitCode: 1, finishReason: "exit", logTail: "FAIL pkg/foo (0.429s) elapsed=429ms\n", want: false},
		{name: "git-error", exitCode: 1, finishReason: "exit", logTail: "error: failed to push some refs to origin\n", want: false},
		{name: "guardrail-violation", exitCode: 1, finishReason: "exit", logTail: "guardrail violation: path outside allowed_paths\n", want: false},
		{name: "empty-log-exit-1", exitCode: 1, finishReason: "exit", logTail: "", want: false},
		{name: "ok-exit-ignores-log", exitCode: 0, finishReason: "exit", logTail: "implemented HTTP 429 rate limit test", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isProviderQuotaFailure(tc.exitCode, tc.finishReason, tc.logTail); got != tc.want {
				t.Fatalf("isProviderQuotaFailure(%d, %q, ...) = %v, want %v", tc.exitCode, tc.finishReason, got, tc.want)
			}
		})
	}
}

func setupMidRunFailoverRig(t *testing.T, fallbacks []string, grantPresets []string) (approvalRig, time.Time, *lockedLog, *[]episodeLaunchExec) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	a := newApprovalRig(t)
	d := a.d
	d.presetsDir = t.TempDir()
	d.cfg.WorkspaceRoot = t.TempDir()
	log := &lockedLog{}
	d.errLog = log
	d.claudeTokenLookup = fixtureClaudeToken

	allPresets := append([]string{"primary"}, fallbacks...)
	shas := make(map[string]string, len(allPresets))
	for _, name := range allPresets {
		raw := `{"schema":"world/preset/v1","name":"` + name + `","daemon":"service","agent":"codex"}`
		writeFile(t, filepath.Join(d.presetsDir, name+".json"), raw)
		shas[name] = d.presetSHA256(name)
	}
	due := time.Unix(d.approveNow(), 0).UTC()
	for i, name := range grantPresets {
		seedStandingAllowanceWithID(t, a, fmt.Sprintf("sa-%016x", i+1), name, shas[name], 10, due.Unix()+7*86400)
	}
	_, err := d.schedules.Upsert(approval.ScheduleSpec{
		ID:                 "mission-failover",
		Name:               "Mission Failover",
		Preset:             "primary",
		PresetSHA256:       shas["primary"],
		FallbackPresets:    fallbacks,
		Task:               "advance mission",
		TriggerKind:        "interval",
		EverySeconds:       600,
		BranchMode:         approval.BranchModeContinue,
		DeliveryMode:       approval.DeliveryModeAutoMergeOnGreen,
		PauseUntilFinished: true,
		CircuitBreaker:     approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 2},
	}, due.Add(-600*time.Second))
	scheduleTestOK(t, err)

	calls := new([]episodeLaunchExec)
	d.episodeLauncher = func(req episodeLaunchExec) error {
		*calls = append(*calls, req)
		return nil
	}
	return a, due, log, calls
}

func mintEndedEpisodeWithExit(t *testing.T, a approvalRig, ep string, created, expires time.Time, exitCode int, finishReason, logPath, logContent string) {
	t.Helper()
	if logPath != "" && logContent != "" {
		writeFile(t, logPath, logContent)
	}
	start := &store.EpisodeStart{
		Schema:  "world/episode-start/v1",
		Episode: ep,
		Launches: []store.EpisodeLaunch{
			{EndedAt: expires.UTC().Format(time.RFC3339), Exit: exitCode, FinishReason: finishReason},
		},
	}
	a.write(func(ctx context.Context, c *store.Credentials) error {
		var rawID [32]byte
		_, _ = rand.Read(rawID[:])
		return c.MintSessionWithStart(ctx, store.SessionRow{
			CredentialID: hex.EncodeToString(rawID[:]),
			EpisodeID:    ep,
			GrantsJSON:   "[]",
			CreatedAt:    created.Unix(),
			ExpiresAt:    expires.Unix(),
		}, start)
	})
}

func TestMidRunQuotaFailoverToFallbackPreset(t *testing.T) {
	a, due, log, calls := setupMidRunFailoverRig(t, []string{"fallback-1", "fallback-2"}, []string{"primary", "fallback-1", "fallback-2"})
	d := a.d
	ctx := boundedTestContext(t)

	// Tick 1: launches primary.
	d.runSchedulerTick(ctx, due)
	if len(*calls) != 1 || (*calls)[0].Preset != "primary" {
		t.Fatalf("expected primary launch, got %+v", *calls)
	}
	rec, _ := d.schedules.Get("mission-failover")
	ep1 := rec.ActiveEpisode
	if ep1 == "" {
		t.Fatal("expected ActiveEpisode after primary launch")
	}

	// Primary hits mid-run HTTP 429 quota error.
	mintEndedEpisodeWithExit(t, a, ep1, due, due.Add(30*time.Second), 1, "exit", (*calls)[0].LogPath, "API Error: HTTP 429 Too Many Requests\n")

	// Tick 2: detects quota failure and automatically fails over to fallback-1.
	d.runSchedulerTick(ctx, due.Add(60*time.Second))
	if len(*calls) != 2 || (*calls)[1].Preset != "fallback-1" {
		t.Fatalf("expected failover to fallback-1, got calls=%+v", *calls)
	}
	rec, _ = d.schedules.Get("mission-failover")
	if rec.Breaker.ConsecutiveFailures != 0 || rec.Paused || rec.Breaker.Paused {
		t.Fatalf("mid-run quota failover tripped circuit breaker: %+v", rec)
	}
	if rec.AwaitingReviewEpisode != "" {
		t.Fatalf("mid-run quota failover set AwaitingReviewEpisode=%q", rec.AwaitingReviewEpisode)
	}
	if rec.ActiveEpisode == "" || rec.ActiveEpisode == ep1 {
		t.Fatalf("expected new ActiveEpisode after failover, got %q (prev %q)", rec.ActiveEpisode, ep1)
	}
	if !strings.Contains(log.String(), "ailang-worldd: scheduler mission-failover mid-run quota failover primary -> fallback-1") {
		t.Fatalf("missing failover log line, got:\n%s", log.String())
	}
	runs := d.schedules.Runs("mission-failover")
	if len(runs) != 2 {
		t.Fatalf("runs len = %d, want 2: %+v", len(runs), runs)
	}
	if runs[0].EpisodeID != ep1 || runs[0].PresetUsed != "primary" || runs[0].Outcome != schedule.OutcomeSkipped {
		t.Fatalf("unexpected skipped primary run: %+v", runs[0])
	}
	if runs[1].EpisodeID != rec.ActiveEpisode || runs[1].PresetUsed != "fallback-1" || runs[1].Outcome != schedule.OutcomeRunning {
		t.Fatalf("unexpected fallback run: %+v", runs[1])
	}
	if usage := d.schedules.Usage("mission-failover", due.Add(60*time.Second)); usage.DailyRuns != 1 {
		t.Fatalf("expected 1 daily run (skipped failover ignored), got %+v", usage)
	}
}

func TestMidRunQuotaFailoverSkipsUnauthorizedFallback(t *testing.T) {
	// Only primary and fallback-2 have valid standing allowances; fallback-1 lacks one.
	a, due, log, calls := setupMidRunFailoverRig(t, []string{"fallback-1", "fallback-2"}, []string{"primary", "fallback-2"})
	d := a.d
	ctx := boundedTestContext(t)

	d.runSchedulerTick(ctx, due)
	rec, _ := d.schedules.Get("mission-failover")
	ep1 := rec.ActiveEpisode

	mintEndedEpisodeWithExit(t, a, ep1, due, due.Add(30*time.Second), 1, "exit", (*calls)[0].LogPath, "oauth error: token_expired\n")

	d.runSchedulerTick(ctx, due.Add(60*time.Second))
	if len(*calls) != 2 || (*calls)[1].Preset != "fallback-2" {
		t.Fatalf("expected failover to skip unauthorized fallback-1 and launch fallback-2, got %+v", *calls)
	}
	if !strings.Contains(log.String(), "mid-run quota failover primary -> fallback-2") {
		t.Fatalf("missing failover log line for fallback-2:\n%s", log.String())
	}
	rec, _ = d.schedules.Get("mission-failover")
	if rec.Breaker.ConsecutiveFailures != 0 || rec.AwaitingReviewEpisode != "" {
		t.Fatalf("unexpected breaker/review state: %+v", rec)
	}
}

func TestMidRunNonQuotaFailureDoesNotFailOver(t *testing.T) {
	a, due, _, calls := setupMidRunFailoverRig(t, []string{"fallback-1"}, []string{"primary", "fallback-1"})
	d := a.d
	ctx := boundedTestContext(t)

	d.runSchedulerTick(ctx, due)
	rec, _ := d.schedules.Get("mission-failover")
	ep1 := rec.ActiveEpisode

	// Normal test failure (not a provider quota error).
	mintEndedEpisodeWithExit(t, a, ep1, due, due.Add(30*time.Second), 1, "exit", (*calls)[0].LogPath, "--- FAIL: TestBuild (0.12s)\n    build_test.go:429: exit status 1\nFAIL\n")

	d.runSchedulerTick(ctx, due.Add(60*time.Second))
	if len(*calls) != 1 {
		t.Fatalf("non-quota failure must not fail over, got %d launches", len(*calls))
	}
	rec, _ = d.schedules.Get("mission-failover")
	if rec.Breaker.ConsecutiveFailures != 1 || rec.LastOutcome != schedule.OutcomeFailed || rec.ActiveEpisode != "" {
		t.Fatalf("non-quota failure did not record normal failure: %+v", rec)
	}
}

func TestMidRunQuotaFailoverBoundedChainAndPrimaryRecovery(t *testing.T) {
	a, due, _, calls := setupMidRunFailoverRig(t, []string{"fallback-1"}, []string{"primary", "fallback-1"})
	d := a.d
	ctx := boundedTestContext(t)

	// Avoid BranchModeContinue/AutoMergeOnGreen awaiting-review hold so we can verify primary recovery on next tick.
	rec, _ := d.schedules.Get("mission-failover")
	rec.Spec.BranchMode = approval.BranchModeFresh
	rec.Spec.DeliveryMode = approval.DeliveryModeWorktreeOnly
	rec.Spec.PauseUntilFinished = false
	_, err := d.schedules.Upsert(rec.Spec, due.Add(-600*time.Second))
	scheduleTestOK(t, err)

	// Tick 1: primary launches.
	d.runSchedulerTick(ctx, due)
	rec, _ = d.schedules.Get("mission-failover")
	ep1 := rec.ActiveEpisode

	// Primary hits quota -> fails over to fallback-1.
	mintEndedEpisodeWithExit(t, a, ep1, due, due.Add(30*time.Second), 1, "exit", (*calls)[0].LogPath, "RESOURCE_EXHAUSTED: quota exceeded\n")
	d.runSchedulerTick(ctx, due.Add(60*time.Second))
	if len(*calls) != 2 || (*calls)[1].Preset != "fallback-1" {
		t.Fatalf("expected failover to fallback-1, got %+v", *calls)
	}
	rec, _ = d.schedules.Get("mission-failover")
	ep2 := rec.ActiveEpisode

	// Last fallback preset ALSO hits quota -> stops cleanly without looping.
	mintEndedEpisodeWithExit(t, a, ep2, due.Add(60*time.Second), due.Add(90*time.Second), 1, "exit", (*calls)[1].LogPath, "Error: HTTP 429 rate limit exceeded\n")
	d.runSchedulerTick(ctx, due.Add(120*time.Second))
	if len(*calls) != 2 {
		t.Fatalf("bounded chain looped past last fallback preset: %d launches", len(*calls))
	}
	rec, _ = d.schedules.Get("mission-failover")
	if rec.ActiveEpisode != "" || rec.LastOutcome != schedule.OutcomeFailed || rec.Breaker.ConsecutiveFailures != 1 {
		t.Fatalf("expected clean terminal failure after exhausting fallback chain: %+v", rec)
	}

	// Next scheduled fire (after interval elapses): starts from primary preset again.
	nextFire := time.Unix(rec.NextRunAtUnix, 0).UTC()
	d.runSchedulerTick(ctx, nextFire)
	if len(*calls) != 3 || (*calls)[2].Preset != "primary" {
		t.Fatalf("next scheduled fire did not recover to primary preset: %+v", *calls)
	}
}

func TestHarmGradeDeliveryDowngradeAndCleanMergeAndSurfaceJSON(t *testing.T) {
	cases := []struct {
		name           string
		deliveryStatus string
		wantGrade      string
		wantH0         int
		wantH2         int
		wantStreak     int
	}{
		{"downgraded_to_draft_records_H2", "downgraded_to_draft", schedule.HarmH2, 0, 1, 0},
		{"clean_merge_records_H0", "merged", schedule.HarmH0, 1, 0, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := earlyTickCase(t, "clean")
			d := r.a.d
			d.schedulerDeliveryRunner = func(_ context.Context, _ schedule.ScheduleRecord, _ string, _ time.Time) (schedulerDeliveryResult, error) {
				r.deliveries++
				return schedulerDeliveryResult{Status: tc.deliveryStatus, Note: "test delivery"}, nil
			}
			r.tick(r.now)

			runs := d.schedules.Runs("s")
			if len(runs) != 1 || runs[0].HarmGrade != tc.wantGrade {
				t.Fatalf("runs = %+v, want HarmGrade=%q", runs, tc.wantGrade)
			}

			rec := getSurfaceSchedules(r.a)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET /surface/schedules.json status=%d body=%s", rec.Code, rec.Body.String())
			}
			var payload surfaceSchedulesResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				t.Fatalf("decode schedules.json: %v", err)
			}
			if len(payload.Schedules) != 1 {
				t.Fatalf("expected 1 schedule, got %d", len(payload.Schedules))
			}
			aut := payload.Schedules[0].Autonomy
			if aut.WindowDays != schedule.DefaultAutonomyWindowDays ||
				aut.CountH0 != tc.wantH0 || aut.CountH2 != tc.wantH2 || aut.CleanStreakH0 != tc.wantStreak ||
				aut.ActionType != approval.DeliveryModeAutoDraftPR {
				t.Fatalf("unexpected autonomy summary in /surface/schedules.json: %+v", aut)
			}
		})
	}
}

func TestSurfaceSchedulesClearOrphan(t *testing.T) {
	t.Run("clears_count_absent_orphan_revokes_session_and_records_finish", func(t *testing.T) {
		r := earlyTickCase(t, "count_absent")
		r.tick(r.now)

		// Verify early_end_wait is count_absent before clearing.
		rawWait, found := scheduleWaitJSON(t, r.a)
		if !found || !strings.Contains(string(rawWait), `"count_absent"`) {
			t.Fatalf("expected count_absent early_end_wait before clear-orphan, got found=%v raw=%s", found, rawWait)
		}

		res := postSurfaceSchedules(r.a, []byte(`{"v":1,"action":"clear-orphan","id":"s"}`))
		if res.Code != http.StatusOK {
			t.Fatalf("POST clear-orphan status=%d body=%s", res.Code, res.Body.String())
		}
		var body struct {
			V               int                 `json:"v"`
			ClearedEpisode  string              `json:"cleared_episode"`
			RevokedSessions int                 `json:"revoked_sessions"`
			Schedule        surfaceScheduleItem `json:"schedule"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode clear-orphan response: %v", err)
		}
		if body.ClearedEpisode != reviewEpisode || body.RevokedSessions != 1 {
			t.Fatalf("unexpected clear-orphan payload: %+v", body)
		}
		if body.Schedule.ActiveEpisode != "" || body.Schedule.Blocked.Kind != "" || body.Schedule.EarlyEndWait != nil {
			t.Fatalf("expected active/blocked/early_end_wait cleared, got %+v", body.Schedule)
		}
		if body.Schedule.LastOutcome != schedule.OutcomeFailed {
			t.Fatalf("LastOutcome = %q, want %q", body.Schedule.LastOutcome, schedule.OutcomeFailed)
		}

		// Confirm session credential was revoked in credentials.db.
		ctx := boundedTestContext(t)
		ro, err := store.OpenCredentialsReadOnly(r.a.d.credentialsPath)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := ro.ListEpisodeSessions(ctx, reviewEpisode)
		_ = ro.Close()
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 0 {
			t.Fatalf("expected orphaned session revoked, still found %d rows", len(rows))
		}

		// Confirm run record captured the finish reason.
		runs := r.a.d.schedules.Runs("s")
		if len(runs) == 0 || runs[len(runs)-1].Reason != "cleared orphaned local session from UI" {
			t.Fatalf("unexpected runs after clear-orphan: %+v", runs)
		}
	})

	t.Run("clears_overlap_blocked_local_orphan_when_runner_absent", func(t *testing.T) {
		r := earlyTickCase(t, "count_absent")
		// Record overlap block without populating early_end_wait.
		_, err := r.a.d.schedules.SetBlocked("s", "overlap", reviewEpisode, r.now)
		if err != nil {
			t.Fatal(err)
		}
		res := postSurfaceSchedules(r.a, []byte(`{"v":1,"action":"clear-orphan","id":"s"}`))
		if res.Code != http.StatusOK {
			t.Fatalf("POST clear-orphan on overlap status=%d body=%s", res.Code, res.Body.String())
		}
		rec, _ := r.a.d.schedules.Get("s")
		if rec.ActiveEpisode != "" || rec.Blocked.Kind != "" {
			t.Fatalf("expected active and blocked cleared, got %+v", rec)
		}
	})

	t.Run("refuses_when_no_active_episode", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		spec := approval.ScheduleSpec{
			Schema:       approval.ScheduleSchema,
			ID:           "idle-sched",
			Name:         "Idle",
			Preset:       "demo-preset",
			Task:         "Do work",
			TriggerKind:  approval.TriggerInterval,
			EverySeconds: 3600,
		}
		if _, err := a.d.schedules.Upsert(spec, now); err != nil {
			t.Fatal(err)
		}
		res := postSurfaceSchedules(a, []byte(`{"v":1,"action":"clear-orphan","id":"idle-sched"}`))
		if res.Code != http.StatusConflict || !strings.Contains(res.Body.String(), "NoActiveEpisode") {
			t.Fatalf("expected 409 NoActiveEpisode, got %d %s", res.Code, res.Body.String())
		}
	})

	t.Run("refuses_when_active_episode_is_cloud_run", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		spec := approval.ScheduleSpec{
			Schema:       approval.ScheduleSchema,
			ID:           "cloud-sched",
			Name:         "Cloud",
			Preset:       "demo-preset",
			Task:         "Do cloud work",
			TriggerKind:  approval.TriggerInterval,
			EverySeconds: 3600,
		}
		if _, err := a.d.schedules.Upsert(spec, now); err != nil {
			t.Fatal(err)
		}
		if err := a.d.schedules.RecordStartCloud("cloud-sched", "sched-cloud-ep-1", "demo-cloud",
			"projects/sunholo-world-dev/locations/europe-west1/jobs/j/executions/e1",
			"gs://sunholo-world-episodes/episodes/sched-cloud-ep-1/result.json", now); err != nil {
			t.Fatal(err)
		}
		_, _ = a.d.schedules.SetBlocked("cloud-sched", "overlap", "sched-cloud-ep-1", now)

		res := postSurfaceSchedules(a, []byte(`{"v":1,"action":"clear-orphan","id":"cloud-sched"}`))
		if res.Code != http.StatusConflict || !strings.Contains(res.Body.String(), "CloudEpisodeManaged") {
			t.Fatalf("expected 409 CloudEpisodeManaged, got %d %s", res.Code, res.Body.String())
		}
	})

	t.Run("refuses_when_local_runner_is_live", func(t *testing.T) {
		r := earlyTickCase(t, "count_ahead")
		r.tick(r.now)
		_, _ = r.a.d.schedules.SetBlocked("s", "overlap", reviewEpisode, r.now)

		res := postSurfaceSchedules(r.a, []byte(`{"v":1,"action":"clear-orphan","id":"s"}`))
		if res.Code != http.StatusConflict || !strings.Contains(res.Body.String(), "EpisodeStillLive") {
			t.Fatalf("expected 409 EpisodeStillLive for count_ahead, got %d %s", res.Code, res.Body.String())
		}
		rec, _ := r.a.d.schedules.Get("s")
		if rec.ActiveEpisode != reviewEpisode {
			t.Fatalf("live active episode should not have been cleared: %+v", rec)
		}

		// Also verify refusal when operator lock is held (even if count_absent wait was set).
		r2 := earlyTickCase(t, "count_absent")
		r2.tick(r2.now)
		r2.a.d.earlyEnd.openLock = func(string, string) (*store.OperatorEpisodeLock, error) {
			return nil, syscall.EWOULDBLOCK
		}
		res2 := postSurfaceSchedules(r2.a, []byte(`{"v":1,"action":"clear-orphan","id":"s"}`))
		if res2.Code != http.StatusConflict || !strings.Contains(res2.Body.String(), "EpisodeStillLive") {
			t.Fatalf("expected 409 EpisodeStillLive for lock_held, got %d %s", res2.Code, res2.Body.String())
		}
	})

	t.Run("refuses_when_not_in_overlap_or_count_absent_state", func(t *testing.T) {
		r := earlyTickCase(t, "count_absent")
		// Do not tick (no early_end_wait) and no overlap block recorded.
		res := postSurfaceSchedules(r.a, []byte(`{"v":1,"action":"clear-orphan","id":"s"}`))
		if res.Code != http.StatusConflict || !strings.Contains(res.Body.String(), "NotOrphaned") {
			t.Fatalf("expected 409 NotOrphaned, got %d %s", res.Code, res.Body.String())
		}
	})
}

func TestSchedulerCatchupBurstStaggersLocalLaunchesByOverdueOrder(t *testing.T) {
	a, presetsDir, presetSHA := setupEpisodeLaunchRig(t)
	ctx := boundedTestContext(t)
	base := time.Unix(a.d.approveNow(), 0).UTC()

	backupRaw := []byte(testLaunchPresetJSON + "\n// backup")
	if err := os.WriteFile(filepath.Join(presetsDir, "backup-preset.json"), backupRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	backupSHA := a.d.presetSHA256("backup-preset")
	seedStandingAllowance(t, a, "demo-preset", presetSHA, 10, base.Unix()+7*86400)
	seedStandingAllowanceWithID(t, a, "sa-bbbbbbbbbbbbbbbb", "backup-preset", backupSHA, 10, base.Unix()+7*86400)

	var launched []episodeLaunchExec
	a.d.episodeLauncher = func(spec episodeLaunchExec) error {
		launched = append(launched, spec)
		return nil
	}
	var logBuf bytes.Buffer
	a.d.errLog = &logBuf

	makeSpec := func(id string, every int64, fallbacks ...string) approval.ScheduleSpec {
		return approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              id,
			Name:            id,
			Preset:          "demo-preset",
			PresetSHA256:    presetSHA,
			FallbackPresets: fallbacks,
			Task:            "Catchup task for " + id,
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    every,
			CircuitBreaker:  approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 2},
		}
	}

	// Register three schedules whose NextRunAtUnix order is the reverse of their
	// alphabetical IDs: zebra-oldest (+60s) < middle-mid (+300s) < alpha-newer (+600s).
	if _, err := a.d.schedules.Upsert(makeSpec("alpha-newer", 600, "backup-preset"), base); err != nil {
		t.Fatal(err)
	}
	if _, err := a.d.schedules.Upsert(makeSpec("middle-mid", 300), base); err != nil {
		t.Fatal(err)
	}
	if _, err := a.d.schedules.Upsert(makeSpec("zebra-oldest", 60), base); err != nil {
		t.Fatal(err)
	}

	alphaBefore, _ := a.d.schedules.Get("alpha-newer")
	midBefore, _ := a.d.schedules.Get("middle-mid")

	// Tick 1: all three are overdue at base+1h (catch-up after restart).
	// Only the most overdue schedule (zebra-oldest) may launch in this tick.
	due := base.Add(time.Hour)
	a.d.runSchedulerTick(ctx, due)
	if len(launched) != 1 {
		t.Fatalf("tick 1 launched = %d, want 1 (staggered local catch-up)", len(launched))
	}
	zebra, _ := a.d.schedules.Get("zebra-oldest")
	if zebra.ActiveEpisode == "" || zebra.LastOutcome != schedule.OutcomeRunning {
		t.Fatalf("zebra-oldest should have launched first, got %+v", zebra)
	}
	for _, id := range []string{"middle-mid", "alpha-newer"} {
		rec, _ := a.d.schedules.Get(id)
		if rec.ActiveEpisode != "" {
			t.Fatalf("tick 1 should have staggered %s, but ActiveEpisode=%q", id, rec.ActiveEpisode)
		}
		wantBlock := schedule.BlockState{
			Kind:      "launch_stagger",
			Detail:    "1 local launch per tick (after zebra-oldest)",
			SinceUnix: due.Unix(),
		}
		if rec.Blocked != wantBlock {
			t.Fatalf("tick 1 %s Blocked = %+v, want %+v", id, rec.Blocked, wantBlock)
		}
		if rec.Breaker.ConsecutiveFailures != 0 || rec.Paused {
			t.Fatalf("tick 1 stagger must be non-punitive for %s: paused=%v breaker=%+v", id, rec.Paused, rec.Breaker)
		}
		if len(a.d.schedules.Runs(id)) != 0 {
			t.Fatalf("tick 1 stagger should not record a skipped run for %s, got %+v", id, a.d.schedules.Runs(id))
		}
	}
	if rec, _ := a.d.schedules.Get("middle-mid"); rec.NextRunAtUnix != midBefore.NextRunAtUnix {
		t.Fatalf("middle-mid NextRunAtUnix changed on stagger: got %d want %d", rec.NextRunAtUnix, midBefore.NextRunAtUnix)
	}
	if rec, _ := a.d.schedules.Get("alpha-newer"); rec.NextRunAtUnix != alphaBefore.NextRunAtUnix {
		t.Fatalf("alpha-newer NextRunAtUnix changed on stagger: got %d want %d", rec.NextRunAtUnix, alphaBefore.NextRunAtUnix)
	}

	// Tick 2 (30s later): middle-mid (second most overdue) launches; alpha-newer waits one more tick.
	tick2 := due.Add(schedulerTickInterval)
	a.d.runSchedulerTick(ctx, tick2)
	if len(launched) != 2 {
		t.Fatalf("tick 2 launched = %d, want 2", len(launched))
	}
	midAfter, _ := a.d.schedules.Get("middle-mid")
	if midAfter.ActiveEpisode == "" || midAfter.Blocked != (schedule.BlockState{}) {
		t.Fatalf("tick 2 middle-mid should launch and clear block, got %+v", midAfter)
	}
	alphaAfterTick2, _ := a.d.schedules.Get("alpha-newer")
	if alphaAfterTick2.ActiveEpisode != "" || alphaAfterTick2.Blocked.Kind != "launch_stagger" ||
		alphaAfterTick2.Blocked.Detail != "1 local launch per tick (after middle-mid)" {
		t.Fatalf("tick 2 alpha-newer should remain staggered after middle-mid, got %+v", alphaAfterTick2)
	}

	// Tick 3 (60s later): alpha-newer launches cleanly on its primary preset.
	tick3 := due.Add(2 * schedulerTickInterval)
	a.d.runSchedulerTick(ctx, tick3)
	if len(launched) != 3 {
		t.Fatalf("tick 3 launched = %d, want 3", len(launched))
	}
	alphaAfterTick3, _ := a.d.schedules.Get("alpha-newer")
	if alphaAfterTick3.ActiveEpisode == "" || alphaAfterTick3.Blocked != (schedule.BlockState{}) {
		t.Fatalf("tick 3 alpha-newer should launch and clear block, got %+v", alphaAfterTick3)
	}
	if launched[2].Preset != "demo-preset" {
		t.Fatalf("alpha-newer preset = %q, want primary demo-preset (stagger must not fail over)", launched[2].Preset)
	}
}

func TestSchedulerCredentialsLockContentionDoesNotTripBreaker(t *testing.T) {
	writeLaunchLog := func(t *testing.T, dbPath, preset, episodeID, content string) {
		t.Helper()
		rest := strings.TrimPrefix(episodeID, "sched-")
		ts, randHex, ok := strings.Cut(rest, "-")
		if !ok {
			t.Fatalf("unexpected episodeID %q", episodeID)
		}
		launchDir := filepath.Join(filepath.Dir(filepath.Clean(dbPath)), "launch")
		if err := os.MkdirAll(launchDir, 0o700); err != nil {
			t.Fatal(err)
		}
		logPath := filepath.Join(launchDir, fmt.Sprintf("sched-%s-%s-%s.log", preset, strings.ToUpper(ts), randHex))
		if err := os.WriteFile(logPath, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("pre_mint_launch_log_lock_contention_is_non_punitive", func(t *testing.T) {
		a, _, presetSHA := setupEpisodeLaunchRig(t)
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()

		spec := approval.ScheduleSpec{
			Schema:         approval.ScheduleSchema,
			ID:             "symbiosis-mission",
			Name:           "Symbiosis",
			Preset:         "demo-preset",
			PresetSHA256:   presetSHA,
			Task:           "Run symbiosis iteration",
			TriggerKind:    approval.TriggerInterval,
			EverySeconds:   43200,
			CircuitBreaker: approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 1},
		}
		if _, err := a.d.schedules.Upsert(spec, base); err != nil {
			t.Fatal(err)
		}
		const epID = "sched-20261216t074408z-5066d752"
		if err := a.d.schedules.RecordStartWithPreset(spec.ID, epID, spec.Preset, base); err != nil {
			t.Fatal(err)
		}
		writeLaunchLog(t, a.d.cfg.DBPath, spec.Preset, epID,
			"cannot open the credentials store: store: another process already holds the writer lock for \"/home/test/.ailang/world/credentials.db\" (lock file \"/home/test/.ailang/world/credentials.db.writer.lock\") — another session new/mint/revoke is writing this credentials store\n")

		// Reconcile past schedulerLaunchGraceSeconds with 0 minted sessions.
		reconcileAt := base.Add(time.Duration(schedulerLaunchGraceSeconds+1) * time.Second)
		a.d.runSchedulerTick(ctx, reconcileAt)

		rec, ok := a.d.schedules.Get(spec.ID)
		if !ok {
			t.Fatal("schedule missing")
		}
		if rec.ActiveEpisode != "" {
			t.Fatalf("ActiveEpisode = %q, want empty", rec.ActiveEpisode)
		}
		if rec.LastOutcome != schedule.OutcomeSkipped {
			t.Fatalf("LastOutcome = %q, want %q", rec.LastOutcome, schedule.OutcomeSkipped)
		}
		if rec.Breaker.ConsecutiveFailures != 0 || rec.Breaker.Paused || rec.Paused {
			t.Fatalf("credentials writer lock contention must not trip circuit breaker: paused=%v breaker=%+v", rec.Paused, rec.Breaker)
		}
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("AwaitingReviewEpisode = %q, want empty", rec.AwaitingReviewEpisode)
		}
		runs := a.d.schedules.Runs(spec.ID)
		if len(runs) != 1 || runs[0].Outcome != schedule.OutcomeSkipped || runs[0].HarmGrade != schedule.HarmH0 {
			t.Fatalf("unexpected runs after lock contention: %+v", runs)
		}
		if usage := a.d.schedules.Usage(spec.ID, reconcileAt); usage.DailyRuns != 0 {
			t.Fatalf("skipped lock-contention run must not count against quota, got %+v", usage)
		}
	})

	t.Run("pre_mint_non_credentials_or_generic_crash_still_trips_breaker", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			log  string
		}{
			{"world_db_lock", `store: another process already holds the writer lock for "/home/test/.ailang/world/world.db"`},
			{"generic_crash", `fatal: unexpected startup crash reading credentials config`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				a, _, presetSHA := setupEpisodeLaunchRig(t)
				ctx := boundedTestContext(t)
				base := time.Unix(a.d.approveNow(), 0).UTC()

				spec := approval.ScheduleSpec{
					Schema:         approval.ScheduleSchema,
					ID:             "crash-sched",
					Name:           "Crash",
					Preset:         "demo-preset",
					PresetSHA256:   presetSHA,
					Task:           "Run task",
					TriggerKind:    approval.TriggerInterval,
					EverySeconds:   43200,
					CircuitBreaker: approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 1},
				}
				if _, err := a.d.schedules.Upsert(spec, base); err != nil {
					t.Fatal(err)
				}
				const epID = "sched-20261216t074409z-11223344"
				if err := a.d.schedules.RecordStartWithPreset(spec.ID, epID, spec.Preset, base); err != nil {
					t.Fatal(err)
				}
				writeLaunchLog(t, a.d.cfg.DBPath, spec.Preset, epID, tc.log+"\n")

				a.d.runSchedulerTick(ctx, base.Add(time.Duration(schedulerLaunchGraceSeconds+1)*time.Second))

				rec, _ := a.d.schedules.Get(spec.ID)
				if rec.LastOutcome != schedule.OutcomeFailed || rec.Breaker.ConsecutiveFailures != 1 || !rec.Paused {
					t.Fatalf("%s must still trip circuit breaker, got outcome=%q paused=%v breaker=%+v", tc.name, rec.LastOutcome, rec.Paused, rec.Breaker)
				}
			})
		}
	})

	t.Run("minted_episode_failure_with_lock_text_still_trips_breaker", func(t *testing.T) {
		a, _, presetSHA := setupEpisodeLaunchRig(t)
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()

		spec := approval.ScheduleSpec{
			Schema:         approval.ScheduleSchema,
			ID:             "minted-fail",
			Name:           "Minted Fail",
			Preset:         "demo-preset",
			PresetSHA256:   presetSHA,
			Task:           "Run task",
			TriggerKind:    approval.TriggerInterval,
			EverySeconds:   43200,
			CircuitBreaker: approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 1},
		}
		if _, err := a.d.schedules.Upsert(spec, base); err != nil {
			t.Fatal(err)
		}
		const epID = "sched-20261216t074410z-55667788"
		if err := a.d.schedules.RecordStartWithPreset(spec.ID, epID, spec.Preset, base); err != nil {
			t.Fatal(err)
		}
		writeLaunchLog(t, a.d.cfg.DBPath, spec.Preset, epID,
			"store: another process already holds the writer lock for \"credentials.db\"\n")

		wr, err := store.OpenCredentials(a.d.credentialsPath)
		if err != nil {
			t.Fatal(err)
		}
		failedStart := successfulScheduleStart(epID)
		failedStart.Launches[0].Exit = 1
		failedStart.Launches[0].EndedAt = base.Add(30 * time.Second).Format(time.RFC3339)
		if err := wr.MintSessionWithStart(ctx, store.SessionRow{
			CredentialID: strings.Repeat("c", 64),
			EpisodeID:    epID,
			GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":10}]`,
			CreatedAt:    base.Unix(),
			ExpiresAt:    base.Add(time.Minute).Unix(),
		}, failedStart); err != nil {
			_ = wr.Close()
			t.Fatal(err)
		}
		_ = wr.Close()

		a.d.runSchedulerTick(ctx, base.Add(2*time.Minute))

		rec, _ := a.d.schedules.Get(spec.ID)
		if rec.LastOutcome != schedule.OutcomeFailed || rec.Breaker.ConsecutiveFailures != 1 || !rec.Paused {
			t.Fatalf("minted episode failure must still trip breaker, got outcome=%q paused=%v breaker=%+v", rec.LastOutcome, rec.Paused, rec.Breaker)
		}
	})

	t.Run("direct_spawn_writer_lock_error_is_non_punitive_and_retries", func(t *testing.T) {
		a, _, presetSHA := setupEpisodeLaunchRig(t)
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()
		seedStandingAllowance(t, a, "demo-preset", presetSHA, 10, base.Unix()+7*86400)

		failLock := true
		launches := 0
		a.d.episodeLauncher = func(spec episodeLaunchExec) error {
			if failLock {
				return &store.WriterAlreadyActive{
					DBPath:   a.d.credentialsPath,
					LockPath: a.d.credentialsPath + ".writer.lock",
				}
			}
			launches++
			return nil
		}

		spec := approval.ScheduleSpec{
			Schema:         approval.ScheduleSchema,
			ID:             "direct-lock",
			Name:           "Direct Lock",
			Preset:         "demo-preset",
			PresetSHA256:   presetSHA,
			Task:           "Run task",
			TriggerKind:    approval.TriggerInterval,
			EverySeconds:   600,
			CircuitBreaker: approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 1},
		}
		rec0, err := a.d.schedules.Upsert(spec, base)
		if err != nil {
			t.Fatal(err)
		}
		due := time.Unix(rec0.NextRunAtUnix, 0).UTC()
		a.d.runSchedulerTick(ctx, due)

		rec1, _ := a.d.schedules.Get(spec.ID)
		if rec1.Blocked.Kind != "credentials_lock" {
			t.Fatalf("Blocked = %+v, want kind=credentials_lock", rec1.Blocked)
		}
		if rec1.Breaker.ConsecutiveFailures != 0 || rec1.Paused || rec1.LastOutcome != schedule.OutcomeSkipped {
			t.Fatalf("direct lock error must be non-punitive, got outcome=%q paused=%v breaker=%+v", rec1.LastOutcome, rec1.Paused, rec1.Breaker)
		}
		if rec1.NextRunAtUnix != rec0.NextRunAtUnix {
			t.Fatalf("NextRunAtUnix = %d, want preserved %d for retry", rec1.NextRunAtUnix, rec0.NextRunAtUnix)
		}

		// Once lock clears, next tick launches cleanly and clears Blocked.
		failLock = false
		a.d.runSchedulerTick(ctx, due.Add(schedulerTickInterval))
		rec2, _ := a.d.schedules.Get(spec.ID)
		if launches != 1 || rec2.ActiveEpisode == "" || rec2.Blocked != (schedule.BlockState{}) {
			t.Fatalf("expected clean retry launch after lock cleared: launches=%d rec=%+v", launches, rec2)
		}
	})
}
