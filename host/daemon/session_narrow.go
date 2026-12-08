package daemon

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

const (
	// SessionAuthorityEventV1 is the semantic ID of episode-journal authority
	// objects emitted by POST /v1/session/narrow and POST /v1/session/revoke-child.
	SessionAuthorityEventV1 = "world/session-authority-event/v1"

	maxNarrowBodyBytes = 64 * 1024
)

// SessionNarrowRequest is the JSON body of POST /v1/session/narrow.
type SessionNarrowRequest struct {
	Grants     []approval.NarrowGrantSpec `json:"grants"`
	TTLSeconds int64                      `json:"ttl_seconds,omitempty"`
	ExpiresAt  int64                      `json:"expires_at,omitempty"`
}

// SessionNarrowResponse is the JSON body returned by POST /v1/session/narrow.
// Token is the one-time 64-hex bearer credential; only its SHA-256 hash
// (ChildCredentialID) is persisted in SQLite.
type SessionNarrowResponse struct {
	Episode            string                       `json:"episode"`
	ParentCredentialID string                       `json:"parent_credential_id"`
	ChildCredentialID  string                       `json:"child_credential_id"`
	Token              string                       `json:"token"`
	PackageDir         string                       `json:"package_dir,omitempty"`
	ExpiresAt          int64                        `json:"expires_at"`
	CarvedGrants       []approval.NarrowCarvedGrant `json:"carved_grants"`
	EventRef           string                       `json:"event_ref"`
}

// SessionRevokeChildRequest is the JSON body of POST /v1/session/revoke-child.
type SessionRevokeChildRequest struct {
	ChildCredentialID string `json:"child_credential_id"`
	Reclaim           *bool  `json:"reclaim,omitempty"`
}

// SessionRevokeChildResponse is the JSON body returned by POST /v1/session/revoke-child.
type SessionRevokeChildResponse struct {
	Episode            string                       `json:"episode"`
	ParentCredentialID string                       `json:"parent_credential_id"`
	ChildCredentialID  string                       `json:"child_credential_id"`
	PackageDir         string                       `json:"package_dir,omitempty"`
	Reclaimed          []store.NarrowReclaimedGrant `json:"reclaimed"`
	EventRef           string                       `json:"event_ref"`
}

type sessionAuthorityEvent struct {
	Schema             string                       `json:"schema"`
	Action             string                       `json:"action"`
	Episode            string                       `json:"episode"`
	ParentCredentialID string                       `json:"parent_credential_id"`
	ChildCredentialID  string                       `json:"child_credential_id"`
	PackageDir         string                       `json:"package_dir,omitempty"`
	PackageScope       string                       `json:"package_scope,omitempty"`
	ExpiresAt          int64                        `json:"expires_at,omitempty"`
	CarvedGrants       []approval.NarrowCarvedGrant `json:"carved_grants,omitempty"`
	ReclaimedGrants    []store.NarrowReclaimedGrant `json:"reclaimed_grants,omitempty"`
	Timestamp          int64                        `json:"timestamp"`
}

func (d *Daemon) lockNarrowEpisode(ctx context.Context, episodeID string) (func(), error) {
	v, _ := d.narrowLocks.LoadOrStore(episodeID, make(chan struct{}, 1))
	slot := v.(chan struct{})
	select {
	case slot <- struct{}{}:
		return func() { <-slot }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (d *Daemon) authenticateSessionBearer(ctx context.Context, r *http.Request, now int64) (*authority.SessionBinding, string, *authority.DenialKind, error) {
	header := r.Header.Get("Authorization")
	out, err := d.resolver.ResolveContext(ctx, header, now)
	if err != nil {
		return nil, "", nil, err
	}
	if out.Denied != nil {
		return nil, "", out.Denied, nil
	}
	fields := strings.Fields(header)
	if len(fields) != 2 || fields[0] != "Bearer" {
		denied := authority.DenialMalformed
		return nil, "", &denied, nil
	}
	sum := sha256.Sum256([]byte(fields[1]))
	return out.Success, hex.EncodeToString(sum[:]), nil, nil
}

func mintChildBearerToken() (rawToken, credentialID string, err error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", "", fmt.Errorf("daemon: generate child token: %w", err)
	}
	rawToken = hex.EncodeToString(raw[:])
	sum := sha256.Sum256([]byte(rawToken))
	return rawToken, hex.EncodeToString(sum[:]), nil
}

func decodeNarrowJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxNarrowBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeAPIError(w, "PayloadTooLarge", "request body exceeds maximum size", http.StatusRequestEntityTooLarge)
			return false
		}
		writeAPIError(w, "BadRequest", "invalid JSON request body", http.StatusBadRequest)
		return false
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeAPIError(w, "BadRequest", "unexpected trailing data in request body", http.StatusBadRequest)
		return false
	}
	return true
}

func (d *Daemon) handleSessionNarrow(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), d.readDeadline)
	defer cancel()
	now := time.Now().Unix()

	binding, parentCredID, denied, err := d.authenticateSessionBearer(ctx, r, now)
	if err != nil {
		if timedOut(ctx, err) {
			writeReadTimeout(w, d.readDeadline)
		} else {
			d.writeInternalError(w, r, err)
		}
		return
	}
	if denied != nil {
		writeSessionDenial(w, *denied)
		return
	}

	var req SessionNarrowRequest
	if !decodeNarrowJSON(w, r, &req) {
		return
	}
	if req.ExpiresAt > 0 && req.TTLSeconds > 0 {
		writeAPIError(w, "BadRequest", "specify at most one of expires_at or ttl_seconds", http.StatusBadRequest)
		return
	}
	childExpiresAt := binding.ExpiresAt
	switch {
	case req.ExpiresAt > 0:
		childExpiresAt = req.ExpiresAt
	case req.TTLSeconds > 0:
		childExpiresAt = now + req.TTLSeconds
	case req.TTLSeconds < 0 || req.ExpiresAt < 0:
		writeAPIError(w, "BadRequest", "expiry must be positive", http.StatusBadRequest)
		return
	}

	release, err := d.lockNarrowEpisode(ctx, binding.EpisodeID)
	if err != nil {
		writeReadTimeout(w, d.readDeadline)
		return
	}
	defer release()

	spend, err := d.store.EffectSpend(ctx, binding.EpisodeID)
	if err != nil {
		if timedOut(ctx, err) {
			writeReadTimeout(w, d.readDeadline)
		} else {
			d.writeInternalError(w, r, err)
		}
		return
	}

	rawToken, childCredID, err := mintChildBearerToken()
	if err != nil {
		d.writeInternalError(w, r, err)
		return
	}

	// If a linked workspace worktree is active and a package:<dir> grant is requested,
	// prepare its physical package reservation alongside the credential transaction.
	var reservation *store.PackageReservation
	var cleanupLeaf func() error
	if pkgScope := firstRequestedPackageScope(req.Grants); pkgScope != "" && d.workspace != nil && d.workspace.enabled() {
		if epRoot, ok := d.workspace.episodeRoot(binding.EpisodeID); ok && worktree.IsLinked(epRoot) {
			modRoot, _ := d.workspace.sandboxRoot(binding.EpisodeID, epRoot)
			if review, revErr := broker.ReviewPackageReservation(epRoot, pkgScope, modRoot); revErr == nil {
				if res, clean, createErr := review.Create(); createErr == nil {
					reservation = &res
					cleanupLeaf = clean
				}
			}
		}
	}

	var result store.NarrowSessionResult
	narrowErr := d.withCredentialsWriter(func(c *store.Credentials) error {
		var nerr error
		result, nerr = c.NarrowSession(ctx, store.NarrowSessionParams{
			ParentCredentialID: parentCredID,
			ChildCredentialID:  childCredID,
			ChildExpiresAt:     childExpiresAt,
			Now:                now,
			RequestedGrants:    req.Grants,
			EpisodeSpend:       spend,
			Reservation:        reservation,
		})
		return nerr
	})
	if narrowErr != nil {
		if cleanupLeaf != nil {
			_ = cleanupLeaf()
		}
		writeNarrowError(w, r, d, narrowErr)
		return
	}

	pkgScope := ""
	if result.PackageDir != "" {
		pkgScope = "package:" + result.PackageDir
	}
	eventRef, err := d.recordSessionAuthorityEvent(ctx, "Session.Narrow", sessionAuthorityEvent{
		Schema:             SessionAuthorityEventV1,
		Action:             "narrow",
		Episode:            result.EpisodeID,
		ParentCredentialID: result.ParentCredentialID,
		ChildCredentialID:  result.ChildCredentialID,
		PackageDir:         result.PackageDir,
		PackageScope:       pkgScope,
		ExpiresAt:          result.ChildRow.ExpiresAt,
		CarvedGrants:       result.CarvedGrants,
		Timestamp:          now,
	})
	if err != nil {
		d.writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, SessionNarrowResponse{
		Episode:            result.EpisodeID,
		ParentCredentialID: result.ParentCredentialID,
		ChildCredentialID:  result.ChildCredentialID,
		Token:              rawToken,
		PackageDir:         result.PackageDir,
		ExpiresAt:          result.ChildRow.ExpiresAt,
		CarvedGrants:       result.CarvedGrants,
		EventRef:           eventRef.String(),
	})
}

func (d *Daemon) handleSessionRevokeChild(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), d.readDeadline)
	defer cancel()
	now := time.Now().Unix()

	binding, parentCredID, denied, err := d.authenticateSessionBearer(ctx, r, now)
	if err != nil {
		if timedOut(ctx, err) {
			writeReadTimeout(w, d.readDeadline)
		} else {
			d.writeInternalError(w, r, err)
		}
		return
	}
	if denied != nil {
		writeSessionDenial(w, *denied)
		return
	}

	var req SessionRevokeChildRequest
	if !decodeNarrowJSON(w, r, &req) {
		return
	}
	if req.ChildCredentialID == "" {
		writeAPIError(w, "BadRequest", "child_credential_id is required", http.StatusBadRequest)
		return
	}
	reclaim := true
	if req.Reclaim != nil {
		reclaim = *req.Reclaim
	}

	release, err := d.lockNarrowEpisode(ctx, binding.EpisodeID)
	if err != nil {
		writeReadTimeout(w, d.readDeadline)
		return
	}
	defer release()

	spend, err := d.store.EffectSpend(ctx, binding.EpisodeID)
	if err != nil {
		if timedOut(ctx, err) {
			writeReadTimeout(w, d.readDeadline)
		} else {
			d.writeInternalError(w, r, err)
		}
		return
	}

	var result store.RevokeNarrowChildResult
	revErr := d.withCredentialsWriter(func(c *store.Credentials) error {
		var rerr error
		result, rerr = c.RevokeNarrowChild(ctx, store.RevokeNarrowChildParams{
			ParentCredentialID: parentCredID,
			ChildCredentialID:  req.ChildCredentialID,
			Now:                now,
			Reclaim:            reclaim,
			EpisodeSpend:       spend,
		})
		return rerr
	})
	if revErr != nil {
		writeNarrowError(w, r, d, revErr)
		return
	}

	pkgScope := ""
	if result.PackageDir != "" {
		pkgScope = "package:" + result.PackageDir
	}
	eventRef, err := d.recordSessionAuthorityEvent(ctx, "Session.RevokeChild", sessionAuthorityEvent{
		Schema:             SessionAuthorityEventV1,
		Action:             "revoke-child",
		Episode:            result.EpisodeID,
		ParentCredentialID: result.ParentCredentialID,
		ChildCredentialID:  result.ChildCredentialID,
		PackageDir:         result.PackageDir,
		PackageScope:       pkgScope,
		ReclaimedGrants:    result.Reclaimed,
		Timestamp:          now,
	})
	if err != nil {
		d.writeInternalError(w, r, err)
		return
	}

	reclaimed := result.Reclaimed
	if reclaimed == nil {
		reclaimed = []store.NarrowReclaimedGrant{}
	}
	writeJSON(w, http.StatusOK, SessionRevokeChildResponse{
		Episode:            result.EpisodeID,
		ParentCredentialID: result.ParentCredentialID,
		ChildCredentialID:  result.ChildCredentialID,
		PackageDir:         result.PackageDir,
		Reclaimed:          reclaimed,
		EventRef:           eventRef.String(),
	})
}

func (d *Daemon) withCredentialsWriter(fn func(*store.Credentials) error) error {
	d.credWriteMu.Lock()
	defer d.credWriteMu.Unlock()
	c, err := store.OpenCredentials(d.credentialsPath)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	return fn(c)
}

func (d *Daemon) recordSessionAuthorityEvent(ctx context.Context, effect string, ev sessionAuthorityEvent) (hashref.HashRef, error) {
	payload, err := json.Marshal(ev)
	if err != nil {
		return hashref.HashRef{}, fmt.Errorf("daemon: encode authority event: %w", err)
	}
	objRef := hashref.SumSHA256(payload)
	ifaceRef := hashref.SumSHA256([]byte(SessionAuthorityEventV1))
	if err := d.store.PutObject(ctx, store.Object{
		Hash:          objRef,
		InterfaceHash: ifaceRef,
		SemanticID:    SessionAuthorityEventV1,
		Provenance:    "daemon:" + ev.Action,
		Payload:       payload,
	}); err != nil {
		return hashref.HashRef{}, fmt.Errorf("daemon: store authority event: %w", err)
	}
	scope := ev.PackageScope
	if scope == "" {
		scope = "episode"
	}
	invID, _, err := d.store.AppendNextEffectIntent(ctx, ev.Episode, store.EffectIntent{
		EpisodeID:   ev.Episode,
		Effect:      effect,
		Scope:       scope,
		Cost:        0,
		RequestRef:  objRef,
		LogicalTime: ev.Timestamp,
	})
	if err != nil {
		return hashref.HashRef{}, fmt.Errorf("daemon: append authority intent: %w", err)
	}
	if _, _, err := d.store.AppendEffectOutcome(ctx, invID, store.EffectOutcome{
		InvocationID: invID,
		Status:       "succeeded",
		RecordRef:    objRef,
		LogicalTime:  ev.Timestamp,
	}); err != nil {
		return hashref.HashRef{}, fmt.Errorf("daemon: append authority outcome: %w", err)
	}
	return objRef, nil
}

func firstRequestedPackageScope(grants []approval.NarrowGrantSpec) string {
	for _, g := range grants {
		if strings.HasPrefix(g.Scope, "package:") {
			return g.Scope
		}
	}
	return ""
}

func writeNarrowError(w http.ResponseWriter, r *http.Request, d *Daemon, err error) {
	switch {
	case errors.Is(err, store.ErrNarrowParentNotFound):
		writeSessionDenial(w, authority.DenialUnknown)
	case errors.Is(err, store.ErrNarrowChildNotFound):
		writeAPIError(w, "NotFound", "child credential not found for this parent", http.StatusNotFound)
	case errors.Is(err, store.ErrNarrowChildAlreadyRevoked):
		writeAPIError(w, "Conflict", "child credential is already revoked", http.StatusConflict)
	case errors.Is(err, approval.ErrNarrowPackageOverlap):
		writeAPIError(w, "PackageOverlap", err.Error(), http.StatusConflict)
	case errors.Is(err, approval.ErrNarrowInsufficientBudget):
		writeAPIError(w, "BudgetExceeded", err.Error(), http.StatusConflict)
	case errors.Is(err, approval.ErrNarrowScopeRefused),
		errors.Is(err, approval.ErrNarrowProfileMismatch):
		writeAPIError(w, "NarrowRefused", err.Error(), http.StatusForbidden)
	case errors.Is(err, approval.ErrNarrowExpiry),
		errors.Is(err, approval.ErrNarrowEmptyGrants),
		errors.Is(err, approval.ErrNarrowDuplicateGrant),
		errors.Is(err, approval.ErrNarrowMultiplePackages):
		writeAPIError(w, "BadRequest", err.Error(), http.StatusBadRequest)
	default:
		if store.IsWriterAlreadyActive(err) {
			writeAPIError(w, "Busy", "credentials store is temporarily busy; retry", http.StatusServiceUnavailable)
			return
		}
		d.writeInternalError(w, r, err)
	}
}
