package broker

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeFakeOpBinary(t *testing.T, dir, script string) string {
	t.Helper()
	p := filepath.Join(dir, "op")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestOpCredentialProviderLifecycleAndFailureSilence(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	secretDir := filepath.Join(base, "secrets")
	binDir := filepath.Join(base, "bin")
	for _, d := range []string{repoDir, secretDir, binDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	const saToken = "ops_service_account_secret_token_xyz_999"
	const fetchedSecret = "ghp_fetched_from_1password_abc_777"
	saFile := filepath.Join(secretDir, "op-sa.token")
	if err := os.WriteFile(saFile, []byte(saToken+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Set ambient registry credential to verify OpCredentialProvider never forwards it.
	t.Setenv(RegistryCredentialVariable, "amb-reg-key-must-never-leak")

	opBin := writeFakeOpBinary(t, binDir, fmt.Sprintf(`
if [ -n "$AILANG_REGISTRY_API_KEY" ]; then
  echo "leaked registry key" >&2
  exit 9
fi
if [ "$OP_SERVICE_ACCOUNT_TOKEN" != %q ]; then
  echo "wrong service account token" >&2
  exit 8
fi
if [ "$1" = "read" ] && [ "$2" = "--no-newline" ] && [ "$3" = "--" ] && [ "$4" = "op://WorldVault/GitHubRO/token" ]; then
  printf '%%s' %q
  exit 0
fi
echo "unexpected args: $*" >&2
exit 2
`, saToken, fetchedSecret))

	p, err := NewOpCredentialProvider(OpCredentialConfig{
		Ref:                     "op://WorldVault/GitHubRO/token",
		ServiceAccountTokenFile: saFile,
		RepoRoot:                repoDir,
		OpBinary:                opBin,
		Timeout:                 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewOpCredentialProvider: %v", err)
	}

	// Provider String() and debug print must NEVER contain the SA token or secret.
	for _, repr := range []string{p.String(), fmt.Sprintf("%+v", p)} {
		if strings.Contains(repr, saToken) || strings.Contains(repr, fetchedSecret) {
			t.Fatalf("provider representation leaked secret/token: %s", repr)
		}
	}

	// 0-arg Credential() must fail closed without spawning any context.Background.
	if _, err := p.Credential(); err == nil {
		t.Fatal("Credential() without context succeeded; want fail-closed error")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	got, err := p.CredentialContext(ctx)
	if err != nil {
		t.Fatalf("CredentialContext: %v", err)
	}
	if string(got) != fetchedSecret {
		t.Fatalf("CredentialContext = %q, want %q", string(got), fetchedSecret)
	}

	// Re-check SA token file mode on every read: chmod 0644 after construction must refuse.
	if err := os.Chmod(saFile, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := p.CredentialContext(ctx); err == nil {
		t.Fatal("CredentialContext succeeded after SA token file chmod 0644; want refusal")
	}
	if err := os.Chmod(saFile, 0o600); err != nil {
		t.Fatal(err)
	}

	// Failing op MUST NOT echo stdout or stderr bytes in the returned error.
	const sensitiveOut = "SENSITIVE_STDOUT_DO_NOT_ECHO"
	const sensitiveErr = "SENSITIVE_STDERR_DO_NOT_ECHO"
	failOp := writeFakeOpBinary(t, t.TempDir(), fmt.Sprintf(`
printf '%%s' %q
printf '%%s\n' %q >&2
exit 1
`, sensitiveOut, sensitiveErr))
	failP, err := NewOpCredentialProvider(OpCredentialConfig{
		Ref:                     "op://WorldVault/GitHubRO/token",
		ServiceAccountTokenFile: saFile,
		RepoRoot:                repoDir,
		OpBinary:                failOp,
		Timeout:                 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("construct failP: %v", err)
	}
	_, err = failP.CredentialContext(ctx)
	if err == nil {
		t.Fatal("failing op succeeded; want error")
	}
	if strings.Contains(err.Error(), sensitiveOut) || strings.Contains(err.Error(), sensitiveErr) || strings.Contains(err.Error(), saToken) {
		t.Fatalf("failing op error leaked stdout/stderr/token: %v", err)
	}

	// Bounded timeout kills slow op cleanly without echoing output.
	slowOp := writeFakeOpBinary(t, t.TempDir(), `
printf 'PARTIAL_SECRET_NEVER_ECHO'
sleep 10
`)
	slowP, err := NewOpCredentialProvider(OpCredentialConfig{
		Ref:                     "op://WorldVault/GitHubRO/token",
		ServiceAccountTokenFile: saFile,
		RepoRoot:                repoDir,
		OpBinary:                slowOp,
		Timeout:                 150 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("construct slowP: %v", err)
	}
	start := time.Now()
	_, err = slowP.CredentialContext(ctx)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("slow op succeeded; want timeout error")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("slow op error = %v, want timed out", err)
	}
	if strings.Contains(err.Error(), "PARTIAL_SECRET_NEVER_ECHO") {
		t.Fatalf("timeout error leaked stdout: %v", err)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("slow op took %s, expected bounded kill well below 3s", elapsed)
	}
}

func TestOpCredentialProviderValidationRefusals(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	secretDir := filepath.Join(base, "secrets")
	binDir := filepath.Join(base, "bin")
	for _, d := range []string{repoDir, secretDir, binDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	saFile := filepath.Join(secretDir, "op-sa.token")
	if err := os.WriteFile(saFile, []byte("ops_tok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inRepoSA := filepath.Join(repoDir, "op-sa.token")
	if err := os.WriteFile(inRepoSA, []byte("ops_tok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	wideSA := filepath.Join(secretDir, "wide.token")
	if err := os.WriteFile(wideSA, []byte("ops_tok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	opBin := writeFakeOpBinary(t, binDir, "exit 0\n")

	cases := []struct {
		name string
		cfg  OpCredentialConfig
	}{
		{"empty ref", OpCredentialConfig{Ref: "", ServiceAccountTokenFile: saFile, RepoRoot: repoDir, OpBinary: opBin}},
		{"https ref", OpCredentialConfig{Ref: "https://example.com/a/b", ServiceAccountTokenFile: saFile, RepoRoot: repoDir, OpBinary: opBin}},
		{"only two segments", OpCredentialConfig{Ref: "op://Vault/OnlyItem", ServiceAccountTokenFile: saFile, RepoRoot: repoDir, OpBinary: opBin}},
		{"empty segment", OpCredentialConfig{Ref: "op://Vault//field", ServiceAccountTokenFile: saFile, RepoRoot: repoDir, OpBinary: opBin}},
		{"traversal segment", OpCredentialConfig{Ref: "op://Vault/../field", ServiceAccountTokenFile: saFile, RepoRoot: repoDir, OpBinary: opBin}},
		{"newline injection", OpCredentialConfig{Ref: "op://Vault/Item/field\n--flag", ServiceAccountTokenFile: saFile, RepoRoot: repoDir, OpBinary: opBin}},
		{"double dash", OpCredentialConfig{Ref: "op://Vault/Item/--bad", ServiceAccountTokenFile: saFile, RepoRoot: repoDir, OpBinary: opBin}},
		{"bad account leading dash", OpCredentialConfig{Ref: "op://Vault/Item/field", Account: "--evil", ServiceAccountTokenFile: saFile, RepoRoot: repoDir, OpBinary: opBin}},
		{"SA token inside repo", OpCredentialConfig{Ref: "op://Vault/Item/field", ServiceAccountTokenFile: inRepoSA, RepoRoot: repoDir, OpBinary: opBin}},
		{"SA token world-readable", OpCredentialConfig{Ref: "op://Vault/Item/field", ServiceAccountTokenFile: wideSA, RepoRoot: repoDir, OpBinary: opBin}},
		{"timeout exceeds max", OpCredentialConfig{Ref: "op://Vault/Item/field", ServiceAccountTokenFile: saFile, RepoRoot: repoDir, OpBinary: opBin, Timeout: MaxOpReadTimeout + time.Second}},
		{"missing op binary", OpCredentialConfig{Ref: "op://Vault/Item/field", ServiceAccountTokenFile: saFile, RepoRoot: repoDir, OpBinary: filepath.Join(binDir, "missing-op")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewOpCredentialProvider(tc.cfg); err == nil {
				t.Fatalf("NewOpCredentialProvider accepted %s; want refusal", tc.name)
			}
		})
	}
}
