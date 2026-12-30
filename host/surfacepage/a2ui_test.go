package surfacepage

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestA2UIBundleEmbeddedInSurfaceAssets(t *testing.T) {
	if !bytes.Contains(AppScript, []byte("window.WorldA2UI")) {
		t.Fatal("AppScript does not embed a2ui.js (window.WorldA2UI)")
	}
	if !bytes.Contains(AppScript, []byte("buildAppPreviewView")) {
		t.Fatal("AppScript does not embed buildAppPreviewView")
	}
	if !bytes.Contains(AppScript, []byte("data-app-preview")) {
		t.Fatal("AppScript does not wire data-app-preview button into app cards")
	}
	if !bytes.Contains(AppStyle, []byte(".a2ui-world-strip")) {
		t.Fatal("AppStyle does not embed a2ui.css (.a2ui-world-strip)")
	}
	if !bytes.Contains(AppStyle, []byte(".a2ui-preview-receipt")) {
		t.Fatal("AppStyle does not embed a2ui.css (.a2ui-preview-receipt)")
	}
	if !bytes.Contains(AppShell, []byte(".a2ui-appmode-shell")) {
		t.Fatal("AppShell does not inline a2ui.css (.a2ui-appmode-shell)")
	}
	if !bytes.Contains(AppStyle, []byte(".a2ui-strip-back")) || !bytes.Contains(AppStyle, []byte(".a2ui-strip-crumb")) {
		t.Fatal("AppStyle does not include App Mode breadcrumb bar styles (.a2ui-strip-back, .a2ui-strip-crumb)")
	}
	if bytes.Contains(AppStyle, []byte(".a2ui-appmode-shell {\n  position: fixed;")) || bytes.Contains(AppStyle, []byte(".a2ui-preview-host {\n  position: fixed;")) {
		t.Fatal("App Mode overlay must not use position: fixed (would cover the top .hdr navigation bar)")
	}
}

func TestA2UIRendererAndAppModeStrip(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is required for the A2UI renderer test")
	}
	script, err := filepath.Abs(filepath.Join("app", "a2ui.js"))
	if err != nil {
		t.Fatal(err)
	}
	appsDir, err := filepath.Abs(filepath.Join("..", "..", "docs", "examples", "apps"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, node, "-e", a2uiHarness, script, appsDir).CombinedOutput()
	if err != nil {
		t.Fatalf("a2ui renderer tests failed: %v\n%s", err, out)
	}
}

const a2uiHarness = `
const assert = require('node:assert/strict');
const A2UI = require(process.argv[1]);

// 1. Closed catalog completeness: 15 Row 151 base + 4 App Mode input primitives.
const expectedBase = [
  'text', 'row', 'column', 'list', 'table', 'card', 'checklist', 'timeline',
  'chart', 'media', 'output-link', 'object-link', 'grade-badge', 'choice', 'action-button'
];
const expectedInputs = ['text-input', 'number-input', 'toggle', 'file-picker'];
assert.equal(A2UI.BASE_CATALOG.size, 15);
assert.equal(A2UI.APP_INPUT_CATALOG.size, 4);
for (const c of expectedBase) {
  assert.equal(A2UI.isAllowedType(c, 'agent'), true, c + ' allowed in agent mode');
  assert.equal(A2UI.isAllowedType(c, 'app'), true, c + ' allowed in app mode');
}
for (const c of expectedInputs) {
  assert.equal(A2UI.isAllowedType(c, 'agent'), false, c + ' refused in agent mode');
  assert.equal(A2UI.isAllowedType(c, 'app'), true, c + ' allowed in app mode');
}

// 2. Unknown / disallowed components are refused and rendered as explicit refusal notices.
for (const bad of ['modal', 'tabs', 'script', 'iframe', 'raw-html', 'state-graph']) {
  assert.equal(A2UI.isAllowedType(bad, 'app'), false);
  const v = A2UI.validateView({ components: [{ type: bad, html: '<script>alert(1)</script>' }] }, { mode: 'app' });
  assert.equal(v.ok, false, bad + ' must fail validateView');
  const html = A2UI.renderViewHTML({ components: [{ type: bad, html: '<script>alert(1)</script>' }] }, { mode: 'app' });
  assert(html.includes('data-a2ui-refused="true"'), bad + ' must render refused notice');
  assert(!html.includes('<script>'), 'must never render raw script tag');
}

// 3. Unbound content carries CLAIMED; bound content does not.
const hostContext = {
  episodeId: 'ep-42',
  grades: { 'obj:report': 'TESTED' },
  resolvedObjects: new Set(['obj:report', 'obj:step1', 'obj:ev1', 'obj:metric']),
  states: { 'obj:step1': 'done' },
  outputs: {
    'out/chart.png': { blobUrl: '/surface/blob?ep=ep-42&path=out%2Fchart.png', kind: 'image' },
  },
  worktreeFiles: ['docs/spec.md', 'src/main.go', '../escape.txt', '/etc/passwd', 'https://evil.example/x'],
};

const unboundTextHTML = A2UI.renderViewHTML({ components: [{ type: 'text', text: 'All tests passed <img onerror=alert(1)>' }] });
assert(unboundTextHTML.includes('data-a2ui-badge="claimed"'), 'unbound text must carry CLAIMED');
assert(!unboundTextHTML.includes('<img onerror'), 'text must escape HTML');

const boundTextHTML = A2UI.renderViewHTML({
  components: [{ type: 'text', spans: [{ text: 'Report', objectRef: 'obj:report' }] }]
}, { hostContext });
assert(!boundTextHTML.includes('data-a2ui-badge="claimed"'), 'fully bound text must not carry CLAIMED');
assert(boundTextHTML.includes('data-a2ui-object-ref="obj:report"'));

// 4. grade-badge refuses payload-supplied grade and renders only host-supplied verified grade.
const spoofedGrade = { components: [{ type: 'grade-badge', objectRef: 'obj:report', grade: 'VERIFIED' }] };
assert.equal(A2UI.validateView(spoofedGrade, { hostContext }).ok, false, 'grade in payload must be refused');
const spoofedHTML = A2UI.renderViewHTML(spoofedGrade, { hostContext });
assert(spoofedHTML.includes('data-a2ui-refused="true"'));
assert(spoofedHTML.includes('grade value in payload is unrepresentable'));

const validGradeHTML = A2UI.renderViewHTML({
  components: [{ type: 'grade-badge', objectRef: 'obj:report' }]
}, { hostContext });
assert(validGradeHTML.includes('data-a2ui-grade="TESTED"'));
assert(!validGradeHTML.includes('data-a2ui-refused="true"'));

const missingGradeHTML = A2UI.renderViewHTML({
  components: [{ type: 'grade-badge', objectRef: 'obj:unknown' }]
}, { hostContext });
assert(missingGradeHTML.includes('UNVERIFIED'));

// 5. media & output-link enforce same-state blob route and refuse external/data/javascript URLs.
for (const badMedia of [
  { type: 'media', path: 'https://evil.example/a.png' },
  { type: 'media', path: 'data:image/png;base64,AAAA' },
  { type: 'media', path: '../secret.png' },
  { type: 'media', path: 'out/chart.png', url: 'javascript:alert(1)' },
  { type: 'media', path: 'out/missing.png' },
]) {
  assert.equal(A2UI.validateView({ components: [badMedia] }, { hostContext }).ok, false);
  const h = A2UI.renderViewHTML({ components: [badMedia] }, { hostContext });
  assert(h.includes('data-a2ui-refused="true"'), 'bad media must be refused');
}
const goodMediaHTML = A2UI.renderViewHTML({
  components: [{ type: 'media', outputRef: 'out/chart.png', alt: 'Result chart' }]
}, { hostContext });
assert(goodMediaHTML.includes('src="/surface/blob?ep=ep-42&amp;path=out%2Fchart.png"'));
assert(!goodMediaHTML.includes('data-a2ui-refused="true"'));

// 6. object-link refuses dangling refs; checklist & timeline & chart enforce CLAIMED + caps.
assert.equal(A2UI.validateView({ components: [{ type: 'object-link', objectRef: 'obj:dangling' }] }, { hostContext }).ok, false);
assert.equal(A2UI.validateView({ components: [{ type: 'object-link', objectRef: 'obj:report' }] }, { hostContext }).ok, true);

const fullCatalogView = {
  surfaceId: 'surf-1',
  title: 'Convert documents',
  components: [
    {
      type: 'card',
      title: 'Run summary',
      children: [
        { type: 'row', children: [
          { type: 'object-link', objectRef: 'obj:report', label: 'Report object' },
          { type: 'output-link', outputRef: 'out/chart.png', label: 'Open chart' },
          { type: 'grade-badge', objectRef: 'obj:report' },
        ]},
        { type: 'column', children: [
          { type: 'list', items: ['Unbound bullet', { text: 'Bound bullet', objectRef: 'obj:report' }] },
          { type: 'table', columns: [{ key: 'file', label: 'File' }], rows: [{ file: 'out/doc.md' }] },
          { type: 'checklist', steps: [
            { label: 'Convert', state: 'working', objectRef: 'obj:step1' },
            { label: 'Unbound step', state: 'waiting' },
          ]},
          { type: 'timeline', events: [
            { at: '12:01', label: 'Started', objectRef: 'obj:ev1' },
            { at: '12:02', label: 'Agent note' },
          ]},
          { type: 'chart', kind: 'bar', title: 'Timings', series: [{ name: 's1', points: [{ x: 'a', y: 10 }, { x: 'b', y: 20 }] }] },
          { type: 'text-input', name: 'glob', label: 'Glob', value: 'docs/*.docx' },
          { type: 'number-input', name: 'limit', label: 'Limit', value: 10, min: 1, max: 100 },
          { type: 'toggle', name: 'strict', label: 'Strict mode', checked: true },
          { type: 'file-picker', name: 'source', label: 'Source file', value: 'docs/spec.md' },
          { type: 'choice', id: 'c1', question: 'Keep draft?', options: [{ id: 'yes', label: 'Yes' }, { id: 'no', label: 'No' }] },
          { type: 'action-button', id: 'btn-run', action: 'convert', label: 'Convert now', params: { format: 'md' } },
        ]},
      ],
    },
  ],
};

assert.equal(A2UI.validateView(fullCatalogView, { mode: 'app', hostContext }).ok, true, 'full app view must validate');
const fullHTML = A2UI.renderViewHTML(fullCatalogView, { mode: 'app', hostContext });
assert(!fullHTML.includes('data-a2ui-refused="true"'), 'valid full view must have zero refusals');
assert(fullHTML.includes('data-a2ui-step-state="done"'), 'checklist must use host-bound state');
assert(fullHTML.includes('docs/spec.md') && fullHTML.includes('src/main.go'), 'file-picker lists safe worktree files');
assert(!fullHTML.includes('../escape.txt') && !fullHTML.includes('/etc/passwd') && !fullHTML.includes('evil.example'), 'file-picker filters unsafe paths');

// Chart caps: >2 series or >200 points refused.
assert.equal(A2UI.validateView({
  components: [{ type: 'chart', kind: 'line', series: [{ points: [1] }, { points: [2] }, { points: [3] }] }]
}).ok, false, 'chart >2 series must be refused');
assert.equal(A2UI.validateView({
  components: [{ type: 'chart', kind: 'line', series: [{ points: Array.from({ length: 201 }, (_, i) => i) }] }]
}).ok, false, 'chart >200 points must be refused');

// Component count cap (>200) and payload size cap (>64KB).
const tooMany = { components: Array.from({ length: 201 }, () => ({ type: 'text', text: 'x' })) };
assert.equal(A2UI.validateView(tooMany).ok, false, '>200 components must be refused');
const tooBig = { components: [{ type: 'text', text: 'a'.repeat(70000) }] };
assert.equal(A2UI.validateView(tooBig).ok, false, '>64KB payload must be refused');

// Read-only static mode disables interactive actions with "Answer in the app".
const staticHTML = A2UI.renderViewHTML({
  components: [
    { type: 'choice', id: 'c1', question: 'Approve?', options: [{ id: 'ok', label: 'OK' }] },
    { type: 'action-button', id: 'b1', action: 'run', label: 'Run' },
  ]
}, { readOnly: true });
assert(staticHTML.includes('Answer in the app'));
assert(staticHTML.includes(' disabled'));

// 7. App Mode breadcrumb bar HTML & interactive mounting (back button / Esc never stops episode; proposals collect inputs).
const stripHTML = A2UI.renderWorldStripHTML({
  appName: 'docparse-convert',
  appTitle: 'DocParse Convert',
  appVersion: 'v1',
  episodeId: 'ep-42',
  actor: 'claude',
  liveState: 'working',
  needsYouCount: 2,
});
assert(stripHTML.includes('data-world-strip="true"'));
assert(stripHTML.includes('← Apps'));
assert(stripHTML.includes('a2ui-strip-back'));
assert(stripHTML.includes('a2ui-strip-crumb'));
assert(stripHTML.includes('>Apps<'));
assert(stripHTML.includes('DocParse Convert'));
assert(stripHTML.includes('v1'));
assert(stripHTML.includes('data-world-strip-live-state="working"'));
assert(stripHTML.includes('data-world-strip-needs-you="true"'));
assert(stripHTML.includes('data-world-strip-quit="true"'));
assert(!stripHTML.includes('a2ui-strip-brand'), 'breadcrumb bar should not duplicate the World brand pill');
assert(!stripHTML.includes('>Quit '), 'breadcrumb bar should use ← Apps instead of a standalone Quit button');

// Published app workspace strip shows ← Apps + Apps / <App Title> + Published · vN (and Running · N when live) — never preview.
const pubStripHTML = A2UI.renderWorldStripHTML({
  appName: 'docparse-convert',
  appTitle: 'DocParse Convert',
  appVersion: 'v2',
  actor: 'claude',
  liveState: 'published',
  stateLabel: 'Published · v2',
  runningCount: 2,
  needsYouCount: 0,
});
assert(pubStripHTML.includes('← Apps'));
assert(pubStripHTML.includes('>Apps<') && pubStripHTML.includes('DocParse Convert'));
assert(pubStripHTML.includes('data-world-strip-live-state="published"'));
assert(pubStripHTML.includes('>Published · v2<'));
assert(pubStripHTML.includes('data-world-strip-running="2"'));
assert(pubStripHTML.includes('Running · 2'));
assert(!pubStripHTML.toLowerCase().includes('preview'));

// Lightweight mock DOM for mountAppMode / mountView interaction checks.
function makeEl(tag, doc) {
  const attrs = new Map();
  const listeners = new Map();
  const el = {
    tagName: tag.toUpperCase(),
    className: '',
    innerHTML: '',
    children: [],
    ownerDocument: doc,
    setAttribute(k, v) { attrs.set(k, String(v)); },
    getAttribute(k) { return attrs.has(k) ? attrs.get(k) : null; },
    hasAttribute(k) { return attrs.has(k); },
    appendChild(child) { this.children.push(child); return child; },
    remove() { this.removed = true; },
    addEventListener(type, fn) {
      if (!listeners.has(type)) listeners.set(type, new Set());
      listeners.get(type).add(fn);
    },
    removeEventListener(type, fn) { listeners.get(type)?.delete(fn); },
    dispatch(type, event) {
      for (const fn of listeners.get(type) || []) fn(event);
    },
  };
  return el;
}

const mockDoc = {
  listeners: new Map(),
  createElement(tag) { return makeEl(tag, mockDoc); },
  addEventListener(type, fn) {
    if (!this.listeners.has(type)) this.listeners.set(type, new Set());
    this.listeners.get(type).add(fn);
  },
  removeEventListener(type, fn) { this.listeners.get(type)?.delete(fn); },
  dispatch(type, event) {
    for (const fn of this.listeners.get(type) || []) fn(event);
  },
};

const root = makeEl('div', mockDoc);
const proposals = [];
const quits = [];
const needsClicks = [];

const ctrl = A2UI.mountAppMode(root, {
  strip: { appName: 'docparse-convert', appVersion: 'v1', episodeId: 'ep-42', liveState: 'working', needsYouCount: 1 },
  view: fullCatalogView,
  hostContext,
  onProposal: p => proposals.push(p),
  onQuit: q => quits.push(q),
  onNeedsYou: n => needsClicks.push(n),
});

// Verify World strip is sibling above viewport.
const shell = root.children[0];
assert.equal(shell.className, 'a2ui-appmode-shell');
assert.equal(shell.children[0].className, 'a2ui-world-strip-host');
assert.equal(shell.children[1].className, 'a2ui-appmode-viewport');

const stripHost = shell.children[0];
const viewport = shell.children[1];

// Simulate updating an input and clicking action-button -> emits structured proposal with inputs.
const inputTarget = makeEl('input', mockDoc);
inputTarget.setAttribute('data-a2ui-input', 'glob');
inputTarget.setAttribute('data-a2ui-input-kind', 'text');
inputTarget.value = 'reports/*.docx';
viewport.dispatch('input', { target: inputTarget });

const btnTarget = makeEl('button', mockDoc);
btnTarget.setAttribute('data-a2ui-action', 'convert');
btnTarget.setAttribute('data-a2ui-component-id', 'btn-run');
btnTarget.setAttribute('data-a2ui-params', '{"format":"md"}');
btnTarget.closest = () => btnTarget;
viewport.dispatch('click', { target: btnTarget });

assert.equal(proposals.length, 1);
assert.equal(proposals[0].kind, 'proposal');
assert.equal(proposals[0].action, 'convert');
assert.equal(proposals[0].episodeId, 'ep-42');
assert.deepEqual(proposals[0].params, { format: 'md' });
assert.equal(proposals[0].inputs.glob, 'reports/*.docx');
assert.equal(proposals[0].inputs.limit, 10);
assert.equal(proposals[0].inputs.strict, true);
assert.equal(proposals[0].inputs.source, 'docs/spec.md');

// Simulate clicking a choice option -> emits decision packet.
const choiceTarget = makeEl('button', mockDoc);
choiceTarget.setAttribute('data-a2ui-choice-id', 'c1');
choiceTarget.setAttribute('data-a2ui-option-id', 'yes');
choiceTarget.setAttribute('data-a2ui-component-id', 'c1');
choiceTarget.closest = () => choiceTarget;
viewport.dispatch('click', { target: choiceTarget });

assert.equal(proposals.length, 2);
assert.equal(proposals[1].kind, 'decision');
assert.equal(proposals[1].choiceId, 'c1');
assert.equal(proposals[1].optionId, 'yes');

// Simulate clicking Needs-you on strip.
const needsTarget = makeEl('button', mockDoc);
needsTarget.setAttribute('data-world-strip-needs-you', 'true');
needsTarget.closest = () => needsTarget;
stripHost.dispatch('click', { target: needsTarget });
assert.equal(needsClicks.length, 1);
assert.equal(needsClicks[0].count, 1);

// Simulate Quit button and Escape key -> returns to episode card with stopEpisode: false.
const quitTarget = makeEl('button', mockDoc);
quitTarget.setAttribute('data-world-strip-quit', 'true');
quitTarget.closest = () => quitTarget;
stripHost.dispatch('click', { target: quitTarget });
mockDoc.dispatch('keydown', { key: 'Escape', preventDefault() {} });

assert.equal(quits.length, 2);
assert.deepEqual(quits[0], { episodeId: 'ep-42', appName: 'docparse-convert', stopEpisode: false });
assert.deepEqual(quits[1], { episodeId: 'ep-42', appName: 'docparse-convert', stopEpisode: false });

ctrl.destroy();

// 8. buildAppPreviewView produces valid, CLAIMED, non-spoofed closed-catalog views for all example apps + generic fallback.
const fs = require('node:fs');
const path = require('node:path');
const {frontHTML, createOverviewViews} = require(path.join(path.dirname(process.argv[1]), 'app.js'));
const episodeNode = {kind: 'step', episode: 'ep/1', summary: 'Fixed <layout>', landedFileCount: 2};
const overview = frontHTML({front: episodeNode}, {});
assert.match(overview, /id="node-panel-overview"[^>]*><section[^>]*data-overview-views="ep\/1"/);
assert(overview.includes('Episode brief</strong> · Fixed &lt;layout&gt; · 2 changed files'));
assert(!frontHTML({front: {kind: 'step'}}, {}).includes('data-overview-views'));
assert(frontHTML({front: {kind: 'open', episode: 'live', open: {sessionLive: true}}}, {}).includes('No views yet'));

async function testOverviewViews() {
  const requests = [];
  const views = createOverviewViews((url, signal) => new Promise(resolve => requests.push({url, signal, resolve})), A2UI);
  const cards = [];
  const grid = {
    classList: {add() {}, remove() {}},
    ownerDocument: {createElement: () => ({})},
    replaceChildren() { cards.length = 0; },
    append(card) { cards.push(card); },
  };
  const empty = {};
  const host = {dataset: {overviewViews: 'ep/1'}, querySelector: key => key === '[data-views-grid]' ? grid : empty};
  const front = {querySelector: () => host};
  const response = list => ({ok: true, body: {schema: 'world/surface-episode-views/v1', episode: 'ep/1', views: list}});
  await views.show(front, episodeNode, 'files');
  assert.equal(requests.length, 0);
  const pending = views.show(front, episodeNode, 'overview');
  assert.equal(requests[0].url, '/surface/episode-views.json?episode=ep%2F1');
  requests[0].resolve(response([{view: fullCatalogView}, {view: fullCatalogView}]));
  await pending;
  assert.equal(cards.length, 1);
  assert(cards[0].innerHTML.includes('Convert documents'));
  assert.equal(empty.hidden, true);
  await views.show(front, episodeNode, 'overview', true);
  assert.equal(requests.length, 1);
  const stale = views.show(front, episodeNode, 'overview');
  views.clear();
  assert(requests[1].signal.aborted);
  requests[1].resolve(response([]));
  await stale;
  assert.equal(cards.length, 1);
  const fresh = views.show(front, episodeNode, 'overview');
  requests[2].resolve(response([]));
  await fresh;
  assert.equal(empty.hidden, false);
  assert.equal(cards.length, 0);
  views.clear();
  const failed = views.show(front, episodeNode, 'overview');
  requests[3].resolve({ok: false});
  await failed;
  assert.equal(grid.textContent, 'Episode views unavailable');
  assert.equal(empty.hidden, true);
}
testOverviewViews().catch(err => { console.error(err); process.exitCode = 1; });

const appsDir = process.argv[2];
const exampleFiles = ['docparse-convert.json', 'repo-health-audit.json', 'docs-brief.json', 'pr-review-packet.json'];
const previewApps = exampleFiles.map(file => {
  const m = JSON.parse(fs.readFileSync(path.join(appsDir, file), 'utf8'));
  return {
    name: m.name,
    title: m.title,
    summary: m.summary,
    version: 1,
    agent: m.preset.agent,
    mode: m.preset.launch.mode,
    grants: m.preset.grants.map(g => g.effect),
    grantDetails: m.preset.grants,
    checks: (m.preset.checks || []).map(c => c.name),
    outputs: (m.outputs || []).map(o => o.glob),
    views: m.views || [],
    launchable: false,
  };
});
previewApps.push({
  name: 'custom-lint-app',
  title: 'Custom lint helper',
  summary: 'Generic manifest-driven app preview test.',
  version: 2,
  agent: 'claude',
  mode: 'headless',
  grants: ['Workspace.Read'],
  grantDetails: [{ effect: 'Workspace.Read', scope: 'worktree', budget: 100 }],
  checks: ['lint-check'],
  outputs: ['reports/lint.md'],
  launchable: true,
});

for (const appEntry of previewApps) {
  const spec = A2UI.buildAppPreviewView(appEntry, { worktreeFiles: ['README.md', '../escape.txt'] });
  const v = A2UI.validateView(spec.view, { mode: 'app', hostContext: spec.hostContext });
  assert.equal(v.ok, true, appEntry.name + ' preview view must validate cleanly: ' + JSON.stringify(v.problems));
  const html = A2UI.renderViewHTML(spec.view, { mode: 'app', hostContext: spec.hostContext });
  assert(!html.includes('data-a2ui-refused="true"'), appEntry.name + ' must render with zero refusals');
  assert(html.includes('data-a2ui-badge="claimed"'), appEntry.name + ' preview data must carry CLAIMED badge');
  assert(html.includes('UNVERIFIED'), appEntry.name + ' preview grade-badge must show UNVERIFIED');
  assert(!html.includes('data-a2ui-grade='), appEntry.name + ' preview must never spoof a verified grade');
  assert(!html.includes('../escape.txt'), appEntry.name + ' file-picker must filter unsafe worktree paths');
  assert(html.includes('Sample preview of '), appEntry.name + ' must include calm preview banner');
  assert(html.includes('Row 274 M2'), appEntry.name + ' banner must mention Row 274 M2');
  assert(html.includes('a2ui-workspace'), appEntry.name + ' must use 2-column workspace layout');
  assert(html.includes('data-a2ui-action=') || html.includes('data-a2ui-choice-id='), appEntry.name + ' must include interactive proposal or decision control');
  assert(html.includes('data-a2ui-output-ref='), appEntry.name + ' must include clickable output-link');
  assert.equal(spec.strip.appName, appEntry.name);
  assert.equal(spec.strip.liveState, 'preview');
  const previewStripHTML = A2UI.renderWorldStripHTML(spec.strip);
  assert(previewStripHTML.includes('data-world-strip-live-state="preview"'), appEntry.name + ' strip must show preview state');
  assert(previewStripHTML.includes('Esc'), appEntry.name + ' strip Quit button must hint Esc');

  if (appEntry.name === 'docparse-convert') {
    assert(html.includes('1. Pick documents to convert'));
    assert(html.includes('2. Converted Markdown &amp; verification'));
    assert(html.includes('Convert selected files'));
    assert(html.includes('a2ui-btn-primary'));
    assert(html.includes('data-a2ui-type="file-picker"'));
    assert(!html.includes('data-a2ui-type="chart"'), 'docparse-convert should have no unrelated chart clutter');
    assert(!html.includes('data-a2ui-type="timeline"'), 'docparse-convert should have no unrelated timeline clutter');
  } else if (appEntry.name === 'repo-health-audit') {
    assert(html.includes('1. Audit scope'));
    assert(html.includes('2. Findings &amp; report'));
    assert(html.includes('Run health audit'));
    assert(html.includes('a2ui-btn-primary'));
    assert(html.includes('out/health-report.md'));
  } else if (appEntry.name === 'docs-brief') {
    assert(html.includes('1. Brief inputs'));
    assert(html.includes('2. Output brief &amp; checks'));
    assert(html.includes('Draft brief'));
    assert(html.includes('data-a2ui-choice-id="audience"'));
    assert(html.includes('out/brief.md'));
  } else if (appEntry.name === 'pr-review-packet') {
    assert(html.includes('1. Review checklist'));
    assert(html.includes('2. Review decision'));
    assert(html.includes('data-a2ui-choice-id="review-decision"'));
    assert(html.includes('Approve PR'));
    assert(html.includes('Request changes'));
    assert(html.includes('out/review.md'));
  } else {
    assert(html.includes('1. Run inputs'));
    assert(html.includes('2. Output &amp; checks'));
    assert(html.includes('a2ui-btn-primary'));
  }
}
`
