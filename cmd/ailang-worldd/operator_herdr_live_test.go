package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/daemon"
)

const liveHerdrSession = "s13"

func liveHerdrSocket(home string) string {
	return filepath.Join(home, ".config", "herdr", "sessions", liveHerdrSession, "herdr.sock")
}

func validateLiveHerdrSocketLengths(home string) error {
	const limit = 103 // Darwin sun_path has 104 bytes including the NUL.
	api := liveHerdrSocket(home)
	client := filepath.Join(filepath.Dir(api), "herdr-client.sock")
	for _, socket := range []string{client, api} {
		if len(socket) > limit {
			return fmt.Errorf("private herdr sockaddr_un is too long: %q (%d bytes, max %d)", socket, len(socket), limit)
		}
	}
	return nil
}

type liveHerdrSnapshot struct {
	Result struct {
		Type     string
		Snapshot struct {
			Version    string
			Protocol   int
			Workspaces []struct {
				ID string `json:"workspace_id"`
			}
			Panes []struct {
				Workspace string `json:"workspace_id"`
				Pane      string `json:"pane_id"`
				Terminal  string `json:"terminal_id"`
				Tokens    map[string]string
			}
		}
	}
}

// Use a fixed private, physical HOME and an empty inherited environment for
// server and client. The executable pinned in the runner config is this guard,
// so worker-side snapshots get the same path checks as fixture CLI calls.
func liveHerdrGuard(t *testing.T, home, source string) string {
	t.Helper()
	socket := liveHerdrSocket(home)
	dir := filepath.Dir(socket)
	rel, err := filepath.Rel(home, socket)
	if err != nil || rel != ".config/herdr/sessions/s13/herdr.sock" {
		t.Fatalf("private herdr socket path escapes HOME: %q", socket)
	}
	for _, sub := range []string{".config", ".config/herdr", ".config/herdr/sessions", ".config/herdr/sessions/s13", "ws"} {
		if err := os.Mkdir(filepath.Join(home, sub), 0700); err != nil {
			t.Fatal(err)
		}
	}
	physical, err := filepath.EvalSymlinks(dir)
	if err != nil || physical != dir {
		t.Fatalf("private socket directory is not physical: %q (%v)", physical, err)
	}
	real, path := filepath.Join(home, "herdr-real"), filepath.Join(home, "herdr-guard")
	if err := os.WriteFile(real, readStartFixtureFile(t, source), 0700); err != nil {
		t.Fatal(err)
	}
	body := "#!/bin/sh\nset -eu\nprivate=" + shellQuote(home) + "\nsocket=" + shellQuote(socket) + `
[ "${HOME:-}" = "$private" ] && [ -d "$private" ] && [ ! -L "$private" ] || exit 91
case "$socket" in "$private"/.config/herdr/sessions/s13/herdr.sock) ;; *) exit 91;; esac
for dir in .config .config/herdr .config/herdr/sessions .config/herdr/sessions/s13; do
  [ -d "$private/$dir" ] && [ ! -L "$private/$dir" ] || exit 91
done
[ ! -L "$socket" ] && [ -f "$private/herdr-real" ] && [ ! -L "$private/herdr-real" ] || exit 91
[ "$#" -ge 3 ] && [ "$1" = --session ] && [ "$2" = s13 ] || exit 91
case "$3/${4:-}/$#" in
  server//3) [ ! -e "$socket" ];;
  server/stop/4|api/snapshot/4|workspace/create/8|pane/report-metadata/9|pane/run/6|pane/read/9)
    [ -S "$socket" ];;
  *) exit 92;;
esac
if [ "$3/${4:-}" = pane/run ]; then
  printf '%s\n' dispatch >>"$private/pane.calls"
fi
exec /usr/bin/env -i HOME="$private" PATH=/usr/bin:/bin "$private/herdr-real" "$@"
`
	if err := os.WriteFile(path, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	return path
}

func startLiveHerdr(t *testing.T, home, binary string) (operatorHerdrCommand, func() liveHerdrSnapshot) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	command := func(ctx context.Context, args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, binary, append([]string{"--session", liveHerdrSession}, args...)...)
		cmd.Dir, cmd.Env = home, []string{"HOME=" + home, "PATH=/usr/bin:/bin"}
		return cmd
	}
	server := command(ctx, "server")
	log, err := os.Create(filepath.Join(home, "server.stdout"))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	server.Stdout, server.Stderr = log, log
	if err := server.Start(); err != nil {
		cancel()
		log.Close()
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- server.Wait() }()
	call := func(ctx context.Context, args ...string) ([]byte, error) {
		short, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		return command(short, args...).Output()
	}
	t.Cleanup(func() {
		if st, err := os.Lstat(liveHerdrSocket(home)); err == nil && st.Mode().Type() == os.ModeSocket {
			stop, stopCancel := context.WithTimeout(context.Background(), 3*time.Second)
			_, err := call(stop, "server", "stop")
			stopCancel()
			if err != nil {
				t.Errorf("stop private herdr: %v", err)
			}
		}
		cancel()
		select {
		case <-done:
		case <-time.After(4 * time.Second):
			t.Error("private herdr launcher did not exit")
		}
		_ = log.Close()
		if t.Failed() {
			raw, _ := os.ReadFile(log.Name())
			t.Logf("private server stdout: %s", raw)
		}
	})
	waitLiveHerdrArtifact(t, 6*time.Second, "private socket", func() bool {
		st, err := os.Lstat(liveHerdrSocket(home))
		return err == nil && st.Mode().Type() == os.ModeSocket
	})
	snapshot := func() liveHerdrSnapshot {
		t.Helper()
		raw, err := call(ctx, "api", "snapshot")
		var s liveHerdrSnapshot
		if err != nil || json.Unmarshal(raw, &s) != nil || s.Result.Type != "session_snapshot" ||
			s.Result.Snapshot.Version != "0.9.3" || s.Result.Snapshot.Protocol != 22 {
			t.Fatalf("private snapshot must be herdr 0.9.3 protocol 22: %s (%v)", raw, err)
		}
		return s
	}
	return call, snapshot
}

func waitLiveHerdrArtifact(t *testing.T, duration time.Duration, name string, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(duration)
	for time.Now().Before(deadline) {
		if ready() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("deadline waiting for %s", name)
}

type liveHerdrPeer struct {
	Health daemon.HealthResponse
	Self   daemon.SessionSelf
	Now    int64
}

// TestMain takes this path only for the test executable copied into the live
// fixture. The real worker still opens the TTY and performs every store,
// ticket and confinement check. Stub the account database's login HOME and
// the fixture daemon's two replies, as in the in-process window rig.
func runLiveHerdrTestWorker(id string) int {
	home := os.Getenv("HOME")
	pane := os.Getenv("HERDR_PANE_ID")
	e := realServiceEnv()
	executable, err := os.Executable()
	if err != nil || !filepath.IsAbs(home) || executable != e.paths.Binary ||
		os.Getenv("HERDR_SOCKET_PATH") != liveHerdrSocket(home) || pane == "" {
		return exitUsage
	}
	path := filepath.Join(home, "fixture-peer.json")
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || runnerPath(home, path, os.Getuid(), false, 0600) != nil {
		return exitUsage
	}
	raw, err := os.ReadFile(path)
	var peer liveHerdrPeer
	if err != nil || json.Unmarshal(raw, &peer) != nil {
		return exitUsage
	}
	e.runnerLogin = func() (int, string, error) { return os.Getuid(), home, nil }
	e.terminal.now = func() int64 { return peer.Now }
	e.client.Transport = serviceTransport(func(req *http.Request) (*http.Response, error) {
		var body []byte
		switch req.URL.Path {
		case "/v1/health":
			body, _ = json.Marshal(peer.Health)
		case "/v1/session/self":
			token, err := os.ReadFile(filepath.Join(home, "sessions", peer.Self.Episode+".session"))
			if err != nil || len(token) != 64 || req.Header.Get("Authorization") != "Bearer "+string(token) {
				return nil, errors.New("fixture worker lost its exact session binding")
			}
			body, _ = json.Marshal(peer.Self)
		default:
			return nil, errors.New("unexpected fixture worker request")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(body))}, nil
	})
	return e.runOperatorHerdrWorker([]string{id}, os.Stderr, daemon.CurrentBuild().ExecutableSHA256, pane)
}

func TestOperatorHerdrLiveHandoff(t *testing.T) {
	binary := os.Getenv("WORLD_S13_HERDR")
	if binary == "" {
		t.Skip("WORLD_S13_HERDR is unset")
	}
	st, err := os.Stat(binary)
	if errors.Is(err, os.ErrNotExist) {
		t.Skip("herdr executable is absent")
	}
	if err != nil || !filepath.IsAbs(binary) || !st.Mode().IsRegular() || st.Mode().Perm()&0100 == 0 {
		t.Fatalf("WORLD_S13_HERDR must name an absolute executable: %v", err)
	}
	parent := os.Getenv("WORLD_S13_ROOT")
	physical, err := filepath.EvalSymlinks(parent)
	_, loginHome, loginErr := actualRunnerLogin()
	loginConfig := filepath.Join(loginHome, ".config", "herdr")
	if err != nil || loginErr != nil || parent == loginConfig || within(loginConfig, parent) ||
		!filepath.IsAbs(parent) || physical != parent {
		t.Fatalf("WORLD_S13_ROOT must be a physical absolute scratch directory: %v", err)
	}
	// The harness provides a fresh private parent for each invocation.
	home := filepath.Join(parent, "h")
	if err := validateLiveHerdrSocketLengths(home); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(home, 0700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(home) })
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	service := newServiceFixtureAt(t, home, readStartFixtureFile(t, exe))
	agent := herdrWindowAgent + `
printf '%s\n' s13-confined-agent
printf '%s\n' "$$" >>"$HOME/agent.pid"
deadline=$(( $(/bin/date +%s) + 20 ))
while [ ! -f "$HOME/agent.release" ]; do
  [ "$(/bin/date +%s)" -lt "$deadline" ] || exit 93
  /bin/sleep .025
done
`
	rig := newWorktreeStartRigWithService(t, operatorServiceFrom(t, service), false,
		activationTestContext(t), agent, operatorStartTask, "")
	r, c, h, runner := activateOperatorFixture(t, rig)
	guard := liveHerdrGuard(t, home, binary)
	cli, snapshot := startLiveHerdr(t, home, guard)
	initial := snapshot().Result.Snapshot
	if len(initial.Workspaces) != 0 || len(initial.Panes) != 0 {
		t.Fatal("fresh private session must be empty")
	}
	call := func(args ...string) []byte {
		t.Helper()
		out, err := cli(activationTestContext(t), args...)
		if err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				t.Fatalf("private herdr %q: %v (%s)", args, err, exit.Stderr)
			}
			t.Fatalf("private herdr %q: %v", args, err)
		}
		return out
	}
	call("workspace", "create", "--cwd", filepath.Join(home, "ws"), "--label", "world-s13")
	layout := snapshot().Result.Snapshot
	if len(layout.Panes) != 1 || len(layout.Workspaces) != 1 {
		t.Fatalf("fixture workspace and pane counts: %d / %d", len(layout.Workspaces), len(layout.Panes))
	}
	p := layout.Panes[0]
	if p.Workspace != layout.Workspaces[0].ID {
		t.Fatal("fixture pane belongs to a different workspace")
	}
	for _, id := range []string{p.Workspace, p.Pane, p.Terminal} {
		if !herdrPart.MatchString(id) {
			t.Fatalf("invalid fixture identity %q", id)
		}
	}
	call("pane", "report-metadata", p.Pane, "--source", "ailang-world", "--token", "run=ready")
	c.Herdr = &operatorHerdrConfig{Binary: guard, Digest: serviceFileHash(guard), Session: liveHerdrSession,
		Workspace: p.Workspace, Pane: p.Pane, Terminal: p.Terminal}
	f, job := prepareHerdrFixture(t, r, c, h, runner)
	wire, err := json.Marshal(liveHerdrPeer{Health: r.health, Self: f.self, Now: f.now})
	if err != nil {
		t.Fatal(err)
	}
	seedStartFixtureFile(t, filepath.Join(home, "fixture-peer.json"), wire)
	first := launchHerdrFixture(t, f, job)
	t.Logf("first observation: %v", first)
	waitLiveHerdrArtifact(t, 12*time.Second, "launched receipt and agent PID", func() bool {
		s, err := f.db.ReadOperatorLaunch(f.ctx, job.row.ID)
		pids, _ := os.ReadFile(filepath.Join(home, "agent.pid"))
		return err == nil && s.Receipt.Status == "launched" && len(pids) > 0
	})
	launched := f.receipt(t)
	if got := string(readStartFixtureFile(t, filepath.Join(home, "agent.pid"))); got != strconv.Itoa(launched.Receipt.PID)+"\n" ||
		launched.Receipt.Run != job.row.ID || launched.Receipt.Executable != serviceFileHash(filepath.Join(f.bin, "codex")) ||
		launched.Receipt.PID <= 0 || launched.Receipt.Birth == "" || launched.Key.Version != 3 {
		t.Fatalf("launch receipt does not identify the one fixture agent: %+v", launched.Receipt)
	}
	if err := observeOperatorHerdr(f.ctx, job, c.Herdr.command(c)); err != nil {
		t.Fatalf("read-only adoption of the exact real receipt: %v", err)
	}
	if first != nil && !errors.Is(first, errOperatorHerdrPending) {
		t.Fatalf("first observation after real pane run: %v", first)
	}
	if _, err := os.Lstat(f.env.herdrTicket(job.row.ID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("one-use ticket was not consumed: %v", err)
	}
	out := call("pane", "read", p.Pane, "--source", "recent-unwrapped", "--lines", "40")
	if !bytes.Contains(out, []byte("s13-confined-agent")) {
		t.Fatalf("fixture marker missing from pane read-back: %s", out)
	}
	seedStartFixtureFile(t, filepath.Join(home, "agent.release"), nil)
	waitLiveHerdrArtifact(t, 12*time.Second, "terminal launch receipt", func() bool {
		s, err := f.db.ReadOperatorLaunch(f.ctx, job.row.ID)
		return err == nil && s.Receipt.Status == "stopped"
	})
	stopped := f.receipt(t)
	if stopped.Receipt.PID != launched.Receipt.PID || stopped.Receipt.Birth != launched.Receipt.Birth ||
		string(readStartFixtureFile(t, filepath.Join(home, "agent-ran"))) != "tty-confined\n" ||
		string(readStartFixtureFile(t, filepath.Join(home, "pane.calls"))) != "dispatch\n" {
		t.Fatalf("one dispatch and one confined launch required: %+v", stopped.Receipt)
	}
	final := snapshot().Result.Snapshot
	if len(final.Workspaces) != 1 || len(final.Panes) != 1 || final.Workspaces[0].ID != p.Workspace ||
		final.Panes[0].Pane != p.Pane || final.Panes[0].Terminal != p.Terminal ||
		final.Panes[0].Tokens["run"] != job.row.ID {
		t.Fatal("final private layout or run token changed")
	}
	t.Logf("one pane run, one confined launch, adopted %s pid=%d and observed terminal receipt", job.row.ID, stopped.Receipt.PID)
}

func TestOperatorHerdrLiveSocketLength(t *testing.T) {
	const clientSuffix = "/.config/herdr/sessions/s13/herdr-client.sock"
	home := "/" + strings.Repeat("x", 103-1-len(clientSuffix))
	if err := validateLiveHerdrSocketLengths(home); err != nil {
		t.Fatalf("103-byte client socket must fit: %v", err)
	}

	home += "x"
	want := fmt.Sprintf("private herdr sockaddr_un is too long: %q (104 bytes, max 103)", home+clientSuffix)
	if err := validateLiveHerdrSocketLengths(home); err == nil || err.Error() != want {
		t.Fatalf("104-byte client socket must be refused: got %v, want %q", err, want)
	}
}

func TestOperatorHerdrLiveGuard(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fake := filepath.Join(home, "fake")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nprintf '%s\\n' private-server\n"), 0700); err != nil {
		t.Fatal(err)
	}
	guard := liveHerdrGuard(t, home, fake)
	run := func(dir string, args ...string) ([]byte, error) {
		cmd := exec.CommandContext(activationTestContext(t), guard, args...)
		cmd.Env = []string{"HOME=" + dir, "PATH=/usr/bin:/bin", "HERDR_SOCKET_PATH=/must-not-cross"}
		return cmd.Output()
	}
	out, err := run(home, "--session", liveHerdrSession, "server")
	if err != nil || string(out) != "private-server\n" {
		t.Fatalf("private server control: %q %v", out, err)
	}
	for _, row := range []struct {
		name, home string
		args       []string
	}{
		{"wrong-home", filepath.Dir(home), []string{"--session", liveHerdrSession, "server"}},
		{"wrong-session", home, []string{"--session", "outside", "server"}},
		{"bare-verb", home, []string{"workspace", "create"}},
	} {
		t.Run(row.name, func(t *testing.T) {
			out, err := run(row.home, row.args...)
			var status *exec.ExitError
			if !errors.As(err, &status) || status.ExitCode() != 91 || len(out) != 0 {
				t.Fatalf("unsafe scope reached the fixture executable: %q %v", out, err)
			}
		})
	}
}
