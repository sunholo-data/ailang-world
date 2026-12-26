package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type assistantTestEvent struct{ name, data string }

// parseAssistantEvents splits an SSE body into its events, skipping comments.
func parseAssistantEvents(t *testing.T, body string) []assistantTestEvent {
	t.Helper()
	var out []assistantTestEvent
	for _, frame := range strings.Split(body, "\n\n") {
		if frame == "" || strings.HasPrefix(frame, ":") {
			continue
		}
		name, data, ok := strings.Cut(frame, "\n")
		if !ok || !strings.HasPrefix(name, "event: ") || !strings.HasPrefix(data, "data: ") || strings.Contains(data, "\n") {
			t.Fatalf("malformed frame %q", frame)
		}
		out = append(out, assistantTestEvent{strings.TrimPrefix(name, "event: "), strings.TrimPrefix(data, "data: ")})
	}
	return out
}

func newAssistantStreamRequest(t *testing.T, body string) *http.Request {
	t.Helper()
	req := newSameOriginAssistantRequest(t, body)
	req.URL.Path = "/surface/apps/assistant/stream"
	return req
}

func streamAssistant(t *testing.T, d *Daemon, body string) (*httptest.ResponseRecorder, []assistantTestEvent) {
	t.Helper()
	rec := httptest.NewRecorder()
	d.Handler().ServeHTTP(rec, newAssistantStreamRequest(t, body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	return rec, parseAssistantEvents(t, rec.Body.String())
}

// deltasAfterLastStatus is the text a client shows when done arrives.
func deltasAfterLastStatus(t *testing.T, events []assistantTestEvent) string {
	t.Helper()
	var sb strings.Builder
	for _, e := range events {
		switch e.name {
		case "status":
			sb.Reset()
		case "delta":
			var d assistantStreamDelta
			if err := json.Unmarshal([]byte(e.data), &d); err != nil {
				t.Fatal(err)
			}
			sb.WriteString(d.Text)
		}
	}
	return sb.String()
}

func TestSurfaceAssistantStreamStatusDeltaDone(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	seedAssistantLiveState(t, d)
	d.assistantRunner = func(_ context.Context, engine, _ string) (string, error) {
		return "**World** is healthy, says " + engine, nil
	}
	rec, events := streamAssistant(t, d, `{"prompt":"status","engine":"claude"}`)
	for k, want := range map[string]string{"Content-Type": "text/event-stream", "Cache-Control": "no-store", "X-Content-Type-Options": "nosniff"} {
		if got := rec.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if !rec.Flushed {
		t.Error("the stream was never flushed")
	}
	if len(events) < 4 {
		t.Fatalf("events = %+v", events)
	}
	var first assistantStreamStatus
	if err := json.Unmarshal([]byte(events[0].data), &first); err != nil || events[0].name != "status" ||
		first != (assistantStreamStatus{Stage: "snapshot", Engine: "claude", Message: "Inspecting live World state…"}) {
		t.Errorf("first event = %+v (%v)", events[0], err)
	}
	if got := deltasAfterLastStatus(t, events); got != "**World** is healthy, says claude" {
		t.Errorf("deltas = %q", got)
	}
	for i, e := range events[:len(events)-1] {
		if e.name != "status" && e.name != "delta" {
			t.Errorf("event %d = %s before done", i, e.name)
		}
	}
	last := events[len(events)-1]
	var reply surfaceAssistantReply
	if err := json.Unmarshal([]byte(last.data), &reply); err != nil || last.name != "done" {
		t.Fatalf("last event = %s: %v", last.name, err)
	}
	if reply.Schema != SurfaceAssistantReplySchema || reply.ReplyMarkdown != "**World** is healthy, says claude" || reply.EngineUsed != "claude" {
		t.Errorf("reply = %+v", reply)
	}
	record := filepath.Join(d.appRunsRoot(), "assistant", reply.Run.ID)
	for _, name := range []string{"outputs/reply.md", "outputs/snapshot.json", "inputs/prompt.txt"} {
		if _, err := os.Stat(filepath.Join(record, name)); err != nil {
			t.Errorf("the run was not persisted: %v", err)
		}
	}
}

// The done event is the run route's reply: the same fields, cards, actions and CLI results.
func TestSurfaceAssistantStreamDoneMatchesRun(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	seedAssistantLiveState(t, d)
	const body = `{"prompt":"show status and what needs attention","engine":"instant"}`
	rec := httptest.NewRecorder()
	d.Handler().ServeHTTP(rec, newSameOriginAssistantRequest(t, body))
	if rec.Code != http.StatusOK {
		t.Fatalf("run = %d: %s", rec.Code, rec.Body.String())
	}
	_, events := streamAssistant(t, d, body)
	var run, done map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(events[len(events)-1].data), &done); err != nil {
		t.Fatal(err)
	}
	for k := range run {
		if _, ok := done[k]; !ok {
			t.Errorf("done lacks %q", k)
		}
	}
	for _, k := range []string{"schema", "engine_used", "actions", "a2ui_cards"} {
		a, _ := json.Marshal(run[k])
		b, _ := json.Marshal(done[k])
		if string(a) != string(b) {
			t.Errorf("%s: run %s, done %s", k, a, b)
		}
	}
	if len(run) != len(done) {
		t.Errorf("run has %d fields, done %d", len(run), len(done))
	}
}

// Each engine attempt opens with a status, so a client can drop the failed engine's text.
func TestSurfaceAssistantStreamFallback(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	d.assistantRunner = func(context.Context, string, string) (string, error) { return "", errors.New("not logged in") }
	_, events := streamAssistant(t, d, `{"prompt":"status","engine":"auto"}`)
	var stages []string
	for _, e := range events {
		if e.name == "status" {
			var s assistantStreamStatus
			if err := json.Unmarshal([]byte(e.data), &s); err != nil {
				t.Fatal(err)
			}
			stages = append(stages, s.Stage+":"+s.Engine)
		}
	}
	got := strings.Join(stages, " ")
	if !strings.HasPrefix(got, "snapshot:auto ") || !strings.HasSuffix(got, "engine:agy engine:codex engine:claude fallback:instant") {
		t.Errorf("stages = %s", got)
	}
	if deltasAfterLastStatus(t, events) == "" {
		t.Error("the fallback text was not streamed")
	}
	var reply surfaceAssistantReply
	if err := json.Unmarshal([]byte(events[len(events)-1].data), &reply); err != nil || reply.EngineUsed != "instant" || reply.FallbackNote == "" {
		t.Errorf("reply = %+v (%v)", reply, err)
	}
}

func TestSurfaceAssistantStreamRefusals(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	d.assistantRunner = func(context.Context, string, string) (string, error) {
		t.Error("a refused request reached an engine")
		return "", nil
	}
	h := d.Handler()
	const ok = `{"prompt":"status","engine":"claude"}`
	for _, tc := range []struct {
		name, body string
		edit       func(*http.Request)
		code       int
	}{
		{"host", ok, func(r *http.Request) { r.Host = "evil.example" }, http.StatusMisdirectedRequest},
		{"query", ok, func(r *http.Request) { r.URL.RawQuery = "x=1" }, http.StatusBadRequest},
		{"cookie", ok, func(r *http.Request) { r.Header.Set("Cookie", "sid=1") }, http.StatusForbidden},
		{"authorization", ok, func(r *http.Request) { r.Header.Set("Authorization", "Bearer x") }, http.StatusForbidden},
		{"no origin", ok, func(r *http.Request) { r.Header.Del("Origin") }, http.StatusForbidden},
		{"cross origin", ok, func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") }, http.StatusForbidden},
		{"cross site", ok, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, http.StatusForbidden},
		{"media type", ok, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, http.StatusUnsupportedMediaType},
		{"unknown field", `{"prompt":"status","sneaky":true}`, nil, http.StatusBadRequest},
		{"empty prompt", `{"prompt":"  "}`, nil, http.StatusBadRequest},
		{"too large", `{"prompt":"` + strings.Repeat("a", maxAssistantRequestBytes) + `"}`, nil, http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := newAssistantStreamRequest(t, tc.body)
			if tc.edit != nil {
				tc.edit(req)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.code || rec.Header().Get("Content-Type") != "application/json" {
				t.Errorf("= %d %s, want %d JSON: %s", rec.Code, rec.Header().Get("Content-Type"), tc.code, rec.Body.String())
			}
		})
	}
	req := newAssistantStreamRequest(t, "")
	req.Method = http.MethodGet
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Error("GET was served")
	}
}

// oneConnListener serves one in-memory connection, so the test needs no port.
type oneConnListener struct {
	conn   chan net.Conn
	closed chan struct{}
	once   sync.Once
}

func (l *oneConnListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conn:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *oneConnListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}

func (l *oneConnListener) Addr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 7644}
}

// A reply longer than the server's ReadTimeout still completes over a real connection.
func TestSurfaceAssistantStreamOutlivesReadTimeout(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	d.assistantRunner = func(ctx context.Context, _, _ string) (string, error) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(600 * time.Millisecond):
			return "slow answer", nil
		}
	}
	client, server := net.Pipe()
	ln := &oneConnListener{conn: make(chan net.Conn, 1), closed: make(chan struct{})}
	ln.conn <- server
	srv := &http.Server{Handler: d.Handler(), ReadTimeout: 200 * time.Millisecond}
	go func() { _ = srv.Serve(ln) }()
	defer func() { _ = srv.Close() }()
	hc := &http.Client{Transport: &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) { return client, nil }}}
	req, err := http.NewRequestWithContext(boundedTestContext(t), http.MethodPost, "http://localhost:7644/surface/apps/assistant/stream",
		strings.NewReader(`{"prompt":"status","engine":"claude"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Content-Type", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("%d %v: %s", resp.StatusCode, err, body)
	}
	events := parseAssistantEvents(t, string(body))
	var reply surfaceAssistantReply
	if err := json.Unmarshal([]byte(events[len(events)-1].data), &reply); err != nil || reply.ReplyMarkdown != "slow answer" {
		t.Errorf("reply = %+v (%v)", reply, err)
	}
}

func TestAssistantStreamSink(t *testing.T) {
	var none *assistantStreamSink
	none.status("a", "b", "c")
	none.delta([]byte("x"))
	none.event("done", 1)

	rec := httptest.NewRecorder()
	s := &assistantStreamSink{w: rec}
	raw := []byte("é…😀\n")
	for i := range raw { // one byte at a time: no event may carry half a rune
		s.delta(raw[i : i+1])
	}
	events := parseAssistantEvents(t, rec.Body.String())
	if got := deltasAfterLastStatus(t, events); got != string(raw) || len(events) != 4 {
		t.Errorf("%d events, text %q", len(events), got)
	}

	stop := s.keepAlive(time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	stop()
	if !strings.Contains(rec.Body.String(), ": keep-alive\n\n") {
		t.Error("no keep-alive")
	}
	s.close()
	n := rec.Body.Len()
	s.delta([]byte("late"))
	s.event("done", 1)
	if rec.Body.Len() != n {
		t.Error("written after close")
	}
}
