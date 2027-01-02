package surfacepage

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestConnectorAuditCardsRenderClaimedBadgesDOMOnly(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is required for the connector audit UI test")
	}
	trajScript, err := filepath.Abs(filepath.Join("app", "node-trajectory.js"))
	if err != nil {
		t.Fatal(err)
	}
	appScript, err := filepath.Abs(filepath.Join("app", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, node, "-e", connectorAuditSurfaceHarness, trajScript, appScript).CombinedOutput()
	if err != nil {
		t.Fatalf("connector audit UI test failed: %v\n%s", err, out)
	}
}

const connectorAuditSurfaceHarness = `
const assert = require('node:assert/strict');
const { collapseCalls } = require(process.argv[1]);
const { mount, clear } = globalThis.WorldNodeTrajectory;
const { renderReviewConnectorCalls, reviewViewHTML } = require(process.argv[2]);

let innerHTMLTouched = false;
class FakeEl {
  constructor(tag) {
    this.tag = tag;
    this.ownerDocument = doc;
    this.children = [];
    this.attrs = {};
    this.className = '';
    this.textContent = '';
    this.isConnected = true;
    Object.defineProperty(this, 'innerHTML', {
      set() { innerHTMLTouched = true; throw new Error('innerHTML forbidden'); },
      get() { return ''; },
    });
  }
  append(...kids) { this.children.push(...kids); }
  appendChild(kid) { this.children.push(kid); return kid; }
  replaceChildren(...kids) { this.children = [...kids]; }
  removeChild(kid) { this.children = this.children.filter(c => c !== kid); }
  get firstChild() { return this.children[0] || null; }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  addEventListener() {}
  querySelector(sel) { return this.matches?.[sel] || null; }
  text() {
    return [this.textContent, ...this.children.map(c => typeof c === 'string' ? c : c.text())].filter(Boolean).join(' ');
  }
}
const doc = { createElement: tag => new FakeEl(tag) };

(async () => {
  // 1. node-trajectory.js renders Connector calls section with CLAIMED & replayed badges (DOM-only).
  clear();
  const front = new FakeEl('article');
  const body = new FakeEl('div');
  front.matches = { '[data-trajectory-body]': body };
  const requests = [];
  const getJSON = (url, signal) => new Promise(resolve => requests.push({ url, signal, resolve }));
  mount(front, { id: 'world:episode:ep-conn', brane: 'world:brane:open', run: { episode: 'ep-conn' } }, getJSON, true);
  assert.equal(requests.length, 1);
  requests[0].resolve({
    ok: true,
    body: {
      schema: 'world/surface-trajectory/v1',
      episode: 'ep-conn',
      world: {
        available: true,
        calls: [
          {
            entry: 12,
            at: '2027-01-02T09:00:00Z',
            tool: 'connector__github-read__list_issues',
            surface: 'mcp',
            status: 'ok',
            connector: { connector: 'github-read', tool: 'list_issues', mode: 'read', truth: 'CLAIMED', durationMs: 19, replayed: true },
          },
        ],
      },
      harness: { available: false, events: [] },
      connectors: {
        available: true,
        calls: [
          {
            at: '2027-01-02T09:00:00Z',
            connector: 'github-read',
            tool: 'list_issues',
            mode: 'read',
            truth: 'CLAIMED',
            status: 'ok',
            statusBadge: 'replayed',
            durationMs: 19,
            replayed: true,
          },
        ],
      },
    },
  });
  await new Promise(setImmediate);
  const trajText = body.text();
  assert.match(trajText, /Connector calls · 1/);
  assert.match(trajText, /Mcp\.Call/);
  assert.match(trajText, /github-read:list_issues/);
  assert.match(trajText, /CLAIMED/);
  assert.match(trajText, /replayed/);
  assert.match(trajText, /19ms/);

  // Connector calls stay unmerged in collapseCalls.
  const collapsed = collapseCalls([
    { entry: 1, tool: 'connector__gh__list', surface: 'mcp', target: 'gh:list', connector: { connector: 'gh', tool: 'list', truth: 'CLAIMED' } },
    { entry: 2, tool: 'connector__gh__list', surface: 'mcp', target: 'gh:list', connector: { connector: 'gh', tool: 'list', truth: 'CLAIMED' } },
  ]);
  assert.equal(collapsed.length, 2, 'connector calls must not be collapsed together');

  // 2. #review/<id> Conversation & Tools tab exposes the mount slot and renders CLAIMED cards DOM-only.
  const html = reviewViewHTML('ep-conn', {
    node: { id: 'world:episode:ep-conn', brane: 'world:brane:open', title: 'Test review', run: { episode: 'ep-conn' } },
    tab: 'conversation',
    conv: { status: 'verified', messages: [], connectors: [] },
  });
  assert.match(html, /data-review-connectors-slot/);

  const slot = new FakeEl('div');
  // Empty connectors renders nothing (UI Restraint Rule).
  renderReviewConnectorCalls(slot, [], doc);
  assert.equal(slot.children.length, 0);

  // Populated connectors renders CLAIMED badge, mode, replayed pill, short digest, and XSS-safe text.
  renderReviewConnectorCalls(slot, [
    {
      connector: 'github-read',
      tool: 'list_issues',
      mode: 'read',
      truth: 'CLAIMED',
      status: 'ok',
      statusBadge: 'replayed',
      durationMs: 24,
      replayed: true,
      responseDigest: 'sha256:' + 'a'.repeat(64),
    },
    {
      connector: '<img src=x onerror=alert(1)>',
      tool: 'bad_tool',
      mode: 'write',
      truth: 'CLAIMED',
      status: 'refused',
      statusBadge: 'refused',
      refusal: 'not allowlisted',
      durationMs: 2,
    },
  ], doc);
  assert.equal(slot.children.length, 1);
  const reviewText = slot.text();
  assert.match(reviewText, /Connector calls · 2/);
  assert.match(reviewText, /github-read:list_issues/);
  assert.match(reviewText, /CLAIMED/);
  assert.match(reviewText, /replayed/);
  assert.match(reviewText, /sha256:aaaaaaaaaaaa/);
  assert.match(reviewText, /not allowlisted/);
  assert.equal(innerHTMLTouched, false, 'must never touch innerHTML');
})();
`
