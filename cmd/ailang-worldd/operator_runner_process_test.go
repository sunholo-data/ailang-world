package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
)

const operatorRunnerFixtureNonce = "WORLD_TEST_RUNNER_PROCESS_NONCE"

type operatorRunnerProcessConfig struct {
	Credentials, Home, Git, Worktree, Repo string
	Now                                    int64
	Manifest                               store.OperatorFinishReview
	Start                                  *store.EpisodeStart
	CAS                                    store.OperatorCAS
}

type operatorRunnerProcessCommand struct {
	Op       string
	Previous store.OperatorHeartbeat
	Step     store.OperatorStepKey
}

type operatorRunnerProcessReply struct {
	PID       int
	Result    string
	Error     string
	Heartbeat store.OperatorHeartbeat
	Step      store.OperatorStepKey
}

func TestOperatorRunnerFixtureProcess(t *testing.T) {
	nonce := os.Getenv(operatorRunnerFixtureNonce)
	if nonce == "" {
		t.Skip("only the runner lifetime test supplies the fixture pipe")
	}
	ctx := activationTestContext(t)
	reply := os.NewFile(3, "runner-fixture-reply")
	syscall.CloseOnExec(3)
	defer reply.Close()
	input, output := json.NewDecoder(os.Stdin), json.NewEncoder(reply)
	var cfg operatorRunnerProcessConfig
	if err := input.Decode(&cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Home != os.Getenv("HOME") || filepath.Dir(cfg.Credentials) != cfg.Home || cfg.Manifest.Store != cfg.Credentials {
		t.Fatal("runner fixture did not receive its private store and HOME")
	}
	db, err := store.OpenCredentialsReadOnly(runnerDB(cfg.Credentials))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	env := serviceEnv{operatorBudget: activationTestBudget, terminal: sessionEnv{now: func() int64 { return cfg.Now }}}
	config := runnerConfig{Credentials: cfg.Credentials, FinishRemotes: []string{cfg.Manifest.Remote.URL}}
	h := store.OperatorHeartbeat{Owner: store.OperatorOwner{Nonce: nonce}, Readiness: "both",
		Build: "fixture", Protocol: store.OperatorRunnerProtocol, SeenAt: cfg.Now}
	claim := func(cas store.OperatorCAS) error {
		return runnerWrite(cfg.Credentials, func(db *store.Credentials) error {
			return db.ClaimOperatorAction(ctx, cas, h.Owner, cfg.Now)
		})
	}
	var runner *os.File
	var episode *store.OperatorEpisodeLock
	defer func() {
		if episode != nil {
			_ = episode.Close()
		}
		if runner != nil {
			_ = runner.Close()
		}
	}()

	for {
		var req operatorRunnerProcessCommand
		if err := input.Decode(&req); errors.Is(err, io.EOF) {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		out := operatorRunnerProcessReply{PID: os.Getpid(), Result: "ok"}
		var err error
		switch req.Op {
		case "runner-lock":
			runner, err = runnerKernelLock(cfg.Credentials + ".operator-runner.lock")
		case "episode-lock":
			episode, err = store.OpenOperatorEpisodeLock(cfg.Credentials, cfg.Start.Episode)
		case "heartbeat":
			if runner == nil || episode == nil {
				t.Fatal("publish requires both fixture locks")
			}
			err = env.touchRunner(config, &h)
			out.Heartbeat = h
		case "stale-runner":
			err = liveRunner(ctx, db, req.Previous)
		case "claim-again":
			err = claim(req.Step.Action)
		case "commit", "observe":
			fd, verifyErr := episode.Verify(cfg.Credentials, cfg.Start.Episode)
			if verifyErr != nil {
				t.Fatal(verifyErr)
			}
			if err := liveRunner(ctx, db, h); err != nil {
				t.Fatal(err)
			}
			g, err := openOperatorFinishGit(operatorFinishAuth{Git: cfg.Git, Home: cfg.Home, Path: runnerSystemPath}, cfg.Worktree, cfg.Repo, fd)
			if err != nil {
				t.Fatal(err)
			}
			if req.Op == "commit" {
				if err := claim(cfg.CAS); err != nil {
					t.Fatal(err)
				}
			}
			row, err := db.OperatorAction(ctx, cfg.CAS.ID, cfg.Now)
			if err != nil {
				t.Fatal(err)
			}
			action, manifest, generation, err := finishManifestForRow(config, row)
			if err != nil || !reflect.DeepEqual(manifest, cfg.Manifest) {
				t.Fatalf("private runner action changed: %v", err)
			}
			prep, err := verifyOperatorFinishPrep(ctx, db, action, cfg.Now, operatorPreparationCAS(row), row.Owner)
			if err != nil {
				t.Fatal(err)
			}
			work := operatorFinishWork{prep: prep, generation: generation, manifest: manifest,
				report: daemon.EpisodeReport{Start: cfg.Start}, git: g, spool: cfg.Home,
				read: db, now: func() int64 { return cfg.Now }, budget: env.operatorContext}
			if req.Op == "commit" {
				contents, err := work.inputs(ctx)
				if err != nil {
					t.Fatal(err)
				}
				tree, err := g.planTree(ctx, work.spool, manifest.Commit, contents)
				if err != nil {
					t.Fatal(err)
				}
				out.Step = work.step("commit", tree)
				if err := work.reserve(out.Step); err != nil {
					t.Fatal(err)
				}
				if err := g.commit(ctx, work.spool, manifest.Commit, contents, tree, cfg.Start); err != nil {
					t.Fatal(err)
				}
			} else {
				// This is the actual finish recovery entry. The newer runner
				// observes the existing Git effect under the old durable key.
				if reconcileErr := work.reconcileCommit(req.Step); reconcileErr != nil {
					out.Result, out.Error = runnerProcessError(reconcileErr), reconcileErr.Error()
				}
			}
		default:
			t.Fatalf("unknown runner fixture command %q", req.Op)
		}
		if err != nil {
			out.Result, out.Error = runnerProcessError(err), err.Error()
		}
		if err := output.Encode(out); err != nil {
			t.Fatal(err)
		}
	}
}

func runnerProcessError(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, syscall.EWOULDBLOCK):
		return "lock-busy"
	case errors.Is(err, store.ErrOperatorRunner):
		return "stale-runner"
	case errors.Is(err, store.ErrOperatorConflict):
		return "action-conflict"
	default:
		return err.Error()
	}
}

type operatorRunnerFixtureProcess struct {
	replies *os.File
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	in      *json.Encoder
	out     *json.Decoder
	stderr  syncBuffer
	waited  bool
}

func spawnOperatorRunnerFixture(t *testing.T, cfg operatorRunnerProcessConfig, childHome, nonce string) *operatorRunnerFixtureProcess {
	t.Helper()
	p := &operatorRunnerFixtureProcess{}
	p.cmd = exec.CommandContext(activationTestContext(t), os.Args[0], "-test.run=^TestOperatorRunnerFixtureProcess$", "-test.count=1")
	p.cmd.Dir = childHome
	p.cmd.Env = []string{"HOME=" + childHome, "TMPDIR=" + childHome, "PATH=" + runnerSystemPath,
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GORACE=atexit_sleep_ms=0", operatorRunnerFixtureNonce + "=" + nonce}
	p.cmd.Stdout, p.cmd.Stderr = &p.stderr, &p.stderr
	var err error
	p.stdin, err = p.cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	replies, writer, err := os.Pipe()
	if err != nil {
		_ = p.stdin.Close()
		t.Fatal(err)
	}
	p.replies = replies
	p.cmd.ExtraFiles = []*os.File{writer}
	if err := p.cmd.Start(); err != nil {
		_ = p.stdin.Close()
		_ = replies.Close()
		_ = writer.Close()
		t.Fatal(err)
	}
	_ = writer.Close()
	t.Cleanup(func() {
		if !p.waited {
			_ = p.cmd.Process.Kill()
			_ = p.wait()
		}
	})
	p.in, p.out = json.NewEncoder(p.stdin), json.NewDecoder(replies)
	if err := p.in.Encode(cfg); err != nil {
		t.Fatal(err)
	}
	return p
}

func (p *operatorRunnerFixtureProcess) wait() error {
	_ = p.stdin.Close()
	p.waited = true
	err := p.cmd.Wait()
	_ = p.replies.Close()
	return err
}

func (p *operatorRunnerFixtureProcess) ask(t *testing.T, req operatorRunnerProcessCommand, want string) operatorRunnerProcessReply {
	t.Helper()
	if err := p.in.Encode(req); err != nil {
		t.Fatal(err)
	}
	var out operatorRunnerProcessReply
	if err := p.out.Decode(&out); err != nil {
		_ = p.cmd.Process.Kill()
		_ = p.wait()
		t.Fatalf("%s: child %d did not reply: %v, stderr %s", req.Op, p.cmd.Process.Pid, err, p.stderr.String())
	}
	if out.PID != p.cmd.Process.Pid || out.Result != want {
		t.Fatalf("%s: expected pid %d and %s, got %+v", req.Op, p.cmd.Process.Pid, want, out)
	}
	return out
}

func TestOperatorRunnerProcessHandoff(t *testing.T) {
	for _, name := range []string{"wrong-private-store", "wrong-private-home", "wrong-manifest-store"} {
		t.Run(name, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			other, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			credentials, spare := filepath.Join(root, "credentials.db"), filepath.Join(other, "credentials.db")
			for _, path := range []string{credentials, spare} {
				db, err := store.OpenCredentials(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
			}
			cfg := operatorRunnerProcessConfig{Credentials: credentials, Home: root, Manifest: store.OperatorFinishReview{Store: credentials}}
			childHome := root
			switch name {
			case "wrong-private-store":
				cfg.Credentials, cfg.Manifest.Store = spare, spare
			case "wrong-private-home":
				childHome = other
			case "wrong-manifest-store":
				cfg.Manifest.Store = spare
			}
			before := finishRecordFixtureFiles(t, credentials, spare)
			p := spawnOperatorRunnerFixture(t, cfg, childHome, "fixture-refusal")
			var exit *exec.ExitError
			err = p.wait()
			if !errors.As(err, &exit) || exit.ExitCode() != 1 ||
				!strings.Contains(p.stderr.String(), "runner fixture did not receive its private store and HOME") ||
				finishRecordFixtureFiles(t, credentials, spare) != before {
				t.Fatalf("%s escaped fixture refusal or changed evidence: %v %s", strings.ReplaceAll(name, "-", " "), err, p.stderr.String())
			}
		})
	}
	for _, name := range []string{"after-exit", "after-kill"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			f, work, now := operatorLocalFinishFixture(t, func(m *store.OperatorFinishReview) { m.Checks = nil }, true)
			repo := filepath.Join(f.root, "repo")
			bare := filepath.Join(f.root, "remote.git")
			f.gitOutput("clone", "-q", "--local", "--bare", "--", repo, bare)
			world, err := store.Open(f.db)
			if err != nil {
				t.Fatal(err)
			}
			if err := world.Close(); err != nil {
				t.Fatal(err)
			}
			// The signed store has canonical path identity; TempDir may be under /var on macOS.
			home, err := filepath.EvalSymlinks(f.root)
			if err != nil {
				t.Fatal(err)
			}
			cfg := operatorRunnerProcessConfig{Credentials: work.manifest.Store, Home: home, Git: f.git,
				Worktree: f.wt, Repo: repo, Manifest: work.manifest, CAS: operatorPreparationCAS(work.prep.row), Start: f.rep.Start, Now: *now}
			first := spawnOperatorRunnerFixture(t, cfg, home, "fixture-first")
			cfg.Now += 11 // old heartbeat is stale while the first process remains alive.
			second := spawnOperatorRunnerFixture(t, cfg, home, "fixture-second")
			if first.cmd.Process.Pid == second.cmd.Process.Pid ||
				first.cmd.Process.Pid == os.Getpid() || second.cmd.Process.Pid == os.Getpid() {
				t.Fatal("the test did not start two distinct runner processes")
			}
			ask := func(p *operatorRunnerFixtureProcess, op, want string) operatorRunnerProcessReply {
				t.Helper()
				return p.ask(t, operatorRunnerProcessCommand{Op: op}, want)
			}
			ask(first, "runner-lock", "ok")
			ask(first, "episode-lock", "ok")
			old := ask(first, "heartbeat", "ok").Heartbeat
			ctx := activationTestContext(t)
			refs := func() string {
				return f.gitOutput("--git-dir="+bare, "for-each-ref", "--format=%(refname) %(objectname)")
			}
			remoteBefore := refs()
			if remoteBefore == "" || old.Available(old.Build, "finish", cfg.Now) {
				t.Fatal("need a live process with a stale heartbeat and populated remote")
			}
			tree := work.git
			gitState := func(t *testing.T) string {
				t.Helper()
				if _, err := os.Lstat(filepath.Join(f.root, "gh-call-log")); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("unexpected gh effect: %v", err)
				}
				stat := finishRecordFixtureFiles(t, f.db, filepath.Join(tree.dir, ".git"),
					filepath.Join(tree.admin, "HEAD"), filepath.Join(tree.admin, "index"), filepath.Join(tree.admin, "gitdir"),
					filepath.Join(tree.admin, "commondir"), filepath.Join(tree.admin, "logs", "HEAD"),
					filepath.Join(tree.common, "config"), filepath.Join(tree.common, "refs", "heads", f.rep.Start.Branch))
				return fmt.Sprintf("%x/%s/%s/%d/%d/%d", stat, f.gitOutput("-C", f.wt, "rev-parse", "HEAD"), refs(),
					f.checks, f.outcomes, len(f.seam.calls))
			}
			allState := func(t *testing.T) string {
				t.Helper()
				return fmt.Sprintf("%s/%x", gitState(t), finishRecordFixtureFiles(t, cfg.Credentials))
			}
			if !t.Run("stale-claim-window", func(t *testing.T) {
				before := allState(t)
				err := runnerWrite(cfg.Credentials, func(db *store.Credentials) error {
					return db.ClaimOperatorAction(ctx, cfg.CAS, old.Owner, old.SeenAt+10)
				})
				if !errors.Is(err, store.ErrOperatorRunner) || allState(t) != before {
					t.Fatalf("stale claim did not refuse with unchanged evidence: %v", err)
				}
			}) {
				return
			}
			key := ask(first, "commit", "ok").Step // same confirmed action and owner at the fresh clock
			before := allState(t)
			ask(second, "runner-lock", "lock-busy")
			ask(second, "episode-lock", "lock-busy")
			if allState(t) != before {
				t.Fatal("contender changed the claimed reservation or external effects while first runner lived")
			}
			if name == "after-kill" {
				if err := first.cmd.Process.Kill(); err != nil {
					t.Fatal(err)
				}
				var exited *exec.ExitError
				if err := first.wait(); !errors.As(err, &exited) || exited.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
					t.Fatalf("first process was not killed mid-hold: %v", err)
				}
			} else if err := first.wait(); err != nil {
				t.Fatalf("first process did not exit after closing its control pipe: %v", err)
			}
			step, err := work.read.OperatorStep(ctx, key)
			if err != nil || step.Phase != "reserved" || step.Version != 1 || len(step.Receipt) != 0 ||
				step.Owner != old.Owner.Nonce || allState(t) != before {
				t.Fatalf("process exit lost or observed the first reservation: %+v %v", step, err)
			}
			ask(second, "runner-lock", "ok")
			ask(second, "episode-lock", "ok")
			current := ask(second, "heartbeat", "ok").Heartbeat
			if current.Owner.Generation != old.Owner.Generation+1 || current.Owner.Nonce == old.Owner.Nonce ||
				!current.Available(current.Build, "finish", cfg.Now) {
				t.Fatalf("successor did not replace the lease: old=%+v current=%+v", old, current)
			}
			before = allState(t)
			if !t.Run("same-generation-other-nonce", func(t *testing.T) {
				different := current
				different.Owner.Nonce = old.Owner.Nonce
				second.ask(t, operatorRunnerProcessCommand{Op: "stale-runner", Previous: current}, "ok")
				second.ask(t, operatorRunnerProcessCommand{Op: "stale-runner", Previous: different}, "stale-runner")
				if allState(t) != before {
					t.Fatal("nonce-only liveness refusal changed evidence")
				}
			}) {
				return
			}
			// S11m (judge-470 j-liveRunner-nonce-only): PutOperatorHeartbeat with generation zero
			// supersedes any owner, the same nonce included, so the generation is checked on its own.
			if !t.Run("same-nonce-other-generation", func(t *testing.T) {
				superseded := current
				superseded.Owner.Generation = old.Owner.Generation
				second.ask(t, operatorRunnerProcessCommand{Op: "stale-runner", Previous: superseded}, "stale-runner")
				if allState(t) != before {
					t.Fatal("generation-only liveness refusal changed evidence")
				}
			}) {
				return
			}
			second.ask(t, operatorRunnerProcessCommand{Op: "stale-runner", Previous: old}, "stale-runner")
			second.ask(t, operatorRunnerProcessCommand{Op: "claim-again", Step: key}, "action-conflict")
			if allState(t) != before {
				t.Fatal("stale heartbeat or duplicate claim changed the action")
			}
			effects := gitState(t)
			second.ask(t, operatorRunnerProcessCommand{Op: "observe", Step: key}, "ok")
			row, err := work.read.OperatorAction(ctx, key.Action.ID, cfg.Now)
			j, journalErr := work.read.ReadOperatorFinishJournal(ctx, key.Action)
			head := strings.TrimSpace(f.gitOutput("-C", f.wt, "rev-parse", "HEAD"))
			if err != nil || journalErr != nil || row.Generation != cfg.CAS.Generation+1 || row.Owner != old.Owner.Nonce ||
				row.State != "claimed" || j.CommitPhase != "observed" || j.CommitKey.Version != 2 || j.CommitKey.Owner != old.Owner.Nonce ||
				j.Commit.State != store.OperatorLocalCommitDone || j.Commit.SHA != head || gitState(t) != effects ||
				strings.TrimSpace(f.gitOutput("-C", f.wt, "rev-list", "--count", f.before+"..HEAD")) != "1" || refs() != remoteBefore {
				t.Fatalf("recovery duplicated or lost the exact commit: state=%s owner=%s generation=%d phase=%s version=%d sha=%s Head=%s %v %v",
					row.State, row.Owner, row.Generation, j.CommitPhase, j.CommitKey.Version, j.Commit.SHA, head, err, journalErr)
			}
			before = allState(t)
			second.ask(t, operatorRunnerProcessCommand{Op: "observe", Step: key}, "action-conflict")
			if allState(t) != before {
				t.Fatal("duplicate observation changed the one receipt or Git effect")
			}
			if err := second.wait(); err != nil {
				t.Fatalf("second process did not exit: %v", err)
			}
		})
	}
}
