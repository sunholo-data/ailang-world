package coordinator

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
)

// verifyArchivedDescriptor checks stored selector evidence after replay verifies the source object.
func verifyArchivedDescriptor(ctx context.Context, reader *transitionreg.StoreReader, rec recordV2, recordedPlan []byte) error {
	ref, err := hashref.Parse(rec.RegistryRef)
	if err != nil {
		return fmt.Errorf("coordinator: archived registry reference: %w", err)
	}
	raw, err := reader.ReadArchivedRevision(ctx, ref)
	if err != nil {
		return err
	}
	declared := planRequirements(recordedPlan)
	pl, err := parsePlan(recordedPlan, declared)
	if err != nil || len(pl.Effects) != 1 || declared[0].Scope != approval.WorktreeFileScope ||
		rec.Plan != hashref.SumSHA256(recordedPlan).String() || string(pl.Canonical) != string(recordedPlan) {
		return fmt.Errorf("coordinator: archived selector plan mismatch")
	}
	access := transitionreg.EffectRequirement{Effect: declared[0].Effect, Scope: approval.WorktreeFileScope}
	var revision struct {
		Entries []struct {
			ID, TransitionFn, Interpreter string
			SemanticsEpoch                int64
			Access                        transitionreg.EffectRequirement
			DeclaredEffects               []transitionreg.EffectRequirement
		}
	}
	if err := json.Unmarshal(raw, &revision); err != nil {
		return err
	}
	for _, d := range revision.Entries {
		if d.ID != rec.SkillID {
			continue
		}
		if d.TransitionFn != rec.TransitionFn || d.Interpreter != rec.Interpreter ||
			d.SemanticsEpoch != rec.SemanticsEpoch || d.Access != access || !slices.Equal(d.DeclaredEffects, declared) {
			return fmt.Errorf("coordinator: archived descriptor fields mismatch")
		}
		return broker.ValidateManifest(broker.Manifest{
			TransitionID: rec.SkillID, Access: broker.Requirement(access), Declared: []broker.Requirement{broker.Requirement(declared[0])},
		})
	}
	return fmt.Errorf("coordinator: archived descriptor ID mismatch")
}
