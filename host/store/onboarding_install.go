package store

// Mirrors the checked install decision in design_docs/sketches/onboarding.ail.
func onboardingInstallRefusal(shape, proof, current, free bool, now, expiry int64) string {
	switch {
	case !shape:
		return "shape"
	case !proof:
		return "proof"
	case now >= expiry:
		return "expired"
	case !current:
		return "identity"
	case !free:
		return "conflict"
	default:
		return ""
	}
}

func onboardingReceiptMatches(count int, bound, inode, exact bool) bool {
	return count == 1 && bound && inode && exact
}
