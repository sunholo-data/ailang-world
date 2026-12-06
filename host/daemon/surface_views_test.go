package daemon

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
)

func testSessionForEpisode(d *Daemon, ep string, nowUnix int64, ch byte) string {
	token := strings.Repeat(string(ch), 64)
	sum := sha256.Sum256([]byte(token))
	id := hex.EncodeToString(sum[:])
	row := store.SessionRow{
		EpisodeID:  ep,
		ExpiresAt:  nowUnix + 3600,
		GrantsJSON: `[{"effect":"Workspace.Read","scope":"*","budget":10}]`,
	}
	d.resolver = authority.New(selfCredentials{row: row, id: id})
	return "Bearer " + token
}

func checkSurfaceViewsHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	want := map[string]string{
		"Content-Type":            "application/json",
		"Cache-Control":           "no-store",
		"X-Content-Type-Options":  "nosniff",
		"Content-Security-Policy": surfaceViewsCSP,
		"Referrer-Policy":         "no-referrer",
	}
	for k, v := range want {
		if got := rec.Header().Get(k); got != v {
			t.Errorf("header %s = %q, want %q", k, got, v)
		}
	}
}

func TestEpisodeViewsCommitAndSurfaceRead(t *testing.T) {
	cfg, _ := followFixture(t, 2)
	cfg.SurfaceOrigins = []string{"http://localhost:7644"}
	d := newFollowDaemon(t, cfg)
	nowUnix := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC).Unix()
	d.approveNow = func() int64 { return nowUnix }
	injectFollow(d, followSnapshotFor(t, "episode-views", []string{"repo0", "repo1"}, nil))

	ep := "wa1"
	start := overlayStart(ep, d.follow.config.Repos[0].Repo, time.Unix(nowUnix-60, 0).UTC())
	mintSurfaceTaskStart(t, d, start)
	auth := testSessionForEpisode(d, ep, nowUnix, 'a')

	mux := d.Handler()

	// 1. Quiet empty state before any views are committed.
	req0 := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-views.json?episode="+ep, nil)
	rec0 := httptest.NewRecorder()
	mux.ServeHTTP(rec0, req0)
	if rec0.Code != http.StatusOK {
		t.Fatalf("GET empty episode-views.json status = %d: %s", rec0.Code, rec0.Body.String())
	}
	checkSurfaceViewsHeaders(t, rec0)
	var emptyResp surface.SurfaceEpisodeViews
	if err := json.Unmarshal(rec0.Body.Bytes(), &emptyResp); err != nil {
		t.Fatal(err)
	}
	if emptyResp.Schema != surface.A2UISurfaceViewsSchema || emptyResp.Episode != ep || emptyResp.ViewCount != 0 || len(emptyResp.Views) != 0 {
		t.Fatalf("unexpected empty response: %+v", emptyResp)
	}

	postView := func(body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/episode-views.json?episode="+ep, bytes.NewBufferString(body))
		r.Header.Set("Authorization", auth)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}

	// 2. Commit plan revision 1.
	w1 := postView(`{
		"schema": "world/a2ui-view/v1",
		"version": "1.0",
		"purpose": "plan",
		"title": "Plan v1",
		"root": "root",
		"components": [
			{"id": "root", "type": "column", "children": ["chk"]},
			{"id": "chk", "type": "checklist", "props": {"items": [{"label": "Implement store", "state": "working"}]}}
		]
	}`)
	if w1.Code != http.StatusCreated {
		t.Fatalf("POST plan v1 status = %d: %s", w1.Code, w1.Body.String())
	}
	var c1 episodeViewCommitResponse
	if err := json.Unmarshal(w1.Body.Bytes(), &c1); err != nil {
		t.Fatal(err)
	}
	if c1.Revision != 1 || c1.Purpose != "plan" || c1.Ref == "" || c1.View.Previous != "" {
		t.Fatalf("unexpected plan v1 commit: %+v", c1)
	}

	// 3. Commit plan revision 2 (monotonic increment + previous digest linkage).
	nowUnix += 30
	w2 := postView(`{
		"schema": "world/a2ui-view/v1",
		"version": "1.0",
		"purpose": "plan",
		"title": "Plan v2",
		"root": "root",
		"components": [
			{"id": "root", "type": "column", "children": ["chk"]},
			{"id": "chk", "type": "checklist", "props": {"items": [{"label": "Implement store", "state": "done"}]}}
		]
	}`)
	if w2.Code != http.StatusCreated {
		t.Fatalf("POST plan v2 status = %d: %s", w2.Code, w2.Body.String())
	}
	var c2 episodeViewCommitResponse
	if err := json.Unmarshal(w2.Body.Bytes(), &c2); err != nil {
		t.Fatal(err)
	}
	if c2.Revision != 2 || c2.View.Previous != c1.View.Digest || c2.View.Digest == c1.View.Digest {
		t.Fatalf("unexpected plan v2 commit: %+v", c2)
	}

	// 4. Commit perf revision 1.
	nowUnix += 15
	w3 := postView(`{
		"schema": "world/a2ui-view/v1",
		"purpose": "perf",
		"title": "Latency",
		"components": [
			{"id": "ch1", "type": "chart", "props": {"kind": "bar", "series": [{"name": "p95", "points": [{"x": "before", "y": 42}, {"x": "after", "y": 14}]}]}}
		]
	}`)
	if w3.Code != http.StatusCreated {
		t.Fatalf("POST perf v1 status = %d: %s", w3.Code, w3.Body.String())
	}

	// 5. GET /surface/episode-views.json?episode=wa1 returns latest per purpose sorted.
	reqGet := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-views.json?episode="+ep, nil)
	recGet := httptest.NewRecorder()
	mux.ServeHTTP(recGet, reqGet)
	if recGet.Code != http.StatusOK {
		t.Fatalf("GET episode-views.json status = %d: %s", recGet.Code, recGet.Body.String())
	}
	checkSurfaceViewsHeaders(t, recGet)
	var viewsResp surface.SurfaceEpisodeViews
	if err := json.Unmarshal(recGet.Body.Bytes(), &viewsResp); err != nil {
		t.Fatal(err)
	}
	if viewsResp.ViewCount != 2 || len(viewsResp.Views) != 2 {
		t.Fatalf("expected 2 views, got %+v", viewsResp)
	}
	if viewsResp.Views[0].Purpose != "perf" || viewsResp.Views[0].Revision != 1 {
		t.Fatalf("expected perf rev 1 first, got %+v", viewsResp.Views[0])
	}
	if viewsResp.Views[1].Purpose != "plan" || viewsResp.Views[1].Revision != 2 || viewsResp.Views[1].View.Title != "Plan v2" {
		t.Fatalf("expected plan rev 2 second, got %+v", viewsResp.Views[1])
	}

	// 6. GET via ?brane=...&at=... also works and sets SourceState.
	q := url.Values{"brane": {"repo0:brane:shared"}, "at": {"repo0:episode:" + ep}}
	reqBA := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-views.json?"+q.Encode(), nil)
	recBA := httptest.NewRecorder()
	mux.ServeHTTP(recBA, reqBA)
	if recBA.Code != http.StatusOK {
		t.Fatalf("GET by brane/at status = %d: %s", recBA.Code, recBA.Body.String())
	}
	var baResp surface.SurfaceEpisodeViews
	if err := json.Unmarshal(recBA.Body.Bytes(), &baResp); err != nil {
		t.Fatal(err)
	}
	if baResp.SourceState != "repo0:episode:"+ep || baResp.ViewCount != 2 {
		t.Fatalf("unexpected brane/at response: %+v", baResp)
	}

	// 7. Survives daemon restart (re-open a new daemon on the same DBPath).
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	d2 := newFollowDaemon(t, cfg)
	d2.approveNow = func() int64 { return nowUnix + 60 }
	injectFollow(d2, followSnapshotFor(t, "episode-views", []string{"repo0", "repo1"}, nil))
	reqRestart := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-views.json?episode="+ep, nil)
	recRestart := httptest.NewRecorder()
	d2.Handler().ServeHTTP(recRestart, reqRestart)
	if recRestart.Code != http.StatusOK {
		t.Fatalf("GET after restart status = %d: %s", recRestart.Code, recRestart.Body.String())
	}
	var restartResp surface.SurfaceEpisodeViews
	if err := json.Unmarshal(recRestart.Body.Bytes(), &restartResp); err != nil {
		t.Fatal(err)
	}
	if restartResp.ViewCount != 2 || restartResp.Views[1].Revision != 2 {
		t.Fatalf("views did not survive daemon restart: %+v", restartResp)
	}
}

func TestEpisodeViewsAuthAndValidationRefusals(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	cfg.SurfaceOrigins = []string{"http://localhost:7644"}
	d := newFollowDaemon(t, cfg)
	nowUnix := time.Now().Unix()
	d.approveNow = func() int64 { return nowUnix }
	ep := "wa1"
	auth := testSessionForEpisode(d, ep, nowUnix, 'b')
	mux := d.Handler()

	// isProtected must remain POST /v1/commit only.
	if d.isProtected(httptest.NewRequest(http.MethodPost, "/surface/episode-views.json?episode="+ep, nil)) {
		t.Fatal("isProtected must remain POST /v1/commit only")
	}

	validBody := `{"schema":"world/a2ui-view/v1","purpose":"plan","components":[{"id":"t1","type":"text","props":{"text":"ok"}}]}`

	// Missing Authorization -> 401.
	rNoAuth := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/episode-views.json?episode="+ep, bytes.NewBufferString(validBody))
	wNoAuth := httptest.NewRecorder()
	mux.ServeHTTP(wNoAuth, rNoAuth)
	if wNoAuth.Code != http.StatusUnauthorized {
		t.Fatalf("missing auth status = %d, want 401", wNoAuth.Code)
	}

	// Session bound to a different episode -> 403.
	rWrongEp := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/episode-views.json?episode=wa2", bytes.NewBufferString(validBody))
	rWrongEp.Header.Set("Authorization", auth)
	wWrongEp := httptest.NewRecorder()
	mux.ServeHTTP(wWrongEp, rWrongEp)
	if wWrongEp.Code != http.StatusForbidden {
		t.Fatalf("cross-episode auth status = %d, want 403", wWrongEp.Code)
	}

	// Reject unknown component, script, javascript:, https://, arbitrary CSS.
	badPayloads := []string{
		`{"schema":"world/a2ui-view/v1","purpose":"plan","components":[{"id":"m1","type":"modal"}]}`,
		`{"schema":"world/a2ui-view/v1","purpose":"plan","components":[{"id":"t1","type":"text","props":{"text":"<script>alert(1)</script>"}}]}`,
		`{"schema":"world/a2ui-view/v1","purpose":"plan","components":[{"id":"t1","type":"text","props":{"text":"javascript:void(0)"}}]}`,
		`{"schema":"world/a2ui-view/v1","purpose":"plan","components":[{"id":"t1","type":"text","props":{"text":"https://evil.example/x"}}]}`,
		`{"schema":"world/a2ui-view/v1","purpose":"plan","components":[{"id":"t1","type":"text","props":{"text":"ok","style":"position:fixed"}}]}`,
	}
	for i, bp := range badPayloads {
		r := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/episode-views.json?episode="+ep, bytes.NewBufferString(bp))
		r.Header.Set("Authorization", auth)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("bad payload %d status = %d, want 400: %s", i, w.Code, w.Body.String())
		}
	}

	// Oversize payload (> 64 KiB) -> 413.
	huge := fmt.Sprintf(`{"schema":"world/a2ui-view/v1","purpose":"plan","components":[{"id":"t1","type":"text","props":{"text":%q}}]}`, strings.Repeat("x", surface.MaxA2UIViewBytes+100))
	rHuge := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/episode-views.json?episode="+ep, bytes.NewBufferString(huge))
	rHuge.Header.Set("Authorization", auth)
	wHuge := httptest.NewRecorder()
	mux.ServeHTTP(wHuge, rHuge)
	if wHuge.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversize status = %d, want 413", wHuge.Code)
	}

	// Cap at 8 distinct purposes per episode; 9th distinct purpose rejected, updating existing still succeeds.
	for i := 1; i <= surface.MaxA2UIViewsPerEpisode; i++ {
		body := fmt.Sprintf(`{"schema":"world/a2ui-view/v1","purpose":"view-%d","components":[{"id":"t1","type":"text","props":{"text":"ok"}}]}`, i)
		r := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/episode-views.json?episode="+ep, bytes.NewBufferString(body))
		r.Header.Set("Authorization", auth)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != http.StatusCreated {
			t.Fatalf("purpose view-%d status = %d: %s", i, w.Code, w.Body.String())
		}
	}
	r9 := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/episode-views.json?episode="+ep, bytes.NewBufferString(`{"schema":"world/a2ui-view/v1","purpose":"view-9","components":[{"id":"t1","type":"text","props":{"text":"ok"}}]}`))
	r9.Header.Set("Authorization", auth)
	w9 := httptest.NewRecorder()
	mux.ServeHTTP(w9, r9)
	if w9.Code != http.StatusBadRequest {
		t.Fatalf("9th distinct purpose status = %d, want 400: %s", w9.Code, w9.Body.String())
	}
	// Updating view-1 still succeeds (and omitting ?episode= defaults to session episode).
	rUpd := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/episode-views.json", bytes.NewBufferString(`{"schema":"world/a2ui-view/v1","purpose":"view-1","components":[{"id":"t1","type":"text","props":{"text":"updated"}}]}`))
	rUpd.Header.Set("Authorization", auth)
	wUpd := httptest.NewRecorder()
	mux.ServeHTTP(wUpd, rUpd)
	if wUpd.Code != http.StatusCreated {
		t.Fatalf("updating existing view-1 status = %d, want 201: %s", wUpd.Code, wUpd.Body.String())
	}
}

func TestSurfaceEpisodeViewsSecurityAndFailClosed(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	cfg.SurfaceOrigins = []string{"http://localhost:7644"}
	d := newFollowDaemon(t, cfg)
	nowUnix := time.Now().Unix()
	d.approveNow = func() int64 { return nowUnix }
	injectFollow(d, followSnapshotFor(t, "episode-views-sec", []string{"repo0"}, nil))

	ep := "wa1"
	start := overlayStart(ep, d.follow.config.Repos[0].Repo, time.Unix(nowUnix-60, 0).UTC())
	mintSurfaceTaskStart(t, d, start)
	mux := d.Handler()

	// 1. Disallowed Host -> 421 MisdirectedRequest.
	rBadHost := httptest.NewRequest(http.MethodGet, "http://evil.example/surface/episode-views.json?episode="+ep, nil)
	wBadHost := httptest.NewRecorder()
	mux.ServeHTTP(wBadHost, rBadHost)
	if wBadHost.Code != http.StatusMisdirectedRequest {
		t.Fatalf("disallowed host status = %d, want 421", wBadHost.Code)
	}

	// 2. Invalid episode id -> 400 with CSP headers.
	rBadEp := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-views.json?episode=../etc", nil)
	wBadEp := httptest.NewRecorder()
	mux.ServeHTTP(wBadEp, rBadEp)
	if wBadEp.Code != http.StatusBadRequest {
		t.Fatalf("invalid episode status = %d, want 400", wBadEp.Code)
	}
	checkSurfaceViewsHeaders(t, wBadEp)

	// 3. Tampered/corrupt stored view fails closed with 503.
	ctx := boundedTestContext(t)
	badRev := surface.A2UIViewRevision{
		Schema:     surface.A2UIViewSchema,
		Episode:    ep,
		Purpose:    "plan",
		Revision:   1,
		RecordedAt: time.Unix(nowUnix, 0).UTC().Format(time.RFC3339),
		Digest:     "sha256:0000000000000000000000000000000000000000000000000000000000000000",
		View: surface.A2UIView{
			Schema:  surface.A2UIViewSchema,
			Purpose: "plan",
			Components: []surface.A2UIComponent{
				{ID: "t1", Type: "text", Props: map[string]any{"text": "<script>alert(1)</script>"}},
			},
		},
	}
	revPayload, _ := json.Marshal(badRev)
	revObj := store.Object{
		Hash:          hashref.SumSHA256(revPayload),
		InterfaceHash: hashref.SumSHA256([]byte(EpisodeViewRevisionV1)),
		SemanticID:    EpisodeViewRevisionV1,
		Provenance:    episodeViewProvenance,
		Payload:       revPayload,
	}
	if err := d.store.PutObject(ctx, revObj); err != nil {
		t.Fatal(err)
	}
	idxPayload, _ := json.Marshal(episodeViewsIndex{
		Schema:    EpisodeViewsIndexV1,
		Episode:   ep,
		Purposes:  map[string]string{"plan": revObj.Hash.String()},
		UpdatedAt: time.Unix(nowUnix, 0).UTC().Format(time.RFC3339),
	})
	idxObj := store.Object{
		Hash:          hashref.SumSHA256(idxPayload),
		InterfaceHash: hashref.SumSHA256([]byte(EpisodeViewsIndexV1)),
		SemanticID:    EpisodeViewsIndexV1,
		Provenance:    episodeViewProvenance,
		Payload:       idxPayload,
	}
	if err := d.store.PutObject(ctx, idxObj); err != nil {
		t.Fatal(err)
	}
	if err := d.store.CompareAndSetRegistryHead(ctx, episodeViewsIndexHead(ep), hashref.HashRef{}, idxObj.Hash); err != nil {
		t.Fatal(err)
	}

	rCorrupt := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-views.json?episode="+ep, nil)
	wCorrupt := httptest.NewRecorder()
	mux.ServeHTTP(wCorrupt, rCorrupt)
	if wCorrupt.Code != http.StatusServiceUnavailable {
		t.Fatalf("corrupt stored view status = %d, want 503: %s", wCorrupt.Code, wCorrupt.Body.String())
	}
	if strings.Contains(wCorrupt.Body.String(), "<script>") {
		t.Fatalf("corrupt view leaked script tag: %s", wCorrupt.Body.String())
	}
	checkSurfaceViewsHeaders(t, wCorrupt)
}
