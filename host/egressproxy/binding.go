package egressproxy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/appmanifest"
	"github.com/sunholo-data/ailang-world/host/broker"
)

const (
	// SecretRegistrySchema identifies a host-local secret provider registry file
	// mapping opaque handle names to file0600 or 1Password op:// providers.
	SecretRegistrySchema = "world/egress-secret-registry/v1"

	// ProviderKindFile0600 loads a secret on demand from a mode-0600 file outside the repo.
	ProviderKindFile0600 = "file0600"

	// ProviderKindOp loads a secret on demand via 1Password CLI (`op read`) using a
	// host-side mode-0600 service account token file outside the repo.
	ProviderKindOp = "op"
)

// SecretBindingSpec is the portable secret-handle binding declared in an App
// manifest or episode preset (Row 294 M2). It carries NO secret bytes, file
// paths, or 1Password URIs — only the opaque handle name and capability bounds.
type SecretBindingSpec struct {
	Effect         string   `json:"effect,omitempty"`
	Handle         string   `json:"handle"`
	Hosts          []string `json:"hosts"`
	Methods        []string `json:"methods"`
	Paths          []string `json:"paths"`
	HeaderName     string   `json:"header_name,omitempty"`
	HeaderTemplate string   `json:"header_template,omitempty"`
	Budget         int      `json:"budget"`
}

// ProviderSpec binds one opaque handle name to a host-local credential provider
// (`file0600` or `op`). Stored only in a private mode-0600 host registry file
// outside any repository — never inside an App manifest or episode preset.
type ProviderSpec struct {
	Kind                    string `json:"kind"`
	Path                    string `json:"path,omitempty"`
	Ref                     string `json:"ref,omitempty"`
	Account                 string `json:"account,omitempty"`
	ServiceAccountTokenFile string `json:"service_account_token_file,omitempty"`
	OpBinary                string `json:"op_binary,omitempty"`
	TimeoutMS               int    `json:"timeout_ms,omitempty"`
}

// SecretRegistry maps opaque handle names to host-local ProviderSpecs.
type SecretRegistry struct {
	Schema   string                  `json:"schema"`
	Bindings map[string]ProviderSpec `json:"bindings"`
}

// BindingValidationError reports a startup or mint validation refusal with the
// exact refusal class from the Z3-verified law EgressBindingRefusal.
type BindingValidationError struct {
	Handle  string
	Refusal string
	Detail  string
}

func (e *BindingValidationError) Error() string {
	if e.Handle != "" {
		return fmt.Sprintf("egressproxy: secret binding %q refused (%s): %s", e.Handle, e.Refusal, e.Detail)
	}
	return fmt.Sprintf("egressproxy: secret binding refused (%s): %s", e.Refusal, e.Detail)
}

// LoadSecretRegistry reads and validates a private mode-0600 host-local secret
// registry file outside repoRoot. Symlinks, group/other-readable files, files
// inside repoRoot, unknown JSON fields, and invalid provider specs are refused.
func LoadSecretRegistry(path, repoRoot string) (*SecretRegistry, error) {
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("egressproxy: secret registry %q must be an absolute path", path)
	}
	if repoRoot == "" || !filepath.IsAbs(repoRoot) {
		return nil, fmt.Errorf("egressproxy: secret registry %q requires an absolute repo root", path)
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("egressproxy: stat secret registry %q: %w", path, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("egressproxy: secret registry %q must be a regular file (not a symlink)", path)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		return nil, fmt.Errorf("egressproxy: secret registry %q mode is %#o, want 0600", path, perm)
	}
	resolvedRoot, err := filepath.EvalSymlinks(repoRoot)
	if err != nil {
		return nil, fmt.Errorf("egressproxy: resolve repo root: %w", err)
	}
	resolvedPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, fmt.Errorf("egressproxy: resolve secret registry %q: %w", path, err)
	}
	rel, err := filepath.Rel(resolvedRoot, resolvedPath)
	if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("egressproxy: secret registry %q must live outside repository root %q", path, repoRoot)
	}
	data, err := os.ReadFile(resolvedPath)
	if err != nil {
		return nil, fmt.Errorf("egressproxy: read secret registry %q: %w", path, err)
	}
	var reg SecretRegistry
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&reg); err != nil {
		return nil, fmt.Errorf("egressproxy: decode secret registry %q: %w", path, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("egressproxy: secret registry %q contains trailing data", path)
	}
	if reg.Schema != SecretRegistrySchema {
		return nil, fmt.Errorf("egressproxy: secret registry schema is %q, want %q", reg.Schema, SecretRegistrySchema)
	}
	for handle, ps := range reg.Bindings {
		if !EgressHandleNameOk(handle) || hasControlChar(handle) {
			return nil, fmt.Errorf("egressproxy: secret registry has invalid handle %q", handle)
		}
		if !EgressProviderKindOk(ps.Kind) {
			return nil, fmt.Errorf("egressproxy: secret registry handle %q has unsupported provider kind %q", handle, ps.Kind)
		}
	}
	return &reg, nil
}

// ValidateBindingSpecs validates the portable shape of secret-handle bindings
// (offline, before host secret-registry resolution). Refuses forbidden effects
// (e.g. Secret.Read), empty or wildcarded host lists, CONNECT/TRACE methods,
// unsafe paths, unsafe headers/templates, out-of-range budgets, count > 16,
// and duplicate handles.
func ValidateBindingSpecs(specs []SecretBindingSpec) error {
	if !EgressBindingCountOk(len(specs)) {
		return &BindingValidationError{
			Refusal: "invalid_count",
			Detail:  fmt.Sprintf("declared %d secret bindings (max 16)", len(specs)),
		}
	}
	seen := make(map[string]struct{}, len(specs))
	for _, spec := range specs {
		if _, dup := seen[spec.Handle]; dup && spec.Handle != "" {
			return &BindingValidationError{
				Handle:  spec.Handle,
				Refusal: "duplicate_handle",
				Detail:  "duplicate secret handle binding",
			}
		}
		if _, err := validateOneBinding(spec, true, true); err != nil {
			return err
		}
		seen[spec.Handle] = struct{}{}
	}
	return nil
}

// ResolveGrants validates every binding spec against reg and repoRoot and
// constructs live egressproxy.Grants backed by validated FileCredentialProvider
// or OpCredentialProvider instances. Fails closed on any unbound handle, empty
// or wildcarded host list, invalid provider reference, or unsafe token file.
func ResolveGrants(specs []SecretBindingSpec, reg *SecretRegistry, repoRoot string) ([]Grant, error) {
	if !EgressBindingCountOk(len(specs)) {
		return nil, &BindingValidationError{
			Refusal: "invalid_count",
			Detail:  fmt.Sprintf("declared %d secret bindings (max 16)", len(specs)),
		}
	}
	if len(specs) == 0 {
		return nil, nil
	}
	seen := make(map[string]struct{}, len(specs))
	grants := make([]Grant, 0, len(specs))
	for _, spec := range specs {
		if _, dup := seen[spec.Handle]; dup && spec.Handle != "" {
			return nil, &BindingValidationError{
				Handle:  spec.Handle,
				Refusal: "duplicate_handle",
				Detail:  "duplicate secret handle binding",
			}
		}
		var (
			providerBound    bool
			providerRefValid bool
			provider         broker.CredentialProvider
			provErr          error
		)
		if reg != nil && reg.Bindings != nil {
			if ps, ok := reg.Bindings[spec.Handle]; ok {
				providerBound = true
				provider, provErr = buildProvider(ps, repoRoot)
				providerRefValid = provErr == nil
			}
		}
		norm, err := validateOneBinding(spec, providerBound, providerRefValid)
		if err != nil {
			if berr, ok := err.(*BindingValidationError); ok && berr.Refusal == "invalid_provider_ref" && provErr != nil {
				berr.Detail = provErr.Error()
			}
			return nil, err
		}
		norm.Provider = provider
		seen[spec.Handle] = struct{}{}
		grants = append(grants, norm)
	}
	return grants, nil
}

// SecretBindingsFromManifest converts an App manifest's portable secret bindings
// into SecretBindingSpecs for startup/mint validation and proxy grant resolution.
func SecretBindingsFromManifest(m appmanifest.Manifest) []SecretBindingSpec {
	if len(m.Preset.Secrets) == 0 {
		return nil
	}
	out := make([]SecretBindingSpec, 0, len(m.Preset.Secrets))
	for _, s := range m.Preset.Secrets {
		out = append(out, SecretBindingSpec{
			Effect:         s.Effect,
			Handle:         s.Handle,
			Hosts:          append([]string(nil), s.Hosts...),
			Methods:        append([]string(nil), s.Methods...),
			Paths:          append([]string(nil), s.Paths...),
			HeaderName:     s.HeaderName,
			HeaderTemplate: s.HeaderTemplate,
			Budget:         s.Budget,
		})
	}
	return out
}

// ResolveAppManifestGrants validates m.Preset.Secrets against reg and repoRoot
// and returns ready-to-serve egressproxy Grants.
func ResolveAppManifestGrants(m appmanifest.Manifest, reg *SecretRegistry, repoRoot string) ([]Grant, error) {
	return ResolveGrants(SecretBindingsFromManifest(m), reg, repoRoot)
}

func validateOneBinding(spec SecretBindingSpec, providerBound, providerRefValid bool) (Grant, error) {
	eff := spec.Effect
	if eff == "" {
		eff = EffectNetProxy
	}
	effectOk := EgressEffectAllowed(eff)
	handleOk := EgressHandleNameOk(spec.Handle) && !hasControlChar(spec.Handle)

	hostsOk := len(spec.Hosts) > 0
	normHosts := make([]string, 0, len(spec.Hosts))
	for _, rawHost := range spec.Hosts {
		h := strings.ToLower(strings.TrimSpace(rawHost))
		if !EgressHostOk(h) || hasControlChar(h) || net.ParseIP(h) != nil {
			hostsOk = false
			break
		}
		normHosts = append(normHosts, h)
	}

	methodsOk := len(spec.Methods) > 0
	for _, m := range spec.Methods {
		if !EgressMethodAllowed(m) {
			methodsOk = false
			break
		}
	}

	pathsOk := len(spec.Paths) > 0
	for _, pfx := range spec.Paths {
		if !EgressPathSafe(pfx) || hasControlChar(pfx) {
			pathsOk = false
			break
		}
	}

	headerName := spec.HeaderName
	if headerName == "" {
		headerName = "Authorization"
	}
	canonHeader := textproto.CanonicalMIMEHeaderKey(headerName)
	headerNameOk := EgressHeaderNameSafe(headerName) && EgressHeaderNameSafe(canonHeader) && !hasControlChar(headerName)

	tmpl := spec.HeaderTemplate
	if tmpl == "" {
		tmpl = "Bearer {{secret}}"
	}
	templateOk := strings.Contains(tmpl, "{{secret}}") && !hasControlChar(tmpl)

	budgetOk := EgressBindingBudgetOk(spec.Budget)

	refusal := EgressBindingRefusal(
		effectOk, handleOk, hostsOk, methodsOk, pathsOk,
		headerNameOk, templateOk, budgetOk, providerBound, providerRefValid,
	)
	if refusal != "allow" {
		return Grant{}, &BindingValidationError{
			Handle:  spec.Handle,
			Refusal: refusal,
			Detail:  bindingRefusalDetail(refusal),
		}
	}
	return Grant{
		Effect:         EffectNetProxy,
		Handle:         spec.Handle,
		Hosts:          normHosts,
		Methods:        append([]string(nil), spec.Methods...),
		PathPrefixes:   append([]string(nil), spec.Paths...),
		HeaderName:     canonHeader,
		HeaderTemplate: tmpl,
		Budget:         spec.Budget,
	}, nil
}

func buildProvider(ps ProviderSpec, repoRoot string) (broker.CredentialProvider, error) {
	if !EgressProviderKindOk(ps.Kind) {
		return nil, fmt.Errorf("unsupported provider kind %q (want file0600 or op)", ps.Kind)
	}
	switch ps.Kind {
	case ProviderKindFile0600:
		if ps.Path == "" {
			return nil, errors.New("file0600 provider requires an absolute path")
		}
		return broker.NewFileCredentialProvider(ps.Path, repoRoot)
	case ProviderKindOp:
		if !EgressOpRefOk(ps.Ref) {
			return nil, fmt.Errorf("invalid op:// reference %q", ps.Ref)
		}
		if !EgressOpAccountOk(ps.Account) {
			return nil, fmt.Errorf("invalid 1Password account %q", ps.Account)
		}
		var timeout time.Duration
		if ps.TimeoutMS > 0 {
			timeout = time.Duration(ps.TimeoutMS) * time.Millisecond
		}
		return broker.NewOpCredentialProvider(broker.OpCredentialConfig{
			Ref:                     ps.Ref,
			Account:                 ps.Account,
			ServiceAccountTokenFile: ps.ServiceAccountTokenFile,
			RepoRoot:                repoRoot,
			OpBinary:                ps.OpBinary,
			Timeout:                 timeout,
		})
	default:
		return nil, fmt.Errorf("unsupported provider kind %q", ps.Kind)
	}
}

func bindingRefusalDetail(refusal string) string {
	switch refusal {
	case "effect_denied":
		return "effect must be Net.Proxy (Secret.Read is refused)"
	case "invalid_handle":
		return "handle must be 1..64 safe identifier characters without colons, slashes, spaces, or wildcards"
	case "invalid_hosts":
		return "hosts must be non-empty exact lowercase hostnames (no wildcards, IP literals, localhost, or metadata hosts)"
	case "invalid_methods":
		return "methods must be non-empty allowed HTTP verbs (CONNECT and TRACE are refused)"
	case "invalid_paths":
		return "paths must be non-empty safe leading-slash path prefixes without traversal"
	case "invalid_header_name":
		return "header_name must be a safe non-hop-by-hop HTTP header"
	case "invalid_header_template":
		return "header_template must contain {{secret}} and no control characters"
	case "invalid_budget":
		return "budget must be between 1 and 100000"
	case "handle_unbound":
		return "secret handle is not bound in the host secret registry"
	case "invalid_provider_ref":
		return "host secret provider reference failed validation"
	default:
		return refusal
	}
}
