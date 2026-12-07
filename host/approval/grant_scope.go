package approval

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

const (
	// WorktreeFileScope is a selector reserved for effect requirements.
	WorktreeFileScope  = "worktree-file"
	packageScopePrefix = "package:"
	maxScopeComponent  = 64
	maxScopeDirectory  = 256
)

var scopeComponent = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// IsReservedGrantScope recognizes the file selector and the package namespace.
// Case and surrounding whitespace identify misspellings of the namespace for
// refusal. The codec requires the exact prefix.
func IsReservedGrantScope(scope string) bool {
	namespace, _, hasColon := strings.Cut(scope, ":")
	return scope == WorktreeFileScope ||
		hasColon && strings.EqualFold(strings.TrimSpace(namespace), "package")
}

// ValidateGrantScope checks the reserved scope vocabulary at decode time.
// Other scopes retain their literal meaning.
func ValidateGrantScope(effect, scope string) error {
	if !IsReservedGrantScope(scope) {
		return nil
	}
	if scope == WorktreeFileScope {
		return fmt.Errorf("scope %q is reserved for requirements", scope)
	}
	dir, ok := strings.CutPrefix(scope, packageScopePrefix)
	if !ok {
		return fmt.Errorf("package grant scope %q must start with %q", scope, packageScopePrefix)
	}
	if effect != "Workspace.Write" && effect != "Workspace.Delete" {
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

// UnmarshalJSON decodes a mint request grant and validates its scope.
func (g *Grant) UnmarshalJSON(data []byte) error {
	type wireGrant Grant
	decoded := wireGrant(*g)
	if err := decodeGrantJSON(data, &decoded); err != nil {
		return err
	}
	if err := ValidateGrantScope(decoded.Effect, decoded.Scope); err != nil {
		return err
	}
	*g = Grant(decoded)
	return nil
}

// UnmarshalJSON decodes a stored credential grant and validates its scope.
func (g *FactGrant) UnmarshalJSON(data []byte) error {
	type wireFactGrant FactGrant
	decoded := wireFactGrant(*g)
	if err := decodeGrantJSON(data, &decoded); err != nil {
		return err
	}
	if err := ValidateGrantScope(decoded.Effect, decoded.Scope); err != nil {
		return err
	}
	*g = FactGrant(decoded)
	return nil
}

func decodeGrantJSON(data []byte, wire any) error {
	// The outer decoder supplies one JSON value. Its unknown-key policy
	// does not carry into UnmarshalJSON.
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(wire)
}
