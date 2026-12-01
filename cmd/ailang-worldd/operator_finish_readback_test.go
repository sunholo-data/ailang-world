package main

// Row 243 V4 S10c (design §4.3 F1 step 4, §5.4 TestOperatorFinishCardRefusal,
// TestOperatorFinishRejectReuse, TestOperatorFinishOwnBytes and TestOperatorFinishPreDispatchFence):
// a key confirms the runner's linked card on the real daemon route; a new runner process reads it
// back with the frozen card's own bytes, runs F6 under the episode lock and reserves the push once.
// Every refusal keeps the commit, the eight-part state, the link and V3 rows and writes no
// reservation; nothing pushes, labels, opens a PR or records.

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
)

func (p finishRechecks) readBack(t *testing.T, row store.OperatorActionRow, j store.OperatorFinishJournal, reason func() string) {
	t.Helper()
	f := p.f
	ctx := activationTestContext(t)
	awaiting, err := f.db.OperatorAction(ctx, row.ID, f.now)
	if err != nil {
		t.Fatal(err)
	}
	card, err := f.db.OperatorFinishCard(ctx, operatorPreparationCAS(awaiting))
	r, decodeErr := approval.DecodeVerb(card.Bytes)
	if err != nil || decodeErr != nil || awaiting.State != "awaiting-pr-confirmation" {
		t.Fatalf("no awaiting card to confirm: %v %v %s", err, decodeErr, awaiting.State)
	}
	restart := func(nonce string) {
		p.exec(t, "UPDATE operator_runner_state SET owner=?", nonce)
		f.h.Owner.Nonce = nonce
	}
	at := func(now int64) func() {
		saved := f.now
		f.now = now
		return func() { f.now = saved }
	}
	reservedYet := false
	refuse := func(name string, want error, text string, setup func() func()) {
		t.Helper()
		t.Run("readback/"+name, func(t *testing.T) {
			undo := setup()
			before, rows := p.state(t), p.cardRows(t)
			err := p.run()
			after, afterRows := p.state(t), p.cardRows(t)
			undo()
			if !errors.Is(err, want) || !strings.Contains(fmt.Sprint(err), text) || after != before || afterRows != rows ||
				strings.Contains(afterRows, "@sha256:") != reservedYet ||
				(want == errOperatorFinishApproval || want == errOperatorFinishPreDispatch) && finishRefusal(err) != want.Error() {
				t.Fatalf("%s: %v, want %v (%q) with nothing written", name, err, want, text)
			}
		})
	}
	v3sql := func(set string, args ...any) func() func() {
		return func() func() {
			v, _, err := f.db.VerbRequest(ctx, card.Request)
			if err != nil {
				t.Fatal(err)
			}
			p.exec(t, "UPDATE verb_requests SET "+set+" WHERE request_id=?", append(args, card.Request)...)
			return func() {
				p.exec(t, `UPDATE verb_requests SET digest=?, challenge=?, expires_at=?, created_at=?, approved_by=?, decision_ref=?,
					consumed_at=nullif(?,0), outcome=nullif(?,'') WHERE request_id=?`, v.Digest, v.Challenge, v.ExpiresAt, v.CreatedAt,
					nullable(v.ApprovedBy), nullable(v.DecisionRef), v.ConsumedAt, v.Outcome, card.Request)
			}
		}
	}

	// Before a key confirms it: a pending, superseded or other request is never read back.
	refuse("pending", store.ErrOperatorMissing, "", func() func() { return func() {} })
	refuse("superseded", store.ErrOperatorMissing, "", v3sql("consumed_at=?, outcome='superseded'", card.CreatedAt+5))
	// TestOperatorFinishRejectReuse: another request's approval for the episode is not this card's.
	refuse("other-approval", store.ErrOperatorMissing, "", func() func() {
		p.exec(t, `INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at, consumed_at, outcome,
			approved_by, artifact, decision_ref) SELECT 'vr-00000000000000aa', request, digest, challenge, episode_id, created_at, expires_at, ?,
			'approved', 'ssh:finish-operator-fixture', x'01', 'sha256:'||hex(randomblob(32)) FROM verb_requests WHERE request_id=?`, card.CreatedAt+5, card.Request)
		return func() { p.exec(t, "DELETE FROM verb_requests WHERE request_id='vr-00000000000000aa'") }
	})

	// S10d (judge-454 N1): a pending card that expires unconfirmed.
	p.expiry(t, "readback/expired-pending", row, j, reason, func() func() { return func() {} })

	// S10d: the pending card's confirm link, the operator's second key gesture.
	nothing := func() func() { return func() {} }
	p.linkRow(t, "pending", row, func() string { return "/surface/confirm/" + card.Request }, nothing)

	for _, name := range []string{"f6-title-only", "f6-head-title"} {
		t.Run("readback/"+name, func(t *testing.T) {
			p.titleMismatch(t, awaiting, card, r, name == "f6-head-title")
		})
	}
	v3, requestRef := p.confirmFinishCard(t, awaiting, card)
	t.Run("readback/objects-narrow", func(t *testing.T) {
		for _, c := range []struct {
			method, path string
			want         bool
		}{{"GET", (*p.objects)[0], true}, {"GET", (*p.objects)[1], true}, {"POST", (*p.objects)[0], false},
			{"PUT", (*p.objects)[1], false}, {"HEAD", (*p.objects)[0], false}, {"GET", (*p.objects)[0] + "/x", false},
			{"GET", "/v1/objects/" + card.Digest, false}, {"GET", "/v1/objects/", false}, {"GET", "/v1/objects/by-semantic-id/x", false}} {
			if p.proxied(c.method, c.path) != c.want {
				t.Fatalf("object proxy %s %s: want %v", c.method, c.path, c.want)
			}
		}
	})
	// S10e (judge-455 J56): the narrowing holds at the fake daemon's use site too. With only the
	// decision named, a GET of the request object reaches the default arm's refusal, unread.
	t.Run("readback/objects-use-site", func(t *testing.T) {
		named, reads := *p.objects, len(*p.objectReads)
		*p.objects, *p.capture, *p.refused = named[:1], true, nil
		defer func() { *p.objects, *p.capture, *p.refused = named, false, nil }()
		c := finishClient("")
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			req, err := http.NewRequest(method, c.base+named[1], nil)
			if err != nil {
				t.Fatal(err)
			}
			res, err := c.http.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = res.Body.Close()
			if res.StatusCode != http.StatusBadRequest {
				t.Fatalf("%s %s through the fake daemon: %d, want the default arm's refusal", method, named[1], res.StatusCode)
			}
		}
		if want := []string{"GET " + named[1], "POST " + named[1]}; !slices.Equal(*p.refused, want) || len(*p.objectReads) != reads {
			t.Fatalf("refused %v, want %v; object reads %v", *p.refused, want, *p.objectReads)
		}
	})
	// S10d: a consumed card has no confirm link.
	p.linkRow(t, "consumed", row, func() string { return "" }, nothing)
	// Item 0 (S10b plan §8): a new runner process reads it back; the action keeps its owner.
	restart("restarted-runner-4")
	defer at(card.CreatedAt + 20)()

	// TestOperatorFinishCardRefusal and TestOperatorFinishOwnBytes.
	// S10d (judge-454 N1): a confirmed card that expires before the read-back is never read back or
	// reserved; the action expires with it, and a runner that is not the live one writes nothing.
	p.expiry(t, "readback/expired", row, j, reason, func() func() { return func() {} })
	refuse("expired-live-owner", store.ErrOperatorRunner, "", func() func() {
		undo := at(card.ExpiresAt)
		p.exec(t, "UPDATE operator_runner_state SET owner=?", awaiting.Owner)
		return func() {
			p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce)
			undo()
		}
	})
	// S10d: a card the status cannot read is never reported expired.
	t.Run("readback/status-unreadable-card", func(t *testing.T) {
		defer at(card.ExpiresAt)()
		p.exec(t, "UPDATE operator_actions SET v3_id='vr-00000000000000ff' WHERE id=?", row.ID)
		defer p.exec(t, "UPDATE operator_actions SET v3_id=? WHERE id=?", card.Request, row.ID)
		var out, errOut syncBuffer
		rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env)
		if got := reason(); strings.Contains(got, " expired before ") || rc != exitOK || strings.Contains(out.String(), " expired before ") {
			t.Fatalf("an unreadable card was reported expired: %q %q", got, &out)
		}
	})
	refuse("wrong-v3-id", store.ErrOperatorMissing, "", func() func() {
		p.exec(t, "UPDATE operator_actions SET v3_id='vr-00000000000000ff' WHERE id=?", row.ID)
		return func() { p.exec(t, "UPDATE operator_actions SET v3_id=? WHERE id=?", card.Request, row.ID) }
	})
	refuse("failed-read", errOperatorFinishApproval, "", v3sql("expires_at='unreadable'"))
	refuse("wrong-digest", errOperatorFinishApproval, "is not the one this finish made", v3sql("digest=?", strings.Repeat("0", 64)))
	refuse("wrong-challenge", errOperatorFinishApproval, "is not the one this finish made", v3sql("challenge=?", strings.Repeat("1", 64)))
	refuse("wrong-expiry", errOperatorFinishApproval, "is not the one this finish made", v3sql("expires_at=expires_at+1"))
	refuse("wrong-key", errOperatorFinishApproval, "the row says ssh:other-fixture", v3sql("approved_by='ssh:other-fixture'"))
	refuse("revoked-key", errOperatorFinishApproval, "", func() func() {
		p.exec(t, "UPDATE approvers SET revoked_at=? WHERE name='finish-operator-fixture'", card.CreatedAt+15)
		return func() { p.exec(t, "UPDATE approvers SET revoked_at=NULL WHERE name='finish-operator-fixture'") }
	})
	refuse("decision-not-approval", errOperatorFinishApproval, "not a finish approval decision", v3sql("decision_ref=?", requestRef))
	refuse("live-owner", store.ErrOperatorRunner, "", func() func() {
		p.exec(t, "UPDATE operator_runner_state SET owner=?", awaiting.Owner)
		return func() { p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce) }
	})
	refuse("episode-busy", store.ErrOperatorConflict, "", func() func() {
		held, err := store.OpenOperatorEpisodeLock(f.creds, row.Episode)
		if err != nil {
			t.Fatalf("could not hold the episode turn: %v", err)
		}
		return func() { _ = held.Close() }
	})
	refuse("episode-lock-unsafe", store.ErrOperatorConflict, "unsafe episode lock", func() func() {
		path := store.OperatorEpisodeLockPath(f.creds, row.Episode)
		if err := os.Chmod(path, 0644); err != nil {
			t.Fatal(err)
		}
		return func() {
			if err := os.Chmod(path, 0600); err != nil {
				t.Fatal(err)
			}
		}
	})
	// TestOperatorFinishPreDispatchFence: each final comparison, then a fresh review.
	git := func(args ...string) string {
		return presetGit(t, f.f.r.f, append([]string{"-C", f.path()}, args...)...)
	}
	branch := "refs/heads/" + p.start.Branch
	refuse("f6-remote", errOperatorFinishPreDispatch, "", func() func() {
		git("remote", "set-url", p.start.Remote.Name, "https://github.com/fixture/changed.git")
		return func() { git("remote", "set-url", p.start.Remote.Name, p.start.Remote.URL) }
	})
	refuse("f6-branch", errOperatorFinishPreDispatch, "", func() func() {
		git("update-ref", "refs/heads/f6-other", card.SHA)
		git("symbolic-ref", "HEAD", "refs/heads/f6-other")
		return func() {
			git("symbolic-ref", "HEAD", branch)
			git("update-ref", "-d", "refs/heads/f6-other")
		}
	})
	commit := func(subject string) func() func() {
		return func() func() {
			git("-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-q", "--allow-empty", "--no-verify", "-m", subject)
			return func() { git("update-ref", branch, card.SHA) }
		}
	}
	refuse("f6-head-same-title", errOperatorFinishPreDispatch, "", commit(r.Title))
	refuse("f6-head-new-title", errOperatorFinishPreDispatch, "", commit("another subject"))
	refuse("f6-body", errOperatorFinishPreDispatch, "", func() func() {
		saved := p.report.Writes.Written
		p.report.Writes.Written = append(slices.Clone(saved), daemon.ReportWrite{Path: "late-change.txt", Op: "write", Count: 1})
		return func() { p.report.Writes.Written = saved }
	})
	refuse("f6-report", errOperatorFinishPreDispatch, "", func() func() {
		*p.malformed = true
		return func() { *p.malformed = false }
	})
	// A concurrent writer moves the action between F6 and the reservation: the CAS refuses.
	t.Run("readback/stale-generation", func(t *testing.T) {
		before, rows := p.state(t), p.cardRows(t)
		var generation int64
		if err := f.worktreeStartRig.db.QueryRowContext(ctx, "SELECT generation FROM operator_actions WHERE id=?", row.ID).Scan(&generation); err != nil {
			t.Fatal(err)
		}
		*p.fetched = func() {
			*p.fetched = nil
			p.exec(t, "UPDATE operator_actions SET generation=generation+1 WHERE id=?", row.ID)
		}
		err := p.run()
		*p.fetched = nil
		p.exec(t, "UPDATE operator_actions SET generation=? WHERE id=?", generation, row.ID)
		if after := p.state(t); !errors.Is(err, errOperatorFinishApproval) || !errors.Is(err, store.ErrOperatorConflict) ||
			!slices.Equal(after[1:], before[1:]) || p.cardRows(t) != rows {
			t.Fatalf("stale generation: %v", err)
		}
	})

	// The last second of the card: the approval is 589 s old and the reservation lands, once.
	finishFixtureRow(t, "readback/reserved", func(t *testing.T) {
		defer at(card.ExpiresAt - 1)()
		before := p.state(t)
		if err := p.run(); err != nil {
			t.Fatalf("verified read-back did not reserve the push: %v", err)
		}
		after, err := f.db.OperatorAction(ctx, row.ID, f.now)
		reserved, journalErr := f.db.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(after))
		again, _, v3Err := f.db.VerbRequest(ctx, card.Request)
		if err != nil || journalErr != nil || v3Err != nil || after.State != "awaiting-pr-confirmation" || after.Owner != awaiting.Owner ||
			after.Generation != awaiting.Generation+1 || after.V3ID != card.Request || reserved.Push != card.Request+"@"+v3.DecisionRef ||
			reserved.Commit != j.Commit || !slices.Equal(again.Request, card.Bytes) || again.Outcome != store.VerbOutcomeApproved {
			t.Fatalf("push reservation: %+v %+v %v %v %v", after, reserved, err, journalErr, v3Err)
		}
		if now := p.state(t); !slices.Equal(now[1:], before[1:]) {
			t.Fatal("the read-back changed the commit, refs, remote or effect trace")
		}
		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted until the card expires"
		if got := reason(); got != "L"+line[1:] {
			t.Fatalf("action status: %q", got)
		}
		// QUICKSTART's printed finish-status line after a key confirms, run exactly as printed (rule 3k).
		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
		_, example, found := strings.Cut(string(docs), "<!-- operator-finish-readback-fixture -->\n```text\n")
		example, _, closed := strings.Cut(example, "\n```")
		printed := strings.NewReplacer("COMMIT-SHA", j.Commit.SHA, "REQUEST-ID", card.Request).Replace(example)
		var out, errOut syncBuffer
		if rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env); !found || !closed || printed != line ||
			rc != exitOK || !strings.Contains(out.String(), "\n"+line+"\n") || errOut.String() != "" {
			t.Fatalf("finish-status lost the verified card: rc=%d %q %q (QUICKSTART %q)", rc, &out, &errOut, example)
		}
		reservedYet = true
	})
	// The fresh reservation is not read back a second time.
	refuse("once", store.ErrOperatorMissing, "", func() func() { return at(card.CreatedAt + 30) })
	t.Run("readback/reserved-expired", func(t *testing.T) {
		defer at(card.ExpiresAt)()
		held, err := f.db.OperatorAction(ctx, row.ID, f.now)
		if err != nil {
			t.Fatal(err)
		}
		verb, found, err := f.db.VerbRequest(ctx, card.Request)
		if err != nil || !found || verb.Outcome != store.VerbOutcomeApproved {
			t.Fatalf("the real V3 decision did not persist: %+v %v", verb, err)
		}
		cas := operatorPreparationCAS(held)
		kept, err := f.db.ReadOperatorFinishJournal(ctx, cas)
		if err != nil || kept.Push != card.Request+"@"+v3.DecisionRef || kept.PushKey.Version != 1 || kept.PushPhase != "reserved" {
			t.Fatalf("the real read-back did not leave the admitted reservation: %+v %v", kept, err)
		}
		// The push and later reconciliation rows continue from this v1 reservation.
		defer p.exec(t, "UPDATE operator_actions SET state=?,owner=?,terminal_at=NULL,generation=? WHERE id=?",
			held.State, held.Owner, held.Generation, row.ID)
		repo := f.f.r.f
		wt := f.path()
		admin := presetGit(t, repo, "-C", wt, "rev-parse", "--absolute-git-dir")
		files := []string{filepath.Join(wt, ".git"), filepath.Join(admin, "HEAD"), filepath.Join(admin, "index"),
			filepath.Join(admin, "gitdir"), filepath.Join(admin, "commondir"), filepath.Join(f.home, "gh-call-log")}
		refList := func() string {
			return presetGit(t, repo, "--git-dir="+p.bare, "for-each-ref", "--format=%(refname) %(objectname)")
		}
		before, refs, disk, posts := p.state(t), refList(), finishRecordFixtureFiles(t, files...), *p.recordPosts
		_, evidence, _ := strings.Cut(p.cardRows(t), "|")
		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted until the card expires"
		var out, errOut syncBuffer
		if reason() != "L"+line[1:] || runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env) != exitOK ||
			!strings.Contains(out.String(), "\n"+line+"\n") || errOut.String() != "" {
			t.Fatalf("admitted status before runner expiry: %q %q", &out, &errOut)
		}
		if err := p.run(); err != nil {
			t.Fatalf("expiry refused the admitted reservation: %v", err)
		}
		expired, err := f.db.OperatorAction(ctx, row.ID, f.now)
		want := held
		want.State, want.Owner, want.TerminalAt, want.Generation = "expired", "", card.ExpiresAt, held.Generation+1
		_, afterEvidence, _ := strings.Cut(p.cardRows(t), "|")
		updated := operatorPreparationCAS(expired)
		got, journalErr := f.db.ReadOperatorFinishJournal(ctx, updated)
		verbAfter, found, verbErr := f.db.VerbRequest(ctx, card.Request)
		kept.CommitKey.Action, kept.PushKey.Action = updated, updated
		if err != nil || journalErr != nil || !reflect.DeepEqual(expired, want) || !reflect.DeepEqual(got, kept) ||
			evidence != afterEvidence || verbErr != nil || !found || !reflect.DeepEqual(verbAfter, verb) {
			t.Fatalf("expiry changed the wrong rows or receipts: %+v %v %v %v", expired, err, journalErr, verbErr)
		}
		after := p.state(t)
		if !slices.Equal(after[1:], before[1:]) || refList() != refs ||
			finishRecordFixtureFiles(t, files...) != disk || *p.recordPosts != posts {
			t.Fatal("expiry changed worktree, remote refs, registry, check counters or gh log")
		}

		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
		_, example, found := strings.Cut(string(docs), "<!-- operator-finish-admitted-expiry-fixture -->\n")
		command, example, commandEnd := strings.Cut(strings.TrimPrefix(example, "```sh\n"), "\n```\n\n```text\n")
		printed, _, closed := strings.Cut(example, "\n```")
		line = "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request +
			" expired after the push was admitted; no push was dispatched and the commit stays local"
		if !found || !commandEnd || !closed || command != "ailang-worldd service runner finish-status ACTION-ID" ||
			strings.NewReplacer("COMMIT-SHA", j.Commit.SHA, "REQUEST-ID", card.Request).Replace(printed) != line {
			t.Fatalf("QUICKSTART lost the expired admitted push example: %q %q", command, printed)
		}
		argv := strings.Fields(strings.ReplaceAll(command, "ACTION-ID", row.ID))
		out, errOut = syncBuffer{}, syncBuffer{}
		if rc := runServiceRunner(argv[3:], &out, &errOut, f.env); rc != exitOK ||
			!strings.Contains(out.String(), "\n"+line+"\n") || !strings.Contains(out.String(), "finish action "+row.ID+" expired\n") ||
			errOut.String() != "" {
			t.Fatalf("CLI expired admitted push status: rc=%d %q %q", rc, &out, &errOut)
		}
		var status struct{ State, Reason, ConfirmHref, PRHref string }
		path := "/surface/operator-actions/" + row.ID
		p.request("GET", path+"/status.json", nil, &status)
		html := p.request("GET", path, nil, nil)
		if !strings.Contains(html, `data-state="expired"`) || !strings.Contains(html, "L"+line[1:]) {
			t.Fatalf("expired card HTML lost the durable state and status line")
		}
		if status.State != "expired" || status.Reason != "L"+line[1:] || status.ConfirmHref != "" || status.PRHref != "" {
			t.Fatalf("card expired admitted push status: %+v", status)
		}
		if err := p.run(); !errors.Is(err, store.ErrOperatorMissing) || p.state(t) != after ||
			refList() != refs || finishRecordFixtureFiles(t, files...) != disk || *p.recordPosts != posts || reason() != status.Reason {
			t.Fatalf("expiry was offered again or changed evidence: %v", err)
		}
	})
	p.linkRow(t, "reserved", row, func() string { return "" }, func() func() { return at(card.CreatedAt + 30) })
	for _, read := range *p.objectReads {
		if !slices.Contains(*p.objects, read) {
			t.Fatalf("the runner read an unnamed world object: %s", read)
		}
	}
	if !slices.Contains(*p.objectReads, (*p.objects)[0]) || !slices.Contains(*p.objectReads, (*p.objects)[1]) {
		t.Fatalf("the read-back did not read its decision and request: %v", *p.objectReads)
	}
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (p finishRechecks) confirmFinishCard(t *testing.T, awaiting store.OperatorActionRow, card store.OperatorFinishCard) (store.VerbRequestRow, string) {
	t.Helper()
	f := p.f
	ctx := activationTestContext(t)
	// The key confirms the linked card through the real daemon route (C8b live), 10 s in.
	digest, _ := hex.DecodeString(card.Digest)
	challenge, _ := hex.DecodeString(card.Challenge)
	message, err := approval.VerbMessage([32]byte(digest), [32]byte(challenge), card.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	saved := f.now
	f.now = card.CreatedAt + 10
	p.request("POST", "/surface/confirm/"+card.Request, map[string]any{"v": 1, "digest": card.Digest, "sshsig": string(p.signVerb(message))}, nil)
	f.now = saved
	v3, ok, err := f.db.VerbRequest(ctx, card.Request)
	if err != nil || !ok || v3.Outcome != store.VerbOutcomeApproved || v3.ApprovedBy != awaiting.ApprovedBy {
		t.Fatalf("the daemon did not approve the linked card: %+v %v %v", v3, ok, err)
	}
	var decision struct{ Payload []byte }
	p.request("GET", "/v1/objects/"+v3.DecisionRef+"?payload=true", nil, &decision)
	var decided struct{ RequestRef string }
	if err := json.Unmarshal(decision.Payload, &decided); err != nil || decided.RequestRef == "" {
		t.Fatalf("decision object: %v", err)
	}
	// judge-454 N4: the runner may read exactly these two world objects, by GET only.
	*p.objects = []string{"/v1/objects/" + v3.DecisionRef, "/v1/objects/" + decided.RequestRef}
	return v3, decided.RequestRef
}

// Exercise F6 with a canonical request whose signature, scope title digest
// and actual World decision all agree, at the exact retained Git SHA.
func (p finishRechecks) titleMismatch(t *testing.T, row store.OperatorActionRow, original store.OperatorFinishCard, req approval.VerbRequest, moveHead bool) {
	t.Helper()
	ctx, f := activationTestContext(t), p.f
	scope, err := broker.ParseFinishApprovalScope(req.Scope)
	if err != nil {
		t.Fatal(err)
	}
	title, nextID := req.Title+" (changed)", "vr-0000000000000abc"
	if moveHead {
		title, nextID = req.Title+" (also moved)", "vr-0000000000000abd"
	}
	scope.TitleSHA256 = finishSHA([]byte(title))
	_, canon, err := finishVerbRequest(surfaceFinish{ep: row.Episode, sha: original.SHA, argv: req.Argv,
		scope: scope, scopeText: broker.FormatFinishApprovalScope(scope), title: title, body: req.Body,
		committer: req.Committer, protected: req.Protected})
	if err != nil {
		t.Fatal(err)
	}
	card := original
	card.Request, card.Bytes = nextID, canon
	card.Digest, card.Challenge = finishSHA(canon), finishSHA([]byte(card.Request))
	const link = "UPDATE operator_action_steps SET identity=?,receipt=? WHERE action_id=? AND kind='v3-card'"
	const action = "UPDATE operator_actions SET v3_id=? WHERE id=?"
	put := func(t *testing.T, c store.OperatorFinishCard) {
		t.Helper()
		if err := runnerWrite(f.creds, func(db *store.Credentials) error {
			return db.PutVerbRequest(ctx, c.Row(row.Episode), c.CreatedAt)
		}); err != nil {
			t.Fatal(err)
		}
	}
	p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", original.Request)
	p.exec(t, link, card.Request, recordFixtureJSON(t, card), row.ID)
	p.exec(t, action, card.Request, row.ID)
	put(t, card)
	objects, reads, now := *p.objects, *p.objectReads, f.now
	defer func() {
		*p.objects, *p.objectReads, f.now = objects, reads, now
		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", card.Request)
		p.exec(t, link, original.Request, recordFixtureJSON(t, original), row.ID)
		p.exec(t, action, original.Request, row.ID)
		put(t, original)
	}()
	row.V3ID = card.Request
	p.confirmFinishCard(t, row, card)
	f.now = card.CreatedAt + 20
	repo, wt := f.f.r.f, f.path()
	git := func(args ...string) string { return presetGit(t, repo, append([]string{"-C", wt}, args...)...) }
	if git("rev-parse", "HEAD") != original.SHA || git("log", "-1", "--format=%s", "HEAD") != req.Title {
		t.Fatal("title mismatch requires the exact retained HEAD and original title")
	}
	ref := "refs/heads/" + p.start.Branch
	if moveHead {
		git("update-ref", ref, p.start.Base.SHA, original.SHA)
		defer git("update-ref", ref, original.SHA, p.start.Base.SHA)
		if git("log", "-1", "--format=%s", "HEAD") == title {
			t.Fatal("double witness needs a different title at the moved HEAD")
		}
	}
	admin := git("rev-parse", "--absolute-git-dir")
	files := []string{filepath.Join(wt, ".git"), filepath.Join(admin, "HEAD"),
		filepath.Join(admin, "index"), filepath.Join(admin, "commondir"), filepath.Join(admin, "gitdir")}
	refs := func() string {
		return presetGit(t, repo, "--git-dir="+p.bare, "for-each-ref", "--format=%(refname) %(objectname)")
	}
	status := "/surface/operator-actions/" + row.ID + "/status.json"
	before, steps, disk, remote, projected, gh := p.state(t), p.cardRows(t), finishRecordFixtureFiles(t, files...), refs(),
		p.request("GET", status, nil, nil), serviceFileHash(filepath.Join(f.home, "gh-call-log"))
	err = p.run()
	if !errors.Is(err, errOperatorFinishPreDispatch) || finishRefusal(err) != errOperatorFinishPreDispatch.Error() ||
		p.state(t) != before || p.cardRows(t) != steps || finishRecordFixtureFiles(t, files...) != disk || refs() != remote ||
		p.request("GET", status, nil, nil) != projected || serviceFileHash(filepath.Join(f.home, "gh-call-log")) != gh {
		t.Fatalf("signed title mismatch changed state or escaped F6: %v", err)
	}
}
