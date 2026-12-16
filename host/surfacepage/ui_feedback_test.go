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
		`buildCompactSelector`,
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
    focus() {},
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
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, scriptPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node ui-feedback helper test failed: %v\n%s", err, out)
	}
}
