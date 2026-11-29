package store

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// Row 243 V4 S11 M1 (design §3.3 Git push, judge-454 N2): the push's write-ahead dispatch record
// admits one dispatch of the awaiting action's own reserved push, before its card's expiry, once;
// every refusal writes nothing (cardState). The selector offers an admitted push only while its
// card is fresh and a dispatched one at any time (read-only reconciliation), and never an observed
// one; the journal decodes only a well-formed observed receipt.
func TestOperatorFinishPushDispatch(t *testing.T) {
	ctx := testCtx(t)
	const approver = "ssh:mark-ssh"
	reserved := func(t *testing.T) (*Credentials, OperatorCAS, OperatorFinishCard, string) {
		t.Helper()
		c, cas, card := cardFixture(t)
		if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
			t.Fatal(err)
		}
		cas.Generation++
		vrPut(t, c, card.Row("w1"), card.CreatedAt)
		if err := c.ConsumeVerbRequest(ctx, card.Request, card.Digest, kdUse, approver, []byte("sig"), vrDecision, card.CreatedAt+10); err != nil {
			t.Fatal(err)
		}
		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, approver, vrDecision, card.CreatedAt+20); err != nil {
			t.Fatal(err)
		}
		cas.Generation++
		return c, cas, card, card.Request + "@" + vrDecision
	}
	selected := func(t *testing.T, c *Credentials, now int64) bool {
		t.Helper()
		_, err := c.NextOperatorFinishPush(ctx, now)
		if err != nil && !errors.Is(err, ErrOperatorMissing) {
			t.Fatal(err)
		}
		return err == nil
	}
	for _, tc := range []struct {
		name   string
		owner  string
		edit   func(*OperatorCAS, *OperatorFinishCard, *string, *int64)
		update string
		want   error
	}{
		{"owner", "other", nil, ``, ErrOperatorConflict},
		{"no-owner", "", nil, ``, ErrOperatorInput},
		{"expired", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *string, now *int64) { *now = card.ExpiresAt }, ``, ErrOperatorInput},
		{"before-card", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *string, now *int64) { *now = card.CreatedAt - 1 }, ``, ErrOperatorInput},
		{"generation", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _ *string, _ *int64) { cas.Generation-- }, ``, ErrOperatorConflict},
		{"card-receipt", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *string, _ *int64) {
			card.SHA = strings.Repeat("d", 40)
		}, ``, ErrOperatorConflict},
		{"identity", "runner", func(_ *OperatorCAS, _ *OperatorFinishCard, id *string, _ *int64) { *id += "x" }, ``, ErrOperatorConflict},
		{"no-identity", "runner", func(_ *OperatorCAS, _ *OperatorFinishCard, id *string, _ *int64) { *id = "" }, ``, ErrOperatorInput},
		{"not-awaiting", "runner", nil, `UPDATE operator_actions SET state = 'uncertain'`, ErrOperatorConflict},
		{"dispatched", "runner", nil, `UPDATE operator_action_steps SET version = 2 WHERE kind = 'push'`, ErrOperatorConflict},
		{"step-owner", "runner", nil, `UPDATE operator_action_steps SET owner = 'other' WHERE kind = 'push'`, ErrOperatorConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, cas, card, id := reserved(t)
			now := card.ExpiresAt - 1
			if tc.edit != nil {
				tc.edit(&cas, &card, &id, &now)
			}
			if tc.update != "" {
				operatorExec(t, c, tc.update)
			}
			before := cardState(t, c)
			if err := c.BeginOperatorFinishPush(ctx, cas, tc.owner, card, id, now); !errors.Is(err, tc.want) || cardState(t, c) != before {
				t.Fatalf("%s: %v, want %v without a write", tc.name, err, tc.want)
			}
		})
	}
	t.Run("dispatched-once", func(t *testing.T) {
		c, cas, card, id := reserved(t)
		if !selected(t, c, card.ExpiresAt-1) || selected(t, c, card.ExpiresAt) {
			t.Fatal("an admitted push is offered only while its card is fresh")
		}
		if err := c.BeginOperatorFinishPush(ctx, cas, "runner", card, id, card.ExpiresAt-1); err != nil {
			t.Fatal(err)
		}
		before := cardState(t, c)
		if err := c.BeginOperatorFinishPush(ctx, cas, "runner", card, id, card.ExpiresAt-1); !errors.Is(err, ErrOperatorConflict) || cardState(t, c) != before {
			t.Fatalf("a second dispatch: %v", err)
		}
		if !selected(t, c, card.ExpiresAt) || !selected(t, c, card.ExpiresAt+3600) {
			t.Fatal("a dispatched push is offered for read-only reconciliation after its card's expiry")
		}
		pushed := OperatorFinishPushed{State: OperatorFinishPushDone, Remote: "https://github.com/fixture/approved.git", Ref: "refs/heads/world/w1", SHA: card.SHA}
		receipt, _ := json.Marshal(pushed)
		key := OperatorStepKey{Action: cas, Owner: "runner", Kind: "push", Identity: id, Version: OperatorFinishPushDispatched}
		if err := c.ObserveOperatorStep(ctx, key, receipt); err != nil {
			t.Fatal(err)
		}
		j, err := c.ReadOperatorFinishJournal(ctx, cas)
		if err != nil || j.Push != id || j.PushPhase != "observed" || j.PushKey.Version != 3 || j.Pushed != pushed || selected(t, c, card.CreatedAt+30) {
			t.Fatalf("observed push: %+v %v", j, err)
		}
		for _, bad := range []string{`{"state":"pushed","sha":"x"}`, `{"state":"dispatched","sha":"` + card.SHA + `"}`, `[`} {
			operatorExec(t, c, `UPDATE operator_action_steps SET receipt = '`+bad+`' WHERE kind = 'push'`)
			if _, err := c.ReadOperatorFinishJournal(ctx, cas); !errors.Is(err, ErrOperatorConflict) {
				t.Fatalf("malformed push receipt %s: %v", bad, err)
			}
		}
	})
}
