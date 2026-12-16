package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func newSameOriginAgentQRequest(t *testing.T, body string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/agentq/run", strings.NewReader(body))
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestSurfaceAgentQAllFiveQueriesAndArtifacts(t *testing.T) {
	cases := []struct {
		name         string
		body         string
		wantArgs     []string
		mockStdout   string
		wantAction   string
		wantInputSub string
		wantCols     []string
	}{
		{
			name:         "weekly",
			body:         `{"query":"weekly","since":"2026-09-14"}`,
			wantArgs:     []string{"weekly", "--local", "--json", "--since", "2026-09-14"},
			mockStdout:   `[{"week":"2026-09-14","interactive":1787145,"automated":0,"eval":0,"total":1787145,"sessions":27}]`,
			wantAction:   "weekly",
			wantInputSub: "since=2026-09-14",
			wantCols:     []string{"week", "interactive", "automated", "eval", "total", "sessions"},
		},
		{
			name:         "projects",
			body:         `{"query":"projects","since":"2026-10-01","class":"interactive","limit":25}`,
			wantArgs:     []string{"projects", "--local", "--json", "--since", "2026-10-01", "--class", "interactive", "--limit", "25"},
			mockStdout:   `[{"repo":"ailang-world","output":65846994,"input":71552953,"cache_read":28060799690,"sessions":514,"first":"2026-09-21","last":"2026-12-14"}]`,
			wantAction:   "projects",
			wantInputSub: "class=interactive",
			wantCols:     []string{"repo", "output", "input", "cache_read", "sessions", "first", "last"},
		},
		{
			name:         "models_default_limit",
			body:         `{"query":"models"}`,
			wantArgs:     []string{"models", "--local", "--json", "--limit", "50"},
			mockStdout:   `[{"tool":"claude","model":"claude-opus-5-5","calls":315910,"output":202265679,"input":650579,"cache_read":77399053788}]`,
			wantAction:   "models",
			wantInputSub: "limit=50",
			wantCols:     []string{"tool", "model", "calls", "output", "input", "cache_read"},
		},
		{
			name:         "sessions",
			body:         `{"query":"sessions","repo":"ailang-world","since":"2026-12-01","limit":10}`,
			wantArgs:     []string{"sessions", "--local", "--json", "--since", "2026-12-01", "--repo", "ailang-world", "--limit", "10"},
			mockStdout:   `[{"started":"2026-12-14 23:57","host":"studio","tool":"claude","class":"automated","launch":"sdk-cli","model":"claude-opus-5-5","calls":176,"output":122812,"session_id":"80C155A9-FAEB"}]`,
			wantAction:   "sessions",
			wantInputSub: "repo=ailang-world",
			wantCols:     []string{"started", "host", "tool", "model", "class", "launch", "calls", "output", "session_id"},
		},
		{
			name:         "grep",
			body:         `{"query":"grep","text":"docparse","repo":"ailang-world","limit":5}`,
			wantArgs:     []string{"grep", "--local", "--json", "--text", "docparse", "--repo", "ailang-world", "--limit", "5"},
			mockStdout:   `[{"ts":"2026-12-15 02:40","month":"2026-12","host":"studio","tool":"claude","type":"assistant","session":"8336b83f","context":"pipe | and\nnewline"}]`,
			wantAction:   "grep",
			wantInputSub: `"docparse"`,
			wantCols:     []string{"ts", "month", "host", "tool", "type", "session", "context"},
		},
	}

	d := newAppRunsTestDaemon(t)
	h := d.Handler()

	var lastRunID string
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotArgs []string
			d.agentqRunner = func(_ context.Context, _ string, args []string) ([]byte, error) {
				gotArgs = append([]string(nil), args...)
				return []byte(tc.mockStdout), nil
			}

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, newSameOriginAgentQRequest(t, tc.body))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
			}

			if !reflect.DeepEqual(gotArgs, tc.wantArgs) {
				t.Fatalf("CLI args = %v, want %v", gotArgs, tc.wantArgs)
			}

			var run AppRunRecord
			if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil {
				t.Fatalf("decode run: %v", err)
			}
			if run.Schema != AppRunSchema || run.App != "agentq" || run.Action != tc.wantAction || run.Status != "ok" {
				t.Fatalf("unexpected run header: %+v", run)
			}
			if !appRunIDRe.MatchString(run.ID) {
				t.Fatalf("invalid run ID %q", run.ID)
			}
			if len(run.Inputs) != 1 || !strings.Contains(run.Inputs[0].Name, tc.wantInputSub) {
				t.Fatalf("unexpected inputs: %+v", run.Inputs)
			}
			if len(run.Outputs) != 3 {
				t.Fatalf("outputs len = %d, want 3: %+v", len(run.Outputs), run.Outputs)
			}
			gotNames := []string{run.Outputs[0].Name, run.Outputs[1].Name, run.Outputs[2].Name}
			wantNames := []string{"results.json", "results.csv", "results.md"}
			if !reflect.DeepEqual(gotNames, wantNames) {
				t.Fatalf("output names = %v, want %v", gotNames, wantNames)
			}

			// Verify CSV header order via blob endpoint.
			csvArt := run.Outputs[1]
			blobReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644"+csvArt.DownloadURL, nil)
			blobReq.Host = "localhost:7644"
			blobRec := httptest.NewRecorder()
			h.ServeHTTP(blobRec, blobReq)
			if blobRec.Code != http.StatusOK {
				t.Fatalf("GET CSV blob status = %d, want 200: %s", blobRec.Code, blobRec.Body.String())
			}
			wantSum := sha256.Sum256(blobRec.Body.Bytes())
			if got := blobRec.Header().Get("X-World-SHA256"); got != hex.EncodeToString(wantSum[:]) || got != csvArt.SHA256 {
				t.Fatalf("CSV sha mismatch: header=%q art=%q", got, csvArt.SHA256)
			}
			csvRows, err := csv.NewReader(bytes.NewReader(blobRec.Body.Bytes())).ReadAll()
			if err != nil {
				t.Fatalf("parse CSV artifact: %v", err)
			}
			if len(csvRows) != 2 {
				t.Fatalf("CSV row count = %d, want 2", len(csvRows))
			}
			if !reflect.DeepEqual(csvRows[0], tc.wantCols) {
				t.Fatalf("CSV columns = %v, want %v", csvRows[0], tc.wantCols)
			}

			// Verify Markdown preview escapes pipe and newline cleanly.
			if run.PreviewMarkdown == "" || run.PreviewJSON == "" {
				t.Fatalf("expected non-empty PreviewMarkdown and PreviewJSON")
			}
			if tc.name == "grep" {
				if !strings.Contains(run.PreviewMarkdown, `pipe \| and newline`) {
					t.Fatalf("expected escaped pipe/newline in markdown preview, got:\n%s", run.PreviewMarkdown)
				}
			}

			lastRunID = run.ID
		})
	}

	// Verify GET /surface/app-runs.json?app=agentq returns all 5 persisted runs.
	listReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/app-runs.json?app=agentq&limit=20", nil)
	listReq.Host = "localhost:7644"
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /surface/app-runs.json?app=agentq status = %d, want 200: %s", listRec.Code, listRec.Body.String())
	}
	var listResp surfaceAppRunsResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if listResp.Schema != SurfaceAppRunsSchema || len(listResp.Runs) != len(cases) {
		t.Fatalf("runs count = %d, want %d", len(listResp.Runs), len(cases))
	}
	if lastRunID == "" {
		t.Fatal("expected lastRunID to be populated")
	}
}

func TestSurfaceAgentQEmptyAndErrorRuns(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	h := d.Handler()

	t.Run("empty_array", func(t *testing.T) {
		d.agentqRunner = func(_ context.Context, _ string, _ []string) ([]byte, error) {
			return []byte("[]\n"), nil
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, newSameOriginAgentQRequest(t, `{"query":"weekly"}`))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		var run AppRunRecord
		if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil {
			t.Fatal(err)
		}
		if run.Status != "ok" || len(run.Outputs) != 3 {
			t.Fatalf("unexpected empty run: %+v", run)
		}
		if !strings.Contains(run.PreviewMarkdown, "No matching rows") {
			t.Fatalf("expected empty markdown notice, got %q", run.PreviewMarkdown)
		}
	})

	t.Run("runner_error_persisted", func(t *testing.T) {
		d.agentqRunner = func(_ context.Context, _ string, _ []string) ([]byte, error) {
			return nil, errors.New("duckdb archive locked")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, newSameOriginAgentQRequest(t, `{"query":"models"}`))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		var run AppRunRecord
		if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil {
			t.Fatal(err)
		}
		if run.Status != "error" || !strings.Contains(run.Error, "duckdb archive locked") {
			t.Fatalf("expected persisted error run, got %+v", run)
		}
	})
}

func TestSurfaceAgentQValidationAndSecurityRefusals(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	d.agentqRunner = func(_ context.Context, _ string, _ []string) ([]byte, error) {
		t.Fatal("agentqRunner must not be invoked on refused requests")
		return nil, nil
	}
	h := d.Handler()

	badPayloads := []struct {
		name string
		body string
	}{
		{"arbitrary_sql_refused", `{"query":"sql","text":"SELECT 1"}`},
		{"unknown_query", `{"query":"dump"}`},
		{"unknown_field", `{"query":"weekly","sql":"SELECT 1"}`},
		{"flag_injection_repo", `{"query":"sessions","repo":"--local"}`},
		{"flag_injection_text", `{"query":"grep","text":"-exec"}`},
		{"missing_repo_sessions", `{"query":"sessions"}`},
		{"missing_text_grep", `{"query":"grep"}`},
		{"text_too_long", `{"query":"grep","text":"` + strings.Repeat("a", 201) + `"}`},
		{"bad_since_format", `{"query":"weekly","since":"2026/09/14"}`},
		{"bad_since_calendar", `{"query":"weekly","since":"2026-02-31"}`},
		{"bad_class", `{"query":"projects","class":"admin"}`},
		{"limit_zero", `{"query":"models","limit":0}`},
		{"limit_over_max", `{"query":"models","limit":501}`},
		{"malformed_json", `{"query":`},
	}

	for _, tc := range badPayloads {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, newSameOriginAgentQRequest(t, tc.body))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: status = %d, want 400: %s", tc.name, rec.Code, rec.Body.String())
			}
		})
	}

	t.Run("query_params_refused", func(t *testing.T) {
		req := newSameOriginAgentQRequest(t, `{"query":"weekly"}`)
		req.URL.RawQuery = "extra=1"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("cookie_refused", func(t *testing.T) {
		req := newSameOriginAgentQRequest(t, `{"query":"weekly"}`)
		req.Header.Set("Cookie", "sid=abc")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("authorization_refused", func(t *testing.T) {
		req := newSameOriginAgentQRequest(t, `{"query":"weekly"}`)
		req.Header.Set("Authorization", "Bearer secret")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("cross_origin_refused", func(t *testing.T) {
		req := newSameOriginAgentQRequest(t, `{"query":"weekly"}`)
		req.Header.Set("Origin", "https://evil.example")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("cross_site_fetch_refused", func(t *testing.T) {
		req := newSameOriginAgentQRequest(t, `{"query":"weekly"}`)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("wrong_content_type_refused", func(t *testing.T) {
		req := newSameOriginAgentQRequest(t, `{"query":"weekly"}`)
		req.Header.Set("Content-Type", "text/plain")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("status = %d, want 415", rec.Code)
		}
	})

	t.Run("body_too_large_refused", func(t *testing.T) {
		huge := `{"query":"grep","text":"` + strings.Repeat("x", maxAgentQRequestBytes+100) + `"}`
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, newSameOriginAgentQRequest(t, huge))
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want 413", rec.Code)
		}
	})
}

func TestResolveAgentQBinary(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "agentq")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := resolveAgentQBinary("", "", []string{dir})
	if err != nil || got != bin {
		t.Fatalf("resolveAgentQBinary fallback = (%q, %v), want (%q, nil)", got, err, bin)
	}
	got, err = resolveAgentQBinary(bin, "", nil)
	if err != nil || got != bin {
		t.Fatalf("resolveAgentQBinary explicit = (%q, %v), want (%q, nil)", got, err, bin)
	}
	if _, err := resolveAgentQBinary(filepath.Join(dir, "missing"), "", nil); err == nil {
		t.Fatal("expected error for missing explicit binary")
	}
}
