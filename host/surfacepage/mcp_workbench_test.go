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

func TestMCPWorkbenchStaticRulesAndCSS(t *testing.T) {
	cssPath := filepath.Join("app", "mcp-workbench.css")
	cssRaw, err := os.ReadFile(cssPath)
	if err != nil {
		t.Fatalf("read %s: %v", cssPath, err)
	}
	if bytes.Contains(bytes.ToLower(cssRaw), []byte("</style")) {
		t.Fatalf("%s must not contain </style", cssPath)
	}
	for _, token := range []string{
		`#apps-space:not([data-active-app="bigquery"]):not([data-active-app="sentry"]):not([data-active-app="browser"]):not([data-active-app="email"]):not([data-active-app="gcs"]):not([data-active-app="docs"]):not([data-active-app="github"]) > #mcp-workbench`,
		`.mcpw-shell`,
		`.mcpw-setup-card`,
		`.mcpw-form-card`,
		`.mcpw-a2ui-card`,
		`.mcpw-kpi-grid`,
		`.mcpw-checklist`,
		`.mcpw-ref-pill`,
		`.mcpw-claimed-badge`,
	} {
		if !bytes.Contains(cssRaw, []byte(token)) {
			t.Fatalf("%s missing expected rule %q", cssPath, token)
		}
	}

	jsPath := filepath.Join("app", "mcp-workbench.js")
	jsRaw, err := os.ReadFile(jsPath)
	if err != nil {
		t.Fatalf("read %s: %v", jsPath, err)
	}
	jsSrc := string(jsRaw)
	for _, forbidden := range []string{
		".innerHTML",
		".outerHTML",
		"insertAdjacentHTML",
		"insertBefore(",
	} {
		if strings.Contains(jsSrc, forbidden) {
			t.Fatalf("%s contains forbidden pattern %q", jsPath, forbidden)
		}
	}
	for _, required := range []string{
		`WorldMCPWorkbench`,
		`/surface/apps/run-ail`,
		`/surface/apps/connectors.json`,
		`/surface/apps/connectors/call`,
		`/surface/app-runs.json`,
		`renderA2UICardsToDOM`,
		`initMCPWorkbench`,
	} {
		if !strings.Contains(jsSrc, required) {
			t.Fatalf("%s missing expected symbol %q", jsPath, required)
		}
	}
}

func TestMCPWorkbenchNodeMountAndFlows(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable locally")
	}
	scriptPath, err := filepath.Abs(filepath.Join("app", "mcp-workbench.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
const fs = require('node:fs');

const src = fs.readFileSync(process.argv[1], 'utf8');

// 1. Static security & anti-loop assertions
assert.equal(/\.innerHTML\s*=|\.outerHTML\s*=|insertAdjacentHTML/.test(src), false, 'mcp-workbench.js must be 100% DOM-only');
assert.equal(/\bon[a-z]+\s*=/i.test(src), false, 'mcp-workbench.js must not contain inline event handlers');
assert.equal(/insertBefore\(/.test(src), false, 'mcp-workbench.js must never call insertBefore on #apps-space siblings');

// Every win.fetch(...) call must pass credentials: 'omit' and cache: 'no-store'
const fetchCalls = src.match(/win\.fetch\([\s\S]*?\}\)/g) || [];
assert.ok(fetchCalls.length >= 4, 'expected at least 4 fetch calls, got ' + fetchCalls.length);
for (const call of fetchCalls) {
  assert.ok(/credentials\s*:\s*'omit'/.test(call), 'fetch missing credentials: omit: ' + call);
  assert.ok(/cache\s*:\s*'no-store'/.test(call), 'fetch missing cache: no-store: ' + call);
}

require(process.argv[1]);
const api = globalThis.WorldMCPWorkbench;
assert.ok(api, 'WorldMCPWorkbench must be exported on globalThis');

// 2. Pure helper checks
assert.deepEqual(api.SUPPORTED_APPS, ['bigquery', 'sentry', 'browser', 'email', 'gcs', 'docs', 'github']);
assert.equal(api.isSupportedMCPApp('bigquery'), true);
assert.equal(api.isSupportedMCPApp('sentry'), true);
assert.equal(api.isSupportedMCPApp('browser'), true);
assert.equal(api.isSupportedMCPApp('email'), true);
assert.equal(api.isSupportedMCPApp('gcs'), true);
assert.equal(api.isSupportedMCPApp('docs'), true);
assert.equal(api.isSupportedMCPApp('github'), true);
assert.equal(api.isSupportedMCPApp('files'), false);
assert.equal(api.safeBlobHref('/surface/app-runs/blob?app=bigquery&run=run-1-abcdef&file=output.json'),
  '/surface/app-runs/blob?app=bigquery&run=run-1-abcdef&file=output.json&download=1');
assert.equal(api.safeBlobHref('javascript:alert(1)'), '');
assert.equal(api.formatAppRunRef('bigquery', 'run-1-abcdef', 'output.json'), 'app-run:bigquery/run-1-abcdef/output.json');

// 3. Minimal strict Fake DOM (throws on innerHTML/outerHTML/insertBefore)
class FakeNode {
  constructor(tag) {
    this.tagName = String(tag || 'div').toUpperCase();
    this.id = '';
    this.className = '';
    this.textContent = '';
    this.value = '';
    this.type = '';
    this.hidden = false;
    this.disabled = false;
    this.title = '';
    this.placeholder = '';
    this.rows = 0;
    this.attrs = {};
    this.dataset = {};
    this.children = [];
    this.parentNode = null;
    this.listeners = {};
  }
  set innerHTML(_v) { throw new Error('innerHTML must never be assigned'); }
  set outerHTML(_v) { throw new Error('outerHTML must never be assigned'); }
  insertBefore() { throw new Error('insertBefore must never be called'); }
  setAttribute(k, v) {
    this.attrs[k] = String(v);
    if (k === 'data-active-app') this.dataset.activeApp = String(v);
  }
  getAttribute(k) { return this.attrs[k] ?? null; }
  appendChild(c) {
    if (c && typeof c === 'object') c.parentNode = this;
    this.children.push(c);
    return c;
  }
  replaceChildren(...nodes) {
    this.children = [];
    for (const n of nodes) this.appendChild(n);
  }
  addEventListener(ev, fn) {
    if (!this.listeners[ev]) this.listeners[ev] = [];
    this.listeners[ev].push(fn);
  }
  async dispatch(ev, eventObj = {}) {
    const fns = this.listeners[ev] || [];
    for (const fn of fns) {
      await fn({ preventDefault() {}, ...eventObj });
    }
  }
  findAll(pred, acc = []) {
    if (pred(this)) acc.push(this);
    for (const c of this.children) {
      if (c instanceof FakeNode) c.findAll(pred, acc);
    }
    return acc;
  }
  findById(id) {
    return this.findAll(n => n.id === id)[0] || null;
  }
  allText() {
    let out = this.textContent || '';
    for (const c of this.children) {
      if (c instanceof FakeNode) out += ' ' + c.allText();
    }
    return out;
  }
}

async function runFlowTests() {
  const appsSpace = new FakeNode('section');
  appsSpace.id = 'apps-space';
  appsSpace.hidden = false;

  const fakeDoc = {
    createElement: (tag) => new FakeNode(tag),
    getElementById: (id) => (id === 'apps-space' ? appsSpace : null),
  };

  let connectorsFixture = [
    {
      name: 'bigquery',
      installed: false,
      transport: 'stdio',
      secret_status: 'missing_secret',
      setup_hint: 'cp apps/bigquery/bigquery.connector.json ~/.ailang-world/connectors/\nchmod 600 ~/.ailang-world/secrets/bigquery-sa.json',
      tools: [{ name: 'execute_sql_readonly', mode: 'read' }],
    },
    {
      name: 'sentry',
      installed: false,
      transport: 'stdio',
      secret_status: 'missing_secret',
      setup_hint: 'cp apps/sentry/sentry.connector.json ~/.ailang-world/connectors/\nchmod 600 ~/.ailang-world/secrets/sentry.token',
      tools: [{ name: 'list_issues', mode: 'read' }],
    },
    {
      name: 'browser',
      installed: false,
      transport: 'stdio',
      secret_status: 'ready',
      setup_hint: 'cp apps/browser/browser.connector.json ~/.ailang-world/connectors/\n# Confined to allowed_domains',
      tools: [{ name: 'browser_snapshot', mode: 'read' }],
    },
  ];

  const fetchLog = [];
  const fakeWin = {
    fetch: async (url, opts) => {
      assert.equal(opts && opts.credentials, 'omit', 'runtime fetch must pass credentials: omit for ' + url);
      assert.equal(opts && opts.cache, 'no-store', 'runtime fetch must pass cache: no-store for ' + url);
      const body = opts && opts.body ? JSON.parse(opts.body) : null;
      fetchLog.push({ url, method: (opts && opts.method) || 'GET', body });

      if (url === '/surface/apps/connectors.json') {
        return { ok: true, status: 200, json: async () => ({ schema: 'world/surface-app-connectors/v1', connectors: connectorsFixture }) };
      }
      if (url.startsWith('/surface/app-runs.json')) {
        return {
          ok: true,
          status: 200,
          json: async () => ({
            schema: 'world/surface-app-runs/v1',
            runs: [
              {
                id: 'run-1700000000-abcdef',
                app: 'bigquery',
                action: 'execute_sql_readonly',
                status: 'ok',
                created_at: '2026-12-26T15:00:00Z',
                duration_ms: 88,
                outputs: [{ name: 'output.json', download_url: '/surface/app-runs/blob?app=bigquery&run=run-1700000000-abcdef&file=output.json&download=1' }],
                preview_json: '{"rows":[{"today":"2026-12-26"}]}',
              },
            ],
          }),
        };
      }
      if (url === '/surface/apps/run-ail') {
        return {
          ok: true,
          status: 200,
          json: async () => ({
            schema: 'world/surface-app-ail-run/v1',
            app: body.app,
            action: body.action,
            result: {
              ok: true,
              app: body.app,
              action: body.action,
              plan: { tool: body.app === 'bigquery' ? 'execute_sql_readonly' : (body.app === 'sentry' ? 'list_issues' : body.params.tool), limit: 100 },
              chain: { next_app: body.app, mode: 'read' },
              a2ui_cards: [
                {
                  title: body.app.toUpperCase() + ' Plan <script>alert(1)</script>',
                  subtitle: 'Validated by ' + body.app + '/app.ail',
                  badge: body.app + '/app.ail',
                  kpis: [{ label: 'Mode', value: 'read-only', tone: 'ok' }],
                  checklist: [{ label: 'Policy verified', status: 'done' }],
                },
              ],
              summary_markdown: 'Validated ' + body.app + ' plan.',
            },
          }),
        };
      }
      if (url === '/surface/apps/connectors/call') {
        return {
          ok: true,
          status: 200,
          json: async () => ({
            schema: 'world/surface-app-connector-call/v1',
            connector: body.connector,
            tool: body.tool,
            mode: 'read',
            truth: 'CLAIMED',
            run_ref: 'app-run:bigquery/run-1700000001-123456/output.json',
            response: '{"rows":[{"today":"2026-12-26","count":42}]}',
            run: {
              schema: 'world/app-run/v1',
              id: 'run-1700000001-123456',
              app: 'bigquery',
              action: 'execute_sql_readonly',
              status: 'ok',
              duration_ms: 55,
              outputs: [{ name: 'output.json', download_url: '/surface/app-runs/blob?app=bigquery&run=run-1700000001-123456&file=output.json&download=1' }],
              preview_json: '{"rows":[{"today":"2026-12-26","count":42}]}',
            },
          }),
        };
      }
      throw new Error('Unexpected fetch URL: ' + url);
    },
  };

  const inst = api.initMCPWorkbench(fakeDoc, fakeWin);
  assert.ok(inst && inst.panel, 'workbench instance must mount');
  assert.equal(appsSpace.children.includes(inst.panel), true, 'shell must be appended to #apps-space');

  // --- Flow A: BigQuery unconfigured -> Plan works offline, Setup card shown, Run stays calm ---
  appsSpace.dataset.activeApp = 'bigquery';
  inst.mountIntoAppsSpace();
  await new Promise(r => setImmediate(r));

  assert.ok(inst.panel.findById('mcpw-bq-sql'), 'BigQuery SQL textarea must render');
  assert.ok(inst.panel.findById('mcpw-bq-limit'), 'BigQuery row limit select must render');
  const setupCard = inst.panel.findById('mcpw-setup-card');
  assert.equal(setupCard.hidden, false, 'setup card must appear when bigquery connector is uninstalled');
  assert.ok(inst.panel.findById('mcpw-setup-pre').textContent.includes('bigquery.connector.json'));

  await inst.handlePlanClick();
  const planSlot = inst.panel.findById('mcpw-plan-slot');
  assert.equal(inst.panel.findById('mcpw-plan-section').hidden, false, 'A2UI plan section must appear after Plan (AILANG)');
  assert.ok(planSlot.allText().includes('BIGQUERY Plan'), 'A2UI card title must render');
  assert.equal(planSlot.findAll(n => n.tagName === 'SCRIPT').length, 0, 'script tags must never be injected as DOM');
  assert.ok(planSlot.findAll(n => n.className.includes('mcpw-kpi')).length >= 1, 'A2UI KPI card must render');
  assert.ok(planSlot.findAll(n => n.className.includes('mcpw-check-item')).length >= 1, 'A2UI checklist item must render');

  // Run while unconfigured must NOT call /surface/apps/connectors/call
  await inst.handleRunSubmit();
  assert.equal(fetchLog.filter(f => f.url === '/surface/apps/connectors/call').length, 0, 'unconfigured connector must not be called');
  assert.equal(inst.panel.findById('mcpw-notice').hidden, false, 'calm notice must explain setup requirement');

  // --- Flow B: BigQuery configured & ready -> Run validates AILANG then executes connector call ---
  connectorsFixture[0].installed = true;
  connectorsFixture[0].secret_status = 'ready';
  await inst.loadConnectors();
  assert.equal(setupCard.hidden, true, 'setup card must self-hide once connector is installed and ready');

  await inst.handleRunSubmit();
  const callReqs = fetchLog.filter(f => f.url === '/surface/apps/connectors/call');
  assert.equal(callReqs.length, 1, 'ready connector must be invoked once');
  assert.equal(callReqs[0].body.connector, 'bigquery');
  assert.equal(callReqs[0].body.tool, 'execute_sql_readonly');
  assert.equal(inst.panel.findById('mcpw-output-section').hidden, false, 'output section must render');
  assert.ok(inst.panel.findById('mcpw-copy-ref-btn').textContent.includes('app-run:bigquery/run-1700000001-123456/output.json'));
  assert.ok(inst.panel.findById('mcpw-output-slot').findAll(n => n.tagName === 'TABLE').length === 1, 'tabular JSON rows should render as clean table');

  // --- Flow C: Sentry ---
  appsSpace.dataset.activeApp = 'sentry';
  inst.mountIntoAppsSpace();
  await new Promise(r => setImmediate(r));
  assert.ok(inst.panel.findById('mcpw-sentry-project'), 'Sentry project input must render');
  assert.ok(inst.panel.findById('mcpw-sentry-level'), 'Sentry level select must render');
  assert.ok(inst.panel.findById('mcpw-sentry-query'), 'Sentry query input must render');
  assert.equal(setupCard.hidden, false, 'Sentry setup card must appear when uninstalled');
  await inst.handlePlanClick();
  const sentryPlanCall = fetchLog.filter(f => f.url === '/surface/apps/run-ail' && f.body.app === 'sentry');
  assert.equal(sentryPlanCall.length, 1);
  assert.equal(sentryPlanCall[0].body.action, 'triage_plan');

  // --- Flow D: Confined Browser ---
  appsSpace.dataset.activeApp = 'browser';
  inst.mountIntoAppsSpace();
  await new Promise(r => setImmediate(r));
  assert.ok(inst.panel.findById('mcpw-browser-url'), 'Browser URL input must render');
  const actionSel = inst.panel.findById('mcpw-browser-action');
  assert.ok(actionSel, 'Browser action select must render');
  assert.deepEqual(actionSel.children.map(o => o.textContent), ['Snapshot', 'Screenshot', 'Console']);
  await inst.handlePlanClick();
  const browserPlanCall = fetchLog.filter(f => f.url === '/surface/apps/run-ail' && f.body.app === 'browser');
  assert.equal(browserPlanCall.length, 1);
  assert.equal(browserPlanCall[0].body.action, 'browse_plan');

  // --- Flow E: Email, GCS, Docs, GitHub mount cleanly and wire Open in Studio ---
  for (const [slug, inputId] of [
    ['email', 'mcpw-email-query'],
    ['gcs', 'mcpw-gcs-bucket'],
    ['docs', 'mcpw-docs-query'],
    ['github', 'mcpw-github-owner'],
  ]) {
    appsSpace.dataset.activeApp = slug;
    inst.mountIntoAppsSpace();
    await new Promise(r => setImmediate(r));
    assert.ok(inst.panel.findById(inputId), slug + ' form input must render: ' + inputId);
  }
  let openedRef = '';
  fakeWin.WorldOpenInFilesStudio = (ref) => { openedRef = ref; return true; };
  appsSpace.dataset.activeApp = 'bigquery';
  inst.mountIntoAppsSpace();
  await new Promise(r => setImmediate(r));
  const openBtn = inst.panel.findById('mcpw-open-studio-btn');
  assert.ok(openBtn && !openBtn.hidden, 'Open in Studio button must appear when runRef exists');
  await openBtn.dispatch('click');
  assert.equal(openedRef, 'app-run:bigquery/run-1700000001-123456/output.json');

  // Ask AI button hands off the runRef to the app-scoped Assistant thread
  let askedPrompt = '';
  let askedAuto = false;
  fakeWin.WorldOpenAssistantPrompt = (p, auto) => { askedPrompt = p; askedAuto = Boolean(auto); return true; };
  const askBtn = inst.panel.findById('mcpw-ask-ai-btn');
  assert.ok(askBtn && !askBtn.hidden, 'Ask AI button must appear when runRef exists');
  await askBtn.dispatch('click');
  assert.ok(askedPrompt.includes('app-run:bigquery/run-1700000001-123456/output.json') && askedAuto === true);

  // Inline MCP image extraction: permits PNG/JPEG/WEBP, refuses SVG
  const imgs = api.extractMCPImages({
    content: [
      { type: 'image', mimeType: 'image/png', data: 'iVBORw0KGgo=' },
      { type: 'image', mimeType: 'image/svg+xml', data: 'PHN2Zz4=' },
    ],
  });
  assert.equal(imgs.length, 1);
  assert.equal(imgs[0].mimeType, 'image/png');

  // DOM-only Markdown rendering (headings, lists, code, zero innerHTML)
  const mdHost = new FakeNode('div');
  const mdDoc = {
    createElement: (tag) => new FakeNode(tag),
    createTextNode: (t) => { const n = new FakeNode('#text'); n.textContent = t; return n; },
  };
  api.renderMarkdownOutputToDOM(mdHost, '# Inbox\n- **Urgent** invoice.pdf\n> Quote', mdDoc);
  assert.ok(mdHost.findAll(n => n.tagName === 'H3').length === 1, 'Markdown heading rendered');
  assert.ok(mdHost.findAll(n => n.tagName === 'LI').length === 1, 'Markdown list rendered');
  assert.ok(mdHost.findAll(n => n.tagName === 'BLOCKQUOTE').length === 1, 'Markdown blockquote rendered');
}

runFlowTests().catch(err => {
  console.error(err);
  process.exit(1);
});
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, scriptPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node mcp-workbench test failed: %v\n%s", err, out)
	}
}
