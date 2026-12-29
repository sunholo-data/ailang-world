package daemon

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/surfacefollow"
	"github.com/sunholo-data/ailang-world/host/surfacepage"
)

// Row 220 M3 end to end: real credentials and world stores, the daemon's
// episode source, and the served follow routes. Fake identities only.

const leakedPreset = `{"schema":"world/preset/v1","secret":"preset-bytes-do-not-serve"}`

func overlayStart(ep, repo string, now time.Time) *store.EpisodeStart {
	return &store.EpisodeStart{Schema: "world/episode-start/v1", Episode: ep, StartedAt: now.Add(-time.Hour).Format(time.RFC3339),
		Preset: store.StartPreset{Name: "attended", Path: "/home/operator/.ailang-world/presets/attended.json", SHA256: "sha256:p", Bytes: leakedPreset},
		Repo:   repo, Remote: store.StartRemote{Name: "origin", URL: "https://operator:remote-token@example.invalid/world.git"},
		Base: store.StartBase{Branch: "dev", SHA: strings.Repeat("3", 40)}, Branch: "trial/" + ep, Agent: "claude", Model: "opus",
		Task:   &store.StartTask{Path: "/home/operator/tasks/" + ep + ".md", SHA256: "sha256:t", Title: "Ask operator@example.invalid about " + ep},
		Checks: []store.StartCheck{{Name: "unit", Argv: []string{"go", "test", "./secret-check/..."}, Cwd: "/home/operator/dev/world"}},
		TTLS:   3600}
}

func putFinish(t *testing.T, d *Daemon, record EpisodeFinish, provenance string) {
	t.Helper()
	payload, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	ctx := boundedTestContext(t)
	obj := store.Object{Hash: hashref.SumSHA256(payload), InterfaceHash: hashref.SumSHA256([]byte(EpisodeFinishV1)),
		SemanticID: EpisodeFinishV1, Provenance: provenance, Payload: payload}
	if err := d.store.PutObject(ctx, obj); err != nil {
		t.Fatal(err)
	}
	if err := d.store.SetRegistryHead(ctx, finishHead(record.Episode), obj.Hash); err != nil {
		t.Fatal(err)
	}
}

func TestSurfaceFollowOpenEpisodes(t *testing.T) {
	cfg, root := followFixture(t, 1)
	d := newFollowDaemon(t, cfg)
	repo := d.follow.config.Repos[0].Repo
	// A start may record a symlinked spelling of the configured checkout.
	link := filepath.Join(root, "repo-link")
	if err := os.Symlink(repo, link); err != nil {
		t.Fatal(err)
	}
	elsewhere := filepath.Join(root, "unconfigured")
	if err := os.Mkdir(elsewhere, 0700); err != nil {
		t.Fatal(err)
	}
	now := followClock{}.Now()
	w, err := store.OpenCredentials(d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	ctx := boundedTestContext(t)
	mint := func(id, ep string, created, expires int64, start *store.EpisodeStart) {
		t.Helper()
		row := store.SessionRow{CredentialID: id, EpisodeID: ep, GrantsJSON: "[]", CreatedAt: created, ExpiresAt: expires}
		if start != nil {
			err = w.MintSessionWithStart(ctx, row, start)
		} else {
			err = w.MintSession(ctx, row)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	// More rows than the page's 500-row bound: the join must read them all.
	for i := 0; i < store.MaxListSessions+5; i++ {
		mint(fmt.Sprintf("old-%04d", i), fmt.Sprintf("old-%04d", i), now.Unix()-90000+int64(i), now.Unix()-86400, nil)
	}
	live := now.Unix() + 3600
	mint("cred-w1-a", "w1", now.Unix()-60, live, overlayStart("w1", link, now))
	mint("cred-w1-b", "w1", now.Unix()-30, live, nil)
	mint("cred-w2", "w2", now.Unix()-20, live, overlayStart("w2", elsewhere, now))
	mint("cred-legacy", "legacy", now.Unix()-10, live, nil)
	mint("cred-w4", "w4", now.Unix()-5, live, overlayStart("w4", repo, now))
	mint("cred-w5", "w5", now.Unix()-4, live, overlayStart("w5", repo, now))
	mint("cred-late", "late", now.Unix()-1, live, overlayStart("late", repo, now))
	ended := now.Add(-2 * time.Minute).Format(time.RFC3339)
	for _, run := range []struct {
		episode string
		exit    int
	}{
		{"w1", 1}, {"w1", 0},
		{"w4", 0}, {"w4", 1},
	} {
		if err := w.AppendEpisodeLaunch(ctx, run.episode, store.EpisodeLaunch{
			EndedAt: ended, Exit: run.exit, FinishReason: "exit",
			Transcript: "/synthetic/private-stream", ArgvRedacted: []string{"private-argv-marker"},
		}); err != nil {
			t.Fatal(err)
		}
	}
	// Finish records, then revoke: the operator's record makes w4 PR open;
	// an object under the same head from any other writer is not a finish.
	putFinish(t, d, EpisodeFinish{Episode: "w4", Branch: "trial/w4", Commit: strings.Repeat("9", 40), Remote: "origin",
		PR: FinishPR{URL: "https://example.invalid/pull/12", Number: 12}, Outcome: "done"}, finishProvenance)
	putFinish(t, d, EpisodeFinish{Episode: "w5", Branch: "trial/w5", Commit: strings.Repeat("8", 40),
		PR: FinishPR{Number: 13}, Outcome: "done"}, "session:forged")
	for _, id := range []string{"cred-w4", "cred-w5"} {
		if err := w.RevokeSession(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	_ = w.Close()

	startFollowTest(t, d, &followGit{})
	waitFollow(t, func() bool {
		s := d.follow.publisher.Snapshot()
		return len(s.Envelope.Repos) == 1 && s.Envelope.Open != nil
	})
	body := followRequest(d, "/surface/index.json")
	if body.Code != 200 {
		t.Fatalf("%d %s", body.Code, body.Body)
	}
	ix, err := surface.DecodeFollow(body.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	o := ix.Open
	got := map[string]surface.OpenEpisode{}
	for _, e := range o.Episodes {
		got[e.Episode] = e
	}
	if o.Status != surface.OpenComplete || len(o.Episodes) != 5 || o.Unconfigured != 1 {
		t.Fatalf("%s %q episodes=%d unconfigured=%d", o.Status, o.Reason, len(o.Episodes), o.Unconfigured)
	}
	if e := got["w2"]; e.ID != "unconfigured:episode:w2" || e.Repo != surface.UnconfiguredRepoID || e.State != surface.OpenRunning || !e.BaseOutsideWindow || e.Anchor != "" {
		t.Fatalf("w2 unconfigured episode: %+v", e)
	}
	if e := got["w1"]; e.ID != "repo0:episode:w1" || e.State != surface.OpenRunning || e.Anchor != "repo0:commit:"+strings.Repeat("3", 40) ||
		e.Agent != "claude" || e.Model != "opus" || e.Branch != "trial/w1" || e.Task != "Ask [email] about w1" || !e.SessionLive ||
		e.LastRun == nil || e.LastRun.Failed || e.LastRun.EndedAt != ended {
		t.Fatalf("w1: %+v", e)
	}
	if e := got["w4"]; e.State != surface.OpenPR || e.PR != 12 || e.SessionLive || e.LastRun == nil || !e.LastRun.Failed || e.LastRun.EndedAt != ended {
		t.Fatalf("w4: %+v", e)
	}
	if e := got["w5"]; e.State != surface.OpenEnded || e.PR != 0 || e.EndedAt != now.Format(time.RFC3339) {
		t.Fatalf("forged finish trusted: %+v", e)
	}
	if e := got["late"]; e.State != surface.OpenRunning || e.LastRun != nil {
		t.Fatalf("row past the 500-row page not joined: %+v", e)
	}
	want := `[{legacy start record unavailable}]`
	if fmt.Sprint(o.Running) != want {
		t.Fatalf("running %v", o.Running)
	}
	status := followRequest(d, "/surface/follow-status.json")
	var doc surfacefollow.StatusDocument
	if json.Unmarshal(status.Body.Bytes(), &doc) != nil || doc.Open == nil || doc.Open.Status != surface.OpenComplete ||
		doc.Open.Episodes != 5 || doc.Open.Running != 1 || doc.Generation != ix.Generation {
		t.Fatalf("status %s", status.Body)
	}
	for _, out := range []string{body.Body.String(), status.Body.String()} {
		for _, secret := range []string{"preset-bytes-do-not-serve", "presets/attended.json", "remote-token", "example.invalid",
			"tasks/w1.md", "secret-check", "operator@", root, repo, link, elsewhere, "cred-w1-a", "/home/operator", "private-stream", "private-argv-marker"} {
			if strings.Contains(out, secret) {
				t.Fatalf("leaked %q: %s", secret, out)
			}
		}
	}
}

func TestFollowEpisodesSourceFailsClosed(t *testing.T) {
	src := newFollowEpisodes(filepath.Join(t.TempDir(), "missing", store.CredentialsFileName), nil)
	if _, err := src.ReadEpisodes(boundedTestContext(t), time.Now(), nil); err == nil {
		t.Fatal("a missing credentials store read as zero running")
	}
}

func TestFollowEpisodesReadsConsumedMintRequestsWithoutStartRecord(t *testing.T) {
	now := time.Date(2026, 12, 7, 9, 10, 0, 0, time.UTC)
	dir := t.TempDir()
	credPath := filepath.Join(dir, store.CredentialsFileName)
	creds, err := store.OpenCredentials(credPath)
	if err != nil {
		t.Fatal(err)
	}
	ctx := boundedTestContext(t)
	reqJSON := []byte(`{"schema":"world/mint-request/v1","episode":"ple-live-1","repo":"/tmp/ephemeral-task-repo","branch":"world/ple-live-1","agent":"claude","model":"opus","ttl_s":3600}`)
	reqRow := store.MintRequestRow{
		RequestID: "mr-0123456789abcdef",
		Request:   reqJSON,
		Digest:    strings.Repeat("a", 64),
		Challenge: strings.Repeat("b", 64),
		EpisodeID: "ple-live-1",
		CreatedAt: now.Add(-2 * time.Minute).Unix(),
		ExpiresAt: now.Add(8 * time.Minute).Unix(),
	}
	if err := creds.PutMintRequest(ctx, reqRow, now.Add(-2*time.Minute).Unix()); err != nil {
		t.Fatal(err)
	}
	sess := store.SessionRow{
		CredentialID: strings.Repeat("c", 64),
		EpisodeID:    "ple-live-1",
		GrantsJSON:   "[]",
		CreatedAt:    now.Add(-time.Minute).Unix(),
		ExpiresAt:    now.Add(59 * time.Minute).Unix(),
	}
	if err := creds.MintSessionForRequest(ctx, sess, store.RequestConsume{
		ID:         reqRow.RequestID,
		Digest:     reqRow.Digest,
		Challenge:  reqRow.Challenge,
		ApprovedBy: "tty",
		Clock:      func() int64 { return now.Add(-time.Minute).Unix() },
		Check:      func(int64) error { return nil },
	}); err != nil {
		t.Fatal(err)
	}
	_ = creds.Close()

	src := newFollowEpisodes(credPath, nil)
	facts, err := src.ReadEpisodes(ctx, now, nil)
	if err != nil {
		t.Fatal(err)
	}
	o := surfacefollow.BuildOverlay(nil, &facts, false)
	if o == nil || len(o.Episodes) != 1 || o.Unconfigured != 1 || len(o.Running) != 0 {
		t.Fatalf("overlay = %+v", o)
	}
	ep := o.Episodes[0]
	if ep.ID != "unconfigured:episode:ple-live-1" || ep.State != surface.OpenRunning || !ep.SessionLive ||
		ep.Agent != "claude" || ep.Model != "opus" || ep.Branch != "world/ple-live-1" {
		t.Fatalf("episode = %+v", ep)
	}
}

func TestSurfaceFollowCloudRunEpisodesProjection(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	d := newFollowDaemon(t, cfg)
	repo := d.follow.config.Repos[0].Repo
	presetsDir := t.TempDir()
	d.presetsDir = presetsDir

	cloudSHA := writeCloudPresetFileWithRepo(t, presetsDir, "ailang-backlog-cloud", repo, "ailang-agent-executor-codex-go", 4)
	now := followClock{}.Now()

	// Seed one local episode in credentials.db to verify deduplication.
	w, err := store.OpenCredentials(d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	ctx := boundedTestContext(t)
	dupEp := "sched-20261229t110000z-localdup"
	if err := w.MintSessionWithStart(ctx, store.SessionRow{
		CredentialID: "cred-dup",
		EpisodeID:    dupEp,
		GrantsJSON:   "[]",
		CreatedAt:    now.Unix() - 120,
		ExpiresAt:    now.Unix() + 3600,
	}, overlayStart(dupEp, repo, now)); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()

	st, err := d.scheduleStore()
	if err != nil {
		t.Fatal(err)
	}
	specOK := approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "ailang-backlog",
		Name:            "AILANG Backlog",
		Preset:          "ailang-backlog-cloud",
		PresetSHA256:    cloudSHA,
		Task:            "Resolve next backlog item",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    3600,
		AllowAutonomous: true,
	}
	if _, err := st.Upsert(specOK, now.Add(-48*time.Hour)); err != nil {
		t.Fatal(err)
	}

	// 1. Old settled Cloud Run episode (>24h ago) — should NOT appear.
	oldEp := "sched-20261227t080000z-oldcloud"
	if err := st.RecordStartCloud("ailang-backlog", oldEp, "ailang-backlog-cloud",
		"projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-old",
		"gs://sunholo-world-episodes/episodes/"+oldEp+"/result.json",
		now.Add(-30*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordFinish("ailang-backlog", oldEp, true, 0, "old run", now.Add(-29*time.Hour)); err != nil {
		t.Fatal(err)
	}

	// 2. Recently settled OK Cloud Run episode (within 24h) with PR and delivery note.
	okEp := "sched-20261229t090000z-cloudok1"
	okExec := "projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-ok-1"
	if err := st.RecordStartCloud("ailang-backlog", okEp, "ailang-backlog-cloud",
		okExec, "gs://sunholo-world-episodes/episodes/"+okEp+"/result.json",
		now.Add(-3*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordFinish("ailang-backlog", okEp, true, 0, "Fixed evaluator edge case", now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordDelivery("ailang-backlog", strings.Repeat("a", 40), "auto_merge_armed", 1255,
		"https://github.com/sunholo-data/ailang/pull/1255", "auto-merge armed on PR #1255", now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}

	// 3. Recently settled FAILED Cloud Run episode (within 24h).
	failEp := "sched-20261229t100000z-cloudfail"
	failExec := "projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-fail-1"
	if err := st.RecordStartCloud("ailang-backlog", failEp, "ailang-backlog-cloud",
		failExec, "gs://sunholo-world-episodes/episodes/"+failEp+"/result.json",
		now.Add(-90*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordFinish("ailang-backlog", failEp, false, 0, "codex auth error", now.Add(-80*time.Minute)); err != nil {
		t.Fatal(err)
	}

	// 4. Duplicate episode ID already in local credentials.db — must not duplicate.
	if err := st.RecordStartCloud("ailang-backlog", dupEp, "ailang-backlog-cloud",
		"projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-dup",
		"gs://sunholo-world-episodes/episodes/"+dupEp+"/result.json",
		now.Add(-30*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordFinish("ailang-backlog", dupEp, true, 0, "dup settled", now.Add(-25*time.Minute)); err != nil {
		t.Fatal(err)
	}

	// 5. Currently active running Cloud Run episode.
	activeEp := "sched-20261229t114500z-cloudrun"
	activeExec := "projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-live-1"
	if err := st.RecordStartCloud("ailang-backlog", activeEp, "ailang-backlog-cloud",
		activeExec, "gs://sunholo-world-episodes/episodes/"+activeEp+"/result.json",
		now.Add(-15*time.Minute)); err != nil {
		t.Fatal(err)
	}

	startFollowTest(t, d, &followGit{})
	waitFollow(t, func() bool {
		s := d.follow.publisher.Snapshot()
		return len(s.Envelope.Repos) == 1 && s.Envelope.Open != nil
	})

	body := followRequest(d, "/surface/index.json")
	if body.Code != 200 {
		t.Fatalf("GET /surface/index.json: %d %s", body.Code, body.Body.String())
	}
	ix, err := surface.DecodeFollow(body.Body.Bytes())
	if err != nil {
		t.Fatalf("DecodeFollow: %v", err)
	}
	if ix.Open == nil || ix.Open.Status != surface.OpenComplete {
		t.Fatalf("unexpected open overlay: %+v", ix.Open)
	}

	byEp := map[string]surface.OpenEpisode{}
	counts := map[string]int{}
	for _, e := range ix.Open.Episodes {
		byEp[e.Episode] = e
		counts[e.Episode]++
	}
	if counts[dupEp] != 1 {
		t.Fatalf("expected deduplicated local episode %s count=1, got %d", dupEp, counts[dupEp])
	}
	if _, found := byEp[oldEp]; found {
		t.Fatalf("settled cloud episode older than 24h %s should be omitted", oldEp)
	}

	act, found := byEp[activeEp]
	if !found {
		t.Fatalf("active cloud episode %s missing from /surface/index.json open.episodes: %+v", activeEp, ix.Open.Episodes)
	}
	if act.Repo != "repo0" || act.Branch != "world/"+activeEp || act.State != surface.OpenRunning ||
		!act.SessionLive || act.Runner != "cloud_run" || act.CloudExecution != activeExec ||
		act.StartedAt == "" || act.FinishedAt != "" || act.Agent != "codex" || act.Model != "gpt-5.4" {
		t.Fatalf("unexpected active cloud episode projection: %+v", act)
	}

	okItem, found := byEp[okEp]
	if !found {
		t.Fatalf("settled ok cloud episode %s missing from /surface/index.json", okEp)
	}
	if okItem.Repo != "repo0" || okItem.Branch != "world/"+okEp || okItem.State != surface.OpenOK ||
		okItem.SessionLive || okItem.Runner != "cloud_run" || okItem.CloudExecution != okExec ||
		okItem.StartedAt == "" || okItem.FinishedAt == "" ||
		okItem.PRNumber != 1255 || okItem.PRURL != "https://github.com/sunholo-data/ailang/pull/1255" ||
		okItem.Summary != "Fixed evaluator edge case" || okItem.DeliveryNote != "auto-merge armed on PR #1255" {
		t.Fatalf("unexpected settled ok cloud episode projection: %+v", okItem)
	}

	failItem, found := byEp[failEp]
	if !found {
		t.Fatalf("settled failed cloud episode %s missing from /surface/index.json", failEp)
	}
	if failItem.Repo != "repo0" || failItem.State != surface.OpenFailed || failItem.SessionLive ||
		failItem.Runner != "cloud_run" || failItem.CloudExecution != failExec ||
		failItem.FinishedAt == "" || failItem.Summary != "codex auth error" {
		t.Fatalf("unexpected settled failed cloud episode projection: %+v", failItem)
	}

	// Verify /surface/model.json projects Cloud Run episodes into Heads & Timeline cleanly.
	modelRec := followRequest(d, "/surface/model.json")
	if modelRec.Code != 200 {
		t.Fatalf("GET /surface/model.json: %d %s", modelRec.Code, modelRec.Body.String())
	}
	var model surfacepage.FollowModel
	if err := json.Unmarshal(modelRec.Body.Bytes(), &model); err != nil {
		t.Fatalf("unmarshal model.json: %v", err)
	}
	foundModelActive := false
	foundModelOK := false
	for _, lane := range model.Lanes {
		for _, stNode := range lane.States {
			if stNode.Episode == activeEp && stNode.Open != nil && stNode.Open.Runner == "cloud_run" && stNode.AgentState == surface.AgentWorking {
				foundModelActive = true
			}
			if stNode.Episode == okEp && stNode.Open != nil && stNode.Open.Runner == "cloud_run" && stNode.PR == 1255 {
				foundModelOK = true
			}
		}
	}
	if !foundModelActive || !foundModelOK {
		t.Fatalf("expected active (%v) and settled ok (%v) cloud episodes in /surface/model.json", foundModelActive, foundModelOK)
	}
}
