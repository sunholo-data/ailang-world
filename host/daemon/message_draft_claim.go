package daemon

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

const (
	messageClaimV1   = "world/message-draft-claim/v1"
	messageOutcomeV1 = "world/message-draft-outcome/v1"
)

type draftOutcomeRequest struct {
	State        string `json:"state"`
	Nonce        string `json:"nonce,omitempty"`
	RC           *int   `json:"rc,omitempty"`
	StdoutSHA256 string `json:"stdout_sha256,omitempty"`
	Reason       string `json:"reason,omitempty"`
}

type draftClaimRecord struct {
	Schema    string `json:"schema"`
	DraftRef  string `json:"draft_ref"`
	Operator  string `json:"operator"`
	Previous  string `json:"previous,omitempty"`
	ClaimedAt int64  `json:"claimed_at,omitempty"`
	Deadline  int64  `json:"deadline,omitempty"`
	At        int64  `json:"at,omitempty"`
	draftOutcomeRequest
}

var draftStateCodes = map[string]int{
	"claimed": connector.DraftClaimed, "sent": connector.DraftSent,
	"uncertain": connector.DraftUncertain, "reconciled": connector.DraftReconciled,
}

// The proof file binds both the target draft and the exact request bytes.
// Serialize only proof consumption. The registry CAS arbitrates competing writes.
func (d *Daemon) draftRequest(w http.ResponseWriter, r *http.Request, phase string, input any) (hashref.HashRef, bool) {
	var zero hashref.HashRef
	for k := range r.Header {
		if strings.EqualFold(k, "Authorization") {
			writeAPIError(w, "Forbidden", "session credentials refused", 403)
			return zero, false
		}
	}
	ref, err := hashref.New(hashref.AlgoSHA256, r.PathValue("hex"))
	if err != nil {
		writeAPIError(w, "BadRequest", "invalid draft reference", 400)
		return zero, false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<10))
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err != nil || dec.Decode(input) != nil || dec.Decode(new(any)) != io.EOF {
		writeAPIError(w, "BadRequest", "invalid draft request", 400)
		return zero, false
	}
	d.humanMu.Lock()
	err = d.consumeBoundOperatorProof("draft-"+ref.Digest(), "draft-"+phase, r.Header.Get("X-World-Operator-Proof"), hashref.SumSHA256(body).String(), d.finishNow)
	d.humanMu.Unlock()
	if err != nil {
		writeAPIError(w, "Forbidden", "draft operator proof required", 403)
		return zero, false
	}
	return ref, true
}

func (d *Daemon) handleMessageDraftClaim(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Nonce string `json:"nonce"`
	}
	ref, ok := d.draftRequest(w, r, "claim", &in)
	if !ok {
		return
	}
	if _, err := hashref.New(hashref.AlgoSHA256, in.Nonce); err != nil {
		writeAPIError(w, "BadRequest", "expected 32-byte lowercase hex nonce", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), d.commitBudget)
	defer cancel()
	obj, found, err := d.store.GetObject(ctx, ref)
	if err != nil {
		d.writeInternalError(w, r, err)
		return
	}
	var draft MessageDraft
	if !found || obj.SemanticID != MessageDraftV1 || obj.Provenance != messagesLedgerProvenance || hashref.SumSHA256(obj.Payload) != ref || json.Unmarshal(obj.Payload, &draft) != nil || draft.Schema != MessageDraftV1 {
		writeAPIError(w, "DraftNotFound", "no such message draft", 404)
		return
	}
	now := d.finishNow()
	if !connector.DraftLive(now, draft.ExpiresAt) {
		writeAPIError(w, "DraftExpired", "draft expired", 410)
		return
	}
	rec := draftClaimRecord{
		Schema: messageClaimV1, DraftRef: ref.String(), Operator: "operator:terminal",
		ClaimedAt: now, Deadline: now + 120,
		draftOutcomeRequest: draftOutcomeRequest{State: "claimed", Nonce: in.Nonce},
	}
	d.commitDraftStep(ctx, w, r, ref, hashref.HashRef{}, connector.DraftAbsent, rec)
}

func (d *Daemon) readDraftStep(ctx context.Context, ref, head hashref.HashRef) (draftClaimRecord, error) {
	obj, ok, err := d.store.GetObject(ctx, head)
	if err != nil {
		return draftClaimRecord{}, err
	}
	var rec draftClaimRecord
	if !ok || hashref.SumSHA256(obj.Payload) != head || json.Unmarshal(obj.Payload, &rec) != nil || rec.DraftRef != ref.String() || rec.Schema != obj.SemanticID ||
		(rec.Schema != messageClaimV1 && rec.Schema != messageOutcomeV1) || (rec.State == "claimed") != (rec.Schema == messageClaimV1) || draftStateCodes[rec.State] == 0 {
		return draftClaimRecord{}, errors.New("invalid draft claim head")
	}
	return rec, nil
}

func (d *Daemon) handleMessageDraftOutcome(w http.ResponseWriter, r *http.Request) {
	var in draftOutcomeRequest
	ref, ok := d.draftRequest(w, r, "outcome", &in)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), d.commitBudget)
	defer cancel()
	head, found, err := d.store.GetRegistryHead(ctx, messageClaimV1+":"+ref.Digest())
	if err != nil {
		d.writeInternalError(w, r, err)
		return
	}
	if !found {
		writeAPIError(w, "DraftNotClaimed", "no draft claim", 409)
		return
	}
	current, err := d.readDraftStep(ctx, ref, head)
	if err != nil {
		d.writeInternalError(w, r, err)
		return
	}
	from, to := draftStateCodes[current.State], draftStateCodes[in.State]
	if !connector.ClaimStep(from, to) {
		writeAPIError(w, "InvalidDraftTransition", current.State, 409)
		return
	}
	now := d.finishNow()
	matches := subtle.ConstantTimeCompare([]byte(in.Nonce), []byte(current.Nonce)) == 1
	if !connector.ClaimProofOK(to, in.Nonce != "", matches, now >= current.Deadline) {
		writeAPIError(w, "Forbidden", "invalid claim nonce", 403)
		return
	}
	_, digestErr := hashref.Parse(in.StdoutSHA256)
	if !connector.OutcomeEvidenceOK(to, in.RC != nil && *in.RC == 0, digestErr == nil, strings.TrimSpace(in.Reason) != "") {
		writeAPIError(w, "BadRequest", "sent requires rc zero and stdout digest, other outcomes require a reason", 400)
		return
	}
	in.Nonce = ""
	rec := draftClaimRecord{Schema: messageOutcomeV1, DraftRef: ref.String(), Operator: "operator:terminal", Previous: head.String(), At: now, draftOutcomeRequest: in}
	d.commitDraftStep(ctx, w, r, ref, head, from, rec)
}

// A claim always expects the empty head. Outcomes expect exactly the record
// whose nonce and transition were checked. Never retry a stale or ambiguous CAS.
func (d *Daemon) commitDraftStep(ctx context.Context, w http.ResponseWriter, r *http.Request, ref, expected hashref.HashRef, from int, rec draftClaimRecord) {
	if !connector.ClaimStep(from, draftStateCodes[rec.State]) {
		writeAPIError(w, "InvalidDraftTransition", "invalid draft transition", 409)
		return
	}
	payload, err := json.Marshal(rec)
	if err != nil {
		d.writeInternalError(w, r, err)
		return
	}
	obj := newMessagesStoreObject(rec.Schema, payload)
	if err := d.store.PutObject(ctx, obj); err != nil {
		d.writeInternalError(w, r, err)
		return
	}
	err = d.store.CompareAndSetRegistryHead(ctx, messageClaimV1+":"+ref.Digest(), expected, obj.Hash)
	var conflict *store.RegistryCASConflict
	if errors.As(err, &conflict) && conflict.HadHead {
		current, readErr := d.readDraftStep(ctx, ref, conflict.Actual)
		if readErr != nil {
			d.writeInternalError(w, r, readErr)
			return
		}
		writeAPIError(w, "DraftAlreadyClaimed", current.State, 409)
		return
	}
	if err != nil {
		d.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, rec)
}
