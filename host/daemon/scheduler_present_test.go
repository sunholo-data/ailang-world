package daemon

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
)

func TestScheduledReviewBriefHighSignalTaggingAndRedaction(t *testing.T) {
	rec := schedule.ScheduleRecord{
		Spec: approval.ScheduleSpec{
			ID:     "world-mission",
			Name:   "World Mission",
			Preset: "world-codex",
		},
		LastDeliveryStatus:    "downgraded_to_draft",
		LastDeliveryNote:      "outside allowed_paths: design_docs/docs-mission-log.md",
		AwaitingReviewEpisode: "sched-20270102t043807z-a1b2c3d4",
	}
	rep := EpisodeReport{
		Episode:    "sched-20270102t043807z-a1b2c3d4",
		TotalCalls: 4,
	}
	summary := strings.Join([]string{
		"Completed routine checks.",
		"- [ROADMAP-GAP] Need std/regex capture groups for parser",
		"* [DECISION] Ratify default strict mode (token ghp_0123456789abcdef0123456789 <script>alert(1)</script>)",
		"[QUESTION] Keep legacy alias? https://evil.example/leak",
		"Normal prose mentioning [DECISION] in the middle must be ignored.",
	}, "\n")

	view := buildScheduledReviewBriefViewWithSummary(rec, rep, schedule.OutcomeOK, summary)
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if _, err := surface.ValidateA2UIView(raw); err != nil {
		t.Fatalf("ValidateA2UIView: %v\npayload=%s", err, string(raw))
	}
	if view.Title != "[DECISION] Review Brief · World Mission" {
		t.Fatalf("title = %q, want %q", view.Title, "[DECISION] Review Brief · World Mission")
	}

	rawStr := string(raw)
	for _, forbidden := range []string{"ghp_0123456789abcdef0123456789", "<script", "https://evil.example"} {
		if strings.Contains(rawStr, forbidden) {
			t.Fatalf("review-brief leaked unsanitized/unredacted substring %q: %s", forbidden, rawStr)
		}
	}
	if !strings.Contains(rawStr, "[REDACTED]") {
		t.Fatalf("expected secret redaction marker in review-brief: %s", rawStr)
	}

	byID := map[string]surface.A2UIComponent{}
	for _, c := range view.Components {
		byID[c.ID] = c
	}
	sigBadge, ok := byID["badge-signal"]
	if !ok {
		t.Fatal("missing badge-signal component")
	}
	if sigBadge.Props["label"] != "[DECISION]" || sigBadge.Props["tier"] != "high" || sigBadge.Props["tone"] != "warn" {
		t.Fatalf("unexpected badge-signal props: %+v", sigBadge.Props)
	}
	sigCard, ok := byID["signals"]
	if !ok {
		t.Fatal("missing signals card for high-signal brief")
	}
	cardTitle, _ := sigCard.Props["title"].(string)
	for _, want := range []string{"[ROADMAP-GAP]", "[DECISION]", "[QUESTION]", "[DOWNGRADED]", "[REVIEW-HOLD]"} {
		if !strings.Contains(cardTitle, want) {
			t.Fatalf("signals card title %q missing %q", cardTitle, want)
		}
	}
	sigList, ok := byID["signals-list"]
	if !ok {
		t.Fatal("missing signals-list component")
	}
	items, _ := sigList.Props["items"].([]any)
	if len(items) != 5 {
		t.Fatalf("signals-list len = %d, want 5 (3 summary signals + downgrade + review-hold), got %+v", len(items), items)
	}
	if strings.Contains(rawStr, "Normal prose mentioning") {
		t.Fatalf("mid-line prose should not be extracted as signal: %s", rawStr)
	}
}

func TestScheduledReviewBriefRoutineFYIStaysQuiet(t *testing.T) {
	rec := schedule.ScheduleRecord{
		Spec: approval.ScheduleSpec{
			ID:     "nightly-audit",
			Name:   "Nightly Audit",
			Preset: "demo-preset",
		},
		LastDeliveryStatus: "merged",
	}
	rep := EpisodeReport{
		Episode:    "sched-20270102t050000z-11223344",
		TotalCalls: 2,
	}
	view := buildScheduledReviewBriefViewWithSummary(rec, rep, schedule.OutcomeOK, "All checks passed cleanly. No issues found.")
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if _, err := surface.ValidateA2UIView(raw); err != nil {
		t.Fatalf("ValidateA2UIView: %v", err)
	}
	if view.Title != "Review Brief · Nightly Audit" {
		t.Fatalf("routine title = %q, want calm %q", view.Title, "Review Brief · Nightly Audit")
	}
	byID := map[string]surface.A2UIComponent{}
	for _, c := range view.Components {
		byID[c.ID] = c
	}
	sigBadge := byID["badge-signal"]
	if sigBadge.Props["label"] != "[fyi]" || sigBadge.Props["tier"] != "fyi" || sigBadge.Props["tone"] != "neutral" {
		t.Fatalf("unexpected fyi badge-signal props: %+v", sigBadge.Props)
	}
	if _, hasSignals := byID["signals"]; hasSignals {
		t.Fatal("routine [fyi] brief must not emit a signals attention card")
	}
}

func TestSchedulerTickPresentsDowngradedDeliveryInBriefAndSurfaceJSON(t *testing.T) {
	a, _, presetSHA := setupEpisodeLaunchRig(t)
	base := time.Unix(a.d.approveNow(), 0).UTC()
	ctx := boundedTestContext(t)

	spec := approval.ScheduleSpec{
		Schema:             approval.ScheduleSchema,
		ID:                 "docs-mission",
		Name:               "Docs Mission",
		Preset:             "demo-preset",
		PresetSHA256:       presetSHA,
		Task:               "Sync docs",
		TriggerKind:        approval.TriggerInterval,
		EverySeconds:       3600,
		DeliveryMode:       approval.DeliveryModeAutoMergeOnGreen,
		PauseUntilFinished: true,
	}
	if _, err := a.d.schedules.Upsert(spec, base); err != nil {
		t.Fatal(err)
	}
	const epID = "sched-20270102t060000z-feedface"
	if err := a.d.schedules.RecordStart("docs-mission", epID, base); err != nil {
		t.Fatal(err)
	}

	wr, err := store.OpenCredentials(a.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := wr.MintSessionWithStart(ctx, store.SessionRow{
		CredentialID: strings.Repeat("6", 64),
		EpisodeID:    epID,
		GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":10}]`,
		CreatedAt:    base.Unix(),
		ExpiresAt:    base.Add(30 * time.Second).Unix(),
	}, successfulScheduleStart(epID)); err != nil {
		_ = wr.Close()
		t.Fatal(err)
	}
	_ = wr.Close()

	// Stub delivery to return a downgraded draft PR that requires review.
	a.d.schedulerDeliveryRunner = func(_ context.Context, _ schedule.ScheduleRecord, _ string, _ time.Time) (schedulerDeliveryResult, error) {
		return schedulerDeliveryResult{
			Status:      "downgraded_to_draft",
			PRNumber:    2793,
			PRURL:       "https://github.com/sunholo-data/ailang-world/pull/2793",
			Note:        "changed path outside allowed_paths: design_docs/docs-mission-log.md",
			NeedsReview: true,
		}, nil
	}

	a.d.runSchedulerTick(ctx, base.Add(2*time.Minute))

	views, err := a.d.readEpisodeViews(ctx, epID)
	if err != nil {
		t.Fatalf("readEpisodeViews: %v", err)
	}
	if len(views) != 1 {
		t.Fatalf("views len = %d, want 1", len(views))
	}
	if views[0].View.Title != "[DOWNGRADED] Review Brief · Docs Mission" {
		t.Fatalf("title = %q, want %q", views[0].View.Title, "[DOWNGRADED] Review Brief · Docs Mission")
	}

	// GET /surface/schedules.json exposes last_signal_tag/tier/episode/summary.
	req := httptest.NewRequest(http.MethodGet, "/surface/schedules.json", nil)
	recW := httptest.NewRecorder()
	a.d.handleSurfaceSchedules(recW, req, nil)
	if recW.Code != http.StatusOK {
		t.Fatalf("GET /surface/schedules.json status = %d, body=%s", recW.Code, recW.Body.String())
	}
	var resp surfaceSchedulesResponse
	if err := json.Unmarshal(recW.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal schedules response: %v", err)
	}
	if len(resp.Schedules) != 1 {
		t.Fatalf("schedules len = %d, want 1", len(resp.Schedules))
	}
	got := resp.Schedules[0]
	if got.LastSignalTag != "[DOWNGRADED]" || got.LastSignalTier != "high" || got.LastSignalEpisode != epID {
		t.Fatalf("unexpected signal fields: tag=%q tier=%q ep=%q", got.LastSignalTag, got.LastSignalTier, got.LastSignalEpisode)
	}
	if !strings.Contains(got.LastSignalSummary, "downgraded") {
		t.Fatalf("expected downgrade detail in last_signal_summary, got %q", got.LastSignalSummary)
	}

	// Once delivery settles to merged and awaiting review clears, signal dynamically drops to [fyi].
	if err := a.d.schedules.RecordDelivery("docs-mission", "abc123", "merged", 2793, "https://github.com/sunholo-data/ailang-world/pull/2793", "merged", base.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := a.d.schedules.SetAwaitingReview("docs-mission", "", base.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	updated, ok := a.d.schedules.Get("docs-mission")
	if !ok {
		t.Fatal("schedule missing")
	}
	afterSig := a.d.scheduleBriefSignalFor(updated)
	if afterSig.Tag != "[fyi]" || afterSig.Tier != "fyi" {
		t.Fatalf("expected signal to clear to [fyi] after merge, got %+v", afterSig)
	}
}
