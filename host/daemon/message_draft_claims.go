package daemon

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

// Row 273 Phase 3 S4a (w-agent-messages-read-and-draft.md §2.6):
// Single-use durable send claims and outcomes for persisted message drafts.
const (
	MessageDraftClaimV1              = "world/message-draft-claim/v1"
	MessageDraftOutcomeV1            = "world/message-draft-outcome/v1"
	MessageDraftClaimHeadPrefix      = "world/message-draft-claim/v1:"
	MessageDraftClaimDeadlineSeconds = int64(120)

	MessageDraftClaimPhase   = "message-draft-claim"
	MessageDraftOutcomePhase = "message-draft-outcome"
)

// MessageDraftClaimHead returns the per-draft claim registry head name (§2.6).
func MessageDraftClaimHead(draftHex string) string {
	return MessageDraftClaimHeadPrefix + draftHex
}

// MessageDraftProofKey returns the operator-proof file stem for a draft action.
func MessageDraftProofKey(draftHex, proofID string) string {
	if proofID != "" {
		return "message-draft-" + draftHex + "-" + proofID
	}
	return "message-draft-" + draftHex
}

// MessageDraftClaim is the world/message-draft-claim/v1 object written by
// zero-expected CAS before any attended send runner executes (§2.6).
type MessageDraftClaim struct {
	Schema    string `json:"schema"`
	DraftRef  string `json:"draft_ref"`
	State     string `json:"state"`
	Operator  string `json:"operator"`
	Nonce     string `json:"nonce"`
	ClaimedAt int64  `json:"claimed_at"`
	Deadline  int64  `json:"deadline"`
}

// MessageDraftOutcome is the world/message-draft-outcome/v1 object appended to
// the same claim head as the claim transitions to sent, uncertain or reconciled.
type MessageDraftOutcome struct {
	Schema       string `json:"schema"`
	DraftRef     string `json:"draft_ref"`
	Previous     string `json:"previous"`
	State        string `json:"state"`
	RC           int    `json:"rc"`
	StdoutSHA256 string `json:"stdout_sha256,omitempty"`
	Reason       string `json:"reason,omitempty"`
	Verdict      string `json:"verdict,omitempty"`
	Operator     string `json:"operator"`
	At           int64  `json:"at"`
}

// MessageDraftClaimRequest is the body of POST /v1/message-drafts/{hex}/claim.
type MessageDraftClaimRequest struct {
	Nonce    string `json:"nonce"`
	Operator string `json:"operator,omitempty"`
}

// MessageDraftClaimResponse is the 201 body of POST /v1/message-drafts/{hex}/claim.
type MessageDraftClaimResponse struct {
	Ref   string            `json:"ref"`
	Claim MessageDraftClaim `json:"claim"`
}

// MessageDraftOutcomeRequest is the body of POST /v1/message-drafts/{hex}/outcome.
type MessageDraftOutcomeRequest struct {
	State        string `json:"state"`
	Nonce        string `json:"nonce,omitempty"`
	RC           int    `json:"rc,omitempty"`
	StdoutSHA256 string `json:"stdout_sha256,omitempty"`
	Reason       string `json:"reason,omitempty"`
	Verdict      string `json:"verdict,omitempty"`
	Operator     string `json:"operator,omitempty"`
}

// MessageDraftOutcomeResponse is the 200 body of POST /v1/message-drafts/{hex}/outcome.
type MessageDraftOutcomeResponse struct {
	Ref     string              `json:"ref"`
	Outcome MessageDraftOutcome `json:"outcome"`
}

// MessageDraftClaimStateFromObject decodes a claim or outcome object stored at
// MessageDraftClaimHead(hex) and returns its ClaimStep state code and name.
func MessageDraftClaimStateFromObject(obj store.Object) (int, string, *MessageDraftClaim, *MessageDraftOutcome, error) {
	switch obj.SemanticID {
	case MessageDraftClaimV1:
		var c MessageDraftClaim
		if err := json.Unmarshal(obj.Payload, &c); err != nil {
			return 0, "", nil, nil, fmt.Errorf("decode message draft claim: %w", err)
		}
		if c.State != "claimed" {
			return 0, "", nil, nil, fmt.Errorf("unexpected claim state %q", c.State)
		}
		return connector.ClaimStateClaimed, "claimed", &c, nil, nil
	case MessageDraftOutcomeV1:
		var o MessageDraftOutcome
		if err := json.Unmarshal(obj.Payload, &o); err != nil {
			return 0, "", nil, nil, fmt.Errorf("decode message draft outcome: %w", err)
		}
		code, ok := claimOutcomeStateCode(o.State)
		if !ok {
			return 0, "", nil, nil, fmt.Errorf("unexpected outcome state %q", o.State)
		}
		return code, o.State, nil, &o, nil
	default:
		return 0, "", nil, nil, fmt.Errorf("unexpected claim head semantic id %q", obj.SemanticID)
	}
}

func claimOutcomeStateCode(state string) (int, bool) {
	switch state {
	case "sent":
		return connector.ClaimStateSent, true
	case "uncertain":
		return connector.ClaimStateUncertain, true
	case "reconciled":
		return connector.ClaimStateReconciled, true
	default:
		return 0, false
	}
}

func isLowerHexLen(s string, want int) bool {
	if len(s) != want {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func refuseDraftOperatorAuth(w http.ResponseWriter, what string) {
	writeAPIError(w, "Forbidden",
		what+"\nwhy: the agent holds an episode session, so a session-gated write is one the agent could make\nnext: run ailang-worldd messages send-draft or reconcile-draft at a terminal",
		http.StatusForbidden)
}

func parseDraftOperatorRequest(w http.ResponseWriter, r *http.Request, maxBytes int64, dst any) (draftHex, proofID string, ok bool) {
	for name := range r.Header {
		if strings.EqualFold(name, "Authorization") {
			refuseDraftOperatorAuth(w, "operator route: session credentials are refused")
			return "", "", false
		}
	}
	draftHex = r.PathValue("hex")
	if !isLowerHexLen(draftHex, 64) {
		writeAPIError(w, "BadRequest", "invalid draft hex digest", http.StatusBadRequest)
		return "", "", false
	}
	proofID = r.Header.Get("X-World-Operator-Proof-ID")
	if proofID != "" && !isLowerHexLen(proofID, 16) {
		writeAPIError(w, "BadRequest", "invalid operator proof id", http.StatusBadRequest)
		return "", "", false
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, maxBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil || dec.Decode(new(any)) != io.EOF {
		writeAPIError(w, "BadRequest", "invalid message draft request body", http.StatusBadRequest)
		return "", "", false
	}
	return draftHex, proofID, true
}

func (d *Daemon) consumeDraftProof(w http.ResponseWriter, r *http.Request, draftHex, proofID, phase string) bool {
	if d.credentialsPath == "" {
		refuseDraftOperatorAuth(w, "operator route: operator proof store is not configured")
		return false
	}
	if err := d.consumeBoundOperatorProof(MessageDraftProofKey(draftHex, proofID), phase, r.Header.Get("X-World-Operator-Proof"), "", d.finishNow); err != nil {
		refuseDraftOperatorAuth(w, "operator route: "+err.Error())
		return false
	}
	return true
}

func defaultOperatorName(s string) string {
	if trimmed := strings.TrimSpace(s); trimmed != "" {
		return trimmed
	}
	return "operator:terminal"
}

// handleMessageDraftClaim serves POST /v1/message-drafts/{hex}/claim (row 273 S4a).
func (d *Daemon) handleMessageDraftClaim(w http.ResponseWriter, r *http.Request) {
	var req MessageDraftClaimRequest
	draftHex, proofID, ok := parseDraftOperatorRequest(w, r, 16<<10, &req)
	if !ok {
		return
	}
	if !isLowerHexLen(req.Nonce, 64) {
		writeAPIError(w, "BadRequest", "claim nonce must be 64 lowercase hex characters", http.StatusBadRequest)
		return
	}

	d.humanMu.Lock()
	defer d.humanMu.Unlock()
	if !d.consumeDraftProof(w, r, draftHex, proofID, MessageDraftClaimPhase) {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), d.commitBudget)
	defer cancel()

	draftRef, err := hashref.Parse("sha256:" + draftHex)
	if err != nil {
		writeAPIError(w, "BadRequest", "invalid draft ref", http.StatusBadRequest)
		return
	}
	draftObj, found, err := d.store.GetObject(ctx, draftRef)
	if err != nil {
		d.writeInternalError(w, r, err)
		return
	}
	if !found || draftObj.SemanticID != MessageDraftV1 {
		writeAPIError(w, "NotFound", "message draft not found", http.StatusNotFound)
		return
	}
	var draft MessageDraft
	if err := json.Unmarshal(draftObj.Payload, &draft); err != nil {
		writeAPIError(w, "BadRequest", "stored message draft is malformed", http.StatusBadRequest)
		return
	}

	now := d.finishNow()
	if draft.ExpiresAt <= now {
		writeAPIError(w, "DraftExpired", fmt.Sprintf("message draft %s expired at %d (now %d)", draftRef, draft.ExpiresAt, now), http.StatusConflict)
		return
	}
	if !connector.ClaimStep(connector.ClaimStateAbsent, connector.ClaimStateClaimed) {
		d.writeInternalError(w, r, fmt.Errorf("claimStep refused absent->claimed"))
		return
	}

	claim := MessageDraftClaim{
		Schema:    MessageDraftClaimV1,
		DraftRef:  draftRef.String(),
		State:     "claimed",
		Operator:  defaultOperatorName(req.Operator),
		Nonce:     req.Nonce,
		ClaimedAt: now,
		Deadline:  now + MessageDraftClaimDeadlineSeconds,
	}
	payload, err := json.Marshal(claim)
	if err != nil {
		d.writeInternalError(w, r, err)
		return
	}
	claimObj := newMessagesStoreObject(MessageDraftClaimV1, payload)
	if err := d.store.PutObject(ctx, claimObj); err != nil {
		d.writeInternalError(w, r, err)
		return
	}

	headName := MessageDraftClaimHead(draftHex)
	// Atomic insert-if-absent via zero-expected CAS (§2.6 step 5, M22).
	if err := d.store.CompareAndSetRegistryHead(ctx, headName, hashref.HashRef{}, claimObj.Hash); err != nil {
		if store.IsRegistryCASConflict(err) {
			writeAPIError(w, "DraftAlreadyClaimed",
				fmt.Sprintf("message draft %s is already claimed (current state: %s)", draftRef, d.currentClaimStateLabel(ctx, headName)),
				http.StatusConflict)
			return
		}
		d.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, MessageDraftClaimResponse{Ref: claimObj.Hash.String(), Claim: claim})
}

func (d *Daemon) currentClaimStateLabel(ctx context.Context, headName string) string {
	ref, ok, err := d.store.GetRegistryHead(ctx, headName)
	if err != nil || !ok {
		return "unknown"
	}
	obj, ok, err := d.store.GetObject(ctx, ref)
	if err != nil || !ok {
		return "unknown"
	}
	_, name, _, _, err := MessageDraftClaimStateFromObject(obj)
	if err != nil {
		return "unknown"
	}
	return name
}

// handleMessageDraftOutcome serves POST /v1/message-drafts/{hex}/outcome (row 273 S4a).
func (d *Daemon) handleMessageDraftOutcome(w http.ResponseWriter, r *http.Request) {
	var req MessageDraftOutcomeRequest
	draftHex, proofID, ok := parseDraftOperatorRequest(w, r, 32<<10, &req)
	if !ok {
		return
	}
	toState, validState := claimOutcomeStateCode(req.State)
	if !validState {
		writeAPIError(w, "BadRequest", "outcome state must be sent, uncertain, or reconciled", http.StatusBadRequest)
		return
	}
	if req.State == "sent" && req.RC != 0 {
		writeAPIError(w, "BadRequest", "sent outcome requires rc == 0", http.StatusBadRequest)
		return
	}
	if req.State == "reconciled" && req.Verdict != "sent" && req.Verdict != "not-sent" {
		writeAPIError(w, "BadRequest", "reconciled outcome requires verdict sent or not-sent", http.StatusBadRequest)
		return
	}

	d.humanMu.Lock()
	defer d.humanMu.Unlock()
	if !d.consumeDraftProof(w, r, draftHex, proofID, MessageDraftOutcomePhase) {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), d.commitBudget)
	defer cancel()

	headName := MessageDraftClaimHead(draftHex)
	curRef, exists, err := d.store.GetRegistryHead(ctx, headName)
	if err != nil {
		d.writeInternalError(w, r, err)
		return
	}

	fromState, fromName := connector.ClaimStateAbsent, "absent"
	var claim *MessageDraftClaim
	if exists {
		curObj, found, err := d.store.GetObject(ctx, curRef)
		if err != nil || !found {
			d.writeInternalError(w, r, fmt.Errorf("read claim head %s: found=%v err=%v", headName, found, err))
			return
		}
		if fromState, fromName, claim, _, err = MessageDraftClaimStateFromObject(curObj); err != nil {
			d.writeInternalError(w, r, err)
			return
		}
	}

	if !connector.ClaimStep(fromState, toState) {
		writeAPIError(w, "InvalidClaimTransition",
			fmt.Sprintf("cannot transition message draft claim from %s to %s", fromName, req.State),
			http.StatusConflict)
		return
	}

	now := d.finishNow()
	nonceMatches := claim != nil && req.Nonce != "" && claim.Nonce != "" &&
		subtle.ConstantTimeCompare([]byte(req.Nonce), []byte(claim.Nonce)) == 1
	pastDeadline := claim != nil && fromState == connector.ClaimStateClaimed && now >= claim.Deadline
	if !connector.ClaimOutcomeAllowed(fromState, toState, nonceMatches, pastDeadline) {
		writeAPIError(w, "Forbidden",
			"claim outcome refused: matching claim nonce is required (nonce-less claimed->uncertain is allowed only once server clock >= claim deadline)",
			http.StatusForbidden)
		return
	}

	outcome := MessageDraftOutcome{
		Schema:       MessageDraftOutcomeV1,
		DraftRef:     "sha256:" + draftHex,
		Previous:     curRef.String(),
		State:        req.State,
		RC:           req.RC,
		StdoutSHA256: req.StdoutSHA256,
		Reason:       req.Reason,
		Verdict:      req.Verdict,
		Operator:     defaultOperatorName(req.Operator),
		At:           now,
	}
	payload, err := json.Marshal(outcome)
	if err != nil {
		d.writeInternalError(w, r, err)
		return
	}
	outObj := newMessagesStoreObject(MessageDraftOutcomeV1, payload)
	if err := d.store.PutObject(ctx, outObj); err != nil {
		d.writeInternalError(w, r, err)
		return
	}
	if err := d.store.CompareAndSetRegistryHead(ctx, headName, curRef, outObj.Hash); err != nil {
		if store.IsRegistryCASConflict(err) {
			writeAPIError(w, "ClaimHeadConflict", "message draft claim head moved concurrently", http.StatusConflict)
			return
		}
		d.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, MessageDraftOutcomeResponse{Ref: outObj.Hash.String(), Outcome: outcome})
}
