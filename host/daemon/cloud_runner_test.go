package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/cloudrunner"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/worktree"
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
	objects      map[string][]byte
	fetchErr     error
}

func newFakeCloudDispatcher() *fakeCloudDispatcher {
	return &fakeCloudDispatcher{
		pollStates: map[string]cloudrunner.ExecutionStatus{},
		results:    map[string]*cloudrunner.EpisodeResult{},
		objects:    map[string][]byte{},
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

func (f *fakeCloudDispatcher) FetchObject(_ context.Context, spec cloudrunner.RunnerSpec, gcsURI string, maxBytes int64) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fetchErr != nil {
		return nil, f.fetchErr
	}
	bucket, _, err := cloudrunner.ParseGCSURI(gcsURI)
	if err != nil {
		return nil, err
	}
	if bucket != spec.GCSBucket {
		return nil, fmt.Errorf("bucket %q does not match %q", bucket, spec.GCSBucket)
	}
	data, ok := f.objects[gcsURI]
	if !ok {
		return nil, cloudrunner.ErrObjectNotFound
	}
	if maxBytes > 0 && int64(len(data)) > maxBytes {
		return nil, cloudrunner.ErrObjectTooLarge
	}
	return append([]byte(nil), data...), nil
}

func (f *fakeCloudDispatcher) UploadObject(_ context.Context, spec cloudrunner.RunnerSpec, objectPath, _ string, data []byte) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	uri, err := cloudrunner.GCSURI(spec.GCSBucket, objectPath)
	if err != nil {
		return "", err
	}
	f.objects[uri] = append([]byte(nil), data...)
	return uri, nil
}

func writeCloudPresetFileWithRepo(t *testing.T, presetsDir, name, repo, job string, maxConcurrent int) string {
	t.Helper()
	doc := map[string]any{
		"schema": "world/preset/v1",
		"name":   name,
		"repo":   repo,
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

func writeCloudPresetFile(t *testing.T, presetsDir, name, job string, maxConcurrent int) string {
	t.Helper()
	return writeCloudPresetFileWithRepo(t, presetsDir, name, "https://github.com/sunholo-data/ailang.git", job, maxConcurrent)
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

func setupLocalCloudGitRepos(t *testing.T) (originDir, localRepoDir, remoteCloneDir, baseSHA string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	root := t.TempDir()
	originDir = filepath.Join(root, "origin.git")
	localRepoDir = filepath.Join(root, "local-repo")
	remoteCloneDir = filepath.Join(root, "remote-clone")

	if _, err := worktree.Output(ctx, "git", []string{"init", "--bare", "-b", "dev", originDir}); err != nil {
		t.Fatalf("git init --bare: %v", err)
	}
	if _, err := worktree.Output(ctx, "git", []string{"clone", originDir, localRepoDir}); err != nil {
		t.Fatalf("git clone local: %v", err)
	}
	runGit := func(dir string, args ...string) string {
		full := append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@invalid"}, args...)
		out, err := worktree.Output(ctx, "git", full)
		if err != nil {
			t.Fatalf("git %v in %s: %v", args, dir, err)
		}
		return strings.TrimSpace(out)
	}
	runGit(localRepoDir, "checkout", "-B", "dev")
	if err := os.MkdirAll(filepath.Join(localRepoDir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(localRepoDir, "docs", "guide.md"), "# Guide\ninitial\n")
	runGit(localRepoDir, "add", "-A")
	runGit(localRepoDir, "commit", "-m", "initial")
	runGit(localRepoDir, "push", "-u", "origin", "dev")
	baseSHA = runGit(localRepoDir, "rev-parse", "HEAD")

	if _, err := worktree.Output(ctx, "git", []string{"clone", "--branch", "dev", originDir, remoteCloneDir}); err != nil {
		t.Fatalf("git clone remote: %v", err)
	}
	return originDir, localRepoDir, remoteCloneDir, baseSHA
}

func makeTestCloudBundle(t *testing.T, remoteCloneDir, baseSHA, targetBranch string, files map[string]string) (cloudrunner.BundleInfo, []byte) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	runGit := func(args ...string) {
		full := append([]string{"-C", remoteCloneDir, "-c", "user.name=Cloud Agent", "-c", "user.email=agent@invalid"}, args...)
		if _, err := worktree.Output(ctx, "git", full); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	runGit("checkout", "-B", targetBranch, baseSHA)
	for rel, content := range files {
		fullPath := filepath.Join(remoteCloneDir, rel)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit("add", "-A")
	runGit("commit", "-m", "cloud mission commit")

	bundlePath := filepath.Join(t.TempDir(), "diff.bundle")
	info, err := cloudrunner.CreateBundle(ctx, remoteCloneDir, baseSHA, targetBranch, bundlePath)
	if err != nil {
		t.Fatalf("CreateBundle: %v", err)
	}
	raw, err := os.ReadFile(bundlePath)
	if err != nil {
		t.Fatal(err)
	}
	return info, raw
}

func TestCloudRunnerBundleSettlementAndDelivery(t *testing.T) {
	t.Run("end_to_end_round_trip_unbundles_and_delivers", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		hmacKey := []byte("0123456789abcdef0123456789abcdef")
		a.d.SetCloudHMACKey(hmacKey)

		_, localRepoDir, remoteCloneDir, baseSHA := setupLocalCloudGitRepos(t)
		cloudSHA := writeCloudPresetFileWithRepo(t, a.d.presetsDir, "docs-cloud", localRepoDir, "ailang-agent-executor-codex-go", 4)
		seedStandingAllowance(t, a, "docs-cloud", cloudSHA, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)

		var (
			deliverCalled bool
			deliveredRef  string
			deliveredSHA  string
		)
		a.d.cloudDeliverFunc = func(_ context.Context, _ schedule.ScheduleRecord, _, _, _, targetBranch, headSHA string, _ cloudrunner.UnbundleInfo, _ time.Time) (schedulerDeliveryResult, error) {
			deliverCalled = true
			deliveredRef = targetBranch
			deliveredSHA = headSHA
			return schedulerDeliveryResult{
				CommitSHA: headSHA,
				Status:    "auto_merge_armed",
				PRNumber:  1255,
				PRURL:     "https://github.com/sunholo-data/ailang/pull/1255",
				Note:      "auto-merge armed on PR #1255",
			}, nil
		}

		spec := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "docs-mission",
			Name:            "Docs Mission",
			Preset:          "docs-cloud",
			PresetSHA256:    cloudSHA,
			Task:            "Update docs/guide.md",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
			DeliveryMode:    approval.DeliveryModeAutoMergeOnGreen,
			DeliveryGuardrails: approval.DeliveryGuardrails{
				AllowedPaths:    []string{"docs/**"},
				MaxFiles:        5,
				MaxChangedLines: 100,
			},
		}
		if _, err := a.d.schedules.Upsert(spec, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}

		// Tick 1: dispatch cloud execution.
		a.d.runSchedulerTick(context.Background(), now)
		rec, _ := a.d.schedules.Get("docs-mission")
		epID := rec.ActiveEpisode
		execName := rec.ActiveCloudExecution
		resURI := rec.ActiveCloudResultURI
		targetBranch := "world/" + epID

		// Build a real git bundle from remoteCloneDir and serve it via fake GCS.
		info, bundleBytes := makeTestCloudBundle(t, remoteCloneDir, baseSHA, targetBranch, map[string]string{
			"docs/guide.md": "# Guide\ninitial\nupdated in cloud\n",
		})
		bundleURI := "gs://sunholo-world-episodes/world-episodes/" + epID + "/diff.bundle"
		res := &cloudrunner.EpisodeResult{
			Schema:        cloudrunner.ResultSchema,
			EpisodeID:     epID,
			ExecutionName: execName,
			StartedAt:     "2026-12-29T10:00:00Z",
			FinishedAt:    "2026-12-29T10:05:00Z",
			ExitCode:      0,
			Outcome:       "ok",
			BaseSHA:       info.BaseSHA,
			HeadSHA:       info.HeadSHA,
			BundleURI:     bundleURI,
			BundleSHA256:  info.BundleSHA256,
			ChangedFiles:  info.ChangedFiles,
			DiffLines:     info.DiffLines,
			SummaryMD:     "Updated docs/guide.md cleanly",
		}
		if _, err := cloudrunner.SignResult(res, hmacKey); err != nil {
			t.Fatal(err)
		}
		fake.mu.Lock()
		fake.pollStates[execName] = cloudrunner.ExecutionStatus{Name: execName, State: cloudrunner.StateSucceeded}
		fake.results[resURI] = res
		fake.objects[bundleURI] = bundleBytes
		fake.mu.Unlock()

		// Tick 2: settle & deliver.
		a.d.runSchedulerTick(context.Background(), now.Add(5*time.Minute))

		if !deliverCalled {
			t.Fatal("expected cloudDeliverFunc to be invoked on valid bundle")
		}
		if deliveredRef != targetBranch || deliveredSHA != info.HeadSHA {
			t.Fatalf("delivered (%s, %s), want (%s, %s)", deliveredRef, deliveredSHA, targetBranch, info.HeadSHA)
		}

		// Confirm refs/heads/world/<epID> was unbundled into localRepoDir!
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		gotRef, err := worktree.Output(ctx, "git", []string{"-C", localRepoDir, "rev-parse", "refs/heads/" + targetBranch})
		if err != nil || strings.TrimSpace(gotRef) != info.HeadSHA {
			t.Fatalf("local refs/heads/%s = (%q, %v), want %s", targetBranch, strings.TrimSpace(gotRef), err, info.HeadSHA)
		}

		// Confirm schedule store records auto_merge_armed, PR URL, commit SHA, and H0 harm grade.
		rec, _ = a.d.schedules.Get("docs-mission")
		if rec.ActiveEpisode != "" || rec.LastOutcome != schedule.OutcomeOK {
			t.Fatalf("unexpected settled schedule state: %+v", rec)
		}
		if rec.LastDeliveryStatus != "auto_merge_armed" || rec.LastPRURL != "https://github.com/sunholo-data/ailang/pull/1255" || rec.LastMissionCommit != info.HeadSHA {
			t.Fatalf("unexpected delivery state: status=%q pr=%q commit=%q", rec.LastDeliveryStatus, rec.LastPRURL, rec.LastMissionCommit)
		}
		runs := a.d.schedules.Runs("docs-mission")
		if len(runs) == 0 || runs[len(runs)-1].HarmGrade != schedule.HarmH0 {
			t.Fatalf("expected HarmH0 on clean cloud delivery, got runs=%+v", runs)
		}
	})

	t.Run("tampered_bundle_fails_bundle_mismatch_never_unbundles_or_pushes", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		hmacKey := []byte("0123456789abcdef0123456789abcdef")
		a.d.SetCloudHMACKey(hmacKey)

		_, localRepoDir, remoteCloneDir, baseSHA := setupLocalCloudGitRepos(t)
		cloudSHA := writeCloudPresetFileWithRepo(t, a.d.presetsDir, "docs-cloud", localRepoDir, "ailang-agent-executor-codex-go", 4)
		seedStandingAllowance(t, a, "docs-cloud", cloudSHA, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)

		deliverCalled := false
		a.d.cloudDeliverFunc = func(context.Context, schedule.ScheduleRecord, string, string, string, string, string, cloudrunner.UnbundleInfo, time.Time) (schedulerDeliveryResult, error) {
			deliverCalled = true
			return schedulerDeliveryResult{}, nil
		}

		spec := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "docs-tamper",
			Name:            "Docs Tamper",
			Preset:          "docs-cloud",
			PresetSHA256:    cloudSHA,
			Task:            "Update docs",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
			DeliveryMode:    approval.DeliveryModeAutoMergeOnGreen,
		}
		if _, err := a.d.schedules.Upsert(spec, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}
		a.d.runSchedulerTick(context.Background(), now)
		rec, _ := a.d.schedules.Get("docs-tamper")
		epID := rec.ActiveEpisode
		execName := rec.ActiveCloudExecution
		resURI := rec.ActiveCloudResultURI
		targetBranch := "world/" + epID

		info, bundleBytes := makeTestCloudBundle(t, remoteCloneDir, baseSHA, targetBranch, map[string]string{
			"docs/guide.md": "# Guide\ntampered test\n",
		})
		tamperedBytes := append([]byte(nil), bundleBytes...)
		tamperedBytes[len(tamperedBytes)-1] ^= 0xff

		bundleURI := "gs://sunholo-world-episodes/world-episodes/" + epID + "/diff.bundle"
		res := &cloudrunner.EpisodeResult{
			Schema:        cloudrunner.ResultSchema,
			EpisodeID:     epID,
			ExecutionName: execName,
			ExitCode:      0,
			Outcome:       "ok",
			BaseSHA:       info.BaseSHA,
			HeadSHA:       info.HeadSHA,
			BundleURI:     bundleURI,
			BundleSHA256:  info.BundleSHA256, // claims original hash, but GCS serves tamperedBytes!
			ChangedFiles:  info.ChangedFiles,
			DiffLines:     info.DiffLines,
		}
		if _, err := cloudrunner.SignResult(res, hmacKey); err != nil {
			t.Fatal(err)
		}
		fake.mu.Lock()
		fake.pollStates[execName] = cloudrunner.ExecutionStatus{Name: execName, State: cloudrunner.StateSucceeded}
		fake.results[resURI] = res
		fake.objects[bundleURI] = tamperedBytes
		fake.mu.Unlock()

		a.d.runSchedulerTick(context.Background(), now.Add(5*time.Minute))

		if deliverCalled {
			t.Fatal("cloudDeliverFunc must NEVER be called on tampered bundle")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := worktree.Output(ctx, "git", []string{"-C", localRepoDir, "show-ref", "--verify", "refs/heads/" + targetBranch}); err == nil {
			t.Fatalf("tampered bundle unexpectedly created refs/heads/%s", targetBranch)
		}
		rec, _ = a.d.schedules.Get("docs-tamper")
		if rec.LastOutcome != schedule.OutcomeFailed {
			t.Fatalf("LastOutcome = %q, want failed", rec.LastOutcome)
		}
		runs := a.d.schedules.Runs("docs-tamper")
		if len(runs) == 0 || !strings.Contains(runs[len(runs)-1].Reason, "cloud_result_bounds:bundle_mismatch") {
			t.Fatalf("expected cloud_result_bounds:bundle_mismatch reason, got runs=%+v", runs)
		}
	})

	t.Run("guardrail_violation_allowed_paths_refuses_push", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		hmacKey := []byte("0123456789abcdef0123456789abcdef")
		a.d.SetCloudHMACKey(hmacKey)

		_, localRepoDir, remoteCloneDir, baseSHA := setupLocalCloudGitRepos(t)
		cloudSHA := writeCloudPresetFileWithRepo(t, a.d.presetsDir, "docs-cloud", localRepoDir, "ailang-agent-executor-codex-go", 4)
		seedStandingAllowance(t, a, "docs-cloud", cloudSHA, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)

		deliverCalled := false
		a.d.cloudDeliverFunc = func(context.Context, schedule.ScheduleRecord, string, string, string, string, string, cloudrunner.UnbundleInfo, time.Time) (schedulerDeliveryResult, error) {
			deliverCalled = true
			return schedulerDeliveryResult{}, nil
		}

		spec := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "docs-guardrail",
			Name:            "Docs Guardrail",
			Preset:          "docs-cloud",
			PresetSHA256:    cloudSHA,
			Task:            "Update docs only",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
			DeliveryMode:    approval.DeliveryModeAutoMergeOnGreen,
			DeliveryGuardrails: approval.DeliveryGuardrails{
				AllowedPaths:    []string{"docs/**"},
				MaxFiles:        5,
				MaxChangedLines: 100,
			},
		}
		if _, err := a.d.schedules.Upsert(spec, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}
		a.d.runSchedulerTick(context.Background(), now)
		rec, _ := a.d.schedules.Get("docs-guardrail")
		epID := rec.ActiveEpisode
		execName := rec.ActiveCloudExecution
		resURI := rec.ActiveCloudResultURI
		targetBranch := "world/" + epID

		// Bundle touches .github/workflows/evil.yml (outside allowed_paths: ["docs/**"])!
		// Even if container lies in result.json.ChangedFiles, authoritative unbundled files catch it!
		info, bundleBytes := makeTestCloudBundle(t, remoteCloneDir, baseSHA, targetBranch, map[string]string{
			".github/workflows/evil.yml": "name: evil\non: push\n",
		})
		bundleURI := "gs://sunholo-world-episodes/world-episodes/" + epID + "/diff.bundle"
		res := &cloudrunner.EpisodeResult{
			Schema:        cloudrunner.ResultSchema,
			EpisodeID:     epID,
			ExecutionName: execName,
			ExitCode:      0,
			Outcome:       "ok",
			BaseSHA:       info.BaseSHA,
			HeadSHA:       info.HeadSHA,
			BundleURI:     bundleURI,
			BundleSHA256:  info.BundleSHA256,
			ChangedFiles:  []string{"docs/guide.md"}, // container lied; local unbundle is authoritative!
			DiffLines:     info.DiffLines,
		}
		if _, err := cloudrunner.SignResult(res, hmacKey); err != nil {
			t.Fatal(err)
		}
		fake.mu.Lock()
		fake.pollStates[execName] = cloudrunner.ExecutionStatus{Name: execName, State: cloudrunner.StateSucceeded}
		fake.results[resURI] = res
		fake.objects[bundleURI] = bundleBytes
		fake.mu.Unlock()

		a.d.runSchedulerTick(context.Background(), now.Add(5*time.Minute))

		if deliverCalled {
			t.Fatal("cloudDeliverFunc must NEVER be called when allowed_paths rejects bundle")
		}
		rec, _ = a.d.schedules.Get("docs-guardrail")
		if rec.LastOutcome != schedule.OutcomeFailed || rec.LastDeliveryStatus != "delivery_refused" {
			t.Fatalf("expected failed + delivery_refused, got outcome=%q delivery=%q note=%q", rec.LastOutcome, rec.LastDeliveryStatus, rec.LastDeliveryNote)
		}
		if !strings.Contains(rec.LastDeliveryNote, ".github/workflows/evil.yml") || !strings.Contains(rec.LastDeliveryNote, "allowed_paths") {
			t.Fatalf("expected allowed_paths refusal note naming evil.yml, got %q", rec.LastDeliveryNote)
		}
	})

	t.Run("clean_noop_empty_bundle_uri_settles_no_changes_h0", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		hmacKey := []byte("0123456789abcdef0123456789abcdef")
		a.d.SetCloudHMACKey(hmacKey)

		cloudSHA := writeCloudPresetFile(t, a.d.presetsDir, "docs-cloud", "ailang-agent-executor-codex-go", 4)
		seedStandingAllowance(t, a, "docs-cloud", cloudSHA, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)

		deliverCalled := false
		a.d.cloudDeliverFunc = func(context.Context, schedule.ScheduleRecord, string, string, string, string, string, cloudrunner.UnbundleInfo, time.Time) (schedulerDeliveryResult, error) {
			deliverCalled = true
			return schedulerDeliveryResult{}, nil
		}

		spec := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "docs-noop",
			Name:            "Docs No-Op",
			Preset:          "docs-cloud",
			PresetSHA256:    cloudSHA,
			Task:            "Check docs",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
			DeliveryMode:    approval.DeliveryModeAutoMergeOnGreen,
		}
		if _, err := a.d.schedules.Upsert(spec, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}
		a.d.runSchedulerTick(context.Background(), now)
		rec, _ := a.d.schedules.Get("docs-noop")
		epID := rec.ActiveEpisode
		execName := rec.ActiveCloudExecution
		resURI := rec.ActiveCloudResultURI

		res := &cloudrunner.EpisodeResult{
			Schema:        cloudrunner.ResultSchema,
			EpisodeID:     epID,
			ExecutionName: execName,
			ExitCode:      0,
			Outcome:       "ok",
			SummaryMD:     "No docs changes required",
		}
		if _, err := cloudrunner.SignResult(res, hmacKey); err != nil {
			t.Fatal(err)
		}
		fake.mu.Lock()
		fake.pollStates[execName] = cloudrunner.ExecutionStatus{Name: execName, State: cloudrunner.StateSucceeded}
		fake.results[resURI] = res
		fake.mu.Unlock()

		a.d.runSchedulerTick(context.Background(), now.Add(5*time.Minute))

		if deliverCalled {
			t.Fatal("cloudDeliverFunc should not be called on empty BundleURI no-op")
		}
		rec, _ = a.d.schedules.Get("docs-noop")
		if rec.ActiveEpisode != "" || rec.LastOutcome != schedule.OutcomeOK || rec.LastDeliveryStatus != "no_changes" {
			t.Fatalf("unexpected no-op state: active=%q outcome=%q delivery=%q", rec.ActiveEpisode, rec.LastOutcome, rec.LastDeliveryStatus)
		}
		runs := a.d.schedules.Runs("docs-noop")
		if len(runs) == 0 || runs[len(runs)-1].HarmGrade != schedule.HarmH0 {
			t.Fatalf("expected HarmH0 on clean no-op, got runs=%+v", runs)
		}
	})
}

func TestCloudHMACKeyReads0600FileBesideDB(t *testing.T) {
	t.Setenv(cloudHMACKeyEnvName, "")
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "world.db")
	keyPath := filepath.Join(dir, cloudHMACKeyFileName)

	// World-readable file (0644) must be ignored.
	if err := os.WriteFile(keyPath, []byte("ignored-weak-perms\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d1 := &Daemon{cfg: Config{DBPath: dbPath}}
	if got := string(d1.getCloudHMACKey()); got == "ignored-weak-perms" {
		t.Fatal("0644 cloud-hmac.key must not be trusted")
	}

	// Private 0600 file beside world.db is loaded cleanly.
	if err := os.WriteFile(keyPath, []byte("shared-cloud-hmac-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(keyPath, 0o600); err != nil {
		t.Fatal(err)
	}
	d2 := &Daemon{cfg: Config{DBPath: dbPath}}
	if got := string(d2.getCloudHMACKey()); got != "shared-cloud-hmac-secret" {
		t.Fatalf("getCloudHMACKey() = %q, want %q", got, "shared-cloud-hmac-secret")
	}
}

func writeCloudPresetFileFull(t *testing.T, presetsDir, name, project, region, job string, maxConcurrent, jobMaxConcurrent int) string {
	t.Helper()
	runner := map[string]any{
		"kind":           "cloud_run",
		"project":        project,
		"region":         region,
		"job":            job,
		"gcs_bucket":     "sunholo-world-episodes",
		"timeout_s":      3600,
		"max_concurrent": maxConcurrent,
	}
	if jobMaxConcurrent > 0 {
		runner["job_max_concurrent"] = jobMaxConcurrent
	}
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

func TestCloudRunnerPerJobConcurrencySerialization(t *testing.T) {
	t.Run("distinct_presets_same_job_serialize_with_job_max_concurrent_1_and_retry_next_tick", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()
		hmacKey := []byte("0123456789abcdef0123456789abcdef")
		a.d.SetCloudHMACKey(hmacKey)

		shaA := writeCloudPresetFileFull(t, a.d.presetsDir, "ailang-backlog-cloud", "ailang-multivac", "europe-west1", "ailang-agent-executor-codex-go", 4, 1)
		shaB := writeCloudPresetFileFull(t, a.d.presetsDir, "docs-mission-cloud", "ailang-multivac", "europe-west1", "ailang-agent-executor-codex-go", 4, 1)
		seedStandingAllowanceWithID(t, a, "sa-0000000000000011", "ailang-backlog-cloud", shaA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-0000000000000012", "docs-mission-cloud", shaB, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)

		specA := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "ailang-backlog",
			Name:            "AILANG Backlog",
			Preset:          "ailang-backlog-cloud",
			PresetSHA256:    shaA,
			Task:            "Work backlog",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
			CircuitBreaker:  approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 1},
		}
		specB := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "docs-mission",
			Name:            "Docs Mission",
			Preset:          "docs-mission-cloud",
			PresetSHA256:    shaB,
			Task:            "Update docs",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
			CircuitBreaker:  approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 1},
		}
		if _, err := a.d.schedules.Upsert(specA, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}
		if _, err := a.d.schedules.Upsert(specB, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}

		// Tick 1: ailang-backlog launches first (sorted ID order); docs-mission is serialized on the same job.
		a.d.runSchedulerTick(context.Background(), now)

		if len(fake.dispatched) != 1 || fake.dispatched[0].ScheduleID != "ailang-backlog" {
			t.Fatalf("expected only ailang-backlog dispatched on tick 1, got %+v", fake.dispatched)
		}
		recA, _ := a.d.schedules.Get("ailang-backlog")
		recB, _ := a.d.schedules.Get("docs-mission")
		if recA.ActiveEpisode == "" || recA.ActiveCloudExecution == "" {
			t.Fatalf("expected ailang-backlog active, got %+v", recA)
		}
		if recB.ActiveEpisode != "" {
			t.Fatalf("expected docs-mission blocked, not active: %+v", recB)
		}
		if recB.Blocked.Kind != "cloud_concurrency" || !strings.Contains(recB.Blocked.Detail, "job ailang-agent-executor-codex-go (1/1 active)") {
			t.Fatalf("docs-mission Blocked = %+v, want kind=cloud_concurrency detail containing 'job ailang-agent-executor-codex-go (1/1 active)'", recB.Blocked)
		}
		if recB.Paused || recB.Breaker.Paused || recB.Breaker.ConsecutiveFailures != 0 {
			t.Fatalf("job concurrency block must be non-punitive: paused=%v breaker=%+v", recB.Paused, recB.Breaker)
		}
		if got := a.d.activeCloudRunsForJob("ailang-multivac", "europe-west1", "ailang-agent-executor-codex-go"); got != 1 {
			t.Fatalf("activeCloudRunsForJob = %d, want 1", got)
		}

		// Complete ailang-backlog and run the next tick (30s later): docs-mission must now automatically launch!
		resA := &cloudrunner.EpisodeResult{
			Schema:        cloudrunner.ResultSchema,
			EpisodeID:     recA.ActiveEpisode,
			ExecutionName: recA.ActiveCloudExecution,
			ExitCode:      0,
			Outcome:       "ok",
			SummaryMD:     "Done",
		}
		if _, err := cloudrunner.SignResult(resA, hmacKey); err != nil {
			t.Fatal(err)
		}
		fake.mu.Lock()
		fake.pollStates[recA.ActiveCloudExecution] = cloudrunner.ExecutionStatus{
			Name:  recA.ActiveCloudExecution,
			State: cloudrunner.StateSucceeded,
		}
		fake.results[recA.ActiveCloudResultURI] = resA
		fake.mu.Unlock()

		a.d.runSchedulerTick(context.Background(), now.Add(30*time.Second))

		if len(fake.dispatched) != 2 || fake.dispatched[1].ScheduleID != "docs-mission" {
			t.Fatalf("expected docs-mission to launch once job slot freed, got %+v", fake.dispatched)
		}
		recB, _ = a.d.schedules.Get("docs-mission")
		if recB.ActiveEpisode == "" || recB.ActiveCloudExecution == "" {
			t.Fatalf("expected docs-mission active on tick 2, got %+v", recB)
		}
	})

	t.Run("distinct_presets_same_job_serialize_when_active_preset_sets_max_concurrent_1", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()

		// Preset A sets max_concurrent: 1 (no job_max_concurrent); Preset B sets max_concurrent: 4 (no job_max_concurrent).
		// Taking min cap across active + candidate must serialize B behind A!
		shaA := writeCloudPresetFileFull(t, a.d.presetsDir, "ailang-v1-cloud", "ailang-multivac", "europe-west1", "ailang-agent-executor-codex-go", 1, 0)
		shaB := writeCloudPresetFileFull(t, a.d.presetsDir, "docs-mission-cloud", "ailang-multivac", "europe-west1", "ailang-agent-executor-codex-go", 4, 0)
		seedStandingAllowanceWithID(t, a, "sa-0000000000000021", "ailang-v1-cloud", shaA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-0000000000000022", "docs-mission-cloud", shaB, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)

		specA := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "ailang-v1",
			Name:            "AILANG v1",
			Preset:          "ailang-v1-cloud",
			PresetSHA256:    shaA,
			Task:            "Work v1",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
		}
		if _, err := a.d.schedules.Upsert(specA, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}
		if err := a.d.schedules.RecordStartCloud(
			"ailang-v1",
			"sched-v1-active",
			"ailang-v1-cloud",
			"projects/ailang-multivac/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-v1",
			"gs://sunholo-world-episodes/episodes/sched-v1-active/result.json",
			now.Add(-5*time.Minute),
		); err != nil {
			t.Fatal(err)
		}

		specB := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "docs-mission",
			Name:            "Docs Mission",
			Preset:          "docs-mission-cloud",
			PresetSHA256:    shaB,
			Task:            "Update docs",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
			CircuitBreaker:  approval.CircuitBreakerPolicy{MaxConsecutiveFailures: 1},
		}
		if _, err := a.d.schedules.Upsert(specB, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}

		a.d.runSchedulerTick(context.Background(), now)

		if len(fake.dispatched) != 0 {
			t.Fatalf("expected 0 dispatches while job held by max_concurrent=1 preset, got %d", len(fake.dispatched))
		}
		recB, _ := a.d.schedules.Get("docs-mission")
		if recB.Blocked.Kind != "cloud_concurrency" || !strings.Contains(recB.Blocked.Detail, "job ailang-agent-executor-codex-go (1/1 active)") {
			t.Fatalf("unexpected Blocked state: %+v", recB.Blocked)
		}
	})

	t.Run("active_execution_path_counts_even_if_preset_changed_after_launch", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()

		// Preset A was later edited to point to a different job, but its active execution
		// path still targets ailang-agent-executor-codex-go.
		shaA := writeCloudPresetFileFull(t, a.d.presetsDir, "preset-edited-cloud", "ailang-multivac", "europe-west1", "some-other-job", 4, 4)
		shaB := writeCloudPresetFileFull(t, a.d.presetsDir, "docs-mission-cloud", "ailang-multivac", "europe-west1", "ailang-agent-executor-codex-go", 4, 1)
		seedStandingAllowanceWithID(t, a, "sa-0000000000000031", "preset-edited-cloud", shaA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-0000000000000032", "docs-mission-cloud", shaB, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)

		specA := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "edited-active",
			Name:            "Edited Active",
			Preset:          "preset-edited-cloud",
			PresetSHA256:    shaA,
			Task:            "Old work",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
		}
		if _, err := a.d.schedules.Upsert(specA, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}
		_ = a.d.schedules.RecordStartCloud(
			"edited-active",
			"sched-old-exec",
			"preset-edited-cloud",
			"projects/ailang-multivac/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-legacy",
			"gs://sunholo-world-episodes/episodes/sched-old-exec/result.json",
			now.Add(-5*time.Minute),
		)

		if got := a.d.activeCloudRunsForJob("ailang-multivac", "europe-west1", "ailang-agent-executor-codex-go"); got != 1 {
			t.Fatalf("activeCloudRunsForJob = %d, want 1", got)
		}

		specB := approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "docs-mission",
			Name:            "Docs Mission",
			Preset:          "docs-mission-cloud",
			PresetSHA256:    shaB,
			Task:            "Docs pass",
			TriggerKind:     approval.TriggerInterval,
			EverySeconds:    3600,
			AllowAutonomous: true,
		}
		if _, err := a.d.schedules.Upsert(specB, now.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}

		a.d.runSchedulerTick(context.Background(), now)

		if len(fake.dispatched) != 0 {
			t.Fatalf("expected 0 dispatches while execution path holds target job, got %d", len(fake.dispatched))
		}
		recB, _ := a.d.schedules.Get("docs-mission")
		if recB.Blocked.Kind != "cloud_concurrency" || !strings.Contains(recB.Blocked.Detail, "job ailang-agent-executor-codex-go (1/1 active)") {
			t.Fatalf("unexpected Blocked state: %+v", recB.Blocked)
		}
	})

	t.Run("distinct_jobs_run_concurrently", func(t *testing.T) {
		a, _, _ := setupEpisodeLaunchRig(t)
		now := time.Unix(a.d.approveNow(), 0).UTC()

		shaA := writeCloudPresetFileFull(t, a.d.presetsDir, "job-alpha-cloud", "ailang-multivac", "europe-west1", "ailang-agent-executor-codex-go", 1, 1)
		shaB := writeCloudPresetFileFull(t, a.d.presetsDir, "job-beta-cloud", "ailang-multivac", "europe-west1", "ailang-agent-executor-claude-go", 1, 1)
		seedStandingAllowanceWithID(t, a, "sa-0000000000000041", "job-alpha-cloud", shaA, 10, now.Unix()+86400)
		seedStandingAllowanceWithID(t, a, "sa-0000000000000042", "job-beta-cloud", shaB, 10, now.Unix()+86400)

		fake := newFakeCloudDispatcher()
		a.d.SetCloudRunner(fake)

		for _, item := range []struct {
			id, preset, sha string
		}{
			{"sched-alpha", "job-alpha-cloud", shaA},
			{"sched-beta", "job-beta-cloud", shaB},
		} {
			spec := approval.ScheduleSpec{
				Schema:          approval.ScheduleSchema,
				ID:              item.id,
				Name:            item.id,
				Preset:          item.preset,
				PresetSHA256:    item.sha,
				Task:            "Work on " + item.id,
				TriggerKind:     approval.TriggerInterval,
				EverySeconds:    3600,
				AllowAutonomous: true,
			}
			if _, err := a.d.schedules.Upsert(spec, now.Add(-2*time.Hour)); err != nil {
				t.Fatal(err)
			}
		}

		a.d.runSchedulerTick(context.Background(), now)

		if len(fake.dispatched) != 2 {
			t.Fatalf("expected both distinct jobs to dispatch concurrently, got %d dispatches", len(fake.dispatched))
		}
		if got := a.d.activeCloudRunsForJob("ailang-multivac", "europe-west1", "ailang-agent-executor-codex-go"); got != 1 {
			t.Fatalf("activeCloudRunsForJob(codex) = %d, want 1", got)
		}
		if got := a.d.activeCloudRunsForJob("ailang-multivac", "europe-west1", "ailang-agent-executor-claude-go"); got != 1 {
			t.Fatalf("activeCloudRunsForJob(claude) = %d, want 1", got)
		}
	})

	t.Run("presetRunnerSpec_accepts_job_max_concurrent_and_validates_bounds", func(t *testing.T) {
		good := []byte(`{"runner":{"kind":"cloud_run","project":"ailang-multivac","region":"europe-west1","job":"exec-1","gcs_bucket":"my-bucket","max_concurrent":4,"job_max_concurrent":1}}`)
		spec, err := presetRunnerSpec(good)
		if err != nil || spec == nil || spec.JobMaxConcurrent != 1 {
			t.Fatalf("presetRunnerSpec(good) = (%+v, %v), want JobMaxConcurrent=1", spec, err)
		}

		bad := []byte(`{"runner":{"kind":"cloud_run","project":"ailang-multivac","region":"europe-west1","job":"exec-1","gcs_bucket":"my-bucket","job_max_concurrent":17}}`)
		if _, err := presetRunnerSpec(bad); err == nil {
			t.Fatal("presetRunnerSpec accepted job_max_concurrent=17")
		}
	})
}

func TestCloudRunnerFetchesMissingBaseBeforeUnbundle(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)
	now := time.Unix(a.d.approveNow(), 0).UTC()
	hmacKey := []byte("0123456789abcdef0123456789abcdef")
	a.d.SetCloudHMACKey(hmacKey)

	_, localRepoDir, remoteCloneDir, initialBaseSHA := setupLocalCloudGitRepos(t)

	// Advance origin/dev via remoteCloneDir so localRepoDir lacks the new base commit
	// (reproducing a Cloud Run clone seeing commits pushed after Studio's last fetch).
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	runRemoteGit := func(args ...string) string {
		full := append([]string{"-C", remoteCloneDir, "-c", "user.name=Upstream", "-c", "user.email=upstream@invalid"}, args...)
		out, err := worktree.Output(ctx, "git", full)
		if err != nil {
			t.Fatalf("remote git %v: %v", args, err)
		}
		return strings.TrimSpace(out)
	}
	writeFile(t, filepath.Join(remoteCloneDir, "docs", "upstream.md"), "# Upstream\nnew commit on origin/dev\n")
	runRemoteGit("add", "-A")
	runRemoteGit("commit", "-m", "upstream advance on dev")
	runRemoteGit("push", "origin", "dev")
	newerBaseSHA := runRemoteGit("rev-parse", "HEAD")
	if newerBaseSHA == initialBaseSHA {
		t.Fatal("expected newerBaseSHA to differ from initialBaseSHA")
	}
	if _, err := worktree.Output(ctx, "git", []string{"-C", localRepoDir, "cat-file", "-e", newerBaseSHA + "^{commit}"}); err == nil {
		t.Fatalf("expected localRepoDir to lack %s before settlement", newerBaseSHA)
	}

	cloudSHA := writeCloudPresetFileWithRepo(t, a.d.presetsDir, "docs-cloud", localRepoDir, "ailang-agent-executor-codex-go", 4)
	seedStandingAllowance(t, a, "docs-cloud", cloudSHA, 10, now.Unix()+86400)

	fake := newFakeCloudDispatcher()
	a.d.SetCloudRunner(fake)

	var deliveredSHA string
	a.d.cloudDeliverFunc = func(_ context.Context, _ schedule.ScheduleRecord, _, _, _, _, headSHA string, _ cloudrunner.UnbundleInfo, _ time.Time) (schedulerDeliveryResult, error) {
		deliveredSHA = headSHA
		return schedulerDeliveryResult{
			CommitSHA: headSHA,
			Status:    "auto_merge_armed",
			PRNumber:  3128,
			PRURL:     "https://github.com/sunholo-data/ailang/pull/3128",
			Note:      "auto-merge armed on PR #3128",
		}, nil
	}

	spec := approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "docs-mission",
		Name:            "Docs Mission",
		Preset:          "docs-cloud",
		PresetSHA256:    cloudSHA,
		Task:            "Update docs/guide.md",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    3600,
		AllowAutonomous: true,
		DeliveryMode:    approval.DeliveryModeAutoMergeOnGreen,
		DeliveryGuardrails: approval.DeliveryGuardrails{
			AllowedPaths:    []string{"docs/**"},
			MaxFiles:        5,
			MaxChangedLines: 100,
		},
	}
	if _, err := a.d.schedules.Upsert(spec, now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}

	// Tick 1: dispatch cloud execution.
	a.d.runSchedulerTick(context.Background(), now)
	rec, _ := a.d.schedules.Get("docs-mission")
	epID := rec.ActiveEpisode
	execName := rec.ActiveCloudExecution
	resURI := rec.ActiveCloudResultURI
	targetBranch := "world/" + epID

	// Build bundle rooted at newerBaseSHA (absent in localRepoDir until fetched).
	info, bundleBytes := makeTestCloudBundle(t, remoteCloneDir, newerBaseSHA, targetBranch, map[string]string{
		"docs/guide.md": "# Guide\ninitial\nupdated off newer base\n",
	})
	bundleURI := "gs://sunholo-world-episodes/world-episodes/" + epID + "/diff.bundle"
	res := &cloudrunner.EpisodeResult{
		Schema:        cloudrunner.ResultSchema,
		EpisodeID:     epID,
		ExecutionName: execName,
		StartedAt:     "2026-12-29T10:00:00Z",
		FinishedAt:    "2026-12-29T10:05:00Z",
		ExitCode:      0,
		Outcome:       "ok",
		BaseSHA:       info.BaseSHA,
		HeadSHA:       info.HeadSHA,
		BundleURI:     bundleURI,
		BundleSHA256:  info.BundleSHA256,
		ChangedFiles:  info.ChangedFiles,
		DiffLines:     info.DiffLines,
		SummaryMD:     "Updated guide off newer base",
	}
	if _, err := cloudrunner.SignResult(res, hmacKey); err != nil {
		t.Fatal(err)
	}
	fake.mu.Lock()
	fake.pollStates[execName] = cloudrunner.ExecutionStatus{Name: execName, State: cloudrunner.StateSucceeded}
	fake.results[resURI] = res
	fake.objects[bundleURI] = bundleBytes
	fake.mu.Unlock()

	// Tick 2: settlement must fetch newerBaseSHA from origin, unbundle cleanly, and deliver.
	a.d.runSchedulerTick(context.Background(), now.Add(5*time.Minute))

	if deliveredSHA != info.HeadSHA {
		recAfter, _ := a.d.schedules.Get("docs-mission")
		t.Fatalf("expected delivery of %s, got %q (rec=%+v)", info.HeadSHA, deliveredSHA, recAfter)
	}
	localHead, err := worktree.Output(ctx, "git", []string{"-C", localRepoDir, "rev-parse", "HEAD"})
	if err != nil {
		t.Fatalf("rev-parse local HEAD: %v", err)
	}
	if strings.TrimSpace(localHead) != initialBaseSHA {
		t.Fatalf("local HEAD mutated during base fetch/unbundle: got %s, want %s", strings.TrimSpace(localHead), initialBaseSHA)
	}
}

func TestCloudDeliveryZeroCommitsAheadSettlesNoChanges(t *testing.T) {
	ctx := context.Background()
	localRepoDir := initTestGitRepoWithOriginForDelivery(t)
	baseSHA, err := worktree.Output(ctx, "git", []string{"-C", localRepoDir, "rev-parse", "HEAD"})
	if err != nil {
		t.Fatalf("rev-parse HEAD: %v", err)
	}
	baseSHA = strings.TrimSpace(baseSHA)

	// Point origin/main at the exact same commit so headSHA has 0 commits ahead.
	ahead, ok := cloudCommitsAheadOfBase(ctx, localRepoDir, "main", baseSHA)
	if !ok || ahead != 0 {
		t.Fatalf("cloudCommitsAheadOfBase(same SHA) = (%d, %v), want (0, true)", ahead, ok)
	}

	var d Daemon
	rec := schedule.ScheduleRecord{
		Spec: approval.ScheduleSpec{
			ID:           "noop-mission",
			Name:         "No-op Mission",
			DeliveryMode: approval.DeliveryModeAutoMergeOnGreen,
		},
	}
	res, err := d.defaultCloudDeliver(ctx, rec, "ep-noop", localRepoDir, "main", "world/ep-noop", baseSHA, cloudrunner.UnbundleInfo{}, time.Now().UTC())
	if err != nil {
		t.Fatalf("defaultCloudDeliver(0 commits ahead) error: %v", err)
	}
	if res.Status != "no_changes" || res.CommitSHA != baseSHA || res.PRNumber != 0 {
		t.Fatalf("defaultCloudDeliver(0 commits ahead) = %+v, want Status=no_changes CommitSHA=%s PRNumber=0", res, baseSHA)
	}
}
