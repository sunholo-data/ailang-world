package approval

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"
)

func TestQuotaPolicyValidate(t *testing.T) {
	valid := []QuotaPolicy{
		{}, // all zero = unbounded
		{
			Daily:   QuotaWindow{MaxRuns: 5, MaxCostUSD: 10.5},
			Weekly:  QuotaWindow{MaxRuns: 25, MaxCostUSD: 50},
			Monthly: QuotaWindow{MaxRuns: 100, MaxCostUSD: 200},
		},
		{
			Daily: QuotaWindow{MaxRuns: 1, MaxCostUSD: 0},
		},
	}
	for i, p := range valid {
		if err := p.Validate(); err != nil {
			t.Errorf("valid[%d]: unexpected error: %v", i, err)
		}
	}

	invalid := []struct {
		name   string
		policy QuotaPolicy
	}{
		{"neg-daily-runs", QuotaPolicy{Daily: QuotaWindow{MaxRuns: -1}}},
		{"neg-daily-cost", QuotaPolicy{Daily: QuotaWindow{MaxCostUSD: -0.01}}},
		{"neg-weekly-runs", QuotaPolicy{Weekly: QuotaWindow{MaxRuns: -2}}},
		{"neg-weekly-cost", QuotaPolicy{Weekly: QuotaWindow{MaxCostUSD: -1}}},
		{"neg-monthly-runs", QuotaPolicy{Monthly: QuotaWindow{MaxRuns: -5}}},
		{"neg-monthly-cost", QuotaPolicy{Monthly: QuotaWindow{MaxCostUSD: -10}}},
		{"nan-cost", QuotaPolicy{Daily: QuotaWindow{MaxCostUSD: math.NaN()}}},
		{"inf-cost", QuotaPolicy{Weekly: QuotaWindow{MaxCostUSD: math.Inf(1)}}},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.policy.Validate()
			if !errors.Is(err, ErrQuotaInvalid) {
				t.Fatalf("got %v, want ErrQuotaInvalid", err)
			}
		})
	}
}

func TestEvaluateQuota(t *testing.T) {
	policy := QuotaPolicy{
		Daily:   QuotaWindow{MaxRuns: 5, MaxCostUSD: 10.0},
		Weekly:  QuotaWindow{MaxRuns: 20, MaxCostUSD: 40.0},
		Monthly: QuotaWindow{MaxRuns: 50, MaxCostUSD: 100.0},
	}

	// Well under all limits.
	res := EvaluateQuota(policy, QuotaUsage{
		DailyRuns: 4, WeeklyRuns: 19, MonthlyRuns: 49,
		DailyCostUSD: 9.99, WeeklyCostUSD: 39.99, MonthlyCostUSD: 99.99,
	})
	if !res.Allowed || res.Window != "" || res.Reason != "" {
		t.Fatalf("under all limits: got %+v, want Allowed=true", res)
	}

	// Zero policy = unbounded.
	res = EvaluateQuota(QuotaPolicy{}, QuotaUsage{
		DailyRuns: 1000, WeeklyRuns: 5000, MonthlyRuns: 20000,
		DailyCostUSD: 9999, WeeklyCostUSD: 99999, MonthlyCostUSD: 999999,
	})
	if !res.Allowed {
		t.Fatalf("unbounded policy: got %+v, want Allowed=true", res)
	}

	cases := []struct {
		name       string
		policy     QuotaPolicy
		usage      QuotaUsage
		wantWindow string
		wantSubstr string
	}{
		{
			name:       "daily-runs-exact-boundary",
			policy:     policy,
			usage:      QuotaUsage{DailyRuns: 5, WeeklyRuns: 5, MonthlyRuns: 5},
			wantWindow: "daily",
			wantSubstr: "daily",
		},
		{
			name:       "daily-runs-over",
			policy:     policy,
			usage:      QuotaUsage{DailyRuns: 7, WeeklyRuns: 7, MonthlyRuns: 7},
			wantWindow: "daily",
			wantSubstr: "daily",
		},
		{
			name:       "daily-cost-exact-boundary",
			policy:     policy,
			usage:      QuotaUsage{DailyRuns: 1, DailyCostUSD: 10.0, WeeklyCostUSD: 10.0, MonthlyCostUSD: 10.0},
			wantWindow: "daily",
			wantSubstr: "daily cost",
		},
		{
			name:       "weekly-runs-exact-boundary",
			policy:     policy,
			usage:      QuotaUsage{DailyRuns: 1, WeeklyRuns: 20, MonthlyRuns: 20},
			wantWindow: "weekly",
			wantSubstr: "weekly run",
		},
		{
			name:       "weekly-cost-over",
			policy:     policy,
			usage:      QuotaUsage{DailyCostUSD: 5.0, WeeklyCostUSD: 42.5, MonthlyCostUSD: 42.5},
			wantWindow: "weekly",
			wantSubstr: "weekly cost",
		},
		{
			name:       "monthly-runs-exact-boundary",
			policy:     policy,
			usage:      QuotaUsage{DailyRuns: 2, WeeklyRuns: 10, MonthlyRuns: 50},
			wantWindow: "monthly",
			wantSubstr: "monthly run",
		},
		{
			name:       "monthly-cost-exact-boundary",
			policy:     policy,
			usage:      QuotaUsage{DailyCostUSD: 1.0, WeeklyCostUSD: 10.0, MonthlyCostUSD: 100.0},
			wantWindow: "monthly",
			wantSubstr: "monthly cost",
		},
		{
			name:       "negative-usage-refused",
			policy:     policy,
			usage:      QuotaUsage{DailyRuns: -1},
			wantWindow: "daily",
			wantSubstr: "negative",
		},
		{
			name:       "negative-policy-refused",
			policy:     QuotaPolicy{Daily: QuotaWindow{MaxRuns: -1}},
			usage:      QuotaUsage{},
			wantWindow: "",
			wantSubstr: "invalid quota policy",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := EvaluateQuota(tc.policy, tc.usage)
			if got.Allowed {
				t.Fatalf("expected refusal, got Allowed=true")
			}
			if got.Window != tc.wantWindow {
				t.Errorf("window = %q, want %q (reason: %q)", got.Window, tc.wantWindow, got.Reason)
			}
			if !strings.Contains(strings.ToLower(got.Reason), tc.wantSubstr) {
				t.Errorf("reason = %q, want substring %q", got.Reason, tc.wantSubstr)
			}
		})
	}
}

func TestCircuitBreakerLifecycle(t *testing.T) {
	if err := (CircuitBreakerPolicy{MaxConsecutiveFailures: -1}).Validate(); !errors.Is(err, ErrBreakerInvalid) {
		t.Fatalf("negative max failures: got %v, want ErrBreakerInvalid", err)
	}
	if err := (CircuitBreakerPolicy{CooldownSeconds: -10}).Validate(); !errors.Is(err, ErrBreakerInvalid) {
		t.Fatalf("negative cooldown: got %v, want ErrBreakerInvalid", err)
	}

	policy := CircuitBreakerPolicy{
		MaxConsecutiveFailures: 3,
		CooldownSeconds:        120,
		PauseOnDrift:           true,
	}
	var st CircuitBreakerState
	t0 := int64(1_700_000_000)

	// Initial state: allowed.
	if ok, reason := EvaluateCircuitBreaker(policy, st, false, t0); !ok || reason != "" {
		t.Fatalf("initial: got ok=%v reason=%q, want allowed", ok, reason)
	}

	// Drift pauses when PauseOnDrift is true.
	if ok, reason := EvaluateCircuitBreaker(policy, st, true, t0); ok || !strings.Contains(reason, "drift") {
		t.Fatalf("drift with PauseOnDrift=true: got ok=%v reason=%q", ok, reason)
	}
	// Drift allowed when PauseOnDrift is false.
	noDriftPolicy := policy
	noDriftPolicy.PauseOnDrift = false
	if ok, _ := EvaluateCircuitBreaker(noDriftPolicy, st, true, t0); !ok {
		t.Fatalf("drift with PauseOnDrift=false should be allowed")
	}

	// Failure 1 -> cooldown active, not paused yet.
	st = RecordOutcome(policy, st, false, "exit 1", t0)
	if st.ConsecutiveFailures != 1 || st.Paused || st.CooldownUntilUnix != t0+120 {
		t.Fatalf("after failure 1: %+v", st)
	}
	if ok, reason := EvaluateCircuitBreaker(policy, st, false, t0+60); ok || !strings.Contains(reason, "cooldown") {
		t.Fatalf("during cooldown: got ok=%v reason=%q", ok, reason)
	}
	// After cooldown expires -> allowed again.
	if ok, reason := EvaluateCircuitBreaker(policy, st, false, t0+120); !ok || reason != "" {
		t.Fatalf("after cooldown expiry: got ok=%v reason=%q, want allowed", ok, reason)
	}

	// Failure 2 -> still not paused.
	st = RecordOutcome(policy, st, false, "timeout", t0+200)
	if st.ConsecutiveFailures != 2 || st.Paused {
		t.Fatalf("after failure 2: %+v", st)
	}

	// Success resets ConsecutiveFailures and CooldownUntilUnix.
	st = RecordOutcome(policy, st, true, "", t0+400)
	if st.ConsecutiveFailures != 0 || st.CooldownUntilUnix != 0 || st.Paused {
		t.Fatalf("after success reset: %+v", st)
	}

	// 3 consecutive failures trigger auto-pause.
	st = RecordOutcome(policy, st, false, "err1", t0+500)
	st = RecordOutcome(policy, st, false, "err2", t0+700)
	st = RecordOutcome(policy, st, false, "err3", t0+900)
	if !st.Paused || st.ConsecutiveFailures != 3 || st.PausedAtUnix != t0+900 {
		t.Fatalf("after 3 failures: %+v", st)
	}
	if !strings.Contains(st.PauseReason, "err3") {
		t.Errorf("pause reason = %q, want to mention err3", st.PauseReason)
	}
	// Even long after cooldown expires, paused breaker stays refused.
	if ok, reason := EvaluateCircuitBreaker(policy, st, false, t0+100_000); ok || !strings.Contains(reason, "auto-paused") {
		t.Fatalf("while paused: got ok=%v reason=%q", ok, reason)
	}
}

func TestCronParseMatchAndNextAfter(t *testing.T) {
	mustParse := func(expr string) *CronExpr {
		t.Helper()
		c, err := ParseCron(expr)
		if err != nil {
			t.Fatalf("ParseCron(%q) failed: %v", expr, err)
		}
		return c
	}

	// Shorthands
	hourly := mustParse("@hourly")
	if !hourly.Matches(time.Date(2026, 6, 15, 14, 0, 0, 0, time.UTC)) {
		t.Error("@hourly should match 14:00")
	}
	if hourly.Matches(time.Date(2026, 6, 15, 14, 1, 0, 0, time.UTC)) {
		t.Error("@hourly should not match 14:01")
	}

	daily := mustParse("@daily")
	if !daily.Matches(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)) {
		t.Error("@daily should match 00:00")
	}
	if daily.Matches(time.Date(2026, 6, 15, 1, 0, 0, 0, time.UTC)) {
		t.Error("@daily should not match 01:00")
	}

	weekly := mustParse("@weekly")
	// 2026-06-14 is a Sunday.
	if !weekly.Matches(time.Date(2026, 6, 14, 0, 0, 0, 0, time.UTC)) {
		t.Error("@weekly should match Sunday 00:00")
	}
	if weekly.Matches(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)) {
		t.Error("@weekly should not match Monday 00:00")
	}

	// Step */15
	quarter := mustParse("*/15 * * * *")
	for _, m := range []int{0, 15, 30, 45} {
		if !quarter.Matches(time.Date(2026, 1, 1, 3, m, 0, 0, time.UTC)) {
			t.Errorf("*/15 should match minute %d", m)
		}
	}
	if quarter.Matches(time.Date(2026, 1, 1, 3, 14, 0, 0, time.UTC)) {
		t.Error("*/15 should not match minute 14")
	}

	// Ranges and comma lists (including dow 7 as Sunday)
	complexExpr := mustParse("5,30 9-11,18 * 1,6,12 1-5,7")
	// 2026-06-14 is Sunday (7 -> 0), month 6, hour 10, minute 30 -> match
	if !complexExpr.Matches(time.Date(2026, 6, 14, 10, 30, 0, 0, time.UTC)) {
		t.Error("complexExpr should match Sunday June 14 10:30")
	}
	// 2026-06-13 is Saturday (6) -> no match
	if complexExpr.Matches(time.Date(2026, 6, 13, 10, 30, 0, 0, time.UTC)) {
		t.Error("complexExpr should not match Saturday")
	}

	// NextAfter across day boundary
	got, ok := daily.NextAfter(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC))
	want := time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC)
	if !ok || !got.Equal(want) {
		t.Errorf("daily NextAfter midnight: got (%v, %v), want (%v, true)", got, ok, want)
	}

	// NextAfter across month boundary (Jan 31 -> Feb 1)
	got, ok = daily.NextAfter(time.Date(2026, 1, 31, 23, 59, 0, 0, time.UTC))
	want = time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	if !ok || !got.Equal(want) {
		t.Errorf("daily NextAfter month boundary: got (%v, %v), want (%v, true)", got, ok, want)
	}

	// NextAfter across year boundary (Dec 31 23:50 -> Jan 1 00:00)
	got, ok = quarter.NextAfter(time.Date(2026, 12, 31, 23, 50, 0, 0, time.UTC))
	want = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	if !ok || !got.Equal(want) {
		t.Errorf("*/15 NextAfter year boundary: got (%v, %v), want (%v, true)", got, ok, want)
	}

	// Impossible calendar date (Feb 30) must terminate cleanly and return ok=false.
	impossible := mustParse("0 0 30 2 *")
	if _, ok := impossible.NextAfter(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)); ok {
		t.Error("Feb 30 should never match within 366 days")
	}

	// Invalid cron expressions
	badExprs := []string{
		"",
		"   ",
		"* * *",
		"* * * * * *",
		"60 * * * *",
		"* 24 * * *",
		"* * 0 * *",
		"* * 32 * *",
		"* * * 0 *",
		"* * * 13 *",
		"* * * * 8",
		"*/0 * * * *",
		"*/-5 * * * *",
		"10-5 * * * *",
		"1,,2 * * * *",
		",1 * * * *",
		"1, * * * *",
		"abc * * * *",
		"@yearly",
	}
	for _, bad := range badExprs {
		if _, err := ParseCron(bad); !errors.Is(err, ErrCronInvalid) {
			t.Errorf("ParseCron(%q): got %v, want ErrCronInvalid", bad, err)
		}
	}
}

func TestScheduleSpecValidate(t *testing.T) {
	validCron := ScheduleSpec{
		Schema:       ScheduleSchema,
		ID:           "nightly-triage",
		Name:         "Nightly Triage",
		Preset:       "world-codex",
		PresetSHA256: strings.Repeat("a", 64),
		Task:         "Triage new issues",
		TriggerKind:  TriggerCron,
		CronExpr:     "@daily",
		Quotas: QuotaPolicy{
			Daily: QuotaWindow{MaxRuns: 2, MaxCostUSD: 5.0},
		},
		CircuitBreaker: CircuitBreakerPolicy{
			MaxConsecutiveFailures: 3,
			CooldownSeconds:        300,
			PauseOnDrift:           true,
		},
		OverlapPolicy: OverlapSkip,
	}
	if err := validCron.Validate(); err != nil {
		t.Fatalf("validCron: unexpected error: %v", err)
	}

	validInterval := ScheduleSpec{
		Schema:       ScheduleSchema,
		ID:           "poll-inbox",
		Name:         "Poll Inbox",
		Preset:       "world-codex",
		Task:         "Check inbox messages",
		TriggerKind:  TriggerInterval,
		EverySeconds: 600,
	}
	if err := validInterval.Validate(); err != nil {
		t.Fatalf("validInterval: unexpected error: %v", err)
	}

	validEvent := ScheduleSpec{
		Schema:      ScheduleSchema,
		ID:          "on-pr-opened",
		Name:        "PR Review",
		Preset:      "world-codex",
		Task:        "Review newly opened PR",
		TriggerKind: TriggerEvent,
		EventSource: "github.pr.opened",
	}
	if err := validEvent.Validate(); err != nil {
		t.Fatalf("validEvent: unexpected error: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*ScheduleSpec)
		want   error
	}{
		{"bad-schema", func(s *ScheduleSpec) { s.Schema = "world/schedule/v2" }, ErrSchema},
		{"nul-in-task", func(s *ScheduleSpec) { s.Task = "hello\x00world" }, ErrString},
		{"bad-id", func(s *ScheduleSpec) { s.ID = "Bad_ID" }, ErrScheduleInvalid},
		{"empty-name", func(s *ScheduleSpec) { s.Name = "   " }, ErrScheduleInvalid},
		{"bad-preset", func(s *ScheduleSpec) { s.Preset = "Bad Preset" }, ErrScheduleInvalid},
		{"bad-preset-sha", func(s *ScheduleSpec) { s.PresetSHA256 = "not-hex" }, ErrScheduleInvalid},
		{"empty-task", func(s *ScheduleSpec) { s.Task = "" }, ErrScheduleInvalid},
		{"unknown-trigger", func(s *ScheduleSpec) { s.TriggerKind = "webhook" }, ErrScheduleInvalid},
		{"cron-missing-expr", func(s *ScheduleSpec) { s.CronExpr = "" }, ErrScheduleInvalid},
		{"cron-bad-expr", func(s *ScheduleSpec) { s.CronExpr = "99 * * * *" }, ErrCronInvalid},
		{"cron-with-interval", func(s *ScheduleSpec) { s.EverySeconds = 60 }, ErrScheduleInvalid},
		{"cron-with-event", func(s *ScheduleSpec) { s.EventSource = "gh" }, ErrScheduleInvalid},
		{"interval-zero", func(s *ScheduleSpec) {
			s.TriggerKind = TriggerInterval
			s.CronExpr = ""
			s.EverySeconds = 0
		}, ErrScheduleInvalid},
		{"interval-with-cron", func(s *ScheduleSpec) {
			s.TriggerKind = TriggerInterval
			s.EverySeconds = 60
		}, ErrScheduleInvalid},
		{"event-missing-source", func(s *ScheduleSpec) {
			s.TriggerKind = TriggerEvent
			s.CronExpr = ""
			s.EventSource = ""
		}, ErrScheduleInvalid},
		{"event-with-interval", func(s *ScheduleSpec) {
			s.TriggerKind = TriggerEvent
			s.CronExpr = ""
			s.EventSource = "gh"
			s.EverySeconds = 10
		}, ErrScheduleInvalid},
		{"bad-overlap", func(s *ScheduleSpec) { s.OverlapPolicy = "parallel" }, ErrScheduleInvalid},
		{"bad-routing-mode", func(s *ScheduleSpec) { s.RoutingMode = "round_robin" }, ErrScheduleInvalid},
		{"bad-routing-mode-case", func(s *ScheduleSpec) { s.RoutingMode = "CLOUD_FIRST_HEADROOM" }, ErrScheduleInvalid},
		{"bad-branch-mode", func(s *ScheduleSpec) { s.BranchMode = "rebase" }, ErrScheduleInvalid},
		{"bad-mission-branch-spaces", func(s *ScheduleSpec) { s.MissionBranch = "world/my branch" }, ErrScheduleInvalid},
		{"bad-mission-branch-dotdot", func(s *ScheduleSpec) { s.MissionBranch = "world/a..b" }, ErrScheduleInvalid},
		{"bad-mission-branch-dash", func(s *ScheduleSpec) { s.MissionBranch = "-flag" }, ErrScheduleInvalid},
		{"bad-mission-branch-lock", func(s *ScheduleSpec) { s.MissionBranch = "world/test.lock" }, ErrScheduleInvalid},
		{"bad-delivery-mode", func(s *ScheduleSpec) { s.DeliveryMode = "force_push" }, ErrScheduleInvalid},
		{"bad-guardrails-max-files", func(s *ScheduleSpec) { s.DeliveryGuardrails.MaxFiles = -1 }, ErrScheduleInvalid},
		{"bad-guardrails-max-lines", func(s *ScheduleSpec) { s.DeliveryGuardrails.MaxChangedLines = -1 }, ErrScheduleInvalid},
		{"bad-guardrails-dotdot-path", func(s *ScheduleSpec) { s.DeliveryGuardrails.AllowedPaths = []string{"docs/../secret"} }, ErrScheduleInvalid},
		{"bad-guardrails-abs-path", func(s *ScheduleSpec) { s.DeliveryGuardrails.AllowedPaths = []string{"/etc/passwd"} }, ErrScheduleInvalid},
		{"bad-quota", func(s *ScheduleSpec) { s.Quotas.Daily.MaxRuns = -1 }, ErrQuotaInvalid},
		{"bad-breaker", func(s *ScheduleSpec) { s.CircuitBreaker.CooldownSeconds = -5 }, ErrBreakerInvalid},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := validCron
			tc.mutate(&s)
			err := s.Validate()
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}

	// Valid delivery & branch mode combinations.
	for _, tc := range []struct {
		name   string
		mutate func(*ScheduleSpec)
	}{
		{"defaults-empty", func(s *ScheduleSpec) {}},
		{"fresh-worktree-only", func(s *ScheduleSpec) {
			s.BranchMode = BranchModeFresh
			s.DeliveryMode = DeliveryModeWorktreeOnly
		}},
		{"continue-draft-pr", func(s *ScheduleSpec) {
			s.BranchMode = BranchModeContinue
			s.MissionBranch = "world/mission/nightly-docs"
			s.DeliveryMode = DeliveryModeAutoDraftPR
		}},
		{"continue-auto-merge-with-guardrails", func(s *ScheduleSpec) {
			s.BranchMode = BranchModeContinue
			s.DeliveryMode = DeliveryModeAutoMergeOnGreen
			s.DeliveryGuardrails = DeliveryGuardrails{
				AllowedPaths:    []string{"docs/**", "design_docs/**"},
				MaxFiles:        10,
				MaxChangedLines: 400,
				RequireGreenCI:  true,
			}
		}},
		{"fallback-presets-and-min-free-memory", func(s *ScheduleSpec) {
			s.FallbackPresets = []string{"world-agy", "world"}
			s.MinFreeMemoryMB = 2048
		}},
		{"fallback-presets-max-four", func(s *ScheduleSpec) {
			s.FallbackPresets = []string{"fb-1", "fb-2", "fb-3", "fb-4"}
			s.MinFreeMemoryMB = 65536
		}},
		{"outbox-inboxes-and-feedback-inbox", func(s *ScheduleSpec) {
			s.OutboxInboxes = []string{"user", "ohmyailang", "ailang-ops", "team_1.ops"}
			s.FeedbackInbox = "user"
		}},
		{"routing-mode-ordered", func(s *ScheduleSpec) {
			s.RoutingMode = RoutingModeOrdered
		}},
		{"routing-mode-cloud-first-headroom", func(s *ScheduleSpec) {
			s.RoutingMode = RoutingModeCloudFirstHeadroom
		}},
		{"routing-mode-most-headroom", func(s *ScheduleSpec) {
			s.RoutingMode = RoutingModeMostHeadroom
		}},
	} {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			s := validCron
			tc.mutate(&s)
			if err := s.Validate(); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}

	for _, tc := range []struct {
		name   string
		mutate func(*ScheduleSpec)
	}{
		{"fallback-too-many", func(s *ScheduleSpec) {
			s.FallbackPresets = []string{"fb-1", "fb-2", "fb-3", "fb-4", "fb-5"}
		}},
		{"fallback-duplicate", func(s *ScheduleSpec) {
			s.FallbackPresets = []string{"world-agy", "world-agy"}
		}},
		{"fallback-same-as-primary", func(s *ScheduleSpec) {
			s.FallbackPresets = []string{"world-agy", s.Preset}
		}},
		{"fallback-empty-entry", func(s *ScheduleSpec) {
			s.FallbackPresets = []string{""}
		}},
		{"fallback-bad-chars", func(s *ScheduleSpec) {
			s.FallbackPresets = []string{"../evil"}
		}},
		{"fallback-too-long", func(s *ScheduleSpec) {
			s.FallbackPresets = []string{strings.Repeat("a", maxAllowancePresetNameLen+1)}
		}},
		{"min-free-memory-negative", func(s *ScheduleSpec) {
			s.MinFreeMemoryMB = -1
		}},
		{"min-free-memory-too-large", func(s *ScheduleSpec) {
			s.MinFreeMemoryMB = 65537
		}},
		{"outbox-inbox-uppercase", func(s *ScheduleSpec) {
			s.OutboxInboxes = []string{"User"}
		}},
		{"outbox-inbox-leading-dash", func(s *ScheduleSpec) {
			s.OutboxInboxes = []string{"-ops"}
		}},
		{"outbox-inbox-slash", func(s *ScheduleSpec) {
			s.OutboxInboxes = []string{"a/b"}
		}},
		{"outbox-inbox-too-long", func(s *ScheduleSpec) {
			s.OutboxInboxes = []string{strings.Repeat("a", 65)}
		}},
		{"outbox-inbox-duplicate", func(s *ScheduleSpec) {
			s.OutboxInboxes = []string{"user", "user"}
		}},
		{"outbox-inbox-too-many", func(s *ScheduleSpec) {
			inboxes := make([]string, maxOutboxInboxes+1)
			for i := range inboxes {
				inboxes[i] = "inbox-" + string(rune('a'+i))
			}
			s.OutboxInboxes = inboxes
		}},
		{"feedback-inbox-invalid", func(s *ScheduleSpec) {
			s.FeedbackInbox = "Bad Inbox!"
		}},
	} {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			s := validCron
			tc.mutate(&s)
			if err := s.Validate(); !errors.Is(err, ErrScheduleInvalid) {
				t.Fatalf("got %v, want ErrScheduleInvalid", err)
			}
		})
	}
}

func TestEvaluateDeliveryGuardrails(t *testing.T) {
	base := DeliveryGuardrails{
		AllowedPaths:    []string{"docs/**", "design_docs/**", "README.md"},
		MaxFiles:        3,
		MaxChangedLines: 100,
		RequireGreenCI:  true,
	}

	// All guardrails pass.
	ok, reason := EvaluateDeliveryGuardrails(base, []string{"docs/guide.md", "design_docs/planned/a/b.md", "README.md"}, 100, true)
	if !ok || reason != "" {
		t.Fatalf("expected allowed, got ok=%v reason=%q", ok, reason)
	}

	// Empty guardrails allow everything (when RequireGreenCI is false).
	ok, reason = EvaluateDeliveryGuardrails(DeliveryGuardrails{}, []string{"host/daemon/daemon.go"}, 9999, false)
	if !ok || reason != "" {
		t.Fatalf("empty guardrails should allow, got ok=%v reason=%q", ok, reason)
	}

	cases := []struct {
		name       string
		g          DeliveryGuardrails
		files      []string
		lines      int
		ciGreen    bool
		wantSubstr string
	}{
		{
			name:       "outside-allowed-paths",
			g:          base,
			files:      []string{"docs/guide.md", "host/daemon/daemon.go"},
			lines:      10,
			ciGreen:    true,
			wantSubstr: "outside allowed_paths",
		},
		{
			name:       "dotdot-rejected",
			g:          base,
			files:      []string{"docs/../secret.txt"},
			lines:      10,
			ciGreen:    true,
			wantSubstr: "invalid changed file path",
		},
		{
			name:       "absolute-path-rejected",
			g:          base,
			files:      []string{"/docs/guide.md"},
			lines:      10,
			ciGreen:    true,
			wantSubstr: "invalid changed file path",
		},
		{
			name:       "max-files-exceeded",
			g:          base,
			files:      []string{"docs/1.md", "docs/2.md", "docs/3.md", "docs/4.md"},
			lines:      10,
			ciGreen:    true,
			wantSubstr: "max_files",
		},
		{
			name:       "max-lines-exceeded",
			g:          base,
			files:      []string{"docs/1.md"},
			lines:      101,
			ciGreen:    true,
			wantSubstr: "max_changed_lines",
		},
		{
			name:       "negative-lines",
			g:          base,
			files:      []string{"docs/1.md"},
			lines:      -1,
			ciGreen:    true,
			wantSubstr: "negative",
		},
		{
			name:       "ci-not-green",
			g:          base,
			files:      []string{"docs/1.md"},
			lines:      10,
			ciGreen:    false,
			wantSubstr: "CI is not green",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			allowed, reason := EvaluateDeliveryGuardrails(tc.g, tc.files, tc.lines, tc.ciGreen)
			if allowed {
				t.Fatalf("expected refusal, got allowed=true")
			}
			if !strings.Contains(reason, tc.wantSubstr) {
				t.Fatalf("reason = %q, want substring %q", reason, tc.wantSubstr)
			}
		})
	}
}
