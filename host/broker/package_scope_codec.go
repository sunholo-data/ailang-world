package broker

import (
	"encoding/json"
	"fmt"

	"github.com/sunholo-data/ailang-world/host/approval"
)

const worktreeFileScope = approval.WorktreeFileScope

// IsReservedGrantScope recognizes the reserved scope vocabulary.
func IsReservedGrantScope(scope string) bool {
	return approval.IsReservedGrantScope(scope)
}

// ValidateGrantScope checks the reserved scope vocabulary at decode time.
func ValidateGrantScope(effect, scope string) error {
	return approval.ValidateGrantScope(effect, scope)
}

// ValidatePackageWorkerGrantSet validates every scope before applying the
// worker allowlist. Any package grant classifies the set, regardless of expiry.
func ValidatePackageWorkerGrantSet(grants []Capability) error {
	var packageScope string
	for _, grant := range grants {
		if err := ValidateGrantScope(grant.Effect, grant.Scope); err != nil {
			return err
		}
		// After validation, only canonical package grants use reserved scopes.
		if packageScope == "" && IsReservedGrantScope(grant.Scope) {
			packageScope = grant.Scope
		}
	}
	if packageScope == "" {
		return nil
	}

	seenScoped := make(map[[2]string]bool)
	for _, grant := range grants {
		key := [2]string{grant.Effect, grant.Scope}
		samePackage := grant.Scope == packageScope
		if !PackageWorkerGrantAllowed(grant.Effect, grant.Scope, samePackage, seenScoped[key]) {
			return fmt.Errorf("broker: package worker refuses grant %s@%q", grant.Effect, grant.Scope)
		}
		if samePackage {
			seenScoped[key] = true
		}
	}
	return nil
}

// UnmarshalJSON preserves the Capability wire fields and validates grant scopes.
func (c *Capability) UnmarshalJSON(data []byte) error {
	type wireCapability Capability
	decoded := wireCapability(*c)
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if err := ValidateGrantScope(decoded.Effect, decoded.Scope); err != nil {
		return err
	}
	*c = Capability(decoded)
	return nil
}
