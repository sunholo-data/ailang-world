package surfacepage

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestTimelineStatusUsesEpisodeTextSize(t *testing.T) {
	_, rule, found := bytes.Cut(timelineStyle, []byte(".tlbar .tl-live-pill .agent-pill {"))
	rule, _, _ = bytes.Cut(rule, []byte("}"))
	if !found || !bytes.Contains(rule, []byte("font-size: inherit")) {
		t.Error("timeline status should follow the episode label size at both toolbar breakpoints")
	}
}

func TestAuditSurfaceUXStaticMarkupAndStyles(t *testing.T) {
	for _, cls := range []string{
		".lifecycle-pill",
		".world-lane-seal",
		".node-world-seal",
		".pfb-world-only-btn",
		".sources-details",
		".refusal-diag",
		".refusal-fix-btn",
		".legend-pop",
		".rail-toggle",
		".decisions-chip",
		`.hc-scene[data-view-mode="cylinder"]`,
		".head-view-toggle",
		".draft-extensions",
		".draft-ext-row",
	} {
		if !bytes.Contains(AppStyle, []byte(cls)) {
			t.Errorf("AppStyle is missing %s", cls)
		}
	}
	for _, retired := range []string{
		`.hc-scene[data-view-mode="cylinder"] .hc-scroll`,
		`.hc-scene[data-view-mode="cylinder"] .hc-graph`,
		".hc-cylinder",
	} {
		if bytes.Contains(AppStyle, []byte(retired)) {
			t.Errorf("AppStyle must not contain retired cylinder overlay rule %s", retired)
		}
	}
	for _, marker := range []string{
		"data-pfb-world-only",
		"data-decisions-btn",
		"data-refusal-diagnostics",
		"data-fix-refused-repo",
		"data-head-view-btn",
		"dataset.viewMode",
		"warpCurvedPlane",
		"draft-extensions",
	} {
		if !bytes.Contains(AppScript, []byte(marker)) {
			t.Errorf("AppScript is missing %s", marker)
		}
	}
	for _, retired := range []string{
		"getViewMode?.() !== 'cylinder'",
		"rotateCylinderBy",
	} {
		if bytes.Contains(AppScript, []byte(retired)) {
			t.Errorf("AppScript must not disable camera-controller in cylinder mode (%s)", retired)
		}
	}
}

func TestAuditSurfaceUXBehaviorInNode(t *testing.T) {
	node := os.Getenv("WORLD_EXEC_NODE")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Skip("node unavailable locally")
		}
	}

	dir := t.TempDir()
	for name, content := range map[string][]byte{
		"app.js":               timelineScript,
		"head-camera.js":       headCamera,
		"camera-controller.js": cameraController,
		"composer.js":          composerScript,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	harness := `
'use strict';
const assert = require('assert/strict');
const app = require('./app.js');
const cam = require('./head-camera.js');
const composer = require('./composer.js');

// 1. #2 + #5: Episode lifecycle pills and honest primary action deduplication
{
  const localEp = { kind: 'open', episode: 'w-local', open: { state: 'ended', label: 'session ended; outcome unknown', sessionLive: false } };
  assert.equal(app.episodeLifecyclePill(localEp, []).label, 'Local worktree · Not pushed');

  const pendingConfirms = [{ id: 'vr-0123456789abcdef', episode: 'w-local', refused: '' }];
  assert.equal(app.episodeLifecyclePill(localEp, pendingConfirms).label, 'Awaiting Passkey');
  assert.match(app.episodePrimaryActionHTML(localEp, pendingConfirms), /Approve with Passkey/);
  assert.doesNotMatch(app.episodePrimaryActionHTML(localEp, pendingConfirms), /Review &amp; finish/);

  assert.match(app.episodePrimaryActionHTML(localEp, []), /data-review-episode="w-local"[^>]*>Review &amp; finish →</);
  assert.doesNotMatch(app.episodePrimaryActionHTML(localEp, []), /data-verb=/);

  const prEp = { kind: 'open', episode: 'w-pr', pr: 42, prUrl: 'https://github.com/org/repo/pull/42', open: { state: 'pr-open' } };
  assert.equal(app.episodeLifecyclePill(prEp, []).label, 'PR #42 open');
  assert.match(app.episodePrimaryActionHTML(prEp, []), /View PR #42 ↗/);

  const mergedEp = { kind: 'shared', episode: 'w-merged', merged: true };
  assert.equal(app.episodeLifecyclePill(mergedEp, []).label, 'Merged');
}

// 2. #6: Never bury open World branes in quieter branes even with >= 4 repos
{
  const repos = [
    { id: 'r1', shared: 'r1:shared' },
    { id: 'r2', shared: 'r2:shared' },
    { id: 'r3', shared: 'r3:shared' },
    { id: 'r4', shared: 'r4:shared' },
  ];
  const lanes = [
    { key: 'r1:shared', repo: 'r1', name: 'r1', states: [{ id: 'r1:c1', kind: 'shared', rank: 1, at: '2026-10-20T08:00:00Z' }] },
    { key: 'r1:brane:open', repo: 'r1', name: 'Open episodes', states: [{ id: 'r1:ep:1', kind: 'open', episode: 'w-live-1', rank: 2, at: '2026-10-20T09:00:00Z', open: { state: 'live', sessionLive: true } }] },
    { key: 'r1:brane:old', repo: 'r1', name: 'old-work', states: [{ id: 'r1:s1', kind: 'step', rank: 1, at: '2026-10-19T08:00:00Z' }] },
    { key: 'r2:shared', repo: 'r2', name: 'r2', states: [{ id: 'r2:c1', kind: 'shared', rank: 1, at: '2026-10-20T08:00:00Z' }] },
    { key: 'r3:shared', repo: 'r3', name: 'r3', states: [{ id: 'r3:c1', kind: 'shared', rank: 1, at: '2026-10-20T08:00:00Z' }] },
    { key: 'r4:shared', repo: 'r4', name: 'r4', states: [{ id: 'r4:c1', kind: 'shared', rank: 1, at: '2026-10-20T08:00:00Z' }] },
  ];
  const model = { now: '2026-10-20T10:00:00Z', repos, lanes, links: [] };
  const T = app.adaptModel(model);
  assert(T.ROWS.includes('r1:brane:open'), 'open World brane must be promoted to visible ROWS even with 4+ repos');
  assert(!T.quiet.includes('r1:brane:open'), 'open World brane must never be collapsed into quiet branes');
  assert(T.quiet.includes('r1:brane:old'), 'non-open older brane still collapses into quiet branes when 4+ repos');

  // World-only filter keeps World-audited nodes and drops plain-git-only repos
  const filtered = app.projectFilter.filterProjectsAndModel(model, { mode: 'all', worldOnly: true });
  assert.equal(filtered.worldOnly, true);
  assert.deepEqual(filtered.model.repos.map(r => r.id), ['r1']);
  assert(filtered.model.lanes.some(l => l.key === 'r1:brane:open'), 'World-only keeps open World episode lane');
  assert(!filtered.model.lanes.some(l => l.key === 'r2:shared'), 'World-only hides plain git-only repo');
}

// 3. #8: Sources collapse, Live sessions dedup, Rail collapse geometry
{
  const src = app.sourcesHTML([
    { id: 'world', state: 'fresh', line: 'world · dev · ok', warn: false },
    { id: 'daneel', state: 'refused', line: 'daneel · refused', warn: true },
  ], { line: 'build <42>' });
  assert.match(src, /<details class="sources-details">/);
  assert.match(src, /1\/2 repos ok<\/span>/);
  assert.match(src, /<\/summary>.*data-service>build &lt;42&gt;.*<\/details>/);
  const warning = app.sourcesHTML([{ id: 'world', state: 'fresh', line: 'ok' }], { line: 'restart', warn: true });
  assert.match(warning, /data-service.*restart.*<details/);
  assert.equal(warning.match(/data-service/g).length, 1);
  assert.match(app.sourcesHTML([], { line: 'build 42' }), /data-service>build 42/);

  const dedup = app.openRunningHTML({
    status: 'complete',
    live: [
      { id: 'w:ep:1', episode: 'ep-dup', repo: 'world', label: 'working' },
      { id: 'w:ep:1', episode: 'ep-dup', repo: 'world', label: 'working duplicate' },
      { id: 'w:ep:2', episode: 'ep-other', repo: 'world', label: 'idle' },
    ],
    lastRun: { id: 'w:ep:1', episode: 'ep-dup', failed: false, endedAt: '2026-10-21T08:55:00Z' },
  });
  assert.match(dedup, /Live sessions · 2/);
  assert.equal((dedup.match(/ep-dup/g) || []).length, 1, 'same episode ID must never be listed twice');
  assert.match(dedup, /Last run finished/);

  const gOpen = app.geometry.compute(1600, 936, false, false);
  const gCollapsed = app.geometry.compute(1600, 936, false, true);
  assert(gCollapsed.PW > gOpen.PW, 'collapsing right rail must expand plot width');
  assert.equal(gCollapsed.nowWidth, 0);
}

// 4. #9: Actionable Refusal Diagnostics
{
  const html = app.refusedReposHTML([
    { id: 'sunholo-platform', state: 'refused', cause: 'dirty worktree <unsafe>', warn: true },
  ], 'sunholo-platform refused, daneel refused');
  assert.match(html, /data-refusal-diagnostics/);
  // Heads shares the deduplicated count with the expanded Now diagnostics.
  assert.match(html, /data-head-refusals="2 refused"/);
  assert.match(app.refusedReposHTML([{ id: 'one', state: 'refused' }]), /data-head-refusals="1 refused"/);
  assert.equal(app.refusedReposHTML([], 'Healthy'), '');
  // The shared Timeline/Heads card should name refused repos only in diagnostics.
  const mixed = app.nowHealthHTML([{ id: 'one', state: 'refused', cause: 'dirty <tree>' }],
    'World serving · one refused, two stale, three refused, four building', '09:42');
  const [header, diagnostics] = mixed.split('<details');
  assert.match(header, />World serving · two stale, four building<\/span>/);
  assert.match(header, /checked 09:42/);
  assert.match(diagnostics, /data-head-refusals="2 refused"/);
  assert.match(diagnostics, /dirty &lt;tree&gt;/);
  assert.match(diagnostics, /data-fix-refused-repo="three"/);
  const only = app.nowHealthHTML([], 'World serving · a-b refused, c.d refused', '09:42');
  assert.match(only, />World serving<\/span>/);
  assert.match(only, /data-head-refusals="2 refused"/);
  assert.match(app.nowHealthHTML([], 'World healthy', '09:42'), />Healthy<\/span>/);
  assert.match(app.nowHealthHTML([], 'Index <offline>', '09:42'), /Index &lt;offline&gt;/);
  assert.match(html, /dirty worktree &lt;unsafe&gt;/);
  assert.match(html, /data-fix-refused-repo="sunholo-platform"/);
  assert.match(html, /data-fix-refused-repo="daneel"/);
  assert.match(html, /Fix with World Assistant/);
}

// A poll should preserve the disclosure and never redirect Fix to another repo.
{
  const doc = {};
  const control = dataset => ({dataset, focus() { doc.activeElement = this; }});
  const health = control({});
  let details;
  const slot = {
    ownerDocument: doc,
    contains: el => !!el && details?.contains(el),
    querySelector: key => key === '[data-refusal-diagnostics]' ? details :
      key === '[data-health]' ? health : null,
    set innerHTML(html) {
      if (this.contains(doc.activeElement)) doc.activeElement = null;
      const buttons = Array.from(html.matchAll(/data-fix-refused-repo="([^"]+)"/g),
        m => control({fixRefusedRepo:m[1]}));
      const summary = control({});
      details = buttons.length ? {
        open:false, buttons, summary,
        contains: el => el === summary || buttons.includes(el),
        querySelector: key => key === 'summary' ? summary : null,
        querySelectorAll: key => key === '[data-fix-refused-repo]' ? buttons : [],
      } : null;
    },
  };
  const poll = (...ids) => app.replaceNowCard(slot,
    app.nowHealthHTML(ids.map(id => ({id, state:'refused'})), 'World serving', '09:42'));
  poll('a', 'b');
  details.summary.focus();
  poll('a', 'b');
  assert.equal(details.open, false);
  assert.equal(doc.activeElement, details.summary);
  details.open = true;
  details.buttons[1].focus();
  poll('b', 'a');
  assert.equal(details.open, true);
  assert.equal(doc.activeElement, details.buttons[0]);
  poll('a');
  assert.equal(doc.activeElement, details.summary);
  poll();
  assert.equal(doc.activeElement, health);
  const outside = control({});
  outside.focus();
  poll('a');
  assert.equal(details.open, false);
  assert.equal(doc.activeElement, outside);
}

// 5. #10: Human Decisions visibility & filter
{
  const model = {
    lanes: [
      { key: 'r1:shared', states: [{ id: 'c1', kind: 'shared', badge: 2 }, { id: 'c2', kind: 'shared' }] },
      { key: 'r1:brane:open', states: [{ id: 'e1', kind: 'open', episode: 'ep-decided' }] },
    ],
  };
  const nodes = app.decisionNodesOf(model, { decided: [{ episode: 'ep-decided', approvedBy: 'webauthn:m', at: 50520 }] });
  assert.deepEqual(nodes.map(n => n.id), ['c1', 'e1']);
  const decHTML = app.decidedHTML({ decided: [{ episode: 'ep-decided', approvedBy: 'webauthn:m', at: 50520 }] }, false);
  assert.match(decHTML, /data-decided-episode="ep-decided"/);
}

// 6. #4: Heads Plane | Cylinder persistence, Curved-Plane Rama warp & active camera-controller
{
  const store = new Map();
  const fakeStorage = {
    getItem: k => store.has(k) ? store.get(k) : null,
    setItem: (k, v) => store.set(k, String(v)),
  };
  assert.equal(cam.loadViewMode(fakeStorage), 'plane');
  cam.saveViewMode('cylinder', fakeStorage);
  assert.equal(cam.loadViewMode(fakeStorage), 'cylinder');
  cam.saveViewMode('plane', fakeStorage);
  assert.equal(cam.loadViewMode(fakeStorage), 'plane');

  const vw = 1200, vh = 800, halfW = vw / 2;
  const near = (a, b, eps = 1e-9) => Math.abs(a - b) <= eps;

  // Flat center zone (|u| <= 0.42) is strictly identity
  for (const u of [-0.42, -0.25, 0, 0.25, 0.42]) {
    const x = halfW + u * halfW, y = 320;
    const w = cam.warpCurvedPlane(x, y, vw, vh);
    assert.equal(w.x, x, 'flat zone preserves x at u=' + u);
    assert.equal(w.y, y, 'flat zone preserves y at u=' + u);
    assert.equal(w.dx, 0);
    assert.equal(w.dy, 0);
    assert.equal(w.scale, 1);
    assert.equal(w.opacity, 1);
    assert.equal(w.tiltDeg, 0);
  }

  // Left and right curved walls (|u| > 0.42): upward lift, symmetry, monotonicity, bounds
  const us = [0.5, 0.7, 0.85, 1.0, 1.4];
  let prevDy = 0, prevScale = 1, prevOpacity = 1, prevTilt = 0, prevAbsDx = 0;
  for (const u of us) {
    const rx = halfW + u * halfW;
    const lx = halfW - u * halfW;
    const y = 400;
    const r = cam.warpCurvedPlane(rx, y, vw, vh);
    const l = cam.warpCurvedPlane(lx, y, vw, vh);

    assert(r.dy < 0 && l.dy < 0, 'curves upward at |u|=' + u);
    assert(near(r.dy, l.dy), 'symmetric dy at |u|=' + u);
    assert(near(r.dx, -l.dx), 'antisymmetric dx at |u|=' + u);
    assert(r.dx < 0 && l.dx > 0, 'foreshortening pulls walls inward at |u|=' + u);
    assert(near(r.scale, l.scale), 'symmetric scale at |u|=' + u);
    assert(near(r.opacity, l.opacity), 'symmetric opacity at |u|=' + u);
    assert(near(r.tiltDeg, -l.tiltDeg), 'opposite tilt signs on left vs right walls at |u|=' + u);
    assert(l.tiltDeg > 0 && r.tiltDeg < 0, 'left wall tilts +deg, right wall tilts -deg');

    assert(r.dy <= prevDy + 1e-12, 'dy monotonically lifts with |u|');
    assert(r.scale <= prevScale + 1e-12, 'scale monotonically tapers with |u|');
    assert(r.opacity <= prevOpacity + 1e-12, 'opacity monotonically tapers with |u|');
    assert(Math.abs(r.tiltDeg) >= prevTilt - 1e-12, 'tilt monotonically increases with |u|');
    assert(Math.abs(r.dx) >= prevAbsDx - 1e-12, 'dx monotonically increases with |u|');

    prevDy = r.dy;
    prevScale = r.scale;
    prevOpacity = r.opacity;
    prevTilt = Math.abs(r.tiltDeg);
    prevAbsDx = Math.abs(r.dx);
  }

  // Exact bounds at |u| >= 1.0
  const edgeTall = cam.warpCurvedPlane(vw, 400, vw, 1000);
  assert(near(edgeTall.dy, -110), 'maxLift caps at 110 on tall viewports');
  assert(near(edgeTall.dx, -vw * 0.045), 'max foreshortening is 4.5% of viewportWidth');
  assert(near(edgeTall.scale, 0.86), 'edge scale is 0.86');
  assert(near(edgeTall.opacity, 0.62), 'edge opacity is 0.62');
  assert(near(edgeTall.tiltDeg, -26), 'right edge tilt is -26deg');

  const beyond = cam.warpCurvedPlane(vw * 1.5, 400, vw, 1000);
  assert(near(beyond.dy, edgeTall.dy), 'lift is bounded beyond viewport edge');
  assert(near(beyond.scale, edgeTall.scale), 'scale is bounded beyond viewport edge');
  assert(near(beyond.opacity, edgeTall.opacity), 'opacity is bounded beyond viewport edge');
  assert(near(beyond.tiltDeg, edgeTall.tiltDeg), 'tilt is bounded beyond viewport edge');

  const edgeShort = cam.warpCurvedPlane(0, 300, vw, 500);
  assert(near(edgeShort.dy, -500 * 0.16), 'maxLift scales as viewportHeight * 0.16 on shorter viewports');
  assert(near(edgeShort.tiltDeg, 26), 'left edge tilt is +26deg');

  // camera-controller.js stays 100% active in cylinder mode (ground input, hotkeys, vertical time scroll)
  let capturedGroundHooks = null, capturedTravelHooks = null, currentMode = 'plane';
  let renderCount = 0;
  const fakeStage = { clientWidth: 1200, clientHeight: 700, dataset: {}, style: { setProperty() {} } };
  const fakeSpace = {
    hidden: false,
    inert: false,
    querySelector: () => ({ offsetHeight: 40 }),
  };
  const fakeSceneEl = {
    dataset: {},
    querySelector: () => ({ offsetHeight: 620 }),
  };
  const fakeModel = app.adaptModel({
    now: '2026-11-19T12:00:00Z',
    lanes: [
      { key: 'shared', states: [
        { id: 's0', kind: 'shared', rank: 1, at: '2026-11-18T12:00:00Z' },
        { id: 's1', kind: 'shared', rank: 2, at: '2026-11-19T11:00:00Z' },
      ]},
      { key: 'branch-a', states: [
        { id: 'a0', kind: 'step', rank: 3, at: '2026-11-19T10:00:00Z' },
      ]},
    ],
    links: [{ from: 's0', to: 's1' }],
  });
  const savedGlobals = {
    window: global.window,
    document: global.document,
    WorldHeadCamera: global.WorldHeadCamera,
    WorldHeadScene: global.WorldHeadScene,
    WorldHeadLanes: global.WorldHeadLanes,
    WorldHeadTravelInput: global.WorldHeadTravelInput,
    WorldHeadGroundInput: global.WorldHeadGroundInput,
    cancelAnimationFrame: global.cancelAnimationFrame,
    requestAnimationFrame: global.requestAnimationFrame,
  };
  try {
    global.window = {};
    global.document = { activeElement: null, body: {} };
    global.cancelAnimationFrame = () => {};
    global.requestAnimationFrame = () => 1;
    global.WorldHeadCamera = cam;
    global.WorldHeadScene = {
      create: () => ({
        element: fakeSceneEl,
        render() { renderCount++; },
        startTravel() { return { points: new Map(), sizes: new Map(), departures: [], floorFrom: 0, cameraFrom: 0, depthRatio: 1 }; },
        center() {},
        frameNode() {},
        grabPan() { return 0; },
        pan() {},
        focus() {},
        setViewMode(m) { currentMode = m === 'cylinder' ? 'cylinder' : 'plane'; },
        getViewMode() { return currentMode; },
      }),
    };
    global.WorldHeadLanes = { create: () => ({ update() {} }) };
    global.WorldHeadTravelInput = { create: (_el, hooks) => { capturedTravelHooks = hooks; return { update() {} }; } };
    global.WorldHeadGroundInput = { create: (_el, hooks) => { capturedGroundHooks = hooks; } };

    require('./camera-controller.js');
    const ctrl = global.window.WorldCameraController.create(fakeStage, fakeSpace, {
      model: () => fakeModel,
      attention: () => new Set(),
      timeXs: () => fakeModel.LX[1],
      sidePoints: () => new Map(),
      stops: () => [{ id: 's0', index: 0 }, { id: 's1', index: 1 }],
      select() {},
      timeChanged() {},
      placeStatus() {},
      sideVisible() {},
      reduced: () => true,
    });
    ctrl.turn(true, 's1', { instant: true });
    ctrl.setViewMode('cylinder');
    assert.equal(ctrl.getViewMode(), 'cylinder');
    assert(capturedGroundHooks.view() !== null, 'ground input (pan/scrub/hop) remains active in cylinder mode');
    const beforeLane = fakeSceneEl.dataset.viewLane;
    capturedTravelHooks.shift(1, false);
    assert.notEqual(fakeSceneEl.dataset.viewLane, beforeLane, 'arrow-key lane shift works in cylinder mode');
    capturedTravelHooks.shift(-1, false);
    assert.equal(fakeSceneEl.dataset.viewLane, beforeLane, 'arrow-key lane shift returns to shared lane in cylinder mode');
    capturedTravelHooks.step(1, null, false);
    assert.equal(fakeSceneEl.dataset.travelState, 's0', 'vertical time scroll into history works in cylinder mode');
    assert(renderCount > 0, 'scene rendered through camera-controller in cylinder mode');
  } finally {
    for (const [k, v] of Object.entries(savedGlobals)) {
      if (v === undefined) delete global[k];
      else global[k] = v;
    }
  }
}

// 7. #12 UI: Extensions (MCP Connectors) checkboxes in New Episode composer
{
  function makeEl(tag) {
    const el = {
      tagName: String(tag).toUpperCase(),
      id: '',
      className: '',
      textContent: '',
      value: '',
      type: '',
      checked: false,
      hidden: false,
      disabled: false,
      open: false,
      dataset: {},
      attrs: {},
      children: [],
      parentElement: null,
      listeners: {},
      setAttribute(k, v) { this.attrs[k] = String(v); if (k === 'id') this.id = String(v); },
      getAttribute(k) { return this.attrs[k] ?? null; },
      removeAttribute(k) { delete this.attrs[k]; },
      append(...nodes) {
        for (const n of nodes) {
          if (!n) continue;
          const node = typeof n === 'string' ? { nodeType: 3, textContent: n } : n;
          node.parentElement = this;
          this.children.push(node);
        }
      },
      insertBefore(node, ref) {
        node.parentElement = this;
        const idx = this.children.indexOf(ref);
        if (idx >= 0) this.children.splice(idx, 0, node);
        else this.children.push(node);
      },
      replaceChildren(...nodes) {
        this.children = [];
        this.append(...nodes);
      },
      addEventListener(ev, fn) { (this.listeners[ev] = this.listeners[ev] || []).push(fn); },
      dispatch(ev) { for (const fn of (this.listeners[ev] || [])) fn({ target: this, preventDefault() {}, stopPropagation() {} }); },
      setCustomValidity() {},
      reportValidity() { return true; },
      showModal() { this.open = true; },
      close() { this.open = false; },
      get firstChild() { return this.children[0] || null; },
      get nextSibling() {
        if (!this.parentElement) return null;
        const i = this.parentElement.children.indexOf(this);
        return i >= 0 ? this.parentElement.children[i + 1] || null : null;
      },
      querySelector(sel) {
        const all = this.querySelectorAll(sel);
        return all[0] || null;
      },
      querySelectorAll(sel) {
        const out = [];
        const walk = node => {
          for (const c of (node.children || [])) {
            if (sel.startsWith('#') && c.id === sel.slice(1)) out.push(c);
            else if (sel.startsWith('.') && String(c.className || '').split(/\s+/).includes(sel.slice(1))) out.push(c);
            walk(c);
          }
        };
        walk(this);
        return out;
      },
    };
    return el;
  }

  const byIdMap = new Map();
  const reg = (id, tag) => { const el = makeEl(tag); el.id = id; byIdMap.set(id, el); return el; };
  const dialog = reg('episode-draft', 'dialog');
  dialog.dataset.catalog = JSON.stringify([{ name: 'safe-dev', repo: 'org/world', base: 'dev', commit: 'abc12345', host: 'claude', seconds: 3600, grants: [] }]);
  const composeBtn = reg('compose-btn', 'button');
  const form = reg('draft-form', 'form');
  const taskSection = makeEl('section');
  const task = reg('draft-task', 'textarea');
  taskSection.append(task);
  const boundarySection = makeEl('section');
  const authorityArea = reg('draft-authority', 'div');
  boundarySection.append(authorityArea);
  form.append(taskSection, boundarySection);
  dialog.append(form);
  for (const [id, tag] of [
    ['draft-title', 'h1'], ['draft-parent', 'span'], ['draft-close', 'button'],
    ['draft-review', 'section'], ['draft-repos', 'div'], ['draft-presets', 'div'],
    ['draft-hosts', 'div'], ['draft-model', 'input'], ['draft-ttl', 'input'],
    ['draft-apps', 'div'], ['draft-apps-fieldset', 'fieldset'], ['draft-presets-fieldset', 'fieldset'],
    ['draft-mode-tabs', 'div'], ['draft-mode-app', 'button'], ['draft-mode-preset', 'button'],
    ['draft-mode-app-count', 'span'],
  ]) reg(id, tag);

  const fakeDoc = {
    getElementById: id => byIdMap.get(id) || dialog.querySelector('#' + id),
    createElement: makeEl,
    querySelector: sel => dialog.querySelector(sel),
  };
  const fakeWin = {};
  const api = composer.mountComposer(fakeDoc, fakeWin);
  assert(api, 'mountComposer returns API');
  api.setLiveSurfaceData({
    directory: {
      apps: [],
      packages: [],
      connectors: [
        { name: 'github-read', tools: ['list_prs', 'get_issue'] },
        { name: 'ailang-messages', tools: ['inbox_list', 'send_message'] },
        { name: 'world-inspect', tools: ['episode_status'] },
        { name: 'docparse', tool_count: 3 },
      ],
    },
  });
  const extBox = dialog.querySelector('#draft-extensions');
  assert(extBox && !extBox.hidden, 'Extensions collapsible box is visible when connectors exist');
  const checks = extBox.querySelectorAll('.draft-ext-check');
  assert.equal(checks.length, 4, 'renders checkbox for each MCP connector');
  const rows = extBox.querySelectorAll('.draft-ext-tools');
  assert(rows.some(r => r.textContent.includes('list_prs, get_issue')), 'displays tool names per connector');
  checks[0].checked = true;
  checks[0].dispatch('change');
  checks[2].checked = true;
  checks[2].dispatch('change');
  assert.deepEqual(api.getSelectedConnectors(), ['github-read', 'world-inspect']);
}

console.log('ALL AUDIT UX ASSERTIONS PASSED');
`
	if err := os.WriteFile(filepath.Join(dir, "harness.js"), []byte(harness), 0o600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, filepath.Join(dir, "harness.js"))
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node harness failed: %v\n%s", err, out)
	}
}
