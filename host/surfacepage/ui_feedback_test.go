package surfacepage

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestUIFeedbackPickerAssetsEmbedded(t *testing.T) {
	for _, token := range []string{
		`id="ui-note-btn"`,
		`id="ui-note-count"`,
		`aria-keyshortcuts="Shift+F"`,
		`.ui-note-fab`,
		`z-index: 10010;`,
		`.ui-picker-banner`,
		`z-index: 10020;`,
		`.ui-feedback-drawer`,
		`z-index: 10022;`,
		`.ui-feedback-popover`,
		`z-index: 10025;`,
		`.ui-feedback-toast`,
		`z-index: 10030;`,
		`.ui-picker-hover`,
	} {
		if !bytes.Contains(AppShell, []byte(token)) {
			t.Fatalf("AppShell missing %q", token)
		}
	}
	for _, token := range []string{
		`WorldUIFeedback`,
		`/surface/ui-feedback.json`,
		`/surface/ui-feedback`,
		`/surface/ui-telemetry`,
		`buildCompactSelector`,
		`extractSafeClickLabel`,
		`extractSurfaceFetchPath`,
		`click_trail`,
		`recent_errors`,
		`computePopoverPosition`,
		`shouldShowFallbackFab`,
		`findActiveModalDialog`,
		`ui-note-fab`,
		`e.target.tagName === 'TEXTAREA'`,
		`e.target.isContentEditable`,
	} {
		if !bytes.Contains(AppScript, []byte(token)) {
			t.Fatalf("AppScript missing %q", token)
		}
	}
}

func TestUIFeedbackHelpersNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable locally")
	}
	scriptPath, err := filepath.Abs(filepath.Join("app", "ui-feedback.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
require(process.argv[1]);
const api = globalThis.WorldUIFeedback;
assert.ok(api, 'WorldUIFeedback must be registered on globalThis');

// buildCompactSelector stops at nearest ID and skips ui-picker-hover
const parent = {
  nodeType: 1,
  tagName: 'SECTION',
  id: 'head-space',
  classList: ['head'],
  parentElement: null,
  children: [],
};
const child = {
  nodeType: 1,
  tagName: 'BUTTON',
  id: '',
  classList: ['hbtn', 'ui-picker-hover', 'primary'],
  parentElement: parent,
  children: [],
  getAttribute(k) { return k === 'aria-label' ? 'Branch heads toolbar' : null; },
};
parent.children = [child];

assert.equal(api.buildCompactSelector(child), '#head-space > button.hbtn.primary');
assert.equal(api.extractElementLabel(child), 'Branch heads toolbar');

// computePopoverPosition clamps within viewport bounds
const pos = api.computePopoverPosition({ left: 1350, right: 1420, top: 820, bottom: 860 }, 1440, 900, 340, 250);
assert.ok(pos.left >= 12 && pos.left + 340 <= 1440, 'left clamped: ' + pos.left);
assert.ok(pos.top >= 62 && pos.top + 250 <= 900, 'top clamped: ' + pos.top);

// isEditableTarget guards Shift+F hotkey
assert.equal(api.isEditableTarget({ tagName: 'INPUT' }), true);
assert.equal(api.isEditableTarget({ tagName: 'TEXTAREA' }), true);
assert.equal(api.isEditableTarget({ tagName: 'DIV', isContentEditable: true }), true);
assert.equal(api.isEditableTarget({ tagName: 'BUTTON', isContentEditable: false }), false);

// formatShortTime formats RFC3339 cleanly
assert.equal(api.formatShortTime('2026-12-16T10:09:20Z'), '2026-12-16 10:09Z');

// shouldShowFallbackFab: hidden when topbar btn is visible and no modal/App Mode is open
const visibleBtn = {
  hidden: false,
  closest() { return null; },
  getBoundingClientRect() { return { left: 900, right: 980, top: 10, bottom: 42, width: 80, height: 32 }; },
};
const normalDoc = {
  querySelectorAll() { return []; },
  querySelector() { return null; },
};
const normalWin = {
  innerWidth: 1280,
  innerHeight: 800,
  getComputedStyle() { return { display: 'inline-flex', visibility: 'visible', opacity: '1' }; },
};
assert.equal(api.shouldShowFallbackFab(normalDoc, visibleBtn, normalWin), false);

// Shown in App Mode (.a2ui-appmode-shell)
const appModeDoc = {
  querySelectorAll() { return []; },
  querySelector(sel) { return sel.includes('a2ui-appmode-shell') ? { className: 'a2ui-appmode-shell' } : null; },
};
assert.equal(api.shouldShowFallbackFab(appModeDoc, visibleBtn, normalWin), true);

// Shown when a <dialog open> (e.g. New Episode / App Launcher) is open
const openDialog = { tagName: 'DIALOG', open: true };
const modalDoc = {
  querySelectorAll(sel) { return sel === 'dialog[open]' ? [openDialog] : []; },
  querySelector() { return null; },
};
assert.equal(api.findActiveModalDialog(modalDoc), openDialog);
assert.equal(api.shouldShowFallbackFab(modalDoc, visibleBtn, normalWin), true);

// Shown when topbar btn is hidden or off-screen
assert.equal(api.shouldShowFallbackFab(normalDoc, { ...visibleBtn, hidden: true }, normalWin), true);
assert.equal(
  api.shouldShowFallbackFab(normalDoc, {
    hidden: false,
    closest() { return null; },
    getBoundingClientRect() { return { left: 0, right: 0, top: 0, bottom: 0, width: 0, height: 0 }; },
  }, normalWin),
  true
);

// End-to-end mini DOM test: FAB reparenting into modal <dialog>, Shift+F, and typing 'n' in popover textarea
let focusedElement;
function makeEl(tag) {
  const listeners = new Map();
  const attrs = new Map();
  const classes = new Set();
  const el = {
    nodeType: 1,
    tagName: tag.toUpperCase(),
    id: '',
    className: '',
    hidden: false,
    disabled: false,
    value: '',
    textContent: '',
    style: {},
    dataset: {},
    children: [],
    parentNode: null,
    parentElement: null,
    classList: {
      add(c) { classes.add(c); },
      remove(c) { classes.delete(c); },
      toggle(c, force) { if (force) classes.add(c); else classes.delete(c); },
      contains(c) { return classes.has(c); },
    },
    setAttribute(k, v) { attrs.set(k, String(v)); },
    getAttribute(k) { return attrs.has(k) ? attrs.get(k) : null; },
    append(...nodes) {
      for (const n of nodes) {
        if (n.parentNode && n.parentNode.children) {
          n.parentNode.children = n.parentNode.children.filter(x => x !== n);
        }
        n.parentNode = el;
        n.parentElement = el;
        el.children.push(n);
      }
    },
    appendChild(n) { el.append(n); return n; },
    removeChild(n) { el.children = el.children.filter(x => x !== n); n.parentNode = null; },
    get firstChild() { return el.children[0] || null; },
    closest(sel) {
      let cur = el;
      while (cur) {
        if (sel === '[data-ui-feedback-ui="1"]' && cur.getAttribute('data-ui-feedback-ui') === '1') return cur;
        if (sel === '#ui-note-btn' && cur.id === 'ui-note-btn') return cur;
        if (sel === '#ui-note-fab' && cur.id === 'ui-note-fab') return cur;
        if (sel === '[hidden]' && cur.hidden) return cur;
        cur = cur.parentNode;
      }
      return null;
    },
    addEventListener(type, fn, capture) {
      const key = type + ':' + (capture ? 'cap' : 'bub');
      if (!listeners.has(key)) listeners.set(key, []);
      listeners.get(key).push(fn);
    },
    dispatch(type, ev, capture) {
      const key = type + ':' + (capture ? 'cap' : 'bub');
      for (const fn of (listeners.get(key) || [])) fn(ev);
    },
    focus() { focusedElement = el; },
    requestSubmit() { el._submitted = true; },
    getBoundingClientRect() { return { left: 100, right: 200, top: 10, bottom: 40, width: 100, height: 30 }; },
  };
  return el;
}

const body = makeEl('body');
const noteBtn = makeEl('button');
noteBtn.id = 'ui-note-btn';
const noteBadge = makeEl('span');
noteBadge.id = 'ui-note-count';
const stage = makeEl('main');
stage.id = 'stage';
stage.dataset.view = 'apps';
const dialogEl = makeEl('dialog');
dialogEl.id = 'episode-draft';
let dialogOpen = false;
const docListeners = new Map();
const miniDoc = {
  body,
  createElement: makeEl,
  getElementById(id) {
    if (id === 'ui-note-btn') return noteBtn;
    if (id === 'ui-note-count') return noteBadge;
    if (id === 'stage') return stage;
    return null;
  },
  querySelectorAll(sel) { return sel === 'dialog[open]' && dialogOpen ? [dialogEl] : []; },
  querySelector() { return null; },
  addEventListener(type, fn, capture) {
    const key = type + ':' + (capture ? 'cap' : 'bub');
    if (!docListeners.has(key)) docListeners.set(key, []);
    docListeners.get(key).push(fn);
  },
};
const miniWin = {
  innerWidth: 1280,
  innerHeight: 800,
  location: { pathname: '/surface', hash: '#apps' },
  getComputedStyle() { return { display: 'inline-flex', visibility: 'visible', opacity: '1' }; },
  addEventListener() {},
  setTimeout() { return 1; },
  clearTimeout() {},
};

const ctrl = api.initUIFeedback(miniDoc, miniWin);
assert.ok(ctrl, 'initUIFeedback returned controller');
const fabEl = body.children.find(c => c.id === 'ui-note-fab');
const popoverEl = body.children.find(c => c.id === 'ui-feedback-popover');
assert.ok(fabEl, 'FAB element created');
assert.ok(popoverEl, 'popover element created');
assert.equal(fabEl.hidden, true, 'FAB hidden when topbar btn is visible');

// Opening modal dialog moves FAB + popover into dialog and reveals FAB
dialogOpen = true;
ctrl.syncOverlayMount();
assert.equal(fabEl.parentNode, dialogEl, 'FAB reparented into open <dialog>');
assert.equal(popoverEl.parentNode, dialogEl, 'popover reparented into open <dialog>');
assert.equal(fabEl.hidden, false, 'FAB shown when modal <dialog> is open');

// Shift+F activates picker even inside modal dialog
const shiftF = { key: 'F', shiftKey: true, target: dialogEl, prevented: false, preventDefault() { this.prevented = true; } };
for (const fn of (docListeners.get('keydown:cap') || [])) fn(shiftF);
assert.equal(shiftF.prevented, true, 'Shift+F activates picker');
assert.equal(fabEl.getAttribute('aria-pressed'), 'true', 'FAB aria-pressed synced');

// Typing 'n' inside popover textarea stops propagation (cannot be hijacked by global 'n' hotkey) and is not prevented
const textareaEl = popoverEl.children.find(c => c.id === 'ui-feedback-comment');
assert.ok(textareaEl, 'textarea exists inside popover');
const pick = { target: dialogEl, preventDefault() {}, stopPropagation() {} };
for (const fn of (docListeners.get('click:cap') || [])) fn(pick);
assert.equal(popoverEl.hidden, false);
assert.equal(focusedElement, textareaEl);
const sentiments = popoverEl.children.find(c => c.className === 'ui-feedback-sentiment');
textareaEl.value = 'run';
for (const button of sentiments.children) {
  button.focus();
  button.dispatch('click', { detail: 0 }, false);
  assert.equal(focusedElement, button, 'keyboard activation retains button focus');
  button.dispatch('click', { detail: 1 }, false);
  assert.equal(focusedElement, textareaEl, 'pointer selection resumes typing in the note');
  assert.equal(button.getAttribute('aria-pressed'), 'true');
  assert.equal(textareaEl.value, 'run');
}
const keyN = {
  key: 'n',
  shiftKey: false,
  metaKey: false,
  ctrlKey: false,
  target: textareaEl,
  prevented: false,
  stopped: false,
  preventDefault() { this.prevented = true; },
  stopPropagation() { this.stopped = true; },
};
for (const fn of (docListeners.get('keydown:cap') || [])) fn(keyN);
textareaEl.dispatch('keydown', keyN, false);
popoverEl.dispatch('keydown', keyN, false);
assert.equal(keyN.prevented, false, 'typing n in popover textarea must not be prevented');
assert.equal(keyN.stopped, true, 'typing n in popover stops propagation before global hotkeys');

// --- Telemetry ring buffer & fetch wrapper tests ---
// extractSafeClickLabel never reads input/textarea value or content
const secretInput = {
  nodeType: 1,
  tagName: 'INPUT',
  value: 'super-secret-token',
  textContent: 'super-secret-token',
  getAttribute(k) { return k === 'aria-label' ? 'API token input' : null; },
};
assert.equal(api.extractSafeClickLabel(secretInput), 'API token input');
const bareTextarea = {
  nodeType: 1,
  tagName: 'TEXTAREA',
  value: 'private draft text',
  textContent: 'private draft text',
  getAttribute() { return null; },
};
assert.equal(api.extractSafeClickLabel(bareTextarea), 'textarea');

// extractSurfaceFetchPath strips query, excludes /surface/ui-telemetry and cross-origin URLs
const testLocWin = { location: { origin: 'http://127.0.0.1:7644', href: 'http://127.0.0.1:7644/surface#apps' } };
assert.equal(api.extractSurfaceFetchPath('/surface/apps/launch?token=abc', testLocWin), '/surface/apps/launch');
assert.equal(api.extractSurfaceFetchPath('http://127.0.0.1:7644/surface/episode-launch', testLocWin), '/surface/episode-launch');
assert.equal(api.extractSurfaceFetchPath('/surface/ui-telemetry', testLocWin), '');
assert.equal(api.extractSurfaceFetchPath('/v1/health', testLocWin), '');
assert.equal(api.extractSurfaceFetchPath('https://evil.example/surface/apps.json', testLocWin), '');

// End-to-end telemetry + auto-attach on UI Note submit
(async () => {
  const tBody = makeEl('body');
  const tBtn = makeEl('button');
  tBtn.id = 'ui-note-btn';
  const tBadge = makeEl('span');
  tBadge.id = 'ui-note-count';
  const tStage = makeEl('main');
  tStage.id = 'stage';
  tStage.dataset.view = 'apps';
  const tDocListeners = new Map();
  const tWinListeners = new Map();
  const tDoc = {
    body: tBody,
    createElement: makeEl,
    getElementById(id) {
      if (id === 'ui-note-btn') return tBtn;
      if (id === 'ui-note-count') return tBadge;
      if (id === 'stage') return tStage;
      return null;
    },
    querySelectorAll() { return []; },
    querySelector() { return null; },
    addEventListener(type, fn, capture) {
      const key = type + ':' + (capture ? 'cap' : 'bub');
      if (!tDocListeners.has(key)) tDocListeners.set(key, []);
      tDocListeners.get(key).push(fn);
    },
  };

  const fetchCalls = [];
  const tWin = {
    innerWidth: 1280,
    innerHeight: 800,
    location: { origin: 'http://127.0.0.1:7644', href: 'http://127.0.0.1:7644/surface#apps', pathname: '/surface', hash: '#apps' },
    getComputedStyle() { return { display: 'inline-flex', visibility: 'visible', opacity: '1' }; },
    addEventListener(type, fn) {
      if (!tWinListeners.has(type)) tWinListeners.set(type, []);
      tWinListeners.get(type).push(fn);
    },
    setTimeout() { return 1; },
    clearTimeout() {},
    fetch(url, opts) {
      fetchCalls.push({ url, opts });
      if (url === '/surface/ui-feedback.json') {
        return Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve({ items: [] }) });
      }
      if (url === '/surface/apps/launch') {
        const raw = JSON.stringify({ reason: 'app launch blocked by policy' });
        let consumed = false;
        return Promise.resolve({
          ok: false,
          status: 403,
          statusText: 'Forbidden',
          clone() {
            return { text: () => Promise.resolve(raw) };
          },
          text() {
            consumed = true;
            return Promise.resolve(raw);
          },
          get _consumed() { return consumed; },
        });
      }
      if (url === '/surface/ui-telemetry') {
        // Simulate a failing telemetry endpoint to verify zero recursion loops!
        return Promise.resolve({ ok: false, status: 500, statusText: 'Internal Server Error' });
      }
      if (url === '/surface/ui-feedback') {
        return Promise.resolve({
          ok: true,
          status: 201,
          json: () => Promise.resolve({ id: 'fb-1-abcdef', status: 'open', sentiment: 'bad', comment: 'broken' }),
        });
      }
      return Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve({}) });
    },
  };

  const tCtrl = api.initUIFeedback(tDoc, tWin);
  assert.ok(tCtrl, 'telemetry initUIFeedback returned controller');

  // Record 14 non-picker clicks -> ring buffer caps at 12
  for (let i = 0; i < 14; i++) {
    const b = makeEl('button');
    b.id = 'btn-' + i;
    b.textContent = 'Button ' + i;
    for (const fn of (tDocListeners.get('click:cap') || [])) fn({ target: b });
  }
  assert.equal(tCtrl.getTelemetrySnapshot().clickTrail.length, 12, 'clickTrail capped at 12');
  assert.equal(tCtrl.getTelemetrySnapshot().clickTrail[0].selector, '#btn-2');
  assert.equal(tCtrl.getTelemetrySnapshot().clickTrail[11].selector, '#btn-13');

  // Trigger window error and unhandledrejection
  for (const fn of (tWinListeners.get('error') || [])) {
    fn({ message: 'ReferenceError: x is not defined', filename: '/surface/app.js', lineno: 42 });
  }
  for (const fn of (tWinListeners.get('unhandledrejection') || [])) {
    fn({ reason: new Error('launch promise rejected') });
  }

  // Trigger failing /surface/apps/launch fetch -> caller still reads body untouched
  const resp = await tWin.fetch('/surface/apps/launch', { method: 'POST' });
  assert.equal(resp.status, 403);
  assert.equal(resp._consumed, false, 'caller response body must not be consumed by telemetry wrapper');
  const callerBody = await resp.text();
  assert.ok(callerBody.includes('app launch blocked by policy'), 'caller can still read response text');
  // Flush microtasks for cloned.text()
  await new Promise(r => setImmediate(r));

  const snap = tCtrl.getTelemetrySnapshot();
  assert.equal(snap.recentErrors.length, 3, 'recorded 2 js_error + 1 http_error');
  assert.equal(snap.recentErrors[0].kind, 'js_error');
  assert.equal(snap.recentErrors[1].kind, 'js_error');
  assert.equal(snap.recentErrors[2].kind, 'http_error');
  assert.equal(snap.recentErrors[2].status, 403);
  assert.equal(snap.recentErrors[2].selector, '/surface/apps/launch');
  assert.equal(snap.recentErrors[2].message, 'app launch blocked by policy');

  // Verify failed /surface/ui-telemetry POSTs did not cause recursion
  const telemetryPosts = fetchCalls.filter(c => c.url === '/surface/ui-telemetry');
  assert.ok(telemetryPosts.length >= 1 && telemetryPosts.length <= 3, 'telemetry posts bounded without recursion: ' + telemetryPosts.length);

  // Activate picker, click a target, submit UI Note -> auto-attaches click_trail (10) & recent_errors (3)
  tCtrl.setPickerActive(true);
  const targetBtn = makeEl('button');
  targetBtn.id = 'launch-app';
  targetBtn.textContent = 'Launch';
  for (const fn of (tDocListeners.get('click:cap') || [])) {
    fn({ target: targetBtn, preventDefault() {}, stopPropagation() {} });
  }
  const tPopover = tBody.children.find(c => c.id === 'ui-feedback-popover');
  const tComment = tPopover.children.find(c => c.id === 'ui-feedback-comment');
  tComment.value = 'Launch button silently failed';
  tPopover.dispatch('submit', { preventDefault() {} }, false);
  await new Promise(r => setImmediate(r));

  const fbPost = fetchCalls.find(c => c.url === '/surface/ui-feedback');
  assert.ok(fbPost, 'POST /surface/ui-feedback called');
  const parsedBody = JSON.parse(fbPost.opts.body);
  assert.equal(parsedBody.click_trail.length, 10, 'UI note attaches last 10 clicks');
  assert.equal(parsedBody.click_trail[9].selector, '#btn-13');
  assert.equal(parsedBody.recent_errors.length, 3, 'UI note attaches recent errors');
  assert.equal(parsedBody.recent_errors[2].status, 403);
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, scriptPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node ui-feedback helper test failed: %v\n%s", err, out)
	}
}
