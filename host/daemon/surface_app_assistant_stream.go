package daemon

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/surfacepage"
)

// assistantStreamHeartbeat spaces the SSE comments sent while an engine is silent, so a dropped
// client is noticed and the write deadline keeps moving.
const assistantStreamHeartbeat = 10 * time.Second

// assistantStreamStatus is the data of a "status" event.
type assistantStreamStatus struct {
	Stage   string `json:"stage"`
	Engine  string `json:"engine"`
	Message string `json:"message"`
}

// assistantStreamDelta is the data of a "delta" event.
type assistantStreamDelta struct {
	Text string `json:"text"`
}

// assistantStreamSink writes one assistant run's progress as server-sent events. A nil sink
// discards everything, which is how the non-streaming route runs the same code. Methods are safe
// for concurrent use.
type assistantStreamSink struct {
	mu    sync.Mutex
	w     http.ResponseWriter
	carry []byte // the start of a rune whose remaining bytes have not arrived
	err   error  // the first write error; nothing is written after it
}

// writeLocked sends one complete frame and moves the write deadline past it.
func (s *assistantStreamSink) writeLocked(frame []byte) {
	if s.err != nil {
		return
	}
	extendSurfaceAppWriteDeadline(s.w)
	if _, s.err = s.w.Write(frame); s.err == nil {
		s.err = http.NewResponseController(s.w).Flush()
	}
}

func (s *assistantStreamSink) eventLocked(name string, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		s.err = err
		return
	}
	frame := make([]byte, 0, len(name)+len(data)+17)
	frame = append(frame, "event: "+name+"\ndata: "...)
	frame = append(frame, data...)
	s.writeLocked(append(frame, "\n\n"...))
}

func (s *assistantStreamSink) event(name string, v any) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.eventLocked(name, v)
}

// status reports a stage. It also drops a rune an earlier engine left incomplete.
func (s *assistantStreamSink) status(stage, engine, message string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.carry = nil
	s.eventLocked("status", assistantStreamStatus{Stage: stage, Engine: engine, Message: message})
}

// delta sends p as reply text. Pipe reads split anywhere, so an incomplete trailing rune waits
// for the next chunk.
func (s *assistantStreamSink) delta(p []byte) {
	if s == nil || len(p) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	text := append(s.carry, p...)
	cut := completeRunes(text)
	s.carry = append([]byte(nil), text[cut:]...)
	if cut > 0 {
		s.eventLocked("delta", assistantStreamDelta{Text: string(text[:cut])})
	}
}

// completeRunes is the length of p without an incomplete trailing rune.
func completeRunes(p []byte) int {
	for i := len(p) - 1; i >= 0 && i >= len(p)-utf8.UTFMax; i-- {
		if utf8.RuneStart(p[i]) {
			if utf8.FullRune(p[i:]) {
				return len(p)
			}
			return i
		}
	}
	return len(p)
}

// close ends the sink. An engine killed at its deadline can still hand over a last chunk, and
// nothing may touch the ResponseWriter after the handler returns.
func (s *assistantStreamSink) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err == nil {
		s.err = http.ErrHandlerTimeout
	}
}

// keepAlive sends an SSE comment every interval until the returned stop.
func (s *assistantStreamSink) keepAlive(interval time.Duration) (stop func()) {
	quit, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(interval)
		defer tick.Stop()
		for {
			select {
			case <-quit:
				return
			case <-tick.C:
				s.mu.Lock()
				s.writeLocked([]byte(": keep-alive\n\n"))
				s.mu.Unlock()
			}
		}
	}()
	return func() { close(quit); <-done }
}

// handleSurfaceAssistantStream serves POST /surface/apps/assistant/stream behind approvalRoute:
// the run route's guards, work and persisted record, reported as server-sent events. The events
// are status and delta while it works, then one done carrying the run route's whole reply, or one
// error. Refusals before the first event are the run route's plain JSON.
func (d *Daemon) handleSurfaceAssistantStream(w http.ResponseWriter, r *http.Request, origins []string) {
	validated, bodyBytes, ok := d.admitAssistantRequest(w, r, origins)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)

	sink := &assistantStreamSink{w: w}
	defer sink.close()
	stop := sink.keepAlive(assistantStreamHeartbeat)
	defer stop()
	reply, err := d.executeAssistantRun(r.Context(), validated, bodyBytes, sink)
	if err != nil {
		d.writeInternalErrorLog(r, err)
		sink.event("error", surfacepage.ApproveRefusal{V: 1, Error: "Internal", Reason: internalErrorMessage})
		return
	}
	sink.event("done", reply)
}
