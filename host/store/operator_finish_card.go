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
// (S10 plan §1.5 premise 3), which NextOperatorFinish never revisits: owner's
// finish action with an observed local commit and no frozen card yet, or its
// awaiting action whose fresh frozen card has no V3 row and no pending
// competitor for the episode (design §3.3: a re-put would supersede it).
func (c *Credentials) NextOperatorFinishCard(ctx context.Context, owner string, now int64) (OperatorActionRow, error) {
	if err := c.operatorAccess(ctx); err != nil {
		return OperatorActionRow{}, err
	}
	return scanOperatorAction(c.db.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions
		WHERE kind='finish' AND owner=? AND (state IN ('claimed','running')
		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='commit'
			AND json_extract(s.receipt,'$.state')='local-commit-done')
		AND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card')
		OR state='awaiting-pr-confirmation'
		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card'
			AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')>?)
		AND NOT EXISTS (SELECT 1 FROM verb_requests v WHERE v.request_id=operator_actions.v3_id
			OR v.episode_id=operator_actions.episode_id AND v.consumed_at IS NULL))
		ORDER BY created_at,id LIMIT 1`, owner, now))
}
