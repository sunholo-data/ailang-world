package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/cloudrunner"
)

func writeAgentCloudPreset(t *testing.T, presetsDir, name, agent, job string, maxConcurrent, vcpu, memGiB int) string {
	t.Helper()
	runner := map[string]any{
		"kind":           "cloud_run",
		"project":        "sunholo-world-dev",
		"region":         "europe-west1",
		"job":            job,
		"gcs_bucket":     "sunholo-world-episodes",
		"timeout_s":      3600,
		"max_concurrent": maxConcurrent,
	}
	if vcpu > 0 {
		runner["vcpu"] = vcpu
	}
	if memGiB > 0 {
		runner["memory_gib"] = memGiB
	}
	doc := map[string]any{
		"schema": "world/preset/v1",
		"name":   name,
		"repo":   "https://github.com/sunholo-data/ailang.git",
		"remote": "origin",
		"base":   "dev",
		"agent":  agent,
		"ttl_s":  3600,
		"grants": []map[string]any{{"set": "se-tools", "budget": 50}},
		"runner": runner,
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(presetsDir, name+".json"), string(raw))
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func TestHeadroomDynamicProviderRouting(t *testing.T) {
	// Quota snapshot: google (agy) has 90% headroom (9000 bps), codex has 20% headroom (2000 bps),
	// anthropic (claude) has 50% headroom (5000 bps).
	const quotaJSON = `{
		"at": "2026-12-29T10:00:00Z",
		"google_provider_usage": {
			"state": "ok",
			"windows": [{"used_percent": 10, "window_minutes": 10080, "allowance_percent": 100}]
		},
		"codex_provider_usage": {
			"state": "ok",
			"windows": [{"used_percent": 10, "window_minutes": 10080, "allowance_percent": 30}]
		},
		"anthropic_provider_usage": {
			"state": "ok",
			"windows": [{"used_percent": 10, "window_minutes": 10080, "allowance_percent": 60}]
		}
	}`

	t.Run("ordered_preserves_declared_order", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		a.d.providerQuotaProbe = func(context.Context) ([]byte, error) { return []byte(quotaJSON), nil }

		writeAgentPreset(t, a.d.presetsDir, "local-codex", "codex")
		writeAgentPreset(t, a.d.presetsDir, "local-agy", "agy")
		localCodexSHA := a.d.presetSHA256("local-codex")
		localAgySHA := a.d.presetSHA256("local-agy")
		cloudAgySHA := writeAgentCloudPreset(t, a.d.presetsDir, "cloud-agy", "agy", "job-agy", 4, 0, 0)

		seedStandingAllowanceWithID(t, a, "sa-1000000000000001", "local-codex", localCodexSHA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-1000000000000002", "local-agy", localAgySHA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-1000000000000003", "cloud-agy", cloudAgySHA, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)
		var localUsed string
		a.d.episodeLauncher = func(e episodeLaunchExec) error {
			localUsed = e.Preset
			return nil
		}

		_, err := a.d.schedules.Upsert(approval.ScheduleSpec{
			ID:              "sched-ordered",
			Name:            "Ordered",
			Preset:          "local-codex",
			PresetSHA256:    localCodexSHA,
			FallbackPresets: []string{"cloud-agy", "local-agy"},
			RoutingMode:     approval.RoutingModeOrdered,
			Task:            "Run ordered",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    600,
		}, now.Add(-10*time.Minute))
		scheduleTestOK(t, err)

		a.d.runSchedulerTick(context.Background(), now)
		if localUsed != "local-codex" || len(fake.dispatched) != 0 {
			t.Fatalf("ordered mode should pick primary local-codex; got local=%q cloud=%d", localUsed, len(fake.dispatched))
		}
	})

	t.Run("cloud_first_headroom_prefers_cloud_over_higher_headroom_local", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		var errBuf bytes.Buffer
		a.d.errLog = &errBuf
		a.d.providerQuotaProbe = func(context.Context) ([]byte, error) { return []byte(quotaJSON), nil }

		writeAgentPreset(t, a.d.presetsDir, "local-agy", "agy")
		localAgySHA := a.d.presetSHA256("local-agy")
		cloudCodexSHA := writeAgentCloudPreset(t, a.d.presetsDir, "cloud-codex", "codex", "job-codex", 4, 0, 0)

		seedStandingAllowanceWithID(t, a, "sa-2000000000000001", "local-agy", localAgySHA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-2000000000000002", "cloud-codex", cloudCodexSHA, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)
		localCalled := false
		a.d.episodeLauncher = func(episodeLaunchExec) error {
			localCalled = true
			return nil
		}

		// Declared primary is local-agy (90% headroom), fallback is cloud-codex (20% headroom).
		_, err := a.d.schedules.Upsert(approval.ScheduleSpec{
			ID:              "sched-cloud-first",
			Name:            "Cloud First",
			Preset:          "local-agy",
			PresetSHA256:    localAgySHA,
			FallbackPresets: []string{"cloud-codex"},
			RoutingMode:     approval.RoutingModeCloudFirstHeadroom,
			Task:            "Prefer cloud over higher-headroom local",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    600,
		}, now.Add(-10*time.Minute))
		scheduleTestOK(t, err)

		a.d.runSchedulerTick(context.Background(), now)
		if localCalled || len(fake.dispatched) != 1 || fake.dispatched[0].PresetName != "cloud-codex" {
			t.Fatalf("expected cloud-codex dispatched; localCalled=%v dispatched=%+v", localCalled, fake.dispatched)
		}
		if !strings.Contains(errBuf.String(), "ailang-worldd: scheduler sched-cloud-first headroom-routed to cloud-codex") {
			t.Fatalf("expected headroom-routed log line, got: %s", errBuf.String())
		}
	})

	t.Run("cloud_first_headroom_among_two_cloud_presets_higher_headroom_wins", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		var errBuf bytes.Buffer
		a.d.errLog = &errBuf
		a.d.providerQuotaProbe = func(context.Context) ([]byte, error) { return []byte(quotaJSON), nil }

		cloudCodexSHA := writeAgentCloudPreset(t, a.d.presetsDir, "cloud-codex", "codex", "job-codex", 4, 0, 0)
		cloudAgySHA := writeAgentCloudPreset(t, a.d.presetsDir, "cloud-agy", "agy", "job-agy", 4, 0, 0)
		// Also create an unreferenced external cloud preset with claude — must never be selected.
		_ = writeAgentCloudPreset(t, a.d.presetsDir, "external-cloud-claude", "claude", "job-claude", 4, 0, 0)

		seedStandingAllowanceWithID(t, a, "sa-3000000000000001", "cloud-codex", cloudCodexSHA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-3000000000000002", "cloud-agy", cloudAgySHA, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)

		_, err := a.d.schedules.Upsert(approval.ScheduleSpec{
			ID:              "sched-two-clouds",
			Name:            "Two Clouds",
			Preset:          "cloud-codex",
			PresetSHA256:    cloudCodexSHA,
			FallbackPresets: []string{"cloud-agy"},
			RoutingMode:     approval.RoutingModeCloudFirstHeadroom,
			Task:            "Pick higher headroom cloud",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    600,
		}, now.Add(-10*time.Minute))
		scheduleTestOK(t, err)

		a.d.runSchedulerTick(context.Background(), now)
		if len(fake.dispatched) != 1 || fake.dispatched[0].PresetName != "cloud-agy" {
			t.Fatalf("expected cloud-agy (90%% headroom) over cloud-codex (20%%); dispatched=%+v", fake.dispatched)
		}
		if !strings.Contains(errBuf.String(), "ailang-worldd: scheduler sched-two-clouds headroom-routed to cloud-agy") {
			t.Fatalf("expected headroom-routed log line, got: %s", errBuf.String())
		}
	})

	t.Run("cloud_first_headroom_local_fallbacks_when_cloud_blocked_higher_headroom_wins", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		var errBuf bytes.Buffer
		a.d.errLog = &errBuf
		a.d.providerQuotaProbe = func(context.Context) ([]byte, error) { return []byte(quotaJSON), nil }

		cloudCodexSHA := writeAgentCloudPreset(t, a.d.presetsDir, "cloud-codex", "codex", "job-codex", 1, 0, 0)
		writeAgentPreset(t, a.d.presetsDir, "local-codex", "codex")
		writeAgentPreset(t, a.d.presetsDir, "local-agy", "agy")
		localCodexSHA := a.d.presetSHA256("local-codex")
		localAgySHA := a.d.presetSHA256("local-agy")

		seedStandingAllowanceWithID(t, a, "sa-4000000000000001", "cloud-codex", cloudCodexSHA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-4000000000000002", "local-codex", localCodexSHA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-4000000000000003", "local-agy", localAgySHA, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)

		// Occupy cloud-codex's concurrency cap (max_concurrent=1) with another schedule.
		_, err := a.d.schedules.Upsert(approval.ScheduleSpec{
			ID:           "busy-cloud",
			Name:         "Busy Cloud",
			Preset:       "cloud-codex",
			PresetSHA256: cloudCodexSHA,
			Task:         "Occupy slot",
			TriggerKind:  approval.TriggerInterval,
			EverySeconds: 3600,
		}, now.Add(-2*time.Hour))
		scheduleTestOK(t, err)
		scheduleTestOK(t, a.d.schedules.RecordStartCloud(
			"busy-cloud",
			"sched-busy-slot-1",
			"cloud-codex",
			"projects/sunholo-world-dev/locations/europe-west1/jobs/job-codex/executions/exec-busy",
			"gs://sunholo-world-episodes/episodes/sched-busy-slot-1/result.json",
			now.Add(-2*time.Minute),
		))

		var localUsed string
		a.d.episodeLauncher = func(e episodeLaunchExec) error {
			localUsed = e.Preset
			return nil
		}

		// Declared fallbacks put local-codex (20%) before local-agy (90%).
		_, err = a.d.schedules.Upsert(approval.ScheduleSpec{
			ID:              "sched-fallback-headroom",
			Name:            "Fallback Headroom",
			Preset:          "cloud-codex",
			PresetSHA256:    cloudCodexSHA,
			FallbackPresets: []string{"local-codex", "local-agy"},
			RoutingMode:     approval.RoutingModeCloudFirstHeadroom,
			Task:            "Fallback to highest headroom local",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    600,
		}, now.Add(-10*time.Minute))
		scheduleTestOK(t, err)

		a.d.runSchedulerTick(context.Background(), now)
		if localUsed != "local-agy" {
			t.Fatalf("expected local-agy (90%% headroom) over local-codex (20%%); got %q", localUsed)
		}
		if !strings.Contains(errBuf.String(), "ailang-worldd: scheduler sched-fallback-headroom headroom-routed to local-agy") {
			t.Fatalf("expected headroom-routed log line, got: %s", errBuf.String())
		}
	})

	t.Run("cloud_first_headroom_local_fallbacks_when_cloud_blocked_by_provider_quota", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		var errBuf bytes.Buffer
		a.d.errLog = &errBuf
		a.d.providerQuotaProbe = func(context.Context) ([]byte, error) {
			return []byte(`{
				"at": "2026-12-29T10:00:00Z",
				"codex_provider_usage": {
					"state": "over",
					"reason": "Codex over daily pace line",
					"windows": [{"used_percent": 40, "window_minutes": 10080, "allowance_percent": 30}]
				},
				"anthropic_provider_usage": {
					"state": "ok",
					"windows": [{"used_percent": 20, "window_minutes": 10080, "allowance_percent": 50}]
				},
				"google_provider_usage": {
					"state": "ok",
					"windows": [{"used_percent": 10, "window_minutes": 10080, "allowance_percent": 90}]
				}
			}`), nil
		}

		cloudCodexSHA := writeAgentCloudPreset(t, a.d.presetsDir, "cloud-codex", "codex", "job-codex", 4, 0, 0)
		writeAgentPreset(t, a.d.presetsDir, "local-claude", "claude")
		writeAgentPreset(t, a.d.presetsDir, "local-agy", "agy")
		localClaudeSHA := a.d.presetSHA256("local-claude")
		localAgySHA := a.d.presetSHA256("local-agy")

		seedStandingAllowanceWithID(t, a, "sa-4100000000000001", "cloud-codex", cloudCodexSHA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-4100000000000002", "local-claude", localClaudeSHA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-4100000000000003", "local-agy", localAgySHA, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)
		var localUsed string
		a.d.episodeLauncher = func(e episodeLaunchExec) error {
			localUsed = e.Preset
			return nil
		}

		_, err := a.d.schedules.Upsert(approval.ScheduleSpec{
			ID:              "sched-cloud-quota-blocked",
			Name:            "Cloud Quota Blocked",
			Preset:          "cloud-codex",
			PresetSHA256:    cloudCodexSHA,
			FallbackPresets: []string{"local-claude", "local-agy"},
			RoutingMode:     approval.RoutingModeCloudFirstHeadroom,
			Task:            "Fallback to highest-headroom allowed local",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    600,
		}, now.Add(-10*time.Minute))
		scheduleTestOK(t, err)

		a.d.runSchedulerTick(context.Background(), now)
		if len(fake.dispatched) != 0 || localUsed != "local-agy" {
			t.Fatalf("expected local-agy (80%% headroom) when cloud-codex over quota and local-claude at 30%%; cloud=%d local=%q", len(fake.dispatched), localUsed)
		}
		if !strings.Contains(errBuf.String(), "ailang-worldd: scheduler sched-cloud-quota-blocked headroom-routed to local-agy") {
			t.Fatalf("expected headroom-routed log line, got: %s", errBuf.String())
		}
	})

	t.Run("most_headroom_prefers_higher_headroom_local_over_lower_headroom_cloud", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		var errBuf bytes.Buffer
		a.d.errLog = &errBuf
		a.d.providerQuotaProbe = func(context.Context) ([]byte, error) { return []byte(quotaJSON), nil }

		cloudCodexSHA := writeAgentCloudPreset(t, a.d.presetsDir, "cloud-codex", "codex", "job-codex", 4, 0, 0)
		writeAgentPreset(t, a.d.presetsDir, "local-agy", "agy")
		localAgySHA := a.d.presetSHA256("local-agy")

		seedStandingAllowanceWithID(t, a, "sa-5000000000000001", "cloud-codex", cloudCodexSHA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-5000000000000002", "local-agy", localAgySHA, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)
		var localUsed string
		a.d.episodeLauncher = func(e episodeLaunchExec) error {
			localUsed = e.Preset
			return nil
		}

		_, err := a.d.schedules.Upsert(approval.ScheduleSpec{
			ID:              "sched-most-headroom",
			Name:            "Most Headroom",
			Preset:          "cloud-codex",
			PresetSHA256:    cloudCodexSHA,
			FallbackPresets: []string{"local-agy"},
			RoutingMode:     approval.RoutingModeMostHeadroom,
			Task:            "Pick highest headroom regardless of tier",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    600,
		}, now.Add(-10*time.Minute))
		scheduleTestOK(t, err)

		a.d.runSchedulerTick(context.Background(), now)
		if localUsed != "local-agy" || len(fake.dispatched) != 0 {
			t.Fatalf("most_headroom should pick local-agy (90%%) over cloud-codex (20%%); local=%q cloud=%d", localUsed, len(fake.dispatched))
		}
		if !strings.Contains(errBuf.String(), "ailang-worldd: scheduler sched-most-headroom headroom-routed to local-agy") {
			t.Fatalf("expected headroom-routed log line, got: %s", errBuf.String())
		}
	})

	t.Run("strictly_preserves_declared_preset_restrictions_no_external_presets", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		a.d.providerQuotaProbe = func(context.Context) ([]byte, error) { return []byte(quotaJSON), nil }

		writeAgentPreset(t, a.d.presetsDir, "symbiosis-claude", "claude")
		writeAgentPreset(t, a.d.presetsDir, "symbiosis-agy", "agy")
		// External preset exists on disk with cloud_run + high headroom, must NEVER be included.
		_ = writeAgentCloudPreset(t, a.d.presetsDir, "external-cloud-agy", "agy", "job-agy", 4, 0, 0)

		spec := approval.ScheduleSpec{
			ID:              "symbiosis-mission",
			Preset:          "symbiosis-claude",
			FallbackPresets: []string{"symbiosis-agy"},
			RoutingMode:     approval.RoutingModeCloudFirstHeadroom,
		}
		got := a.d.orderedSchedulePresetCandidates(context.Background(), spec)
		want := []string{"symbiosis-agy", "symbiosis-claude"}
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
			t.Fatalf("orderedSchedulePresetCandidates = %v, want %v", got, want)
		}
	})
}

func TestCloudRunComputeCostAccountingQuotaAndSurfaceAggregation(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	a.d.approveNow = func() int64 { return now.Unix() }
	hmacKey := []byte("0123456789abcdef0123456789abcdef")
	a.d.SetCloudHMACKey(hmacKey)

	// Default 2 vCPU, 8 GiB preset -> 600s = 40,800 micro-USD = $0.0408.
	defaultCloudSHA := writeAgentCloudPreset(t, a.d.presetsDir, "cloud-default", "codex", "job-default", 4, 0, 0)
	// Custom 4 vCPU, 16 GiB preset -> 600s = 81,600 micro-USD = $0.0816.
	customCloudSHA := writeAgentCloudPreset(t, a.d.presetsDir, "cloud-big", "codex", "job-big", 4, 4, 16)
	seedStandingAllowanceWithID(t, a, "sa-6000000000000001", "cloud-default", defaultCloudSHA, 10, now.Unix()+86400)
	seedStandingAllowanceWithID(t, a, "sa-6000000000000002", "cloud-big", customCloudSHA, 10, now.Unix()+86400)

	fake := newFakeCloudDispatcher()
	a.d.SetCloudRunner(fake)

	// Schedule 1: default 2vCPU/8GiB, daily max_cost_usd = $0.04 so 1x 600s run ($0.0408) hits the daily cost quota!
	_, err := a.d.schedules.Upsert(approval.ScheduleSpec{
		ID:           "cost-capped",
		Name:         "Cost Capped Cloud",
		Preset:       "cloud-default",
		PresetSHA256: defaultCloudSHA,
		Task:         "Run cost-tracked cloud job",
		TriggerKind:  approval.TriggerInterval,
		EverySeconds: 1800,
		Quotas: approval.QuotaPolicy{
			Daily: approval.QuotaWindow{MaxCostUSD: 0.04},
		},
	}, now.Add(-35*time.Minute))
	scheduleTestOK(t, err)

	// Schedule 2: custom 4vCPU/16GiB, no cap.
	_, err = a.d.schedules.Upsert(approval.ScheduleSpec{
		ID:           "cost-custom",
		Name:         "Custom Sized Cloud",
		Preset:       "cloud-big",
		PresetSHA256: customCloudSHA,
		Task:         "Run 4vcpu/16GiB job",
		TriggerKind:  approval.TriggerInterval,
		EverySeconds: 1800,
	}, now.Add(-35*time.Minute))
	scheduleTestOK(t, err)

	// Also seed a non-cloud (local) schedule with cost and an older cloud run (3 days ago, 10 days ago)
	// to verify surface aggregation filters by runner == "cloud_run" and UTC day / 7d window.
	_, err = a.d.schedules.Upsert(approval.ScheduleSpec{
		ID:          "local-other",
		Name:        "Local Other",
		Preset:      "demo-preset",
		Task:        "Local task",
		TriggerKind: approval.TriggerEvent,
		EventSource: "manual",
	}, now.Add(-20*24*time.Hour))
	scheduleTestOK(t, err)
	scheduleTestOK(t, a.d.schedules.RecordStartWithPreset("local-other", "ep-local-1", "demo-preset", now.Add(-30*time.Minute)))
	scheduleTestOK(t, a.d.schedules.RecordFinish("local-other", "ep-local-1", true, 5.00, "local run", now.Add(-20*time.Minute)))

	// Seed an older cloud run from 3 days ago ($0.10 -> counts in week, not today)
	// and 10 days ago ($0.50 -> counts in neither).
	scheduleTestOK(t, a.d.schedules.RecordStartCloud("cost-custom", "ep-old-3d", "cloud-big", "projects/sunholo-world-dev/locations/europe-west1/jobs/job-big/executions/exec-3d", "", now.Add(-72*time.Hour)))
	scheduleTestOK(t, a.d.schedules.RecordFinish("cost-custom", "ep-old-3d", true, 0.10, "3d ago", now.Add(-72*time.Hour+10*time.Minute)))
	scheduleTestOK(t, a.d.schedules.RecordStartCloud("cost-custom", "ep-old-10d", "cloud-big", "projects/sunholo-world-dev/locations/europe-west1/jobs/job-big/executions/exec-10d", "", now.Add(-10*24*time.Hour)))
	scheduleTestOK(t, a.d.schedules.RecordFinish("cost-custom", "ep-old-10d", true, 0.50, "10d ago", now.Add(-10*24*time.Hour+10*time.Minute)))
	// Reset NextRunAtUnix on cost-custom so it is due at now.
	_, err = a.d.schedules.Upsert(approval.ScheduleSpec{
		ID:           "cost-custom",
		Name:         "Custom Sized Cloud",
		Preset:       "cloud-big",
		PresetSHA256: customCloudSHA,
		Task:         "Run 4vcpu/16GiB job",
		TriggerKind:  approval.TriggerInterval,
		EverySeconds: 1800,
	}, now.Add(-35*time.Minute))
	scheduleTestOK(t, err)

	// Tick 1 at 10:00Z: both cloud schedules dispatch.
	a.d.runSchedulerTick(context.Background(), now)
	rec1, _ := a.d.schedules.Get("cost-capped")
	rec2, _ := a.d.schedules.Get("cost-custom")
	if rec1.ActiveEpisode == "" || rec2.ActiveEpisode == "" {
		t.Fatalf("expected both cloud schedules dispatched: rec1=%+v rec2=%+v", rec1, rec2)
	}

	// Complete schedule 1 with explicit result.json timestamps (600s -> $0.0408).
	res1 := &cloudrunner.EpisodeResult{
		Schema:        cloudrunner.ResultSchema,
		EpisodeID:     rec1.ActiveEpisode,
		ExecutionName: rec1.ActiveCloudExecution,
		StartedAt:     "2026-12-29T10:00:00Z",
		FinishedAt:    "2026-12-29T10:10:00Z",
		ExitCode:      0,
		Outcome:       "ok",
		SummaryMD:     "Done in 600s",
	}
	_, err = cloudrunner.SignResult(res1, hmacKey)
	scheduleTestOK(t, err)
	fake.mu.Lock()
	fake.pollStates[rec1.ActiveCloudExecution] = cloudrunner.ExecutionStatus{
		Name:  rec1.ActiveCloudExecution,
		State: cloudrunner.StateSucceeded,
	}
	fake.results[rec1.ActiveCloudResultURI] = res1
	// Complete schedule 2 WITHOUT result.json (ErrResultNotFound) -> falls back to StartedAtUnix (10:00Z) -> nowUTC (10:10Z) = 600s -> $0.0816!
	fake.pollStates[rec2.ActiveCloudExecution] = cloudrunner.ExecutionStatus{
		Name:  rec2.ActiveCloudExecution,
		State: cloudrunner.StateSucceeded,
	}
	fake.mu.Unlock()

	// Tick 2 at 10:10Z: settle both cloud executions.
	settleAt := now.Add(10 * time.Minute)
	a.d.approveNow = func() int64 { return settleAt.Unix() }
	a.d.runSchedulerTick(context.Background(), settleAt)

	wantDefaultCost := float64(assistantail.EstimateCloudRunCostMicroUSD(600, 2, 8)) / 1e6 // 0.0408
	wantCustomCost := float64(assistantail.EstimateCloudRunCostMicroUSD(600, 4, 16)) / 1e6 // 0.0816
	if math.Abs(wantDefaultCost-0.0408) > 1e-9 || math.Abs(wantCustomCost-0.0816) > 1e-9 {
		t.Fatalf("unexpected cost formulas: default=%f custom=%f", wantDefaultCost, wantCustomCost)
	}

	runs1 := a.d.schedules.Runs("cost-capped")
	if len(runs1) == 0 || math.Abs(runs1[len(runs1)-1].CostUSD-wantDefaultCost) > 1e-9 {
		t.Fatalf("cost-capped recorded cost = %+v, want %.6f", runs1, wantDefaultCost)
	}
	runs2 := a.d.schedules.Runs("cost-custom")
	if len(runs2) == 0 || math.Abs(runs2[len(runs2)-1].CostUSD-wantCustomCost) > 1e-9 {
		t.Fatalf("cost-custom recorded cost = %+v, want %.6f", runs2, wantCustomCost)
	}

	// Verify cost-capped is now blocked by daily max_cost_usd quota ($0.0408 >= $0.04)!
	nextTick := settleAt.Add(30 * time.Minute)
	a.d.approveNow = func() int64 { return nextTick.Unix() }
	dispatchedBefore := len(fake.dispatched)
	a.d.runSchedulerTick(context.Background(), nextTick)

	rec1After, _ := a.d.schedules.Get("cost-capped")
	if rec1After.ActiveEpisode != "" || rec1After.Blocked.Kind != "quota" || rec1After.Blocked.Detail != "daily" {
		t.Fatalf("expected cost-capped blocked by daily cost quota; got active=%q blocked=%+v", rec1After.ActiveEpisode, rec1After.Blocked)
	}
	// Only cost-custom should have dispatched on nextTick (1 new dispatch, not 2).
	if len(fake.dispatched) != dispatchedBefore+1 || fake.dispatched[len(fake.dispatched)-1].ScheduleID != "cost-custom" {
		t.Fatalf("expected only cost-custom dispatched on nextTick, got %+v", fake.dispatched[dispatchedBefore:])
	}

	// Verify GET /surface/schedules.json aggregates cloud_cost_today_usd and cloud_cost_week_usd accurately.
	httpRec := getSurfaceSchedules(a)
	if httpRec.Code != http.StatusOK {
		t.Fatalf("GET /surface/schedules.json status=%d body=%s", httpRec.Code, httpRec.Body.String())
	}
	var resp surfaceSchedulesResponse
	scheduleTestOK(t, json.Unmarshal(httpRec.Body.Bytes(), &resp))

	wantToday := math.Round((wantDefaultCost+wantCustomCost)*1e6) / 1e6     // 0.1224
	wantWeek := math.Round((wantDefaultCost+wantCustomCost+0.10)*1e6) / 1e6 // 0.2224
	if math.Abs(resp.CloudCostTodayUSD-wantToday) > 1e-9 {
		t.Fatalf("cloud_cost_today_usd = %.6f, want %.6f", resp.CloudCostTodayUSD, wantToday)
	}
	if math.Abs(resp.CloudCostWeekUSD-wantWeek) > 1e-9 {
		t.Fatalf("cloud_cost_week_usd = %.6f, want %.6f", resp.CloudCostWeekUSD, wantWeek)
	}
}
