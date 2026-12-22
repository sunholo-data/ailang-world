package schedule

import "github.com/sunholo-data/ailang-world/host/approval"

// EpisodeOutcome mirrors sketches/scheduleoutcome.ail's episodeOutcome.
func EpisodeOutcome(recorded bool, exitCode int, finishReason string) string {
	if recorded && exitCode == 0 && finishReason == "exit" {
		return OutcomeOK
	}
	return OutcomeFailed
}

// DeliveryAutoMergeAllowed mirrors sketches/scheduleoutcome.ail's deliveryAutoMergeAllowed.
func DeliveryAutoMergeAllowed(outcome, deliveryMode string) bool {
	return outcome == OutcomeOK && deliveryMode == approval.DeliveryModeAutoMergeOnGreen
}

// EpisodeStartCount mirrors sketches/scheduleoutcome.ail's episodeStartCount.
func EpisodeStartCount(started, recorded int) int {
	if started < 0 || recorded < 0 {
		return 0
	}
	return max(started, recorded) + 1
}

// EpisodeEndsEarly mirrors sketches/scheduleoutcome.ail's episodeEndsEarly.
func EpisodeEndsEarly(started, recorded int, lastEnded bool, quietSeconds int) bool {
	return started > 0 && started == recorded && lastEnded && quietSeconds >= 60
}
