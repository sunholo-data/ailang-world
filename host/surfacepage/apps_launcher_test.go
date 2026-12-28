package surfacepage

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
		`.os-recent-controls`,
		`.os-recent-search`,
		`.os-recent-select`,
		`.os-recent-status-btn`,
		`.os-recent-footer`,
		`.os-recent-more-btn`,
		`.os-recent-state`,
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
		`buildRecentRunsURL`,
		`/surface/app-runs.json`,
		`data-launcher-app`,
		`data-apps-back`,
		`data-apps-fullscreen`,
		`setAppFullScreen`,
		`WorldOpenInFilesStudio`,
		`data-recent-run-id`,
		`data-recent-status`,
		`data-recent-load-more`,
		`data-recent-clear`,
		`data-recent-retry`,
	} {
		if !bytes.Contains(AppScript, []byte(token)) {
			t.Fatalf("AppScript missing OS App Launcher symbol %q", token)
		}
	}
}

func TestOSAppLauncherStaticSecurity(t *testing.T) {
	src := string(AppScript)
	innerHTMLRe := regexp.MustCompile(`\.innerHTML\s*=|\.outerHTML\s*=|insertAdjacentHTML`)
	inlineHandlerRe := regexp.MustCompile(`(?i)\bon[a-z]+\s*=`)
	for _, fnName := range []string{"renderAppsLauncherDOM", "ensureActiveAppBar", "renderAppsSpace"} {
		fnRe := regexp.MustCompile(`(?s)function ` + fnName + `\([^)]*\)\s*\{.*?\n  \}`)
		body := fnRe.FindString(src)
		if body == "" {
			t.Fatalf("%s not found in AppScript", fnName)
		}
		if innerHTMLRe.MatchString(body) {
			t.Fatalf("%s must remain 100%% DOM-only (no innerHTML)", fnName)
		}
		if inlineHandlerRe.MatchString(body) {
			t.Fatalf("%s must not use inline event handlers", fnName)
		}
	}
	loadFnRe := regexp.MustCompile(`(?s)async function loadRecentAppRuns\(.*?\n  \}`)
	loadBody := loadFnRe.FindString(src)
	if loadBody == "" {
		t.Fatal("loadRecentAppRuns not found in AppScript")
	}
	if !regexp.MustCompile(`buildRecentRunsURL`).MatchString(loadBody) {
		t.Fatal("loadRecentAppRuns must build paginated URL via buildRecentRunsURL")
	}
	if len(regexp.MustCompile(`credentials\s*:\s*'omit'`).FindAllString(loadBody, -1)) < 2 {
		t.Fatal("loadRecentAppRuns must pass credentials: 'omit' on both initial and load-more fetches")
	}
	if len(regexp.MustCompile(`cache\s*:\s*'no-store'`).FindAllString(loadBody, -1)) < 2 {
		t.Fatal("loadRecentAppRuns must pass cache: 'no-store' on both initial and load-more fetches")
	}
}

func TestOSAppLauncherPureAndSecurityNode(t *testing.T) {
	node := os.Getenv("WORLD_EXEC_NODE")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Skip("node unavailable locally")
		}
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
assert.ok(/buildRecentRunsURL/.test(recentFetchMatch[0]), 'loadRecentAppRuns must build paginated URL via buildRecentRunsURL');
assert.ok(/credentials\s*:\s*'omit'/.test(recentFetchMatch[0]), 'loadRecentAppRuns must pass credentials: omit');
assert.ok(/cache\s*:\s*'no-store'/.test(recentFetchMatch[0]), 'loadRecentAppRuns must pass cache: no-store');

// 3. Load pure exports.
const app = require(process.argv[1]);
const L = app.osLauncher;
assert.ok(L, 'osLauncher must be exported');

// Built-in OS apps
assert.deepEqual(L.BUILTIN_OS_APPS.map(a => a.slug), ['assistant', 'files', 'docparse', 'agentq', 'bigquery', 'sentry', 'browser', 'email', 'gcs', 'docs', 'github']);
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
assert.deepEqual(builtinTiles.map(n => n.attrs['data-launcher-app']), ['assistant', 'files', 'docparse', 'agentq', 'bigquery', 'sentry', 'browser', 'email', 'gcs', 'docs', 'github']);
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

// 5. Scaling, URL builder, filtering, pagination, and empty/loading/error states for hundreds of runs
assert.equal(L.buildRecentRunsURL(), '/surface/app-runs.json?limit=12');
assert.equal(
  L.buildRecentRunsURL({ limit: 20, offset: 40, app: 'docparse', status: 'error', query: 'spec pdf' }),
  '/surface/app-runs.json?limit=20&offset=40&app=docparse&status=error&q=spec%20pdf'
);
assert.equal(L.buildRecentRunsURL({ limit: 12, offset: 0, status: 'all', query: '   ' }), '/surface/app-runs.json?limit=12');
assert.equal(L.formatRecentRunDuration(0), '');
assert.equal(L.formatRecentRunDuration(420), '420ms');
assert.equal(L.formatRecentRunDuration(2350), '2.4s');
assert.equal(L.formatRecentRunDuration(125000), '2m 5s');

const manyRuns = [];
const appsPool = ['docparse', 'agentq', 'bigquery', 'files'];
for (let i = 0; i < 250; i++) {
  const appName = appsPool[i % appsPool.length];
  manyRuns.push({
    id: 'run-' + String(1700000000 + i) + '-' + i.toString(16).padStart(6, '0'),
    app: appName,
    action: appName === 'docparse' ? 'convert' : 'run',
    target_format: appName === 'docparse' ? '.docx' : '',
    status: i % 5 === 0 ? 'error' : 'ok',
    error: i % 5 === 0 ? 'timeout on job-' + i : '',
    duration_ms: 150 + i * 10,
    created_at: '2026-12-22T12:00:00Z',
    inputs: [{ name: 'file-' + i + '.pdf' }],
    outputs: [],
  });
}

// 5a. Initial page caps rendered rows to RECENT_RUNS_PAGE_SIZE (12) out of 250
const scaleModel = L.osLauncherModel(catalog, manyRuns);
assert.equal(scaleModel.recentRuns.length, L.RECENT_RUNS_PAGE_SIZE);
assert.equal(scaleModel.recentRunsMeta.total, 250);
assert.equal(scaleModel.recentRunsMeta.hasMore, true);
assert.equal(scaleModel.recentRunsMeta.remaining, 238);
assert.equal(scaleModel.recentRunsMeta.availableApps.length, 4);

const slotScale = new FakeNode('div');
L.renderAppsLauncherDOM(slotScale, scaleModel, fakeDoc);
assert.equal(slotScale.innerHTMLWrites, 0);
assert.equal(slotScale.findAll(n => Boolean(n.attrs['data-recent-run-id'])).length, 12);
assert.equal(slotScale.findAll(n => n.id === 'os-recent-search').length, 1);
assert.equal(slotScale.findAll(n => n.id === 'os-recent-app-filter').length, 1);
assert.equal(slotScale.findAll(n => Boolean(n.attrs['data-recent-status'])).length, 3);
const moreBtns = slotScale.findAll(n => Boolean(n.attrs['data-recent-load-more']));
assert.equal(moreBtns.length, 1);
assert.equal(moreBtns[0].textContent, 'Load more (238 remaining)');
const countPill = slotScale.findAll(n => n.className.includes('os-recent-count'));
assert.equal(countPill.length, 1);
assert.equal(countPill[0].textContent, '12 of 250');

// 5b. Filtering by app + status + query narrows 250 runs cleanly
const filteredModel = L.osLauncherModel(catalog, manyRuns, {
  app: 'docparse',
  status: 'error',
  query: 'job-200',
});
assert.equal(filteredModel.recentRunsMeta.total, 1);
assert.equal(filteredModel.recentRuns.length, 1);
assert.equal(filteredModel.recentRuns[0].status, 'error');
assert.equal(filteredModel.recentRunsMeta.hasActiveFilter, true);

// 5c. Filtered empty state renders clear-filters CTA
const emptyFilterModel = L.osLauncherModel(catalog, manyRuns, { query: 'definitely-no-match-xyz' });
const slotEmptyFilter = new FakeNode('div');
L.renderAppsLauncherDOM(slotEmptyFilter, emptyFilterModel, fakeDoc);
assert.equal(slotEmptyFilter.findAll(n => n.className === 'os-recent-empty is-filtered').length, 1);
assert.ok(slotEmptyFilter.findAll(n => Boolean(n.attrs['data-recent-clear'])).length >= 1);

// 5d. Initial loading state
const loadingModel = L.osLauncherModel(catalog, [], { serverFiltered: true, loading: true, loaded: false, total: 0 });
const slotLoading = new FakeNode('div');
L.renderAppsLauncherDOM(slotLoading, loadingModel, fakeDoc);
assert.equal(slotLoading.findAll(n => n.className === 'os-recent-state is-loading').length, 1);

// 5e. Initial error state with Retry button
const errModel = L.osLauncherModel(catalog, [], { serverFiltered: true, error: 'Could not load recent app runs.', total: 0 });
const slotErr = new FakeNode('div');
L.renderAppsLauncherDOM(slotErr, errModel, fakeDoc);
assert.equal(slotErr.findAll(n => n.className === 'os-recent-state is-error').length, 1);
assert.equal(slotErr.findAll(n => Boolean(n.attrs['data-recent-retry'])).length, 1);

// 5f. Server-paginated load-more state (loadingMore disables button; loadMoreError preserves rows)
const moreLoadingModel = L.osLauncherModel(catalog, manyRuns.slice(0, 32), {
  serverFiltered: true,
  total: 250,
  hasMore: true,
  loadingMore: true,
  availableApps: appsPool,
});
const slotMoreLoading = new FakeNode('div');
L.renderAppsLauncherDOM(slotMoreLoading, moreLoadingModel, fakeDoc);
assert.equal(slotMoreLoading.findAll(n => Boolean(n.attrs['data-recent-run-id'])).length, 32);
const disabledMore = slotMoreLoading.findAll(n => Boolean(n.attrs['data-recent-load-more']));
assert.equal(disabledMore.length, 1);
assert.equal(disabledMore[0].disabled, true);
assert.equal(disabledMore[0].textContent, 'Loading more…');

// 5g. Completely empty workspace preserves original empty message without noisy controls
const zeroModel = L.osLauncherModel(catalog, []);
const slotZero = new FakeNode('div');
L.renderAppsLauncherDOM(slotZero, zeroModel, fakeDoc);
assert.equal(slotZero.findAll(n => n.className === 'os-recent-empty').length, 1);
assert.equal(slotZero.findAll(n => n.className === 'os-recent-controls').length, 0);
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, appPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node OS app launcher test failed: %v\n%s", err, out)
	}
}
