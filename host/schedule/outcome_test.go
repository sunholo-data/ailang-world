package schedule

import (
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

func TestScheduleOutcomeSketchDrift(t *testing.T) {
	rows := sketchtest.Load(t, "../../design_docs/sketches/scheduleoutcome.ail", "sketches/scheduleoutcome")
	if len(rows["episodeOutcome"]) != 6 || len(rows["deliveryAutoMergeAllowed"]) != 5 || len(rows["episodeStartCount"]) != 6 {
		t.Fatal("want six outcome, five delivery and six count rows")
	}
	if n := sketchtest.Replay(t, rows, map[string]sketchtest.Mirror{
		"episodeOutcome": func(tb testing.TB, a []any) any {
			return EpisodeOutcome(sketchtest.Bool(tb, a, 0), int(sketchtest.Int(tb, a, 1)), sketchtest.Str(tb, a, 2))
		},
		"deliveryAutoMergeAllowed": func(tb testing.TB, a []any) any {
			return DeliveryAutoMergeAllowed(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1))
		},
		"episodeStartCount": func(tb testing.TB, a []any) any {
			return int64(EpisodeStartCount(int(sketchtest.Int(tb, a, 0)), int(sketchtest.Int(tb, a, 1))))
		},
	}, 17); n != 17 {
		t.Fatalf("want 17 rows, got %d", n)
	}
}
