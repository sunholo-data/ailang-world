package store

import (
	"encoding/hex"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/hashref"
)

// Link the canonical card and admit a push through the real store. The route
// worker separately proves that the decision object comes from a signed V3
// ceremony. This fixture starts at the credential-store consume boundary.
func admittedExpiryFixture(t *testing.T) (*Credentials, OperatorCAS, OperatorFinishCard, string) {
	t.Helper()
	ctx := testCtx(t)
	c, cas, card := cardFixture(t)
	const owner, name = "runner", "expiry-fixture"
	signer := approvaltest.NewSigner(93)
	use := ApproverUse{Name: name, Format: "ssh", PublicKey: signer.PublicKey().Blob}
	if err := c.EnrolApprover(ctx, ApproverRow{Name: name, Format: use.Format, PublicKey: use.PublicKey, EnrolledAt: card.CreatedAt}); err != nil {
		t.Fatal(err)
	}
	if err := c.LinkOperatorFinishCard(ctx, cas, owner, card, card.CreatedAt); err != nil {
		t.Fatal(err)
	}
	cas.Generation++
	vrPut(t, c, card.Row("w1"), card.CreatedAt)
	by := use.Format + ":" + use.Name
	decision := approveExpiryVerb(t, c, card.Row("w1"))
	if err := c.ReserveOperatorFinishPush(ctx, cas, owner, card, by, decision, card.CreatedAt+20); err != nil {
		t.Fatal(err)
	}
	cas.Generation++
	return c, cas, card, card.Request + "@" + decision
}

func approveExpiryVerb(t *testing.T, c *Credentials, row VerbRequestRow) string {
	t.Helper()
	ctx := testCtx(t)
	signer := approvaltest.NewSigner(93)
	use := ApproverUse{Name: "expiry-fixture", Format: "ssh", PublicKey: signer.PublicKey().Blob}
	digest, _ := hex.DecodeString(row.Digest)
	challenge, _ := hex.DecodeString(row.Challenge)
	msg, err := approval.VerbMessage([32]byte(digest), [32]byte(challenge), row.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	artifact := signer.Sign(approval.VerbNamespace, msg)
	decision := hashref.SumSHA256(artifact).String()
	by := use.Format + ":" + use.Name
	if err := c.ConsumeVerbRequest(ctx, row.RequestID, row.Digest, use, by, artifact, decision, row.CreatedAt+10); err != nil {
		t.Fatal(err)
	}
	return decision
}

func TestOperatorFinishAdmittedExpiry(t *testing.T) {
	ctx := testCtx(t)
	t.Run("admitted", func(t *testing.T) {
		c, cas, card, push := admittedExpiryFixture(t)
		now := card.ExpiresAt
		before := cleanupStoreEvidence(t, c)
		selected, err := c.NextOperatorFinishCard(ctx, now)
		if err != nil || selected.ID != cas.ID || selected.Generation != cas.Generation || cleanupStoreEvidence(t, c) != before {
			t.Fatalf("expired admitted push was not selected without a write: %+v %v", selected, err)
		}
		if _, err := c.NextOperatorFinishPush(ctx, now); !errors.Is(err, ErrOperatorMissing) || cleanupStoreEvidence(t, c) != before {
			t.Fatalf("expired admitted push was offered for dispatch: %v", err)
		}
		j, err := c.ReadOperatorFinishJournal(ctx, cas)
		if err != nil || j.Commit.SHA != card.SHA || j.Push != push || j.PushKey.Version != 1 || j.PushPhase != "reserved" {
			t.Fatalf("missing admitted evidence: %+v %v", j, err)
		}
		cardKey := OperatorStepKey{Action: cas, Kind: "v3-card", Identity: card.Request}
		frozen, err := c.OperatorStep(ctx, cardKey)
		if err != nil {
			t.Fatal(err)
		}
		stepsBefore := cardState(t, c)
		_, stepsBefore, _ = strings.Cut(stepsBefore, "|")
		if err := c.ExpireOperatorFinishCard(ctx, cas, "runner", card, now); err != nil {
			t.Fatalf("expiry refused a linked v1 reservation: %v", err)
		}

		want := selected
		want.State, want.Owner, want.TerminalAt, want.Generation = "expired", "", now, cas.Generation+1
		row, err := c.OperatorAction(ctx, cas.ID, now)
		_, stepsAfter, _ := strings.Cut(cardState(t, c), "|")
		if err != nil || !reflect.DeepEqual(row, want) || stepsAfter != stepsBefore {
			t.Fatalf("expiry changed the wrong rows: %+v %v", row, err)
		}
		cas.Generation++
		cardKey.Action = cas
		kept, err := c.OperatorStep(ctx, cardKey)
		after, journalErr := c.ReadOperatorFinishJournal(ctx, cas)
		j.CommitKey.Action, j.PushKey.Action = cas, cas
		if err != nil || journalErr != nil || !reflect.DeepEqual(frozen, kept) || !reflect.DeepEqual(after, j) {
			t.Fatalf("expiry lost durable evidence: %+v %v %v", after, err, journalErr)
		}
	})
	t.Run("approved-unlinked-request", func(t *testing.T) {
		c, cas, card, push := admittedExpiryFixture(t)
		other := vrRow(t, 2, "w1", card.CreatedAt)
		vrPut(t, c, other, other.CreatedAt)
		decision := approveExpiryVerb(t, c, other)
		operatorExec(t, c, "UPDATE operator_action_steps SET identity=? WHERE kind='push' AND identity=?", other.RequestID+"@"+decision, push)
		before := cleanupStoreEvidence(t, c)
		if row, err := c.NextOperatorFinishCard(ctx, card.ExpiresAt); !errors.Is(err, ErrOperatorMissing) || row.ID != "" || cleanupStoreEvidence(t, c) != before {
			t.Fatalf("expiry selected the push of an unlinked approval: %q, %v", row.ID, err)
		}
		if err := c.ExpireOperatorFinishCard(ctx, cas, "runner", card, card.ExpiresAt); !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before {
			t.Fatalf("expiry crossed the unlinked approval: %v", err)
		}
	})
	for _, tc := range []struct{ name, edit string }{
		{"wrong-owner", "UPDATE operator_action_steps SET owner='other' WHERE kind='push'"},
		{"wrong-identity", "UPDATE operator_action_steps SET identity=identity||'-other' WHERE kind='push'"},
		{"observed-v1", "UPDATE operator_action_steps SET phase='observed' WHERE kind='push'"},
		{"non-approved-decision", "UPDATE verb_requests SET outcome='superseded',approved_by=NULL,artifact=NULL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, cas, card, _ := admittedExpiryFixture(t)
			operatorExec(t, c, tc.edit)
			before := cleanupStoreEvidence(t, c)
			if _, err := c.NextOperatorFinishCard(ctx, card.ExpiresAt); !errors.Is(err, ErrOperatorMissing) || cleanupStoreEvidence(t, c) != before {
				t.Fatalf("malformed reservation was selected: %v", err)
			}
			if err := c.ExpireOperatorFinishCard(ctx, cas, "runner", card, card.ExpiresAt); !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before {
				t.Fatalf("expiry crossed the malformed reservation: %v", err)
			}
		})
	}
}

func TestOperatorFinishExpiryDispatchRace(t *testing.T) {
	ctx := testCtx(t)
	for _, order := range []string{"dispatch-wins", "expiry-wins", "concurrent"} {
		t.Run(order, func(t *testing.T) {
			c, cas, card, push := admittedExpiryFixture(t)
			dispatch := func() error { return c.BeginOperatorFinishPush(ctx, cas, "runner", card, push, card.ExpiresAt-1) }
			expire := func() error { return c.ExpireOperatorFinishCard(ctx, cas, "runner", card, card.ExpiresAt) }
			var dispatchErr, expiryErr error
			var beforeLoser [32]byte
			switch order {
			case "dispatch-wins":
				dispatchErr = dispatch()
				beforeLoser = cleanupStoreEvidence(t, c)
				expiryErr = expire()
			case "expiry-wins":
				expiryErr = expire()
				beforeLoser = cleanupStoreEvidence(t, c)
				dispatchErr = dispatch()
			case "concurrent":
				start := make(chan struct{})
				dispatched, expired := make(chan error, 1), make(chan error, 1)
				go func() { <-start; dispatched <- dispatch() }()
				go func() { <-start; expired <- expire() }()
				close(start)
				dispatchErr, expiryErr = <-dispatched, <-expired
			}
			if order != "concurrent" && cleanupStoreEvidence(t, c) != beforeLoser {
				t.Fatal("the losing CAS changed the store")
			}
			if dispatchErr == nil && errors.Is(expiryErr, ErrOperatorConflict) {
				if order == "expiry-wins" {
					t.Fatal("dispatch crossed a completed expiry")
				}
				before := cleanupStoreEvidence(t, c)
				if _, err := c.NextOperatorFinishCard(ctx, card.ExpiresAt); !errors.Is(err, ErrOperatorMissing) || cleanupStoreEvidence(t, c) != before {
					t.Fatalf("card selector revisited the dispatched push: %v", err)
				}
				if got, err := c.NextOperatorFinishPush(ctx, card.ExpiresAt); err != nil || got.ID != cas.ID || cleanupStoreEvidence(t, c) != before {
					t.Fatalf("read-only reconciliation was lost: %+v %v", got, err)
				}
				if err := expire(); !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before {
					t.Fatalf("expiry crossed the dispatch: %v", err)
				}
				return
			}
			if expiryErr != nil || !errors.Is(dispatchErr, ErrOperatorConflict) || order == "dispatch-wins" {
				t.Fatalf("want exactly one winner, expiry=%v dispatch=%v", expiryErr, dispatchErr)
			}
			before := cleanupStoreEvidence(t, c)
			row, err := c.OperatorAction(ctx, cas.ID, card.ExpiresAt)
			if err != nil || row.State != "expired" || row.Owner != "" || row.Generation != cas.Generation+1 {
				t.Fatalf("expiry winner lost its terminal row: %+v %v", row, err)
			}
			final := cas
			final.Generation++
			j, err := c.ReadOperatorFinishJournal(ctx, final)
			if err != nil || j.PushKey.Version != 1 || j.PushPhase != "reserved" || j.Push != push {
				t.Fatalf("expiry winner lost the undispatched receipt: %+v %v", j, err)
			}
			if err := dispatch(); !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before {
				t.Fatalf("dispatch crossed expiry: %v", err)
			}
		})
	}
}
