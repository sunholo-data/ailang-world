package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// OperatorFinishPR is the exact observed GitHub identity. The step's identity
// carries the linked card request and verified approval decision.
type OperatorFinishPR struct {
	ID, URL, State string
	Number         int
	Draft          bool
}

// NextOperatorFinishRemote selects work with an observed push. Give fresh work
// priority over read-only recovery so an uncertain reply cannot block it.
func (c *Credentials) NextOperatorFinishRemote(ctx context.Context, now int64) (OperatorActionRow, error) {
	if err := c.operatorAccess(ctx); err != nil {
		return OperatorActionRow{}, err
	}
	return scanOperatorAction(c.db.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions a
		WHERE kind='finish' AND state='awaiting-pr-confirmation'
		AND EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=a.id AND p.kind='push'
			AND p.owner=a.owner AND p.phase='observed' AND p.version=3)
		AND NOT EXISTS (SELECT 1 FROM operator_action_steps r WHERE r.action_id=a.id AND r.kind='pull-request'
			AND r.owner=a.owner AND r.phase='observed')
		AND (EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=a.id AND s.kind='v3-card'
			AND s.owner=a.owner AND s.identity=a.v3_id AND json_extract(s.receipt,'$.expiresAt')>?)
			OR EXISTS (SELECT 1 FROM operator_action_steps d WHERE d.action_id=a.id AND d.owner=a.owner
				AND d.kind IN ('label','pull-request') AND d.phase='reserved' AND d.version=2))
		ORDER BY EXISTS (SELECT 1 FROM operator_action_steps d WHERE d.action_id=a.id
			AND d.kind IN ('label','pull-request') AND d.phase='reserved' AND d.version=2),
			created_at,id LIMIT 1`, now))
}

// AdvanceOperatorFinishRemote reserves version 1 or records version 2
// immediately before the write. Both arms require the exact card and observed
// push, live key deadline, action CAS and the recorded owner.
func (c *Credentials) AdvanceOperatorFinishRemote(ctx context.Context, key OperatorStepKey,
	card OperatorFinishCard, pushed OperatorFinishPushed, now, deadline int64) error {
	if err := c.operatorAccess(ctx); err != nil {
		return err
	}
	if (key.Kind != "label" && key.Kind != "pull-request") || key.Version < 1 || key.Version > 2 ||
		now < card.CreatedAt || now >= min(card.ExpiresAt, deadline) {
		return ErrOperatorInput
	}
	cardBytes, err := json.Marshal(card)
	if err != nil {
		return err
	}
	pushBytes, err := json.Marshal(pushed)
	if err != nil {
		return err
	}
	res, err := c.db.ExecContext(ctx, `INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at)
		SELECT ?,p.identity,a.id,'reserved',1,a.owner,? FROM operator_actions a
		JOIN operator_action_steps p ON p.action_id=a.id AND p.kind='push' AND p.owner=a.owner
			AND p.phase='observed' AND p.version=3 AND p.identity=? AND p.receipt=?
		JOIN operator_action_steps s ON s.action_id=a.id AND s.kind='v3-card'
			AND s.owner=a.owner AND s.identity=a.v3_id AND s.receipt=?
		WHERE a.id=? AND a.digest=? AND a.generation=? AND a.owner=? AND a.kind='finish'
			AND a.state='awaiting-pr-confirmation'
			AND (?=1 OR EXISTS (SELECT 1 FROM operator_action_steps d WHERE d.action_id=a.id
				AND d.kind=? AND d.identity=p.identity))
		ON CONFLICT(kind,identity) DO UPDATE SET version=2, created_at=excluded.created_at
		WHERE ?=2 AND action_id=excluded.action_id AND owner=excluded.owner AND phase='reserved' AND version=1`,
		key.Kind, now, key.Identity, pushBytes, cardBytes, key.Action.ID, key.Action.Digest[:], key.Action.Generation,
		key.Owner, key.Version, key.Kind, key.Version)
	return operatorChangedOne(res, err)
}

// Href returns only the canonical GitHub pull-request URL for the pinned repository.
func (p OperatorFinishPR) Href(repo string) string {
	want := "https://github.com/" + repo + "/pull/" + strconv.Itoa(p.Number)
	if repo == "" || p.Number <= 0 || !strings.EqualFold(p.URL, want) {
		return ""
	}
	return p.URL
}

// RemoteStatus projects the durable result shared by the CLI and action card.
// The caller supplies the pinned repository's validated PR URL if observed.
func (j OperatorFinishJournal) RemoteStatus(request, href string) string {
	line := fmt.Sprintf("local commit %s pushed to %s; PR confirmation %s verified; ", j.Commit.SHA, j.Pushed.Ref, request)
	switch {
	case href != "":
		return line + "pull request " + href + "; finish record and cleanup pending"
	case j.PRPending:
		return line + "pull request dispatched; outcome unproven, checking GitHub without another create"
	default:
		return line + "pull request pending"
	}
}
