package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/coordinator"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

const lookupIndexUnavailableMessage = "semantic-id lookup index is absent or incompatible on this read-only store; open the store writable once (for example start ailang-worldd serve on it) to provision objects_by_semantic_id"

// APIError is the single error envelope shared by every M2.B route and the
// M2.C client. Class names and status codes mirror ApiError/httpStatus in the
// frozen, checked design_docs/sketches/worlddapi.ail exactly.
type APIError struct {
	Error APIErrorDetail `json:"error"`
}

type APIErrorDetail struct {
	Class        string `json:"class"`
	Message      string `json:"message"`
	ObservedHead string `json:"observedHead,omitempty"`
	SelectedHead string `json:"selectedHead,omitempty"`
}

type worldResponse struct {
	Ref       string `json:"ref"`
	Revision  int64  `json:"revision"`
	StateRoot string `json:"stateRoot"`
	LogHead   string `json:"logHead"`
}

type objectResponse struct {
	Hash          string  `json:"hash"`
	InterfaceHash string  `json:"interfaceHash"`
	SemanticID    string  `json:"semanticId"`
	Provenance    string  `json:"provenance"`
	Payload       *[]byte `json:"payload,omitempty"`
}

type logHeaderResponse struct {
	EntryIndex     int64  `json:"entryIndex"`
	SemanticsEpoch int64  `json:"semanticsEpoch"`
	TransitionFn   string `json:"transitionFn"`
	Interpreter    string `json:"interpreter"`
	PrevEntryHash  string `json:"prevEntryHash"`
	WrittenBy      string `json:"writtenBy"`
}

type objectPageResponse struct {
	Items []objectResponse `json:"items"`
}

type logEntryResponse struct {
	Header        logHeaderResponse `json:"header"`
	EntryHash     string            `json:"entryHash"`
	TransitionRef string            `json:"transitionRef"`
}

type logRangeResponse struct {
	Items      []logEntryResponse `json:"items"`
	NextCursor *int64             `json:"next_cursor,omitempty"`
}

type registryResponse struct {
	Name string `json:"name"`
	Head string `json:"head"`
}

type commitRequest struct {
	// InvocationID is optional (row 23 M3): a "rest:" id binds the commit to
	// a durable intent, so GET /v1/receipts/{id} reconciles it exactly.
	InvocationID string          `json:"invocationId,omitempty"`
	ObservedHead string          `json:"observedHead"`
	Objects      []objectRequest `json:"objects"`
	NextWorld    worldRequest    `json:"nextWorld"`
	Entry        logEntryRequest `json:"entry"`
}

type objectRequest struct {
	Hash          string `json:"hash"`
	InterfaceHash string `json:"interfaceHash"`
	SemanticID    string `json:"semanticId"`
	Provenance    string `json:"provenance"`
	Payload       []byte `json:"payload"`
}

type worldRequest struct {
	Ref       string `json:"ref"`
	Revision  int64  `json:"revision"`
	StateRoot string `json:"stateRoot"`
	LogHead   string `json:"logHead"`
}

type logHeaderRequest struct {
	EntryIndex     int64  `json:"entryIndex"`
	SemanticsEpoch int64  `json:"semanticsEpoch"`
	TransitionFn   string `json:"transitionFn"`
	Interpreter    string `json:"interpreter"`
	PrevEntryHash  string `json:"prevEntryHash"`
	WrittenBy      string `json:"writtenBy"`
}

type logEntryRequest struct {
	Header        logHeaderRequest `json:"header"`
	EntryHash     string           `json:"entryHash"`
	TransitionRef string           `json:"transitionRef"`
}

type receiptResponse struct {
	InvocationID string `json:"invocationId"`
	State        string `json:"state"`
	ResultRef    string `json:"resultRef,omitempty"`
}

type commitResponse struct {
	SelectedHead string `json:"selectedHead"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// internalErrorMessage is the ONLY message a 500 ever carries on the wire.
//
// The 500 branches used to echo the raw store error text, and a store error
// interpolates the display DSN path, schema state and driver strings —
// environment detail about the daemon HOST, not about the caller's request.
// Loopback is locality, not authentication: any local process can hold the
// socket, and the workbench item will pipe these bodies into rendered HTML. So
// the wire gets a fixed string and the operator gets the detail on d.errLog.
//
// The 400s are deliberately NOT sanitized: they echo parse failures of the
// CLIENT'S OWN input (hashref text, JSON decode positions) and contain no server
// state. Over-sanitizing a 400 would gut the API's main debugging affordance to
// protect nothing. The 409 conflict body (machine-readable, re-planned from) and
// the 503 timeout body (names only the deadline constant) are likewise untouched.
const internalErrorMessage = "internal store failure"

func writeAPIError(w http.ResponseWriter, class, message string, status int) {
	writeJSON(w, status, APIError{Error: APIErrorDetail{Class: class, Message: message}})
}

// writeInternalError is the single sanitized 500 path: it splits ONE failure
// into TWO writes with different audiences.
//
//   - the RESPONSE gets internalErrorMessage and nothing else;
//   - d.errLog gets one line — the route, then the verbatim error.
//
// One Fprintf per error, never a %+v dump: the operator stream stays greppable
// line-by-line, and a 500 storm cannot bury the log in stack traces. The route
// is r.Method plus r.URL.Path (not RawQuery), so the line names the route and
// carries no client-supplied query text.
//
// Every internal branch goes through here rather than calling writeAPIError with
// a message of its own. That is what makes AC5's snapshot real: its raw
// error-text grep over this file counts exactly 5, and all 5 are on BadRequest
// branches. But the grep is only a snapshot — it cannot see a 500 that stops
// LOGGING while still sanitizing its body. TestInternalErrorsAreSanitized is
// what covers that direction, by asserting the two writes SEPARATELY, so a
// mutation satisfying one still reds the other.
//
// It writes to d.errLog, NEVER to the announce writer: ListenAnnouncePrefix is a
// one-line protocol whose consumers read exactly one line, and iteration 28
// measured extra announce lines deadlocking Run against an io.Pipe.
func (d *Daemon) writeInternalError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errEpisodeFinishing) {
		writeAPIError(w, "EpisodeFinishing", errEpisodeFinishing.Error(), http.StatusServiceUnavailable)
		return
	}
	fmt.Fprintf(d.errLog, "ailang-worldd: internal error: %s %s: %v\n", r.Method, r.URL.Path, err)
	writeAPIError(w, "Internal", internalErrorMessage, http.StatusInternalServerError)
}

// conflictBody is the 409 message naming both heads, so the caller can re-plan against the
// selected one: design_docs/sketches/worlddapi.ail conflictBody, whose rows
// TestWorlddAPISketchLaws replays through it.
func conflictBody(observed, selected hashref.HashRef) string {
	return "conflict: observed " + observed.String() + " selected " + selected.String()
}

func writeConflict(w http.ResponseWriter, conflict *store.ConflictError) {
	writeJSON(w, http.StatusConflict, APIError{Error: APIErrorDetail{
		Class:        "HeadConflict",
		Message:      conflictBody(conflict.ObservedHead, conflict.SelectedHead),
		ObservedHead: conflict.ObservedHead.String(),
		SelectedHead: conflict.SelectedHead.String(),
	}})
}

func parseRef(text, field string) (hashref.HashRef, error) {
	ref, err := hashref.Parse(text)
	if err != nil {
		return hashref.HashRef{}, fmt.Errorf("%s: %w", field, err)
	}
	return ref, nil
}

// parseGenesisRef parses observedHead, and is the reason a genesis commit is
// expressible over REST at all.
//
// EXACTLY ONE field gets this lenience, and the boundary is drawn where the
// KERNEL draws it. store.Commit documents that "a nil selected head (genesis) is
// treated as a match only when c.ObservedHead is also the zero HashRef" — so the
// zero observed head is a value the kernel defines, not a hole in validation.
// Every other ref field stays strict through parseRef;
// TestGenesisRefLenienceIsExactlyOneField pins that blast radius, field by field.
//
// The empty string is NOT a second hash encoding invented at the transport
// boundary — it is the FIRST one, read in reverse. HashRef.String() already
// renders the zero value as "" (host/hashref/hashref.go), so "" is precisely the
// canonical text of the zero ref, and hashref.Parse rejects it only because
// Parse's job is to reject malformed CONTENT ADDRESSES, which the zero value is
// not. Decision 3's "one hash encoding everywhere" is satisfied by round-tripping
// it here rather than violated.
//
// PrevEntryHash deliberately does NOT get this lenience even though it is also
// "absent" at genesis. M1's own genesis convention seeds entry 0's PrevEntryHash
// from the genesis world's LogHead (host/store/store_test.go:103), i.e. always a
// real content address; and store.Commit will WRITE a zero PrevEntryHash that
// store.GetLogEntry then cannot READ BACK ("store: log entry 0 prevEntryHash:
// hashref: empty hashref text"). ARM V1's landed kernel validation now refuses
// that write. This boundary check remains as defense-in-depth and does not widen
// the daemon's carefully bounded genesis exception.
//
// Found by the M2.B sprint-evaluator (round 1, BLOCKING) and independently by the
// controller: before this, POST /v1/commit answered a genesis commit that the
// embedded store ACCEPTS with 400 "observedHead: hashref: empty hashref text", so
// the REST surface could not express a commit its own kernel supports and the
// acceptance check "a genesis+commit episode driven entirely over REST" was
// unreachable. TestRESTGenesisAndCommitAreByteEquivalent is the gate.
func parseGenesisRef(text, field string) (hashref.HashRef, error) {
	if text == "" {
		return hashref.HashRef{}, nil
	}
	return parseRef(text, field)
}

func worldJSON(w store.World) worldResponse {
	return worldResponse{Ref: w.Ref.String(), Revision: w.Revision, StateRoot: w.StateRoot.String(), LogHead: w.LogHead.String()}
}

func logJSON(entry store.LogEntry) logEntryResponse {
	return logEntryResponse{
		Header: logHeaderResponse{
			EntryIndex: entry.Header.EntryIndex, SemanticsEpoch: entry.Header.SemanticsEpoch,
			TransitionFn: entry.Header.TransitionFn.String(), Interpreter: entry.Header.Interpreter.String(),
			PrevEntryHash: entry.Header.PrevEntryHash.String(), WrittenBy: entry.Header.WrittenBy,
		},
		EntryHash: entry.EntryHash.String(), TransitionRef: entry.TransitionRef.String(),
	}
}

// clampLimit mirrors the Z3-proven sketch predicate exactly. In particular,
// non-positive requests DEFAULT to 100; they do not clamp upward to one.
func clampLimit(requested int) int {
	if requested < 1 {
		return 100
	}
	if requested > 500 {
		return 500
	}
	return requested
}

// readCtx derives the context every store read a GET handler performs runs
// under. Two independent bounds, and both matter:
//
//   - THE DEADLINE. d.readDeadline caps the ELAPSED time of the read, which is
//     the wait no http.Server timeout can see: those bound the transport, and
//     the wait this item is about happens below the transport, inside
//     database/sql. Expiry renders as 503 / class Timeout, never as a 500.
//
//   - THE REQUEST. The parent is r.Context(), NOT context.Background(): a
//     client that disconnects releases the store's single connection
//     immediately instead of holding it for the residual deadline.
//     TestDaemonReadDisconnect is the arm that discriminates the two, and it
//     is the reason this parameter is the *http.Request and not a bare ctx.
//
// EVERY caller must `defer cancel()` immediately after calling it — a
// WithTimeout context whose CancelFunc is never called leaks its timer and its
// context subtree once per store-reading request, until the deadline fires.
// That obligation is a gate, not advice: TestReadCtxCancelledAfterHandler
// asserts on every route that the context the getter received is already
// cancelled the moment ServeHTTP returns.
func (d *Daemon) readCtx(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), d.readDeadline)
}

// timedOut classifies a failed store read as a deadline expiry rather than an
// internal failure.
//
// THE CONTEXT IS THE AUTHORITY and it is checked FIRST. The driver's interrupt
// path can surface a cancelled read as a SQLITE_INTERRUPT-shaped error that
// does NOT wrap context.DeadlineExceeded, so an errors.Is-only classifier would
// misfile a real timeout as a 500 — the exact drift MU3 exists to catch.
// errors.Is is kept as the second arm for the case where the context is still
// live but the error itself carries the expiry.
// LIMITATION(w-daemon-late-read-503): this classifier is consulted ONLY on the
// error path — on a successful read err is nil and this function never runs.
// D15 verifies prompt cancellation only for one CPU-bound query using
// modernc.org/sqlite v1.54.0 on darwin/arm64. It does not establish a general
// bound for lock-blocked or other driver waits; therefore this item makes no
// general production bounded-wait claim. The residual is two things, not one:
//
//	 (i) a read that COMPLETES SUCCESSFULLY before the cancellation is
//	     observed answers 200 with the real body even though it overran the
//	     deadline;
//	(ii) a read blocked on a LOCK is bounded by busy_timeout, NOT by the
//	     request deadline (w-daemon-timeout-test-flake D18: under a 300ms
//	     context deadline a lock-blocked read returned after 2.04s, governed
//	     by busy_timeout's ~2s, the deadline exceeded 6.8x while the
//	     busy-retry loop ran — and the error still surfaces as
//	     deadline-exceeded, so the wire class is Timeout while the timing was
//	     governed by a different mechanism entirely). The CONFIGURED ordering
//	     (busy_timeout below the read deadline) is now validated at startup
//	     by checkReadOrdering and pinned by
//	     TestProductionBusyTimeoutConfiguredBelowReadDeadline — configuration
//	     validation, not deadline enforcement. The lock-wait regime still
//	     exists and the deadline still does not govern it: a configured
//	     window below the deadline does not guarantee the read ends before
//	     the deadline, and at production settings (2s against 10s) a
//	     lock-blocked read was measured surfacing as 500 Internal at
//	     ~busy_timeout, not 503 (w-daemon-lock-wait-not-deadline-bound P3).
//	     Tests that shrink d.readDeadline AFTER New bypass the check by
//	     construction.
//
// Enforcing a stronger status contract means a post-read expiry check at all
// seven read sites and a decision that completed work must be discarded; that
// is the successor item named above, not a rider on a test fix. The
// read-deadline tests deliberately use an ALREADY-EXPIRED stimulus
// (expiredReadDeadline) precisely because a near-expiry one races the
// completes-before-cancellation window.
func timedOut(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return true
	}
	return errors.Is(err, context.DeadlineExceeded)
}

// writeReadTimeout renders the read-deadline expiry: HTTP 503 with class Timeout.
//
// 503 and not 504: 504 is a GATEWAY's statement about an upstream server, and
// this daemon is the origin. The standard library answers 503 for exactly this
// shape. The status is mirrored in the frozen, compiler-checked sketch
// (design_docs/sketches/worlddapi.ail, httpStatus: `Timeout(_) => 503`), and
// TestTimeoutStatusMirrorsSketch replays that vector so the two cannot drift.
func writeReadTimeout(w http.ResponseWriter, deadline time.Duration) {
	writeAPIError(w, "Timeout", fmt.Sprintf("read deadline (%s) exceeded", deadline), http.StatusServiceUnavailable)
}

// restInvocationPrefix is the one namespace /v1/commit accepts: it cannot
// collide with the coordinator's "a2a:"/"mcp:" ids or the broker's "effect:" ids.
const restInvocationPrefix = "rest:"

func restInvocationID(id string) bool {
	return strings.HasPrefix(id, restInvocationPrefix) && len(id) > len(restInvocationPrefix)
}

// commitIntent derives the durable intent a "rest:" commit is bound to.
func commitIntent(c store.Commit) store.JournalIntent {
	return store.JournalIntent{
		InvocationID: c.InvocationID, WorldRef: c.NextWorld.Ref, EntryHash: c.Entry.EntryHash,
		ObservedHead: c.ObservedHead, PrevEntryHash: c.Entry.Header.PrevEntryHash,
		TransitionFn: c.Entry.Header.TransitionFn, TransitionRef: c.Entry.TransitionRef,
		Interpreter: c.Entry.Header.Interpreter, LogicalTime: c.Entry.Header.EntryIndex,
	}
}

// writeCommitError maps one failed durable step of POST /v1/commit.
func (d *Daemon) writeCommitError(w http.ResponseWriter, r *http.Request, ctx context.Context, c store.Commit, err error) {
	var (
		conflict  *store.ConflictError
		duplicate *store.DuplicateInvocationError
		mismatch  *store.InvocationMismatchError
	)
	switch {
	case errors.As(err, &conflict):
		writeConflict(w, conflict)
	case errors.As(err, &duplicate), errors.As(err, &mismatch):
		writeAPIError(w, "BadRequest", "invocationId already names a different commit: "+err.Error(), http.StatusBadRequest)
	case store.IsUncertain(err): // before timedOut: an uncertain outcome also carries an ended ctx
		writeCommitUncertain(w, c)
	case timedOut(ctx, err):
		writeCommitTimeout(w, d.commitBudget)
	default:
		d.writeInternalError(w, r, err)
	}
}

// writeCommitTimeout renders a commit whose budget ended BEFORE the
// cancellation cutoff: rolled back, nothing landed, safe to resend (§2.3).
func writeCommitTimeout(w http.ResponseWriter, budget time.Duration) {
	writeAPIError(w, "Timeout", fmt.Sprintf("commit deadline (%s) exceeded before the durable step: not committed; safe to resend", budget), http.StatusServiceUnavailable)
}

// writeCommitUncertain renders a commit whose budget ended AFTER the cutoff
// (store.UncertainError): committed or not, never partial. The only witness
// is the log row at the commit's own index (INV-LOG, store.CommitLanded); the
// selected head is not evidence either way, and no resend is advised until
// the witness has been read.
func writeCommitUncertain(w http.ResponseWriter, c store.Commit) {
	if c.InvocationID != "" {
		writeAPIError(w, "CommitUncertain", fmt.Sprintf("commit outcome unknown: reconcile with GET /v1/receipts/%s before any resend: "+
			"resolved means it landed; not-started or indeterminate means it did not; "+
			"a different head does not mean it failed", c.InvocationID), http.StatusServiceUnavailable)
		return
	}
	writeAPIError(w, "CommitUncertain", fmt.Sprintf("commit outcome unknown: reconcile with GET /v1/log/%d before any resend: "+
		"a row equal to your entry means it landed; absent or different means it did not; "+
		"a different head does not mean it failed", c.Entry.Header.EntryIndex), http.StatusServiceUnavailable)
}

// handleReceipt serves GET /v1/receipts/{id} (row 23 M3): the three-state
// receipt of a "rest:" commit. Other namespaces are refused, so this route
// exposes nothing the coordinator or the broker journals.
func (d *Daemon) handleReceipt(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !restInvocationID(id) {
		writeAPIError(w, "BadRequest", "receipt id must be "+restInvocationPrefix+"<id>", http.StatusBadRequest)
		return
	}
	ctx, cancel := d.readCtx(r)
	defer cancel()
	rc, _, err := d.reads.GetReceipt(ctx, id)
	if err != nil {
		if timedOut(ctx, err) {
			writeReadTimeout(w, d.readDeadline)
			return
		}
		d.writeInternalError(w, r, err)
		return
	}
	body := receiptResponse{InvocationID: id, State: string(rc.State)}
	if rc.Outcome != nil {
		body.ResultRef = rc.Outcome.ResultRef.String()
	}
	writeJSON(w, http.StatusOK, body)
}

// handleWorld serves GET /v1/worlds/{ref} (Decision 3) over store.GetWorld.
//
// It is the first of the four read routes that share one shape, and the shape
// is the point: parse the ref at the boundary (malformed -> 400), ask the store
// (failure -> 500), distinguish absent from malformed (absent -> 404). The two
// failure classes are kept apart deliberately — collapsing them would tell a
// client "you asked wrongly" when the truth is "it is not here yet", which is
// exactly the distinction a re-planning caller needs.
func (d *Daemon) handleWorld(w http.ResponseWriter, r *http.Request) {
	ref, err := parseRef(r.PathValue("ref"), "world ref")
	if err != nil {
		writeAPIError(w, "BadRequest", err.Error(), http.StatusBadRequest)
		return
	}
	ctx, cancel := d.readCtx(r)
	defer cancel()
	world, ok, err := d.reads.GetWorld(ctx, ref)
	if err != nil {
		if timedOut(ctx, err) {
			writeReadTimeout(w, d.readDeadline)
			return
		}
		d.writeInternalError(w, r, err)
		return
	}
	if !ok {
		writeAPIError(w, "NotFound", "world not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, worldJSON(world))
}

// handleObject serves GET /v1/objects/{ref} (Decision 3) over store.GetObject.
//
// The envelope is ALWAYS returned; the payload bytes are returned only for
// ?payload=true. That default is a bounded-response rule, not a preference: an
// object payload has no size bound of its own, so an unconditional payload
// would put an unbounded allocation on every object read and quietly break
// Decision 7. TestReadRoutesAndPayloadGate asserts the default response carries
// no "payload" key at all rather than an empty one, so the gate cannot decay
// into "always present, sometimes empty".
func (d *Daemon) handleObject(w http.ResponseWriter, r *http.Request) {
	ref, err := parseRef(r.PathValue("ref"), "object ref")
	if err != nil {
		writeAPIError(w, "BadRequest", err.Error(), http.StatusBadRequest)
		return
	}
	ctx, cancel := d.readCtx(r)
	defer cancel()
	object, ok, err := d.reads.GetObject(ctx, ref)
	if err != nil {
		if timedOut(ctx, err) {
			writeReadTimeout(w, d.readDeadline)
			return
		}
		d.writeInternalError(w, r, err)
		return
	}
	if !ok {
		writeAPIError(w, "NotFound", "object not found", http.StatusNotFound)
		return
	}
	body := objectResponse{
		Hash: object.Hash.String(), InterfaceHash: object.InterfaceHash.String(),
		SemanticID: object.SemanticID, Provenance: object.Provenance,
	}
	if r.URL.Query().Get("payload") == "true" {
		payload := object.Payload
		body.Payload = &payload
	}
	writeJSON(w, http.StatusOK, body)
}

// handleObjectsBySemanticID serves GET /v1/objects/by-semantic-id/{name...}
// (row 96): the objects whose semanticId equals name, as a keyset page in
// ascending hash order. semanticId is not unique, so the answer is a list, and
// a name no object carries is 200 with an empty list — the same as a log range
// past the end — never 404.
//
// limit goes through clampLimit (default 100, hard cap 500). ?after=<hashref>
// resumes strictly after that hash. Payloads are never included: 500 unbounded payloads in one response would break
// Decision 7, so the walker fetches the one it wants with GET /v1/objects/{ref}.
func (d *Daemon) handleObjectsBySemanticID(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		writeAPIError(w, "BadRequest", "semantic id is empty", http.StatusBadRequest)
		return
	}
	after := ""
	if text := r.URL.Query().Get("after"); text != "" {
		ref, err := parseRef(text, "after")
		if err != nil {
			writeAPIError(w, "BadRequest", err.Error(), http.StatusBadRequest)
			return
		}
		after = ref.String()
	}
	requested := 0
	if text := r.URL.Query().Get("limit"); text != "" {
		parsed, err := strconv.Atoi(text)
		_ = err // keep the parse result bound in the branch mutation
		if err != nil {
			writeAPIError(w, "BadRequest", "limit must be an integer", http.StatusBadRequest)
			return
		}
		requested = parsed
	}
	limit := clampLimit(requested)
	ctx, cancel := d.readCtx(r)
	defer cancel()
	objects, err := d.reads.ObjectsBySemanticID(ctx, name, after, limit)
	if err != nil {
		if timedOut(ctx, err) {
			writeReadTimeout(w, d.readDeadline)
			return
		}
		var indexErr *store.LookupIndexUnavailableError
		_ = indexErr // retain the binding in the mapping-removal mutation
		if errors.As(err, &indexErr) {
			writeAPIError(w, "LookupIndexUnavailable", lookupIndexUnavailableMessage, http.StatusServiceUnavailable)
			return
		}
		d.writeInternalError(w, r, err)
		return
	}
	page := objectPageResponse{Items: make([]objectResponse, 0, len(objects))}
	for _, object := range objects {
		page.Items = append(page.Items, objectResponse{
			Hash: object.Hash.String(), InterfaceHash: object.InterfaceHash.String(),
			SemanticID: object.SemanticID, Provenance: object.Provenance,
		})
	}
	writeJSON(w, http.StatusOK, page)
}

// handleLogEntry serves GET /v1/log/{index} (Decision 3) over store.GetLogEntry.
//
// The index is an integer, not a HashRef, so the 400 arm is a parse failure or
// a negative value rather than a malformed content address.
func (d *Daemon) handleLogEntry(w http.ResponseWriter, r *http.Request) {
	index, err := strconv.ParseInt(r.PathValue("index"), 10, 64)
	if err != nil || index < 0 {
		writeAPIError(w, "BadRequest", "log index must be a non-negative integer", http.StatusBadRequest)
		return
	}
	ctx, cancel := d.readCtx(r)
	defer cancel()
	entry, ok, err := d.reads.GetLogEntry(ctx, index)
	if err != nil {
		if timedOut(ctx, err) {
			writeReadTimeout(w, d.readDeadline)
			return
		}
		d.writeInternalError(w, r, err)
		return
	}
	if !ok {
		writeAPIError(w, "NotFound", "log entry not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, logJSON(entry))
}

// handleLogRange serves GET /v1/log?from=N&limit=M (Decision 3): the surface's
// ONLY deliberate N+1, and GET /v1/log?after_entry=N&limit=M for incremental
// cursor polling over store.LogEntriesAfter.
//
// When after_entry is omitted, it runs the bounded loop over store.GetLogEntry
// unchanged (and omits next_cursor). When after_entry is supplied, it queries
// committed entries with entry_index > after_entry and returns next_cursor
// (the highest returned entry index, or after_entry when no newer entries exist).
func (d *Daemon) handleLogRange(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	hasFrom := q.Has("from")
	hasAfterEntry := q.Has("after_entry")
	if hasFrom && hasAfterEntry {
		writeAPIError(w, "BadRequest", "from and after_entry cannot be combined", http.StatusBadRequest)
		return
	}
	from := int64(0)
	if text := q.Get("from"); text != "" {
		parsed, err := strconv.ParseInt(text, 10, 64)
		if err != nil || parsed < 0 {
			writeAPIError(w, "BadRequest", "from must be a non-negative integer", http.StatusBadRequest)
			return
		}
		from = parsed
	}
	var afterEntry int64
	if hasAfterEntry {
		parsed, err := strconv.ParseInt(q.Get("after_entry"), 10, 64)
		if err != nil || parsed < 0 {
			writeAPIError(w, "BadRequest", "after_entry must be a non-negative integer", http.StatusBadRequest)
			return
		}
		afterEntry = parsed
	}
	requested := 0
	if text := q.Get("limit"); text != "" {
		parsed, err := strconv.Atoi(text)
		_ = err // keep the parse result bound in the branch mutation
		if err != nil {
			writeAPIError(w, "BadRequest", "limit must be an integer", http.StatusBadRequest)
			return
		}
		requested = parsed
	}
	limit := clampLimit(requested)
	// One context for the whole bounded loop: a page that goes slow mid-loop
	// times out AS A WHOLE. Nothing has been written yet (writeJSON runs once
	// at the end), so the error response replaces the page cleanly.
	ctx, cancel := d.readCtx(r)
	defer cancel()
	if hasAfterEntry {
		entries, err := d.reads.LogEntriesAfter(ctx, afterEntry, limit)
		if err != nil {
			if timedOut(ctx, err) {
				writeReadTimeout(w, d.readDeadline)
				return
			}
			d.writeInternalError(w, r, err)
			return
		}
		items := make([]logEntryResponse, 0, len(entries))
		nextCursor := afterEntry
		for _, entry := range entries {
			items = append(items, logJSON(entry))
			if entry.Header.EntryIndex > nextCursor {
				nextCursor = entry.Header.EntryIndex
			}
		}
		writeJSON(w, http.StatusOK, logRangeResponse{
			Items:      items,
			NextCursor: &nextCursor,
		})
		return
	}
	items := make([]logEntryResponse, 0, limit)
	for offset := 0; offset < limit; offset++ {
		entry, ok, err := d.reads.GetLogEntry(ctx, from+int64(offset))
		if err != nil {
			if timedOut(ctx, err) {
				writeReadTimeout(w, d.readDeadline)
				return
			}
			d.writeInternalError(w, r, err)
			return
		}
		if !ok {
			break
		}
		items = append(items, logJSON(entry))
	}
	writeJSON(w, http.StatusOK, logRangeResponse{Items: items})
}

// handleRegistry serves GET /v1/registry/{name...} (Decision 3) over
// store.GetRegistryHead.
//
// The multi-segment wildcard is load-bearing: registry semantic IDs contain
// slashes ("world/epoch-registry/v1"), and a single-segment {name} would make
// the epoch registry — the one registry that exists — unreachable. r.PathValue
// returns the UNESCAPED segment, which is what the store keys on.
func (d *Daemon) handleRegistry(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		writeAPIError(w, "BadRequest", "registry name is empty", http.StatusBadRequest)
		return
	}
	ctx, cancel := d.readCtx(r)
	defer cancel()
	ref, ok, err := d.reads.GetRegistryHead(ctx, name)
	if err != nil {
		if timedOut(ctx, err) {
			writeReadTimeout(w, d.readDeadline)
			return
		}
		d.writeInternalError(w, r, err)
		return
	}
	if !ok {
		writeAPIError(w, "NotFound", "registry head not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, registryResponse{Name: name, Head: ref.String()})
}

// handleCommit serves POST /v1/commit (Decision 3): the surface's only
// mutation, and the only route that reads a request body.
//
// Two bounds and one mapping carry the weight here:
//
//   - The body is wrapped in http.MaxBytesReader at maxCommitBytes BEFORE it is
//     read, so an oversized body is refused rather than buffered (Decision 7).
//     The cap is the Z3-proven withinCommitBytes bound; oversized renders as
//     413 PayloadTooLarge per the sketch's httpStatus.
//   - Unknown fields are rejected (DisallowUnknownFields) and trailing JSON
//     values are rejected, so a client that misspells a field learns it at the
//     boundary instead of silently committing a zero value into the kernel.
//   - store.ConflictError maps to 409 with BOTH heads in machine-readable form
//     (writeConflict), because the store's compare-and-append contract is only
//     usable if a stale caller can re-plan against the selected head. A 409 that
//     carries only prose is a dead end, which is why the test re-plans from the
//     body and commits again rather than asserting on the status code.
//
// The daemon adds NO semantics: every ref is parsed at the boundary and the
// assembled store.Commit is handed to the kernel unchanged.
func (d *Daemon) handleCommit(w http.ResponseWriter, r *http.Request) {
	// Session gate (w-session-authority D6/D7): the middleware guarantees a
	// resolved binding is present for POST /v1/commit. Fail closed if one is
	// absent — i.e. a caller that wired handleCommit directly without the
	// middleware. The binding carries the session's EpisodeID + Caps and is the
	// authorizing session context under which this commit lands.
	//
	// NOTE — deviation from the design's literal D7 pseudo-code, which wrote
	// `broker.NewSession(d.store, binding.EpisodeID, binding.Caps, nil)`. A
	// broker.Session is deliberately NOT constructed here: (1) the broker's
	// structural gate TR.C (invoke_boundary_test.go) forbids Session
	// construction outside host/broker, and host/daemon is not a broker owner;
	// (2) residual R3 defers re-recording this commit through the Session's
	// effect ledger to the row-40 consumer, so a session built here would be a
	// dead no-op. The authority hop is already enforced: the middleware resolved
	// the credential and stored the binding in context (D6); this read pins that
	// boundary, and the store Commit below is unchanged. Self-reported in the
	// M2 executor report.
	if _, ok := authority.FromContext(r.Context()); !ok {
		writeAPIError(w, authority.DenialAbsent.String(), "a session credential is required", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxCommitBytes)
	defer func() { _ = r.Body.Close() }()

	raw, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeAPIError(w, "PayloadTooLarge", fmt.Sprintf("commit body exceeds %d bytes", maxCommitBytes), http.StatusRequestEntityTooLarge)
			return
		}
		writeAPIError(w, "BadRequest", "cannot read commit body: "+err.Error(), http.StatusBadRequest)
		return
	}
	var request commitRequest
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeAPIError(w, "BadRequest", "invalid commit JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeAPIError(w, "BadRequest", "invalid commit JSON: multiple values", http.StatusBadRequest)
		return
	}

	commit, err := decodeCommit(request)
	if err != nil {
		writeAPIError(w, "BadRequest", err.Error(), http.StatusBadRequest)
		return
	}
	if request.InvocationID != "" {
		if !restInvocationID(request.InvocationID) {
			writeAPIError(w, "BadRequest", "invocationId must be "+restInvocationPrefix+"<id>", http.StatusBadRequest)
			return
		}
		commit.InvocationID = request.InvocationID
	}
	ctx, cancel := context.WithTimeout(r.Context(), d.commitBudget)
	defer cancel()
	if commit.InvocationID != "" {
		// Both durable steps share B6. LogicalTime = the entry index, so a
		// resend of the same commit appends identical intent bytes (idempotent).
		if _, _, err := d.commits.AppendIntent(ctx, commit.InvocationID, commitIntent(commit)); err != nil {
			d.writeCommitError(w, r, ctx, commit, err)
			return
		}
	}
	if err := d.commits.Commit(ctx, commit); err != nil {
		d.writeCommitError(w, r, ctx, commit, err)
		return
	}
	writeJSON(w, http.StatusOK, commitResponse{SelectedHead: commit.NextWorld.Ref.String()})
}

// decodeCommit maps the wire request onto store.Commit, parsing EVERY digest
// field from canonical HashRef text so no unvalidated string reaches the kernel.
//
// Field-named errors ("objects[2].interfaceHash: ...") are deliberate: a commit
// carries a dozen refs, and a bare "malformed hashref" would make a 400
// undebuggable. The only fields permitted to be empty are the two the kernel
// itself defines a zero value for — see parseGenesisRef.
func decodeCommit(r commitRequest) (store.Commit, error) {
	observed, err := parseGenesisRef(r.ObservedHead, "observedHead")
	if err != nil {
		return store.Commit{}, err
	}
	nextRef, err := parseRef(r.NextWorld.Ref, "nextWorld.ref")
	if err != nil {
		return store.Commit{}, err
	}
	stateRoot, err := parseRef(r.NextWorld.StateRoot, "nextWorld.stateRoot")
	if err != nil {
		return store.Commit{}, err
	}
	logHead, err := parseRef(r.NextWorld.LogHead, "nextWorld.logHead")
	if err != nil {
		return store.Commit{}, err
	}
	entryHash, err := parseRef(r.Entry.EntryHash, "entry.entryHash")
	if err != nil {
		return store.Commit{}, err
	}
	transitionRef, err := parseRef(r.Entry.TransitionRef, "entry.transitionRef")
	if err != nil {
		return store.Commit{}, err
	}
	transitionFn, err := parseRef(r.Entry.Header.TransitionFn, "entry.header.transitionFn")
	if err != nil {
		return store.Commit{}, err
	}
	interpreter, err := parseRef(r.Entry.Header.Interpreter, "entry.header.interpreter")
	if err != nil {
		return store.Commit{}, err
	}
	prev, err := parseRef(r.Entry.Header.PrevEntryHash, "entry.header.prevEntryHash")
	if err != nil {
		return store.Commit{}, err
	}
	objects := make([]store.Object, len(r.Objects))
	for i, object := range r.Objects {
		if object.SemanticID == coordinator.DecisionPacketV1 { // row 172 D4: REST may not forge the packet label (MD1 target)
			return store.Commit{}, fmt.Errorf("objects[%d].semanticId: %s is minted only by the invocation coordinator", i, coordinator.DecisionPacketV1)
		}
		hash, err := parseRef(object.Hash, fmt.Sprintf("objects[%d].hash", i))
		if err != nil {
			return store.Commit{}, err
		}
		iface, err := parseRef(object.InterfaceHash, fmt.Sprintf("objects[%d].interfaceHash", i))
		if err != nil {
			return store.Commit{}, err
		}
		objects[i] = store.Object{
			Hash: hash, InterfaceHash: iface, SemanticID: object.SemanticID,
			Provenance: object.Provenance, Payload: object.Payload,
		}
	}
	return store.Commit{
		ObservedHead: observed, Objects: objects,
		NextWorld: store.World{Ref: nextRef, Revision: r.NextWorld.Revision, StateRoot: stateRoot, LogHead: logHead},
		Entry: store.LogEntry{
			Header: store.LogHeader{
				EntryIndex: r.Entry.Header.EntryIndex, SemanticsEpoch: r.Entry.Header.SemanticsEpoch,
				TransitionFn: transitionFn, Interpreter: interpreter, PrevEntryHash: prev,
				WrittenBy: r.Entry.Header.WrittenBy,
			},
			EntryHash: entryHash, TransitionRef: transitionRef,
		},
	}, nil
}
