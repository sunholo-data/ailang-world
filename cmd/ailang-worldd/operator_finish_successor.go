package main

import (
	"context"
	"errors"
	"reflect"
	"strings"

	"github.com/sunholo-data/ailang-world/host/store"
)

func (i operatorFinishInputs) freshReview(ctx context.Context, c runnerConfig, ro *store.Credentials) (store.OperatorFinishReview, error) {
	ref, row, journal, err := ro.OperatorFinishRetained(ctx, i.manifest.Episode)
	if errors.Is(err, store.ErrOperatorMissing) {
		return i.frozen(ctx)
	}
	if err != nil {
		return store.OperatorFinishReview{}, errors.Join(errOperatorFinishReview, err)
	}
	return i.retainedReview(ctx, c, ref, row, journal)
}

func (i operatorFinishInputs) retainedReview(ctx context.Context, c runnerConfig, ref store.OperatorFinishSuccessor, row store.OperatorActionRow, journal store.OperatorFinishJournal) (store.OperatorFinishReview, error) {
	var out store.OperatorFinishReview
	_, previous, _, err := finishManifestForRow(c, row)
	if err != nil || previous.Worktree != i.manifest.Worktree || !finishReviewInputsMatch(i.manifest, previous) {
		return out, errOperatorFinishReview
	}
	clean, _, err := i.git.snapshot(ctx, i.report.Start)
	if err != nil || len(clean.Paths) != 0 || clean.Config != previous.Commit.Snapshot.Config || !i.baseMatches(ctx) {
		return out, errOperatorFinishFence
	}
	tree := strings.TrimPrefix(journal.CommitKey.Identity, row.ID+":")
	sha, err := i.git.inspectCommit(ctx, previous.Commit, tree, i.report.Start.Agent)
	if err != nil || sha != ref.SHA {
		return out, errOperatorFinishFence
	}
	if _, err := operatorFinishBodyChecks(journal.Checks, i.manifest.Checks); err != nil {
		return out, err
	}
	for _, check := range journal.Checks {
		if !finishWorldEvidence(ctx, c.World, check) {
			return out, errOperatorFinishJournalBody
		}
	}
	out = i.manifest
	out.Commit = previous.Commit
	out.Protected, out.Unattributed = previous.Protected, previous.Unattributed
	out.Successor = &ref
	return out, nil
}

func (e serviceEnv) verifyRetainedFinish(ctx context.Context, c runnerConfig, src operatorStartSource, ro *store.Credentials, row store.OperatorActionRow, m store.OperatorFinishReview) error {
	in, err := e.finishInputs(ctx, c, src, ro, m.Episode, nil)
	if err != nil {
		return err
	}
	ref, source, journal, err := ro.OperatorFinishRetained(ctx, m.Episode)
	if err != nil {
		return errors.Join(errOperatorFinishReview, err)
	}
	current, err := in.retainedReview(ctx, c, ref, source, journal)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(current, m) {
		return errOperatorFinishReview
	}
	carried, err := ro.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(row))
	identity := row.ID + strings.TrimPrefix(journal.CommitKey.Identity, source.ID)
	if err != nil || carried.OpenCheck || carried.CommitPhase != "observed" || carried.CommitKey.Version != 2 ||
		carried.CommitKey.Owner != row.Owner || carried.CommitKey.Identity != identity ||
		carried.Commit != journal.Commit || !reflect.DeepEqual(carried.Checks, journal.Checks) {
		return errOperatorFinishJournalBody
	}
	return nil
}
