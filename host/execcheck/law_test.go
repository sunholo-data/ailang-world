package execcheck

import (
	"github.com/sunholo-data/ailang-world/host/sketchtest"
	"testing"
)

func TestExecCheckLaws(t *testing.T) {
	laws := sketchtest.Pick(t, sketchtest.Load(t, "../../design_docs/sketches/onboarding.ail", "sketches/onboarding"), "longGrantMissing", "toolPathFinding")
	if len(laws["longGrantMissing"]) != 4 || len(laws["toolPathFinding"]) != 9 {
		t.Fatalf("law rows: %d / %d", len(laws["longGrantMissing"]), len(laws["toolPathFinding"]))
	}
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"longGrantMissing": func(tb testing.TB, a []any) any {
			return longGrantMissing(sketchtest.Bool(tb, a, 0), sketchtest.Bool(tb, a, 1), int(sketchtest.Int(tb, a, 2)))
		},
		"toolPathFinding": func(tb testing.TB, a []any) any {
			return int64(toolPathFinding(sketchtest.Bool(tb, a, 0), sketchtest.Bool(tb, a, 1), sketchtest.Bool(tb, a, 2), sketchtest.Bool(tb, a, 3),
				sketchtest.Bool(tb, a, 4), sketchtest.Bool(tb, a, 5), sketchtest.Bool(tb, a, 6)))
		},
	}, 13)
	if n != 13 {
		t.Fatalf("replayed %d rows", n)
	}
}
