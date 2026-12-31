package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/schedule"
)

func testScheduleEnv(now int64) sessionEnv {
	return sessionEnv{
		now: func() int64 { return now },
	}
}

func TestScheduleCLIAddListPauseResumeRemove(t *testing.T) {
	dir := t.TempDir()
	schedFile := filepath.Join(dir, "schedules.json")
	now := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC).Unix()
	env := testScheduleEnv(now)

	// 1. Empty list.
	var out, errBuf bytes.Buffer
	if code := runSchedule([]string{"list", "--schedules-file", schedFile}, &out, &errBuf, env); code != exitOK {
		t.Fatalf("list empty exit=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "no schedules configured") {
		t.Fatalf("unexpected empty list output: %q", out.String())
	}

	// 2. Add via flags (cron + quotas + allow-autonomous).
	out.Reset()
	errBuf.Reset()
	code := runSchedule([]string{
		"add",
		"--schedules-file", schedFile,
		"--id", "daily-digest",
		"--name", "Daily Digest",
		"--preset", "world-agy",
		"--task", "Summarize open issues",
		"--cron", "0 9 * * 1-5",
		"--max-day", "3",
		"--max-week", "15",
		"--max-month", "50",
		"--max-cost-day", "3.0",
		"--max-cost-week", "12.0",
		"--max-cost-month", "40.0",
		"--allow-autonomous",
		"--json",
	}, &out, &errBuf, env)
	if code != exitOK {
		t.Fatalf("add flags exit=%d stderr=%s", code, errBuf.String())
	}
	var added scheduleCLIItem
	if err := json.Unmarshal(out.Bytes(), &added); err != nil {
		t.Fatalf("unmarshal add json: %v (raw=%s)", err, out.String())
	}
	if added.Spec.ID != "daily-digest" || !added.Spec.AllowAutonomous || added.Spec.Quotas.Daily.MaxRuns != 3 || added.Spec.Quotas.Monthly.MaxCostUSD != 40.0 {
		t.Fatalf("unexpected added item: %+v", added)
	}

	// 3. Add via --file.
	specFile := filepath.Join(dir, "interval.json")
	if err := os.WriteFile(specFile, []byte(`{
  "schema": "world/schedule/v1",
  "id": "hourly-loop",
  "name": "Hourly Loop",
  "preset": "world-agy",
  "task": "Run one bounded iteration",
  "trigger_kind": "interval",
  "every_seconds": 3600,
  "allow_autonomous": true,
  "quotas": {
    "daily": {"max_runs": 8, "max_cost_usd": 20},
    "weekly": {"max_runs": 40, "max_cost_usd": 80},
    "monthly": {"max_runs": 120, "max_cost_usd": 250}
  }
}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := runSchedule([]string{"add", "--schedules-file", schedFile, "--file", specFile}, &out, &errBuf, env); code != exitOK {
		t.Fatalf("add --file exit=%d stderr=%s", code, errBuf.String())
	}

	// 4. List --json returns both schedules sorted by ID.
	out.Reset()
	errBuf.Reset()
	if code := runSchedule([]string{"list", "--schedules-file", schedFile, "--json"}, &out, &errBuf, env); code != exitOK {
		t.Fatalf("list --json exit=%d stderr=%s", code, errBuf.String())
	}
	var items []scheduleCLIItem
	if err := json.Unmarshal(out.Bytes(), &items); err != nil {
		t.Fatalf("unmarshal list json: %v", err)
	}
	if len(items) != 2 || items[0].Spec.ID != "daily-digest" || items[1].Spec.ID != "hourly-loop" {
		t.Fatalf("unexpected list items: %+v", items)
	}

	// 5. Pause with reason.
	out.Reset()
	errBuf.Reset()
	if code := runSchedule([]string{"pause", "daily-digest", "--reason", "on vacation", "--schedules-file", schedFile, "--json"}, &out, &errBuf, env); code != exitOK {
		t.Fatalf("pause exit=%d stderr=%s", code, errBuf.String())
	}
	var paused scheduleCLIItem
	if err := json.Unmarshal(out.Bytes(), &paused); err != nil {
		t.Fatalf("unmarshal pause json: %v", err)
	}
	if !paused.Paused || paused.PauseReason != "on vacation" {
		t.Fatalf("expected paused with reason, got %+v", paused)
	}

	// 6. Resume.
	out.Reset()
	errBuf.Reset()
	if code := runSchedule([]string{"resume", "daily-digest", "--schedules-file", schedFile, "--json"}, &out, &errBuf, env); code != exitOK {
		t.Fatalf("resume exit=%d stderr=%s", code, errBuf.String())
	}
	var resumed scheduleCLIItem
	if err := json.Unmarshal(out.Bytes(), &resumed); err != nil {
		t.Fatalf("unmarshal resume json: %v", err)
	}
	if resumed.Paused || resumed.PauseReason != "" {
		t.Fatalf("expected resumed, got %+v", resumed)
	}

	// 7. Remove.
	out.Reset()
	errBuf.Reset()
	if code := runSchedule([]string{"remove", "hourly-loop", "--schedules-file", schedFile, "--json"}, &out, &errBuf, env); code != exitOK {
		t.Fatalf("remove exit=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), `"removed": true`) {
		t.Fatalf("unexpected remove json: %s", out.String())
	}

	// Verify only 1 remains.
	out.Reset()
	errBuf.Reset()
	if code := runSchedule([]string{"list", "--schedules-file", schedFile, "--json"}, &out, &errBuf, env); code != exitOK {
		t.Fatalf("list after remove exit=%d stderr=%s", code, errBuf.String())
	}
	items = nil
	if err := json.Unmarshal(out.Bytes(), &items); err != nil {
		t.Fatalf("unmarshal final list: %v", err)
	}
	if len(items) != 1 || items[0].Spec.ID != "daily-digest" {
		t.Fatalf("expected only daily-digest remaining, got %+v", items)
	}
}

func TestScheduleCLIBlocked(t *testing.T) {
	path := filepath.Join(t.TempDir(), "schedules.json")
	const block = `"blocked":{"kind":"quota","detail":"daily","since_unix":100}`
	const line = "  blocked since 1970-01-01T00:01:40Z: quota daily\n"
	for _, field := range []string{block + ",", ""} {
		if err := os.WriteFile(path, []byte(`{"schema":"world/schedules-store/v1","schedules":{"s":{`+field+`"spec":{"id":"s"}}}}`), 0600); err != nil {
			t.Fatal(err)
		}
		var out, errOut bytes.Buffer
		if rc := runSchedule([]string{"list", "--schedules-file", path, "--json"}, &out, &errOut, testScheduleEnv(100)); rc != exitOK {
			t.Fatalf("list json rc=%d: %s", rc, errOut.String())
		}
		var items []map[string]json.RawMessage
		if err := json.Unmarshal(out.Bytes(), &items); err != nil || len(items) != 1 {
			t.Fatalf("list json: %s (%v)", out.String(), err)
		}
		var compact bytes.Buffer
		if field != "" {
			if err := json.Compact(&compact, items[0]["blocked"]); err != nil || compact.String() != strings.TrimPrefix(block, `"blocked":`) {
				t.Fatalf("blocked JSON: %s (%v)", out.String(), err)
			}
		} else if _, ok := items[0]["blocked"]; ok {
			t.Fatal("zero blocked key emitted")
		}
		out.Reset()
		if rc := runSchedule([]string{"list", "--schedules-file", path}, &out, &errOut, testScheduleEnv(100)); rc != exitOK || strings.Contains(out.String(), line) != (field != "") || (field == "" && strings.Contains(out.String(), "blocked since")) {
			t.Fatalf("list text rc=%d: %s", rc, out.String())
		}
	}
	if !strings.Contains(scheduleHelp, "blocked: the schedule was due and was not launched; kind and detail say why (awaiting_review, overlap, cooldown, quota, breaker_limit, allowance, exec_profile, claude_token)") {
		t.Fatal("missing blocked help")
	}
	for _, sentence := range []string{
		"claude_token means the daemon needs CLAUDE_CODE_OAUTH_TOKEN. Run claude setup-token and save the export in ~/.config/ailang/secrets.env with mode 600.",
		"exec_profile means the preset names an exec profile left out at startup that is still being retried.",
		"A host path that did not resolve is retried every minute for up to 24 hours after startup; once it resolves the profile is probed once.",
		"If that probe fails, or the profile file was edited, restart serve to load it.",
	} {
		if !strings.Contains(scheduleHelp, sentence) {
			t.Fatalf("missing help: %s", sentence)
		}
	}

}

func TestScheduleCLIFallbackPresetsAndMinFreeMemory(t *testing.T) {
	dir := t.TempDir()
	schedFile := filepath.Join(dir, "schedules.json")
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC).Unix()
	env := testScheduleEnv(now)

	var out, errBuf bytes.Buffer
	code := runSchedule([]string{
		"add",
		"--schedules-file", schedFile,
		"--id", "world-mission",
		"--name", "World Mission",
		"--preset", "world-codex",
		"--fallback-preset", "world-agy",
		"--fallback-preset", "world",
		"--min-free-memory-mb", "2048",
		"--task", "Run mission step",
		"--every", "7200",
		"--allow-autonomous",
		"--json",
	}, &out, &errBuf, env)
	if code != exitOK {
		t.Fatalf("add exit=%d stderr=%s", code, errBuf.String())
	}
	var added scheduleCLIItem
	if err := json.Unmarshal(out.Bytes(), &added); err != nil {
		t.Fatalf("unmarshal add: %v", err)
	}
	if len(added.Spec.FallbackPresets) != 2 || added.Spec.FallbackPresets[0] != "world-agy" || added.Spec.FallbackPresets[1] != "world" {
		t.Fatalf("unexpected fallback_presets: %+v", added.Spec.FallbackPresets)
	}
	if added.Spec.MinFreeMemoryMB != 2048 {
		t.Fatalf("min_free_memory_mb = %d, want 2048", added.Spec.MinFreeMemoryMB)
	}

	out.Reset()
	errBuf.Reset()
	if code := runSchedule([]string{"list", "--schedules-file", schedFile}, &out, &errBuf, env); code != exitOK {
		t.Fatalf("list exit=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "  fallbacks: world-agy, world\n") {
		t.Fatalf("expected fallbacks line in list output, got:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "  admission: min_free_memory_mb=2048\n") {
		t.Fatalf("expected admission line in list output, got:\n%s", out.String())
	}
}

func TestScheduleCLIListHarmSummary(t *testing.T) {
	dir := t.TempDir()
	schedFile := filepath.Join(dir, "schedules.json")
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

	st, err := schedule.Open(schedFile)
	if err != nil {
		t.Fatal(err)
	}
	spec := approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "world-mission",
		Name:            "World Mission",
		Preset:          "world-agy",
		Task:            "Run mission",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    3600,
		DeliveryMode:    approval.DeliveryModeAutoDraftPR,
		AllowAutonomous: true,
	}
	if _, err := st.Upsert(spec, now.Add(-24*time.Hour)); err != nil {
		t.Fatal(err)
	}

	// 1 H0, then 1 H2, then 3 H0 -> H0:4/H1:0/H2:1/H3:0 streak=3.
	_ = st.RecordStart("world-mission", "ep-1", now.Add(-6*time.Hour))
	_ = st.RecordFinish("world-mission", "ep-1", true, 0, "ok", now.Add(-5*time.Hour))
	_ = st.RecordStart("world-mission", "ep-2", now.Add(-4*time.Hour))
	_ = st.RecordFinish("world-mission", "ep-2", true, 0, "ok", now.Add(-4*time.Hour+time.Minute))
	_ = st.RecordHarmGrade("world-mission", "ep-2", schedule.HarmH2, "delivery review friction (downgraded_to_draft)")
	for i := 3; i <= 5; i++ {
		ts := now.Add(-time.Duration(6-i) * time.Hour)
		ep := "ep-" + string(rune('0'+i))
		_ = st.RecordStart("world-mission", ep, ts)
		_ = st.RecordFinish("world-mission", ep, true, 0, "ok", ts.Add(time.Minute))
	}

	var out, errBuf bytes.Buffer
	env := testScheduleEnv(now.Unix())
	if code := runSchedule([]string{"list", "--schedules-file", schedFile}, &out, &errBuf, env); code != exitOK {
		t.Fatalf("list exit=%d stderr=%s", code, errBuf.String())
	}
	wantSuffix := "harm(30d)=H0:4/H1:0/H2:1/H3:0 streak=3"
	if !strings.Contains(out.String(), wantSuffix) {
		t.Fatalf("schedule list output missing %q:\n%s", wantSuffix, out.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := runSchedule([]string{"list", "--schedules-file", schedFile, "--json"}, &out, &errBuf, env); code != exitOK {
		t.Fatalf("list --json exit=%d stderr=%s", code, errBuf.String())
	}
	var items []scheduleCLIItem
	if err := json.Unmarshal(out.Bytes(), &items); err != nil {
		t.Fatalf("unmarshal list --json: %v", err)
	}
	if len(items) != 1 || items[0].Autonomy.CountH0 != 4 || items[0].Autonomy.CountH2 != 1 || items[0].Autonomy.CleanStreakH0 != 3 {
		t.Fatalf("unexpected CLI JSON autonomy: %+v", items)
	}
}

type scheduleRoundTripFunc func(*http.Request) (*http.Response, error)

func (f scheduleRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestScheduleCLIRunNowDelegatesCloudPresetToDaemon(t *testing.T) {
	dir := t.TempDir()
	schedFile := filepath.Join(dir, "schedules.json")
	presetsDir := filepath.Join(dir, "presets")
	if err := os.MkdirAll(presetsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cloudPresetJSON := `{
  "schema": "world/preset/v1",
  "name": "ailang-backlog-cloud",
  "repo": "https://github.com/sunholo-data/ailang.git",
  "base": "dev",
  "agent": "codex",
  "model": "gpt-5.4",
  "runner": {
    "kind": "cloud_run",
    "project": "sunholo-world-dev",
    "region": "europe-west1",
    "job": "ailang-agent-executor-codex-go",
    "gcs_bucket": "sunholo-world-episodes"
  }
}`
	if err := os.WriteFile(filepath.Join(presetsDir, "ailang-backlog-cloud.json"), []byte(cloudPresetJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 12, 29, 14, 0, 0, 0, time.UTC)
	st, err := schedule.Open(schedFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Upsert(approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "ailang-backlog",
		Name:            "AILANG Backlog",
		Preset:          "ailang-backlog-cloud",
		Task:            "Work on next issue",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    3600,
		AllowAutonomous: true,
	}, now); err != nil {
		t.Fatal(err)
	}

	origClient := scheduleRunNowHTTPClient
	t.Cleanup(func() { scheduleRunNowHTTPClient = origClient })

	var (
		gotURL       string
		gotMethod    string
		gotOrigin    string
		gotFetchSite string
		gotBody      map[string]any
	)
	wantExec := "projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-42"
	scheduleRunNowHTTPClient = &http.Client{
		Transport: scheduleRoundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotURL = r.URL.String()
			gotMethod = r.Method
			gotOrigin = r.Header.Get("Origin")
			gotFetchSite = r.Header.Get("Sec-Fetch-Site")
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &gotBody)
			return &http.Response{
				StatusCode: http.StatusAccepted,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body: io.NopCloser(strings.NewReader(
					`{"v":1,"status":"launched","id":"ailang-backlog","episode_id":"sched-20261229t140000z-abcd1234","preset_used":"ailang-backlog-cloud","cloud_execution":"` + wantExec + `"}`,
				)),
			}, nil
		}),
	}

	var stdout, stderr bytes.Buffer
	code := runSchedule([]string{
		"run-now", "ailang-backlog",
		"--schedules-file", schedFile,
		"--presets-dir", presetsDir,
	}, &stdout, &stderr, testScheduleEnv(now.Unix()))
	if code != exitOK {
		t.Fatalf("run-now exit=%d, want 0 (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
	}
	if gotMethod != http.MethodPost || gotURL != "http://127.0.0.1:7644/surface/schedules" {
		t.Fatalf("request = %s %s, want POST http://127.0.0.1:7644/surface/schedules", gotMethod, gotURL)
	}
	if gotOrigin != "http://127.0.0.1:7644" || gotFetchSite != "same-origin" {
		t.Fatalf("headers Origin=%q Sec-Fetch-Site=%q, want http://127.0.0.1:7644 / same-origin", gotOrigin, gotFetchSite)
	}
	if gotBody["action"] != "run-now" || gotBody["id"] != "ailang-backlog" || gotBody["v"] != float64(1) {
		t.Fatalf("unexpected POST body: %+v", gotBody)
	}
	outText := stdout.String()
	if !strings.Contains(outText, "sched-20261229t140000z-abcd1234") || !strings.Contains(outText, wantExec) {
		t.Fatalf("expected episode_id and cloud_execution in stdout, got:\n%s", outText)
	}
	// Verify no local sessions directory or credentials.db was created.
	if _, err := os.Stat(filepath.Join(dir, "sessions")); !os.IsNotExist(err) {
		t.Fatalf("cloud run-now unexpectedly created local sessions dir")
	}

	// Verify custom --addr and daemon refusal propagation.
	scheduleRunNowHTTPClient = &http.Client{
		Transport: scheduleRoundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotURL = r.URL.String()
			gotOrigin = r.Header.Get("Origin")
			return &http.Response{
				StatusCode: http.StatusConflict,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"class":"OverlapActive","reason":"previous cloud scheduled episode is still live"}`)),
			}, nil
		}),
	}
	stdout.Reset()
	stderr.Reset()
	code = runSchedule([]string{
		"run-now", "ailang-backlog",
		"--schedules-file", schedFile,
		"--presets-dir", presetsDir,
		"--addr", "127.0.0.1:17644",
	}, &stdout, &stderr, testScheduleEnv(now.Unix()))
	if code != exitUsage || !strings.Contains(stderr.String(), "OverlapActive") {
		t.Fatalf("expected exitUsage + OverlapActive on daemon refusal, got code=%d stderr=%q", code, stderr.String())
	}
	if gotURL != "http://127.0.0.1:17644/surface/schedules" || gotOrigin != "http://127.0.0.1:17644" {
		t.Fatalf("custom --addr request = %s (Origin=%q)", gotURL, gotOrigin)
	}
}

func TestScheduleCLIListReviewAndDelivery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "schedules.json")
	// Parking happens before the next due tick can record a blocked reason.
	const parked = `"awaiting_review_episode":"ep-1",`
	const downgrade = `"last_delivery_status":"downgraded_to_draft",`
	const pr = `"last_pr_number":42,`
	const reviewLine = "  review episode: ep-1\n"
	const draftLine = "  last delivery: downgraded_to_draft (PR #42)\n"
	for _, tc := range []struct {
		name, fields, state, details string
	}{
		{"parked", parked, "awaiting_review", reviewLine},
		{"downgrade alone", downgrade + pr, "active", draftLine},
		{"paused and parked", `"paused":true,` + parked + downgrade + pr, "paused", reviewLine + draftLine},
		{"no PR number", downgrade, "active", "  last delivery: downgraded_to_draft\n"},
		{"merged", `"last_delivery_status":"merged",` + pr, "active", ""},
		{"cleared", "", "active", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			record := `{` + tc.fields + `"spec":{"id":"s","preset":"agent"}}`
			if err := os.WriteFile(path, []byte(`{"schema":"world/schedules-store/v1","schedules":{"s":`+record+`}}`), 0600); err != nil {
				t.Fatal(err)
			}
			list := func(flags ...string) string {
				t.Helper()
				var out, stderr bytes.Buffer
				if rc := runSchedule(append([]string{"list", "--schedules-file", path}, flags...), &out, &stderr, testScheduleEnv(100)); rc != exitOK {
					t.Fatalf("list exit=%d: %s", rc, stderr.String())
				}
				return out.String()
			}
			header, details, _ := strings.Cut(list(), "\n")
			if fields := strings.Fields(header); len(fields) < 3 || fields[2] != tc.state || details != tc.details {
				t.Errorf("want state %q and details %q, got:\n%s\n%s", tc.state, tc.details, header, details)
			}
			var want map[string]json.RawMessage
			if err := json.Unmarshal([]byte(record), &want); err != nil {
				t.Fatal(err)
			}
			var rows []map[string]json.RawMessage
			if err := json.Unmarshal([]byte(list("--json")), &rows); err != nil || len(rows) != 1 {
				t.Fatalf("list JSON: %v, %v", rows, err)
			}
			for _, key := range []string{"awaiting_review_episode", "last_delivery_status", "last_pr_number"} {
				if !bytes.Equal(rows[0][key], want[key]) {
					t.Errorf("%s = %s, want %s", key, rows[0][key], want[key])
				}
			}
		})
	}
}
