package surfacepage

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHeadNodePreviewCostAndFinishAction(t *testing.T) {
	scriptPath, err := filepath.Abs(filepath.Join("app", "head-node-preview.js"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(src), "innerHTML") {
		t.Fatal("head-node-preview.js must not use innerHTML (DOM nodes + textContent only)")
	}

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is required for head-node-preview tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, node, "-e", headNodePreviewHarness, scriptPath).CombinedOutput()
	if err != nil {
		t.Fatalf("head-node-preview test failed: %v\n%s", err, out)
	}
}

const headNodePreviewHarness = `
const assert = require('node:assert/strict');
const preview = require(process.argv[1]);

// Lightweight DOM mock (zero innerHTML).
function makeDoc() {
  class Node {
    constructor(tag, text) {
      this.tagName = tag ? tag.toUpperCase() : '#text';
      this._text = text ?? '';
      this.className = '';
      this.id = '';
      this.hidden = false;
      this.attrs = {};
      this.style = { setProperty() {}, removeProperty() {} };
      this.childNodes = [];
      this.listeners = {};
      this.ownerDocument = doc;
    }
    get textContent() {
      if (this.tagName === '#text') return this._text;
      if (this.childNodes.length) return this.childNodes.map(c => c.textContent).join('');
      return this._text;
    }
    set textContent(v) {
      this._text = String(v ?? '');
      this.childNodes = [];
    }
    setAttribute(k, v) { this.attrs[k] = String(v); }
    getAttribute(k) { return this.attrs[k] ?? null; }
    removeAttribute(k) { delete this.attrs[k]; }
    append(...nodes) {
      for (const n of nodes) this.childNodes.push(typeof n === 'string' ? new Node(null, n) : n);
    }
    replaceChildren(...nodes) {
      this.childNodes = [];
      this.append(...nodes);
    }
    addEventListener(type, fn) {
      (this.listeners[type] ||= []).push(fn);
    }
    click() {
      for (const fn of this.listeners.click || []) fn({ stopPropagation() {} });
    }
    find(pred) {
      if (pred(this)) return this;
      for (const c of this.childNodes) {
        const hit = c.find(pred);
        if (hit) return hit;
      }
      return null;
    }
  }
  const doc = {
    documentElement: { clientWidth: 1200, clientHeight: 800 },
    createElement: tag => new Node(tag),
    createTextNode: text => new Node(null, text),
  };
  return doc;
}

// 1. Cost pill formatting.
assert.equal(preview.formatCostPill(null), '');
assert.equal(preview.formatCostPill({ billed_usd: 0.42, tokens: 18400, model_calls: 12 }), '$0.42 · 18.4k tok · 12 calls');
assert.equal(preview.formatCostPill({ list_price_usd: 0.0035, tokens_in: 800, tokens_out: 200, model_calls: 1 }), '$0.0035 · 1k tok · 1 call');

// 2. Cost pill + breakdown DOM rendering (present vs absent).
const doc = makeDoc();
assert.equal(preview.createCostPill(doc, null), null);
assert.equal(preview.createCostBreakdown(doc, null), null);

const cost = {
  tokens: 18400,
  tokens_in: 11200,
  tokens_cached: 4300,
  tokens_out: 2900,
  model_calls: 12,
  list_price_usd: 0.45,
  billed_usd: 0.42,
  grading_usd: 0.03,
  billing_source: 'metered',
};
const pill = preview.createCostPill(doc, cost);
assert.equal(pill.textContent, '$0.42 · 18.4k tok · 12 calls');
assert.equal(pill.getAttribute('data-billing-source'), 'metered');

const breakdown = preview.createCostBreakdown(doc, cost);
assert(breakdown.textContent.includes('Billed $0.42 (metered)'), breakdown.textContent);
assert(breakdown.textContent.includes('List $0.45'), breakdown.textContent);
assert(breakdown.textContent.includes('Grading $0.03'), breakdown.textContent);
assert(breakdown.textContent.includes('11.2k in · 4.3k cached · 2.9k out'), breakdown.textContent);
assert(breakdown.textContent.includes('Calls 12'), breakdown.textContent);

// 3. Finish & Open PR action: completed without PR + pending vr-* confirmation.
const completedNode = {
  id: 'repo0:episode:ep-done',
  kind: 'open',
  episode: 'ep-done',
  open: { state: 'ended', label: 'session ended; outcome unknown', sessionLive: false },
  run: { episode: 'ep-done', preset: 'ailang-world-dev' },
  cost,
};
const vrID = 'vr-0123456789abcdef';
const confirmBox = preview.createFinishAction(doc, completedNode, {
  confirmations: [
    { id: 'vr-invalid', episode: 'ep-done' },
    { id: 'vr-fedcba9876543210', episode: 'other-ep' },
    { id: vrID, episode: 'ep-done', repository: 'sunholo-data/ailang-world', head: 'world/ep-done', sha: 'abcdef1234567890' },
  ],
});
assert.equal(confirmBox.getAttribute('data-finish-action'), 'confirm');
const link = confirmBox.find(n => n.tagName === 'A');
assert.equal(link.textContent, 'Confirm & Open PR (Passkey)');
assert.equal(link.getAttribute('href'), '/surface/confirm/' + vrID);
assert(confirmBox.textContent.includes('sunholo-data/ailang-world · world/ep-done @ abcdef12'), confirmBox.textContent);

// 4. Finish & Open PR action: completed without PR + no pending confirmation -> CLI copy button.
let copiedText = '';
const cliBox = preview.createFinishAction(doc, completedNode, {
  confirmations: [],
  copy: text => { copiedText = text; },
});
assert.equal(cliBox.getAttribute('data-finish-action'), 'cli');
assert(cliBox.textContent.includes('Finish & Open PR'), cliBox.textContent);
const wantCmd = 'ailang-worldd episode finish ep-done --preset ailang-world-dev --ready --confirm-on-surface';
assert.equal(cliBox.find(n => n.tagName === 'CODE').textContent, wantCmd);
const copyBtn = cliBox.find(n => n.tagName === 'BUTTON');
assert.equal(copyBtn.getAttribute('data-copy-cli'), wantCmd);
copyBtn.click();
assert.equal(copiedText, wantCmd);
assert.equal(copyBtn.textContent, 'Copied');

// 5. Live episode or episode with PR does not show Finish CLI section.
assert.equal(preview.createFinishAction(doc, { ...completedNode, open: { state: 'running', sessionLive: true } }, { confirmations: [] }), null);
assert.equal(preview.createFinishAction(doc, { ...completedNode, pr: 861 }, { confirmations: [] }), null);

// 6. Full preview.create(scene, options).render(model, id) integration check.
const tip = doc.createElement('div');
tip.className = 'hc-inspect-tip';
const scene = {
  ownerDocument: doc,
  querySelector: sel => (sel === '.hc-inspect-tip' ? tip : null),
  getBoundingClientRect: () => ({ left: 0, top: 0, right: 1000, bottom: 700 }),
};
const instance = preview.create(scene, { confirmations: () => [] });
const model = {
  N: { 'repo0:episode:ep-done': { ...completedNode, lane: 'repo0:brane:shared', title: 'Ship cost telemetry' } },
  LANES: { 'repo0:brane:shared': { colour: '#497a82' } },
  parents: {},
  kids: {},
  laneTitle: () => 'repo0 · dev',
  recordKind: () => 'episode',
  recordLabel: () => 'Episode',
};
instance.render(model, 'repo0:episode:ep-done');
assert(tip.find(n => n.getAttribute('data-cost-pill') === ''), 'cost pill missing in preview render');
assert(tip.find(n => n.getAttribute('data-cost-breakdown') === ''), 'cost breakdown missing in preview render');
assert(tip.find(n => n.getAttribute('data-finish-action') === 'cli'), 'finish action missing in preview render');

// Node without cost omits cost pill & breakdown.
model.N['repo0:episode:ep-plain'] = {
  id: 'repo0:episode:ep-plain',
  kind: 'open',
  episode: 'ep-plain',
  lane: 'repo0:brane:shared',
  title: 'Plain live episode',
  open: { state: 'running', label: 'session live', sessionLive: true },
};
instance.render(model, 'repo0:episode:ep-plain');
assert.equal(tip.find(n => n.getAttribute('data-cost-pill') === ''), null);
assert.equal(tip.find(n => n.getAttribute('data-cost-breakdown') === ''), null);
assert.equal(tip.find(n => n.getAttribute('data-finish-action') !== null), null);
`
