package store

import (
	"errors"
	"strings"
	"testing"
)

// Row 243 V4 S10d (design §3.3 "Awaiting PR confirmation ... expires/cancels", judge-454 N1): an
// awaiting action whose linked card expired before its push was reserved is offered once for the
// expiry transition and becomes expired at the card's own expiry with its owner released. The
// commit, the v3-card step, v3_id and the V3 row are kept, the linked card can no longer be
// consumed. A linked admitted push can also expire before dispatch. Every refusal writes nothing (cardState).
func TestOperatorFinishCardExpiry(t *testing.T) {
	ctx := testCtx(t)
	linked := func(t *testing.T, approve bool) (*Credentials, OperatorCAS, OperatorFinishCard) {
		t.Helper()
		c, cas, card := cardFixture(t)
		if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
			t.Fatal(err)
		}
		cas.Generation++
		vrPut(t, c, card.Row("w1"), card.CreatedAt)
		if approve {
			if err := c.ConsumeVerbRequest(ctx, card.Request, card.Digest, kdUse, "ssh:mark-ssh", []byte("sig"), vrDecision, card.CreatedAt+10); err != nil {
				t.Fatal(err)
			}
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
		edit   func(*OperatorCAS, *OperatorFinishCard, *int64)
		update string
		want   error
	}{
		{"fresh", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, now *int64) { *now = card.ExpiresAt - 1 }, ``, ErrOperatorInput},
		{"owner", "other", nil, ``, ErrOperatorConflict},
		{"no-owner", "", nil, ``, ErrOperatorInput},
		{"generation", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _ *int64) { cas.Generation-- }, ``, ErrOperatorConflict},
		{"digest-cas", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _ *int64) { cas.Digest[0] ^= 1 }, ``, ErrOperatorConflict},
		{"not-awaiting", "runner", nil, `UPDATE operator_actions SET state = 'uncertain'`, ErrOperatorConflict},
		{"relinked", "runner", nil, `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, ErrOperatorConflict},
		{"card-owner", "runner", nil, `UPDATE operator_action_steps SET owner = 'other' WHERE kind = 'v3-card'`, ErrOperatorConflict},
		{"card-receipt", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *int64) { card.SHA = strings.Repeat("d", 40) }, ``, ErrOperatorConflict},
		{"card-request", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *int64) { card.Request = "vr-00000000000000ff" }, ``, ErrOperatorConflict},
		{"reserved", "runner", nil, `INSERT INTO operator_action_steps (kind, identity, action_id, phase, version, owner, created_at)
			SELECT 'push', 'other', id, 'reserved', 1, owner, 1600 FROM operator_actions`, ErrOperatorConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, cas, card := linked(t, true)
			now := card.ExpiresAt
			if tc.edit != nil {
				tc.edit(&cas, &card, &now)
			}
			if tc.update != "" {
				operatorExec(t, c, tc.update)
			}
			before := cardState(t, c)
			if err := c.ExpireOperatorFinishCard(ctx, cas, tc.owner, card, now); !errors.Is(err, tc.want) || cardState(t, c) != before {
				t.Fatalf("%s: %v, want %v without a write", tc.name, err, tc.want)
			}
		})
	}
	for _, approve := range []bool{false, true} {
		name := map[bool]string{false: "expired-pending", true: "expired-confirmed"}[approve]
		t.Run(name, func(t *testing.T) {
			c, cas, card := linked(t, approve)
			if selected(t, c, card.ExpiresAt-1) != approve || !selected(t, c, card.ExpiresAt) {
				t.Fatal("the expired card is offered for its transition, the fresh one only once approved")
			}
			v3Before := vrState(t, c)
			if err := c.ExpireOperatorFinishCard(ctx, cas, "runner", card, card.ExpiresAt+5); err != nil {
				t.Fatal(err)
			}
			row, err := c.OperatorAction(ctx, cas.ID, card.ExpiresAt+5)
			var steps, kept int
			if err := c.db.QueryRow(`SELECT count(*), count(CASE WHEN kind IN ('commit','v3-card') THEN 1 END) FROM operator_action_steps
				WHERE kind <> 'operation'`).Scan(&steps, &kept); err != nil {
				t.Fatal(err)
			}
			if err != nil || row.State != "expired" || row.Owner != "" || row.TerminalAt != card.ExpiresAt || row.V3ID != card.Request ||
				row.Generation != cas.Generation+1 || steps != 2 || kept != 2 || vrState(t, c) != v3Before {
				t.Fatalf("expiry transition: %+v %v steps %d/%d", row, err, steps, kept)
			}
			j, err := c.ReadOperatorFinishJournal(ctx, OperatorCAS{ID: cas.ID, Digest: cas.Digest, Generation: row.Generation})
			if err != nil || j.Commit.SHA != card.SHA || j.Push != "" {
				t.Fatalf("the expired action lost its commit: %+v %v", j, err)
			}
			if err := c.OperatorCardLive(ctx, card.Request); !errors.Is(err, ErrOperatorCardUnlinked) {
				t.Fatalf("an expired action's card is still live: %v", err)
			}
			var path string
			if err := c.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name = 'main'`).Scan(&path); err != nil {
				t.Fatal(err)
			}
			owner, err := ReadOperatorEpisodeOwner(ctx, path, "w1")
			if err != nil || owner != "" || selected(t, c, card.ExpiresAt+6) {
				t.Fatalf("the episode is still held or the action re-offered: %q %v", owner, err)
			}
			before := cardState(t, c)
			if err := c.ExpireOperatorFinishCard(ctx, OperatorCAS{ID: cas.ID, Digest: cas.Digest, Generation: row.Generation}, "runner", card,
				card.ExpiresAt+6); !errors.Is(err, ErrOperatorConflict) || cardState(t, c) != before {
				t.Fatalf("a second expiry: %v", err)
			}
		})
	}
	t.Run("admitted-offered-only-at-expiry", func(t *testing.T) {
		c, cas, card := linked(t, true)
		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, "ssh:mark-ssh", vrDecision, card.ExpiresAt-1); err != nil {
			t.Fatal(err)
		}
		if selected(t, c, card.ExpiresAt-1) || !selected(t, c, card.ExpiresAt) || !selected(t, c, card.ExpiresAt+600) {
			t.Fatal("the admitted push must be offered for expiry only after its card expires")
		}
	})
}
