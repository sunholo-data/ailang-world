package store

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/sunholo-data/ailang-world/host/hashref"
)

func TestOperatorFinishCleanupCAS(t *testing.T) {
	ctx := testCtx(t)
	c, cas, card := cardFixture(t)
	now := card.ExpiresAt + 1
	if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
		t.Fatal(err)
	}
	cas.Generation++
	key := OperatorStepKey{Action: cas, Owner: "runner", Kind: "record", Identity: card.Request + "@" + vrDecision}
	receipt := OperatorFinishRecordReceipt{Dispatch: OperatorFinishDispatch{Action: cas.ID}}
	raw, err := json.Marshal(receipt)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AdvanceOperatorFinishRecord(ctx, key, receipt, nil, now); err != nil {
		t.Fatal(err)
	}
	target := OperatorFinishCleanup{Record: hashref.SumSHA256([]byte("observed finish fixture")).String()}
	refuse := func(t *testing.T, op func() error) {
		t.Helper()
		before := cardState(t, c)
		if err := op(); !errors.Is(err, ErrOperatorConflict) || cardState(t, c) != before {
			t.Fatalf("cleanup CAS crossed its fence: %v", err)
		}
	}
	refuseExact := func(t *testing.T, op func() error) {
		t.Helper()
		before := cleanupStoreEvidence(t, c)
		if err := op(); !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before {
			t.Fatalf("cleanup CAS crossed its fence: %v", err)
		}
	}
	t.Run("unobserved-record", func(t *testing.T) {
		refuse(t, func() error { return c.ReserveOperatorFinishCleanup(ctx, key, raw, target, now) })
	})
	receipt.Ref = target.Record
	if err := c.AdvanceOperatorFinishRecord(ctx, key, receipt, raw, now); err != nil {
		t.Fatal(err)
	}
	step, err := c.OperatorStep(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("partial-reserve-count", func(t *testing.T) {
		// A fixture-only trigger suppresses two rows and deletes the third
		// inside the same statement, reporting one direct INSERT and no durable changes.
		operatorExec(t, c, `CREATE TRIGGER fixture_skip_cleanup BEFORE INSERT ON operator_action_steps
			WHEN new.kind='cleanup' AND new.identity NOT LIKE '%:targets' BEGIN SELECT RAISE(IGNORE); END;
			CREATE TRIGGER fixture_discard_cleanup AFTER INSERT ON operator_action_steps
			WHEN new.kind='cleanup' BEGIN DELETE FROM operator_action_steps WHERE rowid=new.rowid; END;`)
		defer operatorExec(t, c, "DROP TRIGGER fixture_skip_cleanup; DROP TRIGGER fixture_discard_cleanup")
		refuse(t, func() error { return c.ReserveOperatorFinishCleanup(ctx, key, step.Receipt, target, now) })
	})
	t.Run("next-oldest", func(t *testing.T) {
		second := putOperator(t, c, operatorRequest(t, c, 2, "w2", "finish"), 1000)
		operatorExec(t, c, `UPDATE operator_actions
			SET state='awaiting-pr-confirmation', owner=?, approved_by='ssh:fixture', artifact=action,
				v3_id='vr-0000000000000002', created_at=1001 WHERE id=?`, key.Owner, second.ID)
		secondKey := OperatorStepKey{Action: OperatorCAS{ID: second.ID, Digest: [32]byte(second.Digest), Generation: second.Generation},
			Owner: key.Owner, Kind: "record", Identity: key.Identity + "-second"}
		if err := c.AdvanceOperatorFinishRecord(ctx, secondKey, receipt, nil, now); err != nil {
			t.Fatal(err)
		}
		if err := c.AdvanceOperatorFinishRecord(ctx, secondKey, receipt, step.Receipt, now); err != nil {
			t.Fatal(err)
		}
		defer operatorExec(t, c, "DELETE FROM operator_action_steps WHERE action_id=?; DELETE FROM operator_actions WHERE id=?", second.ID, second.ID)
		before := cardState(t, c)
		got, err := c.NextOperatorFinishCleanup(ctx)
		if err != nil || got.ID != cas.ID || cardState(t, c) != before {
			t.Fatalf("cleanup selector did not read the oldest eligible action: %s, %v", got.ID, err)
		}
	})
	t.Run("next-record-version", func(t *testing.T) {
		const q = "UPDATE operator_action_steps SET version=? WHERE kind='record' AND identity=?"
		operatorExec(t, c, q, 2, key.Identity)
		defer operatorExec(t, c, q, 3, key.Identity)
		before := cleanupStoreEvidence(t, c)
		row, err := c.NextOperatorFinishCleanup(ctx)
		if !errors.Is(err, ErrOperatorMissing) || row.ID != "" || cleanupStoreEvidence(t, c) != before {
			t.Fatalf("cleanup selected a non-v3 record: %q, %v", row.ID, err)
		}
	})
	const editOwner = "UPDATE operator_action_steps SET owner=? WHERE kind=? AND identity=?"
	const editPhase = "UPDATE operator_action_steps SET phase=?,receipt=? WHERE kind=? AND identity=?"
	t.Run("next-record-owner", func(t *testing.T) {
		operatorExec(t, c, editOwner, "other-runner", "record", key.Identity)
		defer operatorExec(t, c, editOwner, key.Owner, "record", key.Identity)
		before := cleanupStoreEvidence(t, c)
		row, err := c.NextOperatorFinishCleanup(ctx)
		if !errors.Is(err, ErrOperatorMissing) || row.ID != "" || cleanupStoreEvidence(t, c) != before {
			t.Fatalf("cleanup selected a foreign record: %q, %v", row.ID, err)
		}
	})
	t.Run("reserve-record-owner", func(t *testing.T) {
		operatorExec(t, c, editOwner, "other-runner", "record", key.Identity)
		defer operatorExec(t, c, editOwner, key.Owner, "record", key.Identity)
		refuseExact(t, func() error { return c.ReserveOperatorFinishCleanup(ctx, key, step.Receipt, target, now) })
	})
	t.Run("reserve-record-phase", func(t *testing.T) {
		operatorExec(t, c, editPhase, "reserved", nil, "record", key.Identity)
		defer operatorExec(t, c, editPhase, "observed", step.Receipt, "record", key.Identity)
		refuseExact(t, func() error { return c.ReserveOperatorFinishCleanup(ctx, key, step.Receipt, target, now) })
	})
	t.Run("reserve-wrong-action-digest", func(t *testing.T) {
		wrong := key
		wrong.Action.Digest[0] ^= 1
		refuseExact(t, func() error { return c.ReserveOperatorFinishCleanup(ctx, wrong, step.Receipt, target, now) })
	})
	if err := c.ReserveOperatorFinishCleanup(ctx, key, step.Receipt, target, now); err != nil {
		t.Fatal(err)
	}
	pinned, err := c.OperatorStep(ctx, OperatorStepKey{Action: cas, Kind: "cleanup", Identity: cas.ID + ":targets"})
	if err != nil {
		t.Fatal(err)
	}
	advance := func(name string, v int64) error {
		return c.AdvanceOperatorFinishCleanup(ctx, key, step.Receipt, pinned.Receipt, name, v)
	}
	complete := func() error { return c.CompleteOperatorFinishCleanup(ctx, key, step.Receipt, pinned.Receipt, now) }
	t.Run("revoke-before-detach", func(t *testing.T) {
		refuse(t, func() error { return advance("revoke", 1) })
	})
	t.Run("stale-record", func(t *testing.T) {
		padded := append(append([]byte(nil), step.Receipt...), '\n')
		refuse(t, func() error { return c.AdvanceOperatorFinishCleanup(ctx, key, padded, pinned.Receipt, "detach", 1) })
	})
	t.Run("advance-wrong-step-owner", func(t *testing.T) {
		const q = `UPDATE operator_action_steps SET owner=? WHERE kind='cleanup' AND identity=?`
		operatorExec(t, c, q, "other-runner", cas.ID+":detach")
		defer operatorExec(t, c, q, key.Owner, cas.ID+":detach")
		refuse(t, func() error { return advance("detach", 1) })
	})
	t.Run("stale-target", func(t *testing.T) {
		padded := append(append([]byte(nil), pinned.Receipt...), '\n')
		refuse(t, func() error { return c.AdvanceOperatorFinishCleanup(ctx, key, step.Receipt, padded, "detach", 1) })
	})
	t.Run("advance-targets-owner", func(t *testing.T) {
		operatorExec(t, c, editOwner, "other-runner", "cleanup", cas.ID+":targets")
		defer operatorExec(t, c, editOwner, key.Owner, "cleanup", cas.ID+":targets")
		refuseExact(t, func() error { return advance("detach", 1) })
	})
	t.Run("advance-targets-version", func(t *testing.T) {
		const q = "UPDATE operator_action_steps SET version=? WHERE kind='cleanup' AND identity=?"
		operatorExec(t, c, q, 2, cas.ID+":targets")
		defer operatorExec(t, c, q, 1, cas.ID+":targets")
		refuseExact(t, func() error { return advance("detach", 1) })
	})
	for _, version := range []int64{1, 2} {
		if err := advance("detach", version); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("premature-success", func(t *testing.T) { refuse(t, complete) })
	padded := append(append([]byte(nil), pinned.Receipt...), '\n')
	const editCleanupReceipt = "UPDATE operator_action_steps SET receipt=? WHERE kind='cleanup' AND identity=?"
	t.Run("advance-detach-phase", func(t *testing.T) {
		operatorExec(t, c, editPhase, "reserved", nil, "cleanup", cas.ID+":detach")
		defer operatorExec(t, c, editPhase, "observed", pinned.Receipt, "cleanup", cas.ID+":detach")
		refuseExact(t, func() error { return advance("revoke", 1) })
	})
	t.Run("advance-detach-receipt", func(t *testing.T) {
		operatorExec(t, c, editCleanupReceipt, padded, cas.ID+":detach")
		defer operatorExec(t, c, editCleanupReceipt, pinned.Receipt, cas.ID+":detach")
		refuseExact(t, func() error { return advance("revoke", 1) })
	})
	for _, version := range []int64{1, 2} {
		if err := advance("revoke", version); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("terminal-stale-record", func(t *testing.T) {
		padded := append(append([]byte(nil), step.Receipt...), '\n')
		refuse(t, func() error { return c.CompleteOperatorFinishCleanup(ctx, key, padded, pinned.Receipt, now) })
	})
	t.Run("complete-not-awaiting", func(t *testing.T) {
		// Uncertain keeps the owner and evidence, so only the state predicate
		// can refuse this otherwise complete set of observed steps.
		operatorExec(t, c, "UPDATE operator_actions SET state='uncertain' WHERE id=?", cas.ID)
		defer operatorExec(t, c, "UPDATE operator_actions SET state='awaiting-pr-confirmation' WHERE id=?", cas.ID)
		refuseExact(t, complete)
	})
	t.Run("complete-step-owner", func(t *testing.T) {
		operatorExec(t, c, editOwner, "other-runner", "cleanup", cas.ID+":revoke")
		defer operatorExec(t, c, editOwner, key.Owner, "cleanup", cas.ID+":revoke")
		refuseExact(t, complete)
	})
	t.Run("complete-record-owner", func(t *testing.T) {
		operatorExec(t, c, editOwner, "other-runner", "record", key.Identity)
		defer operatorExec(t, c, editOwner, key.Owner, "record", key.Identity)
		refuseExact(t, complete)
	})
	t.Run("complete-record-phase", func(t *testing.T) {
		operatorExec(t, c, editPhase, "reserved", nil, "record", key.Identity)
		defer operatorExec(t, c, editPhase, "observed", step.Receipt, "record", key.Identity)
		refuseExact(t, complete)
	})
	t.Run("complete-step-receipt", func(t *testing.T) {
		operatorExec(t, c, editCleanupReceipt, padded, cas.ID+":revoke")
		defer operatorExec(t, c, editCleanupReceipt, pinned.Receipt, cas.ID+":revoke")
		refuseExact(t, complete)
	})
	t.Run("complete-step-version", func(t *testing.T) {
		const q = "UPDATE operator_action_steps SET version=? WHERE kind='cleanup' AND identity=?"
		operatorExec(t, c, q, 2, cas.ID+":revoke")
		defer operatorExec(t, c, q, 3, cas.ID+":revoke")
		refuseExact(t, complete)
	})
	if err := complete(); err != nil {
		t.Fatal(err)
	}
	got, err := c.OperatorAction(ctx, cas.ID, now)
	if err != nil || got.State != "succeeded" || got.Owner != "" || got.TerminalAt != now {
		t.Fatalf("complete cleanup: %+v %v", got, err)
	}
	t.Run("repeat-terminal", func(t *testing.T) { refuse(t, complete) })
}

// The migrated fixture uses a real file. Read it directly to include columns
// and tables that cardState does not project, such as credential rows.
func cleanupStoreEvidence(t *testing.T, c *Credentials) [32]byte {
	t.Helper()
	raw, err := os.ReadFile(c.display)
	if err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(raw)
}
