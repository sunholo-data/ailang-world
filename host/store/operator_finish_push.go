package store

import (
	"context"
	"encoding/json"
)

// OperatorFinishPushed is the observed receipt of a finish push (design §3.3 Git push): the
// approved remote URL, the full branch ref, the exact SHA now at that ref and the ref's value the
// runner read before it dispatched ("" when the branch was absent).
type OperatorFinishPushed struct {
	State  string `json:"state"`
	Remote string `json:"remote"`
	Ref    string `json:"ref"`
	SHA    string `json:"sha"`
	Before string `json:"before"`
}

// OperatorFinishPushDone is the one observed push state.
const OperatorFinishPushDone = "pushed"

// Push step versions (schema 10 admits them; no new state or column): the read-back reserves
// version 1, BeginOperatorFinishPush records the write-ahead dispatch as version 2, and
// ObserveOperatorStep records the receipt as observed version 3.
const (
	OperatorFinishPushAdmitted   int64 = 1
	OperatorFinishPushDispatched int64 = 2
)

// PushStatus projects the retained commit before a push is observed, including card expiry.
func (j OperatorFinishJournal) PushStatus(request string, expired, failed bool) string {
	line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + request + " "
	if j.PushPhase == "reserved" && j.PushKey.Version == OperatorFinishPushDispatched {
		if failed {
			return line + "verified; push rejected; the runner stopped before opening a pull request"
		}
		return line + "verified; push dispatched; outcome unproven, checking the remote without another push"
	}
	if expired {
		if j.PushPhase == "reserved" && j.PushKey.Version == OperatorFinishPushAdmitted {
			return line + "expired after the push was admitted; no push was dispatched and the commit stays local"
		}
		return line + "expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"
	}
	return line + "verified; the push is admitted until the card expires"
}

// NextOperatorFinishPush is the runner's bounded selector for the push turn (S11, judge-454 N2): an
// awaiting finish action whose push is reserved and not observed, either never dispatched while its
// linked card is fresh, or dispatched (any time), for read-only reconciliation.
func (c *Credentials) NextOperatorFinishPush(ctx context.Context, now int64) (OperatorActionRow, error) {
	if err := c.operatorAccess(ctx); err != nil {
		return OperatorActionRow{}, err
	}
	return scanOperatorAction(c.db.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions
		WHERE kind='finish' AND state='awaiting-pr-confirmation'
		AND EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=operator_actions.id AND p.kind='push'
			AND p.phase='reserved' AND p.owner=operator_actions.owner
			AND (p.version=2 OR p.version=1 AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id
				AND s.kind='v3-card' AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner
				AND json_extract(s.receipt,'$.expiresAt')>?)))
		ORDER BY created_at,id LIMIT 1`, now))
}

// BeginOperatorFinishPush is the push's write-ahead record (design §3.3 Git push, §4.3 F1 step 4):
// before the one dispatch, the admitted push of the awaiting action at cas, under owner, whose
// linked card is exactly card, becomes dispatched, only before the card's own signed expiry (a
// reserved push's own deadline). A second dispatch is refused: version 2 is never re-begun, so a
// crash after it is reconciled read-only from the exact remote ref.
func (c *Credentials) BeginOperatorFinishPush(ctx context.Context, cas OperatorCAS, owner string, card OperatorFinishCard,
	identity string, now int64) error {
	if err := c.operatorAccess(ctx); err != nil {
		return err
	}
	if owner == "" || identity == "" || now < card.CreatedAt || now >= card.ExpiresAt {
		return ErrOperatorInput
	}
	receipt, err := json.Marshal(card)
	if err != nil {
		return err
	}
	res, err := c.db.ExecContext(ctx, `UPDATE operator_action_steps SET version=2
		WHERE kind='push' AND identity=? AND action_id=? AND phase='reserved' AND version=1 AND owner=?
		AND EXISTS (SELECT 1 FROM operator_actions a JOIN operator_action_steps s ON s.action_id=a.id AND s.kind='v3-card'
			AND s.identity=a.v3_id AND s.owner=a.owner AND s.receipt=?
			WHERE a.id=? AND a.digest=? AND a.generation=? AND a.owner=? AND a.kind='finish' AND a.state='awaiting-pr-confirmation')`,
		identity, cas.ID, owner, receipt, cas.ID, cas.Digest[:], cas.Generation, owner)
	return operatorChangedOne(res, err)
}

// FailOperatorFinishPush ends the action after a definitive Git refusal. The
// terminal action and unchanged dispatched step retain the attempted write
// without making it eligible for pull request creation or reconciliation.
func (c *Credentials) FailOperatorFinishPush(ctx context.Context, key OperatorStepKey, now int64) error {
	if err := c.operatorAccess(ctx); err != nil {
		return err
	}
	cas := key.Action
	res, err := c.db.ExecContext(ctx, `UPDATE operator_actions SET state='failed', owner=NULL, terminal_at=?, generation=generation+1
		WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation'
		AND EXISTS (SELECT 1 FROM operator_action_steps p JOIN verb_requests v ON v.request_id=operator_actions.v3_id
			WHERE p.action_id=operator_actions.id AND p.kind='push' AND p.identity=? AND p.owner=operator_actions.owner
			AND p.phase='reserved' AND p.version=2 AND v.outcome='approved' AND p.identity=v.request_id||'@'||v.decision_ref)
		AND (SELECT count(*) FROM operator_action_steps p WHERE p.action_id=operator_actions.id AND p.kind='push')=1
		AND `+finishNoLaterRemoteStep,
		now, cas.ID, cas.Digest[:], cas.Generation, key.Owner, key.Identity)
	return operatorChangedOne(res, err)
}
