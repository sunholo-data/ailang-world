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

// policyCallTimeout bounds one policy decision, including the worker's first
// start (15 s) and one restart after a crash.
const policyCallTimeout = 45 * time.Second

// callPolicyJSON is the one bounded entry to this package's AILANG policy
// workers (secretpolicy.ail, readiness.ail, contract.ail).
func callPolicyJSON(w *ailworker.Worker, fnName string, args map[string]any, dst any) error {
	ctx, cancel := context.WithTimeout(context.Background(), policyCallTimeout)
	defer cancel()
	return w.CallJSONString(ctx, fnName, args, dst)
}

type ailPolicyDecision struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

func callSecretPolicyJSON(fnName string, args map[string]any) error {
	var dec ailPolicyDecision
	if err := callPolicyJSON(getSecretPolicyWorker(), fnName, args, &dec); err != nil {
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
