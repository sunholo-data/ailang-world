package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/sunholo-data/ailang-world/host/approval"
)

// onboardingRunnerSelect picks the singleton row by its exact onboarding readiness. The V4
// wildcard `both` is never selected: no wildcard grants onboarding.
const onboardingRunnerSelect = `SELECT owner, generation, protocol, build, readiness, seen_at
	FROM operator_runner_state WHERE singleton = 1 AND readiness = ?`

// onboardingRunner reads the shared heartbeat on the caller's tx and requires the complete
// expected owner and the existing Available law for the action's signed build and kind.
func onboardingRunner(ctx context.Context, tx *sql.Tx, runner OperatorOwner, a approval.OnboardingAction, now int64) error {
	var h OperatorHeartbeat
	err := tx.QueryRowContext(ctx, onboardingRunnerSelect, a.Kind).
		Scan(&h.Owner.Nonce, &h.Owner.Generation, &h.Protocol, &h.Build, &h.Readiness, &h.SeenAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOperatorRunner
	}
	if err != nil {
		return err
	}
	if h.Owner != runner || !h.Available(a.Service.Build, a.Kind, now) {
		return ErrOperatorRunner
	}
	return nil
}
