package schedule

import (
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

func TestScheduleOutcomeSketchDrift(t *testing.T) {
	rows := sketchtest.Load(t, "../../design_docs/sketches/scheduleoutcome.ail", "sketches/scheduleoutcome")
	if len(rows["episodeOutcome"]) != 6 || len(rows["deliveryAutoMergeAllowed"]) != 5 || len(rows["episodeStartCount"]) != 6 || len(rows["episodeEndsEarly"]) != 8 ||
		len(rows["allowedPathsDigestChanged"]) != 5 || len(rows["downgradedPRRecheckAllowed"]) != 8 || len(rows["downgradedPRPromotionAction"]) != 8 ||
		len(rows["localLaunchBurstAdmitted"]) != 6 || len(rows["catchupOrderBefore"]) != 8 || len(rows["launchFailureTripsBreaker"]) != 8 {
		t.Fatal("want 6 outcome, 5 delivery, 6 count, 8 early end, 5 digest, 8 recheck, 8 promotion, 6 burst, 8 catchup order, and 8 lock-breaker rows")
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
		"episodeEndsEarly": func(tb testing.TB, a []any) any {
			return EpisodeEndsEarly(int(sketchtest.Int(tb, a, 0)), int(sketchtest.Int(tb, a, 1)), sketchtest.Bool(tb, a, 2), int(sketchtest.Int(tb, a, 3)))
		},
		"allowedPathsDigestChanged": func(tb testing.TB, a []any) any {
			return AllowedPathsDigestChanged(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1))
		},
		"downgradedPRRecheckAllowed": func(tb testing.TB, a []any) any {
			return DowngradedPRRecheckAllowed(
				sketchtest.Str(tb, a, 0),
				sketchtest.Str(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Str(tb, a, 3),
				int(sketchtest.Int(tb, a, 4)),
				sketchtest.Bool(tb, a, 5),
				sketchtest.Bool(tb, a, 6),
			)
		},
		"downgradedPRPromotionAction": func(tb testing.TB, a []any) any {
			return DowngradedPRPromotionAction(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Str(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
			)
		},
		"localLaunchBurstAdmitted": func(tb testing.TB, a []any) any {
			return LocalLaunchBurstAdmitted(int(sketchtest.Int(tb, a, 0)), int(sketchtest.Int(tb, a, 1)))
		},
		"catchupOrderBefore": func(tb testing.TB, a []any) any {
			return CatchupOrderBefore(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Int(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Int(tb, a, 3),
			)
		},
		"launchFailureTripsBreaker": func(tb testing.TB, a []any) any {
			return LaunchFailureTripsBreaker(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
			)
		},
	}, 68); n != 68 {
		t.Fatalf("want 68 rows, got %d", n)
	}
}
