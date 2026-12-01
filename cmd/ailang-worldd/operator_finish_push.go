package main

// Row 243 V4 S11 (design §3.3 Git push, §4.3 F1 steps 4-5, §6 TOCTOU and crash/double runner,
// judge-454 N2): the runner's one push, from S10c's durable reservation. Under the episode lock it
// reads the exact remote ref first, re-runs F6, records the dispatch write-ahead before the card's
// own expiry, pushes exactly card.SHA non-force to the approved remote and branch, and records the
// receipt. A dispatch whose outcome was lost is reconciled read-only from the exact remote ref and
// is never dispatched again. Label, PR, record, detach and revoke are not here.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"syscall"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

var errOperatorFinishRemoteMoved = errors.New("the approved branch already exists on the remote at another commit; the local commit is retained and nothing was pushed")

var errOperatorFinishPushRejected = errors.New("git rejected the push; the local commit is retained and the runner stopped before opening a pull request")

var errOperatorFinishPushUncertain = errors.New("the push was dispatched and its outcome is not proven; the local commit is retained and the runner never pushes it again")

// finishTurn is one runner finish turn: local work, the card and its read-back (consumeFinish),
// then, when none is due, the push of a reserved card.
func (e serviceEnv) finishTurn(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource) error {
	err := e.consumeFinish(ctx, c, h, src)
	if !errors.Is(err, store.ErrOperatorMissing) {
		return err
	}
	err = e.pushFinish(ctx, c, h, src)
	if !errors.Is(err, store.ErrOperatorMissing) {
		return err
	}
	err = e.finishRemote(ctx, c, h, src)
	if !errors.Is(err, store.ErrOperatorMissing) {
		return err
	}
	err = e.recordFinish(ctx, c, h, src)
	if !errors.Is(err, store.ErrOperatorMissing) {
		return err
	}
	return e.cleanupFinish(ctx, c, h, src)
}

// pushFinish runs the reserved push of one awaiting action, or returns store.ErrOperatorMissing.
func (e serviceEnv) pushFinish(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource) error {
	ro, err := store.OpenCredentialsReadOnly(runnerDB(c.Credentials))
	if err != nil {
		return err
	}
	defer ro.Close()
	row, err := ro.NextOperatorFinishPush(ctx, src.clock())
	if err != nil {
		return err
	}
	_, m, _, err := finishManifestForRow(c, row)
	if err != nil {
		return err
	}
	cas := operatorPreparationCAS(row)
	card, err := ro.OperatorFinishCard(ctx, cas)
	if err != nil {
		return err
	}
	j, err := ro.ReadOperatorFinishJournal(ctx, cas)
	if err != nil || j.PushPhase != "reserved" || j.Commit.SHA != card.SHA {
		return errOperatorFinishUncertain
	}
	r, err := approval.DecodeVerb(card.Bytes)
	if err != nil {
		return errOperatorFinishUncertain
	}
	start, err := ro.EpisodeStart(ctx, row.Episode)
	if err != nil || start == nil || start.Remote != m.Remote {
		return errOperatorFinishUncertain
	}
	lock, err := store.OpenOperatorEpisodeLock(c.Credentials, row.Episode)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return operatorFinishBusy(row.ID)
	}
	if err != nil {
		return err
	}
	defer lock.Close() // OpenOperatorEpisodeLock verified it; no descriptor is lent to Git.
	auth, err := planOperatorFinishAuth(c, m.Remote.URL)
	if err != nil {
		return err
	}
	config, env, err := auth.remoteBoundary(ctx)
	if err != nil {
		return err
	}
	g, err := openOperatorFinishGit(auth, filepath.Join(src.workspace, row.Episode), start.Repo, nil)
	if err != nil {
		return errOperatorFinishPreDispatch
	}
	branch := start.Branch
	before, err := readFinishRemoteRef(ctx, g, config, env, m.Remote.URL, branch)
	if err != nil {
		return errors.Join(errOperatorFinishPushUncertain, err)
	}
	key := j.PushKey
	if j.PushKey.Version == store.OperatorFinishPushDispatched {
		// A dispatch began and its outcome was lost: the exact ref is the only evidence.
		if before != card.SHA {
			return errOperatorFinishPushUncertain
		}
		return e.observeFinishPush(c, h, key, m.Remote.URL, branch, card.SHA, "")
	}
	if before != "" && before != card.SHA {
		return errOperatorFinishRemoteMoved
	}
	if err := finishPreDispatchFence(ctx, c, src, ro, row, m, card, r); err != nil {
		return err
	}
	err = runnerWrite(c.Credentials, func(db *store.Credentials) error {
		write, cancel := e.operatorContext(time.Second)
		defer cancel()
		if err := liveRunner(write, db, h); err != nil {
			return err
		}
		return db.BeginOperatorFinishPush(write, cas, row.Owner, card, j.Push, src.clock())
	})
	if err != nil {
		return errors.Join(errOperatorFinishApproval, err)
	}
	key.Version = store.OperatorFinishPushDispatched
	if before != card.SHA {
		err := worktree.PushIsolated(ctx, auth.Git, config, env, g.dir, m.Remote.URL, card.SHA, branch)
		if errors.Is(err, worktree.ErrPushRejected) {
			return e.failFinishPush(c, h, key, src.clock())
		}
		if err != nil {
			return errors.Join(errOperatorFinishPushUncertain, err)
		}
	}
	return e.observeFinishPush(c, h, key, m.Remote.URL, branch, card.SHA, before)
}

// failFinishPush writes only the terminal decision after the one dispatch.
func (e serviceEnv) failFinishPush(c runnerConfig, h store.OperatorHeartbeat, key store.OperatorStepKey, now int64) error {
	err := runnerWrite(c.Credentials, func(db *store.Credentials) error {
		write, cancel := e.operatorContext(time.Second)
		defer cancel()
		if err := liveRunner(write, db, h); err != nil {
			return err
		}
		return db.FailOperatorFinishPush(write, key, now)
	})
	if err != nil {
		return errors.Join(errOperatorFinishPushUncertain, err)
	}
	return errOperatorFinishPushRejected
}

// readFinishRemoteRef reads one exact ref under the runner's pinned Git boundary.
func readFinishRemoteRef(ctx context.Context, g operatorFinishGit, config, env []string, remote, branch string) (string, error) {
	read, err := g.git(ctx, nil, env, append(config, "ls-remote", "--heads", "--", remote, "refs/heads/"+branch)...)
	if err != nil {
		return "", err
	}
	return finishRemoteRef(read, branch)
}

// observeFinishPush records the push receipt on the dispatched step (version 2 to observed).
func (e serviceEnv) observeFinishPush(c runnerConfig, h store.OperatorHeartbeat, key store.OperatorStepKey,
	remote, branch, sha, before string) error {
	receipt, err := json.Marshal(store.OperatorFinishPushed{State: store.OperatorFinishPushDone, Remote: remote,
		Ref: "refs/heads/" + branch, SHA: sha, Before: before})
	if err != nil {
		return err
	}
	err = runnerWrite(c.Credentials, func(db *store.Credentials) error {
		write, cancel := e.operatorContext(time.Second)
		defer cancel()
		if err := liveRunner(write, db, h); err != nil {
			return err
		}
		return db.ObserveOperatorStep(write, key, receipt)
	})
	if err != nil {
		return fmt.Errorf("%w: %v", errOperatorFinishPushUncertain, err)
	}
	return nil
}
