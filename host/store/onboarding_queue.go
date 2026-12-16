package store

// onboardingQueueDecision classifies admission after shape and identity checks.
func onboardingQueueDecision(seen, same, occupied bool, pending int) string {
	switch {
	case seen && same:
		return "link"
	case seen || occupied:
		return "conflict"
	case pending >= 16:
		return "capacity"
	default:
		return "admit"
	}
}

// onboardingExpired projects expiry only while an action is pending.
func onboardingExpired(state string, expires, now int64) bool {
	return (state == "draft" || state == "requested" || state == "confirmed") && expires <= now
}
