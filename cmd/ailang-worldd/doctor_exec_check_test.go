package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

func TestDoctorExecCheck(t *testing.T) {
	f := doctorFixture(t)
	home := realpathOrSelf(f.home)
	t.Setenv("HOME", home)
	db := defaultWorldPaths().db
	var excluded []daemon.HealthExecExclusion
	addr := pointerHTTP(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/health" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(daemon.HealthResponse{Status: "ok", DaemonVersion: "fixture", DBPath: db, ExecProfilesExcluded: excluded})
	}))
	profile := filepath.Join(defaultExecProfilesDir(), "proj.json")
	preset := filepath.Join(defaultPresetsDir(), "p.json")
	repo := filepath.Join(home, "repo")
	sentinel := filepath.Join(home, "ran")
	tool := filepath.Join(home, "bin", "go")
	writeExe(t, tool, "touch "+shellQuote(sentinel)+"\n")
	if err := exec.Command(tool).Run(); err != nil {
		t.Fatal(err)
	}
	remove(t, sentinel)
	writeProfile := func(argv string) {
		writeFile(t, profile, fmt.Sprintf(`{"profile":"world/exec-profile/v1","project":"proj","root":".","path":[%q,"/bin","/usr/bin"],"timeout_ms":9000,"commands":{"go-test":{"argv":%s,"long_timeout_ms":1200000}}}`, filepath.Dir(tool), argv))
	}
	writeGrant := func(long bool) {
		grants := `{"effect":"Workspace.Exec","scope":"worktree","budget":50}`
		if long {
			grants += `,{"effect":"Workspace.ExecLong","scope":"worktree","budget":50}`
		}
		writeFile(t, preset, fmt.Sprintf(`{"name":"p","profile":"proj","repo":%q,"base":"main","grants":[%s]}`, repo, grants))
	}
	runCheck := func(args ...string) (int, string) {
		code, out, errs := runDoctorCLI(t, addr, args...)
		if errs != "" {
			t.Errorf("stderr %s", errs)
		}
		return code, out
	}
	writeProfile(`["go","test"]`)
	writeGrant(false)
	before := inventory(t, home)
	code, out := runCheck()
	detail := "files on disk: proj long-grant-missing commands=go-test presets=p path=- (long commands need Workspace.ExecLong)"
	fix := "Review Workspace.ExecLong in the named presets."
	if code != 0 || !strings.Contains(out, "! exec check "+detail+"\n             fix: "+fix+"\n") {
		t.Fatalf("rc %d\n%s", code, out)
	}
	code, out = runCheck("--json")
	want := map[string]any{"check": "exec check", "mark": "warn", "class": "exec", "detail": detail, "fix": fix}
	found := false
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var row map[string]any
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatal(err)
		}
		if row["check"] == "exec check" {
			found = true
			if !reflect.DeepEqual(row, want) {
				t.Errorf("row %+v", row)
			}
		}
	}
	if !found || code != 0 || !strings.HasSuffix(out, "{\"failed\":0}\n") {
		t.Fatalf("rc %d %s", code, out)
	}
	if code, out = runCheck("--quick"); code != 0 || strings.Contains(out, "exec check") {
		t.Fatalf("quick %d %s", code, out)
	}
	if !reflect.DeepEqual(before, inventory(t, home)) {
		t.Fatal("inventory changed")
	}
	if _, err := os.Stat(sentinel); !os.IsNotExist(err) {
		t.Fatal("profile ran", err)
	}
	if !strings.Contains(doctorHelp, "Warnings do not change the exit code.") {
		t.Fatal("missing help")
	}
	writeGrant(true)
	if code, out = runCheck(); code != 0 || !strings.Contains(out, "✓ exec check files on disk: 1 checked, not checked: -") {
		t.Fatalf("clean %d %s", code, out)
	}
	t.Run("paths", func(t *testing.T) {
		writeFile(t, filepath.Join(repo, ".venv/bin/python"), "fixture")
		writeProfile(fmt.Sprintf(`["sh","-c","exec .venv/bin/python '%s'"]`, tool))
		bin := t.TempDir()
		writeExe(t, filepath.Join(bin, "git"), "exit 0\n")
		t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
		before := inventory(t, home)
		code, out := runCheck()
		if code != 0 || !strings.Contains(out, "toolchain-not-in-worktree commands=go-test presets=p path=.venv/bin/python") || !strings.Contains(out, "toolchain-outside-read-roots commands=go-test presets=p path="+tool) {
			t.Fatalf("paths %d %s", code, out)
		}
		if !reflect.DeepEqual(before, inventory(t, home)) {
			t.Fatal("inventory changed")
		}
	})
	t.Run("left-out", func(t *testing.T) {
		writeProfile(`["go","test"]`)
		writeGrant(false)
		excluded = []daemon.HealthExecExclusion{{Project: "proj", File: profile, Reason: "fixture refusal"}}
		defer func() { excluded = nil }()
		code, out := runCheck()
		if code != 13 || !strings.Contains(out, "✗ exec profiles proj") || strings.Contains(out, "long-grant-missing") || !strings.Contains(out, "proj (excluded)") {
			t.Fatalf("left out %d %s", code, out)
		}
	})
	t.Run("relative-refused", func(t *testing.T) {
		writeProfile(`[".venv/bin/python"]`)
		code, out := runCheck()
		if code != 0 || !strings.Contains(out, `argv[0] ".venv/bin/python" is neither a bare name nor an absolute path`) || !strings.Contains(out, "0 checked, not checked: proj (invalid profile)") || strings.Contains(out, "long-grant-missing") {
			t.Fatalf("refusal %d %s", code, out)
		}
	})
	t.Run("budget", func(t *testing.T) {
		writeProfile(`["sh","-c","exec scripts/run"]`)
		bin := t.TempDir()
		pidfile, gate := filepath.Join(bin, "pid"), filepath.Join(bin, "gate")
		writeExe(t, filepath.Join(bin, "git"), "[ -e "+shellQuote(gate)+" ] || exit 0\necho $$ > "+shellQuote(pidfile)+"\nexec /bin/sleep 20\n")
		t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
		if _, err := worktree.Output(t.Context(), "git", nil); err != nil {
			t.Fatal(err)
		}
		writeFile(t, gate, "")
		start := time.Now()
		code, out := runCheck()
		if elapsed := time.Since(start); elapsed >= 6500*time.Millisecond {
			t.Errorf("elapsed %v exceeds 6.5s", elapsed)
		}
		if code != 0 || !strings.Contains(out, "0 checked, not checked: proj (budget spent)") || strings.Contains(out, "long-grant-missing") {
			t.Errorf("budget %d %s", code, out)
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
			t.Errorf("git still exists: %v", err)
		}
	})
}

func TestDoctorExecCheckFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := defaultExecProfilesDir()
	target := filepath.Join(home, "profile")
	writeFile(t, target, `{"profile":"world/exec-profile/v1","project":"proj","root":".","path":["/bin","/usr/bin"],"timeout_ms":9000,"commands":{"test":{"argv":["sh","-c","true"],"long_timeout_ms":600000}}}`)
	writeFile(t, filepath.Join(defaultPresetsDir(), "p.json"), fmt.Sprintf(`{"name":"p","profile":"proj","repo":%q,"base":"main","grants":[{"effect":"Workspace.Exec","scope":"worktree","budget":50}]}`, home))
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "proj.json")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(dir, "fifo.json"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	doctorExecCheck(&doctorReport{w: &out}, filepath.Join(home, "state", "db"), filepath.Join(home, "workspace"))
	if got := out.String(); !strings.Contains(got, "proj long-grant-missing commands=test presets=p") || !strings.Contains(got, "fifo (invalid profile)") {
		t.Fatalf("check: %s", got)
	}
}

func TestDoctorExecCheckProposed(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	raw := `{"profile":"world/exec-profile/v1","project":"proj","root":".","path":["/bin","/usr/bin"],"timeout_ms":9000,"commands":{"test":{"argv":["sh","-c","true"]}}}`
	for _, name := range []string{"proj.json", "proj.proposed.json"} {
		writeFile(t, filepath.Join(defaultExecProfilesDir(), name), raw)
	}
	writeFile(t, filepath.Join(defaultPresetsDir(), "p.json"), fmt.Sprintf(`{"name":"p","profile":"proj","repo":%q,"base":"main","grants":[{"effect":"Workspace.Exec","scope":"worktree","budget":50}]}`, home))
	var out bytes.Buffer
	doctorExecCheck(&doctorReport{w: &out}, filepath.Join(home, "state", "db"), filepath.Join(home, "workspace"))
	if got := out.String(); got != "✓ exec check files on disk: 1 checked, not checked: -\n" {
		t.Fatalf("proposed profile scanned: %s", got)
	}
}
