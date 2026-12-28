package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
)

const testLaunchPresetJSON = `{
  "schema": "world/preset/v1",
  "name": "demo-preset",
  "repo": "/tmp/demo-repo",
  "remote": "origin",
  "base": "main",
  "agent": "claude",
  "ttl_s": 3600,
  "grants": [
    {"effect": "Workspace.Read", "scope": "worktree", "budget": 100}
  ],
  "daemon": "service"
}`

func setupEpisodeLaunchRig(t *testing.T) (approvalRig, string, string) {
	t.Helper()
	a := newApprovalRig(t)
	presetsDir := t.TempDir()
	a.d.presetsDir = presetsDir
	if err := os.WriteFile(filepath.Join(presetsDir, "demo-preset.json"), []byte(testLaunchPresetJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(testLaunchPresetJSON))
	return a, presetsDir, hex.EncodeToString(sum[:])
}

func seedStandingAllowance(t *testing.T, a approvalRig, presetName, presetSHA string, maxPerDay int, expiresAt int64) string {
	t.Helper()
	wr, err := store.OpenCredentials(a.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = wr.Close() }()

	al := approval.StandingAllowance{
		Schema:             approval.AllowanceSchema,
		PresetName:         presetName,
		PresetSHA256:       presetSHA,
		Repos:              []string{"/tmp/demo-repo"},
		Grants:             []approval.Grant{{Effect: "Workspace.Read", Scope: "worktree", Budget: 100}},
		TTLSeconds:         3600,
		MaxPerDay:          maxPerDay,
		ValidDays:          7,
		WorldDB:            filepath.Clean(a.d.cfg.DBPath),
		CredentialsDB:      filepath.Clean(a.d.credentialsPath),
		WorkspaceRoot:      filepath.Dir(a.d.cfg.DBPath),
		ExcludeMissionLoop: true,
	}
	payload, err := approval.CanonicalAllowance(al)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := approval.AllowanceDigest(al)
	if err != nil {
		t.Fatal(err)
	}
	allowanceID := "sa-0123456789abcdef"
	now := a.d.approveNow()
	if err := wr.GrantAllowance(boundedTestContext(t), store.StandingAllowanceRow{
		AllowanceID:  allowanceID,
		PresetName:   presetName,
		PresetSHA256: presetSHA,
		Payload:      payload,
		Digest:       hex.EncodeToString(digest[:]),
		Challenge:    strings.Repeat("a", 64),
		MaxPerDay:    maxPerDay,
		TTLS:         3600,
		ApprovedAt:   now - 60,
		ExpiresAt:    expiresAt,
		ApprovedBy:   "tty",
	}); err != nil {
		t.Fatal(err)
	}
	return allowanceID
}

func postEpisodeLaunch(a approvalRig, body []byte, extraHeaders ...string) *httptest.ResponseRecorder {
	headers := append([]string{
		"Origin", apOrigin,
		"Sec-Fetch-Site", "same-origin",
		"Content-Type", "application/json",
	}, extraHeaders...)
	return a.serve(http.MethodPost, "/surface/episode-launch", apLoopback, body, headers...)
}

func TestSurfaceEpisodeLaunchRejectsCookieAndAuthorization(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)
	called := false
	a.d.episodeLauncher = func(episodeLaunchExec) error {
		called = true
		return nil
	}
	body := []byte(`{"preset":"demo-preset","task":"Run unit tests"}`)

	recCookie := postEpisodeLaunch(a, body, "Cookie", "sid=abc123")
	requireRefusal(t, "cookie header", recCookie, http.StatusForbidden, "Forbidden")

	recAuth := postEpisodeLaunch(a, body, "Authorization", "Bearer secret-token")
	requireRefusal(t, "authorization header", recAuth, http.StatusForbidden, "Forbidden")

	if called {
		t.Fatal("launcher must not be called when Cookie or Authorization header is present")
	}
}

func TestSurfaceEpisodeLaunchValidationRefusals(t *testing.T) {
	a, presetsDir, _ := setupEpisodeLaunchRig(t)
	called := false
	a.d.episodeLauncher = func(episodeLaunchExec) error {
		called = true
		return nil
	}

	// Malformed preset on disk.
	if err := os.WriteFile(filepath.Join(presetsDir, "broken.json"), []byte("{not-json"), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name       string
		body       string
		wantStatus int
		wantClass  string
	}{
		{"empty preset", `{"preset":"","task":"fix bug"}`, http.StatusBadRequest, "BadRequest"},
		{"traversal slash", `{"preset":"../etc/passwd","task":"fix bug"}`, http.StatusBadRequest, "BadRequest"},
		{"traversal dots", `{"preset":"foo..bar","task":"fix bug"}`, http.StatusBadRequest, "BadRequest"},
		{"missing preset", `{"preset":"does-not-exist","task":"fix bug"}`, http.StatusNotFound, "NotFound"},
		{"malformed preset", `{"preset":"broken","task":"fix bug"}`, http.StatusBadRequest, "BadRequest"},
		{"empty task", `{"preset":"demo-preset","task":"   "}`, http.StatusBadRequest, "BadRequest"},
		{"invalid agent", `{"preset":"demo-preset","task":"fix bug","agent":"bash"}`, http.StatusBadRequest, "BadRequest"},
		{"invalid model flag", `{"preset":"demo-preset","task":"fix bug","model":"--evil"}`, http.StatusBadRequest, "BadRequest"},
		{"unknown field", `{"preset":"demo-preset","task":"fix bug","extra":1}`, http.StatusBadRequest, "BadRequest"},
	}
	for _, tc := range cases {
		rec := postEpisodeLaunch(a, []byte(tc.body))
		requireRefusal(t, tc.name, rec, tc.wantStatus, tc.wantClass)
	}

	// Oversized body (> 64 KiB) returns 413.
	bigTask := strings.Repeat("a", maxEpisodeLaunchBodyBytes+1024)
	bigBody, _ := json.Marshal(map[string]string{"preset": "demo-preset", "task": bigTask})
	recBig := postEpisodeLaunch(a, bigBody)
	requireRefusal(t, "oversized body", recBig, http.StatusRequestEntityTooLarge, "TooLarge")

	if called {
		t.Fatal("launcher must not be called on invalid requests")
	}
}

func TestSurfaceEpisodeLaunchRequiresActiveAllowanceWithBudget(t *testing.T) {
	a, _, presetSHA := setupEpisodeLaunchRig(t)
	called := false
	a.d.episodeLauncher = func(episodeLaunchExec) error {
		called = true
		return nil
	}
	body := []byte(`{"preset":"demo-preset","task":"Add regression tests"}`)

	// 1. No allowance -> 403 pointing to /surface/repos.
	recNone := postEpisodeLaunch(a, body)
	requireRefusal(t, "missing allowance", recNone, http.StatusForbidden, "AllowanceRequired")
	if !strings.Contains(recNone.Body.String(), "/surface/repos") {
		t.Fatalf("missing allowance refusal should point to /surface/repos: %s", recNone.Body.String())
	}

	// 2. Grant allowance with max_per_day = 1 and consume that 1 draw today.
	now := a.d.approveNow()
	allowanceID := seedStandingAllowance(t, a, "demo-preset", presetSHA, 1, now+86400)

	wr, err := store.OpenCredentials(a.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	dayKey := approval.AllowanceDayKey(now)
	_, err = wr.MintSessionFromAllowance(
		boundedTestContext(t),
		store.SessionRow{
			CredentialID: strings.Repeat("1", 64),
			EpisodeID:    "ep-prior-draw",
			GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":100}]`,
			CreatedAt:    now - 10,
			ExpiresAt:    now + 3600,
		},
		store.EpisodeStart{
			Schema:    "world/episode-start/v1",
			Episode:   "ep-prior-draw",
			StartedAt: "2026-12-07T18:00:00Z",
			Preset:    store.StartPreset{Name: "demo-preset", Path: "/tmp/demo-preset.json", SHA256: "sha256:" + presetSHA, Bytes: "{}"},
			Repo:      "/tmp/demo-repo",
			Branch:    "world/ep-prior-draw",
			Agent:     "claude",
			TTLS:      3600,
		},
		store.AllowanceDrawRow{
			DrawID:       "ad-0000000000000001",
			AllowanceID:  allowanceID,
			EpisodeID:    "ep-prior-draw",
			CredentialID: strings.Repeat("1", 64),
			DayKey:       dayKey,
			Repo:         "/tmp/demo-repo",
			DrawnAt:      now - 10,
			TTLS:         3600,
		},
		1,
	)
	_ = wr.Close()
	if err != nil {
		t.Fatalf("MintSessionFromAllowance: %v", err)
	}

	recExhausted := postEpisodeLaunch(a, body)
	requireRefusal(t, "exhausted allowance", recExhausted, http.StatusForbidden, "AllowanceExhausted")
	if !strings.Contains(recExhausted.Body.String(), "/surface/repos") {
		t.Fatalf("exhausted allowance refusal should point to /surface/repos: %s", recExhausted.Body.String())
	}
	if called {
		t.Fatal("launcher must not be called when allowance is missing or exhausted")
	}
}

func TestSurfaceEpisodeLaunchHappyPath(t *testing.T) {
	a, presetsDir, presetSHA := setupEpisodeLaunchRig(t)
	now := a.d.approveNow()
	seedStandingAllowance(t, a, "demo-preset", presetSHA, 5, now+86400)

	var captured *episodeLaunchExec
	a.d.episodeLauncher = func(req episodeLaunchExec) error {
		cp := req
		captured = &cp
		return nil
	}

	body := []byte(`{"preset":"demo-preset","task":"Implement feature X and run tests","agent":"agy","model":"gemini-3-pro"}`)
	rec := postEpisodeLaunch(a, body)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202; body=%s", rec.Code, rec.Body.String())
	}
	assertAppInputSecurityHeaders(t, rec)

	var resp surfaceEpisodeLaunchResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Schema != SurfaceEpisodeLaunchSchema || resp.Status != "launched" || resp.Preset != "demo-preset" || resp.TaskFile == "" {
		t.Fatalf("unexpected response = %+v", resp)
	}

	// Verify task file lives under <worldDir>/sessions/ with 0600 permissions and expected contents.
	worldDir := filepath.Dir(filepath.Clean(a.d.cfg.DBPath))
	sessionsDir := filepath.Join(worldDir, "sessions")
	if filepath.Dir(resp.TaskFile) != sessionsDir {
		t.Fatalf("task_file dir = %q, want %q", filepath.Dir(resp.TaskFile), sessionsDir)
	}
	info, err := os.Stat(resp.TaskFile)
	if err != nil {
		t.Fatalf("stat task file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("task file mode = %o, want 0600", perm)
	}
	content, err := os.ReadFile(resp.TaskFile)
	if err != nil {
		t.Fatalf("read task file: %v", err)
	}
	if strings.TrimSpace(string(content)) != "Implement feature X and run tests" {
		t.Fatalf("task file content = %q", string(content))
	}

	// Verify injected launcher received the expected command arguments and log path.
	if captured == nil {
		t.Fatal("expected episodeLauncher to be invoked")
	}
	if resp.LaunchID == "" {
		t.Fatal("the response carries no durable launch ID")
	}
	wantArgs := []string{
		"run", "demo-preset", "--headless", "--task", resp.TaskFile, "--launch-id", resp.LaunchID,
		"--agent", "agy", "--model", "gemini-3-pro",
		"--presets-dir", presetsDir,
	}
	if !slices.Equal(captured.Args, wantArgs) {
		t.Fatalf("launcher args = %v, want %v", captured.Args, wantArgs)
	}
	launchDir := filepath.Join(worldDir, "launch")
	if filepath.Dir(captured.LogPath) != launchDir {
		t.Fatalf("log path dir = %q, want %q", filepath.Dir(captured.LogPath), launchDir)
	}
}

func TestEpisodeLaunchClaudeTokenAbsent(t *testing.T) {
	for _, tc := range []struct {
		name, agent, override, class string
		status                       int
	}{
		{"absent", "claude", "", "ClaudeTokenUnavailable", 409},
		{"override", "codex", "claude", "ClaudeTokenUnavailable", 409},
		{"missing", "claude", "", "NotFound", 404},
		{"malformed", "claude", "", "BadRequest", 400},
		{"drift", "claude", "", "AllowanceDrift", 403},
		{"exhausted", "claude", "", "AllowanceExhausted", 403},
		{"non-Claude", "claude", "agy", "", 202},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, _, _, calls := tokenSchedule(t, tc.agent, "", "")
			p := filepath.Join(a.d.presetsDir, "demo-preset.json")
			if tc.status != 409 {
				a.d.claudeTokenLookup = func() (string, string) { t.Fatal("lookup before prior refusal or for non-Claude"); return "", "" }
			}
			switch tc.name {
			case "missing":
				scheduleTestOK(t, os.Remove(p))
			case "malformed":
				writeFile(t, p, "{")
			case "drift":
				writeFile(t, p, testLaunchPresetJSON+"\n")
			case "exhausted":
				now := a.d.approveNow()
				a.write(func(ctx context.Context, c *store.Credentials) error {
					for i := 0; i < 5; i++ {
						id := fmt.Sprintf("prior-%d", i)
						cred := strings.Repeat(fmt.Sprint(i+1), 64)
						sha := a.d.presetSHA256("demo-preset")
						_, err := c.MintSessionFromAllowance(ctx, store.SessionRow{CredentialID: cred, EpisodeID: id, GrantsJSON: `[{"effect":"Workspace.Read","scope":"worktree","budget":100}]`, CreatedAt: now - 10, ExpiresAt: now + 3600}, store.EpisodeStart{Schema: "world/episode-start/v1", Episode: id, StartedAt: "2026-12-07T18:00:00Z", Preset: store.StartPreset{Name: "demo-preset", Path: p, SHA256: "sha256:" + sha, Bytes: "{}"}, Repo: "/tmp/demo-repo", Branch: "world/" + id, Agent: "claude", TTLS: 3600}, store.AllowanceDrawRow{DrawID: fmt.Sprintf("ad-%016d", i), AllowanceID: primaryTokenAllowance, EpisodeID: id, CredentialID: cred, DayKey: approval.AllowanceDayKey(now), Repo: "/tmp/demo-repo", DrawnAt: now - 10, TTLS: 3600}, 5)
						if err != nil {
							return err
						}
					}
					return nil
				})
			}
			body, _ := json.Marshal(map[string]string{"preset": "demo-preset", "task": "check", "agent": tc.override})
			r := postEpisodeLaunch(a, body)
			if tc.status == 202 {
				if r.Code != 202 || len(*calls) != 1 || (*calls)[0].Env != nil {
					t.Fatal("non-Claude override did not launch")
				}
				return
			}
			ref := requireRefusal(t, tc.name, r, tc.status, tc.class)
			if tc.name != "exhausted" {
				assertTokenRefused(t, a, calls)
			} else if len(*calls) != 0 {
				t.Fatal("exhausted allowance launched")
			}
			if tc.status == 409 {
				if ref.Reason != absentClaudeRemedy {
					t.Fatal("wrong remedy")
				}
				a.d.claudeTokenLookup = fixtureClaudeToken
				if r = postEpisodeLaunch(a, body); r.Code != 202 || len(*calls) != 1 || !reflect.DeepEqual((*calls)[0].Env, []string{claudeTokenKey + "=fake-token.fixture"}) {
					t.Fatal("usable retry did not launch")
				}
			}
		})
	}
}

func seedEpisodeForLaunchTest(
	t *testing.T,
	a approvalRig,
	epID, preset, taskText string,
	startedAt time.Time,
	beginLaunch bool,
	endedLaunch *store.EpisodeLaunch,
) {
	t.Helper()
	wr, err := store.OpenCredentials(a.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = wr.Close() }()
	ctx := boundedTestContext(t)
	now := a.d.approveNow()
	fileDigest, _ := surfaceTaskDigests(strings.TrimSpace(taskText))
	credID := fmt.Sprintf("%064x", sha256.Sum256([]byte("cred-"+epID)))
	start := &store.EpisodeStart{
		Schema:    "world/episode-start/v1",
		Episode:   epID,
		StartedAt: startedAt.UTC().Format(time.RFC3339),
		Preset:    store.StartPreset{Name: preset, Bytes: "{}"},
		Repo:      "/tmp/demo-repo",
		Branch:    "world/" + epID,
		Agent:     "agy",
		Task:      &store.StartTask{Title: store.StartTaskTitle([]byte(taskText)), SHA256: fileDigest},
		TTLS:      3600,
	}
	if err := wr.MintSessionWithStart(ctx, store.SessionRow{
		CredentialID: credID,
		EpisodeID:    epID,
		GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":100}]`,
		CreatedAt:    startedAt.Unix(),
		ExpiresAt:    now + 3600,
	}, start); err != nil {
		t.Fatal(err)
	}
	if beginLaunch {
		if err := wr.BeginEpisodeLaunch(ctx, epID); err != nil {
			t.Fatal(err)
		}
	}
	if endedLaunch != nil {
		if err := wr.AppendEpisodeLaunch(ctx, epID, *endedLaunch); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSurfaceEpisodeLaunchDuplicateGuard(t *testing.T) {
	a, _, presetSHA := setupEpisodeLaunchRig(t)
	now := a.d.approveNow()
	nowTime := time.Unix(now, 0).UTC()
	seedStandingAllowance(t, a, "demo-preset", presetSHA, 10, now+86400)
	a.d.claudeTokenLookup = fixtureClaudeToken

	var launchCount atomic.Int32
	a.d.episodeLauncher = func(req episodeLaunchExec) error {
		launchCount.Add(1)
		return nil
	}

	const dupTask = "Refactor duplicate launch guard"

	// 1. Seed a genuinely running episode with the same preset + task digest.
	seedEpisodeForLaunchTest(t, a, "demo-preset-running-1", "demo-preset", dupTask, nowTime.Add(-30*time.Second), true, nil)

	// Launching without confirm_duplicate must refuse with 409 DuplicateEpisodeRunning naming the running episode.
	body := []byte(`{"preset":"demo-preset","task":"Refactor duplicate launch guard","agent":"agy"}`)
	rec := postEpisodeLaunch(a, body)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409; body=%s", rec.Code, rec.Body.String())
	}
	var ref duplicateEpisodeLaunchRefusal
	if err := json.Unmarshal(rec.Body.Bytes(), &ref); err != nil {
		t.Fatalf("decode refusal: %v", err)
	}
	if ref.Error != DuplicateEpisodeRunningClass {
		t.Fatalf("error class = %q, want %q", ref.Error, DuplicateEpisodeRunningClass)
	}
	if ref.RunningEpisode != "demo-preset-running-1" {
		t.Fatalf("running_episode = %q, want demo-preset-running-1", ref.RunningEpisode)
	}
	if launchCount.Load() != 0 {
		t.Fatalf("launcher called %d times on duplicate refusal, want 0", launchCount.Load())
	}

	// 2. Explicit confirm_duplicate: true overrides the refusal and launches.
	confirmBody := []byte(`{"preset":"demo-preset","task":"Refactor duplicate launch guard","agent":"agy","confirm_duplicate":true}`)
	recConfirm := postEpisodeLaunch(a, confirmBody)
	if recConfirm.Code != http.StatusAccepted {
		t.Fatalf("confirmed duplicate status = %d, want 202; body=%s", recConfirm.Code, recConfirm.Body.String())
	}
	if launchCount.Load() != 1 {
		t.Fatalf("launcher count = %d, want 1", launchCount.Load())
	}

	// 3. Different task on the same preset is launchable immediately.
	otherTaskBody := []byte(`{"preset":"demo-preset","task":"Completely different task","agent":"agy"}`)
	recOther := postEpisodeLaunch(a, otherTaskBody)
	if recOther.Code != http.StatusAccepted {
		t.Fatalf("different task status = %d, want 202; body=%s", recOther.Code, recOther.Body.String())
	}
	if launchCount.Load() != 2 {
		t.Fatalf("launcher count = %d, want 2", launchCount.Load())
	}

	// 4. An identical task whose earlier episode has ENDED (even with an unexpired session!) must still be launchable.
	const endedTask = "Already finished task"
	seedEpisodeForLaunchTest(t, a, "demo-preset-ended-1", "demo-preset", endedTask, nowTime.Add(-2*time.Minute), true, &store.EpisodeLaunch{
		Mode:         "headless",
		StartedAt:    nowTime.Add(-2 * time.Minute).Format(time.RFC3339),
		EndedAt:      nowTime.Add(-30 * time.Second).Format(time.RFC3339),
		Exit:         0,
		FinishReason: "exit",
	})
	endedBody := []byte(`{"preset":"demo-preset","task":"Already finished task","agent":"agy"}`)
	recEnded := postEpisodeLaunch(a, endedBody)
	if recEnded.Code != http.StatusAccepted {
		t.Fatalf("relaunch of ended task status = %d, want 202; body=%s", recEnded.Code, recEnded.Body.String())
	}
	if launchCount.Load() != 3 {
		t.Fatalf("launcher count = %d, want 3", launchCount.Load())
	}
}

func TestSurfaceEpisodeLaunchConcurrentNearSimultaneous(t *testing.T) {
	a, _, presetSHA := setupEpisodeLaunchRig(t)
	now := a.d.approveNow()
	seedStandingAllowance(t, a, "demo-preset", presetSHA, 10, now+86400)
	a.d.claudeTokenLookup = fixtureClaudeToken

	var launchCount atomic.Int32
	a.d.episodeLauncher = func(req episodeLaunchExec) error {
		launchCount.Add(1)
		return nil
	}

	body := []byte(`{"preset":"demo-preset","task":"Near simultaneous race task","agent":"agy"}`)
	startCh := make(chan struct{})
	codes := make([]int, 2)
	classes := make([]string, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-startCh
			rec := postEpisodeLaunch(a, body)
			codes[idx] = rec.Code
			if rec.Code == http.StatusConflict {
				var ref duplicateEpisodeLaunchRefusal
				_ = json.Unmarshal(rec.Body.Bytes(), &ref)
				classes[idx] = ref.Error
			}
		}(i)
	}
	close(startCh)
	wg.Wait()

	accepted, refused := 0, 0
	for i := range codes {
		switch codes[i] {
		case http.StatusAccepted:
			accepted++
		case http.StatusConflict:
			if classes[i] != DuplicateEpisodeRunningClass {
				t.Fatalf("conflict error class = %q, want %q", classes[i], DuplicateEpisodeRunningClass)
			}
			refused++
		default:
			t.Fatalf("unexpected HTTP status %d at idx %d", codes[i], i)
		}
	}
	if accepted != 1 || refused != 1 {
		t.Fatalf("concurrent duplicate results: accepted=%d refused=%d, want 1 and 1", accepted, refused)
	}
	if launchCount.Load() != 1 {
		t.Fatalf("launcher invoked %d times for two simultaneous identical requests, want 1", launchCount.Load())
	}
}
