package daemon

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBuildLoopbackSurfaceScreenshotURL(t *testing.T) {
	got, err := buildLoopbackSurfaceScreenshotURL("127.0.0.1:7649", "/surface", "", "#apps/files")
	if err != nil {
		t.Fatalf("valid /surface#apps/files failed: %v", err)
	}
	if got != "http://127.0.0.1:7649/surface#apps/files" {
		t.Fatalf("got %q, want http://127.0.0.1:7649/surface#apps/files", got)
	}

	got, err = buildLoopbackSurfaceScreenshotURL("", "/surface/repos", "?preset=world-ui-polish", "")
	if err != nil {
		t.Fatalf("valid /surface/repos failed: %v", err)
	}
	if got != "http://127.0.0.1:7644/surface/repos?preset=world-ui-polish" {
		t.Fatalf("got %q", got)
	}

	badCases := []struct {
		name, path, search, hash string
	}{
		{"arbitrary_path", "/v1/commit", "", ""},
		{"traversal", "/surface/../v1/commit", "", ""},
		{"bad_search", "/surface", "preset=foo", ""},
		{"space_in_hash", "/surface", "", "#apps files"},
		{"ctrl_in_hash", "/surface", "", "#apps\nfoo"},
		{"backslash_in_hash", "/surface", "", `#apps\files`},
	}
	for _, tc := range badCases {
		if _, err := buildLoopbackSurfaceScreenshotURL("127.0.0.1:7644", tc.path, tc.search, tc.hash); err == nil {
			t.Errorf("%s: expected error for (%q, %q, %q)", tc.name, tc.path, tc.search, tc.hash)
		}
	}
}

func TestHandleSurfaceAssistantScreenshot(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	h := d.Handler()

	fakePNG := append(append([]byte{}, assistantPNGMagic...), []byte("fake-png-payload")...)
	var seenURL string
	var seenW, seenH int
	d.assistantScreenshotRunner = func(_ context.Context, url string, w, h int) ([]byte, error) {
		seenURL, seenW, seenH = url, w, h
		return fakePNG, nil
	}

	// Happy path (through full d.Handler() + approvalRoute)
	body := `{"pathname":"/surface","hash":"#apps/files","width":1440,"height":900}`
	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/assistant/screenshot", strings.NewReader(body))
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var reply surfaceAssistantScreenshotReply
	if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil {
		t.Fatalf("unmarshal reply: %v", err)
	}
	if !reply.OK || reply.Schema != SurfaceAssistantScreenshotSchema {
		t.Fatalf("unexpected reply: %+v", reply)
	}
	if seenW != assistantScreenshotMaxW || seenH != 900 {
		t.Fatalf("expected clamped dims (%d, 900), got (%d, %d)", assistantScreenshotMaxW, seenW, seenH)
	}
	if !strings.HasSuffix(seenURL, "/surface#apps/files") {
		t.Fatalf("unexpected target url %q", seenURL)
	}
	decoded, err := base64.StdEncoding.DecodeString(reply.PNGB64)
	if err != nil || !bytes.Equal(decoded, fakePNG) {
		t.Fatalf("png_b64 mismatch: err=%v len=%d", err, len(decoded))
	}

	// Rejects Cookie header
	cookieReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/assistant/screenshot", strings.NewReader(body))
	cookieReq.Host = "localhost:7644"
	cookieReq.Header.Set("Origin", "http://localhost:7644")
	cookieReq.Header.Set("Content-Type", "application/json")
	cookieReq.Header.Set("Cookie", "sid=abc")
	cookieRec := httptest.NewRecorder()
	h.ServeHTTP(cookieRec, cookieReq)
	if cookieRec.Code != http.StatusForbidden {
		t.Fatalf("cookie request status=%d, want 403", cookieRec.Code)
	}

	// Rejects disallowed route
	badPathReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/assistant/screenshot", strings.NewReader(`{"pathname":"/v1/commit"}`))
	badPathReq.Host = "localhost:7644"
	badPathReq.Header.Set("Origin", "http://localhost:7644")
	badPathReq.Header.Set("Content-Type", "application/json")
	badPathRec := httptest.NewRecorder()
	h.ServeHTTP(badPathRec, badPathReq)
	if badPathRec.Code != http.StatusBadRequest {
		t.Fatalf("bad path status=%d, want 400", badPathRec.Code)
	}

	// Runner unavailable -> 503
	d.assistantScreenshotRunner = func(_ context.Context, _ string, _, _ int) ([]byte, error) {
		return nil, errors.New("headless Chrome/Chromium binary not found")
	}
	unavailReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/assistant/screenshot", strings.NewReader(`{"pathname":"/surface"}`))
	unavailReq.Host = "localhost:7644"
	unavailReq.Header.Set("Origin", "http://localhost:7644")
	unavailReq.Header.Set("Content-Type", "application/json")
	unavailRec := httptest.NewRecorder()
	h.ServeHTTP(unavailRec, unavailReq)
	if unavailRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unavailable status=%d, want 503", unavailRec.Code)
	}

	// Non-PNG bytes -> 502
	d.assistantScreenshotRunner = func(_ context.Context, _ string, _, _ int) ([]byte, error) {
		return []byte("not-a-png"), nil
	}
	badPNGReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/assistant/screenshot", strings.NewReader(`{"pathname":"/surface"}`))
	badPNGReq.Host = "localhost:7644"
	badPNGReq.Header.Set("Origin", "http://localhost:7644")
	badPNGReq.Header.Set("Content-Type", "application/json")
	badPNGRec := httptest.NewRecorder()
	h.ServeHTTP(badPNGRec, badPNGReq)
	if badPNGRec.Code != http.StatusBadGateway {
		t.Fatalf("non-PNG status=%d, want 502", badPNGRec.Code)
	}
}
