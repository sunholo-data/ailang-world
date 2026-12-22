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
