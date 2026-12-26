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

// runNodeHarness runs harness under node beside files. It skips only when no node exists; with
// WORLD_EXEC_NODE set, a harness that cannot run fails.
func runNodeHarness(t *testing.T, harness string, files map[string][]byte) {
	t.Helper()
	node := os.Getenv("WORLD_EXEC_NODE")
	if node == "" {
		var err error
		if node, err = exec.LookPath("node"); err != nil {
			t.Skip("node unavailable locally")
		}
	}
	dir := t.TempDir()
	files["harness.js"] = []byte(harness)
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, filepath.Join(dir, "harness.js"))
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "HARNESS PASS") {
		t.Fatalf("node harness: %v\n%s", err, out)
	}
}

func TestSetupWizardMarkup(t *testing.T) {
	if bytes.Contains(AppShell, []byte(`id="setup-btn"`)) {
		t.Error("Setup must live behind Settings (#look-btn), not as permanent top-bar chrome")
	}
	for _, want := range []string{
		`id="look-btn" aria-label="Settings"`,
		`<aside id="setup-banner" class="setup-banner" aria-label="Setup reminder" hidden></aside>`,
		`<section id="setup-space" aria-label="Setup" hidden inert></section>`,
		// The camera-angle links are as they were.
		`<a href="/surface" id="timeline-angle" aria-current="page">Timeline</a>`,
		`<a href="/surface#heads" id="head-angle">Heads</a>`,
		`id="apps-angle">Apps`,
		`<a href="/surface/repos" id="repos-angle">Repos</a>`,
	} {
		if !bytes.Contains(AppShell, []byte(want)) {
			t.Errorf("the shell lacks %s", want)
		}
	}
	if !bytes.Contains(AppScript, []byte(`class="look-setup" href="/surface#setup"`)) {
		t.Error("Settings popover must link to /surface#setup")
	}
	for _, want := range []string{"#setup-space[hidden]", ".setup-banner[hidden]", `#stage[data-view="setup"] #L0`} {
		if !bytes.Contains(AppStyle, []byte(want)) {
			t.Errorf("AppStyle lacks %s", want)
		}
	}
	wizard, app := bytes.Index(AppScript, setupWizardScript), bytes.Index(AppScript, timelineScript)
	if wizard < 0 || wizard > app {
		t.Error("setup-wizard.js must come before app.js, which reads the start view while it boots")
	}
	if regexp.MustCompile(`innerHTML|outerHTML|insertAdjacentHTML`).Match(setupWizardScript) {
		t.Error("setup-wizard.js must build its page from text, never markup")
	}
	for _, want := range []string{
		"ailang-worldd service runner init && ailang-worldd service runner install --config ~/.ailang-world/runner.json",
		"--format webauthn --origin ${target}",
		"/surface/setup-status.json",
		"world.defaultStartView",
		"world.setupDismissed",
	} {
		if !bytes.Contains(setupWizardScript, []byte(want)) {
			t.Errorf("setup-wizard.js lacks %s", want)
		}
	}
}

func TestSetupWizardNode(t *testing.T) {
	runNodeHarness(t, setupWizardHarness, map[string][]byte{"setup-wizard.js": setupWizardScript})
}

const setupWizardHarness = `
'use strict';
const assert = require('node:assert/strict');
require('./setup-wizard.js');
const w = globalThis.WorldSetupWizard;

const memory = (init = {}) => { const m = new Map(Object.entries(init)); return { getItem: k => m.has(k) ? m.get(k) : null, setItem: (k, v) => { m.set(k, String(v)); } }; };
const broken = { getItem() { throw new Error('denied'); }, setItem() { throw new Error('denied'); } };

// The start view: timeline unless this browser chose a known one.
assert.equal(w.readStartView(memory()), 'timeline');
assert.equal(w.readStartView(null), 'timeline');
assert.equal(w.readStartView(broken), 'timeline');
assert.equal(w.readStartView(memory({'world.defaultStartView': 'javascript:1'})), 'timeline');
{ const s = memory();
  assert.equal(w.chosenStartView(s), '');
  assert.equal(w.writeStartView(s, 'nowhere'), false);
  assert.equal(w.writeStartView(broken, 'apps'), false);
  for (const v of ['timeline', 'heads', 'apps', 'assistant', 'repos']) { assert.equal(w.writeStartView(s, v), true); assert.equal(w.readStartView(s), v); } }

// Only a bare /surface moves.
const at = (path, rest = {}) => { const u = new URL('http://localhost:7644' + path); return { location: { origin: u.origin, pathname: u.pathname, search: u.search, hash: u.hash }, ...rest }; };
assert.equal(w.startURL(at('/surface')), '');
assert.equal(w.startURL(at('/surface', {view: 'timeline'})), '');
assert.equal(w.startURL(at('/surface', {view: 'heads'})), '/surface#heads');
assert.equal(w.startURL(at('/surface', {view: 'apps'})), '/surface#apps');
assert.equal(w.startURL(at('/surface', {view: 'assistant'})), '/surface#assistant');
assert.equal(w.startURL(at('/surface', {view: 'repos'})), '/surface/repos');
for (const p of ['/surface#heads', '/surface#setup', '/surface?brane=x', '/surface/repos']) assert.equal(w.startURL(at(p, {view: 'apps'})), '', p);
// The repos page's own Timeline link still reaches the timeline, and Back does not bounce.
assert.equal(w.startURL(at('/surface', {view: 'repos', referrer: 'http://localhost:7644/surface/repos?preset=a'})), '');
assert.equal(w.startURL(at('/surface', {view: 'apps', referrer: 'http://elsewhere.example/surface/repos'})), '/surface#apps');
assert.equal(w.startURL(at('/surface', {view: 'apps', navigation: 'back_forward'})), '');
assert.equal(w.startURL(at('/surface', {view: 'apps', navigation: 'reload'})), '/surface#apps');

assert.equal(w.switchOriginURL('127.0.0.1:7644'), 'http://localhost:7644/surface#setup');
assert.equal(w.switchOriginURL('[::1]:7644'), 'http://localhost:7644/surface#setup');
assert.equal(w.switchOriginURL('localhost:7644'), '');
assert.equal(w.switchOriginURL('world.example'), '');

const status = (over = {}) => ({
  schema: 'world/surface-setup-status/v1',
  daemon: { version: '0.1.0', build: 'abcdef0123456789' },
  origin: { host: 'localhost:7644', origin: 'http://localhost:7644', passkeyOriginReady: true },
  store: { hasHead: true, hasTransitions: true, interpreterVersion: 'AILANG v0.41.0\nCommit: x', toolVersion: '' },
  passkey: { enrolledCount: 1, matchingOriginCount: 1, approvers: [{ name: 'laptop', format: 'webauthn', origin: 'http://localhost:7644', active: true }] },
  runner: { installed: true, startReady: true, finishReady: true, status: 'ready' },
  repos: { profileCount: 1, presetCount: 2, activeAllowanceCount: 1, staleAllowanceCount: 0 },
  apps: { installedCount: 1, installedNames: ['docparse'] },
  unavailable: [], ...over });
const none = { enrolledCount: 0, matchingOriginCount: 0, approvers: [] };
const byID = (s, chosen = '') => Object.fromEntries(w.setupSteps(s, chosen).map(x => [x.id, x]));

{ const steps = w.setupSteps(status(), 'apps');
  assert.deepEqual(steps.map(s => s.id), ['core', 'passkey', 'runner', 'repos', 'start']);
  assert(steps.every(s => s.badge === 'ready'), JSON.stringify(steps.map(s => [s.id, s.badge])));
  assert(steps[0].lines.includes('Interpreter pinned: AILANG v0.41.0')); }
assert.equal(byID(status()).start.badge, 'optional');
assert.deepEqual(w.setupSteps(null, '').map(s => s.id), ['start']);

// 127.0.0.1: the switch link, and the command for the localhost origin.
{ const p = byID(status({ origin: { host: '127.0.0.1:7644', origin: 'http://127.0.0.1:7644', passkeyOriginReady: false }, passkey: none })).passkey;
  assert.equal(p.badge, 'action');
  assert.equal(p.links[0].href, 'http://localhost:7644/surface#setup');
  assert.equal(p.commands[0].text, 'ailang-worldd approver enroll --name laptop --format webauthn --origin http://localhost:7644'); }
// A passkey already enrolled for localhost needs the switch, not another enrolment.
assert.equal(byID(status({ origin: { host: '127.0.0.1:7644', origin: 'http://127.0.0.1:7644', passkeyOriginReady: false },
  passkey: { ...status().passkey, matchingOriginCount: 0 } })).passkey.commands.length, 0);
// Approver names are never reused, so the suggestion avoids a revoked one too.
{ const p = byID(status({ passkey: { ...none, approvers: [{ name: 'laptop', format: 'webauthn', origin: 'http://localhost:7644', active: false }] } })).passkey;
  assert(p.commands[0].text.includes('--name laptop-2 ')); }

const runnerCommand = 'ailang-worldd service runner init && ailang-worldd service runner install --config ~/.ailang-world/runner.json';
for (const [runner, badge] of [[{ installed: false, startReady: false, finishReady: false, status: 'not-installed' }, 'optional'],
  [{ installed: true, startReady: true, finishReady: false, status: 'start-only' }, 'action'],
  [{ installed: true, startReady: false, finishReady: false, status: 'unavailable' }, 'action']]) {
  const r = byID(status({ runner })).runner;
  assert.equal(r.badge, badge, runner.status);
  assert(r.commands.some(c => c.text === runnerCommand));
}
assert.equal(byID(status({ repos: { profileCount: 1, presetCount: 0, activeAllowanceCount: 0, staleAllowanceCount: 0 } })).repos.badge, 'action');

assert.equal(w.needsSetup(status()), false);
assert.equal(w.needsSetup(status({ passkey: none })), true);
assert.equal(w.needsSetup(status({ passkey: none, unavailable: ['credentials'] })), false, 'an unread store is not an empty one');
assert.equal(w.needsSetup(status({ repos: { profileCount: 0, presetCount: 0, activeAllowanceCount: 0, staleAllowanceCount: 0 } })), true);
assert.equal(w.needsSetup({}), false);

// ---------- The page, on a small DOM ----------
class Node {
  constructor(tag) { this.tag = tag; this.kids = []; this.attrs = {}; this.on = {}; this.text = ''; this.className = ''; this.hidden = false; }
  set textContent(v) { this.text = String(v); this.kids = []; }
  get textContent() { return this.text + this.kids.map(k => k.textContent).join(' '); }
  append(...k) { this.kids.push(...k); }
  replaceChildren(...k) { this.text = ''; this.kids = k; }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  addEventListener(k, f) { (this.on[k] ||= []).push(f); }
  async fire(k) { for (const f of this.on[k] || []) await f({}); }
  all(p) { return this.kids.flatMap(k => [...(p(k) ? [k] : []), ...k.all(p)]); }
  match(s) {
    if (s.startsWith('.')) return n => n.className.split(' ').includes(s.slice(1));
    const a = /^\[([\w-]+)="([^"]+)"\]$/.exec(s);
    return a ? n => n.attrs[a[1]] === a[2] : n => n.tag === s;
  }
  querySelectorAll(s) { return s.split(' ').reduce((from, part) => from.flatMap(n => n.all(this.match(part))), [this]); }
  querySelector(s) { return this.querySelectorAll(s)[0] || null; }
}
function page(answer, storage = memory()) {
  const banner = new Node('aside'); banner.hidden = true;
  const calls = [], events = [], copied = [], listeners = {};
  const doc = { createElement: t => new Node(t), getElementById: id => id === 'setup-banner' ? banner : null };
  const win = { localStorage: storage, setTimeout() {}, Event: class { constructor(type) { this.type = type; } },
    navigator: { clipboard: { writeText: async t => { copied.push(t); } } },
    addEventListener: (k, f) => { listeners[k] = f; }, dispatchEvent: e => events.push(e.type),
    fetch: async (url, opts) => { calls.push({ url, opts }); const a = answer(); if (a instanceof Error) throw a; return { ok: a.code === 200, status: a.code, text: async () => JSON.stringify(a.body) }; } };
  return { wizard: w.createSetupWizard(doc, win), space: new Node('section'), banner, calls, events, copied, listeners, storage };
}
const settle = () => new Promise(r => setImmediate(r));

(async () => {
  let body = status({ passkey: none });
  const p = page(() => ({ code: 200, body }));
  p.wizard.open(p.space);
  assert(p.space.textContent.includes('Checking this World'));
  await settle();
  assert.deepEqual(p.calls[0], { url: '/surface/setup-status.json', opts: { credentials: 'omit', cache: 'no-store' } });
  assert.equal(p.space.querySelectorAll('.setup-step').length, 5);
  assert(p.space.textContent.includes('1 step needs action'), p.space.textContent);
  await p.space.querySelector('[data-setup-step="passkey"]').querySelector('.setup-copy').fire('click');
  assert.deepEqual(p.copied, ['ailang-worldd approver enroll --name laptop --format webauthn --origin http://localhost:7644']);

  // Choosing a start view saves it and keeps the same inputs.
  const inputs = p.space.querySelectorAll('input');
  assert.deepEqual(inputs.map(i => i.value), ['timeline', 'heads', 'apps', 'assistant', 'repos']);
  assert.equal(inputs[0].checked, true);
  inputs[2].checked = true;
  await inputs[2].fire('change');
  assert.equal(p.storage.getItem('world.defaultStartView'), 'apps');
  assert.equal(p.space.querySelectorAll('input')[2], inputs[2]);
  assert.equal(inputs[0].checked, false);
  assert.equal(p.space.querySelector('[data-setup-step="start"]').attrs['data-badge'], 'ready');

  // Returning to the window re-checks; an unchanged answer leaves the page alone.
  const before = p.space.kids[0];
  p.listeners.focus(); await settle();
  assert.equal(p.space.kids[0], before);
  body = status();
  p.listeners.focus(); await settle();
  assert.notEqual(p.space.kids[0], before);
  assert(p.space.textContent.includes('Nothing needs action.'));

  const down = page(() => ({ code: 500, body: { reason: 'store down' } }));
  down.wizard.open(down.space); await settle();
  assert(down.space.textContent.includes('could not be read: store down'));
  assert.equal(down.space.querySelectorAll('.setup-step').length, 1, 'the start screen can still be chosen');

  // The banner: only for unfinished setup, once dismissed never again.
  const b = page(() => ({ code: 200, body: status({ passkey: none }) }));
  await b.wizard.offerBanner();
  assert.equal(b.banner.hidden, false);
  assert.equal(b.banner.querySelector('a').href, '/surface#setup');
  assert(b.banner.textContent.includes('Finish World Setup →'));
  await b.banner.querySelector('button').fire('click');
  assert.equal(b.banner.hidden, true);
  assert.equal(b.storage.getItem('world.setupDismissed'), '1');
  assert.deepEqual(b.events, ['resize', 'resize']);
  await b.wizard.offerBanner();
  assert.equal(b.banner.hidden, true);
  assert.equal(b.calls.length, 1, 'a dismissed banner asks nothing');
  for (const answer of [() => ({ code: 200, body: status() }), () => ({ code: 404, body: {} }), () => new Error('offline')]) {
    const quiet = page(answer);
    await quiet.wizard.offerBanner();
    assert.equal(quiet.banner.hidden, true);
  }
  console.log('SETUP HARNESS PASS');
})().catch(e => { console.error(e); process.exit(1); });
`

func TestAssistantStreamNode(t *testing.T) {
	runNodeHarness(t, assistantStreamHarness, map[string][]byte{"assistant-workbench.js": assistantWorkbenchScript})
}

const assistantStreamHarness = `
'use strict';
const assert = require('node:assert/strict');
require('./assistant-workbench.js');
const api = globalThis.WorldAssistantWorkbench;

{ const got = [], push = api.createSSEParser((name, data) => got.push([name, data]));
  const wire = 'event: status\ndata: {"a":1}\n\n: keep-alive\n\nevent: delta\ndata: {"text":"x\\n\\ny"}\n\n';
  for (const ch of wire) push(ch);
  assert.deepEqual(got, [['status', '{"a":1}'], ['delta', '{"text":"x\\n\\ny"}']]);
  push('event: done\ndata: {'); assert.equal(got.length, 2); push('}\n\n'); assert.deepEqual(got[2], ['done', '{}']); }

const fence = String.fromCharCode(96).repeat(3);
assert.equal(api.visibleStreamText('Hi\n' + fence + 'world-a2ui\n{"title":1'), 'Hi\n');
assert.equal(api.visibleStreamText('Hi\n' + fence + 'worl'), 'Hi\n');
assert.equal(api.visibleStreamText('A ' + fence + 'world-a2ui\n{}\n' + fence + ' B'), 'A  B');
assert.equal(api.visibleStreamText(fence + 'js\ncode\n' + fence), fence + 'js\ncode\n' + fence);

class FakeNode {
  constructor(tag) { this.tagName = String(tag).toUpperCase(); this.id = ''; this.className = ''; this.children = []; this.parentNode = null; this.hidden = false; this.disabled = false; this.value = ''; this.style = {}; this.dataset = {}; this.attrs = {}; this.listeners = {}; this._text = '';
    const set = new Set(); this.classList = { add: (...c) => c.forEach(x => set.add(x)), remove: (...c) => c.forEach(x => set.delete(x)), contains: c => set.has(c), toggle: (c, on) => { const next = on === undefined ? !set.has(c) : Boolean(on); if (next) set.add(c); else set.delete(c); return next; } }; }
  get textContent() { return this.children.length ? this.children.map(c => c.textContent).join('') : this._text; }
  set textContent(v) { this._text = String(v); this.children = []; }
  get firstChild() { return this.children[0] || null; }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  getAttribute(k) { return this.attrs[k]; }
  removeAttribute(k) { delete this.attrs[k]; }
  focus() {}
  addEventListener(k, f) { (this.listeners[k] ||= []).push(f); }
  appendChild(c) { c.parentNode?.removeChild(c); c.parentNode = this; this.children.push(c); return c; }
  insertBefore(c, ref) { c.parentNode?.removeChild(c); c.parentNode = this; const i = ref ? this.children.indexOf(ref) : -1; if (i < 0) this.children.push(c); else this.children.splice(i, 0, c); return c; }
  removeChild(c) { const i = this.children.indexOf(c); if (i >= 0) { this.children.splice(i, 1); c.parentNode = null; } }
  remove() { this.parentNode?.removeChild(this); }
  append(...n) { n.forEach(x => this.appendChild(x)); }
  findAll(p, out = []) { for (const c of this.children) { if (p(c)) out.push(c); c.findAll(p, out); } return out; }
  querySelector(s) { return s.startsWith('#') ? this.findAll(c => c.id === s.slice(1))[0] || null : s.startsWith('.') ? this.findAll(c => String(c.className).split(/\s+/).includes(s.slice(1)))[0] || null : null; }
  querySelectorAll() { return []; }
}
const STREAM = '/surface/apps/assistant/stream', RUN = '/surface/apps/assistant/run';
const reply = md => ({ schema: 'world/surface-assistant-reply/v1', reply_markdown: md, engine_used: 'claude', actions: [], run: { id: 'run-1' } });
const event = (name, data) => 'event: ' + name + '\ndata: ' + JSON.stringify(data) + '\n\n';

function mount(answers, { streaming = true } = {}) {
  const body = new FakeNode('body'), store = new Map(), posts = [];
  const doc = { title: 'World', body, createElement: t => new FakeNode(t), createTextNode: t => { const n = new FakeNode('#text'); n.textContent = t; return n; },
    getElementById: id => body.querySelector('#' + id), querySelector: s => body.querySelector(s), querySelectorAll: () => [], addEventListener() {}, removeEventListener() {} };
  const storage = { getItem: k => store.has(k) ? store.get(k) : null, setItem: (k, v) => store.set(k, String(v)), removeItem: k => store.delete(k) };
  const win = { innerWidth: 1200, innerHeight: 800, location: { href: 'http://localhost:7644/surface/repos', pathname: '/surface/repos', search: '', hash: '' },
    localStorage: storage, sessionStorage: storage, setTimeout: () => 1, clearTimeout() {}, addEventListener() {},
    ...(streaming ? { ReadableStream, TextDecoder } : {}),
    fetch: async (url, opts) => { if (opts?.method !== 'POST') return { ok: false, status: 404, json: async () => ({}) }; posts.push({ url, opts }); return answers[url](opts); } };
  return { inst: api.initAssistantWorkbench(doc, win), posts };
}
const sse = chunks => new Response(new ReadableStream({ async start(c) { for (const x of chunks) { await (typeof x === 'function' ? x() : c.enqueue(x)); } c.close(); } }), { headers: { 'Content-Type': 'text/event-stream' } });
const bytes = s => new TextEncoder().encode(s);
const last = inst => inst.state.turns[inst.state.turns.length - 1];

(async () => {
  // Status, then partial Markdown, then the finished reply.
  let release; const gate = new Promise(r => { release = r; });
  const wire = bytes(event('status', { stage: 'snapshot', message: 'Inspecting live World state…' }) + event('delta', { text: 'stale' })
    + event('status', { stage: 'engine', engine: 'claude', message: 'Asking Claude…' }) + event('delta', { text: '**World** é' }));
  const split = wire.length - 5; // inside the two-byte é
  const a = mount({ [STREAM]: () => sse([wire.slice(0, split), wire.slice(split), () => gate, bytes(event('done', reply('**World** is fine')))]) });
  const sent = a.inst.sendPrompt('status?');
  for (let i = 0; i < 20; i++) await new Promise(r => setImmediate(r));
  assert.equal(a.inst.drawer.querySelector('.asw-thinking-text').textContent, 'Asking Claude…');
  const partial = a.inst.drawer.querySelector('.asw-stream-body');
  assert.equal(partial.hidden, false);
  assert.equal(partial.textContent, 'World é', 'Markdown is rendered and the earlier engine text is gone');
  release(); await sent;
  assert.deepEqual(a.posts.map(p => p.url), [STREAM]);
  assert.equal(a.posts[0].opts.credentials, 'omit');
  assert.equal(a.posts[0].opts.cache, 'no-store');
  assert.equal(last(a.inst).content, '**World** is fine');
  assert.equal(a.inst.drawer.querySelector('.is-thinking'), null);

  const runOK = () => ({ ok: true, status: 200, json: async () => reply('from run') });
  // An older daemon, an unexpected answer, an empty stream and an old browser all use /run.
  for (const [name, stream] of [['404', () => new Response('{}', { status: 404 })], ['405', () => new Response('', { status: 405 })],
    ['not a stream', () => new Response('{}', { headers: { 'Content-Type': 'application/json' } })], ['no events', () => sse([])]]) {
    const f = mount({ [STREAM]: stream, [RUN]: runOK });
    await f.inst.sendPrompt('status?');
    assert.deepEqual(f.posts.map(p => p.url), [STREAM, RUN], name);
    assert.equal(last(f.inst).content, 'from run', name);
  }
  const old = mount({ [RUN]: runOK }, { streaming: false });
  await old.inst.sendPrompt('status?');
  assert.deepEqual(old.posts.map(p => p.url), [RUN]);

  // A refusal, a failed run and a broken stream are reported, and never run the request twice.
  for (const [name, stream, want] of [
    ['refused', () => new Response(JSON.stringify({ reason: 'prompt is empty' }), { status: 400 }), 'prompt is empty'],
    ['error event', () => sse([bytes(event('status', { stage: 'snapshot', message: 'x' }) + event('error', { reason: 'internal store failure' }))]), 'internal store failure'],
    ['cut off', () => sse([bytes(event('delta', { text: 'half' }))]), 'stopped before it finished'],
  ]) {
    const f = mount({ [STREAM]: stream, [RUN]: runOK });
    await f.inst.sendPrompt('status?');
    assert.deepEqual(f.posts.map(p => p.url), [STREAM], name);
    assert(f.inst.state.error.includes(want), name + ': ' + f.inst.state.error);
    assert.equal(f.inst.state.running, false, name);
  }
  console.log('STREAM HARNESS PASS');
})().catch(e => { console.error(e); process.exit(1); });
`
