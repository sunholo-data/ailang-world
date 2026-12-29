package cloudrunner

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testCloudRunnerSpec() RunnerSpec {
	return RunnerSpec{
		Kind:          RunnerKindCloudRun,
		Project:       "sunholo-world-dev",
		Region:        "europe-west1",
		Job:           "ailang-agent-executor-codex-go",
		GCSBucket:     "sunholo-world-episodes",
		TimeoutS:      3600,
		MaxConcurrent: 4,
	}
}

func TestRunnerSpecValidation(t *testing.T) {
	var nilSpec *RunnerSpec
	if err := nilSpec.Validate(); err != nil {
		t.Fatalf("nil spec rejected: %v", err)
	}
	if nilSpec.NormalizedKind() != RunnerKindLocal || nilSpec.IsCloudRun() {
		t.Fatalf("nil spec kind mismatch")
	}

	validCases := []struct {
		name string
		spec RunnerSpec
	}{
		{"empty_kind_local", RunnerSpec{}},
		{"explicit_local", RunnerSpec{Kind: RunnerKindLocal}},
		{"cloud_run_defaults", RunnerSpec{
			Kind:      RunnerKindCloudRun,
			Project:   "sunholo-world-dev",
			Region:    "europe-west1",
			Job:       "ailang-agent-executor-codex-go",
			GCSBucket: "sunholo-world-episodes",
		}},
		{"cloud_run_max_bounds", RunnerSpec{
			Kind:             RunnerKindCloudRun,
			Project:          "my-proj-123",
			Region:           "us-central1",
			Job:              "exec-job-1",
			GCSBucket:        "bucket.with_valid-chars1",
			TimeoutS:         MaxTimeoutS,
			MaxConcurrent:    MaxMaxConcurrent,
			JobMaxConcurrent: MaxMaxConcurrent,
			VCPU:             MaxVCPU,
			MemoryGiB:        MaxMemoryGiB,
			ContainerArgs:    []string{"episode", "run-remote", "--work-dir", "/tmp/work"},
		}},
		{"cloud_run_job_max_concurrent_one", RunnerSpec{
			Kind:             RunnerKindCloudRun,
			Project:          "ailang-multivac",
			Region:           "europe-west1",
			Job:              "ailang-agent-executor-codex-go",
			GCSBucket:        "sunholo-world-episodes",
			MaxConcurrent:    4,
			JobMaxConcurrent: 1,
		}},
	}
	for _, tc := range validCases {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			if err := tc.spec.Validate(); err != nil {
				t.Fatalf("expected valid, got error: %v", err)
			}
		})
	}

	def := RunnerSpec{
		Kind:      RunnerKindCloudRun,
		Project:   "sunholo-world-dev",
		Region:    "europe-west1",
		Job:       "exec-job",
		GCSBucket: "my-bucket",
	}
	if def.EffectiveTimeoutS() != DefaultTimeoutS || def.EffectiveMaxConcurrent() != DefaultMaxConcurrent || def.EffectiveJobMaxConcurrent() != DefaultMaxConcurrent {
		t.Fatalf("unexpected defaults: timeout=%d max_concurrent=%d job_max_concurrent=%d", def.EffectiveTimeoutS(), def.EffectiveMaxConcurrent(), def.EffectiveJobMaxConcurrent())
	}
	if def.JobKey() != "sunholo-world-dev/europe-west1/exec-job" {
		t.Fatalf("JobKey() = %q", def.JobKey())
	}
	withJobCap := def
	withJobCap.MaxConcurrent = 4
	withJobCap.JobMaxConcurrent = 1
	if withJobCap.EffectiveJobMaxConcurrent() != 1 {
		t.Fatalf("EffectiveJobMaxConcurrent() = %d, want 1", withJobCap.EffectiveJobMaxConcurrent())
	}
	// Omitted job_max_concurrent must not be emitted in JSON (preserves preset SHA-256).
	marshaled, err := json.Marshal(def)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if strings.Contains(string(marshaled), "job_max_concurrent") {
		t.Fatalf("expected job_max_concurrent omitted when 0, got %s", string(marshaled))
	}
	p, r, j, ok := ParseExecutionJobKey("projects/ailang-multivac/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-99")
	if !ok || JobKey(p, r, j) != "ailang-multivac/europe-west1/ailang-agent-executor-codex-go" {
		t.Fatalf("ParseExecutionJobKey = (%q, %q, %q, %v)", p, r, j, ok)
	}
	if _, _, _, ok := ParseExecutionJobKey("not-a-valid-exec"); ok {
		t.Fatal("ParseExecutionJobKey accepted malformed execution name")
	}
	if def.EffectiveVCPU() != DefaultVCPU || def.EffectiveMemoryGiB() != DefaultMemoryGiB {
		t.Fatalf("unexpected compute defaults: vcpu=%d memory_gib=%d", def.EffectiveVCPU(), def.EffectiveMemoryGiB())
	}
	if nilSpec.EffectiveVCPU() != DefaultVCPU || nilSpec.EffectiveMemoryGiB() != DefaultMemoryGiB {
		t.Fatalf("unexpected nil compute defaults: vcpu=%d memory_gib=%d", nilSpec.EffectiveVCPU(), nilSpec.EffectiveMemoryGiB())
	}
	custom := def
	custom.VCPU = 4
	custom.MemoryGiB = 16
	if custom.EffectiveVCPU() != 4 || custom.EffectiveMemoryGiB() != 16 {
		t.Fatalf("unexpected custom compute values: vcpu=%d memory_gib=%d", custom.EffectiveVCPU(), custom.EffectiveMemoryGiB())
	}
	rawDef, err := json.Marshal(def)
	if err != nil {
		t.Fatalf("marshal default spec: %v", err)
	}
	if strings.Contains(string(rawDef), `"vcpu"`) || strings.Contains(string(rawDef), `"memory_gib"`) {
		t.Fatalf("zero vcpu/memory_gib must be omitted from JSON to preserve preset_sha256: %s", string(rawDef))
	}

	invalidCases := []struct {
		name string
		spec RunnerSpec
	}{
		{"local_with_project", RunnerSpec{Kind: RunnerKindLocal, Project: "sunholo-world-dev"}},
		{"local_with_timeout", RunnerSpec{Kind: "", TimeoutS: 60}},
		{"local_with_job_max_concurrent", RunnerSpec{Kind: RunnerKindLocal, JobMaxConcurrent: 1}},
		{"unknown_kind", RunnerSpec{Kind: "k8s"}},
		{"missing_project", RunnerSpec{Kind: RunnerKindCloudRun, Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket"}},
		{"flag_like_project", RunnerSpec{Kind: RunnerKindCloudRun, Project: "-evil-proj", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket"}},
		{"traversal_project", RunnerSpec{Kind: RunnerKindCloudRun, Project: "proj/../other", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket"}},
		{"whitespace_region", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1 ", Job: "job1", GCSBucket: "my-bucket"}},
		{"bad_region", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "global", Job: "job1", GCSBucket: "my-bucket"}},
		{"flag_like_job", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "-bad-job", GCSBucket: "my-bucket"}},
		{"uppercase_job", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "BadJob", GCSBucket: "my-bucket"}},
		{"dotdot_bucket", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "bad..bucket"}},
		{"slash_bucket", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "bad/bucket"}},
		{"negative_timeout", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket", TimeoutS: -1}},
		{"over_max_timeout", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket", TimeoutS: MaxTimeoutS + 1}},
		{"negative_concurrent", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket", MaxConcurrent: -1}},
		{"over_max_concurrent", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket", MaxConcurrent: MaxMaxConcurrent + 1}},
		{"negative_job_max_concurrent", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket", JobMaxConcurrent: -1}},
		{"over_max_job_max_concurrent", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket", JobMaxConcurrent: MaxMaxConcurrent + 1}},
		{"local_with_container_args", RunnerSpec{Kind: RunnerKindLocal, ContainerArgs: []string{"--flag"}}},
		{"local_with_vcpu", RunnerSpec{Kind: RunnerKindLocal, VCPU: 2}},
		{"local_with_memory_gib", RunnerSpec{Kind: "", MemoryGiB: 8}},
		{"negative_vcpu", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket", VCPU: -1}},
		{"over_max_vcpu", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket", VCPU: MaxVCPU + 1}},
		{"negative_memory_gib", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket", MemoryGiB: -1}},
		{"over_max_memory_gib", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket", MemoryGiB: MaxMemoryGiB + 1}},
		{"too_many_container_args", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket", ContainerArgs: make([]string, MaxContainerArgs+1)}},
		{"newline_in_container_args", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket", ContainerArgs: []string{"ok", "bad\narg"}}},
		{"nul_in_container_args", RunnerSpec{Kind: RunnerKindCloudRun, Project: "sunholo-world-dev", Region: "europe-west1", Job: "job1", GCSBucket: "my-bucket", ContainerArgs: []string{"bad\x00arg"}}},
	}
	for _, tc := range invalidCases {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			if err := tc.spec.Validate(); err == nil {
				t.Fatalf("expected error for %+v, got nil", tc.spec)
			}
		})
	}
}

func TestHMACSignVerifyAndTamperRejection(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	req := EpisodeRequest{
		Schema:       RequestSchema,
		EpisodeID:    "sched-20261229t100000z-abcd1234",
		ScheduleID:   "ailang-backlog",
		PresetName:   "ailang-cloud",
		PresetSHA256: strings.Repeat("a", 64),
		RepoURL:      "https://github.com/sunholo-data/ailang.git",
		BaseBranch:   "dev",
		BaseSHA:      strings.Repeat("b", 40),
		TargetBranch: "world/sched-20261229t100000z-abcd1234",
		Agent:        "codex",
		Model:        "gpt-5.4",
		TaskMD:       "Fix backlog item",
		Grants:       []RequestGrant{{Set: "se-tools", Budget: 50}},
		DeadlineUnix: 1800000000,
		ResultURI:    "gs://sunholo-world-episodes/episodes/sched-20261229t100000z-abcd1234/result.json",
	}

	sig1, err := SignRequest(&req, key)
	if err != nil {
		t.Fatalf("SignRequest: %v", err)
	}
	if !IsValidHex64(sig1) || req.RequestHMACSHA256 != sig1 {
		t.Fatalf("unexpected signature %q", sig1)
	}
	// Signing again must be deterministic even with existing signature populated.
	sig2, err := SignRequest(&req, key)
	if err != nil || sig2 != sig1 {
		t.Fatalf("non-deterministic SignRequest: %q vs %q (err=%v)", sig1, sig2, err)
	}
	if err := VerifyRequest(&req, key); err != nil {
		t.Fatalf("VerifyRequest failed on valid request: %v", err)
	}
	if err := VerifyRequest(&req, []byte("wrong-key")); err == nil {
		t.Fatal("VerifyRequest accepted wrong key")
	}

	tampered := req
	tampered.TaskMD = "Malicious prompt injection"
	if err := VerifyRequest(&tampered, key); err == nil {
		t.Fatal("VerifyRequest accepted tampered task_md")
	}

	res := EpisodeResult{
		Schema:        ResultSchema,
		EpisodeID:     req.EpisodeID,
		ExecutionName: "projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-1",
		StartedAt:     "2026-12-29T10:00:00Z",
		FinishedAt:    "2026-12-29T10:05:00Z",
		ExitCode:      0,
		Outcome:       "ok",
		BaseSHA:       strings.Repeat("b", 40),
		HeadSHA:       strings.Repeat("c", 40),
		BundleURI:     "gs://sunholo-world-episodes/episodes/sched-20261229t100000z-abcd1234/changes.bundle",
		BundleSHA256:  strings.Repeat("d", 64),
		ChangedFiles:  []string{"internal/foo.go"},
		DiffLines:     42,
		SummaryMD:     "Implemented fix",
	}
	if _, err := SignResult(&res, key); err != nil {
		t.Fatalf("SignResult: %v", err)
	}
	if err := VerifyResult(&res, key); err != nil {
		t.Fatalf("VerifyResult failed on valid result: %v", err)
	}
	tamperedRes := res
	tamperedRes.DiffLines = 43
	if err := VerifyResult(&tamperedRes, key); err == nil {
		t.Fatal("VerifyResult accepted tampered diff_lines")
	}
}

func TestGCSObjectURIHelpers(t *testing.T) {
	ep := "sched-20261229t100000z-abcd1234"
	reqPath, err := RequestObjectPath(ep)
	if err != nil || reqPath != "episodes/"+ep+"/request.json" {
		t.Fatalf("RequestObjectPath = %q, %v", reqPath, err)
	}
	resPath, err := ResultObjectPath(ep)
	if err != nil || resPath != "episodes/"+ep+"/result.json" {
		t.Fatalf("ResultObjectPath = %q, %v", resPath, err)
	}
	bundlePath, err := BundleObjectPath(ep)
	if err != nil || bundlePath != "episodes/"+ep+"/changes.bundle" {
		t.Fatalf("BundleObjectPath = %q, %v", bundlePath, err)
	}
	uri, err := GCSURI("my-bucket", resPath)
	if err != nil || uri != "gs://my-bucket/"+resPath {
		t.Fatalf("GCSURI = %q, %v", uri, err)
	}
	b, o, err := ParseGCSURI(uri)
	if err != nil || b != "my-bucket" || o != resPath {
		t.Fatalf("ParseGCSURI = (%q, %q, %v)", b, o, err)
	}

	for _, badEp := range []string{"", "../etc/passwd", "-leading-dash", "a/b", "ep with space"} {
		if _, err := RequestObjectPath(badEp); err == nil {
			t.Errorf("RequestObjectPath accepted unsafe episode %q", badEp)
		}
	}
	for _, badURI := range []string{"https://storage.googleapis.com/b/o", "gs://bucket", "gs://bucket/../secret", "gs://bad..bucket/a/b"} {
		if _, _, err := ParseGCSURI(badURI); err == nil {
			t.Errorf("ParseGCSURI accepted unsafe URI %q", badURI)
		}
	}
}

func TestGCPClientDispatchPollAndFetchResult(t *testing.T) {
	spec := testCloudRunnerSpec()
	key := []byte("test-signing-key-32-bytes-long!!")
	epID := "sched-20261229t101010z-1234abcd"
	execName := "projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-abc12"

	var (
		uploadedReqBody []byte
		runPayloadGot   runJobRequest
		pollState       = "running"
		storedResult    []byte
		resultNotFound  bool
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token-123" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/upload/storage/v1/b/sunholo-world-episodes/o":
			if r.URL.Query().Get("uploadType") != "media" {
				http.Error(w, "bad uploadType", http.StatusBadRequest)
				return
			}
			if r.URL.Query().Get("name") != "episodes/"+epID+"/request.json" {
				http.Error(w, "bad object name: "+r.URL.Query().Get("name"), http.StatusBadRequest)
				return
			}
			uploadedReqBody, _ = io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"name":"episodes/` + epID + `/request.json"}`))

		case r.Method == http.MethodPost && r.URL.Path == "/v2/projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go:run":
			raw, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(raw, &runPayloadGot); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"name":"projects/sunholo-world-dev/locations/europe-west1/operations/op-1","metadata":{"name":"` + execName + `"}}`))

		case r.Method == http.MethodGet && r.URL.Path == "/v2/"+execName:
			w.Header().Set("Content-Type", "application/json")
			switch pollState {
			case "running":
				_, _ = w.Write([]byte(`{"name":"` + execName + `","startTime":"2026-12-29T10:10:11Z","runningCount":1,"conditions":[{"type":"Completed","state":"CONDITION_RECONCILING"}]}`))
			case "succeeded":
				_, _ = w.Write([]byte(`{"name":"` + execName + `","startTime":"2026-12-29T10:10:11Z","completionTime":"2026-12-29T10:15:00Z","succeededCount":1,"conditions":[{"type":"Completed","state":"CONDITION_SUCCEEDED"}]}`))
			case "failed":
				_, _ = w.Write([]byte(`{"name":"` + execName + `","startTime":"2026-12-29T10:10:11Z","completionTime":"2026-12-29T10:15:00Z","failedCount":1,"conditions":[{"type":"Completed","state":"CONDITION_FAILED","message":"container exited with status 1"}]}`))
			case "cancelled":
				_, _ = w.Write([]byte(`{"name":"` + execName + `","startTime":"2026-12-29T10:10:11Z","completionTime":"2026-12-29T10:15:00Z","cancelledCount":1,"conditions":[{"type":"Completed","state":"CONDITION_FAILED","reason":"EXECUTION_CANCELLED","message":"cancelled by operator"}]}`))
			}

		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/storage/v1/b/sunholo-world-episodes/o/"):
			if r.URL.Query().Get("alt") != "media" {
				http.Error(w, "missing alt=media", http.StatusBadRequest)
				return
			}
			if resultNotFound {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(storedResult)

		default:
			http.Error(w, "unexpected route: "+r.Method+" "+r.URL.String(), http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := &GCPClient{
		HTTPClient:  srv.Client(),
		TokenSource: TokenFunc(func(context.Context) (string, error) { return "test-token-123", nil }),
		APIBase:     srv.URL,
		GCSBase:     srv.URL,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resURI := "gs://sunholo-world-episodes/episodes/" + epID + "/result.json"
	req := EpisodeRequest{
		Schema:       RequestSchema,
		EpisodeID:    epID,
		ScheduleID:   "ailang-backlog",
		PresetName:   "ailang-cloud",
		PresetSHA256: strings.Repeat("a", 64),
		RepoURL:      "https://github.com/sunholo-data/ailang.git",
		BaseBranch:   "dev",
		TargetBranch: "world/" + epID,
		Agent:        "codex",
		TaskMD:       "Work on backlog",
		DeadlineUnix: 1800000000,
		ResultURI:    resURI,
	}
	if _, err := SignRequest(&req, key); err != nil {
		t.Fatalf("SignRequest: %v", err)
	}

	ref, err := client.Dispatch(ctx, spec, req)
	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if ref.Name != execName || ref.ResultURI != resURI || ref.RequestURI != "gs://sunholo-world-episodes/episodes/"+epID+"/request.json" {
		t.Fatalf("unexpected ExecutionRef: %+v", ref)
	}

	// Verify uploaded request.json verifies cleanly.
	var uploaded EpisodeRequest
	if err := json.Unmarshal(uploadedReqBody, &uploaded); err != nil {
		t.Fatalf("unmarshal uploaded request: %v", err)
	}
	if err := VerifyRequest(&uploaded, key); err != nil {
		t.Fatalf("uploaded request HMAC failed: %v", err)
	}

	// Verify Cloud Run :run container env overrides & timeout.
	if runPayloadGot.Overrides.Timeout != "3600s" || len(runPayloadGot.Overrides.ContainerOverrides) != 1 {
		t.Fatalf("unexpected Cloud Run overrides: %+v", runPayloadGot)
	}
	gotEnv := map[string]string{}
	for _, ev := range runPayloadGot.Overrides.ContainerOverrides[0].Env {
		gotEnv[ev.Name] = ev.Value
	}
	if gotEnv["WORLD_EPISODE_URI"] != ref.RequestURI || gotEnv["WORLD_EPISODE_ID"] != epID {
		t.Fatalf("unexpected container env overrides: %+v", gotEnv)
	}

	// Poll: running -> succeeded -> failed -> cancelled
	for _, want := range []string{StateRunning, StateSucceeded, StateFailed, StateCancelled} {
		pollState = want
		st, err := client.Poll(ctx, spec, execName)
		if err != nil {
			t.Fatalf("Poll(%s): %v", want, err)
		}
		if st.State != want {
			t.Fatalf("Poll(%s).State = %q, want %q", want, st.State, want)
		}
		if want == StateFailed && !strings.Contains(st.ExitReason, "status 1") {
			t.Fatalf("failed Poll missing exit reason: %+v", st)
		}
	}

	// FetchResult: 404 returns ErrResultNotFound
	resultNotFound = true
	if _, err := client.FetchResult(ctx, spec, resURI); !errors.Is(err, ErrResultNotFound) {
		t.Fatalf("expected ErrResultNotFound, got %v", err)
	}
	resultNotFound = false

	// FetchResult: valid signed result.json
	epRes := EpisodeResult{
		Schema:        ResultSchema,
		EpisodeID:     epID,
		ExecutionName: execName,
		StartedAt:     "2026-12-29T10:10:11Z",
		FinishedAt:    "2026-12-29T10:15:00Z",
		ExitCode:      0,
		Outcome:       "ok",
		ChangedFiles:  []string{"a.go", "b.go"},
		DiffLines:     25,
		SummaryMD:     "All tests pass",
	}
	if _, err := SignResult(&epRes, key); err != nil {
		t.Fatalf("SignResult: %v", err)
	}
	storedResult, _ = json.Marshal(epRes)

	gotRes, err := client.FetchResult(ctx, spec, resURI)
	if err != nil {
		t.Fatalf("FetchResult: %v", err)
	}
	if gotRes.EpisodeID != epID || gotRes.DiffLines != 25 || gotRes.SummaryMD != "All tests pass" {
		t.Fatalf("unexpected EpisodeResult: %+v", gotRes)
	}
	if err := VerifyResult(gotRes, key); err != nil {
		t.Fatalf("VerifyResult on fetched result: %v", err)
	}

	// FetchResult: rejects cross-bucket URI
	if _, err := client.FetchResult(ctx, spec, "gs://other-bucket/episodes/"+epID+"/result.json"); err == nil {
		t.Fatal("FetchResult allowed cross-bucket URI")
	}

	// FetchResult: rejects unknown JSON fields
	storedResult = []byte(`{"schema":"world/cloud-episode-result/v1","episode_id":"` + epID + `","surprise":true}`)
	if _, err := client.FetchResult(ctx, spec, resURI); err == nil {
		t.Fatal("FetchResult accepted unknown JSON field")
	}

	// FetchResult: enforces 4 MiB size cap
	storedResult = make([]byte, MaxResultBytes+10)
	for i := range storedResult {
		storedResult[i] = 'a'
	}
	if _, err := client.FetchResult(ctx, spec, resURI); !errors.Is(err, ErrResultTooLarge) {
		t.Fatalf("expected ErrResultTooLarge, got %v", err)
	}
}

func TestDefaultTokenSourceEnvOverride(t *testing.T) {
	t.Setenv(gcpAccessTokenEnvName, "  injected-gcp-token  ")
	ts := newDefaultTokenSource()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	tok, err := ts.Token(ctx)
	if err != nil || tok != "injected-gcp-token" {
		t.Fatalf("Token() = (%q, %v), want (%q, nil)", tok, err, "injected-gcp-token")
	}
}

func TestGCPClientErrorHandling(t *testing.T) {
	spec := testCloudRunnerSpec()
	epID := "sched-20261229t101010z-deadbeef"
	execName := "projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-err"

	var failMode string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/upload/"):
			if failMode == "gcs_403" {
				http.Error(w, "permission denied", http.StatusForbidden)
				return
			}
			_, _ = w.Write([]byte(`{"name":"ok"}`))
		case strings.HasSuffix(r.URL.Path, ":run"):
			if failMode == "run_500" {
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
			if failMode == "run_bad_exec" {
				_, _ = w.Write([]byte(`{"name":"op-1","metadata":{"name":"projects/other-proj/locations/europe-west1/jobs/other/executions/e1"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"name":"op-1","metadata":{"name":"` + execName + `"}}`))
		case strings.HasPrefix(r.URL.Path, "/v2/"):
			http.Error(w, "not found", http.StatusNotFound)
		default:
			http.Error(w, "server error", http.StatusBadGateway)
		}
	}))
	defer srv.Close()

	client := &GCPClient{
		HTTPClient:  srv.Client(),
		TokenSource: TokenFunc(func(context.Context) (string, error) { return "tok", nil }),
		APIBase:     srv.URL,
		GCSBase:     srv.URL,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := EpisodeRequest{Schema: RequestSchema, EpisodeID: epID, Agent: "codex", TaskMD: "test"}

	failMode = "gcs_403"
	if _, err := client.Dispatch(ctx, spec, req); err == nil || !strings.Contains(err.Error(), "HTTP 403") {
		t.Fatalf("expected GCS 403 error, got %v", err)
	}

	failMode = "run_500"
	if _, err := client.Dispatch(ctx, spec, req); err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Fatalf("expected Cloud Run 500 error, got %v", err)
	}

	failMode = "run_bad_exec"
	if _, err := client.Dispatch(ctx, spec, req); err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("expected mismatched execution name error, got %v", err)
	}

	if _, err := client.Poll(ctx, spec, "projects/wrong-proj/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/e1"); err == nil {
		t.Fatal("Poll accepted mismatched project execution name")
	}
	if _, err := client.Poll(ctx, spec, execName); err == nil || !strings.Contains(err.Error(), "HTTP 404") {
		t.Fatalf("expected Poll 404 error, got %v", err)
	}
	if _, err := client.FetchResult(ctx, spec, "gs://sunholo-world-episodes/episodes/"+epID+"/result.json"); err == nil || !strings.Contains(err.Error(), "HTTP 502") {
		t.Fatalf("expected FetchResult 502 error, got %v", err)
	}

	noTokClient := &GCPClient{
		HTTPClient:  srv.Client(),
		TokenSource: TokenFunc(func(context.Context) (string, error) { return "", errors.New("no credentials") }),
		APIBase:     srv.URL,
		GCSBase:     srv.URL,
	}
	if _, err := noTokClient.Dispatch(ctx, spec, req); err == nil || !strings.Contains(err.Error(), "no credentials") {
		t.Fatalf("expected token error, got %v", err)
	}
}

func TestGCPClientFetchUploadObjectAndContainerArgs(t *testing.T) {
	spec := testCloudRunnerSpec()
	spec.ContainerArgs = []string{"episode", "run-remote"}
	epID := "sched-20261229t111111z-cafebabe"
	execName := "projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-args"

	var (
		gotRunPayload runJobRequest
		storedObjects = map[string][]byte{}
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-tok" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/upload/storage/v1/b/sunholo-world-episodes/o":
			name := r.URL.Query().Get("name")
			raw, _ := io.ReadAll(r.Body)
			storedObjects[name] = raw
			_, _ = w.Write([]byte(`{"name":"` + name + `"}`))
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/storage/v1/b/sunholo-world-episodes/o/"):
			name := strings.TrimPrefix(r.URL.Path, "/storage/v1/b/sunholo-world-episodes/o/")
			data, ok := storedObjects[name]
			if !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			_, _ = w.Write(data)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, ":run"):
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &gotRunPayload)
			_, _ = w.Write([]byte(`{"name":"op-args","metadata":{"name":"` + execName + `"}}`))
		default:
			http.Error(w, "not found", http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := &GCPClient{
		HTTPClient:  srv.Client(),
		TokenSource: TokenFunc(func(context.Context) (string, error) { return "test-tok", nil }),
		APIBase:     srv.URL,
		GCSBase:     srv.URL,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Dispatch forwards ContainerArgs alongside WORLD_EPISODE_URI and WORLD_EPISODE_ID.
	req := EpisodeRequest{Schema: RequestSchema, EpisodeID: epID, Agent: "codex", TaskMD: "run"}
	if _, err := client.Dispatch(ctx, spec, req); err != nil {
		t.Fatalf("Dispatch with ContainerArgs: %v", err)
	}
	co := gotRunPayload.Overrides.ContainerOverrides[0]
	if strings.Join(co.Args, " ") != "episode run-remote" {
		t.Fatalf("containerOverrides[0].args = %v, want [episode run-remote]", co.Args)
	}
	if len(co.Env) != 2 {
		t.Fatalf("containerOverrides[0].env len = %d, want 2", len(co.Env))
	}

	// UploadObject and FetchObject round-trip.
	payload := []byte("fake git bundle payload")
	uri, err := client.UploadObject(ctx, spec, "episodes/"+epID+"/diff.bundle", "application/octet-stream", payload)
	if err != nil {
		t.Fatalf("UploadObject: %v", err)
	}
	if uri != "gs://sunholo-world-episodes/episodes/"+epID+"/diff.bundle" {
		t.Fatalf("UploadObject URI = %q", uri)
	}
	got, err := client.FetchObject(ctx, spec, uri, 1024)
	if err != nil {
		t.Fatalf("FetchObject: %v", err)
	}
	if string(got) != string(payload) {
		t.Fatalf("FetchObject = %q, want %q", string(got), string(payload))
	}

	// FetchObject enforces maxBytes cap and same-bucket confinement.
	if _, err := client.FetchObject(ctx, spec, uri, 4); !errors.Is(err, ErrObjectTooLarge) {
		t.Fatalf("expected ErrObjectTooLarge, got %v", err)
	}
	if _, err := client.FetchObject(ctx, spec, "gs://evil-bucket/episodes/"+epID+"/diff.bundle", 1024); err == nil {
		t.Fatal("FetchObject allowed cross-bucket URI")
	}
	if _, err := client.FetchObject(ctx, spec, "gs://sunholo-world-episodes/episodes/"+epID+"/missing.bundle", 1024); !errors.Is(err, ErrObjectNotFound) {
		t.Fatalf("expected ErrObjectNotFound, got %v", err)
	}

	// Standalone UploadGCSBytes / FetchGCSBytes round-trip.
	standaloneURI, err := UploadGCSBytes(ctx, srv.Client(), "test-tok", srv.URL, spec.GCSBucket, "world-episodes/"+epID+"/diff.bundle", "application/octet-stream", []byte("standalone"))
	if err != nil {
		t.Fatalf("UploadGCSBytes: %v", err)
	}
	gotStandalone, err := FetchGCSBytes(ctx, srv.Client(), "test-tok", srv.URL, standaloneURI, 1024)
	if err != nil || string(gotStandalone) != "standalone" {
		t.Fatalf("FetchGCSBytes = (%q, %v)", string(gotStandalone), err)
	}
}

func TestDefaultTokenSourceMetadataServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Metadata-Flavor") != "Google" {
			http.Error(w, "missing metadata flavor", http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(`{"access_token":"meta-token-xyz","expires_in":3600,"token_type":"Bearer"}`))
	}))
	defer srv.Close()

	t.Setenv(gcpAccessTokenEnvName, "")
	t.Setenv(gcpMetadataURLEnvName, srv.URL)
	ts := NewDefaultTokenSource()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	tok, err := ts.Token(ctx)
	if err != nil || tok != "meta-token-xyz" {
		t.Fatalf("metadata Token() = (%q, %v), want (%q, nil)", tok, err, "meta-token-xyz")
	}
}
