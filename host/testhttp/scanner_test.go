package testhttp

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type probeTransport func(*http.Request) (*http.Response, error)

func (f probeTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestScannerProbe(t *testing.T) {
	for _, tc := range []struct {
		name      string
		status    int
		increment int
		wantError string
	}{
		{name: "request", status: http.StatusNotFound},
		{name: "count", status: http.StatusNotFound, increment: 1, wantError: "scanner probe changed the request count"},
		{name: "status", status: http.StatusOK, wantError: "scanner probe status"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			count, sent := 0, 0
			client := &http.Client{Transport: probeTransport(func(req *http.Request) (*http.Response, error) {
				sent++
				count += tc.increment
				if req.Method != http.MethodGet || req.URL.Path != "/" || req.UserAgent() != "SunholoHome/1.0" {
					t.Errorf("scanner request = %s %s User-Agent %q", req.Method, req.URL.Path, req.UserAgent())
				}
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(""))}, nil
			})}
			err := probeScanner(client, "http://127.0.0.1:1234", func() int { return count })
			if sent != 1 {
				t.Fatalf("scanner transmitted %d requests, want 1", sent)
			}
			if tc.wantError == "" && err != nil || tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError)) {
				t.Fatalf("scanner error = %v, want %q", err, tc.wantError)
			}
		})
	}
}
