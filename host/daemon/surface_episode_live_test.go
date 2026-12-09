package daemon

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/coordinator"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestSurfaceEpisodeLiveFeedAndNotes(t *testing.T) {
	cfg, _ := followFixture(t, 2)
	cfg.SurfaceOrigins = []string{"http://localhost:7644"}
	d := newFollowDaemon(t, cfg)
	nowUnix := time.Now().Unix()
	d.approveNow = func() int64 { return nowUnix }
	injectFollow(d, followSnapshotFor(t, "episode-live", []string{"repo0", "repo1"}, nil))

	ep := "wa1"
	started := time.Unix(nowUnix-90, 0).UTC()
	start := overlayStart(ep, d.follow.config.Repos[0].Repo, started)
	start.Agent = "claude"
	start.Model = "claude-opus-4-6"
	start.Task = &store.StartTask{Title: "Add live tab with ghp_1234567890abcdefghijklmno"}
	mintSurfaceTaskStart(t, d, start)

	ctx := boundedTestContext(t)
	// Seed one committed tool call in the World journal.
	inputPayload := []byte(`{"path":"host/daemon/surface_episode_live.go"}`)
	inputObj := store.Object{
		Hash:          hashref.SumSHA256(inputPayload),
		InterfaceHash: hashref.SumSHA256([]byte("input")),
		SemanticID:    "world/tool-input/v1",
		Provenance:    "test",
		Payload:       inputPayload,
	}
	if err := d.store.PutObject(ctx, inputObj); err != nil {
		t.Fatal(err)
	}
	effPayload := broker.EncodeRecord(broker.EffectRecord{
		Effect:      "Workspace.Read",
		Scope:       "worktree",
		Cost:        1,
		Allowed:     true,
		BudgetAfter: 99,
		RequestRef:  inputObj.Hash,
	})
	effObj := store.Object{
		Hash:          hashref.SumSHA256(effPayload),
		InterfaceHash: hashref.SumSHA256([]byte(broker.EffectRecordV1)),
		SemanticID:    broker.EffectRecordV1,
		Provenance:    "host/broker",
		Payload:       effPayload,
	}
	if err := d.store.PutObject(ctx, effObj); err != nil {
		t.Fatal(err)
	}
	invID := "mcp:" + ep + ":call-1"
	recPayload, _ := json.Marshal(map[string]any{
		"episodeId":    ep,
		"invocationId": invID,
		"skillId":      "ailang-read",
		"input":        inputObj.Hash.String(),
		"effects":      []string{effObj.Hash.String()},
	})
	recObj := store.Object{
		Hash:          hashref.SumSHA256(recPayload),
		InterfaceHash: hashref.SumSHA256([]byte(coordinator.RecordV2)),
		SemanticID:    coordinator.RecordV2,
		Provenance:    "host/coordinator",
		Payload:       recPayload,
	}
	if err := d.store.PutObject(ctx, recObj); err != nil {
		t.Fatal(err)
	}
	c := genesisCommit("live-call-1")
	if err := d.store.Commit(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.store.AppendIntent(ctx, invID, store.JournalIntent{
		InvocationID:  invID,
		WorldRef:      c.NextWorld.Ref,
		EntryHash:     c.Entry.EntryHash,
		ObservedHead:  c.NextWorld.Ref,
		PrevEntryHash: c.Entry.EntryHash,
		TransitionFn:  recObj.Hash,
		TransitionRef: recObj.Hash,
		Interpreter:   recObj.Hash,
		LogicalTime:   nowUnix - 30,
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.store.AppendOutcome(ctx, invID, store.JournalOutcome{
		InvocationID: invID,
		Status:       "committed",
		ResultRef:    c.NextWorld.Ref,
	}); err != nil {
		t.Fatal(err)
	}

	// Seed a denied effect receipt with a private path scope to verify sanitization.
	deniedPayload := broker.EncodeRecord(broker.EffectRecord{
		Effect:      "Workspace.Exec",
		Scope:       "/Users/secret/private/dir",
		Cost:        1,
		Allowed:     false,
		BudgetAfter: 0,
		RequestRef:  inputObj.Hash,
	})
	deniedObj := store.Object{
		Hash:          hashref.SumSHA256(deniedPayload),
		InterfaceHash: hashref.SumSHA256([]byte(broker.EffectRecordV1)),
		SemanticID:    broker.EffectRecordV1,
		Provenance:    "host/broker",
		Payload:       deniedPayload,
	}
	if err := d.store.PutObject(ctx, deniedObj); err != nil {
		t.Fatal(err)
	}
	effID, _, err := d.store.AppendNextEffectIntent(ctx, ep, store.EffectIntent{
		EpisodeID:   ep,
		Effect:      "Workspace.Exec",
		Scope:       "/Users/secret/private/dir",
		Cost:        1,
		LogicalTime: nowUnix - 20,
		RequestRef:  inputObj.Hash,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.store.AppendEffectOutcome(ctx, effID, store.EffectOutcome{
		InvocationID: effID,
		Status:       "failed",
		RecordRef:    deniedObj.Hash,
	}); err != nil {
		t.Fatal(err)
	}

	mux := d.Handler()

	// 1. GET via ?episode=wa1 returns chronological feed, working state, scrubbed secrets.
	req := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-live.json?episode="+ep, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET episode-live.json status = %d: %s", rec.Code, rec.Body.String())
	}
	bodyStr := rec.Body.String()
	if strings.Contains(bodyStr, "ghp_") || strings.Contains(bodyStr, "/Users/secret") {
		t.Fatalf("GET leaked secret or private path: %s", bodyStr)
	}
	var feed surfaceEpisodeLive
	if err := json.Unmarshal(rec.Body.Bytes(), &feed); err != nil {
		t.Fatal(err)
	}
	if feed.Schema != episodeLiveSchema || feed.Episode != ep || !feed.Live || feed.AgentState != "working" {
		t.Fatalf("unexpected feed header: %+v", feed)
	}
	if feed.CallCount != 1 || len(feed.Entries) != 3 {
		t.Fatalf("unexpected feed counts: calls=%d entries=%d (%+v)", feed.CallCount, len(feed.Entries), feed.Entries)
	}
	if feed.Entries[0].Kind != "start" || feed.Entries[1].Kind != "tool" || feed.Entries[2].Kind != "effect" {
		t.Fatalf("unexpected chronological order: %+v", feed.Entries)
	}
	if feed.Entries[1].Tool != "ailang-read" || feed.Entries[1].Target != "host/daemon/surface_episode_live.go" || feed.Entries[1].Actor != "agent" {
		t.Fatalf("unexpected tool entry: %+v", feed.Entries[1])
	}
	if feed.Entries[2].Status != "denied" || feed.Entries[2].Actor != "world" || !strings.Contains(feed.Entries[2].Detail, "[private scope]") {
		t.Fatalf("unexpected denied effect entry: %+v", feed.Entries[2])
	}

	// 2. GET via ?brane=...&at=... also works and sets SourceState.
	q := url.Values{"brane": {"repo0:brane:shared"}, "at": {"repo0:episode:" + ep}}
	req2 := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-live.json?"+q.Encode(), nil)
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("GET by brane/at status = %d: %s", rec2.Code, rec2.Body.String())
	}
	var feed2 surfaceEpisodeLive
	if err := json.Unmarshal(rec2.Body.Bytes(), &feed2); err != nil {
		t.Fatal(err)
	}
	if feed2.SourceState != "repo0:episode:"+ep || feed2.Episode != ep {
		t.Fatalf("unexpected brane/at feed: %+v", feed2)
	}

	// 3. POST two human guidance notes; verify token scrubbing and chronological linkage.
	postNote := func(payload string, mutate func(*http.Request)) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/episode-live.json", bytes.NewBufferString(payload))
		r.Header.Set("Origin", "http://localhost:7644")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		r.Header.Set("Content-Type", "application/json")
		if mutate != nil {
			mutate(r)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}

	nowUnix += 5
	w1 := postNote(`{"episode":"wa1","message":"Focus on unit tests next; ignore wld_abcdef1234567890abcdef"}`, nil)
	if w1.Code != http.StatusCreated {
		t.Fatalf("POST note 1 status = %d: %s", w1.Code, w1.Body.String())
	}
	if strings.Contains(w1.Body.String(), "wld_") || !strings.Contains(w1.Body.String(), "[redacted]") {
		t.Fatalf("POST note 1 did not scrub token: %s", w1.Body.String())
	}
	var nr1 episodeLiveNoteResponse
	if err := json.Unmarshal(w1.Body.Bytes(), &nr1); err != nil {
		t.Fatal(err)
	}
	if nr1.Schema != episodeLiveNoteSchema || nr1.Entry.Actor != "human" || nr1.Entry.Kind != "note" || nr1.NoteRef == "" {
		t.Fatalf("unexpected note 1 response: %+v", nr1)
	}

	nowUnix += 5
	w2 := postNote(`{"episode":"wa1","message":"Also check dark mode contrast."}`, nil)
	if w2.Code != http.StatusCreated {
		t.Fatalf("POST note 2 status = %d: %s", w2.Code, w2.Body.String())
	}

	// Re-read live feed and confirm both notes appear in order.
	reqAfter := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-live.json?episode="+ep, nil)
	recAfter := httptest.NewRecorder()
	mux.ServeHTTP(recAfter, reqAfter)
	if recAfter.Code != http.StatusOK {
		t.Fatalf("GET after notes status = %d: %s", recAfter.Code, recAfter.Body.String())
	}
	var feedAfter surfaceEpisodeLive
	if err := json.Unmarshal(recAfter.Body.Bytes(), &feedAfter); err != nil {
		t.Fatal(err)
	}
	if feedAfter.NoteCount != 2 || len(feedAfter.Entries) != 5 {
		t.Fatalf("expected 2 notes / 5 entries, got notes=%d entries=%d", feedAfter.NoteCount, len(feedAfter.Entries))
	}
	if feedAfter.Entries[3].Kind != "note" || !strings.Contains(feedAfter.Entries[3].Summary, "Focus on unit tests") ||
		feedAfter.Entries[4].Kind != "note" || feedAfter.Entries[4].Summary != "Also check dark mode contrast." {
		t.Fatalf("unexpected notes order/content: %+v", feedAfter.Entries[3:])
	}

	// 4. Advance clock past working window -> idle; advance past session expiry -> expired.
	nowUnix += 300
	recIdle := httptest.NewRecorder()
	mux.ServeHTTP(recIdle, httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-live.json?episode="+ep, nil))
	var feedIdle surfaceEpisodeLive
	_ = json.Unmarshal(recIdle.Body.Bytes(), &feedIdle)
	if feedIdle.AgentState != "idle" || !feedIdle.Live {
		t.Fatalf("expected idle + live, got state=%q live=%v", feedIdle.AgentState, feedIdle.Live)
	}

	nowUnix += 4000
	recExp := httptest.NewRecorder()
	mux.ServeHTTP(recExp, httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-live.json?episode="+ep, nil))
	var feedExp surfaceEpisodeLive
	_ = json.Unmarshal(recExp.Body.Bytes(), &feedExp)
	if feedExp.AgentState != "expired" || feedExp.Live {
		t.Fatalf("expected expired + !live, got state=%q live=%v", feedExp.AgentState, feedExp.Live)
	}
}

func TestSurfaceEpisodeLiveGuardsAndRefusals(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	cfg.SurfaceOrigins = []string{"http://localhost:7644"}
	d := newFollowDaemon(t, cfg)
	injectFollow(d, followSnapshotFor(t, "episode-live-guards", []string{"repo0"}, nil))

	ep := "wa1"
	start := overlayStart(ep, d.follow.config.Repos[0].Repo, time.Now())
	mintSurfaceTaskStart(t, d, start)

	// An episode from an unconfigured repository must be invisible in follow mode.
	other := overlayStart("w-other", "/tmp/unconfigured-repo", time.Now())
	mintSurfaceTaskStart(t, d, other)

	mux := d.Handler()

	// GET guard cases.
	for _, tc := range []struct {
		name string
		url  string
		want int
	}{
		{"foreign host", "http://evil.example/surface/episode-live.json?episode=" + ep, http.StatusMisdirectedRequest},
		{"missing query", "http://localhost:7644/surface/episode-live.json", http.StatusBadRequest},
		{"bad episode", "http://localhost:7644/surface/episode-live.json?episode=../etc", http.StatusBadRequest},
		{"unknown episode", "http://localhost:7644/surface/episode-live.json?episode=no-such-ep", http.StatusNotFound},
		{"unconfigured repo episode", "http://localhost:7644/surface/episode-live.json?episode=w-other", http.StatusNotFound},
	} {
		t.Run("GET/"+tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.url, nil))
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}

	// POST guard cases.
	makePost := func(urlStr, body string, headers map[string]string) int {
		r := httptest.NewRequest(http.MethodPost, urlStr, bytes.NewBufferString(body))
		for k, v := range headers {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w.Code
	}
	baseHeaders := func() map[string]string {
		return map[string]string{
			"Origin":         "http://localhost:7644",
			"Sec-Fetch-Site": "same-origin",
			"Content-Type":   "application/json",
		}
	}

	t.Run("POST/foreign-host", func(t *testing.T) {
		if code := makePost("http://evil.example/surface/episode-live.json", `{"episode":"wa1","message":"hi"}`, baseHeaders()); code != http.StatusMisdirectedRequest {
			t.Fatalf("status = %d, want 421", code)
		}
	})
	t.Run("POST/auth-header-refused", func(t *testing.T) {
		h := baseHeaders()
		h["Authorization"] = "Bearer wld_agent_token_must_be_refused"
		if code := makePost("http://localhost:7644/surface/episode-live.json", `{"episode":"wa1","message":"hi"}`, h); code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", code)
		}
	})
	t.Run("POST/cookie-refused", func(t *testing.T) {
		h := baseHeaders()
		h["Cookie"] = "sess=1"
		if code := makePost("http://localhost:7644/surface/episode-live.json", `{"episode":"wa1","message":"hi"}`, h); code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", code)
		}
	})
	t.Run("POST/missing-origin", func(t *testing.T) {
		h := baseHeaders()
		delete(h, "Origin")
		if code := makePost("http://localhost:7644/surface/episode-live.json", `{"episode":"wa1","message":"hi"}`, h); code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", code)
		}
	})
	t.Run("POST/cross-origin", func(t *testing.T) {
		h := baseHeaders()
		h["Origin"] = "https://evil.example"
		if code := makePost("http://localhost:7644/surface/episode-live.json", `{"episode":"wa1","message":"hi"}`, h); code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", code)
		}
	})
	t.Run("POST/cross-site-fetch", func(t *testing.T) {
		h := baseHeaders()
		h["Sec-Fetch-Site"] = "cross-site"
		if code := makePost("http://localhost:7644/surface/episode-live.json", `{"episode":"wa1","message":"hi"}`, h); code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", code)
		}
	})
	t.Run("POST/wrong-content-type", func(t *testing.T) {
		h := baseHeaders()
		h["Content-Type"] = "text/plain"
		if code := makePost("http://localhost:7644/surface/episode-live.json", `{"episode":"wa1","message":"hi"}`, h); code != http.StatusUnsupportedMediaType {
			t.Fatalf("status = %d, want 415", code)
		}
	})
	t.Run("POST/too-large", func(t *testing.T) {
		big := `{"episode":"wa1","message":"` + strings.Repeat("a", maxEpisodeNoteBodyBytes+100) + `"}`
		if code := makePost("http://localhost:7644/surface/episode-live.json", big, baseHeaders()); code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want 413", code)
		}
	})
	t.Run("POST/empty-message", func(t *testing.T) {
		if code := makePost("http://localhost:7644/surface/episode-live.json", `{"episode":"wa1","message":"   \n\t  "}`, baseHeaders()); code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", code)
		}
	})
	t.Run("POST/unknown-field", func(t *testing.T) {
		if code := makePost("http://localhost:7644/surface/episode-live.json", `{"episode":"wa1","message":"hi","approve":true}`, baseHeaders()); code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", code)
		}
	})
	t.Run("POST/unconfigured-repo", func(t *testing.T) {
		if code := makePost("http://localhost:7644/surface/episode-live.json", `{"episode":"w-other","message":"hi"}`, baseHeaders()); code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", code)
		}
	})
}

func TestSurfaceEpisodeLiveIgnoresForgedNotesAndReflectsFinish(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	cfg.SurfaceOrigins = []string{"http://localhost:7644"}
	d := newFollowDaemon(t, cfg)
	injectFollow(d, followSnapshotFor(t, "episode-live-finish", []string{"repo0"}, nil))

	ep := "wa1"
	start := overlayStart(ep, d.follow.config.Repos[0].Repo, time.Now().Add(-time.Minute))
	mintSurfaceTaskStart(t, d, start)

	ctx := boundedTestContext(t)
	// Put a forged note with wrong provenance at the head; live feed must ignore it.
	forgedPayload, _ := json.Marshal(episodeNote{
		Episode:   ep,
		Message:   "forged by agent",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Actor:     "human",
	})
	forgedObj := store.Object{
		Hash:          hashref.SumSHA256(forgedPayload),
		InterfaceHash: hashref.SumSHA256([]byte(EpisodeNoteV1)),
		SemanticID:    EpisodeNoteV1,
		Provenance:    "agent:spoofed",
		Payload:       forgedPayload,
	}
	if err := d.store.PutObject(ctx, forgedObj); err != nil {
		t.Fatal(err)
	}
	if err := d.store.SetRegistryHead(ctx, episodeNotesHead(ep), forgedObj.Hash); err != nil {
		t.Fatal(err)
	}

	// Put a trusted finish record -> agentState becomes "finished", live=false.
	fin := EpisodeFinish{
		Episode:    ep,
		Branch:     "world/" + ep,
		Commit:     "abcdef1234567890",
		Outcome:    "done",
		FinishedAt: time.Now().UTC().Format(time.RFC3339),
		PR:         FinishPR{Number: 42, URL: "https://github.com/example/repo/pull/42"},
	}
	finPayload, _ := json.Marshal(fin)
	finObj := store.Object{
		Hash:          hashref.SumSHA256(finPayload),
		InterfaceHash: hashref.SumSHA256([]byte(EpisodeFinishV1)),
		SemanticID:    EpisodeFinishV1,
		Provenance:    finishProvenance,
		Payload:       finPayload,
	}
	if err := d.store.PutObject(ctx, finObj); err != nil {
		t.Fatal(err)
	}
	if err := d.store.SetRegistryHead(ctx, finishHead(ep), finObj.Hash); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	d.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-live.json?episode="+ep, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var out surfaceEpisodeLive
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.NoteCount != 0 || strings.Contains(rec.Body.String(), "forged by agent") {
		t.Fatalf("forged note was accepted: %+v", out)
	}
	if out.AgentState != "finished" || out.Live {
		t.Fatalf("expected finished + !live, got state=%q live=%v", out.AgentState, out.Live)
	}
	foundFinish := false
	for _, e := range out.Entries {
		if e.Kind == "finish" && strings.Contains(e.Summary, "PR #42") {
			foundFinish = true
		}
	}
	if !foundFinish {
		t.Fatalf("finish entry missing: %+v", out.Entries)
	}
}

func TestSurfaceEpisodeLiveRefusalAndNotFoundReasons(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	cfg.SurfaceOrigins = []string{"http://localhost:7644"}
	d := newFollowDaemon(t, cfg)
	nowUnix := time.Now().Unix()
	d.approveNow = func() int64 { return nowUnix }
	injectFollow(d, followSnapshotFor(t, "episode-live-reasons", []string{"repo0"}, nil))

	ep := "wa1"
	start := overlayStart(ep, d.follow.config.Repos[0].Repo, time.Unix(nowUnix-120, 0).UTC())
	mintSurfaceTaskStart(t, d, start)

	ctx := boundedTestContext(t)
	putObj := func(semanticID string, payload []byte) store.Object {
		t.Helper()
		obj := store.Object{
			Hash:          hashref.SumSHA256(payload),
			InterfaceHash: hashref.SumSHA256([]byte(semanticID)),
			SemanticID:    semanticID,
			Provenance:    "test",
			Payload:       payload,
		}
		if err := d.store.PutObject(ctx, obj); err != nil {
			t.Fatal(err)
		}
		return obj
	}

	var prevWorld store.World
	var prevEntry store.LogEntry
	hasPrev := false
	seedCall := func(seq int, logicalTime int64, tool string, input map[string]any, planRef string, effects []string) {
		t.Helper()
		inObj := putObj("world/tool-input/v1", mustMarshal(t, input))
		invID := "mcp:" + ep + ":call-" + strings.Repeat("x", seq)
		recMap := map[string]any{
			"episodeId":    ep,
			"invocationId": invID,
			"skillId":      tool,
			"input":        inObj.Hash.String(),
			"effects":      effects,
		}
		if planRef != "" {
			recMap["plan"] = planRef
		}
		recObj := putObj(coordinator.RecordV2, mustMarshal(t, recMap))
		var c store.Commit
		if !hasPrev {
			c = genesisCommit("reasons-0")
		} else {
			obj := testObject("reasons-" + invID)
			eh := hashref.SumSHA256([]byte("entry-" + invID))
			c = store.Commit{
				ObservedHead: prevWorld.Ref,
				Objects:      []store.Object{obj},
				NextWorld: store.World{
					Ref:       hashref.SumSHA256([]byte("world-" + invID)),
					Revision:  prevWorld.Revision + 1,
					StateRoot: hashref.SumSHA256([]byte("state-" + invID)),
					LogHead:   eh,
				},
				Entry: store.LogEntry{
					Header: store.LogHeader{
						EntryIndex:     prevEntry.Header.EntryIndex + 1,
						SemanticsEpoch: 1,
						TransitionFn:   recObj.Hash,
						Interpreter:    recObj.Hash,
						PrevEntryHash:  prevEntry.EntryHash,
						WrittenBy:      "test",
					},
					EntryHash:     eh,
					TransitionRef: obj.Hash,
				},
			}
		}
		if err := d.store.Commit(ctx, c); err != nil {
			t.Fatal(err)
		}
		prevWorld = c.NextWorld
		prevEntry = c.Entry
		hasPrev = true
		if _, _, err := d.store.AppendIntent(ctx, invID, store.JournalIntent{
			InvocationID:  invID,
			WorldRef:      c.NextWorld.Ref,
			EntryHash:     c.Entry.EntryHash,
			ObservedHead:  c.NextWorld.Ref,
			PrevEntryHash: c.Entry.EntryHash,
			TransitionFn:  recObj.Hash,
			TransitionRef: recObj.Hash,
			Interpreter:   recObj.Hash,
			LogicalTime:   logicalTime,
		}); err != nil {
			t.Fatal(err)
		}
		if _, _, err := d.store.AppendOutcome(ctx, invID, store.JournalOutcome{
			InvocationID: invID,
			Status:       "committed",
			ResultRef:    c.NextWorld.Ref,
		}); err != nil {
			t.Fatal(err)
		}
	}

	// 1. Policy/plan refusal (zero effects, plan result has refused reason with a secret token).
	planObj := putObj("world/plan/v1", []byte(`{"result":{"ok":false,"refused":"path outside worktree (token ghp_1234567890abcdefghijklmno)"}}`))
	seedCall(1, nowUnix-60, "ailang-read", map[string]any{"path": "secret.txt"}, planObj.Hash.String(), nil)

	// 2. Benign handler not_found (effect allowed by policy, handler returned ok:false + not_found).
	nfRes := putObj(broker.EffectResultV1, []byte(`{"ok":false,"error":"not_found","message":"file missing.go not found"}`))
	nfEff := putObj(broker.EffectRecordV1, broker.EncodeRecord(broker.EffectRecord{
		Effect:       "Workspace.Read",
		Scope:        "worktree",
		Cost:         1,
		BudgetBefore: 100,
		BudgetAfter:  99,
		Allowed:      true,
		RequestRef:   nfRes.Hash,
		ResultRef:    nfRes.Hash,
	}))
	seedCall(2, nowUnix-50, "ailang-read", map[string]any{"path": "missing.go"}, "", []string{nfEff.Hash.String()})

	// 3. Handler non-zero exit error (effect allowed by policy, handler returned ok:false + stderr).
	errRes := putObj(broker.EffectResultV1, []byte(`{"ok":false,"exit_code":1,"stderr":"FAIL TestWidget\nmore details"}`))
	errEff := putObj(broker.EffectRecordV1, broker.EncodeRecord(broker.EffectRecord{
		Effect:       "Workspace.Exec",
		Scope:        "worktree",
		Cost:         1,
		BudgetBefore: 99,
		BudgetAfter:  98,
		Allowed:      true,
		RequestRef:   errRes.Hash,
		ResultRef:    errRes.Hash,
	}))
	seedCall(3, nowUnix-40, "workspace-exec", map[string]any{"command": "go-test"}, "", []string{errEff.Hash.String()})

	// 4. Broker effect denial (Allowed=false with Denial reason).
	denEff := putObj(broker.EffectRecordV1, broker.EncodeRecord(broker.EffectRecord{
		Effect:       "Workspace.Exec",
		Scope:        "worktree",
		Cost:         1,
		BudgetBefore: 0,
		BudgetAfter:  0,
		Allowed:      false,
		Denial:       "budget exhausted",
		RequestRef:   errRes.Hash,
	}))
	seedCall(4, nowUnix-30, "workspace-exec", map[string]any{"command": "go-test"}, "", []string{denEff.Hash.String()})

	rec := httptest.NewRecorder()
	d.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-live.json?episode="+ep, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET episode-live.json status = %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "ghp_") {
		t.Fatalf("live feed leaked token in reason: %s", rec.Body.String())
	}
	var feed surfaceEpisodeLive
	if err := json.Unmarshal(rec.Body.Bytes(), &feed); err != nil {
		t.Fatal(err)
	}
	var tools []liveFeedEntry
	for _, e := range feed.Entries {
		if e.Kind == "tool" {
			tools = append(tools, e)
		}
	}
	if len(tools) != 4 {
		t.Fatalf("expected 4 tool entries, got %d: %+v", len(tools), tools)
	}

	// Verify 1: policy/plan refusal.
	if tools[0].Status != "refused" || tools[0].Actor != "world" ||
		!strings.Contains(tools[0].Reason, "path outside worktree") ||
		!strings.Contains(tools[0].Reason, "[redacted]") ||
		!strings.Contains(tools[0].Detail, "reason path outside worktree") {
		t.Fatalf("unexpected policy refusal entry: %+v", tools[0])
	}
	// Verify 2: benign handler not_found (distinct from refused).
	if tools[1].Status != "not_found" || tools[1].Actor != "agent" ||
		!strings.Contains(tools[1].Reason, "not_found") ||
		!strings.Contains(tools[1].Detail, "reason not_found") {
		t.Fatalf("unexpected not_found entry: %+v", tools[1])
	}
	// Verify 3: handler non-zero error (distinct from refused).
	if tools[2].Status != "error" || tools[2].Actor != "agent" ||
		!strings.Contains(tools[2].Reason, "FAIL TestWidget") ||
		!strings.Contains(tools[2].Detail, "reason FAIL TestWidget") {
		t.Fatalf("unexpected handler error entry: %+v", tools[2])
	}
	// Verify 4: broker effect denial.
	if tools[3].Status != "denied" || tools[3].Actor != "world" ||
		tools[3].Reason != "budget exhausted" ||
		!strings.Contains(tools[3].Detail, "reason budget exhausted") {
		t.Fatalf("unexpected broker denial entry: %+v", tools[3])
	}
}
