package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

type cleanupFenceFixture struct {
	c                                      runnerConfig
	h                                      store.OperatorHeartbeat
	src                                    operatorStartSource
	db                                     *store.Credentials
	ctx                                    context.Context
	row                                    store.OperatorActionRow
	start                                  store.EpisodeStart
	key                                    store.OperatorStepKey
	receipt                                store.OperatorFinishRecordReceipt
	wt, admin, base, sha, ref, bare, ghLog string
	git                                    func(...string) string
}

func newCleanupFenceFixture(t *testing.T) *cleanupFenceFixture {
	t.Helper()
	ctx := activationTestContext(t)
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	gitBin, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	repo, tools, workspace := filepath.Join(home, "repo"), filepath.Join(home, "bin"), filepath.Join(home, "ws")
	for _, path := range []string{tools, workspace} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	creds, worldPath := filepath.Join(home, "credentials.db"), filepath.Join(home, "world.db")
	_, err = store.UpgradeCredentials(creds)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.OpenCredentials(creds)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	world, err := store.Open(worldPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { world.Close() })
	const episode, branch, now = "cleanup-fences", "finish/fixture", int64(1011)
	f := &cleanupFenceFixture{
		c:   runnerConfig{Home: home, UID: os.Getuid(), Credentials: creds, World: worldPath, ToolDirs: []string{tools}, FinishRemotes: []string{fixtureFinishRemote}, Executables: map[string]string{}},
		src: operatorStartSource{workspace: workspace, clock: func() int64 { return now }},
		db:  db, ctx: ctx, wt: filepath.Join(workspace, episode), bare: filepath.Join(home, "remote.git"),
		ref: "refs/heads/" + branch, ghLog: filepath.Join(home, "gh.log"),
	}
	writeFinishTestTool(t, &f.c, tools, "gh", "printf '%s\\n' \"$*\" >> "+shellQuote(f.ghLog)+"; exit 96\n")
	writeFinishTestTool(t, &f.c, tools, "git", "exec "+shellQuote(gitBin)+" \"$@\"\n")
	f.git = func(args ...string) string {
		t.Helper()
		out, err := worktree.RunIsolated(ctx, gitBin, args, []string{"HOME=" + home, "PATH=" + runnerSystemPath, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out)
	}
	f.git("-c", "init.defaultBranch=main", "init", "-q", repo)
	f.git("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-q", "--allow-empty", "-m", "base")
	f.base = f.git("-C", repo, "rev-parse", "HEAD")
	f.git("-C", repo, "remote", "add", "origin", fixtureFinishRemote)
	f.git("-C", repo, "worktree", "add", "-q", "-b", branch, f.wt, f.base)
	f.git("-C", f.wt, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-q", "--allow-empty", "-m", "finish")
	f.sha = f.git("-C", f.wt, "rev-parse", "HEAD")
	f.admin = f.git("-C", f.wt, "rev-parse", "--absolute-git-dir")
	f.git("clone", "-q", "--local", "--bare", "--", repo, f.bare)
	f.start = store.EpisodeStart{Schema: "world/episode-start/v1", Episode: episode, Repo: repo, Branch: branch,
		Preset: store.StartPreset{Name: "fixture", SHA256: strings.Repeat("a", 64)}, Remote: store.StartRemote{Name: "origin", URL: fixtureFinishRemote}, Base: store.StartBase{Branch: "main", SHA: f.base}}
	initial := store.SessionRow{CredentialID: finishSHA([]byte("initial fixture credential")), EpisodeID: episode, GrantsJSON: "[]", CreatedAt: now, ExpiresAt: now + 300}
	if err := db.MintSessionWithStart(ctx, initial, &f.start); err != nil {
		t.Fatal(err)
	}
	config := readStartFixtureFile(t, filepath.Join(repo, ".git", "config"))
	manifest := store.OperatorFinishReview{Store: creds, Episode: episode, Preset: f.start.Preset.Name, Worktree: f.wt, Base: f.start.Base, Remote: f.start.Remote,
		Commit: store.OperatorLocalCommit{Snapshot: store.OperatorFinishTree{Head: f.base, Branch: f.ref, Config: finishSHA(config)}}}
	a, err := manifest.Action(1, false)
	if err != nil {
		t.Fatal(err)
	}
	a.ID = fixtureActionID
	f.row, f.h = claimCleanupFenceAction(t, ctx, db, a, now)
	cas := operatorPreparationCAS(f.row)
	commit := store.OperatorStepKey{Action: cas, Owner: f.row.Owner, Kind: "commit", Identity: a.ID + ":commit", Version: 1}
	if err := db.ReserveOperatorStep(ctx, commit, now); err != nil {
		t.Fatal(err)
	}
	if err := db.ObserveOperatorStep(ctx, commit, recordFixtureJSON(t, store.OperatorFinishLocalCommit{State: store.OperatorLocalCommitDone, SHA: f.sha})); err != nil {
		t.Fatal(err)
	}
	body, title := "Fixture body", "Fixture finish"
	scope := broker.FinishApprovalScope{Repository: "fixture/approved", Remote: fixtureFinishRemote, Head: branch, SHA: f.sha, Base: f.start.Base.Branch,
		TitleSHA256: finishSHA([]byte(title)), BodySHA256: finishSHA([]byte(body)), Draft: true, ExpiresAt: now + 900}
	scopeText := broker.FormatFinishApprovalScope(scope)
	_, raw, err := finishVerbRequest(surfaceFinish{ep: episode, sha: f.sha, argv: operatorFinishVerbArgv(episode, a.Options), scope: scope, scopeText: scopeText,
		title: title, body: body, committer: "Fixture <fixture@invalid>"})
	if err != nil {
		t.Fatal(err)
	}
	const cardID = "vr-0000000000000001"
	card := store.OperatorFinishCard{Request: cardID, SHA: f.sha, Bytes: raw, Digest: finishSHA(raw), Challenge: strings.Repeat("b", 64),
		CreatedAt: now, ExpiresAt: now + int64(approval.VerbRequestLifetime/time.Second)}
	if err := db.LinkOperatorFinishCard(ctx, cas, f.row.Owner, card, now); err != nil {
		t.Fatal(err)
	}
	f.row, err = db.OperatorAction(ctx, a.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	cas = operatorPreparationCAS(f.row)
	decision := hashref.SumSHA256([]byte("fixture decision identity")).String()
	identity := cardID + "@" + decision
	pushed := store.OperatorFinishPushed{State: "pushed", Remote: fixtureFinishRemote, Ref: f.ref, SHA: f.sha}
	pr := store.OperatorFinishPR{ID: "fixture-pr", Number: 7, URL: "https://github.com/fixture/approved/pull/7", State: "OPEN", Draft: true}
	// The cleanup seam begins after read-back. Inject its typed historical push
	// and PR receipts, then create the exact immutable World record and heads.
	f.exec(t, `INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at,receipt)
		VALUES ('push',?,?,'observed',3,?,?,?), ('pull-request',?,?,'observed',3,?,?,?)`,
		identity, a.ID, f.row.Owner, now, recordFixtureJSON(t, pushed), identity, a.ID, f.row.Owner, now, recordFixtureJSON(t, pr))
	record := daemon.EpisodeFinish{Episode: episode, Branch: branch, Base: f.base, Commit: f.sha, Remote: fixtureFinishRemote, Approval: decision, Scope: scopeText, Outcome: "done",
		PR: daemon.FinishPR{URL: pr.URL, Number: pr.Number, Draft: pr.Draft}}
	payload := recordFixtureJSON(t, record)
	obj := store.Object{Hash: hashref.SumSHA256(payload), InterfaceHash: hashref.SumSHA256([]byte(daemon.EpisodeFinishV1)),
		SemanticID: daemon.EpisodeFinishV1, Provenance: "operator:episode-finish", Payload: payload}
	if err := world.CommitFinishRecord(ctx, "world/episode-finish/"+episode, "world/episode-finish-used/"+strings.TrimPrefix(decision, "sha256:"), hashref.HashRef{}, obj, false); err != nil {
		t.Fatal(err)
	}
	if err := world.Close(); err != nil {
		t.Fatal(err)
	}
	f.key = store.OperatorStepKey{Action: cas, Owner: f.row.Owner, Kind: "record", Identity: identity}
	f.receipt = store.OperatorFinishRecordReceipt{Dispatch: store.OperatorFinishDispatch{Action: a.ID, Decision: decision, Scope: scopeText, Push: pushed, PR: pr}}
	if err := db.AdvanceOperatorFinishRecord(ctx, f.key, f.receipt, nil, now); err != nil {
		t.Fatal(err)
	}
	before := recordFixtureJSON(t, f.receipt)
	f.receipt.Ref = obj.Hash.String()
	if err := db.AdvanceOperatorFinishRecord(ctx, f.key, f.receipt, before, now); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	f.db, err = store.OpenCredentialsReadOnly(creds)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.db.Close() })
	return f
}

func claimCleanupFenceAction(t *testing.T, ctx context.Context, db *store.Credentials, a approval.OperatorAction, now int64) (store.OperatorActionRow, store.OperatorHeartbeat) {
	t.Helper()
	signer := approvaltest.NewSigner(55)
	if err := db.EnrolApprover(ctx, store.ApproverRow{Name: "cleanup", Format: "ssh", PublicKey: signer.PublicKey().Blob, EnrolledAt: now - 20}); err != nil {
		t.Fatal(err)
	}
	req := store.OperatorRequest{Action: a, OperationID: strings.Repeat("2", 32), Challenge: sha256.Sum256([]byte(t.Name())), CreatedAt: now - 11, ExpiresAt: now + 589}
	row, err := db.RequestOperatorAction(ctx, req, req.CreatedAt)
	if err != nil {
		t.Fatal(err)
	}
	cas := operatorPreparationCAS(row)
	message, err := approval.OperatorActionMessage(cas.Digest, req.Challenge, req.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	artifact := signer.Sign(approval.OperatorActionNamespace, message)
	proof, err := authority.JudgeOperatorAction(ctx, db, authority.OperatorJudgeInput{Action: a, Digest: cas.Digest, BytesDigest: sha256.Sum256(row.Action),
		Challenge: req.Challenge, CreatedAt: req.CreatedAt, ExpiresAt: req.ExpiresAt, Now: now - 1}, artifact)
	if err != nil {
		t.Fatal(err)
	}
	row, err = db.ConfirmOperatorAction(ctx, cas, artifact, proof, now-1)
	if err != nil {
		t.Fatal(err)
	}
	h := store.OperatorHeartbeat{Owner: store.OperatorOwner{Nonce: "cleanup-runner"}, Protocol: store.OperatorRunnerProtocol, Build: "fixture", Readiness: "both", SeenAt: now}
	h.Owner.Generation, err = db.PutOperatorHeartbeat(ctx, h)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.ClaimOperatorAction(ctx, operatorPreparationCAS(row), h.Owner, now); err != nil {
		t.Fatal(err)
	}
	row, err = db.OperatorAction(ctx, row.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	return row, h
}

func (f *cleanupFenceFixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	db, err := sql.Open("sqlite", runnerDB(f.c.Credentials))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(f.ctx, query, args...); err != nil {
		t.Fatal(err)
	}
}

func (f *cleanupFenceFixture) turn(ctx context.Context) error {
	return (serviceEnv{}).cleanupFinish(ctx, f.c, f.h, f.src)
}

func (f *cleanupFenceFixture) snapshot(t *testing.T) [5]string {
	t.Helper()
	row, err := f.db.OperatorAction(f.ctx, f.row.ID, f.src.clock())
	if err != nil {
		t.Fatal(err)
	}
	j, err := f.db.ReadOperatorFinishJournal(f.ctx, operatorPreparationCAS(row))
	if err != nil {
		t.Fatal(err)
	}
	common := filepath.Join(f.start.Repo, ".git")
	refSnapshot := func(dir string) string {
		return string(recordFixtureJSON(t, provisionFiles(t, filepath.Join(dir, "refs")))) +
			serviceFileHash(filepath.Join(dir, "HEAD")) + serviceFileHash(filepath.Join(dir, "packed-refs"))
	}
	return [5]string{
		fmt.Sprintf("%x", finishRecordFixtureFiles(t, f.c.World, f.c.Credentials, filepath.Join(f.wt, ".git"),
			filepath.Join(f.admin, "HEAD"), filepath.Join(f.admin, "index"), filepath.Join(f.admin, "gitdir"), filepath.Join(f.admin, "commondir"),
			filepath.Join(f.start.Repo, ".git", "config"))),
		serviceFileHash(f.ghLog), j.RemoteStatus(row.V3ID, j.PR.Href("fixture/approved"), f.src.clock(), 0, row.State == "succeeded"),
		refSnapshot(common), refSnapshot(f.bare),
	}
}

func (f *cleanupFenceFixture) step(t *testing.T, name string) store.OperatorStepReceipt {
	t.Helper()
	step, err := f.db.OperatorStep(f.ctx, store.OperatorStepKey{Action: f.key.Action, Kind: "cleanup", Identity: f.row.ID + ":" + name})
	if err != nil {
		t.Fatal(err)
	}
	return step
}

func (f *cleanupFenceFixture) advance(t *testing.T) {
	t.Helper()
	if err := f.turn(f.ctx); err != nil {
		t.Fatal(err)
	}
}

func (f *cleanupFenceFixture) refuse(t *testing.T, want error, ctx context.Context) {
	t.Helper()
	before := f.snapshot(t)
	f.refusal(t, want, ctx, &before)
}

func (f *cleanupFenceFixture) refusal(t *testing.T, want error, ctx context.Context, before *[5]string) {
	t.Helper()
	err := f.turn(ctx)
	if !errors.Is(err, want) || f.snapshot(t) != *before {
		t.Fatalf("cleanup refusal changed evidence or class: got %v, want %v", err, want)
	}
}

// Interleave one exact store read synchronously at its deadline check. The
// fixture uses a live bounded context and adds no production test hook.
type cleanupReadContext struct {
	context.Context
	method string
	nth    int
	hit    func()
}

func (c *cleanupReadContext) Deadline() (time.Time, bool) {
	var pcs [8]uintptr
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs[:])])
	for {
		frame, more := frames.Next()
		if strings.HasSuffix(frame.Function, "/host/store.(*Credentials)."+c.method) {
			c.nth--
			if c.nth == 0 {
				c.hit()
			}
			break
		}
		if !more {
			break
		}
	}
	return c.Context.Deadline()
}

func TestOperatorFinishCleanupFences(t *testing.T) {
	f := newCleanupFenceFixture(t)
	const editReceipt = "UPDATE operator_action_steps SET receipt=? WHERE kind=? AND identity=?"
	t.Run("record-ref-changed-between-reads", func(t *testing.T) {
		stale := f.receipt
		stale.Ref = hashref.SumSHA256([]byte("stale journal reference")).String()
		f.exec(t, editReceipt, recordFixtureJSON(t, stale), "record", f.key.Identity)
		var before [5]string
		ctx := &cleanupReadContext{Context: f.ctx, method: "OperatorStep", nth: 1, hit: func() {
			f.exec(t, editReceipt, recordFixtureJSON(t, f.receipt), "record", f.key.Identity)
			before = f.snapshot(t)
		}}
		f.refusal(t, store.ErrOperatorConflict, ctx, &before)
		if ctx.nth != 0 {
			t.Fatal("record re-read interleave missed")
		}
	})
	for _, tc := range []struct {
		name string
		edit func(*store.OperatorFinishRecordReceipt)
	}{
		{"record-dispatch-push", func(r *store.OperatorFinishRecordReceipt) { r.Dispatch.Push.Before = f.base }},
		{"record-dispatch-pr", func(r *store.OperatorFinishRecordReceipt) { r.Dispatch.PR.ID += "-other" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stale := f.receipt
			tc.edit(&stale)
			f.exec(t, editReceipt, recordFixtureJSON(t, stale), "record", f.key.Identity)
			defer f.exec(t, editReceipt, recordFixtureJSON(t, f.receipt), "record", f.key.Identity)
			f.refuse(t, store.ErrOperatorConflict, f.ctx)
		})
	}
	t.Run("commit-push-mismatch", func(t *testing.T) {
		const q = "UPDATE operator_action_steps SET receipt=? WHERE kind='commit' AND action_id=?"
		f.exec(t, q, recordFixtureJSON(t, store.OperatorFinishLocalCommit{State: store.OperatorLocalCommitDone, SHA: f.base}), f.row.ID)
		defer f.exec(t, q, recordFixtureJSON(t, store.OperatorFinishLocalCommit{State: store.OperatorLocalCommitDone, SHA: f.sha}), f.row.ID)
		f.refuse(t, store.ErrOperatorConflict, f.ctx)
	})
	t.Run("start-base-mismatch", func(t *testing.T) {
		const q = "UPDATE episode_starts SET start_json=? WHERE episode=?"
		changed := f.start
		changed.Base.SHA = f.sha
		f.exec(t, q, string(recordFixtureJSON(t, changed)), f.row.Episode)
		defer f.exec(t, q, string(recordFixtureJSON(t, f.start)), f.row.Episode)
		f.refuse(t, store.ErrOperatorConflict, f.ctx)
	})
	t.Run("start-remote-mismatch", func(t *testing.T) {
		const q = "UPDATE episode_starts SET start_json=? WHERE episode=?"
		changed := f.start
		changed.Remote.URL = "https://github.com/fixture/other.git"
		f.exec(t, q, string(recordFixtureJSON(t, changed)), f.row.Episode)
		defer f.exec(t, q, string(recordFixtureJSON(t, f.start)), f.row.Episode)
		f.refuse(t, store.ErrOperatorConflict, f.ctx)
	})
	t.Run("config-digest-mismatch", func(t *testing.T) {
		conf := filepath.Join(f.start.Repo, ".git", "config")
		before := readStartFixtureFile(t, conf)
		f.git("-C", f.start.Repo, "config", "user.name", "Other Fixture")
		defer seedStartFixtureFile(t, conf, before)
		f.refuse(t, errOperatorFinishFence, f.ctx)
	})
	t.Run("manifest-ref-mismatch", func(t *testing.T) {
		a, manifest, _, err := finishManifestForRow(f.c, f.row)
		if err != nil {
			t.Fatal(err)
		}
		manifest.Commit.Snapshot.Branch = "refs/heads/other"
		a.Resolution[1].Value = string(recordFixtureJSON(t, manifest))
		raw, err := approval.CanonicalOperatorAction(a)
		if err != nil {
			t.Fatal(err)
		}
		const q = "UPDATE operator_actions SET action=? WHERE id=?"
		f.exec(t, q, raw, f.row.ID)
		defer f.exec(t, q, f.row.Action, f.row.ID)
		f.refuse(t, errOperatorFinishFence, f.ctx)
	})
	t.Run("writer-owner-recheck", func(t *testing.T) {
		const q = "UPDATE operator_runner_state SET owner=?"
		defer f.exec(t, q, f.h.Owner.Nonce)
		var before [5]string
		ctx := &cleanupReadContext{Context: f.ctx, method: "OperatorHeartbeat", nth: 2, hit: func() {
			f.exec(t, q, "other-live-runner")
			before = f.snapshot(t)
		}}
		f.refusal(t, store.ErrOperatorRunner, ctx, &before)
		if ctx.nth != 0 {
			t.Fatal("writer-owner interleave missed")
		}
	})
	f.advance(t) // freeze
	f.advance(t) // detach dispatched
	t.Run("targets-version", func(t *testing.T) {
		const q = "UPDATE operator_action_steps SET version=? WHERE kind='cleanup' AND identity=?"
		f.exec(t, q, 2, f.row.ID+":targets")
		defer f.exec(t, q, 1, f.row.ID+":targets")
		f.refuse(t, store.ErrOperatorConflict, f.ctx)
	})
	t.Run("detach-owner", func(t *testing.T) {
		const q = "UPDATE operator_action_steps SET owner=? WHERE kind='cleanup' AND identity=?"
		f.exec(t, q, "other-owner", f.row.ID+":detach")
		defer f.exec(t, q, f.row.Owner, f.row.ID+":detach")
		f.refuse(t, store.ErrOperatorConflict, f.ctx)
	})
	t.Run("reserved-version", func(t *testing.T) {
		const q = "UPDATE operator_action_steps SET version=? WHERE kind='cleanup' AND identity=?"
		f.exec(t, q, 3, f.row.ID+":detach")
		defer f.exec(t, q, 2, f.row.ID+":detach")
		f.refuse(t, store.ErrOperatorConflict, f.ctx)
	})
	t.Run("detach-compares-old-sha", func(t *testing.T) {
		before := f.snapshot(t)
		err := finishDetach(func(args ...string) (string, error) {
			return worktree.RunIsolated(f.ctx, filepath.Join(f.c.ToolDirs[0], "git"), append([]string{"-C", f.wt}, args...),
				[]string{"HOME=" + f.c.Home, "PATH=" + runnerSystemPath, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "LC_ALL=C"}, nil)
		}, f.wt, f.base, io.Discard)
		// The pinned base is a real Git object, but HEAD is now the finish commit.
		if err == nil || !strings.Contains(err.Error(), "but expected "+f.base) || f.snapshot(t) != before {
			t.Fatalf("detach ignored the previous OID: %v", err)
		}
	})
	f.advance(t) // detach observed
	f.advance(t) // revoke dispatched (running the next turn would revoke)
	t.Run("detach-observed-reattached", func(t *testing.T) {
		if d, r := f.step(t, "detach"), f.step(t, "revoke"); d.Phase != "observed" || d.Version != 3 || r.Phase != "reserved" || r.Version != 2 {
			t.Fatalf("wrong replay window: detach=%+v revoke=%+v", d, r)
		}
		f.git("-C", f.wt, "symbolic-ref", "HEAD", f.ref)
		f.refuse(t, errOperatorFinishFence, f.ctx)
	})
	// Reattach refusal intentionally left HEAD attached. Restore the exact
	// detached witness, then observe revoke before testing the completion turn.
	f.git("-C", f.wt, "update-ref", "--no-deref", "HEAD", f.sha)
	f.advance(t)
	t.Run("frozen-owner", func(t *testing.T) {
		const q = "UPDATE operator_action_steps SET owner=? WHERE kind='cleanup' AND identity=?"
		f.exec(t, q, "other-owner", f.row.ID+":targets")
		defer f.exec(t, q, f.row.Owner, f.row.ID+":targets")
		f.refuse(t, store.ErrOperatorConflict, f.ctx)
	})
	t.Run("frozen-sha", func(t *testing.T) {
		raw := f.step(t, "targets").Receipt
		var changed store.OperatorFinishCleanup
		if err := json.Unmarshal(raw, &changed); err != nil {
			t.Fatal(err)
		}
		changed.SHA = f.base
		// Keep every receipt equal so only the pinned SHA fence can
		// distinguish these targets from the worktree and finish record.
		const q = "UPDATE operator_action_steps SET receipt=? WHERE kind='cleanup' AND action_id=?"
		f.exec(t, q, recordFixtureJSON(t, changed), f.row.ID)
		defer f.exec(t, q, raw, f.row.ID)
		f.refuse(t, store.ErrOperatorConflict, f.ctx)
	})
}
