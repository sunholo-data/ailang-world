// Package cloudrunner provides the thin, zero-external-dependency GCP Cloud
// Run Jobs v2 and Cloud Storage JSON API adapter for executing confined
// scheduled episodes off-host (w-cloud-run-executors M1).
//
// Pure routing, concurrency admission, and cloud result bounds laws live in
// Z3-verified AILANG (host/assistantail/policy.ail). This package owns only
// strict wire-contract validation, deterministic HMAC-SHA256 authentication,
// and standard net/http I/O.
package cloudrunner

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/assistantail"
)

const (
	// RunnerKindLocal executes episodes on the local host (default).
	RunnerKindLocal = "local"
	// RunnerKindCloudRun dispatches episodes to a GCP Cloud Run Job.
	RunnerKindCloudRun = "cloud_run"

	// DefaultTimeoutS is the default per-execution Cloud Run timeout (1 hour).
	DefaultTimeoutS = 3600
	// MaxTimeoutS is the upper bound for Cloud Run execution timeout (4 hours).
	MaxTimeoutS = 14400

	// DefaultMaxConcurrent is the default per-preset concurrent Cloud Run cap.
	DefaultMaxConcurrent = 4
	// MaxMaxConcurrent is the hard ceiling for per-preset Cloud Run concurrency.
	MaxMaxConcurrent = 16
	// DefaultVCPU is the default Cloud Run Job vCPU allocation used for compute cost estimation.
	DefaultVCPU = 2
	// MaxVCPU is the upper bound for Cloud Run Job vCPU allocation.
	MaxVCPU = 32
	// DefaultMemoryGiB is the default Cloud Run Job memory allocation (GiB) used for compute cost estimation.
	DefaultMemoryGiB = 8
	// MaxMemoryGiB is the upper bound for Cloud Run Job memory allocation (GiB).
	MaxMemoryGiB = 128
	// MaxContainerArgs caps optional Cloud Run container argument overrides.
	MaxContainerArgs = 16

	// MaxBundleBytes caps git bundle downloads from GCS (32 MiB).
	MaxBundleBytes = 32 << 20
	// MaxReceiptBytes caps signed receipt JSONL downloads from GCS (8 MiB).
	MaxReceiptBytes = 8 << 20

	// RequestSchema identifies the GCS episode request wire contract.
	RequestSchema = "world/cloud-episode-request/v1"
	// ResultSchema identifies the GCS episode result wire contract.
	ResultSchema = "world/cloud-episode-result/v1"
)

var (
	// GCP project ID: 6-30 lowercase letters, digits, or hyphens; starts with a letter, ends with letter/digit.
	gcpProjectRe = regexp.MustCompile(`^[a-z][a-z0-9-]{4,28}[a-z0-9]$`)
	// GCP region: e.g. europe-west1, us-central1, northamerica-northeast1.
	gcpRegionRe = regexp.MustCompile(`^[a-z]{2,20}-[a-z]{2,20}[0-9]{1,2}$`)
	// Cloud Run job name: 1-63 lowercase letters, digits, or hyphens; starts with letter, no trailing hyphen.
	gcpJobRe = regexp.MustCompile(`^[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`)
	// GCS bucket name: 3-63 lowercase letters, digits, dots, underscores, or hyphens; starts/ends alnum.
	gcsBucketRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{1,61}[a-z0-9]$`)
	// Episode ID grammar for GCS object paths (no traversal, whitespace, or leading hyphen).
	episodeIDRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)
	// Cloud Run v2 execution resource name: projects/{project}/locations/{region}/jobs/{job}/executions/{exec}
	cloudRunExecNameRe = regexp.MustCompile(`^projects/([a-z][a-z0-9-]{4,28}[a-z0-9])/locations/([a-z]{2,20}-[a-z]{2,20}[0-9]{1,2})/jobs/([a-z](?:[a-z0-9-]{0,61}[a-z0-9])?)/executions/([a-z0-9][a-z0-9-]{0,62})$`)
	// Lowercase 64-character hex digest.
	hex64Re = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// RunnerSpec configures where episodes for a preset execute.
type RunnerSpec struct {
	Kind             string   `json:"kind"`
	Project          string   `json:"project,omitempty"`
	Region           string   `json:"region,omitempty"`
	Job              string   `json:"job,omitempty"`
	GCSBucket        string   `json:"gcs_bucket,omitempty"`
	TimeoutS         int      `json:"timeout_s,omitempty"`
	MaxConcurrent    int      `json:"max_concurrent,omitempty"`
	JobMaxConcurrent int      `json:"job_max_concurrent,omitempty"`
	VCPU             int      `json:"vcpu,omitempty"`
	MemoryGiB        int      `json:"memory_gib,omitempty"`
	ContainerArgs    []string `json:"container_args,omitempty"`
}

// JobKey constructs the canonical "project/region/job" identifier for a Cloud Run Job.
// Returns "" if any component is empty.
func JobKey(project, region, job string) string {
	p := strings.TrimSpace(project)
	r := strings.TrimSpace(region)
	j := strings.TrimSpace(job)
	if p == "" || r == "" || j == "" {
		return ""
	}
	return p + "/" + r + "/" + j
}

// ParseExecutionJobKey extracts (project, region, job) from a Cloud Run v2
// execution resource name: projects/{project}/locations/{region}/jobs/{job}/executions/{exec}.
func ParseExecutionJobKey(execName string) (project, region, job string, ok bool) {
	m := cloudRunExecNameRe.FindStringSubmatch(strings.TrimSpace(execName))
	if len(m) != 5 {
		return "", "", "", false
	}
	return m[1], m[2], m[3], true
}

// JobKey returns the canonical "project/region/job" key for a cloud_run RunnerSpec,
// or "" for nil/local specs.
func (r *RunnerSpec) JobKey() string {
	if r == nil || !r.IsCloudRun() {
		return ""
	}
	return JobKey(r.Project, r.Region, r.Job)
}

// IsCloudRun reports whether r selects the Cloud Run executor backend.
func (r *RunnerSpec) IsCloudRun() bool {
	return r != nil && assistantail.NormalizeRunnerKind(r.Kind) == RunnerKindCloudRun
}

// ParsePresetRunner parses and validates the optional "runner" block from raw
// preset JSON bytes. When raw is empty/unparseable or "runner" is omitted or
// null, it returns (nil, nil), letting callers treat the preset as local.
func ParsePresetRunner(raw []byte) (*RunnerSpec, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, nil
	}
	var env struct {
		Runner json.RawMessage `json:"runner"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, nil
	}
	trimmed := bytes.TrimSpace(env.Runner)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	var spec RunnerSpec
	if err := dec.Decode(&spec); err != nil {
		return nil, fmt.Errorf("parse preset runner: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, errors.New("parse preset runner: unexpected trailing data")
	}
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	return &spec, nil
}

// NormalizedKind returns the Z3-verified canonical runner kind ("local" or "cloud_run").
func (r *RunnerSpec) NormalizedKind() string {
	if r == nil {
		return RunnerKindLocal
	}
	return assistantail.NormalizeRunnerKind(r.Kind)
}

// EffectiveTimeoutS returns the configured timeout or DefaultTimeoutS when omitted.
func (r *RunnerSpec) EffectiveTimeoutS() int {
	if r == nil || r.TimeoutS <= 0 {
		return DefaultTimeoutS
	}
	return r.TimeoutS
}

// EffectiveMaxConcurrent returns the configured concurrency cap or DefaultMaxConcurrent when omitted.
func (r *RunnerSpec) EffectiveMaxConcurrent() int {
	if r == nil || r.MaxConcurrent <= 0 {
		return DefaultMaxConcurrent
	}
	return r.MaxConcurrent
}

// EffectiveJobMaxConcurrent returns the configured per-job concurrency cap,
// falling back to EffectiveMaxConcurrent when job_max_concurrent is omitted (0).
func (r *RunnerSpec) EffectiveJobMaxConcurrent() int {
	if r != nil && r.JobMaxConcurrent > 0 {
		return r.JobMaxConcurrent
	}
	return r.EffectiveMaxConcurrent()
}

// EffectiveVCPU returns the configured vCPU count or DefaultVCPU when omitted.
func (r *RunnerSpec) EffectiveVCPU() int {
	if r == nil || r.VCPU <= 0 {
		return DefaultVCPU
	}
	return r.VCPU
}

// EffectiveMemoryGiB returns the configured memory allocation in GiB or DefaultMemoryGiB when omitted.
func (r *RunnerSpec) EffectiveMemoryGiB() int {
	if r == nil || r.MemoryGiB <= 0 {
		return DefaultMemoryGiB
	}
	return r.MemoryGiB
}

// Validate enforces strict runner configuration rules.
// A nil spec or kind ""/"local" forbids cloud-only fields.
// Kind "cloud_run" requires safe GCP project, region, job, and gcs_bucket identifiers
// and bounds timeout_s (<= 14400), max_concurrent (<= 16), job_max_concurrent (<= 16), vcpu (<= 32), and memory_gib (<= 128).
func (r *RunnerSpec) Validate() error {
	if r == nil {
		return nil
	}
	switch r.Kind {
	case "", RunnerKindLocal:
		if r.Project != "" || r.Region != "" || r.Job != "" || r.GCSBucket != "" || r.TimeoutS != 0 || r.MaxConcurrent != 0 || r.JobMaxConcurrent != 0 || r.VCPU != 0 || r.MemoryGiB != 0 || len(r.ContainerArgs) > 0 {
			return errors.New("runner: local runner forbids cloud-only fields (project, region, job, gcs_bucket, timeout_s, max_concurrent, job_max_concurrent, vcpu, memory_gib, container_args)")
		}
		return nil
	case RunnerKindCloudRun:
		if !gcpProjectRe.MatchString(r.Project) {
			return fmt.Errorf("runner: invalid GCP project %q", r.Project)
		}
		if !gcpRegionRe.MatchString(r.Region) {
			return fmt.Errorf("runner: invalid GCP region %q", r.Region)
		}
		if !gcpJobRe.MatchString(r.Job) {
			return fmt.Errorf("runner: invalid Cloud Run job %q", r.Job)
		}
		if !validGCSBucket(r.GCSBucket) {
			return fmt.Errorf("runner: invalid gcs_bucket %q", r.GCSBucket)
		}
		if r.TimeoutS < 0 || r.TimeoutS > MaxTimeoutS {
			return fmt.Errorf("runner: timeout_s %d out of range [0, %d]", r.TimeoutS, MaxTimeoutS)
		}
		if r.MaxConcurrent < 0 || r.MaxConcurrent > MaxMaxConcurrent {
			return fmt.Errorf("runner: max_concurrent %d out of range [0, %d]", r.MaxConcurrent, MaxMaxConcurrent)
		}
		if r.JobMaxConcurrent < 0 || r.JobMaxConcurrent > MaxMaxConcurrent {
			return fmt.Errorf("runner: job_max_concurrent %d out of range [0, %d]", r.JobMaxConcurrent, MaxMaxConcurrent)
		}
		if r.VCPU < 0 || r.VCPU > MaxVCPU {
			return fmt.Errorf("runner: vcpu %d out of range [0, %d]", r.VCPU, MaxVCPU)
		}
		if r.MemoryGiB < 0 || r.MemoryGiB > MaxMemoryGiB {
			return fmt.Errorf("runner: memory_gib %d out of range [0, %d]", r.MemoryGiB, MaxMemoryGiB)
		}
		if len(r.ContainerArgs) > MaxContainerArgs {
			return fmt.Errorf("runner: container_args has %d entries, max %d", len(r.ContainerArgs), MaxContainerArgs)
		}
		for i, arg := range r.ContainerArgs {
			if !utf8.ValidString(arg) || strings.ContainsAny(arg, "\x00\r\n") {
				return fmt.Errorf("runner: container_args[%d] contains invalid UTF-8, NUL, or newline", i)
			}
		}
		return nil
	default:
		return fmt.Errorf("runner: unsupported kind %q (must be %q or %q)", r.Kind, RunnerKindLocal, RunnerKindCloudRun)
	}
}

func validGCSBucket(bucket string) bool {
	if !gcsBucketRe.MatchString(bucket) {
		return false
	}
	if strings.Contains(bucket, "..") {
		return false
	}
	return true
}

func validEpisodeID(episodeID string) bool {
	if !episodeIDRe.MatchString(episodeID) {
		return false
	}
	if strings.Contains(episodeID, "..") {
		return false
	}
	return true
}

// RequestGrant mirrors one preset grant entry in the cloud episode request wire contract.
type RequestGrant struct {
	Effect string `json:"effect,omitempty"`
	Scope  string `json:"scope,omitempty"`
	Budget int64  `json:"budget"`
	Set    string `json:"set,omitempty"`
}

// WorldReportSummary is a compact projection of GET /v1/episodes/<ep>/report
// captured from the in-container ephemeral ailang-worldd sidecar before shutdown.
type WorldReportSummary struct {
	TotalCalls      int            `json:"total_calls"`
	CallsByTool     map[string]int `json:"calls_by_tool,omitempty"`
	CheckCalls      int            `json:"check_calls,omitempty"`
	VerifyCalls     int            `json:"verify_calls,omitempty"`
	PlanRefusals    int            `json:"plan_refusals,omitempty"`
	HandlerRefusals int            `json:"handler_refusals,omitempty"`
	FirstAt         string         `json:"first_at,omitempty"`
	LastAt          string         `json:"last_at,omitempty"`
}

// OutboxMessageWire carries one structured outbound message emitted by a Cloud
// Run episode (via .world-outbox.jsonl) for Studio's allowlist-governed
// settlement outbox.
type OutboxMessageWire struct {
	Inbox string `json:"inbox"`
	Title string `json:"title,omitempty"`
	Body  string `json:"body"`
}

// EpisodeRequest is the signed JSON envelope uploaded to GCS before invoking a Cloud Run Job.
type EpisodeRequest struct {
	Schema            string          `json:"schema"`
	EpisodeID         string          `json:"episode_id"`
	ScheduleID        string          `json:"schedule_id,omitempty"`
	PresetName        string          `json:"preset_name"`
	PresetSHA256      string          `json:"preset_sha256"`
	RepoURL           string          `json:"repo_url"`
	BaseBranch        string          `json:"base_branch"`
	BaseSHA           string          `json:"base_sha"`
	TargetBranch      string          `json:"target_branch"`
	Agent             string          `json:"agent"`
	Model             string          `json:"model,omitempty"`
	TaskMD            string          `json:"task_md"`
	Grants            []RequestGrant  `json:"grants,omitempty"`
	OutboxInboxes     []string        `json:"outbox_inboxes,omitempty"`
	ExecProfileJSON   json.RawMessage `json:"exec_profile_json,omitempty"`
	DeadlineUnix      int64           `json:"deadline_unix"`
	ResultURI         string          `json:"result_uri"`
	RequestHMACSHA256 string          `json:"request_hmac_sha256"`
}

// EpisodeResult is the signed JSON envelope written to GCS by a Cloud Run executor.
type EpisodeResult struct {
	Schema           string              `json:"schema"`
	EpisodeID        string              `json:"episode_id"`
	ExecutionName    string              `json:"execution_name"`
	StartedAt        string              `json:"started_at"`
	FinishedAt       string              `json:"finished_at"`
	ExitCode         int                 `json:"exit_code"`
	Outcome          string              `json:"outcome"`
	BaseSHA          string              `json:"base_sha,omitempty"`
	HeadSHA          string              `json:"head_sha,omitempty"`
	BundleURI        string              `json:"bundle_uri,omitempty"`
	BundleSHA256     string              `json:"bundle_sha256,omitempty"`
	ChangedFiles     []string            `json:"changed_files,omitempty"`
	DiffLines        int                 `json:"diff_lines,omitempty"`
	ReceiptsURI      string              `json:"receipts_uri,omitempty"`
	SummaryMD        string              `json:"summary_md,omitempty"`
	FailureLine      string              `json:"failure_line,omitempty"`
	WorldReport      *WorldReportSummary `json:"world_report,omitempty"`
	OutboxMessages   []OutboxMessageWire `json:"outbox_messages,omitempty"`
	ResultHMACSHA256 string              `json:"result_hmac_sha256"`
}

// RequestObjectPath returns the canonical GCS object path for an episode's request.json.
func RequestObjectPath(episodeID string) (string, error) {
	if !validEpisodeID(episodeID) {
		return "", fmt.Errorf("cloudrunner: invalid episode_id %q", episodeID)
	}
	return "episodes/" + episodeID + "/request.json", nil
}

// ResultObjectPath returns the canonical GCS object path for an episode's result.json.
func ResultObjectPath(episodeID string) (string, error) {
	if !validEpisodeID(episodeID) {
		return "", fmt.Errorf("cloudrunner: invalid episode_id %q", episodeID)
	}
	return "episodes/" + episodeID + "/result.json", nil
}

// BundleObjectPath returns the canonical GCS object path for an episode's git bundle.
func BundleObjectPath(episodeID string) (string, error) {
	if !validEpisodeID(episodeID) {
		return "", fmt.Errorf("cloudrunner: invalid episode_id %q", episodeID)
	}
	return "episodes/" + episodeID + "/changes.bundle", nil
}

// GCSURI constructs a validated gs://{bucket}/{objectPath} URI.
func GCSURI(bucket, objectPath string) (string, error) {
	if !validGCSBucket(bucket) {
		return "", fmt.Errorf("cloudrunner: invalid GCS bucket %q", bucket)
	}
	if err := validateObjectPath(objectPath); err != nil {
		return "", err
	}
	return "gs://" + bucket + "/" + objectPath, nil
}

// ParseGCSURI splits and validates a gs://{bucket}/{objectPath} URI.
func ParseGCSURI(uri string) (bucket, objectPath string, err error) {
	if !strings.HasPrefix(uri, "gs://") {
		return "", "", fmt.Errorf("cloudrunner: URI %q must start with gs://", uri)
	}
	rest := strings.TrimPrefix(uri, "gs://")
	bucket, objectPath, ok := strings.Cut(rest, "/")
	if !ok || bucket == "" || objectPath == "" {
		return "", "", fmt.Errorf("cloudrunner: malformed GCS URI %q", uri)
	}
	if !validGCSBucket(bucket) {
		return "", "", fmt.Errorf("cloudrunner: invalid GCS bucket %q", bucket)
	}
	if err := validateObjectPath(objectPath); err != nil {
		return "", "", err
	}
	return bucket, objectPath, nil
}

func validateObjectPath(objectPath string) error {
	if objectPath == "" || strings.HasPrefix(objectPath, "/") || strings.HasSuffix(objectPath, "/") {
		return fmt.Errorf("cloudrunner: invalid GCS object path %q", objectPath)
	}
	if strings.Contains(objectPath, "..") || strings.Contains(objectPath, "//") || strings.ContainsAny(objectPath, " \t\r\n?#\\") {
		return fmt.Errorf("cloudrunner: unsafe GCS object path %q", objectPath)
	}
	for _, r := range objectPath {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("cloudrunner: control character in GCS object path %q", objectPath)
		}
	}
	return nil
}

func canonicalRequestPayload(req EpisodeRequest) ([]byte, error) {
	req.RequestHMACSHA256 = ""
	return json.Marshal(req)
}

func canonicalResultPayload(res EpisodeResult) ([]byte, error) {
	res.ResultHMACSHA256 = ""
	return json.Marshal(res)
}

func computeHMACSHA256Hex(payload, key []byte) string {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// SignRequest computes a deterministic canonical HMAC-SHA256 over req (with
// RequestHMACSHA256 cleared), populates req.RequestHMACSHA256, and returns the hex digest.
func SignRequest(req *EpisodeRequest, key []byte) (string, error) {
	if req == nil {
		return "", errors.New("cloudrunner: nil EpisodeRequest")
	}
	if len(key) == 0 {
		return "", errors.New("cloudrunner: empty HMAC key")
	}
	payload, err := canonicalRequestPayload(*req)
	if err != nil {
		return "", fmt.Errorf("cloudrunner: canonicalize request: %w", err)
	}
	sig := computeHMACSHA256Hex(payload, key)
	req.RequestHMACSHA256 = sig
	return sig, nil
}

// VerifyRequest checks req.RequestHMACSHA256 in constant time against key.
func VerifyRequest(req *EpisodeRequest, key []byte) error {
	if req == nil {
		return errors.New("cloudrunner: nil EpisodeRequest")
	}
	if len(key) == 0 {
		return errors.New("cloudrunner: empty HMAC key")
	}
	if !hex64Re.MatchString(req.RequestHMACSHA256) {
		return errors.New("cloudrunner: missing or malformed request_hmac_sha256")
	}
	payload, err := canonicalRequestPayload(*req)
	if err != nil {
		return fmt.Errorf("cloudrunner: canonicalize request: %w", err)
	}
	expected := computeHMACSHA256Hex(payload, key)
	if !hmac.Equal([]byte(expected), []byte(req.RequestHMACSHA256)) {
		return errors.New("cloudrunner: request_hmac_sha256 verification failed")
	}
	return nil
}

// SignResult computes a deterministic canonical HMAC-SHA256 over res (with
// ResultHMACSHA256 cleared), populates res.ResultHMACSHA256, and returns the hex digest.
func SignResult(res *EpisodeResult, key []byte) (string, error) {
	if res == nil {
		return "", errors.New("cloudrunner: nil EpisodeResult")
	}
	if len(key) == 0 {
		return "", errors.New("cloudrunner: empty HMAC key")
	}
	payload, err := canonicalResultPayload(*res)
	if err != nil {
		return "", fmt.Errorf("cloudrunner: canonicalize result: %w", err)
	}
	sig := computeHMACSHA256Hex(payload, key)
	res.ResultHMACSHA256 = sig
	return sig, nil
}

// VerifyResult checks res.ResultHMACSHA256 in constant time against key.
func VerifyResult(res *EpisodeResult, key []byte) error {
	if res == nil {
		return errors.New("cloudrunner: nil EpisodeResult")
	}
	if len(key) == 0 {
		return errors.New("cloudrunner: empty HMAC key")
	}
	if !hex64Re.MatchString(res.ResultHMACSHA256) {
		return errors.New("cloudrunner: missing or malformed result_hmac_sha256")
	}
	payload, err := canonicalResultPayload(*res)
	if err != nil {
		return fmt.Errorf("cloudrunner: canonicalize result: %w", err)
	}
	expected := computeHMACSHA256Hex(payload, key)
	if !hmac.Equal([]byte(expected), []byte(res.ResultHMACSHA256)) {
		return errors.New("cloudrunner: result_hmac_sha256 verification failed")
	}
	return nil
}

// IsValidHex64 reports whether s is a 64-character lowercase hex string.
func IsValidHex64(s string) bool {
	return hex64Re.MatchString(s)
}
