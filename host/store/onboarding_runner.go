package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/sunholo-data/ailang-world/host/approval"
)

const OperatorOnboardingCatalogueKey = "_onboarding"

type OperatorOnboardingCapability struct {
	Kind   string `json:"kind"`
	Policy string `json:"policy"`
}

func onboardingRunnerAdmits(exactReady, ownerOk, exactAvailable, startAvailable, capValid bool, actionKind, capKind string, policyOk bool) bool {
	if exactReady {
		return ownerOk && exactAvailable
	}
	return ownerOk && startAvailable && capValid && actionKind == approval.OnboardingProfilePropose && capKind == approval.OnboardingProfilePropose && policyOk
}

func decodeOnboardingCapability(catalogue []byte) (OperatorOnboardingCapability, bool) {
	var top map[string]json.RawMessage
	var cap OperatorOnboardingCapability
	if len(catalogue) == 0 || len(catalogue) > 16*approval.MaxOperatorActionBytes || json.Unmarshal(catalogue, &top) != nil {
		return cap, false
	}
	raw, ok := top[OperatorOnboardingCatalogueKey]
	if !ok || approval.DecodeOperatorObject(raw, &cap, "kind", "policy") != nil || cap.Kind == "" || cap.Policy == "" {
		return OperatorOnboardingCapability{}, false
	}
	return cap, true
}

const onboardingRunnerSelect = `SELECT owner, generation, protocol, build, readiness, seen_at
	FROM operator_runner_state WHERE singleton = 1 AND readiness = ?`

func onboardingRunner(ctx context.Context, tx *sql.Tx, runner OperatorOwner, a approval.OnboardingAction, now int64) error {
	var h OperatorHeartbeat
	err := tx.QueryRowContext(ctx, onboardingRunnerSelect, a.Kind).
		Scan(&h.Owner.Nonce, &h.Owner.Generation, &h.Protocol, &h.Build, &h.Readiness, &h.SeenAt)
	if err == nil {
		if !onboardingRunnerAdmits(true, h.Owner == runner, h.Available(a.Service.Build, a.Kind, now), false, false, a.Kind, "", false) {
			return ErrOperatorRunner
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	err = tx.QueryRowContext(ctx, `SELECT owner, generation, protocol, build, readiness, seen_at, catalogue
		FROM operator_runner_state WHERE singleton = 1`).
		Scan(&h.Owner.Nonce, &h.Owner.Generation, &h.Protocol, &h.Build, &h.Readiness, &h.SeenAt, &h.Catalogue)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrOperatorRunner
		}
		return err
	}
	cap, capValid := decodeOnboardingCapability(h.Catalogue)
	if !onboardingRunnerAdmits(false, h.Owner == runner, false, h.Available(a.Service.Build, "start", now),
		capValid, a.Kind, cap.Kind, cap.Policy != "" && cap.Policy == a.Policy) {
		return ErrOperatorRunner
	}
	return nil
}
