package main

// Row 243 V4 S10e (design §4.3 Finish steps 3-6, §5.6; S10d plan §8 item 1): the finish in a live
// Chrome on the finish route-worker rig (newFinishRoute: fake remote, fake gh, check MCP and report)
// with the passkey harness. The review is entered on the bar; the operator's key confirms the
// action (the first gesture); runner turns claim, check and commit, then issue the linked V3 card;
// the card's confirm link is tapped and the virtual authenticator confirms the card (the second
// gesture); the runner reads it back to the verified line on the same action card, link gone.
// Gated as XB1 (WORLD_CHROME, WORLD_REQUIRE_PASSKEY_BROWSER=1; skipped and counted without them).
// Nothing pushes, labels, opens a PR or records.

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestOperatorFinishWalkthroughInChrome(t *testing.T) {
	b := startPasskeyBrowser(t)
	t.Setenv("HOME", t.TempDir())
	x := newFinishRoute(t)
	f, ctx, start := x.f, x.ctx, x.start
	srv := x.srv
	origin := strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)
	tab := map[string]any{"authenticator": "uv", "inject": "getRecorder", "viewport": map[string]any{"width": 390, "height": 844}}
	b.do(t, nil, "tab", tab)
	virtualPasskey(t, b, f.creds, origin, "fixture-sol", 95, f.now-10)
	wait := func(js string) { t.Helper(); b.do(t, nil, "waitFor", map[string]any{"expression": js, "ms": 10000}) }
	open := func(path string) {
		t.Helper()
		b.do(t, nil, "openCard", map[string]any{"url": origin + path, "raw": true})
	}
	tap := func(id string) { t.Helper(); b.do(t, nil, "tap", map[string]any{"id": id}) }
	key := func(k string) { t.Helper(); b.do(t, nil, "key", map[string]any{"key": k}) }
	enter := func(line string) {
		t.Helper()
		wait(fmt.Sprintf(`(() => { const e=document.getElementById('addr'); e.focus(); e.value=%q; return document.activeElement===e; })()`, line))
		key("Enter")
	}
	// counts: finish actions, V3 rows, push reservations and the passkey's counter.
	counts := func(want [4]int) {
		t.Helper()
		var got [4]int
		err := f.worktreeStartRig.db.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM operator_actions WHERE kind='finish'),
  (SELECT count(*) FROM verb_requests),(SELECT count(*) FROM operator_action_steps WHERE kind='push'),
  (SELECT sign_count FROM webauthn_credentials WHERE name='fixture-sol')`).Scan(&got[0], &got[1], &got[2], &got[3])
		if err != nil || got != want {
			t.Fatalf("finish actions/V3 rows/reservations/counter: %v want %v (%v)", got, want, err)
		}
	}
	status := func() (s struct{ State, Reason, ConfirmHref string }) {
		t.Helper()
		if err := json.Unmarshal([]byte(x.request("GET", *x.statusHref, nil, nil)), &s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	// The QUICKSTART walkthrough is run exactly as printed (rule 3k).
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "QUICKSTART.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, example, present := strings.Cut(string(doc), "<!-- operator-finish-browser-fixture -->\n")
	line, _, lineOK := strings.Cut(strings.TrimPrefix(example, "```text\n"), "\n```")
	if !present || !lineOK || line != "episode finish "+start.Episode+" --preset "+start.Preset.Name {
		t.Fatalf("QUICKSTART's finish line %q is not the fixture's", line)
	}
	// S10e: the second gesture's walkthrough, its controls by the names QUICKSTART prints, and the
	// verified line as printed (only COMMIT-SHA and REQUEST-ID substituted).
	walk, printed, walkOK := strings.Cut(string(doc), "<!-- operator-finish-browser-verified-fixture -->\n```text\n")
	printed, _, printedOK := strings.Cut(printed, "\n```")
	walk = strings.Join(strings.Fields(walk[max(0, strings.LastIndex(walk, "In the browser, both key gestures")):]), " ")
	names := map[string]string{"Request approval": "operator-request", "Confirm with passkey": "operator-key",
		"Refresh status": "operator-refresh", "Confirm the pull request with your key": "operator-confirm", "Approve with your passkey": "go"}
	for name := range names {
		if !strings.Contains(walk, "**"+name+"**") {
			t.Fatalf("QUICKSTART's browser finish does not name %q", name)
		}
	}
	if !walkOK || !printedOK || !strings.Contains(walk, "TestOperatorFinishWalkthroughInChrome") || !strings.Contains(walk, "**Approval recorded**") {
		t.Fatal("QUICKSTART lost the browser finish walkthrough")
	}
	named := func(name string) {
		t.Helper()
		wait(fmt.Sprintf(`document.getElementById(%q)?.textContent===%q`, names[name], name))
	}

	// The review exists on the real daemon before the browser asks for it. The first review on a
	// freshly built test binary took longer than one browser step on this rig (> 10 s, once > 30 s,
	// $S/chrome-M1.out); this read absorbs it under the rig's own budget and is logged.
	asked := time.Now()
	var review struct{ Outcome string }
	x.request("GET", "/surface/verb.json?q="+url.QueryEscape(line), nil, &review)
	t.Logf("the review over HTTP: %q in %s", review.Outcome, time.Since(asked).Round(time.Millisecond))
	if review.Outcome != "review" {
		t.Fatalf("no finish review for %q: %+v", line, review)
	}

	open("/surface")
	wait(`Boolean(window.World) && document.readyState==='complete'`)
	wait(`(() => {
  window.__firstEnter=[];
  document.addEventListener('keydown', e => {
    if (e.key==='Enter') window.__firstEnter.push({target:e.target.id, active:document.activeElement?.id,
      value:e.target.id==='addr'?e.target.value:'', trusted:e.isTrusted});
  }, true);
  window.__posts=0; const original=window.fetch.bind(window);
  window.fetch=(path, options) => { if (path==='/surface/operator-actions' && options?.method==='POST') window.__posts++; return original(path, options); };
  return true; })()`)
	enter(line)
	// The first review on a freshly built binary can take longer than one step's 10 s (measured on
	// mutant binaries); the review itself is bounded at 30 s like the confirmation card's close.
	if err := b.call(nil, "waitFor", map[string]any{"ms": 30000, "expression": `document.getElementById('operator-request')?.textContent==='Request approval' &&
   document.querySelector('#verb .verb-head')?.textContent==='Review ` + start.Episode + `' && !document.getElementById('operator-task')`}); err != nil {
		// Attribution for the load-sensitive first bar entry: what the page shows and when it asked.
		var page string
		_ = b.call(&page, "waitFor", map[string]any{"expression": `JSON.stringify({hmsg: document.getElementById('hmsg')?.textContent,
  verb: document.getElementById('verb')?.textContent, active:document.activeElement?.id,
  focused:document.hasFocus(), ready:document.readyState, enter:window.__firstEnter, asks: performance.getEntriesByType('resource').filter(e => e.name.includes('/surface/verb.json')).map(e => [Math.round(e.startTime), Math.round(e.duration)])})`})
		t.Fatalf("the finish review never showed in the browser: %v\n%s", err, page)
	}
	counts([4]int{0, 0, 0, 1})
	// judge-447 C-01, the on-page finish-panel form: a newer Enter that only says leaves the finish
	// panel on the page (it has no task field), and its stale Request approval posts nothing.
	enter("c01-nowhere")
	wait(`document.getElementById('hmsg').textContent!=='' && document.querySelector('#verb .verb-head')?.textContent==='Review ` + start.Episode + `' &&
   Boolean(document.getElementById('operator-request')) && location.pathname==='/surface'`)
	var page, said string
	b.do(t, &page, "waitFor", map[string]any{"expression": `(window.__c01at=Date.now(), String(performance.timeOrigin))`})
	tap("operator-request")
	// Read 1.5 s after the tap on the same document; a navigation is reported, never waited out.
	b.do(t, &said, "waitFor", map[string]any{"expression": `(() => {
  if (String(performance.timeOrigin) !== ` + strconv.Quote(page) + ` || window.__c01at === undefined) return 'navigated to ' + location.pathname;
  if (Date.now() - window.__c01at < 1500) return false;
  return JSON.stringify({posts: window.__posts, path: location.pathname, draft: sessionStorage.getItem('world.operator-request.v1')});
 })()`, "ms": 10000})
	if said != `{"posts":0,"path":"/surface","draft":null}` {
		t.Fatalf("C-01: a stale finish panel acted after a newer Enter: %s", said)
	}
	counts([4]int{0, 0, 0, 1})

	// The review again, its request, and the durable card: the first key gesture.
	wait(`(document.getElementById('verb').dataset.stale='c01', true)`)
	enter(line)
	b.do(t, nil, "waitFor", map[string]any{"ms": 30000, "expression": `!document.getElementById('verb')?.dataset.stale &&
   document.getElementById('operator-request')?.textContent==='Request approval' && document.querySelector('#verb .verb-head')?.textContent==='Review ` + start.Episode + `'`})
	named("Request approval")
	tap("operator-request")
	wait(`location.pathname.startsWith('/surface/operator-actions/oa-') && document.getElementById('operator-key')?.disabled===false &&
   !document.getElementById('operator-key').hidden && document.getElementById('operator-state').textContent==='requested'`)
	if err := b.call(nil, "waitFor", map[string]any{"expression": `document.getElementById('operator-confirm').hidden===true &&
   !document.getElementById('operator-confirm').hasAttribute('href')`, "ms": 10000}); err != nil {
		t.Fatalf("no confirm link on the requested action card: %v", err)
	}
	counts([4]int{1, 0, 0, 1})
	var operations int
	if err := f.worktreeStartRig.db.QueryRowContext(ctx, "SELECT count(*) FROM operator_action_steps s JOIN operator_actions a ON a.id=s.action_id WHERE s.kind='operation' AND a.kind='finish'").Scan(&operations); err != nil || operations != 1 {
		t.Fatalf("Request approval stored %d operations: %v", operations, err)
	}
	var path string
	b.do(t, &path, "waitFor", map[string]any{"expression": `location.pathname`})
	id := strings.TrimPrefix(path, "/surface/operator-actions/")
	*x.activeID, *x.statusHref = id, path+"/status.json"
	named("Confirm with passkey")
	tap("operator-key")
	wait(`document.getElementById('operator-answer')?.textContent==='Confirmed by webauthn:fixture-sol'`)
	counts([4]int{1, 0, 0, 2})
	row, err := f.db.OperatorAction(ctx, id, f.now)
	var first struct {
		Gets       []cardGet
		Violations []string
	}
	b.do(t, &first, "waitFor", map[string]any{"expression": `({gets:window.__gets||[],violations:window.__cspv||[]})`})
	gesture, hashErr := approval.OperatorActionMessageHash([32]byte(row.Digest), [32]byte(row.Challenge), row.ExpiresAt)
	if err != nil || hashErr != nil || row.State != "confirmed" || row.ApprovedBy != "webauthn:fixture-sol" || len(first.Gets) != 1 ||
		first.Gets[0].UserVerification != "required" || first.Gets[0].Challenge != base64.RawURLEncoding.EncodeToString(gesture[:]) ||
		len(first.Violations) != 0 {
		t.Fatalf("the first gesture did not confirm the finish: %+v %v %+v", row, err, first)
	}

	// Runner turns: claim, check and commit; then the linked card.
	f.env.operatorCatalogue = func(runnerConfig) []byte { return x.raw }
	if out := f.tick(t); strings.Contains(out, "blocked") {
		t.Fatalf("local hand-off: %s", out)
	}
	draws := 0
	f.env.terminal.random = func(b []byte) error {
		draws++
		for i := range b {
			b[i] = byte(draws*16 + i)
		}
		return nil
	}
	run := func() error {
		turn, stop := f.env.operatorContext(activationTestBudget)
		defer stop()
		return f.env.consumeFinish(turn, f.c, f.h, f.src)
	}
	if err := run(); err != nil {
		t.Fatalf("card turn: %v", err)
	}
	row, err = f.db.OperatorAction(ctx, id, f.now)
	if err != nil || row.State != "awaiting-pr-confirmation" || *x.checks != 1 || *x.outcomes != 1 {
		t.Fatalf("no awaiting card: %+v %v checks %d outcomes %d", row, err, *x.checks, *x.outcomes)
	}
	card, err := f.db.OperatorFinishCard(ctx, operatorPreparationCAS(row))
	if err != nil || card.Request != row.V3ID {
		t.Fatalf("linked card: %+v %v", card, err)
	}
	counts([4]int{1, 1, 0, 2})
	confirmPath := "/surface/confirm/" + card.Request
	issued := "Local commit " + card.SHA + " retained; PR confirmation " + card.Request + " issued at " + confirmPath + "; the runner reads it back after a key confirms it"
	at := func(now int64) { f.now = now }
	// The card's confirm link, read on the action card in Chrome after Refresh status.
	refreshed := func(link bool, reason string) {
		t.Helper()
		named("Refresh status")
		tap("operator-refresh")
		js := `document.getElementById('operator-progress').textContent.includes(` + fmt.Sprintf("%q", reason) + `) && document.getElementById('operator-confirm').hidden===false && document.getElementById('operator-confirm').getAttribute('href')===` + fmt.Sprintf("%q", confirmPath)
		if !link {
			js = `document.getElementById('operator-progress').textContent.includes(` + fmt.Sprintf("%q", reason) + `) && document.getElementById('operator-confirm').hidden===true && !document.getElementById('operator-confirm').hasAttribute('href')`
		}
		if err := b.call(nil, "waitFor", map[string]any{"expression": `!document.getElementById('operator-refresh').disabled && ` + js, "ms": 10000}); err != nil {
			var page string
			_ = b.call(&page, "waitFor", map[string]any{"expression": `JSON.stringify({p: document.getElementById('operator-progress').textContent, h: document.getElementById('operator-confirm').hidden, a: document.getElementById('operator-confirm').getAttribute('href'), s: document.getElementById('operator-state').textContent})`})
			t.Fatalf("the action card after Refresh status: %v\n%s", err, page)
		}
	}
	open(path)
	wait(`document.getElementById('operator-state')?.textContent==='awaiting-pr-confirmation'`)
	refreshed(true, issued)
	// The Chrome expiry row: the card's last second, then its expiry on the injected clock.
	at(card.ExpiresAt - 1)
	refreshed(true, issued)
	if s := status(); s.ConfirmHref != confirmPath {
		t.Fatalf("last second: %+v", s)
	}
	at(card.ExpiresAt)
	expired := "Local commit " + card.SHA + " retained; PR confirmation " + card.Request + " expired before the push was admitted; the commit stays local and unpushed"
	refreshed(false, expired)
	if s := status(); s.ConfirmHref != "" || s.Reason != expired {
		t.Fatalf("expired: %+v", s)
	}
	counts([4]int{1, 1, 0, 2})
	at(card.CreatedAt + 10)
	refreshed(true, issued)

	// The second key gesture: the link tapped, the V3 card confirmed by the virtual authenticator.
	b.do(t, nil, "waitFor", map[string]any{"expression": `(window.__gets=[], true)`})
	named("Confirm the pull request with your key")
	tap("operator-confirm")
	wait(`location.pathname===` + fmt.Sprintf("%q", confirmPath) + ` && document.body.dataset.state === 'ready' && !document.getElementById('go').hidden`)
	named("Approve with your passkey")
	tap("go")
	var v confirmView
	b.do(t, &v, "waitFor", map[string]any{"ms": 30000, "expression": `document.body.dataset.state === 'closed' && { state: document.body.dataset.state,
		status: document.getElementById('status').textContent, receipt: document.getElementById('approval-decision').textContent, approver: document.getElementById('approval-signer').textContent, gets: window.__gets || [], violations: window.__cspv || [] }`})
	v3, ok, err := f.db.VerbRequest(ctx, card.Request)
	digest, _ := hex.DecodeString(card.Digest)
	challenge, _ := hex.DecodeString(card.Challenge)
	h, _ := approval.VerbMessageHash([32]byte(digest), [32]byte(challenge), card.ExpiresAt)
	if err != nil || !ok || v3.Outcome != store.VerbOutcomeApproved || v3.ApprovedBy != "webauthn:fixture-sol" || v.Receipt != v3.DecisionRef ||
		v.Status != "Approval recorded" || len(v.Violations) != 0 || len(v.Gets) != 1 || v.Gets[0].UserVerification != "required" ||
		v.Gets[0].Challenge != base64.RawURLEncoding.EncodeToString(h[:]) {
		t.Fatalf("the second gesture: card %+v row %+v %v %v", v, v3, ok, err)
	}
	counts([4]int{1, 1, 0, 3})
	t.Run("decided-unread", func(t *testing.T) {
		probe := finishRechecks{f: f, start: start, bare: x.bare, trace: x.trace, effectTrace: x.effectTrace, checks: x.checks, outcomes: x.outcomes}
		admin := presetGit(t, x.repo, "-C", f.path(), "rev-parse", "--absolute-git-dir")
		observe := func() [32]byte {
			return finishRecordFixtureFiles(t, f.creds, f.c.World, filepath.Join(f.path(), ".git"),
				filepath.Join(admin, "HEAD"), filepath.Join(admin, "index"), filepath.Join(admin, "gitdir"),
				filepath.Join(admin, "commondir"), filepath.Join(x.repo.repo, ".git", "config"), filepath.Join(f.home, "gh-call-log"))
		}
		before, effects, rows := observe(), probe.state(t), probe.cardRows(t)
		refs := func() string {
			return presetGit(t, x.repo, "--git-dir="+x.bare, "for-each-ref", "--format=%(refname) %(objectname)")
		}
		beforeRefs, records := refs(), *x.recordPosts
		s := status()
		open(path)
		var href string
		b.do(t, &href, "waitFor", map[string]any{"expression": `JSON.stringify([document.getElementById('operator-confirm').hidden, document.getElementById('operator-confirm').getAttribute('href')])`})
		if href != "[true,null]" {
			t.Fatalf("already decided card still offers confirmation: %s", href)
		}
		refreshed(false, issued)
		if s.State != "awaiting-pr-confirmation" || s.ConfirmHref != "" || s.Reason != issued || status() != s ||
			observe() != before || probe.state(t) != effects || probe.cardRows(t) != rows ||
			refs() != beforeRefs || *x.recordPosts != records {
			t.Fatalf("browser reads changed an approved but unread card: %+v", s)
		}
		counts([4]int{1, 1, 0, 3})
	})

	// The runner reads it back (S10c) on its next turn; the same action card shows the verified line.
	var decision struct{ Payload []byte }
	x.request("GET", "/v1/objects/"+v3.DecisionRef+"?payload=true", nil, &decision)
	var decided struct{ RequestRef string }
	if err := json.Unmarshal(decision.Payload, &decided); err != nil || decided.RequestRef == "" {
		t.Fatalf("decision object: %v", err)
	}
	*x.objects = []string{"/v1/objects/" + v3.DecisionRef, "/v1/objects/" + decided.RequestRef}
	at(card.CreatedAt + 20)
	if err := run(); err != nil {
		t.Fatalf("read-back turn: %v", err)
	}
	counts([4]int{1, 1, 1, 3})
	verified := strings.NewReplacer("COMMIT-SHA", card.SHA, "REQUEST-ID", card.Request).Replace(printed)
	open(path)
	wait(`document.getElementById('operator-state')?.textContent==='awaiting-pr-confirmation'`)
	refreshed(false, verified)
	var web struct {
		Violations []string
	}
	b.do(t, &web, "waitFor", map[string]any{"expression": `({violations:window.__cspv||[]})`})
	if s := status(); s.Reason != verified || s.ConfirmHref != "" || len(web.Violations) != 0 || len(*x.objectReads) != 2 {
		t.Fatalf("verified: %+v, CSP %v, object reads %v", s, web.Violations, *x.objectReads)
	}
	if got := presetGit(t, x.repo, "--git-dir="+x.bare, "rev-parse", "HEAD"); got != x.remoteHead {
		t.Fatalf("the walkthrough changed the bare remote: %s", got)
	}
	if _, err := os.Lstat(x.trace); !os.IsNotExist(err) {
		t.Fatalf("a remote write escaped the walkthrough: %v", err)
	}
	b.do(t, nil, "tab", map[string]any{})
}
