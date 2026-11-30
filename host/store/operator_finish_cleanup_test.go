package store

import (
	"encoding/json"
	"errors"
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
	t.Run("stale-target", func(t *testing.T) {
		padded := append(append([]byte(nil), pinned.Receipt...), '\n')
		refuse(t, func() error { return c.AdvanceOperatorFinishCleanup(ctx, key, step.Receipt, padded, "detach", 1) })
	})
	for _, version := range []int64{1, 2} {
		if err := advance("detach", version); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("premature-success", func(t *testing.T) { refuse(t, complete) })
	for _, version := range []int64{1, 2} {
		if err := advance("revoke", version); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("terminal-stale-record", func(t *testing.T) {
		padded := append(append([]byte(nil), step.Receipt...), '\n')
		refuse(t, func() error { return c.CompleteOperatorFinishCleanup(ctx, key, padded, pinned.Receipt, now) })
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
