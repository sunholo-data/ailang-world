package surfacepage

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestAssistantWorkbenchAssetsEmbedded(t *testing.T) {
	for _, token := range []string{
		`.asw-panel`,
		`.asw-health-strip`,
		`.asw-health-pill`,
		`.asw-chips`,
		`.asw-thread`,
		`.asw-action-card`,
		`.asw-composer`,
		`.asw-table-wrap`,
		`.asw-table`,
		`.asw-queue-bar`,
		`.asw-engine-select`,
		`.asw-back-btn`,
		`.asw-fullscreen-btn`,
		`.is-assistant-dedicated`,
		`overflow-wrap: anywhere`,
	} {
		if !bytes.Contains(AppShell, []byte(token)) {
			t.Fatalf("AppShell missing assistant workbench style %q", token)
		}
	}

	for _, token := range []string{
		`WorldAssistantWorkbench`,
		`/surface/apps/assistant/run`,
		`/surface/schedules`,
		`/surface/episode-launch`,
		`ENGINE_OPTIONS`,
		`buildAssistantPayload`,
		`parseMarkdownBlocks`,
		`parseInlineMarkdown`,
		`summarizeHealthFromEndpoints`,
		`initAssistantWorkbench`,
		`apps-catalog-slot`,
		`is-assistant-dedicated`,
		`AI (Auto — Codex → Claude)`,
		`Codex (gpt-6.3-astra)`,
		`Claude (read-only)`,
		`Fast (No LLM, <20ms)`,
		`Open full-screen chat`,
		`← All Apps`,
	} {
		if !bytes.Contains(AppScript, []byte(token)) {
			t.Fatalf("AppScript missing assistant workbench symbol %q", token)
		}
	}
}

func TestAssistantWorkbenchHelpersAndFetchSecurityNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable locally")
	}
	scriptPath, err := filepath.Abs(filepath.Join("app", "assistant-workbench.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
const fs = require('node:fs');

const src = fs.readFileSync(process.argv[1], 'utf8');

// Static check 1: ZERO innerHTML usage anywhere in assistant-workbench.js.
assert.equal(/\binnerHTML\b/.test(src), false, 'assistant-workbench.js must never use innerHTML');

// Static check 2: every win.fetch(...) call must pass credentials: 'omit' and cache: 'no-store'.
const fetchMatches = [...src.matchAll(/win\.fetch\s*\(([\s\S]*?)\)\s*[,;)]/g)];
assert.ok(fetchMatches.length >= 4, 'expected at least 4 win.fetch calls, got ' + fetchMatches.length);
for (const m of fetchMatches) {
  const callText = m[1];
  assert.ok(/credentials\s*:\s*'omit'/.test(callText), 'fetch missing credentials: omit: ' + callText);
  assert.ok(/cache\s*:\s*'no-store'/.test(callText), 'fetch missing cache: no-store: ' + callText);
}

require(process.argv[1]);
const api = globalThis.WorldAssistantWorkbench;
assert.ok(api, 'WorldAssistantWorkbench must be registered on globalThis');

// Quick prompts check
assert.equal(api.QUICK_PROMPTS.length, 4);

// Payload builder validation
assert.ok(api.buildAssistantPayload('', 'auto', []).error, 'empty prompt rejected');
assert.ok(api.buildAssistantPayload('hi', 'invalid', []).error, 'invalid engine rejected');
const built = api.buildAssistantPayload('  status?  ', 'instant', [
  { role: 'user', content: 'prev' },
  { role: 'assistant', content: 'reply' },
  { role: 'system', content: 'ignored' },
]);
assert.deepEqual(built.payload, {
  prompt: 'status?',
  engine: 'instant',
  history: [
    { role: 'user', content: 'prev' },
    { role: 'assistant', content: 'reply' },
  ],
});

// Safe URL & hash validation
assert.equal(api.safeActionHref('/surface/repos'), '/surface/repos');
assert.equal(api.safeActionHref('https://evil.example'), '');
assert.equal(api.safeActionHref('//evil.example'), '');
assert.equal(api.safeHashTarget('#docparse'), '#docparse');
assert.equal(api.safeHashTarget('#agentq'), '#agentq');
assert.equal(api.safeHashTarget('javascript:alert(1)'), '');

// Markdown parser checks
const blocks = api.parseMarkdownBlocks('### Title\n\n- **Paused**: \x60world-ui-polish\x60\n- Second item\n\nPlain paragraph.');
assert.equal(blocks.length, 3);
assert.equal(blocks[0].type, 'heading');
assert.equal(blocks[1].type, 'list');
assert.equal(blocks[1].items.length, 2);
assert.equal(blocks[2].type, 'paragraph');

const inline = api.parseInlineMarkdown('**Bold** and \x60code\x60 text');
assert.deepEqual(inline, [
  { type: 'strong', value: 'Bold' },
  { type: 'text', value: ' and ' },
  { type: 'code', value: 'code' },
  { type: 'text', value: ' text' },
]);

// Health summary aggregation
const health = api.summarizeHealthFromEndpoints(
  { schedules: [{ paused: true, active_episode: '' }, { paused: false, active_episode: 'ep-1' }] },
  { allowances: [{ stale: true }, { stale: false }] },
  { items: [{ status: 'open' }, { status: 'resolved' }] }
);
assert.deepEqual(health, {
  active_episodes: 1,
  paused_schedules: 1,
  stale_allowances: 1,
  open_ui_notes: 1,
});
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, scriptPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node assistant-workbench helper test failed: %v\n%s", err, out)
	}
}

func TestAppsSpacePreservesWorkbenchesAndDedicatedAssistantNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable locally")
	}
	appPath, err := filepath.Abs(filepath.Join("app", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	assistantPath, err := filepath.Abs(filepath.Join("app", "assistant-workbench.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
const fs = require('node:fs');

const appSrc = fs.readFileSync(process.argv[1], 'utf8');

// Verify renderAppsSpace never wipes #apps-space innerHTML and uses #apps-catalog-slot diffing.
const renderMatch = appSrc.match(/function renderAppsSpace\(\)\s*\{[\s\S]*?\n  \}/);
assert.ok(renderMatch, 'renderAppsSpace function must exist in app.js');
const renderBody = renderMatch[0];
assert.equal(/\bspace\.innerHTML\s*=/.test(renderBody), false, 'renderAppsSpace must never assign space.innerHTML');
assert.ok(renderBody.includes('#apps-catalog-slot'), 'renderAppsSpace must use #apps-catalog-slot');
assert.ok(renderBody.includes('slot._lastHTML !== nextHTML'), 'renderAppsSpace must skip unchanged catalog HTML');

// Build a minimal DOM mock to test mounting, poll preservation, engine labels, and dedicated mode toggling.
function makeClassList() {
  const set = new Set();
  return {
    add: (...cs) => cs.forEach(c => set.add(c)),
    remove: (...cs) => cs.forEach(c => set.delete(c)),
    contains: (c) => set.has(c),
    toggle: (c, force) => {
      const next = force === undefined ? !set.has(c) : Boolean(force);
      if (next) set.add(c); else set.delete(c);
      return next;
    },
  };
}

class FakeNode {
  constructor(tag) {
    this.tagName = String(tag || 'div').toUpperCase();
    this.id = '';
    this.className = '';
    this.classList = makeClassList();
    this.children = [];
    this.parentNode = null;
    this.hidden = false;
    this.inert = false;
    this.scrollTop = 0;
    this.value = '';
    this.title = '';
    this.attrs = {};
    this.listeners = {};
    this._innerHTML = '';
    this.innerHTMLWrites = 0;
    this._textContent = '';
  }
  get innerHTML() { return this._innerHTML; }
  set innerHTML(v) {
    this.innerHTMLWrites++;
    this._innerHTML = String(v);
  }
  get textContent() { return this._textContent; }
  set textContent(v) {
    this._textContent = String(v);
    if (v === '') this.children = [];
  }
  get firstChild() { return this.children[0] || null; }
  get nextSibling() {
    if (!this.parentNode) return null;
    const i = this.parentNode.children.indexOf(this);
    return i >= 0 && i + 1 < this.parentNode.children.length ? this.parentNode.children[i + 1] : null;
  }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  getAttribute(k) { return this.attrs[k]; }
  addEventListener(ev, fn) {
    if (!this.listeners[ev]) this.listeners[ev] = [];
    this.listeners[ev].push(fn);
  }
  click() {
    for (const fn of this.listeners.click || []) fn({ preventDefault() {}, stopPropagation() {} });
  }
  triggerChange(newVal) {
    this.value = newVal;
    for (const fn of this.listeners.change || []) fn({ target: this });
  }
  appendChild(child) {
    if (child.parentNode) child.parentNode.removeChild(child);
    child.parentNode = this;
    this.children.push(child);
    return child;
  }
  insertBefore(child, ref) {
    if (child.parentNode) child.parentNode.removeChild(child);
    child.parentNode = this;
    if (!ref) {
      this.children.push(child);
      return child;
    }
    const idx = this.children.indexOf(ref);
    if (idx < 0) this.children.push(child);
    else this.children.splice(idx, 0, child);
    return child;
  }
  removeChild(child) {
    const idx = this.children.indexOf(child);
    if (idx >= 0) {
      this.children.splice(idx, 1);
      child.parentNode = null;
    }
  }
  remove() {
    if (this.parentNode) this.parentNode.removeChild(this);
  }
  append(...nodes) {
    for (const n of nodes) this.appendChild(n);
  }
  querySelector(sel) {
    if (sel.startsWith('#')) {
      const id = sel.slice(1);
      for (const c of this.children) {
        if (c.id === id) return c;
        const found = c.querySelector(sel);
        if (found) return found;
      }
    }
    return null;
  }
}

const space = new FakeNode('section');
space.id = 'apps-space';
space.hidden = false;

const doc = {
  createElement: (tag) => new FakeNode(tag),
  createTextNode: (text) => { const n = new FakeNode('#text'); n.textContent = text; return n; },
  getElementById: (id) => {
    if (id === 'apps-space') return space;
    return space.querySelector('#' + id);
  },
};

const winListeners = {};
const storageMap = new Map();
const win = {
  location: { hash: '#apps' },
  localStorage: {
    getItem: (k) => (storageMap.has(k) ? storageMap.get(k) : null),
    setItem: (k, v) => { storageMap.set(k, String(v)); },
  },
  fetch: async () => ({ ok: true, json: async () => ({}) }),
  addEventListener: (ev, fn) => {
    if (!winListeners[ev]) winListeners[ev] = [];
    winListeners[ev].push(fn);
  },
  dispatchHashChange: () => {
    for (const fn of winListeners.hashchange || []) fn();
  },
};

require(process.argv[2]);
const inst = globalThis.WorldAssistantWorkbench.initAssistantWorkbench(doc, win);
assert.ok(inst && inst.panel, 'assistant workbench initialized');
assert.equal(inst.panel.parentNode, space, '#assistant-workbench mounted directly in #apps-space');

// Verify all 4 engine picker options and localStorage persistence.
const engineSelect = space.querySelector('#asw-engine-select');
assert.ok(engineSelect, '#asw-engine-select must exist');
assert.equal(engineSelect.getAttribute('aria-label'), 'Assistant engine');
assert.deepEqual(
  engineSelect.children.map(o => ({ value: o.value, label: o.textContent })),
  [
    { value: 'auto', label: 'AI (Auto — Codex → Claude)' },
    { value: 'codex', label: 'Codex (gpt-6.3-astra)' },
    { value: 'claude', label: 'Claude (read-only)' },
    { value: 'instant', label: 'Fast (No LLM, <20ms)' },
  ]
);
assert.equal(inst.state.engine, 'auto');
assert.equal(engineSelect.value, 'auto');

for (const val of ['codex', 'claude', 'instant', 'auto']) {
  engineSelect.triggerChange(val);
  assert.equal(inst.state.engine, val, 'selecting ' + val + ' updates state.engine');
  assert.equal(storageMap.get('world.assistant.engine'), val, 'selecting ' + val + ' persists to localStorage');
}

// Verify reload restores persisted engine from localStorage.
engineSelect.triggerChange('claude');
const space2 = new FakeNode('section');
space2.id = 'apps-space';
const doc2 = {
  createElement: (tag) => new FakeNode(tag),
  createTextNode: (text) => { const n = new FakeNode('#text'); n.textContent = text; return n; },
  getElementById: (id) => (id === 'apps-space' ? space2 : space2.querySelector('#' + id)),
};
const inst2 = globalThis.WorldAssistantWorkbench.initAssistantWorkbench(doc2, win);
assert.equal(inst2.state.engine, 'claude', 'reload restores persisted engine from localStorage');
assert.equal(space2.querySelector('#asw-engine-select').value, 'claude');

// Exercise the actual renderer across polls, with catalog markup as the fixture.
const renderCatalog = new Function('$', 'document', 'currentAppsCatalog', 'appsViewHTML', 'appsFilter',
  renderBody + '\nrenderAppsSpace();');
function simulateRenderAppsSpace(nextHTML) {
  renderCatalog(doc.getElementById, doc, () => nextHTML, html => html, 'all');
  return space.querySelector('#apps-catalog-slot');
}

const promptInput = space.querySelector('#asw-prompt-input');
promptInput.value = 'in-progress draft prompt';
space.scrollTop = 240;

const slot = simulateRenderAppsSpace('<div class="apps-view">v1</div>');
assert.equal(space.innerHTMLWrites, 0, '#apps-space.innerHTML must never be written');
assert.equal(slot.innerHTMLWrites, 1, 'initial catalog render writes slot once');
assert.equal(inst.panel.parentNode, space, '#assistant-workbench preserved after first render');

// Repeat poll with identical catalog HTML -> ZERO DOM mutations.
simulateRenderAppsSpace('<div class="apps-view">v1</div>');
assert.equal(slot.innerHTMLWrites, 1, 'unchanged poll must do ZERO DOM mutations');
assert.equal(space.querySelector('#assistant-workbench'), inst.panel, 'exact same workbench node preserved');
assert.equal(promptInput.value, 'in-progress draft prompt', 'draft text preserved across poll');
assert.equal(space.scrollTop, 240, 'scrollTop preserved across poll');

// Model a layout reset when replacing the catalog below the result panels.
Object.defineProperty(slot, 'innerHTML', {
  set(html) {
    this.innerHTMLWrites++;
    this._innerHTML = html;
    space.scrollTop = 0;
  }
});
// Use the latest reading position, even after the operator scrolls between polls.
space.scrollTop = 1180;
simulateRenderAppsSpace('<div class="apps-view">v2</div>');
assert.equal(slot.innerHTMLWrites, 2, 'changed catalog updates slot');
assert.equal(space.innerHTMLWrites, 0, '#apps-space.innerHTML still never written');
assert.equal(space.querySelector('#assistant-workbench'), inst.panel, 'workbench node preserved across catalog update');
assert.equal(promptInput.value, 'in-progress draft prompt', 'draft text preserved across catalog update');
assert.equal(space.scrollTop, 1180, 'scrollTop preserved across catalog update');

// Verify dedicated #assistant full-screen mode toggling.
const openFullBtn = space.querySelector('#asw-open-fullscreen');
const backAppsBtn = space.querySelector('#asw-back-apps');
assert.equal(openFullBtn.textContent, 'Open full-screen chat ↗');
assert.equal(backAppsBtn.textContent, '← All Apps');
assert.equal(space.classList.contains('is-assistant-dedicated'), false, 'initially not dedicated on #apps');
assert.equal(openFullBtn.hidden, false, 'fullscreen button visible on #apps');
assert.equal(backAppsBtn.hidden, true, 'back button hidden on #apps');

openFullBtn.click();
assert.equal(win.location.hash, '#assistant', 'clicking fullscreen switches hash to #assistant');
assert.equal(space.classList.contains('is-assistant-dedicated'), true, 'adds is-assistant-dedicated class');
assert.equal(openFullBtn.hidden, true, 'fullscreen button hidden in dedicated mode');
assert.equal(backAppsBtn.hidden, false, 'back button visible in dedicated mode');

backAppsBtn.click();
assert.equal(win.location.hash, '#apps', 'clicking ← All Apps switches hash to #apps');
assert.equal(space.classList.contains('is-assistant-dedicated'), false, 'removes is-assistant-dedicated class');
assert.equal(openFullBtn.hidden, false, 'fullscreen button visible again on #apps');
assert.equal(backAppsBtn.hidden, true, 'back button hidden again on #apps');

// Direct hash navigation to #assistant when #apps-space was hidden opens space and enters dedicated mode.
space.hidden = true;
win.location.hash = '#assistant';
win.dispatchHashChange();
assert.equal(space.hidden, false, 'direct #assistant navigation opens #apps-space');
assert.equal(space.classList.contains('is-assistant-dedicated'), true, 'direct #assistant enters dedicated mode');
assert.equal(backAppsBtn.hidden, false, 'back button visible on direct #assistant navigation');
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, appPath, assistantPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node apps-space / dedicated-assistant regression test failed: %v\n%s", err, out)
	}
}

func TestAssistantMarkdownTablesAndQueueingNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable locally")
	}
	assistantPath, err := filepath.Abs(filepath.Join("app", "assistant-workbench.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
const fs = require('node:fs');

const src = fs.readFileSync(process.argv[1], 'utf8');
assert.equal(/\binnerHTML\b/.test(src), false, 'assistant-workbench.js must never use innerHTML');

function makeClassList() {
  const set = new Set();
  return {
    add: (...cs) => cs.forEach(c => set.add(c)),
    remove: (...cs) => cs.forEach(c => set.delete(c)),
    contains: (c) => set.has(c),
    toggle: (c, force) => {
      const next = force === undefined ? !set.has(c) : Boolean(force);
      if (next) set.add(c); else set.delete(c);
      return next;
    },
  };
}

class FakeNode {
  constructor(tag) {
    this.tagName = String(tag || 'div').toUpperCase();
    this.id = '';
    this.className = '';
    this.classList = makeClassList();
    this.children = [];
    this.parentNode = null;
    this.hidden = false;
    this.disabled = false;
    this.value = '';
    this.attrs = {};
    this.listeners = {};
    this._textContent = '';
    this.innerHTMLWrites = 0;
  }
  get innerHTML() { return ''; }
  set innerHTML(v) { this.innerHTMLWrites++; throw new Error('innerHTML must never be written'); }
  get textContent() {
    if (this.children.length === 0) return this._textContent;
    return this.children.map(c => c.textContent).join('');
  }
  set textContent(v) {
    this._textContent = String(v);
    if (v === '') this.children = [];
  }
  get firstChild() { return this.children[0] || null; }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  getAttribute(k) { return this.attrs[k]; }
  addEventListener(ev, fn) {
    if (!this.listeners[ev]) this.listeners[ev] = [];
    this.listeners[ev].push(fn);
  }
  click() {
    for (const fn of this.listeners.click || []) fn({ preventDefault() {}, stopPropagation() {} });
  }
  pressEnter() {
    for (const fn of this.listeners.keydown || []) fn({ key: 'Enter', shiftKey: false, preventDefault() {} });
  }
  appendChild(child) {
    if (child.parentNode) child.parentNode.removeChild(child);
    child.parentNode = this;
    this.children.push(child);
    return child;
  }
  insertBefore(child, ref) {
    if (child.parentNode) child.parentNode.removeChild(child);
    child.parentNode = this;
    const idx = ref ? this.children.indexOf(ref) : -1;
    if (idx < 0) this.children.push(child);
    else this.children.splice(idx, 0, child);
    return child;
  }
  removeChild(child) {
    const idx = this.children.indexOf(child);
    if (idx >= 0) {
      this.children.splice(idx, 1);
      child.parentNode = null;
    }
  }
  append(...nodes) {
    for (const n of nodes) this.appendChild(n);
  }
  findAll(pred, out = []) {
    for (const c of this.children) {
      if (pred(c)) out.push(c);
      c.findAll(pred, out);
    }
    return out;
  }
  querySelector(sel) {
    if (sel.startsWith('#')) {
      const id = sel.slice(1);
      return this.findAll(c => c.id === id)[0] || null;
    }
    if (sel.startsWith('.')) {
      const cls = sel.slice(1);
      return this.findAll(c => String(c.className).split(/\s+/).includes(cls))[0] || null;
    }
    return null;
  }
}

const space = new FakeNode('section');
space.id = 'apps-space';
space.hidden = true; // skip initial loadHealth fetches so we control win.fetch cleanly

const doc = {
  createElement: (tag) => new FakeNode(tag),
  createTextNode: (text) => { const n = new FakeNode('#text'); n.textContent = text; return n; },
  getElementById: (id) => (id === 'apps-space' ? space : space.querySelector('#' + id)),
};

const pendingFetches = [];
const sentPrompts = [];
const win = {
  location: { hash: '#apps' },
  localStorage: { getItem: () => null, setItem: () => {} },
  fetch: (url, opts) => {
    const body = opts && opts.body ? JSON.parse(opts.body) : {};
    sentPrompts.push(body.prompt);
    return new Promise((resolve) => {
      pendingFetches.push({ url, body, resolve });
    });
  },
  addEventListener: () => {},
};

require(process.argv[1]);
const api = globalThis.WorldAssistantWorkbench;

// 1. GFM Markdown table parsing & DOM rendering (ZERO innerHTML)
const md = [
  '### Summary',
  '',
  '| Schedule | Status | Runs |',
  '| --- | :---: | ---: |',
  '| **world-ui-polish** | \x60paused\x60 | 12 |',
  '| docs-nightly | active | 42 |',
].join('\n');

const blocks = api.parseMarkdownBlocks(md);
assert.equal(blocks.length, 2, 'expected heading + table blocks');
assert.equal(blocks[1].type, 'table');
assert.deepEqual(blocks[1].headers, ['Schedule', 'Status', 'Runs']);
assert.deepEqual(blocks[1].alignments, ['', 'center', 'right']);
assert.equal(blocks[1].rows.length, 2);

const inst = api.initAssistantWorkbench(doc, win);
const tableHost = doc.createElement('div');
inst.renderMarkdownDOM(tableHost, md);
assert.equal(tableHost.innerHTMLWrites, 0, 'table rendering must never use innerHTML');

const wrap = tableHost.querySelector('.asw-table-wrap');
assert.ok(wrap, 'expected .asw-table-wrap wrapper');
const table = wrap.findAll(n => n.tagName === 'TABLE')[0];
assert.ok(table && table.className === 'asw-table', 'expected <table class="asw-table">');
const thead = table.findAll(n => n.tagName === 'THEAD')[0];
const tbody = table.findAll(n => n.tagName === 'TBODY')[0];
assert.ok(thead && tbody, 'expected <thead> and <tbody>');

const ths = thead.findAll(n => n.tagName === 'TH');
assert.equal(ths.length, 3);
assert.equal(ths[0].textContent, 'Schedule');
assert.equal(ths[1].className, 'is-align-center');
assert.equal(ths[2].className, 'is-align-right');

const bodyRows = tbody.findAll(n => n.tagName === 'TR');
assert.equal(bodyRows.length, 2);
const firstRowTds = bodyRows[0].findAll(n => n.tagName === 'TD');
assert.equal(firstRowTds.length, 3);
assert.ok(firstRowTds[0].findAll(n => n.tagName === 'STRONG' && n.textContent === 'world-ui-polish').length === 1, 'bold preserved in td');
assert.ok(firstRowTds[1].findAll(n => n.tagName === 'CODE' && n.textContent === 'paused').length === 1, 'inline code preserved in td');
assert.equal(firstRowTds[2].textContent, '12');
assert.equal(firstRowTds[2].className, 'is-align-right');

// 2. Message queueing while busy
(async () => {
  const input = space.querySelector('#asw-prompt-input');
  const sendBtn = space.querySelector('#asw-send-btn');
  const queueBar = space.querySelector('#asw-queue-bar');

  assert.equal(queueBar.hidden, true, 'queue bar initially hidden');

  // Send first prompt -> in-flight
  input.value = 'First question';
  input.pressEnter();
  assert.equal(inst.state.running, true, 'first prompt is in flight');
  assert.equal(input.disabled, false, 'textarea stays enabled while running');
  assert.equal(sendBtn.disabled, false, 'send button stays enabled for queueing while running');
  assert.deepEqual(sentPrompts, ['First question']);
  assert.equal(queueBar.hidden, true, 'queue bar still hidden with 0 queued');

  // Enqueue two follow-ups while first is in flight
  input.value = 'Second follow-up';
  input.pressEnter();
  input.value = 'Third follow-up';
  sendBtn.click();

  assert.deepEqual(inst.state.queue, ['Second follow-up', 'Third follow-up']);
  assert.equal(queueBar.hidden, false, 'queue bar visible when items queued');
  assert.equal(queueBar.querySelector('.asw-queue-label').textContent, 'Queued (2)');
  assert.deepEqual(sentPrompts, ['First question'], 'queued items wait for in-flight request');

  // Cancel the first queued item ('Second follow-up') using its × button
  const cancelBtns = queueBar.findAll(n => String(n.className).includes('asw-queue-cancel'));
  assert.equal(cancelBtns.length, 2);
  cancelBtns[0].click();
  assert.deepEqual(inst.state.queue, ['Third follow-up']);
  assert.equal(queueBar.querySelector('.asw-queue-label').textContent, 'Queued (1)');

  // Complete first request -> should automatically shift and send 'Third follow-up'
  const firstFetch = pendingFetches.shift();
  firstFetch.resolve({
    ok: true,
    json: async () => ({ reply_markdown: 'Reply 1', engine_used: 'instant', actions: [] }),
  });
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));

  assert.deepEqual(sentPrompts, ['First question', 'Third follow-up'], 'next queued prompt auto-dispatched');
  assert.equal(inst.state.queue.length, 0);
  assert.equal(queueBar.hidden, true, 'queue bar hidden once queue drained');
  assert.equal(inst.state.running, true, 'second dispatched prompt is now in flight');

  // Complete second request -> idle again
  const secondFetch = pendingFetches.shift();
  secondFetch.resolve({
    ok: true,
    json: async () => ({ reply_markdown: 'Reply 3', engine_used: 'instant', actions: [] }),
  });
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));

  assert.equal(inst.state.running, false, 'idle after all queued prompts finish');
  assert.equal(inst.state.turns.length, 4, '2 user + 2 assistant turns recorded');
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, assistantPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node assistant markdown tables & queueing test failed: %v\n%s", err, out)
	}
}
