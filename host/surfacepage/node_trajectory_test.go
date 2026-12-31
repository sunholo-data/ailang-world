package surfacepage

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestNodeTrajectoryLoadsLazilyAndVerifiesLocalTranscript(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is required for the trajectory interaction test")
	}
	script, err := filepath.Abs(filepath.Join("app", "node-trajectory.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, node, "-e", nodeTrajectoryHarness, script).CombinedOutput()
	if err != nil {
		t.Fatalf("node trajectory: %v\n%s", err, out)
	}
}

const nodeTrajectoryHarness = `
const assert = require('node:assert/strict');
const {trajectoryPath, collapseCalls} = require(process.argv[1]);
const {mount, clear, refresh: refreshTrajectory} = globalThis.WorldNodeTrajectory;
// An older service may still send a rawTranscript receipt; the page ignores it.
const receipt = {filename:'verified.transcript.jsonl', sha256:'a'.repeat(64)};
const config = {id:'world:episode:verified', brane:'world:brane:open', run:{episode:'verified'}};
const endpoint = '/surface/trajectory.json?brane=world%3Abrane%3Aopen&at=world%3Aepisode%3Averified';
assert.equal(trajectoryPath(config.brane, config.id), endpoint);

class Node {
  constructor(tag) {
    this.tag = tag; this.ownerDocument = document; this.children = []; this.events = {}; this.textContent = ''; this.open = false; this.isConnected = true;
  }
  append(...children) { this.children.push(...children); }
  replaceChildren() { this.children = []; }
  setAttribute() {}
  addEventListener(name, fn) { this.events[name] = fn; }
  fire(name, data) { return this.events[name]?.(data); }
  querySelector(selector) { return this.matches?.[selector] ?? this.find(selector.split(' ').at(-1)); }
  find(tag) {
    for (const child of this.children) {
      if (child instanceof Node) {
        if (child.tag === tag) return child;
        const nested = child.find(tag);
        if (nested) return nested;
      }
    }
  }
  text() { return this.textContent + this.children.map(child => typeof child === 'string' ? child : child.text()).join(' '); }
}
const document = {createElement: tag => new Node(tag)};
function disclosure() {
  const front = new Node('article'), details = new Node('details'), body = new Node('div');
  front.matches = {'[data-trajectory-body]': body};
  details.matches = {'[data-trajectory-body]': body};
  return {front, details, body};
}

(async () => {
  const requests = [];
  const getJSON = (url, signal) => new Promise(resolve => requests.push({url, signal, resolve}));
  const first = disclosure();
  mount(first.front, config, getJSON, false);
  assert.equal(requests.length, 0, 'closed disclosure should not fetch');
  mount(first.front, config, getJSON, true);
  assert.equal(requests.length, 1);
  assert.equal(requests[0].url, endpoint);

  const refresh = disclosure();
  mount(refresh.front, config, getJSON, true);
  assert.equal(requests.length, 1, 'same selection refresh reuses inflight request');
  const result = {ok:true, body:{schema:'world/surface-trajectory/v1', episode:'verified',
    world:{available:true, calls:[{tool:'read_checkpoint', surface:'mcp', entry:7}], truncated:true},
    harness:{available:true, events:[{launch:1, kind:'turn-completed'}]}, rawTranscript:receipt}};
  requests[0].resolve(result);
  await new Promise(setImmediate);
  assert.match(refresh.body.text(), /World tool calls.*read_checkpoint.*entry 7/);
  assert.match(refresh.body.text(), /Only the first recorded entries/);
  assert.match(refresh.body.text(), /Harness events.*Turn completed/);
  // The local raw-transcript picker is gone: no file input, no raw panel, no session path.
  assert(!/View raw transcript|Choose transcript|transcript\.jsonl/.test(refresh.body.text()), 'no raw transcript panel');
  assert(!refresh.body.find('input') && !refresh.body.find('details'), 'no file input or raw disclosure');
  const localRefresh = disclosure();
  mount(localRefresh.front, config, getJSON, true);

  // Consecutive ranged reads of the same file collapse into one burst row.
  const collapsed = collapseCalls([
    {tool:'ailang-read', surface:'mcp', target:'host/app.css:1-100', status:'ok', entry:10, at:'2026-11-26T10:15:00Z'},
    {tool:'ailang-read', surface:'mcp', target:'host/app.css:101-200', status:'ok', entry:11, at:'2026-11-26T10:15:01Z'},
    {tool:'ailang-edit', surface:'mcp', target:'host/app.css', status:'refused', entry:12, at:'2026-11-26T10:15:02Z'},
  ]);
  assert.equal(collapsed.length, 2);
  assert.equal(collapsed[0].count, 2);
  assert.equal(collapsed[0].target, 'host/app.css');
  assert.equal(collapsed[1].status, 'refused');

  // Live refresh re-fetches after cooldown without clearing existing evidence.
  await new Promise(r => setTimeout(r, 820));
  refreshTrajectory();
  assert.equal(requests.length, 2, 'live refresh triggers background reload');
  requests[1].resolve({ok:true, body:{schema:'world/surface-trajectory/v1', episode:'verified',
    world:{available:true, total:8, calls:[
      {tool:'read_checkpoint', surface:'mcp', target:'docs/a.md', entry:1},
      {tool:'ailang-read', surface:'mcp', target:'docs/a.md', status:'ok', entry:2},
      {tool:'ailang-read', surface:'mcp', target:'docs/b.md', status:'ok', entry:3},
      {tool:'ailang-read', surface:'mcp', target:'docs/c.md', status:'ok', entry:4},
      {tool:'workspace-checkpoint-diff', surface:'mcp', target:'cp-001-a1b2c3', status:'ok', entry:5},
      {tool:'workspace-checkpoint', surface:'mcp', target:'cp-001-a1b2c3', status:'ok', entry:6},
      {tool:'ailang-edit', surface:'mcp', target:'docs/a.md', status:'ok', entry:7},
      {tool:'workspace-restore', surface:'mcp', target:'cp-001-a1b2c3', status:'ok', entry:8}
    ]},
    harness:{available:true, events:[{launch:1, kind:'turn-completed'}]}, rawTranscript:receipt}});
  await new Promise(setImmediate);
  const sigText = localRefresh.body.text();
  assert.match(sigText, /workspace-checkpoint.*cp-001-a1b2c3.*entry 6/, 'workspace-checkpoint stays visible in high-signal filter');
  assert.match(sigText, /ailang-edit.*docs\/a\.md.*entry 7/);
  assert.match(sigText, /workspace-restore.*cp-001-a1b2c3.*entry 8/, 'workspace-restore stays visible in high-signal filter');
  assert(!sigText.includes('read_checkpoint'), 'read_checkpoint remains filtered as low-signal read');
  assert(!sigText.includes('workspace-checkpoint-diff'), 'workspace-checkpoint-diff remains filtered as read-only');

  // Row 294 M3: proxied Net.Proxy calls render host, method/path, secret handle badge,
  // budget remaining, redaction indicator, and replay badge via DOM-only nodes (never file buttons).
  const egressView = disclosure();
  mount(egressView.front, {...config, id:'world:episode:egress1', run:{episode:'egress1'}}, getJSON, true);
  assert.equal(requests.length, 3);
  requests[2].resolve({ok:true, body:{schema:'world/surface-trajectory/v1', episode:'egress1',
    world:{available:true, total:7, calls:[
      {tool:'ailang-read', surface:'mcp', target:'a.go', status:'ok', entry:1},
      {tool:'ailang-read', surface:'mcp', target:'b.go', status:'ok', entry:2},
      {tool:'ailang-read', surface:'mcp', target:'c.go', status:'ok', entry:3},
      {tool:'ailang-read', surface:'mcp', target:'d.go', status:'ok', entry:4},
      {tool:'ailang-read', surface:'mcp', target:'e.go', status:'ok', entry:5},
      {tool:'ailang-read', surface:'mcp', target:'f.go', status:'ok', entry:6},
      {tool:'egress-fetch', surface:'mcp', target:'GET api.github.com/repos/sunholo-data/ailang-world', status:'ok', entry:7, at:'2026-12-30T10:00:00Z',
        egress:{handle:'github-ro', host:'api.github.com', method:'GET', path:'/repos/sunholo-data/ailang-world', statusCode:200, budgetRemaining:4, redactionCount:2, redactionBadge:'redacted', replayed:true}}
    ]},
    egress:{available:true, calls:[
      {at:'2026-12-30T10:01:00Z', handle:'bq-ro', host:'bigquery.googleapis.com', method:'POST', path:'/bigquery/v2/queries', statusCode:200, budgetRemaining:9, redactionCount:0, redactionBadge:'clean', replayed:false}
    ]},
    harness:{available:false, events:[]}}});
  await new Promise(setImmediate);
  const egText = egressView.body.text();
  assert.match(egText, /egress-fetch.*GET api\.github\.com\/repos\/sunholo-data\/ailang-world.*secret: github-ro.*HTTP 200.*4 left.*redacted ×2.*replayed.*entry 7/, 'brokered egress call shows handle, budget, redaction, and replay');
  assert.match(egText, /Egress proxy calls · 1.*Net\.Proxy.*POST bigquery\.googleapis\.com\/bigquery\/v2\/queries.*secret: bq-ro.*HTTP 200.*9 left/, 'standalone egress section renders cleanly');
  assert(!egText.includes('redacted ×0'), 'clean egress calls must not display a redaction badge');

  // Identical consecutive egress calls must not be collapsed into one burst row.
  const unmerged = collapseCalls([
    {tool:'egress-fetch', surface:'mcp', target:'GET api.github.com/repos/a', status:'ok', entry:1, egress:{handle:'gh', host:'api.github.com', method:'GET', path:'/repos/a', budgetRemaining:4}},
    {tool:'egress-fetch', surface:'mcp', target:'GET api.github.com/repos/a', status:'ok', entry:2, egress:{handle:'gh', host:'api.github.com', method:'GET', path:'/repos/a', budgetRemaining:3}}
  ]);
  assert.equal(unmerged.length, 2, 'egress calls remain unmerged so per-call budget and redaction stay visible');

  const second = disclosure();
  mount(second.front, {...config, id:'world:episode:next', run:{episode:'next'}}, getJSON, true);
  assert.equal(requests.length, 4);
  clear();
  assert(requests[3].signal.aborted, 'leaving a selection should cancel its request');
  requests[3].resolve(result);
  await new Promise(setImmediate);
  assert(!second.body.text().includes('read_checkpoint'), 'stale evidence must not render');
})().catch(error => { console.error(error); process.exitCode = 1; });
`
