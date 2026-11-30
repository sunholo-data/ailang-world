package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
)

func (e serviceEnv) recordFinish(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource) error {
	ro, err := store.OpenCredentialsReadOnly(runnerDB(c.Credentials))
	if err != nil {
		return err
	}
	defer ro.Close()
	now := src.clock()
	row, err := ro.NextOperatorFinishRecord(ctx, now)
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
	evidence, key, card, _, err := ro.ReadOperatorFinishDispatch(ctx, row, now)
	if err != nil {
		return err
	}
	_, manifest, _, err := finishManifestForRow(c, row)
	if err != nil {
		return err
	}
	r, err := approval.DecodeVerb(card.Bytes)
	if err != nil {
		return errOperatorFinishApproval
	}
	scope, err := broker.ParseFinishApprovalScope(r.Scope)
	if err != nil || evidence.PR.Href(scope.Repository) == "" {
		return errOperatorFinishApproval
	}
	if _, err := verifiedFinishCard(ctx, c, src, row, card, r); err != nil {
		return err
	}
	j, err := ro.ReadOperatorFinishJournal(ctx, key.Action)
	if err != nil {
		return err
	}
	record := daemon.EpisodeFinish{Episode: row.Episode, Branch: scope.Head, Base: manifest.Base.SHA,
		Commit: scope.SHA, Remote: scope.Remote, PR: daemon.FinishPR{URL: evidence.PR.URL, Number: evidence.PR.Number, Draft: evidence.PR.Draft},
		Approval: evidence.Decision, Scope: evidence.Scope, Outcome: "done",
		Checks: make([]string, 0, len(j.Checks)), Unattributed: manifest.Unattributed,
		ReportSHA256: scope.BodySHA256, FinishedAt: time.Unix(evidence.StartedAt, 0).UTC().Format(time.RFC3339),
	}
	for _, check := range j.Checks {
		record.Checks = append(record.Checks, check.Ref)
	}
	message := strings.TrimSpace(manifest.Commit.Message)
	record.Trailer = message[strings.LastIndexByte(message, '\n')+1:]
	world, err := store.OpenReadOnly(c.World)
	if err != nil {
		return err
	}
	defer world.Close()
	episodeHead := "world/episode-finish/" + row.Episode
	write := func(receipt store.OperatorFinishRecordReceipt, prior []byte) error {
		return runnerWrite(c.Credentials, func(db *store.Credentials) error {
			writeCtx, cancel := e.operatorContext(time.Second)
			defer cancel()
			if err := liveRunner(writeCtx, db, h); err != nil {
				return err
			}
			return db.AdvanceOperatorFinishRecord(writeCtx, key, receipt, prior, now)
		})
	}

	step, err := ro.OperatorStep(ctx, key)
	receipt := store.OperatorFinishRecordReceipt{Dispatch: evidence}
	switch {
	case errors.Is(err, store.ErrOperatorMissing):
		previous, _, err := world.GetRegistryHead(ctx, episodeHead)
		if err != nil {
			return err
		}
		receipt.Dispatch.Previous = previous.String()
		if err := write(receipt, nil); err != nil {
			return err
		}
		step, err = ro.OperatorStep(ctx, key)
		if err != nil {
			return err
		}
	case err != nil:
		return err
	}
	if step.Owner != row.Owner || step.Version != 2 || step.Phase != "observed" ||
		json.Unmarshal(step.Receipt, &receipt) != nil || receipt.Ref != "" {
		return store.ErrOperatorConflict
	}
	evidence.Previous = receipt.Dispatch.Previous
	if receipt.Dispatch != evidence {
		return store.ErrOperatorConflict
	}
	ref, err := readOperatorFinishRecord(ctx, world, record)
	if err != nil {
		return err
	}
	if ref == "" {
		if err := liveRunner(ctx, ro, h); err != nil {
			return err
		}
		input := daemon.FinishRequest{Phase: "record-observed", Action: row.ID, Evidence: finishSHA(step.Receipt), Record: &record}
		var output struct{ Record string }
		if err := finishOperatorPostAt(ctx, finishClient(c.Address), c.Credentials, row.Episode, input, &output, src.clock()); err != nil {
			return err
		}
		ref, err = readOperatorFinishRecord(ctx, world, record)
		if err != nil || ref == "" || ref != output.Record {
			return fmt.Errorf("finish record is unproven; inspect pull request %s: %v", record.PR.URL, err)
		}
	}
	receipt.Ref = ref
	return write(receipt, step.Receipt)
}

func readOperatorFinishRecord(ctx context.Context, world *store.Store, record daemon.EpisodeFinish) (string, error) {
	episodeHead := "world/episode-finish/" + record.Episode
	usedHead := "world/episode-finish-used/" + strings.TrimPrefix(record.Approval, "sha256:")
	ref, found, err := world.GetRegistryHead(ctx, usedHead)
	if err != nil || !found {
		return "", err
	}
	current, _, err := world.GetRegistryHead(ctx, episodeHead)
	if err != nil || current != ref {
		return "", err
	}
	obj, found, err := world.GetObject(ctx, ref)
	var got daemon.EpisodeFinish
	if err != nil || !found || obj.SemanticID != daemon.EpisodeFinishV1 || json.Unmarshal(obj.Payload, &got) != nil ||
		!got.MatchesObserved(record) {
		return "", fmt.Errorf("finish record at a mismatching head; inspect pull request %s", record.PR.URL)
	}
	return ref.String(), nil
}
