package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
)

type launchFixture struct {
	t                              *testing.T
	root, sessions, ws, db, creds  string
	presets, bin, facts, token     string
	start                          *store.EpisodeStart
	expired, revoked, missingStart bool
	selfEpisode                    string
	selfStatus                     int           // non-zero: /v1/session/self answers with this status
	selfDelay                      time.Duration // /v1/session/self waits this long (or until the client gives up)
}

func newLaunchFixture(t *testing.T, agent string) *launchFixture {
	t.Helper()
	f := &launchFixture{t: t, root: t.TempDir(), token: strings.Repeat("1", 64), selfEpisode: "ep"}
	f.sessions, f.ws = filepath.Join(f.root, "sessions"), filepath.Join(f.root, "workspace")
	f.presets, f.bin = filepath.Join(f.root, "presets"), filepath.Join(f.root, "bin")
	f.db, f.creds, f.facts = filepath.Join(f.root, "world.db"), filepath.Join(f.root, "credentials.db"), filepath.Join(f.root, "facts")
	for _, dir := range []string{f.sessions, f.ws, f.presets, f.bin, f.facts, filepath.Join(f.root, "home")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", filepath.Join(f.root, "home"))
	t.Setenv("PATH", f.bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("LAUNCH_FACTS", f.facts)
	t.Setenv("WORLD_SESSION", "inherited-must-be-removed")
	p := launchPreset{Schema: "world/preset/v1", Name: "p", Agent: agent, Launch: &presetLaunch{Mode: "headless", DeadlineS: 5}}
	p.Daemon, _ = json.Marshal(presetDaemon{Addr: defaultEpisodeAddr, DB: f.db, CredentialsDB: f.creds, WorkspaceRoot: f.ws, SessionsDir: f.sessions})
	data, _ := json.Marshal(p)
	if err := os.WriteFile(filepath.Join(f.presets, "p.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	task := []byte("# AC9 fixture\nMake the fixture change.\n")
	f.start = &store.EpisodeStart{Schema: "world/episode-start/v1", Episode: "ep", Agent: agent, Model: "fixture-model",
		Preset: store.StartPreset{Name: "p", Bytes: string(data)}, Branch: "world/ep", Task: &store.StartTask{SHA256: serviceHash(task)}}
	c, err := store.OpenCredentials(f.creds)
	if err != nil {
		t.Fatal(err)
	}
	err = c.MintSessionWithStart(presetTestContext(t), store.SessionRow{CredentialID: "fixture", EpisodeID: "ep", GrantsJSON: "[]", CreatedAt: 1, ExpiresAt: 9999999999}, f.start)
	_ = c.Close()
	if err != nil {
		t.Fatal(err)
	}
	for suffix, data := range map[string][]byte{".session": []byte(f.token), ".task.md": task} {
		if err := os.WriteFile(filepath.Join(f.sessions, "ep"+suffix), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	f.fake(agent, "printf '%s\\n' '{\"type\":\"fixture\"}'\n")
	oldClient, oldHealth := launchClient, fetchDaemonHealth
	t.Cleanup(func() { launchClient, fetchDaemonHealth = oldClient, oldHealth })
	launchClient = func(string) *client {
		c := memoryDaemon(f.serve)
		inner := c.http.Transport
		// Like a real transport: a request whose context ended gets that error,
		// not the recorder's default empty 200.
		c.http.Transport = finishTransport(func(r *http.Request) (*http.Response, error) {
			resp, err := inner.RoundTrip(r)
			if err == nil && r.Context().Err() != nil {
				return nil, r.Context().Err()
			}
			return resp, err
		})
		return c
	}
	fetchDaemonHealth = func(string) (daemon.HealthResponse, error) {
		return daemon.HealthResponse{DBPath: f.db, CredentialsDB: f.creds}, nil
	}
	return f
}

func (f *launchFixture) fake(agent, output string) {
	f.t.Helper()
	script := "#!/bin/sh\n" +
		"LAUNCH_FACTS=" + shellQuote(f.facts) + "\n" +
		"pwd > \"$LAUNCH_FACTS/cwd\"\n" +
		"/bin/ls -A > \"$LAUNCH_FACTS/listing\"\n" +
		"/usr/bin/env > \"$LAUNCH_FACTS/env\"\n" +
		"printf '%s\\000' \"$@\" > \"$LAUNCH_FACTS/argv\"\n" +
		"printf 'started\\n' >> \"$LAUNCH_FACTS/started\"\n" +
		"prev=''\nfor a in \"$@\"; do\n" +
		"  if [ \"$prev\" = '--mcp-config' ]; then /bin/cat \"$a\" > \"$LAUNCH_FACTS/mcp-during\"; fi\n" +
		"  prev=\"$a\"\ndone\n" + output
	if err := os.WriteFile(filepath.Join(f.bin, agent), []byte(script), 0o700); err != nil {
		f.t.Fatal(err)
	}
}

func (f *launchFixture) serve(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/v1/episodes/ep/report":
		var start *store.EpisodeStart
		if !f.missingStart {
			start = f.read()
		}
		_ = json.NewEncoder(w).Encode(daemon.EpisodeReport{Start: start})
	case "/v1/session/self":
		if f.selfDelay > 0 {
			select {
			case <-time.After(f.selfDelay):
			case <-r.Context().Done():
				return
			}
		}
		if f.selfStatus != 0 {
			w.WriteHeader(f.selfStatus)
			return
		}
		if f.revoked {
			w.WriteHeader(401)
			return
		}
		left := int64(3600)
		if f.expired {
			left = 0
		}
		_ = json.NewEncoder(w).Encode(daemon.SessionSelf{Episode: f.selfEpisode, Worktree: filepath.Join(f.ws, "ep"), SecondsLeft: left,
			Addr: "http://" + defaultEpisodeAddr, Grants: []daemon.SessionGrant{{Effect: "Workspace.Read", Scope: "worktree", Budget: 50, Left: 50}}})
	default:
		f.t.Errorf("unexpected route %s", r.URL.Path)
		w.WriteHeader(404)
	}
}

func (f *launchFixture) read() *store.EpisodeStart {
	f.t.Helper()
	c, err := store.OpenCredentialsReadOnly(f.creds)
	if err != nil {
		f.t.Fatal(err)
	}
	defer c.Close()
	start, err := c.EpisodeStart(presetTestContext(f.t), "ep")
	if err != nil {
		f.t.Fatal(err)
	}
	return start
}

// rewrite is a fixture-only new mint; production never rewrites mint fields.
func (f *launchFixture) rewrite(change func(*store.EpisodeStart)) {
	f.t.Helper()
	start := f.read()
	change(start)
	// Replace the temporary test database with a fresh mint.
	if err := os.Remove(f.creds); err != nil {
		f.t.Fatal(err)
	}
	c, err := store.OpenCredentials(f.creds)
	if err != nil {
		f.t.Fatal(err)
	}
	defer c.Close()
	if err := c.MintSessionWithStart(presetTestContext(f.t), store.SessionRow{CredentialID: "fixture", EpisodeID: "ep", GrantsJSON: "[]", ExpiresAt: 9999999999, CreatedAt: 1}, start); err != nil {
		f.t.Fatal(err)
	}
}

func (f *launchFixture) run(extra ...string) (int, string, string) {
	f.t.Helper()
	var out, errOut bytes.Buffer
	args := append([]string{"ep", "--preset", "p", "--presets-dir", f.presets}, extra...)
	code := runEpisodeLaunch(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func (f *launchFixture) contents(path string) string {
	f.t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		f.t.Fatal(err)
	}
	return string(data)
}

func TestLaunchHeadlessClaudeAC9AndSecondLaunch(t *testing.T) {
	// Keep a leaked lock descriptor observable instead of letting GC close it.
	gc := debug.SetGCPercent(-1)
	t.Cleanup(func() { debug.SetGCPercent(gc) })
	f := newLaunchFixture(t, "claude")
	// The stale mint config is a regular private file and must be replaced.
	mcp := filepath.Join(f.sessions, "ep.mcp.json")
	if err := os.WriteFile(mcp, []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := f.run(); code != 0 {
		t.Fatalf("%d: %s %s", code, out, errOut)
	} else if !strings.Contains(out, "episode finish ep --preset p") || !strings.Contains(out, "episode report ep") {
		t.Fatal(out)
	}
	// The child reports its resolved cwd; on macOS t.TempDir() is under /var,
	// a symlink to /private/var, so compare against the resolved root.
	root, err := filepath.EvalSymlinks(f.root)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "launch", "ep")
	if got := strings.TrimSpace(f.contents(filepath.Join(f.facts, "cwd"))); got != dir {
		t.Fatalf("cwd %q != %q", got, dir)
	}
	if got := f.contents(filepath.Join(f.facts, "listing")); got != "" {
		t.Fatal("launch directory was not empty", got)
	}
	if env := f.contents(filepath.Join(f.facts, "env")); strings.Contains(env, f.token) || strings.Contains(env, "WORLD_SESSION=") {
		t.Fatal("claude inherited token")
	}
	if !strings.Contains(f.contents(filepath.Join(f.facts, "mcp-during")), f.token) {
		t.Fatal("no live mcp config")
	}
	for _, path := range []string{mcp, filepath.Join(f.sessions, "ep.launch.lock")} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatal("not deleted", path, err)
		}
	}
	transcript := filepath.Join(f.sessions, "ep.transcript.jsonl")
	stream := "{\"type\":\"fixture\"}\n"
	if got := f.contents(transcript); got != stream {
		t.Fatalf("AC9 stream changed: %q", got)
	}
	for _, path := range []string{transcript, filepath.Join(f.sessions, "ep.agent.err")} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatal("private stream permissions", path, err)
		}
	}
	for _, path := range []string{dir, filepath.Dir(dir)} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0o700 {
			t.Fatal("launch directory permissions", path, err)
		}
	}
	first := f.read()
	if len(first.Launches) != 1 {
		t.Fatal(first)
	}
	entry := first.Launches[0]
	raw, _ := json.Marshal(entry)
	if entry.Exit != 0 || entry.FinishReason != "exit" || entry.TranscriptSHA256 != serviceHash([]byte(stream)) ||
		entry.TranscriptState != "kept" || entry.MCPConfigDeleted == nil || !*entry.MCPConfigDeleted ||
		strings.Contains(string(raw), f.token) || strings.Contains(string(raw), "Make the fixture change") {
		t.Fatal(string(raw))
	}
	if !strings.Contains(strings.Join(entry.ArgvRedacted, " "), "<prompt sha256:") {
		t.Fatal(entry.ArgvRedacted)
	}
	t.Logf("AC9 argv: %q", entry.ArgvRedacted)
	t.Logf("AC9 launch record: %s", raw)
	if code, _, errOut := f.run(); code != 0 {
		t.Fatal(code, errOut)
	}
	effectLock, lockErr := terminalEpisodeLock(f.creds, "ep", nil)
	if lockErr != nil || effectLock == nil {
		t.Fatalf("standalone launch retained the episode lock: %v", lockErr)
	}
	effectLock.Close()
	second := f.read()
	if len(second.Launches) != 2 || !reflect.DeepEqual(first.Launches[0], second.Launches[0]) {
		t.Fatal("earlier launch changed", second)
	}
	if got := f.contents(transcript); got != stream+"{\"world_launch\": 2}\n"+stream {
		t.Fatalf("second stream %q", got)
	}
	for _, suffix := range []string{".session", ".task.md"} {
		if _, err := os.Stat(filepath.Join(f.sessions, "ep"+suffix)); err != nil {
			t.Fatal("session was removed", err)
		}
	}
	entries, _ := os.ReadDir(f.sessions)
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".ep.") {
			t.Fatal("staging file retained", entry.Name())
		}
	}
}

func TestLaunchHeadlessCodexTokenAndPinnedMode(t *testing.T) {
	f := newLaunchFixture(t, "codex")
	// Mutable mode and model edits do not change the pinned launch.
	data, _ := os.ReadFile(filepath.Join(f.presets, "p.json"))
	var p launchPreset
	_ = json.Unmarshal(data, &p)
	p.Launch.Mode = "interactive"
	p.Model = "changed"
	data, _ = json.Marshal(p)
	_ = os.WriteFile(filepath.Join(f.presets, "p.json"), data, 0o600)
	if code, _, errOut := f.run(); code != 0 {
		t.Fatal(code, errOut)
	}
	env := f.contents(filepath.Join(f.facts, "env"))
	if !strings.Contains(env, "WORLD_SESSION="+f.token+"\n") {
		t.Fatal("codex token missing")
	}
	argv := strings.Split(strings.TrimSuffix(f.contents(filepath.Join(f.facts, "argv")), "\x00"), "\x00")
	if strings.Contains(strings.Join(argv, " "), f.token) || !strings.HasPrefix(argv[len(argv)-2], "developer_instructions=") || argv[len(argv)-3] != "-c" {
		t.Fatal("codex argv", argv)
	}
	if !strings.Contains(strings.Join(argv, " "), "fixture-model") || strings.Contains(strings.Join(argv, " "), "changed") {
		t.Fatal("model was not pinned", argv)
	}
	entries, _ := os.ReadDir(f.sessions)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".mcp.json") {
			t.Fatal("codex wrote mcp config")
		}
		if strings.Contains(f.contents(filepath.Join(f.sessions, e.Name())), f.token) && e.Name() != "ep.session" {
			t.Fatal("codex leaked token to", e.Name())
		}
	}
}

func TestLaunchStreamTokenScrubAndNonzero(t *testing.T) {
	for _, agent := range []string{"claude", "codex"} {
		t.Run(agent, func(t *testing.T) {
			f := newLaunchFixture(t, agent)
			output := "printf '%s\\n' \"$WORLD_SESSION\"\nprintf '%s\\n' \"$WORLD_SESSION\" >&2\nexit 7\n"
			if agent == "claude" {
				output = "/bin/cat \"$LAUNCH_FACTS/mcp-during\"\n/bin/cat \"$LAUNCH_FACTS/mcp-during\" >&2\nexit 7\n"
			}
			f.fake(agent, output)
			if code, _, errOut := f.run(); code != 1 || !strings.Contains(errOut, "exit 7 (exit)") {
				t.Fatal(code, errOut)
			}
			for _, suffix := range []string{".transcript.jsonl", ".agent.err"} {
				kept := f.contents(filepath.Join(f.sessions, "ep"+suffix))
				if strings.Contains(kept, f.token) || strings.Count(kept, "\n") != 1 || !strings.Contains(kept, "scrubbed") {
					t.Fatal("unsafe stream", kept)
				}
			}
			entry := f.read().Launches[0]
			if entry.TranscriptState != "scrubbed" || entry.Exit != 7 || entry.TranscriptSHA256 != serviceHash([]byte(f.contents(entry.Transcript))) {
				t.Fatal(entry)
			}
		})
	}
}

func TestLaunchRefusalsStartNothing(t *testing.T) {
	cases := []struct {
		name, want string
		change     func(*launchFixture)
		extra      []string
	}{
		{"nonempty", "is not empty", func(f *launchFixture) {
			dir := filepath.Join(f.root, "launch", "ep")
			_ = os.MkdirAll(dir, 0o700)
			_ = os.WriteFile(filepath.Join(dir, "untouched"), []byte("keep"), 0o600)
		}, nil},
		{"symlink", "symlink", func(f *launchFixture) {
			_ = os.MkdirAll(filepath.Join(f.root, "launch"), 0o700)
			_ = os.Symlink(f.facts, filepath.Join(f.root, "launch", "ep"))
		}, nil},
		{"workspace", "overlaps", func(f *launchFixture) {
			f.ws = filepath.Join(f.root, "launch")
			var p launchPreset
			_ = json.Unmarshal([]byte(f.start.Preset.Bytes), &p)
			p.Daemon, _ = json.Marshal(presetDaemon{Addr: defaultEpisodeAddr, DB: f.db, CredentialsDB: f.creds, WorkspaceRoot: f.ws, SessionsDir: f.sessions})
			b, _ := json.Marshal(p)
			_ = os.WriteFile(filepath.Join(f.presets, "p.json"), b, 0o600)
		}, nil},
		{"lock", "pid", func(f *launchFixture) {
			_ = os.WriteFile(filepath.Join(f.sessions, "ep.launch.lock"), []byte(fmt.Sprint(os.Getpid())), 0o600)
		}, nil},
		{"expired", "episode start --resume ep --preset p", func(f *launchFixture) {
			f.expired = true
			s := f.read()
			_ = os.Remove(f.creds)
			c, err := store.OpenCredentials(f.creds)
			if err != nil {
				f.t.Fatal(err)
			}
			err = c.MintSessionWithStart(presetTestContext(f.t), store.SessionRow{CredentialID: "fixture", EpisodeID: "ep", GrantsJSON: "[]", CreatedAt: 1, ExpiresAt: 2}, s)
			_ = c.Close()
			if err != nil {
				f.t.Fatal(err)
			}
		}, nil},
		{"revoked", "--branch world/ep", func(f *launchFixture) {
			f.revoked = true
			c, err := store.OpenCredentials(f.creds)
			if err != nil {
				f.t.Fatal(err)
			}
			err = c.RevokeSession(presetTestContext(f.t), "fixture")
			_ = c.Close()
			if err != nil {
				f.t.Fatal(err)
			}
		}, nil},
		{"wrong-session", "--branch world/ep", func(f *launchFixture) { f.selfEpisode = "other" }, nil},
		// 2026-12-14: a slow daemon is not an expired session; neither is a daemon error.
		{"no-answer", "World did not answer episode ep's session check", func(f *launchFixture) {
			old := launchPrelaunchBudget
			f.t.Cleanup(func() { launchPrelaunchBudget = old })
			launchPrelaunchBudget = 500 * time.Millisecond
			f.selfDelay = 5 * time.Second
		}, nil},
		{"daemon-error", "unexpected answer from World (HTTP 500)", func(f *launchFixture) { f.selfStatus = 500 }, nil},
		{"no-start", "has no start record", func(f *launchFixture) { f.missingStart = true }, nil},
		{"preset-mismatch", "does not match", func(f *launchFixture) { f.rewrite(func(s *store.EpisodeStart) { s.Preset.Name = "other" }) }, nil},
		{"no-task", "has no task", func(f *launchFixture) { f.rewrite(func(s *store.EpisodeStart) { s.Task = nil }) }, nil},
		{"missing-task-copy", "is missing", func(f *launchFixture) { _ = os.Remove(filepath.Join(f.sessions, "ep.task.md")) }, nil},
		{"task-digest", "digest does not match", func(f *launchFixture) {
			_ = os.WriteFile(filepath.Join(f.sessions, "ep.task.md"), []byte("tampered"), 0o600)
		}, nil},
		{"interactive", "interactive launch needs a terminal", func(f *launchFixture) {
			old := openLaunchTerminal
			f.t.Cleanup(func() { openLaunchTerminal = old })
			openLaunchTerminal = func() (*os.File, error) { return nil, fmt.Errorf("fixture no terminal") }
			f.rewrite(func(s *store.EpisodeStart) { s.Preset.Bytes = `{"launch":{"mode":"interactive"}}` })
		}, nil},
		{"default-interactive", "hosts init", func(f *launchFixture) {
			old := openLaunchTerminal
			f.t.Cleanup(func() { openLaunchTerminal = old })
			tty := filepath.Join(f.t.TempDir(), "tty")
			openLaunchTerminal = func() (*os.File, error) { return os.OpenFile(tty, os.O_RDWR|os.O_CREATE, 0o600) }
			f.fake("claude", "")
			b, _ := os.ReadFile(filepath.Join(f.bin, "claude"))
			_ = os.WriteFile(filepath.Join(f.bin, "claude"), []byte(strings.Replace(string(b), "#!/bin/sh\n", "#!/bin/sh\nif [ \"$1\" = --version ]; then echo fixture; exit 0; fi\n", 1)), 0o700)
			f.rewrite(func(s *store.EpisodeStart) { s.Preset.Bytes = "{}" })
		}, nil},
		{"binary", "missing from PATH", func(f *launchFixture) { f.t.Setenv("PATH", f.t.TempDir()) }, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newLaunchFixture(t, "claude")
			tc.change(f)
			before := launchFileSnapshot(t, f.root)
			code, _, errOut := f.run(tc.extra...)
			if code == 0 || !strings.Contains(errOut, tc.want) || !strings.Contains(errOut, "why:") || !strings.Contains(errOut, "next:") {
				t.Fatal(code, errOut)
			}
			if (tc.name == "no-answer" || tc.name == "daemon-error") && strings.Contains(errOut, "expired") {
				t.Fatalf("a daemon that did not confirm the session must not be reported as an expiry: %s", errOut)
			}
			if after := launchFileSnapshot(t, f.root); !reflect.DeepEqual(before, after) {
				t.Fatal("refusal changed files or directories", before, after)
			}
			if _, err := os.Stat(filepath.Join(f.facts, "started")); !os.IsNotExist(err) {
				t.Fatal("agent started", err)
			}
			if len(f.read().Launches) != 0 {
				t.Fatal("refusal recorded a launch")
			}
			if tc.name == "nonempty" && f.contents(filepath.Join(f.root, "launch", "ep", "untouched")) != "keep" {
				t.Fatal("contents changed")
			}
		})
	}
}

func TestLaunchHeadlessOverrideAndTimeout(t *testing.T) {
	f := newLaunchFixture(t, "codex")
	f.rewrite(func(s *store.EpisodeStart) { s.Preset.Bytes = `{"launch":{"mode":"interactive","deadline_s":1}}` })
	f.fake("codex", "/bin/sleep 30 &\nchild=$!\nprintf '%s\\n' \"$child\" > \"$LAUNCH_FACTS/child\"\nwait\n")
	before := time.Now()
	if code, _, errOut := f.run("--headless"); code != 1 || !strings.Contains(errOut, "(timeout)") {
		t.Fatal(code, errOut)
	}
	if time.Since(before) > 4*time.Second {
		t.Fatal("wall cap not enforced")
	}
	entry := f.read().Launches[0]
	if entry.FinishReason != "timeout" {
		t.Fatal(entry)
	}
	// The package-level wall cap test also checks the child cannot keep writing.
}

func TestLaunchAndStartHelp(t *testing.T) {
	for _, verb := range []string{"start", "launch"} {
		var out, errOut bytes.Buffer
		if code := runEpisode("", []string{verb, "--help"}, &out, &errOut); code != 0 {
			t.Fatal(code, errOut.String())
		}
		for _, flag := range []string{"--preset", "--presets-dir", "--headless", "--hosts-dir"} {
			if !strings.Contains(out.String(), flag) {
				t.Fatal("missing flag", flag, out.String())
			}
		}
		if verb == "start" && (!strings.Contains(out.String(), "--launch") || !strings.Contains(out.String(), "--resume")) {
			t.Fatal(out.String())
		}
	}
}

func launchFileSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		value := info.Mode().String()
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			value += ":" + serviceHash(data)
		} else if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			value += ":" + target
		}
		out[rel] = value
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestLaunchTokenScanAcrossChunksAndPartialLines(t *testing.T) {
	f := newLaunchFixture(t, "codex")
	stage, err := os.CreateTemp(f.sessions, ".scan-*")
	if err != nil {
		t.Fatal(err)
	}
	defer stage.Close()
	// The literal token crosses the scanner's 32 KiB read boundary.
	data := strings.Repeat("x", 32*1024-10) + f.token + "\n"
	_, _ = stage.WriteString(data)
	path := filepath.Join(f.sessions, "scan.jsonl")
	state, digest, err := keepLaunchStream(stage, path, f.token, 1)
	if err != nil || state != "scrubbed" || strings.Contains(f.contents(path), f.token) || digest != serviceHash([]byte(f.contents(path))) {
		t.Fatal(state, digest, err)
	}
	_ = stage.Truncate(0)
	_, _ = stage.Seek(0, 0)
	_, _ = stage.WriteString("partial")
	state, _, err = keepLaunchStream(stage, path, f.token, 1)
	if err != nil || state != "kept" || f.contents(path) != "partial" {
		t.Fatal(state, err)
	}
	state, _, err = keepLaunchStream(stage, path, f.token, 2)
	if err != nil || f.contents(path) != "partial\n{\"world_launch\": 2}\npartial" {
		t.Fatal(state, err, f.contents(path))
	}
}

func TestLaunchProfileCommandsAndRedaction(t *testing.T) {
	f := newPresetFixture(t)
	health := matchingHealth(t, f.r.f, f.r.profiles, f.profile)
	commands, err := launchCommands(health, "proj")
	if err != nil || len(commands) == 0 {
		t.Fatal(commands, err)
	}
	for i := 1; i < len(commands); i++ {
		if commands[i-1] >= commands[i] {
			t.Fatal("commands not in byte order", commands)
		}
	}
	if _, err := launchCommands(health, "absent"); err == nil {
		t.Fatal("missing profile accepted")
	}
	health.ExecProfiles[0].Digest = "sha256:wrong"
	if _, err := launchCommands(health, "proj"); err == nil {
		t.Fatal("digest mismatch accepted")
	}
	got := redactLaunchArgv([]string{"secret", "Bearer value", "P", "context"}, "P", "secret")
	want := []string{"<redacted>", "<redacted>", "<prompt " + serviceHash([]byte("P")) + ">", "context"}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}

type launchStderr func([]byte) (int, error)

func (w launchStderr) Write(p []byte) (int, error) { return w(p) }

func blockLaunchBegin(t *testing.T, f *launchFixture) *store.Credentials {
	t.Helper()
	old := cliCredentialsLockWait
	cliCredentialsLockWait = 0
	t.Cleanup(func() { cliCredentialsLockWait = old })
	holder, err := store.OpenCredentials(f.creds)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = holder.Close() })
	return holder
}

func (f *launchFixture) rawStart() map[string]any {
	f.t.Helper()
	db, err := sql.Open("sqlite", runnerDB(f.creds))
	if err != nil {
		f.t.Fatal(err)
	}
	defer db.Close()
	var raw string
	if err := db.QueryRowContext(presetTestContext(f.t), "SELECT start_json FROM episode_starts WHERE episode = 'ep'").Scan(&raw); err != nil {
		f.t.Fatal(err)
	}
	var row map[string]any
	if err := json.Unmarshal([]byte(raw), &row); err != nil {
		f.t.Fatal(err)
	}
	return row
}

func TestFirstLaunchStartsWhenBeginFails(t *testing.T) {
	f := newLaunchFixture(t, "codex")
	holder := blockLaunchBegin(t, f)
	var stderr bytes.Buffer
	w := launchStderr(func(p []byte) (int, error) {
		if string(p) == "warning: cannot record launch start, continuing without early finish\n" {
			if err := holder.Close(); err != nil {
				t.Fatal(err)
			}
		}
		return stderr.Write(p)
	})
	code := launchEpisode("ep", "p", f.presets, true, false, io.Discard, w, nil, "")
	got := f.read()
	if code != exitOK || stderr.String() != "warning: cannot record launch start, continuing without early finish\n" || got.LaunchesStarted != 0 || len(got.Launches) != 1 || got.Launches[0].EndedAt == "" || f.contents(filepath.Join(f.facts, "started")) != "started\n" {
		t.Fatalf("first launch: code=%d stderr=%s history=%+v", code, stderr.String(), got.Launches)
	}
	if v, ok := f.rawStart()["launches_started"]; ok {
		t.Fatalf("an uncounted launch must leave the count absent, got %v", v)
	}
}

func TestRelaunchRefusesWhenBeginFails(t *testing.T) {
	for _, count := range []int{0, 1} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			f := newLaunchFixture(t, "codex")
			f.rewrite(func(s *store.EpisodeStart) {
				s.LaunchesStarted = count
				if count == 0 {
					s.Launches = []store.EpisodeLaunch{{Exit: 0}}
				}
			})
			before := f.read()
			blockLaunchBegin(t, f)
			code, _, stderr := f.run()
			_, err := os.Stat(filepath.Join(f.facts, "started"))
			if code != exitUsage || stderr != "cannot record launch start\n  why: a relaunch needs a durable start count\n  next: retry episode launch when the credentials writer is free\n" || !errors.Is(err, os.ErrNotExist) || !reflect.DeepEqual(before, f.read()) {
				t.Fatalf("relaunch: code=%d stderr=%s marker=%v", code, stderr, err)
			}
		})
	}
}

func TestLaunchCountAtEntry(t *testing.T) {
	if path := os.Getenv("WORLD_TEST_COUNT_DB"); path != "" {
		c, err := store.OpenCredentialsReadOnly(path)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		start, err := c.EpisodeStart(presetTestContext(t), "ep")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(filepath.Dir(path), "observed"), []byte(fmt.Sprintf("%d/%d", start.LaunchesStarted, len(start.Launches))), 0600); err != nil {
			t.Fatal(err)
		}
		return
	}
	for _, args := range [][]string{{"--headless"}, {"--acp-cmd", "codex"}, {"--hosts-dir", ""}} {
		t.Run(args[0], func(t *testing.T) {
			f := newLaunchFixture(t, "codex")
			if args[0] == "--hosts-dir" {
				f, args[1], _ = interactiveFixture(t, "codex", "")
			}
			f.rewrite(func(s *store.EpisodeStart) { s.LaunchesStarted = 1; s.Launches = []store.EpisodeLaunch{{Exit: 0}} })
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			f.fake("codex", "WORLD_TEST_COUNT_DB="+shellQuote(f.creds)+" "+shellQuote(exe)+" -test.run=^TestLaunchCountAtEntry$\n")
			code, _, _ := f.run(args...)
			acp := args[0] == "--acp-cmd"
			if want := map[bool]int{true: 1, false: 0}[acp]; code != want {
				t.Fatalf("exit %d want %d", code, want)
			}
			if got := f.contents(filepath.Join(f.root, "observed")); got != "2/1" {
				t.Fatalf("at entry: %s want 2/1", got)
			}
			if got, want := f.read().Launches[1].ExitUnproven, args[0] != "--headless"; got != want {
				t.Fatalf("exit_unproven %v want %v", got, want)
			}
		})
	}
}

func TestLaunchErrorLeavesExitUnproven(t *testing.T) {
	f := newLaunchFixture(t, "codex")
	if err := os.WriteFile(filepath.Join(f.bin, "codex"), []byte("#!/missing-interpreter\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := f.run(); code != 1 {
		t.Fatalf("exit %d want 1", code)
	}
	if got := f.read().Launches; len(got) != 1 || !got[0].ExitUnproven {
		t.Fatalf("launch error must leave the exit unproven: %+v", got)
	}
}

// A clean ACP turn still does not confirm that the process group was killed.
func TestCleanACPLaunchLeavesExitUnproven(t *testing.T) {
	f := newLaunchFixture(t, "codex")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	f.fake("codex", "exec "+shellQuote(exe)+" -test.run=^TestHelperACPSubprocess$ -- acp-helper\n")
	if code, _, stderr := f.run("--acp-cmd", "codex"); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if got := f.read().Launches; len(got) != 1 || got[0].Exit != 0 || got[0].FinishReason != "exit" || !got[0].ExitUnproven {
		t.Fatalf("clean ACP launch: %+v", got)
	}
}

func TestLaunchLockCoversAppend(t *testing.T) {
	gc := debug.SetGCPercent(-1)
	old := appendLaunch
	t.Cleanup(func() { debug.SetGCPercent(gc); appendLaunch = old })
	f := newLaunchFixture(t, "codex")
	calls := 0
	appendLaunch = func(c *store.Credentials, ctx context.Context, ep string, entry store.EpisodeLaunch) error {
		calls++
		if lock, err := store.OpenOperatorEpisodeLock(f.creds, ep); lock != nil || !errors.Is(err, syscall.EWOULDBLOCK) {
			t.Fatalf("append lock: %v", err)
		}
		return old(c, ctx, ep, entry)
	}
	if code, _, stderr := f.run(); code != 0 || calls != 1 {
		t.Fatalf("exit=%d calls=%d stderr=%s", code, calls, stderr)
	}
	lock, err := store.OpenOperatorEpisodeLock(f.creds, "ep")
	if err != nil {
		t.Fatal(err)
	}
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestScheduledLaunchKilled(t *testing.T) {
	f := newLaunchFixture(t, "codex")
	f.fake("codex", "kill -KILL $$\n")
	code, _, stderr := f.run()
	start := f.read()
	if code != 1 || start.LaunchesStarted != 1 || len(start.Launches) != 1 {
		t.Fatalf("exit=%d count=%d entries=%d stderr=%s", code, start.LaunchesStarted, len(start.Launches), stderr)
	}
	entry := start.Launches[0]
	for _, stamp := range []string{entry.StartedAt, entry.EndedAt} {
		if _, err := time.Parse(time.RFC3339, stamp); err != nil {
			t.Fatal(err)
		}
	}
	if entry.Exit != -1 || entry.FinishReason != "signal" || !filepath.IsAbs(entry.Transcript) || entry.Host == "" || len(entry.ArgvRedacted) == 0 {
		t.Fatalf("invalid killed entry: %+v", entry)
	}
	row := f.rawStart()
	got := row["launches"].([]any)[0].(map[string]any)
	dir, err := filepath.EvalSymlinks(f.root)
	if err != nil {
		t.Fatal(err)
	}
	got["started_at"], got["ended_at"], got["host"], got["argv_redacted"] = "START", "END", "HOST", []any{"ARGV"}
	got["transcript"] = strings.ReplaceAll(strings.ReplaceAll(entry.Transcript, dir, "DIR"), f.root, "DIR")
	observed := map[string]any{"launches_started": row["launches_started"], "launches": row["launches"]}
	var want map[string]any
	if err := json.Unmarshal([]byte(f.contents("../../host/schedule/testdata/killed_launch.json")), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(observed, want) {
		t.Fatalf("fixture drift: %v", observed)
	}
}

func TestACPLaunchKeepsClaudeToken(t *testing.T) {
	for _, agent := range []string{"claude", "codex"} {
		t.Run(agent, func(t *testing.T) {
			f := newLaunchFixture(t, agent)
			t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "fake-launch-token")
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			obs := filepath.Join(f.root, "token-presence")
			f.fake(agent, `if [ "${CLAUDE_CODE_OAUTH_TOKEN+x}" = x ]; then printf present; else printf absent; fi > `+shellQuote(obs)+"\nexec "+shellQuote(exe)+" -test.run=^TestHelperACPSubprocess$ -- acp-helper\n")
			if code, _, _ := f.run("--acp-cmd", agent); code != exitOK {
				t.Fatalf("launch exit %d", code)
			}
			raw, err := os.ReadFile(obs)
			want := "absent"
			if agent == "claude" {
				want = "present"
			}
			if err != nil || string(raw) != want {
				t.Fatal("launcher did not pass effective agent")
			}
		})
	}
}
