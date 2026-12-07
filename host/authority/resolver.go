// Package authority owns the inbound Authorization: Bearer credential boundary
// (w-session-authority D5). It mints, revokes and resolves session credentials
// locally-first over the session_credentials table of the credentials store
// (row 189: a file of its own, not the world store — store/credentials.go).
//
// # Timing safety — equality is the indexed lookup, NOT a Go-level compare
//
// The resolved equality of a presented credential is performed by SQLite's
// indexed point lookup on the TEXT PRIMARY KEY (WHERE credential_id = ? where
// credential_id is sha256(token_hex)) — never by a Go byte-for-byte compare of
// token or hash material. crypto/subtle is deliberately NOT used: after an
// index hit a constant-time compare is vacuous (it would compare the query
// parameter against the row that matched it — a value against itself), and the
// stored hashes of unknown 256-bit random tokens leak nothing via a B-tree
// prefix timing difference. Guarded by TestAuthority_NoDirectTokenCompare.
package authority

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

// DenialKind is the typed, fail-closed classification of why a credential did
// not resolve to a session. Each kind is distinct and independently
// distinguishable so a consumer can tell absent from malformed from unknown
// from expired (F6).
type DenialKind uint8

const (
	// DenialAbsent — no Authorization: Bearer header at all.
	DenialAbsent DenialKind = iota
	// DenialMalformed — header present but not "Bearer <64-hex-token>".
	DenialMalformed
	// DenialUnknown — token is present-shaped but has no mapping row (or its
	// row was deleted by revocation).
	DenialUnknown
	// DenialExpired — mapping row exists but expires_at < now.
	DenialExpired
)

// String maps a denial kind to the operator-facing class name so HTTP wiring
// (M2 middleware) and diagnostics share one vocabulary.
func (k DenialKind) String() string {
	switch k {
	case DenialAbsent:
		return "SessionAbsent"
	case DenialMalformed:
		return "InvalidSession"
	case DenialUnknown:
		return "SessionUnknown"
	case DenialExpired:
		return "SessionExpired"
	default:
		return fmt.Sprintf("DenialKind(%d)", uint8(k))
	}
}

// SessionBinding is the credential->(episode, grants, expiry) mapping this
// sprint hands to the row-40 consumer (F6). CredentialID (the stored hash) is
// deliberately NOT exposed: no consumer needs the secret's hash as a capability
// signal.
//
// Profile is the exec profile binding recorded at the mint (row 189 M2); the
// zero value for an unbound credential.
type SessionBinding struct {
	EpisodeID string
	Caps      []broker.Capability
	ExpiresAt int64
	CreatedAt int64
	Profile   ProfileBinding

	// PackageReservation carries the durable directory identities for a staged worker.
	PackageReservation *store.PackageReservation `json:"-"`
}

// ResolveOutcome is the typed result of credential resolution. Exactly one of
// Success / Denied is set per successful ResolveContext call; it is never (nil, nil), so the
// unauthenticated-degrade path is structurally impossible.
type ResolveOutcome struct {
	Success *SessionBinding
	Denied  *DenialKind
}

// CredentialStore is the minimal store seam ResolveContext needs.
// *store.Credentials and ReadOnlyAt satisfy it. It exists so the bounded-lookup
// test can inject a counting observer over exactly the one resolve query.
type CredentialStore interface {
	ResolveSession(ctx context.Context, credentialID string) (store.SessionRow, bool, error)
}

type packageWorkerReader interface {
	CredentialStore
	ListPackageReservations(ctx context.Context, episode string) ([]store.PackageReservation, error)
}

// Resolver maps an opaque Authorization: Bearer credential to a binding.
type Resolver interface {
	// ResolveContext maps the ENTIRE Authorization header value (or "" if
	// absent) plus a caller-supplied now (Unix seconds) to a typed outcome,
	// under the caller's ctx, which bounds the store's single-connection wait
	// (row 23 bound table B4). A store read failure (including
	// context.Canceled / context.DeadlineExceeded) is returned as a non-nil
	// error with a zero outcome, never collapsed into DenialUnknown: a lookup
	// that did not finish is not an authentication failure (D-WORLD-40).
	ResolveContext(ctx context.Context, header string, now int64) (ResolveOutcome, error)
}

// New builds a Resolver over a CredentialStore.
func New(st CredentialStore) Resolver {
	return &resolver{st: st}
}

type resolver struct {
	st CredentialStore
}

// tokenHexLen is the length of the minted 64-lowercase-hex credential token
// (32 bytes from crypto/rand, D3).
const tokenHexLen = 64

// ResolveContext implements Resolver with the bounded hash-then-index lookup.
// An absent header is refused before any store touch; everything up to the
// store call (header shape, token shape, hash) is pure; the store call receives the caller's ctx so a
// bounded request deadline bounds the wait for the store's single pooled
// connection (store.SetMaxOpenConns(1)), and a store error surfaces as an
// error, not a credential denial.
func (r *resolver) ResolveContext(ctx context.Context, header string, now int64) (ResolveOutcome, error) {
	// Refuse reserved scopes at the live decode boundary.
	return r.resolveContext(ctx, header, now, func(store.SessionRow, []broker.Capability) (ResolveOutcome, error) {
		return unknownSession(), nil
	})
}

// resolvePackageWorker is the staged entry for committed package credentials.
func resolvePackageWorker(ctx context.Context, st packageWorkerReader, header string, now int64) (ResolveOutcome, error) {
	r := resolver{st: st}
	return r.resolveContext(ctx, header, now, func(row store.SessionRow, grants []broker.Capability) (ResolveOutcome, error) {
		return hydratePackageWorker(ctx, st, row, grants)
	})
}

func (r *resolver) resolveContext(ctx context.Context, header string, now int64,
	resolveReserved func(store.SessionRow, []broker.Capability) (ResolveOutcome, error)) (ResolveOutcome, error) {
	if header == "" {
		denied := DenialAbsent
		return ResolveOutcome{Denied: &denied}, nil
	}
	fields := splitHeader(header)
	if len(fields) != 2 || fields[0] != "Bearer" {
		denied := DenialMalformed
		return ResolveOutcome{Denied: &denied}, nil
	}
	token := fields[1]
	if !isHexToken(token) {
		denied := DenialMalformed
		return ResolveOutcome{Denied: &denied}, nil
	}
	credentialID := hashHexToken(token)
	row, ok, err := r.st.ResolveSession(ctx, credentialID)
	if err != nil {
		return ResolveOutcome{}, fmt.Errorf("authority: resolve: %w", err)
	}
	if !ok {
		return unknownSession(), nil
	}
	if now > row.ExpiresAt {
		denied := DenialExpired
		return ResolveOutcome{Denied: &denied}, nil
	}
	grants, err := unmarshalGrants(row.GrantsJSON)
	if err != nil {
		return unknownSession(), nil
	}
	// Inspect the whole grant set, including grants that have already expired.
	if hasReservedGrantScope(grants) {
		return resolveReserved(row, grants)
	}
	return bindSession(row, grants, nil), nil
}

func hydratePackageWorker(ctx context.Context, st packageWorkerReader, row store.SessionRow, grants []broker.Capability) (ResolveOutcome, error) {
	if broker.ValidatePackageWorkerGrantSet(grants) != nil || !verbs.EpisodeIDPattern.MatchString(row.EpisodeID) {
		return unknownSession(), nil
	}
	index := slices.IndexFunc(grants, func(grant broker.Capability) bool { return broker.IsReservedGrantScope(grant.Scope) })
	if index < 0 {
		return unknownSession(), nil
	}
	reservations, err := st.ListPackageReservations(ctx, row.EpisodeID)
	if err != nil {
		return ResolveOutcome{}, fmt.Errorf("authority: resolve package reservation: %w", err)
	}
	for _, reservation := range reservations {
		if reservation.Scope == grants[index].Scope {
			return bindSession(row, grants, &reservation), nil
		}
	}
	return unknownSession(), nil
}

func unknownSession() ResolveOutcome {
	denied := DenialUnknown
	return ResolveOutcome{Denied: &denied}
}

func bindSession(row store.SessionRow, grants []broker.Capability, reservation *store.PackageReservation) ResolveOutcome {
	return ResolveOutcome{Success: &SessionBinding{
		EpisodeID:          row.EpisodeID,
		Caps:               grants,
		ExpiresAt:          row.ExpiresAt,
		CreatedAt:          row.CreatedAt,
		Profile:            ProfileBinding{Project: row.Project, Digest: row.ProfileDigest},
		PackageReservation: reservation,
	}}
}

// splitHeader tokenizes the Authorization header value.
func splitHeader(header string) []string {
	var fields []string
	cur := ""
	for i := 0; i < len(header); i++ {
		c := header[i]
		switch {
		case c == ' ' || c == '\t':
			if cur != "" {
				fields = append(fields, cur)
				cur = ""
			}
		default:
			cur += string(c)
		}
	}
	if cur != "" {
		fields = append(fields, cur)
	}
	return fields
}

// isHexToken reports whether s is exactly 64 hex characters (case-insensitive).
func isHexToken(s string) bool {
	if len(s) != tokenHexLen {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		valid := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !valid {
			return false
		}
	}
	return true
}

// hashHexToken returns the 64-lowercase-hex SHA-256 of the presented token's
// hex string (D3's stored form). No comparison against any other value happens
// here; equality is the SQLite indexed PK lookup done by the store.
func hashHexToken(tokenHex string) string {
	sum := sha256.Sum256([]byte(tokenHex))
	return hex.EncodeToString(sum[:])
}

// unmarshalGrants decodes the opaque grants_json persisted at mint back into a
// []broker.Capability. Any decode failure is treated as an unknown credential
// at resolve (the row is unusable), never as a success.
func unmarshalGrants(jsonText string) ([]broker.Capability, error) {
	var grants []broker.Capability
	if err := json.Unmarshal([]byte(jsonText), &grants); err != nil {
		return nil, fmt.Errorf("authority: resolve: unmarshal grants: %w", err)
	}
	return grants, nil
}

// sessionBindingCtxKey is the unexported, typed context key that carries the
// resolved binding from the middleware to the handler (D6). Never a global
// string bag.
type sessionBindingCtxKey struct{}

// WithBinding returns ctx carrying the resolved session binding. It is the
// middleware-side setter (M2 wires it on success).
func WithBinding(ctx context.Context, b *SessionBinding) context.Context {
	return context.WithValue(ctx, sessionBindingCtxKey{}, b)
}

// FromContext returns the resolved session binding carried in ctx, if any.
// Consumers (handleCommit, M2) call it to read episode/grants without ever
// seeing a credential hash.
func FromContext(ctx context.Context) (*SessionBinding, bool) {
	b, ok := ctx.Value(sessionBindingCtxKey{}).(*SessionBinding)
	return b, ok
}
