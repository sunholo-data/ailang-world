package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/hashref"
)

func retainedFinishFixture(t *testing.T, failed bool) (*Credentials, OperatorActionRow, OperatorFinishCard, OperatorStepKey) {
	t.Helper()
	ctx := testCtx(t)
	checks := []OperatorFinishCheck{
		{Name: "first", Result: "passed", Ref: hashref.SumSHA256([]byte("first")).String(), Entry: 2},
		{Name: "second", Result: "passed", Ref: hashref.SumSHA256([]byte("second")).String(), Entry: 3},
	}
	c, key, card := finishTerminalFixture(t, checks...)
	now := card.ExpiresAt
	if failed {
		if err := c.BeginOperatorFinishPush(ctx, key.Action, key.Owner, card, key.Identity, now-1); err != nil {
			t.Fatal(err)
		}
		key.Version = OperatorFinishPushDispatched
		if err := c.FailOperatorFinishPush(ctx, key, now); err != nil {
			t.Fatal(err)
		}
	} else if err := c.ExpireOperatorFinishCard(ctx, key.Action, key.Owner, card, now); err != nil {
		t.Fatal(err)
	}
	return c, getOperator(t, c, key.Action.ID, now), card, key
}

func TestOperatorFinishRetainedSource(t *testing.T) {
	for _, stepCount := range []int{32, 33} {
		t.Run(fmt.Sprintf("step-cap-%d", stepCount), func(t *testing.T) {
			ctx := testCtx(t)
			checks := make([]OperatorFinishCheck, stepCount-1)
			for i := range checks {
				name := fmt.Sprintf("check-%02d", i)
				checks[i] = OperatorFinishCheck{Name: name, Result: "passed", Ref: hashref.SumSHA256([]byte(name)).String(), Entry: int64(i + 2)}
			}
			reserve := func(c *Credentials, ctx context.Context, key OperatorStepKey, now int64) error {
				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
				err := c.ReserveOperatorStep(ctx, key, now)
				if err != nil && (cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows) {
					t.Fatal("commit reservation refused after changing evidence")
				}
				return err
			}
			c, key, card, err := finishTerminalFixtureWithCommit(t, reserve, checks...)
			// A widened writer can make the oversized source reach the read-side fence.
			if stepCount == 33 && errors.Is(err, ErrOperatorConflict) {
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := c.ExpireOperatorFinishCard(ctx, key.Action, key.Owner, card, card.ExpiresAt); err != nil {
				t.Fatal(err)
			}
			var persisted int
			if err := c.db.QueryRowContext(ctx, `SELECT count(*) FROM operator_action_steps WHERE action_id=? AND kind IN ('checks','commit')`, key.Action.ID).Scan(&persisted); err != nil || persisted != stepCount {
				t.Fatalf("want %d durable carried steps, got %d: %v", stepCount, persisted, err)
			}
			prior := getOperator(t, c, key.Action.ID, card.ExpiresAt)
			before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
			ref, selected, journal, err := c.OperatorFinishRetained(ctx, prior.Episode)
			unchanged := cleanupStoreEvidence(t, c) == before && cardState(t, c) == rows && reflect.DeepEqual(selected, prior)
			if stepCount == 33 {
				if !errors.Is(err, ErrOperatorConflict) || ref != (OperatorFinishSuccessor{}) ||
					!reflect.DeepEqual(journal, OperatorFinishJournal{}) || !unchanged {
					t.Fatalf("33 carried steps did not refuse with unchanged evidence: %v", err)
				}
			} else if err != nil || ref.Action.ID != prior.ID || ref.SHA != card.SHA ||
				journal.Commit.SHA != card.SHA || !reflect.DeepEqual(journal.Checks, checks) || !unchanged {
				t.Fatalf("32 carried steps lost their exact retained evidence: %v", err)
			}
		})
	}
	for _, state := range []string{"expired", "failed"} {
		t.Run(state, func(t *testing.T) {
			ctx := testCtx(t)
			c, prior, card, push := retainedFinishFixture(t, state == "failed")
			read := func() (OperatorFinishSuccessor, OperatorActionRow, OperatorFinishJournal, error) {
				return c.OperatorFinishRetained(ctx, prior.Episode)
			}
			pass := func(t *testing.T) {
				t.Helper()
				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
				ref, row, journal, err := read()
				want := OperatorCAS{ID: prior.ID, Digest: [32]byte(prior.Digest), Generation: prior.Generation}
				if err != nil || ref.Action != want || ref.SHA != card.SHA || !reflect.DeepEqual(row, prior) ||
					journal.Commit.SHA != card.SHA || len(journal.Checks) != 2 || journal.Checks[0].Name != "first" ||
					journal.Checks[1].Name != "second" || journal.Push != "" || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
					t.Fatalf("read-only proof did not keep exact retained evidence: %v %+v", err, journal)
				}
			}
			t.Run("accepted", pass)
			t.Run("last-kind-boundary", func(t *testing.T) {
				// Exchange only the kinds of the first check and the last commit.
				// Both contain the original writer's receipts and exact identities.
				c, row, _, _ := retainedFinishFixture(t, state == "failed")
				operatorExec(t, c, `UPDATE operator_action_steps SET kind=CASE kind WHEN 'commit' THEN 'checks' ELSE 'commit' END
					WHERE action_id=? AND (kind='commit' OR kind='checks' AND identity=?)`, row.ID, row.ID+":00")
				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
				ref, selected, _, err := c.OperatorFinishRetained(ctx, row.Episode)
				if !errors.Is(err, ErrOperatorConflict) || selected.ID != row.ID || ref != (OperatorFinishSuccessor{}) ||
					cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
					t.Fatalf("the exchanged boundary did not refuse with unchanged evidence: %q %+v %v", selected.ID, ref, err)
				}
			})

			for _, row := range []struct {
				name, query string
				args        []any
				want        error
			}{
				{"succeeded", "UPDATE operator_actions SET state='succeeded' WHERE id=?", []any{prior.ID}, ErrOperatorConflict},
				{"uncertain", "UPDATE operator_actions SET state='uncertain',owner='runner',terminal_at=NULL WHERE id=?", []any{prior.ID}, ErrOperatorConflict},
				{"cancelled", "UPDATE operator_actions SET state='cancelled' WHERE id=?", []any{prior.ID}, ErrOperatorConflict},
				{"cancelled-no-commit", "UPDATE operator_actions SET state='cancelled' WHERE id=?; DELETE FROM operator_action_steps WHERE kind='commit'", []any{prior.ID}, ErrOperatorMissing},
				{"card-identity", "UPDATE operator_action_steps SET identity='vr-0000000000000099' WHERE action_id=? AND kind='v3-card'", []any{prior.ID}, ErrOperatorConflict},
				{"other-v3-id", "UPDATE operator_actions SET v3_id='vr-0000000000000099' WHERE id=?", []any{prior.ID}, ErrOperatorConflict},
				{"digest", "UPDATE operator_actions SET digest=zeroblob(32) WHERE id=?", []any{prior.ID}, ErrOperatorConflict},
				{"review", "UPDATE operator_actions SET review=zeroblob(32) WHERE id=?", []any{prior.ID}, ErrOperatorConflict},
				{"card-version", "UPDATE operator_action_steps SET version=2 WHERE action_id=? AND kind='v3-card'", []any{prior.ID}, ErrOperatorConflict},
				{"check-owner", "UPDATE operator_action_steps SET owner='other' WHERE action_id=? AND kind='checks'", []any{prior.ID}, ErrOperatorConflict},
				{"check-order", "UPDATE operator_action_steps SET identity=identity||'-other' WHERE action_id=? AND kind='checks'", []any{prior.ID}, ErrOperatorConflict},
				{"check-result", "UPDATE operator_action_steps SET receipt=json_set(receipt,'$.result','failed') WHERE action_id=? AND kind='checks'", []any{prior.ID}, ErrOperatorConflict},
				{"check-phase", "UPDATE operator_action_steps SET phase='reserved',receipt=NULL WHERE action_id=? AND kind='checks'", []any{prior.ID}, ErrOperatorConflict},
				{"commit-sha", "UPDATE operator_action_steps SET receipt=json_set(receipt,'$.sha',?) WHERE action_id=? AND kind='commit'", []any{strings.Repeat("a", 40), prior.ID}, ErrOperatorConflict},
				{"push-owner", "UPDATE operator_action_steps SET owner='other' WHERE kind='push' AND identity=?", []any{push.Identity}, ErrOperatorConflict},
				{"wrong-decision", "UPDATE operator_action_steps SET identity=identity||'-other' WHERE kind='push' AND identity=?", []any{push.Identity}, ErrOperatorConflict},
				{"wrong-verb-bytes", "UPDATE verb_requests SET request=? WHERE request_id=?", []any{vrRow(t, 3, prior.Episode, card.CreatedAt).Request, card.Request}, ErrOperatorConflict},
				{"wrong-verb-digest", "UPDATE verb_requests SET digest=? WHERE request_id=?", []any{strings.Repeat("f", 64), card.Request}, ErrOperatorConflict},
				{"wrong-verb-challenge", "UPDATE verb_requests SET challenge=? WHERE request_id=?", []any{strings.Repeat("f", 64), card.Request}, ErrOperatorConflict},
				{"wrong-verb-episode", "UPDATE verb_requests SET episode_id='elsewhere' WHERE request_id=?", []any{card.Request}, ErrOperatorConflict},
				{"wrong-verb-created", "UPDATE verb_requests SET created_at=created_at-1 WHERE request_id=?", []any{card.Request}, ErrOperatorConflict},
				{"wrong-verb-expiry", "UPDATE verb_requests SET expires_at=expires_at+1 WHERE request_id=?", []any{card.Request}, ErrOperatorConflict},
				{"wrong-version", "UPDATE operator_action_steps SET version=3-version WHERE kind='push' AND identity=?", []any{push.Identity}, ErrOperatorConflict},
				{"later", "INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at) VALUES('label','unexpected',?,'reserved',2,?,?)", []any{prior.ID, push.Owner, card.CreatedAt}, ErrOperatorConflict},
				{"sibling-push", "INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at) VALUES('push','unexpected',?,'reserved',2,?,?)", []any{prior.ID, push.Owner, card.CreatedAt}, ErrOperatorConflict},
				{"wrong-outcome", "UPDATE verb_requests SET outcome='superseded',approved_by=NULL,artifact=NULL WHERE request_id=?", []any{card.Request}, ErrOperatorConflict},
				{"push-phase", "UPDATE operator_action_steps SET phase='observed' WHERE kind='push' AND identity=?", []any{push.Identity}, ErrOperatorConflict},
				{"check-version", "UPDATE operator_action_steps SET version=3 WHERE action_id=? AND kind='checks'", []any{prior.ID}, ErrOperatorConflict},
				{"card-receipt", "UPDATE operator_action_steps SET receipt=json_set(receipt,'$.request','vr-0000000000000099') WHERE action_id=? AND kind='v3-card'", []any{prior.ID}, ErrOperatorConflict},
				{"commit-order", "UPDATE operator_action_steps SET identity=identity||'-other' WHERE action_id=? AND kind='commit'", []any{prior.ID}, ErrOperatorConflict},
				{"wrong-episode", "UPDATE operator_actions SET episode_id='elsewhere' WHERE id=?", []any{prior.ID}, ErrOperatorMissing},
			} {
				t.Run(row.name, func(t *testing.T) {
					c, _, _, _ := retainedFinishFixture(t, state == "failed")
					operatorExec(t, c, row.query, row.args...)
					before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
					ref, _, _, err := c.OperatorFinishRetained(ctx, prior.Episode)
					if !errors.Is(err, row.want) || ref != (OperatorFinishSuccessor{}) ||
						cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
						t.Fatalf("retained source refusal changed evidence: got %v, want %v", err, row.want)
					}
				})
			}
			t.Run("source-id", func(t *testing.T) {
				c, current, _, _ := retainedFinishFixture(t, state == "failed")
				a, err := approval.DecodeOperatorAction(current.Action)
				if err != nil {
					t.Fatal(err)
				}
				a.ID = "oa-" + strings.Repeat("e", 32)
				wire, err := approval.CanonicalOperatorAction(a)
				if err != nil {
					t.Fatal(err)
				}
				digest, err := approval.OperatorSignatureDigest(a)
				if err != nil {
					t.Fatal(err)
				}
				operatorExec(t, c, "UPDATE operator_actions SET action=?,digest=? WHERE id=?", wire, digest[:], prior.ID)
				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
				_, _, _, err = c.OperatorFinishRetained(ctx, prior.Episode)
				if !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
					t.Fatalf("mismatched source identity changed evidence or passed: %v", err)
				}
			})
			if state == "expired" {
				t.Run("newer-boundary", func(t *testing.T) {
					c, earlier, _, _ := retainedFinishFixture(t, false)
					req := operatorRequest(t, c, 2, prior.Episode, "finish")
					req.Action.Review = "a newer finish"
					req.CreatedAt, req.ExpiresAt = card.ExpiresAt-20, card.ExpiresAt+580
					newer := putOperator(t, c, req, card.ExpiresAt)
					operatorExec(t, c, "UPDATE operator_actions SET state='succeeded',terminal_at=? WHERE id=?", earlier.TerminalAt-1, newer.ID)
					operatorExec(t, c, `INSERT INTO operator_action_steps (kind,identity,action_id,phase,version,owner,created_at,receipt)
						SELECT kind,?, ?, phase,version,owner,created_at,receipt FROM operator_action_steps WHERE action_id=? AND kind='commit'`,
						newer.ID+":"+strings.Repeat("b", 40), newer.ID, earlier.ID)
					before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
					_, selected, _, err := c.OperatorFinishRetained(ctx, prior.Episode)
					if !errors.Is(err, ErrOperatorConflict) || selected.ID != newer.ID || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
						t.Fatalf("newer committed boundary was bypassed after clock reversal: %q %v", selected.ID, err)
					}
				})
				t.Run("terminal-clock", func(t *testing.T) {
					c, _, _, _ := retainedFinishFixture(t, false)
					operatorExec(t, c, "UPDATE operator_actions SET terminal_at=terminal_at+1 WHERE id=?", prior.ID)
					before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
					_, _, _, err := c.OperatorFinishRetained(ctx, prior.Episode)
					if !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
						t.Fatalf("mismatched expiry clock changed evidence or passed: %v", err)
					}
				})
			}
			t.Run("no-reservation", func(t *testing.T) {
				operatorExec(t, c, "DELETE FROM operator_action_steps WHERE kind='push' AND identity=?", push.Identity)
				if state == "expired" {
					pass(t)
					return
				}
				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
				_, _, _, err := read()
				if !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
					t.Fatalf("failed action without definitive push evidence was accepted: %v", err)
				}
			})
		})
	}
}

func TestOperatorFinishSuccessorClaim(t *testing.T) {
	for _, name := range []string{"accepted", "signed-source", "source-cas", "effect-cas", "rollback"} {
		t.Run(name, func(t *testing.T) {
			ctx := testCtx(t)
			c, old, card, key := retainedFinishFixture(t, false)
			ref, _, kept, err := c.OperatorFinishRetained(ctx, old.Episode)
			if err != nil {
				t.Fatal(err)
			}
			binding := ref
			if name == "signed-source" {
				binding.ReceiptDigest[0] ^= 1
			}
			now := card.ExpiresAt + 1
			r := operatorRequest(t, c, 2, old.Episode, "finish")
			m := OperatorFinishReview{Store: r.Action.Store, Episode: old.Episode, Preset: "sol", Successor: &binding}
			a, err := m.Action(2, false)
			if err != nil {
				t.Fatal(err)
			}
			a.ID = r.Action.ID
			r.Action, r.CreatedAt, r.ExpiresAt, r.Challenge = a, now, now+600, [32]byte{2}
			row := putOperator(t, c, r, now)
			cas := OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
			sign := approvaltest.NewSigner(93)
			msg, err := approval.OperatorActionMessage(cas.Digest, r.Challenge, r.ExpiresAt)
			if err != nil {
				t.Fatal(err)
			}
			artifact := sign.Sign(approval.OperatorActionNamespace, msg)
			proof, err := approval.ConfirmOperatorAction(approval.OperatorConfirmInput{Action: a, Challenge: r.Challenge, Artifact: artifact,
				Format: "ssh", Approver: approval.Approver{Name: "expiry-fixture", Format: "ssh", Key: sign.PublicKey(), EnrolledAt: 999},
				Admit: approval.AdmitInput{Now: now, CreatedAt: now, ExpiresAt: r.ExpiresAt, StoredDigest: cas.Digest, BytesDigest: cas.Digest}})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := c.ConfirmOperatorAction(ctx, cas, artifact, storeOperatorProof{proof}, now); err != nil {
				t.Fatal(err)
			}
			owner := OperatorOwner{Nonce: key.Owner + "-next"}
			owner.Generation, err = c.PutOperatorHeartbeat(ctx, OperatorHeartbeat{Owner: owner, Protocol: OperatorRunnerProtocol, Build: "fixture", Readiness: "both", SeenAt: now})
			if err != nil {
				t.Fatal(err)
			}
			if name == "source-cas" {
				operatorExec(t, c, "UPDATE operator_actions SET generation=generation+1 WHERE id=?", old.ID)
			}
			if name == "effect-cas" {
				decision := hashref.SumSHA256([]byte("alternate decision")).String()
				operatorExec(t, c, "UPDATE verb_requests SET decision_ref=? WHERE request_id=?", decision, card.Request)
				operatorExec(t, c, "UPDATE operator_action_steps SET identity=? WHERE kind='push' AND identity=?", card.Request+"@"+decision, key.Identity)
				current, _, _, err := c.OperatorFinishRetained(ctx, old.Episode)
				if err != nil || current.Action != ref.Action || current.SHA != ref.SHA || current.ReceiptDigest == ref.ReceiptDigest {
					t.Fatalf("the changed no-send lineage must independently change the checkpoint: %v", err)
				}
			}
			if name == "rollback" {
				operatorExec(t, c, `CREATE TRIGGER reject_carried_commit BEFORE INSERT ON operator_action_steps
					WHEN new.kind='commit' BEGIN SELECT raise(ABORT, 'fixture rejects carry'); END`)
			}
			before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
			err = c.ClaimOperatorFinishSuccessor(ctx, cas, owner, now, ref)
			if name != "accepted" {
				wanted := errors.Is(err, ErrOperatorConflict)
				if name == "rollback" {
					wanted = err != nil && strings.Contains(err.Error(), "fixture rejects carry")
				}
				if !wanted || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
					t.Fatalf("claim or partial copy survived refusal: %v", err)
				}
				return
			}
			claimed := getOperator(t, c, row.ID, now)
			cas.Generation++
			j, readErr := c.ReadOperatorFinishJournal(ctx, cas)
			if err != nil || readErr != nil || claimed.ID == old.ID || claimed.Generation != cas.Generation || claimed.State != "claimed" || claimed.Owner != owner.Nonce ||
				claimed.V3ID != "" || bytes.Equal(claimed.Artifact, old.Artifact) || j.CommitKey.Owner != owner.Nonce ||
				j.CommitKey.Identity != strings.Replace(kept.CommitKey.Identity, old.ID, row.ID, 1) ||
				!reflect.DeepEqual(j.Checks, kept.Checks) || j.Commit != kept.Commit || j.Push != "" ||
				!reflect.DeepEqual(getOperator(t, c, old.ID, now), old) {
				t.Fatalf("claim lost receipt or imported an old authority: %v %v %+v", err, readErr, j)
			}
		})
	}
}

func TestOperatorFinishRetryReady(t *testing.T) {
	t.Run("newest-terminal-action", func(t *testing.T) {
		ctx := testCtx(t)
		c, old, oldCard, _ := retainedFinishFixture(t, false)
		ref, _, _, err := c.OperatorFinishRetained(ctx, old.Episode)
		if err != nil {
			t.Fatal(err)
		}
		now := oldCard.ExpiresAt + 1
		req := operatorRequest(t, c, 2, old.Episode, "finish")
		manifest := OperatorFinishReview{Store: req.Action.Store, Episode: old.Episode, Preset: "sol", Successor: &ref}
		action, err := manifest.Action(2, false)
		if err != nil {
			t.Fatal(err)
		}
		action.ID = req.Action.ID
		req.Action, req.Challenge, req.CreatedAt, req.ExpiresAt = action, [32]byte{2}, now, now+600
		row := putOperator(t, c, req, now)
		cas := OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
		key := approvaltest.NewSigner(93)
		message, err := approval.OperatorActionMessage(cas.Digest, req.Challenge, req.ExpiresAt)
		if err != nil {
			t.Fatal(err)
		}
		artifact := key.Sign(approval.OperatorActionNamespace, message)
		proof, err := approval.ConfirmOperatorAction(approval.OperatorConfirmInput{Action: action, Challenge: req.Challenge, Artifact: artifact,
			Format: "ssh", Approver: approval.Approver{Name: "expiry-fixture", Format: "ssh", Key: key.PublicKey(), EnrolledAt: 999},
			Admit: approval.AdmitInput{Now: now, CreatedAt: now, ExpiresAt: req.ExpiresAt, StoredDigest: cas.Digest, BytesDigest: cas.Digest}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.ConfirmOperatorAction(ctx, cas, artifact, storeOperatorProof{proof}, now); err != nil {
			t.Fatal(err)
		}
		owner := OperatorOwner{Nonce: "newest-runner"}
		owner.Generation, err = c.PutOperatorHeartbeat(ctx, OperatorHeartbeat{Owner: owner, Protocol: OperatorRunnerProtocol, Build: "fixture", Readiness: "both", SeenAt: now})
		if err != nil {
			t.Fatal(err)
		}
		if err := c.ClaimOperatorFinishSuccessor(ctx, cas, owner, now, ref); err != nil {
			t.Fatal(err)
		}
		cas.Generation++
		verb := vrRow(t, 2, old.Episode, now)
		card := OperatorFinishCard{Request: verb.RequestID, SHA: ref.SHA, Bytes: verb.Request,
			Digest: verb.Digest, Challenge: verb.Challenge, CreatedAt: verb.CreatedAt, ExpiresAt: verb.ExpiresAt}
		if err := c.LinkOperatorFinishCard(ctx, cas, owner.Nonce, card, now); err != nil {
			t.Fatal(err)
		}
		cas.Generation++
		vrPut(t, c, card.Row(old.Episode), now)
		now = card.ExpiresAt
		if err := c.ExpireOperatorFinishCard(ctx, cas, owner.Nonce, card, now); err != nil {
			t.Fatal(err)
		}
		current, latest, _, err := c.OperatorFinishRetained(ctx, old.Episode)
		if err != nil || current.Action.ID != row.ID || latest.State != "expired" || old.State != "expired" {
			t.Fatalf("want two valid terminal actions and the newer retained boundary: %+v %v", latest, err)
		}
		manifest.Successor = &current
		catalogue, err := json.Marshal(map[string]map[string]OperatorFinishReview{OperatorFinishCatalogueKey: {old.Episode: manifest}})
		if err != nil {
			t.Fatal(err)
		}
		h := OperatorHeartbeat{Owner: owner, Protocol: OperatorRunnerProtocol, Build: "fixture", Readiness: "both", SeenAt: now,
			CatalogueGeneration: 3, Catalogue: catalogue}
		before, cards := cleanupStoreEvidence(t, c), cardState(t, c)
		if !c.OperatorFinishRetryReady(ctx, h, latest, h.Build, now) || c.OperatorFinishRetryReady(ctx, h, old, h.Build, now) ||
			cleanupStoreEvidence(t, c) != before || cardState(t, c) != cards {
			t.Fatal("retry remedy was not exclusive to the newest valid terminal action or changed evidence")
		}
	})
	for _, state := range []string{"expired", "failed"} {
		t.Run(state, func(t *testing.T) {
			ctx := testCtx(t)
			c, prior, card, key := retainedFinishFixture(t, state == "failed")
			ref, _, _, err := c.OperatorFinishRetained(ctx, prior.Episode)
			if err != nil {
				t.Fatal(err)
			}
			now := card.ExpiresAt
			h := OperatorHeartbeat{Protocol: OperatorRunnerProtocol, Build: "fixture", Owner: OperatorOwner{Nonce: key.Owner, Generation: 1},
				Readiness: "both", CatalogueGeneration: 2, SeenAt: now}
			catalogue := func(t *testing.T, ref *OperatorFinishSuccessor) []byte {
				raw, err := json.Marshal(map[string]map[string]OperatorFinishReview{OperatorFinishCatalogueKey: {
					prior.Episode: {Episode: prior.Episode, Preset: "sol", Successor: ref},
				}})
				if err != nil {
					t.Fatal(err)
				}
				return raw
			}
			h.Catalogue = catalogue(t, &ref)
			probe := func(t *testing.T, h OperatorHeartbeat, want bool) {
				t.Helper()
				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
				if got := c.OperatorFinishRetryReady(ctx, h, prior, h.Build, now); got != want ||
					cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
					t.Fatalf("retry remedy: offer=%t, want %t with unchanged source state", got, want)
				}
			}
			t.Run("verified", func(t *testing.T) { probe(t, h, true) })
			t.Run("stale", func(t *testing.T) {
				stale := h
				stale.SeenAt = now - 10
				probe(t, stale, false)
			})
			t.Run("checkpoint-changed", func(t *testing.T) {
				operatorExec(t, c, "UPDATE operator_actions SET generation=generation+1 WHERE id=?", prior.ID)
				probe(t, h, false)
			})
		})
	}
}
