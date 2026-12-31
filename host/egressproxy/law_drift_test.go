package egressproxy

import (
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// TestEgressProxyLawDrift parses design_docs/sketches/egressproxy.ail and
// replays every inline test row against its Go mirror in law.go.
func TestEgressProxyLawDrift(t *testing.T) {
	laws := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "egressproxy.ail"), "sketches/egressproxy")
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"egressEffectAllowed": func(tb testing.TB, a []any) any {
			return EgressEffectAllowed(sketchtest.Str(tb, a, 0))
		},
		"egressHandleNameOk": func(tb testing.TB, a []any) any {
			return EgressHandleNameOk(sketchtest.Str(tb, a, 0))
		},
		"egressHostOk": func(tb testing.TB, a []any) any {
			return EgressHostOk(sketchtest.Str(tb, a, 0))
		},
		"egressMethodAllowed": func(tb testing.TB, a []any) any {
			return EgressMethodAllowed(sketchtest.Str(tb, a, 0))
		},
		"egressPathSafe": func(tb testing.TB, a []any) any {
			return EgressPathSafe(sketchtest.Str(tb, a, 0))
		},
		"egressPathMatchesPrefix": func(tb testing.TB, a []any) any {
			return EgressPathMatchesPrefix(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1))
		},
		"egressHeaderNameSafe": func(tb testing.TB, a []any) any {
			return EgressHeaderNameSafe(sketchtest.Str(tb, a, 0))
		},
		"egressStatusIsRedirect": func(tb testing.TB, a []any) any {
			return EgressStatusIsRedirect(int(sketchtest.Int(tb, a, 0)))
		},
		"egressBudgetNext": func(tb testing.TB, a []any) any {
			return int64(EgressBudgetNext(int(sketchtest.Int(tb, a, 0))))
		},
		"egressRequestRefusal": func(tb testing.TB, a []any) any {
			return EgressRequestRefusal(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
				sketchtest.Bool(tb, a, 4),
				sketchtest.Bool(tb, a, 5),
				sketchtest.Bool(tb, a, 6),
				sketchtest.Bool(tb, a, 7),
				sketchtest.Bool(tb, a, 8),
				int(sketchtest.Int(tb, a, 9)),
				sketchtest.Bool(tb, a, 10),
			)
		},
		"egressProviderKindOk": func(tb testing.TB, a []any) any {
			return EgressProviderKindOk(sketchtest.Str(tb, a, 0))
		},
		"egressOpRefOk": func(tb testing.TB, a []any) any {
			return EgressOpRefOk(sketchtest.Str(tb, a, 0))
		},
		"egressOpAccountOk": func(tb testing.TB, a []any) any {
			return EgressOpAccountOk(sketchtest.Str(tb, a, 0))
		},
		"egressBindingBudgetOk": func(tb testing.TB, a []any) any {
			return EgressBindingBudgetOk(int(sketchtest.Int(tb, a, 0)))
		},
		"egressBindingCountOk": func(tb testing.TB, a []any) any {
			return EgressBindingCountOk(int(sketchtest.Int(tb, a, 0)))
		},
		"egressBindingRefusal": func(tb testing.TB, a []any) any {
			return EgressBindingRefusal(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
				sketchtest.Bool(tb, a, 4),
				sketchtest.Bool(tb, a, 5),
				sketchtest.Bool(tb, a, 6),
				sketchtest.Bool(tb, a, 7),
				sketchtest.Bool(tb, a, 8),
				sketchtest.Bool(tb, a, 9),
			)
		},
		"egressReplayModeOk": func(tb testing.TB, a []any) any {
			return EgressReplayModeOk(sketchtest.Str(tb, a, 0))
		},
		"egressReplayRecordEligible": func(tb testing.TB, a []any) any {
			return EgressReplayRecordEligible(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
				sketchtest.Bool(tb, a, 4),
				sketchtest.Bool(tb, a, 5),
			)
		},
		"egressReplayLookupRefusal": func(tb testing.TB, a []any) any {
			return EgressReplayLookupRefusal(
				sketchtest.Bool(tb, a, 0),
				int(sketchtest.Int(tb, a, 1)),
				int(sketchtest.Int(tb, a, 2)),
			)
		},
		"egressAuditRedactionBadge": func(tb testing.TB, a []any) any {
			return EgressAuditRedactionBadge(int(sketchtest.Int(tb, a, 0)))
		},
		"egressAuditSummaryRefusal": func(tb testing.TB, a []any) any {
			return EgressAuditSummaryRefusal(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
				sketchtest.Bool(tb, a, 4),
				sketchtest.Bool(tb, a, 5),
				sketchtest.Bool(tb, a, 6),
				sketchtest.Bool(tb, a, 7),
				sketchtest.Bool(tb, a, 8),
			)
		},
	}, 195)
	t.Logf("evaluated %d egressproxy sketch rows", n)
}
