package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/ptytest"
	"github.com/sunholo-data/ailang-world/host/store"
)

func herdrSocketMarker(t *testing.T, c runnerConfig) {
	t.Helper()
	dir := filepath.Join(c.Home, ".config", "herdr", "sessions", c.Herdr.Session)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	pwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir) // Keep sockaddr_un within its length limit. No process connects.
	sock, err := net.ListenUnix("unix", &net.UnixAddr{Name: "herdr.sock", Net: "unix"})
	t.Chdir(pwd)
	if err != nil {
		t.Fatal(err)
	}
	sock.SetUnlinkOnClose(false)
	t.Cleanup(func() { _ = sock.Close() })
}

const herdrWindowAgent = `#!/bin/sh
set -eu
[ -t 0 ] && [ -t 1 ] && [ -t 2 ]
[ "$CODEX_HOME" = "$HOME/.ailang-world/hosts/codex" ]
[ -n "$WORLD_SESSION" ]
if /usr/bin/env | /usr/bin/grep '^HERDR_' >/dev/null; then exit 91; fi
printf '%s\n' tty-confined >>"$HOME/agent-ran"
`

func prepareHerdrWindow(t *testing.T) (*operatorLaunchRig, operatorLaunchJob) {
	t.Helper()
	r, c, h, runner := operatorActivationFixtureWithAgent(t, herdrWindowAgent)
	c.Herdr = fakeOperatorHerdr(t, c.Home)
	herdrSocketMarker(t, c)
	f, job := prepareHerdrFixture(t, r, c, h, runner)
	seedStartFixtureFile(t, filepath.Join(c.Home, "run-mode"), []byte("lost"))
	seedStartFixtureFile(t, filepath.Join(c.Home, "herdr-store"), []byte(c.Credentials))
	if err := launchHerdrFixture(t, f, job); !errors.Is(err, errOperatorHerdrUncertain) {
		t.Fatalf("lost response with no receipt: %v", err)
	}
	if got := string(readStartFixtureFile(t, filepath.Join(c.Home, "run-observed"))); got != "lost\n" {
		t.Fatalf("fake did not enter the lost reply arm: %q", got)
	}
	return f, job
}

func prepareHerdrFixture(t *testing.T, r *worktreeStartRig, c runnerConfig, h store.OperatorHeartbeat, runner *os.File) (*operatorLaunchRig, operatorLaunchJob) {
	t.Helper()
	ctx := activationTestContext(t)
	f := &operatorLaunchRig{worktreeStartRig: r, c: c, h: h, runner: runner, ctx: ctx, now: r.src.clock()}
	r.src.clock = func() int64 { return f.now }
	r.env.terminal.now = r.src.clock
	t.Setenv("HOME", c.Home)
	f.c.ToolDirs = append([]string{r.bin}, c.ToolDirs...)
	if rc := runHosts([]string{"init", "--addr", "http://" + c.Address}, io.Discard, io.Discard); rc != exitOK {
		t.Fatalf("fixture hosts init: %d", rc)
	}
	raw, err := json.Marshal(f.c)
	if err != nil {
		t.Fatal(err)
	}
	paths := r.env.runnerPaths()
	if err := r.env.atomic(paths.Record, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := r.env.atomic(paths.Plist, []byte(runnerPlist(paths, f.c, raw)), 0600); err != nil {
		t.Fatal(err)
	}
	herdr := r.env.herdrReview(ctx, f.c, "ready")
	if herdr.Block != "" || herdr.Destination != f.c.Herdr.destination() {
		t.Fatalf("installed fake did not pass preflight: %+v", herdr)
	}
	f.db, err = store.OpenCredentialsReadOnly(c.Credentials)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.db.Close() })

	// Recreate the fixture's inert request with the real signer before claim.
	r.exec(t, "DELETE FROM operator_action_steps; DELETE FROM operator_actions")
	r.action.Options.Headless = false
	r.action.Argv = approval.OperatorArgv("start", r.action.Episode, r.action.Options)
	r.action.Resolution = append(r.action.Resolution,
		approval.OperatorResolved{Name: "launch_destination", Value: herdr.Destination},
		approval.OperatorResolved{Name: "launch_herdr_config", Value: herdr.Binding})
	slices.SortFunc(r.action.Resolution, func(l, r approval.OperatorResolved) int { return strings.Compare(l.Name, r.Name) })
	if err := runnerWrite(c.Credentials, func(db *store.Credentials) error {
		request := store.OperatorRequest{Action: r.action, OperationID: strings.Repeat("2", 32),
			Challenge: [32]byte{51}, CreatedAt: f.now, ExpiresAt: f.now + 600}
		row, err := db.RequestOperatorAction(ctx, request, f.now)
		if err != nil {
			return err
		}
		cas := operatorPreparationCAS(row)
		message, err := approval.OperatorActionMessage(cas.Digest, request.Challenge, row.ExpiresAt)
		if err != nil {
			return err
		}
		artifact := approvaltest.NewSigner(51).Sign(approval.OperatorActionNamespace, message)
		proof, err := authority.JudgeOperatorAction(ctx, db, authority.OperatorJudgeInput{
			Action: r.action, Digest: cas.Digest, BytesDigest: cas.Digest, Challenge: request.Challenge,
			CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt, Now: f.now,
		}, artifact)
		if err != nil {
			return err
		}
		_, err = db.ConfirmOperatorAction(ctx, cas, artifact, proof, f.now)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := r.env.prepareOperatorStart(ctx, f.c, h.Owner, h.Build, r.src, nil, runner, store.OpenOperatorEpisodeLock); err != nil {
		t.Fatal(err)
	}
	f.readPrepared(t)
	health := r.env.client.Transport
	r.env.client.Transport = serviceTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path != "/v1/session/self" {
			return health.RoundTrip(req)
		}
		if req.URL.Host != c.Address || req.Header.Get("Authorization") != "Bearer "+f.token {
			t.Error("worker lost its exact live credential binding")
			return nil, errors.New("wrong credential")
		}
		data, _ := json.Marshal(f.self)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
	})
	row, err := f.db.OperatorAction(ctx, r.action.ID, f.now)
	if err != nil {
		t.Fatal(err)
	}
	return f, operatorLaunchJob{config: f.c, row: row}
}

func launchHerdrFixture(t *testing.T, f *operatorLaunchRig, job operatorLaunchJob) error {
	t.Helper()
	pending, err := f.db.ReadOperatorStartRecovery(f.ctx, job.row.ID)
	if err != nil {
		t.Fatal(err)
	}
	ep, err := store.OpenOperatorEpisodeLock(f.c.Credentials, job.row.Episode)
	if err != nil {
		t.Fatal(err)
	}
	defer ep.Close()
	return f.env.launchPreparedOperatorStart(f.ctx, f.c, f.h, f.src, nil, f.runner, io.Discard, f.db, job.row, pending, ep)
}

func TestOperatorHerdrWindow(t *testing.T) {
	f, job := prepareHerdrWindow(t)
	c, id, e := job.config, job.row.ID, f.env
	path := e.herdrTicket(id)
	ticket := readStartFixtureFile(t, path)
	call := c.Herdr.command(c)
	observations := func(t *testing.T) [4]any {
		log := string(readStartFixtureFile(t, filepath.Join(c.Home, "herdr.calls")))
		var effects []string
		for _, line := range strings.Split(strings.TrimSpace(log), "\n") {
			if !strings.HasSuffix(line, " api snapshot") {
				effects = append(effects, line)
			}
		}
		return [4]any{activationEvidence(t, f.worktreeStartRig), effects, serviceFileHash(path), serviceFileHash(filepath.Join(c.Home, "run-token"))}
	}
	unchanged := func(t *testing.T, before [4]any) {
		t.Helper()
		if !reflect.DeepEqual(before, observations(t)) {
			t.Fatal("refusal changed git, action/credential/receipt state, effect log, ticket, or pane metadata")
		}
	}
	t.Run("lost-reply-no-receipt", func(t *testing.T) {
		before := observations(t)
		if len(before[1].([]string)) != 2 {
			t.Fatalf("want exactly one metadata write and one pane run: %v", before[1])
		}
		if s := f.receipt(t); s.Phase != "reserved" || s.Key.Version != 1 {
			t.Fatalf("missing receipt must stay fenced: %+v", s)
		}
		replay := func(*store.Credentials, store.OperatorActionRow, store.OperatorStartRecovery, *store.OperatorEpisodeLock) error {
			t.Fatal("runner tried to redispatch a reserved hand-off")
			return nil
		}
		err := e.recoverOwnedStart(f.ctx, f.db, c, f.h, f.src, job.row, nil, []operatorPreparedLaunch{replay})
		var need operatorRecoveryNeeded
		if !errors.As(err, &need) || !strings.Contains(need.command, "launch-status "+id) {
			t.Fatalf("lost reply recovery: %v", err)
		}
		unchanged(t, before)
	})
	snapshot := filepath.Join(c.Home, "snapshot")
	for _, row := range []struct{ name, capture string }{
		{"restart", "restart.json"}, {"missing-pane", "empty.json"},
		{"missing-metadata", "metadata.json"},
	} {
		t.Run(row.name, func(t *testing.T) {
			raw := herdrCapture(t, row.capture)
			if row.name == "missing-metadata" {
				raw = bytes.Replace(raw, []byte(`{"run":"abc123"}`), []byte("null"), 1)
			}
			seedStartFixtureFile(t, snapshot, raw)
			t.Cleanup(func() { _ = os.Remove(snapshot) })
			before := observations(t)
			if err := observeOperatorHerdr(f.ctx, job, call); !errors.Is(err, errOperatorHerdrUncertain) {
				t.Fatalf("replacement/absent pane was trusted: %v", err)
			}
			unchanged(t, before)
		})
	}
	t.Run("socket-down", func(t *testing.T) {
		flag := filepath.Join(c.Home, "snapshot-fail")
		seedStartFixtureFile(t, flag, []byte("down"))
		t.Cleanup(func() { _ = os.Remove(flag) })
		before := observations(t)
		if err := observeOperatorHerdr(f.ctx, job, call); !errors.Is(err, errOperatorHerdrUncertain) {
			t.Fatalf("unavailable snapshot: %v", err)
		}
		unchanged(t, before)
	})
	master, tty, err := ptytest.Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { master.Close(); tty.Close() })
	build := c.Executables[e.paths.Binary]
	worker := func() error { return e.executeHerdrWorker(f.ctx, id, io.Discard, build, c.Herdr.Pane, tty) }
	t.Run("foreign-ticket", func(t *testing.T) {
		seedStartFixtureFile(t, path, make([]byte, 32))
		t.Cleanup(func() { seedStartFixtureFile(t, path, ticket) })
		before := observations(t)
		log := filepath.Join(c.Home, "herdr.calls")
		calls := serviceFileHash(log)
		if err := worker(); !errors.Is(err, store.ErrOperatorConflict) || serviceFileHash(log) != calls {
			t.Fatalf("foreign grant or adapter reached: %v", err)
		}
		unchanged(t, before)
	})
	t.Run("stale-ticket", func(t *testing.T) {
		now := f.now
		f.now = job.row.ExpiresAt
		t.Cleanup(func() { f.now = now })
		before := observations(t)
		if err := worker(); !errors.Is(err, store.ErrOperatorExpired) {
			t.Fatalf("expiry boundary: %v", err)
		}
		unchanged(t, before)
	})
	t.Run("lost-reply-exact-receipt", func(t *testing.T) {
		t.Setenv("HERDR_SOCKET_PATH", filepath.Join(c.Home, "cannot-use-agent-socket"))
		if err := worker(); err != nil {
			t.Fatal(err)
		}
		s := f.receipt(t)
		if s.Receipt.Status != "stopped" || s.Receipt.PID <= 0 || s.Receipt.Birth == "" ||
			string(readStartFixtureFile(t, filepath.Join(c.Home, "agent-ran"))) != "tty-confined\n" {
			t.Fatalf("confined TTY child did not produce its exact receipt: %+v", s)
		}
		before := observations(t)
		if err := observeOperatorHerdr(f.ctx, job, call); err != nil {
			t.Fatalf("committed exact receipt could not be adopted after reply loss: %v", err)
		}
		if err := worker(); !errors.Is(err, store.ErrOperatorConflict) {
			t.Fatalf("replayed grant: %v", err)
		}
		for _, row := range []struct{ name, old, new string }{
			{"other-terminal", c.Herdr.Terminal, "term_661a55b0ebf9e1"},
			{"missing-tokens", `{"run":"abc123"}`, "null"},
		} {
			t.Run(row.name, func(t *testing.T) {
				raw := strings.Replace(string(herdrCapture(t, "metadata.json")), row.old, row.new, 1)
				seedStartFixtureFile(t, snapshot, []byte(strings.ReplaceAll(raw, "abc123", id)))
				t.Cleanup(func() { _ = os.Remove(snapshot) })
				if err := observeOperatorHerdr(f.ctx, job, call); !errors.Is(err, errOperatorHerdrUncertain) {
					t.Fatalf("exact World receipt with stale pane metadata: %v", err)
				}
				unchanged(t, before)
			})
		}
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("consumed ticket retained: %v", err)
		}
		unchanged(t, before)
	})
}

func TestOperatorHerdrTerminalFence(t *testing.T) {
	if os.Getenv("WORLD_HERDR_NO_TTY_FIXTURE") == "1" {
		var out bytes.Buffer
		if rc := (serviceEnv{}).runOperatorHerdrWorker([]string{herdrAction}, &out, "fixture", "w1:p1"); rc != exitUsage ||
			!strings.Contains(out.String(), "controlling TTY is required") {
			t.Fatalf("tty-free worker: %d %q", rc, &out)
		}
		return
	}
	cmd := exec.CommandContext(activationTestContext(t), os.Args[0], "-test.run=^TestOperatorHerdrTerminalFence$")
	cmd.Env = []string{"HOME=" + t.TempDir(), "WORLD_HERDR_NO_TTY_FIXTURE=1"}
	ptytest.WithoutControllingTerminal(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("tty-free real child: %s %v", out, err)
	}
}
