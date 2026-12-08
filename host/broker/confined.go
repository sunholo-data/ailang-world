package broker

import (
	"context"
	"fmt"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

// Manifest is one descriptor's authority envelope, copied out of the registry.
type Manifest struct {
	TransitionID string
	Access       Requirement
	Declared     []Requirement
}

// BoundInvoker is the only dispatch surface intended for descriptor-bound
// consumers. It retains a private copy of the declaration set.
type BoundInvoker struct {
	s        *Session
	declared []Requirement
}

// UndeclaredEffectError reports a request outside the complete declared
// effect/scope/cost triples in the manifest.
type UndeclaredEffectError struct {
	Effect string
	Scope  string
	Cost   int64
}

func (e *UndeclaredEffectError) Error() string {
	return fmt.Sprintf("broker: undeclared effect request: effect %q scope %q cost %d", e.Effect, e.Scope, e.Cost)
}

// Bind validates and copies a descriptor authority envelope.
func (s *Session) Bind(m Manifest) (*BoundInvoker, error) {
	m.Declared = append([]Requirement(nil), m.Declared...)
	if err := ValidateManifest(m); err != nil {
		return nil, err
	}
	return &BoundInvoker{s: s, declared: m.Declared}, nil
}

// ValidateManifest applies Bind's envelope checks without a session, so a
// registry can vet a descriptor shape without constructing a raw broker binding.
func ValidateManifest(m Manifest) error {
	if m.Access.Cost < 0 {
		return fmt.Errorf("broker: manifest access cost must be non-negative: %d", m.Access.Cost)
	}
	for i, req := range m.Declared {
		if req.Cost < 0 {
			return fmt.Errorf("broker: manifest declared cost at index %d must be non-negative: %d", i, req.Cost)
		}
		for j := 0; j < i; j++ {
			if m.Declared[j] == req {
				return fmt.Errorf("broker: duplicate declared requirement at indexes %d and %d: effect %q scope %q cost %d", j, i, req.Effect, req.Scope, req.Cost)
			}
		}
	}
	return validateFileSelector(m)
}

type fileSelectorShapeError struct{ error }

func validateFileSelector(m Manifest) error {
	hasSelector := m.Access.Scope == worktreeFileScope
	for _, req := range m.Declared {
		hasSelector = hasSelector || req.Scope == worktreeFileScope
	}
	if !hasSelector {
		return nil
	}
	var effect string
	switch m.TransitionID {
	case "ailang-write", "ailang-edit":
		effect = EffectWorkspaceWrite
	case "ailang-delete":
		effect = EffectWorkspaceDelete
	default:
		return fileSelectorShapeError{fmt.Errorf("broker: file selector is unavailable for transition %q", m.TransitionID)}
	}
	if m.Access != (Requirement{Effect: effect, Scope: worktreeFileScope, Cost: 0}) ||
		len(m.Declared) != 1 || m.Declared[0] != (Requirement{Effect: effect, Scope: worktreeFileScope, Cost: 1}) {
		return fileSelectorShapeError{fmt.Errorf("broker: invalid file selector requirements for transition %q", m.TransitionID)}
	}
	return nil
}

func selectableFileGrant(grant Capability) bool {
	canonicalPackage := IsReservedGrantScope(grant.Scope) && ValidateGrantScope(grant.Effect, grant.Scope) == nil
	return PackageEffectSelectable(grant.Effect, grant.Scope, canonicalPackage)
}

// Declared returns a fresh copy of the bound declaration set.
func (b *BoundInvoker) Declared() []Requirement {
	return append([]Requirement(nil), b.declared...)
}

// Unhandled returns, in declaration order and without duplicates, the declared
// effect names this session has no registered handler for. A caller checks it
// BEFORE requesting any effect, so a descriptor that could only be partly
// honoured runs none of its effects (row 134 R8). A replay session never
// dispatches a handler (V10), so it reports none.
func (b *BoundInvoker) Unhandled() []string {
	if b.s.mode == Replay {
		return nil
	}
	var missing []string
	for _, d := range b.declared {
		if _, ok := b.s.registry[d.Effect]; ok || containsName(missing, d.Effect) {
			continue
		}
		missing = append(missing, d.Effect)
	}
	return missing
}

func containsName(names []string, name string) bool {
	for _, n := range names {
		if n == name {
			return true
		}
	}
	return false
}

// Request refuses undeclared triples before entering the broker pipeline.
func (b *BoundInvoker) Request(
	ctx context.Context,
	req EffectRequest,
	payload []byte,
) ([]byte, hashref.HashRef, error) {
	if err := b.checkDeclared(req); err != nil {
		return nil, hashref.HashRef{}, err
	}
	// S1 sends the original request to the staging guard. Scoped dispatch
	// will resolve the selector together with the S2 physical checks.
	return b.s.invoke(ctx, req, payload)
}

func (b *BoundInvoker) checkDeclared(req EffectRequest) error {
	for _, declared := range b.declared {
		if declared.Effect == req.Effect && declared.Scope == req.Scope && declared.Cost == req.Cost {
			return nil
		}
	}
	return &UndeclaredEffectError{Effect: req.Effect, Scope: req.Scope, Cost: req.Cost}
}

// resolveFileSelector checks the original declaration and resolves scope without
// dispatching. Only live grants can establish the credential's concrete scope.
func (b *BoundInvoker) resolveFileSelector(req EffectRequest) (EffectRequest, error) {
	grants := b.s.CapabilitySnapshot(req.Now).grants
	req, err := b.bindFileSelector(req, grants)
	if err != nil {
		return EffectRequest{}, err
	}
	if _, decision := decideOver(grants, req, Decide); !decision.Allowed {
		return EffectRequest{}, fmt.Errorf("broker: file selector %s", decision.Label)
	}
	return req, nil
}

// requestFileSelector stages live dispatch using a detached scope selection.
// The shared pipeline decides and debits against the current locked ledger.
func (b *BoundInvoker) requestFileSelector(ctx context.Context, req EffectRequest, payload []byte) ([]byte, hashref.HashRef, error) {
	if b.s.mode != Live {
		return nil, hashref.HashRef{}, fmt.Errorf("broker: staged file selector requires a live session")
	}
	req, err := b.bindFileSelector(req, b.s.CapabilitySnapshot(req.Now).grants)
	if err != nil {
		return nil, hashref.HashRef{}, err
	}
	return b.s.invokeResolved(ctx, req, payload)
}

// ReplayFileSelector consumes archived selector evidence on a replay-only ledger.
func (b *BoundInvoker) ReplayFileSelector(ctx context.Context, req EffectRequest, payload []byte,
	readRequest func(context.Context, hashref.HashRef) (store.Object, bool, error),
) ([]byte, hashref.HashRef, error) {
	if b.s.mode != Replay || readRequest == nil {
		return nil, hashref.HashRef{}, fmt.Errorf("broker: file selector replay requires an archive reader and replay session")
	}
	if err := b.checkDeclared(req); err != nil {
		return nil, hashref.HashRef{}, err
	}
	b.s.mu.Lock()
	defer b.s.mu.Unlock()
	_, decision := b.s.decide(req)
	return b.s.invokeReplay(ctx, req, decision, payload, readRequest)
}

func (b *BoundInvoker) bindFileSelector(req EffectRequest, grants []Capability) (EffectRequest, error) {
	if err := b.checkDeclared(req); err != nil {
		return EffectRequest{}, err
	}
	if req.Scope != worktreeFileScope {
		return EffectRequest{}, fmt.Errorf("broker: expected file selector, got scope %q", req.Scope)
	}
	access := req
	access.Cost = 0
	var scope string
	for _, grant := range grants {
		if !decideFileSelector(grant, access).Allowed {
			continue
		}
		if scope != "" && scope != grant.Scope {
			return EffectRequest{}, fmt.Errorf("broker: ambiguous file selector scope")
		}
		scope = grant.Scope
	}
	if scope == "" {
		return EffectRequest{}, fmt.Errorf("broker: no live grant for file selector")
	}
	req.Scope = scope
	return req, nil
}
