package schedule

import (
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

func TestScheduleOutcomeSketchDrift(t *testing.T) {
	rows := sketchtest.Load(t, "../../design_docs/sketches/scheduleoutcome.ail", "sketches/scheduleoutcome")
	if len(rows["episodeOutcome"]) != 6 || len(rows["deliveryAutoMergeAllowed"]) != 5 {
		t.Fatal("want six outcome rows and five delivery rows")
	}
	if n := sketchtest.Replay(t, rows, map[string]sketchtest.Mirror{
		"episodeOutcome": func(tb testing.TB, a []any) any {
			return EpisodeOutcome(sketchtest.Bool(tb, a, 0), int(sketchtest.Int(tb, a, 1)), sketchtest.Str(tb, a, 2))
		},
		"deliveryAutoMergeAllowed": func(tb testing.TB, a []any) any {
			return DeliveryAutoMergeAllowed(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1))
		},
	}, 11); n != 11 {
		t.Fatalf("want 11 rows, got %d", n)
	}
}
