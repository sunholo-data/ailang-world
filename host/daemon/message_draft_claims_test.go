package daemon

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/sunholo-data/ailang-world/host/hashref"
)

func seedTestMessageDraft(t *testing.T, d *Daemon, episode, inbox, title, body string, createdAt, expiresAt int64) (hashref.HashRef, string) {
	t.Helper()
	draft := MessageDraft{
		Schema:          MessageDraftV1,
		Episode:         episode,
		Connector:       "ailang-messages",
		ConnectorSHA256: strings.Repeat("c", 64),
		Inbox:           inbox,
		From:            "world:" + episode,
		Title:           title,
		Body:            body,
		TitleSHA256:     hashref.SumSHA256([]byte(title)).String(),
		BodySHA256:      hashref.SumSHA256([]byte(body)).String(),
		CreatedAt:       createdAt,
		ExpiresAt:       expiresAt,
	}
	payload := mustMarshal(t, draft)
	obj := newMessagesStoreObject(MessageDraftV1, payload)
	if err := d.store.PutObject(boundedTestContext(t), obj); err != nil {
		t.Fatalf("PutObject draft: %v", err)
	}
	return obj.Hash, obj.Hash.Digest()
}

func writeDraftProofFile(t *testing.T, d *Daemon, draftHex, proofID, phase string, expires int64, mode os.FileMode) string {
	t.Helper()
	proof := strings.Repeat("e", 64)
	if proofID != "" {
		proof = proofID + strings.Repeat("e", 48)
	}
	dir := filepath.Join(filepath.Dir(d.credentialsPath), "operator-proofs")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, MessageDraftProofKey(draftHex, proofID)+".json")
	data := mustMarshal(t, operatorProof{
		SHA256:    hashref.SumSHA256([]byte(proof)).Digest(),
		Phase:     phase,
		ExpiresAt: expires,
	})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	return proof
}

func postDraftClaim(t *testing.T, d *Daemon, draftHex string, body any, proof, proofID, auth string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/message-drafts/"+draftHex+"/claim", bytes.NewReader(mustMarshal(t, body)))
	if proof != "" {
		req.Header.Set("X-World-Operator-Proof", proof)
	}
	if proofID != "" {
		req.Header.Set("X-World-Operator-Proof-ID", proofID)
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	d.Handler().ServeHTTP(w, req)
	return w
}

func postDraftOutcome(t *testing.T, d *Daemon, draftHex string, body any, proof, proofID, auth string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/message-drafts/"+draftHex+"/outcome", bytes.NewReader(mustMarshal(t, body)))
	if proof != "" {
		req.Header.Set("X-World-Operator-Proof", proof)
	}
	if proofID != "" {
		req.Header.Set("X-World-Operator-Proof-ID", proofID)
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	d.Handler().ServeHTTP(w, req)
	return w
}

// TestMessageDraftClaimInsertIfAbsent proves zero-expected CAS on
// world/message-draft-claim/v1:<hex> (S4a, M22): first claim returns 201 echoing
// the caller's nonce and deadline=claimed_at+120; second sequential and
// concurrent claims return 409 DraftAlreadyClaimed without overwriting the head.
func TestMessageDraftClaimInsertIfAbsent(t *testing.T) {
	d := newHandlerDaemon(t)
	now := int64(1798200000)
	d.finishNow = func() int64 { return now }

	draftRef, draftHex := seedTestMessageDraft(t, d, "ep-claim-1", "mission-world", "Hi", "Body", now-10, now+3600)
	nonce1 := strings.Repeat("1", 64)
	proof1 := writeDraftProofFile(t, d, draftHex, "", MessageDraftClaimPhase, now+120, 0o600)

	w := postDraftClaim(t, d, draftHex, MessageDraftClaimRequest{Nonce: nonce1}, proof1, "", "")
	if w.Code != http.StatusCreated {
		t.Fatalf("first claim = %d %s, want 201", w.Code, w.Body.String())
	}
	var resp MessageDraftClaimResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode claim response: %v", err)
	}
	if resp.Claim.DraftRef != draftRef.String() || resp.Claim.State != "claimed" ||
		resp.Claim.Nonce != nonce1 || resp.Claim.ClaimedAt != now ||
		resp.Claim.Deadline != now+MessageDraftClaimDeadlineSeconds {
		t.Fatalf("unexpected claim response: %+v", resp)
	}

	// Second claim with fresh proof and different nonce MUST return 409 DraftAlreadyClaimed.
	nonce2 := strings.Repeat("2", 64)
	proof2 := writeDraftProofFile(t, d, draftHex, "", MessageDraftClaimPhase, now+120, 0o600)
	w2 := postDraftClaim(t, d, draftHex, MessageDraftClaimRequest{Nonce: nonce2}, proof2, "", "")
	if w2.Code != http.StatusConflict {
		t.Fatalf("second claim = %d %s, want 409", w2.Code, w2.Body.String())
	}
	var apiErr APIError
	if err := json.Unmarshal(w2.Body.Bytes(), &apiErr); err != nil {
		t.Fatalf("decode conflict: %v", err)
	}
	if apiErr.Error.Class != "DraftAlreadyClaimed" || !strings.Contains(apiErr.Error.Message, "claimed") {
		t.Fatalf("conflict = %+v, want DraftAlreadyClaimed naming current state", apiErr)
	}

	// Verify the stored head is still the first claim (not overwritten).
	headRef, ok, err := d.store.GetRegistryHead(boundedTestContext(t), MessageDraftClaimHead(draftHex))
	if err != nil || !ok || headRef.String() != resp.Ref {
		t.Fatalf("claim head = (%s, %v, %v), want %s", headRef, ok, err, resp.Ref)
	}

	// Concurrent claims on a second draft with distinct proof IDs: exactly 1 succeeds (201)
	// and all others get 409 DraftAlreadyClaimed.
	_, draftHex2 := seedTestMessageDraft(t, d, "ep-claim-race", "mission-world", "Race", "Body", now-10, now+3600)
	const workers = 6
	var winners, conflicts atomic.Int32
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			idHex := strings.Repeat(string(rune('a'+idx)), 16)
			nonce := strings.Repeat(string(rune('a'+idx)), 64)
			p := writeDraftProofFile(t, d, draftHex2, idHex, MessageDraftClaimPhase, now+120, 0o600)
			<-start
			rec := postDraftClaim(t, d, draftHex2, MessageDraftClaimRequest{Nonce: nonce}, p, idHex, "")
			switch rec.Code {
			case http.StatusCreated:
				winners.Add(1)
			case http.StatusConflict:
				conflicts.Add(1)
			default:
				t.Errorf("worker %d: unexpected status %d %s", idx, rec.Code, rec.Body.String())
			}
		}(i)
	}
	close(start)
	wg.Wait()
	if winners.Load() != 1 || conflicts.Load() != workers-1 {
		t.Fatalf("concurrent claims: winners=%d conflicts=%d, want 1 and %d", winners.Load(), conflicts.Load(), workers-1)
	}
}

// TestMessageDraftClaimRequiresOperatorProof proves S4a / M28: missing, wrong,
// expired, wrong-phase, symlink, world-readable proofs and any Authorization
// session header are refused 403 without writing any claim head.
func TestMessageDraftClaimRequiresOperatorProof(t *testing.T) {
	d := newHandlerDaemon(t)
	now := int64(1798201000)
	d.finishNow = func() int64 { return now }

	token := mintSessionGrants(t, d, "ep-claim-auth", "Mcp.Call")
	_, draftHex := seedTestMessageDraft(t, d, "ep-claim-auth", "mission-world", "Hi", "Body", now-10, now+3600)
	nonce := strings.Repeat("3", 64)
	proofPath := filepath.Join(filepath.Dir(d.credentialsPath), "operator-proofs", MessageDraftProofKey(draftHex, "")+".json")

	cases := []string{"session", "missing", "wrong", "expired", "future", "world-readable", "symlink", "wrong-phase"}
	for _, tc := range cases {
		t.Run(tc, func(t *testing.T) {
			_ = os.Remove(proofPath)
			_ = os.Remove(proofPath + ".target")
			proof, auth := "", ""
			switch tc {
			case "session":
				proof = writeDraftProofFile(t, d, draftHex, "", MessageDraftClaimPhase, now+100, 0o600)
				auth = "Bearer " + token
			case "missing":
				// no proof written
			case "wrong":
				writeDraftProofFile(t, d, draftHex, "", MessageDraftClaimPhase, now+100, 0o600)
				proof = strings.Repeat("f", 64)
			case "expired":
				proof = writeDraftProofFile(t, d, draftHex, "", MessageDraftClaimPhase, now-1, 0o600)
			case "future":
				proof = writeDraftProofFile(t, d, draftHex, "", MessageDraftClaimPhase, now+3600, 0o600)
			case "world-readable":
				proof = writeDraftProofFile(t, d, draftHex, "", MessageDraftClaimPhase, now+100, 0o644)
			case "symlink":
				proof = writeDraftProofFile(t, d, draftHex, "", MessageDraftClaimPhase, now+100, 0o600)
				if err := os.Rename(proofPath, proofPath+".target"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(proofPath+".target", proofPath); err != nil {
					t.Fatal(err)
				}
			case "wrong-phase":
				proof = writeDraftProofFile(t, d, draftHex, "", MessageDraftOutcomePhase, now+100, 0o600)
			}
			w := postDraftClaim(t, d, draftHex, MessageDraftClaimRequest{Nonce: nonce}, proof, "", auth)
			if w.Code != http.StatusForbidden {
				t.Fatalf("%s: got %d %s, want 403", tc, w.Code, w.Body.String())
			}
			if _, exists, err := d.store.GetRegistryHead(boundedTestContext(t), MessageDraftClaimHead(draftHex)); err != nil || exists {
				t.Fatalf("%s: refusal wrote claim head: exists=%v err=%v", tc, exists, err)
			}
			_ = os.Remove(proofPath)
			_ = os.Remove(proofPath + ".target")
		})
	}

	// Valid proof succeeds once, and replaying the same proof fails 403 (single-use unlink).
	proof := writeDraftProofFile(t, d, draftHex, "", MessageDraftClaimPhase, now+100, 0o600)
	if w := postDraftClaim(t, d, draftHex, MessageDraftClaimRequest{Nonce: nonce}, proof, "", ""); w.Code != http.StatusCreated {
		t.Fatalf("valid claim = %d %s, want 201", w.Code, w.Body.String())
	}
	if w := postDraftClaim(t, d, draftHex, MessageDraftClaimRequest{Nonce: nonce}, proof, "", ""); w.Code != http.StatusForbidden {
		t.Fatalf("replayed proof = %d %s, want 403", w.Code, w.Body.String())
	}
}

// TestMessageDraftClaimRefusesExpired proves S4a: claiming a draft whose
// expires_at <= now is refused 409 DraftExpired and writes no claim head.
func TestMessageDraftClaimRefusesExpired(t *testing.T) {
	d := newHandlerDaemon(t)
	now := int64(1798202000)
	d.finishNow = func() int64 { return now }

	// Boundary: expires_at == now is expired.
	_, hexAt := seedTestMessageDraft(t, d, "ep-exp-eq", "mission-world", "Exp", "Body", now-100, now)
	proof := writeDraftProofFile(t, d, hexAt, "", MessageDraftClaimPhase, now+100, 0o600)
	w := postDraftClaim(t, d, hexAt, MessageDraftClaimRequest{Nonce: strings.Repeat("4", 64)}, proof, "", "")
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "DraftExpired") {
		t.Fatalf("expired-at-boundary = %d %s, want 409 DraftExpired", w.Code, w.Body.String())
	}
	if _, exists, err := d.store.GetRegistryHead(boundedTestContext(t), MessageDraftClaimHead(hexAt)); err != nil || exists {
		t.Fatalf("expired draft wrote claim head: exists=%v err=%v", exists, err)
	}

	// Strictly in the past is also refused.
	_, hexPast := seedTestMessageDraft(t, d, "ep-exp-past", "mission-world", "Exp2", "Body", now-200, now-1)
	proof2 := writeDraftProofFile(t, d, hexPast, "", MessageDraftClaimPhase, now+100, 0o600)
	w2 := postDraftClaim(t, d, hexPast, MessageDraftClaimRequest{Nonce: strings.Repeat("5", 64)}, proof2, "", "")
	if w2.Code != http.StatusConflict || !strings.Contains(w2.Body.String(), "DraftExpired") {
		t.Fatalf("expired-past = %d %s, want 409 DraftExpired", w2.Code, w2.Body.String())
	}
}

// TestMessageDraftOutcomeFollowsClaimStep proves S4a / M25: the outcome route
// enforces claimStep — absent->sent/uncertain/reconciled refused; sent is terminal
// (cannot overwrite or transition to uncertain/reconciled); uncertain cannot re-claim
// and moves only to reconciled; reconciled is terminal.
func TestMessageDraftOutcomeFollowsClaimStep(t *testing.T) {
	d := newHandlerDaemon(t)
	now := int64(1798203000)
	d.finishNow = func() int64 { return now }

	// Path A: absent -> sent/uncertain/reconciled must fail 409 InvalidClaimTransition.
	_, hexAbsent := seedTestMessageDraft(t, d, "ep-step-absent", "mission-world", "A", "Body", now-10, now+3600)
	for _, st := range []MessageDraftOutcomeRequest{
		{State: "sent", Nonce: strings.Repeat("a", 64)},
		{State: "uncertain", Nonce: strings.Repeat("a", 64), Reason: "boom"},
		{State: "reconciled", Verdict: "not-sent", Reason: "manual"},
	} {
		p := writeDraftProofFile(t, d, hexAbsent, "", MessageDraftOutcomePhase, now+100, 0o600)
		w := postDraftOutcome(t, d, hexAbsent, st, p, "", "")
		if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "InvalidClaimTransition") {
			t.Fatalf("absent->%s = %d %s, want 409 InvalidClaimTransition", st.State, w.Code, w.Body.String())
		}
	}

	// Path B: absent -> claimed -> sent (terminal: cannot move to sent/uncertain/reconciled or re-claim).
	_, hexSent := seedTestMessageDraft(t, d, "ep-step-sent", "mission-world", "B", "Body", now-10, now+3600)
	nonceSent := strings.Repeat("b", 64)
	p := writeDraftProofFile(t, d, hexSent, "", MessageDraftClaimPhase, now+100, 0o600)
	if w := postDraftClaim(t, d, hexSent, MessageDraftClaimRequest{Nonce: nonceSent}, p, "", ""); w.Code != http.StatusCreated {
		t.Fatalf("claim = %d %s", w.Code, w.Body.String())
	}
	p = writeDraftProofFile(t, d, hexSent, "", MessageDraftOutcomePhase, now+100, 0o600)
	w := postDraftOutcome(t, d, hexSent, MessageDraftOutcomeRequest{
		State: "sent", Nonce: nonceSent, RC: 0, StdoutSHA256: hashref.SumSHA256([]byte("ok")).String(),
	}, p, "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("claimed->sent = %d %s, want 200", w.Code, w.Body.String())
	}
	for _, illegal := range []MessageDraftOutcomeRequest{
		{State: "sent", Nonce: nonceSent},
		{State: "uncertain", Nonce: nonceSent, Reason: "late"},
		{State: "reconciled", Verdict: "not-sent", Reason: "undo"},
	} {
		p = writeDraftProofFile(t, d, hexSent, "", MessageDraftOutcomePhase, now+100, 0o600)
		w = postDraftOutcome(t, d, hexSent, illegal, p, "", "")
		if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "InvalidClaimTransition") {
			t.Fatalf("sent->%s = %d %s, want 409 InvalidClaimTransition", illegal.State, w.Code, w.Body.String())
		}
	}
	// Re-claiming a sent draft is also refused 409 DraftAlreadyClaimed.
	p = writeDraftProofFile(t, d, hexSent, "", MessageDraftClaimPhase, now+100, 0o600)
	if w = postDraftClaim(t, d, hexSent, MessageDraftClaimRequest{Nonce: strings.Repeat("c", 64)}, p, "", ""); w.Code != http.StatusConflict {
		t.Fatalf("re-claim sent = %d %s, want 409", w.Code, w.Body.String())
	}

	// Path C: absent -> claimed -> uncertain -> reconciled (terminal).
	_, hexUnc := seedTestMessageDraft(t, d, "ep-step-unc", "mission-world", "C", "Body", now-10, now+3600)
	nonceUnc := strings.Repeat("d", 64)
	p = writeDraftProofFile(t, d, hexUnc, "", MessageDraftClaimPhase, now+100, 0o600)
	if w = postDraftClaim(t, d, hexUnc, MessageDraftClaimRequest{Nonce: nonceUnc}, p, "", ""); w.Code != http.StatusCreated {
		t.Fatalf("claim unc = %d %s", w.Code, w.Body.String())
	}
	// claimed -> reconciled directly is illegal (must pass through uncertain).
	p = writeDraftProofFile(t, d, hexUnc, "", MessageDraftOutcomePhase, now+100, 0o600)
	if w = postDraftOutcome(t, d, hexUnc, MessageDraftOutcomeRequest{State: "reconciled", Verdict: "not-sent", Reason: "skip"}, p, "", ""); w.Code != http.StatusConflict {
		t.Fatalf("claimed->reconciled = %d %s, want 409", w.Code, w.Body.String())
	}
	// claimed -> uncertain with matching nonce succeeds.
	p = writeDraftProofFile(t, d, hexUnc, "", MessageDraftOutcomePhase, now+100, 0o600)
	if w = postDraftOutcome(t, d, hexUnc, MessageDraftOutcomeRequest{State: "uncertain", Nonce: nonceUnc, RC: 1, Reason: "exit 1"}, p, "", ""); w.Code != http.StatusOK {
		t.Fatalf("claimed->uncertain = %d %s, want 200", w.Code, w.Body.String())
	}
	// uncertain cannot re-claim or move to sent.
	p = writeDraftProofFile(t, d, hexUnc, "", MessageDraftClaimPhase, now+100, 0o600)
	if w = postDraftClaim(t, d, hexUnc, MessageDraftClaimRequest{Nonce: strings.Repeat("e", 64)}, p, "", ""); w.Code != http.StatusConflict {
		t.Fatalf("re-claim uncertain = %d %s, want 409", w.Code, w.Body.String())
	}
	p = writeDraftProofFile(t, d, hexUnc, "", MessageDraftOutcomePhase, now+100, 0o600)
	if w = postDraftOutcome(t, d, hexUnc, MessageDraftOutcomeRequest{State: "sent", Nonce: nonceUnc}, p, "", ""); w.Code != http.StatusConflict {
		t.Fatalf("uncertain->sent = %d %s, want 409", w.Code, w.Body.String())
	}
	// uncertain -> reconciled succeeds without nonce.
	p = writeDraftProofFile(t, d, hexUnc, "", MessageDraftOutcomePhase, now+100, 0o600)
	if w = postDraftOutcome(t, d, hexUnc, MessageDraftOutcomeRequest{State: "reconciled", Verdict: "not-sent", Reason: "checked inbox"}, p, "", ""); w.Code != http.StatusOK {
		t.Fatalf("uncertain->reconciled = %d %s, want 200", w.Code, w.Body.String())
	}
	// reconciled is terminal.
	p = writeDraftProofFile(t, d, hexUnc, "", MessageDraftOutcomePhase, now+100, 0o600)
	if w = postDraftOutcome(t, d, hexUnc, MessageDraftOutcomeRequest{State: "reconciled", Verdict: "sent", Reason: "again"}, p, "", ""); w.Code != http.StatusConflict {
		t.Fatalf("reconciled->reconciled = %d %s, want 409", w.Code, w.Body.String())
	}
}

// TestMessageDraftOutcomeRequiresProofAndNonce proves S4a / M28 / M34 (r2):
// - missing/wrong proof or session Authorization header -> 403;
// - claimed->sent without nonce or with wrong nonce -> 403 (even after deadline);
// - claimed->uncertain without nonce BEFORE deadline -> 403;
// - claimed->uncertain without nonce AT OR AFTER deadline -> 200.
func TestMessageDraftOutcomeRequiresProofAndNonce(t *testing.T) {
	d := newHandlerDaemon(t)
	now := int64(1798204000)
	d.finishNow = func() int64 { return now }

	token := mintSessionGrants(t, d, "ep-nonce", "Mcp.Call")
	_, draftHex := seedTestMessageDraft(t, d, "ep-nonce", "mission-world", "N", "Body", now-10, now+3600)
	nonce := strings.Repeat("7", 64)
	wrongNonce := strings.Repeat("8", 64)

	p := writeDraftProofFile(t, d, draftHex, "", MessageDraftClaimPhase, now+100, 0o600)
	if w := postDraftClaim(t, d, draftHex, MessageDraftClaimRequest{Nonce: nonce}, p, "", ""); w.Code != http.StatusCreated {
		t.Fatalf("claim = %d %s", w.Code, w.Body.String())
	}
	claimHeadBefore, ok, err := d.store.GetRegistryHead(boundedTestContext(t), MessageDraftClaimHead(draftHex))
	if err != nil || !ok {
		t.Fatalf("claim head missing: %v %v", ok, err)
	}

	// No proof -> 403.
	if w := postDraftOutcome(t, d, draftHex, MessageDraftOutcomeRequest{State: "sent", Nonce: nonce}, "", "", ""); w.Code != http.StatusForbidden {
		t.Fatalf("no proof = %d %s, want 403", w.Code, w.Body.String())
	}
	// Session Authorization header -> 403 even with valid proof.
	p = writeDraftProofFile(t, d, draftHex, "", MessageDraftOutcomePhase, now+100, 0o600)
	if w := postDraftOutcome(t, d, draftHex, MessageDraftOutcomeRequest{State: "sent", Nonce: nonce}, p, "", "Bearer "+token); w.Code != http.StatusForbidden {
		t.Fatalf("session auth = %d %s, want 403", w.Code, w.Body.String())
	}
	// Wrong nonce for claimed->sent -> 403.
	p = writeDraftProofFile(t, d, draftHex, "", MessageDraftOutcomePhase, now+100, 0o600)
	if w := postDraftOutcome(t, d, draftHex, MessageDraftOutcomeRequest{State: "sent", Nonce: wrongNonce}, p, "", ""); w.Code != http.StatusForbidden {
		t.Fatalf("wrong nonce sent = %d %s, want 403", w.Code, w.Body.String())
	}
	// Missing nonce for claimed->uncertain BEFORE deadline (now + 119 < now + 120) -> 403.
	now += MessageDraftClaimDeadlineSeconds - 1
	p = writeDraftProofFile(t, d, draftHex, "", MessageDraftOutcomePhase, now+100, 0o600)
	if w := postDraftOutcome(t, d, draftHex, MessageDraftOutcomeRequest{State: "uncertain", Reason: "too early"}, p, "", ""); w.Code != http.StatusForbidden {
		t.Fatalf("nonce-less uncertain before deadline = %d %s, want 403", w.Code, w.Body.String())
	}
	// Wrong nonce for claimed->uncertain BEFORE deadline -> 403.
	p = writeDraftProofFile(t, d, draftHex, "", MessageDraftOutcomePhase, now+100, 0o600)
	if w := postDraftOutcome(t, d, draftHex, MessageDraftOutcomeRequest{State: "uncertain", Nonce: wrongNonce, Reason: "wrong"}, p, "", ""); w.Code != http.StatusForbidden {
		t.Fatalf("wrong nonce uncertain before deadline = %d %s, want 403", w.Code, w.Body.String())
	}

	// Head must still be the original claim after all refusals.
	headAfterRefusals, _, _ := d.store.GetRegistryHead(boundedTestContext(t), MessageDraftClaimHead(draftHex))
	if headAfterRefusals != claimHeadBefore {
		t.Fatalf("refusals moved claim head from %s to %s", claimHeadBefore, headAfterRefusals)
	}

	// Advance clock to exact claim deadline (now == claimed_at + 120).
	now++
	// Even past deadline, claimed->sent WITHOUT nonce MUST STILL be refused 403!
	p = writeDraftProofFile(t, d, draftHex, "", MessageDraftOutcomePhase, now+100, 0o600)
	if w := postDraftOutcome(t, d, draftHex, MessageDraftOutcomeRequest{State: "sent"}, p, "", ""); w.Code != http.StatusForbidden {
		t.Fatalf("nonce-less sent after deadline = %d %s, want 403", w.Code, w.Body.String())
	}
	// Nonce-less claimed->uncertain AT deadline MUST succeed 200!
	p = writeDraftProofFile(t, d, draftHex, "", MessageDraftOutcomePhase, now+100, 0o600)
	w := postDraftOutcome(t, d, draftHex, MessageDraftOutcomeRequest{State: "uncertain", Reason: "claim deadline elapsed"}, p, "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("nonce-less uncertain at deadline = %d %s, want 200", w.Code, w.Body.String())
	}
	var outResp MessageDraftOutcomeResponse
	if err := json.Unmarshal(w.Body.Bytes(), &outResp); err != nil {
		t.Fatalf("decode outcome: %v", err)
	}
	if outResp.Outcome.State != "uncertain" || outResp.Outcome.Previous != claimHeadBefore.String() {
		t.Fatalf("unexpected outcome: %+v", outResp)
	}
}
