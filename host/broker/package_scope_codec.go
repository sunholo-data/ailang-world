package broker

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

const (
	packageScopePrefix = "package:"
	worktreeFileScope  = "worktree-file"
	maxScopeComponent  = 64
	maxScopeDirectory  = 256
)

var scopeComponent = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// IsReservedGrantScope recognizes the file selector and the package namespace.
// Case and surrounding whitespace identify misspellings of the namespace for
// refusal. The codec requires the exact prefix.
func IsReservedGrantScope(scope string) bool {
	namespace, _, hasColon := strings.Cut(scope, ":")
	return scope == worktreeFileScope ||
		hasColon && strings.EqualFold(strings.TrimSpace(namespace), "package")
}

// ValidateGrantScope checks the reserved scope vocabulary at decode time.
// Other scopes retain their literal meaning.
func ValidateGrantScope(effect, scope string) error {
	if !IsReservedGrantScope(scope) {
		return nil
	}
	if scope == worktreeFileScope {
		return fmt.Errorf("scope %q is reserved for requirements", scope)
	}
	dir, ok := strings.CutPrefix(scope, packageScopePrefix)
	if !ok {
		return fmt.Errorf("package grant scope %q must start with %q", scope, packageScopePrefix)
	}
	if effect != EffectWorkspaceWrite && effect != EffectWorkspaceDelete {
		return fmt.Errorf("package grant scope requires Workspace.Write or Workspace.Delete, got %q", effect)
	}
	if len(dir) > maxScopeDirectory {
		return fmt.Errorf("package grant directory exceeds %d bytes", maxScopeDirectory)
	}
	for _, component := range strings.Split(dir, "/") {
		if len(component) > maxScopeComponent || !scopeComponent.MatchString(component) {
			return fmt.Errorf("invalid package grant directory component %q", component)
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
