package execcheck

// longGrantMissing mirrors sketches/onboarding.longGrantMissing.
func longGrantMissing(holdsExec, holdsLong bool, longCommands int) bool {
	return holdsExec && !holdsLong && longCommands > 0
}

// toolPathFinding mirrors sketches/onboarding.toolPathFinding.
func toolPathFinding(known, absolute, underHome, covered, inBaseTree, inCheckout, linked bool) int {
	if !known {
		return 0
	}
	if absolute {
		if underHome && !covered {
			return 2
		}
		return 0
	}
	if !inBaseTree && inCheckout && !linked {
		return 1
	}
	return 0
}
