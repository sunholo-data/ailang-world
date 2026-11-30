package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/sunholo-data/ailang-world/host/approval"
)

// OperatorFinishDispatch binds the exact observed PR to the action, its key
// gesture, push receipt and outbound start. Only the runner adds Previous.
type OperatorFinishDispatch struct {
	Action, Digest, Owner, Approver, Decision, Request, Scope, Previous string
	Generation, ApprovedAt, StartedAt, ExpiresAt, PRVersion             int64
	PR                                                                  OperatorFinishPR
	Push                                                                OperatorFinishPushed
}

type OperatorFinishRecordReceipt struct {
	Dispatch OperatorFinishDispatch
	Ref      string // Set only after both world heads have been read back.
}

func (c *Credentials) NextOperatorFinishRecord(ctx context.Context, now int64) (OperatorActionRow, error) {
	if err := c.operatorAccess(ctx); err != nil {
		return OperatorActionRow{}, err
	}
	return scanOperatorAction(c.db.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions a
		WHERE a.kind='finish' AND a.state='awaiting-pr-confirmation'
		AND EXISTS (SELECT 1 FROM operator_action_steps p
			JOIN operator_action_steps v ON v.action_id=a.id AND v.kind='v3-card' AND v.identity=a.v3_id AND v.owner=a.owner
			WHERE p.action_id=a.id AND p.kind='pull-request' AND p.phase='observed' AND p.owner=a.owner
			AND (p.version=3 OR (p.version=2 AND json_extract(v.receipt,'$.expiresAt')>?))
			AND NOT EXISTS (SELECT 1 FROM operator_action_steps r WHERE r.action_id=a.id AND r.kind='record'
				AND r.identity=p.identity AND r.version=3 AND r.owner=a.owner))
		ORDER BY a.created_at,a.id LIMIT 1`, now))
}

// ReadOperatorFinishDispatch supplies facts from the journal and original key
// decision. Callers still verify the artifact and the world decision.
func (c *Credentials) ReadOperatorFinishDispatch(ctx context.Context, row OperatorActionRow, now int64) (
	OperatorFinishDispatch, OperatorStepKey, OperatorFinishCard, VerbRequestRow, error) {
	cas := OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
	j, err := c.ReadOperatorFinishJournal(ctx, cas)
	key := OperatorStepKey{Action: cas, Kind: "record", Identity: j.Push, Owner: row.Owner}
	var empty OperatorFinishDispatch
	var card OperatorFinishCard
	var v VerbRequestRow
	bad := func() (OperatorFinishDispatch, OperatorStepKey, OperatorFinishCard, VerbRequestRow, error) {
		return empty, key, card, v, ErrOperatorConflict
	}
	if err != nil || row.State != "awaiting-pr-confirmation" || j.PushPhase != "observed" ||
		j.PushKey.Version != 3 || j.PushKey.Owner != row.Owner || j.PR.ID == "" ||
		(j.PRVersion != 3 && j.PRVersion != 2) {
		return bad()
	}
	card, err = c.OperatorFinishCard(ctx, cas)
	if err != nil || j.Commit.SHA != card.SHA || j.Pushed.SHA != card.SHA {
		return bad()
	}
	r, err := approval.DecodeVerb(card.Bytes)
	if err != nil {
		return bad()
	}
	v, ok, err := c.VerbRequest(ctx, card.Request)
	digest := sha256.Sum256(card.Bytes)
	if err != nil || !ok || v.Outcome != VerbOutcomeApproved || v.ApprovedBy == "" || v.DecisionRef == "" ||
		key.Identity != card.Request+"@"+v.DecisionRef || v.EpisodeID != row.Episode ||
		!bytes.Equal(v.Request, card.Bytes) || v.Digest != hex.EncodeToString(digest[:]) || card.Digest != v.Digest ||
		card.Challenge != v.Challenge || card.ExpiresAt != v.ExpiresAt ||
		v.ConsumedAt < card.CreatedAt || j.PRStartedAt < v.ConsumedAt || j.PRStartedAt >= card.ExpiresAt ||
		j.PRStartedAt > now || (j.PRVersion == 2 && now >= card.ExpiresAt) {
		return bad()
	}
	return OperatorFinishDispatch{Action: row.ID, Digest: hex.EncodeToString(row.Digest), Owner: row.Owner,
		Approver: v.ApprovedBy, Decision: v.DecisionRef, Request: card.Request, Scope: r.Scope,
		Generation: row.Generation, ApprovedAt: v.ConsumedAt, StartedAt: j.PRStartedAt,
		ExpiresAt: card.ExpiresAt, PRVersion: j.PRVersion, PR: j.PR, Push: j.Pushed}, key, card, v, nil
}

// AdvanceOperatorFinishRecord pins verified dispatch evidence at v2. After
// read-back v3 carries the same evidence and the one world record reference.
func (c *Credentials) AdvanceOperatorFinishRecord(ctx context.Context, key OperatorStepKey,
	receipt OperatorFinishRecordReceipt, current []byte, now int64) error {
	if err := c.operatorAccess(ctx); err != nil {
		return err
	}
	raw, err := json.Marshal(receipt)
	if err != nil {
		return err
	}
	res, err := c.db.ExecContext(ctx, `INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at,receipt)
		SELECT 'record',?,id,'observed',2,owner,?,? FROM operator_actions
		WHERE id=? AND digest=? AND generation=? AND owner=? AND state='awaiting-pr-confirmation'
		AND (? IS NULL OR EXISTS(SELECT 1 FROM operator_action_steps r
			WHERE r.kind='record' AND r.identity=? AND r.action_id=operator_actions.id))
		ON CONFLICT(kind,identity) DO UPDATE SET version=3,receipt=excluded.receipt
		WHERE action_id=excluded.action_id AND owner=excluded.owner AND phase='observed' AND version=2 AND receipt=?`,
		key.Identity, now, raw, key.Action.ID, key.Action.Digest[:], key.Action.Generation, key.Owner, current, key.Identity, current)
	return operatorChangedOne(res, err)
}
