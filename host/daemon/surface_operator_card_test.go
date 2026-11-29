package daemon

// Row 243 V4 S10 (design §4.3 F1 step 3, §5.4 TestOperatorFinishLinkedCard): a V3 card that a
// finish runner froze is confirmable only while its action awaits it under the owner that froze it.
// The action, claim, commit receipt and link use the migrated store's own APIs; the V3 row and the
// SSH signature are newConfirmRig's. Every refusal leaves both stores unchanged.

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/store"
)

// linkFinishCard creates a claimed finish action for cfEp with an observed local commit, and links
// row to it as the runner's frozen card.
func linkFinishCard(t *testing.T, a approvalRig, row store.VerbRequestRow) {
	t.Helper()
	path, err := store.CanonicalPath(a.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	action := approval.OperatorAction{Schema: approval.OperatorActionSchema, ID: "oa-" + strings.Repeat("c", 32), Kind: "finish",
		Episode: cfEp, Store: path, Review: "review", Options: approval.OperatorOptions{Preset: "sol"},
		Resolution: []approval.OperatorResolved{{Name: "agent", Value: "codex"}}}
	action.Argv = approval.OperatorArgv(action.Kind, action.Episode, action.Options)
	var cas store.OperatorCAS
	a.write(func(ctx context.Context, c *store.Credentials) error {
		pending, err := c.RequestOperatorAction(ctx, store.OperatorRequest{Action: action, OperationID: strings.Repeat("c", 32),
			CreatedAt: apT0 - 100, ExpiresAt: apT0 + 500}, apT0-100)
		cas = store.OperatorCAS{ID: pending.ID, Digest: [32]byte(pending.Digest), Generation: pending.Generation}
		return err
	})
	// The store's own confirm needs a signed operator artifact, which host/authority covers.
	cardExec(t, a, `UPDATE operator_actions SET state = 'confirmed', approved_by = 'ssh:mark-ssh', artifact = action`)
	cardExec(t, a, fmt.Sprintf(`INSERT INTO operator_runner_state VALUES(1, 7, 'runner', 1, 'test', %d, 'both', 1, NULL)`, apT0-40))
	sha := strings.Repeat("c", 40)
	a.write(func(ctx context.Context, c *store.Credentials) error {
		if err := c.ClaimOperatorAction(ctx, cas, store.OperatorOwner{Nonce: "runner", Generation: 7}, apT0-40); err != nil {
			return err
		}
		cas.Generation++
		key := store.OperatorStepKey{Action: cas, Owner: "runner", Kind: "commit", Identity: cas.ID + ":" + strings.Repeat("e", 40), Version: 1}
		if err := c.ReserveOperatorStep(ctx, key, apT0-40); err != nil {
			return err
		}
		if err := c.ObserveOperatorStep(ctx, key, []byte(`{"state":"local-commit-done","sha":"`+sha+`"}`)); err != nil {
			return err
		}
		return c.LinkOperatorFinishCard(ctx, cas, "runner", store.OperatorFinishCard{Request: row.RequestID, SHA: sha, Bytes: row.Request,
			Digest: row.Digest, Challenge: row.Challenge, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt}, row.CreatedAt)
	})
}

func cardExec(t *testing.T, a approvalRig, query string) {
	t.Helper()
	db, err := sql.Open("sqlite", a.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Exec(query); err != nil {
		t.Fatal(err)
	}
}

func TestOperatorFinishLinkedCard(t *testing.T) {
	for _, tc := range []struct {
		name, update string
		code         int
	}{
		{"live", ``, http.StatusOK},
		{"cancelled", `UPDATE operator_actions SET state = 'cancelled', owner = NULL, terminal_at = 1`, http.StatusConflict},
		{"expired", `UPDATE operator_actions SET state = 'expired', owner = NULL, terminal_at = 1`, http.StatusConflict},
		{"replaced-owner", `UPDATE operator_actions SET owner = 'other'`, http.StatusConflict},
		{"relinked", `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, http.StatusConflict},
		{"store-error", `ALTER TABLE operator_action_steps RENAME COLUMN identity TO renamed_identity`, http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, row := newConfirmRig(t)
			linkFinishCard(t, a, row)
			if tc.update != "" {
				cardExec(t, a, tc.update)
			}
			before := a.confirmState()
			got := a.confirm(cfID, confirmSSH(t, apSigner, approval.VerbNamespace, row))
			if got.Code != tc.code {
				t.Fatalf("linked card: HTTP %d %s, want %d", got.Code, got.Body.String(), tc.code)
			}
			reason := "no longer awaits it"
			if tc.code == http.StatusInternalServerError {
				reason = `"Internal"`
			}
			if tc.code != http.StatusOK && (!strings.Contains(got.Body.String(), reason) || a.confirmState() != before) {
				t.Fatalf("linked card refusal wrote or lost its reason: %s", got.Body.String())
			}
			if tc.code == http.StatusOK && a.confirmState() == before {
				t.Fatal("live linked card was not confirmed")
			}
		})
	}
	// The consume transaction repeats the guard: an action cancelled after the read-only check
	// answers the same 409 class, and the V3 row and key counters stay unchanged.
	t.Run("cancelled-before-consume", func(t *testing.T) {
		a, row := newConfirmRig(t)
		linkFinishCard(t, a, row)
		t.Cleanup(func() { judgeVerbSSH = authority.JudgeVerbSSH })
		judgeVerbSSH = func(ctx context.Context, ro *store.Credentials, in authority.VerbJudgeInput, armored []byte) (*approval.SignedVerb, error) {
			signed, err := authority.JudgeVerbSSH(ctx, ro, in, armored)
			cardExec(t, a, `UPDATE operator_actions SET state = 'cancelled', owner = NULL, terminal_at = 1`)
			return signed, err
		}
		before := a.credState()
		decisions, _ := decideRig{a}.decisions()
		got := a.confirm(cfID, confirmSSH(t, apSigner, approval.VerbNamespace, row))
		if got.Code != http.StatusConflict || !strings.Contains(got.Body.String(), "no longer awaits it") || a.credState() != before {
			t.Fatalf("consume-time linked card: HTTP %d %s", got.Code, got.Body.String())
		}
		// judge-452 residual (design §9 RV2, surface_confirm.go C14/C15): the cancel landed after
		// C14, so the world store holds exactly one approval decision for the scope, which no V3
		// row names (credState above: the row stays pending with no decision_ref). It is inert: a
		// runner reads a decision only through its consumed row's decision_ref. A retry is refused
		// at C8b before any decision, so the orphan stays one.
		if n, _ := (decideRig{a}).decisions(); n != decisions+1 {
			t.Fatalf("C14-then-cancel recorded %d world decisions, want exactly one", n-decisions)
		}
		after := a.confirmState()
		judgeVerbSSH = authority.JudgeVerbSSH
		retry := a.confirm(cfID, confirmSSH(t, apSigner, approval.VerbNamespace, row))
		if retry.Code != http.StatusConflict || !strings.Contains(retry.Body.String(), "no longer awaits it") || a.confirmState() != after {
			t.Fatalf("retry after C14-then-cancel: HTTP %d %s", retry.Code, retry.Body.String())
		}
	})
}
