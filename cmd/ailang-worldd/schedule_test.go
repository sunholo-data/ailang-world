package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
