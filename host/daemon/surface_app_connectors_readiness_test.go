package daemon

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/ailworker"
	"github.com/sunholo-data/ailang-world/host/connector"
)

func TestExtractSentryOrgSlugsFormats(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want []string
	}{
		{
			name: "json_array_in_content_text",
			raw:  `{"content":[{"type":"text","text":"[{\"slug\":\"sunholo\",\"name\":\"Sunholo\"}]"}]}`,
			want: []string{"sunholo"},
		},
		{
			name: "structured_content_multiple",
			raw:  `{"structuredContent":{"organizations":[{"slug":"org-a"},{"slug":"org-b"}]}}`,
			want: []string{"org-a", "org-b"},
		},
		{
			name: "markdown_text_slugs",
			raw:  `{"content":[{"type":"text","text":"# Organizations\n- **Slug**: ` + "`my-sentry-org`" + `\n"}]}`,
			want: []string{"my-sentry-org"},
		},
		{
			name: "empty_array",
			raw:  `{"content":[{"type":"text","text":"[]"}]}`,
			want: nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := extractSentryOrgSlugs(tc.raw)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("extractSentryOrgSlugs = %v, want %v", got, tc.want)
			}
		})
	}
}

// Regression (Item 2 + Item 4):
//   - Placeholder BIGQUERY_PROJECT or <SENTRY_TOKEN> is refused with 412 NotSetUp
//     before any upstream call is made.
//   - Upstream MCPToolError (`isError: true`) is persisted as status="error"
//     (never "ok"), returned in reply.Error, and recorded in verify state.
func TestSurfaceConnectorReadinessRefusalAndIsErrorFailureRecording(t *testing.T) {
	if _, err := ailworker.ResolveAilangBin(); err != nil {
		t.Skipf("pinned ailang binary unavailable in sandbox: %v", err)
	}

	connDir := t.TempDir()
	secretDir := t.TempDir()

	// 1. BigQuery with placeholder BIGQUERY_PROJECT -> refused before calling upstream.
	adcPath := filepath.Join(secretDir, "adc.json")
	if err := os.WriteFile(adcPath, []byte(`{"type":"authorized_user"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	writeTestConnectorJSON(t, connDir, "bigquery.connector.json", map[string]any{
		"schema":    connector.SchemaV1,
		"name":      "bigquery",
		"transport": connector.TransportStdio,
		"command":   []string{"/bin/sh"},
		"env":       map[string]string{"BIGQUERY_PROJECT": "your-gcp-project-id"},
		"secrets": map[string]any{
			"GOOGLE_APPLICATION_CREDENTIALS": map[string]any{
				"provider": connector.SecretProviderFile0600Path,
				"path":     adcPath,
			},
		},
		"tools": map[string]any{
			"execute_sql": map[string]any{"mode": connector.ModeRead},
		},
	})

	_, h := newSurfaceConnectorTestDaemon(t, connDir)
	calledUpstream := false
	prevFn := surfaceConnectorCallFn
	surfaceConnectorCallFn = func(ctx context.Context, cfg *connector.Config, toolName string, args map[string]any) (*connector.CallRecord, error) {
		calledUpstream = true
		return nil, &connector.MCPToolError{Connector: cfg.Name, Tool: toolName, Message: "ProjectId must be non-empty"}
	}
	t.Cleanup(func() { surfaceConnectorCallFn = prevFn })

	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/connectors/call",
		strings.NewReader(`{"connector":"bigquery","tool":"execute_sql","args":{"sql":"SELECT 1"}}`))
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusPreconditionFailed {
		t.Fatalf("placeholder BIGQUERY_PROJECT status=%d body=%s, want 412", rec.Code, rec.Body.String())
	}
	if calledUpstream {
		t.Fatal("upstream must never be called when readiness fails")
	}
	if !strings.Contains(rec.Body.String(), "env.BIGQUERY_PROJECT") {
		t.Fatalf("expected exact field env.BIGQUERY_PROJECT in refusal: %s", rec.Body.String())
	}

	// 2. Fix BIGQUERY_PROJECT -> call reaches upstream -> upstream returns MCPToolError -> run recorded as status="error".
	writeTestConnectorJSON(t, connDir, "bigquery.connector.json", map[string]any{
		"schema":    connector.SchemaV1,
		"name":      "bigquery",
		"transport": connector.TransportStdio,
		"command":   []string{"/bin/sh"},
		"env":       map[string]string{"BIGQUERY_PROJECT": "real-gcp-proj-42"},
		"secrets": map[string]any{
			"GOOGLE_APPLICATION_CREDENTIALS": map[string]any{
				"provider": connector.SecretProviderFile0600Path,
				"path":     adcPath,
			},
		},
		"tools": map[string]any{
			"execute_sql": map[string]any{"mode": connector.ModeRead},
		},
	})

	req2 := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/connectors/call",
		strings.NewReader(`{"connector":"bigquery","tool":"execute_sql","args":{"sql":"SELECT 1"}}`))
	req2.Header.Set("Origin", "http://localhost:7644")
	req2.Header.Set("Sec-Fetch-Site", "same-origin")
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 envelope with failed run record, got %d: %s", rec2.Code, rec2.Body.String())
	}
	var reply surfaceAppConnectorCallReply
	if err := json.Unmarshal(rec2.Body.Bytes(), &reply); err != nil {
		t.Fatalf("decode reply: %v", err)
	}
	if reply.Run.Status != "error" || !strings.Contains(reply.Error, "ProjectId must be non-empty") {
		t.Fatalf("failed MCP call must record status=error with upstream message, got run=%+v err=%q", reply.Run, reply.Error)
	}
	vrec := connector.ReadVerifyRecord(connDir, "bigquery", "")
	if vrec.LastStatus != "error" || !strings.Contains(vrec.LastError, "ProjectId must be non-empty") {
		t.Fatalf("verify state did not record last error: %+v", vrec)
	}
}
