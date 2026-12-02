package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/checkrun"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

const fixtureCheckOutput = "fixture check output"
const fixtureCheckDiagnostic = "fixture check diagnostic"

func TestOperatorStartToPRInChrome(t *testing.T) {
	b := startPasskeyBrowser(t)
	t.Setenv("HOME", t.TempDir())
	t.Run("lost-reply-reconnect", func(t *testing.T) {
		r, c, h, runner := operatorActivationFixtureWithRemote(t, fakeLaunchMarker+"exit 0\n", browserTask, fixtureFinishRemote)
		entry, _ := browserPreset(t, r, c)
		// The catalogue supplies the pinned agent and check before start mints
		// the EpisodeStart. The runner must later emit the exact seeded bytes.
		start := entry.Start
		start.Episode = "ep"
		if len(start.Checks) != 1 || start.Checks[0].Unsandboxed {
			t.Fatal("browser preset missing its one pinned sandboxed check")
		}
		// The fixture writer is closed before daemon.New takes writer authority.
		expectedCommit := seedRetainedFinishHistory(t, c.World, finishFixtureReport(&start), start.Checks[0], finishFixtureHead(),
			checkrun.Result{Stdout: fixtureCheckOutput, Stderr: fixtureCheckDiagnostic})
		h = publishBrowserCatalogue(t, r, c, h, entry)
		r.exec(t, "DELETE FROM operator_action_steps; DELETE FROM operator_actions")
		ctx := activationTestContext(t)
		ro, err := store.OpenCredentialsReadOnly(c.Credentials)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = ro.Close() })
		f := &operatorLaunchRig{worktreeStartRig: r, c: c, h: h, runner: runner, ctx: ctx, db: ro, now: r.src.clock()}
		r.src.clock = func() int64 { return f.now }
		r.env.terminal.now = r.src.clock
		health := r.env.client.Transport
		r.env.client.Transport = serviceTransport(func(req *http.Request) (*http.Response, error) {
			if req.URL.Path != "/v1/session/self" {
				return health.RoundTrip(req)
			}
			if req.URL.Host != c.Address || f.token == "" || req.Header.Get("Authorization") != "Bearer "+f.token {
				t.Fatal("fake launch used a session other than the minted fixture")
			}
			data, _ := json.Marshal(f.self)
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(data))), Header: make(http.Header)}, nil
		})
		r.env.operatorSupervisor = func(job operatorLaunchJob, out io.Writer) error { return r.env.executeOperatorLaunch(ctx, job, out) }
		var browserClock atomic.Int64
		browserClock.Store(f.now)
		log := &syncBuffer{}
		d, err := daemon.New(ctx, daemon.Config{DBPath: c.World, CredentialsPath: c.Credentials,
			BindHost: daemon.DefaultBindHost, SurfaceOrigins: []string{"http://localhost:7644"}, ErrorLog: log, ApprovalClock: browserClock.Load})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = d.Close() })
		srv := httptest.NewServer(d.Handler())
		t.Cleanup(srv.Close)
		origin := strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)
		b.do(t, nil, "tab", map[string]any{"authenticator": "uv", "inject": "getRecorder"})
		virtualPasskey(t, b, c.Credentials, origin, "fixture-sol", 97, f.now-10)
		wait := func(js string) {
			t.Helper()
			b.do(t, nil, "waitFor", map[string]any{"expression": js, "ms": 30000})
		}
		open := func(path string) {
			t.Helper()
			b.do(t, nil, "openCard", map[string]any{"url": origin + path, "raw": true})
		}
		tap := func(id string) { t.Helper(); b.do(t, nil, "tap", map[string]any{"id": id}) }
		enter := func(line, control string) {
			t.Helper()
			wait(fmt.Sprintf(`(() => { const e=document.getElementById('addr'); if (!e || !window.World) return false; e.focus(); e.value=%q; return document.activeElement===e; })()`, line))
			b.do(t, nil, "key", map[string]any{"key": "Enter"})
			wait(fmt.Sprintf(`document.getElementById('operator-request')?.textContent===%q`, control))
		}
		confirm := func() (path, id string) {
			t.Helper()
			wait(`location.pathname.startsWith('/surface/operator-actions/oa-') && document.getElementById('operator-key')?.disabled===false &&
 !document.getElementById('operator-key').hidden && document.getElementById('operator-state').textContent==='requested'`)
			b.do(t, &path, "waitFor", map[string]any{"expression": "location.pathname"})
			tap("operator-key")
			wait(`document.getElementById('operator-answer')?.textContent==='Confirmed by webauthn:fixture-sol'`)
			return path, strings.TrimPrefix(path, "/surface/operator-actions/")
		}
		if err := b.call(nil, "openCard", map[string]any{"url": origin + "/surface", "raw": true}); err != nil {
			t.Fatalf("first /surface navigation: %v", err)
		}
		enter(browserStart, "Request action")
		wait(fmt.Sprintf(`(() => { const el=document.getElementById('operator-task'); el.value=%q; el.dispatchEvent(new Event('input')); return true; })()`, browserTask))
		wait(`(() => { const fetchReal=window.fetch.bind(window); window.fetch=async (path, options) => {
 const reply=await fetchReal(path, options); if (path==='/surface/operator-actions' && options?.method==='POST') {
 window.__dropped=reply.status; throw new Error('fixture drops the committed start reply'); } return reply;
 }; return true; })()`)
		tap("operator-request")
		wait(`window.__dropped===200 && document.getElementById('operator-request-info')?.textContent.includes('Request outcome unavailable')`)
		var startID string
		if err := r.db.QueryRowContext(ctx, "SELECT id FROM operator_actions WHERE kind='start' AND state='requested'").Scan(&startID); err != nil {
			t.Fatal(err)
		}
		open("/surface")
		wait(`document.getElementById('operator-request')?.textContent==='Reconnect' && document.getElementById('operator-task').readOnly`)
		tap("operator-request")
		startPath, confirmed := confirm()
		startRow, err := ro.OperatorAction(ctx, confirmed, f.now)
		if err != nil || confirmed != startID || startRow.State != "confirmed" {
			t.Fatalf("start reconnect did not reuse the inert action: %s %s %v", confirmed, startRow.State, err)
		}
		if r.action, err = approval.DecodeOperatorAction(startRow.Action); err != nil || r.action.Task != browserTask {
			t.Fatalf("reconnect changed the signed task: %v", err)
		}
		if out := f.tick(t); out != "" {
			t.Fatalf("prepare the browser start: %s", out)
		}
		f.readPrepared(t)
		if out := f.tick(t); !strings.Contains(out, ": stopped") {
			t.Fatalf("run the fake episode: %s", out)
		}
		open(startPath)
		wait(`document.getElementById('operator-state')?.textContent==='stopped' && document.getElementById('operator-report')?.getAttribute('href')==='/v1/episodes/ep/report'`)
		x := finishRouteForLaunch(t, true, f, srv, expectedCommit)
		open("/surface")
		enter("episode finish "+x.start.Episode+" --preset "+x.start.Preset.Name, "Request approval")
		tap("operator-request")
		finishPath, finishID := confirm()
		*x.activeID, *x.statusHref = finishID, finishPath+"/status.json"
		f.env.terminal.random = func(out []byte) error {
			for n := range out {
				out[n] = byte(n + 17)
			}
			return nil
		}
		turn := func(want error) {
			t.Helper()
			err := f.env.finishTurn(ctx, f.c, f.h, f.src)
			if !errors.Is(err, want) {
				t.Fatalf("finish turn: %v, want %v", err, want)
			}
		}
		turn(nil) // claim, check and commit
		turn(nil) // freeze and put the V3 card
		read := func() (store.OperatorActionRow, store.OperatorFinishJournal) {
			t.Helper()
			row, err := ro.OperatorAction(ctx, finishID, f.now)
			if err != nil {
				t.Fatal(err)
			}
			j, err := ro.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(row))
			if err != nil {
				t.Fatal(err)
			}
			return row, j
		}
		awaiting, prepared := read()
		if len(prepared.Checks) != 1 || !finishWorldEvidence(ctx, c.World, prepared.Checks[0]) {
			t.Fatal("local prep did not retain the exact check outcome in World")
		}
		// S11m (judge-470 B1): the receipt must name the one commit the runner POSTed, and that
		// object must carry the fixture's own start, independently of the seeded history.
		var posted demoCommit
		if len(*x.commits) != 1 || json.Unmarshal((*x.commits)[0], &posted) != nil || len(posted.Objects) != 1 {
			t.Fatalf("runner posted %d outcome commits, want exactly one", len(*x.commits))
		}
		var written taskOutcome
		check := start.Checks[0]
		want := store.OperatorFinishCheck{Name: check.Name, Result: "passed", Ref: posted.Objects[0].Hash, Entry: posted.Entry.Header.EntryIndex}
		if err := json.Unmarshal(posted.Objects[0].Payload, &written); err != nil || prepared.Checks[0] != want ||
			hashref.SumSHA256(posted.Objects[0].Payload).String() != want.Ref || written.EpisodeID != start.Episode ||
			written.Agent != start.Agent || written.Task != check.Name || written.Label != "episode-finish" || written.Arm != "world" ||
			written.Run != 1 || written.Outcome.Class != "PASS" || !slices.Equal(written.Grading.Argv, check.Argv) ||
			!written.Outcome.StdoutOk || !written.Outcome.CompileOk || written.Grading.GraderVersion != "trial-grader/1" ||
			written.Outcome.StdoutHead != fixtureCheckOutput || written.Outcome.StderrHead != fixtureCheckDiagnostic {
			t.Fatalf("World evidence differs from the runner's own write: receipt %+v, want %+v; outcome %+v (%v)",
				prepared.Checks[0], want, written, err)
		}
		card, err := ro.OperatorFinishCard(ctx, operatorPreparationCAS(awaiting))
		if err != nil || awaiting.State != "awaiting-pr-confirmation" {
			t.Fatalf("finish has no linked confirmation: %s %v", awaiting.State, err)
		}
		open(finishPath)
		wait(fmt.Sprintf(`document.getElementById('operator-confirm')?.getAttribute('href')===%q`, "/surface/confirm/"+card.Request))
		tap("operator-confirm")
		wait(`document.body.dataset.state==='ready' && !document.getElementById('go').hidden`)
		tap("go")
		wait(`document.body.dataset.state==='closed' && document.getElementById('status')?.textContent==='Approval recorded'`)
		decision, found, err := ro.VerbRequest(ctx, card.Request)
		if err != nil || !found || decision.Outcome != store.VerbOutcomeApproved {
			t.Fatalf("browser V3 confirmation was not durable: %v", err)
		}
		var object struct{ Payload []byte }
		x.request("GET", "/v1/objects/"+decision.DecisionRef+"?payload=true", nil, &object)
		var proof struct{ RequestRef string }
		if err := json.Unmarshal(object.Payload, &proof); err != nil || proof.RequestRef == "" {
			t.Fatalf("browser decision missing exact request link: %v", err)
		}
		*x.objects = []string{"/v1/objects/" + decision.DecisionRef, "/v1/objects/" + proof.RequestRef}
		f.now = card.CreatedAt + 20
		browserClock.Store(f.now)
		if err := f.env.touchRunner(f.c, &f.h); err != nil {
			t.Fatal(err)
		}
		turn(nil) // read back exact V3 proof and reserve push
		url, calls, pushLog := pinBrowserPRTools(t, x, card)
		turn(nil)                          // push once to the bare remote
		turn(errOperatorFinishPRUncertain) // create writes one PR and loses the reply
		_, pending := read()
		if !pending.PRPending || pending.PR.URL != "" || string(readStartFixtureFile(t, calls)) != "create\n" {
			t.Fatal("lost create reply did not leave exactly one unproven PR reservation")
		}
		open(finishPath)
		wait(`document.getElementById('operator-progress')?.textContent.includes('outcome unproven') && !document.getElementById('operator-pr')`)
		turn(nil) // adopt exactly the matching PR through read-back
		_, reconciled := read()
		if reconciled.PRPending || reconciled.PR.URL != url ||
			string(readStartFixtureFile(t, calls)) != "create\n" || string(readStartFixtureFile(t, pushLog)) != "push\n" {
			t.Fatal("lost create reply was not reconciled read-only to the exact PR")
		}
		*x.recordGate = func(*http.Request) (bool, bool) { return true, false }
		turn(nil) // record through the actual daemon mux
		// Freeze targets, dispatch and observe detach, dispatch and observe
		// revoke, then publish the terminal receipt.
		for range 6 {
			turn(nil)
		}
		row, journal := read()
		if row.State != "succeeded" || journal.PR.URL != url || journal.RecordRef == "" {
			t.Fatalf("runner omitted the exact recorded PR: %s %q %q", row.State, journal.PR.URL, journal.RecordRef)
		}
		open(finishPath)
		if err := b.call(nil, "waitFor", map[string]any{"ms": 10000, "expression": fmt.Sprintf(`document.getElementById('operator-state')?.textContent==='succeeded' && document.getElementById('operator-pr')?.getAttribute('href')===%q`, url)}); err != nil {
			t.Fatalf("exact recorded PR URL missing in Chrome: %v", err)
		}
		var starts, finishes, verbs, pushes, counter int
		err = r.db.QueryRowContext(ctx, `SELECT
			(SELECT count(*) FROM operator_actions WHERE kind='start'),
			(SELECT count(*) FROM operator_actions WHERE kind='finish'),
			(SELECT count(*) FROM verb_requests),
			(SELECT count(*) FROM operator_action_steps WHERE kind='push'),
			(SELECT sign_count FROM webauthn_credentials WHERE name='fixture-sol')`).Scan(&starts, &finishes, &verbs, &pushes, &counter)
		remoteHead := presetGit(t, x.repo, "--git-dir="+x.bare, "rev-parse", "refs/heads/"+x.start.Branch)
		if err != nil || starts != 1 || finishes != 1 || verbs != 1 || pushes != 1 || counter != 4 ||
			*x.checks != 1 || *x.outcomes != 1 || *x.recordPosts != 1 || remoteHead != card.SHA ||
			string(readStartFixtureFile(t, calls)) != "create\n" || string(readStartFixtureFile(t, pushLog)) != "push\n" ||
			string(readStartFixtureFile(t, filepath.Join(r.bin, "ran"))) != "x" {
			t.Fatalf("browser reconnect replayed effects: start=%d finish=%d verbs=%d pushes=%d counter=%d %v",
				starts, finishes, verbs, pushes, counter, err)
		}
		terminal := func() [32]byte {
			admin := presetGit(t, x.repo, "-C", f.path(), "rev-parse", "--absolute-git-dir")
			return finishRecordFixtureFiles(t, f.creds, f.c.World, filepath.Join(f.path(), ".git"),
				filepath.Join(admin, "HEAD"), filepath.Join(admin, "index"), filepath.Join(admin, "gitdir"),
				filepath.Join(admin, "commondir"), filepath.Join(x.repo.repo, ".git", "config"), calls, pushLog)
		}
		before := terminal()
		statusBefore := x.request("GET", finishPath+"/status.json", nil, nil)
		localRefs := presetGit(t, x.repo, "for-each-ref", "--format=%(refname) %(objectname)")
		remoteRefs := presetGit(t, x.repo, "--git-dir="+x.bare, "for-each-ref", "--format=%(refname) %(objectname)")
		turn(store.ErrOperatorMissing)
		if terminal() != before || x.request("GET", finishPath+"/status.json", nil, nil) != statusBefore ||
			presetGit(t, x.repo, "for-each-ref", "--format=%(refname) %(objectname)") != localRefs ||
			*x.checks != 1 || *x.outcomes != 1 || *x.recordPosts != 1 ||
			presetGit(t, x.repo, "--git-dir="+x.bare, "for-each-ref", "--format=%(refname) %(objectname)") != remoteRefs {
			t.Fatal("terminal replay changed the recorded finish")
		}
		b.do(t, nil, "tab", map[string]any{})
	})
}

func pinBrowserPRTools(t *testing.T, x *finishRoute, card store.OperatorFinishCard) (url, calls, pushes string) {
	t.Helper()
	f := x.f
	req, err := approval.DecodeVerb(card.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	scope, err := broker.ParseFinishApprovalScope(req.Scope)
	if err != nil {
		t.Fatal(err)
	}
	url = "https://github.com/" + scope.Repository + "/pull/19"
	fixture := t.TempDir()
	calls, pushes = filepath.Join(fixture, "create"), filepath.Join(fixture, "push")
	body, answer := filepath.Join(fixture, "body"), filepath.Join(fixture, "answer")
	seedStartFixtureFile(t, body, []byte(req.Body))
	// Use the typed terminal lookup's exact fields (ViewPR and finishPRObservation).
	answerWire := []map[string]any{{
		"url": url, "number": 19, "isDraft": scope.Draft, "state": "OPEN", "id": "browser-fixture-pr",
		"headRepository": map[string]string{"name": "approved"}, "headRepositoryOwner": map[string]string{"login": "fixture"},
		"headRefName": scope.Head, "headRefOid": scope.SHA, "baseRefName": scope.Base,
		"title": req.Title, "body": req.Body, "labels": []map[string]string{{"name": "ailang-world"}},
	}}
	seedStartFixtureFile(t, answer, recordFixtureJSON(t, answerWire))
	writeFinishTestTool(t, &f.c, f.c.ToolDirs[0], "gh",
		"[ -z \"${GH_TOKEN+x}${GH_CONFIG_DIR+x}\" ] || exit 98\n"+
			"case \"$1 $2\" in\n"+
			"  'auth status') ;; 'repo view') printf 'WRITE\\n';;\n"+
			"  'label list') case \" $* \" in *' --jq '*) printf 'true\\n';; *) printf '[{\"name\":\"ailang-world\"}]\\n';; esac;;\n"+
			"  'pr list') if [ -e "+shellQuote(calls)+" ]; then /bin/cat "+shellQuote(answer)+"; else printf '[]\\n'; fi;;\n"+
			"  'pr create') while [ \"$#\" -gt 0 ]; do if [ \"$1\" = --body-file ]; then /usr/bin/cmp -s \"$2\" "+shellQuote(body)+" || exit 95; fi; shift; done; printf 'create\\n' >> "+shellQuote(calls)+"; exit 2;;\n"+
			"  *) exit 96;; esac\n")
	git, bare := shellQuote(x.repo.git), shellQuote(x.bare)
	approved := shellQuote(fixtureFinishRemote)
	writeFinishTestTool(t, &f.c, f.c.ToolDirs[0], "git",
		"for arg; do case \"$arg\" in fetch|clone|pull|send-pack|fetch-pack|receive-pack|upload-pack|remote|submodule) exit 96;; esac; done\n"+
			"case \" $* \" in\n"+
			" *' ls-remote --symref '*) exec "+git+" --git-dir=/dev/null ls-remote --symref -- "+bare+" HEAD;;\n"+
			" *' ls-remote --heads '*|*' push '*) case \" $* \" in *' push '*) printf 'push\\n' >> "+shellQuote(pushes)+";; esac;\n"+
			"   n=$#; replaced=0; for a; do if [ \"$a\" = "+approved+" ]; then a="+bare+"; replaced=1; fi; set -- \"$@\" \"$a\"; done; [ \"$replaced\" = 1 ] || exit 96; shift \"$n\";;\n"+
			"esac\nexec "+git+" \"$@\"\n")
	presetGit(t, x.repo, "--git-dir="+x.bare, "update-ref", "-d", "refs/heads/"+scope.Head)
	paths := f.env.runnerPaths()
	raw, err := json.Marshal(f.c)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.env.atomic(paths.Record, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := f.env.atomic(paths.Plist, []byte(runnerPlist(paths, f.c, raw)), 0600); err != nil {
		t.Fatal(err)
	}
	return url, calls, pushes
}
