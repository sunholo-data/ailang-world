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
		`.asw-thread-wrap`,
		`.asw-jump-latest`,
		`.asw-thinking-body`,
		`.asw-action-card`,
		`.asw-launch-anyway-btn`,
		`.asw-composer`,
		`.asw-table-wrap`,
		`.asw-table`,
		`.asw-queue-bar`,
		`.asw-engine-select`,
		`.asw-back-btn`,
		`.asw-fullscreen-btn`,
		`.asw-new-chat-btn`,
		`.is-assistant-dedicated`,
		`.asw-drawer-fab`,
		`.asw-drawer`,
		`.asw-attach-bar`,
		`.asw-action-howto`,
		`.asw-show-me-btn`,
		`.asw-spotlight-target`,
		`.asw-spotlight-tip`,
		`.asw-a2ui-card`,
		`.asw-a2ui-kpi`,
		`.asw-a2ui-checklist`,
		`.asw-cli-output`,
		`.asw-cli-pre`,
		`.asw-md-pre`,
		`overflow-wrap: anywhere`,
		`<a href="/surface/repos" id="repos-angle">Repos</a>`,
	} {
		if !bytes.Contains(AppShell, []byte(token)) {
			t.Fatalf("AppShell missing assistant workbench style %q", token)
		}
	}

	for _, token := range []string{
		`WorldAssistantWorkbench`,
		`/surface/apps/assistant/run`,
		`/surface/apps/assistant/cli`,
		`/surface/app-runs.json?app=assistant&limit=5`,
		`/surface/schedules`,
		`/surface/episode-launch`,
		`world.assistant.messages.v1`,
		`New chat`,
		`ENGINE_OPTIONS`,
		`buildAssistantPayload`,
		`parseMarkdownBlocks`,
		`parseInlineMarkdown`,
		`summarizeHealthFromEndpoints`,
		`initAssistantWorkbench`,
		`apps-catalog-slot`,
		`is-assistant-dedicated`,
		`AI (Auto — Agy → Codex → Claude)`,
		`Agy`,
		`Codex (gpt-6.3-astra)`,
		`Claude (read-only)`,
		`Fast (No LLM, <20ms)`,
		`isThreadNearBottom`,
		`↓ Jump to latest`,
		`Open full-screen chat`,
		`← All Apps`,
		`world.spotlight.v1`,
		`captureViewContext`,
		`captureViewportScreenshot`,
		`triggerShowMe`,
		`consumePendingSpotlight`,
		`runSpotlight`,
		`Capture view`,
		`Show me`,
		`normalizeA2UICards`,
		`renderA2UICardsDOM`,
		`+ Build a new app`,
		`cli_inspect`,
		`DuplicateEpisodeRunning`,
		`confirm_duplicate`,
		`Launch anyway`,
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
assert.equal(api.QUICK_PROMPTS.length, 5);
assert.ok(api.QUICK_PROMPTS.some(q => q.label === '+ Build a new app'), 'expected + Build a new app quick prompt');

// Payload builder validation
assert.ok(api.buildAssistantPayload('', 'auto', []).error, 'empty prompt rejected');
assert.ok(api.buildAssistantPayload('hi', 'invalid', []).error, 'invalid engine rejected');
assert.equal(api.buildAssistantPayload('hi', 'agy', []).payload.engine, 'agy', 'agy engine accepted');
assert.equal(api.formatEngineLabel('agy'), 'agy', 'agy engine label formatted');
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

// Verify all 5 engine picker options and localStorage persistence.
const engineSelect = space.querySelector('#asw-engine-select');
assert.ok(engineSelect, '#asw-engine-select must exist');
assert.equal(engineSelect.getAttribute('aria-label'), 'Assistant engine');
assert.deepEqual(
  engineSelect.children.map(o => ({ value: o.value, label: o.textContent })),
  [
    { value: 'auto', label: 'AI (Auto — Agy → Codex → Claude)' },
    { value: 'agy', label: 'Agy' },
    { value: 'codex', label: 'Codex (gpt-6.3-astra)' },
    { value: 'claude', label: 'Claude (read-only)' },
    { value: 'instant', label: 'Fast (No LLM, <20ms)' },
  ]
);
assert.equal(inst.state.engine, 'auto');
assert.equal(engineSelect.value, 'auto');

for (const val of ['agy', 'codex', 'claude', 'instant', 'auto']) {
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

// Simulate renderAppsSpace() behavior across repeat 15s syncAppsUI() polls.
function simulateRenderAppsSpace(nextHTML) {
  let slot = space.querySelector('#apps-catalog-slot');
  if (!slot) {
    slot = doc.createElement('div');
    slot.id = 'apps-catalog-slot';
    slot.className = 'apps-catalog-slot';
    space.appendChild(slot);
  }
  if (slot._lastHTML !== nextHTML) {
    slot._lastHTML = nextHTML;
    slot.innerHTML = nextHTML;
  }
  return slot;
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

// Poll with updated catalog HTML -> updates slot only, preserves workbench node and scrollTop.
simulateRenderAppsSpace('<div class="apps-view">v2</div>');
assert.equal(slot.innerHTMLWrites, 2, 'changed catalog updates slot');
assert.equal(space.innerHTMLWrites, 0, '#apps-space.innerHTML still never written');
assert.equal(space.querySelector('#assistant-workbench'), inst.panel, 'workbench node preserved across catalog update');
assert.equal(promptInput.value, 'in-progress draft prompt', 'draft text preserved across catalog update');
assert.equal(space.scrollTop, 240, 'scrollTop preserved across catalog update');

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

func TestAssistantEpisodeLaunch403LinkAndChatPersistenceNode(t *testing.T) {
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
    this.href = '';
    this.attrs = {};
    this.listeners = {};
    this._textContent = '';
  }
  get innerHTML() { return ''; }
  set innerHTML(_v) { throw new Error('innerHTML must never be written'); }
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
    if (sel.startsWith('#')) return this.findAll(c => c.id === sel.slice(1))[0] || null;
    if (sel.startsWith('.')) return this.findAll(c => String(c.className).split(/\s+/).includes(sel.slice(1)))[0] || null;
    return null;
  }
}

require(process.argv[1]);
const api = globalThis.WorldAssistantWorkbench;

const storageMap = new Map();
const localStorageMock = {
  getItem: (k) => (storageMap.has(k) ? storageMap.get(k) : null),
  setItem: (k, v) => { storageMap.set(k, String(v)); },
  removeItem: (k) => { storageMap.delete(k); },
};

function makeEnv(hidden, fetchImpl) {
  const space = new FakeNode('section');
  space.id = 'apps-space';
  space.hidden = hidden;
  const doc = {
    createElement: (tag) => new FakeNode(tag),
    createTextNode: (text) => { const n = new FakeNode('#text'); n.textContent = text; return n; },
    getElementById: (id) => (id === 'apps-space' ? space : space.querySelector('#' + id)),
  };
  const win = {
    location: { hash: '#assistant' },
    localStorage: localStorageMock,
    fetch: fetchImpl,
    addEventListener: () => {},
  };
  return { space, doc, win };
}

(async () => {
  // 1. Send a prompt that returns an episode_launch Action Card, click Launch -> 403 -> verify clickable /surface/repos?preset= link.
  const env1 = makeEnv(true, async (url) => {
    if (url === '/surface/apps/assistant/run') {
      return {
        ok: true,
        status: 200,
        json: async () => ({
          reply_markdown: 'Ready to launch **world-ui-polish**.',
          engine_used: 'codex',
          run: { id: 'run-1', created_at: '2026-12-22T15:00:00Z' },
          actions: [
            { kind: 'episode_launch', label: 'Launch world-ui-polish', preset: 'world-ui-polish', task: 'Fix spacing' },
          ],
        }),
      };
    }
    if (url === '/surface/episode-launch') {
      return {
        ok: false,
        status: 403,
        json: async () => ({ reason: 'no active standing allowance for preset world-ui-polish; grant one on /surface/repos' }),
      };
    }
    return { ok: true, status: 200, json: async () => ({}) };
  });

  const inst1 = api.initAssistantWorkbench(env1.doc, env1.win);
  await inst1.sendPrompt('Launch world-ui-polish');

  // Verify localStorage persistence includes Action Cards.
  const rawSaved = storageMap.get('world.assistant.messages.v1');
  assert.ok(rawSaved, 'messages persisted to localStorage');
  const saved = JSON.parse(rawSaved);
  assert.equal(saved.length, 2);
  assert.equal(saved[0].role, 'user');
  assert.equal(saved[0].text, 'Launch world-ui-polish');
  assert.equal(saved[1].role, 'assistant');
  assert.equal(saved[1].engine, 'codex');
  assert.equal(saved[1].runId, 'run-1');
  assert.equal(saved[1].actions.length, 1);

  // Click Launch -> 403 -> verify clickable grant link with encoded preset query param.
  const launchBtn = env1.space.findAll(n => n.tagName === 'BUTTON' && n.textContent === 'Launch')[0];
  assert.ok(launchBtn, 'Launch button rendered');
  launchBtn.click();
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));

  const grantLink = env1.space.findAll(n => n.tagName === 'A' && String(n.className).includes('asw-action-link'))[0];
  assert.ok(grantLink, 'clickable .asw-action-link rendered on 403');
  assert.equal(grantLink.href, '/surface/repos?preset=world-ui-polish');
  assert.equal(grantLink.textContent, 'Grant "world-ui-polish" allowance on /surface/repos →');

  // 2. Simulate navigating away to /surface/repos and coming back: fresh mount restores exact conversation + Action Cards!
  let fetchedRunsOnRestore = false;
  const env2 = makeEnv(false, async (url) => {
    if (url.startsWith('/surface/app-runs.json')) fetchedRunsOnRestore = true;
    return { ok: true, status: 200, json: async () => ({}) };
  });
  const inst2 = api.initAssistantWorkbench(env2.doc, env2.win);
  assert.equal(inst2.state.messages.length, 2, 'restored 2 messages from localStorage');
  assert.equal(inst2.state.messages[1].actions[0].preset, 'world-ui-polish', 'restored Action Card intact');
  assert.equal(env2.space.findAll(n => n.tagName === 'BUTTON' && n.textContent === 'Launch').length, 1, 'restored Launch button rendered');
  assert.equal(fetchedRunsOnRestore, false, 'does not fetch app-runs when localStorage already has messages');

  // 3. Click "New chat" -> clears state.messages, state.queue, and localStorage.
  inst2.state.queue.push('pending follow-up');
  const newChatBtn = env2.space.querySelector('#asw-new-chat');
  assert.ok(newChatBtn && newChatBtn.textContent === 'New chat', 'New chat button exists');
  newChatBtn.click();
  assert.equal(inst2.state.messages.length, 0, 'New chat cleared state.messages');
  assert.equal(inst2.state.turns.length, 0, 'New chat cleared state.turns');
  assert.equal(inst2.state.queue.length, 0, 'New chat cleared state.queue');
  assert.equal(storageMap.has('world.assistant.messages.v1'), false, 'New chat removed localStorage key');

  // 4. Empty localStorage on first load hydrates last 5 runs from /surface/app-runs.json?app=assistant&limit=5 oldest-first.
  let runsUrlCalled = '';
  const env3 = makeEnv(false, async (url) => {
    if (url.startsWith('/surface/app-runs.json')) {
      runsUrlCalled = url;
      return {
        ok: true,
        status: 200,
        json: async () => ({
          runs: [
            { id: 'r-newer', action: 'codex', created_at: '2026-12-22T15:05:00Z', inputs: [{ name: 'Second Q' }], preview_markdown: 'Second A' },
            { id: 'r-older', action: 'instant', created_at: '2026-12-22T15:01:00Z', inputs: [{ name: 'First Q' }], preview_markdown: 'First A' },
          ],
        }),
      };
    }
    return { ok: true, status: 200, json: async () => ({}) };
  });
  const inst3 = api.initAssistantWorkbench(env3.doc, env3.win);
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));

  assert.equal(runsUrlCalled, '/surface/app-runs.json?app=assistant&limit=5');
  assert.equal(inst3.state.messages.length, 4, 'hydrated 2 runs into 4 turns');
  assert.deepEqual(inst3.state.messages.map(m => m.text), ['First Q', 'First A', 'Second Q', 'Second A']);
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, assistantPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node assistant 403 link & persistence test failed: %v\n%s", err, out)
	}
}

func TestAssistantV2DrawerCaptureAndSpotlightNode(t *testing.T) {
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
assert.equal(/\b(innerHTML|outerHTML|insertAdjacentHTML)\b/.test(src), false, 'must never use innerHTML/outerHTML/insertAdjacentHTML');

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
    this.href = '';
    this.style = {};
    this.attrs = {};
    this.listeners = {};
    this._textContent = '';
    this.focused = false;
    this.scrolledIntoView = false;
  }
  get innerHTML() { return ''; }
  set innerHTML(_v) { throw new Error('innerHTML must never be written'); }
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
  focus() { this.focused = true; }
  scrollIntoView() { this.scrolledIntoView = true; }
  getBoundingClientRect() { return { top: 120, left: 80, bottom: 160, right: 240 }; }
  addEventListener(ev, fn) {
    if (!this.listeners[ev]) this.listeners[ev] = [];
    this.listeners[ev].push(fn);
  }
  click() {
    for (const fn of this.listeners.click || []) fn({ preventDefault() {}, stopPropagation() {} });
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
  remove() {
    if (this.parentNode) this.parentNode.removeChild(this);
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
    const attrMatch = sel.match(/^\[([a-z0-9_-]+)="([^"]+)"\]$/i);
    if (attrMatch) {
      return this.findAll(c => c.getAttribute(attrMatch[1]) === attrMatch[2])[0] || null;
    }
    return null;
  }
}

require(process.argv[1]);
const api = globalThis.WorldAssistantWorkbench;

(async () => {
  // 1. Floating drawer on /surface/repos (no #apps-space), ⌘J toggle, Escape close, Capture view + POST
  const body = new FakeNode('body');
  const h1 = new FakeNode('h1'); h1.textContent = 'Repos, Presets & Exec Profiles';
  const alertPill = new FakeNode('span'); alertPill.className = 'pill warn'; alertPill.textContent = 'STALE';
  const presetCard = new FakeNode('div'); presetCard.className = 'card'; presetCard.setAttribute('data-preset', 'world-ui-polish');
  body.append(h1, alertPill, presetCard);

  const localStore = new Map();
  const sessionStore = new Map();
  const winListeners = {};
  const fetches = [];
  const doc = {
    title: 'AILANG World — Repos',
    body,
    createElement: (tag) => new FakeNode(tag),
    createTextNode: (text) => { const n = new FakeNode('#text'); n.textContent = text; return n; },
    getElementById: (id) => body.querySelector('#' + id),
    querySelector: (sel) => body.querySelector(sel),
    querySelectorAll: (sel) => {
      if (sel.includes('h1')) return [h1];
      if (sel.includes('.pill.warn')) return [alertPill];
      return [];
    },
    addEventListener: () => {},
    removeEventListener: () => {},
  };
  const win = {
    innerWidth: 1440,
    innerHeight: 900,
    location: { href: 'http://localhost:7644/surface/repos?preset=world-ui-polish', pathname: '/surface/repos', search: '?preset=world-ui-polish', hash: '' },
    localStorage: {
      getItem: (k) => (localStore.has(k) ? localStore.get(k) : null),
      setItem: (k, v) => { localStore.set(k, String(v)); },
      removeItem: (k) => { localStore.delete(k); },
    },
    sessionStorage: {
      getItem: (k) => (sessionStore.has(k) ? sessionStore.get(k) : null),
      setItem: (k, v) => { sessionStore.set(k, String(v)); },
      removeItem: (k) => { sessionStore.delete(k); },
    },
    setTimeout: () => 1,
    clearTimeout: () => {},
    addEventListener: (ev, fn) => {
      if (!winListeners[ev]) winListeners[ev] = [];
      winListeners[ev].push(fn);
    },
    dispatch: (ev, payload) => {
      for (const fn of winListeners[ev] || []) fn(payload);
    },
    fetch: async (url, opts) => {
      fetches.push({ url, opts });
      if (url === '/surface/apps/assistant/run') {
        return {
          ok: true,
          status: 200,
          json: async () => ({
            reply_markdown: 'Viewing /surface/repos.',
            engine_used: 'instant',
            actions: [{
              kind: 'open_url',
              label: 'Renew stale world-ui-polish (Passkey)',
              description: 'Digest drift',
              how_to: 'Top Bar → Repos → Filter "world-ui-polish" → Revoke & Re-grant',
              ui_target: { route: '/surface/repos?preset=world-ui-polish', selector: '[data-preset="world-ui-polish"]', label: 'Renew world-ui-polish' },
              url: '/surface/repos',
            }],
          }),
        };
      }
      return { ok: true, status: 200, json: async () => ({}) };
    },
  };

  const inst = api.initAssistantWorkbench(doc, win);
  assert.ok(inst.fab && inst.drawer, 'FAB and floating drawer must mount into document.body');
  assert.equal(inst.fab.hidden, false, 'FAB visible initially on /surface/repos');
  assert.equal(inst.drawer.hidden, true, 'drawer closed initially');

  // Toggle open with ⌘J
  win.dispatch('keydown', { metaKey: true, key: 'j', preventDefault() {} });
  assert.equal(inst.state.drawerOpen, true, '⌘J opens drawer');
  assert.equal(inst.drawer.hidden, false, 'drawer visible when open');
  assert.equal(inst.fab.hidden, true, 'FAB hidden while drawer is open');

  // Capture view button attaches structured view_context
  const captureBtn = inst.drawer.querySelector('#asw-drawer-capture');
  assert.ok(captureBtn, 'Capture view button exists in drawer');
  captureBtn.click();
  assert.ok(inst.state.attachment.viewContext, 'viewContext captured');
  assert.equal(inst.state.attachment.viewContext.pathname, '/surface/repos');
  assert.equal(inst.state.attachment.viewContext.active_angle, 'repos');
  assert.equal(inst.state.attachment.viewContext.selected_preset, 'world-ui-polish');
  assert.deepEqual(inst.state.attachment.viewContext.visible_headings, ['Repos, Presets & Exec Profiles']);
  assert.deepEqual(inst.state.attachment.viewContext.visible_alerts, ['STALE']);
  assert.deepEqual(inst.state.attachment.viewContext.viewport, { w: 1440, h: 900 });
  assert.equal(inst.drawer.querySelector('#asw-drawer-attach-bar').hidden, false, 'attachment chip visible');

  // Screenshot button gracefully falls back when both getDisplayMedia and loopback screenshot fail
  const shotBtn = inst.drawer.querySelector('#asw-drawer-screenshot');
  shotBtn.click();
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));
  const shotAttempt = fetches.find(f => f.url === '/surface/apps/assistant/screenshot');
  assert.ok(shotAttempt, 'POST /surface/apps/assistant/screenshot attempted when getDisplayMedia unavailable');
  assert.equal(shotAttempt.opts.credentials, 'omit');
  assert.equal(shotAttempt.opts.cache, 'no-store');
  assert.ok(inst.state.error.includes('Screen capture is unavailable'), 'calm fallback error when both getDisplayMedia and loopback screenshot unavailable');

  // When loopback screenshot endpoint succeeds (World.app / WKWebView path), attaches PNG cleanly
  const origFetch = win.fetch;
  win.fetch = async (url, opts) => {
    if (url === '/surface/apps/assistant/screenshot') {
      return {
        ok: true,
        status: 200,
        json: async () => ({ ok: true, png_b64: 'iVBORw0KGgo=', width: 1280, height: 800, bytes: 8 }),
      };
    }
    return origFetch(url, opts);
  };
  shotBtn.click();
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));
  assert.equal(inst.state.error, '', 'no error when daemon loopback screenshot succeeds');
  assert.equal(inst.state.attachment.screenshotB64, 'iVBORw0KGgo=', 'loopback screenshot attached');
  assert.equal(inst.state.attachment.screenshotWidth, 1280);
  assert.equal(inst.state.attachment.screenshotHeight, 800);
  // Clear screenshot before checking view-only prompt send below
  inst.state.attachment.screenshotB64 = '';
  win.fetch = origFetch;

  // Send prompt -> includes view_context in POST body and renders Action Card with How-To + Show me
  await inst.sendPrompt('What am I looking at?');
  const runCall = fetches.find(f => f.url === '/surface/apps/assistant/run');
  assert.ok(runCall, 'POST /surface/apps/assistant/run called');
  assert.equal(runCall.opts.credentials, 'omit');
  assert.equal(runCall.opts.cache, 'no-store');
  const sentBody = JSON.parse(runCall.opts.body);
  assert.equal(sentBody.view_context.pathname, '/surface/repos');
  assert.equal(inst.state.attachment.viewContext, null, 'attachment cleared after send');

  const howToEl = inst.drawer.querySelector('.asw-action-howto');
  assert.ok(howToEl && howToEl.textContent.includes('How to do this yourself:'), 'Action Card renders How-To line');
  const showMeBtn = inst.drawer.querySelector('.asw-show-me-btn');
  assert.ok(showMeBtn && showMeBtn.textContent === 'Show me', 'Action Card renders Show me button');

  // Clicking Show me on same route closes drawer and spotlights target element + mounts tooltip
  showMeBtn.click();
  assert.equal(inst.state.drawerOpen, false, 'Show me closes drawer on local spotlight');
  assert.equal(presetCard.classList.contains('asw-spotlight-target'), true, 'target element receives spotlight class');
  assert.equal(presetCard.scrolledIntoView, true, 'target element scrolled into view');
  const tip = body.querySelector('.asw-spotlight-tip');
  assert.ok(tip && tip.textContent.includes('Renew world-ui-polish'), 'spotlight tooltip rendered');

  // Cross-route Show me saves world.spotlight.v1 into sessionStorage and navigates
  api.triggerShowMe(
    { route: '/surface', hash: '#heads', selector: '#head-status-toggle', label: 'Head status' },
    'Top Bar → Heads',
    doc,
    win
  );
  const storedSpot = JSON.parse(sessionStore.get('world.spotlight.v1'));
  assert.equal(storedSpot.selector, '#head-status-toggle');
  assert.equal(storedSpot.label, 'Head status');
  assert.equal(win.location.href, '/surface#heads');

  // Drawer lightened UI checks:
  // - Health strip hidden when all 4 counters are 0
  // - Quick-prompt chips auto-hide once conversation has turns, reappear on New chat
  const drawerHealth = inst.drawer.querySelector('.asw-health-strip');
  assert.ok(drawerHealth && drawerHealth.hidden === true, 'drawer health strip hidden when all counts are 0');
  const drawerChips = inst.drawer.querySelector('.asw-chips');
  assert.ok(drawerChips && drawerChips.hidden === true, 'drawer chips hidden once conversation has turns');
  const drawerNewChat = inst.drawer.querySelector('#asw-drawer-new-chat');
  assert.ok(drawerNewChat, 'drawer New chat icon button exists');
  drawerNewChat.click();
  assert.equal(drawerChips.hidden, false, 'drawer chips reappear on empty thread after New chat');

  // Escape closes drawer
  inst.openDrawer();
  assert.equal(inst.state.drawerOpen, true);
  win.dispatch('keydown', { key: 'Escape', preventDefault() {} });
  assert.equal(inst.state.drawerOpen, false, 'Escape closes drawer');
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, assistantPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node assistant v2 drawer/capture/spotlight test failed: %v\n%s", err, out)
	}
}

func TestAssistantAutoScrollStickyBottomAndDrawerAutoViewContextNode(t *testing.T) {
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
assert.equal(/\b(innerHTML|outerHTML|insertAdjacentHTML)\b/.test(src), false, 'must never use innerHTML/outerHTML/insertAdjacentHTML');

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
    this.scrollTop = 0;
    this.scrollHeight = 1000;
    this.clientHeight = 400;
    this.scrollToCalls = [];
    this.attrs = {};
    this.listeners = {};
    this._textContent = '';
  }
  get innerHTML() { return ''; }
  set innerHTML(_v) { throw new Error('innerHTML must never be written'); }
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
  focus() {}
  scrollTo(opts) {
    this.scrollToCalls.push(opts);
    if (opts && typeof opts.top === 'number') this.scrollTop = opts.top;
  }
  addEventListener(ev, fn) {
    if (!this.listeners[ev]) this.listeners[ev] = [];
    this.listeners[ev].push(fn);
  }
  dispatch(ev) {
    for (const fn of this.listeners[ev] || []) fn({ preventDefault() {}, stopPropagation() {} });
  }
  click() { this.dispatch('click'); }
  appendChild(child) {
    if (child.parentNode) child.parentNode.removeChild(child);
    child.parentNode = this;
    this.children.push(child);
    return child;
  }
  removeChild(child) {
    const idx = this.children.indexOf(child);
    if (idx >= 0) {
      this.children.splice(idx, 1);
      child.parentNode = null;
    }
  }
  append(...nodes) { for (const n of nodes) this.appendChild(n); }
  findAll(pred, out = []) {
    for (const c of this.children) {
      if (pred(c)) out.push(c);
      c.findAll(pred, out);
    }
    return out;
  }
  querySelector(sel) {
    if (sel.startsWith('#')) return this.findAll(c => c.id === sel.slice(1))[0] || null;
    if (sel.startsWith('.')) return this.findAll(c => String(c.className).split(/\s+/).includes(sel.slice(1)))[0] || null;
    return null;
  }
}

require(process.argv[1]);
const api = globalThis.WorldAssistantWorkbench;

// Unit check for isThreadNearBottom (48px threshold)
assert.equal(api.isThreadNearBottom({ scrollHeight: 1000, clientHeight: 400, scrollTop: 600 }), true);
assert.equal(api.isThreadNearBottom({ scrollHeight: 1000, clientHeight: 400, scrollTop: 552 }), true);
assert.equal(api.isThreadNearBottom({ scrollHeight: 1000, clientHeight: 400, scrollTop: 551 }), false);
assert.equal(api.isThreadNearBottom({ scrollHeight: 300, clientHeight: 400, scrollTop: 0 }), true);

(async () => {
  const body = new FakeNode('body');
  const h1 = new FakeNode('h1'); h1.textContent = 'Heads Timeline';
  body.append(h1);

  const rafQueue = [];
  const flushRAF = () => {
    while (rafQueue.length > 0) {
      const fn = rafQueue.shift();
      fn();
    }
  };
  const pendingFetches = [];
  const sentBodies = [];

  const doc = {
    title: 'AILANG World — Surface',
    body,
    createElement: (tag) => new FakeNode(tag),
    createTextNode: (text) => { const n = new FakeNode('#text'); n.textContent = text; return n; },
    getElementById: (id) => body.querySelector('#' + id),
    querySelector: (sel) => body.querySelector(sel),
    querySelectorAll: (sel) => (sel.includes('h1') ? [h1] : []),
  };
  const win = {
    innerWidth: 1280,
    innerHeight: 800,
    location: { href: 'http://localhost:7644/surface#heads', pathname: '/surface', search: '', hash: '#heads' },
    localStorage: { getItem: () => null, setItem: () => {}, removeItem: () => {} },
    requestAnimationFrame: (fn) => { rafQueue.push(fn); return rafQueue.length; },
    addEventListener: () => {},
    fetch: (url, opts) => {
      if (url === '/surface/apps/assistant/run') {
        sentBodies.push(JSON.parse(opts.body));
        return new Promise((resolve) => pendingFetches.push(resolve));
      }
      return Promise.resolve({ ok: true, status: 200, json: async () => ({}) });
    },
  };

  const inst = api.initAssistantWorkbench(doc, win);
  const drawerThread = inst.drawer.querySelector('.asw-thread');
  const jumpBtn = inst.drawer.querySelector('#asw-drawer-jump-latest');
  assert.ok(drawerThread && jumpBtn, 'drawer thread and jump-to-latest button exist');
  assert.equal(jumpBtn.textContent, '↓ Jump to latest');
  assert.equal(jumpBtn.hidden, true, 'jump button hidden initially');

  // 1. Opening drawer auto-scrolls to bottom via rAF
  drawerThread.scrollHeight = 1200;
  drawerThread.scrollTop = 0;
  inst.openDrawer();
  flushRAF();
  assert.equal(drawerThread.scrollTop, 1200, 'openDrawer scrolls thread to bottom');

  // 2. Sending a prompt from floating drawer auto-attaches lightweight view_context & shows thinking indicator
  const drawerInput = inst.drawer.querySelector('#asw-drawer-input');
  const drawerSend = inst.drawer.querySelector('#asw-drawer-send');
  drawerInput.value = 'What tab am I on?';
  drawerSend.click();
  flushRAF();

  assert.equal(sentBodies.length, 1);
  assert.ok(sentBodies[0].view_context, 'drawer send auto-attaches view_context without manual click');
  assert.equal(sentBodies[0].view_context.pathname, '/surface');
  assert.equal(sentBodies[0].view_context.hash, '#heads');
  assert.equal(sentBodies[0].view_context.active_angle, 'heads');
  assert.equal(sentBodies[0].screenshot_png_b64, undefined, 'does not auto-capture screenshot');
  assert.ok(drawerThread.querySelector('.is-thinking'), 'thinking indicator rendered while running');

  // 3. User scrolls up while reply is in flight -> Jump to latest appears and reply does NOT yank them down
  drawerThread.scrollHeight = 1400;
  drawerThread.scrollTop = 200;
  drawerThread.dispatch('scroll');
  assert.equal(jumpBtn.hidden, false, 'jump-to-latest button visible when scrolled up');

  const resolve1 = pendingFetches.shift();
  resolve1({
    ok: true,
    status: 200,
    json: async () => ({ reply_markdown: 'You are on \x60#heads\x60.', engine_used: 'agy', actions: [] }),
  });
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));
  flushRAF();

  assert.equal(drawerThread.scrollTop, 200, 'reply must not yank user back down when scrolled up');
  assert.equal(jumpBtn.hidden, false, 'jump-to-latest button stays visible until clicked');

  // 4. Clicking Jump to latest smoothly scrolls to bottom and hides the pill
  drawerThread.scrollHeight = 1600;
  jumpBtn.click();
  flushRAF();
  assert.equal(drawerThread.scrollTop, 1600, 'clicking jump-to-latest scrolls to bottom');
  assert.equal(jumpBtn.hidden, true, 'jump-to-latest hidden after jumping to bottom');
  assert.ok(drawerThread.scrollToCalls.some(c => c && c.behavior === 'smooth'), 'uses smooth scrolling');

  // 5. Scrolling up again then sending a new message ALWAYS force-scrolls to bottom
  drawerThread.scrollTop = 100;
  drawerThread.dispatch('scroll');
  assert.equal(jumpBtn.hidden, false);
  drawerThread.scrollHeight = 1800;
  drawerInput.value = 'Next question';
  drawerSend.click();
  flushRAF();
  assert.equal(drawerThread.scrollTop, 1800, 'sending a new message force-scrolls to bottom');
  assert.equal(jumpBtn.hidden, true, 'jump-to-latest hidden after force-scroll');

  const resolve2 = pendingFetches.shift();
  resolve2({
    ok: true,
    status: 200,
    json: async () => ({ reply_markdown: 'Second reply.', engine_used: 'agy', actions: [] }),
  });
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));
  flushRAF();
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, assistantPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node assistant auto-scroll & drawer auto view_context test failed: %v\n%s", err, out)
	}
}

func TestAssistantV2SliceBCLIInspectA2UICardsAndBuildAppNode(t *testing.T) {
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
assert.equal(/\b(innerHTML|outerHTML|insertAdjacentHTML)\b/.test(src), false, 'must never use innerHTML/outerHTML/insertAdjacentHTML');

const fetchMatches = [...src.matchAll(/win\.fetch\s*\(([\s\S]*?)\)\s*[,;)]/g)];
assert.ok(fetchMatches.length >= 6, 'expected at least 6 win.fetch calls including /surface/apps/assistant/cli, got ' + fetchMatches.length);
for (const m of fetchMatches) {
  const callText = m[1];
  assert.ok(/credentials\s*:\s*'omit'/.test(callText), 'fetch missing credentials: omit: ' + callText);
  assert.ok(/cache\s*:\s*'no-store'/.test(callText), 'fetch missing cache: no-store: ' + callText);
}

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
    this.open = false;
    this.value = '';
    this.attrs = {};
    this.listeners = {};
    this._textContent = '';
  }
  get innerHTML() { return ''; }
  set innerHTML(_v) { throw new Error('innerHTML must never be written'); }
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
  append(...nodes) { for (const n of nodes) this.appendChild(n); }
  findAll(pred, out = []) {
    for (const c of this.children) {
      if (pred(c)) out.push(c);
      c.findAll(pred, out);
    }
    return out;
  }
  querySelector(sel) {
    if (sel.startsWith('#')) return this.findAll(c => c.id === sel.slice(1))[0] || null;
    if (sel.startsWith('.')) return this.findAll(c => String(c.className).split(/\s+/).includes(sel.slice(1)))[0] || null;
    return null;
  }
}

require(process.argv[1]);
const api = globalThis.WorldAssistantWorkbench;

(async () => {
  const space = new FakeNode('section');
  space.id = 'apps-space';
  space.hidden = true;
  const storageMap = new Map();
  const fetches = [];

  const doc = {
    createElement: (tag) => new FakeNode(tag),
    createTextNode: (text) => { const n = new FakeNode('#text'); n.textContent = text; return n; },
    getElementById: (id) => (id === 'apps-space' ? space : space.querySelector('#' + id)),
  };
  const win = {
    location: { hash: '#assistant' },
    localStorage: {
      getItem: (k) => (storageMap.has(k) ? storageMap.get(k) : null),
      setItem: (k, v) => { storageMap.set(k, String(v)); },
      removeItem: (k) => { storageMap.delete(k); },
    },
    addEventListener: () => {},
    fetch: async (url, opts) => {
      fetches.push({ url, opts });
      if (url === '/surface/apps/assistant/run') {
        return {
          ok: true,
          status: 200,
          json: async () => ({
            reply_markdown: 'Ready to build and inspect.\n\n\x60\x60\x60text\ndoctor ok\n\x60\x60\x60',
            engine_used: 'instant',
            a2ui_cards: [{
              title: 'New World App Blueprint',
              subtitle: 'world/app-run/v1 + #apps',
              badge: 'guided',
              kpis: [
                { label: 'Active', value: '1', tone: 'ok' },
                { label: 'Warnings', value: '0', tone: 'neutral' },
              ],
              checklist: [
                { label: 'Backend endpoint', status: 'done', detail: 'approvalRoute' },
                { label: 'DOM-only UI', status: 'pending', detail: 'Zero innerHTML' },
              ],
              table: {
                columns: ['Layer', 'Contract'],
                rows: [['Backend', 'world/app-run/v1'], ['Frontend', 'DOM-only']],
              },
            }],
            actions: [{
              kind: 'cli_inspect',
              label: 'Run ailang-worldd doctor',
              description: 'Read-only health check',
              command: 'doctor',
            }],
          }),
        };
      }
      if (url === '/surface/apps/assistant/cli') {
        return {
          ok: true,
          status: 200,
          json: async () => ({
            schema: 'world/surface-assistant-cli/v1',
            result: {
              command: 'doctor',
              display: 'ailang-worldd doctor',
              ok: true,
              output: 'daemon: healthy\nprofiles: 3 loaded',
              duration_ms: 42,
            },
          }),
        };
      }
      return { ok: true, status: 200, json: async () => ({}) };
    },
  };

  const inst = api.initAssistantWorkbench(doc, win);

  // 1. Click "+ Build a new app" quick-prompt chip
  const buildChip = space.querySelector('#asw-chip-build-app');
  assert.ok(buildChip && buildChip.textContent === '+ Build a new app', '+ Build a new app chip rendered');
  buildChip.click();
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));

  // Verify A2UI card rendered DOM-only (title, KPIs, checklist, table)
  const a2uiCard = space.querySelector('.asw-a2ui-card');
  assert.ok(a2uiCard, 'inline A2UI card rendered');
  assert.equal(a2uiCard.querySelector('.asw-a2ui-title').textContent, 'New World App Blueprint');
  assert.equal(a2uiCard.findAll(n => String(n.className).includes('asw-a2ui-kpi ')).length, 2);
  assert.equal(a2uiCard.findAll(n => String(n.className).includes('asw-a2ui-check-item')).length, 2);
  assert.equal(a2uiCard.findAll(n => n.tagName === 'TD').length, 4);

  // Verify fenced code block rendered via <pre class="asw-md-pre">
  const mdPre = space.querySelector('.asw-md-pre');
  assert.ok(mdPre && mdPre.textContent.includes('doctor ok'), 'markdown code block rendered');

  // Verify a2uiCards persisted in localStorage
  const saved = JSON.parse(storageMap.get('world.assistant.messages.v1'));
  assert.equal(saved[1].a2uiCards.length, 1);
  assert.equal(saved[1].a2uiCards[0].title, 'New World App Blueprint');

  // 2. Click "Run check" on cli_inspect Action Card -> POST /surface/apps/assistant/cli -> inline collapsible <details>
  const runCheckBtn = space.findAll(n => n.tagName === 'BUTTON' && n.textContent === 'Run check')[0];
  assert.ok(runCheckBtn, 'cli_inspect Run check button rendered');
  runCheckBtn.click();
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));

  const cliCall = fetches.find(f => f.url === '/surface/apps/assistant/cli');
  assert.ok(cliCall, 'POST /surface/apps/assistant/cli called');
  assert.equal(cliCall.opts.credentials, 'omit');
  assert.equal(cliCall.opts.cache, 'no-store');
  assert.deepEqual(JSON.parse(cliCall.opts.body), { command: 'doctor' });

  const cliDetails = space.querySelector('.asw-cli-output');
  assert.ok(cliDetails && cliDetails.tagName === 'DETAILS' && cliDetails.open === true, 'collapsible details card rendered');
  const cliPre = space.querySelector('.asw-cli-pre');
  assert.ok(cliPre && cliPre.textContent.includes('daemon: healthy'), 'CLI output rendered in monospace pre');

  // 3. Per-app thread scoping: switching to BigQuery starts a clean app-scoped thread
  // without leaking global World history, and switching back restores World OS thread.
  inst.setDedicatedMode(false);
  win.location.hash = '#apps/bigquery';
  space.dataset = { activeApp: 'bigquery' };
  inst.syncThreadScope();
  assert.equal(inst.state.threadScope, 'bigquery');
  assert.equal(inst.state.turns.length, 0, 'fresh app thread must start clean without global history');

  inst.openWithPrompt('Improve BigQuery layout', true);
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));
  assert.ok(storageMap.has('world.assistant.messages.v1.bigquery'), 'BigQuery turns saved under app-scoped storage key');

  // Switch to Email -> separate fresh thread
  win.location.hash = '#apps/email';
  space.dataset = { activeApp: 'email' };
  inst.syncThreadScope();
  assert.equal(inst.state.threadScope, 'email');
  assert.equal(inst.state.turns.length, 0, 'Email thread isolated from BigQuery');

  // Switch back to BigQuery -> BigQuery thread restored
  win.location.hash = '#apps/bigquery';
  space.dataset = { activeApp: 'bigquery' };
  inst.syncThreadScope();
  assert.ok(inst.state.turns.length >= 2, 'BigQuery thread restored on return');

  // clearChat in BigQuery must NOT wipe the global World OS thread
  inst.clearChat();
  assert.equal(inst.state.turns.length, 0);
  win.location.hash = '#apps';
  space.dataset = {};
  inst.syncThreadScope();
  assert.equal(inst.state.threadScope, 'world');
  assert.ok(inst.state.turns.length >= 2, 'World OS thread preserved after clearing BigQuery thread');
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, assistantPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node assistant v2 slice B test failed: %v\n%s", err, out)
	}
}

func TestAssistantEpisodeLaunchLifecycleNode(t *testing.T) {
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
const vm = require('node:vm');

function makeNode(tag) {
  let _text = '';
  const n = {
    tagName: String(tag || 'DIV').toUpperCase(),
    id: '',
    className: '',
    get textContent() { return _text; },
    set textContent(v) { _text = String(v == null ? '' : v); this.children = []; },
    value: '',
    href: '',
    hidden: false,
    disabled: false,
    dataset: {},
    style: {},
    children: [],
    attrs: {},
    listeners: {},
    classList: {
      add() {},
      remove() {},
      toggle() {},
      contains() { return false; },
    },
    setAttribute(k, v) { this.attrs[k] = String(v); },
    getAttribute(k) { return this.attrs[k] || null; },
    append(...items) {
      for (const it of items) {
        if (it && typeof it === 'object') { it.parentNode = this; this.children.push(it); }
      }
    },
    appendChild(it) {
      if (it && typeof it === 'object') { it.parentNode = this; this.children.push(it); }
      return it;
    },
    removeChild(it) {
      this.children = this.children.filter(c => c !== it);
      return it;
    },
    addEventListener(ev, fn) {
      if (!this.listeners[ev]) this.listeners[ev] = [];
      this.listeners[ev].push(fn);
    },
    click() {
      for (const fn of (this.listeners.click || [])) fn({ preventDefault() {}, stopPropagation() {} });
    },
    findAll(pred) {
      const out = [];
      if (pred(this)) out.push(this);
      for (const c of this.children) {
        if (c && typeof c.findAll === 'function') out.push(...c.findAll(pred));
      }
      return out;
    },
    querySelector(sel) {
      if (sel.startsWith('#')) return this.findAll(x => x.id === sel.slice(1))[0] || null;
      if (sel.startsWith('.')) return this.findAll(x => String(x.className || '').split(/\s+/).includes(sel.slice(1)))[0] || null;
      return null;
    },
    querySelectorAll() { return []; },
  };
  return n;
}

const body = makeNode('BODY');
const space = makeNode('SECTION');
space.id = 'apps-space';
body.append(space);

const doc = {
  title: 'World',
  readyState: 'loading',
  body,
  addEventListener() {},
  createElement: (tag) => makeNode(tag),
  createTextNode: (t) => ({ nodeType: 3, textContent: String(t || '') }),
  getElementById: (id) => body.findAll(n => n.id === id)[0] || null,
  querySelector: (sel) => body.querySelector(sel),
  querySelectorAll: () => [],
};

const storageMap = new Map();
let launches = [];
let episodes = [];

const win = {
  location: { href: 'http://127.0.0.1:7644/surface#apps', pathname: '/surface', search: '', hash: '#apps' },
  innerWidth: 1440,
  innerHeight: 900,
  localStorage: {
    getItem: (k) => storageMap.has(k) ? storageMap.get(k) : null,
    setItem: (k, v) => storageMap.set(k, String(v)),
    removeItem: (k) => storageMap.delete(k),
  },
  addEventListener() {},
  setInterval() { return 1; },
  clearInterval() {},
  setTimeout() { return 1; },
  requestAnimationFrame(fn) { fn(); },
  fetch: async (url) => {
    if (url === '/surface/episode-launch') {
      // The daemon reserves the launch, then the episode is spawned asynchronously.
      launches = [{ launch_id: 'lnch-1', preset: 'ailang-world', task_sha256: 'sha256:aa', status: 'launching', running: true }];
      return {
        ok: true,
        status: 200,
        json: async () => ({ schema: 'world/surface-episode-launch/v1', status: 'launching', preset: 'ailang-world', launch_id: 'lnch-1', task_sha256: 'sha256:aa' }),
      };
    }
    if (url === '/surface/episode-launches.json') {
      return { ok: true, status: 200, json: async () => ({ launches, episodes }) };
    }
    return { ok: true, status: 200, json: async () => ({}) };
  },
};

const ctxObj = { window: win, document: doc, URLSearchParams, console, setTimeout, clearTimeout, setImmediate };
vm.runInNewContext(fs.readFileSync(process.argv[1], 'utf8'), ctxObj);
const api = ctxObj.WorldAssistantWorkbench;

(async () => {
  // Seed one assistant turn with an episode_launch Action Card.
  storageMap.set('world.assistant.messages.v1', JSON.stringify([
    { role: 'user', text: 'Make Recent App Runs scale', content: 'Make Recent App Runs scale' },
    {
      role: 'assistant',
      text: 'Launch a confined episode.',
      content: 'Launch a confined episode.',
      engine: 'agy',
      actions: [{ kind: 'episode_launch', label: 'Make Recent App Runs scale', preset: 'ailang-world', task: 'Add pagination' }],
    },
  ]));

  let inst = api.initAssistantWorkbench(doc, win);
  inst.openDrawer();
  await new Promise(r => setImmediate(r));

  // Click Launch -> async launch returns {status:"launching", preset:"ailang-world"} (no episode id yet).
  const launchBtn = body.findAll(n => n.tagName === 'BUTTON' && n.textContent === 'Launch')[0];
  assert.ok(launchBtn, 'Launch button rendered initially');
  launchBtn.click();
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));

  const action = () => inst.state.turns[1].actions[0];
  const buttons = (label) => body.findAll(n => n.tagName === 'BUTTON' && n.textContent === label).length;
  const link = (text) => body.findAll(n => n.tagName === 'A' && n.textContent.includes(text))[0];
  const other = { id: 'ailang-world-2612262299', preset: 'ailang-world', task_sha256: 'sha256:other', status: 'running' };
  assert.equal(action().launchId, 'lnch-1', 'keeps the server launch ID');
  assert.equal(buttons('Launch'), 0, 'no plain Launch while the launch is starting');

  // The server binds the launch to its episode. Another episode of the same preset is not ours.
  const ep = 'ailang-world-2612262306';
  episodes = [other, { id: ep, preset: 'ailang-world', task_sha256: 'sha256:aa', status: 'running' }];
  launches = [{ launch_id: 'lnch-1', episode_id: ep, preset: 'ailang-world', task_sha256: 'sha256:aa', status: 'running', running: true }];
  await inst.loadHealth();
  assert.equal(action().launchedEpisode, ep, 'bound the episode ID the server reported');
  assert.equal(buttons('Launch') + buttons('Run again'), 0, 'no launch button while working');
  assert.equal(link('Open episode').href, '#review/' + ep);

  // A reload keeps the card working: the browser stores the launch ID, never a status.
  const stored = JSON.parse(storageMap.get('world.assistant.messages.v1'))[1].actions[0];
  assert.equal(stored.launchId, 'lnch-1');
  assert.equal('launchState' in stored || '_inflightLaunch' in stored, false, 'no status in browser storage');
  body.children = [space];
  inst = api.initAssistantWorkbench(doc, win);
  inst.openDrawer();
  await inst.loadHealth();
  assert.equal(buttons('Launch') + buttons('Run again'), 0, 'no launch button after a reload');
  assert.equal(link('Open episode').href, '#review/' + ep);

  // The server reports the end.
  episodes = [other];
  launches = [{ launch_id: 'lnch-1', episode_id: ep, preset: 'ailang-world', task_sha256: 'sha256:aa', status: 'awaiting_review', running: false }];
  await inst.loadHealth();
  assert.ok(buttons('Run again') > 0, 'Run again once the episode has ended');
  assert.equal(link('Review & finish PR').href, '#review/' + ep);

  // A card that was never launched is not working, even while its preset is busy. An old
  // stored card that claims to be working is not believed either.
  inst.state.turns[1].actions = [{ kind: 'episode_launch', label: 'New', preset: 'ailang-world', task: 'New work', task_sha256: 'sha256:new', launchState: 'working' }];
  episodes = [other];
  launches = [];
  await inst.loadHealth();
  assert.ok(buttons('Launch') > 0, 'an unlaunched card offers Launch');
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, assistantPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node episode launch lifecycle test failed: %v\n%s", err, out)
	}
}

func TestAssistantWorkbenchDuplicateLaunchRefusalAndLaunchAnyway(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable locally")
	}
	assistantPath, err := filepath.Abs(filepath.Join("app", "assistant-workbench.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');

function makeNode(tag) {
  let _text = '';
  const n = {
    tagName: String(tag || 'DIV').toUpperCase(),
    id: '',
    className: '',
    get textContent() { return _text; },
    set textContent(v) { _text = String(v == null ? '' : v); this.children = []; },
    value: '',
    href: '',
    hidden: false,
    disabled: false,
    dataset: {},
    style: {},
    children: [],
    attrs: {},
    listeners: {},
    classList: {
      add() {},
      remove() {},
      toggle() {},
      contains() { return false; },
    },
    setAttribute(k, v) { this.attrs[k] = String(v); },
    getAttribute(k) { return this.attrs[k] || null; },
    append(...items) {
      for (const it of items) {
        if (it && typeof it === 'object') { it.parentNode = this; this.children.push(it); }
      }
    },
    appendChild(it) {
      if (it && typeof it === 'object') { it.parentNode = this; this.children.push(it); }
      return it;
    },
    removeChild(it) {
      this.children = this.children.filter(c => c !== it);
      return it;
    },
    addEventListener(ev, fn) {
      if (!this.listeners[ev]) this.listeners[ev] = [];
      this.listeners[ev].push(fn);
    },
    click() {
      for (const fn of (this.listeners.click || [])) fn({ preventDefault() {}, stopPropagation() {} });
    },
    findAll(pred) {
      const out = [];
      if (pred(this)) out.push(this);
      for (const c of this.children) {
        if (c && typeof c.findAll === 'function') out.push(...c.findAll(pred));
      }
      return out;
    },
    querySelector(sel) {
      if (sel.startsWith('#')) return this.findAll(x => x.id === sel.slice(1))[0] || null;
      if (sel.startsWith('.')) return this.findAll(x => String(x.className || '').split(/\s+/).includes(sel.slice(1)))[0] || null;
      return null;
    },
    querySelectorAll() { return []; },
  };
  return n;
}

const body = makeNode('BODY');
const space = makeNode('SECTION');
space.id = 'apps-space';
body.append(space);

const doc = {
  title: 'World',
  readyState: 'loading',
  body,
  addEventListener() {},
  createElement: (tag) => makeNode(tag),
  createTextNode: (t) => ({ nodeType: 3, textContent: String(t || '') }),
  getElementById: (id) => body.findAll(n => n.id === id)[0] || null,
  querySelector: (sel) => body.querySelector(sel),
  querySelectorAll: () => [],
};

const storageMap = new Map();
const launchPayloads = [];
let activeEpisodes = ['ailang-world-2612262306'];

const win = {
  location: { href: 'http://127.0.0.1:7644/surface#apps', pathname: '/surface', search: '', hash: '#apps' },
  innerWidth: 1440,
  innerHeight: 900,
  localStorage: {
    getItem: (k) => storageMap.has(k) ? storageMap.get(k) : null,
    setItem: (k, v) => storageMap.set(k, String(v)),
    removeItem: (k) => storageMap.delete(k),
  },
  addEventListener() {},
  setInterval() { return 1; },
  clearInterval() {},
  setTimeout() { return 1; },
  requestAnimationFrame(fn) { fn(); },
  fetch: async (url, init) => {
    if (url === '/surface/episode-launch') {
      const payload = JSON.parse(String((init && init.body) || '{}'));
      launchPayloads.push(payload);
      if (!payload.confirm_duplicate) {
        return {
          ok: false,
          status: 409,
          json: async () => ({
            v: 1,
            error: 'DuplicateEpisodeRunning',
            reason: 'episode ailang-world-2612262306 for preset "ailang-world" with the same task is already running',
            running_episode: 'ailang-world-2612262306',
            preset: 'ailang-world',
          }),
        };
      }
      activeEpisodes.push('ailang-world-2612262399');
      return {
        ok: true,
        status: 202,
        json: async () => ({
          schema: 'world/surface-episode-launch/v1',
          status: 'launched',
          preset: 'ailang-world',
          episode: 'ailang-world-2612262399',
          launch_id: 'lnch-2',
        }),
      };
    }
    if (url === '/v1/health') {
      return {
        ok: true,
        status: 200,
        json: async () => ({
          status: 'ok',
          active: { in_flight: 0, sessions: activeEpisodes.map(ep => ({ episode: ep, last_call_unix: 1 })) },
        }),
      };
    }
    return { ok: true, status: 200, json: async () => ({}) };
  },
};

const ctxObj = { window: win, document: doc, URLSearchParams, console, setTimeout, clearTimeout, setImmediate };
vm.runInNewContext(fs.readFileSync(process.argv[1], 'utf8'), ctxObj);
const api = ctxObj.WorldAssistantWorkbench;

(async () => {
  storageMap.set('world.assistant.messages.v1', JSON.stringify([
    { role: 'user', text: 'Run task', content: 'Run task' },
    {
      role: 'assistant',
      text: 'Ready to launch.',
      content: 'Ready to launch.',
      engine: 'agy',
      actions: [{ kind: 'episode_launch', label: 'Fix duplicate guard', preset: 'ailang-world', task: 'Fix duplicate guard' }],
    },
  ]));

  const inst = api.initAssistantWorkbench(doc, win);
  inst.openDrawer();
  await new Promise(r => setImmediate(r));

  const launchBtn = body.findAll(n => n.tagName === 'BUTTON' && n.textContent === 'Launch')[0];
  assert.ok(launchBtn, 'Launch button rendered');
  launchBtn.click();
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));

  assert.equal(launchPayloads.length, 1, 'initial launch POST sent');
  assert.equal(Boolean(launchPayloads[0].confirm_duplicate), false, 'initial POST does not set confirm_duplicate');

  // Refusal message, link to running episode, and separate Launch anyway control must be shown.
  const errStatus = body.findAll(n => n.className && n.className.includes('is-err') && n.textContent.includes('already running'))[0];
  assert.ok(errStatus, 'duplicate refusal message shown');
  const runningLink = body.findAll(n => n.tagName === 'A' && n.href === '#review/ailang-world-2612262306')[0];
  assert.ok(runningLink, 'link to running episode #review/ailang-world-2612262306 rendered');
  const anywayBtn = body.findAll(n => n.tagName === 'BUTTON' && n.textContent === 'Launch anyway')[0];
  assert.ok(anywayBtn, 'separate Launch anyway button rendered');

  // Clicking Launch anyway sends confirm_duplicate: true and binds the newly launched episode.
  anywayBtn.click();
  await new Promise(r => setImmediate(r));
  await new Promise(r => setImmediate(r));

  assert.equal(launchPayloads.length, 2, 'second launch POST sent on Launch anyway');
  assert.equal(launchPayloads[1].confirm_duplicate, true, 'Launch anyway sets confirm_duplicate: true');
  const action = inst.state.turns[1].actions[0];
  assert.equal(action.launchId, 'lnch-2', 'keeps the confirmed launch ID');
  assert.ok(body.findAll(n => n.tagName === 'A' && n.href === '#review/ailang-world-2612262399')[0], 'the card links to the new episode');
  assert.equal(body.findAll(n => n.tagName === 'BUTTON' && n.textContent === 'Launch').length, 0, 'the card is working');
  assert.equal(action.launchedEpisode, 'ailang-world-2612262399', 'binds new episode ID');
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, assistantPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node duplicate launch refusal test failed: %v\n%s", err, out)
	}
}
