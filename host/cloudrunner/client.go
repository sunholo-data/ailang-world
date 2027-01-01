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
	defaultTokenCacheTTL  = 45 * time.Minute
	tokenProbeTimeout     = 30 * time.Second
	metadataTokenTimeout  = 2 * time.Second
	tokenProbeMaxStdout   = 16 << 10
	tokenProbeMaxStderr   = 16 << 10
	gcpAccessTokenEnvName = "WORLD_GCP_ACCESS_TOKEN"
	gcpMetadataURLEnvName = "WORLD_GCP_METADATA_URL"
	defaultMetadataURL    = "http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/token"
)

var (
	// ErrObjectNotFound indicates a GCS object does not exist (HTTP 404).
	ErrObjectNotFound = errors.New("cloudrunner: GCS object not found")
	// ErrObjectTooLarge indicates a GCS object exceeded the caller's size cap.
	ErrObjectTooLarge = errors.New("cloudrunner: GCS object exceeds size cap")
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

// Dispatcher abstracts Cloud Run Job dispatch, status polling, and GCS object I/O.
type Dispatcher interface {
	Dispatch(ctx context.Context, spec RunnerSpec, req EpisodeRequest) (ExecutionRef, error)
	Poll(ctx context.Context, spec RunnerSpec, execName string) (ExecutionStatus, error)
	FetchResult(ctx context.Context, spec RunnerSpec, resultURI string) (*EpisodeResult, error)
	FetchObject(ctx context.Context, spec RunnerSpec, gcsURI string, maxBytes int64) ([]byte, error)
	UploadObject(ctx context.Context, spec RunnerSpec, objectPath, contentType string, data []byte) (string, error)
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

type tokenInvalidator interface {
	Invalidate(failedToken string)
}

type defaultTokenSource struct {
	mu          sync.Mutex
	refreshMu   sync.Mutex
	cached      string
	expires     time.Time
	now         func() time.Time
	ttl         time.Duration
	fetchGcloud func(ctx context.Context) (string, error)
}

// NewDefaultTokenSource returns the default GCP OAuth2 bearer token source
// (WORLD_GCP_ACCESS_TOKEN env override, Cloud Run metadata server when in-container,
// or gcloud auth print-access-token).
func NewDefaultTokenSource() TokenSource {
	return newDefaultTokenSource()
}

func newDefaultTokenSource() *defaultTokenSource {
	return &defaultTokenSource{
		now: time.Now,
		ttl: defaultTokenCacheTTL,
	}
}

// Invalidate drops the cached token if it still matches failedToken so the next
// Token call refreshes immediately (e.g. after an HTTP 401 Unauthorized).
func (s *defaultTokenSource) Invalidate(failedToken string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	if failedToken == "" || s.cached == failedToken {
		s.cached = ""
		s.expires = time.Time{}
	}
	s.mu.Unlock()
}

func (s *defaultTokenSource) currentTime() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

func (s *defaultTokenSource) Token(ctx context.Context) (string, error) {
	if tok := strings.TrimSpace(os.Getenv(gcpAccessTokenEnvName)); tok != "" {
		return tok, nil
	}
	now := s.currentTime()
	s.mu.Lock()
	if s.cached != "" && now.Before(s.expires) {
		tok := s.cached
		s.mu.Unlock()
		return tok, nil
	}
	s.mu.Unlock()

	// Single-flight refresh: serialize cold gcloud/metadata fetches so
	// concurrent Cloud Run dispatches and polls never stampede into parallel
	// Python gcloud subprocesses under host CPU load.
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()

	now = s.currentTime()
	s.mu.Lock()
	if s.cached != "" && now.Before(s.expires) {
		tok := s.cached
		s.mu.Unlock()
		return tok, nil
	}
	s.mu.Unlock()

	if shouldUseMetadataServer() {
		tok, err := fetchMetadataAccessToken(ctx)
		if err == nil && tok != "" {
			s.cacheToken(tok, s.currentTime())
			return tok, nil
		}
		if os.Getenv(gcpMetadataURLEnvName) != "" {
			return "", err
		}
	}

	var (
		tok string
		err error
	)
	if s.fetchGcloud != nil {
		tok, err = s.fetchGcloud(ctx)
	} else {
		tok, err = fetchGcloudAccessToken(ctx)
	}
	if err != nil {
		return "", err
	}
	tok = strings.TrimSpace(tok)
	if tok == "" {
		return "", errors.New("cloudrunner: gcloud auth print-access-token returned empty token")
	}
	s.cacheToken(tok, s.currentTime())
	return tok, nil
}

func fetchGcloudAccessToken(ctx context.Context) (string, error) {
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
	return strings.TrimSpace(string(stdout)), nil
}

func (s *defaultTokenSource) cacheToken(tok string, now time.Time) {
	ttl := s.ttl
	if ttl <= 0 {
		ttl = defaultTokenCacheTTL
	}
	s.mu.Lock()
	s.cached = tok
	s.expires = now.Add(ttl)
	s.mu.Unlock()
}

func shouldUseMetadataServer() bool {
	return strings.TrimSpace(os.Getenv(gcpMetadataURLEnvName)) != "" ||
		strings.TrimSpace(os.Getenv("CLOUD_RUN_EXECUTION")) != "" ||
		strings.TrimSpace(os.Getenv("CLOUD_RUN_JOB")) != "" ||
		strings.TrimSpace(os.Getenv("K_SERVICE")) != ""
}

func fetchMetadataAccessToken(ctx context.Context) (string, error) {
	endpoint := strings.TrimSpace(os.Getenv(gcpMetadataURLEnvName))
	if endpoint == "" {
		endpoint = defaultMetadataURL
	}
	reqCtx, cancel := context.WithTimeout(ctx, metadataTokenTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", fmt.Errorf("cloudrunner: build metadata token request: %w", err)
	}
	req.Header.Set("Metadata-Flavor", "Google")
	resp, err := (&http.Client{Timeout: metadataTokenTimeout}).Do(req)
	if err != nil {
		return "", fmt.Errorf("cloudrunner: metadata token request failed: %w", err)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, tokenProbeMaxStdout))
	_ = resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("cloudrunner: metadata token HTTP %d: %s", resp.StatusCode, clipErrorBody(body))
	}
	var payload struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", fmt.Errorf("cloudrunner: parse metadata token response: %w", err)
	}
	tok := strings.TrimSpace(payload.AccessToken)
	if tok == "" {
		return "", errors.New("cloudrunner: metadata server returned empty access_token")
	}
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

func (c *GCPClient) invalidateToken(failedToken string) bool {
	if c == nil || c.TokenSource == nil {
		return false
	}
	inv, ok := c.TokenSource.(tokenInvalidator)
	if !ok {
		return false
	}
	inv.Invalidate(failedToken)
	return true
}

func isHTTP401Err(err error) bool {
	return err != nil && strings.Contains(err.Error(), "HTTP 401:")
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
	Args []string `json:"args,omitempty"`
	Env  []envVar `json:"env"`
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
	if _, err := UploadGCSBytes(ctx, c.httpClient(), token, c.gcsBase(), spec.GCSBucket, reqObjPath, "application/json", reqBody); err != nil {
		if isHTTP401Err(err) && c.invalidateToken(token) {
			if fresh, tokErr := c.bearerToken(ctx); tokErr == nil {
				token = fresh
				_, err = UploadGCSBytes(ctx, c.httpClient(), token, c.gcsBase(), spec.GCSBucket, reqObjPath, "application/json", reqBody)
			}
		}
		if err != nil {
			return ExecutionRef{}, fmt.Errorf("cloudrunner: upload request.json to GCS: %w", err)
		}
	}

	// 2. Trigger Cloud Run Job execution via Jobs v2 :run API.
	override := containerOverride{
		Env: []envVar{
			{Name: "WORLD_EPISODE_URI", Value: requestURI},
			{Name: "WORLD_EPISODE_ID", Value: req.EpisodeID},
		},
	}
	if len(spec.ContainerArgs) > 0 {
		override.Args = append([]string(nil), spec.ContainerArgs...)
	}
	runPayload := runJobRequest{
		Overrides: runJobOverrides{
			ContainerOverrides: []containerOverride{override},
			Timeout:            fmt.Sprintf("%ds", spec.EffectiveTimeoutS()),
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
	var (
		runRespBody []byte
		runStatus   int
	)
	for attempt := 0; attempt < 2; attempt++ {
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
		runStatus = runResp.StatusCode
		runRespBody, _ = io.ReadAll(io.LimitReader(runResp.Body, maxControlBodyBytes))
		_ = runResp.Body.Close()
		if runStatus == http.StatusUnauthorized && attempt == 0 && c.invalidateToken(token) {
			if fresh, tokErr := c.bearerToken(ctx); tokErr == nil {
				token = fresh
				continue
			}
		}
		break
	}
	if runStatus < 200 || runStatus >= 300 {
		return ExecutionRef{}, fmt.Errorf("cloudrunner: Cloud Run :run HTTP %d: %s", runStatus, clipErrorBody(runRespBody))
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
	var (
		body   []byte
		status int
	)
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, pollURL, nil)
		if err != nil {
			return ExecutionStatus{}, fmt.Errorf("cloudrunner: build poll request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := c.httpClient().Do(req)
		if err != nil {
			return ExecutionStatus{}, fmt.Errorf("cloudrunner: poll execution: %w", err)
		}
		status = resp.StatusCode
		body, _ = io.ReadAll(io.LimitReader(resp.Body, maxControlBodyBytes))
		_ = resp.Body.Close()
		if status == http.StatusUnauthorized && attempt == 0 && c.invalidateToken(token) {
			if fresh, tokErr := c.bearerToken(ctx); tokErr == nil {
				token = fresh
				continue
			}
		}
		break
	}
	if status < 200 || status >= 300 {
		return ExecutionStatus{}, fmt.Errorf("cloudrunner: Cloud Run poll HTTP %d: %s", status, clipErrorBody(body))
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

// FetchGCSBytes downloads a GCS object via the GCS JSON media API, enforcing
// strict gs:// URI validation and a hard maxBytes size cap.
func FetchGCSBytes(ctx context.Context, httpClient *http.Client, token, gcsBase, gcsURI string, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		return nil, fmt.Errorf("cloudrunner: maxBytes must be positive, got %d", maxBytes)
	}
	bucket, objectPath, err := ParseGCSURI(gcsURI)
	if err != nil {
		return nil, err
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("cloudrunner: empty bearer token")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultHTTPTimeout}
	}
	base := strings.TrimRight(strings.TrimSpace(gcsBase), "/")
	if base == "" {
		base = DefaultGCSBase
	}

	downloadURL := fmt.Sprintf("%s/storage/v1/b/%s/o/%s?alt=media",
		base,
		url.PathEscape(bucket),
		url.PathEscape(objectPath),
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return nil, fmt.Errorf("cloudrunner: build GCS download request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cloudrunner: download %s from GCS: %w", gcsURI, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("%w: %s", ErrObjectNotFound, gcsURI)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxControlBodyBytes))
		return nil, fmt.Errorf("cloudrunner: GCS download HTTP %d: %s", resp.StatusCode, clipErrorBody(errBody))
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("cloudrunner: read GCS object %s: %w", gcsURI, err)
	}
	if int64(len(raw)) > maxBytes {
		return nil, fmt.Errorf("%w (%d bytes limit)", ErrObjectTooLarge, maxBytes)
	}
	return raw, nil
}

// UploadGCSBytes uploads raw bytes to GCS via the JSON media upload API and
// returns the validated gs://<bucket>/<objectPath> URI.
func UploadGCSBytes(ctx context.Context, httpClient *http.Client, token, gcsBase, bucket, objectPath, contentType string, data []byte) (string, error) {
	uri, err := GCSURI(bucket, objectPath)
	if err != nil {
		return "", err
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", errors.New("cloudrunner: empty bearer token")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultHTTPTimeout}
	}
	base := strings.TrimRight(strings.TrimSpace(gcsBase), "/")
	if base == "" {
		base = DefaultGCSBase
	}
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/octet-stream"
	}

	uploadURL := fmt.Sprintf("%s/upload/storage/v1/b/%s/o?uploadType=media&name=%s",
		base,
		url.PathEscape(bucket),
		url.QueryEscape(objectPath),
	)
	upReq, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("cloudrunner: build GCS upload request: %w", err)
	}
	upReq.Header.Set("Authorization", "Bearer "+token)
	upReq.Header.Set("Content-Type", contentType)

	upResp, err := httpClient.Do(upReq)
	if err != nil {
		return "", fmt.Errorf("cloudrunner: upload %s to GCS: %w", uri, err)
	}
	upRespBody, _ := io.ReadAll(io.LimitReader(upResp.Body, maxControlBodyBytes))
	_ = upResp.Body.Close()
	if upResp.StatusCode < 200 || upResp.StatusCode >= 300 {
		return "", fmt.Errorf("cloudrunner: GCS upload HTTP %d: %s", upResp.StatusCode, clipErrorBody(upRespBody))
	}
	return uri, nil
}

// FetchObject validates same-bucket confinement against spec.GCSBucket,
// enforces maxBytes, and downloads the GCS object via the GCS JSON media API.
func (c *GCPClient) FetchObject(ctx context.Context, spec RunnerSpec, gcsURI string, maxBytes int64) ([]byte, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	if !spec.IsCloudRun() {
		return nil, fmt.Errorf("cloudrunner: fetch object requires cloud_run runner, got %q", spec.Kind)
	}
	bucket, _, err := ParseGCSURI(gcsURI)
	if err != nil {
		return nil, err
	}
	if bucket != spec.GCSBucket {
		return nil, fmt.Errorf("cloudrunner: object URI bucket %q does not match runner gcs_bucket %q", bucket, spec.GCSBucket)
	}
	token, err := c.bearerToken(ctx)
	if err != nil {
		return nil, err
	}
	data, err := FetchGCSBytes(ctx, c.httpClient(), token, c.gcsBase(), gcsURI, maxBytes)
	if isHTTP401Err(err) && c.invalidateToken(token) {
		if fresh, tokErr := c.bearerToken(ctx); tokErr == nil {
			return FetchGCSBytes(ctx, c.httpClient(), fresh, c.gcsBase(), gcsURI, maxBytes)
		}
	}
	return data, err
}

// UploadObject uploads raw bytes into spec.GCSBucket at objectPath and returns
// the canonical gs://<bucket>/<objectPath> URI.
func (c *GCPClient) UploadObject(ctx context.Context, spec RunnerSpec, objectPath, contentType string, data []byte) (string, error) {
	if err := spec.Validate(); err != nil {
		return "", err
	}
	if !spec.IsCloudRun() {
		return "", fmt.Errorf("cloudrunner: upload object requires cloud_run runner, got %q", spec.Kind)
	}
	token, err := c.bearerToken(ctx)
	if err != nil {
		return "", err
	}
	uri, err := UploadGCSBytes(ctx, c.httpClient(), token, c.gcsBase(), spec.GCSBucket, objectPath, contentType, data)
	if isHTTP401Err(err) && c.invalidateToken(token) {
		if fresh, tokErr := c.bearerToken(ctx); tokErr == nil {
			return UploadGCSBytes(ctx, c.httpClient(), fresh, c.gcsBase(), spec.GCSBucket, objectPath, contentType, data)
		}
	}
	return uri, err
}

// FetchResult downloads and strictly decodes result.json from GCS, enforcing
// same-bucket confinement and a 4 MiB maximum size cap.
func (c *GCPClient) FetchResult(ctx context.Context, spec RunnerSpec, resultURI string) (*EpisodeResult, error) {
	raw, err := c.FetchObject(ctx, spec, resultURI, MaxResultBytes)
	if err != nil {
		if errors.Is(err, ErrObjectNotFound) {
			return nil, fmt.Errorf("%w: %s", ErrResultNotFound, resultURI)
		}
		if errors.Is(err, ErrObjectTooLarge) {
			return nil, fmt.Errorf("%w (%d bytes limit)", ErrResultTooLarge, MaxResultBytes)
		}
		return nil, err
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
