package daemon

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/hashref"
)

const claimNow = 1800000000
const claimNonce = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
const claimBody = `{"nonce":"` + claimNonce + `"}`

func draftFixture(t *testing.T) (*Daemon, string) {
	t.Helper()
	d := newHandlerDaemon(t)
	pinFinishClock(d, claimNow)
	obj := newMessagesStoreObject(MessageDraftV1, mustMarshal(t, MessageDraft{Schema: MessageDraftV1, Episode: "ep1", CreatedAt: claimNow, ExpiresAt: claimNow + MessageDraftTTLSeconds}))
	if err := d.store.PutObject(boundedTestContext(t), obj); err != nil {
		t.Fatal(err)
	}
	return d, obj.Hash.Digest()
}

func draftPost(t *testing.T, d *Daemon, id, phase, body, auth string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("POST", "/v1/message-drafts/"+id+"/"+phase, strings.NewReader(body))
	if auth != "missing" {
		dir := filepath.Join(filepath.Dir(d.credentialsPath), "operator-proofs")
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		proof := strings.Repeat("b", 64)
		p := operatorProof{SHA256: hashref.SumSHA256([]byte(proof)).Digest(), Phase: "draft-" + phase, ExpiresAt: d.finishNow() + 60, Evidence: hashref.SumSHA256([]byte(body)).String()}
		if auth == "altered" {
			p.Evidence = "other"
		}
		if err := os.WriteFile(filepath.Join(dir, "draft-"+id+".json"), mustMarshal(t, p), 0600); err != nil {
			t.Fatal(err)
		}
		r.Header.Set("X-World-Operator-Proof", proof)
	}
	if auth == "session" {
		r.Header.Set("Authorization", "Bearer session")
	}
	w := httptest.NewRecorder()
	d.Handler().ServeHTTP(w, r)
	return w
}

func TestMessageDraftClaimRequiresOperatorProof(t *testing.T) {
	d, id := draftFixture(t)
	for _, auth := range []string{"missing", "altered", "session"} {
		if w := draftPost(t, d, id, "claim", claimBody, auth); w.Code != 403 {
			t.Fatalf("%s: %d", auth, w.Code)
		}
	}
}
func TestMessageDraftClaimRefusesExpired(t *testing.T) {
	d, id := draftFixture(t)
	pinFinishClock(d, claimNow+MessageDraftTTLSeconds)
	if w := draftPost(t, d, id, "claim", claimBody, ""); w.Code != 410 {
		t.Fatalf("expired: %d", w.Code)
	}
	if _, ok, err := d.store.GetRegistryHead(boundedTestContext(t), "world/message-draft-claim/v1:"+id); err != nil || ok {
		t.Fatalf("unexpected head %v %v", ok, err)
	}
}

func TestMessageDraftClaimInsertIfAbsent(t *testing.T) {
	d, id := draftFixture(t)
	w := draftPost(t, d, id, "claim", claimBody, "")
	var result struct {
		Nonce    string
		Deadline int64
	}
	if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Nonce != claimNonce || result.Deadline != claimNow+120 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w = draftPost(t, d, id, "claim", claimBody, "missing"); w.Code != 403 {
		t.Fatal("proof replay")
	}
	pinFinishClock(d, claimNow+121)
	if w = draftPost(t, d, id, "claim", strings.ReplaceAll(claimBody, "a", "b"), ""); w.Code != 409 || !strings.Contains(w.Body.String(), "DraftAlreadyClaimed") || strings.Contains(w.Body.String(), claimNonce) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestMessageDraftOutcomeRequiresProofAndNonce(t *testing.T) {
	d, id := draftFixture(t)
	if w := draftPost(t, d, id, "claim", claimBody, ""); w.Code != 201 {
		t.Fatal(w.Code)
	}
	const stale = `{"state":"uncertain","reason":"lost response"}`
	for _, auth := range []string{"missing", "session", "altered"} {
		if w := draftPost(t, d, id, "outcome", stale, auth); w.Code != 403 {
			t.Fatalf("%s: %d", auth, w.Code)
		}
	}
	for _, at := range []int64{119, 120} {
		pinFinishClock(d, claimNow+at)
		if w := draftPost(t, d, id, "outcome", `{"state":"uncertain","reason":"timeout","nonce":"wrong"}`, ""); w.Code != 403 {
			t.Fatal(w.Code)
		}
		w := draftPost(t, d, id, "outcome", stale, "")
		if at == 119 && w.Code != 403 || at == 120 && w.Code != 201 {
			t.Fatalf("at %d: %d %s", at, w.Code, w.Body)
		}
	}
	if w := draftPost(t, d, id, "outcome", `{"state":"reconciled","reason":"verified in inbox"}`, ""); w.Code != 201 {
		t.Fatal(w.Code)
	}
	if w := draftPost(t, d, id, "claim", claimBody, ""); w.Code != 409 {
		t.Fatal(w.Code)
	}
}

func TestMessageDraftOutcomeFollowsClaimStep(t *testing.T) {
	d, id := draftFixture(t)
	sent := `{"state":"sent","nonce":"` + claimNonce + `","rc":0,"stdout_sha256":"sha256:` + id + `"}`
	for _, step := range []struct {
		phase, body string
		status      int
	}{
		{"outcome", sent, 409}, {"claim", claimBody, 201}, {"outcome", `{"state":"reconciled","reason":"skip"}`, 409},
		{"outcome", strings.Replace(sent, claimNonce, "", 1), 403}, {"outcome", strings.Replace(sent, `"rc":0`, `"rc":1`, 1), 400},
		{"outcome", strings.Replace(sent, "sha256:", "invalid:", 1), 400},
		{"outcome", sent, 201}, {"outcome", sent, 409}, {"claim", claimBody, 409},
	} {
		w := draftPost(t, d, id, step.phase, step.body, "")
		if w.Code != step.status {
			t.Fatalf("%s: %d %s, want %d", step.body, w.Code, w.Body, step.status)
		}
	}
}

// Race the writes after proof consumption so the proof-file lock cannot
// accidentally provide the single-use guarantee in place of the store.
func TestMessageDraftClaimConcurrentWriters(t *testing.T) {
	d, id := draftFixture(t)
	ref, err := hashref.New(hashref.AlgoSHA256, id)
	if err != nil {
		t.Fatal(err)
	}
	ctx := boundedTestContext(t)
	start := make(chan struct{})
	results := make(chan int, 2)
	for _, nonce := range []string{claimNonce, strings.Repeat("c", 64)} {
		go func() {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("POST", "/v1/message-drafts/"+id+"/claim", nil)
			rec := draftClaimRecord{
				Schema: messageClaimV1, DraftRef: ref.String(), Operator: "operator:terminal",
				ClaimedAt: claimNow, Deadline: claimNow + 120,
				draftOutcomeRequest: draftOutcomeRequest{State: "claimed", Nonce: nonce},
			}
			<-start
			d.commitDraftStep(ctx, w, r, ref, hashref.HashRef{}, connector.DraftAbsent, rec)
			results <- w.Code
		}()
	}
	close(start)
	a, b := <-results, <-results
	if !(a == 201 && b == 409 || b == 201 && a == 409) {
		t.Fatalf("concurrent claims got %d and %d, want one 201 and one 409", a, b)
	}
}
