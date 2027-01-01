package cloudrunner

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type tokenTestRoundTripFunc func(*http.Request) (*http.Response, error)

func (f tokenTestRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDefaultTokenSourceSingleFlightAndCacheTTL(t *testing.T) {
	t.Setenv(gcpAccessTokenEnvName, "")
	t.Setenv(gcpMetadataURLEnvName, "")
	t.Setenv("CLOUD_RUN_EXECUTION", "")
	t.Setenv("CLOUD_RUN_JOB", "")
	t.Setenv("K_SERVICE", "")

	var calls atomic.Int32
	var nowMu sync.Mutex
	cur := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	src := newDefaultTokenSource()
	src.now = func() time.Time {
		nowMu.Lock()
		defer nowMu.Unlock()
		return cur
	}
	src.fetchGcloud = func(ctx context.Context) (string, error) {
		n := calls.Add(1)
		time.Sleep(40 * time.Millisecond)
		if n == 1 {
			return "tok-first", nil
		}
		return "tok-second", nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 8 concurrent callers on an empty cache must share a single gcloud fetch.
	const n = 8
	var wg sync.WaitGroup
	results := make([]string, n)
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx], errs[idx] = src.Token(ctx)
		}(i)
	}
	wg.Wait()
	for i := 0; i < n; i++ {
		if errs[i] != nil || results[i] != "tok-first" {
			t.Fatalf("goroutine %d = (%q, %v), want (tok-first, nil)", i, results[i], errs[i])
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("concurrent cold Token() calls invoked fetchGcloud %d times, want 1", got)
	}

	// Still cached at +44m.
	nowMu.Lock()
	cur = cur.Add(44 * time.Minute)
	nowMu.Unlock()
	tok, err := src.Token(ctx)
	if err != nil || tok != "tok-first" || calls.Load() != 1 {
		t.Fatalf("at +44m: tok=%q err=%v calls=%d, want cached tok-first", tok, err, calls.Load())
	}

	// Refreshes after 45m TTL.
	nowMu.Lock()
	cur = cur.Add(2 * time.Minute)
	nowMu.Unlock()
	tok, err = src.Token(ctx)
	if err != nil || tok != "tok-second" || calls.Load() != 2 {
		t.Fatalf("at +46m: tok=%q err=%v calls=%d, want refreshed tok-second", tok, err, calls.Load())
	}
}

func TestGCPClientPollRetriesOnceOn401WithRefreshedToken(t *testing.T) {
	t.Setenv(gcpAccessTokenEnvName, "")
	t.Setenv(gcpMetadataURLEnvName, "")
	t.Setenv("CLOUD_RUN_EXECUTION", "")
	t.Setenv("CLOUD_RUN_JOB", "")
	t.Setenv("K_SERVICE", "")

	var fetchCount atomic.Int32
	src := newDefaultTokenSource()
	src.fetchGcloud = func(ctx context.Context) (string, error) {
		if fetchCount.Add(1) == 1 {
			return "stale-tok", nil
		}
		return "fresh-tok", nil
	}

	var authSeen []string
	client := &GCPClient{
		TokenSource: src,
		APIBase:     "https://run.test",
		GCSBase:     "https://storage.test",
		HTTPClient: &http.Client{
			Transport: tokenTestRoundTripFunc(func(r *http.Request) (*http.Response, error) {
				auth := r.Header.Get("Authorization")
				authSeen = append(authSeen, auth)
				if auth == "Bearer stale-tok" {
					return &http.Response{
						StatusCode: http.StatusUnauthorized,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(`{"error":{"message":"invalid credentials"}}`)),
					}, nil
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"name":"projects/test-proj-123/locations/europe-west1/jobs/world-exec/executions/exec-1","conditions":[{"type":"Completed","state":"CONDITION_SUCCEEDED"}]}`)),
				}, nil
			}),
		},
	}

	spec := RunnerSpec{
		Kind:      RunnerKindCloudRun,
		Project:   "test-proj-123",
		Region:    "europe-west1",
		Job:       "world-exec",
		GCSBucket: "test-bucket-123",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	st, err := client.Poll(ctx, spec, "projects/test-proj-123/locations/europe-west1/jobs/world-exec/executions/exec-1")
	if err != nil {
		t.Fatalf("Poll with 401 refresh error = %v", err)
	}
	if st.State != StateSucceeded {
		t.Fatalf("Poll state = %q, want %q", st.State, StateSucceeded)
	}
	if fetchCount.Load() != 2 || len(authSeen) != 2 || authSeen[0] != "Bearer stale-tok" || authSeen[1] != "Bearer fresh-tok" {
		t.Fatalf("unexpected retry sequence: fetchCount=%d authSeen=%v", fetchCount.Load(), authSeen)
	}
}
