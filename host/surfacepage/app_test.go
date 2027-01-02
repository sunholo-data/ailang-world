package surfacepage

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// fixtureDist is the approved working copy, which the app is ported from.
var fixtureDist = filepath.Join("..", "..", "design_docs", "mockups", "surface-app-v3", "dist")

// TestSurfaceAppMatchesWorkingCopy: app.css is the fixture's but for its
// three font URLs, the logo is the fixture's, and the shell inlines the same
// logo markup and keeps the fixture's header and stage.
func TestSurfaceAppMatchesWorkingCopy(t *testing.T) {
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(fixtureDist, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for _, f := range []string{"Montserrat-Variable.ttf", "IBMPlexMono-Regular.ttf", "IBMPlexMono-Medium.ttf"} {
		if _, _, ok := Font(f); !ok {
			t.Fatalf("font %s is not embedded", f)
		}
		if !strings.Contains(string(AppStyle), "url('/surface/fonts/"+f+"')") {
			t.Errorf("AppStyle does not reference self-hosted font %s", f)
		}
	}
	style := string(AppStyle)
	for _, rule := range []string{"a.brand", "a.brand:hover", "a.brand:focus-visible"} {
		if !strings.Contains(style, rule) {
			t.Errorf("the brand link lacks %q", rule)
		}
	}
	logo := read("ailang-logo.svg")
	if !bytes.Equal(logo, AppLogo) {
		t.Error("ailang-logo.svg differs from the working copy")
	}
	if !strings.HasPrefix(string(AppLogo), "<svg") || bytes.IndexByte(AppLogo, 0) >= 0 {
		t.Error("the logo is not SVG text")
	}
	inner := string(logo)
	inner = inner[strings.Index(inner, ">")+1 : strings.LastIndex(inner, "</svg>")]
	shell := string(AppShell)
	if !strings.Contains(shell, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512" width="32" height="32" role="img" aria-label="AILANG"><title>AILANG</title>`+inner+`</svg>`) {
		t.Error("the shell does not inline the logo's own markup")
	}
	index := string(read("index.html"))
	for _, part := range []string{"<header class=\"hdr\">", `<nav class="crumbs" id="crumbs" aria-label="Where you are"></nav>`, `<span class="prompt">world&gt;</span>`,
		`<span class="hmsg" id="hmsg"></span>`, `<section class="layer" id="L0" aria-label="The world timeline"><div class="canvas" id="tl"></div></section>`,
		`<section class="layer" id="L1" aria-label="One brane"><div class="canvas" id="br"></div></section>`, `<div class="tip" id="tip" hidden></div>`} {
		if !strings.Contains(index, part) || !strings.Contains(shell, part) {
			t.Errorf("the shell lost the working copy's %q", part)
		}
	}
	// The working copy's brand is a span; the app's is the link home, with the same children.
	brand := `<a class="brand" id="home" href="/surface" aria-label="World: back to the timeline">` + "\n      " + `<span class="logo-tile"><svg `
	if !strings.Contains(index, `<span class="brand">`+"\n      "+`<span class="logo-tile">`) {
		t.Error("the working copy's brand is no longer a span")
	}
	if strings.Count(shell, `class="brand"`) != 1 || !strings.Contains(shell, brand) || strings.Contains(shell, `<span class="brand">`) {
		t.Errorf("the shell's brand is not %q", brand)
	}
	if !strings.Contains(shell, `</svg></span>`+"\n      "+`<span class="brand-name">World</span>`+"\n    </a>") {
		t.Error("the brand link does not hold the logo and \"World\"")
	}
	for _, banned := range []string{"SPIKE_DATA", "spike-data", "data.js"} {
		if strings.Contains(string(AppScript), banned) || strings.Contains(shell, banned) {
			t.Errorf("the app still names %s", banned)
		}
	}
	for _, name := range []string{"data.js", "spike-data.json"} {
		if _, err := os.Stat(filepath.Join("app", name)); err == nil {
			t.Errorf("app/%s is embedded", name)
		}
	}
}

// The page root is <html data-app>, so a click handler that looks for closest('[data-app]')
// matches every click on the page and swallows the rest of the dispatcher (it once killed the
// toolbar, zoom and paging). Element attributes in app.js must not be a bare data-app.
func TestSurfaceAppNoRootAttributeSelector(t *testing.T) {
	if !bytes.Contains(AppShell, []byte("<html lang=\"en\" data-app>")) {
		t.Skip("the page root no longer carries data-app")
	}
	if m := regexp.MustCompile(`\[data-app\]|\bdata-app="|dataset\.app\b`).Find(AppScript); m != nil {
		t.Fatalf("app.js uses %q, which also matches the page root <html data-app>", m)
	}
}

func TestSurfaceAppShellAssembly(t *testing.T) {
	if bytes.Contains(AppShell, []byte(AppStylesheetLink)) || bytes.Count(AppShell, []byte("<style>")) != 1 {
		t.Fatal("the stylesheet is linked, not inlined once")
	}
	got := inlineStyle([]byte("a"+AppStylesheetLink+"b"), []byte("x{}"))
	if string(got) != "a<style>\nx{}</style>b" {
		t.Errorf("inlineStyle = %q", got)
	}
	for _, bad := range []struct{ index, css string }{{"no link", "x{}"}, {AppStylesheetLink + AppStylesheetLink, "x{}"}, {AppStylesheetLink, "</STYLE><script>"}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("inlineStyle(%q, %q) did not refuse", bad.index, bad.css)
				}
			}()
			inlineStyle([]byte(bad.index), []byte(bad.css))
		}()
	}
	for _, seam := range []string{"adaptModel", "layoutGraph", "frontHTML", "parseAppQuery", "addressTarget", "lookOf"} {
		if !strings.Contains(string(AppScript), seam) {
			t.Errorf("app.js lacks %s", seam)
		}
	}
	if !regexp.MustCompile(`if \(typeof module !== 'undefined'\) module\.exports = \{`).Match(AppScript) {
		t.Error("app.js's pure part is not exported for node")
	}
}

// TestSurfaceAppPure runs app.js's pure part under node on N1's committed
// goldens, with surface.js's parseAddress for the address bar. It skips only
// when no node exists; with WORLD_EXEC_NODE set, a harness that cannot run fails.
func TestSurfaceAppPure(t *testing.T) {
	node := os.Getenv("WORLD_EXEC_NODE")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Skip("node unavailable locally")
		}
	}
	dir := t.TempDir()
	files := map[string][]byte{"app.js": AppScript, "surface.js": Script, "harness.js": []byte(appHarness)}
	for name, src := range map[string]string{
		"golden":      filepath.Join("..", "agui", "testdata", "stream_fixture.golden"),
		"model.json":  filepath.Join("testdata", "model-rig.golden.json"),
		"stacks.json": filepath.Join("testdata", "stack-rig.golden.json"),
		"index.json":  filepath.Join("..", "surface", "testdata", "index-rig.json"),
		"review.json": filepath.Join("testdata", "review-hash-vectors.json"),
	} {
		b, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = b
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, filepath.Join(dir, "harness.js"))
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node harness: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "APP HARNESS PASS") {
		t.Fatalf("harness manifest missing: %s", out)
	}
}

const appHarness = `
const assert = require('node:assert/strict');
const fs = require('node:fs');
const app = require('./app.js');
const seams = require('./surface.js');
const model = JSON.parse(fs.readFileSync('model.json', 'utf8'));
const stacks = JSON.parse(fs.readFileSync('stacks.json', 'utf8'));
const index = JSON.parse(fs.readFileSync('index.json', 'utf8'));
assert.deepEqual(Object.keys(app).sort(), ['LEVELS', 'REPO_ACCENTS', 'activityElevationOf', 'adaptModel', 'addressTarget', 'agentLine', 'agentStateOf', 'agentStatePillHTML', 'appHashURL', 'appPath', 'applyDelta', 'appRunTaskBrief', 'appChainBrief', 'approvalEvidencePath', 'appsCatalogOf', 'appsViewHTML', 'appWorkspaceHTML', 'appWorkspaceLiveHTML', 'appWorkspaceRunsOf', 'barHTML', 'blendXS', 'blobPath', 'blockedEpisodesOf', 'buildReviewFollowUpPayload', 'cleanTitle', 'createOverviewViews', 'crumbsHTML', 'decidedHTML', 'decisionNodesOf', 'episodeLifecyclePill', 'episodeLivePath', 'episodePrimaryActionHTML', 'episodeViewsPath', 'esc', 'evaluateApprovalGate', 'evaluateEvidenceFreshness', 'evidenceDigestShapeOk', 'fetchCoherent', 'finishMatchesNode', 'filePath', 'filePreviewHTML', 'fileEvidenceHTML', 'renderMarkdownHTML', 'filesTabHTML', 'frontHTML',
  'geometry', 'headAppsDockHTML', 'isAppState', 'isSharedKey', 'layoutGraph', 'levelXs', 'clampTip', 'liveRefreshDelay', 'liveRequest', 'liveStatus', 'liveTabHTML', 'lookOf', 'needsYouHTML', 'nextBackoff', 'notifications', 'nowHealthHTML', 'openRunningHTML', 'parseAppHash', 'parseAppQuery', 'parseReviewHash', 'prettyModel', 'projectHeadsModel', 'railHTML', 'refusedReposHTML', 'renderReviewConnectorCalls', 'renderReviewEvidencePanel', 'renderReviewFollowUpPanel', 'replaceNowCard', 'repoAccentFor', 'reviewHashURL', 'reviewNotificationTarget', 'reviewViewHTML', 'rowLabel', 'serviceLineHTML', 'shortEvidenceDigest', 'shortTitle', 'sourcesHTML', 'splitFrames', 'stackBars', 'stackPath', 'summaryOf', 'todayHTML', 'verdict', 'waitingOnYouLabel',
  'VERB_ROUTE_BUDGET_MS', 'askVerb', 'verbAct', 'verbOutcome', 'verbPanel', 'goWith', 'addressGo', 'operatorCardHref', 'operatorDraft', 'operatorRequestControl', 'showOperatorReview',
  'withApps', 'APPS_KEY', 'projectFilter', 'osLauncher'].sort());
assert.equal(app.operatorCardHref(null, 'ep'), '');

assert.equal(app.serviceLineHTML(undefined), '');
// Row 201 A3: Needs you is the pending requests, each a link to its card; a refused row shows why, with no link.
assert.equal(app.needsYouHTML(null, 0), '<div class="nsec" data-needs><div class="nh" style="color:var(--sub)">Needs you · 0</div><div class="nl sub">Nothing needs you</div></div>');
{ const h = app.needsYouHTML({now: 1000, pending: [{id: 'mr-0123456789abcdef', episode: 'w<1>', agent: 'claude', grants: 2, expires: 1601, recorded: 'webauthn:mark'}, {id: 'mr-00000000000000ff', episode: 'x', refused: 'digest <bad>', recorded: null}]}, 1000);
  assert(h.includes('Needs you · 2') && h.includes('<a id="needs-mr-0123456789abcdef" href="/surface/approve/mr-0123456789abcdef"><b>w&lt;1&gt;</b> · claude · 2 grants · expires in 11 min</a> · approved by webauthn:mark, waiting for the minter</div>'), h);
  assert(h.includes('mr-00000000000000ff · refused: digest &lt;bad&gt;') && !h.includes('/surface/approve/mr-00000000000000ff'), h); }
assert(app.needsYouHTML({pending: [], unavailable: 'the mint requests could not be read'}, 0).includes('>the mint requests could not be read<'));
// Every value is escaped where it lands: hostile text in each field and in the link's id and href (sprint-4 judge A02/A03/A05).
assert.equal(app.needsYouHTML({pending: [{id: 'mr-"><img src=x onerror=1>', episode: 'e', agent: '<img src=x onerror=2>', grants: 1, expires: 60, recorded: '"><script>3</script>'},
  {id: 'mr-<b>"4</b>', episode: 'f', refused: '<i>5</i>'}]}, 0), '<div class="nsec" data-needs><div class="nh" style="color:var(--youShell)">Needs you · 2</div>'
  + '<div class="nl"><a id="needs-mr-&quot;&gt;&lt;img src=x onerror=1&gt;" href="/surface/approve/mr-&quot;&gt;&lt;img src=x onerror=1&gt;"><b>e</b> · &lt;img src=x onerror=2&gt; · 1 grant · expires in 1 min</a>'
  + ' · approved by &quot;&gt;&lt;script&gt;3&lt;/script&gt;, waiting for the minter</div><div class="nl sub">mr-&lt;b&gt;&quot;4&lt;/b&gt; · refused: &lt;i&gt;5&lt;/i&gt;</div></div>');
assert(app.needsYouHTML({pending: [], unavailable: '<i>"down"</i>'}, 0).includes('<div class="nl sub">&lt;i&gt;&quot;down&quot;&lt;/i&gt;</div>'));
// The notification opt-in follows the browser's permission; nothing without the API (the calls above).
assert(app.needsYouHTML(null, 0, 'default').endsWith('<div class="nl sub">Nothing needs you</div><button type="button" class="nl run" id="notify-me">Notify me</button></div>'));
assert(app.needsYouHTML({pending: [{id: 'mr-1', episode: 'e', agent: 'a', grants: 1, expires: 60}]}, 0, 'granted').endsWith(' min</a></div><div class="nl sub" data-notify>Notifications on</div></div>'));
assert(app.needsYouHTML(null, 0, 'denied').endsWith('<div class="nl sub" data-notify>Notifications are blocked for this page</div></div>'));
// A notification per request this tab has not seen, while granted: none on the page's first read, none twice, none for a refused or recorded one.
{ const r1 = {pending: [{id: 'mr-a', episode: 'e1', grants: 2, expires: 50520}]}, r2 = {pending: r1.pending.concat([{id: 'mr-b', episode: 'e<2>', grants: 1, expires: 50580},
    {id: 'mr-c', episode: 'e3', refused: 'bad'}, {id: 'mr-d', episode: 'e4', grants: 3, expires: 60, recorded: 'webauthn:m'}])};
  assert.deepEqual(app.notifications(null, null, 'granted'), {notes: [], seen: null});
  const first = app.notifications(r1, null, 'granted');
  assert.deepEqual(first.notes, []); assert.deepEqual([...first.seen], ['mr-a']);
  assert.equal(app.notifications({}, first.seen, 'granted').seen, first.seen);
  const second = app.notifications(r2, first.seen, 'granted');
  assert.deepEqual(second.notes, [{title: 'World needs you', tag: 'mr-b', body: 'Approve mint request for e<2> (1 grant), expires 14:03', href: '/surface/approve/mr-b'}]);
  assert.deepEqual([...second.seen], ['mr-a', 'mr-b', 'mr-c', 'mr-d']);
  assert.deepEqual(app.notifications(r2, second.seen, 'granted').notes, []);
  const asked = app.notifications(r2, first.seen, 'default');
  assert.deepEqual(asked.notes, []); assert.deepEqual([...asked.seen], ['mr-a', 'mr-b', 'mr-c', 'mr-d']);
  assert.equal(app.notifications({pending: [{id: 'mr-e', episode: 'e5', grants: 2, expires: 50520}]}, new Set(), 'granted').notes[0].body, 'Approve mint request for e5 (2 grants), expires 14:02'); }
// The decision list: the last three decided requests, newest first, and a toggle for all of them; every value escaped.
assert.equal(app.decidedHTML(null, false), '');
assert.equal(app.decidedHTML({decided: []}, true), '');
{ const d = [{episode: 'w<4>', approvedBy: 'webauthn:"m"', at: 50520}, {episode: 'w3', approvedBy: 'ssh:<k>', at: 50460}, {episode: 'w2', approvedBy: 'tty', at: 3600}, {episode: 'w1', approvedBy: 'tty', at: 0}];
  const few = '<div class="nsec" data-decided><div class="nh">Decided</div><button type="button" class="nl run decided-item" data-decided-episode="w&lt;4&gt;">You · Minted · w&lt;4&gt; · webauthn:&quot;m&quot; · 14:02</button>'
    + '<button type="button" class="nl run decided-item" data-decided-episode="w3">You · Minted · w3 · ssh:&lt;k&gt; · 14:01</button><button type="button" class="nl run decided-item" data-decided-episode="w2">You · Minted · w2 · tty · 01:00</button>';
  assert.equal(app.decidedHTML({decided: d}, false), few + '<button type="button" class="nl run" id="decided-all" aria-expanded="false">Show all 4</button></div>');
  assert.equal(app.decidedHTML({decided: d}, true), few + '<button type="button" class="nl run decided-item" data-decided-episode="w1">You · Minted · w1 · tty · 00:00</button><button type="button" class="nl run" id="decided-all" aria-expanded="true">Show fewer</button></div>');
  assert.equal(app.decidedHTML({decided: d.slice(0, 3)}, false), few + '</div>'); }
assert.equal(app.serviceLineHTML({line:'<build & file>',warn:false}), '<div class="nl sub" data-service>&lt;build &amp; file&gt;</div>');
assert.equal(app.serviceLineHTML({line:'restart',warn:true}), '<div class="nl sub" data-service style="color:var(--you)">restart</div>');

const bytes = fs.readFileSync('golden');
const expected = bytes.toString().split('\n\n').slice(0,-1).flatMap(f => f.split('\n').filter(l => l.startsWith('data: ')).map(l => JSON.parse(l.slice(6))));
assert(expected.length > 0);
function chunked(size) {
 const decoder = new TextDecoder(); let tail = '', events = [];
 for (let i = 0; i < bytes.length;) {
   const n = size(); const p = app.splitFrames(tail, decoder.decode(bytes.subarray(i, i+n), {stream:true}));
   i += n; tail = p.tail; events.push(...p.events);
 }
 const p = app.splitFrames(tail, decoder.decode()); events.push(...p.events);
 assert.equal(p.tail, ''); return events;
}
let seed = 188;
for (const size of [() => bytes.length, () => 1, () => {seed = (seed * 1664525 + 1013904223) >>> 0; return 1 + seed % 47;}]) assert.deepEqual(chunked(size), expected);
let cursor = {lastIndex:-1};
for (const e of expected) {
 if (e.type === 'STATE_SNAPSHOT') cursor = {...e.snapshot};
 if (e.type === 'STATE_DELTA') app.applyDelta(cursor, e.delta);
}
assert.equal(cursor.lastIndex, 6);
assert.equal(cursor.logHead, 'sha256:' + '0'.repeat(63) + '7');
assert.equal(typeof cursor.logHead, 'string');
assert.throws(() => app.applyDelta({}, [{op:'replace',path:'/other',value:1}]));
assert.throws(() => app.applyDelta({}, [{op:'add',path:'/lastIndex',value:1}]));
let back = 0;
for (const want of [1,2,4,8,16,30,30]) {back = app.nextBackoff(null,back); assert.equal(back,want);}
assert.equal(app.nextBackoff('4',0),4);
// Live refreshes: the first waits 300 ms, a later one until 2 s after the last ended, and a view change holds it 600 ms.
assert.equal(app.liveRefreshDelay(5000, -Infinity, -Infinity), 300);
assert.equal(app.liveRefreshDelay(5000, 4900, -Infinity), 1900);
assert.equal(app.liveRefreshDelay(9000, 4900, -Infinity), 300);
assert.equal(app.liveRefreshDelay(9000, 4900, 8900), 500);
// The tooltip stays 8 px inside the stage; one larger than the stage starts at 8.
assert.deepEqual(app.clampTip(900, 700, 360, 200, 1000, 800), {x: 632, y: 592});
assert.deepEqual(app.clampTip(-40, -5, 360, 200, 1000, 800), {x: 8, y: 8});
assert.deepEqual(app.clampTip(100, 100, 360, 900, 300, 800), {x: 8, y: 8});
assert.deepEqual(app.liveRequest(1234,7), {threadId:'surface',runId:'surface-7',messages:[],state:{schema:'world/agui-state/v1',lastIndex:1234}});
for (const [s,want] of [
 [{mode:'live',cursor:1234,checked:'14:05',count:0},'Live · up to entry 1234 · checked 14:05'],
 [{mode:'live',count:3},'Live · 3 new entries · refreshing'],
 [{mode:'live',count:1},'Live · 1 new entry · refreshing'],
 [{mode:'paused',reason:'stream limit',wait:4},'Paused: stream limit · retrying in 4 s'],
 [{mode:'hidden'},'Paused while the tab is hidden'],
 [{mode:'unavailable',reason:'the log could not be read'},'Live updates unavailable: the log could not be read'],
 [{mode:'stopped',reason:'unknown cursor'},'Live stopped: unknown cursor']
]) assert.equal(app.liveStatus(s),want);

const hollow = s => { for (const w of ['undefined', 'NaN', 'null', '[object']) assert(!s.includes(w), 'rendered ' + w + ': ' + s.slice(Math.max(0, s.indexOf(w) - 80), s.indexOf(w) + 40)); };

// ---- adaptModel: every state of model.json, on its lane, with the links as edges.
const T = app.adaptModel(model);
const all = model.lanes.flatMap(l => l.states.map(s => [l.key, s]));
assert.equal(Object.keys(T.N).length, all.length);
for (const [key, s] of all) { assert.equal(T.N[s.id].lane, key); assert.equal(T.N[s.id].title, s.title); assert.equal(T.N[s.id].summary, s.summary); }
for (const k of model.links) { assert(T.kids[k.from].includes(k.to)); assert(T.parents[k.to].includes(k.from)); }
const shared = model.lanes[0].states.filter(s => s.kind === 'shared').sort((a, b) => a.rank - b.rank).map(s => s.id);
assert.deepEqual(T.SH, shared);
assert.equal(T.TT.length, T.NS + 1);
assert.deepEqual(T.TT, [...new Set([...all.map(([, s]) => Date.parse(s.at)), Date.parse(model.now)])].sort((a, b) => a - b));
assert.equal(T.TT[T.presentIndex], Date.parse(model.now));
for (const [, state] of all) assert.equal(T.TT[T.timeIndex.get(state.id)], Date.parse(state.at), state.id);
for (let i = 1; i < T.SH.length; i++) assert(T.parents[T.SH[i]].includes(T.SH[i - 1]), 'the shared line');
// Rows: the newest brane above, three below, the rest quiet; every brane lane exactly once.
const branes = model.lanes.slice(1).map(l => l.key);
assert.deepEqual([...T.above, ...T.below, ...T.quiet].sort(), branes.slice().sort());
const newest = model.lanes.slice(1).filter(l => l.states.some(s => s.kind === 'step'))
  .map(l => [l.key, Math.max(...l.states.filter(s => s.kind === 'step').map(s => s.rank))]).sort((a, b) => b[1] - a[1]).map(x => x[0]);
assert(newest.length >= 4 && T.quiet.length >= 1, 'the rig fills every row kind');
assert.deepEqual(T.above, newest.slice(0, 1)); assert.deepEqual(T.below, newest.slice(1, 4));
assert.deepEqual(T.ROWS, [...T.above, 'shared', ...T.below, 'other']);
assert.equal(T.LY.shared, 320); assert.equal(T.LY[T.above[0]], 182);
for (const [key, s] of all) {
  const r = T.rowOf(s.id);
  assert.equal(r, s.kind === 'shared' ? 'shared' : key === 'shared' ? 'dip' : T.quiet.includes(key) ? 'other' : key, s.id);
}
assert.equal(T.nameOf('shared'), 'Shared world'); assert.equal(T.nameOf('row-189'), 'World onboarding'); assert.equal(T.laneTitle('row-189'), 'World onboarding · row 189');
assert.equal(T.laneTitle('row-139'), 'row 139', 'a lane named by its row is not "row 139 · row 139"');
assert.equal(app.rowLabel('x', null), 'x');
assert.equal(T.lastState('row-189').id, model.lanes.find(l => l.key === 'row-189').states.slice(-1)[0].id);

// ---- levelXs and blendXS: five levels, steps get their slot, time never runs backwards.
assert.equal(T.LX.length, 5); assert.deepEqual(app.LEVELS.map(l => l.name), ['Close', 'Steps', 'Hours', 'Days', 'Weeks']);
T.LX.forEach((xs, k) => {
  assert.equal(xs.length, T.NS + 1); assert.equal(xs[0], 220);
  for (let i = 1; i < xs.length; i++) { assert(xs[i] >= xs[i - 1], 'level ' + k + ' runs backwards'); if (k <= 1) assert(xs[i] - xs[i - 1] >= app.LEVELS[k].G - 1e-9); }
});
assert.deepEqual(app.blendXS(T.LX, 1), T.LX[1]);
app.blendXS(T.LX, 4).forEach((x, i) => assert(Math.abs(x - T.LX[4][i]) < 1e-6, 'Weeks is the last level'));
app.blendXS(T.LX, 2.5).forEach((x, i) => assert(x >= Math.min(T.LX[2][i], T.LX[3][i]) && x <= Math.max(T.LX[2][i], T.LX[3][i])));
const gap = [Date.parse('2026-09-01T00:00:00Z'), Date.parse('2026-10-01T00:00:00Z'), Date.parse('2026-10-01T01:00:00Z')];
assert.equal(app.levelXs(gap)[4][1] - 220, 64, 'a quiet month is an axis break, not a month of axis');

// ---- layoutGraph: at every zoom, every state is drawn once, as a node or inside a bubble.
for (const u of [0, 0.5, 1, 2, 3, 4]) {
  const xs = app.blendXS(T.LX, u), g = app.layoutGraph(T, xs);
  const drawn = Object.values(g.DISP).flatMap(d => d.ids).sort();
  assert.deepEqual(drawn, Object.keys(T.N).sort(), 'zoom ' + u);
  for (const id of Object.keys(T.N)) { assert(g.DISP[g.REP[id]].ids.includes(id)); assert.equal(g.POS[id][0], xs[T.timeIndex.get(id)]); assert(Number.isFinite(g.POS[id][1])); }
  for (const id of g.LABELED) assert(!id.startsWith('c:') && T.N[id].kind !== 'shared');
  for (const [id, d] of Object.entries(g.DISP)) assert.equal(id.startsWith('c:'), d.ids.length > 1);
}
const steps = app.layoutGraph(T, T.LX[1]);
for (const s of T.STEPS) {
  const m = T.mergeOf(s.id);
  if (m) assert.equal(Math.sign(steps.POS[s.id][0] - steps.POS[m][0]), Math.sign(Date.parse(s.at) - Date.parse(T.N[m].at)), s.id + ' uses its own time');
}

// A branch need not have a merge to appear on the axis. Missing timestamps
// get one slot before history, simultaneous states share x and drafts use now.
const branch = app.adaptModel({now:'2026-10-01T00:00:00Z', lanes:[
  {key:'trial', states:[
    {id:'a', kind:'step', rank:0, at:'2026-09-01T00:00:00Z'},
    {id:'tie', kind:'open', rank:1, at:'2026-08-31T20:00:00-04:00'},
    {id:'future', kind:'open', rank:2, at:'2026-10-02T00:00:00Z'},
    {id:'unknown', kind:'step', rank:3},
    {id:'invalid', kind:'open', rank:4, at:'unrecorded'},
    {id:'draft', kind:'draft', rank:5, at:'2026-09-23T00:00:00Z', draft:true},
  ]},
], links:[{from:'a', to:'tie'}]});
assert.equal(branch.SH.length, 0);
assert.deepEqual(branch.ROWS, ['trial']);
assert.equal(branch.TT.length, 4);
assert(branch.undated);
assert.equal(branch.timeIndex.get('unknown'), 0);
assert.equal(branch.timeIndex.get('invalid'), 0);
assert.equal(branch.timeIndex.get('draft'), branch.presentIndex);
assert.equal(branch.timeIndex.get('future'), branch.NS);
assert(branch.presentIndex < branch.NS);
assert.deepEqual(branch.parents.tie, ['a']);
for (const xs of branch.LX) {
  const {POS, DISP, REP} = app.layoutGraph(branch, xs, 'tie');
  assert.equal(POS.a[0], POS.tie[0]);
  assert.equal(POS.tie[0], DISP[REP.tie].x);
  assert(POS.a[0] < POS.draft[0] && POS.draft[0] < POS.future[0]);
  assert(Object.values(POS).every(at => at.every(Number.isFinite)));
}
const withoutClock = app.adaptModel({now:'unknown', lanes:[]});
assert(!withoutClock.nowKnown && !withoutClock.dated);
assert(withoutClock.TT.every(Number.isFinite));

// ---- The brane view, on every committed stack.
const w189d = stacks.find(s => s.front.id.startsWith('f36428a'));
for (const S of stacks) {
  const F = S.front, html = app.frontHTML(S, T);
  hollow(html);
  assert(html.includes(app.esc(app.cleanTitle(F.title) || F.label)), 'headline ' + F.id);
  assert(html.includes(app.esc(F.position)) && html.includes(app.esc(F.exact)));
  assert.equal((html.match(/data-read="/g) || []).length, (F.reads || []).length, 'one chip per read source');
  assert(!html.includes('From the agent') && !html.includes('row 151'), 'no output advertises an absent view');
  if (!F.files && !F.landedFiles && F.landedFileCount == null) assert(app.filesTabHTML(F).includes('No file records are available'), 'absent files are a gap: ' + F.id);
  if (F.kind === 'step' && !F.episode) assert(html.includes('No episode record for this step'), F.id);
  if (F.kind === 'shared') { assert(!html.includes('Grants')); assert.equal((html.match(/via">parent</g) || []).length, F.parents.length); }
  if (!F.decisions.length && !Object.values(F.checks).some(value => value != null && value !== '')) {
    assert(!html.includes('What happened'), 'no empty history column: ' + F.id);
  }
  const bars = app.stackBars(S.earlier, -1).concat(app.stackBars(S.later, 1));
  const want = [S.earlier, S.later].reduce((a, cols) => a + cols.slice(0, 3).reduce((b, c) => b + Math.min(3, c.cards.length), 0), 0);
  assert.equal(bars.length, want); assert.equal(new Set(bars.map(b => b.key)).size, bars.length);
  bars.forEach(b => { hollow(app.barHTML(b)); assert(b.width > 0 && b.op >= 0.35 && b.op <= 1); });
  const rail = app.railHTML(S);
  hollow(rail);
  assert.equal((rail.match(/aria-current="true"/g) || []).length, 1);
  assert.equal((rail.match(/class="rrow"/g) || []).length, Math.min(15, S.rail.length));
}
const dh = app.frontHTML(w189d, T);
assert(dh.includes('4/4 graders · 2 rounds · 13.5 agent-minutes'), 'w189d measured checks');
assert(dh.indexOf('>Inputs<') < dh.indexOf('>What happened<') && dh.indexOf('>What happened<') < dh.indexOf('>Outputs<'));
const decisionPositions = w189d.front.decisions.map(d => dh.indexOf(app.esc(d.text)));
assert(decisionPositions.every((p, i) => p >= 0 && (i === 0 || p > decisionPositions[i - 1])), 'recorded events retain chronological order');
assert(dh.includes('↑ Came from · 8 reads over 4 files'));
assert.equal((dh.match(/data-read="/g) || []).length, 4);
assert(dh.includes('Task title</h3>') && dh.includes('<p>row-189-M5-plugin</p>'));
assert(dh.includes('Grants: not recorded yet.'), 'grants are not in the records');
assert(dh.includes('data-go="0ee1945ffba795812f06dce95998b646adfac343"') && dh.includes('via">built on<'));
assert(dh.includes('data-go="90035557b2012895551867c0ebe2f36b853aac09"'), 'led to its merge');
assert.equal((dh.match(/class="act"/g) || []).length, w189d.front.decisions.length);
const legacyFiles = app.filesTabHTML(w189d.front);
assert(legacyFiles.includes('Recorded step reads') && legacyFiles.includes('Recorded step changes'));
assert.equal((legacyFiles.match(/data-file-row=/g) || []).length,
  w189d.front.files.length + w189d.front.reads.reduce((n, group) => n + group.files.length, 0));
// Absent stays absent: a stack without the optional fields renders gaps, not values.
const bare = JSON.parse(JSON.stringify(w189d));
for (const k of ['reads', 'readCalls', 'readFiles', 'files', 'filesTruncated', 'landedFiles', 'landedFileCount', 'task', 'model', 'summary', 'mergedInto', 'builtOn']) delete bare.front[k];
bare.front.checks = {}; bare.front.decisions = [];
const bh = app.frontHTML(bare, T);
hollow(bh);
for (const gap of ['Reads: not recorded for this step.', 'Grants: not recorded yet.']) assert(bh.includes(gap), gap);
assert(!bh.includes('What happened') && !bh.includes('Agent</span>') && !bh.includes('Task title</span>') && !bh.includes('Came from'));

// The merge's Git paths provide a fallback, with their own provenance and no invented grading.
const gitFiles = [
  {path: 'asset/scene & <room>.tscn', status: 'A'},
  {path: 'src/a/same.go', status: 'M'},
  {path: 'src/b/same.go', status: 'D'},
  ...Array.from({length: 5}, (_, n) => ({path: 'docs/deep/file-' + n + '.md', status: 'M'})),
];
function detailWith(fields) {
  const html = app.frontHTML({...bare, front: {...bare.front, ...fields}}, T);
  hollow(html);
  return html;
}
// The Files tab keeps historical step changes separate from committed paths and actual episode evidence.
const filesWith = (fields, activity) => app.filesTabHTML({...bare.front, ...fields}, activity);
const merged = filesWith({landedFiles: gitFiles, landedFileCount: 8});
assert(merged.includes('In the merge <span>8</span>'));
assert(merged.includes('>Added<') && merged.includes('>Modified<') && merged.includes('>Deleted<'));
assert(merged.includes('data-file-path="asset/scene &amp; &lt;room&gt;.tscn"') && merged.includes('src/a/same.go') && merged.includes('src/b/same.go'));
const carriageReturn = filesWith({landedFiles: [{path: 'docs/line\rbreak.md', status: 'M'}], landedFileCount: 1});
assert(carriageReturn.includes('data-file-path="docs/line&#13;break.md"'));
assert(app.filePath('world:brane:shared', 'world:commit:abc', 'docs/line\rbreak.md').endsWith('path=docs%2Fline%0Dbreak.md'));
assert(!merged.includes('file-more') && merged.includes('docs/deep/file-4.md'));
assert.equal((merged.match(/data-file-row=/g) || []).length, gitFiles.length);
const sharedFiles = filesWith({kind: 'shared', episode: '', parents: [], landedFiles: gitFiles, landedFileCount: 10});
assert(sharedFiles.includes('In the commit <span>8</span>') && sharedFiles.includes('2 committed file paths unavailable.'));
assert(!sharedFiles.includes('In the merge'));
const emptyStep = filesWith({files: [], filesTruncated: 0, landedFiles: gitFiles, landedFileCount: 8});
assert(emptyStep.includes('No recorded step file changes.') && emptyStep.includes('In the merge') && emptyStep.includes('src/a/same.go'));
const partialStep = filesWith({files: [gitFiles[0]], filesTruncated: 1, landedFiles: gitFiles, landedFileCount: 8});
assert(partialStep.includes('Recorded step changes <span>1</span>') && partialStep.includes('1 recorded step file path unavailable.'));
assert(partialStep.includes('In the merge') && partialStep.includes('src/a/same.go'));
assert(filesWith({landedFileCount: 0, landedFiles: []}).includes('No committed file changes.'));
const evidencePath = 'docs/a & b.md';
const episodeFiles = filesWith({trajectoryEpisode:'e1', landedFiles: [{path:evidencePath,status:'M'}], landedFileCount:1}, {
  status:'partial', reads:[{path:evidencePath,count:2}], writes:[{path:evidencePath,count:1,op:'workspace-edit'}],
  produced:[{path:'reports/log.txt',count:1}], omitted:{writes:1}, deltaGaps:1
});
for (const source of ['episode-read','episode-write','committed']) assert(episodeFiles.includes('data-file-path="docs/a &amp; b.md" data-file-source="' + source + '"'));
assert(episodeFiles.includes('2 reads') && episodeFiles.includes('Last: edit') && episodeFiles.includes('Changes observed after commands'));
assert(!episodeFiles.includes('data-file-path="reports/log.txt"') && episodeFiles.includes('Some path records were omitted.'));
assert(filesWith({trajectoryEpisode:'e1'}, {status:'complete', reads:[],writes:[],produced:[]}).includes('No file activity was recorded'));
assert(filesWith({trajectoryEpisode:'e1'}, {status:'unavailable'}).includes('Episode file activity is unavailable'));
assert(app.filePath('world:brane:shared','world:commit:abc',evidencePath,'episode-write').endsWith('path=docs%2Fa%20%26%20b.md&source=episode-write'));
const fullTask = '# Inspect the run\n\nUse <room> & preserve the next line.\n\n- First file\n- **Second file**\n\nLast line.';
const task = detailWith({task: 'Short recorded task', taskBody: fullTask, taskRedacted: true});
assert(task.includes('<h4>Inspect the run</h4>') && task.includes('<p>Use &lt;room&gt; &amp; preserve the next line.</p>'));
assert(task.includes('<ul><li>First file</li><li><strong>Second file</strong></li></ul>') && task.includes('<p>Last line.</p>'));
assert(!task.includes('Read full task') && !task.includes('Short recorded task') && task.includes('Sensitive task text was redacted.'));
const sameTask = detailWith({task: 'Already short', taskBody: 'Already short'});
assert(sameTask.includes('Task request</h3>') && sameTask.includes('<p>Already short</p>'));
const liveTask = detailWith({kind: 'open', pr: 0, open: {label: 'Session live'}, taskBody: fullTask});
assert(liveTask.includes('<h4>Inspect the run</h4>') && liveTask.includes('<p>Last line.</p>') && liveTask.includes('No worktree changes recorded yet.'));
const reviewed = detailWith({commits: [{id: 'world:commit:123456789', kinds: ['episode-finish'],subject:'A <change>', body:'Detailed summary.'}],
  run: {episode:'ep-1',launches:1,turns:2,costUsd:0,decisions:[{action:'Approved pull request creation',at:'2026-11-21T12:00:00Z'}]}});
assert(reviewed.includes('Episode finish commit <code>12345678</code>') && reviewed.includes('A &lt;change&gt;') && reviewed.includes('Detailed summary.'));
assert(reviewed.includes('Human decisions</h3><ol>') && reviewed.includes('Approved pull request creation'));
assert(reviewed.includes('World tool log</h2>') && reviewed.includes('Completed turns</dt><dd>2') && reviewed.includes('Provider cost</dt><dd>$0.00'));

const metered = detailWith({run:{launches:1, tokens:{input:258254,cacheRead:198784,cacheWrite:0,output:1883,reasoning:24}}});
assert(metered.includes('<dt>Input tokens</dt><dd>258,254') && metered.includes('198,784 read from cache · 0 written to cache'));
assert(metered.includes('<dt>Output tokens</dt><dd>1,883') && metered.includes('24 reasoning'));
assert(!metered.includes('no verified usage totals'));
const partialUsage = detailWith({run:{launches:1,tokens:{cacheRead:0,reasoning:0}}});
assert(partialUsage.includes('0 read from cache') && partialUsage.includes('<dt>Reasoning tokens</dt><dd>0</dd>') && !partialUsage.includes('<dt>Input tokens</dt>'));
const permission = (state,budget,used,remaining) => ({state, grants:[{effect:'Workspace.Write',scope:'worktree',budget,used,remaining}]});
const grants = detailWith({run:{launches:0,permissions:{sessions:[permission('active',80,78,2),permission('active',8,78,0),permission('active',86,78,8)]}}});
assert(grants.includes('Permissions &amp; budgets') && grants.includes('78 used · limit 86 · 8 left') && grants.includes('Grant history · 3'));
assert.equal((grants.match(/<b>Write files<\/b>/g)||[]).length,1);
const expired = detailWith({run:{launches:0,permissions:{sessions:[permission('expired',80,17,63)]}}});
assert(expired.includes('17 used · limit 80 · Expired') && !expired.includes('63 left'));
const unused = detailWith({run:{launches:0,permissions:{sessions:[permission('active',8,0,8)]}}});
assert(unused.includes('0 used · limit 8 · 8 left'));
const privateGrants = detailWith({run:{launches:0,permissions:{sessions:[{state:'active',grants:[
  {effect:'Workspace.Read',scope:'[private scope]',scopeKey:1,budget:5,used:2,remaining:3},
  {effect:'Workspace.Read',scope:'[private scope]',scopeKey:2,budget:6,used:4,remaining:2}
]}]}}});
assert(privateGrants.includes('2 used · limit 5 · 3 left') && privateGrants.includes('4 used · limit 6 · 2 left'));
// Active used budgets stay visible with space-separated text while a wall of zero-used grants collapses.
const mixedGrants = detailWith({run:{launches:0,permissions:{sessions:[{state:'active',current:true,expiresAt:'2026-11-26T22:00:00Z',grants:[
  {effect:'Ailang.Check',scope:'worktree',scopeKey:1,budget:5000,used:0,remaining:5000},
  {effect:'Ailang.Run',scope:'worktree',scopeKey:2,budget:5000,used:0,remaining:5000},
  {effect:'Workspace.Read',scope:'worktree',scopeKey:3,budget:5000,used:13,remaining:4987},
]}]}}});
assert(mixedGrants.includes('Unused capabilities · 2') && mixedGrants.includes('perm-meter'));
assert(!mixedGrants.includes('worktree13 used') && !mixedGrants.includes('worktree0 used'));
// Many episode reads group into collapsible directory buckets with Written surfaced ahead of Read.
const manyReads = Array.from({length: 10}, (_, i) => ({path: (i < 6 ? 'host/surfacepage/app/f' : 'host/daemon/d') + i + '.go', count: i + 1}));
const groupedFiles = filesWith({trajectoryEpisode:'e1'}, {status:'complete', reads: manyReads, writes:[{path:'host/surfacepage/app/app.js', count:2, op:'workspace-edit'}], produced:[]});
assert(groupedFiles.indexOf('Written <span>1</span>') < groupedFiles.indexOf('Read <span>10</span>'), 'written files surface above reads');
assert(groupedFiles.includes('data-file-dir') && groupedFiles.includes('host/surfacepage/app') && groupedFiles.includes('host/daemon'));
// Open episode Overview surfaces harness, active budgets, live activity mount, and read-only worktree summary.
const liveRich = app.frontHTML({...bare, front:{...bare.front, kind:'open', episode:'w-live', open:{state:'live', label:'Session live', sessionLive:true, branch:'world/w-live'},
  trajectoryEpisode:'w-live', run:{episode:'w-live', harness:'agy', launches:0, permissions:{sessions:[{state:'active',current:true,grants:[
    {effect:'Workspace.Read',scope:'worktree',scopeKey:1,budget:5000,used:42,remaining:4958},
    {effect:'Workspace.Write',scope:'worktree',scopeKey:2,budget:5000,used:0,remaining:5000},
  ]}]}}}}, T, 'overview', {status:'complete', reads:manyReads, writes:[], produced:[]});
hollow(liveRich);
assert(liveRich.includes('live-pill') && liveRich.includes('Agy') && liveRich.includes('data-overview-conversation'));
assert(liveRich.includes('42 / 5,000') && liveRich.includes('Read-only so far · 10 files inspected'));

// Row 207 (w-world-agent-states): typed agent state pills, blocked episode extraction, and top-bar waiting label.
assert.equal(app.agentStateOf({agentState: 'blocked'}), 'blocked');
assert.equal(app.agentStateOf({open: {agentState: 'working'}}), 'working');
assert.equal(app.agentStateOf({agentState: 'idle'}), 'idle');
assert.equal(app.agentStateOf({agentState: 'done'}), 'done');
assert.equal(app.agentStateOf({agentState: '<script>evil</script>'}), '');
assert.equal(app.agentStateOf(null), '');
{
  const pBlocked = app.agentStatePillHTML('blocked', 'decision');
  assert(pBlocked.includes('class="agent-pill is-blocked"') && pBlocked.includes('data-agent-state="blocked"') && pBlocked.includes('data-blocked-reason="decision"') && pBlocked.includes('>BLOCKED<'), pBlocked);
  const pWorking = app.agentStatePillHTML('working');
  assert(pWorking.includes('class="agent-pill is-working"') && pWorking.includes('>WORKING<'), pWorking);
  const pIdle = app.agentStatePillHTML('idle');
  assert(pIdle.includes('class="agent-pill is-idle"') && pIdle.includes('>IDLE<'), pIdle);
  const pDone = app.agentStatePillHTML('done');
  assert(pDone.includes('class="agent-pill is-done"') && pDone.includes('>DONE<'), pDone);
  // Unknown states or hostile blocked reasons fail closed and never inject HTML.
  assert.equal(app.agentStatePillHTML('unknown'), '');
  assert.equal(app.agentStatePillHTML('blocked', '"><img src=x onerror=1>').includes('onerror'), false);
}
{
  const m207 = {
    nowEdge: { attention: { blockedCount: 2, workingCount: 1, idleCount: 1, doneCount: 1 } },
    lanes: [
      { key: 'world:brane:open', states: [
        { id: 'world:episode:ep-b1', kind: 'open', episode: 'ep-b1', agentState: 'blocked', blockedReason: 'decision' },
        { id: 'world:episode:ep-w1', kind: 'open', episode: 'ep-w1', agentState: 'working' },
        { id: 'world:episode:ep-i1', kind: 'open', episode: 'ep-i1', agentState: 'idle' },
        { id: 'world:episode:ep-d1', kind: 'open', episode: 'ep-d1', agentState: 'done' },
      ]},
      { key: 'tools:brane:open', states: [
        { id: 'tools:episode:ep-b2', kind: 'open', episode: 'ep-b2', open: { agentState: 'blocked', blockedReason: 'approval' } },
      ]},
    ],
  };
  assert.deepEqual(app.blockedEpisodesOf(m207), [
    { id: 'world:episode:ep-b1', episode: 'ep-b1', lane: 'world:brane:open', blockedReason: 'decision' },
    { id: 'tools:episode:ep-b2', episode: 'ep-b2', lane: 'tools:brane:open', blockedReason: 'approval' },
  ]);
  assert.equal(app.waitingOnYouLabel(m207.nowEdge.attention, m207), 'Waiting on you (2)');
  assert.equal(app.waitingOnYouLabel(null, m207), 'Waiting on you (2)');
  assert.equal(app.waitingOnYouLabel({ blockedCount: 0, workingCount: 1, idleCount: 0, doneCount: 0 }, m207), '');
  assert.equal(app.waitingOnYouLabel(null, { lanes: [] }), '');

  // Per-project accent palette & multi-repo main-thread prominence.
  assert(Array.isArray(app.REPO_ACCENTS) && app.REPO_ACCENTS.length >= 4);
  assert.equal(new Set(app.REPO_ACCENTS.slice(0, 4)).size, 4, 'first four repo accents are distinct');
  assert.equal(app.repoAccentFor(0), app.REPO_ACCENTS[0]);
  assert.equal(app.repoAccentFor(1), app.REPO_ACCENTS[1]);
  assert.equal(app.repoAccentFor(app.REPO_ACCENTS.length), app.REPO_ACCENTS[0], 'palette wraps deterministically');
  assert.equal(app.repoAccentFor(-1), app.REPO_ACCENTS[app.REPO_ACCENTS.length - 1]);
  assert.equal(app.repoAccentFor(null), app.REPO_ACCENTS[0]);
  const multiModel = app.adaptModel({
    now: '2026-12-07T12:00:00Z',
    repos: [
      { id: 'world', shared: 'world:brane:shared' },
      { id: 'ailang', shared: 'ailang:brane:shared' },
      { id: 'ailang-parse', shared: 'ailang-parse:brane:shared' },
      { id: 'sunholo-platform', shared: 'sunholo-platform:brane:shared' },
    ],
    lanes: [
      { key: 'world:brane:shared', repo: 'world', name: 'world · dev', states: [{ id: 'w1', kind: 'shared', rank: 1, at: '2026-12-07T11:00:00Z' }] },
      { key: 'world:brane:open', repo: 'world', name: 'Open episodes', states: [{ id: 'we1', kind: 'open', rank: 2, at: '2026-12-07T11:30:00Z', open: { state: 'running', sessionLive: true } }] },
      { key: 'ailang:brane:shared', repo: 'ailang', name: 'ailang · dev', states: [{ id: 'a1', kind: 'shared', rank: 1, at: '2026-12-07T11:05:00Z' }] },
      { key: 'ailang-parse:brane:shared', repo: 'ailang-parse', name: 'ailang-parse · main', states: [{ id: 'p1', kind: 'shared', rank: 1, at: '2026-12-07T11:10:00Z' }] },
      { key: 'sunholo-platform:brane:shared', repo: 'sunholo-platform', name: 'sunholo-platform · dev', states: [{ id: 's1', kind: 'shared', rank: 1, at: '2026-12-07T11:15:00Z' }] },
    ],
    links: [],
  });
  assert.equal(multiModel.GROUPS.length, 4);
  assert.deepEqual(multiModel.GROUPS.map(g => g.accent), app.REPO_ACCENTS.slice(0, 4));
  assert.equal(multiModel.repoAccentOf('world:brane:open'), app.REPO_ACCENTS[0]);
  assert.equal(multiModel.repoAccentOf('ailang:brane:shared'), app.REPO_ACCENTS[1]);
  assert.equal(multiModel.repoAccentOf('ailang-parse:brane:shared'), app.REPO_ACCENTS[2]);
  assert.equal(multiModel.repoAccentOf('sunholo-platform:brane:shared'), app.REPO_ACCENTS[3]);

  // Vertical Z-axis elevation encoding activity: ground (0px), low (12px), high (26px).
  assert.deepEqual(app.activityElevationOf(null), { level: 'ground', liftPx: 0 });
  assert.deepEqual(app.activityElevationOf({ kind: 'shared' }), { level: 'ground', liftPx: 0 });
  assert.deepEqual(app.activityElevationOf({ kind: 'step' }), { level: 'ground', liftPx: 0 });
  assert.deepEqual(app.activityElevationOf({ kind: 'open', agentState: 'done', open: { state: 'ended' } }), { level: 'ground', liftPx: 0 });
  assert.deepEqual(app.activityElevationOf({ kind: 'open', open: { state: 'ended' } }), { level: 'ground', liftPx: 0 });
  assert.deepEqual(app.activityElevationOf({ kind: 'open', agentState: 'idle', open: { state: 'running', sessionLive: true } }), { level: 'low', liftPx: 12 });
  assert.deepEqual(app.activityElevationOf({ kind: 'open', open: { state: 'pr-open' } }), { level: 'low', liftPx: 12 });
  assert.deepEqual(app.activityElevationOf({ kind: 'draft', draft: true }), { level: 'low', liftPx: 12 });
  assert.deepEqual(app.activityElevationOf({ kind: 'open', agentState: 'working', open: { state: 'running', sessionLive: true } }), { level: 'high', liftPx: 26 });
  assert.deepEqual(app.activityElevationOf({ kind: 'open', agentState: 'blocked', blockedReason: 'decision' }), { level: 'high', liftPx: 26 });
  assert.deepEqual(app.activityElevationOf({ kind: 'open', open: { sessionLive: true } }), { level: 'high', liftPx: 26 });
  assert.deepEqual(app.activityElevationOf({ kind: 'step' }, { attention: true }), { level: 'high', liftPx: 26 });
  assert.deepEqual(app.activityElevationOf({ kind: 'step' }, { live: true }), { level: 'high', liftPx: 26 });
}
{
  const blockedCard = app.frontHTML({...bare, front:{...bare.front, kind:'open', episode:'w-wait', agentState:'blocked', blockedReason:'approval',
    open:{state:'running', label:'session live', sessionLive:true, agentState:'blocked', blockedReason:'approval'}}}, T, 'overview');
  hollow(blockedCard);
  assert(blockedCard.includes('class="agent-pill is-blocked"') && blockedCard.includes('data-blocked-reason="approval"') && blockedCard.includes('>BLOCKED<'), blockedCard);
  const runHTML = app.openRunningHTML({ status: 'complete', live: [
    { episode: 'ep-b', id: 'world:episode:ep-b', repo: 'world', label: 'session live', agentState: 'blocked', blockedReason: 'decision' },
    { episode: 'ep-w', id: 'world:episode:ep-w', repo: 'world', label: 'session live', agentState: 'working' },
  ]});
  hollow(runHTML);
  assert(runHTML.includes('>BLOCKED<') && runHTML.includes('>WORKING<'), runHTML);
}
assert(liveRich.includes('data-node-tab="live"') && liveRich.includes('id="node-panel-live"') && liveRich.includes('tab-live-dot'));
// Row 206: Live tab pure renderer, escaping, actor badges, approval link safety, and guidance composer.
assert.equal(app.episodeLivePath('w-live'), '/surface/episode-live.json?episode=w-live');
assert.equal(app.episodeLivePath('', 'world:brane:shared', 'world:episode:w1'), '/surface/episode-live.json?brane=world%3Abrane%3Ashared&at=world%3Aepisode%3Aw1');
{
  const loadingLive = app.liveTabHTML({episode: 'w-live', open: {sessionLive: true}}, null);
  hollow(loadingLive);
  assert(loadingLive.includes('Connecting…') && loadingLive.includes('data-live-form') && loadingLive.includes('data-episode="w-live"'));
  const unavailLive = app.liveTabHTML({episode: 'w-live'}, {unavailable: true, reason: 'Feed <offline>'});
  hollow(unavailLive);
  assert(unavailLive.includes('Unavailable') && unavailLive.includes('Feed &lt;offline&gt;'));
  const liveFeed = {
    schema: 'world/surface-episode-live/v1',
    episode: 'w-live',
    agent: 'claude',
    model: 'claude-opus-4-6',
    agentState: 'working',
    live: true,
    startedAt: '2026-12-01T10:00:00Z',
    updatedAt: '2026-12-01T10:15:00Z',
    callCount: 2,
    noteCount: 1,
    pendingCount: 1,
    entries: [
      {id: 'tool:1', kind: 'tool', actor: 'agent', at: '2026-12-01T10:02:00Z', entry: 4, title: 'ailang-read app.js', tool: 'ailang-read', target: 'app.js', surface: 'mcp', status: 'ok', detail: 'Entry #4 · via mcp'},
      {id: 'note:1', kind: 'note', actor: 'human', at: '2026-12-01T10:05:00Z', title: 'Guidance', summary: 'Check <xss>\nLine 2', status: 'recorded', ref: 'sha256:abc'},
      {id: 'appr:1', kind: 'approval-pending', actor: 'world', at: '2026-12-01T10:08:00Z', title: 'Waiting for mint approval', status: 'pending', ref: '/surface/approve/mr-0123456789abcdef'},
      {id: 'bad:1', kind: 'approval-pending', actor: 'world', at: '2026-12-01T10:09:00Z', title: 'Bad link', status: 'pending', ref: 'javascript:alert(1)'},
    ],
  };
  const liveTab = app.liveTabHTML({episode: 'w-live', open: {sessionLive: true}}, liveFeed);
  hollow(liveTab);
  assert(liveTab.includes('live-pulse') && liveTab.includes('Working') && liveTab.includes('15m elapsed'));
  assert(liveTab.includes('2 calls') && liveTab.includes('1 note') && liveTab.includes('1 pending approval'));
  assert(liveTab.includes('>Agent<') && liveTab.includes('>You<') && liveTab.includes('>World<'));
  assert(liveTab.includes('Check &lt;xss&gt;<br>Line 2') && !liveTab.includes('<xss>'));
  assert(liveTab.includes('href="/surface/approve/mr-0123456789abcdef"') && !liveTab.includes('href="javascript:'));
  assert(liveTab.includes('Step details') && liveTab.includes('world/episode-note/v1'));
  const selectedLive = app.frontHTML({...bare, front:{...bare.front, kind:'open', episode:'w-live', open:{state:'live', label:'Session live', sessionLive:true}}}, T, 'live', null, null, true, liveFeed);
  hollow(selectedLive);
  assert(selectedLive.includes('id="node-tab-live" aria-controls="node-panel-live" aria-selected="true"'));
  assert(selectedLive.includes('Live · 4') && !selectedLive.includes('id="node-panel-live" aria-labelledby="node-tab-live" hidden'));

  // Episode Detail & Live tab clarity: collapse consecutive read bursts and surface workspace-checkpoint / workspace-restore in Live & Files tabs.
  const burstAndCpFeed = {
    schema: 'world/surface-episode-live/v1',
    episode: 'w-live',
    agent: 'claude',
    agentState: 'working',
    live: true,
    callCount: 9,
    noteCount: 0,
    pendingCount: 0,
    entries: [
      {id: 'call:10', kind: 'tool', actor: 'agent', at: '2026-12-01T10:01:00Z', entry: 10, title: 'ailang-read app.js:1-100', tool: 'ailang-read', target: 'app.js:1-100', status: 'ok'},
      {id: 'call:11', kind: 'tool', actor: 'agent', at: '2026-12-01T10:01:02Z', entry: 11, title: 'ailang-read app.js:101-200', tool: 'ailang-read', target: 'app.js:101-200', status: 'ok'},
      {id: 'call:12', kind: 'tool', actor: 'agent', at: '2026-12-01T10:01:04Z', entry: 12, title: 'ailang-read app.js:201-300', tool: 'ailang-read', target: 'app.js:201-300', status: 'ok'},
      {id: 'call:13', kind: 'tool', actor: 'agent', at: '2026-12-01T10:01:10Z', entry: 13, title: 'workspace-checkpoint', tool: 'workspace-checkpoint', target: 'cp-001-a1b2c3', status: 'ok', summary: 'before <refactor>'},
      {id: 'call:14', kind: 'tool', actor: 'agent', at: '2026-12-01T10:01:20Z', entry: 14, title: 'workspace-read host/a.go', tool: 'workspace-read', target: 'host/a.go', status: 'ok'},
      {id: 'call:15', kind: 'tool', actor: 'agent', at: '2026-12-01T10:01:21Z', entry: 15, title: 'workspace-grep host/b.go', tool: 'workspace-grep', target: 'host/b.go', status: 'ok'},
      {id: 'call:16', kind: 'tool', actor: 'world', at: '2026-12-01T10:01:25Z', entry: 16, title: 'workspace-read secret.env', tool: 'workspace-read', target: 'secret.env', status: 'denied'},
      {id: 'call:17', kind: 'tool', actor: 'agent', at: '2026-12-01T10:01:30Z', entry: 17, title: 'workspace-restore cp-001-a1b2c3', tool: 'workspace-restore', target: 'cp-001-a1b2c3', status: 'ok'},
      {id: 'call:18', kind: 'tool', actor: 'world', at: '2026-12-01T10:01:35Z', entry: 18, title: 'workspace-restore cp-002-deadbe', tool: 'workspace-restore', target: 'cp-002-deadbe', status: 'refused'},
    ],
  };
  const burstLiveHTML = app.liveTabHTML({episode: 'w-live', open: {sessionLive: true}}, burstAndCpFeed);
  hollow(burstLiveHTML);
  assert(burstLiveHTML.includes('data-live-checkpoints>1 checkpoint</span>'), 'header surfaces checkpoint count');
  assert(burstLiveHTML.includes('data-live-restores>2 restores</span>'), 'header surfaces restore count');
  assert(burstLiveHTML.includes('data-live-read-burst="1" data-live-burst-count="3" data-live-entry-actor="agent" data-detail="burst:call:10"'), 'ranged reads collapse into one burst with detail key');
  assert(burstLiveHTML.includes('Read app.js') && burstLiveHTML.includes('×3') && burstLiveHTML.includes('#10–#12'), 'same-file burst shows compact count and entry range');
  assert(burstLiveHTML.includes('data-live-read-burst="1" data-live-burst-count="2"') && burstLiveHTML.includes('2 calls · 2 files') && burstLiveHTML.includes('a.go, b.go'), 'multi-file read burst shows call/file counts and preview');
  assert(burstLiveHTML.includes('data-live-checkpoint="checkpoint"') && burstLiveHTML.includes('◆ Checkpoint') && burstLiveHTML.includes('Saved workspace checkpoint') && burstLiveHTML.includes('cp-001-a1b2c3'), 'workspace-checkpoint renders clearly');
  assert(burstLiveHTML.includes('before &lt;refactor&gt;') && !burstLiveHTML.includes('before <refactor>'), 'checkpoint summary escapes HTML');
  assert(burstLiveHTML.includes('data-live-checkpoint="restore"') && burstLiveHTML.includes('↺ Restored') && burstLiveHTML.includes('Restored workspace checkpoint'), 'ok workspace-restore renders Restored pill');
  assert(burstLiveHTML.includes('↺ Restore<') && burstLiveHTML.includes('Restore workspace checkpoint') && burstLiveHTML.includes('is-refused">refused<'), 'refused restore never claims Restored');
  assert(burstLiveHTML.includes('workspace-read secret.env') && burstLiveHTML.includes('is-denied">denied<'), 'denied reads are never collapsed into bursts');

  const filesWithCheckpoints = app.filesTabHTML(
    {...bare.front, trajectoryEpisode: 'w-live'},
    {status: 'complete', reads: [{path: 'app.js', count: 3}], writes: [{path: 'app.js', op: 'workspace-edit', count: 1}], produced: [], checkpoints: [{checkpoint_id: 'cp-001-a1b2c3', label: 'before <script>', files_changed: 2, at: '2026-12-01T10:01:10Z', entry: 13}]},
    burstAndCpFeed
  );
  hollow(filesWithCheckpoints);
  assert(filesWithCheckpoints.includes('data-file-group="checkpoints" data-files-checkpoints="1"'), 'Files tab renders checkpoints group');
  assert(filesWithCheckpoints.includes('<option value="checkpoints">Checkpoints &amp; restores</option>'), 'Activity dropdown includes Checkpoints & restores');
  assert(filesWithCheckpoints.includes('cp-001-a1b2c3') && filesWithCheckpoints.includes('before &lt;script&gt;') && !filesWithCheckpoints.includes('<script>'), 'Files tab escapes checkpoint labels');
  assert(filesWithCheckpoints.includes('2 files changed') && filesWithCheckpoints.includes('data-file-checkpoint="restore"'), 'Files tab surfaces both checkpoints and restores');
  assert.equal((filesWithCheckpoints.match(/data-file-checkpoint="checkpoint"/g) || []).length, 1, 'Files tab deduplicates checkpoint present in both activity and live feed');
}
const linkedTrace = detailWith({kind:'shared',trajectoryEpisode:'ep-1'});
assert(linkedTrace.includes('Linked episode tool log</h2>') && !linkedTrace.includes('Session &amp; harness</h2>') && !linkedTrace.includes('data-node-tab="live"'));

const sections = app.frontHTML({...bare,front:{...bare.front,run:{episode:'scope',launches:0}}},T,'files');
assert(sections.includes('aria-label="Node sections"') && sections.includes('id="node-tab-files" aria-controls="node-panel-files" aria-selected="true"'));
assert(sections.includes('id="node-panel-overview" aria-labelledby="node-tab-overview" hidden') && sections.includes('data-node-tab="audit"') && !sections.includes('data-node-tab="trajectory"'));
const gitOnly = detailWith({kind:'shared',githubChecks:{checks:[]}});
assert(gitOnly.includes('>Checks</button>') && !gitOnly.includes('data-node-tab="audit"'));

const rawMerge = 'An original merge title with a suffix — made through World (w999) & <proof>';
const mergeTitle = detailWith({kind: 'shared', episode: '', pr: 631, fullTitle: rawMerge, title: 'An original merge title'});
assert(mergeTitle.includes('<summary>Recorded merge title</summary>') && mergeTitle.includes(app.esc(rawMerge)));
assert(!mergeTitle.includes('Task title') && !mergeTitle.includes('Read full task'));

// File content is pinned to a node's exact qualified locator and treated as plain text.
assert.equal(app.filePath('world:brane:shared', 'world:commit:abc', 'docs/a+b #.md'),
  '/surface/file.json?brane=world%3Abrane%3Ashared&at=world%3Acommit%3Aabc&path=docs%2Fa%2Bb%20%23.md');
const proof = {kind: 'text', merge: 'world:commit:abc', status: 'D', text: '<script>bad</script>\nBefore', diff: '-<script>bad</script>', truncated: true};
const patchView = app.fileEvidenceHTML(proof, 'diff');
hollow(patchView);
assert(patchView.includes('data-file-mode="diff" aria-pressed="true"') && patchView.includes('Only part of the diff is shown.'));
assert(patchView.includes('-&lt;script&gt;bad&lt;/script&gt;') && !patchView.includes('Before'));
const fileView = app.fileEvidenceHTML(proof, 'file');
hollow(fileView);
assert(fileView.includes('data-file-mode="file" aria-pressed="true"') && fileView.includes('Showing the first-parent version.'));
assert(fileView.includes('&lt;script&gt;bad&lt;/script&gt;\nBefore') && !fileView.includes('Only part of the diff'));
assert(app.fileEvidenceHTML({kind: 'text', status: 'A', text: ''}).includes('Empty file.'));
for (const kind of ['binary', 'symlink', 'submodule', 'too-large', 'unexpected']) {
  const html = app.fileEvidenceHTML({kind, text: 'unexpected text'});
  assert(html.includes('class="muted"') && !html.includes('<pre') && !html.includes('unexpected text'));
}

// N2d / N4a: blobPath and in-card output viewers (images, SVG-as-img, video, audio, Markdown, JSON, binary fallback).
assert.equal(app.blobPath('world:brane:shared', 'world:commit:abc', 'img/a+b.png'),
  '/surface/blob?brane=world%3Abrane%3Ashared&at=world%3Acommit%3Aabc&path=img%2Fa%2Bb.png');
assert.equal(app.blobPath('world:brane:shared', 'world:commit:abc', 'img/a.png', 'before'),
  '/surface/blob?brane=world%3Abrane%3Ashared&at=world%3Acommit%3Aabc&path=img%2Fa.png&side=before');
assert.equal(app.blobPath('world:brane:shared', 'world:episode:w1', 'out.svg', 'after', 'episode-write'),
  '/surface/blob?brane=world%3Abrane%3Ashared&at=world%3Aepisode%3Aw1&path=out.svg&source=episode-write');
assert.equal(app.blobPath('world:brane:shared', 'world:episode:w1', 'out.svg', 'after', 'episode-write', true),
  '/surface/blob?brane=world%3Abrane%3Ashared&at=world%3Aepisode%3Aw1&path=out.svg&source=episode-write&download=1');

const blobCtx = {brane: 'world:brane:shared', node: 'world:commit:abc', source: 'committed'};
const modImg = app.fileEvidenceHTML({
  path: 'img/pic.png', status: 'M', kind: 'image', mime: 'image/png',
  size: {before: 120, after: 240}, blobAvailable: true,
}, 'auto', blobCtx);
hollow(modImg);
assert(modImg.includes('file-media-compare') && modImg.includes('side=before') && modImg.includes('file-download-btn'));
assert(modImg.includes('btn-download') && modImg.includes('&amp;download=1') && modImg.includes('download="pic.png"'));

// SVG is ALWAYS rendered via <img> pointing at /surface/blob, never injected as inline <svg>.
const svgView = app.fileEvidenceHTML({
  path: 'img/icon.svg', status: 'A', kind: 'image', mime: 'image/svg+xml',
  size: {after: 42}, blobAvailable: true, text: '<svg onload="alert(1)"><script>x</script></svg>',
}, 'auto', blobCtx);
hollow(svgView);
assert(svgView.includes('<img class="file-evidence-image" src="/surface/blob?') && !svgView.includes('<svg'));
const svgSrc = app.fileEvidenceHTML({
  path: 'img/icon.svg', status: 'A', kind: 'image', mime: 'image/svg+xml',
  size: {after: 42}, blobAvailable: true, text: '<svg onload="alert(1)"></svg>',
}, 'file', blobCtx);
hollow(svgSrc);
assert(svgSrc.includes('&lt;svg onload=&quot;alert(1)&quot;&gt;'));

// Video and audio viewers.
const vidView = app.fileEvidenceHTML({
  path: 'media/clip.mp4', status: 'A', kind: 'video', mime: 'video/mp4', size: {after: 1024}, blobAvailable: true,
}, 'auto', blobCtx);
hollow(vidView);
assert(vidView.includes('<video class="file-evidence-video" controls preload="metadata" src="/surface/blob?'));

const audView = app.fileEvidenceHTML({
  path: 'media/tone.wav', status: 'A', kind: 'audio', mime: 'audio/wav', size: {after: 512}, blobAvailable: true,
}, 'auto', blobCtx);
hollow(audView);
assert(audView.includes('<audio class="file-evidence-audio" controls preload="metadata" src="/surface/blob?'));

// Markdown renderer: zero raw HTML passthrough, rejects javascript: links.
const mdView = app.fileEvidenceHTML({
  path: 'docs/notes.md', status: 'M', kind: 'text',
  text: '# Title\n\n<script>bad()</script> [ok](https://example.com) [nope](javascript:alert(1))\n\n- **bold** and ` + "`code`" + `',
  diff: '-old\n+new\n',
}, 'auto', blobCtx);
hollow(mdView);
assert(mdView.includes('file-evidence-markdown') && mdView.includes('<h3>Title</h3>'));
assert(mdView.includes('&lt;script&gt;bad()&lt;/script&gt;') && mdView.includes('href="https://example.com"'));
assert(!mdView.includes('javascript:alert(1)"') && mdView.includes('<strong>bold</strong>') && mdView.includes('<code>code</code>'));

// JSON formatted mode.
const jsonView = app.fileEvidenceHTML({
  path: 'data/out.json', status: 'A', kind: 'text', text: '{"a":1,"b":"<x>"}',
}, 'auto', blobCtx);
hollow(jsonView);
assert(jsonView.includes('data-file-mode="formatted" aria-pressed="true"') && jsonView.includes('&quot;a&quot;: 1') && jsonView.includes('&lt;x&gt;'));

// Binary fallback metadata card with safe download link.
const binView = app.fileEvidenceHTML({
  path: 'scene.blend', status: 'A', kind: 'binary', mime: 'application/octet-stream',
  size: {after: 4096}, sha256: {after: 'abcdef0123456789abcdef0123456789'}, blobAvailable: true,
}, 'auto', blobCtx);
hollow(binView);
assert(binView.includes('file-binary-card') && binView.includes('abcdef0123456789') && binView.includes('file-download-btn'));

// Hover preview shows thumbnail for images.
const imgHover = app.filePreviewHTML({path: 'img/pic.png', status: 'A', kind: 'image', mime: 'image/png', size: {after: 100}}, blobCtx);
hollow(imgHover);
assert(imgHover.includes('<img class="file-hover-thumb" src="/surface/blob?'));

// Universal Output Download: Episode Files tab, #review/<id> artifacts, and workspace output preview all include &download=1.
const dlFilesHTML = app.filesTabHTML({
  brane: 'world:brane:shared', id: 'world:episode:w42', trajectoryEpisode: 'w42',
  landedFiles: [{path: 'docs/old.md', status: 'D'}, {path: 'docs/new.md', status: 'A'}],
}, {
  status: 'complete',
  writes: [{path: 'out/chart.png', count: 1, op: 'write'}],
  reads: [{path: 'in/spec.md', count: 1}],
  produced: [],
});
hollow(dlFilesHTML);
assert(dlFilesHTML.includes('class="btn-download file-row-download"') &&
  dlFilesHTML.includes('path=out%2Fchart.png&amp;source=episode-write&amp;download=1') &&
  dlFilesHTML.includes('download="chart.png"'));
assert(dlFilesHTML.includes('path=in%2Fspec.md&amp;source=episode-read&amp;download=1') &&
  dlFilesHTML.includes('download="spec.md"'));
assert(dlFilesHTML.includes('path=docs%2Fold.md&amp;side=before&amp;download=1') &&
  dlFilesHTML.includes('download="old.md"'));

const dlReviewHTML = app.reviewViewHTML('w42', {
  node: {
    brane: 'world:brane:shared', id: 'world:episode:w42', episode: 'w42', title: 'Export charts',
    landedFiles: [{path: 'out/chart.png', status: 'A'}],
  },
  activity: {status: 'complete', writes: [{path: 'out/chart.png', count: 1}], reads: [], produced: []},
});
hollow(dlReviewHTML);
assert(dlReviewHTML.includes('class="btn-download review-artifact-dl"') &&
  dlReviewHTML.includes('path=out%2Fchart.png&amp;source=episode-write&amp;download=1') &&
  dlReviewHTML.includes('download="chart.png"'));


assert.equal(app.verdict('8/8', 1, undefined, 3.5), 'Passed all 8 checks in one round · 3.5 agent-minutes');
assert.equal(app.verdict('7/8', 3, false, 18.4), '7 of 8 checks passed after 3 rounds · 18.4 agent-minutes');
assert.equal(app.verdict('5/5', 1, true, null), 'Passed all 5 checks on the first round');
assert.equal(app.verdict('', 1, true, 2), '');
// A long rail shows a window around its front.
const long = JSON.parse(JSON.stringify(w189d));
long.rail = Array.from({length: 40}, (_, i) => Object.assign({}, w189d.rail[0], {id: 'r' + i, label: 'r' + i}));
long.front.id = 'r3';
const lr = app.railHTML(long);
assert.equal((lr.match(/class="rrow"/g) || []).length, 15); assert(lr.includes('aria-current="true"')); assert(lr.includes('15 of 40 states'));

// ---- Text helpers (v3's human layer).
assert.equal(app.cleanTitle('Exec profile bound at mint, and ` + "`episode start`" + ` (through World, w189b)'), 'Exec profile bound at mint, and episode start');
assert.equal(app.cleanTitle('Session credentials in their own store — mint while the daemon serves (made through World, w189a)'), 'Session credentials in their own store — mint while the daemon serves');
assert.equal(app.prettyModel('claude-opus-5-5'), 'Claude Opus 5.5'); assert.equal(app.prettyModel('gpt-5-codex'), 'GPT 5 Codex'); assert.equal(app.prettyModel(''), '');
assert(app.shortTitle('a '.repeat(40)).endsWith('…')); assert.equal(app.esc('<a "b">&'), '&lt;a &quot;b&quot;&gt;&amp;');

// ---- Places: /surface's query grammar, the URL the view follows, and the address bar.
assert.deepEqual(app.parseAppQuery(''), {}); assert.deepEqual(app.parseAppQuery('?'), {});
assert.deepEqual(app.parseAppQuery('?brane=row-189&at=abc'), {brane: 'row-189', at: 'abc'});
assert.deepEqual(app.parseAppQuery('at=abc&brane=row%2D189'), {brane: 'row-189', at: 'abc'});
for (const bad of ['?x=1', '?brane=a', '?at=b', '?brane=a&at=b&c=d', '?brane=a&brane=b&at=c', '?brane=a&at=b&at=c']) assert.equal(app.parseAppQuery(bad), null, bad);
assert.equal(app.appPath(), '/surface'); assert.equal(app.appPath('row 1', 'a&b'), '/surface?brane=row%201&at=a%26b');
assert.equal(app.stackPath('row-189', 'f3'), '/surface/stack.json?brane=row-189&at=f3');
for (const s of stacks) assert.deepEqual(app.parseAppQuery(app.appPath(s.front.brane, s.front.id).slice('/surface'.length)), {brane: s.front.brane, at: s.front.id});
const P = seams.parseAddress, lane189 = seams.laneStates(index, 'row-189');
const at = (text, ix = index) => app.addressTarget(text, ix, P);
assert.deepEqual(at('row-189@1'), {open: {brane: 'row-189', at: lane189[0].id}}, 'typed after world>');
assert.deepEqual(at('world row-189@1'), {open: {brane: 'row-189', at: lane189[0].id}});
assert.deepEqual(at('onboarding'), {open: {brane: 'row-189', at: lane189[lane189.length - 1].id}});
assert.deepEqual(at('shared@0ee1945'), {open: {brane: 'shared', at: '0ee1945ffba795812f06dce95998b646adfac343'}});
assert.deepEqual(at('back', null), {home: true}); assert.deepEqual(at('world', null), {home: true}); assert.deepEqual(at('  '), {home: true});
assert.match(at('nosuch').error, /no brane/); assert.match(at('onboarding@0').error, /states 1 to/); assert.match(at('a b c').error, /unknown address/);
assert.match(at('row-189@1', null).error, /no brane/, 'without the index a name cannot resolve');
assert.match(app.addressTarget('row-189@1', index, undefined).error, /not loaded/);
// Crumbs: the brand is the way home, so the timeline has none and a brane has only its address.
assert.equal(app.crumbsHTML(null), ''); assert.equal(app.crumbsHTML(undefined), '');
assert.equal(app.crumbsHTML('row-189@6'), '<button type="button" class="crumb" aria-current="true">row-189@6</button>');
assert(!/world|›|data-crumb/.test(app.crumbsHTML('row-189@6')), 'no root crumb in a brane');
assert.equal(app.crumbsHTML('a<b'), '<button type="button" class="crumb" aria-current="true">a&lt;b</button>');
// Every committed stack's own address opens it.
for (const s of stacks) {
  const lane = seams.laneStates(index, s.front.brane), n = lane.findIndex(x => x.id === s.front.id) + 1;
  assert.deepEqual(at(s.front.brane + '@' + n), {open: {brane: s.front.brane, at: s.front.id}});
  assert.deepEqual(at(s.front.brane + '@' + s.front.id.slice(0, 7)), {open: {brane: s.front.brane, at: s.front.id}});
}

// ---- Appearance: v3's two choices from M4a's stored look.
const L = (theme, motion) => ({theme, motion});
assert.deepEqual(app.lookOf(seams.loadLook(null), false, false), L('paper', 'full'));
assert.deepEqual(app.lookOf(seams.loadLook(null), true, true), L('paper', 'reduced'), 'M4a default motion follows the system');
assert.deepEqual(app.lookOf({theme: 'slate', motion: 'full'}, false, true), L('night', 'full'));
assert.deepEqual(app.lookOf({theme: 'night'}, false, false), L('night', 'full'));
assert.deepEqual(app.lookOf({theme: 'system', motion: 'reduced'}, true, false), L('night', 'reduced'));
assert.deepEqual(app.lookOf(null, true, true), L('paper', 'full')); assert.deepEqual(app.lookOf('junk'), L('paper', 'full'));
const kept = new Map(), store = {getItem: k => kept.has(k) ? kept.get(k) : null, setItem: (k, v) => kept.set(k, v)};
seams.saveLook(store, Object.assign(seams.loadLook(store), L('night', 'reduced')));
assert.deepEqual(app.lookOf(seams.loadLook(store), false, false), L('night', 'reduced'), 'kept under world.appearance');
assert(kept.has('world.appearance'));
// ---- Apps as a category: the Apps lane, its runs linked to their episodes, Group and Show.
{
  const D = {schema:'world/surface-model/v2', now:'2026-11-30T10:25:00Z',
    repos:[{id:'world', shared:'world:brane:shared', branch:'dev'}, {id:'parse', shared:'parse:brane:shared', branch:'main'}],
    lanes:[
      {key:'world:brane:shared', repo:'world', states:[{id:'w1', kind:'shared', at:'2026-11-29T15:00:00Z', rank:1}]},
      {key:'world:brane:row-9', repo:'world', name:'row 9', states:[{id:'s1', kind:'step', at:'2026-11-01T10:00:00Z', rank:0}]},
      {key:'parse:brane:shared', repo:'parse', states:[{id:'p1', kind:'shared', at:'2026-11-29T14:00:00Z', rank:2}]},
      {key:'parse:brane:open', repo:'parse', name:'Open episodes', states:[
        {id:'parse:episode:ap1', kind:'open', episode:'ap1', title:'Task (World app: docparse-convert v1, "Convert documents")', at:'2026-11-29T20:16:00Z', rank:3, open:{sessionLive:true}},
        {id:'parse:episode:x9', kind:'open', episode:'x9', title:'Task (World app: docparse-convert-next v1)', at:'2026-11-29T21:00:00Z', rank:4, open:{}}]}],
    links:[]};
  const apps = [{name:'docparse-convert', state:'published', version:1, title:'Convert documents', published_at:'2026-11-28T21:13:05Z'},
    {name:'draft-app', state:'draft', version:1, published_at:'2026-11-28T21:13:05Z'}];
  assert.equal(app.withApps(D, []), D, 'no published app leaves the model untouched');
  assert.equal(app.withApps(D, [apps[1]]), D, 'an unpublished app gets no lane');
  const W = app.withApps(D, apps);
  assert.equal(W.lanes[0].key, app.APPS_KEY);
  // One run, matched by the whole app name: "docparse-convert-next" is a different app.
  assert.deepEqual(W.lanes[0].states.map(s => s.id), ['apps:app:docparse-convert', 'apps:run:parse:episode:ap1']);
  assert.deepEqual(W.links, [{from:'apps:app:docparse-convert', to:'apps:run:parse:episode:ap1'}, {from:'apps:run:parse:episode:ap1', to:'parse:episode:ap1', ran:true}]);
  assert.equal(D.lanes.length, 4, 'withApps does not mutate its input');
  // The lane carries each app's card, so an app stays reachable when none of its points is on screen.
  const cat = W.lanes[0].catalog;
  assert.equal(cat.length, 1, 'only published apps get a card');
  assert.equal(cat[0].title, 'Convert documents');
  assert.equal(cat[0].publishId, 'apps:app:docparse-convert');
  assert.deepEqual(cat[0].runs.map(r => [r.id, r.episode, r.live]), [['apps:run:parse:episode:ap1', 'ap1', true]]);
  const byApp = app.adaptModel(W, {group:'app'}), byRepo = app.adaptModel(W, {group:'repo'});
  assert.deepEqual(byApp.ROWS.slice(0, 2), [app.APPS_KEY, 'parse:brane:open'], 'grouped by app: the episodes that ran an app sit under the Apps lane');
  assert.equal(byRepo.ROWS[0], app.APPS_KEY);
  assert.ok(byRepo.ROWS.indexOf('parse:brane:open') > byRepo.ROWS.indexOf('parse:brane:shared'), 'grouped by repo: the episode stays with its repo');
  assert.equal(byApp.ranLinks, 1);
  assert.deepEqual(byApp.parents['parse:episode:ap1'], ['apps:run:parse:episode:ap1']);
  assert.equal(byApp.recordKind(byApp.N['apps:run:parse:episode:ap1']), 'app-run');
  assert.equal(byApp.recordLabel(byApp.N['apps:app:docparse-convert']), 'World app');
  const L = app.layoutGraph(byApp, byApp.LX[3], null);
  assert.equal(L.POS['apps:run:parse:episode:ap1'][1], byApp.LY[app.APPS_KEY], 'an app run sits on the Apps lane');

  // First-class Apps home view (#apps) & Heads Apps dock & projectHeadsModel('apps').
  const richApps = [
    { name: 'docparse-convert', state: 'published', launchable: true, version: 1, title: 'Convert documents', summary: 'Convert DOCX/PPTX/XLSX into structured Markdown.', published_at: '2026-11-28T21:13:05Z', agent: 'claude', grants: [{ effect: 'Workspace.Read', budget: 200 }, { effect: 'Workspace.Write', budget: 40 }], outputs: ['out/*.md'], checks: ['docparse-verify'], valid: true },
    { name: 'repo-health', state: 'published', launchable: false, version: 2, title: 'Repo health audit', summary: 'Audit repository tests and dependency hygiene.', published_at: '2026-11-29T10:00:00Z', agent: 'agy', grants: [{ effect: 'Workspace.Read', budget: 100 }], outputs: ['audit.md'], checks: ['go-test'], valid: true },
    { name: 'local-brief', state: 'local', launchable: false, version: 1, title: 'Docs brief', summary: 'Draft a concise documentation brief.', valid: true },
    { name: 'broken-app', state: 'local', valid: false, title: 'Broken' },
  ];
  const W2 = app.withApps(D, richApps);
  const fullCat = app.appsCatalogOf(W2, richApps);
  assert.deepEqual(fullCat.map(c => c.name), ['docparse-convert', 'repo-health', 'local-brief'], 'appsCatalogOf keeps published + valid local apps, running first, and drops invalid apps');
  const allHTML = app.appsViewHTML(fullCat, 'all');
  assert(allHTML.includes('Applications'), 'appsViewHTML has heading');
  assert(allHTML.includes('All (3)') && allHTML.includes('Running (1)') && allHTML.includes('Published (2)'), 'appsViewHTML renders accurate filter counts');
  assert(allHTML.includes('Convert documents') && allHTML.includes('Repo health audit') && allHTML.includes('Docs brief'), 'appsViewHTML renders full untruncated titles');
  assert(allHTML.includes('Running · 1') && allHTML.includes('Preview'), 'appsViewHTML renders Running and Preview state pills');
  assert(allHTML.includes('data-app-card="docparse-convert"') && allHTML.includes('data-app-launch="docparse-convert"'), 'appsViewHTML wires card open and + New run launch');
  assert(!/\bdata-app="/.test(allHTML), 'appsViewHTML never emits bare data-app attribute');
  const runHTML = app.appsViewHTML(fullCat, 'running');
  assert(runHTML.includes('Convert documents') && !runHTML.includes('Repo health audit'), 'running filter keeps only running apps');
  const pubHTML = app.appsViewHTML(fullCat, 'published');
  assert(pubHTML.includes('Convert documents') && pubHTML.includes('Repo health audit') && !pubHTML.includes('Docs brief'), 'published filter keeps only published apps');
  const dockHTML = app.headAppsDockHTML(fullCat);
  assert(dockHTML.includes('Convert documents') && dockHTML.includes('Repo health audit') && dockHTML.includes('+ New app'), 'headAppsDockHTML lists full app pills and + New app button');

  assert.equal(app.isAppState({ id: 'w1', kind: 'shared', title: 'Ordinary commit' }, { key: 'world:brane:shared' }), false);
  assert.equal(app.isAppState({ id: 'parse:episode:ap1', kind: 'open', title: 'Task (World app: docparse-convert v1)' }, { key: 'parse:brane:open' }), true);
  assert.equal(app.isAppState({ id: 'apps:app:x', app: 'x' }, { key: app.APPS_KEY }), true);

  const headsApps = app.projectHeadsModel(W2, 'apps');
  assert(headsApps.counts.apps >= 2, 'counts.apps counts published apps and app episodes');
  const appsLaneKeys = headsApps.model.lanes.map(l => l.key);
  assert(appsLaneKeys.includes(app.APPS_KEY), 'apps mode keeps APPS_KEY lane');
  assert(appsLaneKeys.includes('parse:brane:open'), 'apps mode keeps live app episode track');
  assert(!appsLaneKeys.includes('world:brane:shared') && !appsLaneKeys.includes('parse:brane:shared') && !appsLaneKeys.includes('world:brane:row-9'), 'apps mode excludes non-app baselines and tracks');
  const headsAppsGraph = app.adaptModel(headsApps.model);
  assert.equal(headsAppsGraph.N['parse:episode:ap1'].at, W2.now, 'live app episode pins to Now in Heads apps mode');

  // Real App Workspace (calm human-first run form, inputs picker, collapsed config, and live outputs/activity).
  const pubZeroEntry = {
    name: 'repo-health',
    title: 'Repo health audit',
    version: 2,
    state: 'published',
    summary: 'Audit repository tests & <hygiene>.',
    agent: 'agy',
    grants: ['Workspace.Read'],
    outputs: ['out/**/*.md'],
    checks: ['go-test'],
    launchable: true,
    launch_presets: ['default-audit'],
    runs: [],
  };

  // appRunTaskBrief builds a structured brief and strips unsafe paths.
  assert.equal(
    app.appRunTaskBrief(pubZeroEntry, {
      inputs: ['docs/report.pdf', './inbox/', '../escape', '/etc/passwd', 'docs/report.pdf'],
      outputDir: 'out/',
      notes: 'Focus on table extraction',
    }),
    'Run Repo health audit (repo-health)\nInputs: docs/report.pdf, inbox/\nOutput folder: out/\nInstructions: Focus on table extraction'
  );
  assert.equal(
    app.appRunTaskBrief(pubZeroEntry, { inputs: [], outputDir: '', notes: '' }),
    'Run Repo health audit (repo-health)\nAudit repository tests & <hygiene>.'
  );

  const zeroRuns = app.appWorkspaceRunsOf(pubZeroEntry, { lanes: [] });
  assert.deepEqual(zeroRuns, []);
  const zeroHTML = app.appWorkspaceHTML(pubZeroEntry, zeroRuns, '', null, {
    inputs: ['docs/report.pdf', 'inbox/'],
    worktreeFiles: ['docs/report.pdf', 'samples/invoice.pdf', '../bad'],
  });
  hollow(zeroHTML);
  assert(zeroHTML.includes('Repo health audit') && zeroHTML.includes('Published · v2'));
  assert(zeroHTML.includes('<h2 class="a2ui-view-title">Repo health audit</h2>'));
  assert(zeroHTML.includes('<h3 class="a2ui-card-title">New run</h3>'), 'left run-form card heading must be New run (not repeated app title)');
  assert(!zeroHTML.includes('<h3 class="a2ui-card-title">Repo health audit</h3>'), 'app title must not be duplicated in the run-form card heading');
  assert(zeroHTML.includes('Audit repository tests &amp; &lt;hygiene&gt;.') && !zeroHTML.includes('<hygiene>'));
  // URL hash routing helpers: #apps/<encoded-app-name> parsing and formatting.
  assert.equal(app.parseAppHash('#apps/docparse-convert'), 'docparse-convert');
  assert.equal(app.parseAppHash('#apps/my%20app'), 'my app');
  assert.equal(app.parseAppHash('#apps/foo%2Fbar'), 'foo/bar');
  assert.equal(app.parseAppHash('#apps'), '');
  assert.equal(app.parseAppHash('#apps/'), '');
  assert.equal(app.parseAppHash('#heads'), '');
  assert.equal(app.parseAppHash(''), '');
  assert.equal(app.parseAppHash(null), '');
  assert.equal(app.parseAppHash('#apps/%E0%A4%A'), '');
  assert.equal(app.appHashURL('docparse-convert'), '/surface#apps/docparse-convert');
  assert.equal(app.appHashURL('my app'), '/surface#apps/my%20app');
  assert.equal(app.parseAppHash(app.appHashURL('repo-health').slice('/surface'.length)), 'repo-health');
  assert.equal(app.appHashURL(''), '/surface#apps');
  // Input picker, local file chooser, drag-drop zone, repo browser toggle, pre-filled output folder, removable chips, quick-add worktree chips, Launch run CTA.
  assert(zeroHTML.includes('Input files or folder') && zeroHTML.includes('data-ws-input-field="1"') && zeroHTML.includes('data-ws-input-add="1"'));
  assert(zeroHTML.includes('data-ws-dropzone="1"') && zeroHTML.includes('data-ws-choose-files="1"') && zeroHTML.includes('Choose files…'));
  assert(zeroHTML.includes('type="file"') && zeroHTML.includes('data-ws-file-input="1"') && zeroHTML.includes('multiple'));
  assert(zeroHTML.includes('data-ws-browse-repo="1"') && zeroHTML.includes('Browse repo…') && zeroHTML.includes('data-ws-upload-status="1"'));
  assert(zeroHTML.includes('data-ws-chip="docs/report.pdf"') && zeroHTML.includes('data-ws-input-remove="docs/report.pdf"'));
  assert(zeroHTML.includes('data-ws-input-quick="samples/invoice.pdf"') && !zeroHTML.includes('data-ws-input-quick="docs/report.pdf"') && !zeroHTML.includes('../bad'));
  assert(zeroHTML.includes('data-ws-output-dir="1" value="out/"'));

  // Uploaded chip size badge + open repo browser with filter, multi-repo select, truncation note, and XSS escaping.
  const pickerHTML = app.appWorkspaceHTML(pubZeroEntry, zeroRuns, '', null, {
    inputs: ['inbox/invoice.pdf', 'docs/report.pdf'],
    inputMeta: { 'inbox/invoice.pdf': { bytes: 15360, stagedRef: 'sha256:abcd' } },
    repoBrowser: {
      open: true,
      repo: 'docparse',
      repos: ['docparse', 'other<repo>'],
      query: 'pdf',
      files: ['docs/report.pdf', 'samples/scan.pdf', '../escape.pdf'],
      total: 250,
      truncated: true,
    },
  });
  hollow(pickerHTML);
  assert(pickerHTML.includes('data-ws-chip="inbox/invoice.pdf"') && pickerHTML.includes('15 KB'), 'uploaded chip must show size badge');
  assert(pickerHTML.includes('data-ws-browse-repo="1" aria-expanded="true"'));
  assert(pickerHTML.includes('data-ws-repo-filter="1" value="pdf"'));
  assert(pickerHTML.includes('data-ws-repo-select="1"') && pickerHTML.includes('other&lt;repo&gt;') && !pickerHTML.includes('other<repo>'));
  assert(pickerHTML.includes('data-ws-repo-file="docs/report.pdf" aria-pressed="true"'));
  assert(pickerHTML.includes('data-ws-repo-file="samples/scan.pdf" aria-pressed="false"'));
  assert(!pickerHTML.includes('../escape.pdf'), 'repo browser must strip unsafe paths');
  assert(pickerHTML.includes('Showing first 2 of 250 files'));
  assert(zeroHTML.includes('Launch run →') && zeroHTML.includes('data-ws-launch="repo-health"'));
  // Collapsed Authority & config details (no open attribute).
  assert(zeroHTML.includes('<details class="ws-config">') && !zeroHTML.includes('<details class="ws-config" open'));
  assert(zeroHTML.includes('Authority &amp; config · 1 grant · agy'));
  assert(zeroHTML.includes('May use') && zeroHTML.includes('Workspace.Read') && zeroHTML.includes('out/**/*.md') && zeroHTML.includes('go-test'));
  assert(zeroHTML.includes('Launch presets: default-audit'));
  // Ready-to-run right panel summarizes selected inputs + destination + secondary mockup button.
  assert(zeroHTML.includes('Ready to run') && zeroHTML.includes('Selected inputs') && zeroHTML.includes('docs/report.pdf'));
  assert(zeroHTML.includes('View static UI mockup') && zeroHTML.includes('data-ws-mockup="repo-health"'));
  assert(!zeroHTML.includes('Preview · no effects executed'), 'published app workspace must never claim Preview · no effects executed');

  const reasonHTML = app.appWorkspaceHTML({ ...pubZeroEntry, launch_presets: [], launch_reason: 'Requires <repo> preset' }, [], '', null);
  assert(reasonHTML.includes('Requires &lt;repo&gt; preset'));

  // Matching runs via entry.runs AND via open.appName on model nodes, with Outputs | Live activity tabs & previews.
  const modelWithAppName = {
    lanes: [
      {
        key: 'parse:brane:open',
        states: [
          {
            id: 'parse:episode:ap1',
            kind: 'open',
            episode: 'ap1',
            at: '2026-11-29T12:00:00Z',
            rel: '2m ago',
            agent: 'claude',
            model: 'claude-opus-4-6',
            files: [{ path: 'out/report.md', status: 'A' }, { path: 'out/page1.png', status: 'A' }],
            run: { checks: [{ name: 'schema-valid', result: 'PASS' }, { name: 'layout-diff', result: 'FAIL' }] },
            open: { sessionLive: true, label: 'session live', appName: 'docparse-convert' },
          },
          {
            id: 'parse:episode:ap0',
            kind: 'step',
            episode: 'ap0',
            at: '2026-11-28T09:00:00Z',
            rel: '1d ago',
            title: 'World app: docparse-convert',
          },
        ],
      },
    ],
  };
  const liveRuns = app.appWorkspaceRunsOf(fullCat[0], modelWithAppName);
  assert.deepEqual(liveRuns.map(r => r.episode), ['ap1', 'ap0'], 'live run sorts first ahead of older run');
  assert.equal(liveRuns[0].nodeId, 'parse:episode:ap1');
  assert.equal(liveRuns[0].brane, 'parse:brane:open');
  const wsLiveFeed = {
    schema: 'world/surface-episode-live/v1',
    episode: 'ap1',
    agent: 'claude',
    model: 'claude-opus-4-6',
    agentState: 'working',
    live: true,
    startedAt: '2026-11-29T12:00:00Z',
    updatedAt: '2026-11-29T12:05:00Z',
    callCount: 3,
    noteCount: 1,
    pendingCount: 1,
    entries: [
      { id: 't1', kind: 'tool', actor: 'agent', at: '2026-11-29T12:01:00Z', title: 'Write out/brief.md', tool: 'workspace-write', target: 'out/brief.md', status: 'ok' },
      { id: 'n1', kind: 'note', actor: 'human', at: '2026-11-29T12:03:00Z', title: 'Operator note', summary: 'Check <safe>', status: 'recorded' },
      { id: 'a1', kind: 'approval-pending', actor: 'world', at: '2026-11-29T12:04:00Z', title: 'Mint approval', status: 'pending', ref: '/surface/approve/mr-123' },
      { id: 'a2', kind: 'approval-pending', actor: 'world', at: '2026-11-29T12:04:30Z', title: 'Bad ref', status: 'pending', ref: 'javascript:alert(1)' },
    ],
  };

  // Default tab when outputs exist is 'outputs', rendering Markdown preview + check verdicts.
  const liveWsHTML = app.appWorkspaceHTML(fullCat[0], liveRuns, 'ap1', wsLiveFeed, {
    selectedFile: 'out/report.md',
    filePreview: { path: 'out/report.md', kind: 'text', text: '# Parsed Report\n\nSafe <script>alert(1)</script> text.' },
  });
  hollow(liveWsHTML);
  assert(liveWsHTML.includes('data-ws-run="ap1"') && liveWsHTML.includes('aria-pressed="true"'));
  assert(liveWsHTML.includes('data-ws-run="ap0"') && liveWsHTML.includes('aria-pressed="false"'));
  assert(liveWsHTML.includes('Open in Timeline →') && liveWsHTML.includes('data-ws-open-timeline="parse:episode:ap1"'));
  assert(liveWsHTML.includes('data-ws-active-tab="outputs"') && liveWsHTML.includes('data-ws-tab="outputs"') && liveWsHTML.includes('data-ws-tab="activity"'));
  assert(liveWsHTML.includes('out/report.md') && liveWsHTML.includes('out/brief.md'));
  assert(liveWsHTML.includes('<h3>Parsed Report</h3>') && !liveWsHTML.includes('<script>alert(1)</script>'), 'Markdown preview renders cleanly with zero raw HTML');
  assert(liveWsHTML.includes('/surface/blob?brane=parse%3Abrane%3Aopen&amp;at=parse%3Aepisode%3Aap1&amp;path=out%2Freport.md'), 'output preview links to /surface/blob');
  assert(liveWsHTML.includes('data-ws-check-verdict="passed"') && liveWsHTML.includes('data-ws-check-verdict="failed"'));
  assert(!liveWsHTML.includes('View static UI mockup'), 'real runs view should not show 0-run empty state mockup button');
  assert(!liveWsHTML.includes('Preview · no effects executed'));

  // Image output preview renders inline <img> via /surface/blob.
  const imgPreviewHTML = app.appWorkspaceLiveHTML(fullCat[0], liveRuns[0], wsLiveFeed, {
    activeTab: 'outputs',
    selectedFile: 'out/page1.png',
  });
  hollow(imgPreviewHTML);
  assert(imgPreviewHTML.includes('<img class="file-hover-thumb"') && imgPreviewHTML.includes('/surface/blob?brane=parse%3Abrane%3Aopen&amp;at=parse%3Aepisode%3Aap1&amp;path=out%2Fpage1.png'));

  // Live activity tab renders tool calls, notes, safe approval links, and rejects javascript: refs.
  const actTabHTML = app.appWorkspaceLiveHTML(fullCat[0], liveRuns[0], wsLiveFeed, { activeTab: 'activity' });
  hollow(actTabHTML);
  assert(actTabHTML.includes('data-ws-active-tab="activity"'));
  assert(actTabHTML.includes('3 calls') && actTabHTML.includes('1 note') && actTabHTML.includes('1 pending approval'));
  assert(actTabHTML.includes('Check &lt;safe&gt;') && !actTabHTML.includes('<safe>'));
  assert(actTabHTML.includes('href="/surface/approve/mr-123"') && !actTabHTML.includes('javascript:alert'));

  // Actively running episode with 0 outputs defaults to 'activity' tab.
  const runningEmptyRun = { ...liveRuns[0], files: [], landedFiles: [] };
  const runningEmptyHTML = app.appWorkspaceLiveHTML(fullCat[0], runningEmptyRun, { ...wsLiveFeed, entries: [] });
  assert(runningEmptyHTML.includes('data-ws-active-tab="activity"'), 'active run with no outputs defaults to Live activity tab');

  // Pure helper: episodeViewsPath encodes episode safely and returns empty string for blank input.
  assert.equal(app.episodeViewsPath(''), '');
  assert.equal(app.episodeViewsPath('   '), '');
  assert.equal(app.episodeViewsPath('ap1'), '/surface/episode-views.json?episode=ap1');
  assert.equal(app.episodeViewsPath('ep/a b?1'), '/surface/episode-views.json?episode=ep%2Fa+b%3F1');

  // Pure helper: appChainBrief builds a clean brief referencing source episode and verified safe paths only.
  const chainBrief = app.appChainBrief(
    { name: 'docparse-convert', title: 'DocParse' },
    'ap1',
    { name: 'repo-health', title: 'Repo health audit', outputs: ['audit/**/*.md'] },
    ['./out/report.md', 'out/page1.png', 'out/report.md', '../secret.txt', '/etc/passwd', 'https://evil.test/x', '-flag', { path: 'out/brief.md' }]
  );
  assert.equal(
    chainBrief,
    'Run Repo health audit (repo-health)\nChained from: DocParse (docparse-convert) · episode ap1\nInputs: out/report.md, out/page1.png, out/brief.md\nOutput folder: audit/'
  );
  const strChainBrief = app.appChainBrief('src-app', 'ep-42', 'dst-app', ['docs/a.md', '../bad']);
  assert.equal(strChainBrief, 'Run dst-app\nChained from: src-app · episode ep-42\nInputs: docs/a.md');

  // App chaining bar renders in Outputs panel when 1+ outputs and 1+ other apps exist, and hides otherwise.
  const chainAppsList = [
    fullCat[0],
    { name: 'repo-health', title: 'Repo health <audit>', state: 'published' },
    { name: 'draft-tool', title: 'Draft Tool', state: 'installed' },
  ];
  const chainWsHTML = app.appWorkspaceLiveHTML(fullCat[0], liveRuns[0], wsLiveFeed, {
    activeTab: 'outputs',
    chainApps: chainAppsList,
    chainTarget: 'draft-tool',
  });
  hollow(chainWsHTML);
  assert(chainWsHTML.includes('data-ws-chain="1"') && chainWsHTML.includes('Send outputs to app →'));
  assert(chainWsHTML.includes('data-ws-chain-target="1"') && chainWsHTML.includes('data-ws-chain-run="1"') && chainWsHTML.includes('Chain run →'));
  assert(chainWsHTML.includes('Repo health &lt;audit&gt; (repo-health)') && !chainWsHTML.includes('<audit>'));
  assert(chainWsHTML.includes('<option value="draft-tool" selected>Draft Tool (draft-tool)</option>'));
  assert(!chainWsHTML.includes('<option value="docparse-convert"'), 'current app must not appear as a chain target');

  // No chain bar when there are no other apps or when a run has 0 outputs.
  const noOtherAppsHTML = app.appWorkspaceLiveHTML(fullCat[0], liveRuns[0], wsLiveFeed, {
    activeTab: 'outputs',
    chainApps: [fullCat[0]],
  });
  assert(!noOtherAppsHTML.includes('data-ws-chain="1"'), 'chain bar hides when no other apps exist');
  const noOutputsChainHTML = app.appWorkspaceLiveHTML(fullCat[0], runningEmptyRun, { ...wsLiveFeed, entries: [] }, {
    activeTab: 'outputs',
    chainApps: chainAppsList,
  });
  assert(!noOutputsChainHTML.includes('data-ws-chain="1"'), 'chain bar hides when run has 0 outputs');

  // Dynamic A2UI views from /surface/episode-views.json render slots in Outputs tab and default activeTab to 'outputs'.
  const viewsRunHTML = app.appWorkspaceLiveHTML(fullCat[0], runningEmptyRun, { ...wsLiveFeed, entries: [] }, {
    episodeViews: [
      { surfaceId: 'summary-v1', title: 'Summary', components: [] },
      { view: { surfaceId: 'metrics-v1', title: 'Metrics', components: [] } },
    ],
  });
  hollow(viewsRunHTML);
  assert(viewsRunHTML.includes('data-ws-active-tab="outputs"'), 'run with dynamic A2UI views defaults to Outputs tab');
  assert(viewsRunHTML.includes('data-ws-a2ui="1"') && viewsRunHTML.includes('data-ws-a2ui-slot="0"') && viewsRunHTML.includes('data-ws-a2ui-slot="1"'));

  // preferReady keeps the right-hand pane on Ready to run with pre-populated chained inputs even when target app has prior runs.
  const readyChainedHTML = app.appWorkspaceHTML(fullCat[0], liveRuns, '', null, {
    inputs: ['out/report.md', 'out/page1.png'],
    notes: 'Chained from Source · episode ap0',
    preferReady: true,
  });
  hollow(readyChainedHTML);
  assert(readyChainedHTML.includes('data-ws-ready="1"') && readyChainedHTML.includes('data-ws-chip="out/report.md"') && readyChainedHTML.includes('Chained from Source · episode ap0'));

  // Review & finish UX while WORKING: muted hint + softened primary link; idle keeps is-primary.
  const baseOpenFront = {
    id: 'ep-live-1', kind: 'open', episode: 'ep-live-1', label: 'ep-live-1',
    title: 'Fix live UX', agent: 'agy', rel: '1m ago', exact: '2026-12-06 13:47',
    glyph: 'circle', colour: '#0f766e', name: 'ep-live-1', row: 0,
    open: { state: 'live', label: 'live', sessionLive: true },
  };
  const workingHTML = app.frontHTML({ front: { ...baseOpenFront, agentState: 'working' }, rail: [] }, null, null);
  hollow(workingHTML);
  assert(workingHTML.includes('Agent is still working — wait until it finishes before opening a PR'), 'working episode shows muted finish hint');
  assert(workingHTML.includes('class="ep-act-btn is-working-soft"'), 'working episode softens the primary action');
  assert(!workingHTML.includes('class="ep-act-btn is-primary"'), 'working episode does not style Review & finish as primary CTA');

  const idleHTML = app.frontHTML({ front: { ...baseOpenFront, agentState: 'idle' }, rail: [] }, null, null);
  hollow(idleHTML);
  assert(!idleHTML.includes('Agent is still working'), 'idle episode hides working hint');
  assert(idleHTML.includes('class="ep-act-btn is-primary"'), 'idle episode keeps the primary CTA');
  assert.equal((idleHTML.match(/data-ep-primary-action=/g) || []).length, 1, 'the header has one primary action');
  assert(!idleHTML.includes('data-verb="episode finish') && !idleHTML.includes('Finish &amp; review PR'), 'Finish lives on the review screen, not the header');

  // Browser Finish CLI fallback tucks raw ailang-worldd episode finish inside collapsed <details> with plain-English lead.
  const fakeDoc = () => {
    const doc = {
      made: [],
      createElement(tag) {
        const el = { tag, children: [], dataset: {}, style: {}, attrs: {}, textContent: '', setAttribute(k, v) { this.attrs[k] = v; }, append(...c) { this.children.push(...c); } };
        Object.defineProperty(el, 'innerHTML', { get() { throw new Error('innerHTML read'); }, set() { throw new Error('innerHTML set'); } });
        doc.made.push(el);
        return el;
      },
    };
    return doc;
  };
  {
    const doc = fakeDoc();
    const el = app.verbPanel(doc, {
      head: '$ ailang-worldd episode finish ep-live-1',
      body: 'finish blocked: github-auth\nAt a terminal: ailang-worldd episode finish ep-live-1',
      copy: 'ailang-worldd episode finish ep-live-1',
    });
    assert.equal(el.className, 'pop verb-sheet is-cli-fallback');
    assert.equal(el.children[0].textContent, 'Finish in terminal');
    assert.equal(el.children[1].tag, 'p');
    assert(el.children[1].textContent.includes('Browser finish is blocked (github-auth)'), 'plain-English explanation shown first');
    assert(!el.children[1].textContent.includes('ailang-worldd episode finish'), 'raw CLI is not dumped in explanation');
    const details = el.children[2];
    assert.equal(details.tag, 'details');
    assert.equal(details.attrs.open, undefined, 'details starts collapsed');
    assert.equal(details.children[0].tag, 'summary');
    assert.equal(details.children[0].textContent, 'Run in terminal ▾');
    const row = details.children[1];
    assert.equal(row.children[0].textContent, 'ailang-worldd episode finish ep-live-1');
    assert.equal(row.children[1].tag, 'button');
    assert.equal(row.children[1].dataset.copy, 'ailang-worldd episode finish ep-live-1');
  }

  // Row 295 M1: Evidence-Backed Approvals (#review/<episode-id>) hash routing and reviewViewHTML.
  const reviewVectors = JSON.parse(fs.readFileSync('review.json', 'utf8'));
  assert.equal(reviewVectors.length, 2);
  for (const {episode, fragment} of reviewVectors) {
    assert.equal(app.parseReviewHash(fragment), episode);
    assert.equal(app.parseReviewHash(app.reviewHashURL(episode).slice(8)), episode);
  }
  assert.equal(app.parseReviewHash('#review/world-agy-123'), 'world-agy-123');
  assert.equal(app.parseReviewHash('#review/ep%2042'), 'ep 42');
  assert.equal(app.parseReviewHash('#review/'), '');
  assert.equal(app.parseReviewHash('#review/a/b'), '');
  assert.equal(app.parseReviewHash('#apps/invoice'), '');
  assert.equal(app.parseReviewHash(''), '');
  assert.equal(app.parseReviewHash(null), '');
  assert.equal(app.reviewHashURL('world-agy-123'), '/surface#review/world-agy-123');
  assert.equal(app.reviewHashURL('ep 42'), '/surface#review/ep%2042');
  assert.equal(app.reviewHashURL(''), '/surface');

  // The open episode card surfaces "Review & finish →"; Needs-you (with review links enabled) "Review & approve →".
  assert(idleHTML.includes('href="/surface#review/ep-live-1" data-review-episode="ep-live-1" data-ep-primary-action="review">Review &amp; finish →</a>'), 'open episode card links to #review/<id>');
  const needsWithReview = app.needsYouHTML({ pending: [{ id: 'mr-1', episode: 'ep-live-1', agent: 'agy', grants: 2, expires: 120 }] }, 0, null, false, true);
  assert(needsWithReview.includes('href="/surface#review/ep-live-1"') && needsWithReview.includes('Review &amp; approve →'), 'Needs you can include Review & approve deep-link');

  const reviewNodeDone = {
    id: 'ailang-world:episode:ep-rev-1',
    brane: 'ailang-world:brane:ep-rev-1',
    kind: 'open',
    episode: 'ep-rev-1',
    label: 'ep-rev-1',
    title: 'Add evidence-backed review',
    agent: 'agy',
    agentState: 'idle',
    sha: '9cc2263abcdef0123456',
    repo: 'ailang-world',
    open: { state: 'idle', branch: 'world/ep-rev-1', base: 'dev', sessionLive: true },
    checks: { graders: '4/4', calls: 12 },
    landedFiles: [{ path: 'host/surfacepage/app/app.js', status: 'M' }],
  };
  const reviewDoneHTML = app.reviewViewHTML('ep-rev-1', {
    node: reviewNodeDone,
    tab: 'evidence',
    views: [{ surfaceId: 'surf-1', components: [] }],
    outputs: ['out/screenshot.png', 'out/summary.md'],
    artifactPreviews: { 'out/summary.md': { text: '# Verified\nAll checks green.' } },
    activity: { status: 'complete', writes: [{ path: 'out/screenshot.png', count: 1, op: 'write' }], produced: [], reads: [] },
    conv: { status: 'recorded', total: 2, messages: [{ role: 'user', text: 'Ship it' }, { role: 'assistant', text: 'Done!' }] },
  });
  hollow(reviewDoneHTML);
  assert(reviewDoneHTML.includes('data-review-status="done"') && reviewDoneHTML.includes('>DONE<'), 'DONE status badge rendered');
  assert(reviewDoneHTML.includes('VERIFIED') && reviewDoneHTML.includes('CLAIMED'), 'VERIFIED vs CLAIMED strip rendered');
  assert(reviewDoneHTML.includes('data-review-a2ui-slot="0"'), 'A2UI mount slot rendered on Evidence tab');
  assert(reviewDoneHTML.includes('/surface/blob?') && reviewDoneHTML.includes('out%2Fscreenshot.png'), 'image artifact uses /surface/blob preview');
  assert(reviewDoneHTML.includes('data-review-artifact="out/summary.md"') && reviewDoneHTML.includes('All checks green.'), 'markdown artifact preview rendered inline');
  assert(reviewDoneHTML.includes('data-review-head-badge') && reviewDoneHTML.includes('9cc2263abcde'), 'HEAD badge rendered');
  assert(reviewDoneHTML.includes('data-verb="episode finish ep-rev-1"') && !reviewDoneHTML.includes('data-review-working-note'), 'DONE decision card enables Finish & review PR');
  assert(reviewDoneHTML.includes('data-review-copy-link="/surface#review/ep-rev-1"'), 'Copy review link button rendered');

  const reviewWorkingHTML = app.reviewViewHTML('ep-rev-1', {
    node: { ...reviewNodeDone, agentState: 'working' },
    tab: 'evidence',
  });
  hollow(reviewWorkingHTML);
  assert(reviewWorkingHTML.includes('data-review-status="working"') && reviewWorkingHTML.includes('>WORKING<'), 'WORKING status badge rendered');
  assert(reviewWorkingHTML.includes('disabled aria-disabled="true" data-review-finish-btn'), 'WORKING disables Finish & review PR');
  assert(reviewWorkingHTML.includes('data-review-working-note') && reviewWorkingHTML.includes('Agent still working'), 'WORKING shows clear working note');
  assert(reviewWorkingHTML.includes('data-review-evidence-empty="1"'), 'empty evidence fallback shown when no visual artifacts');

  const reviewFilesHTML = app.reviewViewHTML('ep-rev-1', {
    node: reviewNodeDone,
    tab: 'files',
    activity: { status: 'complete', writes: [{ path: 'host/surfacepage/app/app.js', count: 2, op: 'edit' }], produced: [], reads: [] },
  });
  hollow(reviewFilesHTML);
  assert(reviewFilesHTML.includes('data-review-panel="files"') && reviewFilesHTML.includes('host/surfacepage/app/app.js'), 'Files & Diff tab renders touched files');

  const reviewConvHTML = app.reviewViewHTML('ep-rev-1', {
    node: reviewNodeDone,
    tab: 'conversation',
    conv: { status: 'recorded', total: 1, messages: [{ role: 'assistant', text: 'Verified all tests pass.' }] },
  });
  hollow(reviewConvHTML);
  assert(reviewConvHTML.includes('data-review-panel="conversation"') && reviewConvHTML.includes('Verified all tests pass.'), 'Conversation & Tools tab renders agent conversation');
}

// ---- Fluid desktop timeline geometry: wide viewports stretch PW beyond the old 1000px cap.
{
  assert.equal(app.geometry.PL, 262);
  assert.equal(app.geometry.PR, 1262);
  assert.equal(app.geometry.PW, 1000);
  const g1600 = app.geometry.compute(1600, 936, false);
  assert.equal(g1600.CW, 1600);
  assert.equal(g1600.PL, 262);
  assert.equal(g1600.PR, 1262);
  assert.equal(g1600.PW, 1000);
  assert.equal(g1600.scale, 1);

  const g1920 = app.geometry.compute(1920, 1080, false);
  assert.equal(g1920.CW, 1920);
  assert.equal(g1920.PL, 262);
  assert.equal(g1920.PW, 1320);
  assert.equal(g1920.nowLeft + g1920.nowWidth, g1920.CW - app.geometry.NOW_MARGIN);

  const g2560 = app.geometry.compute(2560, 1440, false);
  assert.equal(g2560.CW, 2560);
  assert.equal(g2560.PL, 262);
  assert(g2560.PW > 1000 && g2560.PW === g2560.PR - g2560.PL);
  assert.equal(g2560.PW - g1920.PW, 2560 - 1920, 'PW stretches 1:1 with desktop width');
  assert(g2560.nowLeft > g2560.PR && g2560.nowLeft + g2560.nowWidth <= g2560.CW);

  // Short-wide desktop scales vertically to fit 936px while still filling 100% of viewport width.
  const gShortWide = app.geometry.compute(1920, 800, false);
  assert(gShortWide.scale < 1 && gShortWide.CW * gShortWide.scale <= 1920 && gShortWide.CW * gShortWide.scale >= 1919);
  assert(gShortWide.PW > 1000);

  // Mobile/narrow preserves compact left header and full-width plot without desktop Now sidebar.
  const gMobile = app.geometry.compute(390, 844, true);
  assert.equal(gMobile.scale, 1);
  assert.equal(gMobile.PL, 125);
  assert.equal(gMobile.PR, 390);
  assert.equal(gMobile.PW, 265);
  assert.equal(gMobile.narrow, true);
}

console.log('APP HARNESS PASS');
`

// TestSurfaceAppWideViewportGeometry verifies that desktop timeline geometry
// stretches PW proportionally beyond the legacy 1000px cap on wide displays
// while keeping PL and the right-docked Now sidebar within valid canvas bounds,
// and that app.css no longer locks .canvas to a fixed 1600px box.
func TestSurfaceAppWideViewportGeometry(t *testing.T) {
	if bytes.Contains(AppStyle, []byte("width: 1600px")) {
		t.Fatal("app.css still fixes .canvas to width: 1600px")
	}
	node := os.Getenv("WORLD_EXEC_NODE")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Skip("node unavailable locally")
		}
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.js"), AppScript, 0o600); err != nil {
		t.Fatal(err)
	}
	script := `
const assert = require('node:assert/strict');
const { geometry } = require('./app.js');
assert.equal(typeof geometry.compute, 'function');
const base = geometry.compute(1600, 936, false);
const wide = geometry.compute(2560, 1200, false);
const ultra = geometry.compute(3440, 1440, false);
assert.equal(base.PL, 262);
assert.equal(base.PW, 1000);
assert.equal(wide.PL, 262);
assert.equal(wide.PW, 1960);
assert.equal(ultra.PL, 262);
assert.equal(ultra.PW, 2840);
assert.equal(wide.PW - base.PW, 2560 - 1600);
assert.equal(ultra.PW - wide.PW, 3440 - 2560);
for (const g of [base, wide, ultra]) {
  assert(g.nowLeft > g.PR, 'Now sidebar must sit right of PR');
  assert(g.nowWidth >= 280 && g.nowWidth <= 320, 'Now sidebar width stays in expected range');
  assert(g.nowLeft + g.nowWidth <= g.CW, 'Now sidebar must stay inside canvas bounds');
  assert(g.CW * g.scale <= g.CW, 'scaled canvas must not overflow viewport');
}
const mob = geometry.compute(375, 812, true);
assert.equal(mob.scale, 1);
assert.equal(mob.PR, 375);
assert.equal(mob.PW, 375 - mob.PL);
process.stdout.write('WIDE GEOMETRY PASS\n');
`
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "-e", script)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node wide geometry check: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "WIDE GEOMETRY PASS") {
		t.Fatalf("unexpected output: %s", out)
	}
}

// The operator must be able to select and copy request ids, hashes, and paths from the app while
// buttons remain unselectable.
func TestSurfaceAppTextIsSelectable(t *testing.T) {
	style := string(AppStyle)
	if !strings.Contains(style, "body { user-select: text; -webkit-user-select: text; }") {
		t.Fatal("body text must be selectable")
	}
	if strings.LastIndex(style, "body { user-select: text;") < strings.LastIndex(style, "body {") &&
		strings.Contains(style[strings.LastIndex(style, "body { user-select: text;"):], "user-select: none") &&
		!strings.Contains(style[strings.LastIndex(style, "body { user-select: text;"):], "button { user-select: none") {
		t.Fatal("a later rule disabled body text selection")
	}
	if !strings.Contains(style, "button { user-select: none; -webkit-user-select: none; }") {
		t.Fatal("buttons must stay unselectable")
	}
}

func TestSurfaceAppReviewPRAndEpisodeFiles(t *testing.T) {
	scriptSrc := string(AppScript)
	if strings.Contains(scriptSrc, "'/surface/files.json?'") {
		t.Fatal("app.js must query /surface/episode-files.json, not /surface/files.json")
	}
	node := os.Getenv("WORLD_EXEC_NODE")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Skip("node unavailable locally")
		}
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.js"), AppScript, 0o600); err != nil {
		t.Fatal(err)
	}
	script := `
const assert = require('node:assert/strict');
const { reviewViewHTML } = require('./app.js');
const html = reviewViewHTML('world-agy-2612061659', {
  node: {
    id: 'world:episode:world-agy-2612061659',
    brane: 'world:brane:open',
    title: 'Fix F8 label lookup',
    pr: 835,
    prUrl: 'https://github.com/sunholo-data/ailang-world/pull/835',
    commits: [{ id: 'world:commit:f8f25baa8927694751ab6f1bba540ebf9fc18809', kinds: ['episode-finish'], subject: 'Fix F8 label lookup' }],
  },
  activity: {
    writes: [
      { path: 'cmd/ailang-worldd/episode_finish_dispatch.go', op: 'edit', count: 1 },
      { path: 'cmd/ailang-worldd/episode_finish_m2_test.go', op: 'edit', count: 1 },
    ],
  },
  requests: {
    confirmations: [{ id: 'vr-2321f56b0fe59d0c', episode: 'world-agy-2612061659', sha: 'f8f25baa8927' }],
  },
});
assert(html.includes('2 files touched'), 'expected live write count in VERIFIED strip');
assert(html.includes('f8f25baa8927'), 'expected HEAD SHA extracted from world:commit: id');
assert(html.includes('Approved · View PR #835'), 'expected approved PR link');
assert(!html.includes('data-review-pending'), 'stale pending approvals must be hidden once PR is open');
assert(!html.includes('data-review-finish-btn'), 'finish button must not appear once PR is open');
process.stdout.write('REVIEW PR POLISH PASS\n');
`
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "-e", script)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node review PR polish check: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "REVIEW PR POLISH PASS") {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestSurfaceAppReviewInlinePasskeyButton(t *testing.T) {
	node := os.Getenv("WORLD_EXEC_NODE")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Skip("node unavailable locally")
		}
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.js"), AppScript, 0o600); err != nil {
		t.Fatal(err)
	}
	script := `
const assert = require('node:assert/strict');
const { reviewViewHTML } = require('./app.js');
const pendingHTML = reviewViewHTML('world-agy-2612061659', {
  node: { id: 'world:episode:world-agy-2612061659', brane: 'world:brane:open', title: 'Fix F8' },
  requests: {
    confirmations: [{ id: 'vr-2321f56b0fe59d0c', episode: 'world-agy-2612061659', sha: 'f8f25baa8927' }],
  },
});
assert(pendingHTML.includes('data-review-inline-confirm="vr-2321f56b0fe59d0c"'), 'expected inline Passkey button for pending finish confirmation');
assert(pendingHTML.includes('Approve &amp; sign PR with Passkey'), 'expected inline Passkey CTA label');
assert(pendingHTML.includes('data-review-inline-status'), 'expected inline status region');
process.stdout.write('INLINE PASSKEY REVIEW PASS\n');
`
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "-e", script)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node inline passkey review check: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "INLINE PASSKEY REVIEW PASS") {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestReviewApprovalEvidenceFreshnessAndDOM(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		if _, statErr := os.Stat("/opt/homebrew/bin/node"); statErr == nil {
			node = "/opt/homebrew/bin/node"
		} else {
			t.Skip("node unavailable locally")
		}
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.js"), AppScript, 0o600); err != nil {
		t.Fatal(err)
	}
	script := `
const assert = require('node:assert/strict');
const app = require('./app.js');

const d1 = 'sha256:' + 'a'.repeat(64);
const d2 = 'sha256:' + 'b'.repeat(64);
assert.equal(app.approvalEvidencePath('ep-295'), '/surface/approval-evidence.json?episode=ep-295');
assert.equal(app.approvalEvidencePath(''), '');
assert.equal(app.evidenceDigestShapeOk(d1), true);
assert.equal(app.evidenceDigestShapeOk('sha256:short'), false);
assert.equal(app.evidenceDigestShapeOk('sha256:' + 'A'.repeat(64)), false);
assert.equal(app.shortEvidenceDigest(d1), 'sha256:aaaaaaaaaaaa');
assert.equal(app.shortEvidenceDigest('bad'), '');

// Freshness matrix mirroring sketches/approvalevidence.ail :: evidenceFreshness
assert.equal(app.evaluateEvidenceFreshness(null, { head_sha: 'h1', evidence_digest: d1 }), 'missing_pin');
assert.equal(app.evaluateEvidenceFreshness({ head_sha: 'h1', evidence_digest: d1 }, null), 'unavailable');
assert.equal(app.evaluateEvidenceFreshness({ head_sha: 'h1', evidence_digest: d1 }, { head_sha: 'h2', evidence_digest: d1 }), 'head_changed');
assert.equal(app.evaluateEvidenceFreshness({ head_sha: 'h1', evidence_digest: d1 }, { head_sha: 'h1', evidence_digest: d2 }), 'evidence_changed');
assert.equal(app.evaluateEvidenceFreshness({ head_sha: 'h1', evidence_digest: d1 }, { head_sha: 'h1', evidence_digest: d1 }), 'fresh');

// Approval gate matrix mirroring sketches/approvalevidence.ail :: evidenceApprovalGate
assert.equal(app.evaluateApprovalGate({ head_sha: 'h1', evidence_digest: d1 }, { head_sha: 'h2', evidence_digest: d2 }, ''), 'stale_evidence');
assert.equal(app.evaluateApprovalGate({ head_sha: 'h1', evidence_digest: d1 }, { head_sha: 'h1', evidence_digest: d1 }, d2), 'digest_mismatch');
assert.equal(app.evaluateApprovalGate({ head_sha: 'h1', evidence_digest: d1 }, { head_sha: 'h1', evidence_digest: d1 }, d1), 'allow');
assert.equal(app.evaluateApprovalGate(null, null, ''), 'allow');

// Strict 100% DOM-only rendering check (throws if innerHTML is ever written).
function makeNode(tag) {
  const node = {
    tag, className: '', textContent: '', attrs: {}, children: [],
    setAttribute(k, v) { this.attrs[k] = String(v); },
    appendChild(c) { this.children.push(c); return c; },
    replaceChildren(...cs) { this.children = cs; },
  };
  Object.defineProperty(node, 'innerHTML', {
    set() { throw new Error('innerHTML is forbidden in renderReviewEvidencePanel'); },
    get() { return ''; },
  });
  return node;
}
const mockDoc = { createElement: (tag) => makeNode(tag) };
const slot = makeNode('div');

app.renderReviewEvidencePanel(slot, { evidence_digest: d1, evidence: [{ kind: 'a2ui' }, { kind: 'diff' }] }, '', mockDoc);
assert.equal(slot.children.length, 1);
assert.equal(slot.children[0].attrs['data-review-evidence-digest'], d1);
assert.equal(slot.children[0].children[1].textContent, 'sha256:aaaaaaaaaaaa');
assert.equal(slot.children[0].children[2].textContent, '2 verified');

app.renderReviewEvidencePanel(slot, { evidence_digest: d1, evidence: [{ kind: 'a2ui' }] }, 'head_changed', mockDoc);
assert.equal(slot.children.length, 2);
assert.equal(slot.children[1].attrs['role'], 'alert');
assert.equal(slot.children[1].attrs['data-review-stale-banner'], 'head_changed');
assert.equal(slot.children[1].children[2].attrs['data-review-refresh-evidence'], '1');

process.stdout.write('REVIEW EVIDENCE M2 DOM PASS\n');
`
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "-e", script)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node review evidence M2 check: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "REVIEW EVIDENCE M2 DOM PASS") {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestReviewFollowUpAndDeepLinkedNotificationsM3(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		if _, statErr := os.Stat("/opt/homebrew/bin/node"); statErr == nil {
			node = "/opt/homebrew/bin/node"
		} else {
			t.Skip("node unavailable locally")
		}
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.js"), AppScript, 0o600); err != nil {
		t.Fatal(err)
	}
	script := `
const assert = require('node:assert/strict');
const app = require('./app.js');

const d1 = 'sha256:' + 'a'.repeat(64);
const d2 = 'sha256:' + 'b'.repeat(64);

// 1. reviewNotificationTarget mirrors design_docs/sketches/approvalevidence.ail.
assert.equal(app.reviewNotificationTarget(true, false, false, true, true), 'review_hash');
assert.equal(app.reviewNotificationTarget(true, false, false, true, false), 'none');
assert.equal(app.reviewNotificationTarget(false, true, false, true, true), 'review_hash');
assert.equal(app.reviewNotificationTarget(false, true, false, true, false), 'approve_card');
assert.equal(app.reviewNotificationTarget(false, false, true, false, true), 'decide_card');

// 2. Deep-linked mobile Passkey notifications when { reviewDeepLinks: true }.
const confirmRow = {
  id: 'vr-0123456789abcdef',
  episode: 'ep-295-mobile',
  repository: 'ailang-world',
  head: 'world/ep-295',
  sha: '1234567890abcdef',
  expires: 50520,
};
const mintRow = { id: 'mr-1', episode: 'ep-295-mint', grants: 2, expires: 50580 };
const reqs = { pending: [mintRow], decisions: [], confirmations: [confirmRow] };
// Legacy 3-arg call still preserves non-notifying confirmations & /surface/approve/ hrefs.
const legacy = app.notifications(reqs, new Set(), 'granted');
assert.equal(legacy.notes.length, 1);
assert.equal(legacy.notes[0].href, '/surface/approve/mr-1');

// M3 deep-linked call notifies for both mint and finish confirmation with /surface#review/<ep>.
const deep = app.notifications(reqs, new Set(), 'granted', { reviewDeepLinks: true });
assert.equal(deep.notes.length, 2);
assert.equal(deep.notes[0].href, '/surface#review/ep-295-mint');
assert.equal(deep.notes[0].requireInteraction, true);
assert.equal(deep.notes[1].title, 'Approve PR · ep-295-mobile');
assert.equal(deep.notes[1].href, '/surface#review/ep-295-mobile');
assert.equal(deep.notes[1].tag, 'vr-0123456789abcdef');
assert.equal(deep.notes[1].requireInteraction, true);
assert(deep.notes[1].body.includes('Passkey'), deep.notes[1].body);
// Seen deduplication suppresses repeat notifications.
assert.deepEqual(app.notifications(reqs, deep.seen, 'granted', { reviewDeepLinks: true }).notes, []);

// 3. buildReviewFollowUpPayload validates & attaches selected verified evidence refs.
const manifest = {
  evidence_digest: d1,
  evidence: [
    { id: 'ev-a2ui-brief', kind: 'a2ui', title: 'Review Brief', digest: d2 },
    { id: 'ev-img-1', kind: 'image', title: 'shot.png', path: 'out/shot.png', digest: d2 },
  ],
};
assert.equal(app.buildReviewFollowUpPayload({ episode: '../bad', message: 'fix' }).error, 'invalid_episode');
assert.equal(app.buildReviewFollowUpPayload({ episode: 'ep-295', message: '   ' }).error, 'empty_message');
const built = app.buildReviewFollowUpPayload({
  episode: 'ep-295',
  message: 'Please update the screenshot contrast.',
  selectedRefIds: ['ev-img-1'],
  evidence: manifest,
  resume: true,
});
assert.equal(built.error, undefined);
assert.deepEqual(built.payload, {
  episode: 'ep-295',
  message: 'Please update the screenshot contrast.',
  evidence_refs: [{ id: 'ev-img-1', kind: 'image', title: 'shot.png', path: 'out/shot.png', digest: d2 }],
  evidence_digest: d1,
  resume: true,
});

// 4. Strict 100% DOM-only rendering check for renderReviewFollowUpPanel (throws on innerHTML).
function makeNode(tag) {
  const node = {
    tag, className: '', textContent: '', value: '', type: '', checked: false, disabled: false, attrs: {}, children: [],
    setAttribute(k, v) { this.attrs[k] = String(v); },
    appendChild(c) { this.children.push(c); return c; },
    replaceChildren(...cs) { this.children = cs; },
  };
  Object.defineProperty(node, 'innerHTML', {
    set() { throw new Error('innerHTML is forbidden in renderReviewFollowUpPanel'); },
    get() { return ''; },
  });
  return node;
}
const mockDoc = { createElement: (tag) => makeNode(tag) };
const slot = makeNode('div');

// Collapsed state shows Request changes button + mobile alert opt-in ONLY when permission is default.
app.renderReviewFollowUpPanel(slot, { hasPR: false, open: false, notifyPermission: 'default' }, mockDoc);
assert.equal(slot.children.length, 1);
assert.equal(slot.children[0].children.length, 2);
assert.equal(slot.children[0].children[0].attrs['data-review-followup-toggle'], '1');
assert.equal(slot.children[0].children[1].attrs['data-review-enable-notify'], '1');

// Once granted, alert opt-in self-hides (UI Restraint).
app.renderReviewFollowUpPanel(slot, { hasPR: false, open: false, notifyPermission: 'granted' }, mockDoc);
assert.equal(slot.children[0].children.length, 1);

// Expanded state renders evidence chips, textarea, resume checkbox, and submit/cancel buttons.
app.renderReviewFollowUpPanel(slot, {
  hasPR: false,
  open: true,
  evidence: manifest,
  selectedRefs: new Set(['ev-img-1']),
  draftMessage: 'Fix contrast',
  sessionLive: false,
  resume: true,
}, mockDoc);
assert.equal(slot.children.length, 1);
assert.equal(slot.children[0].attrs['data-review-followup-form'], '1');

// When PR is already open, slot is emptied.
app.renderReviewFollowUpPanel(slot, { hasPR: true, open: true }, mockDoc);
assert.equal(slot.children.length, 0);

// 5. reviewViewHTML includes the M3 follow-up mount slot.
const html = app.reviewViewHTML('ep-295', { node: { id: 'world:episode:ep-295', brane: 'world:brane:open', title: 'Test' } });
assert(html.includes('data-review-followup-slot'), 'reviewViewHTML must include data-review-followup-slot');

process.stdout.write('REVIEW M3 FOLLOWUP AND NOTIFICATIONS PASS\n');
`
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "-e", script)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node review M3 check: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "REVIEW M3 FOLLOWUP AND NOTIFICATIONS PASS") {
		t.Fatalf("unexpected output: %s", out)
	}
}
