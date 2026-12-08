package broker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

// Mode selects physical dispatch or deterministic record replay.
type Mode uint8

const (
	Live Mode = iota
	Replay
)

// Handler executes an already-authorized effect. It contains no authority
// logic.
type Handler interface {
	Execute(context.Context, EffectRequest, []byte) ([]byte, error)
}

// HandlerFunc adapts a function to Handler.
type HandlerFunc func(context.Context, EffectRequest, []byte) ([]byte, error)

func (f HandlerFunc) Execute(ctx context.Context, req EffectRequest, payload []byte) ([]byte, error) {
	return f(ctx, req, payload)
}

// Registry maps exact effect names to handlers.
type Registry map[string]Handler

type objectStore interface {
	PutObject(context.Context, store.Object) error
	GetObject(context.Context, hashref.HashRef) (store.Object, bool, error)
	AppendNextEffectIntent(context.Context, string, store.EffectIntent) (string, int64, error)
	AppendClaimedEffectIntent(context.Context, string, store.EffectIntent, hashref.HashRef, hashref.HashRef) (string, int64, error)
	AppendEffectOutcome(context.Context, string, store.EffectOutcome) (int64, hashref.HashRef, error)
	// MarkFailureLines (row 255 §3.7) raises the store's schema version
	// before the first effect record that carries a failure line.
	MarkFailureLines(context.Context) error
}

// Session is one serial capability ledger and effect-record stream.
type Session struct {
	mu        sync.Mutex
	store     objectStore
	episodeID string
	grants    []Capability
	registry  Registry
	mode      Mode
	replay    []hashref.HashRef
	next      int
	epoch     int64
}

// CapabilitySnapshot is an immutable copy of a session capability ledger at
// one instant. Now is supplied by the caller; the broker never reads a clock.
type CapabilitySnapshot struct {
	Epoch  int64
	Now    int64
	grants []Capability
}

// NewCapabilitySnapshot captures an immutable capability reading directly
// from a grant set — no session, no ledger, no store. It exists for the
// host-boundary projection (w-a2a-session-projection): the authority binding's
// grant set IS already an immutable per-session snapshot (P2), so the
// capability filter needs a CapabilitySnapshot from grants alone, and TR.C's
// dispatch-binding gate forbids constructing a live *Session outside this
// package. Epoch is 0: a binding has no ledger, and Allows reads only grants
// and Now.
func NewCapabilitySnapshot(grants []Capability, now int64) CapabilitySnapshot {
	return CapabilitySnapshot{Epoch: 0, Now: now, grants: append([]Capability(nil), grants...)}
}

// CapabilitySnapshot returns a detached view of the current ledger.
func (s *Session) CapabilitySnapshot(now int64) CapabilitySnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return CapabilitySnapshot{Epoch: s.epoch, Now: now, grants: append([]Capability(nil), s.grants...)}
}

// Grants returns a fresh copy of the snapshot's grants.
func (c CapabilitySnapshot) Grants() []Capability {
	return append([]Capability(nil), c.grants...)
}

// Len reports the number of grants in the snapshot.
func (c CapabilitySnapshot) Len() int { return len(c.grants) }

func (s *Session) debitGrant(i int, remaining int64) {
	s.grants[i].Budget = remaining
	s.epoch++
}

// NewSession constructs a live session over an injected store handle.
func NewSession(s *store.Store, episodeID string, grants []Capability, registry Registry) *Session {
	return newSession(s, episodeID, grants, registry, Live, nil)
}

// NewReplaySession constructs a replay session consuming recordRefs in order.
func NewReplaySession(
	s *store.Store,
	grants []Capability,
	registry Registry,
	recordRefs []hashref.HashRef,
) *Session {
	return newSession(s, "", grants, registry, Replay, recordRefs)
}

func newSession(
	s objectStore,
	episodeID string,
	grants []Capability,
	registry Registry,
	mode Mode,
	recordRefs []hashref.HashRef,
) *Session {
	return &Session{
		store: s, episodeID: episodeID,
		grants: append([]Capability(nil), grants...), registry: registry,
		mode: mode, replay: append([]hashref.HashRef(nil), recordRefs...),
	}
}

// DenialError is returned only after the denial record has been persisted.
type DenialError struct {
	Decision  Decision
	RecordRef hashref.HashRef
}

func (e *DenialError) Error() string {
	return fmt.Sprintf("broker: effect denied: %s (record %s)", e.Decision.Label, e.RecordRef.String())
}

// EffectFailedError reports a dispatched handler failure after its immutable
// failure record has been persisted. Live errors unwrap the handler's detail;
// replay errors are reconstructed from the record alone and do not. Reason is
// the record's failure line (row 255), live and on replay alike: "" unless
// the handler returned a *HandlerFailure.
type EffectFailedError struct {
	Effect    string
	Scope     string
	RecordRef hashref.HashRef
	Reason    string
	cause     error
}

func (e *EffectFailedError) Error() string {
	return fmt.Sprintf("broker: effect %q failed for scope %q (record %s)", e.Effect, e.Scope, e.RecordRef.String())
}

func (e *EffectFailedError) Unwrap() error {
	return e.cause
}

// ReplayGapError reports a missing or inconsistent next replay record.
type ReplayGapError struct {
	Index int
	Why   string
}

func (e *ReplayGapError) Error() string {
	return fmt.Sprintf("broker: replay gap at record %d: %s", e.Index, e.Why)
}

// Invoke runs the one frozen decision/debit/dispatch/record pipeline.
func (s *Session) Invoke(
	ctx context.Context,
	req EffectRequest,
	payload []byte,
) (result []byte, recordRef hashref.HashRef, err error) {
	return s.invoke(ctx, req, payload)
}

func (s *Session) invoke(
	ctx context.Context,
	req EffectRequest,
	payload []byte,
) (result []byte, recordRef hashref.HashRef, err error) {
	if s.mode != Replay && IsReservedGrantScope(req.Scope) {
		return nil, hashref.HashRef{}, fmt.Errorf("broker: reserved scope %q is disabled for live invocation", req.Scope)
	}
	return s.invokeEffect(ctx, req, payload, "")
}

// invokeResolved is the staged selector entry with an already concrete request.
func (s *Session) invokeResolved(ctx context.Context, req EffectRequest, payload []byte) (result []byte, recordRef hashref.HashRef, err error) {
	return s.invokeEffect(ctx, req, payload, worktreeFileScope)
}

func (s *Session) invokeEffect(ctx context.Context, req EffectRequest, payload []byte, selector string) (result []byte, recordRef hashref.HashRef, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	grantIndex, decision := s.decide(req)
	if s.mode == Replay {
		return s.invokeReplay(ctx, req, decision, nil, nil)
	}
	requestObj := requestObject(req, payload)
	requestRef := requestObj.Hash
	budgetBefore := int64(0)
	if grantIndex >= 0 {
		budgetBefore = s.grants[grantIndex].Budget
	}
	if !decision.Allowed {
		if selector != "" {
			if err := s.store.PutObject(ctx, requestObj); err != nil {
				return nil, hashref.HashRef{}, fmt.Errorf("broker: put effect request: %w", err)
			}
		}
		rec := EffectRecord{
			Effect: req.Effect, Scope: req.Scope, Cost: req.Cost,
			BudgetBefore: budgetBefore, BudgetAfter: budgetBefore,
			Denial: decision.Label, RequestRef: requestRef, Selector: selector,
		}
		ref, putErr := s.putRecord(ctx, rec)
		if putErr != nil {
			return nil, hashref.HashRef{}, putErr
		}
		return nil, ref, &DenialError{Decision: decision, RecordRef: ref}
	}

	if s.episodeID == "" {
		// Keep this broker-boundary guard for an actionable error. The store
		// independently rejects the same input in
		// TestAppendNextEffectIntentValidationAndOrdinalDerivation, while
		// TestAllowedLiveSessionRequiresEpisodeID pins this boundary message.
		return nil, hashref.HashRef{}, errors.New("broker: live allowed effect requires an episode ID")
	}
	handler, ok := s.registry[req.Effect]
	if !ok {
		return nil, hashref.HashRef{}, fmt.Errorf("broker: no handler registered for %q", req.Effect)
	}
	if err := s.store.PutObject(ctx, requestObj); err != nil {
		return nil, hashref.HashRef{}, fmt.Errorf("broker: put effect request: %w", err)
	}
	intent := store.EffectIntent{
		EpisodeID: s.episodeID, Effect: req.Effect, Scope: req.Scope, Cost: req.Cost,
		RequestRef: requestRef, LogicalTime: req.Now,
	}
	var (
		effectID string
		ordinal  int64
	)
	if req.Effect == EffectRegistryPublish {
		// Registry.Publish is the one irreversible effect, so its durable
		// intent is written by the transaction that ALSO consumes the attended
		// approval (SM.B1's AppendClaimedEffectIntent). A separate claim and
		// intent would let a restart or a second session re-dispatch the same
		// approval; here neither the claim, the journal row nor the intent
		// object becomes visible without the other.
		//
		// SM.B2b: the attended stamp is VALIDATED against the landed
		// ApprovalDecisionV1/ApprovalRequestV1 objects first, here rather than
		// in the handler, for one reason — "already consumed" is one of AC9's
		// seven refusal classes and it is decided by the claim transaction on
		// the very next line. Putting the other six on the far side of that
		// transaction would split one refusal set across two layers, and would
		// require handing the handler a store. Both refusal families therefore
		// land BEFORE the handler runs, i.e. before the credential is read and
		// before any request can leave this process.
		validationCtx, cancelValidation := context.WithTimeout(ctx, 3*time.Second)
		approvalRef, approvalErr := validatePublishApproval(validationCtx, s.store, payload, req)
		cancelValidation()
		if approvalErr != nil {
			return nil, hashref.HashRef{}, approvalErr
		}
		effectID, ordinal, err = s.store.AppendClaimedEffectIntent(
			ctx, s.episodeID, intent, approvalRef, requestRef)
	} else {
		effectID, ordinal, err = s.store.AppendNextEffectIntent(ctx, s.episodeID, intent)
	}
	if !effectDispatchLawful(true, err == nil) {
		return nil, hashref.HashRef{}, fmt.Errorf("broker: append effect intent: %w", err)
	}
	s.debitGrant(grantIndex, decision.Remaining)
	var remainder string
	handlerCtx := ctx
	if selector != "" && req.Scope != WorkspaceScope {
		handlerCtx = context.WithValue(ctx, scopedRemainderKey{}, &remainder)
	}
	result, err = handler.Execute(handlerCtx, req, payload)
	if selector != "" && req.Scope == WorkspaceScope && err == nil {
		remainder = selectorTarget(payload)
	}
	// The handler has run. Every write below records an effect that already
	// happened, so it runs on a detached context with its own bound
	// (postDispatchContext): an expired or cancelled caller context can never
	// strand an executed effect without its record and outcome (row 134 §4.3,
	// V48). A failure of these writes is the typed *OutcomeWriteError.
	post, cancelPost := postDispatchContext(ctx)
	defer cancelPost()
	if err != nil {
		// THE ONE NARROW SPECIAL CASE. Only the typed *IndeterminateEffectError
		// suppresses the outcome, and only after the intent is already durable.
		// Any other error — including a subprocess timeout, an overflow or a
		// non-zero exit — keeps the landed resolved-failed behaviour verbatim
		// in the block below. MUT-SM-ALL-ERRORS-PENDING widens this arm and
		// reds the landed handler-failure tests, which is what proves it narrow.
		var indeterminate *IndeterminateEffectError
		if errors.As(err, &indeterminate) {
			indeterminate.InvocationID = effectID
			indeterminate.EpisodeID = s.episodeID
			indeterminate.Ordinal = ordinal
			if indeterminate.Effect == "" {
				indeterminate.Effect = req.Effect
			}
			if indeterminate.Scope == "" {
				indeterminate.Scope = req.Scope
			}
			// No EffectRecord, no outcome. The budget stays debited: an
			// ambiguous dispatch consumed the one attended attempt, and only
			// SM.C's read-only reconciliation may resolve the receipt.
			return nil, hashref.HashRef{}, err
		}
		reason := ""
		var classified *HandlerFailure
		if errors.As(err, &classified) {
			reason = classified.Line()
		}
		// Row 255 §3.7: no record carries a line until the store says so, so a
		// binary that cannot decode the line refuses the store at open. A store
		// that cannot be marked reports a write error; the debit stands.
		if reason != "" {
			if markErr := s.store.MarkFailureLines(post); markErr != nil {
				return nil, hashref.HashRef{}, &OutcomeWriteError{Effect: req.Effect, Scope: req.Scope,
					Err: fmt.Errorf("broker: mark store for failure lines: %w", markErr)}
			}
		}
		rec := EffectRecord{
			Effect: req.Effect, Scope: req.Scope, Cost: req.Cost,
			BudgetBefore: budgetBefore, BudgetAfter: decision.Remaining,
			Allowed: true, Failed: true, RequestRef: requestRef, Failure: reason,
			Selector: selector, ResolvedRemainder: remainder,
		}
		ref, putErr := s.putRecord(post, rec)
		if putErr != nil {
			return nil, hashref.HashRef{}, &OutcomeWriteError{Effect: req.Effect, Scope: req.Scope, Err: putErr}
		}
		if _, _, outcomeErr := s.store.AppendEffectOutcome(post, effectID, store.EffectOutcome{
			InvocationID: effectID, Status: "failed", RecordRef: ref, LogicalTime: req.Now,
		}); outcomeErr != nil {
			return nil, hashref.HashRef{}, &OutcomeWriteError{Effect: req.Effect, Scope: req.Scope, RecordRef: ref,
				Err: fmt.Errorf("broker: append failed effect outcome: %w", outcomeErr)}
		}
		return nil, ref, &EffectFailedError{
			Effect: req.Effect, Scope: req.Scope, RecordRef: ref, Reason: reason, cause: err,
		}
	}
	resultObj := resultObject(result)
	if err := s.store.PutObject(post, resultObj); err != nil {
		return nil, hashref.HashRef{}, &OutcomeWriteError{Effect: req.Effect, Scope: req.Scope,
			Err: fmt.Errorf("broker: put effect result: %w", err)}
	}
	rec := EffectRecord{
		Effect: req.Effect, Scope: req.Scope, Cost: req.Cost,
		BudgetBefore: budgetBefore, BudgetAfter: decision.Remaining, Allowed: true,
		RequestRef: requestRef, ResultRef: resultObj.Hash,
		Selector: selector, ResolvedRemainder: remainder,
	}
	recordRef, err = s.putRecord(post, rec)
	if err != nil {
		return nil, hashref.HashRef{}, &OutcomeWriteError{Effect: req.Effect, Scope: req.Scope, Err: err}
	}
	if _, _, err := s.store.AppendEffectOutcome(post, effectID, store.EffectOutcome{
		InvocationID: effectID, Status: "succeeded", RecordRef: recordRef, LogicalTime: req.Now,
	}); err != nil {
		return nil, hashref.HashRef{}, &OutcomeWriteError{Effect: req.Effect, Scope: req.Scope, RecordRef: recordRef,
			Err: fmt.Errorf("broker: append succeeded effect outcome: %w", err)}
	}
	return result, recordRef, nil
}

// PostDispatchBudget bounds the broker's writes after a handler has run (the
// result object, the effect record and the outcome row). They run detached
// from the caller's cancellation, so a completed effect is always recorded,
// and bounded, so a stuck store cannot hold the session forever.
const PostDispatchBudget = 4 * time.Second

func postDispatchContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), PostDispatchBudget)
}

// OutcomeWriteError reports a handler that was dispatched but whose result,
// record or outcome could not be persisted. The effect ran (its intent is
// durable and its budget debited); only its accounting is incomplete.
// RecordRef is set when the effect record itself landed.
type OutcomeWriteError struct {
	Effect    string
	Scope     string
	RecordRef hashref.HashRef
	Err       error
}

func (e *OutcomeWriteError) Error() string { return e.Err.Error() }
func (e *OutcomeWriteError) Unwrap() error { return e.Err }

func (s *Session) decide(req EffectRequest) (int, Decision) {
	return decideOver(s.grants, req, Decide)
}

func denialRank(label string) int {
	switch label {
	case LabelDeniedEffectName:
		return 0
	case LabelDeniedScope:
		return 1
	case LabelDeniedExpired:
		return 2
	case LabelDeniedBudget:
		return 3
	default:
		return 4
	}
}

func requestHash(req EffectRequest, payload []byte) hashref.HashRef {
	return hashref.SumSHA256(requestBytes(req, payload))
}

func requestBytes(req EffectRequest, payload []byte) []byte {
	text := fmt.Sprintf("%d:%s%d:%s%d:%d:", len(req.Effect), req.Effect, len(req.Scope), req.Scope, req.Cost, req.Now)
	return append([]byte(text), payload...)
}

func requestObject(req EffectRequest, payload []byte) store.Object {
	return brokerObject(EffectRequestV1, requestBytes(req, payload))
}

func (s *Session) putRecord(ctx context.Context, rec EffectRecord) (hashref.HashRef, error) {
	if !RecordConsistent(rec) || !FailureConsistent(rec) {
		return hashref.HashRef{}, errors.New("broker: refuses inconsistent effect record")
	}
	obj := recordObject(rec)
	if err := s.store.PutObject(ctx, obj); err != nil {
		return hashref.HashRef{}, fmt.Errorf("broker: put effect record: %w", err)
	}
	return obj.Hash, nil
}

func (s *Session) invokeReplay(
	ctx context.Context,
	req EffectRequest,
	decision Decision,
	payload []byte,
	readRequest func(context.Context, hashref.HashRef) (store.Object, bool, error),
) ([]byte, hashref.HashRef, error) {
	index := s.next
	if index >= len(s.replay) {
		return nil, hashref.HashRef{}, &ReplayGapError{Index: index, Why: "record stream exhausted"}
	}
	recordRef := s.replay[index]
	obj, ok, err := s.store.GetObject(ctx, recordRef)
	if err != nil {
		return nil, hashref.HashRef{}, &ReplayGapError{Index: index, Why: "read record: " + err.Error()}
	}
	if !ok {
		return nil, hashref.HashRef{}, &ReplayGapError{Index: index, Why: "record object is missing"}
	}
	if obj.SemanticID != EffectRecordV1 {
		return nil, hashref.HashRef{}, &ReplayGapError{Index: index, Why: "object is not an effect record"}
	}
	rec, err := DecodeRecord(obj.Payload)
	if err != nil {
		return nil, hashref.HashRef{}, &ReplayGapError{Index: index, Why: err.Error()}
	}
	if readRequest != nil {
		if obj.Hash != recordRef || hashref.SumSHA256(obj.Payload) != recordRef ||
			obj.InterfaceHash != hashref.SumSHA256([]byte(EffectRecordV1)) || rec.Selector != worktreeFileScope {
			return nil, hashref.HashRef{}, &ReplayGapError{Index: index, Why: "invalid selector effect record"}
		}
		want := requestObject(req, payload)
		original, ok, err := readRequest(ctx, rec.RequestRef)
		if err != nil || !ok {
			return nil, hashref.HashRef{}, &ReplayGapError{Index: index, Why: "original request object unavailable"}
		}
		if original.SemanticID != want.SemanticID || original.InterfaceHash != want.InterfaceHash {
			return nil, hashref.HashRef{}, &ReplayGapError{Index: index, Why: "original request object identity mismatch"}
		}
		if original.Hash != rec.RequestRef || hashref.SumSHA256(original.Payload) != rec.RequestRef ||
			rec.RequestRef != want.Hash || !bytes.Equal(original.Payload, want.Payload) {
			return nil, hashref.HashRef{}, &ReplayGapError{Index: index, Why: "original request ref or bytes mismatch"}
		}
	}
	grantIndex, _ := s.decide(req)
	expectedBudget := int64(0)
	if grantIndex >= 0 {
		expectedBudget = s.grants[grantIndex].Budget
	}
	if rec.Effect != req.Effect || rec.Scope != req.Scope || rec.Cost != req.Cost ||
		rec.BudgetBefore != expectedBudget ||
		rec.Allowed != decision.Allowed ||
		rec.Allowed && (rec.Denial != "" || rec.BudgetAfter != decision.Remaining) ||
		!rec.Allowed && rec.Denial != decision.Label ||
		!RecordConsistent(rec) {
		return nil, hashref.HashRef{}, &ReplayGapError{Index: index, Why: "record does not match request and decision"}
	}
	if decision.Allowed {
		if rec.Failed {
			s.debitGrant(grantIndex, decision.Remaining)
			s.next++
			return nil, recordRef, &EffectFailedError{
				Effect: rec.Effect, Scope: rec.Scope, RecordRef: recordRef, Reason: rec.Failure,
			}
		}
		resultObj, ok, err := s.store.GetObject(ctx, rec.ResultRef)
		if err != nil {
			return nil, hashref.HashRef{}, &ReplayGapError{Index: index, Why: "read result: " + err.Error()}
		}
		if !ok {
			return nil, hashref.HashRef{}, &ReplayGapError{Index: index, Why: "result object is missing"}
		}
		if readRequest != nil && (resultObj.SemanticID != EffectResultV1 || resultObj.InterfaceHash != hashref.SumSHA256([]byte(EffectResultV1)) ||
			resultObj.Hash != rec.ResultRef || hashref.SumSHA256(resultObj.Payload) != rec.ResultRef) {
			return nil, hashref.HashRef{}, &ReplayGapError{Index: index, Why: "invalid selector result object"}
		}
		s.debitGrant(grantIndex, decision.Remaining)
		s.next++
		return append([]byte(nil), resultObj.Payload...), recordRef, nil
	}
	s.next++
	return nil, recordRef, &DenialError{Decision: decision, RecordRef: recordRef}
}
