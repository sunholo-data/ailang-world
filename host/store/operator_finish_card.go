package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// OperatorFinishCard is the exact V3 confirmation a finish runner freezes
// before it issues the card (design §3.3 finish body and PR prompt, §4.3 F1
// step 3). Recovery re-puts or matches the V3 row from these bytes only.
type OperatorFinishCard struct {
	Request   string `json:"request"`
	SHA       string `json:"sha"`
	Bytes     []byte `json:"bytes"`
	Digest    string `json:"digest"`
	Challenge string `json:"challenge"`
	CreatedAt int64  `json:"createdAt"`
	ExpiresAt int64  `json:"expiresAt"`
}

// ErrOperatorCardUnlinked refuses a V3 confirmation whose linked finish action
// no longer awaits it under the owner that froze it.
var ErrOperatorCardUnlinked = errors.New("store: the confirmation belongs to a finish action that no longer awaits it")

// Row is the pending V3 row these frozen bytes describe for episode.
func (card OperatorFinishCard) Row(episode string) VerbRequestRow {
	return VerbRequestRow{RequestID: card.Request, Request: card.Bytes, Digest: card.Digest, Challenge: card.Challenge,
		EpisodeID: episode, CreatedAt: card.CreatedAt, ExpiresAt: card.ExpiresAt}
}

// LinkOperatorFinishCard freezes card for the owned finish action whose
// observed local commit is card.SHA, in one transaction: one observed v3-card
// step keyed by the request id, then awaiting-pr-confirmation with v3_id. The
// caller puts the V3 row afterwards from the same bytes.
func (c *Credentials) LinkOperatorFinishCard(ctx context.Context, cas OperatorCAS, owner string, card OperatorFinishCard, now int64) error {
	if err := c.operatorAccess(ctx); err != nil {
		return err
	}
	if owner == "" || !operatorLocalOID.MatchString(card.SHA) || now < card.CreatedAt || now >= card.ExpiresAt {
		return ErrOperatorInput
	}
	receipt, err := json.Marshal(card)
	if err != nil {
		return err
	}
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var episode string
	err = tx.QueryRowContext(ctx, `SELECT episode_id FROM operator_actions WHERE id=? AND digest=? AND generation=? AND owner=?
		AND kind='finish' AND state IN ('claimed','running') AND v3_id IS NULL`, cas.ID, cas.Digest[:], cas.Generation, owner).Scan(&episode)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOperatorConflict
	}
	if err != nil {
		return err
	}
	if err := checkVerbRequestRow(card.Row(episode)); err != nil {
		return err
	}
	// A reserved commit has no receipt (schema CHECK), so only an observation decodes.
	var raw []byte
	err = tx.QueryRowContext(ctx, `SELECT receipt FROM operator_action_steps WHERE action_id=? AND kind='commit'`, cas.ID).Scan(&raw)
	var commit OperatorFinishLocalCommit
	if err != nil || json.Unmarshal(raw, &commit) != nil || commit.State != OperatorLocalCommitDone || commit.SHA != card.SHA {
		return ErrOperatorConflict
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO operator_action_steps (kind, identity, action_id, phase, version, owner, created_at, receipt)
		VALUES ('v3-card', ?, ?, 'observed', 1, ?, ?, ?)`, card.Request, cas.ID, owner, now, receipt); err != nil {
		return fmt.Errorf("%w: %v", ErrOperatorConflict, err)
	}
	res, err := tx.ExecContext(ctx, `UPDATE operator_actions SET state='awaiting-pr-confirmation', v3_id=?, generation=generation+1
		WHERE id=?`, card.Request, cas.ID)
	if err := operatorChangedOne(res, err); err != nil {
		return err
	}
	return tx.Commit()
}

// OperatorFinishCard reads back the frozen card of an awaiting finish action
// across a restart. The receipt must name the action's own linked request.
func (c *Credentials) OperatorFinishCard(ctx context.Context, cas OperatorCAS) (OperatorFinishCard, error) {
	var card OperatorFinishCard
	if err := c.operatorAccess(ctx); err != nil {
		return card, err
	}
	var raw []byte
	var linked string
	err := c.db.QueryRowContext(ctx, `SELECT s.receipt, a.v3_id FROM operator_actions a JOIN operator_action_steps s
		ON s.action_id=a.id AND s.kind='v3-card' AND s.identity=a.v3_id AND s.owner=a.owner
		WHERE a.id=? AND a.digest=? AND a.generation=? AND a.state='awaiting-pr-confirmation'`, cas.ID, cas.Digest[:], cas.Generation).Scan(&raw, &linked)
	if errors.Is(err, sql.ErrNoRows) {
		return card, ErrOperatorMissing
	}
	if err != nil {
		return card, err
	}
	if json.Unmarshal(raw, &card) != nil || card.Request != linked {
		return OperatorFinishCard{}, ErrOperatorConflict
	}
	return card, nil
}

// operatorCardLive is the linked-card guard (design §4.3 F1 step 3, AM6). A
// V3 request no runner froze is a standalone card and passes. A frozen one
// needs its action awaiting it under the owner that froze it.
func operatorCardLive(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, id string) error {
	var linked, live int
	err := q.QueryRowContext(ctx, `SELECT count(*), count(CASE WHEN a.state='awaiting-pr-confirmation' AND a.v3_id=s.identity
		AND a.owner=s.owner THEN 1 END) FROM operator_action_steps s JOIN operator_actions a ON a.id=s.action_id
		WHERE s.kind='v3-card' AND s.identity=?`, id).Scan(&linked, &live)
	if err != nil {
		return err
	}
	if linked != 0 && live != 1 {
		return fmt.Errorf("%w: %s", ErrOperatorCardUnlinked, id)
	}
	return nil
}

// OperatorCardLive is the daemon's read of the linked-card guard before it
// records a world decision. ConsumeVerbRequest repeats it in its transaction.
func (c *Credentials) OperatorCardLive(ctx context.Context, id string) error {
	if err := requireDeadline(ctx); err != nil {
		return err
	}
	if c.version < 10 {
		return nil
	}
	return operatorCardLive(ctx, c.db, id)
}

// NextOperatorFinishCard is the runner's bounded selector for the V3 hand-off
// (S10 plan §1.5 premise 3), which NextOperatorFinish never revisits: an owned
// finish action with an observed local commit and no frozen card yet, or an
// awaiting action whose fresh frozen card has no V3 row and no live pending
// competitor for the episode (design §3.3), or (S10c) an awaiting action whose
// fresh card's V3 row was approved and whose push is not yet reserved, for the
// read-back; or an awaiting action whose card expired before dispatch, for the expiry transition.
// It selects by the action's own
// recorded owner, as NextOperatorFinish does: the caller acts on it only while
// its own heartbeat is the live one (one kernel runner lock), so a previous
// runner process's action is recovered and a live runner's is never taken.
func (c *Credentials) NextOperatorFinishCard(ctx context.Context, now int64) (OperatorActionRow, error) {
	if err := c.operatorAccess(ctx); err != nil {
		return OperatorActionRow{}, err
	}
	return scanOperatorAction(c.db.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions
		WHERE kind='finish' AND (state IN ('claimed','running')
		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='commit'
			AND json_extract(s.receipt,'$.state')='local-commit-done')
		AND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card')
		OR state='awaiting-pr-confirmation'
		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card'
			AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')>?)
		AND (NOT EXISTS (SELECT 1 FROM verb_requests v WHERE v.request_id=operator_actions.v3_id
			OR v.episode_id=operator_actions.episode_id AND v.consumed_at IS NULL AND v.expires_at>?)
		OR EXISTS (SELECT 1 FROM verb_requests v WHERE v.request_id=operator_actions.v3_id AND v.outcome='approved')
		AND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='push'))
		OR state='awaiting-pr-confirmation'
		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card'
			AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')<=?)
		AND `+finishCardCanExpire+`)
		ORDER BY created_at,id LIMIT 1`, now, now, now))
}

// An existing push permits expiry only while it is the linked decision's
// undispatched reservation under the action's owner. Its exact identity is
// unique by schema, so any second or malformed push also blocks expiry.
// Neither expiry nor definitive push rejection can certify a terminal
// no-effect boundary if the same action has any later remote reservation.
const finishNoLaterRemoteStep = `NOT EXISTS (
	SELECT 1 FROM operator_action_steps later
	WHERE later.action_id=operator_actions.id AND later.kind IN ('label','pull-request','record','cleanup'))`

const finishCardCanExpire = finishNoLaterRemoteStep + ` AND NOT EXISTS (
	SELECT 1 FROM operator_action_steps p
	WHERE p.action_id=operator_actions.id AND p.kind='push'
	AND (p.phase<>'reserved' OR p.version<>1 OR p.owner<>operator_actions.owner
		OR NOT EXISTS (SELECT 1 FROM verb_requests v WHERE v.request_id=operator_actions.v3_id
			AND v.outcome='approved' AND p.identity=v.request_id||'@'||v.decision_ref)))`

// ExpireOperatorFinishCard is the awaiting card's expiry transition (design §3.3 "Awaiting PR
// confirmation ... expires/cancels", "Expired / cancelled: preserve effects and status", judge-454
// N1): in one CAS update the awaiting finish action at cas, under owner, whose linked card is
// exactly card and has expired at now, becomes expired at the card's own expiry if no push was
// dispatched. It releases the owner and keeps the commit, v3_id and all receipts, including any
// admitted push. BeginOperatorFinishPush and this update fence each other in SQLite: dispatch
// advances the step, and expiry advances the action and removes its owner.
func (c *Credentials) ExpireOperatorFinishCard(ctx context.Context, cas OperatorCAS, owner string, card OperatorFinishCard, now int64) error {
	if err := c.operatorAccess(ctx); err != nil {
		return err
	}
	if owner == "" || now < card.ExpiresAt {
		return ErrOperatorInput
	}
	receipt, err := json.Marshal(card)
	if err != nil {
		return err
	}
	res, err := c.db.ExecContext(ctx, `UPDATE operator_actions SET state='expired', owner=NULL, terminal_at=?, generation=generation+1
		WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation' AND v3_id=?
		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card'
			AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND s.receipt=?)
		AND `+finishCardCanExpire,
		card.ExpiresAt, cas.ID, cas.Digest[:], cas.Generation, owner, card.Request, receipt)
	return operatorChangedOne(res, err)
}

// ErrVerbRequestCompetitor refuses a runner's linked card while another live
// request for the episode is pending: S3 would supersede it (design §3.3).
var ErrVerbRequestCompetitor = errors.New("store: another verb request for the episode is pending; a linked card does not supersede it")

// linkedCardPut is PutVerbRequest's guard for a card a finish runner froze, in
// the put's own transaction: the linked action must still await it under the
// owner that froze it, and no other live request for the episode may be
// pending, so the runner's put never supersedes a competitor (design §3.3).
// A standalone request has no v3-card step and passes unchanged.
func linkedCardPut(ctx context.Context, tx *sql.Tx, row VerbRequestRow, now int64) error {
	var linked, competing int
	err := tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM operator_action_steps WHERE kind='v3-card' AND identity=?),
		(SELECT count(*) FROM verb_requests WHERE episode_id=? AND consumed_at IS NULL AND expires_at>?)`,
		row.RequestID, row.EpisodeID, now).Scan(&linked, &competing)
	if err != nil || linked == 0 {
		return err
	}
	if err := operatorCardLive(ctx, tx, row.RequestID); err != nil {
		return err
	}
	if competing != 0 {
		return ErrVerbRequestCompetitor
	}
	return nil
}

// ReserveOperatorFinishPush is a verified read-back's durable outcome (design
// §4.3 F1 steps 4 and 6, §3.3 Git push): in one transaction the awaiting
// finish action at cas, under owner, whose linked card is exactly card and
// whose V3 row holds card's own bytes approved by approvedBy with decision,
// gets its one reserved push step, keyed by the request and decision, and
// its generation advances. The write admission deadline is the card's own
// signed expiry; the frozen scope's +900 s is not one (S10b plan §8 item 0).
// Nothing is pushed: the reservation admits the first remote write.
func (c *Credentials) ReserveOperatorFinishPush(ctx context.Context, cas OperatorCAS, owner string, card OperatorFinishCard,
	approvedBy, decision string, now int64) error {
	if err := c.operatorAccess(ctx); err != nil {
		return err
	}
	if owner == "" || approvedBy == "" || decision == "" || now < card.CreatedAt || now >= card.ExpiresAt {
		return ErrOperatorInput
	}
	receipt, err := json.Marshal(card)
	if err != nil {
		return err
	}
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var admitted int
	err = tx.QueryRowContext(ctx, `SELECT count(*) FROM operator_actions a
		JOIN operator_action_steps s ON s.action_id=a.id AND s.kind='v3-card' AND s.identity=a.v3_id AND s.owner=a.owner AND s.receipt=?
		JOIN verb_requests v ON v.request_id=a.v3_id AND v.request=? AND v.digest=? AND v.challenge=? AND v.expires_at=?
			AND v.outcome='approved' AND v.approved_by=? AND v.decision_ref=?
		WHERE a.id=? AND a.digest=? AND a.generation=? AND a.owner=? AND a.kind='finish' AND a.state='awaiting-pr-confirmation'
		AND NOT EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=a.id AND p.kind='push')`,
		receipt, card.Bytes, card.Digest, card.Challenge, card.ExpiresAt, approvedBy, decision,
		cas.ID, cas.Digest[:], cas.Generation, owner).Scan(&admitted)
	if err != nil {
		return err
	}
	if admitted != 1 {
		return ErrOperatorConflict
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO operator_action_steps (kind, identity, action_id, phase, version, owner, created_at)
		VALUES ('push', ?, ?, 'reserved', 1, ?, ?)`, card.Request+"@"+decision, cas.ID, owner, now); err != nil {
		return fmt.Errorf("%w: %v", ErrOperatorConflict, err)
	}
	res, err := tx.ExecContext(ctx, `UPDATE operator_actions SET generation=generation+1 WHERE id=? AND generation=?`, cas.ID, cas.Generation)
	if err := operatorChangedOne(res, err); err != nil {
		return err
	}
	return tx.Commit()
}
