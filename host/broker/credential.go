package broker

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sunholo-data/ailang-world/host/childenv"
)

// RegistryCredentialVariable is the environment variable the pinned publisher
// reads for its API key. It is re-exported from host/childenv so callers do
// not spell the name a second time.
const RegistryCredentialVariable = childenv.CredentialVariable

// redactedMarker replaces every occurrence of the credential in any byte
// stream this package hands to an error, a result object, or a log.
const redactedMarker = "[REDACTED:AILANG_REGISTRY_API_KEY]"

// ErrAmbientRegistryCredential reports that the irreversible-publish
// credential is present in the process environment. Decision 4 makes this a
// startup failure rather than a warning: the public registry is immutable, so
// an ambient credential means every subprocess World launches — every agent,
// every shell command, every `ailang` invocation — inherits the authority to
// perform an unrecallable public write merely by being a child.
var ErrAmbientRegistryCredential = errors.New(
	"broker: " + RegistryCredentialVariable + " is set in the process environment")

// AssertNoAmbientRegistryCredential fails when environ carries a non-empty
// registry credential. The returned error names the VARIABLE and never its
// value; a guard that prints the secret it is guarding has published it to
// every log that captures stderr.
func AssertNoAmbientRegistryCredential(environ []string) error {
	if childenv.Has(environ, RegistryCredentialVariable) {
		return fmt.Errorf(
			"%w: move it to a mode-0600 file outside the working tree and unset it "+
				"(see design_docs/planned/w-self-mod-vertical.md Decision 4)",
			ErrAmbientRegistryCredential)
	}
	return nil
}

// CredentialProvider yields secret bytes on demand for one host-mediated
// operation (such as a live registry publish or an egress proxy request).
// Implementations return fresh bytes; they never retain secrets in long-lived
// memory, never expose them in String() output or logs, and are never
// consulted before capability checks succeed.
type CredentialProvider interface {
	Credential() ([]byte, error)
}

// ContextCredentialProvider extends CredentialProvider for providers that run
// bounded host I/O or subprocesses (such as 1Password CLI `op read`) and honor
// caller cancellation and deadlines.
type ContextCredentialProvider interface {
	CredentialProvider
	CredentialContext(ctx context.Context) ([]byte, error)
}

// RegistryCredentialProvider is an alias for CredentialProvider kept for
// existing registry-publish callers.
type RegistryCredentialProvider = CredentialProvider

// FileCredentialProvider reads a secret from a mode-0600 regular file outside
// a working tree.
//
// Only the PATH is a field. The bytes are read on demand and returned to the
// caller, so nothing in this object, its String form, or any structure derived
// from it can carry the secret — which is what makes "never stored in an
// object" checkable rather than a promise.
type FileCredentialProvider struct {
	path string
}

// FileRegistryCredentialProvider is an alias for FileCredentialProvider kept
// for existing registry-publish callers.
type FileRegistryCredentialProvider = FileCredentialProvider

// String formats only the provider's file path, never any credential bytes.
func (p *FileCredentialProvider) String() string {
	if p == nil {
		return "FileCredentialProvider(<nil>)"
	}
	return fmt.Sprintf("FileCredentialProvider(%q)", p.path)
}

// CredentialFileError reports a refused credential file. It names the path and
// the reason and, like every error in this file, never the contents.
type CredentialFileError struct {
	Path string
	Why  string
}

func (e *CredentialFileError) Error() string {
	return fmt.Sprintf("broker: credential file %q: %s", e.Path, e.Why)
}

// NewFileCredentialProvider validates the credential file's location and mode
// at construction, so a misplaced or world-readable secret fails closed before
// any authorized dispatch.
//
// repoRoot is the working tree the secret must NOT live inside. It is required
// rather than optional: a tree-relative secret is one `git add -A` from being
// committed, and this constructor is the only place that can see the two paths
// together.
func NewFileCredentialProvider(path, repoRoot string) (*FileCredentialProvider, error) {
	if !filepath.IsAbs(path) {
		return nil, &CredentialFileError{Path: path, Why: "path is not absolute"}
	}
	if repoRoot == "" || !filepath.IsAbs(repoRoot) {
		return nil, &CredentialFileError{Path: path, Why: "an absolute repository root is required"}
	}
	resolvedRoot, err := filepath.EvalSymlinks(repoRoot)
	if err != nil {
		return nil, &CredentialFileError{Path: path, Why: "resolve repository root: " + err.Error()}
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, &CredentialFileError{Path: path, Why: "resolve path: " + err.Error()}
	}
	rel, err := filepath.Rel(resolvedRoot, resolved)
	if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, &CredentialFileError{Path: path, Why: "file is inside the working tree " + repoRoot}
	}
	info, err := os.Lstat(resolved)
	if err != nil {
		return nil, &CredentialFileError{Path: path, Why: "stat: " + err.Error()}
	}
	if !info.Mode().IsRegular() {
		return nil, &CredentialFileError{Path: path, Why: "not a regular file"}
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		return nil, &CredentialFileError{
			Path: path,
			Why:  fmt.Sprintf("mode is %#o, want exactly 0600", perm),
		}
	}
	return &FileCredentialProvider{path: resolved}, nil
}

// NewFileRegistryCredentialProvider validates and returns a mode-0600 file
// credential provider for registry publish.
func NewFileRegistryCredentialProvider(path, repoRoot string) (*FileRegistryCredentialProvider, error) {
	return NewFileCredentialProvider(path, repoRoot)
}

// Credential reads and returns the secret bytes. The mode is re-checked on
// every read because construction and dispatch are separated in time and a
// file can be chmod'ed between them.
func (p *FileCredentialProvider) Credential() ([]byte, error) {
	info, err := os.Lstat(p.path)
	if err != nil {
		return nil, &CredentialFileError{Path: p.path, Why: "stat: " + err.Error()}
	}
	if !info.Mode().IsRegular() {
		return nil, &CredentialFileError{Path: p.path, Why: "not a regular file"}
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		return nil, &CredentialFileError{
			Path: p.path,
			Why:  fmt.Sprintf("mode is %#o, want exactly 0600", perm),
		}
	}
	data, err := os.ReadFile(p.path)
	if err != nil {
		return nil, &CredentialFileError{Path: p.path, Why: "read: " + err.Error()}
	}
	secret := []byte(strings.TrimRight(string(data), "\r\n"))
	if len(secret) == 0 {
		return nil, &CredentialFileError{Path: p.path, Why: "file is empty"}
	}
	return secret, nil
}

// RedactSecret removes every occurrence of secret (raw, URL query/path-encoded,
// standard/URL-safe/raw base64, and JSON-escaped forms) from text, replacing
// each match with marker. It returns the redacted string and total replacements.
//
// An empty secret is returned unchanged with 0 replacements so callers never
// corrupt benign text or make redaction assertions pass vacuously.
func RedactSecret(text string, secret []byte, marker string) (string, int) {
	if len(secret) == 0 || text == "" {
		return text, 0
	}
	if marker == "" {
		marker = "[REDACTED]"
	}
	raw := string(secret)
	queryEsc := url.QueryEscape(raw)
	pathEsc := url.PathEscape(raw)
	candidates := []string{
		raw,
		queryEsc,
		pathEsc,
		base64.StdEncoding.EncodeToString(secret),
		base64.RawStdEncoding.EncodeToString(secret),
		base64.URLEncoding.EncodeToString(secret),
		base64.RawURLEncoding.EncodeToString(secret),
	}
	for _, s := range []string{raw, queryEsc, pathEsc} {
		if jb, err := json.Marshal(s); err == nil && len(jb) >= 2 {
			candidates = append(candidates, string(jb[1:len(jb)-1]))
		}
	}
	seen := make(map[string]struct{}, len(candidates))
	unique := make([]string, 0, len(candidates))
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		unique = append(unique, c)
	}
	// Replace longest variants first so padded base64 or URL-escaped forms are
	// scrubbed cleanly before shorter prefix/raw variants.
	sort.Slice(unique, func(i, j int) bool {
		if len(unique[i]) != len(unique[j]) {
			return len(unique[i]) > len(unique[j])
		}
		return unique[i] < unique[j]
	})
	total := 0
	out := text
	for _, needle := range unique {
		if n := strings.Count(out, needle); n > 0 {
			out = strings.ReplaceAll(out, needle, marker)
			total += n
		}
	}
	return out, total
}

// redactSecret removes every occurrence of secret from text using the registry
// marker.
func redactSecret(text string, secret []byte) string {
	out, _ := RedactSecret(text, secret, redactedMarker)
	return out
}
