package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

// Continue the signed real-mux route with a pushed commit. The fake GitHub
// persists the effect independently of what the subprocess reports.
func (p finishRechecks) remoteFinish(t *testing.T, row store.OperatorActionRow, card store.OperatorFinishCard,
	turn func() error, pushes, refs, reason func() string, ready bool) {
	t.Helper()
	f := p.f
	r, err := approval.DecodeVerb(card.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	scope, err := broker.ParseFinishApprovalScope(r.Scope)
	if err != nil {
		t.Fatal(err)
	}
	if scope.Draft == ready {
		t.Fatalf("signed card draft=%v, ready route=%v", scope.Draft, ready)
	}
	const url = "https://github.com/fixture/approved/pull/19"
	dir := filepath.Join(f.home, "github-fixture")
	pr := map[string]any{"url": url, "number": 19, "isDraft": scope.Draft, "state": "OPEN", "id": "PR_fixture",
		"headRepository": map[string]string{"name": "approved"}, "headRepositoryOwner": map[string]string{"login": "fixture"},
		"headRefName": scope.Head, "headRefOid": scope.SHA, "baseRefName": scope.Base,
		"title": r.Title, "body": r.Body, "labels": []map[string]string{{"name": "ailang-world"}}}
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	save := func(name, data string) { seedStartFixtureFile(t, filepath.Join(dir, name), []byte(data)) }
	writePR := func(name string) {
		wire, err := json.Marshal([]any{pr})
		if err != nil {
			t.Fatal(err)
		}
		save(name, string(wire))
	}
	writePR("exact")
	pr["headRefOid"] = p.start.Base.SHA
	writePR("mismatch")
	pr["headRefOid"] = scope.SHA
	save("body", r.Body)
	// Preserve the current terminal's CreatePR argv/stdout and ViewPR wire
	// fields (episode_finish_dispatch.go). This child sees only fixture env.
	child, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	wt := f.path()
	script := `d=` + shellQuote(dir) + `
check_lock() {
  GORACE=atexit_sleep_ms=0 ` + shellQuote(child) + ` -test.run='^TestOperatorFinishPushChildLock$' -- --finish-push-lock ` +
		shellQuote(f.c.Credentials) + " " + shellQuote(row.Episode) + ` > "$d/$1-lock" 2>&1
}

[ "$GH_PROMPT_DISABLED:$GIT_TERMINAL_PROMPT" = 1:0 ] || exit 97
[ -z "${GH_TOKEN+x}${GH_CONFIG_DIR+x}" ] || exit 98
case " $* " in *' -R fixture/approved '*) ;; *) exit 99;; esac
case "$1 $2" in
  "pr list")
    printf 'pr list\n' >> "$d/reads"
    if [ -f "$d/visible" ]; then /bin/cat "$d/visible"; else printf '[]\n'; fi ;;
  "label list")
    printf 'label list\n' >> "$d/reads"
    if [ -f "$d/label" ] && [ ! -f "$d/hide-label" ]; then printf 'true\n'; else printf 'false\n'; fi ;;
  "label create")
    check_lock label || exit 97
    printf 'label create\n' >> "$d/writes"
    : > "$d/label"
    exit 2 ;;
  "pr create")
    check_lock pr || exit 97
    /bin/pwd -P > "$d/pr-cwd"
    printf '%s\n' "$@" > "$d/pr-argv"
    printf 'pr create\n' >> "$d/writes"
    draft=false
    while [ "$#" -gt 0 ]; do
      case "$1" in
        --body-file) /usr/bin/cmp -s "$2" "$d/body" || exit 95 ;;
        --draft) draft=true ;;
      esac
      shift
    done
    printf '%s\n' "$draft" > "$d/draft"
    /bin/cp "$d/exact" "$d/visible"
    if [ -e "$d/create-output" ]; then /bin/cat "$d/create-output"; else exit 2; fi ;;
  *) exit 96 ;;
esac
`
	t.Setenv("GH_TOKEN", "fixture-only")
	t.Setenv("GH_CONFIG_DIR", filepath.Join(dir, "ambient"))
	writeFinishTestTool(t, &f.c, f.c.ToolDirs[0], "gh", script)
	config, err := json.Marshal(f.c)
	if err != nil {
		t.Fatal(err)
	}
	paths := f.env.runnerPaths()
	if err := f.env.atomic(paths.Record, config, 0600); err != nil {
		t.Fatal(err)
	}
	if err := f.env.atomic(paths.Plist, []byte(runnerPlist(paths, f.c, config)), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := activationTestContext(t)
	cas := operatorPreparationCAS(row)
	j, err := f.db.ReadOperatorFinishJournal(ctx, cas)
	if err != nil {
		t.Fatal(err)
	}
	log := func(name string) string {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		return string(data)
	}
	deleteFile := func(name string) {
		t.Helper()
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	physicalWT, err := filepath.EvalSymlinks(wt)
	if err != nil {
		t.Fatal(err)
	}
	repo := f.f.r.f
	admin := presetGit(t, repo, "-C", wt, "rev-parse", "--absolute-git-dir")
	snapshot := func() [7]string {
		state := p.state(t)
		worktree := finishRecordFixtureFiles(t, filepath.Join(wt, ".git"), filepath.Join(admin, "HEAD"),
			filepath.Join(admin, "gitdir"), filepath.Join(admin, "index"))
		return [7]string{strings.Join(state[:], "|"), p.cardRows(t), pushes(), refs(), log("writes"), reason(), string(worktree[:])}
	}
	refuse := func(name string, want error, reads string, run func() error) {
		t.Helper()
		t.Run("pr/"+name, func(t *testing.T) {
			before, readBefore := snapshot(), log("reads")
			err := run()
			remedy := want.Error()
			if want == store.ErrOperatorRunner || want == store.ErrOperatorConflict {
				remedy = "operator finish blocked; inspect action status and durable evidence"
			}
			if !errors.Is(err, want) || want != store.ErrOperatorMissing && finishRefusal(err) != remedy ||
				snapshot() != before || strings.TrimPrefix(log("reads"), readBefore) != reads {
				t.Fatalf("PR refusal %s: %v, want %v with unchanged state and reads %q", name, err, want, reads)
			}
		})
	}
	status := func(t *testing.T, suffix, href string) {
		t.Helper()
		line := "local commit " + card.SHA + " pushed to refs/heads/" + scope.Head + "; PR confirmation " + card.Request + " verified; " + suffix
		id := "/surface/operator-actions/" + row.ID
		var got struct{ PRHref string }
		page := p.request(http.MethodGet, id, nil, nil)
		p.request(http.MethodGet, id+"/status.json", nil, &got)
		docs := string(readStartFixtureFile(t, "../../docs/QUICKSTART.md"))
		fixture := "uncertain"
		switch {
		case strings.HasSuffix(suffix, "; worktree detached and pinned credentials revoked"):
			fixture = "cleaned"
		case strings.HasSuffix(suffix, "; finish recorded"):
			fixture = "recorded"
		case strings.HasPrefix(suffix, "PR approval expired"):
			fixture = "expired"
		case strings.HasSuffix(suffix, " (closed)"):
			fixture = "closed"
		case strings.HasSuffix(suffix, " (merged)"):
			fixture = "merged"
		case href != "":
			fixture = "observed"
		}
		_, example, found := strings.Cut(docs, "<!-- operator-finish-pr-"+fixture+"-fixture -->\n```text\n")
		example, _, closed := strings.Cut(example, "\n```")
		printed := strings.NewReplacer("COMMIT-SHA", card.SHA, "BRANCH", scope.Head, "REQUEST-ID", card.Request, "PR-URL", url).Replace(example)
		var out, errOut syncBuffer
		if rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env); rc != exitOK ||
			!found || !closed || printed != line || !strings.Contains(out.String(), "\n"+printed+"\n") || errOut.String() != "" ||
			reason() != "L"+printed[1:] || got.PRHref != href || strings.Contains(page, `id="operator-pr"`) != (href != "") ||
			href != "" && !strings.Contains(page, `href="`+href+`"`) {
			t.Fatalf("PR status: rc %d, %s %s, reason %q, href %q (QUICKSTART %q)", rc, &out, &errOut, reason(), got.PRHref, example)
		}
	}
	journalStep := func(t *testing.T, kind, phase string, version int64) {
		t.Helper()
		key := store.OperatorStepKey{Action: cas, Owner: row.Owner, Kind: kind, Identity: j.Push}
		s, err := f.db.OperatorStep(ctx, key)
		if err != nil || s.Phase != phase || s.Version != version {
			t.Fatalf("%s step: %+v %v", kind, s, err)
		}
	}
	checkPR := func(t *testing.T, draft bool) {
		t.Helper()
		finished, err := f.db.ReadOperatorFinishJournal(ctx, cas)
		want := store.OperatorFinishPR{ID: "PR_fixture", URL: url, State: "OPEN", Number: 19, Draft: draft}
		if err != nil || finished.PR != want {
			t.Fatalf("observed PR receipt: %+v, want %+v: %v", finished.PR, want, err)
		}
	}
	if ready {
		t.Run("pr/ready", func(t *testing.T) {
			save("label", "")
			save("create-output", url+"\n")
			remote := refs()
			if err := turn(); err != nil || log("writes") != "pr create\n" ||
				strings.Contains(log("pr-argv"), "--draft\n") || log("draft") != "false\n" {
				t.Fatalf("ready PR dispatch: %v, argv %q, writes %q", err, log("pr-argv"), log("writes"))
			}
			if err := turn(); err != nil || log("writes") != "pr create\n" || refs() != remote {
				t.Fatalf("ready PR observation: %v", err)
			}
			journalStep(t, "pull-request", "observed", 3)
			checkPR(t, false)
		})
		return
	}
	clear := func(kind string) {
		p.exec(t, "DELETE FROM operator_action_steps WHERE action_id=? AND kind=?", row.ID, kind)
	}
	p.exec(t, "UPDATE operator_action_steps SET version=2 WHERE kind='push'")
	refuse("unobserved-push", store.ErrOperatorMissing, "", func() error {
		return f.env.finishRemote(ctx, f.c, f.h, f.src)
	})
	p.exec(t, "UPDATE operator_action_steps SET version=3 WHERE kind='push'")
	save("visible", log("mismatch"))
	refuse("mismatch", errOperatorFinishPRUncertain, "pr list\n", turn)
	deleteFile("visible")
	ref := "refs/heads/" + scope.Head
	presetGit(t, repo, "--git-dir="+p.bare, "cat-file", "-e", p.start.Base.SHA+"^{commit}")
	presetGit(t, repo, "--git-dir="+p.bare, "cat-file", "-e", scope.SHA+"^{commit}")
	presetGit(t, repo, "--git-dir="+p.bare, "update-ref", ref, p.start.Base.SHA)
	refuse("moved-ref", errOperatorFinishPreDispatch, "pr list\nlabel list\n", turn)
	presetGit(t, repo, "--git-dir="+p.bare, "update-ref", ref, scope.SHA)
	p.exec(t, "UPDATE approvers SET revoked_at=? WHERE name='finish-operator-fixture'", f.now)
	refuse("revoked-key", errOperatorFinishApproval, "pr list\nlabel list\n", turn)
	p.exec(t, "UPDATE approvers SET revoked_at=NULL WHERE name='finish-operator-fixture'")

	// A denied label scope is constructed with the canonical encoder from the
	// already confirmed card. The refusal must precede any attempt to write.
	alternate, alternateScope := r, scope
	alternateScope.CreateLabel = false
	alternate.Scope = broker.FormatFinishApprovalScope(alternateScope)
	noLabel := card
	noLabel.Bytes, err = approval.CanonicalVerb(alternate)
	if err != nil {
		t.Fatal(err)
	}
	freeze := func(c store.OperatorFinishCard) {
		raw, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='v3-card'", raw)
	}
	freeze(noLabel)
	refuse("label-out-of-scope", errOperatorFinishLabelUncertain, "pr list\nlabel list\n", turn)
	freeze(card)

	for _, tc := range []struct {
		name string
		edit func(*broker.FinishApprovalScope)
	}{
		{"repository-scope", func(s *broker.FinishApprovalScope) { s.Repository = "other/approved" }},
		{"title-digest", func(s *broker.FinishApprovalScope) { s.TitleSHA256 = finishSHA([]byte("different title")) }},
	} {
		bad, badScope, frozen := r, scope, card
		tc.edit(&badScope)
		bad.Scope = broker.FormatFinishApprovalScope(badScope)
		frozen.Bytes, err = approval.CanonicalVerb(bad)
		if err != nil {
			t.Fatal(err)
		}
		freeze(frozen)
		refuse(tc.name, errOperatorFinishApproval, "", turn)
		freeze(card)
	}
	// The real ref and OID remain identical. Only F6 requires a symbolic HEAD.
	presetGit(t, repo, "-C", wt, "update-ref", "--no-deref", "HEAD", card.SHA)
	refuse("f6-detached", errOperatorFinishPreDispatch, "pr list\nlabel list\n", turn)
	presetGit(t, repo, "-C", wt, "symbolic-ref", "HEAD", ref)

	p.exec(t, `INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at)
		VALUES('label',?,?,'reserved',1,'foreign-owner',?)`, j.Push, row.ID, f.now)
	refuse("foreign-step-owner", store.ErrOperatorConflict, "pr list\n", turn)
	clear("label")

	stale := f.h
	stale.Owner.Nonce = "stale-runner"
	refuse("stale-writer", store.ErrOperatorRunner, "pr list\nlabel list\n", func() error {
		return f.env.finishRemote(ctx, f.c, stale, f.src)
	})

	finishFixtureRow(t, "pr/label-lost-reply", func(t *testing.T) {
		if err := turn(); !errors.Is(err, errOperatorFinishLabelUncertain) || log("writes") != "label create\n" {
			t.Fatalf("lost label reply dispatched once: %v %q", err, log("writes"))
		}
		if log("label-lock") != "PASS\n" {
			t.Fatalf("label lock witness: %s", log("label-lock"))
		}
		journalStep(t, "label", "reserved", 2)
		save("hide-label", "")
		refuse("label-unproven", errOperatorFinishLabelUncertain, "pr list\nlabel list\n", turn)
		deleteFile("hide-label")
		if err := turn(); err != nil || log("writes") != "label create\n" {
			t.Fatalf("label was not reconciled read-only: %v %q", err, log("writes"))
		}
		journalStep(t, "label", "observed", 3)
		save("hide-label", "")
		refuse("label-removed", errOperatorFinishLabelUncertain, "pr list\nlabel list\n", turn)
		deleteFile("hide-label")
	})
	func() {
		saved := f.now
		f.now = card.ExpiresAt
		defer func() { f.now = saved }()
		refuse("expired-after-label", store.ErrOperatorMissing, "", func() error {
			status(t, "PR approval expired before dispatch; the commit and push are retained", "")
			return turn()
		})
	}()
	for _, state := range []string{"CLOSED", "MERGED"} {
		t.Run("pr/existing-"+strings.ToLower(state), func(t *testing.T) {
			writes, remote, push := log("writes"), refs(), pushes()
			pr["state"] = state
			writePR("visible")
			pr["state"] = "OPEN"
			if err := turn(); err != nil || log("writes") != writes || refs() != remote || pushes() != push {
				t.Fatalf("existing %s PR required a write: %v", state, err)
			}
			defer clear("pull-request")
			defer deleteFile("visible")
			journalStep(t, "pull-request", "observed", 2)
			status(t, "pull request "+url+" ("+strings.ToLower(state)+")", url)
		})
	}
	t.Run("pr/existing", func(t *testing.T) {
		writes, remote, push := log("writes"), refs(), pushes()
		save("visible", log("exact"))
		if err := turn(); err != nil || log("writes") != writes || refs() != remote || pushes() != push {
			t.Fatalf("an exact existing PR required a new write: %v", err)
		}
		journalStep(t, "pull-request", "observed", 2)
		status(t, "pull request "+url, url)
		t.Run("foreign-status-link", func(t *testing.T) {
			pr, err := f.db.ReadOperatorFinishJournal(ctx, cas)
			if err != nil {
				t.Fatal(err)
			}
			pr.PR.URL = "https://github.com/other/approved/pull/19"
			raw, err := json.Marshal(pr.PR)
			if err != nil {
				t.Fatal(err)
			}
			p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='pull-request' AND action_id=?", raw, row.ID)
			before := snapshot()
			var out, errOut syncBuffer
			want := "; pull request pending\n"
			if rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env); rc != exitOK ||
				!strings.Contains(out.String(), want) || strings.Contains(out.String(), pr.PR.URL) || errOut.String() != "" || snapshot() != before {
				t.Fatalf("finish-status accepted foreign PR URL or wrote evidence: rc=%d stdout=%q stderr=%q", rc, &out, &errOut)
			}
		})
		clear("pull-request")
		deleteFile("visible")
	})
	t.Run("pr/foreign-create-url", func(t *testing.T) {
		writes := log("writes")
		save("create-output", "https://github.com/other/repo/pull/19\n")
		if err := turn(); !errors.Is(err, errOperatorFinishPRUncertain) || log("writes") != writes+"pr create\n" {
			t.Fatalf("foreign create URL must stay unproven: %v", err)
		}
		journalStep(t, "pull-request", "reserved", 2)
		status(t, "pull request dispatched; outcome unproven, checking GitHub without another create", "")
		clear("pull-request")
		deleteFile("create-output")
		deleteFile("visible")
		deleteFile("writes")
		save("writes", writes)
	})
	finishFixtureRow(t, "pr/lost-reply", func(t *testing.T) {
		writes, remote, push := log("writes")+"pr create\n", refs(), pushes()
		if err := turn(); !errors.Is(err, errOperatorFinishPRUncertain) || log("writes") != writes ||
			log("draft") != map[bool]string{true: "true\n", false: "false\n"}[scope.Draft] {
			t.Fatalf("lost PR reply: %v writes=%q draft=%q", err, log("writes"), log("draft"))
		}
		if log("pr-lock") != "PASS\n" || strings.TrimSpace(log("pr-cwd")) != physicalWT {
			t.Fatalf("PR lock or cwd witness: %q %q want %q", log("pr-lock"), log("pr-cwd"), physicalWT)
		}
		for _, want := range []string{"--base\n" + scope.Base + "\n", "--head\n" + scope.Head + "\n", "--title\n" + r.Title + "\n", "--label\nailang-world\n"} {
			if !strings.Contains(log("pr-argv"), want) {
				t.Fatalf("PR create argv missed %q: %q", want, log("pr-argv"))
			}
		}
		journalStep(t, "pull-request", "reserved", 2)
		status(t, "pull request dispatched; outcome unproven, checking GitHub without another create", "")
		deleteFile("visible")
		save("visible", log("mismatch"))
		refuse("lost-mismatch", errOperatorFinishPRUncertain, "pr list\n", turn)
		deleteFile("visible")
		saved := f.now
		f.now = card.ExpiresAt
		defer func() { f.now = saved }()
		status(t, "pull request dispatched; outcome unproven, checking GitHub without another create", "")
		refuse("lost-empty-after-expiry", errOperatorFinishPRUncertain, "pr list\n", turn)
		save("visible", log("exact"))
		reads := log("reads")
		if err := turn(); err != nil || log("reads") != reads+"pr list\n" || log("writes") != writes ||
			refs() != remote || pushes() != push {
			t.Fatalf("PR was not reconciled read-only after expiry: %v", err)
		}
		journalStep(t, "pull-request", "observed", 3)
		checkPR(t, true)
		status(t, "pull request "+url, url)
		refuse("once", store.ErrOperatorMissing, "", func() error {
			return f.env.finishRemote(ctx, f.c, f.h, f.src)
		})
	})
	finishFixtureRow(t, "pr/record-observed", func(t *testing.T) {
		p.recordObserved(t, row, card, scope.ExpiresAt, turn, refs, pushes, log, snapshot)
		status(t, "pull request "+url+"; finish recorded", url)
	})
	t.Run("pr/cleanup", func(t *testing.T) {
		p.finishCleanupRows(t, row, turn, snapshot, log)
		status(t, "pull request "+url+"; finish recorded; worktree detached and pinned credentials revoked", url)
	})
}

// Use the same two signed route approvals and frozen bytes in the READY path.
func (p finishRechecks) ready(t *testing.T, row store.OperatorActionRow, reason func() string) {
	t.Helper()
	f := p.f
	ctx := activationTestContext(t)
	var entropy byte
	f.env.terminal.random = func(dst []byte) error {
		entropy++
		for i := range dst {
			dst[i] = entropy
		}
		return nil
	}
	for _, phase := range []string{"local commit", "issue card"} {
		if err := p.run(); err != nil {
			t.Fatalf("ready route %s: %v", phase, err)
		}
	}
	row, err := f.db.OperatorAction(ctx, row.ID, f.now)
	if err != nil {
		t.Fatal(err)
	}
	card, err := f.db.OperatorFinishCard(ctx, operatorPreparationCAS(row))
	if err != nil {
		t.Fatal(err)
	}
	p.confirmFinishCard(t, row, card)
	f.now = card.CreatedAt + 30
	if err := p.run(); err != nil {
		t.Fatalf("ready card read-back: %v", err)
	}
	p.push(t, row, store.OperatorFinishJournal{}, reason, true)
}
