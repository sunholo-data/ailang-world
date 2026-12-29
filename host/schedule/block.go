package schedule

// BlockState records the most recent reason an overdue schedule did not launch.
type BlockState struct {
	Kind      string `json:"kind,omitempty"`
	Detail    string `json:"detail,omitempty"`
	SinceUnix int64  `json:"since_unix,omitempty"`
}

// ScheduleOverdue mirrors sketches/scheduleblock.scheduleOverdue.
func ScheduleOverdue(nextRunAtUnix, nowUnix int64) bool {
	return nextRunAtUnix > 0 && nowUnix >= nextRunAtUnix
}

// BlockChanged mirrors sketches/scheduleblock.blockChanged.
func BlockChanged(prevKind, prevDetail, nextKind, nextDetail string) bool {
	return prevKind != nextKind || prevDetail != nextDetail
}

// AgentLaunchAdmitted mirrors sketches/scheduleblock.agentLaunchAdmitted.
func AgentLaunchAdmitted(agent, tokenState string) bool {
	return agent == "codex" || agent == "agy" || agent == "oma" || agent == "motoko" || tokenState == "env" || tokenState == "file"
}
