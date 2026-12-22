package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/sunholo-data/ailang-world/host/canon"
	"github.com/sunholo-data/ailang-world/host/hashref"
)

const (
	JournalIntentV1  = "world/journal-intent/v1"
	JournalOutcomeV1 = "world/journal-outcome/v1"
	EffectIntentV1   = "world/effect-intent/v1"
	EffectOutcomeV1  = "world/effect-outcome/v1"

	// MaxPendingIntentsPage is the kernel-owned upper bound for one pending scan.
	MaxPendingIntentsPage = 1000
)

// JournalIntent is the canonical statement of a planned commit. LogicalTime is
// supplied by the caller; journal payloads never read a wall clock.
type JournalIntent struct {
	InvocationID  string          `json:"invocationId"`
	WorldRef      hashref.HashRef `json:"-"`
	EntryHash     hashref.HashRef `json:"-"`
	ObservedHead  hashref.HashRef `json:"-"`
	PrevEntryHash hashref.HashRef `json:"-"`
	TransitionFn  hashref.HashRef `json:"-"`
	TransitionRef hashref.HashRef `json:"-"`
	Interpreter   hashref.HashRef `json:"-"`
	LogicalTime   int64           `json:"logicalTime"`
}

// JournalOutcome is the canonical statement of a known invocation result.
type JournalOutcome struct {
	InvocationID string          `json:"invocationId"`
	Status       string          `json:"status"`
	ResultRef    hashref.HashRef `json:"-"`
	LogicalTime  int64           `json:"logicalTime"`
}

// EffectIntent is the canonical statement of a decided effect. Every field is
// true before dispatch. LogicalTime is supplied by the caller.
type EffectIntent struct {
	InvocationID string
	EpisodeID    string
	Ordinal      int64
	Effect       string
	Scope        string
	Cost         int64
	RequestRef   hashref.HashRef
	LogicalTime  int64
}

// EffectOutcome is the canonical statement of a recorded effect result.
type EffectOutcome struct {
	InvocationID string
	Status       string
	RecordRef    hashref.HashRef
	LogicalTime  int64
}

// ReceiptState is the frozen receiptState projection.
type ReceiptState string

const (
	ReceiptNotStarted    ReceiptState = "not-started"
	ReceiptIndeterminate ReceiptState = "indeterminate"
	ReceiptResolved      ReceiptState = "resolved"
	// receiptCorrupt names the impossible arm, an outcome with no intent. It is never
	// returned as a state: GetReceipt and GetEffectReceipt surface it as an integrity error.
	receiptCorrupt ReceiptState = "corrupt"
)

// The storejournal laws the store applies. design_docs/sketches/storejournal.ail is the
// authority; these are its store-side mirrors, and TestStoreJournalSketchLaws replays the
// sketch's rows through each (row 275 S1). The broker applies mayReportNotStarted,
// retryAllowed and effectDispatchLawful (host/broker/recover.go).

// writableRefText is LAW 1, the write-validity floor: no ref column is written as "".
// validateRefText checks it before the stricter hashref.Parse.
func writableRefText(s string) bool { return s != "" }

// isIndeterminate is LAW 2a: a durable intent with no durable outcome.
func isIndeterminate(hasIntent, hasOutcome bool) bool { return hasIntent && !hasOutcome }

// journalSeqNext is LAW 4: journal sequence numbers are gapless and start at 1.
func journalSeqNext(prevSeq, seq int64) bool { return seq == prevSeq+1 && seq >= 1 }

// outcomeMatchesIntent is LAW 6, the identity half of outcome binding.
func outcomeMatchesIntent(intentID, outcomeID string) bool { return intentID == outcomeID }

// commitBindingFields is LAW 7's frozen field order (intentBindsCommit): an outcome-free
// Commit may apply only when all eight match the durable intent's planned fields.
var commitBindingFields = [8]string{
	"InvocationID", "WorldRef", "EntryHash", "ObservedHead",
	"PrevEntryHash", "TransitionFn", "TransitionRef", "Interpreter",
}

// unboundCommitField is LAW 7: it returns the index into commitBindingFields of the first
// field whose intent and commit texts differ, or -1 when the intent binds the commit.
func unboundCommitField(intent, commit [8]string) int {
	for i := range intent {
		if intent[i] != commit[i] {
			return i
		}
	}
	return -1
}

// receiptState is the canonical receipt-state projection over the two durable facts.
func receiptState(hasIntent, hasOutcome bool) ReceiptState {
	switch {
	case hasIntent && hasOutcome:
		return ReceiptResolved
	case isIndeterminate(hasIntent, hasOutcome):
		return ReceiptIndeterminate
	case hasOutcome:
		return receiptCorrupt
	default:
		return ReceiptNotStarted
	}
}

// Receipt reports the durable state and, when present, its payload references.
type Receipt struct {
	InvocationID  string
	State         ReceiptState
	IntentSeq     int64
	IntentRef     hashref.HashRef
	OutcomeSeq    int64
	OutcomeRef    hashref.HashRef
	Intent        *JournalIntent
	Outcome       *JournalOutcome
	EffectIntent  *EffectIntent
	EffectOutcome *EffectOutcome
}

// PendingIntent is one intent lacking an outcome. Seq is its keyset cursor.
type PendingIntent struct {
	Seq          int64
	InvocationID string
	ObjectRef    hashref.HashRef
	Intent       JournalIntent
}

// PendingEffectIntent is one effect intent lacking an outcome.
type PendingEffectIntent struct {
	Seq          int64
	InvocationID string
	ObjectRef    hashref.HashRef
	Intent       EffectIntent
}

// OrdinalExhaustedError reports that an episode has used the largest ordinal.
type OrdinalExhaustedError struct {
	EpisodeID string
}

func (e *OrdinalExhaustedError) Error() string {
	return fmt.Sprintf("store: effect ordinal exhausted for episode %q", e.EpisodeID)
}

// DuplicateInvocationError reports reuse of an invocation ID with different
// canonical bytes, or an attempt to append a second outcome.
type DuplicateInvocationError struct {
	ID   string
	Kind string
}

func (e *DuplicateInvocationError) Error() string {
	return fmt.Sprintf("store: duplicate %s for invocation %q", e.Kind, e.ID)
}

func IsDuplicateInvocation(err error) bool {
	var duplicate *DuplicateInvocationError
	return errors.As(err, &duplicate)
}

// InvocationMismatchError reports the first field that differs from the
// durable intent. Want and Got are canonical text.
type InvocationMismatchError struct {
	ID, Field, Want, Got string
}

func (e *InvocationMismatchError) Error() string {
	return fmt.Sprintf("store: invocation %q field %s mismatch: want %q, got %q",
		e.ID, e.Field, e.Want, e.Got)
}

func IsInvocationMismatch(err error) bool {
	var mismatch *InvocationMismatchError
	return errors.As(err, &mismatch)
}

type intentWire struct {
	InvocationID  string `json:"invocationId"`
	WorldRef      string `json:"worldRef"`
	EntryHash     string `json:"entryHash"`
	ObservedHead  string `json:"observedHead"`
	PrevEntryHash string `json:"prevEntryHash"`
	TransitionFn  string `json:"transitionFn"`
	TransitionRef string `json:"transitionRef"`
	Interpreter   string `json:"interpreter"`
	LogicalTime   int64  `json:"logicalTime"`
}

type outcomeWire struct {
	InvocationID string `json:"invocationId"`
	Status       string `json:"status"`
	ResultRef    string `json:"resultRef"`
	LogicalTime  int64  `json:"logicalTime"`
}

type effectIntentWire struct {
	InvocationID string `json:"invocationId"`
	EpisodeID    string `json:"episodeId"`
	Ordinal      int64  `json:"ordinal"`
	Effect       string `json:"effect"`
	Scope        string `json:"scope"`
	Cost         int64  `json:"cost"`
	RequestRef   string `json:"requestRef"`
	LogicalTime  int64  `json:"logicalTime"`
}

type effectOutcomeWire struct {
	InvocationID string `json:"invocationId"`
	Status       string `json:"status"`
	RecordRef    string `json:"recordRef"`
	LogicalTime  int64  `json:"logicalTime"`
}

func canonicalJSON(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return canon.Source(raw)
}

func encodeJournalIntent(v JournalIntent) ([]byte, error) {
	return canonicalJSON(intentWire{
		v.InvocationID, v.WorldRef.String(), v.EntryHash.String(), v.ObservedHead.String(),
		v.PrevEntryHash.String(), v.TransitionFn.String(), v.TransitionRef.String(),
		v.Interpreter.String(), v.LogicalTime,
	})
}

func encodeJournalOutcome(v JournalOutcome) ([]byte, error) {
	return canonicalJSON(outcomeWire{
		v.InvocationID, v.Status, v.ResultRef.String(), v.LogicalTime,
	})
}

func encodeEffectIntent(v EffectIntent) ([]byte, error) {
	return canonicalJSON(effectIntentWire{
		v.InvocationID, v.EpisodeID, v.Ordinal, v.Effect, v.Scope, v.Cost,
		v.RequestRef.String(), v.LogicalTime,
	})
}

func encodeEffectOutcome(v EffectOutcome) ([]byte, error) {
	return canonicalJSON(effectOutcomeWire{
		v.InvocationID, v.Status, v.RecordRef.String(), v.LogicalTime,
	})
}

func decodeJournalIntent(payload []byte) (JournalIntent, error) {
	var w intentWire
	if err := json.Unmarshal(payload, &w); err != nil {
		return JournalIntent{}, err
	}
	parse := func(field, text string) (hashref.HashRef, error) {
		if text == "" && field == "ObservedHead" {
			return hashref.HashRef{}, nil
		}
		ref, err := hashref.Parse(text)
		if err != nil {
			return hashref.HashRef{}, fmt.Errorf("%s: %w", field, err)
		}
		return ref, nil
	}
	world, err := parse("WorldRef", w.WorldRef)
	if err != nil {
		return JournalIntent{}, err
	}
	entry, err := parse("EntryHash", w.EntryHash)
	if err != nil {
		return JournalIntent{}, err
	}
	observed, err := parse("ObservedHead", w.ObservedHead)
	if err != nil {
		return JournalIntent{}, err
	}
	prev, err := parse("PrevEntryHash", w.PrevEntryHash)
	if err != nil {
		return JournalIntent{}, err
	}
	fn, err := parse("TransitionFn", w.TransitionFn)
	if err != nil {
		return JournalIntent{}, err
	}
	transition, err := parse("TransitionRef", w.TransitionRef)
	if err != nil {
		return JournalIntent{}, err
	}
	interpreter, err := parse("Interpreter", w.Interpreter)
	if err != nil {
		return JournalIntent{}, err
	}
	return JournalIntent{w.InvocationID, world, entry, observed, prev, fn, transition, interpreter, w.LogicalTime}, nil
}

func decodeJournalOutcome(payload []byte) (JournalOutcome, error) {
	var w outcomeWire
	if err := json.Unmarshal(payload, &w); err != nil {
		return JournalOutcome{}, err
	}
	ref, err := hashref.Parse(w.ResultRef)
	if err != nil {
		return JournalOutcome{}, fmt.Errorf("ResultRef: %w", err)
	}
	return JournalOutcome{w.InvocationID, w.Status, ref, w.LogicalTime}, nil
}

func decodeEffectIntent(payload []byte) (EffectIntent, error) {
	var w effectIntentWire
	if err := json.Unmarshal(payload, &w); err != nil {
		return EffectIntent{}, err
	}
	ref, err := hashref.Parse(w.RequestRef)
	if err != nil {
		return EffectIntent{}, fmt.Errorf("RequestRef: %w", err)
	}
	return EffectIntent{
		w.InvocationID, w.EpisodeID, w.Ordinal, w.Effect, w.Scope, w.Cost, ref, w.LogicalTime,
	}, nil
}

func decodeEffectOutcome(payload []byte) (EffectOutcome, error) {
	var w effectOutcomeWire
	if err := json.Unmarshal(payload, &w); err != nil {
		return EffectOutcome{}, err
	}
	ref, err := hashref.Parse(w.RecordRef)
	if err != nil {
		return EffectOutcome{}, fmt.Errorf("RecordRef: %w", err)
	}
	return EffectOutcome{w.InvocationID, w.Status, ref, w.LogicalTime}, nil
}

// EffectInvocationID returns the one canonical effect invocation ID form.
func EffectInvocationID(episodeID string, ordinal int64) string {
	return "effect:" + episodeID + ":" + strconv.FormatInt(ordinal, 10)
}

func journalObject(semanticID string, payload []byte) Object {
	return Object{
		Hash: hashref.SumSHA256(payload), InterfaceHash: hashref.SumSHA256([]byte(semanticID)),
		SemanticID: semanticID, Provenance: "store/journal", Payload: payload,
	}
}

func validateIntent(id string, v JournalIntent) error {
	if id == "" {
		return &InvocationMismatchError{ID: id, Field: "InvocationID", Want: "non-empty", Got: id}
	}
	if v.InvocationID != id {
		return &InvocationMismatchError{ID: id, Field: "InvocationID", Want: id, Got: v.InvocationID}
	}
	if strings.HasPrefix(id, "effect:") {
		return &InvocationMismatchError{ID: id, Field: "InvocationID", Want: "non-effect namespace", Got: id}
	}
	refs := []struct {
		field string
		ref   hashref.HashRef
	}{
		{"WorldRef", v.WorldRef}, {"EntryHash", v.EntryHash},
		{"PrevEntryHash", v.PrevEntryHash}, {"TransitionFn", v.TransitionFn},
		{"TransitionRef", v.TransitionRef}, {"Interpreter", v.Interpreter},
	}
	for _, item := range refs {
		if err := validateRef("AppendIntent", item.field, item.ref); err != nil {
			return err
		}
	}
	if !v.ObservedHead.IsZero() {
		if err := validateRef("AppendIntent", "ObservedHead", v.ObservedHead); err != nil {
			return err
		}
	}
	return nil
}

func validateEffectIntent(episodeID string, v EffectIntent) error {
	if episodeID == "" {
		return &InvocationMismatchError{ID: v.InvocationID, Field: "EpisodeID", Want: "non-empty", Got: episodeID}
	}
	if v.InvocationID != "" {
		return &InvocationMismatchError{ID: v.InvocationID, Field: "InvocationID", Want: "store-minted", Got: v.InvocationID}
	}
	if v.EpisodeID != episodeID {
		return &InvocationMismatchError{ID: v.InvocationID, Field: "EpisodeID", Want: episodeID, Got: v.EpisodeID}
	}
	if v.Ordinal != 0 {
		return &InvocationMismatchError{ID: v.InvocationID, Field: "Ordinal", Want: "store-minted", Got: strconv.FormatInt(v.Ordinal, 10)}
	}
	if v.Effect == "" {
		return &InvocationMismatchError{ID: v.InvocationID, Field: "Effect", Want: "non-empty", Got: v.Effect}
	}
	if v.Scope == "" {
		return &InvocationMismatchError{ID: v.InvocationID, Field: "Scope", Want: "non-empty", Got: v.Scope}
	}
	return validateRef("AppendNextEffectIntent", "RequestRef", v.RequestRef)
}

func effectInvocationShape(id string) bool {
	if !strings.HasPrefix(id, "effect:") {
		return false
	}
	remainder := strings.TrimPrefix(id, "effect:")
	lastColon := strings.LastIndexByte(remainder, ':')
	if lastColon < 1 || lastColon == len(remainder)-1 {
		return false
	}
	suffix := remainder[lastColon+1:]
	for i := range suffix {
		if suffix[i] < '0' || suffix[i] > '9' {
			return false
		}
	}
	ordinal, err := strconv.ParseInt(suffix, 10, 64)
	return err == nil && ordinal >= 0 &&
		EffectInvocationID(remainder[:lastColon], ordinal) == id
}

// nextJournalSeqTx assigns max(seq)+1 inside the transaction. This is gapless
// because the ratified cross-process single-writer lock makes the writer unique.
func nextJournalSeqTx(tx *sql.Tx) (int64, error) {
	var prev int64
	if err := tx.QueryRow(`SELECT COALESCE(MAX(seq), 0) FROM journal`).Scan(&prev); err != nil {
		return 0, fmt.Errorf("store: next journal seq: %w", err)
	}
	seq := prev + 1
	if !journalSeqNext(prev, seq) {
		return 0, fmt.Errorf("store: next journal seq: %d after %d breaks the gapless journal law", seq, prev)
	}
	return seq, nil
}

func insertJournalObjectTx(tx *sql.Tx, o Object) error {
	if _, err := tx.Exec(`INSERT OR IGNORE INTO objects
		(hash_ref, interface_hash_ref, semantic_id, provenance, payload)
		VALUES (?, ?, ?, ?, ?)`, o.Hash.String(), o.InterfaceHash.String(),
		o.SemanticID, o.Provenance, o.Payload); err != nil {
		return fmt.Errorf("store: append journal object: %w", err)
	}
	return nil
}

var appendIntentBodyHook = func(context.Context) {}

// AppendIntent durably appends a canonical intent and its index
// atomically. ctx bounds acquisition and every statement up to the
// cancellation cutoff (finishDurable); after it, see UncertainError.
func (s *Store) AppendIntent(ctx context.Context, id string, intent JournalIntent) (_ int64, _ hashref.HashRef, err error) {
	if err := s.checkQuarantine(); err != nil {
		return 0, hashref.HashRef{}, err
	}
	if err := requireDeadline(ctx); err != nil {
		return 0, hashref.HashRef{}, err
	}
	defer func() { err = notCommitted(ctx, "append intent", err) }()
	if err := validateIntent(id, intent); err != nil {
		return 0, hashref.HashRef{}, err
	}
	payload, err := encodeJournalIntent(intent)
	if err != nil {
		return 0, hashref.HashRef{}, fmt.Errorf("store: encode intent: %w", err)
	}
	object := journalObject(JournalIntentV1, payload)
	tx, err := s.beginDurable(ctx, "append intent")
	if err != nil {
		return 0, hashref.HashRef{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var seq int64
	var existingText string
	err = tx.QueryRowContext(ctx, `SELECT seq, object_ref FROM journal
		WHERE invocation_id = ? AND kind = 'intent'`, id).Scan(&seq, &existingText)
	if err == nil {
		if existingText == object.Hash.String() {
			return seq, object.Hash, nil
		}
		return 0, hashref.HashRef{}, &DuplicateInvocationError{ID: id, Kind: "intent"}
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, hashref.HashRef{}, fmt.Errorf("store: find intent %q: %w", id, err)
	}
	seq, err = nextJournalSeqTx(tx)
	if err != nil {
		return 0, hashref.HashRef{}, err
	}
	appendIntentBodyHook(ctx)
	if err := insertJournalObjectTx(tx, object); err != nil {
		return 0, hashref.HashRef{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO journal(seq, kind, invocation_id, object_ref)
		VALUES (?, 'intent', ?, ?)`, seq, id, object.Hash.String()); err != nil {
		return 0, hashref.HashRef{}, fmt.Errorf("store: append intent %q: %w", id, err)
	}
	if err := s.finishDurable(ctx, "append intent", tx); err != nil {
		return 0, hashref.HashRef{}, err
	}
	return seq, object.Hash, nil
}

// AppendNextEffectIntent atomically mints the next durable episode ordinal and
// appends its canonical intent. The ordinal is never read outside this
// transaction.
func (s *Store) AppendNextEffectIntent(ctx context.Context, episodeID string, intent EffectIntent) (id string, ordinal int64, err error) {
	if err := s.checkQuarantine(); err != nil {
		return "", 0, err
	}
	if err := requireDeadline(ctx); err != nil {
		return "", 0, err
	}
	defer func() { err = notCommitted(ctx, "append effect intent", err) }()
	if err := validateEffectIntent(episodeID, intent); err != nil {
		return "", 0, err
	}
	tx, err := s.beginDurable(ctx, "append effect intent")
	if err != nil {
		return "", 0, fmt.Errorf("store: begin append effect intent: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	prefix := "effect:" + episodeID + ":"
	rows, err := tx.QueryContext(ctx, `SELECT invocation_id FROM journal
		WHERE kind = 'intent' AND invocation_id >= ? AND invocation_id < ?`,
		prefix, "effect:"+episodeID+";")
	if err != nil {
		return "", 0, fmt.Errorf("store: scan effect ordinals: %w", err)
	}
	maxOrdinal := int64(-1)
	for rows.Next() {
		var candidate string
		if err := rows.Scan(&candidate); err != nil {
			_ = rows.Close()
			return "", 0, err
		}
		suffix := strings.TrimPrefix(candidate, prefix)
		if suffix == "" {
			continue
		}
		digits := true
		for i := range suffix {
			if suffix[i] < '0' || suffix[i] > '9' {
				digits = false
				break
			}
		}
		if !digits {
			continue
		}
		ordinal, err := strconv.ParseInt(suffix, 10, 64)
		if err == nil && ordinal > maxOrdinal {
			maxOrdinal = ordinal
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return "", 0, err
	}
	if err := rows.Close(); err != nil {
		return "", 0, err
	}
	if maxOrdinal == math.MaxInt64 {
		return "", 0, &OrdinalExhaustedError{EpisodeID: episodeID}
	}
	ordinal = maxOrdinal + 1
	id = EffectInvocationID(episodeID, ordinal)
	intent.InvocationID, intent.EpisodeID, intent.Ordinal = id, episodeID, ordinal
	payload, err := encodeEffectIntent(intent)
	if err != nil {
		return "", 0, fmt.Errorf("store: encode effect intent: %w", err)
	}
	object := journalObject(EffectIntentV1, payload)

	var existingSeq int64
	var existingText string
	err = tx.QueryRowContext(ctx, `SELECT seq, object_ref FROM journal
		WHERE invocation_id = ? AND kind = 'intent'`, id).Scan(&existingSeq, &existingText)
	if err == nil {
		if existingText == object.Hash.String() {
			return id, ordinal, nil
		}
		return "", 0, &DuplicateInvocationError{ID: id, Kind: "intent"}
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", 0, fmt.Errorf("store: find effect intent %q: %w", id, err)
	}
	seq, err := nextJournalSeqTx(tx)
	if err != nil {
		return "", 0, err
	}
	if err := insertJournalObjectTx(tx, object); err != nil {
		return "", 0, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO journal(seq, kind, invocation_id, object_ref)
		VALUES (?, 'intent', ?, ?)`, seq, id, object.Hash.String()); err != nil {
		return "", 0, fmt.Errorf("store: append effect intent %q: %w", id, err)
	}
	if err := s.finishDurable(ctx, "append effect intent", tx); err != nil {
		return "", 0, fmt.Errorf("store: commit effect intent: %w", err)
	}
	return id, ordinal, nil
}

// AppendClaimedEffectIntent atomically consumes approvalRef and appends the
// next effect intent. A failed transaction makes neither the claim, journal
// row, nor content-addressed intent object visible.
func (s *Store) AppendClaimedEffectIntent(ctx context.Context, episodeID string, intent EffectIntent, approvalRef, requestRef hashref.HashRef) (id string, ordinal int64, err error) {
	if err := s.checkQuarantine(); err != nil {
		return "", 0, err
	}
	if err := requireDeadline(ctx); err != nil {
		return "", 0, err
	}
	defer func() { err = notCommitted(ctx, "append claimed effect intent", err) }()
	if err := validateEffectIntent(episodeID, intent); err != nil {
		return "", 0, err
	}
	if err := validateRef("AppendClaimedEffectIntent", "ApprovalRef", approvalRef); err != nil {
		return "", 0, err
	}
	if err := validateRef("AppendClaimedEffectIntent", "RequestRef", requestRef); err != nil {
		return "", 0, err
	}
	if intent.RequestRef != requestRef {
		return "", 0, &InvocationMismatchError{Field: "RequestRef", Want: requestRef.String(), Got: intent.RequestRef.String()}
	}
	tx, err := s.beginDurable(ctx, "append claimed effect intent")
	if err != nil {
		return "", 0, fmt.Errorf("store: begin claimed effect intent: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var consumed int
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM approval_claims WHERE approval_ref = ?)`, approvalRef.String()).Scan(&consumed); err != nil {
		return "", 0, fmt.Errorf("store: inspect approval claim: %w", err)
	}
	if consumed != 0 {
		return "", 0, ErrApprovalAlreadyConsumed
	}

	prefix := "effect:" + episodeID + ":"
	rows, err := tx.QueryContext(ctx, `SELECT invocation_id FROM journal WHERE kind = 'intent' AND invocation_id >= ? AND invocation_id < ?`, prefix, "effect:"+episodeID+";")
	if err != nil {
		return "", 0, fmt.Errorf("store: scan claimed effect ordinals: %w", err)
	}
	maxOrdinal := int64(-1)
	for rows.Next() {
		var candidate string
		if err := rows.Scan(&candidate); err != nil {
			_ = rows.Close()
			return "", 0, err
		}
		suffix := strings.TrimPrefix(candidate, prefix)
		ordinal, parseErr := strconv.ParseInt(suffix, 10, 64)
		if parseErr == nil && EffectInvocationID(episodeID, ordinal) == candidate && ordinal > maxOrdinal {
			maxOrdinal = ordinal
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return "", 0, err
	}
	if err := rows.Close(); err != nil {
		return "", 0, err
	}
	if maxOrdinal == math.MaxInt64 {
		return "", 0, &OrdinalExhaustedError{EpisodeID: episodeID}
	}
	ordinal = maxOrdinal + 1
	id = EffectInvocationID(episodeID, ordinal)
	intent.InvocationID, intent.EpisodeID, intent.Ordinal = id, episodeID, ordinal
	payload, err := encodeEffectIntent(intent)
	if err != nil {
		return "", 0, fmt.Errorf("store: encode claimed effect intent: %w", err)
	}
	object := journalObject(EffectIntentV1, payload)
	seq, err := nextJournalSeqTx(tx)
	if err != nil {
		return "", 0, err
	}
	if err := insertJournalObjectTx(tx, object); err != nil {
		return "", 0, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO journal(seq, kind, invocation_id, object_ref) VALUES (?, 'intent', ?, ?)`, seq, id, object.Hash.String()); err != nil {
		return "", 0, fmt.Errorf("store: append claimed effect intent %q: %w", id, err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO approval_claims(approval_ref, request_ref, invocation_id) VALUES (?, ?, ?)`, approvalRef.String(), requestRef.String(), id); err != nil {
		// The approval_ref PRIMARY KEY is the real single-use enforcement; the
		// SELECT EXISTS above is only a fast path. If they disagree — another
		// transaction claimed this approval between the two statements — the
		// caller must still receive ErrApprovalAlreadyConsumed, because a
		// caller that cannot tell "already spent" from "the store is broken"
		// will retry an IRREVERSIBLE publish.
		//
		// Which of the two it is, is asked of the DATABASE rather than read out
		// of the driver's error text: a message match would silently stop
		// working on a driver upgrade, and would fail OPEN.
		//
		// HONEST LIMIT: this branch is UNREACHABLE while openSQLite pins
		// db.SetMaxOpenConns(1) and Open holds a cross-process writer lock —
		// with one connection, no second transaction can interleave between
		// the SELECT EXISTS above and this INSERT, so the fast path always
		// wins the race and this fallback has no test. It is kept because the
		// alternative to unreachable-and-correct is reachable-and-fail-open:
		// if that connection cap is ever relaxed, the loser of the race would
		// otherwise receive an opaque constraint error and could retry an
		// irreversible publish.
		var claimed int
		if queryErr := tx.QueryRowContext(ctx,
			`SELECT EXISTS(SELECT 1 FROM approval_claims WHERE approval_ref = ?)`,
			approvalRef.String(),
		).Scan(&claimed); queryErr == nil && claimed != 0 {
			return "", 0, ErrApprovalAlreadyConsumed
		}
		return "", 0, fmt.Errorf("store: claim approval %q: %w", approvalRef.String(), err)
	}
	if err := s.finishDurable(ctx, "append claimed effect intent", tx); err != nil {
		return "", 0, fmt.Errorf("store: commit claimed effect intent: %w", err)
	}
	return id, ordinal, nil
}

// AppendOutcome requires a durable intent and atomically appends one outcome.
func (s *Store) AppendOutcome(ctx context.Context, id string, outcome JournalOutcome) (seq int64, ref hashref.HashRef, err error) {
	if err := s.checkQuarantine(); err != nil {
		return 0, hashref.HashRef{}, err
	}
	if err := requireDeadline(ctx); err != nil {
		return 0, hashref.HashRef{}, err
	}
	defer func() { err = notCommitted(ctx, "append outcome", err) }()
	if id == "" || !outcomeMatchesIntent(id, outcome.InvocationID) {
		return 0, hashref.HashRef{}, &InvocationMismatchError{
			ID: id, Field: "InvocationID", Want: id, Got: outcome.InvocationID,
		}
	}
	if err := validateRef("AppendOutcome", "ResultRef", outcome.ResultRef); err != nil {
		return 0, hashref.HashRef{}, err
	}
	payload, err := encodeJournalOutcome(outcome)
	if err != nil {
		return 0, hashref.HashRef{}, err
	}
	object := journalObject(JournalOutcomeV1, payload)
	tx, err := s.beginDurable(ctx, "append outcome")
	if err != nil {
		return 0, hashref.HashRef{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM journal
		WHERE invocation_id = ? AND kind = 'intent')`, id).Scan(&exists); err != nil {
		return 0, hashref.HashRef{}, fmt.Errorf("store: find outcome intent: %w", err)
	}
	if exists == 0 {
		return 0, hashref.HashRef{}, &InvocationMismatchError{
			ID: id, Field: "Intent", Want: "durable", Got: "missing",
		}
	}
	var existing int
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM journal
		WHERE invocation_id = ? AND kind = 'outcome')`, id).Scan(&existing); err != nil {
		return 0, hashref.HashRef{}, err
	}
	if existing != 0 {
		return 0, hashref.HashRef{}, &DuplicateInvocationError{ID: id, Kind: "outcome"}
	}
	seq, err = nextJournalSeqTx(tx)
	if err != nil {
		return 0, hashref.HashRef{}, err
	}
	if err := insertJournalObjectTx(tx, object); err != nil {
		return 0, hashref.HashRef{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO journal(seq, kind, invocation_id, object_ref)
		VALUES (?, 'outcome', ?, ?)`, seq, id, object.Hash.String()); err != nil {
		return 0, hashref.HashRef{}, fmt.Errorf("store: append outcome: %w", err)
	}
	if err := s.finishDurable(ctx, "append outcome", tx); err != nil {
		return 0, hashref.HashRef{}, err
	}
	return seq, object.Hash, nil
}

// AppendEffectOutcome requires a durable effect intent and appends one outcome.
func (s *Store) AppendEffectOutcome(ctx context.Context, id string, outcome EffectOutcome) (seq int64, ref hashref.HashRef, err error) {
	if err := s.checkQuarantine(); err != nil {
		return 0, hashref.HashRef{}, err
	}
	if err := requireDeadline(ctx); err != nil {
		return 0, hashref.HashRef{}, err
	}
	defer func() { err = notCommitted(ctx, "append effect outcome", err) }()
	if !effectInvocationShape(id) || !outcomeMatchesIntent(id, outcome.InvocationID) {
		return 0, hashref.HashRef{}, &InvocationMismatchError{
			ID: id, Field: "InvocationID", Want: id, Got: outcome.InvocationID,
		}
	}
	if outcome.Status != "succeeded" && outcome.Status != "failed" {
		return 0, hashref.HashRef{}, &InvocationMismatchError{
			ID: id, Field: "Status", Want: "succeeded or failed", Got: outcome.Status,
		}
	}
	if err := validateRef("AppendEffectOutcome", "RecordRef", outcome.RecordRef); err != nil {
		return 0, hashref.HashRef{}, err
	}
	payload, err := encodeEffectOutcome(outcome)
	if err != nil {
		return 0, hashref.HashRef{}, fmt.Errorf("store: encode effect outcome: %w", err)
	}
	object := journalObject(EffectOutcomeV1, payload)
	tx, err := s.beginDurable(ctx, "append effect outcome")
	if err != nil {
		return 0, hashref.HashRef{}, fmt.Errorf("store: begin append effect outcome: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var exists int
	if err := tx.QueryRowContext(ctx, effectIntentExistsSQL, id, EffectIntentV1).Scan(&exists); err != nil {
		return 0, hashref.HashRef{}, fmt.Errorf("store: find effect outcome intent: %w", err)
	}
	if exists == 0 {
		return 0, hashref.HashRef{}, &InvocationMismatchError{
			ID: id, Field: "Intent", Want: "durable effect intent", Got: "missing",
		}
	}
	var existing int
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM journal
		WHERE invocation_id = ? AND kind = 'outcome')`, id).Scan(&existing); err != nil {
		return 0, hashref.HashRef{}, err
	}
	if existing != 0 {
		return 0, hashref.HashRef{}, &DuplicateInvocationError{ID: id, Kind: "outcome"}
	}
	seq, err = nextJournalSeqTx(tx)
	if err != nil {
		return 0, hashref.HashRef{}, err
	}
	if err := insertJournalObjectTx(tx, object); err != nil {
		return 0, hashref.HashRef{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO journal(seq, kind, invocation_id, object_ref)
		VALUES (?, 'outcome', ?, ?)`, seq, id, object.Hash.String()); err != nil {
		return 0, hashref.HashRef{}, fmt.Errorf("store: append effect outcome: %w", err)
	}
	if err := s.finishDurable(ctx, "append effect outcome", tx); err != nil {
		return 0, hashref.HashRef{}, fmt.Errorf("store: commit effect outcome: %w", err)
	}
	return seq, object.Hash, nil
}

type journalRow struct {
	seq int64
	ref hashref.HashRef
	obj Object
}

func journalRowFor(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, id, kind string) (journalRow, bool, error) {
	var seq int64
	var refText string
	var ifaceText, semantic, provenance string
	var payload []byte
	err := q.QueryRowContext(ctx, `SELECT j.seq, j.object_ref, o.interface_hash_ref,
		o.semantic_id, o.provenance, o.payload FROM journal j
		JOIN objects o ON o.hash_ref = j.object_ref
		WHERE j.invocation_id = ? AND j.kind = ?`, id, kind).
		Scan(&seq, &refText, &ifaceText, &semantic, &provenance, &payload)
	if errors.Is(err, sql.ErrNoRows) {
		return journalRow{}, false, nil
	}
	if err != nil {
		return journalRow{}, false, fmt.Errorf("store: load journal %s: %w", kind, err)
	}
	ref, err := hashref.Parse(refText)
	if err != nil {
		return journalRow{}, false, err
	}
	iface, err := hashref.Parse(ifaceText)
	if err != nil {
		return journalRow{}, false, err
	}
	return journalRow{seq, ref, Object{ref, iface, semantic, provenance, payload}}, true, nil
}

// GetReceipt mirrors receiptState and never reports not-started with
// an intent. ctx bounds both connection acquisitions and both reads.
func (s *Store) GetReceipt(ctx context.Context, id string) (Receipt, bool, error) {
	if err := s.checkQuarantine(); err != nil {
		return Receipt{}, false, err
	}
	if err := requireDeadline(ctx); err != nil {
		return Receipt{}, false, err
	}
	if strings.HasPrefix(id, "effect:") {
		return Receipt{}, false, &InvocationMismatchError{
			ID: id, Field: "InvocationID", Want: "non-effect namespace", Got: id,
		}
	}
	intentRow, hasIntent, err := journalRowFor(ctx, s.db, id, "intent")
	if err != nil {
		return Receipt{}, false, err
	}
	outcomeRow, hasOutcome, err := journalRowFor(ctx, s.db, id, "outcome")
	if err != nil {
		return Receipt{}, false, err
	}
	state := receiptState(hasIntent, hasOutcome)
	if state == receiptCorrupt {
		return Receipt{}, false, &InvocationMismatchError{ID: id, Field: "Intent", Want: "durable", Got: "missing"}
	}
	if state == ReceiptNotStarted {
		return Receipt{InvocationID: id, State: ReceiptNotStarted}, false, nil
	}
	intent, err := decodeJournalIntent(intentRow.obj.Payload)
	if err != nil {
		return Receipt{}, false, fmt.Errorf("store: decode intent: %w", err)
	}
	receipt := Receipt{InvocationID: id, State: ReceiptIndeterminate, IntentSeq: intentRow.seq,
		IntentRef: intentRow.ref, Intent: &intent}
	if state == ReceiptIndeterminate {
		return receipt, true, nil
	}
	outcome, err := decodeJournalOutcome(outcomeRow.obj.Payload)
	if err != nil {
		return Receipt{}, false, fmt.Errorf("store: decode outcome: %w", err)
	}
	receipt.State, receipt.OutcomeSeq, receipt.OutcomeRef, receipt.Outcome =
		state, outcomeRow.seq, outcomeRow.ref, &outcome
	return receipt, true, nil
}

// GetEffectReceipt mirrors the three-state receipt law for effect payloads.
func (s *Store) GetEffectReceipt(ctx context.Context, id string) (Receipt, bool, error) {
	if err := s.checkQuarantine(); err != nil {
		return Receipt{}, false, err
	}
	if err := requireDeadline(ctx); err != nil {
		return Receipt{}, false, err
	}
	if !effectInvocationShape(id) {
		return Receipt{}, false, &InvocationMismatchError{
			ID: id, Field: "InvocationID", Want: "effect:<episodeID>:<ordinal>", Got: id,
		}
	}
	intentRow, hasIntent, err := journalRowFor(ctx, s.db, id, "intent")
	if err != nil {
		return Receipt{}, false, err
	}
	outcomeRow, hasOutcome, err := journalRowFor(ctx, s.db, id, "outcome")
	if err != nil {
		return Receipt{}, false, err
	}
	state := receiptState(hasIntent, hasOutcome)
	if state == receiptCorrupt {
		return Receipt{}, false, &InvocationMismatchError{
			ID: id, Field: "Intent", Want: "durable", Got: "missing",
		}
	}
	if state == ReceiptNotStarted {
		return Receipt{InvocationID: id, State: ReceiptNotStarted}, false, nil
	}
	if intentRow.obj.SemanticID != EffectIntentV1 {
		return Receipt{}, false, &InvocationMismatchError{
			ID: id, Field: "IntentSemanticID", Want: EffectIntentV1, Got: intentRow.obj.SemanticID,
		}
	}
	intent, err := decodeEffectIntent(intentRow.obj.Payload)
	if err != nil {
		return Receipt{}, false, fmt.Errorf("store: decode effect intent: %w", err)
	}
	receipt := Receipt{
		InvocationID: id, State: ReceiptIndeterminate, IntentSeq: intentRow.seq,
		IntentRef: intentRow.ref, EffectIntent: &intent,
	}
	if state == ReceiptIndeterminate {
		return receipt, true, nil
	}
	if outcomeRow.obj.SemanticID != EffectOutcomeV1 {
		return Receipt{}, false, &InvocationMismatchError{
			ID: id, Field: "OutcomeSemanticID", Want: EffectOutcomeV1, Got: outcomeRow.obj.SemanticID,
		}
	}
	outcome, err := decodeEffectOutcome(outcomeRow.obj.Payload)
	if err != nil {
		return Receipt{}, false, fmt.Errorf("store: decode effect outcome: %w", err)
	}
	receipt.State, receipt.OutcomeSeq, receipt.OutcomeRef, receipt.EffectOutcome =
		state, outcomeRow.seq, outcomeRow.ref, &outcome
	return receipt, true, nil
}

// PendingIntents returns oldest pending intents using seq keyset pagination.
// The optional fromIndex cursor is exclusive; omitting it starts before seq 1.
func (s *Store) PendingIntents(ctx context.Context, limit int, fromIndex ...int64) ([]PendingIntent, error) {
	if err := s.checkQuarantine(); err != nil {
		return nil, err
	}
	if err := requireDeadline(ctx); err != nil {
		return nil, err
	}
	if limit < 1 || limit > MaxPendingIntentsPage {
		return nil, &InvalidLimitError{Op: "PendingIntents", Limit: limit, Max: MaxPendingIntentsPage}
	}
	var after int64
	if len(fromIndex) > 1 {
		return nil, fmt.Errorf("store: PendingIntents: at most one fromIndex cursor")
	}
	if len(fromIndex) == 1 {
		after = fromIndex[0]
	}
	rows, err := s.db.QueryContext(ctx, `SELECT j.seq, j.invocation_id, j.object_ref, o.payload
		FROM journal j JOIN objects o ON o.hash_ref = j.object_ref
		WHERE j.kind = 'intent' AND j.seq > ?
		AND o.semantic_id = 'world/journal-intent/v1'
		AND NOT EXISTS (SELECT 1 FROM journal x WHERE x.invocation_id = j.invocation_id
			AND x.kind = 'outcome')
		ORDER BY j.seq LIMIT ?`, after, limit)
	if err != nil {
		return nil, fmt.Errorf("store: pending intents: %w", err)
	}
	defer rows.Close()
	var pending []PendingIntent
	for rows.Next() {
		var item PendingIntent
		var refText string
		var payload []byte
		if err := rows.Scan(&item.Seq, &item.InvocationID, &refText, &payload); err != nil {
			return nil, err
		}
		item.ObjectRef, err = hashref.Parse(refText)
		if err != nil {
			return nil, err
		}
		item.Intent, err = decodeJournalIntent(payload)
		if err != nil {
			return nil, err
		}
		pending = append(pending, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return pending, nil
}

// PendingEffectIntents returns oldest pending effect intents using keyset
// pagination. The optional cursor is exclusive.
func (s *Store) PendingEffectIntents(ctx context.Context, limit int, fromIndex ...int64) ([]PendingEffectIntent, error) {
	if err := s.checkQuarantine(); err != nil {
		return nil, err
	}
	if err := requireDeadline(ctx); err != nil {
		return nil, err
	}
	if limit < 1 || limit > MaxPendingIntentsPage {
		return nil, &InvalidLimitError{Op: "PendingEffectIntents", Limit: limit, Max: MaxPendingIntentsPage}
	}
	var after int64
	if len(fromIndex) > 1 {
		return nil, fmt.Errorf("store: PendingEffectIntents: at most one fromIndex cursor")
	}
	if len(fromIndex) == 1 {
		after = fromIndex[0]
	}
	rows, err := s.db.QueryContext(ctx, `SELECT j.seq, j.invocation_id, j.object_ref, o.payload
		FROM journal j JOIN objects o ON o.hash_ref = j.object_ref
		WHERE j.kind = 'intent' AND j.seq > ?
		AND o.semantic_id = 'world/effect-intent/v1'
		AND NOT EXISTS (SELECT 1 FROM journal x WHERE x.invocation_id = j.invocation_id
			AND x.kind = 'outcome')
		ORDER BY j.seq LIMIT ?`, after, limit)
	if err != nil {
		return nil, fmt.Errorf("store: pending effect intents: %w", err)
	}
	defer rows.Close()
	var pending []PendingEffectIntent
	for rows.Next() {
		var item PendingEffectIntent
		var refText string
		var payload []byte
		if err := rows.Scan(&item.Seq, &item.InvocationID, &refText, &payload); err != nil {
			return nil, err
		}
		item.ObjectRef, err = hashref.Parse(refText)
		if err != nil {
			return nil, err
		}
		item.Intent, err = decodeEffectIntent(payload)
		if err != nil {
			return nil, err
		}
		pending = append(pending, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return pending, nil
}

// EffectKey groups effect spend by the intent's own Effect and Scope.
type EffectKey struct {
	Effect string
	Scope  string
}

// EpisodeEffectReceipt is one effect intent of an episode, its journal seq,
// and its outcome when one has landed.
type EpisodeEffectReceipt struct {
	Seq     int64
	Intent  EffectIntent
	Outcome *EffectOutcome
}

// Effect-journal queries, named so their plans are pinned by
// TestEffectJournalPlansDriveFromTheJournal.
const (
	effectIntentExistsSQL = `SELECT EXISTS(SELECT 1 FROM journal j
		JOIN objects o ON o.hash_ref = j.object_ref
		WHERE j.invocation_id = ? AND j.kind = 'intent'
			AND +o.semantic_id = ?)`
	effectSpendSQL = `SELECT o.payload
		FROM journal j JOIN objects o ON o.hash_ref = j.object_ref
		WHERE j.kind = 'intent' AND j.invocation_id >= ? AND j.invocation_id < ?
		AND +o.semantic_id = ?`
	episodeEffectReceiptsSQL = `SELECT o.payload, oc.payload
		FROM journal j JOIN objects o ON o.hash_ref = j.object_ref
		LEFT JOIN journal jo ON jo.invocation_id = j.invocation_id AND jo.kind = 'outcome'
		LEFT JOIN objects oc ON oc.hash_ref = jo.object_ref AND oc.semantic_id = ?
		WHERE j.kind = 'intent' AND j.invocation_id >= ? AND j.invocation_id < ?
		AND +o.semantic_id = ? AND instr(substr(j.invocation_id, length(?) + 1), ':') = 0
		ORDER BY j.seq LIMIT ?`
	episodeEffectReceiptsAfterSQL = `SELECT j.seq, o.payload, oc.payload
		FROM journal j JOIN objects o ON o.hash_ref = j.object_ref
		LEFT JOIN journal jo ON jo.invocation_id = j.invocation_id AND jo.kind = 'outcome'
		LEFT JOIN objects oc ON oc.hash_ref = jo.object_ref AND oc.semantic_id = ?
		WHERE j.kind = 'intent' AND j.invocation_id >= ? AND j.invocation_id < ?
		AND +j.seq > ? AND +o.semantic_id = ? AND instr(substr(j.invocation_id, length(?) + 1), ':') = 0
		ORDER BY j.seq LIMIT ?`
)

// The unary + on o.semantic_id in this file's journal joins keeps the planner
// off objects_by_semantic_id, which would drive the join from every effect
// intent in the store (see invocationIntentsSQL). Live store, 185-call episode:
// 2.4 s -> 1 ms per EffectSpend, which runs on every tool call.
//
// EffectSpend sums Cost over every effect intent of episodeID, grouped by the
// intent's own Effect and Scope. It scans only the episode's `effect:<ep>:`
// key range (invocation intents live outside the effect namespace), is
// read-only, and works on a read-only handle. Denied requests append no intent
// (see the broker), so the sum is executed-effect spend.
func (s *Store) EffectSpend(ctx context.Context, episodeID string) (map[EffectKey]int64, error) {
	if err := s.checkQuarantine(); err != nil {
		return nil, err
	}
	if err := requireDeadline(ctx); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, effectSpendSQL,
		"effect:"+episodeID+":", "effect:"+episodeID+";", EffectIntentV1)
	if err != nil {
		return nil, fmt.Errorf("store: effect spend: %w", err)
	}
	defer rows.Close()
	spend := map[EffectKey]int64{}
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		intent, err := decodeEffectIntent(payload)
		if err != nil {
			return nil, err
		}
		spend[EffectKey{intent.Effect, intent.Scope}] += intent.Cost
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return spend, nil
}

// EpisodeEffectReceipts reads one bounded prefix of an episode's effect journal
// in ledger order. A missing outcome remains an unconfirmed debit.
func (s *Store) EpisodeEffectReceipts(ctx context.Context, episodeID string, limit int) ([]Receipt, error) {
	if err := s.checkQuarantine(); err != nil {
		return nil, err
	}
	if err := requireDeadline(ctx); err != nil {
		return nil, err
	}
	if episodeID == "" || limit < 1 || limit > MaxPendingIntentsPage {
		return nil, fmt.Errorf("store: invalid episode effect receipt query")
	}
	prefix := "effect:" + episodeID + ":"
	rows, err := s.db.QueryContext(ctx, episodeEffectReceiptsSQL,
		EffectOutcomeV1, prefix, "effect:"+episodeID+";", EffectIntentV1, prefix, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var receipts []Receipt
	for rows.Next() {
		var intentBytes, outcomeBytes []byte
		if err := rows.Scan(&intentBytes, &outcomeBytes); err != nil {
			return nil, err
		}
		intent, err := decodeEffectIntent(intentBytes)
		if err != nil {
			return nil, err
		}
		if intent.EpisodeID != episodeID {
			continue
		}
		receipt := Receipt{EffectIntent: &intent}
		if outcomeBytes != nil {
			outcome, err := decodeEffectOutcome(outcomeBytes)
			if err != nil || outcome.InvocationID != intent.InvocationID {
				return nil, fmt.Errorf("store: invalid episode effect outcome")
			}
			receipt.EffectOutcome = &outcome
		}
		receipts = append(receipts, receipt)
	}
	return receipts, rows.Err()
}

// EpisodeEffectReceiptsAfter reads up to limit effect receipts of episodeID
// whose journal seq is after afterSeq, ascending by seq.
func (s *Store) EpisodeEffectReceiptsAfter(ctx context.Context, episodeID string, afterSeq int64, limit int) ([]EpisodeEffectReceipt, error) {
	if err := s.checkQuarantine(); err != nil {
		return nil, err
	}
	if err := requireDeadline(ctx); err != nil {
		return nil, err
	}
	if episodeID == "" || limit < 1 || limit > MaxPendingIntentsPage {
		return nil, fmt.Errorf("store: invalid episode effect receipt query")
	}
	prefix := "effect:" + episodeID + ":"
	rows, err := s.db.QueryContext(ctx, episodeEffectReceiptsAfterSQL,
		EffectOutcomeV1, prefix, "effect:"+episodeID+";", afterSeq, EffectIntentV1, prefix, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var receipts []EpisodeEffectReceipt
	for rows.Next() {
		var seq int64
		var intentBytes, outcomeBytes []byte
		if err := rows.Scan(&seq, &intentBytes, &outcomeBytes); err != nil {
			return nil, err
		}
		intent, err := decodeEffectIntent(intentBytes)
		if err != nil {
			return nil, err
		}
		if intent.EpisodeID != episodeID {
			continue
		}
		receipt := EpisodeEffectReceipt{Seq: seq, Intent: intent}
		if outcomeBytes != nil {
			outcome, err := decodeEffectOutcome(outcomeBytes)
			if err != nil || outcome.InvocationID != intent.InvocationID {
				return nil, fmt.Errorf("store: invalid episode effect outcome")
			}
			receipt.Outcome = &outcome
		}
		receipts = append(receipts, receipt)
	}
	return receipts, rows.Err()
}
