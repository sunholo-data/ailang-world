package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/sunholo-data/ailang-world/host/approval"
)

type OnboardingWorkClass string

const (
	OnboardingWorkDraft     OnboardingWorkClass = "draft"
	OnboardingWorkConfirmed OnboardingWorkClass = "confirmed"
	OnboardingWorkClaimed   OnboardingWorkClass = "claimed"
	OnboardingWorkObserve   OnboardingWorkClass = "observe"
)

type OnboardingWorkItem struct {
	Class OnboardingWorkClass
	Row   OnboardingActionRow
}

func (c *Credentials) onboardingPreEffectRow(ctx context.Context, tx *sql.Tx, id string) (OnboardingActionRow, error) {
	row, err := c.onboardingWriteRow(ctx, tx, id)
	if err != nil {
		return OnboardingActionRow{}, err
	}
	var effects int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM onboarding_effects WHERE action_id = ?`, id).Scan(&effects); err != nil {
		return OnboardingActionRow{}, err
	}
	if effects != 0 {
		return OnboardingActionRow{}, ErrOperatorConflict
	}
	return row, nil
}

func (c *Credentials) NextOnboardingProfileWork(ctx context.Context, storePath, after string, now int64) (OnboardingWorkItem, string, error) {
	if err := c.onboardingAccess(ctx); err != nil {
		return OnboardingWorkItem{}, "", err
	}
	if storePath == "" {
		return OnboardingWorkItem{}, "", ErrOperatorInput
	}
	const q = `SELECT ` + onboardingColumns + ` FROM onboarding_actions WHERE store = ? AND kind = ?
		AND (state IN ('running','uncertain','claimed') OR (state = 'confirmed' AND confirmed_at <= ? AND expires_at > ?)
			OR (state = 'draft' AND created_at <= ? AND expires_at > ?)) AND id > ? ORDER BY id ASC LIMIT 1`
	row, err := scanOnboardingAction(c.db.QueryRowContext(ctx, q, storePath, approval.OnboardingProfilePropose, now, now, now, now, after))
	if errors.Is(err, ErrOperatorMissing) && after != "" {
		row, err = scanOnboardingAction(c.db.QueryRowContext(ctx, q, storePath, approval.OnboardingProfilePropose, now, now, now, now, ""))
	}
	if err != nil {
		return OnboardingWorkItem{}, "", err
	}
	class := OnboardingWorkDraft
	switch row.State {
	case "running", "uncertain":
		class = OnboardingWorkObserve
	case "claimed":
		class = OnboardingWorkClaimed
	case "confirmed":
		class = OnboardingWorkConfirmed
	}
	return OnboardingWorkItem{Class: class, Row: row}, row.ID, nil
}
