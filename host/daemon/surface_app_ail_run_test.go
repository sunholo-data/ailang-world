package daemon

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleSurfaceAppAILRun(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	h := d.Handler()

	// Rejects Cookie header
	cookieReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/run-ail", strings.NewReader(`{"app":"files","action":"describe"}`))
	cookieReq.Host = "localhost:7644"
	cookieReq.Header.Set("Origin", "http://localhost:7644")
	cookieReq.Header.Set("Content-Type", "application/json")
	cookieReq.Header.Set("Cookie", "sid=abc")
	cookieRec := httptest.NewRecorder()
	h.ServeHTTP(cookieRec, cookieReq)
	if cookieRec.Code != http.StatusForbidden {
		t.Fatalf("cookie status=%d, want 403", cookieRec.Code)
	}

	// Rejects invalid slug when ailang binary is available
	if d.resolveAssistantAilangBin() == "" {
		t.Skip("pinned ailang binary unavailable for live run-ail test")
	}

	badReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/run-ail", strings.NewReader(`{"app":"../evil","action":"describe"}`))
	badReq.Host = "localhost:7644"
	badReq.Header.Set("Origin", "http://localhost:7644")
	badReq.Header.Set("Sec-Fetch-Site", "same-origin")
	badReq.Header.Set("Content-Type", "application/json")
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("bad slug status=%d, want 400: %s", badRec.Code, badRec.Body.String())
	}

	// Live execution of embedded apps/files/app.ail via POST /surface/apps/run-ail
	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/run-ail", strings.NewReader(`{"app":"files","action":"export_plan","params":{"filename":"report.md","export_ext":".docx","content_bytes":2048,"chain_depth":0}}`))
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("run-ail status=%d body=%s", rec.Code, rec.Body.String())
	}
	var reply surfaceAppAILRunReply
	if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil {
		t.Fatalf("unmarshal reply: %v", err)
	}
	if reply.Schema != SurfaceAppAILRunSchema || !reply.Result.OK {
		t.Fatalf("unexpected reply: %+v", reply)
	}
	if reply.Result.Chain == nil || reply.Result.Chain.NextApp != "docparse" || reply.Result.Chain.TargetExt != ".docx" {
		t.Fatalf("expected docparse chain for .docx, got %+v", reply.Result.Chain)
	}
	if len(reply.Result.A2UICards) != 1 {
		t.Fatalf("expected 1 A2UI card from files/app.ail, got %d", len(reply.Result.A2UICards))
	}
}
