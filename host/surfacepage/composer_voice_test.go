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
	for _, cssToken := range []string{
		".draft-voice-btn",
		".draft-voice-indicator",
		".draft-templates",
		".draft-suggestions",
		".draft-preview-card",
		".draft-allowance-badge",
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
assert.equal(composer.STARTER_TEMPLATES.length, 4);
assert.deepEqual(
  composer.STARTER_TEMPLATES.map(t => t.label),
  ['Feature PR', 'Bug fix + test', 'Design review', 'Package swarm']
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
})().catch(err => {
  console.error(err);
  process.exit(1);
});
`
