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

const (
	// DowngradedActionKeepDraftGuardrails keeps the PR in draft when the file list is
	// incomplete or delivery guardrails still refuse promotion.
	DowngradedActionKeepDraftGuardrails = "keep_draft_guardrails"
	// DowngradedActionKeepDraftCIFailed keeps the PR in draft when CI checks are red.
	DowngradedActionKeepDraftCIFailed = "keep_draft_ci_failed"
	// DowngradedActionReadyAndMerge marks the PR ready and attempts a squash merge.
	DowngradedActionReadyAndMerge = "ready_and_merge"
	// DowngradedActionReadyAndArmAuto marks the PR ready and arms auto-merge (or awaits CI).
	DowngradedActionReadyAndArmAuto = "ready_and_arm_auto"
)

// EpisodeEndsEarly mirrors sketches/scheduleoutcome.ail's episodeEndsEarly.
func EpisodeEndsEarly(started, recorded int, lastEnded bool, quietSeconds int) bool {
	return started > 0 && started == recorded && lastEnded && quietSeconds >= 60
}

// AllowedPathsDigestChanged mirrors sketches/scheduleoutcome.ail's allowedPathsDigestChanged.
func AllowedPathsDigestChanged(recordedDigest, currentDigest string) bool {
	return currentDigest != "" && (recordedDigest == "" || recordedDigest != currentDigest)
}

// DowngradedPRRecheckAllowed mirrors sketches/scheduleoutcome.ail's downgradedPRRecheckAllowed.
func DowngradedPRRecheckAllowed(outcome, deliveryMode string, allowAutonomous bool, deliveryStatus string, prNumber int, allowedPathsDowngrade, allowedPathsChanged bool) bool {
	return outcome == OutcomeOK &&
		deliveryMode == approval.DeliveryModeAutoMergeOnGreen &&
		allowAutonomous &&
		deliveryStatus == "downgraded_to_draft" &&
		prNumber > 0 &&
		allowedPathsDowngrade &&
		allowedPathsChanged
}

// DowngradedPRPromotionAction mirrors sketches/scheduleoutcome.ail's downgradedPRPromotionAction.
func DowngradedPRPromotionAction(filesComplete, guardrailsAllowed bool, ciStatus string, noChecksClean bool) string {
	if !filesComplete || !guardrailsAllowed {
		return DowngradedActionKeepDraftGuardrails
	}
	if ciStatus == "failed" {
		return DowngradedActionKeepDraftCIFailed
	}
	if ciStatus == "green" || (ciStatus == "pending" && noChecksClean) {
		return DowngradedActionReadyAndMerge
	}
	return DowngradedActionReadyAndArmAuto
}

// LocalLaunchBurstAdmitted mirrors sketches/scheduleoutcome.ail's localLaunchBurstAdmitted.
func LocalLaunchBurstAdmitted(localLaunchesThisTick, maxLocalLaunchesPerTick int) bool {
	if localLaunchesThisTick < 0 || maxLocalLaunchesPerTick < 1 {
		return false
	}
	return localLaunchesThisTick < maxLocalLaunchesPerTick
}

// CatchupOrderBefore mirrors sketches/scheduleoutcome.ail's catchupOrderBefore.
func CatchupOrderBefore(activeA bool, nextRunA int64, activeB bool, nextRunB int64) bool {
	if nextRunA < 0 || nextRunB < 0 {
		return false
	}
	if activeA != activeB {
		return activeA
	}
	return (nextRunA > 0 && nextRunB == 0) || (nextRunA > 0 && nextRunB > 0 && nextRunA < nextRunB)
}

// LaunchFailureTripsBreaker mirrors sketches/scheduleoutcome.ail's launchFailureTripsBreaker.
func LaunchFailureTripsBreaker(everMinted, operatorFinished, stateReadErr, lockContended bool) bool {
	return !lockContended || everMinted || operatorFinished || stateReadErr
}
