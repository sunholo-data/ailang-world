package main

import (
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/checkrun"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

func recordFixtureJSON(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func (p finishRechecks) staleRecordRunner(t *testing.T, turn func() error, snapshot func() [7]string, log func(string) string) {
	t.Helper()
	owner := p.f.h.Owner.Nonce
	p.exec(t, "UPDATE operator_runner_state SET owner=?", owner+"-successor")
	defer p.exec(t, "UPDATE operator_runner_state SET owner=?", owner)
	before, posts, reads := snapshot(), *p.recordPosts, log("reads")
	if err := turn(); !errors.Is(err, store.ErrOperatorRunner) ||
		snapshot() != before || *p.recordPosts != posts || log("reads") != reads {
		t.Fatalf("stale record runner crossed its fence: %v (POST delta %d)", err, *p.recordPosts-posts)
	}
}

func (p finishRechecks) recordGuards(t *testing.T, row store.OperatorActionRow, card store.OperatorFinishCard,
	j store.OperatorFinishJournal, scopeExpiresAt int64, input daemon.FinishRequest,
	snapshot func() [7]string, log func(string) string) {
	t.Helper()
	f := p.f
	ctx := activationTestContext(t)
	turn := func() error { return f.env.recordFinish(ctx, f.c, f.h, f.src) }
	row, err := f.db.OperatorAction(ctx, row.ID, f.now)
	if err != nil {
		t.Fatal(err)
	}
	_, key, _, verb, err := f.db.ReadOperatorFinishDispatch(ctx, row, f.now)
	if err != nil {
		t.Fatal(err)
	}
	step, err := f.db.OperatorStep(ctx, key)
	var receipt store.OperatorFinishRecordReceipt
	if err != nil || step.Version != 2 || json.Unmarshal(step.Receipt, &receipt) != nil ||
		input.Record == nil || input.Evidence != finishSHA(step.Receipt) {
		t.Fatalf("expected a captured record POST and its durable v2 receipt: %v", err)
	}
	*p.recordGate = func(*http.Request) (bool, bool) { return true, false }
	refusal := func(t *testing.T, want error, text string, postDelta int, attempt func() error) {
		t.Helper()
		before, posts, reads := snapshot(), *p.recordPosts, log("reads")
		dbBefore := finishRecordFixtureFiles(t, f.c.World, f.creds)
		err := attempt()
		if (want != nil && !errors.Is(err, want)) || err == nil || !strings.Contains(err.Error(), text) ||
			snapshot() != before || *p.recordPosts != posts+postDelta || log("reads") != reads ||
			finishRecordFixtureFiles(t, f.c.World, f.creds) != dbBefore {
			t.Fatalf("record refusal %q changed evidence or admitted the request: %v (POST delta %d)", text, err, *p.recordPosts-posts)
		}
	}
	post := func(in daemon.FinishRequest) func() error {
		return func() error {
			return finishOperatorPostAt(ctx, finishClient(f.c.Address), f.c.Credentials, row.Episode, in, nil, f.now)
		}
	}
	denyDispatch := func(t *testing.T, in daemon.FinishRequest) {
		t.Helper()
		refusal(t, nil, "dispatch receipt does not prove this finish", 1, func() error {
			err := post(in)()
			if err == nil || !strings.Contains(err.Error(), "HTTP 403:") {
				return errors.New("expected HTTP 403 from daemon")
			}
			return err
		})
	}
	p.recordFieldGuards(t, row, card, j, verb, input, receipt, step, denyDispatch, func(t *testing.T) {
		refusal(t, store.ErrOperatorConflict, "", 0, turn)
	})
	t.Run("revoked-approver", func(t *testing.T) {
		name := strings.TrimPrefix(verb.ApprovedBy, "ssh:")
		revokeSeeded(t, f.creds, name, f.now)
		defer p.exec(t, "UPDATE approvers SET revoked_at=NULL WHERE name=?", name)
		denyDispatch(t, input)
	})
	t.Run("superseded-approval", func(t *testing.T) {
		p.exec(t, "UPDATE verb_requests SET outcome='superseded',approved_by=NULL,artifact=NULL,decision_ref=NULL WHERE request_id=?", card.Request)
		defer p.exec(t, "UPDATE verb_requests SET outcome=?,approved_by=?,artifact=?,decision_ref=? WHERE request_id=?",
			verb.Outcome, verb.ApprovedBy, verb.Artifact, verb.DecisionRef, card.Request)
		denyDispatch(t, input)
	})
	sign := func(t *testing.T, expiry int64, signer func([]byte) []byte) []byte {
		t.Helper()
		digest, digestErr := hex.DecodeString(card.Digest)
		challenge, challengeErr := hex.DecodeString(card.Challenge)
		if digestErr != nil || challengeErr != nil || len(digest) != 32 || len(challenge) != 32 {
			t.Fatal("fixture card lacks its original digest or challenge")
		}
		msg, err := approval.VerbMessage([32]byte(digest), [32]byte(challenge), expiry)
		if err != nil {
			t.Fatal(err)
		}
		return signer(msg)
	}
	t.Run("different-approver", func(t *testing.T) {
		key := approvaltest.NewSigner(73)
		seedApprover(t, f.creds, "other-finish-key", key.PublicKey(), card.CreatedAt-1)
		artifact := sign(t, card.ExpiresAt, func(msg []byte) []byte { return key.Sign(approval.VerbNamespace, msg) })
		p.exec(t, "UPDATE verb_requests SET artifact=? WHERE request_id=?", artifact, card.Request)
		defer p.exec(t, "UPDATE verb_requests SET artifact=? WHERE request_id=?", verb.Artifact, card.Request)
		denyDispatch(t, input)
	})
	t.Run("non-done-outcome", func(t *testing.T) {
		in, record := input, *input.Record
		record.Outcome = "pr-failed"
		in.Record = &record
		denyDispatch(t, in)
	})
	t.Run("scope-expiry", func(t *testing.T) {
		// Give the signed card the later deadline so only the world scope expires at dispatch.
		later, delayed, in := card, receipt, input
		later.ExpiresAt = scopeExpiresAt + 2
		delayed.Dispatch.StartedAt, delayed.Dispatch.ExpiresAt = scopeExpiresAt, later.ExpiresAt
		raw := recordFixtureJSON(t, delayed)
		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='v3-card' AND action_id=?", recordFixtureJSON(t, later), row.ID)
		defer p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='v3-card' AND action_id=?", recordFixtureJSON(t, card), row.ID)
		p.exec(t, "UPDATE verb_requests SET expires_at=?,artifact=? WHERE request_id=?", later.ExpiresAt, sign(t, later.ExpiresAt, p.signVerb), card.Request)
		defer p.exec(t, "UPDATE verb_requests SET expires_at=?,artifact=? WHERE request_id=?", card.ExpiresAt, verb.Artifact, card.Request)
		p.exec(t, "UPDATE operator_action_steps SET created_at=? WHERE kind='pull-request' AND action_id=?", scopeExpiresAt, row.ID)
		defer p.exec(t, "UPDATE operator_action_steps SET created_at=? WHERE kind='pull-request' AND action_id=?", j.PRStartedAt, row.ID)
		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='record' AND action_id=?", raw, row.ID)
		defer p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='record' AND action_id=?", step.Receipt, row.ID)
		in.Evidence = finishSHA(raw)
		denyDispatch(t, in)
	})
	t.Run("stale-before-post", func(t *testing.T) { p.staleRecordRunner(t, turn, snapshot, log) })
	t.Run("episode-lock-at-post", func(t *testing.T) {
		bin, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		var witnessed bool
		var diagnostic string
		*p.recordGate = func(*http.Request) (bool, bool) {
			argv := []string{bin, "-test.run=^TestOperatorFinishPushChildLock$", "--", "--finish-push-lock", f.c.Credentials, row.Episode}
			result, err := checkrun.RunOutput(ctx, argv, f.home, activationTestBudget, []string{"GORACE=atexit_sleep_ms=0"}, 4096)
			witnessed = err == nil && result.ExitCode == 0 && result.Stdout == "PASS\n"
			diagnostic = result.Stdout + result.Stderr
			return false, false
		}
		defer func() { *p.recordGate = func(*http.Request) (bool, bool) { return true, false } }()
		refusal(t, nil, "HTTP 502", 1, turn)
		if !witnessed {
			t.Fatalf("episode lock was not held across the record POST: %s", diagnostic)
		}
	})
	t.Run("stale-receipt-cas", func(t *testing.T) {
		next := receipt
		next.Ref = serviceHash([]byte("already observed fixture reference"))
		stale := append(append([]byte(nil), step.Receipt...), '\n')
		refusal(t, store.ErrOperatorConflict, "", 0, func() error {
			return runnerWrite(f.creds, func(db *store.Credentials) error {
				return db.AdvanceOperatorFinishRecord(ctx, key, next, stale, f.now)
			})
		})
	})
	t.Run("dispatch-row-state", func(t *testing.T) {
		candidate := row
		candidate.State = "running"
		refusal(t, store.ErrOperatorConflict, "", 0, func() error {
			_, _, _, _, err := f.db.ReadOperatorFinishDispatch(ctx, candidate, f.now)
			return err
		})
	})
	t.Run("dispatch-push-sha", func(t *testing.T) {
		pushed := j.Pushed
		pushed.SHA = p.start.Base.SHA
		if pushed.SHA == card.SHA {
			t.Fatal("fixture requires distinct base and pushed commits")
		}
		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='push' AND action_id=?", recordFixtureJSON(t, pushed), row.ID)
		defer p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='push' AND action_id=?", recordFixtureJSON(t, j.Pushed), row.ID)
		refusal(t, store.ErrOperatorConflict, "", 0, func() error {
			_, _, _, _, err := f.db.ReadOperatorFinishDispatch(ctx, row, f.now)
			return err
		})
	})

	world, err := sql.Open("sqlite", runnerDB(f.c.World))
	if err != nil {
		t.Fatal(err)
	}
	defer world.Close()
	worldSQL := func(t *testing.T, query string, args ...any) {
		t.Helper()
		if _, err := world.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	used := "world/episode-finish-used/" + strings.TrimPrefix(input.Record.Approval, "sha256:")
	episode := "world/episode-finish/" + row.Episode
	storeRecord := func(t *testing.T, record daemon.EpisodeFinish) string {
		t.Helper()
		raw := recordFixtureJSON(t, record)
		ref := hashref.SumSHA256(raw).String()
		worldSQL(t, "INSERT INTO objects(hash_ref,interface_hash_ref,semantic_id,provenance,payload) VALUES(?,?,?,?,?)",
			ref, hashref.SumSHA256([]byte(daemon.EpisodeFinishV1)).String(), daemon.EpisodeFinishV1, "operator:episode-finish", raw)
		return ref
	}
	setHead := func(t *testing.T, name, ref string) {
		t.Helper()
		worldSQL(t, "INSERT INTO epoch_registry_heads(registry_name,object_ref) VALUES(?,?)", name, ref)
	}
	clearHeads := func(t *testing.T) {
		t.Helper()
		worldSQL(t, "DELETE FROM epoch_registry_heads WHERE registry_name IN (?,?)", used, episode)
	}
	t.Run("used-only-repair", func(t *testing.T) {
		record := *input.Record
		record.Previous = receipt.Dispatch.Previous
		// Simulate a historical terminal write. MatchesObserved permits different
		// report metadata; using it makes an accidental second object detectable.
		record.FinishedAt = "2026-01-01T00:00:00Z"
		ref := storeRecord(t, record)
		defer func() {
			clearHeads(t)
			worldSQL(t, "DELETE FROM objects WHERE hash_ref=?", ref)
		}()
		setHead(t, used, ref)
		var unexpected string
		if err := world.QueryRowContext(ctx, "SELECT object_ref FROM epoch_registry_heads WHERE registry_name=?", episode).Scan(&unexpected); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("used-only fixture must have no episode head: %q, %v", unexpected, err)
		}
		objects := func() int {
			var count int
			if err := world.QueryRowContext(ctx, "SELECT count(*) FROM objects").Scan(&count); err != nil {
				t.Fatal(err)
			}
			return count
		}
		unrelated := func() [3]any {
			state, remote := p.state(t), snapshot()
			state[1], remote[0] = "", "" // The repair advances only the World episode head.
			return [3]any{state, remote, log("reads")}
		}
		before, count, creds, posts := unrelated(), objects(), finishRecordFixtureFiles(t, f.creds), *p.recordPosts
		var out struct{ Record string }
		for i := 0; i < 2; i++ {
			err := finishOperatorPostAt(ctx, finishClient(f.c.Address), f.c.Credentials, row.Episode, input, &out, f.now)
			if err != nil || out.Record != ref {
				t.Fatalf("used-only repair POST: %v, record %q want %s", err, out.Record, ref)
			}
			for _, name := range []string{used, episode} {
				var got string
				if err := world.QueryRowContext(ctx, "SELECT object_ref FROM epoch_registry_heads WHERE registry_name=?", name).Scan(&got); err != nil || got != ref {
					t.Fatalf("repaired head %s = %q: %v", name, got, err)
				}
			}
			var payload []byte
			err = world.QueryRowContext(ctx, "SELECT payload FROM objects WHERE hash_ref=?", ref).Scan(&payload)
			if err != nil || string(payload) != string(recordFixtureJSON(t, record)) || objects() != count ||
				finishRecordFixtureFiles(t, f.creds) != creds || unrelated() != before || *p.recordPosts != posts+i+1 {
				t.Fatalf("used-only repair changed the immutable record or unrelated state: %v", err)
			}
		}
	})
	t.Run("used-only-runner-readback", func(t *testing.T) {
		ref := storeRecord(t, *input.Record)
		defer func() {
			clearHeads(t)
			worldSQL(t, "DELETE FROM objects WHERE hash_ref=?", ref)
		}()
		setHead(t, used, ref)
		*p.recordGate = func(*http.Request) (bool, bool) { return false, false }
		defer func() { *p.recordGate = func(*http.Request) (bool, bool) { return true, false } }()
		refusal(t, nil, "HTTP 502", 1, turn)
	})
	t.Run("mismatching-used-record", func(t *testing.T) {
		record := *input.Record
		record.PR.Number++
		ref := storeRecord(t, record)
		defer clearHeads(t)
		setHead(t, used, ref)
		refusal(t, nil, "inspect pull request "+input.Record.PR.URL, 1, func() error {
			err := post(input)()
			if err == nil || !strings.Contains(err.Error(), "HTTP 409:") {
				return errors.New("expected HTTP 409 from daemon")
			}
			return err
		})
		setHead(t, episode, ref)
		t.Run("runner-readback", func(t *testing.T) {
			refusal(t, nil, "finish record at a mismatching head; inspect pull request "+input.Record.PR.URL, 0, turn)
		})
	})
	t.Run("reply-ref-mismatch", func(t *testing.T) {
		original := finishClient
		defer func() { finishClient = original }()
		defer clearHeads(t)
		var afterEffect [7]string
		finishClient = func(addr string) *client {
			c := original(addr)
			wrapped := c.http.Transport
			c.http.Transport = finishTransport(func(r *http.Request) (*http.Response, error) {
				res, err := wrapped.RoundTrip(r)
				if err != nil || r.Method != http.MethodPost || r.URL.Path != "/v1/episodes/"+row.Episode+"/finish" || res.StatusCode != http.StatusOK {
					return res, err
				}
				afterEffect = snapshot()
				oldBody := res.Body
				replacement := recordFixtureJSON(t, map[string]string{"record": serviceHash([]byte("foreign reply"))})
				res.Body = io.NopCloser(strings.NewReader(string(replacement)))
				res.ContentLength = int64(len(replacement))
				return res, oldBody.Close()
			})
			return c
		}
		posts, reads := *p.recordPosts, log("reads")
		err := turn()
		if err == nil || !strings.Contains(err.Error(), "finish record is unproven; inspect pull request "+input.Record.PR.URL) ||
			snapshot() != afterEffect || *p.recordPosts != posts+1 || log("reads") != reads {
			t.Fatalf("runner credited a mismatching POST record reference: %v", err)
		}
	})
}
