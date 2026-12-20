package daemon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	surfaceUIErrorRingMax    = 50
	surfaceClientErrorMaxB   = 4096
	surfaceClientRatePerMin  = 30
	surfaceUIErrorMsgMaxRune = 320
)

type surfaceUIError struct {
	At      string `json:"at"`
	Source  string `json:"source"` // "server" or "client"
	Method  string `json:"method,omitempty"`
	Path    string `json:"path,omitempty"`
	Status  int    `json:"status,omitempty"`
	Kind    string `json:"kind,omitempty"`
	Message string `json:"message"`
}

type surfaceUIErrorLog struct {
	mu           sync.Mutex
	entries      []surfaceUIError
	clientWindow time.Time
	clientCount  int
}

func (l *surfaceUIErrorLog) add(e surfaceUIError) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if e.At == "" {
		e.At = time.Now().UTC().Format(time.RFC3339)
	}
	e.Message = sanitizeUIErrorText(e.Message, surfaceUIErrorMsgMaxRune)
	e.Path = sanitizeUIErrorText(e.Path, 160)
	e.Kind = sanitizeUIErrorText(e.Kind, 48)
	l.entries = append(l.entries, e)
	if len(l.entries) > surfaceUIErrorRingMax {
		l.entries = append([]surfaceUIError(nil), l.entries[len(l.entries)-surfaceUIErrorRingMax:]...)
	}
}

func (l *surfaceUIErrorLog) snapshot() []surfaceUIError {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.entries) == 0 {
		return nil
	}
	// Newest first for quick operator scanning.
	out := make([]surfaceUIError, len(l.entries))
	for i := range l.entries {
		out[i] = l.entries[len(l.entries)-1-i]
	}
	return out
}

func (l *surfaceUIErrorLog) allowClientReport(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.clientWindow.IsZero() || now.Sub(l.clientWindow) >= time.Minute {
		l.clientWindow = now
		l.clientCount = 0
	}
	if l.clientCount >= surfaceClientRatePerMin {
		return false
	}
	l.clientCount++
	return true
}

func sanitizeUIErrorText(s string, maxLen int) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
	if len(s) > maxLen {
		return s[:maxLen] + "…"
	}
	return s
}

func (d *Daemon) recordSurfaceUIError(e surfaceUIError) {
	if d == nil {
		return
	}
	d.uiErrors.add(e)
	if d.cfg.ErrorLog != nil {
		fmt.Fprintf(d.cfg.ErrorLog, "ailang-worldd: surface ui-error [%s] %s %s (%d): %s\n",
			e.Source, e.Method, e.Path, e.Status, sanitizeUIErrorText(e.Message, surfaceUIErrorMsgMaxRune))
	}
}

// statusCaptureWriter observes the HTTP status and up to 1 KiB of response body
// on /surface/* routes so 4xx/5xx refusals are automatically logged for operator
// self-observability without altering any wire bytes or headers.
type statusCaptureWriter struct {
	http.ResponseWriter
	status int
	buf    bytes.Buffer
}

func (w *statusCaptureWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusCaptureWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	if w.status >= 400 && w.buf.Len() < 1024 {
		rem := 1024 - w.buf.Len()
		if len(p) < rem {
			rem = len(p)
		}
		_, _ = w.buf.Write(p[:rem])
	}
	return w.ResponseWriter.Write(p)
}

func (w *statusCaptureWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *statusCaptureWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func extractSurfaceErrorReason(body []byte, status int) string {
	var obj struct {
		Reason  string `json:"reason"`
		Message string `json:"message"`
		Error   any    `json:"error"`
	}
	if json.Unmarshal(body, &obj) == nil {
		if obj.Reason != "" {
			return obj.Reason
		}
		if obj.Message != "" {
			return obj.Message
		}
		if m, ok := obj.Error.(map[string]any); ok {
			if msg, ok := m["message"].(string); ok && msg != "" {
				return msg
			}
		}
		if s, ok := obj.Error.(string); ok && s != "" {
			return s
		}
	}
	if txt := strings.TrimSpace(string(body)); txt != "" && !strings.HasPrefix(txt, "<") {
		return txt
	}
	return http.StatusText(status)
}

func (d *Daemon) handleSurfaceClientError(w http.ResponseWriter, r *http.Request, _ []string) {
	if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "report client errors without a session or cookie header")
		return
	}
	if !d.uiErrors.allowClientReport(time.Now()) {
		w.WriteHeader(http.StatusTooManyRequests)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, surfaceClientErrorMaxB+1))
	if err != nil || len(raw) == 0 || len(raw) > surfaceClientErrorMaxB {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "client error body must be 1..4096 bytes of JSON")
		return
	}
	var payload struct {
		Kind    string `json:"kind"`
		Message string `json:"message"`
		Path    string `json:"path"`
		Status  int    `json:"status"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil || strings.TrimSpace(payload.Message) == "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "client error requires a non-empty message")
		return
	}
	d.recordSurfaceUIError(surfaceUIError{
		Source:  "client",
		Kind:    payload.Kind,
		Path:    payload.Path,
		Status:  payload.Status,
		Message: payload.Message,
	})
	w.WriteHeader(http.StatusNoContent)
}
