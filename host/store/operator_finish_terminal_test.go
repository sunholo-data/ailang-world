package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
)

func finishTerminalFixture(t *testing.T, checks ...OperatorFinishCheck) (*Credentials, OperatorStepKey, OperatorFinishCard) {
	t.Helper()
	c, key, card, err := finishTerminalFixtureWithCommit(t, (*Credentials).ReserveOperatorStep, checks...)
	if err != nil {
		t.Fatal(err)
	}
	return c, key, card
}

func finishTerminalFixtureWithCommit(t *testing.T, reserve func(*Credentials, context.Context, OperatorStepKey, int64) error, checks ...OperatorFinishCheck) (*Credentials, OperatorStepKey, OperatorFinishCard, error) {
	t.Helper()
	ctx := testCtx(t)
	c := vrStore(t)
	const now int64 = 1001
	const name = "expiry-fixture"
	signer := approvaltest.NewSigner(93)
	public := signer.PublicKey()
	if err := c.EnrolApprover(ctx, ApproverRow{Name: name, Format: "ssh", PublicKey: public.Blob, EnrolledAt: now - 2}); err != nil {
		t.Fatal(err)
	}
	req := operatorRequest(t, c, 1, "w1", "finish")
	req.Challenge = [32]byte{1}
	row := putOperator(t, c, req, now)
	cas := OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
	msg, err := approval.OperatorActionMessage(cas.Digest, req.Challenge, req.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	artifact := signer.Sign(approval.OperatorActionNamespace, msg)
	proof, err := approval.ConfirmOperatorAction(approval.OperatorConfirmInput{Action: req.Action, Challenge: req.Challenge, Artifact: artifact,
		Format: "ssh", Approver: approval.Approver{Name: name, Format: "ssh", Key: public, EnrolledAt: now - 2},
		Admit: approval.AdmitInput{Now: now, CreatedAt: req.CreatedAt, ExpiresAt: req.ExpiresAt, StoredDigest: cas.Digest, BytesDigest: cas.Digest}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.ConfirmOperatorAction(ctx, cas, artifact, storeOperatorProof{proof}, now); err != nil {
		t.Fatal(err)
	}
	owner := OperatorOwner{Nonce: "runner"}
	owner.Generation, err = c.PutOperatorHeartbeat(ctx, OperatorHeartbeat{Owner: owner, Protocol: OperatorRunnerProtocol, Build: "fixture", Readiness: "both", SeenAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.ClaimOperatorAction(ctx, cas, owner, now); err != nil {
		t.Fatal(err)
	}
	cas.Generation++
	for i, check := range checks {
		key := OperatorStepKey{Action: cas, Kind: "checks", Identity: fmt.Sprintf("%s:%02d", row.ID, i), Owner: owner.Nonce, Version: 1}
		raw, err := json.Marshal(check)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.ReserveOperatorStep(ctx, key, now); err != nil {
			t.Fatal(err)
		}
		if err := c.ObserveOperatorStep(ctx, key, raw); err != nil {
			t.Fatal(err)
		}
	}
	commit := OperatorStepKey{Action: cas, Kind: "commit", Identity: row.ID + ":" + strings.Repeat("e", 40), Owner: owner.Nonce, Version: 1}
	if err := reserve(c, ctx, commit, now); err != nil {
		return c, commit, OperatorFinishCard{}, err
	}
	sha := strings.Repeat("c", 40)
	receipt, err := json.Marshal(OperatorFinishLocalCommit{State: OperatorLocalCommitDone, SHA: sha})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.ObserveOperatorStep(ctx, commit, receipt); err != nil {
		t.Fatal(err)
	}
	verb := vrRow(t, 1, row.Episode, now)
	card := OperatorFinishCard{Request: verb.RequestID, SHA: sha, Bytes: verb.Request, Digest: verb.Digest,
		Challenge: verb.Challenge, CreatedAt: verb.CreatedAt, ExpiresAt: verb.ExpiresAt}
	if err := c.LinkOperatorFinishCard(ctx, cas, owner.Nonce, card, now); err != nil {
		t.Fatal(err)
	}
	cas.Generation++
	vrPut(t, c, card.Row(row.Episode), now)
	decision := approveExpiryVerb(t, c, verb)
	if err := c.ReserveOperatorFinishPush(ctx, cas, owner.Nonce, card, "ssh:"+name, decision, now+20); err != nil {
		t.Fatal(err)
	}
	cas.Generation++
	return c, OperatorStepKey{Action: cas, Kind: "push", Identity: card.Request + "@" + decision, Owner: owner.Nonce, Version: 1}, card, nil
}

// A terminal no-effect transition is useful as retained-preparation evidence
// only if the journal does not also carry a competing remote effect.
func TestOperatorFinishTerminalEvidence(t *testing.T) {
	ctx := testCtx(t)
	for _, state := range []string{"expired", "failed"} {
		t.Run(state, func(t *testing.T) {
			c, key, card := finishTerminalFixture(t)
			now := card.ExpiresAt
			advance := func(key OperatorStepKey) error {
				return c.ExpireOperatorFinishCard(ctx, key.Action, key.Owner, card, now)
			}
			if state == "failed" {
				if err := c.BeginOperatorFinishPush(ctx, key.Action, key.Owner, card, key.Identity, now-1); err != nil {
					t.Fatal(err)
				}
				key.Version = OperatorFinishPushDispatched
				advance = func(key OperatorStepKey) error { return c.FailOperatorFinishPush(ctx, key, now) }
			}
			refuse := func(t *testing.T, attempt OperatorStepKey) {
				t.Helper()
				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
				if state == "expired" {
					selected, err := c.NextOperatorFinishCard(ctx, now)
					if !errors.Is(err, ErrOperatorMissing) || selected.ID != "" {
						t.Errorf("conflicting effects selected for expiry: %q, %v", selected.ID, err)
					}
				}
				err := advance(attempt)
				if !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
					t.Fatalf("want conflict with action, checks, steps, credentials and V3 unchanged, got %v", err)
				}
			}
			const insert = `INSERT INTO operator_action_steps (kind,identity,action_id,phase,version,owner,created_at)
				VALUES (?, ?, ?, 'reserved', 2, ?, ?)`
			for _, kind := range []string{"label", "pull-request", "record", "cleanup", "push"} {
				t.Run(kind, func(t *testing.T) {
					id := key.Action.ID + ":conflict"
					operatorExec(t, c, insert, kind, id, key.Action.ID, key.Owner, now-1)
					defer operatorExec(t, c, "DELETE FROM operator_action_steps WHERE kind=? AND identity=?", kind, id)
					refuse(t, key)
				})
			}
			if state == "failed" {
				t.Run("approval-outcome", func(t *testing.T) {
					verb := vrGet(t, c, card.Request)
					operatorExec(t, c, `UPDATE verb_requests SET outcome='superseded',approved_by=NULL,artifact=NULL WHERE request_id=?`, card.Request)
					defer operatorExec(t, c, `UPDATE verb_requests SET outcome=?,approved_by=?,artifact=? WHERE request_id=?`,
						verb.Outcome, verb.ApprovedBy, verb.Artifact, card.Request)
					refuse(t, key)
				})
				for _, witness := range []string{"wrong-decision", "unlinked-approval"} {
					t.Run(witness, func(t *testing.T) {
						stale := key
						stale.Identity += "-wrong"
						if witness == "unlinked-approval" {
							old := vrGet(t, c, card.Request)
							other := vrRow(t, 2, old.EpisodeID, card.CreatedAt)
							vrPut(t, c, other, other.CreatedAt)
							decision := approveExpiryVerb(t, c, other)
							stale.Identity = other.RequestID + "@" + decision
							defer operatorExec(t, c, "DELETE FROM verb_requests WHERE request_id=?", other.RequestID)
						}
						const move = "UPDATE operator_action_steps SET identity=? WHERE kind='push' AND identity=?"
						operatorExec(t, c, move, stale.Identity, key.Identity)
						defer operatorExec(t, c, move, key.Identity, stale.Identity)
						refuse(t, stale)
					})
				}
			}
			t.Run("foreign-action", func(t *testing.T) {
				other := putOperator(t, c, operatorRequest(t, c, 2, "w2", "finish"), 1001)
				operatorExec(t, c, insert, "label", other.ID+":competing", other.ID, "other-runner", now-1)
				want, oldRows := getOperator(t, c, key.Action.ID, now), cardState(t, c)
				if state == "expired" {
					selected, err := c.NextOperatorFinishCard(ctx, now)
					if err != nil || !reflect.DeepEqual(selected, want) || cardState(t, c) != oldRows {
						t.Fatalf("foreign action affected expiry selection: %q, %v", selected.ID, err)
					}
				}
				want.State, want.Owner, want.TerminalAt, want.Generation = state, "", now, key.Action.Generation+1
				err := advance(key)
				got := getOperator(t, c, key.Action.ID, now)
				_, evidenceBefore, _ := strings.Cut(oldRows, "|")
				_, evidenceAfter, _ := strings.Cut(cardState(t, c), "|")
				if err != nil || !reflect.DeepEqual(got, want) || evidenceAfter != evidenceBefore ||
					!reflect.DeepEqual(getOperator(t, c, other.ID, 1001), other) {
					t.Fatalf("foreign action affected the exact terminal CAS: %+v %v", got, err)
				}
			})
		})
	}
}
