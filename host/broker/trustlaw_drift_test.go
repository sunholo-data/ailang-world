package broker

import (
	"strconv"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
	"github.com/sunholo-data/ailang-world/host/store"
)

// Row 275 follow-up A (coding-standards S3, D-WORLD-127): which publish outcomes reconcile, and
// which recovered effects are pending publishes, are bound to design_docs/sketches/approvallaw.ail
// by replaying its rows through AttendedPublishResult.Reconcilable and PendingPublishes.
func TestPublishRecoveryLaws(t *testing.T) {
	laws := approvalLawRows(t, "publishReconcilable", "pendingPublishes")
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"publishReconcilable": func(tb testing.TB, a []any) any {
			return AttendedPublishResult{Status: sketchtest.Str(tb, a, 0)}.Reconcilable()
		},
		"pendingPublishes": func(tb testing.TB, a []any) any {
			raw, ok := a[0].([]any)
			if !ok {
				tb.Fatalf("pendingPublishes row arg is %T, want a list", a[0])
			}
			var findings []IndeterminateEffect
			for i, e := range raw {
				s, ok := e.(string)
				if !ok {
					tb.Fatalf("effect %d is %T", i, e)
				}
				findings = append(findings, IndeterminateEffect{EffectIntent: store.EffectIntent{Effect: s, Ordinal: int64(i)}})
			}
			var got []string
			for _, f := range PendingPublishes(findings) {
				got = append(got, strconv.FormatInt(f.EffectIntent.Ordinal, 10))
			}
			return strings.Join(got, ",")
		},
	}, 9)
	t.Logf("evaluated %d publish recovery rows", n)
}
