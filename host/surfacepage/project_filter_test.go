package surfacepage

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProjectFilterMarkupAndZeroInnerHTML(t *testing.T) {
	if !bytes.Contains(AppShell, []byte(`<nav id="project-filter-bar" class="project-filter-bar" aria-label="Project filter" hidden></nav>`)) {
		t.Fatal("AppShell is missing #project-filter-bar")
	}
	for _, cls := range []string{".project-filter-bar", ".pfb-modes", ".pfb-search", ".pfb-pill", ".pfb-pin", ".pfb-quiet", ".pfb-toggle-btn"} {
		if !bytes.Contains(AppStyle, []byte(cls)) {
			t.Errorf("AppStyle is missing %s", cls)
		}
	}
	src := string(timelineScript)
	start := strings.Index(src, "// ---------- Project Filter Bar")
	end := strings.Index(src, "if (typeof module !== 'undefined') module.exports =")
	if start < 0 || end <= start {
		t.Fatal("could not locate Project Filter Bar section in app/app.js")
	}
	section := src[start:end]
	for _, banned := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write"} {
		if strings.Contains(section, banned) {
			t.Fatalf("Project Filter Bar section must not use %s", banned)
		}
	}
}

func TestProjectFilterBehaviorAndDOM(t *testing.T) {
	node := os.Getenv("WORLD_EXEC_NODE")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Skip("node unavailable locally")
		}
	}
	dir := t.TempDir()
	files := map[string][]byte{
		"app.js":     AppScript,
		"harness.js": []byte(projectFilterHarness),
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, filepath.Join(dir, "harness.js"))
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node harness: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "PROJECT FILTER PASS") {
		t.Fatalf("harness manifest missing: %s", out)
	}
}

const projectFilterHarness = `
const assert = require('node:assert/strict');
const app = require('./app.js');
const pf = app.projectFilter;
assert(pf && typeof pf.filterProjectsAndModel === 'function', 'projectFilter exports missing');

// Strict zero-innerHTML DOM mock.
class MockElement {
  constructor(tag, doc) {
    this.tagName = String(tag).toUpperCase();
    this.doc = doc;
    this.children = [];
    this.parentNode = null;
    this.attrs = new Map();
    this.listeners = new Map();
    this.className = '';
    this.id = '';
    this.type = '';
    this.value = '';
    this.open = false;
    this._textContent = '';
  }
  get firstChild() { return this.children[0] || null; }
  get textContent() { return this._textContent; }
  set textContent(v) { this._textContent = String(v); }
  get innerHTML() { throw new Error('innerHTML read forbidden'); }
  set innerHTML(_) { throw new Error('innerHTML write forbidden'); }
  get outerHTML() { throw new Error('outerHTML read forbidden'); }
  set outerHTML(_) { throw new Error('outerHTML write forbidden'); }
  insertAdjacentHTML() { throw new Error('insertAdjacentHTML forbidden'); }
  setAttribute(k, v) { this.attrs.set(String(k), String(v)); }
  getAttribute(k) { return this.attrs.has(String(k)) ? this.attrs.get(String(k)) : null; }
  appendChild(child) {
    if (child.parentNode) child.parentNode.removeChild(child);
    child.parentNode = this;
    this.children.push(child);
    return child;
  }
  removeChild(child) {
    const i = this.children.indexOf(child);
    if (i >= 0) {
      this.children.splice(i, 1);
      child.parentNode = null;
    }
    return child;
  }
  addEventListener(type, fn) {
    if (!this.listeners.has(type)) this.listeners.set(type, []);
    this.listeners.get(type).push(fn);
  }
  dispatch(type, event = {}) {
    const fns = this.listeners.get(type) || [];
    for (const fn of fns) fn(event);
  }
  findAll(pred, out = []) {
    if (pred(this)) out.push(this);
    for (const c of this.children) c.findAll(pred, out);
    return out;
  }
  findOne(pred) { return this.findAll(pred)[0] || null; }
}

function makeDoc() {
  const doc = {
    activeElement: null,
    createElement(tag) { return new MockElement(tag, doc); },
  };
  return doc;
}

function makeStorage(initial = {}) {
  const map = new Map(Object.entries(initial));
  return {
    getItem(k) { return map.has(k) ? map.get(k) : null; },
    setItem(k, v) { map.set(k, String(v)); },
    dump() { return Object.fromEntries(map.entries()); },
  };
}

const NOW = '2026-12-08T12:00:00Z';
const RECENT = '2026-12-08T10:30:00Z';
const OLD = '2026-11-20T08:00:00Z';

function buildMultiRepoModel(count) {
  const repos = [];
  const lanes = [];
  const links = [];
  const names = ['ailang-world', 'ailang', 'multivac', 'herdr', 'sunholo-docs', 'evil<img src=x onerror=1>'];
  for (let i = 0; i < count; i++) {
    const id = 'proj-' + i;
    const shared = id + ':shared';
    repos.push({ id, name: names[i] || ('Project ' + i), shared });
    lanes.push({
      key: shared,
      repo: id,
      name: (names[i] || id) + ' main',
      states: [{ id: id + '-base', kind: 'shared', label: 'base', at: OLD, rank: i * 10 }],
    });
  }
  // proj-0: live session + routine scheduled completed run
  lanes.push({
    key: 'proj-0:brane:open',
    repo: 'proj-0',
    name: 'Open',
    states: [
      { id: 's-live', kind: 'open', episode: 'feat-ui', title: 'Feature UI', at: RECENT, rank: 100, open: { sessionLive: true, state: 'live' } },
      { id: 's-sched-done', kind: 'open', episode: 'docs-mission-001', title: 'Docs mission', at: OLD, rank: 90, open: { sessionLive: false, state: 'ended' } },
    ],
  });
  // proj-1: approval-pending routine scheduled run + failed routine scheduled run + completed heartbeat
  if (count > 1) {
    lanes.push({
      key: 'proj-1:brane:open',
      repo: 'proj-1',
      name: 'Open',
      states: [
        { id: 's-sched-pending', kind: 'open', episode: 'mission-nightly-42', title: 'Nightly mission', at: RECENT, rank: 101, open: { sessionLive: false, state: 'ended' } },
        { id: 's-sched-failed', kind: 'open', episode: 'ple-sync-9', title: 'PLE sync', at: RECENT, rank: 102, open: { sessionLive: false, state: 'push-failed' } },
        { id: 's-sched-live', kind: 'open', episode: 'heartbeat-7', title: 'Heartbeat check', at: RECENT, rank: 103, open: { sessionLive: true, state: 'live' } },
        { id: 's-sched-idle', kind: 'open', episode: 'heartbeat-6', title: 'Heartbeat check', at: OLD, rank: 88, open: { sessionLive: false, state: 'ended' } },
      ],
    });
  }
  // proj-2: recent non-scheduled step (within 24h)
  if (count > 2) {
    lanes.push({
      key: 'proj-2:brane:work',
      repo: 'proj-2',
      name: 'Work',
      states: [
        { id: 's-recent', kind: 'step', episode: 'w301', title: 'Recent step', at: RECENT, rank: 104 },
      ],
    });
  }
  // proj-3: only completed routine scheduled run (should become quiet when hideScheduled is true!)
  if (count > 3) {
    lanes.push({
      key: 'proj-3:brane:open',
      repo: 'proj-3',
      name: 'Open',
      states: [
        { id: 's-proj3-sched', kind: 'open', episode: 'ple-cleanup-1', title: 'ple-cleanup', at: RECENT, rank: 105, open: { sessionLive: false, state: 'ended' } },
      ],
    });
  }
  // proj-4 and proj-5: completely quiet (only old shared baseline)
  links.push({ from: 'proj-0-base', to: 's-live' });
  links.push({ from: 'proj-0-base', to: 's-sched-done' });
  return { schema: 'world/surface-model/v2', now: NOW, repos, lanes, links };
}

// 1. <= 4 projects defaults to 'all' (shows all)
{
  const small = buildMultiRepoModel(4);
  const res = pf.filterProjectsAndModel(small, { mode: 'auto' }, { pendingEpisodes: new Set(['mission-nightly-42']) });
  assert.equal(res.effectiveMode, 'all');
  assert.equal(res.visibleProjects.length, 4);
  assert.equal(res.quietProjects.length, 0);
  assert.equal(res.model.repos.length, 4);
}

// 2. > 4 projects defaults to 'active', grouping quiet projects into quietProjects
const full = buildMultiRepoModel(6);
const pending = new Set(['mission-nightly-42']);
{
  const res = pf.filterProjectsAndModel(full, { mode: 'auto' }, { pendingEpisodes: pending });
  assert.equal(res.effectiveMode, 'active');
  assert.deepEqual(res.visibleProjects.map(p => p.id), ['proj-0', 'proj-1', 'proj-2', 'proj-3']);
  assert.deepEqual(res.quietProjects.map(p => p.id), ['proj-4', 'proj-5']);
  assert.deepEqual(res.model.repos.map(r => r.id), ['proj-0', 'proj-1', 'proj-2', 'proj-3']);
  assert.equal(res.visibleProjects[0].status, 'live');
  assert.equal(res.visibleProjects[1].status, 'pending');
  assert.equal(res.visibleProjects[2].status, 'recent');
  assert.equal(res.quietProjects[0].status, 'quiet');
}

// 3. Routine scheduled runs hiding preserves live, pending, and failed while hiding completed/idle
{
  const res = pf.filterProjectsAndModel(full, { mode: 'active', hideScheduled: true }, { pendingEpisodes: pending });
  // proj-3 only had a completed routine scheduled run, so it is now quiet!
  assert.deepEqual(res.visibleProjects.map(p => p.id), ['proj-0', 'proj-1', 'proj-2']);
  assert.deepEqual(res.quietProjects.map(p => p.id), ['proj-3', 'proj-4', 'proj-5']);
  const stateIds = new Set(res.model.lanes.flatMap(l => (l.states || []).map(s => s.id)));
  assert(stateIds.has('s-live'), 'live non-scheduled kept');
  assert(!stateIds.has('s-sched-done'), 'completed docs-mission hidden');
  assert(stateIds.has('s-sched-pending'), 'approval-pending mission-* preserved');
  assert(stateIds.has('s-sched-failed'), 'failed ple-* preserved');
  assert(stateIds.has('s-sched-live'), 'live heartbeat preserved');
  assert(!stateIds.has('s-sched-idle'), 'idle heartbeat hidden');
  assert(stateIds.has('proj-0-base'), 'shared baseline preserved');
}

// 3b. Row 296(b): high-signal scheduled Review Briefs stay visible while routine [fyi] runs hide
{
  const fyiSched = { id: 's-fyi', kind: 'open', episode: 'sched-20270102t050000z-aaaa1111', title: 'Review Brief · Nightly Audit', signalTag: '[fyi]', signalTier: 'fyi', open: { sessionLive: false, state: 'ended' } };
  const gapSched = { id: 's-gap', kind: 'open', episode: 'sched-20270102t050500z-bbbb2222', title: '[ROADMAP-GAP] Review Brief · World Mission', open: { sessionLive: false, state: 'ended' } };
  const decSched = { id: 's-dec', kind: 'open', episode: 'sched-20270102t051000z-cccc3333', title: 'Review Brief · World Mission', signalTag: '[DECISION]', signalTier: 'high', open: { sessionLive: false, state: 'ended' } };
  const dgSched = { id: 's-dg', kind: 'open', episode: 'sched-20270102t051500z-dddd4444', title: '[DOWNGRADED] Review Brief · Docs Mission', open: { sessionLive: false, state: 'ended' } };
  assert.equal(pf.hasHighSignalTag(fyiSched), false);
  assert.equal(pf.hasHighSignalTag(gapSched), true);
  assert.equal(pf.hasHighSignalTag(decSched), true);
  assert.equal(pf.hasHighSignalTag(dgSched), true);
  assert.equal(pf.shouldHideScheduledState(fyiSched), true, 'routine [fyi] scheduled episode stays quiet');
  assert.equal(pf.shouldHideScheduledState(gapSched), false, '[ROADMAP-GAP] scheduled episode must stay visible');
  assert.equal(pf.shouldHideScheduledState(decSched), false, '[DECISION] scheduled episode must stay visible');
  assert.equal(pf.shouldHideScheduledState(dgSched), false, '[DOWNGRADED] scheduled episode must stay visible');
}

// 4. Pinning persistence under world.pinnedProjects.v1 + safe try/catch fallback
{
  const store = makeStorage();
  let pinned = pf.loadPinnedProjects(store);
  assert.equal(pinned.size, 0);
  pinned = pf.togglePinnedProject(pinned, 'proj-4', store);
  pinned = pf.togglePinnedProject(pinned, 'proj-0', store);
  assert.equal(store.getItem('world.pinnedProjects.v1'), '["proj-0","proj-4"]');
  const reloaded = pf.loadPinnedProjects(store);
  assert.deepEqual([...reloaded].sort(), ['proj-0', 'proj-4']);

  // Pinned mode shows only pinned projects
  const res = pf.filterProjectsAndModel(full, { mode: 'pinned', pinned: reloaded }, { pendingEpisodes: pending });
  assert.equal(res.effectiveMode, 'pinned');
  assert.deepEqual(res.visibleProjects.map(p => p.id), ['proj-0', 'proj-4']);
  assert.equal(res.quietProjects.length, 0);
  assert.deepEqual(res.model.repos.map(r => r.id), ['proj-0', 'proj-4']);

  // Unpin removes and persists
  pinned = pf.togglePinnedProject(reloaded, 'proj-0', store);
  assert.equal(store.getItem('world.pinnedProjects.v1'), '["proj-4"]');

  // Broken/throwing storage never throws
  const broken = {
    getItem() { throw new Error('SecurityError'); },
    setItem() { throw new Error('QuotaExceededError'); },
  };
  assert.equal(pf.loadPinnedProjects(broken).size, 0);
  assert.equal(pf.savePinnedProjects(new Set(['proj-1']), broken), false);
  const corrupt = makeStorage({ 'world.pinnedProjects.v1': '{not-json' });
  assert.equal(pf.loadPinnedProjects(corrupt).size, 0);
}

// 5. Search filtering + click-to-focus single project
{
  const resSearch = pf.filterProjectsAndModel(full, { mode: 'all', query: 'sunholo' }, { pendingEpisodes: pending });
  assert.deepEqual(resSearch.visibleProjects.map(p => p.id), ['proj-4']);
  assert.deepEqual(resSearch.model.repos.map(r => r.id), ['proj-4']);

  const resFocus = pf.filterProjectsAndModel(full, { mode: 'all', focusedProject: 'proj-2' }, { pendingEpisodes: pending });
  assert.equal(resFocus.visibleProjects.length, 6, 'pills still list all projects when focusing one');
  assert.deepEqual(resFocus.model.repos.map(r => r.id), ['proj-2'], 'canvas model focuses only proj-2');
}

// 6. DOM rendering with zero innerHTML, focus preservation on search input, Quiet tray, and interactive handlers
{
  const doc = makeDoc();
  const bar = doc.createElement('nav');
  bar.id = 'project-filter-bar';
  const store = makeStorage();
  const state = { mode: 'auto', query: '', focusedProject: '', pinned: pf.loadPinnedProjects(store), hideScheduled: false };

  function rerender() {
    const res = pf.filterProjectsAndModel(full, state, { pendingEpisodes: pending });
    pf.renderProjectFilterBar(bar, doc, res, {
      onMode: m => { state.mode = m; state.focusedProject = ''; rerender(); },
      onSearch: q => { state.query = q; rerender(); },
      onFocusProject: id => { state.focusedProject = state.focusedProject === id ? '' : id; rerender(); },
      onTogglePin: id => { state.pinned = pf.togglePinnedProject(state.pinned, id, store); rerender(); },
      onToggleScheduled: () => { state.hideScheduled = !state.hideScheduled; rerender(); },
      onReset: () => { state.mode = 'all'; state.query = ''; state.focusedProject = ''; rerender(); },
    });
    return res;
  }

  let res = rerender();
  // Heads keeps the controls and collapses only the duplicate project list.
  const disclosure = bar._pfbDisclosure;
  assert.equal(disclosure.hidden, true);
  assert.equal(bar._pfbPills.hidden, false);
  pf.syncProjectDisclosure(bar, true);
  assert.equal(disclosure.hidden, false);
  assert.equal(disclosure.getAttribute('aria-expanded'), 'false');
  assert.equal(bar._pfbPills.hidden, true);
  disclosure.dispatch('click');
  assert.equal(bar._pfbPills.hidden, false);
  assert.equal(disclosure.getAttribute('aria-expanded'), 'true');
  disclosure.dispatch('click');
  pf.syncProjectDisclosure(bar, false);
  assert.equal(bar._pfbPills.hidden, false, 'Timeline restores the list');

  // Verify mode buttons
  const activeBtn = bar.findOne(el => el.getAttribute('data-pfb-mode') === 'active');
  const pinnedBtn = bar.findOne(el => el.getAttribute('data-pfb-mode') === 'pinned');
  const allBtn = bar.findOne(el => el.getAttribute('data-pfb-mode') === 'all');
  assert.equal(activeBtn.getAttribute('aria-pressed'), 'true');
  assert.equal(pinnedBtn.getAttribute('aria-pressed'), 'false');
  assert.equal(allBtn.getAttribute('aria-pressed'), 'false');

  // Verify Quiet projects (2) <details> tray
  const quietDetails = bar.findOne(el => el.tagName === 'DETAILS' && el.getAttribute('data-pfb-quiet') === '1');
  assert(quietDetails, 'Quiet projects <details> tray rendered in active mode');
  const quietSummary = quietDetails.findOne(el => el.tagName === 'SUMMARY');
  assert.equal(quietSummary.textContent, 'Quiet projects (2)');
  pf.syncProjectDisclosure(bar, true);
  assert.equal(quietSummary.textContent, 'Quiet (2)');
  assert.equal(quietSummary.getAttribute('aria-label'), 'Quiet projects (2)');
  assert.equal(pf.syncProjectDisclosure(bar, true), false, 'stable Heads layout');
  pf.syncProjectDisclosure(bar, false);
  assert.equal(quietSummary.textContent, 'Quiet projects (2)');

  // Live updates keep the focused disclosure mounted, even when counts change.
  doc.activeElement = quietSummary;
  quietDetails.open = true;
  state.hideScheduled = true;
  rerender();
  assert.equal(bar.findOne(el => el.tagName === 'SUMMARY'), quietSummary);
  assert.equal(quietSummary.textContent, 'Quiet projects (3)');
  assert.equal(quietSummary.getAttribute('aria-label'), 'Quiet projects (3)');
  assert.equal(quietDetails.open, true);
  state.hideScheduled = false;
  rerender();

  // Verify hostile name rendered via textContent without innerHTML
  const evilPill = quietDetails.findOne(el => el.getAttribute('data-pfb-project') === 'proj-5');
  assert(evilPill, 'proj-5 in quiet tray');
  const evilName = evilPill.findOne(el => el.className === 'pfb-pill-name');
  assert.equal(evilName.textContent, 'evil<img src=x onerror=1>');

  // Escape from a tray control closes only the tray and restores keyboard focus.
  quietSummary.focus = () => { doc.activeElement = quietSummary; };
  doc.activeElement = evilPill;
  quietDetails.open = true;
  let prevented = 0, stopped = 0;
  const escape = { key: 'Escape', target: evilPill,
    preventDefault() { prevented++; }, stopPropagation() { stopped++; } };
  quietDetails.dispatch('keydown', { ...escape, key: 'Tab' });
  quietDetails.dispatch('keydown', { ...escape, isComposing: true });
  quietDetails.dispatch('keydown', { ...escape, defaultPrevented: true });
  assert.equal(quietDetails.open, true);
  assert.equal(doc.activeElement, evilPill);
  quietDetails.dispatch('keydown', escape);
  assert.equal(quietDetails.open, false);
  assert.equal(doc.activeElement, quietSummary);
  quietDetails.dispatch('keydown', { ...escape, target: quietSummary });
  assert.equal(prevented, 1, 'closed tray leaves Escape available');
  assert.equal(stopped, 1, 'open tray stops Escape before page navigation');
  quietDetails.open = true;

  // Verify clicking a quiet project focuses it
  evilPill.dispatch('click');
  assert.equal(state.focusedProject, 'proj-5');
  // Clicking again clears focus
  const focusedPill = bar.findOne(el => el.getAttribute('data-pfb-project') === 'proj-5');
  assert.equal(focusedPill.getAttribute('aria-pressed'), 'true');
  focusedPill.dispatch('click');
  assert.equal(state.focusedProject, '');

  // Verify pinning via star button persists
  const pinBtn0 = bar.findOne(el => el.getAttribute('data-pfb-pin') === 'proj-0');
  assert.equal(pinBtn0.textContent, '☆');
  pinBtn0.dispatch('click', { stopPropagation() {} });
  assert.equal(store.getItem('world.pinnedProjects.v1'), '["proj-0"]');
  assert.equal(bar.findOne(el => el.getAttribute('data-pfb-pin') === 'proj-0').textContent, '★');

  // Verify search input keeps identity while typing
  const searchEl = bar.findOne(el => el.id === 'project-filter-search');
  assert.equal(searchEl.getAttribute('placeholder'), 'Filter projects…');
  doc.activeElement = searchEl;
  searchEl.value = 'ailang';
  searchEl.dispatch('input');
  assert.equal(bar.findOne(el => el.id === 'project-filter-search'), searchEl, 'search input element preserved during live typing');
  assert.equal(state.query, 'ailang');
  pf.syncProjectDisclosure(bar, true);
  assert.equal(bar._pfbPills.hidden, false, 'Heads keeps search results visible');
  assert.equal(disclosure.hidden, true);

  // Verify Hide scheduled toggle button
  const schedBtn = bar.findOne(el => el.getAttribute('data-pfb-toggle-scheduled') === '1');
  assert.equal(schedBtn.getAttribute('aria-pressed'), 'false');
  schedBtn.dispatch('click');
  assert.equal(state.hideScheduled, true);
  assert.equal(bar.findOne(el => el.getAttribute('data-pfb-toggle-scheduled') === '1').getAttribute('aria-pressed'), 'true');
}

console.log('PROJECT FILTER PASS');
`
