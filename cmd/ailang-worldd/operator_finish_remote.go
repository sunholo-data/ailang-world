package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

var errOperatorFinishPRUncertain = errors.New("the pull request outcome is unproven; the runner only checks GitHub after dispatch")
var errOperatorFinishLabelUncertain = errors.New("the approved label is missing or its creation is unproven")

// finishRemote consumes only the verified read-back and observed push. The
// episode lock covers all reconciliation, admission and GitHub writes.
func (e serviceEnv) finishRemote(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource) error {
	ro, err := store.OpenCredentialsReadOnly(runnerDB(c.Credentials))
	if err != nil {
		return err
	}
	defer ro.Close()
	row, err := ro.NextOperatorFinishRemote(ctx, src.clock())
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

	_, m, _, err := finishManifestForRow(c, row)
	if err != nil {
		return err
	}
	cas := operatorPreparationCAS(row)
	card, err := ro.OperatorFinishCard(ctx, cas)
	if err != nil {
		return err
	}
	r, err := approval.DecodeVerb(card.Bytes)
	if err != nil {
		return errOperatorFinishApproval
	}
	scope, err := broker.ParseFinishApprovalScope(r.Scope)
	if err != nil {
		return errOperatorFinishApproval
	}
	auth, err := planOperatorFinishAuth(c, m.Remote.URL)
	if err != nil {
		return err
	}
	j, err := ro.ReadOperatorFinishJournal(ctx, cas)
	if err != nil || j.PushPhase != "observed" || j.PushKey.Version != 3 || j.PushKey.Owner != row.Owner ||
		j.Pushed.SHA != card.SHA || j.Commit.SHA != card.SHA || scope.SHA != card.SHA ||
		j.Pushed.Ref != "refs/heads/"+scope.Head || j.Pushed.Remote != scope.Remote || scope.Remote != m.Remote.URL ||
		scope.Repository != auth.Repo || scope.Base != m.Base.Branch ||
		scope.TitleSHA256 != finishSHA([]byte(r.Title)) || scope.BodySHA256 != finishSHA([]byte(r.Body)) {
		return errOperatorFinishApproval
	}
	wt := filepath.Join(src.workspace, row.Episode)
	seam := auth.dispatch()
	intent := finishPRIntent{Base: scope.Base, SHA: scope.SHA, TitleSHA: scope.TitleSHA256, BodySHA: scope.BodySHA256, Draft: scope.Draft}
	key := store.OperatorStepKey{Action: cas, Owner: row.Owner, Kind: "pull-request", Identity: j.Push, Version: 1}
	write := func(fn func(context.Context, *store.Credentials) error) error {
		return runnerWrite(c.Credentials, func(db *store.Credentials) error {
			writeCtx, cancel := e.operatorContext(time.Second)
			defer cancel()
			if err := liveRunner(writeCtx, db, h); err != nil {
				return err
			}
			return fn(writeCtx, db)
		})
	}
	advance := func(key store.OperatorStepKey) error {
		return write(func(ctx context.Context, db *store.Credentials) error {
			return db.AdvanceOperatorFinishRemote(ctx, key, card, j.Pushed, src.clock(), scope.ExpiresAt)
		})
	}
	observe := func(key store.OperatorStepKey, receipt []byte) error {
		return write(func(ctx context.Context, db *store.Credentials) error {
			return db.ObserveOperatorStep(ctx, key, receipt)
		})
	}
	step := func(key store.OperatorStepKey) (store.OperatorStepReceipt, error) {
		s, err := ro.OperatorStep(ctx, key)
		if errors.Is(err, store.ErrOperatorMissing) {
			return s, nil
		}
		if err == nil && s.Owner != key.Owner {
			err = store.ErrOperatorConflict
		}
		return s, err
	}
	prStep, err := step(key)
	if err != nil {
		return err
	}
	pr, found, err := seam.ViewPR(ctx, auth.Home, auth.Repo, scope.Head, &intent)
	if err != nil {
		return errOperatorFinishPRUncertain
	}
	if prStep.Version == 2 {
		if !found {
			return errOperatorFinishPRUncertain
		}
		key.Version = 2
		return observe(key, finishPRReceipt(pr))
	}

	labelKey := key
	labelKey.Kind = "label"
	label, err := step(labelKey)
	if err != nil {
		return err
	}
	if label.Version == 2 && label.Phase == "reserved" {
		hasLabel, err := seam.Prepare(ctx, auth.Home, auth.Repo)
		if err != nil || !hasLabel {
			return errOperatorFinishLabelUncertain
		}
		labelKey.Version = 2
		return observe(labelKey, []byte(`"ailang-world"`))
	}
	if found {
		if prStep.Version == 0 {
			if err := advance(key); err != nil {
				return err
			}
		}
		return observe(key, finishPRReceipt(pr))
	}

	hasLabel, err := seam.Prepare(ctx, auth.Home, auth.Repo)
	if err != nil {
		return errOperatorFinishLabelUncertain
	}
	if !hasLabel && (!scope.CreateLabel || label.Phase == "observed") {
		return errOperatorFinishLabelUncertain
	}
	if err := finishPreDispatchFence(ctx, c, src, ro, row, m, card, r); err != nil {
		return err
	}
	v3, err := verifiedFinishCard(ctx, c, src, row, card, r)
	if err != nil || j.Push != card.Request+"@"+v3.DecisionRef {
		return errOperatorFinishApproval
	}
	config, env, err := auth.remoteBoundary(ctx)
	if err != nil {
		return err
	}
	start, err := ro.EpisodeStart(ctx, row.Episode)
	if err != nil || start == nil || start.Remote != m.Remote || start.Branch != scope.Head {
		return errOperatorFinishPreDispatch
	}
	g, err := openOperatorFinishGit(auth, wt, start.Repo, nil)
	if err != nil {
		return errOperatorFinishPreDispatch
	}
	head, err := readFinishRemoteRef(ctx, g, config, env, scope.Remote, scope.Head)
	if err != nil || head != scope.SHA {
		return errOperatorFinishPreDispatch
	}
	if !hasLabel {
		if label.Version == 0 {
			if err := advance(labelKey); err != nil {
				return err
			}
		}
		labelKey.Version = 2
		if err := advance(labelKey); err != nil {
			return err
		}
		if err := seam.CreateLabel(ctx, auth.Home, auth.Repo); err != nil {
			return errOperatorFinishLabelUncertain
		}
		return nil
	}

	// Keep the approved body out of argv and outside the episode worktree.
	// A private, uniquely named file keeps this independent of terminal finish.
	body, err := os.CreateTemp(auth.Home, ".runner-pr-body-*")
	if err != nil {
		return err
	}
	defer os.Remove(body.Name())
	_, err = body.WriteString(r.Body)
	if err = errors.Join(err, body.Close()); err != nil {
		return err
	}
	if prStep.Version == 0 {
		if err := advance(key); err != nil {
			return err
		}
	}
	key.Version = 2
	if err := advance(key); err != nil {
		return err
	}
	if _, err := seam.CreatePR(ctx, wt, auth.Repo, scope.Base, scope.Head, r.Title, body.Name(), scope.Draft); err != nil {
		return errOperatorFinishPRUncertain
	}
	return nil
}

func finishPRReceipt(pr finishPRObservation) []byte {
	raw, _ := json.Marshal(store.OperatorFinishPR{ID: pr.ID, URL: pr.URL, State: pr.State, Number: pr.Number, Draft: pr.Draft})
	return raw
}
