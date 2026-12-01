package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sunholo-data/ailang-world/host/approval"
)

// OperatorFinishSuccessor binds a new review to exact retained preparation.
type OperatorFinishSuccessor struct {
	Action        OperatorCAS
	SHA           string
	ReceiptDigest [32]byte
}

type operatorFinishCarriedStep struct {
	Kind, Identity string
	Raw            []byte
}

type operatorFinishSourceReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// OperatorFinishRetained reads the most recent committed finish boundary for
// the episode. Missing means ordinary preparation may be reviewed. A present
// boundary with unproven effects conflicts even if an older action could retry.
func (c *Credentials) OperatorFinishRetained(ctx context.Context, episode string) (OperatorFinishSuccessor, OperatorActionRow, OperatorFinishJournal, error) {
	if err := c.operatorAccess(ctx); err != nil {
		return OperatorFinishSuccessor{}, OperatorActionRow{}, OperatorFinishJournal{}, err
	}
	ref, row, journal, _, err := readOperatorFinishSource(ctx, c.db, episode)
	return ref, row, journal, err
}

func readOperatorFinishSource(ctx context.Context, q operatorFinishSourceReader, episode string) (OperatorFinishSuccessor, OperatorActionRow, OperatorFinishJournal, []operatorFinishCarriedStep, error) {
	row, err := scanOperatorAction(q.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions
		WHERE episode_id=? AND kind='finish' AND (terminal_at IS NOT NULL OR state='uncertain')
		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='commit')
		ORDER BY rowid DESC LIMIT 1`, episode))
	if err != nil {
		return OperatorFinishSuccessor{}, row, OperatorFinishJournal{}, nil, err
	}
	ref, journal, steps, err := validateOperatorFinishSource(ctx, q, row)
	return ref, row, journal, steps, err
}

func validateOperatorFinishSource(ctx context.Context, q operatorFinishSourceReader, row OperatorActionRow) (OperatorFinishSuccessor, OperatorFinishJournal, []operatorFinishCarriedStep, error) {
	var ref OperatorFinishSuccessor
	var journal OperatorFinishJournal
	digest := sha256.Sum256(row.Action)
	action, err := approval.DecodeOperatorAction(row.Action)
	if err != nil || action.ID != row.ID || action.Kind != row.Kind || action.Episode != row.Episode || !bytes.Equal(row.Digest, digest[:]) {
		return ref, journal, nil, ErrOperatorConflict
	}
	review, err := approval.OperatorReviewDigest(action)
	if err != nil || !bytes.Equal(row.Review, review[:]) {
		return ref, journal, nil, ErrOperatorConflict
	}

	var owner string
	var raw []byte
	err = q.QueryRowContext(ctx, `SELECT s.owner,s.receipt FROM operator_action_steps s
		WHERE s.action_id=? AND s.kind='v3-card' AND s.identity=? AND s.phase='observed' AND s.version=1`,
		row.ID, row.V3ID).Scan(&owner, &raw)
	var card OperatorFinishCard
	if err != nil || json.Unmarshal(raw, &card) != nil || card.Request != row.V3ID || checkVerbRequestRow(card.Row(row.Episode)) != nil {
		return ref, journal, nil, ErrOperatorConflict
	}
	push, err := operatorFinishNoSend(ctx, q, row, owner, card)
	if err != nil {
		return ref, journal, nil, err
	}
	rows, err := q.QueryContext(ctx, `SELECT kind, identity, owner, receipt, version FROM operator_action_steps
		WHERE action_id=? AND kind IN ('checks','commit') ORDER BY rowid LIMIT 33`, row.ID)
	if err != nil {
		return ref, journal, nil, err
	}
	defer rows.Close()
	var steps []operatorFinishCarriedStep
	for rows.Next() {
		var s operatorFinishCarriedStep
		var stepOwner string
		var version int
		if err := rows.Scan(&s.Kind, &s.Identity, &stepOwner, &s.Raw, &version); err != nil {
			return ref, journal, nil, err
		}
		if stepOwner != owner || version != 2 {
			return ref, journal, nil, ErrOperatorConflict
		}
		steps = append(steps, s)
	}
	if err := rows.Err(); err != nil {
		return ref, journal, nil, err
	}
	if len(steps) == 0 || len(steps) > 32 {
		return ref, journal, nil, ErrOperatorConflict
	}
	last := steps[len(steps)-1]
	tree, exact := strings.CutPrefix(last.Identity, row.ID+":")
	if last.Kind != "commit" || !exact || !operatorLocalOID.MatchString(tree) ||
		json.Unmarshal(last.Raw, &journal.Commit) != nil || journal.Commit.State != OperatorLocalCommitDone ||
		journal.Commit.SHA != card.SHA || !operatorLocalOID.MatchString(journal.Commit.SHA) {
		return ref, journal, nil, ErrOperatorConflict
	}
	for i, step := range steps[:len(steps)-1] {
		var check OperatorFinishCheck
		if step.Kind != "checks" || step.Identity != fmt.Sprintf("%s:%02d", row.ID, i) ||
			json.Unmarshal(step.Raw, &check) != nil || check.Result != "passed" {
			return ref, journal, nil, ErrOperatorConflict
		}
		journal.Checks = append(journal.Checks, check)
	}
	journal.CommitKey.Identity = last.Identity
	evidence, err := json.Marshal(struct {
		State, Owner, Push string
		TerminalAt         int64
		Card               OperatorFinishCard
		Steps              []operatorFinishCarriedStep
	}{row.State, owner, push, row.TerminalAt, card, steps})
	if err != nil {
		return ref, journal, nil, err
	}
	ref = OperatorFinishSuccessor{Action: OperatorCAS{ID: row.ID, Digest: digest, Generation: row.Generation},
		SHA: journal.Commit.SHA, ReceiptDigest: sha256.Sum256(evidence)}
	return ref, journal, steps, nil
}

func operatorFinishNoSend(ctx context.Context, q operatorFinishSourceReader, row OperatorActionRow, owner string, card OperatorFinishCard) (string, error) {
	var noLater bool
	var pushes int
	var push string
	version := OperatorFinishPushAdmitted
	if row.State == "failed" {
		version = OperatorFinishPushDispatched
	}
	err := q.QueryRowContext(ctx, `SELECT `+finishNoLaterRemoteStep+`,
		(SELECT count(*) FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='push'),
		coalesce((SELECT s.identity FROM operator_action_steps s JOIN verb_requests v ON v.request_id=operator_actions.v3_id
		 WHERE s.action_id=operator_actions.id AND s.kind='push' AND s.owner=? AND s.phase='reserved' AND s.version=?
		 AND v.outcome='approved' AND s.identity=v.request_id||'@'||v.decision_ref
		 AND v.episode_id=operator_actions.episode_id AND v.request=? AND v.digest=? AND v.challenge=? AND v.expires_at=? AND v.created_at=? LIMIT 1),'')
		FROM operator_actions WHERE id=?`, owner, version, card.Bytes, card.Digest, card.Challenge, card.ExpiresAt, card.CreatedAt, row.ID).
		Scan(&noLater, &pushes, &push)
	if err != nil {
		return "", err
	}
	if noLater && (row.State == "expired" && row.TerminalAt == card.ExpiresAt && (pushes == 0 || pushes == 1 && push != "") ||
		row.State == "failed" && pushes == 1 && push != "") {
		return push, nil
	}
	return "", ErrOperatorConflict
}

// ClaimOperatorFinishSuccessor claims the new signed action and carries the
// exact source steps together. No terminal approval or outbound step is copied.
func (c *Credentials) ClaimOperatorFinishSuccessor(ctx context.Context, cas OperatorCAS, runner OperatorOwner, now int64, source OperatorFinishSuccessor) error {
	return c.claimOperatorAction(ctx, cas, runner, now, &source)
}

func carryOperatorFinishSource(ctx context.Context, tx *sql.Tx, row OperatorActionRow, owner string, now int64, reviewed OperatorFinishSuccessor) error {
	action, err := approval.DecodeOperatorAction(row.Action)
	if err != nil || row.Kind != "finish" {
		return ErrOperatorConflict
	}
	var manifest OperatorFinishReview
	for _, r := range action.Resolution {
		if r.Name == "finish_manifest" && json.Unmarshal([]byte(r.Value), &manifest) != nil {
			return ErrOperatorConflict
		}
	}
	if manifest.Successor == nil || *manifest.Successor != reviewed {
		return ErrOperatorConflict
	}
	current, source, _, steps, err := readOperatorFinishSource(ctx, tx, row.Episode)
	if err != nil {
		return err
	}
	if current != reviewed {
		return ErrOperatorConflict
	}
	for _, s := range steps {
		suffix := strings.TrimPrefix(s.Identity, source.ID+":")
		if _, err := tx.ExecContext(ctx, `INSERT INTO operator_action_steps
			(kind, identity, action_id, phase, version, owner, created_at, receipt)
			VALUES (?, ?, ?, 'observed', 2, ?, ?, ?)`, s.Kind, row.ID+":"+suffix, row.ID, owner, now, s.Raw); err != nil {
			return err
		}
	}
	return nil
}

const OperatorFinishRetryRemedy = "Retained evidence verified; request a fresh finish review in the World bar."

// OperatorFinishRetryReady checks the latest verified catalogue and its source
// checkpoint. Surface reads do not invoke Git or recompute the catalogue.
func (c *Credentials) OperatorFinishRetryReady(ctx context.Context, h OperatorHeartbeat, row OperatorActionRow, build string, now int64) bool {
	if (row.State != "expired" && row.State != "failed") || h.CatalogueGeneration <= 0 || !h.Available(build, "finish", now) {
		return false
	}
	action, err := approval.DecodeOperatorAction(row.Action)
	if err != nil {
		return false
	}
	m, err := h.FinishReview(row.Episode, action.Options.Preset)
	if err != nil || m.Successor == nil || m.Successor.Action.ID != row.ID {
		return false
	}
	ref, _, _, err := c.OperatorFinishRetained(ctx, row.Episode)
	return err == nil && ref == *m.Successor
}
