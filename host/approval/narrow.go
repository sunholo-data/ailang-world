package approval

import (
	"errors"
	"fmt"
	"strings"
)

// Typed refusal errors for session narrow attenuation & conservation (M3).
var (
	ErrNarrowExpiry             = errors.New("approval: narrow child expiry out of bounds")
	ErrNarrowProfileMismatch    = errors.New("approval: narrow child profile binding does not match parent")
	ErrNarrowEmptyGrants        = errors.New("approval: narrow request requires at least one grant")
	ErrNarrowDuplicateGrant     = errors.New("approval: narrow request contains duplicate grant")
	ErrNarrowMultiplePackages   = errors.New("approval: narrow child may target at most one package directory")
	ErrNarrowScopeRefused       = errors.New("approval: narrow grant scope not attenuated from parent")
	ErrNarrowPackageOverlap     = errors.New("approval: narrow package directory overlaps active sibling")
	ErrNarrowInsufficientBudget = errors.New("approval: narrow requested budget exceeds parent remaining")
)

// NarrowExpiryAllowed mirrors design_docs/sketches/narrow.ail:narrowExpiryAllowed.
// Parent must be live (parentExpiresAt >= now), child must expire strictly in
// the future (childExpiresAt > now), and child must never outlive parent.
func NarrowExpiryAllowed(now, parentExpiresAt, childExpiresAt int64) bool {
	return parentExpiresAt >= now && childExpiresAt > now && childExpiresAt <= parentExpiresAt
}

// NarrowProfileMatches mirrors design_docs/sketches/narrow.ail:narrowProfileMatches.
// Child profile project and digest must match parent verbatim.
func NarrowProfileMatches(parentProject, parentDigest, childProject, childDigest string) bool {
	return parentProject == childProject && parentDigest == childDigest
}

// NarrowScopeAttenuated mirrors design_docs/sketches/narrow.ail:narrowScopeAttenuated.
// Workspace.Write and Workspace.Delete strictly attenuate worktree -> package:<dir>;
// all other effects require exact scope equality and disallow package scopes.
func NarrowScopeAttenuated(effect, parentScope, childScope string, childIsValidPackage bool) bool {
	if effect == "Workspace.Write" || effect == "Workspace.Delete" {
		return parentScope == "worktree" && childIsValidPackage
	}
	return childScope == parentScope && !childIsValidPackage
}

// NarrowPackageDirsDisjoint mirrors design_docs/sketches/narrow.ail:narrowPackageDirsDisjoint.
// Two canonical package directories (without the "package:" prefix) are disjoint
// iff neither equals the other and neither is a path-segment ancestor of the other.
func NarrowPackageDirsDisjoint(left, right string) bool {
	if left == "" || right == "" || left == right {
		return false
	}
	leftContainsRight := strings.HasPrefix(right, left+"/")
	rightContainsLeft := strings.HasPrefix(left, right+"/")
	return !leftContainsRight && !rightContainsLeft
}

// NarrowBudgetConserved mirrors design_docs/sketches/narrow.ail:narrowBudgetConserved.
func NarrowBudgetConserved(parentRemaining, requested int64) bool {
	return requested >= 1 && parentRemaining >= requested
}

// NarrowParentRemainingAfterDebit mirrors design_docs/sketches/narrow.ail:narrowParentRemainingAfterDebit.
func NarrowParentRemainingAfterDebit(parentRemaining, requested int64) int64 {
	return parentRemaining - requested
}

// NarrowReclaimUnused mirrors design_docs/sketches/narrow.ail:narrowReclaimUnused.
func NarrowReclaimUnused(childBudget, childSpent int64) int64 {
	if childSpent >= childBudget {
		return 0
	}
	return childBudget - childSpent
}

// NarrowParentAfterReclaim mirrors design_docs/sketches/narrow.ail:narrowParentAfterReclaim.
func NarrowParentAfterReclaim(parentBudget, reclaim, maxBudget int64) int64 {
	sum := parentBudget + reclaim
	if sum > maxBudget {
		return maxBudget
	}
	return sum
}

// NarrowGrantSpec is one child grant requested in POST /v1/session/narrow.
type NarrowGrantSpec struct {
	Effect string `json:"effect"`
	Scope  string `json:"scope"`
	Budget int64  `json:"budget"`
}

// NarrowParentGrant is the parent's current grant state (initial budget and
// remaining spendable budget after durable episode spend).
type NarrowParentGrant struct {
	Effect    string
	Scope     string
	Budget    int64
	Remaining int64
}

// NarrowCarvedGrant records the validated mapping from a parent grant to a
// child grant and the exact budget debited at narrow time.
type NarrowCarvedGrant struct {
	Effect        string `json:"effect"`
	ParentScope   string `json:"parentScope"`
	ChildScope    string `json:"childScope"`
	Budget        int64  `json:"budget"`
	BaselineSpend int64  `json:"baselineSpend"`
}

// ValidateNarrowRequest checks all M3 attenuation, disjointness, and budget
// conservation laws for a narrow request, returning the canonical package
// directory (empty if no package-scoped write/delete grant was requested) and
// the validated carved grants.
func ValidateNarrowRequest(
	now, parentExpiresAt, childExpiresAt int64,
	parentProject, parentDigest, childProject, childDigest string,
	parentGrants []NarrowParentGrant,
	requested []NarrowGrantSpec,
	activeSiblingDirs []string,
) (string, []NarrowCarvedGrant, error) {
	if !NarrowExpiryAllowed(now, parentExpiresAt, childExpiresAt) {
		return "", nil, fmt.Errorf("%w: child=%d parent=%d now=%d", ErrNarrowExpiry, childExpiresAt, parentExpiresAt, now)
	}
	if !NarrowProfileMatches(parentProject, parentDigest, childProject, childDigest) {
		return "", nil, ErrNarrowProfileMismatch
	}
	if len(requested) == 0 {
		return "", nil, ErrNarrowEmptyGrants
	}

	type grantKey struct{ effect, scope string }
	parentRem := make(map[grantKey]int64, len(parentGrants))
	parentByEffect := make(map[string][]string, len(parentGrants))
	for _, pg := range parentGrants {
		k := grantKey{pg.Effect, pg.Scope}
		if prev, exists := parentRem[k]; !exists || pg.Remaining > prev {
			parentRem[k] = pg.Remaining
		}
		parentByEffect[pg.Effect] = append(parentByEffect[pg.Effect], pg.Scope)
	}

	seenChild := make(map[grantKey]bool, len(requested))
	var packageDir string
	carved := make([]NarrowCarvedGrant, 0, len(requested))

	for _, req := range requested {
		if req.Effect == "" || req.Scope == "" {
			return "", nil, fmt.Errorf("%w: empty effect or scope", ErrNarrowScopeRefused)
		}
		ck := grantKey{req.Effect, req.Scope}
		if seenChild[ck] {
			return "", nil, fmt.Errorf("%w: %s@%s", ErrNarrowDuplicateGrant, req.Effect, req.Scope)
		}
		seenChild[ck] = true

		if err := ValidateGrantScope(req.Effect, req.Scope); err != nil {
			return "", nil, fmt.Errorf("%w: %v", ErrNarrowScopeRefused, err)
		}
		isValidPkg := strings.HasPrefix(req.Scope, packageScopePrefix)
		if isValidPkg {
			dir := strings.TrimPrefix(req.Scope, packageScopePrefix)
			if packageDir != "" && packageDir != dir {
				return "", nil, fmt.Errorf("%w: %q vs %q", ErrNarrowMultiplePackages, packageDir, dir)
			}
			packageDir = dir
		}

		matchedParentScope := ""
		for _, ps := range parentByEffect[req.Effect] {
			if NarrowScopeAttenuated(req.Effect, ps, req.Scope, isValidPkg) {
				matchedParentScope = ps
				break
			}
		}
		if matchedParentScope == "" {
			return "", nil, fmt.Errorf("%w: %s@%s", ErrNarrowScopeRefused, req.Effect, req.Scope)
		}

		pk := grantKey{req.Effect, matchedParentScope}
		rem := parentRem[pk]
		if !NarrowBudgetConserved(rem, req.Budget) {
			return "", nil, fmt.Errorf("%w: %s@%s requested=%d remaining=%d", ErrNarrowInsufficientBudget, req.Effect, req.Scope, req.Budget, rem)
		}
		parentRem[pk] = NarrowParentRemainingAfterDebit(rem, req.Budget)
		carved = append(carved, NarrowCarvedGrant{
			Effect:      req.Effect,
			ParentScope: matchedParentScope,
			ChildScope:  req.Scope,
			Budget:      req.Budget,
		})
	}

	if packageDir != "" {
		for _, sibling := range activeSiblingDirs {
			if sibling == "" {
				continue
			}
			if !NarrowPackageDirsDisjoint(packageDir, sibling) {
				return "", nil, fmt.Errorf("%w: %q overlaps %q", ErrNarrowPackageOverlap, packageDir, sibling)
			}
		}
	}

	return packageDir, carved, nil
}
