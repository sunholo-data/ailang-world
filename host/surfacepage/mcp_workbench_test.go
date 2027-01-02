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
		`#apps-space:not([data-active-app="analytics"]):not([data-active-app="bigquery"]):not([data-active-app="blender"]):not([data-active-app="sentry"]):not([data-active-app="browser"]):not([data-active-app="email"]):not([data-active-app="gcs"]):not([data-active-app="docs"]):not([data-active-app="github"]) > #mcp-workbench`,
		`.mcpw-shell`,
		`.mcpw-artifact-strip`,
		`.mcpw-artifact-chip`,
		`.mcpw-setup-card`,
		`.mcpw-form-card`,
		`.mcpw-a2ui-card`,
		`.mcpw-kpi-grid`,
		`.mcpw-checklist`,
		`.mcpw-ref-pill`,
		`.mcpw-claimed-badge`,
		`.mcpw-email-results`,
		`.mcpw-email-table`,
		`.mcpw-email-id-pill`,
		`.mcpw-docs-results`,
		`.mcpw-docs-card`,
		`.mcpw-docs-chunk-pill`,
		`.mcpw-docs-link`,
		`.mcpw-code-block`,
		`.mcpw-copy-code-btn`,
		`.mcpw-prov-footer`,
		`.mcpw-prov-summary`,
		`.mcpw-prov-grid`,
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
		`extractConnectorProvenance`,
		`extractEmailSearchResults`,
		`renderEmailResultsToDOM`,
		`safeExternalDocHref`,
		`extractDocsResults`,
		`renderDocsResultsToDOM`,
		`renderProvenanceFooterToDOM`,
		`initMCPWorkbench`,
	} {
		if !strings.Contains(jsSrc, required) {
			t.Fatalf("%s missing expected symbol %q", jsPath, required)
		}
	}
}

func TestMCPWorkbenchNodeMountAndFlows(t *testing.T) {
	node := os.Getenv("WORLD_EXEC_NODE")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Skip("node unavailable locally")
		}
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
assert.deepEqual(api.SUPPORTED_APPS, ['analytics', 'bigquery', 'blender', 'sentry', 'browser', 'email', 'gcs', 'docs', 'github']);
assert.equal(api.isSupportedMCPApp('analytics'), true);
assert.equal(api.isSupportedMCPApp('bigquery'), true);
assert.equal(api.isSupportedMCPApp('blender'), true);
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

for (const [typed, url] of [
  ['sunholo.com', 'https://sunholo.com'],
  ['localhost:7644/surface', 'http://localhost:7644/surface'],
  ['127.0.0.1', 'http://127.0.0.1'],
  ['example.com:8443/a', 'https://example.com:8443/a'],
  ['http://example.com', 'http://example.com'],
  ['javascript:alert(1)', 'javascript:alert(1)'],
  ['file:///etc/passwd', 'file:///etc/passwd'],
  ['', ''],
]) assert.equal(api.normalizeBrowserAddressInput(typed), url);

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
      setup_hint: 'ailang-worldd connector setup bigquery',
      tools: [{ name: 'execute_sql', mode: 'read' }],
    },
    {
      name: 'sentry',
      installed: false,
      transport: 'http',
      secret_status: 'missing_secret',
      setup_hint: 'ailang-worldd connector setup sentry',
      tools: [{ name: 'search_issues', mode: 'read' }, { name: 'find_organizations', mode: 'read' }],
    },
    {
      name: 'browser',
      installed: false,
      transport: 'stdio',
      secret_status: 'ready',
      setup_hint: 'cp apps/browser/browser.connector.json ~/.ailang-world/connectors/\n# Confined to allowed_domains',
      tools: [{ name: 'browser_snapshot', mode: 'read' }],
    },
    {
      name: 'email',
      installed: true,
      transport: 'stdio',
      secret_status: 'ready',
      setup_hint: 'cp apps/email/email.connector.json ~/.ailang-world/connectors/',
      tools: [{ name: 'email_search', mode: 'read' }, { name: 'email_stats', mode: 'read' }],
    },
    {
      name: 'docs',
      installed: true,
      transport: 'http',
      secret_status: 'ready',
      setup_hint: 'cp apps/docs/docs.connector.json ~/.ailang-world/connectors/',
      tools: [{ name: 'gemini_search_docs', mode: 'read' }, { name: 'gemini_get_doc', mode: 'read' }],
    },
  ];

  const fetchLog = [];
  const allowCalls = [];
  let passkeyOrigin = 'http://localhost:7644';
  let browserDomains = ['localhost', '127.0.0.1'];
  const copiedTexts = [];
  const fakeWin = {
    location: { origin: 'http://localhost:7644', hostname: 'localhost' },
    navigator: {
      credentials: {
        get: async () => ({
          id: 'aa', rawId: new Uint8Array([1]), type: 'public-key',
          response: { clientDataJSON: new Uint8Array([2]), authenticatorData: new Uint8Array([3]), signature: new Uint8Array([4]) },
        }),
      },
      clipboard: {
        writeText: async (txt) => { copiedTexts.push(String(txt)); },
      },
    },
    fetch: async (url, opts) => {
      assert.equal(opts && opts.credentials, 'omit', 'runtime fetch must pass credentials: omit for ' + url);
      assert.equal(opts && opts.cache, 'no-store', 'runtime fetch must pass cache: no-store for ' + url);
      const body = opts && opts.body ? JSON.parse(opts.body) : null;
      fetchLog.push({ url, method: (opts && opts.method) || 'GET', body });

      if (url === '/surface/apps/connectors/allow-domain') {
        allowCalls.push(body);
        if (body.action === 'prepare') {
          return { ok: true, status: 200, json: async () => ({
            v: 1, connector: 'browser', domains: ['sunholo.com', '*.sunholo.com'], digest: 'ab'.repeat(32), challenge: 'cd'.repeat(32), expires_at: 1800000000,
            passkeys: [{ origin: passkeyOrigin, rp: 'localhost', allow: ['AQ'] }],
          }) };
        }
        browserDomains = [...browserDomains, 'sunholo.com', '*.sunholo.com'];
        return { ok: true, status: 200, json: async () => ({ v: 1, ok: true }) };
      }
      if (url === '/surface/apps/connectors/call' && body.connector === 'browser') {
        const host = new URL(body.args.url).hostname;
        if (!browserDomains.some(d => d === host || (d.startsWith('*.') && host.endsWith(d.slice(1))))) {
          return { ok: true, status: 200, json: async () => ({ error: 'blocked', blocked_host: host, run: { id: 'run-1', status: 'error', error: 'blocked', outputs: [] } }) };
        }
        assert.equal(body.args.include_screenshot, true);
        const page = '- Page URL: https://www.sunholo.com/\n- Page Title: Sunholo\n' + String.fromCharCode(96).repeat(3) + 'yaml\n- heading "Welcome" [ref=e1]\n- link "Blog" [ref=e2]:\n  - /url: /blog\n' + String.fromCharCode(96).repeat(3);
        return { ok: true, status: 200, json: async () => ({
          connector: 'browser', tool: 'browser_snapshot', mode: 'read', truth: 'CLAIMED',
          run: { id: 'run-2', status: 'ok', duration_ms: 5, outputs: [] },
          response: JSON.stringify({ content: [{ type: 'text', text: page }, { type: 'image', mimeType: 'image/png', data: 'iVBORw0KGgo=' }] }),
        }) };
      }
      if (url === '/surface/apps/connectors.json') {
        const browserEntry = connectorsFixture.find(c => c.name === 'browser');
        if (browserEntry) browserEntry.allowed_domains = browserDomains;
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
                action: 'execute_sql',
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
              plan: { tool: body.app === 'bigquery' ? 'execute_sql' : (body.app === 'sentry' ? 'search_issues' : body.params.tool), limit: 100 },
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
        if (body.connector === 'email') {
          const emailPayload = {
            query: 'ailang world',
            total: 2,
            results: [
              {
                id: 'msg-001@mail.example',
                date: '2026-12-20T14:35:00Z',
                from: 'Alice <alice@example.com>',
                subject: 'AILANG World roadmap <script>alert(1)</script>',
                snippet: 'Draft notes on the Email Archive renderer and provenance digests.',
                mailbox: 'INBOX',
                score: 0.94,
              },
              {
                message_id: 'msg-002@mail.example',
                sent_at: '2026-12-19T09:10:00Z',
                sender: { name: 'Bob', email: 'bob@example.com' },
                subject: 'Re: eparse MCP schema',
                excerpt: 'Confirmed read-only mode with SHA-256 request and response digests.',
              },
            ],
          };
          const mcpResult = {
            content: [{ type: 'text', text: JSON.stringify(emailPayload) }],
          };
          const envelope = {
            schema: 'world/connector-output/v1',
            connector: 'email',
            connector_sha256: 'sha256:aaaa1111bbbb2222cccc3333dddd4444eeee5555ffff66667777888899990000',
            tool: body.tool || 'email_search',
            mode: 'read',
            truth: 'CLAIMED',
            request_sha256: 'sha256:1111222233334444555566667777888899990000aaaabbbbccccddddeeeeffff',
            response_sha256: 'sha256:9999888877776666555544443333222211110000ffffeeeeddddccccbbbbaaaa',
            duration_ms: 142,
            result: mcpResult,
          };
          return {
            ok: true,
            status: 200,
            json: async () => ({
              schema: 'world/surface-app-connector-call/v1',
              connector: 'email',
              tool: body.tool || 'email_search',
              mode: 'read',
              truth: 'CLAIMED',
              run_ref: 'app-run:email/run-1700000002-abcdef/output.json',
              response: JSON.stringify(mcpResult),
              run: {
                schema: 'world/app-run/v1',
                id: 'run-1700000002-abcdef',
                app: 'email',
                action: body.tool || 'email_search',
                status: 'ok',
                duration_ms: 142,
                outputs: [{
                  name: 'output.json',
                  sha256: '0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef',
                  download_url: '/surface/app-runs/blob?app=email&run=run-1700000002-abcdef&file=output.json&download=1',
                }],
                preview_json: JSON.stringify(envelope, null, 2),
              },
            }),
          };
        }
        if (body.connector === 'docs') {
          const docsPayload = {
            query: 'generateContent structured output',
            total: 2,
            results: [
              {
                title: 'Structured outputs <script>alert(1)</script>',
                chunk_id: 'guides/structured-output.md#json-schema',
                url: 'https://ai.google.dev/gemini-api/docs/structured-output#json-schema',
                source: 'python-sdk',
                language: 'python',
                scope: 'sdk',
                score: 0.96,
                snippet: 'Pass \x60response_mime_type\x60 and [the official guide](https://ai.google.dev/gemini-api/docs/structured-output) or [bad link](javascript:alert(1)).\n\n\x60\x60\x60python\nfrom google import genai\nclient = genai.Client()\n\x60\x60\x60',
              },
              {
                title: 'Untrusted URL check',
                chunk_id: 'guides/security.md#links',
                url: 'javascript:alert(2)',
                source: 'gemini-api-guides',
                snippet: 'Safe text with [data link](data:text/html,<script>alert(3)</script>) stripped.',
              },
            ],
          };
          const mcpResult = {
            content: [{ type: 'text', text: JSON.stringify(docsPayload) }],
          };
          const envelope = {
            schema: 'world/connector-output/v1',
            connector: 'docs',
            connector_sha256: 'sha256:dddd1111eeee2222ffff33334444555566667777888899990000aaaabbbbcccc',
            tool: body.tool || 'gemini_search_docs',
            mode: 'read',
            truth: 'CLAIMED',
            request_sha256: 'sha256:1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef',
            response_sha256: 'sha256:fedcba0987654321fedcba0987654321fedcba0987654321fedcba0987654321',
            duration_ms: 88,
            result: mcpResult,
          };
          return {
            ok: true,
            status: 200,
            json: async () => ({
              schema: 'world/surface-app-connector-call/v1',
              connector: 'docs',
              tool: body.tool || 'gemini_search_docs',
              mode: 'read',
              truth: 'CLAIMED',
              run_ref: 'app-run:docs/run-1700000004-doc123/output.json',
              response: JSON.stringify(mcpResult),
              run: {
                schema: 'world/app-run/v1',
                id: 'run-1700000004-doc123',
                app: 'docs',
                action: body.tool || 'gemini_search_docs',
                status: 'ok',
                duration_ms: 88,
                outputs: [
                  {
                    name: 'output.json',
                    sha256: '1122334455667788112233445566778811223344556677881122334455667788',
                    download_url: '/surface/app-runs/blob?app=docs&run=run-1700000004-doc123&file=output.json&download=1',
                  },
                  {
                    name: 'output.md',
                    sha256: '9988776655443322998877665544332299887766554433229988776655443322',
                    download_url: '/surface/app-runs/blob?app=docs&run=run-1700000004-doc123&file=output.md&download=1',
                  },
                ],
                preview_json: JSON.stringify(envelope, null, 2),
              },
            }),
          };
        }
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
              action: 'execute_sql',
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
  assert.ok(inst.panel.findById('mcpw-setup-pre').textContent.includes('connector setup bigquery'));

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
  assert.equal(callReqs[0].body.tool, 'execute_sql');
  assert.equal(inst.panel.findById('mcpw-output-section').hidden, false, 'output section must render');
  assert.ok(inst.panel.findById('mcpw-copy-ref-btn').textContent.includes('app-run:bigquery/run-1700000001-123456/output.json'));
  assert.ok(inst.panel.findById('mcpw-output-slot').findAll(n => n.tagName === 'TABLE').length === 1, 'tabular JSON rows should render as clean table');

  // --- Flow C: Sentry (search_issues, Sentry-Bearer, organizationSlug + projectSlugOrId, no project/level args) ---
  appsSpace.dataset.activeApp = 'sentry';
  inst.mountIntoAppsSpace();
  await new Promise(r => setImmediate(r));
  assert.ok(inst.panel.findById('mcpw-sentry-org'), 'Sentry org input must render');
  assert.ok(inst.panel.findById('mcpw-sentry-project'), 'Sentry project input must render');
  assert.ok(inst.panel.findById('mcpw-sentry-level'), 'Sentry level select must render');
  assert.ok(inst.panel.findById('mcpw-sentry-query'), 'Sentry query input must render');
  assert.equal(setupCard.hidden, false, 'Sentry setup card must appear when uninstalled');
  await inst.handlePlanClick();
  const sentryPlanCall = fetchLog.filter(f => f.url === '/surface/apps/run-ail' && f.body.app === 'sentry');
  assert.equal(sentryPlanCall.length, 1);
  assert.equal(sentryPlanCall[0].body.action, 'triage_plan');

  // Regression: Sentry request builder must call search_issues with organizationSlug/projectSlugOrId/query/limit, NEVER project or level.
  const sentryReq = api.buildConnectorCallRequest('sentry', {
    org: 'sunholo',
    project: 'ailang-world',
    level: 'fatal',
    query: 'is:unresolved',
  }, { plan: { tool: 'search_issues', organizationSlug: 'sunholo', projectSlugOrId: 'ailang-world', level: 'fatal', query: 'level:fatal is:unresolved', limit: 25 } });
  assert.equal(sentryReq.tool, 'search_issues');
  assert.equal(sentryReq.args.organizationSlug, 'sunholo');
  assert.equal(sentryReq.args.projectSlugOrId, 'ailang-world');
  assert.equal(sentryReq.args.query, 'level:fatal is:unresolved');
  assert.equal(sentryReq.args.limit, 25);
  assert.equal('project' in sentryReq.args, false, 'Sentry search_issues must never send unknown arg project');
  assert.equal('level' in sentryReq.args, false, 'Sentry search_issues must never send unknown arg level');

  // Regression: connectorStatusInfo reports Not set up on placeholder issues, shows secret source, and separates live verification.
  const phStatus = api.connectorStatusInfo({
    name: 'bigquery',
    installed: true,
    ready: false,
    readiness_status: 'not_set_up',
    secret_status: 'not_set_up',
    issues: [{ field: 'env.BIGQUERY_PROJECT', kind: 'placeholder', message: 'env.BIGQUERY_PROJECT still has a placeholder value' }],
  });
  assert.equal(phStatus.ready, false);
  assert.equal(phStatus.label, 'Not set up');
  assert.ok(phStatus.detail.includes('env.BIGQUERY_PROJECT'));

  const unverifiedOp = api.connectorStatusInfo({
    name: 'sentry',
    installed: true,
    ready: true,
    readiness_status: 'ready',
    secret_status: 'ready',
    secret_source: '1password',
    verified_live: false,
  });
  assert.equal(unverifiedOp.ready, true);
  assert.equal(unverifiedOp.label, 'Ready · Unverified');
  assert.ok(unverifiedOp.detail.includes('1password'));
  assert.ok(unverifiedOp.detail.includes('Not yet verified live'));

  const verifiedOp = api.connectorStatusInfo({
    name: 'sentry',
    installed: true,
    ready: true,
    readiness_status: 'ready',
    secret_status: 'ready',
    secret_source: '1password',
    verified_live: true,
    verified_at: '2026-12-26T22:00:00Z',
  });
  assert.equal(verifiedOp.ready, true);
  assert.equal(verifiedOp.label, 'Ready · Verified');
  assert.ok(verifiedOp.detail.includes('2026-12-26 22:00Z'));

  // --- Flow D: Confined Browser ---
  appsSpace.dataset.activeApp = 'browser';
  inst.mountIntoAppsSpace();
  await new Promise(r => setImmediate(r));
  assert.ok(inst.panel.findById('mcpw-browser-url'), 'Browser URL input must render');
  await inst.handlePlanClick();
  const browserPlanCall = fetchLog.filter(f => f.url === '/surface/apps/run-ail' && f.body.app === 'browser');
  assert.equal(browserPlanCall.length, 1);
  assert.equal(browserPlanCall[0].body.action, 'browse_plan');

  Object.assign(connectorsFixture.find(c => c.name === 'browser'), { installed: true, ready: true, readiness_status: 'ready' });
  await inst.loadConnectors();
  // Allowed domains are listed; a blocked address offers Allow domain, shows the exact
  // entries before the Passkey, then retries by itself.
  assert.ok(inst.panel.findById('mcpw-browser-domains').allText().includes('localhost'), 'allowed domains are visible');
  assert.equal(inst.panel.findById('mcpw-browser-allow-card').hidden, true);
  const urlInput = inst.panel.findById('mcpw-browser-url');
  urlInput.value = 'www.sunholo.com';
  await urlInput.dispatch('input');
  await inst.handleRunSubmit();
  const card = () => inst.panel.findById('mcpw-browser-allow-card');
  assert.equal(card().hidden, false, 'a blocked host opens the Allow domain card');
  assert.ok(card().allText().includes('www.sunholo.com'));
  const wild = inst.panel.findById('mcpw-browser-allow-wildcard');
  wild.checked = true;
  await wild.dispatch('change');
  await inst.panel.findById('mcpw-browser-allow-go').dispatch('click');
  assert.ok(card().allText().includes('*.sunholo.com'), 'the exact entries are shown before approval');
  assert.equal(allowCalls.length, 1);
  assert.deepEqual([allowCalls[0].action, allowCalls[0].domain, allowCalls[0].wildcard], ['prepare', 'www.sunholo.com', true]);
  const captures = () => fetchLog.filter(f => f.url === '/surface/apps/connectors/call' && f.body.connector === 'browser').length;
  const before = captures();
  await inst.panel.findById('mcpw-browser-allow-go').dispatch('click');
  assert.equal(allowCalls.length, 2);
  assert.equal(allowCalls[1].action, 'confirm');
  assert.equal(allowCalls[1].challenge, 'cd'.repeat(32));
  assert.ok(allowCalls[1].webauthn.response.signature, 'the Passkey assertion is sent');
  assert.equal(captures(), before + 1, 'the blocked address is retried once');
  assert.equal(card().hidden, true);
  assert.ok(inst.panel.findById('mcpw-browser-domains').allText().includes('*.sunholo.com'), 'the list refreshes');
  const shots = inst.panel.findAll(n => n.tagName === 'IMG' && n.className === 'mcpw-browser-shot');
  assert.equal(shots.length, 1, 'the screenshot renders');
  const tree = inst.panel.findById('mcpw-a11y-tree');
  assert.ok(tree && tree.allText().includes('Welcome'), 'beside the accessibility tree');
  const nav = inst.panel.findAll(n => n.getAttribute('data-nav-href') === 'https://www.sunholo.com/blog')[0];
  assert.ok(nav, 'links can be opened');
  await nav.dispatch('click');
  await new Promise(r => setImmediate(r));
  assert.equal(inst.panel.findById('mcpw-browser-url').value, 'https://www.sunholo.com/blog');
  // A Passkey enrolled elsewhere is refused with where to go, and nothing is confirmed.
  passkeyOrigin = 'http://127.0.0.1:9';
  await inst.panel.findById('mcpw-browser-allow-open').dispatch('click');
  await inst.panel.findById('mcpw-browser-allow-go').dispatch('click');
  await inst.panel.findById('mcpw-browser-allow-go').dispatch('click');
  assert.ok(card().allText().includes('http://127.0.0.1:9'), card().allText());
  assert.equal(allowCalls.filter(c => c.action === 'confirm').length, 1);

  // World.app cannot show a Passkey prompt: it opens the request in the system browser and
  // waits. Enter in the domain box reviews the domain; a pasted address names its host.
  passkeyOrigin = 'http://localhost:7644';
  fakeWin.navigator.userAgent = 'AppleWebKit WorldApp/0.1';
  fakeWin.setTimeout = (fn) => { setImmediate(fn); return 1; };
  browserDomains = ['localhost'];
  await inst.panel.findById('mcpw-browser-allow-open').dispatch('click');
  const box = inst.panel.findById('mcpw-browser-allow-domain');
  box.value = 'https://sunholo.com/blog';
  await box.dispatch('input');
  const wild2 = inst.panel.findById('mcpw-browser-allow-wildcard');
  wild2.checked = true;
  await wild2.dispatch('change');
  const runsBefore = captures();
  await box.dispatch('keydown', { key: 'Enter' });
  assert.equal(allowCalls.at(-1).domain, 'sunholo.com');
  assert.equal(captures(), runsBefore, 'Enter does not submit the address bar');
  const confirms = () => allowCalls.filter(c => c.action === 'confirm').length;
  const confirmsBefore = confirms();
  const waiting = inst.panel.findById('mcpw-browser-allow-go').dispatch('click');
  assert.equal(fakeWin.location.href, 'http://localhost:7644/surface?allow_domain=sunholo.com&subdomains=1&world_open_browser=1#apps/browser');
  assert.ok(card().allText().includes('Opened in your browser'));
  await new Promise(r => setImmediate(r));
  browserDomains = ['localhost', 'sunholo.com', '*.sunholo.com'];
  await waiting;
  assert.equal(card().hidden, true, 'the app notices the approval');
  assert.equal(confirms(), confirmsBefore, 'the app itself never signs');

  // That link opens the card already reviewed in the browser, and approves nothing by itself.
  fakeWin.navigator.userAgent = 'Chrome';
  fakeWin.location.search = '?allow_domain=example.com&subdomains=1';
  let cleaned = '';
  fakeWin.history = { replaceState: (_s, _t, url) => { cleaned = url; } };
  appsSpace.dataset.activeApp = 'bigquery';
  inst.mountIntoAppsSpace();
  appsSpace.dataset.activeApp = 'browser';
  inst.mountIntoAppsSpace();
  for (let i = 0; i < 5; i++) await new Promise(r => setImmediate(r));
  assert.deepEqual([allowCalls.at(-1).action, allowCalls.at(-1).domain, allowCalls.at(-1).wildcard], ['prepare', 'example.com', true]);
  assert.equal(inst.panel.findById('mcpw-browser-allow-go').textContent, 'Approve with Passkey');
  assert.equal(confirms(), confirmsBefore);
  assert.equal(cleaned, '/surface#apps/browser');
  fakeWin.location.search = '';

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

  // --- Flow F: Email Archive structured email_search renderer + collapsible provenance footer ---
  appsSpace.dataset.activeApp = 'email';
  inst.mountIntoAppsSpace();
  await new Promise(r => setImmediate(r));
  await inst.handleRunSubmit();

  const emailSlot = inst.panel.findById('mcpw-output-slot');
  const emailTables = emailSlot.findAll(n => n.tagName === 'TABLE' && n.className.includes('mcpw-email-table'));
  assert.equal(emailTables.length, 1, 'email_search should render a structured Email Archive table');
  const thLabels = emailTables[0].findAll(n => n.tagName === 'TH').map(n => n.textContent);
  assert.deepEqual(thLabels, ['Date', 'Sender', 'Subject', 'Snippet', 'ID'], 'Email Archive table must display Date, Sender, Subject, Snippet, ID columns');
  const emailRows = emailTables[0].findAll(n => n.tagName === 'TR' && n.className.includes('mcpw-email-row'));
  assert.equal(emailRows.length, 2, 'Email Archive table should render both matched messages');
  assert.equal(emailSlot.findAll(n => n.tagName === 'SCRIPT').length, 0, 'Email Archive table must never inject script tags');
  const row0Text = emailRows[0].allText();
  assert.ok(row0Text.includes('2026-12-20 14:35'), 'formatted ISO date should appear in row 0: ' + row0Text);
  assert.ok(row0Text.includes('Alice <alice@example.com>'), 'sender should appear in row 0');
  assert.ok(row0Text.includes('AILANG World roadmap'), 'subject should appear in row 0');
  assert.ok(row0Text.includes('provenance digests'), 'snippet should appear in row 0');
  assert.ok(row0Text.includes('msg-001@mail.example'), 'message id should appear in row 0');
  const row1Text = emailRows[1].allText();
  assert.ok(row1Text.includes('Bob <bob@example.com>'), 'object sender should format cleanly in row 1: ' + row1Text);
  assert.ok(row1Text.includes('msg-002@mail.example'), 'message_id alias should appear in row 1');

  const provDetails = emailSlot.findAll(n => n.tagName === 'DETAILS' && n.className.includes('mcpw-prov-footer'));
  assert.equal(provDetails.length, 1, 'Email Archive output must include a collapsible provenance footer');
  assert.equal(provDetails[0].getAttribute('open'), null, 'provenance footer must be collapsed by default');
  const provText = provDetails[0].allText();
  assert.ok(provText.includes('world/connector-output/v1'), 'provenance footer must show schema');
  assert.ok(provText.includes('CLAIMED'), 'provenance footer must show truth badge');
  assert.ok(provText.includes('sha256:aaaa1111bbbb2222'), 'provenance footer must include connector_sha256');
  assert.ok(provText.includes('sha256:1111222233334444'), 'provenance footer must include request_sha256');
  assert.ok(provText.includes('sha256:9999888877776666'), 'provenance footer must include response_sha256');
  assert.ok(provText.includes('sha256:0123456789abcdef'), 'provenance footer must include normalized output_sha256');

  // Toggle Raw JSON view and back to Table view
  const toggleBtn = inst.panel.findAll(n => n.tagName === 'BUTTON' && n.textContent === 'Raw JSON')[0];
  assert.ok(toggleBtn && !toggleBtn.hidden, 'Raw JSON toggle button must be visible for email_search');
  await toggleBtn.dispatch('click');
  assert.equal(emailSlot.findAll(n => n.tagName === 'PRE' && n.className.includes('mcpw-output-pre')).length, 1, 'Raw JSON mode must show preformatted output');
  assert.equal(emailSlot.findAll(n => n.tagName === 'DETAILS' && n.className.includes('mcpw-prov-footer')).length, 1, 'Provenance footer should remain available in Raw JSON mode');
  assert.equal(toggleBtn.textContent, 'Table view', 'toggle button should offer switching back to Table view');
  await toggleBtn.dispatch('click');
  assert.equal(emailSlot.findAll(n => n.tagName === 'TABLE' && n.className.includes('mcpw-email-table')).length, 1, 'switching back must restore Email Archive table');

  // Select a recorded email run whose preview_json uses result_text plain-text format
  const textEnv = {
    schema: 'world/connector-output/v1',
    connector: 'email',
    connector_sha256: 'sha256:deadbeef0000111122223333444455556666777788889999aaaabbbbccccdddd',
    tool: 'email_search',
    mode: 'read',
    truth: 'CLAIMED',
    request_sha256: 'sha256:req1234567890abcdef',
    response_sha256: 'sha256:resp1234567890abcdef',
    duration_ms: 91,
    result_text: [
      'Found 2 matches for "invoice renewal":',
      '',
      '1. [2026-12-18] Carol <carol@vendor.io> — Q4 Invoice Renewal (id: eml-901)',
      '   Attached is the updated renewal schedule for Q4.',
      '',
      '2. [2026-12-17] Dan <dan@vendor.io> — Re: Q4 Invoice Renewal (id: eml-902)',
      '   Signed copy archived in MailMate.',
    ].join('\n'),
  };
  inst.selectRun({
    id: 'run-1700000003-fedcba',
    app: 'email',
    action: 'email_search',
    status: 'ok',
    created_at: '2026-12-26T16:10:00Z',
    duration_ms: 91,
    outputs: [{ name: 'output.json', sha256: 'abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789', download_url: '/surface/app-runs/blob?app=email&run=run-1700000003-fedcba&file=output.json&download=1' }],
    preview_json: JSON.stringify(textEnv, null, 2),
  });
  const textRows = emailSlot.findAll(n => n.tagName === 'TR' && n.className.includes('mcpw-email-row'));
  assert.equal(textRows.length, 2, 'result_text email_search output must parse into structured rows');
  assert.ok(textRows[0].allText().includes('Carol <carol@vendor.io>'), 'parsed text sender must render');
  assert.ok(textRows[0].allText().includes('Q4 Invoice Renewal'), 'parsed text subject must render');
  assert.ok(textRows[0].allText().includes('eml-901'), 'parsed text id must render');
  assert.ok(emailSlot.allText().includes('sha256:resp1234567890abcdef'), 'selected run provenance digest must render');

  // Pure unit checks for additional email_search text/JSON shapes & truncated provenance recovery
  const emptyEmail = api.extractEmailSearchResults(JSON.stringify({
    schema: 'world/connector-output/v1',
    connector: 'email',
    tool: 'email_search',
    result: { content: [{ type: 'text', text: JSON.stringify({ query: 'nonexistent', results: [] }) }] },
  }));
  assert.ok(emptyEmail && Array.isArray(emptyEmail.items) && emptyEmail.items.length === 0, 'empty email_search payload should return structured empty result');
  const emptyHost = new FakeNode('div');
  api.renderEmailResultsToDOM(emptyHost, emptyEmail, fakeDoc);
  assert.ok(emptyHost.allText().includes('No matching messages'), 'empty email_search should render calm empty message');

  const kvTextParsed = api.extractEmailSearchResults({
    schema: 'world/connector-output/v1',
    connector: 'email',
    tool: 'email_search',
    result: {
      content: [{
        type: 'text',
        text: 'Date: 2026-12-15 10:00\nFrom: Eve <eve@example.org>\nSubject: Audit Digest\nSnippet: All checks green.\nID: msg-777\n',
      }],
    },
  });
  assert.ok(kvTextParsed && kvTextParsed.items.length === 1, 'labeled key-value email block should parse');
  assert.equal(kvTextParsed.items[0].id, 'msg-777');
  assert.equal(kvTextParsed.items[0].sender, 'Eve <eve@example.org>');

  const mdTableParsed = api.extractEmailSearchResults({
    schema: 'world/connector-output/v1',
    connector: 'email',
    tool: 'email_query',
    result_text: '| Date | From | Subject | Snippet | ID |\n| --- | --- | --- | --- | --- |\n| 2026-12-14 | Frank | Status | Ready to ship | m-42 |\n',
  });
  assert.ok(mdTableParsed && mdTableParsed.items.length === 1 && mdTableParsed.items[0].id === 'm-42', 'markdown table email output should parse');

  // Real eparse MCP format: JSON-quoted content[0].text with box-drawing │ rows + message:// IDs
  const liveEparseText = [
    'Top 2 for: ailang',
    '──────────────────────────────────────────',
    '0.16667  │  meaning  │  2026-12-05  │  m@sunholo.com  │  Would an AILANG performance perform here?',
    '      message://%3C22D61A70@sunholo.com%3E',
    '      links: https://example.com/ailang',
    '0.15000  │  words  │  2026-05-09  │  notifications@github.com  │  PR #7 eval hardening',
    '      message://%3Cpr-7@github.com%3E',
  ].join('\n');
  const eparseParsed = api.extractEmailSearchResults({
    schema: 'world/connector-output/v1',
    connector: 'email',
    tool: 'email_search',
    result: { content: [{ type: 'text', text: JSON.stringify(liveEparseText) }] },
  });
  assert.ok(eparseParsed && eparseParsed.items.length === 2, 'live eparse JSON-quoted box-drawing rows must parse');
  assert.equal(eparseParsed.query, 'ailang');
  assert.equal(eparseParsed.items[0].date, '2026-12-05');
  assert.equal(eparseParsed.items[0].sender, 'm@sunholo.com');
  assert.equal(eparseParsed.items[0].subject, 'Would an AILANG performance perform here?');
  assert.equal(eparseParsed.items[0].id, '22D61A70@sunholo.com');
  assert.ok(eparseParsed.items[0].snippet.includes('https://example.com/ailang'));
  assert.equal(eparseParsed.items[0].mailbox, 'meaning');
  assert.equal(api.formatPrettyOutput({ content: [{ type: 'text', text: JSON.stringify('Archive statistics\nMessages: 89527') }] }), 'Archive statistics\nMessages: 89527', 'formatPrettyOutput must unwrap JSON-quoted MCP text');

  const truncatedPreview = '{"schema":"world/connector-output/v1","connector":"email","connector_sha256":"sha256:c0ffee","tool":"email_search","mode":"read","truth":"CLAIMED","request_sha256":"sha256:req999","response_sha256":"sha256:resp888","duration_ms":210,"result":{"results":[{"id":"1"';
  const recoveredProv = api.extractConnectorProvenance(truncatedPreview, {});
  assert.ok(recoveredProv, 'truncated world/connector-output/v1 preview_json must still yield provenance');
  assert.equal(recoveredProv.schema, 'world/connector-output/v1');
  assert.equal(recoveredProv.truth, 'CLAIMED');
  assert.equal(recoveredProv.connector_sha256, 'sha256:c0ffee');
  assert.equal(recoveredProv.request_sha256, 'sha256:req999');
  assert.equal(recoveredProv.response_sha256, 'sha256:resp888');
  assert.equal(recoveredProv.duration_ms, 210);

  // --- Flow G: Gemini & Dev Docs readable reader, copyable code/chunk IDs, safe links, Studio Markdown ---
  appsSpace.dataset.activeApp = 'docs';
  inst.mountIntoAppsSpace();
  await new Promise(r => setImmediate(r));
  await inst.handleRunSubmit();

  const docsSlot = inst.panel.findById('mcpw-output-slot');
  const docsCards = docsSlot.findAll(n => n.className.split(' ').includes('mcpw-docs-card'));
  assert.equal(docsCards.length, 2, 'gemini_search_docs must render scannable doc cards');
  assert.equal(docsSlot.findAll(n => n.tagName === 'SCRIPT').length, 0, 'Docs renderer must never inject script tags');

  // Clickable safe source links ONLY; untrusted javascript:/data: links must NEVER become <a> elements
  const docsLinks = docsSlot.findAll(n => n.tagName === 'A');
  assert.ok(docsLinks.length >= 2, 'safe https source and inline links must render as clickable <a> elements');
  for (const a of docsLinks) {
    const href = a.getAttribute('href') || '';
    assert.ok(/^https:\/\//.test(href), 'every docs link must be safe https:// URL, got: ' + href);
    assert.equal(a.getAttribute('target'), '_blank', 'docs links must open in new tab');
    assert.equal(a.getAttribute('rel'), 'noopener noreferrer', 'docs links must set noopener noreferrer');
  }
  assert.equal(docsLinks.some(a => /javascript:|data:/i.test(a.getAttribute('href') || '')), false, 'unsafe URLs must never render as clickable links');
  assert.ok(docsCards[1].allText().includes('data link'), 'stripped unsafe markdown link label should remain readable as plain text');

  // Chunk ID pills & copy button
  const chunkPills = docsSlot.findAll(n => n.className.split(' ').includes('mcpw-docs-chunk-pill'));
  assert.equal(chunkPills.length, 2, 'each doc hit must display its chunk_id pill');
  assert.equal(chunkPills[0].textContent, 'guides/structured-output.md#json-schema');
  const copyIdBtns = docsSlot.findAll(n => n.tagName === 'BUTTON' && n.className.split(' ').includes('mcpw-docs-copy-btn'));
  assert.equal(copyIdBtns.length, 2, 'chunk IDs should have copy buttons');
  copiedTexts.length = 0;
  await copyIdBtns[0].dispatch('click');
  assert.equal(copiedTexts[0], 'guides/structured-output.md#json-schema', 'Copy ID must copy exact chunk_id');

  // Copyable code blocks
  const codeBlocks = docsSlot.findAll(n => n.className.includes('mcpw-code-block'));
  assert.equal(codeBlocks.length, 1, 'fenced code block in doc snippet must render as copyable code block');
  assert.ok(codeBlocks[0].allText().includes('python'), 'code block header should show language');
  const copyCodeBtn = codeBlocks[0].findAll(n => n.tagName === 'BUTTON' && n.className.includes('mcpw-copy-code-btn'))[0];
  assert.ok(copyCodeBtn, 'code block must include a Copy button');
  copiedTexts.length = 0;
  await copyCodeBtn.dispatch('click');
  assert.ok(copiedTexts[0] && copiedTexts[0].includes('client = genai.Client()'), 'Copy code button must copy exact code snippet');

  // Collapsible provenance footer (reused from Email Archive)
  const docsProv = docsSlot.findAll(n => n.tagName === 'DETAILS' && n.className.includes('mcpw-prov-footer'));
  assert.equal(docsProv.length, 1, 'Docs output must reuse the collapsible provenance footer');
  assert.equal(docsProv[0].getAttribute('open'), null, 'Docs provenance footer must be collapsed by default');
  assert.ok(docsProv[0].allText().includes('world/connector-output/v1'));
  assert.ok(docsProv[0].allText().includes('sha256:fedcba0987654321'));

  // Open in Studio hands over output.md (structured Markdown) instead of raw output.json
  openedRef = '';
  const docsStudioBtn = inst.panel.findById('mcpw-open-studio-btn');
  assert.ok(docsStudioBtn && !docsStudioBtn.hidden, 'Open in Studio button must be visible for docs runs');
  await docsStudioBtn.dispatch('click');
  assert.equal(openedRef, 'app-run:docs/run-1700000004-doc123/output.md', 'Open in Studio for docs must open structured Markdown artifact');

  // Raw JSON toggle shows raw world/connector-output/v1 JSON and switches back to Formatted view
  const docsToggleBtn = inst.panel.findAll(n => n.tagName === 'BUTTON' && n.textContent === 'Raw JSON')[0];
  assert.ok(docsToggleBtn && !docsToggleBtn.hidden, 'Raw JSON toggle must be visible for docs');
  await docsToggleBtn.dispatch('click');
  const rawPres = docsSlot.findAll(n => n.tagName === 'PRE' && n.className.includes('mcpw-output-pre'));
  assert.equal(rawPres.length, 1, 'Raw JSON view must show preformatted JSON');
  assert.ok(rawPres[0].textContent.includes('world/connector-output/v1'), 'Raw JSON view must show original connector envelope');
  assert.equal(docsSlot.findAll(n => n.tagName === 'DETAILS' && n.className.includes('mcpw-prov-footer')).length, 1, 'Provenance footer remains visible in Raw JSON mode');
  assert.equal(docsToggleBtn.textContent, 'Formatted view', 'Toggle should offer returning to Formatted view');
  await docsToggleBtn.dispatch('click');
  assert.equal(docsSlot.findAll(n => n.className.split(' ').includes('mcpw-docs-card')).length, 2, 'Switching back restores docs cards');

  // gemini_get_doc recorded run renders full single-document article view
  const getDocEnv = {
    schema: 'world/connector-output/v1',
    connector: 'docs',
    connector_sha256: 'sha256:dddd1111',
    tool: 'gemini_get_doc',
    mode: 'read',
    truth: 'CLAIMED',
    request_sha256: 'sha256:reqget1',
    response_sha256: 'sha256:respget2',
    duration_ms: 45,
    result: {
      content: [{
        type: 'text',
        text: JSON.stringify({
          chunk_id: 'guides/retries.md#backoff-strategy',
          title: 'Backoff Strategy',
          url: 'https://ai.google.dev/gemini-api/docs/retries',
          source: 'gemini-api-guides',
          content: '### Exponential backoff\n\nRetry with jitter.\n\n\x60\x60\x60go\nbackoff := time.Second\n\x60\x60\x60',
        }),
      }],
    },
  };
  inst.selectRun({
    id: 'run-1700000005-getdoc',
    app: 'docs',
    action: 'gemini_get_doc',
    status: 'ok',
    created_at: '2026-12-26T17:00:00Z',
    duration_ms: 45,
    outputs: [
      { name: 'output.json', sha256: 'aaaabbbb', download_url: '/surface/app-runs/blob?app=docs&run=run-1700000005-getdoc&file=output.json&download=1' },
      { name: 'output.md', sha256: 'ccccdddd', download_url: '/surface/app-runs/blob?app=docs&run=run-1700000005-getdoc&file=output.md&download=1' },
    ],
    preview_json: JSON.stringify(getDocEnv, null, 2),
  });
  assert.equal(docsSlot.findAll(n => n.className.split(' ').includes('mcpw-docs-article')).length, 1, 'gemini_get_doc must render single-doc article view');
  assert.ok(docsSlot.allText().includes('Backoff Strategy'), 'gemini_get_doc title must render');
  assert.equal(docsSlot.findAll(n => n.className.includes('mcpw-code-block')).length, 1, 'gemini_get_doc code block must be copyable');
  assert.ok(docsSlot.allText().includes('guides/retries.md#backoff-strategy'), 'gemini_get_doc chunk_id must render');

  // Pure unit tests for docs URL sanitizer, empty results, malformed/truncated payloads, and Studio Markdown
  assert.equal(api.safeExternalDocHref('https://ai.google.dev/gemini-api/docs'), 'https://ai.google.dev/gemini-api/docs');
  assert.equal(api.safeExternalDocHref('javascript:alert(1)'), '');
  assert.equal(api.safeExternalDocHref('data:text/html,<h1>x</h1>'), '');
  assert.equal(api.safeExternalDocHref('vbscript:msgbox(1)'), '');
  assert.equal(api.safeExternalDocHref('//evil.example/x'), '');
  assert.equal(api.safeExternalDocHref('file:///etc/passwd'), '');

  const emptyDocs = api.extractDocsResults(JSON.stringify({
    schema: 'world/connector-output/v1',
    connector: 'docs',
    tool: 'gemini_search_docs',
    result: { content: [{ type: 'text', text: JSON.stringify({ query: 'nothing', results: [] }) }] },
  }));
  assert.equal(emptyDocs.items.length, 0);
  const emptyDocsHost = new FakeNode('div');
  api.renderDocsResultsToDOM(emptyDocsHost, emptyDocs, fakeDoc, fakeWin);
  assert.ok(emptyDocsHost.allText().includes('No matching documentation found'), 'empty docs results should render calm empty message');

  const malformedDocs = api.extractDocsResults('{"schema":"world/connector-output/v1","connector":"docs","tool":"gemini_search_docs","truth":"CLAIMED","response_sha256":"sha256:trunc999","result":{"content":[{"type":"text","text":"### Partial Guide\\nRecovered paragraph');
  assert.equal(malformedDocs.truncated, true, 'truncated connector envelope must flag truncated');
  assert.equal(malformedDocs.malformed, true, 'truncated connector envelope must flag malformed');
  const truncHost = new FakeNode('div');
  api.renderDocsResultsToDOM(truncHost, malformedDocs, fakeDoc, fakeWin);
  assert.ok(truncHost.findAll(n => n.className.split(' ').includes('mcpw-docs-warn')).length === 1, 'truncated payload must display calm warning banner');
  assert.ok(truncHost.allText().includes('Partial Guide'), 'truncated payload should recover readable text when available');

  const garbageDocs = api.extractDocsResults('{not valid json at all');
  assert.equal(garbageDocs.malformed, true);
  const garbageHost = new FakeNode('div');
  api.renderDocsResultsToDOM(garbageHost, garbageDocs, fakeDoc, fakeWin);
  assert.equal(garbageHost.findAll(n => n.className.split(' ').includes('mcpw-docs-warn')).length, 1, 'malformed JSON must show warning banner without throwing');

  // Google Analytics (GA4) request builders & form mount
  const gaAil = api.buildAILRequest('analytics', {
    tool: 'run_report',
    propertyId: 'properties/123456789',
    startDate: '30daysAgo',
    endDate: 'today',
    metrics: 'activeUsers, sessions',
    dimensions: 'pagePath, country',
    limit: 50,
  });
  assert.deepEqual(gaAil, {
    app: 'analytics',
    action: 'report_plan',
    params: {
      tool: 'run_report',
      property_id: 'properties/123456789',
      start_date: '30daysAgo',
      end_date: 'today',
      metrics: ['activeUsers', 'sessions'],
      dimensions: ['pagePath', 'country'],
      limit: 50,
    },
  });
  const gaCall = api.buildConnectorCallRequest('analytics', {
    tool: 'run_report',
    propertyId: 'properties/123456789',
    startDate: '30daysAgo',
    endDate: 'today',
    metrics: 'activeUsers, sessions',
    dimensions: 'pagePath',
    limit: 50,
  }, { plan: { tool: 'run_report', property_id: '123456789', start_date: '30daysAgo', end_date: 'today', metrics: ['activeUsers', 'sessions'], dimensions: ['pagePath'], limit: 50 } });
  assert.deepEqual(gaCall, {
    connector: 'analytics',
    tool: 'run_report',
    args: {
      property_id: '123456789',
      date_ranges: [{ start_date: '30daysAgo', end_date: 'today' }],
      dimensions: ['pagePath'],
      metrics: ['activeUsers', 'sessions'],
      limit: 50,
    },
  });
  assert.deepEqual(api.buildConnectorCallRequest('analytics', { tool: 'get_account_summaries' }, null), {
    connector: 'analytics',
    tool: 'get_account_summaries',
    args: {},
  });
  assert.deepEqual(api.buildConnectorCallRequest('analytics', { tool: 'get_property_details', propertyId: 'properties/401234567' }, null), {
    connector: 'analytics',
    tool: 'get_property_details',
    args: { property_id: '401234567' },
  });
  assert.deepEqual(api.buildConnectorCallRequest('analytics', {
    tool: 'run_realtime_report',
    propertyId: '401234567',
    metrics: 'activeUsers',
    dimensions: 'city',
    limit: 25,
  }, null), {
    connector: 'analytics',
    tool: 'run_realtime_report',
    args: {
      property_id: '401234567',
      dimensions: ['city'],
      metrics: ['activeUsers'],
      limit: 25,
    },
  });
  inst.activateApp('analytics');
  assert.ok(inst.panel.findById('mcpw-ga-tool'), 'analytics tool selector must mount');
  assert.ok(inst.panel.findById('mcpw-ga-property'), 'analytics property input must mount');
  assert.ok(inst.panel.findById('mcpw-ga-metrics'), 'analytics metrics input must mount');
  assert.ok(inst.panel.findById('mcpw-ga-dimensions'), 'analytics dimensions input must mount');

  // Blender Studio request builders, form mount, and .png/.glb artifact rendering
  assert.equal(api.isSupportedMCPApp('blender'), true, 'blender must be a supported MCP app');
  const blAil = api.buildAILRequest('blender', {
    tool: 'render_scene',
    engine: 'CYCLES',
    width: 1280,
    height: 720,
    samples: 64,
    outputName: 'hero.png',
  });
  assert.deepEqual(blAil, {
    app: 'blender',
    action: 'scene_plan',
    params: {
      tool: 'render_scene',
      object_name: '',
      max_size: 800,
      engine: 'CYCLES',
      width: 1280,
      height: 720,
      samples: 64,
      output_name: 'hero.png',
    },
  });
  assert.deepEqual(api.buildConnectorCallRequest('blender', { tool: 'get_scene_info' }, null), {
    connector: 'blender',
    tool: 'get_scene_info',
    args: {},
  });
  assert.deepEqual(api.buildConnectorCallRequest('blender', { tool: 'get_object_info', objectName: 'Hero_Mesh' }, null), {
    connector: 'blender',
    tool: 'get_object_info',
    args: { object_name: 'Hero_Mesh' },
  });
  assert.deepEqual(api.buildConnectorCallRequest('blender', { tool: 'get_viewport_screenshot', maxSize: 1024 }, null), {
    connector: 'blender',
    tool: 'get_viewport_screenshot',
    args: { max_size: 1024 },
  });
  assert.deepEqual(api.buildConnectorCallRequest('blender', {
    tool: 'export_glb',
    objectName: 'Hero_Mesh',
    outputName: 'hero.glb',
  }, { plan: { tool: 'export_glb', object_name: 'Hero_Mesh', output_name: 'hero.glb' } }), {
    connector: 'blender',
    tool: 'export_glb',
    args: { object_name: 'Hero_Mesh', output_name: 'hero.glb' },
  });

  inst.activateApp('blender');
  assert.ok(inst.panel.findById('mcpw-blender-tool'), 'blender tool selector must mount');
  assert.ok(inst.panel.findById('mcpw-blender-object'), 'blender object input must mount');
  assert.ok(inst.panel.findById('mcpw-blender-output'), 'blender output input must mount');
  assert.ok(inst.panel.findById('mcpw-blender-engine'), 'blender engine selector must mount');

  // Selecting a historical Blender run renders inline .png blob preview and 1-click .glb download chip
  inst.selectRun({
    id: 'run-1700000999-aabbcc',
    app: 'blender',
    action: 'render_scene',
    status: 'ok',
    created_at: '2026-12-30T10:00:00Z',
    duration_ms: 410,
    preview_json: '{"schema":"world/connector-output/v1","connector":"blender","tool":"render_scene","truth":"CLAIMED"}',
    outputs: [
      { name: 'output.json', bytes: 120, sha256: '11'.repeat(32), mime_type: 'application/json; charset=utf-8', download_url: '/surface/app-runs/blob?app=blender&run=run-1700000999-aabbcc&file=output.json&download=1' },
      { name: 'hero.png', bytes: 4096, sha256: '22'.repeat(32), mime_type: 'image/png', download_url: '/surface/app-runs/blob?app=blender&run=run-1700000999-aabbcc&file=hero.png&download=1' },
      { name: 'hero.glb', bytes: 8192, sha256: '33'.repeat(32), mime_type: 'model/gltf-binary', download_url: '/surface/app-runs/blob?app=blender&run=run-1700000999-aabbcc&file=hero.glb&download=1' },
    ],
  });
  const blChips = inst.panel.findAll(n => Boolean(n.attrs['data-creative-artifact']));
  assert.deepEqual(blChips.map(n => n.attrs['data-creative-artifact']), ['hero.png', 'hero.glb']);
  assert.ok(blChips[1].allText().includes('GLB 3D'), 'GLB artifact chip must show GLB 3D badge');
  assert.ok(blChips[1].attrs.href.includes('download=1'), 'GLB artifact chip must link to download=1');
  const blImgs = inst.panel.findAll(n => n.tagName === 'IMG' && n.className === 'mcpw-image');
  assert.equal(blImgs.length, 1, 'Blender run with captured PNG must render inline preview image');
  assert.ok(blImgs[0].attrs.src.startsWith('/surface/app-runs/blob?'), 'inline preview image must use safe /surface/app-runs/blob URL');
  assert.equal(blImgs[0].attrs.src.includes('download=1'), false, 'inline preview image must omit download=1');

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
