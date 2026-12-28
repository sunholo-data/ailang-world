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
    this.value = '';
    this.hidden = false;
    this.attrs = {};
    this._listeners = {};
    this.scrolledIntoView = false;
  }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  getAttribute(k) { return this.attrs[k]; }
  scrollIntoView() { this.scrolledIntoView = true; }
  appendChild(child) {
    this.childNodes.push(child);
    return child;
  }
  addEventListener(ev, fn) {
    this._listeners[ev] = fn;
  }
  trigger(ev) {
    if (this._listeners[ev]) this._listeners[ev]({ target: this });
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
for (const id of ['repo-filter', 'repo-shortcuts', 'repo-views', 'presets-view', 'profiles-view', 'resources', 'directory', 'schedules', 'presets', 'profiles', 'status', 'refresh', 'preset-filter', 'preset-sort', 'preset-focus-banner', 'passkey-origin-banner']) {
  const tag = id === 'refresh' ? 'button' : id === 'preset-filter' ? 'input' : id === 'preset-sort' ? 'select' : 'div';
  byId.set(id, new FakeElement(tag));
}
byId.get('repo-views').children = ['presets-view', 'profiles-view'].map((id) => {
  const button = new FakeElement('button');
  button.setAttribute('aria-controls', id);
  return button;
});
byId.get('preset-sort').value = 'priority';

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
// Profiles are sorted alphabetically A-Z by project name.
const names = cards.map(c=>c.childNodes[0].childNodes[0].textContent);
assert.deepEqual(names,['edited','error','excluded','ok','proposed','review','timeout']);
const cardByName = new Map(cards.map((c,i)=>[names[i],c]));
const pillsOf = (name) => cardByName.get(name).childNodes[0].childNodes[1].childNodes;
assert.equal(pillsOf('review').length,3);
assert.equal(pillsOf('review')[2].className,'pill err');
assert.equal(pillsOf('review')[2].textContent,'review');
assert.equal(pillsOf('ok')[2].className,'pill ok');
assert.equal(pillsOf('ok')[2].textContent,'ok');
const notice = ' · checked file on disk is not the loaded profile';
assert.equal(pillsOf('edited')[2].textContent,'review'+notice);
assert.equal(pillsOf('proposed').length,2);
assert.equal(pillsOf('error')[2].textContent,'not-checked');
assert.equal(pillsOf('excluded')[2].textContent,'not-checked');
assert.equal(pillsOf('timeout')[2].textContent,'not-checked');
const reviewCard = cardByName.get('review');
const lines=reviewCard.childNodes.filter(c=>c.className==='meta');
assert.equal(lines.length,3);
assert.equal(lines[1].textContent,'long-grant-missing · commands: go-test, go-vet · presets: '+literal+', world');
assert.equal(lines[2].textContent,'toolchain-outside-read-roots · commands: go-test · presets: world · ~/private-tool');
function tags(n) { return [n.tagName,...(n.childNodes||[]).flatMap(tags)]; }
assert.equal(tags(reviewCard).includes('IMG'),false);
assert.ok(cardByName.get('error').textContent.includes('invalid argv'));
assert.ok(cardByName.get('excluded').textContent.includes('Excluded: fixture refusal'));
`)
}

func TestReposPageRevealsFocusedRepository(t *testing.T) {
	runReposDOM(t, `
const presets = [{ name: 'first', repo: 'org/a' }, { name: 'target', repo: 'org/b' }];
api.renderPresets(presets, new Map(), new Map(), null, { focusedPreset: 'target' });
const [first, target] = byId.get('presets').childNodes;
assert.equal(first.open, false);
assert.equal(target.open, true);
assert.equal(target.childNodes[1].childNodes[0].scrolledIntoView, true);
`)
}

func TestReposPageSortFilterAndPresetDeepLink(t *testing.T) {
	page := string(ReposPage)
	for _, want := range []string{
		`id="preset-filter"`,
		`id="repo-filter"`,
		`id="repo-shortcuts"`,
		`id="presets-view">`,
		`id="profiles-view" hidden`,
		`value="priority" selected`,
		`id="preset-sort"`,
		`value="alpha"`,
		`value="status"`,
		`value="repo"`,
		`id="preset-focus-banner"`,
		`.card.is-highlighted`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("ReposPage missing %q", want)
		}
	}
	if !strings.Contains(string(AppShell), `<a href="/surface/repos" id="repos-angle">Repos</a>`) {
		t.Errorf("AppShell missing top-nav Repos link")
	}

	runReposDOM(t, `
const presets = [
  { name: 'zeta-docs', repo: 'sunholo-data/zeta', agent: 'claude', profile: 'docs', grants_count: 1 },
  { name: 'alpha-core', repo: 'sunholo-data/world', agent: 'codex', profile: 'go-core', grants_count: 2 },
  { name: 'mid-ui', repo: 'sunholo-data/alpha-ui', agent: 'agy', profile: 'web', grants_count: 3 },
];
const profiles = new Map([
  ['docs', { project: 'docs', state: 'active', probe_status: 'loaded' }],
  ['go-core', { project: 'go-core', state: 'active', probe_status: 'loaded' }],
  ['web', { project: 'web', state: 'active', probe_status: 'loaded' }],
]);
const allowances = new Map([
  ['zeta-docs', { allowance_id: 'al-stale', preset_name: 'zeta-docs', stale: true, stale_reason: 'digest changed', expires_at: 2000000000, draws_today: 0, max_per_day: 10, approved_by: 'mark' }],
  ['mid-ui', { allowance_id: 'al-ok', preset_name: 'mid-ui', stale: false, expires_at: 2000000000, draws_today: 1, max_per_day: 10, approved_by: 'mark' }],
]);

const rows = () => byId.get('presets').childNodes;
const cardNames = () => rows().flatMap(c => c.tagName === 'DETAILS' ? c.childNodes[1].childNodes : [c])
  .map(c => c.getAttribute('data-preset'));

// Stale repositories lead, then active, then ungranted. Keep siblings together.
const sibling = { ...presets[0], name: 'another-preset' };
api.renderPresets([sibling, ...presets], profiles, allowances, null);
assert.deepEqual(cardNames(), ['zeta-docs', 'another-preset', 'mid-ui', 'alpha-core']);
assert.deepEqual(rows().map(r => r.open), [true, false, false]);
assert.equal(rows()[0].childNodes[0].tagName, 'SUMMARY');
assert.ok(rows()[0].childNodes[0].textContent.includes('2 presets'));
assert.ok(rows()[0].childNodes[0].textContent.includes('1 stale'));
assert.ok(rows()[1].childNodes[0].textContent.includes('Active allowance'));
assert.ok(rows()[2].childNodes[0].textContent.includes('No allowance'));
api.renderPresets([{ ...presets[1], error: 'invalid' }, presets[2]], profiles, allowances, null);
assert.equal(rows()[1].open, true);
assert.ok(rows()[1].childNodes[0].textContent.includes('Preset error'));
api.renderPresets(presets, profiles, allowances, null, { filter: 'sunholo-data' });
assert.ok(rows().every(r => r.open));
api.renderPresets([sibling, ...presets], profiles, allowances, null);
rows()[1].open = true;
rows()[1].trigger('toggle');
api.renderPresets([sibling, ...presets], profiles, allowances, null);
assert.deepEqual(rows().map(r => r.open), [true, true, false]);
const picker = byId.get('repo-filter');
assert.deepEqual(picker.childNodes.map(o => o.value), ['', 'sunholo-data/zeta', 'sunholo-data/alpha-ui', 'sunholo-data/world']);
assert.equal(picker.childNodes[1].textContent, 'sunholo-data/zeta (2) · 1 stale');
assert.equal(picker.childNodes[2].textContent, 'sunholo-data/alpha-ui (1) · active');
const shortcuts = byId.get('repo-shortcuts');
assert.equal(shortcuts.hidden, false);
assert.deepEqual(shortcuts.childNodes.map(b => b.textContent), picker.childNodes.map(o => o.textContent));
shortcuts.childNodes[1].trigger('click');
assert.equal(picker.value, 'sunholo-data/zeta');
assert.deepEqual(cardNames(), ['zeta-docs', 'another-preset']);
shortcuts.childNodes[0].trigger('click');
assert.equal(cardNames().length, 4);
api.renderPresets([presets[0]], profiles, allowances, null);
assert.equal(shortcuts.hidden, true);
api.renderPresets(presets, profiles, allowances, null);
picker.value = 'sunholo-data/world';
picker.trigger('change');
assert.deepEqual(cardNames(), ['alpha-core']);
assert.deepEqual(shortcuts.childNodes.map(b => b.getAttribute('aria-pressed')), ['false', 'false', 'false', 'true']);
const [reposButton, profilesButton] = byId.get('repo-views').children;
profilesButton.trigger('click');
assert.equal(byId.get('presets-view').hidden, true);
assert.equal(byId.get('profiles-view').hidden, false);
reposButton.trigger('click');
assert.equal(reposButton.getAttribute('aria-pressed'), 'true');
assert.equal(byId.get('presets-view').hidden, false);
api.renderPresets(presets.slice(), profiles, allowances, null);
assert.deepEqual(cardNames(), ['alpha-core']);
picker.value = '';
picker.trigger('change');

// 1. Alphabetical A-Z.
byId.get('preset-sort').value = 'alpha';
api.renderPresets(presets, profiles, allowances, null);
assert.deepEqual(cardNames(), ['alpha-core', 'mid-ui', 'zeta-docs']);

// 2. Sort by Stale & Active first.
byId.get('preset-sort').value = 'status';
byId.get('preset-sort').trigger('change');
assert.deepEqual(cardNames(), ['zeta-docs', 'mid-ui', 'alpha-core']);

// 3. Sort by repo.
byId.get('preset-sort').value = 'repo';
byId.get('preset-sort').trigger('change');
assert.deepEqual(cardNames(), ['mid-ui', 'alpha-core', 'zeta-docs']);

// 4. Instant filter by name, repo, agent, profile.
byId.get('preset-sort').value = 'alpha';
byId.get('preset-filter').value = 'codex';
byId.get('preset-filter').trigger('input');
assert.deepEqual(cardNames(), ['alpha-core']);

byId.get('preset-filter').value = 'alpha-ui';
byId.get('preset-filter').trigger('input');
assert.deepEqual(cardNames(), ['mid-ui']);

byId.get('preset-filter').value = 'docs';
byId.get('preset-filter').trigger('input');
assert.deepEqual(cardNames(), ['zeta-docs']);

byId.get('preset-filter').value = 'no-such-preset';
byId.get('preset-filter').trigger('input');
assert.equal(byId.get('presets').childNodes.length, 1);
assert.ok(byId.get('presets').textContent.includes('No presets match "no-such-preset"'));

// 5. ?preset=<name> highlighting, scrollIntoView, and focus banner with Clear button.
byId.get('preset-filter').value = '';
api.renderPresets(presets, profiles, allowances, null, { focusedPreset: 'mid-ui' });
const highlighted = byId.get('presets').childNodes.filter((c) => c.className.includes('is-highlighted'));
assert.equal(highlighted.length, 1);
assert.equal(highlighted[0].getAttribute('data-preset'), 'mid-ui');
assert.equal(highlighted[0].scrolledIntoView, true);
const banner = byId.get('preset-focus-banner');
assert.equal(banner.hidden, false);
assert.ok(banner.textContent.includes('Showing preset: mid-ui'));
const clearBtn = banner.childNodes.find((n) => n.tagName === 'BUTTON');
assert.ok(clearBtn, 'focus banner must include Clear button');
clearBtn.trigger('click');
assert.equal(banner.hidden, true);
assert.equal(byId.get('presets').childNodes.filter((c) => c.className.includes('is-highlighted')).length, 0);
`)
}

func TestReposPagePasskeyOriginBanner(t *testing.T) {
	if !strings.Contains(string(ReposPage), `id="passkey-origin-banner"`) {
		t.Error("ReposPage missing the passkey origin banner")
	}
	runReposDOM(t, `
const originBanner = byId.get('passkey-origin-banner');
for (const hostname of ['127.0.0.1', '[::1]']) {
  api.renderPasskeyOriginBanner({ hostname, port: '7644', pathname: '/surface/repos', search: '?preset=sol', hash: '' });
  assert.equal(originBanner.hidden, false);
  const link = originBanner.childNodes.find((n) => n.tagName === 'A');
  assert.equal(link.href, 'http://localhost:7644/surface/repos?preset=sol');
}
for (const hostname of ['localhost', 'studio.example.ts.net']) {
  api.renderPasskeyOriginBanner({ hostname, port: '7644', pathname: '/surface/repos', search: '', hash: '' });
  assert.equal(originBanner.hidden, true);
  assert.equal(originBanner.childNodes.length, 0);
}
`)
}

// The first credentials.get() runs after the prepare request, so a browser may refuse it for want
// of a fresh gesture. The inline button must call it again inside its own click, on the same challenge.
func TestReposPagePasskeyConfirmFallback(t *testing.T) {
	runReposDOM(t, `
globalThis.location = { hostname: 'localhost', search: '' };
const posts = [];
const reply = (body) => ({ ok: true, json: async () => body });
globalThis.fetch = async (url, opts) => {
  if (!opts || opts.method !== 'POST') throw new Error('offline');
  const body = JSON.parse(opts.body);
  posts.push(body);
  return body.action === 'prepare'
    ? reply({ digest: 'ab'.repeat(32), challenge: 'cd'.repeat(32), expires_at: 2000000000 })
    : reply({ allowance_id: 'al-1', approved_by: 'mark' });
};
const gets = [];
let refuse = true;
Object.defineProperty(globalThis, 'navigator', { configurable: true, value: { credentials: { get: (o) => {
  gets.push(o.publicKey);
  if (refuse) return Promise.reject(Object.assign(new Error('no gesture'), { name: 'NotAllowedError' }));
  const b = new Uint8Array([1]).buffer;
  return Promise.resolve({ id: 'x', rawId: b, type: 'public-key', response: { clientDataJSON: b, authenticatorData: b, signature: b, userHandle: null } });
} } } });
const buttons = (n, out = []) => { if (n.tagName === 'BUTTON') out.push(n); for (const c of n.childNodes || []) buttons(c, out); return out; };
const settle = () => new Promise((resolve) => setTimeout(resolve, 100));
api.renderPresets([{ name: 'sol', repo: 'o/r', agent: 'codex', profile: 'p', grants_count: 1 }],
  new Map([['p', { project: 'p', state: 'active', probe_status: 'loaded' }]]), new Map(), { rp_id: 'localhost', allow: ['AQ'] });
const card = byId.get('presets');
const grant = buttons(card).find((b) => /grant/i.test(b.textContent));
assert.ok(grant, 'a Grant button renders');
(async () => {
  grant.trigger('click');
  await settle();
  assert.equal(gets.length, 1);
  assert.equal(grant.hidden, true);
  const confirm = buttons(card).find((b) => b.textContent === 'Confirm with Touch ID');
  assert.ok(confirm, 'NotAllowedError offers the inline confirm');

  confirm.trigger('click');
  assert.equal(gets.length, 2, 'credentials.get() runs synchronously in the click');
  await settle();
  assert.equal(confirm.disabled, false, 'a second refusal can be retried');

  refuse = false;
  confirm.trigger('click');
  assert.equal(gets.length, 3);
  await settle();
  assert.deepEqual(gets[2].challenge, gets[0].challenge, 'the prepared challenge is reused');
  assert.deepEqual(posts.map((p) => p.action), ['prepare', 'grant']);
  assert.equal(posts[1].challenge, 'cd'.repeat(32));
})().catch((e) => { console.error(e); process.exit(1); });
`)
}

func TestReposPageEmbedsAssistantDrawerAssets(t *testing.T) {
	page := string(ReposPage)
	for _, want := range []string{
		".asw-drawer-fab",
		".asw-drawer",
		".asw-spotlight-target",
		".asw-spotlight-tip",
		"--card: var(--panel)",
		"--app: var(--accent)",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("ReposPage missing embedded Assistant drawer style %q", want)
		}
	}
	if strings.Contains(page, "/* ASSISTANT_WORKBENCH_CSS */") {
		t.Errorf("ReposPage still contains unexpanded ASSISTANT_WORKBENCH_CSS placeholder")
	}

	script := string(ReposScript)
	for _, want := range []string{
		"WorldReposPage",
		"WorldAssistantWorkbench",
		"world.assistant.messages.v1",
		"world.spotlight.v1",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("ReposScript missing %q", want)
		}
	}
}
