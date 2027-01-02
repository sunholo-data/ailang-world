package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/episodeguard"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestSurfaceReviewFollowUpValidationAndLiveEpisodeNote(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	cfg.SurfaceOrigins = []string{"http://localhost:7644"}
	d := newFollowDaemon(t, cfg)
	nowUnix := time.Now().Unix()
	d.approveNow = func() int64 { return nowUnix }
	injectFollow(d, followSnapshotFor(t, "review-followup", []string{"repo0"}, nil))

	repo := d.follow.config.Repos[0].Repo
	ep := "ep-followup-live"
	start := overlayStart(ep, repo, time.Unix(nowUnix-120, 0).UTC())
	start.Branch = "world/" + ep
	mintSurfaceTaskStart(t, d, start)

	launcherCalled := false
	d.episodeLauncher = func(req episodeLaunchExec) error {
		launcherCalled = true
		return nil
	}

	h := d.Handler()
	post := func(body string, host, origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "http://"+host+"/surface/review-followup", strings.NewReader(body))
		req.Host = host
		req.Header.Set("Content-Type", "application/json")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// 1. Cross-origin refused with 403.
	if rec := post(`{"episode":"`+ep+`","message":"fix"}`, "localhost:7644", "https://evil.example"); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin status = %d, want 403", rec.Code)
	}
	// 2. Empty message refused with 400 (ChangeRequestRefusal -> empty_message).
	if rec := post(`{"episode":"`+ep+`","message":"   "}`, "localhost:7644", "http://localhost:7644"); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty message status = %d, want 400", rec.Code)
	}
	// 3. Invalid evidence_digest refused with 400 (ChangeRequestRefusal -> invalid_digest).
	if rec := post(`{"episode":"`+ep+`","message":"fix","evidence_digest":"sha256:bad"}`, "localhost:7644", "http://localhost:7644"); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad digest status = %d, want 400", rec.Code)
	}
	// 4. Invalid evidence ref kind refused with 400 (ChangeRequestRefusal -> invalid_ref).
	if rec := post(`{"episode":"`+ep+`","message":"fix","evidence_refs":[{"id":"e1","kind":"narrative"}]}`, "localhost:7644", "http://localhost:7644"); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad ref kind status = %d, want 400", rec.Code)
	}

	// 5. Valid change request against a LIVE episode records immutable note with evidence refs
	//    and does NOT spawn a duplicate launcher even when resume=true.
	evDigest := "sha256:" + strings.Repeat("c", 64)
	itemDigest := "sha256:" + strings.Repeat("d", 64)
	payload, _ := json.Marshal(surfaceReviewFollowUpRequest{
		Episode:        ep,
		Message:        "Tighten the badge contrast and verify mobile viewport.",
		EvidenceDigest: evDigest,
		EvidenceRefs: []reviewEvidenceRef{
			{ID: "ev-image-out/shot.png", Kind: "image", Title: "shot.png", Path: "out/shot.png", Digest: itemDigest},
		},
		Resume: true,
	})
	rec := post(string(payload), "localhost:7644", "http://localhost:7644")
	if rec.Code != http.StatusCreated {
		t.Fatalf("live follow-up status = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}
	if launcherCalled {
		t.Fatal("launcher must not be called when episode session is already live")
	}
	var resp surfaceReviewFollowUpResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode resp: %v", err)
	}
	if resp.Schema != SurfaceReviewFollowUpSchema || resp.Mode != "note_open_episode" || resp.EvidenceRefCount != 1 || resp.EvidenceDigest != evDigest {
		t.Fatalf("unexpected live follow-up response: %+v", resp)
	}
	if resp.Entry.Title != "Requested changes" || !strings.Contains(resp.Entry.Summary, "[Request changes]") || !strings.Contains(resp.Entry.Summary, "out/shot.png") {
		t.Fatalf("unexpected feed entry: %+v", resp.Entry)
	}

	// Verify the recorded change request appears in GET /surface/episode-live.json.
	liveReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/episode-live.json?episode="+ep, nil)
	liveReq.Host = "localhost:7644"
	liveRec := httptest.NewRecorder()
	h.ServeHTTP(liveRec, liveReq)
	if liveRec.Code != http.StatusOK {
		t.Fatalf("GET episode-live status = %d, body=%s", liveRec.Code, liveRec.Body.String())
	}
	var live surfaceEpisodeLive
	if err := json.Unmarshal(liveRec.Body.Bytes(), &live); err != nil {
		t.Fatalf("decode live: %v", err)
	}
	foundNote := false
	for _, e := range live.Entries {
		if e.Kind == "note" && e.Title == "Requested changes" && e.Ref == resp.NoteRef {
			foundNote = true
			if !strings.Contains(e.Detail, "1 evidence ref") {
				t.Fatalf("expected evidence ref count in detail, got %q", e.Detail)
			}
		}
	}
	if !foundNote {
		t.Fatalf("recorded change request not found in episode-live entries: %+v", live.Entries)
	}
}

func TestSurfaceReviewFollowUpResumesPausedEpisodeWithAllowance(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	cfg.SurfaceOrigins = []string{"http://localhost:7644"}
	presetsDir := t.TempDir()
	cfg.PresetsDir = presetsDir
	d := newFollowDaemon(t, cfg)
	nowUnix := time.Date(2027, 1, 2, 8, 30, 0, 0, time.UTC).Unix()
	d.approveNow = func() int64 { return nowUnix }
	injectFollow(d, followSnapshotFor(t, "review-followup-resume", []string{"repo0"}, nil))

	repo := d.follow.config.Repos[0].Repo
	presetName := "world-dev"
	presetRaw := []byte(`{"name":"world-dev","repo":"` + repo + `","agent":"agy","grants":[{"effect":"Workspace.Read","scope":"` + repo + `","budget":10}]}`)
	if err := os.WriteFile(filepath.Join(presetsDir, presetName+".json"), presetRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(presetRaw)
	presetSHA := hex.EncodeToString(sum[:])

	ep := "ep-followup-paused"
	start := overlayStart(ep, repo, time.Unix(nowUnix-7200, 0).UTC())
	start.Branch = "world/" + ep
	start.Preset = store.StartPreset{Name: presetName, SHA256: presetSHA}
	mintSurfaceTaskStart(t, d, start)

	// Advance daemon clock past mintSurfaceTaskStart's 1h session expiry so the episode is paused.
	nowUnix = time.Now().Unix() + 7200
	d.approveNow = func() int64 { return nowUnix }

	// Stub duplicate guard to avoid real external ailang binary in unit test.
	d.episodeGuardCheck = func(_ context.Context, req episodeguard.Request) (episodeguard.Reservation, error) {
		return episodeguard.Reservation{LaunchID: "launch-followup-1", TaskSHA256: req.TaskSHA256}, nil
	}

	var gotLaunch episodeLaunchExec
	launchCount := 0
	d.episodeLauncher = func(req episodeLaunchExec) error {
		launchCount++
		gotLaunch = req
		return nil
	}

	h := d.Handler()
	post := func(reqBody surfaceReviewFollowUpRequest) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/review-followup", bytes.NewReader(raw))
		req.Host = "localhost:7644"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://localhost:7644")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// 1. Paused episode + resume=true WITHOUT an active standing allowance -> 403 AllowanceRequired.
	recNoAllow := post(surfaceReviewFollowUpRequest{
		Episode: ep,
		Message: "Please add unit tests for the edge case.",
		Resume:  true,
	})
	if recNoAllow.Code != http.StatusForbidden {
		t.Fatalf("resume without allowance status = %d, want 403; body=%s", recNoAllow.Code, recNoAllow.Body.String())
	}
	if !strings.Contains(recNoAllow.Body.String(), "AllowanceRequired") {
		t.Fatalf("expected AllowanceRequired refusal, got %s", recNoAllow.Body.String())
	}
	if launchCount != 0 {
		t.Fatal("launcher must not be called when standing allowance is absent")
	}

	// 2. Paused episode + resume=false works without an allowance (note_only -> 201).
	recNoteOnly := post(surfaceReviewFollowUpRequest{
		Episode: ep,
		Message: "Recording review feedback only.",
		Resume:  false,
	})
	if recNoteOnly.Code != http.StatusCreated {
		t.Fatalf("note_only status = %d, want 201; body=%s", recNoteOnly.Code, recNoteOnly.Body.String())
	}
	var respNoteOnly surfaceReviewFollowUpResponse
	if err := json.Unmarshal(recNoteOnly.Body.Bytes(), &respNoteOnly); err != nil {
		t.Fatal(err)
	}
	if respNoteOnly.Mode != "note_only" || launchCount != 0 {
		t.Fatalf("expected note_only without launch, got %+v launchCount=%d", respNoteOnly, launchCount)
	}

	// 3. Grant an active standing allowance matching presetSHA, then resume=true -> 202 Accepted + spawns run on start.Branch.
	creds, err := store.OpenCredentials(d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	al := approval.StandingAllowance{
		Schema:             approval.AllowanceSchema,
		PresetName:         presetName,
		PresetSHA256:       presetSHA,
		Repos:              []string{repo},
		Grants:             []approval.Grant{{Effect: "Workspace.Read", Scope: repo, Budget: 10}},
		TTLSeconds:         3600,
		MaxPerDay:          10,
		ValidDays:          7,
		WorldDB:            filepath.Clean(d.cfg.DBPath),
		CredentialsDB:      filepath.Clean(d.credentialsPath),
		WorkspaceRoot:      filepath.Dir(d.cfg.DBPath),
		ExcludeMissionLoop: true,
	}
	alPayload, err := approval.CanonicalAllowance(al)
	if err != nil {
		_ = creds.Close()
		t.Fatal(err)
	}
	alDigest, err := approval.AllowanceDigest(al)
	if err != nil {
		_ = creds.Close()
		t.Fatal(err)
	}
	if err := creds.GrantAllowance(boundedTestContext(t), store.StandingAllowanceRow{
		AllowanceID:  "sa-0123456789abcdef",
		PresetName:   presetName,
		PresetSHA256: presetSHA,
		Payload:      alPayload,
		Digest:       hex.EncodeToString(alDigest[:]),
		Challenge:    strings.Repeat("a", 64),
		MaxPerDay:    10,
		TTLS:         3600,
		ApprovedAt:   nowUnix - 60,
		ExpiresAt:    nowUnix + 86400,
		ApprovedBy:   "tty",
	}); err != nil {
		_ = creds.Close()
		t.Fatal(err)
	}
	_ = creds.Close()

	evDigest := "sha256:" + strings.Repeat("e", 64)
	itemDigest := "sha256:" + strings.Repeat("f", 64)
	recResume := post(surfaceReviewFollowUpRequest{
		Episode:        ep,
		Message:        "Fix the failing check and regenerate the screenshot.",
		EvidenceDigest: evDigest,
		EvidenceRefs: []reviewEvidenceRef{
			{ID: "ev-chk-1", Kind: "check", Title: "go test ./host/approval", Digest: itemDigest},
		},
		Resume: true,
	})
	if recResume.Code != http.StatusAccepted {
		t.Fatalf("resume with allowance status = %d, want 202; body=%s", recResume.Code, recResume.Body.String())
	}
	var respResume surfaceReviewFollowUpResponse
	if err := json.Unmarshal(recResume.Body.Bytes(), &respResume); err != nil {
		t.Fatal(err)
	}
	if respResume.Mode != "note_and_resume" || respResume.LaunchID != "launch-followup-1" || respResume.Preset != presetName || respResume.Branch != "world/"+ep {
		t.Fatalf("unexpected resume response: %+v", respResume)
	}
	if launchCount != 1 {
		t.Fatalf("expected 1 launcher invocation, got %d", launchCount)
	}
	argsJoined := strings.Join(gotLaunch.Args, " ")
	if !strings.Contains(argsJoined, "run "+presetName+" --headless") || !strings.Contains(argsJoined, "--branch world/"+ep) {
		t.Fatalf("unexpected launcher args: %v", gotLaunch.Args)
	}
	taskBytes, err := os.ReadFile(gotLaunch.TaskFile)
	if err != nil {
		t.Fatalf("read task file %s: %v", gotLaunch.TaskFile, err)
	}
	taskText := string(taskBytes)
	for _, want := range []string{ep, "world/" + ep, respResume.NoteRef, evDigest, "Fix the failing check", "go test ./host/approval", itemDigest} {
		if !strings.Contains(taskText, want) {
			t.Errorf("follow-up task brief missing %q:\n%s", want, taskText)
		}
	}
	_ = approval.ApprovalEvidenceSchema
}
