package broker

import "strings"

// PackageSourceContains reports whether a canonical worktree-relative path has
// the canonical package root as a prefix followed by a slash and a remainder.
func PackageSourceContains(root, path string) bool {
	prefix := root + "/"
	return root != "" && len(path) > len(prefix) && strings.HasPrefix(path, prefix)
}

// PackageReservationOverlap reports whether either canonical package dir
// strictly contains the other.
func PackageReservationOverlap(left, right string) bool {
	return PackageSourceContains(left, right) || PackageSourceContains(right, left)
}

// packageSourceRemainder rewrites a contained worktree path into the package frame.
func packageSourceRemainder(root, path string) (string, bool) {
	if !PackageSourceContains(root, path) {
		return "", false
	}
	return path[len(root)+1:], true
}

// PackageSourceAllowed combines containment with the decoded operation facts.
func PackageSourceAllowed(contains, protected, nested, regularTarget bool) bool {
	return contains && !protected && !nested && regularTarget
}

// PackageEffectSelectable reports whether an effect and grant scope can satisfy
// the file selector. The grant parser supplies canonicalPackage.
func PackageEffectSelectable(effect, scope string, canonicalPackage bool) bool {
	return (effect == EffectWorkspaceWrite || effect == EffectWorkspaceDelete) &&
		(scope == "worktree" || canonicalPackage)
}

// PackageStateAllowed checks the bound identity and the fact for the target kind.
func PackageStateAllowed(bound, sameIdentity bool, kind string, inCheckpointTree, exactLeaseName bool) bool {
	return bound && sameIdentity &&
		((kind == "checkpoint" && inCheckpointTree) || (kind == "lease" && exactLeaseName))
}

// PackageWorkerGrantAllowed evaluates the allowlist over validated scope facts.
func PackageWorkerGrantAllowed(effect, scope string, samePackage, duplicateScoped bool) bool {
	return !duplicateScoped &&
		((samePackage && (effect == EffectWorkspaceWrite || effect == EffectWorkspaceDelete)) ||
			(effect == EffectWorkspaceRead && (scope == WorkspaceScope || scope == "episode" || scope == "history")) ||
			(effect == EffectAilangDiscover && (scope == WorkspaceScope || scope == SkillScope)))
}
