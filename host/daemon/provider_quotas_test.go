package daemon

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/schedule"
)

const sampleLiveOpsQuotaJSON = `{
  "at": "2026-12-29T06:21:43Z",
  "codex_provider_usage": {
    "state": "ok",
    "reason": "provider-reported Codex account usage is within ration",
    "observed_at": "2026-12-29T06:21:43Z",
    "source": "codex app-server account/rateLimits/read",
    "windows": [{"used_percent": 0, "window_minutes": 10080, "resets_at": "2027-01-04T23:37:08Z", "allowance_percent": 5.62}],
    "reset_credits": {"available": 0}
  },
  "google_provider_usage": {
    "state": "ok",
    "reason": "Google AI subscription usage 2.0% within the 15%/day pace line 100.0%",
    "observed_at": "2026-12-29T06:22:06Z",
    "pace_percent_per_day": 15,
    "windows": [
      {"used_percent": 2, "window_minutes": 10080, "resets_at": "2026-12-29T07:20:47Z", "allowance_percent": 100},
      {"used_percent": 3, "window_minutes": 300, "resets_at": "2026-12-29T09:19:14Z", "allowance_percent": 100}
    ],
    "other": [{"family": "Claude and GPT models", "window": "Weekly Limit Remaining", "remaining_percent": 100, "resets_at": "1970-01-01T00:00:00Z"}]
  },
  "anthropic_provider_usage": {
    "state": "unknown",
    "reason": "Anthropic usage endpoint returned HTTP 401",
    "observed_at": "2026-12-29T06:20:12Z",
    "source": "https://api.anthropic.com/api/oauth/usage",
    "enforced": true,
    "windows": []
  },
  "openrouter_provider_usage": {
    "state": "ok",
    "reason": "OpenRouter within ration: $0.00 of $3.50 today, $51.69 of $150.00 left this month",
    "observed_at": "2026-12-29T06:22:06Z",
    "limit_usd": 150,
    "remaining_usd": 51.685,
    "used_day_usd": 0,
    "used_month_usd": 98.314,
    "allowance_usd": 3.5,
    "limit_reset": "monthly"
  },
  "ollama_provider_usage": {
    "gauge_status": "UNMEASURED",
    "state": "ok",
    "reason": "Ollama reports request counts only (7575 in 7d)",
    "observed_at": "2026-12-29T06:22:06Z",
    "request_count": 7575
  }
}`

func getSurfaceProviderQuotas(a approvalRig, query string, extraHeaders ...string) *httptest.ResponseRecorder {
	target := "/surface/provider-quotas.json"
	if query != "" {
		target += "?" + query
	}
	return a.serve(http.MethodGet, target, apLoopback, nil, extraHeaders...)
}

func writeAgentPreset(t *testing.T, presetsDir, name, agent string) string {
	t.Helper()
	raw := strings.Replace(testLaunchPresetJSON, `"name": "demo-preset"`, `"name": "`+name+`"`, 1)
	raw = strings.Replace(raw, `"agent": "claude"`, `"agent": "`+agent+`"`, 1)
	writeFile(t, filepath.Join(presetsDir, name+".json"), raw)
	return raw
}

func TestParseOpsQuotaSnapshotAllProviders(t *testing.T) {
	now := time.Unix(apT0, 0).UTC()
	snap, byBucket, err := parseOpsQuotaSnapshot([]byte(sampleLiveOpsQuotaJSON), now)
	if err != nil {
		t.Fatalf("parseOpsQuotaSnapshot: %v", err)
	}
	if snap.Schema != SurfaceProviderQuotasSchema || !snap.Available {
		t.Fatalf("unexpected header: schema=%q available=%v", snap.Schema, snap.Available)
	}
	if snap.At != "2026-12-29T06:21:43Z" {
		t.Fatalf("At = %q, want 2026-12-29T06:21:43Z", snap.At)
	}
	if len(snap.Providers) != 5 {
		t.Fatalf("providers len = %d, want 5", len(snap.Providers))
	}

	wantOrder := []string{"google", "codex", "anthropic", "openrouter", "ollama"}
	for i, id := range wantOrder {
		if snap.Providers[i].ID != id {
			t.Fatalf("provider[%d].ID = %q, want %q", i, snap.Providers[i].ID, id)
		}
	}

	g := byBucket["google"]
	if !g.Allowed || g.State != "ok" || g.PacePercentPerDay != 15 || len(g.Windows) != 2 || g.Windows[0].Label != "7d" || g.Windows[1].Label != "5h" || len(g.Other) != 1 {
		t.Fatalf("unexpected google item: %+v", g)
	}
	cx := byBucket["codex"]
	if !cx.Allowed || cx.State != "ok" || len(cx.Windows) != 1 || cx.Windows[0].AllowancePercent != 5.62 || cx.ResetCreditsAvail == nil || *cx.ResetCreditsAvail != 0 {
		t.Fatalf("unexpected codex item: %+v", cx)
	}
	an := byBucket["anthropic"]
	if an.Allowed || an.State != "unknown" || !an.Enforced {
		t.Fatalf("unexpected anthropic item (want enforced unknown => blocked): %+v", an)
	}
	or := byBucket["openrouter"]
	if !or.Allowed || or.LimitUSD != 150 || or.AllowanceUSD != 3.5 || or.UsedMonthUSD != 98.314 || or.LimitReset != "monthly" {
		t.Fatalf("unexpected openrouter item: %+v", or)
	}
	ol := byBucket["ollama"]
	if !ol.Allowed || ol.GaugeStatus != "UNMEASURED" || ol.RequestCount != 7575 {
		t.Fatalf("unexpected ollama item: %+v", ol)
	}
}

func TestSurfaceProviderQuotasRouteGuardsAndUnavailable(t *testing.T) {
	a := newApprovalRig(t)

	// Cookie and Authorization headers must be refused.
	requireRefusal(t, "cookie", getSurfaceProviderQuotas(a, "", "Cookie", "sid=abc"), http.StatusForbidden, "Forbidden")
	requireRefusal(t, "auth", getSurfaceProviderQuotas(a, "", "Authorization", "Bearer tok"), http.StatusForbidden, "Forbidden")
	// Unknown or malformed query parameters must be refused.
	requireRefusal(t, "unknown query", getSurfaceProviderQuotas(a, "foo=1"), http.StatusBadRequest, "BadRequest")
	requireRefusal(t, "bad refresh", getSurfaceProviderQuotas(a, "refresh=yes"), http.StatusBadRequest, "BadRequest")

	// When probe is unset and daemon is not enabled, returns graceful available=false.
	rec := getSurfaceProviderQuotas(a, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	var resp surfaceProviderQuotasResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Schema != SurfaceProviderQuotasSchema || resp.Available || resp.Reason != "ailang-ops not installed" || len(resp.Providers) != 0 {
		t.Fatalf("unexpected unavailable response: %+v", resp)
	}
}

func TestProviderQuotasCacheAndRefreshFloor(t *testing.T) {
	a := newApprovalRig(t)
	now := apT0
	a.d.approveNow = func() int64 { return now }

	var calls atomic.Int32
	a.d.providerQuotaProbe = func(context.Context) ([]byte, error) {
		calls.Add(1)
		return []byte(sampleLiveOpsQuotaJSON), nil
	}

	// 1. First request invokes probe (cached: false).
	rec1 := getSurfaceProviderQuotas(a, "")
	if rec1.Code != http.StatusOK {
		t.Fatalf("req1 status=%d body=%s", rec1.Code, rec1.Body.String())
	}
	var r1 surfaceProviderQuotasResponse
	scheduleTestOK(t, json.Unmarshal(rec1.Body.Bytes(), &r1))
	if !r1.Available || r1.Cached || len(r1.Providers) != 5 || calls.Load() != 1 {
		t.Fatalf("req1 = %+v calls=%d", r1, calls.Load())
	}

	// 2. Second request 60s later hits 3-minute cache.
	now += 60
	rec2 := getSurfaceProviderQuotas(a, "")
	var r2 surfaceProviderQuotasResponse
	scheduleTestOK(t, json.Unmarshal(rec2.Body.Bytes(), &r2))
	if !r2.Cached || calls.Load() != 1 {
		t.Fatalf("req2 expected cache hit: cached=%v calls=%d", r2.Cached, calls.Load())
	}

	// 3. ?refresh=1 after 60s (>= 15s floor) bypasses cache and re-probes.
	rec3 := getSurfaceProviderQuotas(a, "refresh=1")
	var r3 surfaceProviderQuotasResponse
	scheduleTestOK(t, json.Unmarshal(rec3.Body.Bytes(), &r3))
	if r3.Cached || calls.Load() != 2 {
		t.Fatalf("req3 expected refresh probe: cached=%v calls=%d", r3.Cached, calls.Load())
	}

	// 4. ?refresh=1 only 5s later respects the 15s floor and serves cache.
	now += 5
	rec4 := getSurfaceProviderQuotas(a, "refresh=1")
	var r4 surfaceProviderQuotasResponse
	scheduleTestOK(t, json.Unmarshal(rec4.Body.Bytes(), &r4))
	if !r4.Cached || calls.Load() != 2 {
		t.Fatalf("req4 expected 15s floor cache hit: cached=%v calls=%d", r4.Cached, calls.Load())
	}

	// 5. Advancing past 3-minute TTL causes automatic refresh on normal GET.
	now += 181
	rec5 := getSurfaceProviderQuotas(a, "")
	var r5 surfaceProviderQuotasResponse
	scheduleTestOK(t, json.Unmarshal(rec5.Body.Bytes(), &r5))
	if r5.Cached || calls.Load() != 3 {
		t.Fatalf("req5 expected TTL refresh: cached=%v calls=%d", r5.Cached, calls.Load())
	}
}

func TestResolveAilangOpsBinOrderAndEnrichedEnv(t *testing.T) {
	dir := t.TempDir()
	envBin := filepath.Join(dir, "ops-env")
	msgBin := filepath.Join(dir, "ops-msg")
	scheduleTestOK(t, os.WriteFile(envBin, []byte("#!/bin/sh\n"), 0o755))
	scheduleTestOK(t, os.WriteFile(msgBin, []byte("#!/bin/sh\n"), 0o755))

	connDir := filepath.Join(dir, "connectors")
	scheduleTestOK(t, os.MkdirAll(connDir, 0o700))
	scheduleTestOK(t, os.WriteFile(filepath.Join(connDir, "ailang-messages.json"),
		[]byte(`{"messages_bin":"`+msgBin+`"}`), 0o600))

	d := &Daemon{cfg: Config{ConnectorsDir: connDir}}

	// 1. AILANG_OPS_BIN takes precedence over messages_bin.
	t.Setenv("AILANG_OPS_BIN", envBin)
	if got := d.resolveAilangOpsBin(); got != envBin {
		t.Fatalf("resolveAilangOpsBin with AILANG_OPS_BIN = %q, want %q", got, envBin)
	}

	// 2. Without AILANG_OPS_BIN, messages_bin from connectors-dir/ailang-messages.json is used.
	t.Setenv("AILANG_OPS_BIN", "")
	if got := d.resolveAilangOpsBin(); got != msgBin {
		t.Fatalf("resolveAilangOpsBin with messages_bin = %q, want %q", got, msgBin)
	}

	// 3. enrichedOpsEnv adds standard macOS launchd paths without duplicates.
	env := enrichedOpsEnv([]string{"HOME=/tmp/home", "PATH=/usr/bin:/bin"})
	var pathVal string
	for _, kv := range env {
		if strings.HasPrefix(kv, "PATH=") {
			pathVal = strings.TrimPrefix(kv, "PATH=")
		}
	}
	for _, want := range []string{"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin", "/bin"} {
		if !strings.Contains(":"+pathVal+":", ":"+want+":") {
			t.Fatalf("enriched PATH %q missing %q", pathVal, want)
		}
	}
	parts := strings.Split(pathVal, string(os.PathListSeparator))
	seen := map[string]bool{}
	for _, p := range parts {
		if seen[p] {
			t.Fatalf("enriched PATH has duplicate %q in %q", p, pathVal)
		}
		seen[p] = true
	}
}

func TestSchedulerPreFlightProviderQuotaFailover(t *testing.T) {
	a := newApprovalRig(t)
	a.d.presetsDir = t.TempDir()
	a.d.cfg.WorkspaceRoot = t.TempDir()

	writeAgentPreset(t, a.d.presetsDir, "primary-agy", "agy")
	writeAgentPreset(t, a.d.presetsDir, "fallback-codex", "codex")
	agySHA := a.d.presetSHA256("primary-agy")
	codexSHA := a.d.presetSHA256("fallback-codex")

	due := time.Unix(a.d.approveNow(), 0).UTC()
	seedStandingAllowanceWithID(t, a, "sa-1111111111111111", "primary-agy", agySHA, 10, due.Unix()+7*86400)
	seedStandingAllowanceWithID(t, a, "sa-2222222222222222", "fallback-codex", codexSHA, 10, due.Unix()+7*86400)

	_, err := a.d.schedules.Upsert(approval.ScheduleSpec{
		ID:              "sched-failover",
		Name:            "Provider Failover",
		Preset:          "primary-agy",
		PresetSHA256:    agySHA,
		FallbackPresets: []string{"fallback-codex"},
		Task:            "Run scheduled polish",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    600,
		CircuitBreaker:  approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 2},
	}, due.Add(-600*time.Second))
	scheduleTestOK(t, err)

	// Google is over pace; Codex is ok.
	a.d.providerQuotaProbe = func(context.Context) ([]byte, error) {
		return []byte(`{
			"at": "2026-12-29T06:22:00Z",
			"google_provider_usage": {"state": "over", "reason": "Google AI subscription usage 45% exceeds 15%/day pace line 30%"},
			"codex_provider_usage": {"state": "ok", "reason": "within ration"}
		}`), nil
	}

	var launchedPresets []string
	a.d.episodeLauncher = func(ex episodeLaunchExec) error {
		launchedPresets = append(launchedPresets, ex.Preset)
		return nil
	}

	a.d.runSchedulerTick(boundedTestContext(t), due)

	if len(launchedPresets) != 1 || launchedPresets[0] != "fallback-codex" {
		t.Fatalf("launchedPresets = %v, want [fallback-codex]", launchedPresets)
	}
	rec, ok := a.d.schedules.Get("sched-failover")
	if !ok {
		t.Fatal("schedule missing")
	}
	if rec.Breaker.ConsecutiveFailures != 0 || rec.Breaker.Paused || rec.Paused {
		t.Fatalf("failover should not trip breaker: %+v", rec.Breaker)
	}
}

func TestSchedulerPreFlightProviderQuotaAllOverPaceNonPunitive(t *testing.T) {
	for _, tc := range []struct {
		name      string
		fallbacks []string
	}{
		{name: "with_fallbacks", fallbacks: []string{"fallback-codex"}},
		{name: "single_preset", fallbacks: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newApprovalRig(t)
			a.d.presetsDir = t.TempDir()
			a.d.cfg.WorkspaceRoot = t.TempDir()

			writeAgentPreset(t, a.d.presetsDir, "primary-agy", "agy")
			agySHA := a.d.presetSHA256("primary-agy")
			due := time.Unix(a.d.approveNow(), 0).UTC()
			seedStandingAllowanceWithID(t, a, "sa-3333333333333333", "primary-agy", agySHA, 10, due.Unix()+7*86400)

			if len(tc.fallbacks) > 0 {
				writeAgentPreset(t, a.d.presetsDir, "fallback-codex", "codex")
				codexSHA := a.d.presetSHA256("fallback-codex")
				seedStandingAllowanceWithID(t, a, "sa-4444444444444444", "fallback-codex", codexSHA, 10, due.Unix()+7*86400)
			}

			_, err := a.d.schedules.Upsert(approval.ScheduleSpec{
				ID:              "sched-all-over",
				Name:            "All Over Pace",
				Preset:          "primary-agy",
				PresetSHA256:    agySHA,
				FallbackPresets: tc.fallbacks,
				Task:            "Run scheduled polish",
				TriggerKind:     approval.TriggerInterval,
				EverySeconds:    600,
				CircuitBreaker:  approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 1},
			}, due.Add(-600*time.Second))
			scheduleTestOK(t, err)

			a.d.providerQuotaProbe = func(context.Context) ([]byte, error) {
				return []byte(`{
					"at": "2026-12-29T06:22:00Z",
					"google_provider_usage": {"state": "over", "reason": "Google over pace"},
					"codex_provider_usage": {"state": "over", "reason": "Codex over pace"}
				}`), nil
			}

			launched := 0
			a.d.episodeLauncher = func(episodeLaunchExec) error {
				launched++
				return nil
			}

			a.d.runSchedulerTick(boundedTestContext(t), due)

			if launched != 0 {
				t.Fatalf("launched = %d, want 0", launched)
			}
			rec, ok := a.d.schedules.Get("sched-all-over")
			if !ok {
				t.Fatal("schedule missing")
			}
			if rec.Blocked.Kind != "provider_quota" {
				t.Fatalf("Blocked = %+v, want kind=provider_quota", rec.Blocked)
			}
			if rec.LastOutcome != schedule.OutcomeSkipped {
				t.Fatalf("LastOutcome = %q, want %q", rec.LastOutcome, schedule.OutcomeSkipped)
			}
			if rec.Breaker.ConsecutiveFailures != 0 || rec.Breaker.Paused || rec.Paused {
				t.Fatalf("provider_quota must be non-punitive (no breaker trip / pause): paused=%v breaker=%+v", rec.Paused, rec.Breaker)
			}
		})
	}
}

func TestSchedulerPreFlightAnthropicUnknownEnforcedVsUnenforced(t *testing.T) {
	for _, tc := range []struct {
		name         string
		state        string
		enforced     bool
		hasExecToken bool
		wantPreset   string
	}{
		{name: "enforced_without_exec_token_blocks_and_fails_over", state: "unknown", enforced: true, hasExecToken: false, wantPreset: "fallback-codex"},
		{name: "enforced_with_valid_exec_token_admits_claude", state: "unknown", enforced: true, hasExecToken: true, wantPreset: "primary-claude"},
		{name: "enforced_over_still_blocks_even_with_exec_token", state: "over", enforced: true, hasExecToken: true, wantPreset: "fallback-codex"},
		{name: "unenforced_admits_claude", state: "unknown", enforced: false, hasExecToken: true, wantPreset: "primary-claude"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newApprovalRig(t)
			a.d.presetsDir = t.TempDir()
			a.d.cfg.WorkspaceRoot = t.TempDir()
			if tc.hasExecToken {
				a.d.claudeTokenLookup = fixtureClaudeToken
			} else {
				a.d.claudeTokenLookup = func() (string, string) { return "", "absent" }
			}

			writeAgentPreset(t, a.d.presetsDir, "primary-claude", "claude")
			writeAgentPreset(t, a.d.presetsDir, "fallback-codex", "codex")
			claudeSHA := a.d.presetSHA256("primary-claude")
			codexSHA := a.d.presetSHA256("fallback-codex")

			due := time.Unix(a.d.approveNow(), 0).UTC()
			seedStandingAllowanceWithID(t, a, "sa-5555555555555555", "primary-claude", claudeSHA, 10, due.Unix()+7*86400)
			seedStandingAllowanceWithID(t, a, "sa-6666666666666666", "fallback-codex", codexSHA, 10, due.Unix()+7*86400)

			_, err := a.d.schedules.Upsert(approval.ScheduleSpec{
				ID:              "sched-anthropic",
				Name:            "Anthropic Gate",
				Preset:          "primary-claude",
				PresetSHA256:    claudeSHA,
				FallbackPresets: []string{"fallback-codex"},
				Task:            "Run scheduled check",
				TriggerKind:     approval.TriggerInterval,
				EverySeconds:    600,
			}, due.Add(-600*time.Second))
			scheduleTestOK(t, err)

			enforcedLit := "false"
			if tc.enforced {
				enforcedLit = "true"
			}
			a.d.providerQuotaProbe = func(context.Context) ([]byte, error) {
				return []byte(`{
					"at": "2026-12-29T06:22:00Z",
					"anthropic_provider_usage": {"state": "` + tc.state + `", "enforced": ` + enforcedLit + `, "reason": "Anthropic usage endpoint returned HTTP 401"},
					"codex_provider_usage": {"state": "ok", "reason": "within ration"}
				}`), nil
			}

			var launchedPresets []string
			a.d.episodeLauncher = func(ex episodeLaunchExec) error {
				launchedPresets = append(launchedPresets, ex.Preset)
				return nil
			}

			a.d.runSchedulerTick(boundedTestContext(t), due)

			if len(launchedPresets) != 1 || launchedPresets[0] != tc.wantPreset {
				t.Fatalf("launchedPresets = %v, want [%s]", launchedPresets, tc.wantPreset)
			}
		})
	}
}
