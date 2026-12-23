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
	"testing"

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
	wantArgs := []string{
		"run", "demo-preset", "--headless", "--task", resp.TaskFile,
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
