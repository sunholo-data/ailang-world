package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/worktree"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestSurfaceOnboardingProfilesAndPresets(t *testing.T) {
	base := t.TempDir()
	t.Setenv("HOME", base)
	profilesDir := filepath.Join(base, "profiles")
	presetsDir := filepath.Join(base, "presets")
	if err := os.MkdirAll(profilesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(presetsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Write one valid proposed profile and one malformed active profile.
	validProfile := `{
  "profile": "world/exec-profile/v1",
  "project": "docparse",
  "root": ".",
  "path": ["/bin", "/usr/bin"],
  "timeout_ms": 9000,
  "probe": ["/bin/sh", "-c", "true"],
  "commands": {
    "ailang-check": {"argv": ["/bin/sh", "-c", "true"], "positional": "relpath", "max_args": 4}
  }
}`
	if err := os.WriteFile(filepath.Join(profilesDir, "docparse.proposed.json"), []byte(validProfile), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profilesDir, "broken.json"), []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Write one valid preset.
	validPreset := `{
  "schema": "world/preset/v1",
  "name": "docparse",
  "repo": "/tmp/docparse",
  "remote": "origin",
  "base": "main",
  "agent": "agy",
  "profile": "docparse",
  "ttl_s": 43200,
  "grants": [{"effect": "Workspace.Read", "scope": "worktree", "budget": 5000}],
  "launch": {"mode": "headless", "deadline_s": 7200},
  "checks": [{"name": "check", "argv": ["ailang", "check"]}]
}`
	if err := os.WriteFile(filepath.Join(presetsDir, "docparse.json"), []byte(validPreset), 0o600); err != nil {
		t.Fatal(err)
	}

	d := &Daemon{
		execProfilesDir: profilesDir,
		presetsDir:      presetsDir,
	}

	// 1. GET /surface/profiles.json
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:7644/surface/profiles.json", nil)
	rec := httptest.NewRecorder()
	d.handleSurfaceProfiles(rec, req, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("profiles status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var profResp surfaceProfilesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &profResp); err != nil {
		t.Fatalf("decode profiles: %v", err)
	}
	if profResp.Schema != SurfaceProfilesSchema || len(profResp.Profiles) != 2 {
		t.Fatalf("profiles resp = %+v", profResp)
	}
	if profResp.Profiles[0].Project != "broken" || profResp.Profiles[0].Error == "" {
		t.Errorf("broken profile = %+v, want error", profResp.Profiles[0])
	}
	if profResp.Profiles[1].Project != "docparse" || profResp.Profiles[1].State != "proposed" || profResp.Profiles[1].Root != "." || len(profResp.Profiles[1].Commands) != 1 || profResp.Profiles[1].Commands[0] != "ailang-check" {
		t.Errorf("docparse profile = %+v", profResp.Profiles[1])
	}

	// 2. GET /surface/presets.json
	req = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:7644/surface/presets.json", nil)
	rec = httptest.NewRecorder()
	d.handleSurfacePresets(rec, req, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("presets status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var presResp surfacePresetsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &presResp); err != nil {
		t.Fatalf("decode presets: %v", err)
	}
	if presResp.Schema != SurfacePresetsSchema || len(presResp.Presets) != 1 {
		t.Fatalf("presets resp = %+v", presResp)
	}
	p := presResp.Presets[0]
	if p.Name != "docparse" || p.Agent != "agy" || p.Mode != "headless" || p.Profile != "docparse" || p.GrantsCount != 1 || len(p.Checks) != 1 || p.Checks[0] != "check" || p.Digest == "" {
		t.Errorf("docparse preset = %+v", p)
	}

	// 3. Unknown query parameter is refused with 400.
	req = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:7644/surface/presets.json?foo=bar", nil)
	rec = httptest.NewRecorder()
	d.handleSurfacePresets(rec, req, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("query param status = %d, want 400", rec.Code)
	}

	// 4. Address-bar Read verbs: profile list and preset list (text and --json).
	for _, q := range []string{"profile list", "profile list --json", "preset list", "preset list --json"} {
		req = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:7644/surface/verb.json?q="+url.QueryEscape(q), nil)
		rec = httptest.NewRecorder()
		d.handleSurfaceVerb(rec, req, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("verb %q status = %d, body = %s", q, rec.Code, rec.Body.String())
		}
		var ans verbAnswer
		if err := json.Unmarshal(rec.Body.Bytes(), &ans); err != nil {
			t.Fatalf("decode verb %q: %v", q, err)
		}
		if ans.Outcome != "result" || ans.Class != "read" {
			t.Errorf("verb %q = %+v, want outcome=result class=read", q, ans)
		}
	}

	// 5. Standalone /surface/repos page and script.
	req = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:7644/surface/repos", nil)
	rec = httptest.NewRecorder()
	d.handleSurfaceReposPage(rec, req, nil)
	if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
		t.Fatalf("repos page status = %d len = %d", rec.Code, rec.Body.Len())
	}
	req = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:7644/surface/repos.js", nil)
	rec = httptest.NewRecorder()
	d.handleSurfaceReposScript(rec, req, nil)
	if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
		t.Fatalf("repos script status = %d len = %d", rec.Code, rec.Body.Len())
	}
}

func TestSurfaceProfilesFindings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	realHome, err := filepath.EvalSymlinks(home)
	if err != nil {
		t.Fatal(err)
	}
	d := &Daemon{execProfilesDir: t.TempDir(), presetsDir: t.TempDir(), workspace: &workspaceTools{exec: &workspaceExec{byProject: map[string]*broker.ExecProfile{}, operatorHome: home}}}
	tool := filepath.Join(realHome, "private-tool")
	writeFile(t, tool, "sentinel")
	profile := func(t *testing.T, project, filename, command, argv string) *broker.ExecProfile {
		t.Helper()
		raw := fmt.Sprintf(`{"profile":"world/exec-profile/v1","project":%q,"root":".","path":["/bin","/usr/bin"],"timeout_ms":9000,"commands":{%q:{"argv":%s,"long_timeout_ms":600000}}}`, project, command, argv)
		writeFile(t, filepath.Join(d.execProfilesDir, filename+".json"), raw)
		p, _ := broker.ParseExecProfile([]byte(raw))
		return p
	}
	preset := func(t *testing.T, project string, long bool) {
		t.Helper()
		grants := `{"effect":"Workspace.Exec","scope":"worktree","budget":50}`
		if long {
			grants += `,{"effect":"Workspace.ExecLong","scope":"worktree","budget":50}`
		}
		writeFile(t, filepath.Join(d.presetsDir, project+".json"), fmt.Sprintf(`{"name":%q,"repo":%q,"base":"main","profile":%q,"grants":[%s]}`, project, home, project, grants))
	}
	load := func(t *testing.T, ctx context.Context) (map[string]surfaceProfileEntry, []byte) {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/surface/profiles.json", nil).WithContext(ctx)
		d.handleSurfaceProfiles(rec, req, nil)
		if rec.Code != 200 {
			t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
		var response surfaceProfilesResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || response.Schema != SurfaceProfilesSchema {
			t.Fatalf("response %s (%v)", rec.Body, err)
		}
		rows := map[string]surfaceProfileEntry{}
		for _, row := range response.Profiles {
			rows[row.Project] = row
		}
		return rows, rec.Body.Bytes()
	}
	p := profile(t, "proj", "proj", "go-test", fmt.Sprintf(`["sh","-c","exec '%s'"]`, tool))
	if p == nil {
		t.Fatal("valid profile refused")
	}
	d.workspace.exec.byProject["proj"] = p
	preset(t, "proj", false)
	rows, raw := load(t, t.Context())
	want := []surfaceFinding{
		{Code: "long-grant-missing", Commands: []string{"go-test"}, Presets: []string{"proj"}},
		{Code: "toolchain-outside-read-roots", Commands: []string{"go-test"}, Presets: []string{"proj"}, Path: "~/private-tool"},
	}
	if strings.Contains(string(raw), home) || strings.Contains(string(raw), realHome) {
		t.Fatalf("HOME leaked in %s", raw)
	}
	row := rows["proj"]
	if row.SurfaceProfileCheck == nil || row.Check != "review" || !row.CheckLoaded || !reflect.DeepEqual(row.Findings, want) {
		t.Fatalf("row %+v check %+v, want %+v", row, row.SurfaceProfileCheck, want)
	}
	var wire struct{ Profiles []map[string]json.RawMessage }
	if err := json.Unmarshal(raw, &wire); err != nil || len(wire.Profiles) != 1 {
		t.Fatalf("wire %s %v", raw, err)
	}
	fields := wire.Profiles[0]
	if len(fields) != 9 {
		t.Fatalf("row keys %v", fields)
	}
	for _, key := range []string{"project", "state", "probe_status", "root", "commands", "digest", "check", "check_loaded", "findings"} {
		if _, ok := fields[key]; !ok {
			t.Fatalf("missing key %s", key)
		}
	}
	var findings []map[string]json.RawMessage
	if err := json.Unmarshal(fields["findings"], &findings); err != nil {
		t.Fatal(err)
	}
	for _, f := range findings {
		if len(f) != 4 {
			t.Fatalf("finding keys %v", f)
		}
		for _, key := range []string{"code", "commands", "presets", "path"} {
			if _, ok := f[key]; !ok {
				t.Fatal("missing", key)
			}
		}
	}

	if strings.Contains(string(fields["findings"]), home) || strings.Contains(string(fields["findings"]), realHome) {
		t.Fatalf("HOME leaked in %s", fields["findings"])
	}
	t.Run("symlink", func(t *testing.T) {
		path := filepath.Join(d.execProfilesDir, "proj.json")
		target := filepath.Join(t.TempDir(), "profile")
		if err := os.Rename(path, target); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(target, path); err != nil {
				t.Fatal(err)
			}
		})
		fifo := filepath.Join(d.execProfilesDir, "fifo.json")
		if err := syscall.Mkfifo(fifo, 0600); err != nil {
			t.Fatal(err)
		}
		defer os.Remove(fifo)
		rows, _ := load(t, t.Context())
		if row := rows["proj"]; row.Check != "review" || !row.CheckLoaded || !reflect.DeepEqual(row.Findings, want) {
			t.Fatalf("linked profile: %+v", row)
		}
		if row := rows["fifo"]; row.Error != "not a regular profile file" || !reflect.DeepEqual(row.SurfaceProfileCheck, uncheckedSurfaceProfile()) {
			t.Fatalf("fifo: %+v", row)
		}
	})
	t.Run("edited-on-disk", func(t *testing.T) {
		profile(t, "proj", "proj", "go-vet", `["sh","-c","true"]`)
		profile(t, "unloaded", "unloaded", "go-test", `["sh","-c","true"]`)
		preset(t, "unloaded", false)
		rows, _ := load(t, t.Context())
		for project, cmd := range map[string]string{"proj": "go-vet", "unloaded": "go-test"} {
			row := rows[project]
			if row.Check != "review" || row.CheckLoaded || !reflect.DeepEqual(row.Findings, []surfaceFinding{{Code: "long-grant-missing", Commands: []string{cmd}, Presets: []string{project}}}) {
				t.Fatalf("%s check %+v", project, row.SurfaceProfileCheck)
			}
		}
	})
	t.Run("timeout", func(t *testing.T) {
		d.workspace.exec.byProject["timeout-loaded"] = &broker.ExecProfile{Project: "timeout-loaded", Digest: "fixture"}
		defer delete(d.workspace.exec.byProject, "timeout-loaded")
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		rows, _ := load(t, ctx)
		if rows["proj"].Project != "proj" || rows["timeout-loaded"].Project != "timeout-loaded" {
			t.Fatal("lost rows")
		}
		for _, row := range rows {
			if row.State == "active" && !reflect.DeepEqual(row.SurfaceProfileCheck, uncheckedSurfaceProfile()) {
				t.Fatalf("timeout %+v", row)
			}
		}
	})
	t.Run("states", func(t *testing.T) {
		for _, project := range []string{"granted", "unmatched", "excluded", "loaded-only"} {
			p := profile(t, project, project, "go-test", `["sh","-c","true"]`)
			if p == nil {
				t.Fatal(project)
			}
			if project == "granted" || project == "loaded-only" || project == "excluded" {
				d.workspace.exec.byProject[project] = p
			}
		}
		preset(t, "granted", true)
		preset(t, "excluded", false)
		d.workspace.exec.excluded = []broker.ExecProfileExclusion{{Project: "excluded", Reason: "fixture refusal"}}
		if err := os.Remove(filepath.Join(d.execProfilesDir, "loaded-only.json")); err != nil {
			t.Fatal(err)
		}
		profile(t, "proposed", "proposed.proposed", "go-test", `["sh","-c","true"]`)
		profile(t, "invalid", "invalid", "go-test", `[".venv/bin/python"]`)
		preset(t, "invalid", false)
		profile(t, "literal-home", "literal-home", "go-test", fmt.Sprintf(`["sh","-c","exec '%s'"]`, filepath.Join(home, "private-tool")))
		preset(t, "literal-home", true)
		rows, _ := load(t, t.Context())
		if row := rows["literal-home"]; row.Check != "review" || !reflect.DeepEqual(row.Findings, []surfaceFinding{{Code: "toolchain-outside-read-roots", Commands: []string{"go-test"}, Presets: []string{"literal-home"}, Path: "~/private-tool"}}) {
			t.Fatalf("literal HOME %+v", row.SurfaceProfileCheck)
		}
		if row := rows["granted"]; row.Check != "ok" || !row.CheckLoaded || len(row.Findings) != 0 {
			t.Fatalf("granted %+v", row.SurfaceProfileCheck)
		}
		for _, project := range []string{"unmatched", "excluded", "loaded-only", "invalid"} {
			if !reflect.DeepEqual(rows[project].SurfaceProfileCheck, uncheckedSurfaceProfile()) {
				t.Fatalf("%s %+v", project, rows[project].SurfaceProfileCheck)
			}
		}
		if rows["proposed"].SurfaceProfileCheck != nil || rows["excluded"].ExcludeReason != "fixture refusal" || !strings.Contains(rows["invalid"].Error, `argv[0] ".venv/bin/python" is neither a bare name nor an absolute path`) {
			t.Fatalf("states %+v", rows)
		}
		var answer verbAnswer
		d.verbProfileList([]string{"--json"}, &answer)
		var listed []surfaceProfileEntry
		if err := json.Unmarshal([]byte(answer.JSON), &listed); err != nil || answer.Outcome != "result" || len(listed) != len(rows) {
			t.Fatalf("wrapper JSON %s (%v)", answer.JSON, err)
		}
		for _, row := range listed {
			if row.SurfaceProfileCheck != nil {
				t.Fatal("wrapper changed")
			}
		}
	})
	t.Run("deadline", func(t *testing.T) {
		profile(t, "proj", "proj", "go-test", `["sh","-c","exec scripts/run"]`)
		bin := t.TempDir()
		pidfile, gate := filepath.Join(bin, "pid"), filepath.Join(bin, "gate")
		git := filepath.Join(bin, "git")
		writeFile(t, git, fmt.Sprintf("#!/bin/sh\n[ -e %q ] || exit 0\necho $$ > %q\nexec /bin/sleep 20\n", gate, pidfile))
		if err := os.Chmod(git, 0700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
		if _, err := worktree.Output(t.Context(), "git", nil); err != nil {
			t.Fatal(err)
		}
		writeFile(t, gate, "")
		start := time.Now()
		rows, _ := load(t, t.Context())
		if elapsed := time.Since(start); elapsed >= 6500*time.Millisecond {
			t.Errorf("elapsed %v exceeds 6.5s", elapsed)
		}
		for _, row := range rows {
			if row.State == "active" && !reflect.DeepEqual(row.SurfaceProfileCheck, uncheckedSurfaceProfile()) {
				t.Errorf("deadline %+v", row.SurfaceProfileCheck)
			}
		}
		data, err := os.ReadFile(pidfile)
		if err != nil {
			t.Fatal(err)
		}
		pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil || pid <= 0 {
			t.Fatal("invalid pid", err)
		}
		if err := syscall.Kill(pid, 0); err != syscall.ESRCH {
			t.Errorf("git still exists %v", err)
		}
	})
}
