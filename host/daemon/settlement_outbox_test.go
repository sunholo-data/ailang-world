package daemon

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/cloudrunner"
	"github.com/sunholo-data/ailang-world/host/schedule"
)

func TestSettlementOutboxOptInDisabledWhenEmpty(t *testing.T) {
	spec := approval.ScheduleSpec{
		Schema:       approval.ScheduleSchema,
		ID:           "ailang-backlog",
		Name:         "AILANG Backlog",
		Preset:       "ailang-backlog-cloud",
		Task:         "Work backlog",
		TriggerKind:  approval.TriggerInterval,
		EverySeconds: 3600,
		// OutboxInboxes intentionally empty -> outbox disabled.
	}
	d := &Daemon{}
	called := 0
	d.outboxSender = func(context.Context, outboxMessage) error {
		called++
		return nil
	}
	d.emitSettlementOutbox(context.Background(), schedule.ScheduleRecord{Spec: spec}, settlementOutboxInput{
		EpisodeID: "sched-ep-1",
		SummaryMD: "[DECISION] Pick A or B\n[HANDOFF:user] Follow up\n[NOTIFY:ohmyailang]\nFIXED: #42",
		PRURL:     "https://github.com/sunholo-data/ailang/pull/99",
	})
	if called != 0 {
		t.Fatalf("expected 0 outbox sends when outbox_inboxes is empty, got %d", called)
	}
}

func TestSettlementOutboxEscalationsAndDefaultFeedbackInbox(t *testing.T) {
	spec := approval.ScheduleSpec{
		Schema:        approval.ScheduleSchema,
		ID:            "ailang-v1",
		Name:          "AILANG v1",
		Preset:        "ailang-v1-cloud",
		Task:          "Work v1",
		TriggerKind:   approval.TriggerInterval,
		EverySeconds:  3600,
		OutboxInboxes: []string{"user", "ailang-ops"},
		// FeedbackInbox omitted -> defaults to "user" since "user" is allowlisted.
	}
	d := &Daemon{}
	var sent []outboxMessage
	d.outboxSender = func(_ context.Context, msg outboxMessage) error {
		sent = append(sent, msg)
		return nil
	}

	d.emitSettlementOutbox(context.Background(), schedule.ScheduleRecord{Spec: spec}, settlementOutboxInput{
		EpisodeID: "sched-ep-esc",
		SummaryMD: strings.Join([]string{
			"Completed analysis.",
			"[DECISION] Should bytecode VM default to strict mode?",
			"- [NEEDS-DESIGN] Need wire schema for streaming tool outputs",
			"* [ROADMAP-GAP] Missing std/regex match groups",
			"[QUESTION] Should we backport to v1.7?",
		}, "\n"),
	})

	if len(sent) != 1 {
		t.Fatalf("sent len = %d, want 1 (%+v)", len(sent), sent)
	}
	msg := sent[0]
	if msg.Inbox != "user" {
		t.Fatalf("Inbox = %q, want user", msg.Inbox)
	}
	if msg.From != "ailang-world:ailang-v1" {
		t.Fatalf("From = %q, want ailang-world:ailang-v1", msg.From)
	}
	for _, want := range []string{"[DECISION]", "[NEEDS-DESIGN]", "[ROADMAP-GAP]", "[QUESTION]"} {
		if !strings.Contains(msg.Body, want) {
			t.Errorf("expected body to contain %q, got:\n%s", want, msg.Body)
		}
	}
	if strings.Contains(msg.Body, "Completed analysis.") {
		t.Errorf("non-signal prose should not be emitted in body:\n%s", msg.Body)
	}
}

func TestSettlementOutboxAllowlistAndHandoffAndCompletionRouting(t *testing.T) {
	spec := approval.ScheduleSpec{
		Schema:        approval.ScheduleSchema,
		ID:            "docs-mission",
		Name:          "Docs Mission",
		Preset:        "docs-mission-cloud",
		Task:          "Triage and fix",
		TriggerKind:   approval.TriggerInterval,
		EverySeconds:  3600,
		OutboxInboxes: []string{"user", "ohmyailang", "ailang-ops"},
		FeedbackInbox: "user",
	}
	d := &Daemon{}
	var sent []outboxMessage
	d.outboxSender = func(_ context.Context, msg outboxMessage) error {
		sent = append(sent, msg)
		return nil
	}

	d.emitSettlementOutbox(context.Background(), schedule.ScheduleRecord{Spec: spec}, settlementOutboxInput{
		EpisodeID: "sched-ep-route",
		PRURL:     "https://github.com/sunholo-data/ailang/pull/1299",
		SummaryMD: strings.Join([]string{
			"[DECISION] Keep legacy alias?",
			"[HANDOFF:ailang-ops] Deploy updated executor image",
			"[HANDOFF:unauthorized-inbox] Should be dropped by allowlist",
			"[NOTIFY:ohmyailang]",
			"[NOTIFY:not-allowlisted]",
			"FIXED: #512 Clarified package import docs",
		}, "\n"),
	})

	if len(sent) != 3 {
		t.Fatalf("sent len = %d, want 3 (user, ailang-ops, ohmyailang); got %+v", len(sent), sent)
	}

	byInbox := map[string]outboxMessage{}
	for _, m := range sent {
		byInbox[m.Inbox] = m
	}
	if _, forbidden := byInbox["unauthorized-inbox"]; forbidden {
		t.Fatal("allowlist violated: unauthorized-inbox received a message")
	}
	if _, forbidden := byInbox["not-allowlisted"]; forbidden {
		t.Fatal("allowlist violated: not-allowlisted received a message")
	}
	if !strings.Contains(byInbox["user"].Body, "[DECISION] Keep legacy alias?") {
		t.Fatalf("unexpected user message: %+v", byInbox["user"])
	}
	if byInbox["ailang-ops"].Body != "Deploy updated executor image" {
		t.Fatalf("unexpected ailang-ops handoff body: %q", byInbox["ailang-ops"].Body)
	}
	if !strings.Contains(byInbox["ohmyailang"].Body, "FIXED: #512") ||
		!strings.Contains(byInbox["ohmyailang"].Body, "https://github.com/sunholo-data/ailang/pull/1299") {
		t.Fatalf("unexpected ohmyailang completion body: %q", byInbox["ohmyailang"].Body)
	}

	// Non-allowlisted FeedbackInbox must never receive escalations.
	blockedSpec := spec
	blockedSpec.OutboxInboxes = []string{"ohmyailang"}
	blockedSpec.FeedbackInbox = "user" // not in OutboxInboxes
	sent = nil
	d.emitSettlementOutbox(context.Background(), schedule.ScheduleRecord{Spec: blockedSpec}, settlementOutboxInput{
		EpisodeID:   "sched-ep-origin",
		OriginInbox: "ohmyailang",
		PRURL:       "https://github.com/sunholo-data/ailang/pull/1300",
		SummaryMD:   "[QUESTION] Blocked escalation\nFIXED: #600 Resolved via originInbox",
	})
	if len(sent) != 1 || sent[0].Inbox != "ohmyailang" {
		t.Fatalf("expected only originInbox ohmyailang, got %+v", sent)
	}
}

func TestSettlementOutboxSecretRedactionAndBodyBound(t *testing.T) {
	spec := approval.ScheduleSpec{
		Schema:        approval.ScheduleSchema,
		ID:            "sec-check",
		Name:          "Security Check",
		Preset:        "sec-preset",
		Task:          "Check",
		TriggerKind:   approval.TriggerInterval,
		EverySeconds:  3600,
		OutboxInboxes: []string{"user"},
	}
	hmacSecret := []byte("super-secret-cloud-hmac-key-987654")
	d := &Daemon{}
	d.SetCloudHMACKey(hmacSecret)

	var sent []outboxMessage
	d.outboxSender = func(_ context.Context, msg outboxMessage) error {
		sent = append(sent, msg)
		return nil
	}

	longFiller := strings.Repeat("x", 2600)
	d.emitSettlementOutbox(context.Background(), schedule.ScheduleRecord{Spec: spec}, settlementOutboxInput{
		EpisodeID: "sched-ep-sec",
		SummaryMD: strings.Join([]string{
			"[QUESTION] Saw ghp_1234567890abcdef1234567890 and sk-ant-api03-abcdef1234567890",
			"[DECISION] Key AIzaSyD1234567890abcdef1234567890 and Bearer eyJhbGciOiJIUzI1NiJ9.payload.sig",
			"[ROADMAP-GAP] OPENAI_API_KEY=sk-proj-secretvalue999999 and hmac=" + string(hmacSecret),
			"[NEEDS-DESIGN] " + longFiller,
		}, "\n"),
	})

	if len(sent) != 1 {
		t.Fatalf("sent len = %d, want 1", len(sent))
	}
	body := sent[0].Body
	for _, leaked := range []string{
		"ghp_1234567890abcdef1234567890",
		"sk-ant-api03-abcdef1234567890",
		"AIzaSyD1234567890abcdef1234567890",
		"eyJhbGciOiJIUzI1NiJ9.payload.sig",
		"sk-proj-secretvalue999999",
		string(hmacSecret),
	} {
		if strings.Contains(body, leaked) {
			t.Fatalf("secret leaked in outbox body: %q", leaked)
		}
	}
	if !strings.Contains(body, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] markers in body: %s", body)
	}
	if len([]rune(body)) > outboxMaxBodyLen {
		t.Fatalf("body length = %d runes, exceeds cap %d", len([]rune(body)), outboxMaxBodyLen)
	}
	if !strings.HasSuffix(body, "...(truncated)") {
		t.Fatalf("expected truncation suffix on oversized body, got tail %q", body[len(body)-30:])
	}
}

func TestSettlementOutboxDeduplication(t *testing.T) {
	spec := approval.ScheduleSpec{
		Schema:        approval.ScheduleSchema,
		ID:            "dedup-sched",
		Name:          "Dedup Sched",
		Preset:        "p1",
		Task:          "Check",
		TriggerKind:   approval.TriggerInterval,
		EverySeconds:  3600,
		OutboxInboxes: []string{"user", "ailang-ops"},
	}
	var errBuf bytes.Buffer
	d := &Daemon{errLog: &errBuf}

	var (
		mu       sync.Mutex
		sent     []outboxMessage
		failOnce = true
	)
	d.outboxSender = func(_ context.Context, msg outboxMessage) error {
		mu.Lock()
		defer mu.Unlock()
		if msg.Inbox == "ailang-ops" && failOnce {
			failOnce = false
			return errors.New("transient transport error")
		}
		sent = append(sent, msg)
		return nil
	}

	input := settlementOutboxInput{
		EpisodeID: "sched-ep-dedup-1",
		SummaryMD: "[DECISION] Confirm rollout\n[HANDOFF:ailang-ops] Restart worker",
	}

	// First call: "user" succeeds and is marked sent; "ailang-ops" fails non-fatally.
	d.emitSettlementOutbox(context.Background(), schedule.ScheduleRecord{Spec: spec}, input)
	if len(sent) != 1 || sent[0].Inbox != "user" {
		t.Fatalf("after call 1, sent = %+v, want only user", sent)
	}
	if !strings.Contains(errBuf.String(), "transient transport error") {
		t.Fatalf("expected non-fatal send error logged, got %q", errBuf.String())
	}

	// Second call (e.g. polling retry): "user" is deduplicated; "ailang-ops" retries and succeeds.
	d.emitSettlementOutbox(context.Background(), schedule.ScheduleRecord{Spec: spec}, input)
	if len(sent) != 2 || sent[1].Inbox != "ailang-ops" {
		t.Fatalf("after call 2, sent = %+v, want user then ailang-ops", sent)
	}

	// Third call: both (episodeID, inbox) pairs are deduplicated -> 0 additional sends.
	d.emitSettlementOutbox(context.Background(), schedule.ScheduleRecord{Spec: spec}, input)
	if len(sent) != 2 {
		t.Fatalf("after call 3, sent = %d, want 2 (no double-sends)", len(sent))
	}

	// Different episodeID must send again.
	input2 := input
	input2.EpisodeID = "sched-ep-dedup-2"
	d.emitSettlementOutbox(context.Background(), schedule.ScheduleRecord{Spec: spec}, input2)
	if len(sent) != 4 {
		t.Fatalf("after new episode, sent = %d, want 4", len(sent))
	}
}

func TestSettlementOutboxWiredIntoCloudSettlement(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)
	now := time.Unix(a.d.approveNow(), 0).UTC()
	hmacKey := []byte("0123456789abcdef0123456789abcdef")
	a.d.SetCloudHMACKey(hmacKey)

	cloudSHA := writeCloudPresetFile(t, a.d.presetsDir, "ailang-backlog-cloud", "ailang-agent-executor-codex-go", 4)
	seedStandingAllowance(t, a, "ailang-backlog-cloud", cloudSHA, 10, now.Unix()+86400)

	fake := newFakeCloudDispatcher()
	a.d.SetCloudRunner(fake)

	var sent []outboxMessage
	a.d.outboxSender = func(_ context.Context, msg outboxMessage) error {
		sent = append(sent, msg)
		if msg.Inbox == "ailang-ops" {
			return errors.New("simulated non-fatal send failure")
		}
		return nil
	}

	spec := approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "ailang-backlog",
		Name:            "AILANG Backlog",
		Preset:          "ailang-backlog-cloud",
		PresetSHA256:    cloudSHA,
		Task:            "Resolve backlog",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    3600,
		AllowAutonomous: true,
		OutboxInboxes:   []string{"user", "ailang-ops"},
	}
	if _, err := a.d.schedules.Upsert(spec, now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}

	// Tick 1: dispatch.
	a.d.runSchedulerTick(context.Background(), now)
	rec, _ := a.d.schedules.Get("ailang-backlog")

	// Prepare signed terminal result with signals.
	res := &cloudrunner.EpisodeResult{
		Schema:        cloudrunner.ResultSchema,
		EpisodeID:     rec.ActiveEpisode,
		ExecutionName: rec.ActiveCloudExecution,
		ExitCode:      0,
		Outcome:       "ok",
		SummaryMD:     "[DECISION] Promote rule to default?\n[HANDOFF:ailang-ops] Check quota alerts",
	}
	if _, err := cloudrunner.SignResult(res, hmacKey); err != nil {
		t.Fatal(err)
	}
	fake.mu.Lock()
	fake.pollStates[rec.ActiveCloudExecution] = cloudrunner.ExecutionStatus{
		Name:  rec.ActiveCloudExecution,
		State: cloudrunner.StateSucceeded,
	}
	fake.results[rec.ActiveCloudResultURI] = res
	fake.mu.Unlock()

	// Tick 2: settle -> must emit outbox messages and still settle episode cleanly despite one send error!
	a.d.runSchedulerTick(context.Background(), now.Add(5*time.Minute))

	rec, _ = a.d.schedules.Get("ailang-backlog")
	if rec.ActiveEpisode != "" || rec.LastOutcome != schedule.OutcomeOK {
		t.Fatalf("episode settlement should succeed even if an outbox send fails: %+v", rec)
	}
	if len(sent) != 2 {
		t.Fatalf("expected 2 outbox send attempts (user, ailang-ops), got %+v", sent)
	}
	if sent[0].Inbox != "user" || !strings.Contains(sent[0].Body, "[DECISION] Promote rule to default?") {
		t.Fatalf("unexpected user message: %+v", sent[0])
	}
	if sent[1].Inbox != "ailang-ops" || sent[1].Body != "Check quota alerts" {
		t.Fatalf("unexpected ailang-ops message: %+v", sent[1])
	}
}

func TestSettlementOutboxWiredIntoLocalScheduledFinish(t *testing.T) {
	a, _, localSHA := setupEpisodeLaunchRig(t)
	now := time.Unix(a.d.approveNow(), 0).UTC()
	seedStandingAllowance(t, a, "demo-preset", localSHA, 10, now.Unix()+86400)

	var sent []outboxMessage
	a.d.outboxSender = func(_ context.Context, msg outboxMessage) error {
		sent = append(sent, msg)
		return nil
	}
	a.d.schedulerDeliveryRunner = func(_ context.Context, _ schedule.ScheduleRecord, _ string, _ time.Time) (schedulerDeliveryResult, error) {
		return schedulerDeliveryResult{
			CommitSHA: "abcdef123456",
			Status:    "draft_pr",
			PRNumber:  77,
			PRURL:     "https://github.com/sunholo-data/ailang-world/pull/77",
			Note:      "[NOTIFY:ohmyailang]\nFIXED: #77 Local delivery completed\n[QUESTION] Ready to promote?",
		}, nil
	}

	spec := approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "local-outbox-sched",
		Name:            "Local Outbox",
		Preset:          "demo-preset",
		PresetSHA256:    localSHA,
		Task:            "Run local task",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    3600,
		DeliveryMode:    approval.DeliveryModeAutoDraftPR,
		AllowAutonomous: true,
		OutboxInboxes:   []string{"user", "ohmyailang"},
	}
	if _, err := a.d.schedules.Upsert(spec, now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := a.d.schedules.RecordStart("local-outbox-sched", reviewEpisode, now.Add(-10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	// Seed an expired session + completed launch record so runSchedulerTick settles reviewEpisode cleanly.
	mintScheduleSession(a, now.Add(-10*time.Minute), now.Add(-1*time.Minute), successfulScheduleStart(reviewEpisode), false)

	a.d.runSchedulerTick(context.Background(), now)

	rec, _ := a.d.schedules.Get("local-outbox-sched")
	if rec.ActiveEpisode != "" || rec.LastOutcome != schedule.OutcomeOK {
		t.Fatalf("expected local scheduled episode settled ok, got %+v", rec)
	}
	if len(sent) != 2 {
		t.Fatalf("expected 2 outbox messages (user, ohmyailang), got %+v", sent)
	}
	byInbox := map[string]outboxMessage{}
	for _, m := range sent {
		byInbox[m.Inbox] = m
	}
	if !strings.Contains(byInbox["user"].Body, "[QUESTION] Ready to promote?") {
		t.Fatalf("unexpected user message: %+v", byInbox["user"])
	}
	if !strings.Contains(byInbox["ohmyailang"].Body, "FIXED: #77") ||
		!strings.Contains(byInbox["ohmyailang"].Body, "https://github.com/sunholo-data/ailang-world/pull/77") {
		t.Fatalf("unexpected ohmyailang message: %+v", byInbox["ohmyailang"])
	}
}

func TestSettlementOutboxDefaultMessagesBinCLI(t *testing.T) {
	dir := t.TempDir()
	connDir := filepath.Join(dir, "connectors")
	if err := os.MkdirAll(connDir, 0o700); err != nil {
		t.Fatal(err)
	}
	capturePath := filepath.Join(dir, "captured.txt")
	fakeBin := filepath.Join(dir, "fake-ailang-ops")
	script := "#!/bin/sh\n" +
		"printf 'BACKEND=%s\\nPROJECT=%s\\n' \"$AILANG_STORAGE_MESSAGING\" \"$AILANG_MESSAGES_PROJECT\" > " + capturePath + "\n" +
		"for arg in \"$@\"; do printf 'ARG=%s\\n' \"$arg\" >> " + capturePath + "; done\n"
	if err := os.WriteFile(fakeBin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}

	connJSON := `{
  "schema": "world/connector/v1",
  "name": "ailang-messages",
  "transport": "ailang-messages",
  "messages_bin": "` + fakeBin + `",
  "messages_store": {"backend": "gcp", "project": "ailang-multivac"},
  "tools": {"list_inboxes": {"mode": "read"}}
}`
	if err := os.WriteFile(filepath.Join(connDir, "ailang-messages.json"), []byte(connJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	d := &Daemon{cfg: Config{ConnectorsDir: connDir}}
	err := d.defaultOutboxSend(context.Background(), outboxMessage{
		Inbox:      "user",
		Title:      "[ailang-v1] escalation (ep-1)",
		Body:       "[DECISION] Ship it?",
		From:       "ailang-world:ailang-v1",
		ScheduleID: "ailang-v1",
		EpisodeID:  "ep-1",
	})
	if err != nil {
		t.Fatalf("defaultOutboxSend: %v", err)
	}

	raw, err := os.ReadFile(capturePath)
	if err != nil {
		t.Fatalf("read captured args: %v", err)
	}
	got := string(raw)
	for _, want := range []string{
		"BACKEND=gcp\n",
		"PROJECT=ailang-multivac\n",
		"ARG=messages\n",
		"ARG=send\n",
		"ARG=user\n",
		"ARG=[DECISION] Ship it?\n",
		"ARG=--title\n",
		"ARG=[ailang-v1] escalation (ep-1)\n",
		"ARG=--from\n",
		"ARG=ailang-world:ailang-v1\n",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("captured output missing %q:\n%s", want, got)
		}
	}
}

func TestSettlementOutboxStructuredMessagesAndWorldReport(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)
	now := time.Unix(a.d.approveNow(), 0).UTC()
	hmacKey := []byte("0123456789abcdef0123456789abcdef")
	a.d.SetCloudHMACKey(hmacKey)

	cloudSHA := writeCloudPresetFile(t, a.d.presetsDir, "ailang-backlog-cloud", "ailang-agent-executor-codex-go", 4)
	seedStandingAllowance(t, a, "ailang-backlog-cloud", cloudSHA, 10, now.Unix()+86400)

	fake := newFakeCloudDispatcher()
	a.d.SetCloudRunner(fake)

	var sent []outboxMessage
	a.d.outboxSender = func(_ context.Context, msg outboxMessage) error {
		sent = append(sent, msg)
		return nil
	}

	spec := approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "ailang-structured-outbox",
		Name:            "Structured Outbox",
		Preset:          "ailang-backlog-cloud",
		PresetSHA256:    cloudSHA,
		Task:            "Resolve task and notify allowed inboxes",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    3600,
		AllowAutonomous: true,
		OutboxInboxes:   []string{"user", "daneel", "aipla"},
	}
	if _, err := a.d.schedules.Upsert(spec, now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}

	// Tick 1: dispatch -> verify EpisodeRequest carries outbox_inboxes.
	a.d.runSchedulerTick(context.Background(), now)
	if len(fake.dispatched) != 1 {
		t.Fatalf("dispatched = %d, want 1", len(fake.dispatched))
	}
	if len(fake.dispatched[0].OutboxInboxes) != 3 || fake.dispatched[0].OutboxInboxes[1] != "daneel" {
		t.Fatalf("dispatched request missing OutboxInboxes: %+v", fake.dispatched[0].OutboxInboxes)
	}

	rec, _ := a.d.schedules.Get("ailang-structured-outbox")
	res := &cloudrunner.EpisodeResult{
		Schema:        cloudrunner.ResultSchema,
		EpisodeID:     rec.ActiveEpisode,
		ExecutionName: rec.ActiveCloudExecution,
		ExitCode:      0,
		Outcome:       "ok",
		SummaryMD:     "Completed work cleanly.",
		WorldReport: &cloudrunner.WorldReportSummary{
			TotalCalls:   14,
			CallsByTool:  map[string]int{"workspace-checkpoint": 2, "ailang-check": 3, "ailang-verify": 2, "ailang-read": 7},
			CheckCalls:   3,
			VerifyCalls:  2,
			PlanRefusals: 1,
		},
		OutboxMessages: []cloudrunner.OutboxMessageWire{
			{Inbox: "daneel", Title: "Roadmap follow-up", Body: "Added Z3 check; secret ghp_1234567890abcdef1234567890"},
			{Inbox: "aipla", Title: "Auth realm ready", Body: "Please validate login flow"},
			{Inbox: "evil-unapproved", Title: "Blocked", Body: "Must be dropped by Z3 allowlist"},
			{Inbox: "USER", Title: "Case mismatch", Body: "Must be dropped"},
		},
	}
	if _, err := cloudrunner.SignResult(res, hmacKey); err != nil {
		t.Fatal(err)
	}
	fake.mu.Lock()
	fake.pollStates[rec.ActiveCloudExecution] = cloudrunner.ExecutionStatus{
		Name:  rec.ActiveCloudExecution,
		State: cloudrunner.StateSucceeded,
	}
	fake.results[rec.ActiveCloudResultURI] = res
	fake.mu.Unlock()

	// Tick 2: settle -> structured outbox validated + world_report persisted.
	a.d.runSchedulerTick(context.Background(), now.Add(5*time.Minute))

	if len(sent) != 2 {
		t.Fatalf("sent = %d, want 2 (daneel, aipla); got %+v", len(sent), sent)
	}
	if sent[0].Inbox != "daneel" || strings.Contains(sent[0].Body, "ghp_1234567890abcdef1234567890") || !strings.Contains(sent[0].Body, "[REDACTED]") {
		t.Fatalf("unexpected daneel message: %+v", sent[0])
	}
	if sent[1].Inbox != "aipla" || sent[1].Title != "Auth realm ready" {
		t.Fatalf("unexpected aipla message: %+v", sent[1])
	}

	settled, ok := a.d.schedules.Get("ailang-structured-outbox")
	if !ok || settled.LastWorldReport == nil {
		t.Fatalf("expected LastWorldReport persisted on schedule record, got %+v", settled)
	}
	if settled.LastWorldReport.TotalCalls != 14 || settled.LastWorldReport.CheckCalls != 3 || settled.LastWorldReport.VerifyCalls != 2 || settled.LastWorldReport.PlanRefusals != 1 {
		t.Fatalf("unexpected LastWorldReport: %+v", settled.LastWorldReport)
	}

	runs := a.d.schedules.Runs("ailang-structured-outbox")
	if len(runs) == 0 || runs[len(runs)-1].WorldReport == nil || runs[len(runs)-1].WorldReport.TotalCalls != 14 {
		t.Fatalf("expected WorldReport persisted on RunRecord, got %+v", runs)
	}

	// Verify formatCloudWorldReportNote formats the tool stats cleanly for Studio overlay.
	note := formatCloudWorldReportNote(settled.LastWorldReport)
	if !strings.Contains(note, "World MCP: 14 calls") || !strings.Contains(note, "check: 3") || !strings.Contains(note, "verify: 2") || !strings.Contains(note, "refusals: 1") {
		t.Fatalf("unexpected world report summary note: %q", note)
	}
}
