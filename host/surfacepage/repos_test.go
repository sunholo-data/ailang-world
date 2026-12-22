package surfacepage

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReposPageStaleAllowanceRendering(t *testing.T) {
	script := string(ReposScript)
	for _, want := range []string{
		"al.stale",
		"al.stale_reason",
		"STALE",
		"Revoke stale allowance",
		"Revoke & Re-grant (Passkey)",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("ReposScript missing %q", want)
		}
	}
	page := string(ReposPage)
	if !strings.Contains(page, ".stale-warn") || !strings.Contains(page, "button.btn-warn") {
		t.Errorf("ReposPage missing stale warning styles")
	}

	node, err := exec.LookPath("node")
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	jsPath, err := filepath.Abs(filepath.Join("repos", "repos.js"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(ctx, node, "--check", jsPath).CombinedOutput(); err != nil {
		t.Fatalf("node --check repos.js failed: %v\n%s", err, out)
	}
}

func TestReposPageWarmLightTheme(t *testing.T) {
	page := string(ReposPage)
	for _, want := range []string{
		"--bg: #f6f4ef",
		"--panel: #ffffff",
		"--accent: #2f6b5a",
		"--terracotta: #c84b31",
		"Back to Surface",
		`class="brand"`,
		`class="logo-tile"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("ReposPage missing warm light theme token %q", want)
		}
	}
	for _, forbid := range []string{
		"#0d1117",
		"#161b22",
	} {
		if strings.Contains(page, forbid) {
			t.Errorf("ReposPage still contains legacy dark-mode color %q", forbid)
		}
	}
}

func TestReposPageDOMBuilderAndRenderNode(t *testing.T) {
	runReposDOM(t, "")
}

func runReposDOM(t *testing.T, extra string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	node, err := exec.LookPath("node")
	if err != nil {
		if extra != "" {
			t.Fatal("node required for profile findings")
		}
		t.Skip("node unavailable locally")
	}
	jsPath, err := filepath.Abs(filepath.Join("repos", "repos.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
const fs = require('node:fs');

const src = fs.readFileSync(process.argv[1], 'utf8');
assert.equal(/\binnerHTML\b/.test(src), false, 'repos.js must never use innerHTML');

class FakeNode {
  constructor(nodeType) {
    this.nodeType = nodeType;
    this.childNodes = [];
  }
  toString() {
    return this.nodeType === 1 ? '[object HTMLDivElement]' : '[object Text]';
  }
}

class FakeTextNode extends FakeNode {
  constructor(text) {
    super(3);
    this.data = String(text);
  }
  get textContent() { return this.data; }
}

class FakeElement extends FakeNode {
  constructor(tagName) {
    super(1);
    this.tagName = String(tagName).toUpperCase();
    this.className = '';
    this.style = {};
    this.href = '';
    this.type = '';
    this._listeners = {};
  }
  appendChild(child) {
    this.childNodes.push(child);
    return child;
  }
  addEventListener(ev, fn) {
    this._listeners[ev] = fn;
  }
  get textContent() {
    return this.childNodes.map((c) => c.textContent).join('');
  }
  set textContent(v) {
    const s = v === undefined || v === null ? '' : String(v);
    this.childNodes = s === '' ? [] : [new FakeTextNode(s)];
  }
}

const byId = new Map();
for (const id of ['resources', 'directory', 'schedules', 'presets', 'profiles', 'status', 'refresh']) {
  byId.set(id, new FakeElement(id === 'refresh' ? 'button' : 'div'));
}

globalThis.Node = FakeNode;
globalThis.document = {
  getElementById(id) { return byId.get(id) || null; },
  createElement(tag) { return new FakeElement(tag); },
  createTextNode(text) { return new FakeTextNode(text); },
};

require(process.argv[1]);
const api = globalThis.WorldReposPage;
assert.ok(api && typeof api.el === 'function', 'WorldReposPage.el must be exposed');

// 1. Single DOM node passed as 3rd argument must be appended, never stringified.
const child = api.el('div', 'inner', 'Hello World');
const wrapped = api.el('div', 'card', child);
assert.equal(wrapped.childNodes.length, 1);
assert.equal(wrapped.childNodes[0], child);
assert.equal(wrapped.textContent, 'Hello World');
assert.equal(wrapped.textContent.includes('[object HTMLDivElement]'), false);

// 2. Array of DOM nodes and strings must all be appended cleanly.
const listCard = api.el('div', 'card', [
  api.el('span', 'title', 'Storage'),
  ' · ',
  api.el('span', 'pill ok', 'healthy'),
]);
assert.equal(listCard.childNodes.length, 3);
assert.equal(listCard.textContent, 'Storage · healthy');
assert.equal(listCard.textContent.includes('[object '), false);

// 3. Object-style 2nd arg must also not stringify to [object Object] or [object HTMLDivElement].
const legacyCard = api.el('div', { className: 'card' }, [
  api.el('div', { className: 'meta', text: 'Telemetry ok' }),
]);
assert.equal(legacyCard.className, 'card');
assert.equal(legacyCard.textContent, 'Telemetry ok');
assert.equal(legacyCard.className.includes('[object '), false);
assert.equal(legacyCard.textContent.includes('[object '), false);

// 4. Full renderResources smoke test.
api.renderResources({
  total_bytes: 536870912,
  truncated: false,
  warnings: ['worktrees approaching threshold'],
  buckets: [
    { label: 'episodes', bytes: 268435456, entry_count: 12 },
    { label: 'cache', bytes: 1048576, entry_count: 3 },
  ],
  daemon: {
    heap_alloc_bytes: 33554432,
    sys_bytes: 67108864,
    goroutines: 42,
    uptime_s: 3600,
  },
  top_worktrees: [
    { name: 'ep-demo-1', bytes: 134217728 },
  ],
  recent_ui_errors: [],
});
const resEl = byId.get('resources');
const resText = resEl.textContent;
assert.equal(resText.includes('[object '), false, 'renderResources must never stringify DOM nodes: ' + resText);
assert.ok(resText.includes('World Storage'), 'missing World Storage heading');
assert.ok(resText.includes('Daemon Runtime'), 'missing Daemon Runtime heading');
assert.ok(resText.includes('Largest Episode Worktrees'), 'missing worktrees heading');
assert.ok(resText.includes('ep-demo-1'), 'missing worktree name');
assert.ok(resText.includes('42 goroutines'), 'missing goroutines');
assert.ok(resText.includes('Recent UI & Surface Errors'), 'missing errors card');

// Verify no descendant className became [object Object].
function walk(node) {
  if (node.className) {
    assert.equal(node.className.includes('[object '), false, 'bad className: ' + node.className);
  }
  for (const c of node.childNodes || []) walk(c);
}
walk(resEl);

// 5. renderDirectory with 0 published apps mentions built-in workbenches on /surface#apps.
api.renderDirectory({ apps: [], connectors: [], packages: [] });
const dirText = byId.get('directory').textContent;
assert.equal(dirText.includes('[object '), false);
assert.ok(dirText.includes('Assistant'), 'expected built-in Assistant note');
assert.ok(dirText.includes('Docparse'), 'expected built-in Docparse note');
assert.ok(dirText.includes('AgentQ'), 'expected built-in AgentQ note');
assert.ok(dirText.includes('/surface#apps'), 'expected /surface#apps link text');
`
	cmd := exec.CommandContext(ctx, node, "-e", harness+extra, jsPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("node DOM harness failed: %v\n%s", err, out)
	}
}

func TestReposPageProfileFindings(t *testing.T) {
	runReposDOM(t, `
const literal = '<img src=x onerror=alert(1)> & "';
const finding = {code:'long-grant-missing',commands:['go-test','go-vet'],presets:[literal,'world'],path:''};
const pathFinding = {code:'toolchain-outside-read-roots',commands:['go-test'],presets:['world'],path:'~/private-tool'};
api.renderProfiles([
  {project:'review',state:'active',probe_status:'loaded',check:'review',check_loaded:true,findings:[finding,pathFinding]},
  {project:'ok',state:'active',probe_status:'loaded',check:'ok',check_loaded:true,findings:[]},
  {project:'edited',state:'active',probe_status:'loaded',check:'review',check_loaded:false,findings:[]},
  {project:'proposed',state:'proposed',probe_status:'unloaded'},
  {project:'error',state:'active',probe_status:'unloaded',error:'invalid argv',check:'not-checked',check_loaded:false,findings:[]},
  {project:'excluded',state:'active',probe_status:'excluded',exclude_reason:'fixture refusal',check:'not-checked',check_loaded:false,findings:[]},
  {project:'timeout',state:'active',probe_status:'loaded',check:'not-checked',check_loaded:false,findings:[]}
]);
const cards = byId.get('profiles').childNodes;
assert.equal(cards.length,7);
const pills = cards.map(c=>c.childNodes[0].childNodes[1].childNodes);
assert.deepEqual(pills.map(p=>p.length),[3,3,3,2,3,3,3]);
assert.equal(pills[0][2].className,'pill err');
assert.equal(pills[1][2].className,'pill ok');
const notice = ' · checked file on disk is not the loaded profile';
assert.deepEqual(pills.map(p=>p[2]?.textContent),['review','ok','review'+notice,undefined,'not-checked','not-checked','not-checked']);
const lines=cards[0].childNodes.filter(c=>c.className==='meta');
assert.equal(lines.length,3);
assert.equal(lines[1].textContent,'long-grant-missing · commands: go-test, go-vet · presets: '+literal+', world');
assert.equal(lines[2].textContent,'toolchain-outside-read-roots · commands: go-test · presets: world · ~/private-tool');
function tags(n) { return [n.tagName,...(n.childNodes||[]).flatMap(tags)]; }
assert.equal(tags(cards[0]).includes('IMG'),false);
assert.ok(cards[4].textContent.includes('invalid argv'));
assert.ok(cards[5].textContent.includes('Excluded: fixture refusal'));
`)
}
