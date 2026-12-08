package transitionreg

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
)

func TestPackageScopeDescriptorShape(t *testing.T) {
	const write, del, selector = broker.EffectWorkspaceWrite, broker.EffectWorkspaceDelete, "worktree-file"
	descriptor := func(id, effect, scope string) Descriptor {
		d := validDescriptor()
		d.ID = id
		d.Access = EffectRequirement{effect, scope, 0}
		d.DeclaredEffects = []EffectRequirement{{effect, scope, 1}}
		return d
	}
	check := func(t *testing.T, d Descriptor, want string) {
		t.Helper()
		snap := descriptorSnapshot(d)
		before := cloneSnapshot(snap)
		err := snap.entries[0].validateStagedDescriptor()
		if fmt.Sprint(err) != want || !reflect.DeepEqual(snap, before) {
			t.Errorf("staged selector shape %+v: want %q and unchanged snapshot, got %v", d, want, err)
		}
	}
	t.Run("unlisted-id", func(t *testing.T) {
		check(t, descriptor("ailang-delete", del, selector), "<nil>")
		check(t, descriptor("package-write", write, selector), `broker: file selector is unavailable for transition "package-write"`)
	})
	const mismatch = `broker: invalid file selector requirements for transition "ailang-write"`
	t.Run("access-effect-and-cost", func(t *testing.T) {
		for _, access := range []EffectRequirement{{del, selector, 0}, {write, selector, 1}} {
			d := descriptor("ailang-write", write, selector)
			d.Access = access
			check(t, d, mismatch)
		}
	})
	t.Run("declared-triple", func(t *testing.T) {
		for _, declared := range []EffectRequirement{{del, selector, 1}, {write, "worktree", 1}, {write, selector, 0}} {
			d := descriptor("ailang-write", write, selector)
			d.DeclaredEffects[0] = declared
			check(t, d, mismatch)
		}
	})
	t.Run("extra-declaration", func(t *testing.T) {
		d := descriptor("ailang-write", write, selector)
		d.DeclaredEffects = append(d.DeclaredEffects, EffectRequirement{write, "worktree", 1})
		check(t, d, mismatch)
	})
	t.Run("concrete-and-alias", func(t *testing.T) {
		for _, scope := range []string{"package:packages/a-b_0", " PaCkAgE :packages/a-b_0"} {
			d := descriptor("ailang-write", write, "worktree")
			refusal := fmt.Sprintf("reserved scope %q is disabled in live descriptors", scope)
			d.Access.Scope = scope
			check(t, d, "access: "+refusal)
			d.Access.Scope = "worktree"
			d.DeclaredEffects[0].Scope = scope
			check(t, d, "declared effect: "+refusal)
		}
	})
}
