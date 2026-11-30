package store

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestOperatorFinishRemoteSteps(t *testing.T) {
	ctx := testCtx(t)
	for _, tc := range []struct {
		name, sql string
		prepare   func(*OperatorStepKey, *OperatorFinishCard, *OperatorFinishPushed, *int64, *int64)
		want      error
	}{
		{name: "normal"},
		{name: "push-not-observed", sql: "UPDATE operator_action_steps SET phase='reserved', version=2, receipt=NULL WHERE kind='push'", want: ErrOperatorConflict},
		{name: "wrong-push-version", sql: "UPDATE operator_action_steps SET version=2 WHERE kind='push'", want: ErrOperatorConflict},
		{name: "push-owner", sql: "UPDATE operator_action_steps SET owner='other' WHERE kind='push'", want: ErrOperatorConflict},
		{name: "card-owner", sql: "UPDATE operator_action_steps SET owner='other' WHERE kind='v3-card'", want: ErrOperatorConflict},
		{name: "expired", prepare: func(_ *OperatorStepKey, c *OperatorFinishCard, _ *OperatorFinishPushed, now, _ *int64) {
			*now = c.ExpiresAt
		}, want: ErrOperatorInput},
		{name: "scope-expired", prepare: func(_ *OperatorStepKey, _ *OperatorFinishCard, _ *OperatorFinishPushed, now, deadline *int64) {
			*deadline = *now
		}, want: ErrOperatorInput},
		{name: "before-creation", prepare: func(_ *OperatorStepKey, c *OperatorFinishCard, _ *OperatorFinishPushed, now, _ *int64) {
			*now = c.CreatedAt - 1
		}, want: ErrOperatorInput},
		{name: "kind", prepare: func(k *OperatorStepKey, _ *OperatorFinishCard, _ *OperatorFinishPushed, _, _ *int64) {
			k.Kind = "record"
		}, want: ErrOperatorInput},
		{name: "before-reserve", prepare: func(k *OperatorStepKey, _ *OperatorFinishCard, _ *OperatorFinishPushed, _, _ *int64) {
			k.Version = 2
		}, want: ErrOperatorConflict},
		{name: "generation", prepare: func(k *OperatorStepKey, _ *OperatorFinishCard, _ *OperatorFinishPushed, _, _ *int64) {
			k.Action.Generation--
		}, want: ErrOperatorConflict},
		{name: "receipt", prepare: func(_ *OperatorStepKey, _ *OperatorFinishCard, p *OperatorFinishPushed, _, _ *int64) {
			p.Remote += "/other"
		}, want: ErrOperatorConflict},
		{name: "card", prepare: func(_ *OperatorStepKey, c *OperatorFinishCard, _ *OperatorFinishPushed, _, _ *int64) {
			c.ExpiresAt++
		}, want: ErrOperatorConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, cas, card := cardFixture(t)
			if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
				t.Fatal(err)
			}
			cas.Generation++
			const approver = "ssh:mark-ssh"
			vrPut(t, c, card.Row("w1"), card.CreatedAt)
			if err := c.ConsumeVerbRequest(ctx, card.Request, card.Digest, kdUse, approver, []byte("sig"), vrDecision, card.CreatedAt+10); err != nil {
				t.Fatal(err)
			}
			now, deadline := card.CreatedAt+20, card.ExpiresAt+10
			if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, approver, vrDecision, now); err != nil {
				t.Fatal(err)
			}
			cas.Generation++
			key := OperatorStepKey{Action: cas, Owner: "runner", Kind: "push", Identity: card.Request + "@" + vrDecision, Version: 2}
			if err := c.BeginOperatorFinishPush(ctx, cas, key.Owner, card, key.Identity, now); err != nil {
				t.Fatal(err)
			}
			pushed := OperatorFinishPushed{State: OperatorFinishPushDone, Remote: "https://github.com/fixture/repo.git", Ref: "refs/heads/ep1", SHA: card.SHA}
			raw, _ := json.Marshal(pushed)
			if err := c.ObserveOperatorStep(ctx, key, raw); err != nil {
				t.Fatal(err)
			}
			key.Kind, key.Version = "pull-request", 1
			if tc.sql != "" {
				operatorExec(t, c, tc.sql)
			}
			if tc.prepare != nil {
				tc.prepare(&key, &card, &pushed, &now, &deadline)
			}
			before := cardState(t, c)
			got := c.AdvanceOperatorFinishRemote(ctx, key, card, pushed, now, deadline)
			if !errors.Is(got, tc.want) || tc.want != nil && cardState(t, c) != before {
				t.Fatalf("remote reservation: %v, want %v", got, tc.want)
			}
			if tc.want != nil {
				return
			}
			if row, err := c.NextOperatorFinishRemote(ctx, now); err != nil || row.ID != cas.ID {
				t.Fatalf("fresh observed push not selected: %q %v", row.ID, err)
			}
			if _, err := c.NextOperatorFinishRemote(ctx, card.ExpiresAt); !errors.Is(err, ErrOperatorMissing) {
				t.Fatalf("expired undispatched PR selected: %v", err)
			}
			key.Version = 2
			if err := c.AdvanceOperatorFinishRemote(ctx, key, card, pushed, now+1, deadline); err != nil {
				t.Fatal(err)
			}
			var dispatchedAt int64
			if err := c.db.QueryRowContext(ctx, "SELECT created_at FROM operator_action_steps WHERE kind='pull-request'").Scan(&dispatchedAt); err != nil || dispatchedAt != now+1 {
				t.Fatalf("dispatch time: %d %v", dispatchedAt, err)
			}
			before = cardState(t, c)
			if err := c.AdvanceOperatorFinishRemote(ctx, key, card, pushed, now, deadline); !errors.Is(err, ErrOperatorConflict) || cardState(t, c) != before {
				t.Fatalf("re-dispatch: %v", err)
			}
			if row, err := c.NextOperatorFinishRemote(ctx, card.ExpiresAt); err != nil || row.ID != cas.ID {
				t.Fatalf("dispatched PR was not selected for reconciliation: %q %v", row.ID, err)
			}
			pr := OperatorFinishPR{ID: "PR_fixture", State: "MERGED", Number: 8, URL: "https://github.com/fixture/repo/pull/8"}
			raw, _ = json.Marshal(pr)
			if err := c.ObserveOperatorStep(ctx, key, raw); err != nil {
				t.Fatal(err)
			}
			j, err := c.ReadOperatorFinishJournal(ctx, cas)
			if err != nil || j.PRPending || j.PR != pr || j.PR.Href("other/repo") != "" || j.PR.Href("fixture/repo") != pr.URL {
				t.Fatalf("observed PR identity or link: %+v %v", j, err)
			}
			if _, err := c.NextOperatorFinishRemote(ctx, now); !errors.Is(err, ErrOperatorMissing) {
				t.Fatalf("completed PR selected again: %v", err)
			}
		})
	}
}
