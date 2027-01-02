package surfacepage

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestOSAppLauncherAssetsEmbedded(t *testing.T) {
	for _, token := range []string{
		`.os-launcher`,
		`.os-apps-grid`,
		`.os-app-tile`,
		`.os-app-tooltip`,
		`.os-active-bar`,
		`.os-back-btn`,
		`.os-recent-runs`,
		`.os-recent-row`,
		`#apps-space:not(.is-assistant-dedicated) > #assistant-workbench`,
		`#apps-space:not([data-active-app="files"]) > #files-workbench`,
		`#apps-space:not([data-active-app="docparse"]) > #docparse-workbench`,
		`#apps-space:not([data-active-app="agentq"]) > #agentq-workbench`,
		`#apps-space.is-app-active > #apps-catalog-slot`,
		`body.is-app-fullscreen .hdr`,
		`.os-fullscreen-btn`,
		`.os-launcher-search`,
	} {
		if !bytes.Contains(AppShell, []byte(token)) {
			t.Fatalf("AppShell missing OS App Launcher CSS rule %q", token)
		}
	}

	for _, token := range []string{
		`BUILTIN_OS_APPS`,
		`osLauncherModel`,
		`renderAppsLauncherDOM`,
		`openBuiltinApp`,
		`closeBuiltinApp`,
		`loadRecentAppRuns`,
		`/surface/app-runs.json?limit=6`,
		`data-launcher-app`,
		`data-apps-back`,
		`data-apps-fullscreen`,
		`setAppFullScreen`,
		`WorldOpenInFilesStudio`,
		`data-recent-run-id`,
	} {
		if !bytes.Contains(AppScript, []byte(token)) {
			t.Fatalf("AppScript missing OS App Launcher symbol %q", token)
		}
	}
}

func TestRecentRunLabelAndDownloadStyles(t *testing.T) {
	checkRule := func(selector string, declarations ...string) {
		t.Helper()
		_, rest, found := bytes.Cut(AppShell, []byte(selector+" {"))
		rule, _, closed := bytes.Cut(rest, []byte("}"))
		if !found || !closed {
			t.Fatalf("missing launcher rule %s", selector)
		}
		for _, declaration := range declarations {
			if !bytes.Contains(rule, []byte(declaration)) {
				t.Errorf("%s missing %q", selector, declaration)
			}
		}
	}
	checkRule(".os-recent-app", "max-width: 35%", "overflow-wrap: anywhere")
	checkRule(".os-recent-download:hover,\n.os-recent-download:focus-visible", "background: var(--app,", "color: var(--appChip)")
}

func TestOSAppLauncherPureAndSecurityNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable locally")
	}
	appPath, err := filepath.Abs(filepath.Join("app", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
const fs = require('node:fs');

const appSrc = fs.readFileSync(process.argv[1], 'utf8');

// 1. Static security checks: zero innerHTML/outerHTML/insertAdjacentHTML in new launcher/bar/renderAppsSpace functions.
for (const fnName of ['renderAppsLauncherDOM', 'ensureActiveAppBar', 'renderAppsSpace']) {
  const re = new RegExp('function ' + fnName + '\\([^)]*\\)\\s*\\{[\\s\\S]*?\\n  \\}');
  const m = appSrc.match(re);
  assert.ok(m, fnName + ' must exist in app.js');
  const body = m[0];
  assert.equal(/\.innerHTML\s*=|\.outerHTML\s*=|insertAdjacentHTML/.test(body), false, fnName + ' must be 100% DOM-only (no innerHTML)');
  assert.equal(/\bon[a-z]+\s*=/i.test(body), false, fnName + ' must not use inline event handlers');
}

// 2. Tailscale Cookie Rule: loadRecentAppRuns fetch must include credentials: 'omit' and cache: 'no-store'.
const recentFetchMatch = appSrc.match(/async function loadRecentAppRuns[\s\S]*?\n  \}/);
assert.ok(recentFetchMatch, 'loadRecentAppRuns must exist');
assert.ok(/\/surface\/app-runs\.json\?limit=6/.test(recentFetchMatch[0]), 'must fetch /surface/app-runs.json?limit=6');
assert.ok(/credentials\s*:\s*'omit'/.test(recentFetchMatch[0]), 'loadRecentAppRuns must pass credentials: omit');
assert.ok(/cache\s*:\s*'no-store'/.test(recentFetchMatch[0]), 'loadRecentAppRuns must pass cache: no-store');

// 3. Load pure exports.
const app = require(process.argv[1]);
const L = app.osLauncher;
assert.ok(L, 'osLauncher must be exported');

// Built-in OS apps
assert.deepEqual(L.BUILTIN_OS_APPS.map(a => a.slug), ['assistant', 'files', 'docparse', 'agentq', 'analytics', 'bigquery', 'blender', 'sentry', 'browser', 'email', 'gcs', 'docs', 'github']);
assert.equal(L.builtinAppBySlug('assistant').badge, 'OS Copilot');
assert.equal(L.builtinAppBySlug('assistant').icon, 'λ');
assert.equal(L.builtinAppBySlug('files').badge, 'Studio');
assert.equal(L.builtinAppBySlug('files').defaultFullScreen, true);
assert.equal(L.builtinAppBySlug('docparse').badge, 'Workbench');
assert.equal(L.builtinAppBySlug('agentq').badge, 'Workbench');
assert.equal(L.builtinAppBySlug('unknown'), null);

// Hash parsing including direct aliases
assert.equal(L.parseDirectAppHash('#apps/files'), 'files');
assert.equal(L.parseDirectAppHash('#files'), 'files');
assert.equal(L.parseDirectAppHash('#apps/docparse'), 'docparse');
assert.equal(L.parseDirectAppHash('#apps/agentq'), 'agentq');
assert.equal(L.parseDirectAppHash('#docparse'), 'docparse');
assert.equal(L.parseDirectAppHash('#agentq'), 'agentq');
assert.equal(L.parseDirectAppHash('#analytics'), 'analytics');
assert.equal(L.parseDirectAppHash('#apps/analytics'), 'analytics');
assert.equal(L.parseDirectAppHash('#blender'), 'blender');
assert.equal(L.parseDirectAppHash('#apps/blender'), 'blender');
assert.equal(L.parseDirectAppHash('#email'), 'email');
assert.equal(L.parseDirectAppHash('#gcs'), 'gcs');
assert.equal(L.parseDirectAppHash('#docs'), 'docs');
assert.equal(L.parseDirectAppHash('#github'), 'github');
assert.equal(L.parseDirectAppHash('#apps/custom-app'), 'custom-app');
assert.equal(L.parseDirectAppHash('#apps'), '');
assert.equal(L.parseDirectAppHash('#assistant'), '');
assert.equal(L.parseDirectAppHash('#heads'), '');

// Safe blob URL validation
assert.equal(
  L.safeSurfaceBlobURL('/surface/app-runs/blob?app=docparse&run=run-1-abcdef&file=out.md'),
  '/surface/app-runs/blob?app=docparse&run=run-1-abcdef&file=out.md&download=1'
);
assert.equal(L.safeSurfaceBlobURL('javascript:alert(1)'), '');
assert.equal(L.safeSurfaceBlobURL('https://evil.example/a.pdf'), '');
assert.equal(L.safeSurfaceBlobURL('/other/path'), '');

// Model building with installed apps + recent runs
const catalog = [
  { name: 'docparse', title: 'Duplicate builtin', state: 'published', version: 1, runs: [] },
  { name: 'repo-health', title: 'Repo Health Audit', summary: 'Audit repos', state: 'published', launchable: true, version: 2, agent: 'agy', runs: [{ id: 'r1', live: true, rel: '2m ago' }] },
  { name: 'local-tool', title: 'Local Tool', summary: 'Local helper', state: 'local', launchable: false, version: 1, runs: [] },
];
const recentRuns = [
  {
    id: 'run-1-aaaaaa',
    app: 'docparse',
    action: 'convert',
    target_format: '.docx',
    status: 'ok',
    created_at: '2026-12-22T14:05:00Z',
    inputs: [{ name: 'spec.pdf' }],
    outputs: [{ name: 'spec.docx', download_url: '/surface/app-runs/blob?app=docparse&run=run-1-aaaaaa&file=spec.docx' }],
  },
  {
    id: 'run-2-bbbbbb',
    app: 'agentq',
    action: 'weekly',
    status: 'error',
    created_at: '2026-12-22T13:00:00Z',
    inputs: [{ name: 'weekly' }],
    outputs: [{ name: 'bad.csv', download_url: 'javascript:alert(1)' }],
  },
];

const model = L.osLauncherModel(catalog, recentRuns);
assert.equal(model.builtins.find(b => b.slug === 'docparse').recentRunCount, 1);
assert.equal(model.builtins.find(b => b.slug === 'agentq').recentRunCount, 1);
assert.equal(model.builtins.find(b => b.slug === 'assistant').recentRunCount, 0);
assert.deepEqual(model.installed.map(i => i.slug), ['repo-health', 'local-tool'], 'deduplicates built-in slugs');
assert.equal(model.installed[0].badge, 'Running · 1');
assert.equal(model.installed[1].badge, 'local');
assert.equal(model.recentRuns.length, 2);
assert.equal(model.recentRuns[0].appTitle, 'Docparse');
assert.equal(model.recentRuns[0].summary, 'spec.pdf · convert → .docx');
assert.equal(model.recentRuns[0].timestamp, '2026-12-22 14:05Z');
assert.equal(model.recentRuns[0].downloadUrl, '/surface/app-runs/blob?app=docparse&run=run-1-aaaaaa&file=spec.docx&download=1');
assert.equal(model.recentRuns[1].appTitle, 'Agent Session Search');
assert.equal(model.recentRuns[1].status, 'error');
assert.equal(model.recentRuns[1].downloadUrl, '', 'unsafe download URLs must be stripped');

// 4. DOM-only renderer verification using minimal FakeDOM
class FakeNode {
  constructor(tag) {
    this.tagName = String(tag || 'div').toUpperCase();
    this.className = '';
    this.textContent = '';
    this.attrs = {};
    this.children = [];
    this.innerHTMLWrites = 0;
  }
  set innerHTML(v) { this.innerHTMLWrites++; throw new Error('innerHTML must never be written'); }
  setAttribute(k, v) {
    assert.notEqual(k, 'data-app', 'must never set bare data-app attribute');
    this.attrs[k] = String(v);
  }
  getAttribute(k) { return this.attrs[k]; }
  appendChild(child) { this.children.push(child); return child; }
  replaceChildren(...nodes) { this.children = [...nodes]; }
  findAll(pred, acc = []) {
    if (pred(this)) acc.push(this);
    for (const c of this.children) if (c instanceof FakeNode) c.findAll(pred, acc);
    return acc;
  }
}
const fakeDoc = {
  createElement: (tag) => new FakeNode(tag),
  createElementNS: (_ns, tag) => new FakeNode(tag),
  createTextNode: (text) => ({ nodeType: 3, textContent: String(text) }),
};

// Case A: with installed apps + recent runs
const slotA = new FakeNode('div');
L.renderAppsLauncherDOM(slotA, model, fakeDoc);
assert.equal(slotA.innerHTMLWrites, 0);
const builtinTiles = slotA.findAll(n => Boolean(n.attrs['data-launcher-app']));
assert.deepEqual(builtinTiles.map(n => n.attrs['data-launcher-app']), ['assistant', 'files', 'docparse', 'agentq', 'analytics', 'bigquery', 'blender', 'sentry', 'browser', 'email', 'gcs', 'docs', 'github']);
const installedTiles = slotA.findAll(n => Boolean(n.attrs['data-app-card']));
assert.deepEqual(installedTiles.map(n => n.attrs['data-app-card']), ['repo-health', 'local-tool']);
const recentButtons = slotA.findAll(n => Boolean(n.attrs['data-recent-run-id']));
assert.deepEqual(recentButtons.map(n => n.attrs['data-recent-run-id']), ['run-1-aaaaaa', 'run-2-bbbbbb']);
const downloads = slotA.findAll(n => n.className === 'os-recent-download');
assert.equal(downloads.length, 1, 'only safe download URLs render as links');
assert.equal(slotA.findAll(n => n.className === 'os-launcher-footer-hint').length, 0, 'no empty-installed hint when installed apps exist');

// Case B: zero installed apps + hostile XSS strings
const hostileModel = L.osLauncherModel([], [{
  id: 'run-9-cccccc',
  app: '<img src=x onerror=1>',
  action: 'parse',
  status: 'ok',
  created_at: '2026-12-22T15:00:00Z',
  inputs: [{ name: '<script>alert(1)</script>.pdf' }],
  outputs: [],
}]);
const slotB = new FakeNode('div');
L.renderAppsLauncherDOM(slotB, hostileModel, fakeDoc);
assert.equal(slotB.innerHTMLWrites, 0);
const footerHint = slotB.findAll(n => n.className === 'os-launcher-footer-hint');
assert.equal(footerHint.length, 1, 'subtle footer hint rendered when no additional World Apps installed');
const reposLink = slotB.findAll(n => n.className === 'os-launcher-repos-link');
assert.equal(reposLink.length, 1);
assert.equal(reposLink[0].attrs.href, '/surface/repos');
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, appPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node OS app launcher test failed: %v\n%s", err, out)
	}
}
