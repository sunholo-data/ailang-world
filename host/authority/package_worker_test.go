package authority

import (
	"errors"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
)

func TestPackageWorkerGrantSet(t *testing.T) {
	const now = 10
	const scope = "package:packages/san"
	const worktree = broker.WorkspaceScope
	grant := func(effect, scope string) broker.Capability {
		return broker.Capability{Effect: effect, Scope: scope, Budget: 5, ExpiresAt: 20}
	}
	write := grant(broker.EffectWorkspaceWrite, scope)
	broadWrite := grant(broker.EffectWorkspaceWrite, worktree)
	expired := write
	expired.ExpiresAt = now - 1
	validate := broker.ValidatePackageWorkerGrantSet
	for _, row := range []struct {
		name   string
		grants []broker.Capability
		error  string
	}{
		{"expired-worker", []broker.Capability{broadWrite, expired}, "package worker refuses"},
		{"two-roots", []broker.Capability{write, grant(broker.EffectWorkspaceDelete, "package:packages/game")}, "package worker refuses"},
		{"duplicate", []broker.Capability{write, expired}, "package worker refuses"},
		{"scope-syntax-first", []broker.Capability{write, broadWrite, grant(broker.EffectWorkspaceRead, scope)}, "package grant scope requires"},
		{"legacy", []broker.Capability{broadWrite, broadWrite, grant(broker.EffectWorkspaceRead, " Legacy Scope ")}, ""},
	} {
		t.Run(row.name, func(t *testing.T) {
			err := validate(row.grants)
			if row.error == "" && err != nil || row.error != "" && (err == nil || !strings.Contains(err.Error(), row.error)) {
				t.Fatalf("worker-set validation = %v, want error substring %q (empty means success)", err, row.error)
			}
		})
	}
	t.Run("process-grants", func(t *testing.T) {
		for _, effect := range []string{broker.EffectAilangCheck, broker.EffectAilangCLI,
			broker.EffectAilangRun, broker.EffectAilangRunEnv, broker.EffectAilangRunNet,
			broker.EffectWorkspaceExec, broker.EffectWorkspaceExecLong} {
			process := grant(effect, worktree)
			if effect == broker.EffectWorkspaceExecLong {
				process.Budget = 0
			}
			if err := validate([]broker.Capability{write, process}); err == nil {
				t.Fatalf("worker accepted %s with budget %d", process.Effect, process.Budget)
			}
		}
	})
	t.Run("mint-validation-order", func(t *testing.T) {
		ctx, st := boundedTestContext(t), newTestStore(t)
		const episode = "ep-package-worker"
		valid := []broker.Capability{write, grant(broker.EffectWorkspaceDelete, scope),
			grant(broker.EffectWorkspaceRead, worktree), grant(broker.EffectWorkspaceRead, "episode"),
			grant(broker.EffectWorkspaceRead, "history"), grant(broker.EffectAilangDiscover, worktree),
			grant(broker.EffectAilangDiscover, broker.SkillScope)}
		if _, _, _, err := Mint(ctx, st, episode, valid, 30, now, nil); !errors.Is(err, errReservedGrantScope) {
			t.Fatalf("valid worker mint = %v, want staging refusal", err)
		}
		invalid := []broker.Capability{write, broadWrite}
		want := validate(invalid)
		if _, _, _, err := Mint(ctx, st, episode, invalid, 30, now, nil); want == nil || err == nil ||
			errors.Is(err, errReservedGrantScope) || err.Error() != want.Error() {
			t.Fatalf("invalid worker mint = %v, want worker validation error before staging refusal", err)
		}
		assertNoPackageSession(t, st, episode)
	})
}
