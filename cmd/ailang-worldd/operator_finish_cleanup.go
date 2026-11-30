package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
)

func (e serviceEnv) cleanupFinish(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource) error {
	ro, err := store.OpenCredentialsReadOnly(runnerDB(c.Credentials))
	if err != nil {
		return err
	}
	defer ro.Close()
	row, err := ro.NextOperatorFinishCleanup(ctx)
	if err != nil {
		return err
	}
	lock, err := store.OpenOperatorEpisodeLock(c.Credentials, row.Episode)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return operatorFinishBusy(row.ID)
	}
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := liveRunner(ctx, ro, h); err != nil {
		return err
	}
	cas := operatorPreparationCAS(row)
	j, err := ro.ReadOperatorFinishJournal(ctx, cas)
	if err != nil || j.RecordRef == "" || j.Commit.SHA != j.Pushed.SHA {
		return store.ErrOperatorConflict
	}
	key := store.OperatorStepKey{Action: cas, Owner: row.Owner, Kind: "record", Identity: j.Push}
	step, err := ro.OperatorStep(ctx, key)
	var receipt store.OperatorFinishRecordReceipt
	if err != nil || step.Owner != row.Owner || step.Version != 3 || step.Phase != "observed" ||
		json.Unmarshal(step.Receipt, &receipt) != nil || receipt.Ref != j.RecordRef ||
		receipt.Dispatch.Push != j.Pushed || receipt.Dispatch.PR != j.PR {
		return store.ErrOperatorConflict
	}
	_, m, _, err := finishManifestForRow(c, row)
	if err != nil {
		return err
	}
	want := daemon.EpisodeFinish{Episode: row.Episode, Branch: strings.TrimPrefix(j.Pushed.Ref, "refs/heads/"),
		Base: m.Base.SHA, Commit: j.Pushed.SHA, Remote: m.Remote.URL, Approval: receipt.Dispatch.Decision,
		Scope: receipt.Dispatch.Scope, Outcome: "done", PR: daemon.FinishPR{URL: j.PR.URL, Number: j.PR.Number, Draft: j.PR.Draft}}
	world, err := store.OpenReadOnly(c.World)
	if err != nil {
		return err
	}
	defer world.Close()
	ref, err := readOperatorFinishRecord(ctx, world, want)
	if err != nil || ref != receipt.Ref {
		return fmt.Errorf("%w: finish record is unproven; inspect pull request %s", store.ErrOperatorConflict, want.PR.URL)
	}
	start, err := ro.EpisodeStart(ctx, row.Episode)
	if err != nil || start == nil || start.Remote != m.Remote || start.Base != m.Base {
		return store.ErrOperatorConflict
	}
	auth, err := planOperatorFinishAuth(c, m.Remote.URL)
	if err != nil {
		return err
	}
	g, err := openOperatorFinishGit(auth, filepath.Join(src.workspace, row.Episode), start.Repo, nil)
	if err != nil || g.dir != m.Worktree || j.Pushed.Ref != m.Commit.Snapshot.Branch {
		return errOperatorFinishFence
	}
	config, err := g.config(ctx, start)
	if err != nil || config != m.Commit.Snapshot.Config {
		return errOperatorFinishFence
	}
	targets := store.OperatorFinishCleanup{Worktree: g.dir, Admin: g.admin, Ref: j.Pushed.Ref, SHA: want.Commit, Record: ref}
	query := func(args ...string) (string, error) { return g.git(ctx, nil, nil, args...) }
	detached, err := finishCleanupHead(ctx, g, targets)
	if err != nil {
		return err
	}
	write := func(fn func(*store.Credentials) error) error {
		return runnerWrite(c.Credentials, func(db *store.Credentials) error {
			if err := liveRunner(ctx, db, h); err != nil {
				return err
			}
			return fn(db)
		})
	}
	readStep := func(name string) (store.OperatorStepReceipt, error) {
		return ro.OperatorStep(ctx, store.OperatorStepKey{Action: cas, Kind: "cleanup", Identity: row.ID + ":" + name})
	}
	frozen, err := readStep("targets")
	if errors.Is(err, store.ErrOperatorMissing) {
		rows, err := ro.ListEpisodeSessions(ctx, row.Episode)
		if err != nil {
			return err
		}
		for _, session := range rows {
			targets.Credentials = append(targets.Credentials, session.CredentialID)
		}
		return write(func(db *store.Credentials) error {
			return db.ReserveOperatorFinishCleanup(ctx, key, step.Receipt, targets, src.clock())
		})
	}
	var pinned store.OperatorFinishCleanup
	if err != nil || frozen.Owner != row.Owner || frozen.Phase != "observed" || frozen.Version != 1 ||
		json.Unmarshal(frozen.Receipt, &pinned) != nil || pinned.Worktree != targets.Worktree || pinned.Admin != targets.Admin ||
		pinned.Ref != targets.Ref || pinned.SHA != targets.SHA || pinned.Record != targets.Record {
		return store.ErrOperatorConflict
	}
	for _, name := range []string{"detach", "revoke"} {
		s, err := readStep(name)
		if err != nil || s.Owner != row.Owner {
			return store.ErrOperatorConflict
		}
		if s.Phase == "observed" && s.Version == 3 && bytes.Equal(s.Receipt, frozen.Receipt) {
			if !detached {
				return errOperatorFinishFence
			}
			continue
		}
		if s.Phase != "reserved" || (s.Version != 1 && s.Version != 2) {
			return store.ErrOperatorConflict
		}
		if s.Version == 2 {
			if name == "detach" {
				if !detached {
					if err := finishDetach(query, pinned.Worktree, pinned.SHA, io.Discard); err != nil {
						return err
					}
				}
				if observed, err := finishCleanupHead(ctx, g, pinned); err != nil || !observed {
					return errOperatorFinishFence
				}
			} else if err := finishRevoke(ctx, runnerDB(c.Credentials), row.Episode, io.Discard,
				finishRevokeTarget{ids: pinned.Credentials, runner: h}); err != nil {
				return err
			}
		}
		return write(func(db *store.Credentials) error {
			return db.AdvanceOperatorFinishCleanup(ctx, key, step.Receipt, frozen.Receipt, name, s.Version)
		})
	}
	return write(func(db *store.Credentials) error {
		return db.CompleteOperatorFinishCleanup(ctx, key, step.Receipt, frozen.Receipt, src.clock())
	})
}

// Read the actual worktree HEAD and the branch it names. The raw HEAD check
// distinguishes a detached OID from a different branch at that same OID.
func finishCleanupHead(ctx context.Context, g operatorFinishGit, target store.OperatorFinishCleanup) (bool, error) {
	raw, _, err := operatorFinishRead(g.admin, "HEAD", 4096)
	if err != nil {
		return false, errOperatorFinishFence
	}
	head := strings.TrimSuffix(string(raw), "\n")
	if head != target.SHA && head != "ref: "+target.Ref {
		return false, errOperatorFinishFence
	}
	oid, err := g.git(ctx, nil, nil, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil || strings.TrimSpace(oid) != target.SHA {
		return false, errOperatorFinishFence
	}
	return head == target.SHA, nil
}
