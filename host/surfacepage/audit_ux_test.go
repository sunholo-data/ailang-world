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
		".hc-cylinder",
		".hc-cyl-card",
		".hc-cyl-vanish",
		".hc-cyl-ring",
		".hc-cyl-lane",
		".hc-cyl-compass-dot",
		".head-view-toggle",
		".draft-extensions",
		".draft-ext-row",
	} {
		if !bytes.Contains(AppStyle, []byte(cls)) {
			t.Errorf("AppStyle is missing %s", cls)
		}
	}
	for _, marker := range []string{
		"data-pfb-world-only",
		"data-decisions-btn",
		"data-refusal-diagnostics",
		"data-fix-refused-repo",
		"data-head-view-btn",
		"dataset.viewMode",
		"draft-extensions",
	} {
		if !bytes.Contains(AppScript, []byte(marker)) {
			t.Errorf("AppScript is missing %s", marker)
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
		"app.js":         timelineScript,
		"head-camera.js": headCamera,
		"composer.js":    composerScript,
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
  assert.match(app.episodePrimaryActionHTML(localEp, pendingConfirms, { finishBoxRendered: true }), /Approve with Passkey/);

  assert.match(app.episodePrimaryActionHTML(localEp, [], { finishBoxRendered: true }), /Copy finish CLI/);
  assert.match(app.episodePrimaryActionHTML(localEp, [], { finishBoxRendered: true }), /data-copy-cli="ailang-worldd episode finish w-local"/);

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
  ], '09:15');
  assert.match(src, /<details class="sources-details">/);
  assert.match(src, /1\/2 repos ok · checked 09:15/);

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
  assert.match(html, /dirty worktree &lt;unsafe&gt;/);
  assert.match(html, /data-fix-refused-repo="sunholo-platform"/);
  assert.match(html, /data-fix-refused-repo="daneel"/);
  assert.match(html, /Fix with World Assistant/);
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

// 6. #4: Heads Plane | Cylinder persistence & Rama O'Neill inner-barrel projection
{
  const store = new Map();
  const fakeStorage = {
    getItem: k => store.has(k) ? store.get(k) : null,
    setItem: (k, v) => store.set(k, String(v)),
  };
  assert.equal(cam.loadViewMode(fakeStorage), 'plane');
  cam.saveViewMode('cylinder', fakeStorage);
  assert.equal(cam.loadViewMode(fakeStorage), 'cylinder');

  const groups = [
    { id: 'repo-0', shared: 'repo-0:shared' },
    { id: 'repo-1', shared: 'repo-1:shared' },
    { id: 'repo-2', shared: 'repo-2:shared' },
    { id: 'repo-3', shared: 'repo-3:shared' },
    { id: 'repo-4', shared: 'repo-4:shared' },
    { id: 'repo-5', shared: 'repo-5:shared' },
    { id: 'repo-6', shared: 'repo-6:shared' },
    { id: 'repo-7', shared: 'repo-7:shared' },
  ];
  const proj = cam.cylinderProject(groups, { width: 1100, height: 540, focusIndex: 2, rotationOffset: 0 });
  assert.equal(proj.lanes.length, 8);
  assert.equal(proj.cx, 550);
  assert(Math.abs(proj.cy - 540 * 0.48) < 1e-6, 'vanishing circle centered at cy = H * 0.48');
  assert(Math.abs(proj.vanishingRadius - (proj.f * proj.R) / proj.zMax) < 1e-6, 'vanishing radius = f * R / zMax');

  // Concentric circular time rings centered on (cx, cy) with r = f * R / z
  assert(proj.rings.length >= 4, 'exposes concentric circular time rings');
  for (const ring of proj.rings) {
    assert.equal(ring.cx, proj.cx);
    assert.equal(ring.cy, proj.cy);
    assert(Math.abs(ring.r - (proj.f * proj.R) / ring.z) < 1e-6, 'ring radius matches f * R / z');
  }

  // Exact inner-barrel projection formula: u = cx + f*(R*cos(theta))/z, v = cy + f*(R*sin(theta))/z
  const focused = proj.lanes[2];
  assert.equal(focused.focused, true);
  assert.equal(focused.opacity, 1);
  assert.equal(focused.tiltDeg, 0);
  assert(Math.abs(focused.theta - Math.PI / 2) < 1e-6, 'focused lane sits at 6 o clock (theta = PI/2)');
  assert(Math.abs(focused.yScore - 1) < 1e-6, 'focused lane has yScore = sin(PI/2) = 1');

  const testZ = 2.5;
  const pt = focused.projectAtDepth(testZ);
  const expectedU = proj.cx + (proj.f * proj.R * Math.cos(focused.theta)) / testZ;
  const expectedV = proj.cy + (proj.f * proj.R * Math.sin(focused.theta)) / testZ;
  assert(Math.abs(pt.u - expectedU) < 1e-6 && Math.abs(pt.v - expectedV) < 1e-6, 'projectAtDepth matches inner-barrel (u, v)');

  // Ribbon polygon spans [theta - halfW, theta + halfW] from zMin to zMax
  assert.equal(focused.ribbon.length, 4, 'lane ribbon has 4 projected vertices');
  assert(Math.abs(focused.ribbon[0].z - proj.zMin) < 1e-6);
  assert(Math.abs(focused.ribbon[2].z - proj.zMax) < 1e-6);

  // Draw order: orderedLanes sorted ascending by yScore (ceiling first, 6 o clock floor last)
  assert.equal(proj.orderedLanes.length, 8);
  for (let i = 1; i < proj.orderedLanes.length; i++) {
    assert(proj.orderedLanes[i].yScore >= proj.orderedLanes[i - 1].yScore - 1e-9, 'orderedLanes sorted back-to-front by yScore');
  }
  assert.equal(proj.orderedLanes[proj.orderedLanes.length - 1].index, 2, 'focused 6 o clock lane renders last on top');

  // Opacity tiers: 1.0 at floor, 0.65-0.85 on lower walls (4-5 / 7-8 o clock), 0.22-0.35 on upper walls & ceiling
  const lowerWall = proj.lanes[1]; // theta = PI/2 - PI/4, sin = 0.707
  assert.equal(lowerWall.focused, false);
  assert(lowerWall.yScore > 0.1 && lowerWall.opacity >= 0.65 && lowerWall.opacity <= 0.85, 'lower wall opacity in 0.65-0.85');
  const ceiling = proj.lanes[6]; // opposite 12 o clock, sin = -1
  assert.equal(ceiling.focused, false);
  assert(ceiling.yScore < 0 && ceiling.opacity >= 0.22 && ceiling.opacity <= 0.35, 'ceiling opacity in 0.22-0.35');

  // Perspective recession along depth z
  const nearPt = focused.projectAtDepth(1.4);
  const farPt = focused.projectAtDepth(6.2);
  assert(farPt.y < nearPt.y, 'deeper time recedes upward toward vanishing circle at 6 o clock');
  assert(farPt.scale < nearPt.scale, 'deeper time shrinks in perspective');

  // Explicit roll rotates any lane to 6 o clock and shortestAngleDelta wraps cleanly across +/-PI
  const targetRoll = (5 * 2 * Math.PI) / groups.length;
  const rolled = cam.cylinderProject(groups, { width: 1100, height: 540, roll: targetRoll });
  assert(Math.abs(rolled.lanes[5].theta - Math.PI / 2) < 1e-6, 'explicit roll brings target repo to 6 o clock');
  assert.equal(rolled.lanes[5].focused, true);

  const wrapNeg = cam.shortestAngleDelta(0.1, 2 * Math.PI - 0.1);
  assert(Math.abs(wrapNeg - (-0.2)) < 1e-6, 'shortestAngleDelta wraps negatively across 0/2PI');
  const wrapPos = cam.shortestAngleDelta(2 * Math.PI - 0.1, 0.1);
  assert(Math.abs(wrapPos - 0.2) < 1e-6, 'shortestAngleDelta wraps positively across 2PI/0');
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
