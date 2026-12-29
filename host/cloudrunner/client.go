package cloudrunner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const (
	// DefaultRunAPIBase is the production Cloud Run Jobs v2 API origin.
	DefaultRunAPIBase = "https://run.googleapis.com"
	// DefaultGCSBase is the production Cloud Storage JSON API origin.
	DefaultGCSBase = "https://storage.googleapis.com"

	// MaxResultBytes caps result.json downloads from GCS (4 MiB).
	MaxResultBytes = 4 << 20
	// maxControlBodyBytes bounds Cloud Run API responses and HTTP error bodies.
	maxControlBodyBytes = 1 << 20

	// StateRunning indicates a Cloud Run execution is still in progress.
	StateRunning = "running"
	// StateSucceeded indicates a Cloud Run execution finished cleanly.
	StateSucceeded = "succeeded"
	// StateFailed indicates a Cloud Run execution failed.
	StateFailed = "failed"
	// StateCancelled indicates a Cloud Run execution was cancelled.
	StateCancelled = "cancelled"

	defaultHTTPTimeout    = 30 * time.Second
	defaultTokenCacheTTL  = 5 * time.Minute
	tokenProbeTimeout     = 10 * time.Second
	tokenProbeMaxStdout   = 16 << 10
	tokenProbeMaxStderr   = 16 << 10
	gcpAccessTokenEnvName = "WORLD_GCP_ACCESS_TOKEN"
)

var (
	// ErrResultNotFound indicates result.json does not exist in GCS (HTTP 404).
	ErrResultNotFound = errors.New("cloudrunner: result object not found")
	// ErrResultTooLarge indicates result.json exceeded MaxResultBytes.
	ErrResultTooLarge = errors.New("cloudrunner: result object exceeds size cap")
)

// ExecutionRef identifies a dispatched Cloud Run execution and its GCS endpoints.
type ExecutionRef struct {
	Name        string `json:"name"`
	RequestURI  string `json:"request_uri"`
	ResultURI   string `json:"result_uri"`
	OperationID string `json:"operation_id,omitempty"`
}

// ExecutionStatus captures the polled lifecycle state of one Cloud Run execution.
type ExecutionStatus struct {
	Name        string `json:"name"`
	State       string `json:"state"`
	ExitReason  string `json:"exit_reason,omitempty"`
	StartedAt   string `json:"started_at,omitempty"`
	CompletedAt string `json:"completed_at,omitempty"`
}

// Dispatcher abstracts Cloud Run Job dispatch, status polling, and GCS result retrieval.
type Dispatcher interface {
	Dispatch(ctx context.Context, spec RunnerSpec, req EpisodeRequest) (ExecutionRef, error)
	Poll(ctx context.Context, spec RunnerSpec, execName string) (ExecutionStatus, error)
	FetchResult(ctx context.Context, spec RunnerSpec, resultURI string) (*EpisodeResult, error)
}

// TokenSource returns an OAuth2 bearer access token for GCP REST API calls.
type TokenSource interface {
	Token(ctx context.Context) (string, error)
}

// TokenFunc adapts a function into a TokenSource.
type TokenFunc func(ctx context.Context) (string, error)

// Token invokes f(ctx).
func (f TokenFunc) Token(ctx context.Context) (string, error) {
	return f(ctx)
}

type defaultTokenSource struct {
	mu      sync.Mutex
	cached  string
	expires time.Time
	now     func() time.Time
	ttl     time.Duration
}

func newDefaultTokenSource() *defaultTokenSource {
	return &defaultTokenSource{
		now: time.Now,
		ttl: defaultTokenCacheTTL,
	}
}

func (s *defaultTokenSource) Token(ctx context.Context) (string, error) {
	if tok := strings.TrimSpace(os.Getenv(gcpAccessTokenEnvName)); tok != "" {
		return tok, nil
	}
	now := time.Now()
	if s.now != nil {
		now = s.now()
	}
	s.mu.Lock()
	if s.cached != "" && now.Before(s.expires) {
		tok := s.cached
		s.mu.Unlock()
		return tok, nil
	}
	s.mu.Unlock()

	gcloudBin := resolveGcloudBinary(os.Getenv("PATH"))
	if gcloudBin == "" {
		return "", fmt.Errorf("cloudrunner: %s not set and gcloud binary not found", gcpAccessTokenEnvName)
	}
	stdout, stderr, err := toolprobe.OutputEnvBoundedTimeout(
		ctx,
		tokenProbeTimeout,
		gcloudBin,
		"",
		os.Environ(),
		tokenProbeMaxStdout,
		tokenProbeMaxStderr,
		"auth", "print-access-token",
	)
	if err != nil {
		detail := strings.TrimSpace(string(stderr))
		if detail != "" {
			return "", fmt.Errorf("cloudrunner: gcloud auth print-access-token failed: %w: %s", err, detail)
		}
		return "", fmt.Errorf("cloudrunner: gcloud auth print-access-token failed: %w", err)
	}
	tok := strings.TrimSpace(string(stdout))
	if tok == "" {
		return "", errors.New("cloudrunner: gcloud auth print-access-token returned empty token")
	}
	ttl := s.ttl
	if ttl <= 0 {
		ttl = defaultTokenCacheTTL
	}
	s.mu.Lock()
	s.cached = tok
	s.expires = now.Add(ttl)
	s.mu.Unlock()
	return tok, nil
}

func resolveGcloudBinary(pathEnv string) string {
	candidates := []string{
		"/opt/homebrew/bin/gcloud",
		"/usr/local/bin/gcloud",
		"/usr/bin/gcloud",
	}
	for _, dir := range filepath.SplitList(pathEnv) {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		candidates = append(candidates, filepath.Join(dir, "gcloud"))
	}
	for _, p := range candidates {
		info, err := os.Stat(p)
		if err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
			return p
		}
	}
	return ""
}

// GCPClient implements Dispatcher against GCP Cloud Run Jobs v2 and GCS JSON APIs
// using Go's standard net/http library (zero cloud SDK dependencies).
type GCPClient struct {
	HTTPClient  *http.Client
	TokenSource TokenSource
	APIBase     string
	GCSBase     string
}

// NewGCPClient returns a GCPClient configured for production GCP endpoints.
func NewGCPClient() *GCPClient {
	return &GCPClient{
		HTTPClient:  &http.Client{Timeout: defaultHTTPTimeout},
		TokenSource: newDefaultTokenSource(),
		APIBase:     DefaultRunAPIBase,
		GCSBase:     DefaultGCSBase,
	}
}

func (c *GCPClient) httpClient() *http.Client {
	if c != nil && c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: defaultHTTPTimeout}
}

func (c *GCPClient) apiBase() string {
	if c != nil && strings.TrimSpace(c.APIBase) != "" {
		return strings.TrimRight(strings.TrimSpace(c.APIBase), "/")
	}
	return DefaultRunAPIBase
}

func (c *GCPClient) gcsBase() string {
	if c != nil && strings.TrimSpace(c.GCSBase) != "" {
		return strings.TrimRight(strings.TrimSpace(c.GCSBase), "/")
	}
	return DefaultGCSBase
}

func (c *GCPClient) bearerToken(ctx context.Context) (string, error) {
	if c == nil || c.TokenSource == nil {
		return newDefaultTokenSource().Token(ctx)
	}
	tok, err := c.TokenSource.Token(ctx)
	if err != nil {
		return "", err
	}
	tok = strings.TrimSpace(tok)
	if tok == "" {
		return "", errors.New("cloudrunner: empty bearer token")
	}
	return tok, nil
}

type runJobRequest struct {
	Overrides runJobOverrides `json:"overrides"`
}

type runJobOverrides struct {
	ContainerOverrides []containerOverride `json:"containerOverrides"`
	Timeout            string              `json:"timeout,omitempty"`
}

type containerOverride struct {
	Env []envVar `json:"env"`
}

type envVar struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type runJobOperationResponse struct {
	Name     string `json:"name"`
	Metadata struct {
		Name string `json:"name"`
	} `json:"metadata"`
	Response struct {
		Name string `json:"name"`
	} `json:"response"`
}

// Dispatch uploads req to GCS and launches one execution of spec.Job via Cloud Run Jobs v2 :run.
func (c *GCPClient) Dispatch(ctx context.Context, spec RunnerSpec, req EpisodeRequest) (ExecutionRef, error) {
	if err := spec.Validate(); err != nil {
		return ExecutionRef{}, err
	}
	if !spec.IsCloudRun() {
		return ExecutionRef{}, fmt.Errorf("cloudrunner: dispatch requires cloud_run runner, got %q", spec.Kind)
	}
	if req.Schema == "" {
		req.Schema = RequestSchema
	} else if req.Schema != RequestSchema {
		return ExecutionRef{}, fmt.Errorf("cloudrunner: unexpected request schema %q", req.Schema)
	}
	reqObjPath, err := RequestObjectPath(req.EpisodeID)
	if err != nil {
		return ExecutionRef{}, err
	}
	requestURI, err := GCSURI(spec.GCSBucket, reqObjPath)
	if err != nil {
		return ExecutionRef{}, err
	}
	resultURI := strings.TrimSpace(req.ResultURI)
	if resultURI == "" {
		resObjPath, err := ResultObjectPath(req.EpisodeID)
		if err != nil {
			return ExecutionRef{}, err
		}
		resultURI, err = GCSURI(spec.GCSBucket, resObjPath)
		if err != nil {
			return ExecutionRef{}, err
		}
		req.ResultURI = resultURI
	} else {
		bucket, _, err := ParseGCSURI(resultURI)
		if err != nil {
			return ExecutionRef{}, fmt.Errorf("cloudrunner: invalid result_uri: %w", err)
		}
		if bucket != spec.GCSBucket {
			return ExecutionRef{}, fmt.Errorf("cloudrunner: result_uri bucket %q does not match runner gcs_bucket %q", bucket, spec.GCSBucket)
		}
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return ExecutionRef{}, fmt.Errorf("cloudrunner: marshal episode request: %w", err)
	}

	token, err := c.bearerToken(ctx)
	if err != nil {
		return ExecutionRef{}, err
	}

	// 1. Upload request.json to GCS via JSON media upload endpoint.
	uploadURL := fmt.Sprintf("%s/upload/storage/v1/b/%s/o?uploadType=media&name=%s",
		c.gcsBase(),
		url.PathEscape(spec.GCSBucket),
		url.QueryEscape(reqObjPath),
	)
	upReq, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, bytes.NewReader(reqBody))
	if err != nil {
		return ExecutionRef{}, fmt.Errorf("cloudrunner: build GCS upload request: %w", err)
	}
	upReq.Header.Set("Authorization", "Bearer "+token)
	upReq.Header.Set("Content-Type", "application/json")

	upResp, err := c.httpClient().Do(upReq)
	if err != nil {
		return ExecutionRef{}, fmt.Errorf("cloudrunner: upload request.json to GCS: %w", err)
	}
	upRespBody, _ := io.ReadAll(io.LimitReader(upResp.Body, maxControlBodyBytes))
	_ = upResp.Body.Close()
	if upResp.StatusCode < 200 || upResp.StatusCode >= 300 {
		return ExecutionRef{}, fmt.Errorf("cloudrunner: GCS upload HTTP %d: %s", upResp.StatusCode, clipErrorBody(upRespBody))
	}

	// 2. Trigger Cloud Run Job execution via Jobs v2 :run API.
	runPayload := runJobRequest{
		Overrides: runJobOverrides{
			ContainerOverrides: []containerOverride{
				{
					Env: []envVar{
						{Name: "WORLD_EPISODE_URI", Value: requestURI},
						{Name: "WORLD_EPISODE_ID", Value: req.EpisodeID},
					},
				},
			},
			Timeout: fmt.Sprintf("%ds", spec.EffectiveTimeoutS()),
		},
	}
	runBody, err := json.Marshal(runPayload)
	if err != nil {
		return ExecutionRef{}, fmt.Errorf("cloudrunner: marshal Cloud Run :run payload: %w", err)
	}
	runURL := fmt.Sprintf("%s/v2/projects/%s/locations/%s/jobs/%s:run",
		c.apiBase(),
		url.PathEscape(spec.Project),
		url.PathEscape(spec.Region),
		url.PathEscape(spec.Job),
	)
	runReq, err := http.NewRequestWithContext(ctx, http.MethodPost, runURL, bytes.NewReader(runBody))
	if err != nil {
		return ExecutionRef{}, fmt.Errorf("cloudrunner: build Cloud Run :run request: %w", err)
	}
	runReq.Header.Set("Authorization", "Bearer "+token)
	runReq.Header.Set("Content-Type", "application/json")

	runResp, err := c.httpClient().Do(runReq)
	if err != nil {
		return ExecutionRef{}, fmt.Errorf("cloudrunner: Cloud Run :run request failed: %w", err)
	}
	runRespBody, _ := io.ReadAll(io.LimitReader(runResp.Body, maxControlBodyBytes))
	_ = runResp.Body.Close()
	if runResp.StatusCode < 200 || runResp.StatusCode >= 300 {
		return ExecutionRef{}, fmt.Errorf("cloudrunner: Cloud Run :run HTTP %d: %s", runResp.StatusCode, clipErrorBody(runRespBody))
	}

	var op runJobOperationResponse
	if err := json.Unmarshal(runRespBody, &op); err != nil {
		return ExecutionRef{}, fmt.Errorf("cloudrunner: parse Cloud Run :run response: %w", err)
	}
	execName := strings.TrimSpace(op.Metadata.Name)
	if execName == "" {
		execName = strings.TrimSpace(op.Response.Name)
	}
	if execName == "" && strings.Contains(op.Name, "/executions/") {
		execName = strings.TrimSpace(op.Name)
	}
	if execName == "" {
		return ExecutionRef{}, errors.New("cloudrunner: Cloud Run :run response missing execution name")
	}
	if err := validateExecutionName(spec, execName); err != nil {
		return ExecutionRef{}, err
	}
	return ExecutionRef{
		Name:        execName,
		RequestURI:  requestURI,
		ResultURI:   resultURI,
		OperationID: strings.TrimSpace(op.Name),
	}, nil
}

type cloudRunExecutionCondition struct {
	Type    string `json:"type"`
	State   string `json:"state"`
	Message string `json:"message"`
	Reason  string `json:"reason"`
}

type cloudRunExecutionResponse struct {
	Name           string                       `json:"name"`
	CreateTime     string                       `json:"createTime"`
	StartTime      string                       `json:"startTime"`
	CompletionTime string                       `json:"completionTime"`
	RunningCount   int                          `json:"runningCount"`
	SucceededCount int                          `json:"succeededCount"`
	FailedCount    int                          `json:"failedCount"`
	CancelledCount int                          `json:"cancelledCount"`
	Conditions     []cloudRunExecutionCondition `json:"conditions"`
}

// Poll queries the Cloud Run Jobs v2 execution status endpoint and maps conditions
// to running, succeeded, failed, or cancelled.
func (c *GCPClient) Poll(ctx context.Context, spec RunnerSpec, execName string) (ExecutionStatus, error) {
	if err := spec.Validate(); err != nil {
		return ExecutionStatus{}, err
	}
	if !spec.IsCloudRun() {
		return ExecutionStatus{}, fmt.Errorf("cloudrunner: poll requires cloud_run runner, got %q", spec.Kind)
	}
	if err := validateExecutionName(spec, execName); err != nil {
		return ExecutionStatus{}, err
	}

	token, err := c.bearerToken(ctx)
	if err != nil {
		return ExecutionStatus{}, err
	}

	pollURL := fmt.Sprintf("%s/v2/%s", c.apiBase(), execName)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pollURL, nil)
	if err != nil {
		return ExecutionStatus{}, fmt.Errorf("cloudrunner: build poll request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return ExecutionStatus{}, fmt.Errorf("cloudrunner: poll execution: %w", err)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxControlBodyBytes))
	_ = resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ExecutionStatus{}, fmt.Errorf("cloudrunner: Cloud Run poll HTTP %d: %s", resp.StatusCode, clipErrorBody(body))
	}

	var execResp cloudRunExecutionResponse
	if err := json.Unmarshal(body, &execResp); err != nil {
		return ExecutionStatus{}, fmt.Errorf("cloudrunner: parse execution response: %w", err)
	}
	return mapExecutionStatus(execName, execResp), nil
}

func mapExecutionStatus(execName string, resp cloudRunExecutionResponse) ExecutionStatus {
	name := strings.TrimSpace(resp.Name)
	if name == "" {
		name = execName
	}
	startedAt := strings.TrimSpace(resp.StartTime)
	if startedAt == "" {
		startedAt = strings.TrimSpace(resp.CreateTime)
	}
	status := ExecutionStatus{
		Name:        name,
		State:       StateRunning,
		StartedAt:   startedAt,
		CompletedAt: strings.TrimSpace(resp.CompletionTime),
	}

	for _, cond := range resp.Conditions {
		if cond.Type == "Cancelled" && cond.State == "CONDITION_SUCCEEDED" {
			status.State = StateCancelled
			status.ExitReason = firstNonEmpty(cond.Message, cond.Reason, "execution cancelled")
			return status
		}
	}

	for _, cond := range resp.Conditions {
		if cond.Type != "Completed" {
			continue
		}
		switch cond.State {
		case "CONDITION_SUCCEEDED":
			status.State = StateSucceeded
			status.ExitReason = firstNonEmpty(cond.Message, cond.Reason)
			return status
		case "CONDITION_FAILED":
			if resp.CancelledCount > 0 ||
				strings.Contains(strings.ToUpper(cond.Reason), "CANCEL") ||
				strings.Contains(strings.ToLower(cond.Message), "cancel") {
				status.State = StateCancelled
				status.ExitReason = firstNonEmpty(cond.Message, cond.Reason, "execution cancelled")
			} else {
				status.State = StateFailed
				status.ExitReason = firstNonEmpty(cond.Message, cond.Reason, "execution failed")
			}
			return status
		default:
			status.State = StateRunning
			return status
		}
	}

	if resp.CompletionTime != "" {
		switch {
		case resp.CancelledCount > 0:
			status.State = StateCancelled
			status.ExitReason = "execution cancelled"
		case resp.FailedCount > 0:
			status.State = StateFailed
			status.ExitReason = "execution failed"
		case resp.SucceededCount > 0:
			status.State = StateSucceeded
		}
	}
	return status
}

// FetchResult downloads and strictly decodes result.json from GCS, enforcing
// same-bucket confinement and a 4 MiB maximum size cap.
func (c *GCPClient) FetchResult(ctx context.Context, spec RunnerSpec, resultURI string) (*EpisodeResult, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	if !spec.IsCloudRun() {
		return nil, fmt.Errorf("cloudrunner: fetch result requires cloud_run runner, got %q", spec.Kind)
	}
	bucket, objectPath, err := ParseGCSURI(resultURI)
	if err != nil {
		return nil, err
	}
	if bucket != spec.GCSBucket {
		return nil, fmt.Errorf("cloudrunner: result URI bucket %q does not match runner gcs_bucket %q", bucket, spec.GCSBucket)
	}

	token, err := c.bearerToken(ctx)
	if err != nil {
		return nil, err
	}

	downloadURL := fmt.Sprintf("%s/storage/v1/b/%s/o/%s?alt=media",
		c.gcsBase(),
		url.PathEscape(bucket),
		url.PathEscape(objectPath),
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return nil, fmt.Errorf("cloudrunner: build GCS download request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("cloudrunner: download result.json from GCS: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("%w: %s", ErrResultNotFound, resultURI)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxControlBodyBytes))
		return nil, fmt.Errorf("cloudrunner: GCS download HTTP %d: %s", resp.StatusCode, clipErrorBody(errBody))
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, MaxResultBytes+1))
	if err != nil {
		return nil, fmt.Errorf("cloudrunner: read result.json body: %w", err)
	}
	if len(raw) > MaxResultBytes {
		return nil, fmt.Errorf("%w (%d bytes limit)", ErrResultTooLarge, MaxResultBytes)
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var res EpisodeResult
	if err := dec.Decode(&res); err != nil {
		return nil, fmt.Errorf("cloudrunner: decode result.json: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, errors.New("cloudrunner: unexpected trailing data in result.json")
	}
	if res.Schema != ResultSchema {
		return nil, fmt.Errorf("cloudrunner: unexpected result schema %q (want %q)", res.Schema, ResultSchema)
	}
	return &res, nil
}

func validateExecutionName(spec RunnerSpec, execName string) error {
	m := cloudRunExecNameRe.FindStringSubmatch(execName)
	if m == nil {
		return fmt.Errorf("cloudrunner: invalid Cloud Run execution name %q", execName)
	}
	if m[1] != spec.Project || m[2] != spec.Region || m[3] != spec.Job {
		return fmt.Errorf("cloudrunner: execution %q does not match runner project/region/job (%s/%s/%s)",
			execName, spec.Project, spec.Region, spec.Job)
	}
	return nil
}

func clipErrorBody(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 256 {
		return s[:256] + "..."
	}
	return s
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
