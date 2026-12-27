package connector

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/host/ailworker"
)

//go:embed secretpolicy.ail
var secretPolicyAILSource []byte

var (
	secretPolicyOnce   sync.Once
	secretPolicyWorker *ailworker.Worker
)

func getSecretPolicyWorker() *ailworker.Worker {
	secretPolicyOnce.Do(func() {
		secretPolicyWorker = ailworker.New("connector/secretpolicy.ail", secretPolicyAILSource)
	})
	return secretPolicyWorker
}

// secretPolicyCallTimeout bounds one policy decision, including the worker's
// first start (15 s) and one restart after a crash.
const secretPolicyCallTimeout = 45 * time.Second

type ailPolicyDecision struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

func callSecretPolicyJSON(fnName string, args map[string]any) error {
	ctx, cancel := context.WithTimeout(context.Background(), secretPolicyCallTimeout)
	defer cancel()
	var dec ailPolicyDecision
	if err := getSecretPolicyWorker().CallJSONString(ctx, fnName, args, &dec); err != nil {
		return err
	}
	if !dec.OK {
		msg := strings.TrimSpace(dec.Error)
		if msg == "" {
			msg = fmt.Sprintf("rejected by connector/secretpolicy.%s", fnName)
		}
		return errors.New(msg)
	}
	return nil
}

// ValidateOnePasswordRef validates a 1Password secret reference (`op://vault/item/field`)
// live through the Z3-verified AILANG module `host/connector/secretpolicy.ail`.
func ValidateOnePasswordRef(ref string) error {
	return callSecretPolicyJSON("validateOnePasswordRef", map[string]any{"ref": ref})
}

// ValidateOnePasswordAccount validates an optional 1Password account shorthand/URL
// live through the Z3-verified AILANG module `host/connector/secretpolicy.ail`.
func ValidateOnePasswordAccount(account string) error {
	return callSecretPolicyJSON("validateOnePasswordAccount", map[string]any{"account": account})
}

func validateSecretSpecAIL(envName string, spec SecretSpec) error {
	return callSecretPolicyJSON("validateSecretSpec", map[string]any{
		"envName":  envName,
		"provider": spec.Provider,
		"path":     spec.Path,
		"ref":      spec.Ref,
		"account":  spec.Account,
	})
}

func validateConnectorEnvKeyAIL(key string) error {
	return callSecretPolicyJSON("validateConnectorEnvKey", map[string]any{"key": key})
}
