package surfacepage

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestComposerAssetsSafetyAndCSP(t *testing.T) {
	src := string(composerScript)
	if len(src) == 0 {
		t.Fatal("composerScript is empty")
	}

	// Verify zero innerHTML or unsafe HTML sink usage in composer.js.
	for _, forbidden := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write"} {
		if strings.Contains(src, forbidden) {
			t.Fatalf("composer.js must not use %q (CSP / XSS safety)", forbidden)
		}
	}

	// Verify zero external network URLs (ignoring the standard W3C SVG namespace URI).
	urlRe := regexp.MustCompile(`https?://[^\s"'` + "`" + `)]+`)
	for _, match := range urlRe.FindAllString(src, -1) {
		if match == "http://www.w3.org/2000/svg" {
			continue
		}
		t.Fatalf("composer.js must not contain external URL %q", match)
	}

	// Verify composerScript is embedded in AppScript and styles are in AppStyle & AppShell.
	if !bytes.Contains(AppScript, []byte("draft-voice-mic")) {
		t.Fatal("AppScript missing composer voice mic wiring")
	}
	if !bytes.Contains(AppScript, []byte("draft-preview-card")) {
		t.Fatal("AppScript missing composer launch preview card wiring")
	}
	if !bytes.Contains(AppScript, []byte("draft-assistant-strip")) {
		t.Fatal("AppScript missing World Assistant context strip wiring")
	}
	if !bytes.Contains(AppScript, []byte("draft-agent-select")) {
		t.Fatal("AppScript missing review Agent selector wiring")
	}
	if !bytes.Contains(AppScript, []byte("draft-model-input")) {
		t.Fatal("AppScript missing review Model input wiring")
	}
	if !bytes.Contains(AppScript, []byte("fix-ui-issue")) {
		t.Fatal("AppScript missing Fix UI issue starter template")
	}
	for _, cssToken := range []string{
		".draft-voice-btn",
		".draft-voice-indicator",
		".draft-templates",
		".draft-suggestions",
		".draft-preview-card",
		".draft-allowance-badge",
		".draft-assistant-strip",
		".draft-assistant-health",
		".draft-assistant-intent",
		".draft-launch-overrides",
	} {
		if !bytes.Contains(AppStyle, []byte(cssToken)) {
			t.Fatalf("AppStyle missing %q", cssToken)
		}
		if !bytes.Contains(AppShell, []byte(cssToken)) {
			t.Fatalf("AppShell missing inlined style %q", cssToken)
		}
	}
}

func TestComposerVoiceAndConfiguratorBehavior(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is required for the composer voice/configurator behavior test")
	}
	script, err := filepath.Abs(filepath.Join("app", "composer.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, node, "-e", composerVoiceHarness, script).CombinedOutput()
	if err != nil {
		t.Fatalf("composer voice/configurator harness failed: %v\n%s", err, out)
	}
}

const composerVoiceHarness = `
const assert = require('node:assert/strict');
const composer = require(process.argv[1]);

// 1. Starter templates & non-destructive template application.
assert.equal(composer.STARTER_TEMPLATES.length, 5);
assert.deepEqual(
  composer.STARTER_TEMPLATES.map(t => t.label),
  ['Feature PR', 'Bug fix + test', 'Design review', 'Package swarm', 'Fix UI issue']
);
const featureTpl = composer.STARTER_TEMPLATES[0].template;
const bugTpl = composer.STARTER_TEMPLATES[1].template;
assert.equal(composer.applyTemplateText('', featureTpl), featureTpl);
assert.equal(composer.applyTemplateText(featureTpl, bugTpl), bugTpl);
const preserved = composer.applyTemplateText('Fix cursor polling', featureTpl);
assert(preserved.includes('Goal:\nFix cursor polling'), 'existing user text is preserved when picking a template');

// 2. Standing allowance status calculation.
const futureExp = Math.floor(Date.now() / 1000) + 3600;
const allowances = [
  { allowance_id: 'al-1', preset_name: 'ailang-world-agy', max_per_day: 10, draws_today: 6, expires_at: futureExp },
  { allowance_id: 'al-2', preset_name: 'ailang-world-exhausted', max_per_day: 5, draws_today: 5, expires_at: futureExp },
  { allowance_id: 'al-3', preset_name: 'expired-preset', max_per_day: 10, draws_today: 0, expires_at: 1000 },
];
const okAl = composer.allowanceStatus('ailang-world-agy', allowances);
assert.equal(okAl.covered, true);
assert.equal(okAl.tone, 'ok');
assert.equal(okAl.remaining, 4);
assert.equal(okAl.label, 'Covered by standing allowance · 4 left today');

const warnAl = composer.allowanceStatus('ailang-world-exhausted', allowances);
assert.equal(warnAl.covered, false);
assert.equal(warnAl.tone, 'warn');
assert(warnAl.label.includes('Daily allowance used (5/5)'));
assert(warnAl.label.includes('Requires Passkey approval'));

const noneAl = composer.allowanceStatus('ple-run', allowances);
assert.equal(noneAl.covered, false);
assert.equal(noneAl.tone, 'neutral');
assert.equal(noneAl.label, 'Requires Passkey approval');

const expAl = composer.allowanceStatus('expired-preset', allowances);
assert.equal(expAl.covered, false);

// 3. Intent parsing against live presets, repos, apps, and allowances.
const presets = composer.mergeLivePresets(
  [
    {
      name: 'ailang-world-agy',
      repo: 'sunholo-data/ailang-world',
      base: 'dev',
      commit: '769c8b81234',
      host: 'agy',
      seconds: 3600,
      profile: 'ailang-world',
      grants: [{ Effect: 'Workspace.Read', Scope: 'worktree', Budget: 5000 }],
    },
  ],
  [
    {
      name: 'ple-run',
      repo: 'sunholo-data/ailang',
      base: 'dev',
      agent: 'claude',
      profile: 'benchmark',
      ttl_s: 1800,
      grants_count: 4,
    },
  ]
);
assert.equal(presets.length, 2);

const repos = [
  { id: 'ailang-world', repo: 'sunholo-data/ailang-world', base: 'dev', commit: '769c8b8' },
  { id: 'ailang', repo: 'sunholo-data/ailang', base: 'dev', commit: 'abc1234' },
];

const intent1 = composer.parseIntent('Run an agy episode on ailang-world to add cursor polling', {
  presets, repos, apps: [], allowances,
});
assert.equal(intent1.host, 'agy');
assert.equal(intent1.repo.id, 'ailang-world');
assert.equal(intent1.preset.name, 'ailang-world-agy');
assert.equal(intent1.allowance.covered, true);
assert.equal(intent1.allowance.remaining, 4);

const intent2 = composer.parseIntent('Use ple-run to benchmark the new parser', {
  presets, repos, apps: [], allowances,
});
assert.equal(intent2.preset.name, 'ple-run');
assert.equal(intent2.repo.id, 'ailang');
assert.equal(intent2.allowance.covered, false);

// 4. Readback summary text formatting.
const spoken = composer.buildReadbackText({
  mode: 'preset',
  repo: 'ailang-world',
  preset: 'ailang-world-agy',
  agent: 'Antigravity (agy)',
  model: '',
  minutes: 60,
  grantsText: '1 grants · Read files',
  allowanceLabel: 'Covered by standing allowance · 4 left today',
});
assert(spoken.includes('ailang-world'));
assert(spoken.includes('ailang-world-agy'));
assert(spoken.includes('Antigravity (agy)'));
assert(spoken.includes('Covered by standing allowance, 4 left today'));
assert(!spoken.includes('·'), 'readback replaces middots with natural pauses');

// 5. Strict zero-innerHTML DOM harness for mountComposer.
function createMockDOM(catalogData) {
  const byIdMap = new Map();
  function makeNode(tag, id = '') {
    const listeners = new Map();
    const node = {
      tagName: tag.toUpperCase(),
      id,
      className: '',
      textContent: '',
      value: '',
      placeholder: '',
      title: '',
      type: '',
      name: '',
      checked: false,
      disabled: false,
      hidden: false,
      open: false,
      dataset: {},
      attrs: {},
      children: [],
      parentElement: null,
      get firstChild() { return this.children[0] || null; },
      get nextSibling() {
        if (!this.parentElement) return null;
        const idx = this.parentElement.children.indexOf(this);
        return idx >= 0 ? (this.parentElement.children[idx + 1] || null) : null;
      },
      setAttribute(k, v) { this.attrs[k] = String(v); },
      getAttribute(k) { return this.attrs[k]; },
      append(...nodes) {
        for (const n of nodes) {
          if (!n) continue;
          if (n.parentElement) {
            const i = n.parentElement.children.indexOf(n);
            if (i >= 0) n.parentElement.children.splice(i, 1);
          }
          n.parentElement = this;
          this.children.push(n);
          registerTree(n);
        }
      },
      insertBefore(newNode, refNode) {
        if (newNode.parentElement) {
          const oldIdx = newNode.parentElement.children.indexOf(newNode);
          if (oldIdx >= 0) newNode.parentElement.children.splice(oldIdx, 1);
        }
        newNode.parentElement = this;
        const idx = refNode ? this.children.indexOf(refNode) : -1;
        if (idx >= 0) this.children.splice(idx, 0, newNode);
        else this.children.push(newNode);
        registerTree(newNode);
        return newNode;
      },
      replaceChildren(...nodes) {
        for (const c of this.children) c.parentElement = null;
        this.children = [];
        this.append(...nodes);
      },
      addEventListener(type, fn) {
        if (!listeners.has(type)) listeners.set(type, []);
        listeners.get(type).push(fn);
      },
      dispatch(type, evt = {}) {
        for (const fn of listeners.get(type) || []) fn(evt);
        if (type === 'click' && typeof this.onclick === 'function') this.onclick(evt);
        if (type === 'input' && typeof this.oninput === 'function') this.oninput(evt);
      },
      querySelector(sel) {
        if (sel === 'label[for="draft-task"]') return findNode(this, n => n.tagName === 'LABEL' && n.attrs.for === 'draft-task');
        return null;
      },
      setCustomValidity() {},
      reportValidity() { return true; },
      focus() {},
      showModal() { this.open = true; },
      close() { this.open = false; this.dispatch('close'); },
    };
    Object.defineProperty(node, 'innerHTML', {
      get() { throw new Error('innerHTML read forbidden'); },
      set() { throw new Error('innerHTML set forbidden'); },
    });
    if (id) byIdMap.set(id, node);
    return node;
  }
  function registerTree(n) {
    if (n && n.id) byIdMap.set(n.id, n);
    for (const c of n?.children || []) registerTree(c);
  }
  function findNode(root, pred) {
    if (pred(root)) return root;
    for (const c of root.children || []) {
      const hit = findNode(c, pred);
      if (hit) return hit;
    }
    return null;
  }
  function collectText(node) {
    let out = node.textContent || '';
    for (const c of node.children || []) out += ' ' + collectText(c);
    return out.trim();
  }

  const dialog = makeNode('dialog', 'episode-draft');
  dialog.dataset.catalog = JSON.stringify(catalogData);
  const openBtn = makeNode('button', 'compose-btn');
  const closeBtn = makeNode('button', 'draft-close');
  const title = makeNode('h1', 'draft-title');
  const parentSpan = makeNode('span', 'draft-parent');
  const form = makeNode('form', 'draft-form');
  const review = makeNode('section', 'draft-review');
  review.hidden = true;
  const modeTabs = makeNode('div', 'draft-mode-tabs');
  const modeAppBtn = makeNode('button', 'draft-mode-app');
  const modePresetBtn = makeNode('button', 'draft-mode-preset');
  const modeAppCount = makeNode('span', 'draft-mode-app-count');
  const leftSec = makeNode('section');
  const appsFieldset = makeNode('fieldset', 'draft-apps-fieldset');
  const appsArea = makeNode('div', 'draft-apps');
  const taskLabel = makeNode('label');
  taskLabel.setAttribute('for', 'draft-task');
  taskLabel.textContent = 'What should the agent accomplish?';
  const task = makeNode('textarea', 'draft-task');
  const reposArea = makeNode('div', 'draft-repos');
  const presetsFieldset = makeNode('fieldset', 'draft-presets-fieldset');
  const presetsArea = makeNode('div', 'draft-presets');
  leftSec.append(appsFieldset, taskLabel, task, reposArea, presetsFieldset);
  presetsFieldset.append(presetsArea);

  const rightSec = makeNode('section');
  const authorityHeading = makeNode('h2');
  authorityHeading.textContent = 'Agent authority';
  const authorityArea = makeNode('div', 'draft-authority');
  const hostsArea = makeNode('div', 'draft-hosts');
  const model = makeNode('input', 'draft-model');
  const ttl = makeNode('input', 'draft-ttl');
  rightSec.append(authorityHeading, authorityArea, hostsArea, model, ttl);

  form.append(modeTabs, leftSec, rightSec);
  dialog.append(closeBtn, title, parentSpan, form, review);

  const doc = {
    getElementById(id) { return byIdMap.get(id) || null; },
    createElement(tag) { return makeNode(tag); },
    createElementNS(_ns, tag) { return makeNode(tag); },
  };
  return { doc, dialog, form, task, openBtn, closeBtn, findNode, collectText };
}

// 5a. Graceful fallback when SpeechRecognition & speechSynthesis are unavailable.
{
  const dom = createMockDOM(presets);
  const win = {};
  composer.mountComposer(dom.doc, win);
  const micBtn = dom.doc.getElementById('draft-voice-mic');
  const readBtn = dom.doc.getElementById('draft-voice-readback');
  assert(micBtn, 'Mic button mounted');
  assert.equal(micBtn.disabled, true, 'Mic button disabled when SpeechRecognition unavailable');
  assert(micBtn.title.includes('not supported'), 'Mic button has fallback tooltip');
  assert(readBtn, 'Read back button mounted');
  assert.equal(readBtn.disabled, true, 'Read back button disabled when speechSynthesis unavailable');
}

// 5b. Full voice recognition, readback toggle, starter templates, smart suggestions, and allowance badge.
{
  const dom = createMockDOM(presets);
  const spokenUtterances = [];
  let cancelCount = 0;
  let activeRec = null;

  class MockSpeechRecognition {
    constructor() { activeRec = this; }
    start() { this.onstart && this.onstart(); }
    stop() { this.onend && this.onend(); }
  }
  class MockUtterance {
    constructor(t) { this.text = t; this.rate = 1; }
  }

  const win = {
    navigator: { language: 'en-US' },
    SpeechRecognition: MockSpeechRecognition,
    SpeechSynthesisUtterance: MockUtterance,
    speechSynthesis: {
      speak(u) { spokenUtterances.push(u.text); },
      cancel() { cancelCount++; },
    },
  };

  const api = composer.mountComposer(dom.doc, win);
  api.setLiveSurfaceData({ presets, allowances });

  const micBtn = dom.doc.getElementById('draft-voice-mic');
  const readBtn = dom.doc.getElementById('draft-voice-readback');
  const voiceStatus = dom.doc.getElementById('draft-voice-status');
  const previewCard = dom.doc.getElementById('draft-preview-card');
  const badge = dom.doc.getElementById('draft-allowance-badge');

  assert.equal(micBtn.disabled, false);
  assert.equal(readBtn.disabled, false);
  assert.equal(readBtn.getAttribute('aria-pressed'), 'false', 'Read back is off by default');
  assert.equal(spokenUtterances.length, 0, 'Nothing spoken until user enables Read back');
  assert.equal(badge.textContent, 'Covered by standing allowance · 4 left today');
  assert.equal(badge.dataset.allowanceTone, 'ok');

  // Start listening -> interim -> final transcript -> smart suggestion for ple-run.
  micBtn.dispatch('click');
  assert.equal(micBtn.getAttribute('aria-pressed'), 'true');
  assert.equal(voiceStatus.hidden, false, 'Live listening indicator visible');

  activeRec.onresult({
    resultIndex: 0,
    results: [{ isFinal: false, 0: { transcript: 'Use ple-run' } }],
  });
  assert(dom.collectText(voiceStatus).includes('Use ple-run'), 'interim transcript shown calmly');

  activeRec.onresult({
    resultIndex: 0,
    results: [{ isFinal: true, 0: { transcript: 'Use ple-run to benchmark the parser' } }],
  });
  assert.equal(dom.task.value, 'Use ple-run to benchmark the parser');

  const suggestionsBar = dom.doc.getElementById('draft-suggestions');
  assert.equal(suggestionsBar.hidden, false, 'Smart suggestions bar shown for matched intent');
  const pleChip = suggestionsBar.children.find(c => c.textContent.includes('Preset: ple-run'));
  assert(pleChip, 'Preset suggestion chip rendered');
  pleChip.dispatch('click');

  const updatedBadge = dom.doc.getElementById('draft-allowance-badge');
  assert.equal(updatedBadge.textContent, 'Requires Passkey approval');
  assert.equal(updatedBadge.dataset.allowanceTone, 'neutral');
  assert(dom.collectText(previewCard).includes('ple-run'), 'Preview card reflects applied preset');

  // Toggle Read back ON -> calmly speaks summary.
  readBtn.dispatch('click');
  assert.equal(readBtn.getAttribute('aria-pressed'), 'true');
  assert.equal(spokenUtterances.length, 1);
  assert(spokenUtterances[0].includes('ple-run'));
  assert(spokenUtterances[0].includes('Requires Passkey approval'));

  // Closing dialog stops speech & listening cleanly.
  dom.closeBtn.dispatch('click');
  assert(cancelCount >= 2, 'speechSynthesis.cancel called on dialog close');
  assert.equal(micBtn.getAttribute('aria-pressed'), 'false');

  // Starter template chip fills brief.
  const templatesBar = dom.doc.getElementById('draft-templates');
  const bugChip = templatesBar.children.find(c => c.dataset?.templateId === 'bug-fix');
  assert(bugChip, 'Bug fix + test starter chip present');
  dom.task.value = '';
  bugChip.dispatch('click');
  assert(dom.task.value.includes('Regression test:'), 'Starter chip fills structured brief');
}

// 5c. Pure-UI Launch button calls POST /surface/episode-launch with credentials: 'omit'
// and displays calm inline status on 202 Accepted and 403 allowance refusal with /surface/repos link.
(async () => {
  const calls = [];
  let nextResponse = {
    ok: true,
    status: 202,
    async json() {
      return { schema: 'world/surface-episode-launch/v1', status: 'launched', preset: 'ailang-world-agy', task_file: '/tmp/t.md' };
    },
  };
  const dom = createMockDOM(presets);
  const win = {
    async fetch(url, init) {
      calls.push({ url, init });
      return nextResponse;
    },
  };
  const api = composer.mountComposer(dom.doc, win);
  api.setLiveSurfaceData({ presets, allowances });

  dom.task.value = 'Add unit tests for pure-UI launch';
  dom.form.onsubmit({ preventDefault() {} });

  const launchBtn = dom.doc.getElementById('draft-launch-btn');
  const launchStatus = dom.doc.getElementById('draft-launch-status');
  assert(launchBtn, 'Launch episode button rendered in review view');
  assert(launchStatus, 'Launch status container rendered');
  assert.equal(launchStatus.hidden, true);

  await launchBtn.onclick();
  assert.equal(calls.length, 1);
  assert.equal(calls[0].url, '/surface/episode-launch');
  assert.equal(calls[0].init.method, 'POST');
  assert.equal(calls[0].init.credentials, 'omit');
  assert.equal(calls[0].init.cache, 'no-store');
  assert.equal(calls[0].init.headers['Content-Type'], 'application/json');
  const sent = JSON.parse(calls[0].init.body);
  assert.equal(sent.preset, 'ailang-world-agy');
  assert.equal(sent.task, 'Add unit tests for pure-UI launch');
  assert.equal(sent.agent, 'agy');
  assert.equal(launchStatus.hidden, false);
  assert.equal(launchStatus.dataset.tone, 'ok');
  assert(dom.collectText(launchStatus).includes('Launched! Appearing on Heads shortly'));

  // 403 exhausted allowance shows error + link to /surface/repos.
  nextResponse = {
    ok: false,
    status: 403,
    async json() {
      return { v: 1, error: 'AllowanceExhausted', reason: 'daily standing allowance is exhausted; renew at /surface/repos' };
    },
  };
  dom.form.onsubmit({ preventDefault() {} });
  const launchBtn2 = dom.doc.getElementById('draft-launch-btn');
  const launchStatus2 = dom.doc.getElementById('draft-launch-status');
  await launchBtn2.onclick();
  assert.equal(launchStatus2.dataset.tone, 'error');
  assert(dom.collectText(launchStatus2).includes('daily standing allowance is exhausted'));
  const reposLink = dom.findNode(launchStatus2, n => n.tagName === 'A' && n.getAttribute('href') === '/surface/repos');
  assert(reposLink, '403 refusal renders a link to /surface/repos');
  assert.equal(launchBtn2.disabled, false, 'Launch button re-enabled after error');

  // 5d. World Assistant context strip (directory, health badge, and app/connector intent routing)
  // with credentials: 'omit' and zero innerHTML.
  const assistantCalls = [];
  let resourcesPayload = {
    schema: 'world/surface-resources/v1',
    total_bytes: 1024,
    warnings: [],
    recent_ui_errors: [],
  };
  const directoryPayload = {
    schema: 'world/surface-directory/v1',
    apps: [
      {
        name: 'docparse-convert',
        title: 'Convert documents',
        description: 'Parse and convert PDF, DOCX, and PPTX documents to clean markdown.',
        version: 1,
        launchable: true,
        valid: true,
        agent: 'agy',
      },
      {
        name: 'world-assistant',
        title: 'World OS Assistant',
        description: 'Calm voice, text, and file front door.',
        version: 1,
        launchable: true,
        valid: true,
        agent: 'agy',
      },
    ],
    connectors: [
      { name: 'ailang-messages', transport: 'ailang-messages', tool_count: 3, tools: ['list_inboxes', 'list_messages', 'read_message'] },
      { name: 'github-read', transport: 'gh-read', tool_count: 2, tools: ['get_issue', 'list_issues'] },
    ],
    packages: [
      { name: 'sunholo/docparse', version: '0.4.0' },
      { name: 'sunholo/world-ui', version: '0.1.0' },
      { name: 'sunholo/verify', version: '0.2.0' },
    ],
  };

  const dom2 = createMockDOM(presets);
  const win2 = {
    async fetch(url, init) {
      assistantCalls.push({ url, init });
      if (url === '/surface/directory.json') {
        return { ok: true, status: 200, async json() { return directoryPayload; } };
      }
      if (url === '/surface/resources.json') {
        return { ok: true, status: 200, async json() { return resourcesPayload; } };
      }
      if (url === '/surface/presets.json') {
        return { ok: true, status: 200, async json() { return { presets }; } };
      }
      if (url === '/surface/allowances.json') {
        return { ok: true, status: 200, async json() { return { allowances }; } };
      }
      return { ok: false, status: 404, async json() { return {}; } };
    },
  };
  const api2 = composer.mountComposer(dom2.doc, win2);
  await api2.refreshLiveSurfaceData();

  const dirFetch = assistantCalls.find(c => c.url === '/surface/directory.json');
  const resFetch = assistantCalls.find(c => c.url === '/surface/resources.json');
  assert(dirFetch, '/surface/directory.json fetched');
  assert.equal(dirFetch.init.credentials, 'omit', 'directory fetch uses credentials: omit');
  assert.equal(dirFetch.init.cache, 'no-store', 'directory fetch uses cache: no-store');
  assert(resFetch, '/surface/resources.json fetched');
  assert.equal(resFetch.init.credentials, 'omit', 'resources fetch uses credentials: omit');
  assert.equal(resFetch.init.cache, 'no-store', 'resources fetch uses cache: no-store');

  const strip = dom2.doc.getElementById('draft-assistant-strip');
  const counts = dom2.doc.getElementById('draft-assistant-counts');
  const healthOk = dom2.doc.getElementById('draft-assistant-health');
  assert(strip && strip.hidden === false, 'World Assistant context strip visible');
  assert(counts.textContent.includes('2 World Apps'), 'App count rendered');
  assert(counts.textContent.includes('2 connectors'), 'Connector count rendered');
  assert(counts.textContent.includes('3 packages'), 'Package count rendered');
  assert(dom2.collectText(strip).includes('ailang-messages'), 'ailang-messages pill rendered');
  assert(dom2.collectText(strip).includes('github-read'), 'github-read pill rendered');
  assert.equal(healthOk.textContent, 'System healthy');
  assert.equal(healthOk.dataset.healthTone, 'ok');

  // Warning + UI error state renders warning pill linking to /surface/repos.
  resourcesPayload = {
    schema: 'world/surface-resources/v1',
    total_bytes: 12 * 1024 * 1024 * 1024,
    warnings: ['world.db is 1.2 GiB'],
    recent_ui_errors: [{ kind: 'fetch', message: 'timeout' }],
  };
  await api2.refreshLiveSurfaceData();
  const healthWarn = dom2.doc.getElementById('draft-assistant-health');
  assert.equal(healthWarn.tagName, 'A', 'Warning health badge is a link');
  assert.equal(healthWarn.getAttribute('href'), '/surface/repos');
  assert.equal(healthWarn.textContent, '2 UI/storage notices');
  assert.equal(healthWarn.dataset.healthTone, 'warn');

  // Intent matching: World App by title/summary keywords + 1-click switch.
  dom2.task.value = 'Convert these PDF documents to markdown';
  dom2.task.dispatch('input');
  const intentBanner = dom2.doc.getElementById('draft-assistant-intent');
  assert.equal(intentBanner.hidden, false, 'Intent banner visible for app match');
  assert(dom2.collectText(intentBanner).includes('Matches World App: Convert documents'));
  const switchBtn = dom2.doc.getElementById('draft-assistant-switch-app');
  assert(switchBtn, '1-click switch to app button rendered');
  switchBtn.dispatch('click');
  assert.equal(api2.getSummary().mode, 'app', 'Clicking switch button activates app mode');
  assert.equal(api2.getSummary().appTitle, 'Convert documents', 'Clicking switch button selects matched app');

  // Intent matching: ailang-messages connector.
  dom2.task.value = 'Check my unread messages in the mission-world inbox';
  dom2.task.dispatch('input');
  assert.equal(intentBanner.hidden, false, 'Intent banner visible for ailang-messages');
  assert(dom2.collectText(intentBanner).includes('Available MCP connector: ailang-messages'));

  // Intent matching: github-read connector.
  dom2.task.value = 'Summarize open GitHub issues on this repo';
  dom2.task.dispatch('input');
  assert.equal(intentBanner.hidden, false, 'Intent banner visible for github-read');
  assert(dom2.collectText(intentBanner).includes('Available MCP connector: github-read'));

  // 5e. Review Agent + Model override selectors propagate into POST /surface/episode-launch.
  const overrideCalls = [];
  const dom3 = createMockDOM(presets);
  const win3 = {
    location: { pathname: '/surface', hash: '#heads' },
    async fetch(url, init) {
      overrideCalls.push({ url, init });
      return {
        ok: true,
        status: 202,
        async json() {
          return { schema: 'world/surface-episode-launch/v1', status: 'launched', preset: 'ailang-world-agy' };
        },
      };
    },
  };
  const api3 = composer.mountComposer(dom3.doc, win3);
  api3.setLiveSurfaceData({
    presets: [
      {
        name: 'ailang-world-agy',
        repo: 'sunholo-data/ailang-world',
        base: 'dev',
        agent: 'agy',
        model: 'gemini-2.5-pro',
        ttl_s: 3600,
      },
    ],
    allowances,
    resources: {
      schema: 'world/surface-resources/v1',
      warnings: ['world.db is 1.2 GiB'],
      recent_ui_errors: [{ kind: 'console', message: 'TypeError: cannot read heads' }],
    },
  });

  // 5f. "Fix UI issue" starter chip populates location, warnings, recent_ui_errors, and loopback_screenshot guidance.
  const templatesBar3 = dom3.doc.getElementById('draft-templates');
  const fixUiChip = templatesBar3.children.find(c => c.dataset?.templateId === 'fix-ui-issue');
  assert(fixUiChip, 'Fix UI issue starter chip present');
  dom3.task.value = '';
  fixUiChip.dispatch('click');
  assert(dom3.task.value.includes('Page: /surface#heads'), 'Fix UI issue includes current pathname + hash');
  assert(dom3.task.value.includes('world.db is 1.2 GiB'), 'Fix UI issue includes resource warnings');
  assert(dom3.task.value.includes('[console] TypeError: cannot read heads'), 'Fix UI issue includes recent_ui_errors');
  assert(dom3.task.value.includes('loopback_screenshot'), 'Fix UI issue includes loopback_screenshot guidance');
  assert(dom3.task.value.includes('out/review/'), 'Fix UI issue specifies out/review/ target');

  // Submit to review screen and override Agent + Model before launching.
  dom3.form.onsubmit({ preventDefault() {} });
  const agentSelect = dom3.doc.getElementById('draft-agent-select');
  const modelInput = dom3.doc.getElementById('draft-model-input');
  const launchBtn3 = dom3.doc.getElementById('draft-launch-btn');
  assert(agentSelect, 'draft-agent-select rendered in preset review');
  assert(modelInput, 'draft-model-input rendered in preset review');
  assert.equal(modelInput.placeholder, 'gemini-2.5-pro', 'model placeholder reflects preset default model');

  agentSelect.value = 'codex';
  agentSelect.dispatch('change');
  modelInput.value = 'o3-mini';
  modelInput.dispatch('input');
  await launchBtn3.onclick();

  assert.equal(overrideCalls.length, 1);
  assert.equal(overrideCalls[0].url, '/surface/episode-launch');
  assert.equal(overrideCalls[0].init.credentials, 'omit');
  const sentOverride = JSON.parse(overrideCalls[0].init.body);
  assert.equal(sentOverride.agent, 'codex', 'selected agent override propagated');
  assert.equal(sentOverride.model, 'o3-mini', 'typed model override propagated');

  // Clearing overrides falls back to preset defaults (agy + gemini-2.5-pro).
  dom3.form.onsubmit({ preventDefault() {} });
  const agentSelect2 = dom3.doc.getElementById('draft-agent-select');
  const modelInput2 = dom3.doc.getElementById('draft-model-input');
  const launchBtn4 = dom3.doc.getElementById('draft-launch-btn');
  agentSelect2.value = '';
  modelInput2.value = '';
  await launchBtn4.onclick();
  assert.equal(overrideCalls.length, 2);
  const sentDefault = JSON.parse(overrideCalls[1].init.body);
  assert.equal(sentDefault.agent, 'agy', 'empty agent select falls back to preset host');
  assert.equal(sentDefault.model, 'gemini-2.5-pro', 'empty model input falls back to preset model');
})().catch(err => {
  console.error(err);
  process.exit(1);
});
`
