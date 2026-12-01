package main

// Row 243 V4 S10b M2 (design §4.3 F1 step 3, §3.3 finish body and PR prompt, §5.4
// TestOperatorFinishCardWriteRefusal and TestOperatorFinishCardRestart): the runner issues the
// linked V3 card for the route's own committed action. Every refusal keeps the commit, the eight-
// part state and the V3 table; the card is linked before its row is put, and a lost row is re-put
// from the frozen bytes only, while fresh.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
)

// cardRows is the V3 and link witness beside p.state: the action's state, generation and v3_id,
// every v3-card step, every verb_requests row and (S10c) every push reservation.
func (p finishRechecks) cardRows(t *testing.T) string {
	t.Helper()
	ctx, stop := p.f.env.operatorContext(activationTestBudget)
	defer stop()
	var out string
	if err := p.f.worktreeStartRig.db.QueryRowContext(ctx, `SELECT
  (SELECT group_concat(state||generation||quote(v3_id), ';') FROM operator_actions WHERE kind='finish') || '|' ||
  coalesce((SELECT group_concat(identity||hex(receipt), ';') FROM operator_action_steps WHERE kind='v3-card'), '') || '|' ||
  coalesce((SELECT group_concat(request_id||hex(request)||challenge||expires_at||quote(outcome), ';') FROM verb_requests), '') || '|' ||
  coalesce((SELECT group_concat(identity||phase||version||quote(owner), ';') FROM operator_action_steps WHERE kind='push'), '')`).Scan(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

func (p finishRechecks) card(t *testing.T, row store.OperatorActionRow, j store.OperatorFinishJournal, reason func() string) {
	t.Helper()
	f := p.f
	ctx := activationTestContext(t)
	// Undo recovery's commit-failed probe: the committed action of the local hand-off.
	original, _ := json.Marshal(j.Commit)
	p.exec(t, "UPDATE operator_action_steps SET phase='observed',version=?,receipt=? WHERE action_id=? AND kind='commit'",
		j.CommitKey.Version, original, row.ID)
	draws := 0
	f.env.terminal.random = func(b []byte) error {
		draws++
		for i := range b {
			b[i] = byte(draws*16 + i)
		}
		return nil
	}
	// judge-453 B1: the local commit was the previous runner process's. Each restart below is a new
	// process: a new nonce in the live heartbeat. The action keeps its recorded (claim) owner.
	claimOwner := row.Owner
	restart := func(nonce string) {
		p.exec(t, "UPDATE operator_runner_state SET owner=?", nonce)
		f.h.Owner.Nonce = nonce
	}
	restart("restarted-runner-1")
	refuse := func(name string, want error, text string, wantDraws int, setup func() func()) {
		t.Helper()
		t.Run("card/"+name, func(t *testing.T) {
			undo := setup()
			before, rows := p.state(t), p.cardRows(t)
			beforeDraws := draws
			err := p.run()
			after, afterRows := p.state(t), p.cardRows(t)
			undo()
			if !errors.Is(err, want) || !strings.Contains(fmt.Sprint(err), text) || after != before || afterRows != rows {
				t.Fatalf("%s: %v, want %v with the commit, link and V3 rows unchanged", name, err, want)
			}
			if delta := draws - beforeDraws; delta != wantDraws {
				t.Fatalf("refusal drew randomness %d times, want %d", delta, wantDraws)
			}
		})
	}
	nothing := func() func() { return func() {} }
	refuse("too-large", errOperatorFinishCard, "at most 131072", 0, func() func() {
		// Each of the body's capped sections fills with bytes JSON spells as six: the 60,000-byte
		// body passes V9 and its canonical request exceeds MaxVerbRequestBytes (V10).
		saved, calls := p.report.Writes.Written, p.report.CallsByTool
		p.report.Writes.Written, p.report.CallsByTool = nil, map[string]int{}
		for i := 0; i < 200; i++ {
			name := fmt.Sprintf("%03d-", i) + strings.Repeat("\x01", 200)
			p.report.Writes.Written = append(p.report.Writes.Written, daemon.ReportWrite{Path: name, Op: "write", Count: 1})
			p.report.CallsByTool[name] = 1
		}
		return func() { p.report.Writes.Written, p.report.CallsByTool = saved, calls }
	})
	entropy := func(fail int) func() func() {
		return func() func() {
			saved, calls := f.env.terminal.random, 0
			f.env.terminal.random = func(b []byte) error {
				if calls++; calls == fail {
					return errors.New("fixture entropy failure")
				}
				return saved(b)
			}
			if fail == 0 {
				f.env.terminal.random = nil
			}
			return func() { f.env.terminal.random = saved }
		}
	}
	refuse("entropy-id", errOperatorFinishCard, "no randomness", 0, entropy(1))
	refuse("entropy-challenge", errOperatorFinishCard, "no randomness", 1, entropy(2))
	refuse("entropy-absent", errOperatorFinishCard, "no randomness", 0, entropy(0))
	refuse("busy-store", errOperatorFinishCard, "writer", 2, func() func() {
		held, err := store.OpenCredentials(f.creds)
		if err != nil {
			t.Fatal(err)
		}
		return func() { _ = held.Close() }
	})
	refuse("episode-busy", store.ErrOperatorConflict, "", 0, func() func() {
		held, err := store.OpenOperatorEpisodeLock(f.creds, row.Episode)
		if err != nil {
			t.Fatalf("could not hold the episode turn: %v", err)
		}
		return func() { _ = held.Close() }
	})
	refuse("episode-lock-unsafe", store.ErrOperatorConflict, "unsafe episode lock", 0, func() func() {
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
	refuse("manifest-remote", approval.ErrNotVerified, "", 0, func() func() {
		saved := f.c.FinishRemotes
		f.c.FinishRemotes = nil
		return func() { f.c.FinishRemotes = saved }
	})
	refuse("github-tools", operatorGitHubAuth(2), "", 0, func() func() {
		gh := filepath.Join(f.c.ToolDirs[0], "gh")
		saved := f.c.Executables[gh]
		delete(f.c.Executables, gh)
		return func() { f.c.Executables[gh] = saved }
	})
	refuse("forged-approver", approval.ErrNotVerified, "", 0, func() func() {
		p.exec(t, "UPDATE operator_actions SET approved_by='ssh:forged' WHERE id=?", row.ID)
		return func() { p.exec(t, "UPDATE operator_actions SET approved_by=? WHERE id=?", row.ApprovedBy, row.ID) }
	})
	// Never take a live runner's action: here the claim's own process holds the live heartbeat.
	refuse("live-claim-owner", store.ErrOperatorRunner, "", 2, func() func() {
		p.exec(t, "UPDATE operator_runner_state SET owner=?", claimOwner)
		return func() { p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce) }
	})
	refuse("replaced-runner", store.ErrOperatorRunner, "", 2, func() func() {
		p.exec(t, "UPDATE operator_runner_state SET owner='replaced'")
		return func() { p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce) }
	})
	refuse("heartbeat-unreadable", store.ErrOperatorRunner, "", 2, func() func() {
		var seen int64
		if err := f.worktreeStartRig.db.QueryRowContext(ctx, "SELECT seen_at FROM operator_runner_state").Scan(&seen); err != nil {
			t.Fatal(err)
		}
		p.exec(t, "UPDATE operator_runner_state SET seen_at='unreadable'")
		return func() { p.exec(t, "UPDATE operator_runner_state SET seen_at=?", seen) }
	})
	refuse("github-auth", operatorGitHubAuth(3), "", 0, func() func() {
		gh := filepath.Join(f.c.ToolDirs[0], "gh")
		saved := readStartFixtureFile(t, gh)
		writeFinishTestTool(t, &f.c, f.c.ToolDirs[0], "gh", "exit 7\n")
		return func() {
			seedStartFixtureFile(t, gh, saved)
			f.c.Executables[gh] = serviceFileHash(gh)
		}
	})
	refuse("start-missing", errOperatorFinishUncertain, "", 0, func() func() {
		p.exec(t, "DELETE FROM episode_starts WHERE episode=?", row.Episode)
		return func() {
			p.exec(t, "INSERT INTO episode_starts(episode,start_json) VALUES (?,?)", row.Episode, string(p.startWire))
		}
	})
	refuse("commit-receipt-bad", errOperatorFinishUncertain, "", 0, func() func() {
		bad, _ := json.Marshal(store.OperatorFinishLocalCommit{State: store.OperatorLocalCommitDone, SHA: "HEAD"})
		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='commit'", bad, row.ID)
		return func() {
			p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='commit'", original, row.ID)
		}
	})
	refuse("start-changed", errOperatorFinishUncertain, "", 0, func() func() {
		changed := *p.start
		changed.Base.Branch = "elsewhere"
		p.setStart(t, &changed)
		return func() { p.setStart(t, p.start) }
	})
	refuse("journal-renamed", errOperatorFinishJournalBody, "", 0, func() func() {
		renamed, _ := json.Marshal(store.OperatorFinishCheck{Name: "renamed", Result: j.Checks[0].Result, Ref: j.Checks[0].Ref, Entry: j.Checks[0].Entry})
		passed, _ := json.Marshal(j.Checks[0])
		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='checks'", renamed, row.ID)
		return func() {
			p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='checks'", passed, row.ID)
		}
	})
	refuse("report-unreadable", errOperatorFinishEligibility, "", 0, func() func() {
		*p.malformed = true
		return func() { *p.malformed = false }
	})
	refuse("report-episode", errOperatorFinishEligibility, "", 0, func() func() {
		p.report.Episode = "other"
		return func() { p.report.Episode = row.Episode }
	})
	refuse("body-scrub", errOperatorFinishCard, "bearer credential shape", 0, func() func() {
		saved := p.report.Writes.Written
		p.report.Writes.Written = append(slices.Clone(saved), daemon.ReportWrite{Path: "bearer fixture", Op: "write", Count: 1})
		return func() { p.report.Writes.Written = saved }
	})
	// S10c (judge-453 m3-link-err): only the link fails, because a concurrent writer moved the
	// action while the card was frozen. The put must not run: the V3 table, the action and the
	// commit are unchanged, so no unlinked standalone card exists.
	t.Run("card/link-conflict", func(t *testing.T) {
		saved := draws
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
		// The test's own generation writes rewrite the credentials file (state[0]); the action,
		// step and V3 rows (cardRows) and every other witness must be unchanged.
		if after := p.state(t); !errors.Is(err, errOperatorFinishCard) || !errors.Is(err, store.ErrOperatorConflict) ||
			draws != saved+2 || !slices.Equal(after[1:], before[1:]) || p.cardRows(t) != rows {
			t.Fatalf("link conflict: %v after %d draws", err, draws-saved)
		}
		draws = saved
	})
	// S10c (judge-453 Protected): a manifest naming a protected path freezes it into the card's
	// Protected field, prompt and body. No claim admits one (operator_finish_runner.go), so the
	// freeze is driven directly on the committed action; nothing is written.
	t.Run("card/protected-freeze", func(t *testing.T) {
		saved, rows := draws, p.cardRows(t)
		defer func() { draws = saved }()
		a, m, _, err := finishManifestForRow(f.c, row)
		if err != nil {
			t.Fatal(err)
		}
		auth, err := planOperatorFinishAuth(f.c, m.Remote.URL)
		if err != nil {
			t.Fatal(err)
		}
		m.Protected = []string{"protected/fixture.txt"}
		frozen, err := f.env.freezeFinishCard(ctx, f.c, f.db, row, a, m, auth.Repo, false, f.now)
		r, decodeErr := approval.DecodeVerb(frozen.Bytes)
		checks, _ := operatorFinishBodyChecks(j.Checks, p.start.Checks)
		body, renderErr := renderReportMarkdown(*p.report, f.c.World, reportAdditions{Checks: checks, Commit: j.Commit.SHA,
			Protected: m.Protected, Finish: true})
		if err != nil || decodeErr != nil || renderErr != nil || !slices.Equal(r.Protected, m.Protected) || r.Body != body ||
			!strings.Contains(r.Body, "Protected paths changed: protected/fixture.txt") ||
			!strings.Contains(r.Prompt, "protected/fixture.txt") || p.cardRows(t) != rows {
			t.Fatalf("protected freeze: %v %v %v %+v", err, decodeErr, renderErr, r.Protected)
		}
	})

	// Issue after the preparation proof expired: the commit is durable, so the signed deadline
	// proves what was approved, and the card carries its own key's expiry (design §4.3 step 4).
	now := f.now
	f.now = row.ExpiresAt
	t.Cleanup(func() { f.now = now })
	cas := operatorPreparationCAS(row)

	// judge-453 N1: another live request for the episode is pending. The link lands and the put is
	// refused in its own transaction, so the competitor is not superseded; the action awaits with
	// its frozen card and no row.
	const competitor = "vr-000000000000c0de"
	insertV3 := func(id, ep string, created, expires int64) {
		sum := sha256.Sum256([]byte(id))
		p.exec(t, "INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at) VALUES (?,?,?,?,?,?,?)",
			id, []byte(id), hex.EncodeToString(sum[:]), strings.Repeat("0", 64), ep, created, expires)
	}
	outcome := func(id string) string {
		var got string
		if err := f.worktreeStartRig.db.QueryRowContext(ctx, "SELECT coalesce(outcome,'pending') FROM verb_requests WHERE request_id=?", id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	insertV3(competitor, row.Episode, f.now, f.now+600)
	issuedDraws := draws + 2
	if err := p.run(); !errors.Is(err, errOperatorFinishCard) || !errors.Is(err, store.ErrVerbRequestCompetitor) || outcome(competitor) != "pending" || draws != issuedDraws {
		t.Fatalf("first issuance beside a pending request: %v, competitor %s, draws %d", err, outcome(competitor), draws)
	}
	p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", competitor)

	// V3 cap: the next turn's re-put is refused, so the action still awaits with its frozen card
	// and no row; the turn after re-puts that card once the table has room.
	var fill []string
	for i := 0; i < store.MaxPendingVerbRequests; i++ {
		id := fmt.Sprintf("vr-%016x", 0xf000+i)
		insertV3(id, fmt.Sprintf("fill-%02d", i), f.now, f.now+600)
		fill = append(fill, id)
	}
	before := p.state(t)
	if err := p.run(); !errors.Is(err, errOperatorFinishCard) || !errors.Is(err, store.ErrTooManyPendingVerbRequests) {
		t.Fatalf("V3 cap: %v", err)
	}
	awaiting, err := f.db.OperatorAction(ctx, row.ID, f.now)
	cas.Generation++
	frozen, cardErr := f.db.OperatorFinishCard(ctx, cas)
	if err != nil || cardErr != nil || awaiting.State != "awaiting-pr-confirmation" || awaiting.V3ID != frozen.Request ||
		awaiting.Generation != row.Generation+1 || awaiting.Owner != row.Owner || frozen.SHA != j.Commit.SHA || draws != issuedDraws {
		t.Fatalf("V3 cap lost the awaiting record: %+v %+v %v %v draws=%d", awaiting, frozen, err, cardErr, draws)
	}
	if _, ok, err := f.db.VerbRequest(ctx, frozen.Request); ok || err != nil {
		t.Fatalf("V3 cap stored the card: %v %v", ok, err)
	}
	if after := p.state(t); !slices.Equal(after[1:], before[1:]) {
		t.Fatal("V3 cap changed the commit, refs or remote")
	}
	for _, id := range fill {
		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", id)
	}
	// S10d: a linked card that is not stored yet has no confirm link, nor does a standalone
	// request for the same episode.
	none := func() string { return "" }
	p.linkRow(t, "not-issued", row, none, nothing)
	p.linkRow(t, "standalone", row, none, func() func() {
		insertV3("vr-000000000000beef", row.Episode, f.now, f.now+600)
		return func() { p.exec(t, "DELETE FROM verb_requests WHERE request_id='vr-000000000000beef'") }
	})
	if err := p.run(); err != nil {
		t.Fatalf("restart did not re-put the frozen card: %v", err)
	}
	v3, ok, err := f.db.VerbRequest(ctx, frozen.Request)
	if err != nil || !ok || !slices.Equal(v3.Request, frozen.Bytes) || v3.Digest != frozen.Digest || v3.Challenge != frozen.Challenge ||
		v3.CreatedAt != frozen.CreatedAt || v3.ExpiresAt != frozen.ExpiresAt || v3.EpisodeID != row.Episode || draws != issuedDraws {
		t.Fatalf("re-put is not the frozen card: %+v %v %v draws=%d", v3, ok, err, draws)
	}

	// S10d: the issued card's confirm link, to its last second; never another action's request, a
	// malformed id, a changed row or a non-awaiting action.
	link := func() string { return "/surface/confirm/" + frozen.Request }
	p.linkRow(t, "issued", row, link, nothing)
	p.linkRow(t, "last-second", row, link, func() func() {
		at := f.now
		f.now = frozen.ExpiresAt - 1
		return func() { f.now = at }
	})
	p.linkRow(t, "expired", row, none, func() func() {
		at := f.now
		f.now = frozen.ExpiresAt
		return func() { f.now = at }
	})
	p.linkRow(t, "other-card", row, none, func() func() {
		p.exec(t, `INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at)
			SELECT 'vr-00000000000000ab', request, digest, challenge, 'other-episode', created_at, expires_at FROM verb_requests WHERE request_id=?`, frozen.Request)
		p.exec(t, "UPDATE operator_actions SET v3_id='vr-00000000000000ab' WHERE id=?", row.ID)
		return func() {
			p.exec(t, "UPDATE operator_actions SET v3_id=? WHERE id=?", frozen.Request, row.ID)
			p.exec(t, "DELETE FROM verb_requests WHERE request_id='vr-00000000000000ab'")
		}
	})
	p.linkRow(t, "malformed-id", row, none, func() func() { return p.forgeCardID(t, row, frozen, "vr-0123456789ABCDEF") })
	p.linkRow(t, "well-formed-id", row, func() string { return "/surface/confirm/vr-0123456789abcdef" }, func() func() {
		return p.forgeCardID(t, row, frozen, "vr-0123456789abcdef")
	})
	p.linkRow(t, "row-bytes", row, none, func() func() {
		p.exec(t, "UPDATE verb_requests SET request=x'00' WHERE request_id=?", frozen.Request)
		return func() {
			p.exec(t, "UPDATE verb_requests SET request=? WHERE request_id=?", frozen.Bytes, frozen.Request)
		}
	})
	p.linkRow(t, "row-superseded", row, none, func() func() {
		p.exec(t, "UPDATE verb_requests SET consumed_at=?, outcome='superseded' WHERE request_id=?", frozen.CreatedAt+5, frozen.Request)
		return func() {
			p.exec(t, "UPDATE verb_requests SET consumed_at=NULL, outcome=NULL WHERE request_id=?", frozen.Request)
		}
	})
	p.linkRow(t, "row-unreadable", row, none, func() func() {
		p.exec(t, "UPDATE verb_requests SET expires_at='unreadable' WHERE request_id=?", frozen.Request)
		return func() {
			p.exec(t, "UPDATE verb_requests SET expires_at=? WHERE request_id=?", frozen.ExpiresAt, frozen.Request)
		}
	})
	p.linkRow(t, "not-awaiting", row, none, func() func() {
		p.exec(t, "UPDATE operator_actions SET state='uncertain' WHERE id=?", row.ID)
		return func() { p.exec(t, "UPDATE operator_actions SET state='awaiting-pr-confirmation' WHERE id=?", row.ID) }
	})
	// The card is the canonical V3 request of the actual commit and body (§1.5 premises 1-4).
	t.Run("card/issued", func(t *testing.T) {
		r, err := approval.DecodeVerb(frozen.Bytes)
		if err != nil || r.Validate() != nil || frozen.CreatedAt != row.ExpiresAt || frozen.ExpiresAt != frozen.CreatedAt+600 {
			t.Fatalf("frozen bytes or lifetime: %v %+v", err, frozen)
		}
		subject := presetGit(t, f.f.r.f, "-C", f.path(), "log", "-1", "--format=%s", j.Commit.SHA)
		if r.Title != subject || r.Committer == "" || len(r.Protected) != 0 {
			t.Fatalf("card title %q, commit subject %q", r.Title, subject)
		}
		scope, err := broker.ParseFinishApprovalScope(r.Scope)
		action, actionErr := approval.DecodeOperatorAction(awaiting.Action)
		if err != nil || actionErr != nil || scope.SHA != j.Commit.SHA || scope.Head != p.start.Branch || scope.Base != p.start.Base.Branch ||
			scope.Remote != p.start.Remote.URL || !scope.CreateLabel || scope.Draft == action.Options.Ready || scope.ExpiresAt != frozen.CreatedAt+900 ||
			scope.BodySHA256 != finishSHA([]byte(r.Body)) || scope.TitleSHA256 != finishSHA([]byte(r.Title)) ||
			!slices.Equal(r.Argv, operatorFinishVerbArgv(row.Episode, action.Options)) || r.Episode != row.Episode {
			t.Fatalf("card scope or argv: %+v %+v %v %v", scope, r.Argv, err, actionErr)
		}
		checks, _ := operatorFinishBodyChecks(j.Checks, p.start.Checks)
		body, err := renderReportMarkdown(*p.report, f.c.World, reportAdditions{Checks: checks, Commit: j.Commit.SHA, Finish: true})
		if err != nil || r.Body != body || !strings.Contains(r.Prompt, "label: ailang-world (will be created)") {
			t.Fatalf("card body is not the terminal's render of the journal: %v", err)
		}
		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + frozen.Request + " issued at /surface/confirm/" + frozen.Request + "; the runner reads it back after a key confirms it"
		if got := reason(); got != "L"+line[1:] {
			t.Fatalf("action status: %q", got)
		}
		// QUICKSTART's printed finish-status line, run exactly as printed (rule 3k).
		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
		_, example, found := strings.Cut(string(docs), "<!-- operator-finish-card-fixture -->\n```text\n")
		example, _, closed := strings.Cut(example, "\n```")
		printed := strings.NewReplacer("COMMIT-SHA", j.Commit.SHA, "REQUEST-ID", frozen.Request).Replace(example)
		var out, errOut syncBuffer
		if rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env); !found || !closed || printed != line ||
			rc != exitOK || !strings.Contains(out.String(), "\n"+line+"\n") || errOut.String() != "" {
			t.Fatalf("finish-status lost the issued card: rc=%d %q %q (QUICKSTART %q)", rc, &out, &errOut, example)
		}
	})
	refuse("replay", store.ErrOperatorMissing, "", 0, nothing)
	// judge-453 B1 window 2 and the put's own clock: a new process re-puts the absent row from the
	// frozen card at its current time, so a competitor that has since expired is superseded.
	t.Run("card/restart-expired-competitor", func(t *testing.T) {
		at := f.now
		f.now = frozen.CreatedAt + 60
		defer func() { f.now = at }()
		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
		insertV3("vr-000000000000c0df", row.Episode, frozen.CreatedAt-10, frozen.CreatedAt+30)
		restart("restarted-runner-2")
		if err := p.run(); err != nil {
			t.Fatalf("a new runner did not re-put the frozen card: %v", err)
		}
		again, ok, err := f.db.VerbRequest(ctx, frozen.Request)
		if err != nil || !ok || !slices.Equal(again.Request, v3.Request) || again.Challenge != v3.Challenge || outcome("vr-000000000000c0df") != "superseded" {
			t.Fatalf("re-put after restart: %+v %v %v, expired competitor %s", again, ok, err, outcome("vr-000000000000c0df"))
		}
	})
	refuse("live-owner-not-stolen", store.ErrOperatorRunner, "", 0, func() func() {
		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
		p.exec(t, "UPDATE operator_runner_state SET owner=?", claimOwner)
		return func() {
			p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce)
			insertRow := "INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at) VALUES (?,?,?,?,?,?,?)"
			p.exec(t, insertRow, v3.RequestID, v3.Request, v3.Digest, v3.Challenge, v3.EpisodeID, v3.CreatedAt, v3.ExpiresAt)
		}
	})
	refuse("receipt-forged", store.ErrOperatorConflict, "", 0, func() func() {
		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
		other := frozen
		other.Request = "vr-00000000000000ff"
		forged, _ := json.Marshal(other)
		receipt, _ := json.Marshal(frozen)
		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='v3-card'", forged)
		return func() {
			p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='v3-card'", receipt)
			p.exec(t, "INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at) VALUES (?,?,?,?,?,?,?)",
				v3.RequestID, v3.Request, v3.Digest, v3.Challenge, v3.EpisodeID, v3.CreatedAt, v3.ExpiresAt)
		}
	})
	// S10d (judge-454 N1): a card whose row a restart lost is never re-put after its expiry; the
	// action expires with it and keeps its commit.
	p.expiry(t, "card/restart-expired", row, j, reason, func() func() {
		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
		return func() {
			p.exec(t, "INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at) VALUES (?,?,?,?,?,?,?)",
				v3.RequestID, v3.Request, v3.Digest, v3.Challenge, v3.EpisodeID, v3.CreatedAt, v3.ExpiresAt)
		}
	})
	t.Run("card/restart-absent-row", func(t *testing.T) {
		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
		restart("restarted-runner-3")
		if err := p.run(); err != nil {
			t.Fatalf("absent row: %v", err)
		}
		again, ok, err := f.db.VerbRequest(ctx, frozen.Request)
		if err != nil || !ok || !slices.Equal(again.Request, v3.Request) || again.Challenge != v3.Challenge || again.ExpiresAt != v3.ExpiresAt || draws != issuedDraws {
			t.Fatalf("absent row was not re-put from the frozen card: %+v %v %v", again, ok, err)
		}
	})
}
