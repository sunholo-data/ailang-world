package broker

import (
	"encoding/json"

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
