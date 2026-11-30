package store

import (
	"context"
	"encoding/json"
)

const finishCleanupAction = `a.id=? AND a.digest=? AND a.generation=? AND a.owner=?
	AND a.kind='finish' AND a.state='awaiting-pr-confirmation'
	AND EXISTS (SELECT 1 FROM operator_action_steps r WHERE r.action_id=a.id AND r.owner=a.owner
		AND r.kind='record' AND r.identity=? AND r.phase='observed' AND r.version=3 AND r.receipt=?)`

// OperatorFinishCleanup freezes both local targets in one store write. A
// reserved step's receipt must be NULL by schema, so targets is its own row.
type OperatorFinishCleanup struct {
	Worktree, Admin, Ref, SHA, Record string
	Credentials                       []string
}

func (c *Credentials) NextOperatorFinishCleanup(ctx context.Context) (OperatorActionRow, error) {
	if err := c.operatorAccess(ctx); err != nil {
		return OperatorActionRow{}, err
	}
	return scanOperatorAction(c.db.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions a
		WHERE a.kind='finish' AND a.state='awaiting-pr-confirmation'
		AND EXISTS (SELECT 1 FROM operator_action_steps r WHERE r.action_id=a.id AND r.owner=a.owner
			AND r.kind='record' AND r.phase='observed' AND r.version=3)
		ORDER BY a.created_at,a.id LIMIT 1`))
}

func (c *Credentials) ReserveOperatorFinishCleanup(ctx context.Context, record OperatorStepKey,
	evidence []byte, targets OperatorFinishCleanup, now int64) error {
	if err := c.operatorAccess(ctx); err != nil {
		return err
	}
	raw, err := json.Marshal(targets)
	if err != nil {
		return err
	}
	result, err := c.db.ExecContext(ctx, `INSERT INTO operator_action_steps
		(kind,identity,action_id,phase,version,owner,created_at,receipt)
		SELECT 'cleanup',a.id||':'||s.target,a.id,s.phase,1,a.owner,?,s.receipt
		FROM operator_actions a CROSS JOIN
			(SELECT 'targets' AS target,'observed' AS phase,? AS receipt
			UNION ALL SELECT 'detach','reserved',NULL
			UNION ALL SELECT 'revoke','reserved',NULL) s
		WHERE `+finishCleanupAction, now, raw, record.Action.ID, record.Action.Digest[:],
		record.Action.Generation, record.Owner, record.Identity, evidence)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 3 {
		return ErrOperatorConflict
	}
	return nil
}

// AdvanceOperatorFinishCleanup uses reserved v1, dispatched (reserved v2),
// and observed v3. Only the observed step carries the exact frozen bytes.
func (c *Credentials) AdvanceOperatorFinishCleanup(ctx context.Context, record OperatorStepKey, evidence, targets []byte,
	name string, current int64) error {
	if err := c.operatorAccess(ctx); err != nil {
		return err
	}
	if (name != "detach" && name != "revoke") || (current != 1 && current != 2) {
		return ErrOperatorInput
	}
	result, err := c.db.ExecContext(ctx, `UPDATE operator_action_steps SET version=version+1,
		phase=CASE WHEN version=2 THEN 'observed' ELSE 'reserved' END,
		receipt=CASE WHEN version=2 THEN ? ELSE NULL END
		WHERE action_id=? AND kind='cleanup' AND identity=? AND owner=? AND phase='reserved' AND version=?
		AND EXISTS (SELECT 1 FROM operator_actions a JOIN operator_action_steps t
			ON t.action_id=a.id AND t.kind='cleanup' AND t.identity=a.id||':targets' AND t.owner=a.owner
			AND t.phase='observed' AND t.version=1 AND t.receipt=?
			WHERE `+finishCleanupAction+`
			AND (?='detach' OR EXISTS (SELECT 1 FROM operator_action_steps d WHERE d.action_id=a.id
				AND d.kind='cleanup' AND d.identity=a.id||':detach' AND d.owner=a.owner
				AND d.phase='observed' AND d.version=3 AND d.receipt=t.receipt)))`,
		targets, record.Action.ID, record.Action.ID+":"+name, record.Owner, current, targets,
		record.Action.ID, record.Action.Digest[:], record.Action.Generation, record.Owner, record.Identity, evidence, name)
	return operatorChangedOne(result, err)
}

func (c *Credentials) CompleteOperatorFinishCleanup(ctx context.Context, record OperatorStepKey,
	evidence, targets []byte, now int64) error {
	if err := c.operatorAccess(ctx); err != nil {
		return err
	}
	// Keep the action kind and state literal here for the lifecycle drift test.
	result, err := c.db.ExecContext(ctx, `UPDATE operator_actions SET state='succeeded',owner=NULL,terminal_at=?
		WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation'
		AND EXISTS (SELECT 1 FROM operator_action_steps r WHERE r.action_id=operator_actions.id
			AND r.owner=operator_actions.owner AND r.kind='record' AND r.identity=?
			AND r.phase='observed' AND r.version=3 AND r.receipt=?)
		AND 2=(SELECT count(*) FROM operator_action_steps s WHERE s.action_id=operator_actions.id
			AND s.owner=operator_actions.owner AND s.kind='cleanup' AND s.identity IN
			(operator_actions.id||':detach',operator_actions.id||':revoke')
			AND s.phase='observed' AND s.version=3 AND s.receipt=?)`,
		now, record.Action.ID, record.Action.Digest[:], record.Action.Generation, record.Owner, record.Identity, evidence, targets)
	return operatorChangedOne(result, err)
}
