package main

// Row 243 V4 S11 M1 (design §3.3 Git push, §4.3 F1 steps 4-5, §6 TOCTOU, crash/double runner,
// judge-454 N2): after the read-back reserved the push, the runner's own turn (runFinishTurn) reads
// the exact remote ref, re-runs F6, records the dispatch write-ahead before the card's expiry, pushes
// exactly card.SHA non-force to the route rig's bare remote and records the receipt. Every refusal
// writes nothing: the bare remote's refs, the fake git push log, the eight-part state and the card,
// V3 and push rows are byte-identical before and after.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/sunholo-data/ailang-world/host/store"
)

// The push child's synchronous witness uses an independent open description.
func TestOperatorFinishPushChildLock(t *testing.T) {
	if len(os.Args) < 4 || os.Args[len(os.Args)-3] != "--finish-push-lock" {
		t.Skip("only invoked inside the fake push")
	}
	lock, err := store.OpenOperatorEpisodeLock(os.Args[len(os.Args)-2], os.Args[len(os.Args)-1])
	if lock != nil {
		_ = lock.Close()
	}
	if !errors.Is(err, syscall.EWOULDBLOCK) {
		t.Fatalf("episode lock was not held during git push: %v", err)
	}
}

func (p finishRechecks) push(t *testing.T, row store.OperatorActionRow, j store.OperatorFinishJournal, reason func() string, ready bool) {
	t.Helper()
	f := p.f
	repo := f.f.r.f
	ctx := activationTestContext(t)
	awaiting, err := f.db.OperatorAction(ctx, row.ID, f.now)
	if err != nil {
		t.Fatal(err)
	}
	card, err := f.db.OperatorFinishCard(ctx, operatorPreparationCAS(awaiting))
	if err != nil {
		t.Fatal(err)
	}
	branch := p.start.Branch
	pushLog := filepath.Join(f.home, "git-push-log")
	readWitness := filepath.Join(f.home, "git-expiry-read")
	witness := filepath.Join(f.home, "push-lock-witness")
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	checkLock := "GORACE=atexit_sleep_ms=0 " + shellQuote(binary) + " -test.run='^TestOperatorFinishPushChildLock$' -- --finish-push-lock " +
		shellQuote(f.c.Credentials) + " " + shellQuote(row.Episode) + " > " + shellQuote(witness) + " 2>&1 || exit 97; "
	race := filepath.Join(f.home, "push-race")
	other := presetGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "--git-dir="+p.bare, "commit-tree", "-m", "not an ancestor", presetGit(t, repo, "--git-dir="+p.bare, "rev-parse", "HEAD^{tree}"))
	// The fake git maps the approved remote to the bare repository for exact ref reads and pushes,
	// logs each push's argv, and (push-race) moves the ref after the runner's read.
	writeFinishTestTool(t, &f.c, f.c.ToolDirs[0], "git", "for arg; do case \"$arg\" in fetch|clone|pull|send-pack|fetch-pack|receive-pack|upload-pack|remote|submodule) touch "+shellQuote(p.trace)+"; exit 96;; esac; done\n"+
		"case \" $* \" in *' ls-remote --symref '*) exec "+shellQuote(repo.git)+" --git-dir=/dev/null ls-remote --symref -- "+shellQuote(p.bare)+" HEAD;;\n"+
		"*' ls-remote --heads '*|*' push '*)\n"+
		"  case \" $* \" in *' ls-remote --heads '*) if [ -e "+shellQuote(readWitness+".enabled")+" ]; then printf '%s\\n' \"$*\" >> "+shellQuote(readWitness)+"; fi;; esac\n"+
		"  case \" $* \" in *' push '*) printf '%s\\n' \"$*\" >> "+shellQuote(pushLog)+"; if [ -e "+shellQuote(witness+".enabled")+" ]; then "+checkLock+" fi; if [ -e "+shellQuote(race)+" ]; then "+shellQuote(repo.git)+" --git-dir="+shellQuote(p.bare)+" update-ref refs/heads/"+branch+" "+other+"; fi;; esac\n"+
		"  n=$#; for a; do [ \"$a\" = "+shellQuote(fixtureFinishRemote)+" ] && a="+shellQuote(p.bare)+"; set -- \"$@\" \"$a\"; done; shift \"$n\"; exec "+shellQuote(repo.git)+" \"$@\";;\n"+
		"esac\n"+
		"case \" $* \" in *' update-ref --no-deref HEAD '*) if [ -e "+shellQuote(filepath.Join(f.home, "ignore-detach"))+" ]; then exit 0; fi;; esac\n"+
		"for arg; do case \"$arg\" in commit-tree|update-ref|read-tree) printf '%s\\n' \"$arg\" >> "+shellQuote(p.effectTrace)+";; esac; done\n"+
		"exec "+shellQuote(repo.git)+" \"$@\"\n")
	// The installed runner record pins the new fake git, as newFinishRoute's does.
	paths := f.env.runnerPaths()
	config, err := json.Marshal(f.c)
	if err != nil || f.env.atomic(paths.Record, config, 0600) != nil || f.env.atomic(paths.Plist, []byte(runnerPlist(paths, f.c, config)), 0600) != nil {
		t.Fatal(err)
	}
	turn := func() error { return f.env.runFinishTurn(f.c, &f.h, f.src, nil, nil) }
	refs := func() string {
		return presetGit(t, repo, "--git-dir="+p.bare, "for-each-ref", "--format=%(refname) %(objectname)") + "\n"
	}
	// The rig's bare remote is a clone taken after the start, so it holds the episode branch at the
	// base; the approved remote has no such branch until the push.
	presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch)
	pushes := func() string {
		raw, err := os.ReadFile(pushLog)
		if errors.Is(err, os.ErrNotExist) {
			return ""
		}
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	at := func(now int64) func() {
		saved := f.now
		f.now = now
		return func() { f.now = saved }
	}
	if ready {
		defer at(card.CreatedAt + 30)()
		if err := turn(); err != nil {
			t.Fatalf("ready card push: %v", err)
		}
		p.remoteFinish(t, awaiting, card, turn, pushes, refs, reason, true)
		return
	}
	setRef := func(sha string) func() {
		presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "refs/heads/"+branch, sha)
		return func() { presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch) }
	}
	dispatched := func() func() {
		p.exec(t, "UPDATE operator_action_steps SET version=2 WHERE kind='push'")
		return func() { p.exec(t, "UPDATE operator_action_steps SET version=1 WHERE kind='push'") }
	}
	verified := "Local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted until the card expires"
	unproven := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; push dispatched; outcome unproven, checking the remote without another push"
	cardUnproven := "L" + unproven[1:]
	assertRefusal := func(t *testing.T, name string, want error, line string, run func() error) {
		t.Helper()
		before, rows, remote, log := p.state(t), p.cardRows(t), refs(), pushes()
		wantRemedy := want.Error()
		var busy operatorFinishBusy
		if errors.As(want, &busy) {
			wantRemedy = "operator finish blocked; inspect action status and durable evidence"
		}
		err := run()
		if !errors.Is(err, want) || p.state(t) != before || p.cardRows(t) != rows || refs() != remote || pushes() != log ||
			want != store.ErrOperatorMissing && finishRefusal(err) != wantRemedy || reason() != line {
			t.Fatalf("%s: %v, want %v with no remote write and nothing recorded (%q)", name, err, want, reason())
		}
	}
	refuse := func(name string, want error, setup func() func()) {
		t.Helper()
		t.Run("push/"+name, func(t *testing.T) {
			defer setup()()
			assertRefusal(t, name, want, verified, turn)
		})
	}
	fresh := func() func() { return at(card.CreatedAt + 30) }
	// A reserved push's own deadline: an expired card is never selected for dispatch.
	t.Run("push/expired", func(t *testing.T) {
		defer at(card.ExpiresAt)()
		assertRefusal(t, "expired", store.ErrOperatorMissing, verified, func() error {
			return f.env.pushFinish(ctx, f.c, f.h, f.src)
		})
	})
	// The card expires while F6 reads the report: the write-ahead dispatch refuses (N2).
	refuse("expires-at-dispatch", errOperatorFinishApproval, func() func() {
		undo := fresh()
		*p.fetched = func() { f.now = card.ExpiresAt }
		return func() { *p.fetched = nil; undo() }
	})
	// The approved branch exists on the remote at another commit (here the base, an ancestor).
	refuse("remote-moved", errOperatorFinishRemoteMoved, func() func() {
		undo, unset := fresh(), setRef(p.start.Base.SHA)
		return func() { unset(); undo() }
	})
	// F6 at dispatch: the worktree's remote changed after the confirmation.
	refuse("pre-dispatch-fence", errOperatorFinishPreDispatch, func() func() {
		undo := fresh()
		presetGit(t, repo, "remote", "set-url", p.start.Remote.Name, "https://github.com/fixture/changed.git")
		return func() { presetGit(t, repo, "remote", "set-url", p.start.Remote.Name, p.start.Remote.URL); undo() }
	})
	t.Run("push/foreign-start-remote", func(t *testing.T) {
		defer fresh()()
		defer dispatched()()
		presetGit(t, repo, "push", "-q", p.bare, card.SHA+":refs/heads/"+branch)
		defer presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch)
		changed := *p.start
		changed.Remote.URL = "https://github.com/fixture/other.git"
		before := p.start
		defer p.setStart(t, before)
		p.setStart(t, &changed)
		assertRefusal(t, "foreign-start-remote", errOperatorFinishUncertain, cardUnproven, turn)
	})
	refuse("busy", operatorFinishBusy(row.ID), func() func() {
		undo := fresh()
		held, err := store.OpenOperatorEpisodeLock(f.c.Credentials, row.Episode)
		if err != nil {
			t.Fatal(err)
		}
		return func() {
			if err := held.Close(); err != nil {
				t.Fatal(err)
			}
			undo()
		}
	})
	// A crash after the write-ahead record and before the push left: no proof, never dispatched again.
	t.Run("push/dispatched-unproven", func(t *testing.T) {
		defer fresh()()
		cas := operatorPreparationCAS(awaiting)
		admitted, err := f.db.ReadOperatorFinishJournal(ctx, cas)
		if err != nil {
			t.Fatal(err)
		}
		if err := runnerWrite(f.c.Credentials, func(db *store.Credentials) error {
			return db.BeginOperatorFinishPush(ctx, cas, awaiting.Owner, card, admitted.Push, f.now)
		}); err != nil {
			t.Fatal(err)
		}
		defer p.exec(t, "UPDATE operator_action_steps SET version=1 WHERE kind='push' AND action_id=?", row.ID)
		wt := f.path()
		admin := presetGit(t, repo, "-C", wt, "rev-parse", "--absolute-git-dir")
		files := []string{f.c.World, f.creds, filepath.Join(wt, ".git"), filepath.Join(admin, "HEAD"),
			filepath.Join(admin, "index"), filepath.Join(admin, "gitdir"), filepath.Join(admin, "commondir"),
			filepath.Join(f.home, "gh-call-log")}
		before, posts := finishRecordFixtureFiles(t, files...), *p.recordPosts
		afterExpiry := at(card.ExpiresAt)
		defer afterExpiry()
		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
		_, walkthrough, found := strings.Cut(string(docs), "If the runner already dispatched the push but has yet to observe its receipt,\nthe action card and `")
		command, walkthrough, separated := strings.Cut(walkthrough, "`\nreport that it is checking the approved remote ref.")
		_, example, marked := strings.Cut(walkthrough, "<!-- operator-finish-push-unproven-fixture -->\n```text\n")
		example, _, closed := strings.Cut(example, "\n```")
		printed := strings.NewReplacer("COMMIT-SHA", j.Commit.SHA, "REQUEST-ID", card.Request).Replace(example)
		if !found || !separated || command != "ailang-worldd service runner finish-status ACTION-ID" || !marked || !closed || printed != unproven {
			t.Fatalf("QUICKSTART changed the unproven push example: %q %q", command, example)
		}
		cmd := strings.Fields(strings.ReplaceAll(command, "ACTION-ID", row.ID))
		var out, errOut syncBuffer
		if rc := runServiceRunner(cmd[3:], &out, &errOut, f.env); rc != exitOK ||
			!strings.Contains(out.String(), "\n"+unproven+"\n") || errOut.String() != "" {
			t.Fatalf("finish-status lost the unproven push: rc=%d %q %q (QUICKSTART %q)", rc, &out, &errOut, example)
		}
		if got := reason(); got != cardUnproven {
			t.Fatalf("action status after the dispatched push expired: got %q", got)
		}
		t.Run("at-expiry", func(t *testing.T) {
			seedStartFixtureFile(t, readWitness+".enabled", nil)
			defer os.Remove(readWitness + ".enabled")
			assertRefusal(t, "dispatched-at-expiry", errOperatorFinishPushUncertain, cardUnproven, turn)
			var afterOut, afterErr syncBuffer
			if rc := runServiceRunner(cmd[3:], &afterOut, &afterErr, f.env); rc != exitOK ||
				afterOut.String() != out.String() || afterErr.String() != "" {
				t.Fatalf("expiry changed the dispatched status: rc=%d %q %q", rc, &afterOut, &afterErr)
			}
			if finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
				t.Fatal("expiry reconciliation changed the worktree, stores or POST count")
			}
			read := string(readStartFixtureFile(t, readWitness))
			if strings.Count(read, "\n") != 1 || !strings.HasSuffix(read, " ls-remote --heads -- "+fixtureFinishRemote+" refs/heads/"+branch+"\n") {
				t.Fatalf("want one exact read-only remote reconciliation, got %q", read)
			}
		})
		afterExpiry()
		assertRefusal(t, "dispatched-unproven", errOperatorFinishPushUncertain, cardUnproven, turn)
		if finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
			t.Fatal("unproven push changed the worktree, stores or POST count")
		}
	})
	t.Run("push/race-rejected", func(t *testing.T) {
		defer fresh()()
		seedStartFixtureFile(t, race, nil)
		defer os.Remove(race)
		rows := p.cardRows(t)
		err := turn()
		if !errors.Is(err, errOperatorFinishPushUncertain) || finishRefusal(err) != errOperatorFinishPushUncertain.Error() ||
			!strings.Contains(refs(), "refs/heads/"+branch+" "+other+"\n") ||
			strings.Count(pushes(), "\n") != 1 || p.cardRows(t) != strings.Replace(rows, "reserved1", "reserved2", 1) {
			t.Fatalf("a push rejected after the remote moved: %v, refs %q, pushes %q", err, refs(), pushes())
		}
		os.Remove(race)
		// The next turn only reads the ref: no second dispatch.
		after, log := p.cardRows(t), pushes()
		if err := turn(); !errors.Is(err, errOperatorFinishPushUncertain) || pushes() != log || p.cardRows(t) != after {
			t.Fatalf("a second dispatch after an unproven push: %v %q", err, pushes())
		}
		presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch)
		p.exec(t, "UPDATE operator_action_steps SET version=1 WHERE kind='push'")
		if err := os.Remove(pushLog); err != nil || p.cardRows(t) != rows {
			t.Fatal(err)
		}
	})
	t.Run("push/definitively-rejected", func(t *testing.T) {
		defer fresh()()
		hook := filepath.Join(p.bare, "hooks", "pre-receive")
		if err := os.MkdirAll(filepath.Dir(hook), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
			t.Fatal(err)
		}
		defer os.Remove(hook)
		restorePush := func() {
			p.exec(t, "UPDATE operator_action_steps SET version=1 WHERE kind='push' AND action_id=?", row.ID)
			if err := os.Remove(pushLog); err != nil {
				t.Fatal(err)
			}
		}
		wt := f.path()
		admin := presetGit(t, repo, "-C", wt, "rev-parse", "--absolute-git-dir")
		files := []string{f.c.World, filepath.Join(wt, ".git"), filepath.Join(admin, "HEAD"),
			filepath.Join(admin, "index"), filepath.Join(admin, "gitdir"), filepath.Join(admin, "commondir"),
			filepath.Join(f.home, "gh-call-log")}
		t.Run("terminal-write-refused", func(t *testing.T) {
			p.exec(t, `CREATE TRIGGER fixture_fail_push BEFORE UPDATE OF state ON operator_actions
				WHEN new.state='failed' BEGIN SELECT RAISE(IGNORE); END;`)
			defer p.exec(t, "DROP TRIGGER fixture_fail_push")
			before, rows, remote, posts := finishRecordFixtureFiles(t, files...), p.cardRows(t), refs(), *p.recordPosts
			err := turn()
			if !errors.Is(err, errOperatorFinishPushUncertain) || !errors.Is(err, store.ErrOperatorConflict) ||
				finishRefusal(err) != errOperatorFinishPushUncertain.Error() || reason() != cardUnproven ||
				p.cardRows(t) != strings.Replace(rows, "reserved1", "reserved2", 1) ||
				refs() != remote || strings.Count(pushes(), "\n") != 1 ||
				finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
				t.Fatalf("refused terminal CAS: %v, refs %q, pushes %q", err, refs(), pushes())
			}
			assertRefusal(t, "terminal CAS refused", errOperatorFinishPushUncertain, cardUnproven, turn)
			restorePush()
		})
		t.Run("runner-replaced", func(t *testing.T) {
			p.exec(t, `CREATE TRIGGER fixture_replace_heartbeat AFTER UPDATE OF version ON operator_action_steps
				WHEN new.kind='push' AND new.version=2 BEGIN UPDATE operator_runner_state SET owner='other-runner'; END;`)
			defer p.exec(t, "DROP TRIGGER fixture_replace_heartbeat")
			defer p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce)
			before, rows, remote, posts := finishRecordFixtureFiles(t, files...), p.cardRows(t), refs(), *p.recordPosts
			err := turn()
			if !errors.Is(err, errOperatorFinishPushUncertain) || !errors.Is(err, store.ErrOperatorRunner) ||
				finishRefusal(err) != errOperatorFinishPushUncertain.Error() || reason() != cardUnproven ||
				p.cardRows(t) != strings.Replace(rows, "reserved1", "reserved2", 1) ||
				refs() != remote || strings.Count(pushes(), "\n") != 1 ||
				finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
				t.Fatalf("replaced runner wrote a terminal decision: %v", err)
			}
			assertRefusal(t, "runner replaced", errOperatorFinishPushUncertain, cardUnproven, turn)
			restorePush()
		})
		before, remote, posts := finishRecordFixtureFiles(t, files...), refs(), *p.recordPosts
		rows := p.cardRows(t)
		err := turn()
		got, actionErr := f.db.OperatorAction(ctx, row.ID, f.now)
		want := awaiting
		want.State, want.Owner, want.TerminalAt, want.Generation = "failed", "", f.now, awaiting.Generation+1
		_, steps, _ := strings.Cut(rows, "|")
		_, kept, _ := strings.Cut(p.cardRows(t), "|")
		if !errors.Is(err, errOperatorFinishPushRejected) || finishRefusal(err) != errOperatorFinishPushRejected.Error() ||
			actionErr != nil || !reflect.DeepEqual(got, want) || kept != strings.Replace(steps, "reserved1", "reserved2", 1) ||
			refs() != remote || strings.Count(pushes(), "\n") != 1 ||
			finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
			t.Fatalf("real hook refusal: %v, action %s/%d (%v), refs %q, pushes %q", err, got.State, got.Generation, actionErr, refs(), pushes())
		}

		const command = "ailang-worldd service runner finish-status ACTION-ID"
		line := "local commit " + card.SHA + " retained; PR confirmation " + card.Request + " verified; push rejected; the runner stopped before opening a pull request"
		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
		_, example, marked := strings.Cut(string(docs), "<!-- operator-finish-push-rejected-fixture -->\n```sh\n")
		printedCommand, example, separated := strings.Cut(example, "\n```\n\n```text\n")
		example, _, closed := strings.Cut(example, "\n```")
		printed := strings.NewReplacer("COMMIT-SHA", card.SHA, "REQUEST-ID", card.Request).Replace(example)
		if !marked || !separated || !closed || printedCommand != command || printed != line {
			t.Fatalf("QUICKSTART changed the rejected push walkthrough: %q %q", printedCommand, example)
		}
		cmd := strings.Fields(strings.ReplaceAll(printedCommand, "ACTION-ID", row.ID))
		var out, errOut syncBuffer
		if rc := runServiceRunner(cmd[3:], &out, &errOut, f.env); rc != exitOK || errOut.String() != "" ||
			!strings.Contains(out.String(), "finish action "+row.ID+" failed\n") ||
			!strings.Contains(out.String(), "\n"+line+"\n") {
			t.Fatalf("finish-status lost the rejected push: rc=%d %q %q", rc, &out, &errOut)
		}
		path := "/surface/operator-actions/" + row.ID
		var status struct{ State, Reason, PRHref, ConfirmHref, LocalCommit string }
		p.request("GET", path+"/status.json", nil, &status)
		if status.State != "failed" || status.Reason != "L"+line[1:] || status.LocalCommit != card.SHA ||
			status.PRHref != "" || status.ConfirmHref != "" || !strings.Contains(p.request("GET", path, nil, nil), "L"+line[1:]) {
			t.Fatalf("card lost rejection or offered an effect: %+v", status)
		}
		defer at(card.ExpiresAt)()
		assertRefusal(t, "already rejected", store.ErrOperatorMissing, "L"+line[1:], turn)
		if finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
			t.Fatal("the rejected push retried local or remote work")
		}

		p.exec(t, "UPDATE operator_actions SET state=?,owner=?,terminal_at=NULL,generation=? WHERE id=?",
			awaiting.State, awaiting.Owner, awaiting.Generation, row.ID)
		restorePush()
	})
	t.Run("push/lost-response-reconciled", func(t *testing.T) {
		defer fresh()()
		restore := dispatched()
		presetGit(t, repo, "push", "-q", p.bare, card.SHA+":refs/heads/"+branch) // the dispatch landed; its reply was lost
		err := turn()
		reconciled, jErr := f.db.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(awaiting))
		if err != nil || jErr != nil || pushes() != "" || reconciled.PushPhase != "observed" || reconciled.Pushed != (store.OperatorFinishPushed{
			State: "pushed", Remote: fixtureFinishRemote, Ref: "refs/heads/" + branch, SHA: card.SHA}) {
			t.Fatalf("a lost push response was not reconciled read-only: %v %v %+v %q", err, jErr, reconciled, pushes())
		}
		_ = restore // the observation replaced the dispatched step; put the admitted one back
		p.exec(t, "UPDATE operator_action_steps SET phase='reserved', version=1, receipt=NULL WHERE kind='push'")
		presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch)
	})
	t.Run("push/receipt-before", func(t *testing.T) {
		defer fresh()()
		presetGit(t, repo, "push", "-q", p.bare, card.SHA+":refs/heads/"+branch)
		remote, log := refs(), pushes()
		if err := turn(); err != nil {
			t.Fatal(err)
		}
		observed, err := f.db.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(awaiting))
		if err != nil || observed.PushPhase != "observed" ||
			observed.Pushed != (store.OperatorFinishPushed{State: "pushed", Remote: fixtureFinishRemote,
				Ref: "refs/heads/" + branch, SHA: card.SHA, Before: card.SHA}) ||
			refs() != remote || pushes() != log {
			t.Fatalf("same-SHA observation lost before or wrote remotely: %+v %v", observed.Pushed, err)
		}
		p.exec(t, "UPDATE operator_action_steps SET phase='reserved', version=1, receipt=NULL WHERE kind='push'")
		presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch)
	})
	finishFixtureRow(t, "push/once", func(t *testing.T) {
		defer fresh()()
		before := p.state(t)
		seedStartFixtureFile(t, witness+".enabled", nil)
		if err := turn(); err != nil {
			probe, _ := os.ReadFile(witness)
			t.Fatalf("the reserved push did not run: %v (lock witness: %s)", err, probe)
		}
		if probe, err := os.ReadFile(witness); err != nil || string(probe) != "PASS\n" {
			t.Fatalf("push lock witness: %q %v", probe, err)
		}
		released, err := store.OpenOperatorEpisodeLock(f.c.Credentials, row.Episode)
		if err != nil {
			t.Fatalf("push did not release episode lock: %v", err)
		}
		_ = released.Close()
		want := "push " + fixtureFinishRemote + " " + card.SHA + ":refs/heads/" + branch + "\n"
		if log := pushes(); strings.Count(log, "\n") != 1 || !strings.HasSuffix(log, " "+want) || strings.Contains(" "+log, " -f ") || strings.Contains(" "+log, " --force") ||
			!strings.Contains(refs(), "refs/heads/"+branch+" "+card.SHA+"\n") {
			t.Fatalf("push argv %q, remote %q", log, refs())
		}
		pushed, err := f.db.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(awaiting))
		if err != nil || pushed.PushPhase != "observed" || pushed.PushKey.Version != 3 || pushed.Pushed != (store.OperatorFinishPushed{
			State: "pushed", Remote: fixtureFinishRemote, Ref: "refs/heads/" + branch, SHA: card.SHA}) || pushed.Commit != j.Commit {
			t.Fatalf("push receipt: %+v %v", pushed, err)
		}
		if now := p.state(t); now[0] == before[0] || now[1] != before[1] || now[2] != before[2] || now[5] != before[5] {
			t.Fatal("the push changed the world, the local ref or the effect trace, or recorded nothing")
		}
		line := "local commit " + j.Commit.SHA + " pushed to refs/heads/" + branch + "; PR confirmation " + card.Request + " verified; pull request pending"
		if got := reason(); got != "L"+line[1:] {
			t.Fatalf("action status after the push: %q", got)
		}
		// QUICKSTART's printed line after the push, run exactly as printed (rule 3k).
		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
		_, example, found := strings.Cut(string(docs), "<!-- operator-finish-pushed-fixture -->\n```text\n")
		example, _, closed := strings.Cut(example, "\n```")
		printed := strings.NewReplacer("COMMIT-SHA", j.Commit.SHA, "REQUEST-ID", card.Request, "BRANCH", branch).Replace(example)
		var out, errOut syncBuffer
		if rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env); !found || !closed || printed != line ||
			rc != exitOK || !strings.Contains(out.String(), "\n"+line+"\n") || errOut.String() != "" {
			t.Fatalf("finish-status lost the push: rc=%d %q %q (QUICKSTART %q)", rc, &out, &errOut, example)
		}
		// A second turn never dispatches again.
		rows, log, remote := p.cardRows(t), pushes(), refs()
		defer at(card.ExpiresAt)()
		if err := turn(); !errors.Is(err, store.ErrOperatorMissing) || p.cardRows(t) != rows || pushes() != log || refs() != remote {
			t.Fatalf("a second push turn: %v", fmt.Sprint(err))
		}
	})
	defer fresh()()
	p.remoteFinish(t, awaiting, card, turn, pushes, refs, reason, false)
}
