package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSurfaceUIErrorObservabilityServerAndClient(t *testing.T) {
	var logBuf bytes.Buffer
	d := &Daemon{
		cfg: Config{
			ErrorLog:       &logBuf,
			SurfaceOrigins: []string{"https://studio.tail.ts.net:8453"},
		},
	}

	// 1. Server-side 4xx refusal through approvalRoute is automatically captured.
	wrapped := d.approvalRoute(func(w http.ResponseWriter, _ *http.Request, _ []string) {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "upload inputs without a session or cookie header")
	})
	req := httptest.NewRequest(http.MethodPost, "https://studio.tail.ts.net:8453/surface/app-inputs", nil)
	req.Host = "studio.tail.ts.net:8453"
	rec := httptest.NewRecorder()
	wrapped(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}

	// 2. Client-side error beacon via POST /surface/client-error.
	clientBody := `{"kind":"unhandledrejection","path":"/surface","message":"TypeError: cannot read foo"}`
	creq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:7644/surface/client-error", strings.NewReader(clientBody))
	creq.Host = "127.0.0.1:7644"
	crec := httptest.NewRecorder()
	d.handleSurfaceClientError(crec, creq, nil)
	if crec.Code != http.StatusNoContent {
		t.Fatalf("client-error status = %d, want 204: %s", crec.Code, crec.Body.String())
	}

	// 3. Cookie header on /surface/client-error is refused.
	badReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:7644/surface/client-error", strings.NewReader(clientBody))
	badReq.Header.Set("Cookie", "other=1")
	badRec := httptest.NewRecorder()
	d.handleSurfaceClientError(badRec, badReq, nil)
	if badRec.Code != http.StatusForbidden {
		t.Fatalf("cookie client-error status = %d, want 403", badRec.Code)
	}

	// 4. Both captured errors appear newest-first in /surface/resources.json and in errorLog.
	res := d.measureSurfaceResources(context.Background())
	if len(res.RecentUIErrors) != 2 {
		t.Fatalf("recent_ui_errors len = %d, want 2: %+v", len(res.RecentUIErrors), res.RecentUIErrors)
	}
	if res.RecentUIErrors[0].Source != "client" || !strings.Contains(res.RecentUIErrors[0].Message, "TypeError") {
		t.Fatalf("newest error = %+v, want client TypeError", res.RecentUIErrors[0])
	}
	if res.RecentUIErrors[1].Source != "server" || res.RecentUIErrors[1].Status != 403 || !strings.Contains(res.RecentUIErrors[1].Message, "cookie header") {
		t.Fatalf("second error = %+v, want server 403 cookie header", res.RecentUIErrors[1])
	}
	if !strings.Contains(logBuf.String(), "surface ui-error [server] POST /surface/app-inputs (403)") {
		t.Fatalf("errorLog missing server 403 entry:\n%s", logBuf.String())
	}
	if _, err := json.Marshal(res); err != nil {
		t.Fatalf("marshal resources: %v", err)
	}
}
