package daemon

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestClosedEpisodeRefusesNewCalls(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	const ep = "working-episode"
	now := time.Unix(apT0, 0)
	d := &Daemon{errLog: io.Discard}
	a := &d.activity
	r := activityResolver{inner: homeResolver{now.Unix() + 3600}, activity: a}
	closeAt := func(at time.Time, why string) func() {
		t.Helper()
		release, got := a.closeQuietEpisode(ep, at, now.Add(-time.Hour), 1, 1)
		if got != why || (release == nil) != (why != "") {
			t.Fatalf("close at %v: %q, want %q", at, got, why)
		}
		return release
	}
	ctx := boundedTestContext(t)
	entered, drain, done := make(chan error, 1), make(chan struct{}), make(chan struct{})
	handler := trackActivityRequests(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
		_, err := r.ResolveContext(req.Context(), "", now.Unix())
		entered <- err
		select {
		case <-drain:
		case <-ctx.Done():
		}
	}))
	go func() {
		defer close(done)
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/v1/commit", nil))
	}()
	select {
	case err := <-entered:
		scheduleTestOK(t, err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	closeAt(now.Add(time.Minute), "in_flight")
	close(drain)
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	closeAt(now.Add(59*time.Second), "not_quiet")
	release := closeAt(now.Add(time.Minute), "")
	defer release()

	state := &activityRequest{}
	fresh := context.WithValue(ctx, activityRequestKey{}, state)
	calls := 0
	repeated := &activityRequest{done: func() { calls++ }}
	before := a.snapshot(now.Unix())
	for _, request := range []context.Context{fresh, context.WithValue(ctx, activityRequestKey{}, repeated), ctx} {
		out, err := r.ResolveContext(request, "", now.Unix()+60)
		if !errors.Is(err, errEpisodeFinishing) || out.Success != nil || out.Denied != nil {
			t.Fatalf("closed resolution: %+v, %v", out, err)
		}
	}
	closeAt(now.Add(time.Minute), "in_flight")
	if state.done != nil || !reflect.DeepEqual(before, a.snapshot(now.Unix())) {
		t.Fatal("refusal changed activity")
	}
	repeated.done()
	if calls != 1 {
		t.Fatal("prior callback replaced")
	}
	mux := trackActivityRequests(NewSessionMiddleware(r, time.Second, d.writeInternalError).Wrap(d.isProtected, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("closed request reached handler")
	})))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("POST", "/v1/commit", nil))
	if w.Code != 503 || !strings.Contains(w.Body.String(), "EpisodeFinishing") {
		t.Fatalf("middleware: %d %s", w.Code, w.Body.String())
	}
	other := a.begin("other", now.Unix()+3600, now.Unix()+60)
	if other == nil {
		t.Fatal("unrelated episode refused")
	}
	other()
	release()
	second := closeAt(now.Add(time.Minute), "")
	defer second()
	release()
	if _, err := r.ResolveContext(fresh, "", now.Unix()+60); !errors.Is(err, errEpisodeFinishing) {
		t.Fatal("old release reopened new guard")
	}
	second()
	for i := 0; i < 2; i++ {
		out, err := r.ResolveContext(fresh, "", now.Unix()+60)
		if err != nil || out.Success == nil || a.snapshot(now.Unix()+60).InFlight != 1 {
			t.Fatalf("reopened request: %+v %v", out, err)
		}
	}
	state.done()
	state.done()
	if a.snapshot(now.Unix()+60).InFlight != 0 {
		t.Fatal("flight did not drain")
	}
	// The expired child is the most recent call at the decision time.
	a.begin(ep, now.Unix()+100, now.Unix()+90)()
	// An out-of-order lookup for the same key must not move its clock back.
	a.begin(ep, now.Unix()+100, now.Unix()+80)()
	a.begin("other", now.Unix()+3600, now.Unix()+120)()
	closeAt(now.Add(120*time.Second), "not_quiet")
	closeAt(now.Add(145*time.Second), "not_quiet")
}
