package surface

import "time"

// AgentState is the typed per-episode attention state derived purely from
// World's own records (row 207, w-world-agent-states) — never from terminal scraping.
type AgentState string

const (
	AgentBlocked AgentState = "blocked"
	AgentWorking AgentState = "working"
	AgentIdle    AgentState = "idle"
	AgentDone    AgentState = "done"
)

// BlockedReason identifies the typed World record blocking an episode on the operator.
type BlockedReason string

const (
	BlockedReasonDecision     BlockedReason = "decision"
	BlockedReasonApproval     BlockedReason = "approval"
	BlockedReasonConfirmation BlockedReason = "confirmation"
)

// DefaultWorkingWindow is the activity window within which an open, unexpired
// episode with a recorded call or event is classified as working rather than idle.
// Matches the daemon activity tracker's 5-minute active session window.
const DefaultWorkingWindow = 5 * time.Minute

// ValidAgentState reports whether s is one of the four closed AgentState values.
func ValidAgentState(s AgentState) bool {
	switch s {
	case AgentBlocked, AgentWorking, AgentIdle, AgentDone:
		return true
	default:
		return false
	}
}

// ValidBlockedReason reports whether r is one of the closed non-empty BlockedReason values.
func ValidBlockedReason(r BlockedReason) bool {
	switch r {
	case BlockedReasonDecision, BlockedReasonApproval, BlockedReasonConfirmation:
		return true
	default:
		return false
	}
}

// MergeBlockedReason returns the higher-priority blocked reason when an episode
// has multiple operator waits: decision > confirmation > approval.
func MergeBlockedReason(a, b BlockedReason) BlockedReason {
	rank := func(r BlockedReason) int {
		switch r {
		case BlockedReasonDecision:
			return 3
		case BlockedReasonConfirmation:
			return 2
		case BlockedReasonApproval:
			return 1
		default:
			return 0
		}
	}
	if rank(b) > rank(a) {
		return b
	}
	if rank(a) > 0 {
		return a
	}
	return ""
}

// AgentStateInput holds the typed World records for one episode at a point in time.
// Every field comes strictly from World's own typed records (credentials store,
// world store finish/approval records, daemon activity tracker) — never terminal output.
type AgentStateInput struct {
	// BlockedReason is non-empty when the episode has an open decision, pending
	// mint/operator approval, or pending finish confirmation waiting on the operator.
	BlockedReason BlockedReason
	// Finished is true when the episode has a terminal finish/outcome record
	// (done/pr-open, push-failed, pr-failed, ambiguous) or landed commit.
	Finished bool
	// SessionLive is true when the episode currently has an unexpired session credential.
	SessionLive bool
	// InFlight is true when the episode currently has an active in-flight call in World.
	InFlight bool
	// LastActivity is the timestamp of the most recent recorded call/event for the episode.
	LastActivity time.Time
	// ActivityUntil is an explicit active-until deadline (e.g., recent committed tool call).
	ActivityUntil time.Time
	// Now is the evaluation timestamp.
	Now time.Time
	// WorkingWindow is the maximum age of LastActivity for an open episode to be working.
	// Zero or negative defaults to DefaultWorkingWindow.
	WorkingWindow time.Duration
}

// DeriveAgentState derives an episode's typed attention state and optional
// blocked reason purely from World's typed records.
//
// Precedence:
//  1. blocked: episode has a pending decision / approval / confirmation waiting on the operator.
//  2. done:    episode has a terminal finish/outcome record or its session has ended (not live).
//  3. working: episode is open/unexpired with an in-flight call or recent activity within WorkingWindow.
//  4. idle:    episode is open/unexpired with no pending decision/approval and no recent activity.
func DeriveAgentState(in AgentStateInput) (AgentState, BlockedReason) {
	if ValidBlockedReason(in.BlockedReason) {
		return AgentBlocked, in.BlockedReason
	}
	if in.Finished || !in.SessionLive {
		return AgentDone, ""
	}
	if in.InFlight {
		return AgentWorking, ""
	}
	if !in.ActivityUntil.IsZero() && in.ActivityUntil.After(in.Now) {
		return AgentWorking, ""
	}
	win := in.WorkingWindow
	if win <= 0 {
		win = DefaultWorkingWindow
	}
	if !in.LastActivity.IsZero() && !in.LastActivity.After(in.Now) && in.Now.Sub(in.LastActivity) <= win {
		return AgentWorking, ""
	}
	return AgentIdle, ""
}

// IsFinishedOpenState reports whether an OpenEpisode.State represents a
// terminal finish/outcome record.
func IsFinishedOpenState(state string) bool {
	switch state {
	case OpenPR, OpenPushFailed, OpenPRFailed, OpenAmbiguous, OpenOK, OpenFailed:
		return true
	default:
		return false
	}
}
