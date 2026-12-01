package store

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// Row 243 V4 S10c (design §4.3 F1 steps 4 and 6, §3.3 Git push): a verified read-back's one
// durable outcome is the push reservation, in one transaction, only for the awaiting action's own
// linked card whose V3 row is approved with that card's own bytes, before the card's expiry, once.
// Every refusal writes nothing (cardState). The selector offers the approved card for read-back
// until the push is reserved, and never a superseded or expired one.
func TestOperatorFinishPushReservation(t *testing.T) {
	ctx := testCtx(t)
	const approver = "ssh:mark-ssh"
	approved := func(t *testing.T) (*Credentials, OperatorCAS, OperatorFinishCard) {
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
		return c, cas, card
	}
	selected := func(t *testing.T, c *Credentials, now int64) bool {
		t.Helper()
		_, err := c.NextOperatorFinishCard(ctx, now)
		if err != nil && !errors.Is(err, ErrOperatorMissing) {
			t.Fatal(err)
		}
		return err == nil
	}
	for _, tc := range []struct {
		name   string
		owner  string
		edit   func(*OperatorCAS, *OperatorFinishCard, *string, *string, *int64)
		update string
		want   error
	}{
		{"owner", "other", nil, ``, ErrOperatorConflict},
		{"no-owner", "", nil, ``, ErrOperatorInput},
		{"generation", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _, _ *string, _ *int64) { cas.Generation-- }, ``, ErrOperatorConflict},
		{"digest-cas", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _, _ *string, _ *int64) { cas.Digest[0] ^= 1 }, ``, ErrOperatorConflict},
		{"not-awaiting", "runner", nil, `UPDATE operator_actions SET state = 'uncertain'`, ErrOperatorConflict},
		{"relinked", "runner", nil, `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, ErrOperatorConflict},
		{"card-owner", "runner", nil, `UPDATE operator_action_steps SET owner = 'other' WHERE kind = 'v3-card'`, ErrOperatorConflict},
		{"card-receipt", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _, _ *string, _ *int64) {
			card.SHA = strings.Repeat("d", 40)
		}, ``, ErrOperatorConflict},
		{"request-bytes", "runner", nil, `UPDATE verb_requests SET request = x'00'`, ErrOperatorConflict},
		{"row-digest", "runner", nil, `UPDATE verb_requests SET digest = '` + strings.Repeat("0", 64) + `'`, ErrOperatorConflict},
		{"row-challenge", "runner", nil, `UPDATE verb_requests SET challenge = '` + strings.Repeat("1", 64) + `'`, ErrOperatorConflict},
		{"row-expiry", "runner", nil, `UPDATE verb_requests SET expires_at = expires_at + 1`, ErrOperatorConflict},
		{"row-superseded", "runner", nil, `UPDATE verb_requests SET outcome = 'superseded', approved_by = NULL, artifact = NULL, decision_ref = NULL`, ErrOperatorConflict},
		{"row-missing", "runner", nil, `DELETE FROM verb_requests`, ErrOperatorConflict},
		{"approver", "runner", func(_ *OperatorCAS, _ *OperatorFinishCard, by, _ *string, _ *int64) { *by = "ssh:other" }, ``, ErrOperatorConflict},
		{"no-approver", "runner", func(_ *OperatorCAS, _ *OperatorFinishCard, by, _ *string, _ *int64) { *by = "" }, ``, ErrOperatorInput},
		{"decision", "runner", func(_ *OperatorCAS, _ *OperatorFinishCard, _, d *string, _ *int64) {
			*d = "sha256:" + strings.Repeat("e5", 32)
		}, ``, ErrOperatorConflict},
		{"no-decision", "runner", func(_ *OperatorCAS, _ *OperatorFinishCard, _, d *string, _ *int64) { *d = "" }, ``, ErrOperatorInput},
		{"expired", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _, _ *string, now *int64) { *now = card.ExpiresAt }, ``, ErrOperatorInput},
		{"before-card", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _, _ *string, now *int64) { *now = card.CreatedAt - 1 }, ``, ErrOperatorInput},
		{"reserved", "runner", nil, `INSERT INTO operator_action_steps (kind, identity, action_id, phase, version, owner, created_at)
			SELECT 'push', 'other', id, 'reserved', 1, owner, 1600 FROM operator_actions`, ErrOperatorConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, cas, card := approved(t)
			by, decision, now := approver, vrDecision, card.ExpiresAt-1
			if tc.edit != nil {
				tc.edit(&cas, &card, &by, &decision, &now)
			}
			if tc.update != "" {
				operatorExec(t, c, tc.update)
			}
			before := cardState(t, c)
			if err := c.ReserveOperatorFinishPush(ctx, cas, tc.owner, card, by, decision, now); !errors.Is(err, tc.want) || cardState(t, c) != before {
				t.Fatalf("%s: %v, want %v without a write", tc.name, err, tc.want)
			}
		})
	}
	t.Run("admitted-once", func(t *testing.T) {
		c, cas, card := approved(t)
		// S10d (judge-454 N1): at its expiry the unreserved card is offered for the expiry
		// transition (the reservation itself refuses then, row "expired").
		if !selected(t, c, card.ExpiresAt-1) || !selected(t, c, card.ExpiresAt) {
			t.Fatal("the approved card is offered for read-back while it is fresh, and for its expiry after")
		}
		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, approver, vrDecision, card.ExpiresAt-1); err != nil {
			t.Fatal(err)
		}
		var identity, phase, owner string
		var generation int64
		if err := c.db.QueryRow(`SELECT s.identity, s.phase, s.owner, a.generation FROM operator_action_steps s JOIN operator_actions a ON a.id = s.action_id
			WHERE s.kind = 'push' AND a.state = 'awaiting-pr-confirmation'`).Scan(&identity, &phase, &owner, &generation); err != nil ||
			identity != card.Request+"@"+vrDecision || phase != "reserved" || owner != "runner" || generation != cas.Generation+1 {
			t.Fatalf("push reservation: %q %q %q %d %v", identity, phase, owner, generation, err)
		}
		j, err := c.ReadOperatorFinishJournal(ctx, OperatorCAS{ID: cas.ID, Digest: cas.Digest, Generation: generation})
		if err != nil || j.Push != identity || j.OpenCheck {
			t.Fatalf("journal lost the reservation: %+v %v", j, err)
		}
		before := cardState(t, c)
		cas.Generation++
		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, approver, vrDecision, card.ExpiresAt-1); !errors.Is(err, ErrOperatorConflict) ||
			cardState(t, c) != before || selected(t, c, card.CreatedAt+20) || !selected(t, c, card.ExpiresAt) {
			t.Fatalf("a second reservation or read-back: %v", err)
		}
	})
	t.Run("foreign-push-owner", func(t *testing.T) {
		c, cas, card := approved(t)
		now := card.ExpiresAt - 1
		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, approver, vrDecision, now); err != nil {
			t.Fatal(err)
		}
		if row, err := c.NextOperatorFinishPush(ctx, now); err != nil || row.ID != cas.ID {
			t.Fatalf("own reservation not selected: %q %v", row.ID, err)
		}
		operatorExec(t, c, "UPDATE operator_action_steps SET owner='foreign-runner' WHERE kind='push'")
		before := cardState(t, c)
		if _, err := c.NextOperatorFinishPush(ctx, now); !errors.Is(err, ErrOperatorMissing) || cardState(t, c) != before {
			t.Fatalf("foreign reservation must be invisible without writing: %v", err)
		}
	})
	t.Run("superseded-not-offered", func(t *testing.T) {
		c, cas, card := cardFixture(t)
		if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
			t.Fatal(err)
		}
		vrPut(t, c, card.Row("w1"), card.CreatedAt)
		if selected(t, c, card.CreatedAt+1) {
			t.Fatal("a pending card was offered for read-back")
		}
		operatorExec(t, c, `UPDATE verb_requests SET consumed_at = 1600, outcome = 'superseded'`)
		if selected(t, c, card.CreatedAt+1) {
			t.Fatal("a superseded card was offered for read-back")
		}
	})
}

func TestFailOperatorFinishPush(t *testing.T) {
	ctx := testCtx(t)
	c, cas, card, push := admittedExpiryFixture(t)
	key := OperatorStepKey{Action: cas, Kind: "push", Identity: push, Owner: "runner", Version: 2}
	now := card.ExpiresAt + 1
	refuse := func(t *testing.T, ctx context.Context, key OperatorStepKey, want error) {
		t.Helper()
		before := cleanupStoreEvidence(t, c)
		if err := c.FailOperatorFinishPush(ctx, key, now); !errors.Is(err, want) || cleanupStoreEvidence(t, c) != before {
			t.Fatalf("rejection CAS: want %v and unchanged credentials, got %v", want, err)
		}
	}
	t.Run("admitted", func(t *testing.T) { refuse(t, ctx, key, ErrOperatorConflict) })
	if err := c.BeginOperatorFinishPush(ctx, cas, key.Owner, card, push, card.ExpiresAt-1); err != nil {
		t.Fatal(err)
	}
	t.Run("no-deadline", func(t *testing.T) { refuse(t, context.Background(), key, ErrNoDeadline) })
	t.Run("action-id", func(t *testing.T) {
		stale := key
		stale.Action.ID += "-other"
		refuse(t, ctx, stale, ErrOperatorConflict)
	})
	t.Run("digest", func(t *testing.T) {
		stale := key
		stale.Action.Digest[0] ^= 1
		refuse(t, ctx, stale, ErrOperatorConflict)
	})
	t.Run("generation", func(t *testing.T) {
		stale := key
		stale.Action.Generation--
		refuse(t, ctx, stale, ErrOperatorConflict)
	})
	t.Run("action-owner", func(t *testing.T) {
		stale := key
		stale.Owner = "other-runner"
		refuse(t, ctx, stale, ErrOperatorConflict)
	})
	t.Run("step-owner", func(t *testing.T) {
		const edit = "UPDATE operator_action_steps SET owner=? WHERE kind='push' AND identity=?"
		operatorExec(t, c, edit, "other-runner", push)
		defer operatorExec(t, c, edit, key.Owner, push)
		refuse(t, ctx, key, ErrOperatorConflict)
	})
	t.Run("step-kind", func(t *testing.T) {
		const edit = "UPDATE operator_action_steps SET kind=? WHERE kind=? AND identity=?"
		operatorExec(t, c, edit, "cleanup", "push", push)
		defer operatorExec(t, c, edit, "push", "cleanup", push)
		refuse(t, ctx, key, ErrOperatorConflict)
	})
	t.Run("step-action", func(t *testing.T) {
		other := putOperator(t, c, operatorRequest(t, c, 2, "w2", "finish"), card.CreatedAt)
		const edit = "UPDATE operator_action_steps SET action_id=? WHERE kind='push' AND identity=?"
		operatorExec(t, c, edit, other.ID, push)
		defer operatorExec(t, c, edit, cas.ID, push)
		refuse(t, ctx, key, ErrOperatorConflict)
	})
	t.Run("step-identity", func(t *testing.T) {
		stale := key
		stale.Identity += "-other"
		refuse(t, ctx, stale, ErrOperatorConflict)
	})
	t.Run("step-phase", func(t *testing.T) {
		const edit = "UPDATE operator_action_steps SET phase=? WHERE kind='push' AND identity=?"
		operatorExec(t, c, edit, "observed", push)
		defer operatorExec(t, c, edit, "reserved", push)
		refuse(t, ctx, key, ErrOperatorConflict)
	})
	t.Run("reserved-version-three", func(t *testing.T) {
		const edit = "UPDATE operator_action_steps SET version=? WHERE kind='push' AND identity=?"
		operatorExec(t, c, edit, 3, push)
		defer operatorExec(t, c, edit, key.Version, push)
		refuse(t, ctx, key, ErrOperatorConflict)
	})
	t.Run("start-with-foreign-push", func(t *testing.T) {
		// Schema permits a retained push step on an uncertain start, but
		// it forbids an awaiting start (which would need a V3 link).
		const edit = "UPDATE operator_actions SET kind=?, state=?, v3_id=? WHERE id=?"
		operatorExec(t, c, edit, "start", "uncertain", nil, cas.ID)
		defer operatorExec(t, c, edit, "finish", "awaiting-pr-confirmation", card.Request, cas.ID)
		refuse(t, ctx, key, ErrOperatorConflict)
	})
	t.Run("action-state", func(t *testing.T) {
		const edit = "UPDATE operator_actions SET state=? WHERE id=?"
		operatorExec(t, c, edit, "uncertain", cas.ID)
		defer operatorExec(t, c, edit, "awaiting-pr-confirmation", cas.ID)
		refuse(t, ctx, key, ErrOperatorConflict)
	})
	want := getOperator(t, c, cas.ID, now)
	_, steps, _ := strings.Cut(cardState(t, c), "|")
	want.State, want.Owner, want.TerminalAt, want.Generation = "failed", "", now, cas.Generation+1
	if err := c.FailOperatorFinishPush(ctx, key, now); err != nil {
		t.Fatal(err)
	}
	got := getOperator(t, c, cas.ID, now)
	_, kept, _ := strings.Cut(cardState(t, c), "|")
	if !reflect.DeepEqual(got, want) || kept != steps {
		t.Fatalf("rejection changed the wrong state: state=%s owner=%q terminal=%d generation=%d", got.State, got.Owner, got.TerminalAt, got.Generation)
	}
	before := cleanupStoreEvidence(t, c)
	if _, err := c.NextOperatorFinishPush(ctx, now); !errors.Is(err, ErrOperatorMissing) || cleanupStoreEvidence(t, c) != before {
		t.Fatalf("rejection returned to the runner: %v", err)
	}
	t.Run("again", func(t *testing.T) { refuse(t, ctx, key, ErrOperatorConflict) })
}
