package connector

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateOnePasswordRefAndAccount(t *testing.T) {
	validRefs := []string{
		"op://Private/Sentry/token",
		"op://AILANG World/GitHub PAT/Section/credential",
		"op://Work/Claude/oauth_token",
	}
	for _, ref := range validRefs {
		if err := ValidateOnePasswordRef(ref); err != nil {
			t.Errorf("ValidateOnePasswordRef(%q) unexpected error: %v", ref, err)
		}
	}

	invalidRefs := []string{
		"",
		"https://example.com/secret",
		"op://OnlyVault",
		"op://Vault/OnlyItem",
		"op://Vault//field",
		"op://Vault/../field",
		"op://Vault/Item/field\n--flag",
	}
	for _, ref := range invalidRefs {
		if err := ValidateOnePasswordRef(ref); err == nil {
			t.Errorf("ValidateOnePasswordRef(%q) expected error, got nil", ref)
		}
	}

	if err := ValidateOnePasswordAccount(""); err != nil {
		t.Errorf("empty account unexpected err: %v", err)
	}
	if err := ValidateOnePasswordAccount("my.1password.com"); err != nil {
		t.Errorf("valid account unexpected err: %v", err)
	}
	if err := ValidateOnePasswordAccount("--flag"); err == nil {
		t.Errorf("flag-like account expected error")
	}
}

func TestOnePasswordSecretProviderResolveAndRedact(t *testing.T) {
	dir := t.TempDir()
	const secretVal = "sntrys_1password_live_secret_99421"

	// Deterministic fake `op` binary that verifies exact flags and emits secretVal.
	stubPath := filepath.Join(dir, "fake-op")
	stubScript := `#!/bin/sh
if [ "$1" != "read" ] || [ "$2" != "--no-newline" ]; then
  echo "unexpected args: $@" >&2
  exit 2
fi
if [ "$3" = "--account" ] && [ "$4" = "my.1password.com" ] && [ "$5" = "--" ] && [ "$6" = "op://Private/Sentry/token" ]; then
  printf '%s' '` + secretVal + `'
  exit 0
fi
echo "unexpected ref/account args: $@" >&2
exit 3
`
	if err := os.WriteFile(stubPath, []byte(stubScript), 0o700); err != nil {
		t.Fatal(err)
	}
	prev := opBinaryOverride
	opBinaryOverride = stubPath
	t.Cleanup(func() { opBinaryOverride = prev })

	cfgBytes, err := json.Marshal(map[string]any{
		"schema":    SchemaV1,
		"name":      "sentry",
		"transport": TransportHTTP,
		"url":       "https://mcp.sentry.dev/mcp",
		"headers": map[string]string{
			"Authorization": "Bearer ${secret.SENTRY_AUTH_TOKEN}",
		},
		"secrets": map[string]any{
			"SENTRY_AUTH_TOKEN": map[string]any{
				"provider": SecretProviderOnePassword,
				"ref":      "op://Private/Sentry/token",
				"account":  "my.1password.com",
			},
		},
		"tools": map[string]any{
			"list_issues": map[string]any{"mode": ModeRead},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(dir, "sentry.connector.json")
	if err := os.WriteFile(cfgPath, cfgBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(cfgPath, "")
	if err != nil {
		t.Fatalf("LoadConfig with op provider: %v", err)
	}
	secrets, err := cfg.ResolveSecrets("")
	if err != nil {
		t.Fatalf("ResolveSecrets(op): %v", err)
	}
	if len(secrets) != 1 || secrets[0].EnvName != "SENTRY_AUTH_TOKEN" || string(secrets[0].Value) != secretVal {
		t.Fatalf("unexpected resolved 1Password secret: %+v", secrets)
	}

	redacted := Redact("leaked "+secretVal+" in body", secrets)
	if strings.Contains(redacted, secretVal) || !strings.Contains(redacted, "[REDACTED:SENTRY_AUTH_TOKEN]") {
		t.Fatalf("1Password secret was not redacted: %q", redacted)
	}
}
