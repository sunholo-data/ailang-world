package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/cloudrunner"
	"github.com/sunholo-data/ailang-world/host/schedule"
)

type fakeCloudDispatcher struct {
	mu           sync.Mutex
	dispatched   []cloudrunner.EpisodeRequest
	dispatchSpec []cloudrunner.RunnerSpec
	dispatchErr  error
	nextExecIdx  int
	pollStates   map[string]cloudrunner.ExecutionStatus
	pollErr      error
	pollCalls    int
	results      map[string]*cloudrunner.EpisodeResult
	fetchErr     error
}

func newFakeCloudDispatcher() *fakeCloudDispatcher {
	return &fakeCloudDispatcher{
		pollStates: map[string]cloudrunner.ExecutionStatus{},
		results:    map[string]*cloudrunner.EpisodeResult{},
	}
}

func (f *fakeCloudDispatcher) Dispatch(_ context.Context, spec cloudrunner.RunnerSpec, req cloudrunner.EpisodeRequest) (cloudrunner.ExecutionRef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.dispatchErr != nil {
		return cloudrunner.ExecutionRef{}, f.dispatchErr
	}
	f.nextExecIdx++
	execName := fmt.Sprintf("projects/%s/locations/%s/jobs/%s/executions/exec-%d",
		spec.Project, spec.Region, spec.Job, f.nextExecIdx)
	f.dispatched = append(f.dispatched, req)
	f.dispatchSpec = append(f.dispatchSpec, spec)
	f.pollStates[execName] = cloudrunner.ExecutionStatus{
		Name:      execName,
		State:     cloudrunner.StateRunning,
		StartedAt: "2026-12-29T10:00:00Z",
	}
	reqPath, _ := cloudrunner.RequestObjectPath(req.EpisodeID)
	reqURI, _ := cloudrunner.GCSURI(spec.GCSBucket, reqPath)
	return cloudrunner.ExecutionRef{
		Name:       execName,
		RequestURI: reqURI,
		ResultURI:  req.ResultURI,
	}, nil
}

func (f *fakeCloudDispatcher) Poll(_ context.Context, _ cloudrunner.RunnerSpec, execName string) (cloudrunner.ExecutionStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pollCalls++
	if f.pollErr != nil {
		return cloudrunner.ExecutionStatus{}, f.pollErr
	}
	if st, ok := f.pollStates[execName]; ok {
		return st, nil
	}
	return cloudrunner.ExecutionStatus{Name: execName, State: cloudrunner.StateRunning}, nil
}

func (f *fakeCloudDispatcher) FetchResult(_ context.Context, _ cloudrunner.RunnerSpec, resultURI string) (*cloudrunner.EpisodeResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fetchErr != nil {
		return nil, f.fetchErr
	}
	if res, ok := f.results[resultURI]; ok {
		cp := *res
		return &cp, nil
	}
	return nil, cloudrunner.ErrResultNotFound
}

func writeCloudPresetFile(t *testing.T, presetsDir, name, job string, maxConcurrent int) string {
	t.Helper()
	doc := map[string]any{
		"schema": "world/preset/v1",
		"name":   name,
		"repo":   "https://github.com/sunholo-data/ailang.git",
		"remote": "origin",
		"base":   "dev",
		"agent":  "codex",
		"model":  "gpt-5.4",
		"ttl_s":  3600,
		"grants": []map[string]any{{"set": "se-tools", "budget": 50}},
		"runner": map[string]any{
			"kind":           "cloud_run",
			"project":        "sunholo-world-dev",
			"region":         "europe-west1",
			"job":            job,
			"gcs_bucket":     "sunholo-world-episodes",
			"timeout_s":      3600,
			"max_concurrent": maxConcurrent,
		},
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(presetsDir, name+".json"), string(raw))
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func TestCloudRunnerDispatchAndSurfaceProjection(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)
	now := time.Unix(a.d.approveNow(), 0).UTC()
	hmacKey := []byte("0123456789abcdef0123456789abcdef")
	a.d.SetCloudHMACKey(hmacKey)

	cloudSHA := writeCloudPresetFile(t, a.d.presetsDir, "ailang-backlog-cloud", "ailang-agent-executor-codex-go", 4)
	seedStandingAllowance(t, a, "ailang-backlog-cloud", cloudSHA, 10, now.Unix()+86400)

	localLaunched := false
	a.d.episodeLauncher = func(episodeLaunchExec) error {
		localLaunched = true
		return nil
	}
	fake := newFakeCloudDispatcher()
	a.d.SetCloudRunner(fake)

	spec := approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "ailang-backlog",
		Name:            "AILANG Backlog",
		Preset:          "ailang-backlog-cloud",
		PresetSHA256:    cloudSHA,
		Task:            "Resolve next backlog item",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    3600,
		AllowAutonomous: true,
		Quotas:          approval.QuotaPolicy{Daily: approval.QuotaWindow{MaxRuns: 4}},
	}
	if _, err := a.d.schedules.Upsert(spec, now.Add(-2*time.Hour)); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	a.d.runSchedulerTick(context.Background(), now)

	if localLaunched {
		t.Fatal("cloud_run preset unexpectedly invoked local episodeLauncher")
	}
	if len(fake.dispatched) != 1 {
		t.Fatalf("dispatched count = %d, want 1", len(fake.dispatched))
	}
	dispatchedReq := fake.dispatched[0]
	if dispatchedReq.Schema != cloudrunner.RequestSchema || dispatchedReq.ScheduleID != "ailang-backlog" || dispatchedReq.PresetName != "ailang-backlog-cloud" {
		t.Fatalf("unexpected dispatched request: %+v", dispatchedReq)
	}
	if err := cloudrunner.VerifyRequest(&dispatchedReq, hmacKey); err != nil {
		t.Fatalf("dispatched request HMAC verification failed: %v", err)
	}

	rec, ok := a.d.schedules.Get("ailang-backlog")
	if !ok || rec.ActiveEpisode == "" || rec.ActiveCloudExecution == "" {
		t.Fatalf("expected active cloud episode recorded, got %+v", rec)
	}

	// Verify GET /surface/schedules.json exposes runner_kind, cloud_job, and cloud_execution.
	httpRec := getSurfaceSchedules(a)
	if httpRec.Code != http.StatusOK {
		t.Fatalf("GET /surface/schedules.json status = %d: %s", httpRec.Code, httpRec.Body.String())
	}
	var resp surfaceSchedulesResponse
	if err := json.Unmarshal(httpRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal schedules response: %v", err)
	}
	if len(resp.Schedules) != 1 {
		t.Fatalf("schedules len = %d, want 1", len(resp.Schedules))
	}
	item := resp.Schedules[0]
	if item.RunnerKind != cloudrunner.RunnerKindCloudRun || item.CloudJob != "ailang-agent-executor-codex-go" || item.CloudExecution != rec.ActiveCloudExecution {
		t.Fatalf("unexpected runner projection on surfaceScheduleItem: kind=%q job=%q exec=%q", item.RunnerKind, item.CloudJob, item.CloudExecution)
	}
}

func TestCloudRunnerConcurrencyCapFallbackAndNonPunitiveBlock(t *testing.T) {
	t.Run("falls_back_to_local_when_cloud_capped", func(t *testing.T) {
		a, _, localSHA := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		cloudSHA := writeCloudPresetFile(t, a.d.presetsDir, "ailang-v1-cloud", "ailang-agent-executor-codex-go", 1)
		seedStandingAllowanceWithID(t, a, "sa-0000000000000001", "ailang-v1-cloud", cloudSHA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-0000000000000002", "demo-preset", localSHA, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)

		var localPresetUsed string
		a.d.episodeLauncher = func(e episodeLaunchExec) error {
			localPresetUsed = e.Preset
			return nil
		}

		// Schedule 1 occupies the sole cloud concurrency slot (max_concurrent = 1).
		spec1 := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "ailang-v1",
			Name:            "AILANG v1",
			Preset:          "ailang-v1-cloud",
			PresetSHA256:    cloudSHA,
			Task:            "Work on v1",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
		}
		if _, err := a.d.schedules.Upsert(spec1, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}
		if err := a.d.schedules.RecordStartCloud(
			"ailang-v1",
			"sched-active-cloud-1",
			"ailang-v1-cloud",
			"projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-busy",
			"gs://sunholo-world-episodes/episodes/sched-active-cloud-1/result.json",
			now.Add(-5*time.Minute),
		); err != nil {
			t.Fatal(err)
		}

		// Schedule 2 shares the same cloud preset, with local fallback "demo-preset".
		spec2 := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "ailang-triage",
			Name:            "AILANG Triage",
			Preset:          "ailang-v1-cloud",
			PresetSHA256:    cloudSHA,
			FallbackPresets: []string{"demo-preset"},
			Task:            "Triage issues",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
		}
		if _, err := a.d.schedules.Upsert(spec2, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}

		a.d.runSchedulerTick(context.Background(), now)

		if len(fake.dispatched) != 0 {
			t.Fatalf("cloud dispatcher should not have been called at concurrency cap, got %d calls", len(fake.dispatched))
		}
		if localPresetUsed != "demo-preset" {
			t.Fatalf("expected fallback to local demo-preset, got %q", localPresetUsed)
		}
	})

	t.Run("records_non_punitive_cloud_concurrency_block_without_fallback", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		cloudSHA := writeCloudPresetFile(t, a.d.presetsDir, "docs-mission-cloud", "ailang-agent-executor-codex-go", 1)
		seedStandingAllowance(t, a, "docs-mission-cloud", cloudSHA, 10, now.Unix()+86400)
		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)

		specBusy := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "docs-busy",
			Name:            "Docs Busy",
			Preset:          "docs-mission-cloud",
			PresetSHA256:    cloudSHA,
			Task:            "Docs pass 1",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
		}
		if _, err := a.d.schedules.Upsert(specBusy, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}
		_ = a.d.schedules.RecordStartCloud(
			"docs-busy",
			"sched-busy-1",
			"docs-mission-cloud",
			"projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-busy",
			"gs://sunholo-world-episodes/episodes/sched-busy-1/result.json",
			now.Add(-5*time.Minute),
		)

		specBlocked := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "docs-mission",
			Name:            "Docs Mission",
			Preset:          "docs-mission-cloud",
			PresetSHA256:    cloudSHA,
			Task:            "Docs pass 2",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
			CircuitBreaker:  approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 1},
		}
		if _, err := a.d.schedules.Upsert(specBlocked, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}

		a.d.runSchedulerTick(context.Background(), now)

		rec, _ := a.d.schedules.Get("docs-mission")
		if rec.Blocked.Kind != "cloud_concurrency" {
			t.Fatalf("Blocked.Kind = %q, want cloud_concurrency (rec=%+v)", rec.Blocked.Kind, rec)
		}
		if rec.Paused || rec.Breaker.Paused || rec.Breaker.ConsecutiveFailures != 0 {
			t.Fatalf("cloud_concurrency must be non-punitive and not trip breaker: paused=%v breaker=%+v", rec.Paused, rec.Breaker)
		}
	})
}

func TestCloudRunnerPollingLifecycleAndNoCountAbsent(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)
	now := time.Unix(a.d.approveNow(), 0).UTC()
	hmacKey := []byte("0123456789abcdef0123456789abcdef")
	a.d.SetCloudHMACKey(hmacKey)

	cloudSHA := writeCloudPresetFile(t, a.d.presetsDir, "ailang-backlog-cloud", "ailang-agent-executor-codex-go", 4)
	seedStandingAllowance(t, a, "ailang-backlog-cloud", cloudSHA, 10, now.Unix()+86400)

	fake := newFakeCloudDispatcher()
	a.d.SetCloudRunner(fake)

	spec := approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "ailang-backlog",
		Name:            "AILANG Backlog",
		Preset:          "ailang-backlog-cloud",
		PresetSHA256:    cloudSHA,
		Task:            "Resolve next backlog item",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    3600,
		AllowAutonomous: true,
		DeliveryGuardrails: approval.DeliveryGuardrails{
			MaxFiles:        10,
			MaxChangedLines: 500,
		},
	}
	if _, err := a.d.schedules.Upsert(spec, now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}

	// Tick 1: dispatch cloud execution.
	a.d.runSchedulerTick(context.Background(), now)
	rec, _ := a.d.schedules.Get("ailang-backlog")
	epID := rec.ActiveEpisode
	execName := rec.ActiveCloudExecution
	resURI := rec.ActiveCloudResultURI
	if epID == "" || execName == "" {
		t.Fatalf("expected active cloud episode, got %+v", rec)
	}

	// Tick 2 (10 minutes later, well past local grace window): still running, must NOT trigger count_absent!
	a.d.runSchedulerTick(context.Background(), now.Add(10*time.Minute))
	rec, _ = a.d.schedules.Get("ailang-backlog")
	if rec.ActiveEpisode != epID || rec.LastOutcome != schedule.OutcomeRunning {
		t.Fatalf("running cloud episode should stay active: %+v", rec)
	}
	a.d.schedulerMu.Lock()
	_, hasEarlyWait := a.d.earlyEnd.waits["ailang-backlog"]
	a.d.schedulerMu.Unlock()
	if hasEarlyWait {
		t.Fatal("cloud episode triggered local earlyEnd wait (count_absent false positive)")
	}

	// Tick 3: execution succeeds with valid signed result.json.
	res := &cloudrunner.EpisodeResult{
		Schema:        cloudrunner.ResultSchema,
		EpisodeID:     epID,
		ExecutionName: execName,
		StartedAt:     "2026-12-29T10:00:00Z",
		FinishedAt:    "2026-12-29T10:15:00Z",
		ExitCode:      0,
		Outcome:       "ok",
		ChangedFiles:  []string{"internal/eval/eval.go"},
		DiffLines:     42,
		SummaryMD:     "Fixed evaluator edge case",
	}
	if _, err := cloudrunner.SignResult(res, hmacKey); err != nil {
		t.Fatal(err)
	}
	fake.mu.Lock()
	fake.pollStates[execName] = cloudrunner.ExecutionStatus{
		Name:        execName,
		State:       cloudrunner.StateSucceeded,
		CompletedAt: "2026-12-29T10:15:00Z",
	}
	fake.results[resURI] = res
	fake.mu.Unlock()

	a.d.runSchedulerTick(context.Background(), now.Add(15*time.Minute))
	rec, _ = a.d.schedules.Get("ailang-backlog")
	if rec.ActiveEpisode != "" || rec.ActiveCloudExecution != "" {
		t.Fatalf("expected active cloud state cleared after completion, got %+v", rec)
	}
	if rec.LastOutcome != schedule.OutcomeOK {
		t.Fatalf("LastOutcome = %q, want %q", rec.LastOutcome, schedule.OutcomeOK)
	}

	// Tick 4: second run succeeds on Cloud Run, but result.json violates MaxDiffLines -> rejected by Z3 bounds law!
	a.d.runSchedulerTick(context.Background(), now.Add(2*time.Hour))
	rec2, _ := a.d.schedules.Get("ailang-backlog")
	ep2 := rec2.ActiveEpisode
	exec2 := rec2.ActiveCloudExecution
	resURI2 := rec2.ActiveCloudResultURI
	oversized := &cloudrunner.EpisodeResult{
		Schema:        cloudrunner.ResultSchema,
		EpisodeID:     ep2,
		ExecutionName: exec2,
		StartedAt:     "2026-12-29T12:00:00Z",
		FinishedAt:    "2026-12-29T12:10:00Z",
		ExitCode:      0,
		Outcome:       "ok",
		ChangedFiles:  []string{"a.go"},
		DiffLines:     999,
	}
	if _, err := cloudrunner.SignResult(oversized, hmacKey); err != nil {
		t.Fatal(err)
	}
	fake.mu.Lock()
	fake.pollStates[exec2] = cloudrunner.ExecutionStatus{Name: exec2, State: cloudrunner.StateSucceeded}
	fake.results[resURI2] = oversized
	fake.mu.Unlock()

	a.d.runSchedulerTick(context.Background(), now.Add(2*time.Hour+10*time.Minute))
	rec2, _ = a.d.schedules.Get("ailang-backlog")
	if rec2.ActiveEpisode != "" || rec2.LastOutcome != schedule.OutcomeFailed {
		t.Fatalf("expected bounds violation to record failed outcome and clear active episode, got %+v", rec2)
	}
	runs := a.d.schedules.Runs("ailang-backlog")
	if len(runs) == 0 || !strings.Contains(runs[len(runs)-1].Reason, "too_many_lines") {
		t.Fatalf("expected too_many_lines reason, got runs=%+v", runs)
	}
}

func TestCloudRunnerDispatchFailureFailoverAndNonPunitiveBlock(t *testing.T) {
	t.Run("failover_to_local_fallback_preset", func(t *testing.T) {
		a, _, localSHA := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		cloudSHA := writeCloudPresetFile(t, a.d.presetsDir, "ailang-triage-cloud", "ailang-agent-executor-codex-go", 4)
		seedStandingAllowanceWithID(t, a, "sa-0000000000000003", "ailang-triage-cloud", cloudSHA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-0000000000000004", "demo-preset", localSHA, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		fake.dispatchErr = errors.New("gcp unreachable")
		a.d.SetCloudRunner(fake)

		var launchedPreset string
		a.d.episodeLauncher = func(e episodeLaunchExec) error {
			launchedPreset = e.Preset
			return nil
		}

		spec := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "ailang-triage",
			Name:            "AILANG Triage",
			Preset:          "ailang-triage-cloud",
			PresetSHA256:    cloudSHA,
			FallbackPresets: []string{"demo-preset"},
			Task:            "Triage issues",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
		}
		if _, err := a.d.schedules.Upsert(spec, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}

		a.d.runSchedulerTick(context.Background(), now)

		if launchedPreset != "demo-preset" {
			t.Fatalf("expected local fallback demo-preset after cloud dispatch failure, got %q", launchedPreset)
		}
		rec, _ := a.d.schedules.Get("ailang-triage")
		if rec.ActiveCloudExecution != "" || rec.ActiveEpisode == "" {
			t.Fatalf("expected local active episode without cloud execution handle, got %+v", rec)
		}
	})

	t.Run("non_punitive_cloud_dispatch_block_when_no_fallback", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		cloudSHA := writeCloudPresetFile(t, a.d.presetsDir, "ailang-triage-cloud", "ailang-agent-executor-codex-go", 4)
		seedStandingAllowance(t, a, "ailang-triage-cloud", cloudSHA, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		fake.dispatchErr = errors.New("gcloud token expired")
		a.d.SetCloudRunner(fake)

		spec := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "ailang-triage",
			Name:            "AILANG Triage",
			Preset:          "ailang-triage-cloud",
			PresetSHA256:    cloudSHA,
			Task:            "Triage issues",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
			CircuitBreaker:  approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 1},
		}
		if _, err := a.d.schedules.Upsert(spec, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}

		a.d.runSchedulerTick(context.Background(), now)

		rec, _ := a.d.schedules.Get("ailang-triage")
		if rec.Blocked.Kind != "cloud_dispatch" || !strings.Contains(rec.Blocked.Detail, "gcloud token expired") {
			t.Fatalf("expected blocked cloud_dispatch, got %+v", rec.Blocked)
		}
		if rec.Paused || rec.Breaker.Paused || rec.Breaker.ConsecutiveFailures != 0 {
			t.Fatalf("cloud_dispatch block must not trip circuit breaker: paused=%v breaker=%+v", rec.Paused, rec.Breaker)
		}
	})
}
