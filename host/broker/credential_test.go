package broker

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileCredentialProviderLifecycle(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	secretDir := filepath.Join(base, "secrets")
	if err := os.MkdirAll(repoDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(secretDir, 0o700); err != nil {
		t.Fatal(err)
	}

	const sentinel = "tok-super-secret-value/with+chars=42!"
	goodPath := filepath.Join(secretDir, "api.key")
	if err := os.WriteFile(goodPath, []byte(sentinel+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	p, err := NewFileCredentialProvider(goodPath, repoDir)
	if err != nil {
		t.Fatalf("NewFileCredentialProvider valid: %v", err)
	}
	if strings.Contains(p.String(), sentinel) || strings.Contains(fmt.Sprintf("%+v", p), sentinel) {
		t.Fatalf("provider string/debug representation leaked secret bytes")
	}
	got, err := p.Credential()
	if err != nil {
		t.Fatalf("Credential: %v", err)
	}
	if string(got) != sentinel {
		t.Fatalf("Credential() = %q, want %q", string(got), sentinel)
	}

	// Re-check mode on every read: chmod after construction must refuse.
	if err := os.Chmod(goodPath, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Credential(); err == nil {
		t.Fatalf("Credential() succeeded after chmod 0644; want refusal")
	}
	if err := os.Chmod(goodPath, 0o600); err != nil {
		t.Fatal(err)
	}

	// Empty file after newline trimming must refuse.
	emptyPath := filepath.Join(secretDir, "empty.key")
	if err := os.WriteFile(emptyPath, []byte("\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ep, err := NewFileCredentialProvider(emptyPath, repoDir)
	if err != nil {
		t.Fatalf("construct empty provider: %v", err)
	}
	if _, err := ep.Credential(); err == nil {
		t.Fatalf("empty credential file must be refused on read")
	}

	// Inside repo root (direct and via symlink) must refuse.
	inRepo := filepath.Join(repoDir, "secret.key")
	if err := os.WriteFile(inRepo, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewFileCredentialProvider(inRepo, repoDir); err == nil {
		t.Fatalf("secret inside repo must be refused")
	}
	linkOut := filepath.Join(secretDir, "link-to-repo.key")
	if err := os.Symlink(inRepo, linkOut); err != nil {
		t.Fatal(err)
	}
	if _, err := NewFileCredentialProvider(linkOut, repoDir); err == nil {
		t.Fatalf("symlink pointing inside repo must be refused")
	}

	// Non-absolute path, directory, and relative repoRoot must refuse.
	if _, err := NewFileCredentialProvider("relative.key", repoDir); err == nil {
		t.Fatalf("relative secret path must be refused")
	}
	if _, err := NewFileCredentialProvider(goodPath, "relative-repo"); err == nil {
		t.Fatalf("relative repoRoot must be refused")
	}
	if _, err := NewFileCredentialProvider(secretDir, repoDir); err == nil {
		t.Fatalf("directory secret path must be refused")
	}
}

func TestRedactSecretMultiEncoding(t *testing.T) {
	secret := []byte("sk-live+a/b=c&d<e>f")
	const marker = "[REDACTED:world-secret:demo]"

	jb, err := json.Marshal(string(secret))
	if err != nil {
		t.Fatal(err)
	}
	jsonEscaped := string(jb[1 : len(jb)-1])

	forms := []struct {
		label string
		val   string
	}{
		{"raw", string(secret)},
		{"query-url", url.QueryEscape(string(secret))},
		{"path-url", url.PathEscape(string(secret))},
		{"b64-std", base64.StdEncoding.EncodeToString(secret)},
		{"b64-raw", base64.RawStdEncoding.EncodeToString(secret)},
		{"b64-url", base64.URLEncoding.EncodeToString(secret)},
		{"b64-raw-url", base64.RawURLEncoding.EncodeToString(secret)},
		{"json-escaped", jsonEscaped},
	}

	var b strings.Builder
	for _, f := range forms {
		fmt.Fprintf(&b, "%s=%s\n", f.label, f.val)
	}
	payload := b.String()

	redacted, count := RedactSecret(payload, secret, marker)
	if count < len(forms) {
		t.Fatalf("redaction count = %d, want >= %d; output:\n%s", count, len(forms), redacted)
	}
	for _, f := range forms {
		if strings.Contains(redacted, f.val) {
			t.Errorf("redacted output still contains %s form %q:\n%s", f.label, f.val, redacted)
		}
	}
	if !strings.Contains(redacted, marker) {
		t.Fatalf("redacted output missing marker %q", marker)
	}

	// Empty secret must be a no-op with 0 count.
	unchanged, n := RedactSecret("hello world", nil, marker)
	if unchanged != "hello world" || n != 0 {
		t.Fatalf("empty secret returned (%q, %d), want (\"hello world\", 0)", unchanged, n)
	}
}
