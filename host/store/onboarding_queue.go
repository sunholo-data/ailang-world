package store

import (
	"context"
	"database/sql"
)

// onboardingQueueDecision classifies admission after shape and identity checks.
func onboardingQueueDecision(seen, same, occupied bool, pending int) string {
	switch {
	case seen && same:
		return "link"
	case seen || occupied:
		return "conflict"
	case pending >= 16:
		return "capacity"
	default:
		return "admit"
	}
}

// onboardingExpired projects expiry only while an action is pending.
func onboardingExpired(state string, expires, now int64) bool {
	return (state == "draft" || state == "requested" || state == "confirmed") && expires <= now
}

// onboardingQueueFacts reads admission facts in the writer's transaction.
// An empty episode disables operator episode exclusion for onboarding callers.
func onboardingQueueFacts(ctx context.Context, tx *sql.Tx, version int, now int64, id, episode string) (int, bool, error) {
	var operatorPending int
	var operatorBusy, episodeBusy bool
	if err := tx.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM operator_actions WHERE state IN ('requested','confirmed') AND expires_at > ?),
		EXISTS(SELECT 1 FROM operator_actions WHERE id = ?),
		EXISTS(SELECT 1 FROM operator_actions WHERE episode_id = ? AND ? <> '' AND terminal_at IS NULL)`,
		now, id, episode, episode).Scan(&operatorPending, &operatorBusy, &episodeBusy); err != nil {
		return 0, false, err
	}
	pending := operatorPending
	occupied := operatorBusy || episodeBusy
	if version >= onboardingVersion {
		var siblingPending int
		var siblingBusy bool
		if err := tx.QueryRowContext(ctx, `SELECT
			(SELECT count(*) FROM onboarding_actions WHERE state IN ('draft','requested','confirmed') AND expires_at > ?),
			EXISTS(SELECT 1 FROM onboarding_actions WHERE id = ?)`,
			now, id).Scan(&siblingPending, &siblingBusy); err != nil {
			return pending, occupied, err
		}
		pending += siblingPending
		occupied = occupied || siblingBusy
	}
	return pending, occupied, nil
}
