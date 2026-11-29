package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// cardFixture is a claimed finish action with an observed local commit and
// the frozen V3 card a runner would issue for it. The V3 bytes are
// approval.CanonicalVerb's (vrRow); approvers are vrStore's.
func cardFixture(t *testing.T) (*Credentials, OperatorCAS, OperatorFinishCard) {
	t.Helper()
	c := vrStore(t)
	ctx := testCtx(t)
	row := putOperator(t, c, operatorRequest(t, c, 1, "w1", "finish"), 1000)
	operatorExec(t, c, `UPDATE operator_actions SET state = 'confirmed', approved_by = 'ssh:fixture', artifact = action`)
	operatorExec(t, c, `INSERT INTO operator_runner_state VALUES(1, 7, 'runner', 1, 'test', 1590, 'both', 1, NULL)`)
	cas := OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
	if err := c.ClaimOperatorAction(ctx, cas, OperatorOwner{Nonce: "runner", Generation: 7}, 1590); err != nil {
		t.Fatal(err)
	}
	cas.Generation++
	key := OperatorStepKey{Action: cas, Owner: "runner", Kind: "commit", Identity: row.ID + ":" + strings.Repeat("e", 40), Version: 1}
	if err := c.ReserveOperatorStep(ctx, key, 1590); err != nil {
		t.Fatal(err)
	}
	sha := strings.Repeat("c", 40)
	if err := c.ObserveOperatorStep(ctx, key, []byte(`{"state":"local-commit-done","sha":"`+sha+`"}`)); err != nil {
		t.Fatal(err)
	}
	v := vrRow(t, 1, "w1", 1590)
	return c, cas, OperatorFinishCard{Request: v.RequestID, SHA: sha, Bytes: v.Request, Digest: v.Digest,
		Challenge: v.Challenge, CreatedAt: v.CreatedAt, ExpiresAt: v.ExpiresAt}
}

// cardState is every operator action and step column plus vrState: the
// "nothing written" witness for each refusal.
func cardState(t *testing.T, c *Credentials) string {
	t.Helper()
	var out string
	if err := c.db.QueryRow(`SELECT coalesce((SELECT group_concat(id||state||generation||quote(owner)||quote(v3_id)||quote(terminal_at), ';') FROM operator_actions), '')
		|| '|' || coalesce((SELECT group_concat(kind||identity||phase||version||quote(owner)||quote(receipt), ';') FROM operator_action_steps), '')`).Scan(&out); err != nil {
		t.Fatal(err)
	}
	return out + "|" + vrState(t, c)
}

func TestOperatorFinishCardLink(t *testing.T) {
	ctx := testCtx(t)
	for _, tc := range []struct {
		name  string
		owner string
		edit  func(*OperatorCAS, *OperatorFinishCard, *int64)
		prep  func(*testing.T, *Credentials)
		want  error
	}{
		{"owner", "other", nil, nil, ErrOperatorConflict},
		{"no-owner", "", nil, nil, ErrOperatorInput},
		{"generation", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _ *int64) { cas.Generation-- }, nil, ErrOperatorConflict},
		{"digest", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _ *int64) { cas.Digest[0] ^= 1 }, nil, ErrOperatorConflict},
		{"state", "runner", nil, func(t *testing.T, c *Credentials) {
			operatorExec(t, c, `UPDATE operator_actions SET state = 'uncertain'`)
		}, ErrOperatorConflict},
		{"kind", "runner", nil, func(t *testing.T, c *Credentials) {
			operatorExec(t, c, `UPDATE operator_actions SET kind = 'start'`)
		}, ErrOperatorConflict},
		{"commit-reserved", "runner", nil, func(t *testing.T, c *Credentials) {
			operatorExec(t, c, `UPDATE operator_action_steps SET phase = 'reserved', receipt = NULL WHERE kind = 'commit'`)
		}, ErrOperatorConflict},
		{"commit-failed", "runner", nil, func(t *testing.T, c *Credentials) {
			operatorExec(t, c, `UPDATE operator_action_steps SET receipt = '{"state":"commit-failed","sha":"`+strings.Repeat("c", 40)+`"}' WHERE kind = 'commit'`)
		}, ErrOperatorConflict},
		{"other-sha", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *int64) { card.SHA = strings.Repeat("d", 40) }, nil, ErrOperatorConflict},
		{"bad-sha", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *int64) { card.SHA = "HEAD" }, nil, ErrOperatorInput},
		{"bytes-digest", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *int64) {
			card.Bytes = append(bytes.Clone(card.Bytes), ' ')
		}, nil, ErrBadVerbRequest},
		{"too-large", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *int64) {
			card.Bytes = bytes.Repeat([]byte("x"), MaxVerbRequestBytes+1)
			card.Digest = sha256Hex(card.Bytes)
		}, nil, ErrBadVerbRequest},
		{"expired", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, now *int64) { *now = card.ExpiresAt }, nil, ErrOperatorInput},
		{"clock-behind", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, now *int64) { *now = card.CreatedAt - 1 }, nil, ErrOperatorInput},
		// judge-452 j06: a confirmed action has no owner (schema CHECK), so owner=? refuses it too.
		{"confirmed", "runner", nil, func(t *testing.T, c *Credentials) {
			operatorExec(t, c, `UPDATE operator_actions SET state = 'confirmed', owner = NULL`)
		}, ErrOperatorConflict},
		{"already-linked", "runner", nil, func(t *testing.T, c *Credentials) {
			operatorExec(t, c, `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`)
		}, ErrOperatorConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, cas, card := cardFixture(t)
			now := card.CreatedAt
			if tc.prep != nil {
				tc.prep(t, c)
			}
			if tc.edit != nil {
				tc.edit(&cas, &card, &now)
			}
			before := cardState(t, c)
			if err := c.LinkOperatorFinishCard(ctx, cas, tc.owner, card, now); !errors.Is(err, tc.want) || cardState(t, c) != before {
				t.Fatalf("link: %v, want %v without a write", err, tc.want)
			}
		})
	}
	t.Run("linked", func(t *testing.T) {
		c, cas, card := cardFixture(t)
		journal, err := c.ReadOperatorFinishJournal(ctx, cas)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
			t.Fatal(err)
		}
		row := getOperator(t, c, cas.ID, card.CreatedAt)
		linked := cas
		linked.Generation++
		got, err := c.OperatorFinishCard(ctx, linked)
		after, journalErr := c.ReadOperatorFinishJournal(ctx, linked)
		if row.State != "awaiting-pr-confirmation" || row.V3ID != card.Request || row.Generation != linked.Generation || row.Owner != "runner" ||
			err != nil || !reflect.DeepEqual(got, card) || journalErr != nil || after.Commit != journal.Commit {
			t.Fatalf("durable hand-off: %+v card %+v %v journal %+v %v", row, got, err, after, journalErr)
		}
		var steps int
		if err := c.db.QueryRow(`SELECT count(*) FROM operator_action_steps WHERE kind = 'v3-card' AND identity = ? AND owner = 'runner' AND phase = 'observed'`, card.Request).Scan(&steps); err != nil || steps != 1 {
			t.Fatalf("v3-card receipt: %d %v", steps, err)
		}
		if _, ok, err := c.VerbRequest(ctx, card.Request); ok || err != nil {
			t.Fatalf("linking issued the V3 row: %v %v", ok, err)
		}
		before := cardState(t, c)
		if err := c.LinkOperatorFinishCard(ctx, linked, "runner", card, card.CreatedAt); !errors.Is(err, ErrOperatorConflict) || cardState(t, c) != before {
			t.Fatalf("second link: %v", err)
		}
		if _, err := c.OperatorFinishCard(ctx, cas); !errors.Is(err, ErrOperatorMissing) {
			t.Fatalf("stale generation read the card: %v", err)
		}
		receipt, _ := json.Marshal(card)
		other := card
		other.Request = "vr-00000000000000ff"
		forged, _ := json.Marshal(other)
		operatorExec(t, c, `UPDATE operator_action_steps SET receipt = ? WHERE kind = 'v3-card'`, forged)
		if _, err := c.OperatorFinishCard(ctx, linked); !errors.Is(err, ErrOperatorConflict) {
			t.Fatalf("card naming another request: %v", err)
		}
		operatorExec(t, c, `UPDATE operator_action_steps SET receipt = ? WHERE kind = 'v3-card'`, receipt)
		for _, update := range []string{`UPDATE operator_actions SET state = 'uncertain'`, `UPDATE operator_actions SET owner = 'other'`,
			`UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`} {
			operatorExec(t, c, update)
			if _, err := c.OperatorFinishCard(ctx, linked); !errors.Is(err, ErrOperatorMissing) {
				t.Fatalf("%s still read the card: %v", update, err)
			}
			operatorExec(t, c, `UPDATE operator_actions SET state = 'awaiting-pr-confirmation', owner = 'runner', v3_id = ?`, card.Request)
		}
		if got, err := c.OperatorFinishCard(ctx, linked); err != nil || !reflect.DeepEqual(got, card) {
			t.Fatalf("restored card: %v", err)
		}
		vrPut(t, c, card.Row(row.Episode), card.CreatedAt)
		if v := vrGet(t, c, card.Request); !bytes.Equal(v.Request, card.Bytes) || v.Digest != card.Digest || v.Challenge != card.Challenge || v.ExpiresAt != card.ExpiresAt {
			t.Fatalf("issued row is not the frozen card: %+v", v)
		}
	})
}

func TestOperatorFinishLinkedCard(t *testing.T) {
	ctx := testCtx(t)
	consume := func(c *Credentials, id, digest string) error {
		return c.ConsumeVerbRequest(ctx, id, digest, kdUse, "ssh:mark-ssh", []byte("sig"), vrDecision, 1700)
	}
	for _, tc := range []struct {
		name, update string
		want         error
	}{
		{"live", ``, nil},
		{"cancelled", `UPDATE operator_actions SET state = 'cancelled', owner = NULL, terminal_at = 1650`, ErrOperatorCardUnlinked},
		{"expired", `UPDATE operator_actions SET state = 'expired', owner = NULL, terminal_at = 1650`, ErrOperatorCardUnlinked},
		{"uncertain", `UPDATE operator_actions SET state = 'uncertain'`, ErrOperatorCardUnlinked},
		{"replaced-owner", `UPDATE operator_actions SET owner = 'other'`, ErrOperatorCardUnlinked},
		{"relinked", `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, ErrOperatorCardUnlinked},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, cas, card := cardFixture(t)
			if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
				t.Fatal(err)
			}
			vrPut(t, c, card.Row("w1"), card.CreatedAt)
			standalone := vrRow(t, 2, "w2", 1600)
			vrPut(t, c, standalone, 1600)
			if tc.update != "" {
				operatorExec(t, c, tc.update)
			}
			before := cardState(t, c)
			if err := c.OperatorCardLive(ctx, card.Request); !errors.Is(err, tc.want) || cardState(t, c) != before {
				t.Fatalf("linked read: %v, want %v", err, tc.want)
			}
			err := consume(c, card.Request, card.Digest)
			if !errors.Is(err, tc.want) || tc.want != nil && cardState(t, c) != before {
				t.Fatalf("linked consume: %v, want %v without a write", err, tc.want)
			}
			if tc.want == nil && vrGet(t, c, card.Request).Outcome != VerbOutcomeApproved {
				t.Fatal("live linked card was not confirmed")
			}
			if err := c.OperatorCardLive(ctx, standalone.RequestID); err != nil {
				t.Fatalf("standalone read: %v", err)
			}
			if err := consume(c, standalone.RequestID, standalone.Digest); err != nil || vrGet(t, c, standalone.RequestID).Outcome != VerbOutcomeApproved {
				t.Fatalf("standalone V3 card stopped confirming: %v", err)
			}
		})
	}
}

// A schema-9 store has no operator tables: standalone V3 confirmation is unchanged there.
func TestOperatorFinishLinkedCardSchema9(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	raw := rawDB(t, path)
	if _, err := raw.Exec(credentialsSchemaSQL); err != nil {
		t.Fatal(err)
	}
	setPositiveFixtureVersion(t, raw, 9)
	c, err := OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	ctx := testCtx(t)
	if err := c.EnrolApprover(ctx, ApproverRow{Name: "mark-ssh", Format: "ssh", PublicKey: []byte("k1"), EnrolledAt: 900}); err != nil {
		t.Fatal(err)
	}
	r := vrRow(t, 1, "w1", 1000)
	vrPut(t, c, r, 1000)
	if err := c.OperatorCardLive(ctx, r.RequestID); c.Version() != 9 || err != nil {
		t.Fatalf("schema-9 linked read: %v", err)
	}
	if err := c.ConsumeVerbRequest(ctx, r.RequestID, r.Digest, kdUse, "ssh:mark-ssh", []byte("sig"), vrDecision, 1100); err != nil ||
		vrGet(t, c, r.RequestID).Outcome != VerbOutcomeApproved {
		t.Fatalf("schema-9 standalone consume: %v", err)
	}
	// S10c (judge-453): PutVerbRequest's linked-card guard is schema 10's. A schema-9 put skips it
	// and keeps V3's standalone S3: a newer request supersedes the episode's pending one.
	older, newer := vrRow(t, 2, "w1", 1200), vrRow(t, 3, "w1", 1300)
	vrPut(t, c, older, 1200)
	vrPut(t, c, newer, 1300)
	if got := vrGet(t, c, older.RequestID); got.Outcome != VerbOutcomeSuperseded || vrGet(t, c, newer.RequestID).Outcome != "" {
		t.Fatalf("schema-9 put is not standalone: %+v", got)
	}
}

// S10 plan §1.5 premise 3: NextOperatorFinish never revisits a committed action, so the V3
// hand-off has its own bounded selector. It returns an action that still needs a card, or whose
// fresh frozen card has no V3 row, whatever runner process owns it (judge-453 B1: the caller
// proves its own heartbeat is live before any write); every other row is ErrOperatorMissing.
func TestNextOperatorFinishCard(t *testing.T) {
	ctx := testCtx(t)
	for _, tc := range []struct {
		name, owner string
		link, put   bool
		update      string
		at          func(OperatorFinishCard) int64
		selected    bool
	}{
		{"committed", "runner", false, false, ``, nil, true},
		{"previous-owner", "previous", false, false, `UPDATE operator_actions SET owner = 'previous'`, nil, true},
		{"older-first", "runner", false, false, ``, nil, true},
		{"commit-reserved", "runner", false, false, `UPDATE operator_action_steps SET phase = 'reserved', receipt = NULL WHERE kind = 'commit'`, nil, false},
		{"commit-failed", "runner", false, false, `UPDATE operator_action_steps SET receipt = '{"state":"commit-failed"}' WHERE kind = 'commit'`, nil, false},
		{"uncertain", "runner", false, false, `UPDATE operator_actions SET state = 'uncertain'`, nil, false},
		{"start-kind", "runner", false, false, `UPDATE operator_actions SET kind = 'start'`, nil, false},
		{"card-unlinked", "runner", true, false, `UPDATE operator_actions SET state = 'running', v3_id = NULL`, nil, false},
		{"awaiting-row-absent", "runner", true, false, ``, nil, true},
		{"awaiting-row-present", "runner", true, true, ``, nil, false},
		// S10d (judge-454 N1): an expired card is offered once more, for its expiry transition only.
		{"awaiting-expired", "runner", true, false, ``, func(card OperatorFinishCard) int64 { return card.ExpiresAt }, true},
		{"awaiting-expired-relinked", "runner", true, false, `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, func(card OperatorFinishCard) int64 { return card.ExpiresAt }, false},
		{"awaiting-expired-card-owner", "runner", true, false, `UPDATE operator_action_steps SET owner = 'other' WHERE kind = 'v3-card'`, func(card OperatorFinishCard) int64 { return card.ExpiresAt }, false},
		{"awaiting-expired-not-awaiting", "runner", true, false, `UPDATE operator_actions SET state = 'uncertain'`, func(card OperatorFinishCard) int64 { return card.ExpiresAt }, false},
		{"awaiting-expired-reserved", "runner", true, false, `INSERT INTO operator_action_steps (kind, identity, action_id, phase, version, owner, created_at)
			SELECT 'push', 'other', id, 'reserved', 1, owner, 1600 FROM operator_actions`, func(card OperatorFinishCard) int64 { return card.ExpiresAt }, false},
		{"awaiting-last-second", "runner", true, false, ``, func(card OperatorFinishCard) int64 { return card.ExpiresAt - 1 }, true},
		{"awaiting-other-owner", "other", true, false, `UPDATE operator_actions SET owner = 'other'`, nil, false},
		{"awaiting-relinked", "runner", true, false, `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, nil, false},
		{"awaiting-row-consumed", "runner", true, true, `UPDATE verb_requests SET consumed_at = 1600, outcome = 'superseded'`, nil, false},
		{"awaiting-competitor", "runner", true, false, ``, nil, false},
		{"awaiting-consumed-competitor", "runner", true, false, `UPDATE verb_requests SET consumed_at = 1600, outcome = 'superseded'`, nil, true},
		{"awaiting-expired-competitor", "runner", true, false, `UPDATE verb_requests SET created_at = 1500, expires_at = 1590`, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, cas, card := cardFixture(t)
			if tc.name == "older-first" {
				cas = olderCommittedFinish(t, c)
			}
			if _, err := c.NextOperatorFinish(ctx, card.CreatedAt); !errors.Is(err, ErrOperatorMissing) {
				t.Fatalf("NextOperatorFinish revisited a committed action: %v", err)
			}
			if tc.link {
				if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
					t.Fatal(err)
				}
			}
			if tc.put {
				vrPut(t, c, card.Row("w1"), card.CreatedAt)
			}
			if strings.Contains(tc.name, "competitor") {
				vrPut(t, c, vrRow(t, 2, "w1", 1600), 1600)
			}
			if tc.update != "" {
				operatorExec(t, c, tc.update)
			}
			now := card.CreatedAt
			if tc.at != nil {
				now = tc.at(card)
			}
			before := cardState(t, c)
			row, err := c.NextOperatorFinishCard(ctx, now)
			if cardState(t, c) != before {
				t.Fatal("the selector wrote")
			}
			if tc.selected && (err != nil || row.ID != cas.ID || row.Owner != tc.owner) || !tc.selected && !errors.Is(err, ErrOperatorMissing) {
				t.Fatalf("selector: %+v %v, selected=%v", row, err, tc.selected)
			}
		})
	}
}

// olderCommittedFinish adds a second claimed finish (episode w2) that sorts before cardFixture's
// (same created_at, lower id), with its own observed local commit: the selector returns it first.
func olderCommittedFinish(t *testing.T, c *Credentials) OperatorCAS {
	t.Helper()
	ctx := testCtx(t)
	// Same creation second as cardFixture's action: the id breaks the tie, and oa-0… sorts first.
	row := putOperator(t, c, operatorRequest(t, c, 0, "w2", "finish"), 1000)
	operatorExec(t, c, `UPDATE operator_actions SET state = 'confirmed', approved_by = 'ssh:fixture', artifact = action WHERE id = ?`, row.ID)
	cas := OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
	if err := c.ClaimOperatorAction(ctx, cas, OperatorOwner{Nonce: "runner", Generation: 7}, 1590); err != nil {
		t.Fatal(err)
	}
	cas.Generation++
	key := OperatorStepKey{Action: cas, Owner: "runner", Kind: "commit", Identity: row.ID + ":" + strings.Repeat("f", 40), Version: 1}
	if err := c.ReserveOperatorStep(ctx, key, 1590); err != nil {
		t.Fatal(err)
	}
	if err := c.ObserveOperatorStep(ctx, key, []byte(`{"state":"local-commit-done","sha":"`+strings.Repeat("d", 40)+`"}`)); err != nil {
		t.Fatal(err)
	}
	return cas
}

// judge-453 N1/N2: PutVerbRequest refuses a runner's linked card, in its own transaction, while
// the linked action no longer awaits it or another live request for the episode is pending, so
// neither first issuance nor a restart re-put supersedes a competitor. A competitor that has
// expired, and every standalone request, keep S3's supersede.
var errGuardRead = errors.New("the guard's own read fails")

func TestPutLinkedVerbRequest(t *testing.T) {
	ctx := testCtx(t)
	for _, tc := range []struct {
		name, competitor, update string
		want                     error
	}{
		{"linked", "", ``, nil},
		{"live-competitor", "pending", ``, ErrVerbRequestCompetitor},
		{"expired-competitor", "expired", ``, nil},
		{"consumed-competitor", "consumed", ``, nil},
		{"other-episode", "elsewhere", ``, nil},
		{"unlinked-action", "", `UPDATE operator_actions SET state = 'cancelled', owner = NULL, terminal_at = 1595`, ErrOperatorCardUnlinked},
		{"store-error", "", `ALTER TABLE operator_action_steps RENAME COLUMN identity TO renamed_identity`, errGuardRead},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, cas, card := cardFixture(t)
			if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
				t.Fatal(err)
			}
			other := vrRow(t, 2, "w1", 1500)
			switch tc.competitor {
			case "pending":
				vrPut(t, c, other, 1500)
			case "expired":
				vrPut(t, c, other, 1500)
				operatorExec(t, c, `UPDATE verb_requests SET expires_at = ? WHERE request_id = ?`, card.CreatedAt, other.RequestID)
			case "consumed":
				vrPut(t, c, other, 1500)
				operatorExec(t, c, `UPDATE verb_requests SET consumed_at = 1550, outcome = 'superseded' WHERE request_id = ?`, other.RequestID)
			case "elsewhere":
				vrPut(t, c, vrRow(t, 2, "w2", 1500), 1500)
			}
			if tc.update != "" {
				operatorExec(t, c, tc.update)
			}
			if tc.want == errGuardRead {
				err := c.PutVerbRequest(ctx, card.Row("w1"), card.CreatedAt)
				if _, ok, _ := c.VerbRequest(ctx, card.Request); err == nil || ok {
					t.Fatalf("a failed guard read still put the card: %v", err)
				}
				return
			}
			before := cardState(t, c)
			err := c.PutVerbRequest(ctx, card.Row("w1"), card.CreatedAt)
			if !errors.Is(err, tc.want) || tc.want != nil && cardState(t, c) != before {
				t.Fatalf("linked put: %v, want %v without a write", err, tc.want)
			}
			if tc.want == nil && !bytes.Equal(vrGet(t, c, card.Request).Request, card.Bytes) {
				t.Fatal("linked card was not stored")
			}
			if tc.competitor == "pending" && vrGet(t, c, other.RequestID).Outcome != "" {
				t.Fatal("a live competitor was superseded")
			}
			if tc.competitor == "expired" && vrGet(t, c, other.RequestID).Outcome != VerbOutcomeSuperseded {
				t.Fatal("an expired competitor kept its pending row")
			}
			standalone := vrRow(t, 3, "w1", 1500)
			standalone.RequestID = "vr-00000000000000aa"
			if tc.name == "live-competitor" {
				// The control: a standalone request still supersedes the episode's pending one.
				vrPut(t, c, standalone, 1595)
				if vrGet(t, c, other.RequestID).Outcome != VerbOutcomeSuperseded {
					t.Fatal("standalone put stopped superseding")
				}
			}
		})
	}
}
