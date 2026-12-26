// Unified Calm MCP & Confined Browser Workbench UI for BigQuery (#apps/bigquery),
// Sentry (#apps/sentry), and Confined Browser (#apps/browser).
// 100% DOM-only construction (createElement / textContent only),
// Tailscale Cookie Rule compliant (every fetch passes credentials: 'omit', cache: 'no-store'),
// and safe #apps-space mounting (appendChild only, never reordering siblings).
(() => {
  'use strict';

  const RUN_AIL_URL = '/surface/apps/run-ail';
  const CONNECTORS_URL = '/surface/apps/connectors.json';
  const CONNECTOR_CALL_URL = '/surface/apps/connectors/call';
  const APP_RUNS_BASE_URL = '/surface/app-runs.json';

  const SUPPORTED_APPS = Object.freeze(['bigquery', 'sentry', 'browser']);

  const APP_SPECS = Object.freeze({
    bigquery: Object.freeze({
      slug: 'bigquery',
      title: 'BigQuery',
      subtitle: 'Read-only SQL · AILANG-validated · blind credentials',
      ailAction: 'query_plan',
      defaultTool: 'execute_sql_readonly',
      runLabel: 'Run query',
      busyRunLabel: 'Running…',
      fallbackHint:
        'mkdir -p ~/.ailang-world/connectors && mkdir -p -m 700 ~/.ailang-world/secrets\n' +
        '# Run from your ailang-world checkout (and place your GCP service account key at bigquery-sa.json):\n' +
        'sed "s|/Users/operator|$HOME|g" apps/bigquery/bigquery.connector.json > ~/.ailang-world/connectors/bigquery.connector.json\n' +
        'cp /path/to/your-gcp-sa.json ~/.ailang-world/secrets/bigquery-sa.json && chmod 600 ~/.ailang-world/secrets/bigquery-sa.json',
    }),
    sentry: Object.freeze({
      slug: 'sentry',
      title: 'Sentry',
      subtitle: 'Issue triage · AILANG-validated · blind credentials',
      ailAction: 'triage_plan',
      defaultTool: 'list_issues',
      runLabel: 'Fetch issues',
      busyRunLabel: 'Fetching…',
      fallbackHint:
        'mkdir -p ~/.ailang-world/connectors && mkdir -p -m 700 ~/.ailang-world/secrets\n' +
        '# Run from your ailang-world checkout (write your Sentry read-only token to sentry.token):\n' +
        'sed "s|/Users/operator|$HOME|g" apps/sentry/sentry.connector.json > ~/.ailang-world/connectors/sentry.connector.json\n' +
        "printf '%s\\n' '<SENTRY_TOKEN>' > ~/.ailang-world/secrets/sentry.token && chmod 600 ~/.ailang-world/secrets/sentry.token",
    }),
    browser: Object.freeze({
      slug: 'browser',
      title: 'Confined Browser',
      subtitle: 'Domain-allowlisted Playwright MCP · AILANG-validated',
      ailAction: 'browse_plan',
      defaultTool: 'browser_snapshot',
      runLabel: 'Capture',
      busyRunLabel: 'Capturing…',
      fallbackHint:
        'mkdir -p ~/.ailang-world/connectors\n' +
        '# Run from your ailang-world checkout (confined to allowed_domains; no secret file required):\n' +
        'cp apps/browser/browser.connector.json ~/.ailang-world/connectors/browser.connector.json',
    }),
  });

  const BQ_LIMIT_OPTIONS = Object.freeze([50, 100, 500]);
  const SENTRY_LEVEL_OPTIONS = Object.freeze(['error', 'fatal', 'warning', 'all']);
  const BROWSER_ACTION_OPTIONS = Object.freeze([
    Object.freeze({ value: 'browser_snapshot', label: 'Snapshot' }),
    Object.freeze({ value: 'browser_take_screenshot', label: 'Screenshot' }),
    Object.freeze({ value: 'browser_console_messages', label: 'Console' }),
  ]);

  function isSupportedMCPApp(slug) {
    return SUPPORTED_APPS.includes(String(slug || '').trim().toLowerCase());
  }

  function safeBlobHref(raw) {
    const u = String(raw || '').trim();
    if (!u || !u.startsWith('/surface/app-runs/blob')) return '';
    if (u.includes('download=1')) return u;
    return u + (u.includes('?') ? '&download=1' : '?download=1');
  }

  function formatAppRunRef(app, runId, fileName) {
    const a = String(app || '').trim();
    const r = String(runId || '').trim();
    const f = String(fileName || 'output.json').trim();
    if (!a || !r || !f) return '';
    return `app-run:${a}/${r}/${f}`;
  }

  function formatRunTime(iso) {
    const s = String(iso || '').trim();
    const m = s.match(/^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})/);
    return m ? `${m[1]} ${m[2]}Z` : s;
  }

  function formatDuration(ms) {
    const n = Number(ms);
    if (!Number.isFinite(n) || n < 0) return '';
    if (n < 1000) return `${Math.round(n)} ms`;
    return `${(n / 1000).toFixed(1)} s`;
  }

  function connectorStatusInfo(entry) {
    if (!entry || !entry.installed) {
      return {
        ready: false,
        tone: 'setup',
        label: 'Setup required',
        detail: 'Connector config is not installed in ~/.ailang-world/connectors/ yet.',
      };
    }
    if (entry.error) {
      return {
        ready: false,
        tone: 'error',
        label: 'Config error',
        detail: String(entry.error),
      };
    }
    if (entry.secret_status === 'missing_secret') {
      return {
        ready: false,
        tone: 'setup',
        label: 'Secret missing',
        detail: 'Create the host-side file0600 credential file and set mode 600.',
      };
    }
    if (entry.secret_status === 'invalid_perms') {
      return {
        ready: false,
        tone: 'warn',
        label: 'Fix permissions',
        detail: 'Secret file must be a regular file with chmod 600 permissions.',
      };
    }
    return {
      ready: true,
      tone: 'ready',
      label: 'Ready',
      detail: 'Read-only connector installed and credentials verified.',
    };
  }

  function buildAILRequest(slug, formValues) {
    const key = String(slug || '').trim().toLowerCase();
    const fv = formValues || {};
    if (key === 'bigquery') {
      const limit = Number(fv.limit) || 100;
      return {
        app: 'bigquery',
        action: 'query_plan',
        params: {
          sql: String(fv.sql || '').trim(),
          limit,
        },
      };
    }
    if (key === 'sentry') {
      return {
        app: 'sentry',
        action: 'triage_plan',
        params: {
          project: String(fv.project || '').trim(),
          level: String(fv.level || 'error').trim(),
          query: String(fv.query || '').trim(),
        },
      };
    }
    if (key === 'browser') {
      return {
        app: 'browser',
        action: 'browse_plan',
        params: {
          url: String(fv.url || '').trim(),
          tool: String(fv.tool || 'browser_snapshot').trim(),
          viewport_w: 1280,
          viewport_h: 800,
        },
      };
    }
    return null;
  }

  function buildConnectorCallRequest(slug, formValues, ailResult) {
    const key = String(slug || '').trim().toLowerCase();
    const spec = APP_SPECS[key];
    if (!spec) return null;
    const fv = formValues || {};
    const plan = (ailResult && ailResult.plan && typeof ailResult.plan === 'object') ? ailResult.plan : {};

    if (key === 'bigquery') {
      const tool = typeof plan.tool === 'string' && plan.tool.trim() ? plan.tool.trim() : spec.defaultTool;
      const limit = Number(plan.row_limit) || Number(plan.limit) || Number(fv.limit) || 100;
      return {
        connector: 'bigquery',
        tool,
        args: {
          sql: String(fv.sql || '').trim(),
          limit,
        },
      };
    }
    if (key === 'sentry') {
      const tool = typeof plan.tool === 'string' && plan.tool.trim() ? plan.tool.trim() : spec.defaultTool;
      const query = typeof plan.query === 'string' && plan.query.trim() ? plan.query.trim() : String(fv.query || '').trim();
      const limit = Number(plan.limit) || 20;
      return {
        connector: 'sentry',
        tool,
        args: {
          project: String(fv.project || '').trim(),
          level: String(fv.level || 'error').trim(),
          query,
          limit,
        },
      };
    }
    if (key === 'browser') {
      const chosen = String(fv.tool || spec.defaultTool).trim() || spec.defaultTool;
      const tool = typeof plan.tool === 'string' && plan.tool.trim() ? plan.tool.trim() : chosen;
      return {
        connector: 'browser',
        tool,
        args: {
          url: String(fv.url || '').trim(),
        },
      };
    }
    return null;
  }

  function extractTabularRows(raw) {
    let parsed = raw;
    if (typeof raw === 'string') {
      const trimmed = raw.trim();
      if (!trimmed || (trimmed[0] !== '{' && trimmed[0] !== '[')) return null;
      try {
        parsed = JSON.parse(trimmed);
      } catch (_) {
        return null;
      }
    }
    if (!parsed || typeof parsed !== 'object') return null;

    // Unwrap world/connector-output/v1 envelope if present
    if (parsed.schema === 'world/connector-output/v1' && parsed.result !== undefined) {
      parsed = parsed.result;
    }

    let arr = null;
    if (Array.isArray(parsed)) {
      arr = parsed;
    } else if (parsed && typeof parsed === 'object') {
      for (const k of ['rows', 'issues', 'items', 'results', 'records', 'events']) {
        if (Array.isArray(parsed[k])) {
          arr = parsed[k];
          break;
        }
      }
    }
    if (!arr || arr.length === 0) return null;
    if (!arr.every(item => item && typeof item === 'object' && !Array.isArray(item))) {
      return null;
    }
    const cols = [];
    const seen = new Set();
    for (const row of arr.slice(0, 50)) {
      for (const k of Object.keys(row)) {
        if (!seen.has(k)) {
          seen.add(k);
          cols.push(k);
        }
      }
    }
    if (cols.length === 0) return null;
    return { columns: cols.slice(0, 12), rows: arr.slice(0, 100) };
  }

  function formatCell(val) {
    if (val === null || val === undefined) return '';
    if (typeof val === 'object') {
      try {
        const s = JSON.stringify(val);
        return s.length > 80 ? s.slice(0, 79) + '…' : s;
      } catch (_) {
        return String(val);
      }
    }
    return String(val);
  }

  function formatPrettyOutput(raw) {
    if (raw === null || raw === undefined) return '';
    if (typeof raw === 'string') {
      const trimmed = raw.trim();
      if (trimmed && (trimmed[0] === '{' || trimmed[0] === '[')) {
        try {
          return JSON.stringify(JSON.parse(trimmed), null, 2);
        } catch (_) {
          return raw;
        }
      }
      return raw;
    }
    try {
      return JSON.stringify(raw, null, 2);
    } catch (_) {
      return String(raw);
    }
  }

  // 100% DOM-only A2UI card renderer for AILANG World App cards.
  function renderA2UICardsToDOM(container, cards, chain, summaryMarkdown, doc) {
    if (!container || !doc) return;
    const mk = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    const wrap = mk('div', 'mcpw-a2ui-stack');
    const cardList = Array.isArray(cards) ? cards : [];

    for (const card of cardList) {
      if (!card || typeof card !== 'object') continue;
      const art = mk('article', 'mcpw-a2ui-card');

      const head = mk('div', 'mcpw-a2ui-card-head');
      const titles = mk('div', 'mcpw-a2ui-card-titles');
      if (card.title) titles.appendChild(mk('h3', 'mcpw-a2ui-card-title', card.title));
      if (card.subtitle) titles.appendChild(mk('p', 'mcpw-a2ui-card-sub', card.subtitle));
      head.appendChild(titles);
      if (card.badge) head.appendChild(mk('span', 'mcpw-a2ui-badge', card.badge));
      if (card.title || card.subtitle || card.badge) art.appendChild(head);

      // KPI grid
      if (Array.isArray(card.kpis) && card.kpis.length > 0) {
        const kpiGrid = mk('div', 'mcpw-kpi-grid');
        for (const kpi of card.kpis) {
          if (!kpi || typeof kpi !== 'object') continue;
          const tone = kpi.tone === 'ok' || kpi.tone === 'warn' || kpi.tone === 'error' ? kpi.tone : 'neutral';
          const tile = mk('div', `mcpw-kpi is-${tone}`);
          tile.appendChild(mk('span', 'mcpw-kpi-label', kpi.label || ''));
          tile.appendChild(mk('strong', 'mcpw-kpi-value', kpi.value ?? ''));
          kpiGrid.appendChild(tile);
        }
        art.appendChild(kpiGrid);
      }

      // Checklist / items
      const checkItems = Array.isArray(card.checklist)
        ? card.checklist
        : (Array.isArray(card.items) ? card.items : null);
      if (checkItems && checkItems.length > 0) {
        const ul = mk('ul', 'mcpw-checklist');
        for (const item of checkItems) {
          const li = mk('li', 'mcpw-check-item');
          if (typeof item === 'string') {
            li.appendChild(mk('span', 'mcpw-check-dot is-done', '✓'));
            li.appendChild(mk('span', 'mcpw-check-text', item));
          } else if (item && typeof item === 'object') {
            const st = String(item.status || item.state || (item.done ? 'done' : 'waiting')).toLowerCase();
            const isOk = st === 'done' || st === 'ok' || st === 'pass' || st === 'ready';
            const isBad = st === 'blocked' || st === 'error' || st === 'fail';
            const dotCls = isOk ? 'is-done' : (isBad ? 'is-blocked' : 'is-wait');
            const sym = isOk ? '✓' : (isBad ? '!' : '·');
            li.appendChild(mk('span', `mcpw-check-dot ${dotCls}`, sym));
            li.appendChild(mk('span', 'mcpw-check-text', item.label || item.text || item.title || ''));
            if (item.detail || item.note) {
              li.appendChild(mk('span', 'mcpw-check-detail', item.detail || item.note));
            }
          }
          ul.appendChild(li);
        }
        art.appendChild(ul);
      }

      // Embedded A2UI table
      if (card.table && typeof card.table === 'object') {
        const cols = Array.isArray(card.table.columns) ? card.table.columns : (Array.isArray(card.table.headers) ? card.table.headers : []);
        const rows = Array.isArray(card.table.rows) ? card.table.rows : [];
        if (cols.length > 0) {
          const tableWrap = mk('div', 'mcpw-table-wrap');
          const table = mk('table', 'mcpw-table');
          const thead = mk('thead');
          const trH = mk('tr');
          for (const c of cols) trH.appendChild(mk('th', '', typeof c === 'object' ? (c.label || c.key || '') : c));
          thead.appendChild(trH);
          table.appendChild(thead);
          const tbody = mk('tbody');
          for (const r of rows.slice(0, 50)) {
            const tr = mk('tr');
            if (Array.isArray(r)) {
              for (let i = 0; i < cols.length; i++) tr.appendChild(mk('td', '', formatCell(r[i])));
            } else if (r && typeof r === 'object') {
              for (const c of cols) {
                const k = typeof c === 'object' ? (c.key || c.label) : c;
                tr.appendChild(mk('td', '', formatCell(r[k])));
              }
            }
            tbody.appendChild(tr);
          }
          table.appendChild(tbody);
          tableWrap.appendChild(table);
          art.appendChild(tableWrap);
        }
      }

      // Generic A2UI closed-catalog children fallback (card/text/list/checklist)
      if (Array.isArray(card.children) && card.children.length > 0) {
        const body = mk('div', 'mcpw-a2ui-children');
        for (const ch of card.children) {
          if (!ch || typeof ch !== 'object') continue;
          if (ch.text || ch.value) {
            body.appendChild(mk('p', 'mcpw-a2ui-text', ch.text || ch.value));
          } else if (Array.isArray(ch.items)) {
            const ul = mk('ul', 'mcpw-checklist');
            for (const it of ch.items) {
              const li = mk('li', 'mcpw-check-item');
              li.appendChild(mk('span', 'mcpw-check-dot is-done', '·'));
              li.appendChild(mk('span', 'mcpw-check-text', typeof it === 'string' ? it : (it.label || it.text || '')));
              ul.appendChild(li);
            }
            body.appendChild(ul);
          }
        }
        art.appendChild(body);
      }

      if (card.text && !card.subtitle) {
        art.appendChild(mk('p', 'mcpw-a2ui-text', card.text));
      }

      wrap.appendChild(art);
    }

    if (chain && typeof chain === 'object' && (chain.next_app || chain.mode)) {
      const chainRow = mk('div', 'mcpw-chain-bar');
      const parts = [];
      if (chain.next_app) parts.push(chain.next_app);
      if (chain.mode) parts.push(chain.mode);
      if (chain.target_ext) parts.push(chain.target_ext);
      chainRow.appendChild(mk('span', 'mcpw-chain-pill', 'Chain → ' + parts.join(' · ')));
      wrap.appendChild(chainRow);
    }

    if (summaryMarkdown) {
      wrap.appendChild(mk('p', 'mcpw-summary-note', String(summaryMarkdown)));
    }

    container.replaceChildren(wrap);
  }

  function initMCPWorkbench(doc, win) {
    if (!doc || !win) return null;

    const el = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    const state = {
      activeApp: '',
      connectorsByName: {},
      connectorsLoaded: false,
      forms: {
        bigquery: {
          sql: 'SELECT current_date() AS today LIMIT 10',
          limit: 100,
        },
        sentry: {
          project: 'ailang-world',
          level: 'error',
          query: 'is:unresolved',
        },
        browser: {
          url: 'http://127.0.0.1:7644/surface',
          tool: 'browser_snapshot',
        },
      },
      busy: false,
      busyKind: '',
      noticeTone: '',
      noticeText: '',
      ailResultByApp: {},
      callResultByApp: {},
      outputMode: 'table',
      runsByApp: {},
      runsLoadedByApp: {},
      selectedRunIdByApp: {},
    };

    const shell = el('section', 'mcpw-shell');
    shell.id = 'mcp-workbench';
    shell.setAttribute('aria-label', 'Connector Workbench');

    // ── Header ──
    const header = el('header', 'mcpw-header');
    const headLeft = el('div', 'mcpw-head-left');
    const titleEl = el('h2', 'mcpw-title', 'Connector Workbench');
    titleEl.id = 'mcpw-title';
    const subEl = el('p', 'mcpw-subtitle', '');
    subEl.id = 'mcpw-subtitle';
    headLeft.appendChild(titleEl);
    headLeft.appendChild(subEl);

    const headRight = el('div', 'mcpw-head-right');
    const statusPill = el('span', 'mcpw-status-pill is-setup', 'Checking…');
    statusPill.id = 'mcpw-status-pill';
    headRight.appendChild(statusPill);

    header.appendChild(headLeft);
    header.appendChild(headRight);

    // ── Notice Banner ──
    const notice = el('div', 'mcpw-notice');
    notice.id = 'mcpw-notice';
    notice.hidden = true;
    const noticeMsg = el('span', 'mcpw-notice-msg');
    const noticeClose = el('button', 'mcpw-notice-close', '×');
    noticeClose.type = 'button';
    noticeClose.setAttribute('aria-label', 'Dismiss notice');
    noticeClose.addEventListener('click', () => {
      state.noticeTone = '';
      state.noticeText = '';
      renderNotice();
    });
    notice.appendChild(noticeMsg);
    notice.appendChild(noticeClose);

    // ── Main Two-Column Body ──
    const body = el('div', 'mcpw-body');
    const mainCol = el('div', 'mcpw-main');
    const sideCol = el('aside', 'mcpw-sidebar');
    sideCol.setAttribute('aria-label', 'Recent runs');

    // Setup Guidance Card (shown only when connector not installed or secret not ready)
    const setupCard = el('section', 'mcpw-setup-card');
    setupCard.id = 'mcpw-setup-card';
    setupCard.hidden = true;
    const setupHead = el('div', 'mcpw-setup-head');
    const setupTitle = el('strong', 'mcpw-setup-title', 'Connector setup');
    const setupActions = el('div', 'mcpw-setup-actions');
    const copySetupBtn = el('button', 'mcpw-ghost-btn', 'Copy commands');
    copySetupBtn.type = 'button';
    copySetupBtn.id = 'mcpw-copy-setup-btn';
    const recheckBtn = el('button', 'mcpw-ghost-btn', 'Recheck');
    recheckBtn.type = 'button';
    recheckBtn.id = 'mcpw-recheck-btn';
    setupActions.appendChild(copySetupBtn);
    setupActions.appendChild(recheckBtn);
    setupHead.appendChild(setupTitle);
    setupHead.appendChild(setupActions);

    const setupDesc = el('p', 'mcpw-setup-desc', '');
    const setupPre = el('pre', 'mcpw-setup-pre');
    setupPre.id = 'mcpw-setup-pre';
    const setupOfflineNote = el('p', 'mcpw-setup-note', 'Plan (AILANG) works live offline now — complete the setup above to run live read-only queries.');
    setupCard.appendChild(setupHead);
    setupCard.appendChild(setupDesc);
    setupCard.appendChild(setupPre);
    setupCard.appendChild(setupOfflineNote);

    // Form Card
    const formCard = el('form', 'mcpw-form-card');
    formCard.id = 'mcpw-form';
    formCard.setAttribute('novalidate', 'true');
    const formFieldsSlot = el('div', 'mcpw-form-fields');
    formFieldsSlot.id = 'mcpw-form-fields';
    const formActions = el('div', 'mcpw-form-actions');
    const planBtn = el('button', 'mcpw-secondary-btn', 'Plan (AILANG)');
    planBtn.type = 'button';
    planBtn.id = 'mcpw-plan-btn';
    const runBtn = el('button', 'mcpw-primary-btn', 'Run');
    runBtn.type = 'submit';
    runBtn.id = 'mcpw-run-btn';
    formActions.appendChild(planBtn);
    formActions.appendChild(runBtn);
    formCard.appendChild(formFieldsSlot);
    formCard.appendChild(formActions);

    // AILANG Plan & A2UI Output Slot
    const planSection = el('section', 'mcpw-section');
    planSection.id = 'mcpw-plan-section';
    planSection.hidden = true;
    const planSectionHead = el('div', 'mcpw-section-head');
    planSectionHead.appendChild(el('span', 'mcpw-section-kicker', 'AILANG Plan'));
    const planSlot = el('div', 'mcpw-plan-slot');
    planSlot.id = 'mcpw-plan-slot';
    planSection.appendChild(planSectionHead);
    planSection.appendChild(planSlot);

    // Live Connector Output Slot
    const outputSection = el('section', 'mcpw-section');
    outputSection.id = 'mcpw-output-section';
    outputSection.hidden = true;
    const outputHead = el('div', 'mcpw-section-head');
    const outputHeadLeft = el('div', 'mcpw-output-meta');
    outputHeadLeft.appendChild(el('span', 'mcpw-section-kicker', 'Connector Output'));
    const truthBadge = el('span', 'mcpw-claimed-badge', 'CLAIMED');
    const outputMetaText = el('span', 'mcpw-meta-mono', '');
    outputHeadLeft.appendChild(truthBadge);
    outputHeadLeft.appendChild(outputMetaText);

    const outputHeadRight = el('div', 'mcpw-output-tools');
    const viewToggleBtn = el('button', 'mcpw-ghost-btn', 'Raw JSON');
    viewToggleBtn.type = 'button';
    viewToggleBtn.hidden = true;
    const copyRefBtn = el('button', 'mcpw-ref-pill', '');
    copyRefBtn.type = 'button';
    copyRefBtn.id = 'mcpw-copy-ref-btn';
    copyRefBtn.hidden = true;
    const downloadLink = el('a', 'mcpw-ghost-btn', 'Download');
    downloadLink.hidden = true;
    outputHeadRight.appendChild(viewToggleBtn);
    outputHeadRight.appendChild(copyRefBtn);
    outputHeadRight.appendChild(downloadLink);

    outputHead.appendChild(outputHeadLeft);
    outputHead.appendChild(outputHeadRight);
    const outputSlot = el('div', 'mcpw-output-slot');
    outputSlot.id = 'mcpw-output-slot';
    outputSection.appendChild(outputHead);
    outputSection.appendChild(outputSlot);

    mainCol.appendChild(setupCard);
    mainCol.appendChild(formCard);
    mainCol.appendChild(planSection);
    mainCol.appendChild(outputSection);

    // Sidebar: Recent Runs
    const sideHead = el('div', 'mcpw-side-head');
    sideHead.appendChild(el('span', 'mcpw-section-kicker', 'Recent Runs'));
    const refreshRunsBtn = el('button', 'mcpw-ghost-btn', 'Refresh');
    refreshRunsBtn.type = 'button';
    sideHead.appendChild(refreshRunsBtn);
    const runsSlot = el('div', 'mcpw-runs-slot');
    runsSlot.id = 'mcpw-runs-slot';
    sideCol.appendChild(sideHead);
    sideCol.appendChild(runsSlot);

    body.appendChild(mainCol);
    body.appendChild(sideCol);

    shell.appendChild(header);
    shell.appendChild(notice);
    shell.appendChild(body);

    // ── Rendering Helpers ──
    const currentSpec = () => APP_SPECS[state.activeApp] || null;
    const currentConnector = () => state.connectorsByName[state.activeApp] || null;

    const renderNotice = () => {
      if (!state.noticeText) {
        notice.hidden = true;
        return;
      }
      notice.hidden = false;
      notice.className = 'mcpw-notice ' + (state.noticeTone === 'error' ? 'is-error' : (state.noticeTone === 'warn' ? 'is-warn' : 'is-ok'));
      noticeMsg.textContent = state.noticeText;
    };

    const renderHeaderAndSetup = () => {
      const spec = currentSpec();
      if (!spec) return;
      titleEl.textContent = spec.title;
      subEl.textContent = spec.subtitle;

      const conn = currentConnector();
      const info = state.connectorsLoaded
        ? connectorStatusInfo(conn)
        : { ready: false, tone: 'setup', label: 'Checking…', detail: '' };

      statusPill.textContent = info.label;
      statusPill.className = `mcpw-status-pill is-${info.tone}`;
      statusPill.title = info.detail;

      if (state.connectorsLoaded && !info.ready) {
        setupCard.hidden = false;
        setupTitle.textContent = conn && conn.installed
          ? `${spec.title} credentials: ${info.label}`
          : `Install ${spec.title} connector`;
        setupDesc.textContent = info.detail;
        setupPre.textContent = (conn && conn.setup_hint) ? conn.setup_hint : spec.fallbackHint;
      } else {
        setupCard.hidden = true;
      }

      planBtn.disabled = state.busy;
      runBtn.disabled = state.busy;
      planBtn.textContent = state.busy && state.busyKind === 'plan' ? 'Planning…' : 'Plan (AILANG)';
      runBtn.textContent = state.busy && state.busyKind === 'run' ? spec.busyRunLabel : spec.runLabel;
    };

    const renderFormFields = () => {
      const slug = state.activeApp;
      formFieldsSlot.replaceChildren();
      if (slug === 'bigquery') {
        const f = state.forms.bigquery;
        const sqlGroup = el('label', 'mcpw-field');
        sqlGroup.appendChild(el('span', 'mcpw-label', 'Read-only SQL'));
        const ta = el('textarea', 'mcpw-textarea');
        ta.id = 'mcpw-bq-sql';
        ta.rows = 4;
        ta.placeholder = 'SELECT ... FROM dataset.table';
        ta.value = f.sql;
        ta.addEventListener('input', () => { f.sql = ta.value; });
        sqlGroup.appendChild(ta);

        const row = el('div', 'mcpw-field-row');
        const limGroup = el('label', 'mcpw-field mcpw-field-compact');
        limGroup.appendChild(el('span', 'mcpw-label', 'Row limit'));
        const sel = el('select', 'mcpw-select');
        sel.id = 'mcpw-bq-limit';
        for (const n of BQ_LIMIT_OPTIONS) {
          const opt = el('option', '', `${n} rows`);
          opt.value = String(n);
          sel.appendChild(opt);
        }
        sel.value = String(f.limit || 100);
        sel.addEventListener('change', () => { f.limit = Number(sel.value) || 100; });
        limGroup.appendChild(sel);
        row.appendChild(limGroup);

        formFieldsSlot.appendChild(sqlGroup);
        formFieldsSlot.appendChild(row);
        return;
      }

      if (slug === 'sentry') {
        const f = state.forms.sentry;
        const row = el('div', 'mcpw-field-row');

        const projGroup = el('label', 'mcpw-field');
        projGroup.appendChild(el('span', 'mcpw-label', 'Project slug'));
        const projInput = el('input', 'mcpw-input');
        projInput.type = 'text';
        projInput.id = 'mcpw-sentry-project';
        projInput.placeholder = 'ailang-world';
        projInput.value = f.project;
        projInput.addEventListener('input', () => { f.project = projInput.value; });
        projGroup.appendChild(projInput);

        const lvlGroup = el('label', 'mcpw-field mcpw-field-compact');
        lvlGroup.appendChild(el('span', 'mcpw-label', 'Level'));
        const lvlSel = el('select', 'mcpw-select');
        lvlSel.id = 'mcpw-sentry-level';
        for (const lvl of SENTRY_LEVEL_OPTIONS) {
          const opt = el('option', '', lvl);
          opt.value = lvl;
          lvlSel.appendChild(opt);
        }
        lvlSel.value = f.level || 'error';
        lvlSel.addEventListener('change', () => { f.level = lvlSel.value; });
        lvlGroup.appendChild(lvlSel);

        row.appendChild(projGroup);
        row.appendChild(lvlGroup);

        const qGroup = el('label', 'mcpw-field');
        qGroup.appendChild(el('span', 'mcpw-label', 'Search query'));
        const qInput = el('input', 'mcpw-input');
        qInput.type = 'text';
        qInput.id = 'mcpw-sentry-query';
        qInput.placeholder = 'is:unresolved';
        qInput.value = f.query;
        qInput.addEventListener('input', () => { f.query = qInput.value; });
        qGroup.appendChild(qInput);

        formFieldsSlot.appendChild(row);
        formFieldsSlot.appendChild(qGroup);
        return;
      }

      if (slug === 'browser') {
        const f = state.forms.browser;
        const row = el('div', 'mcpw-field-row');

        const urlGroup = el('label', 'mcpw-field');
        urlGroup.appendChild(el('span', 'mcpw-label', 'Allowlisted URL'));
        const urlInput = el('input', 'mcpw-input');
        urlInput.type = 'url';
        urlInput.id = 'mcpw-browser-url';
        urlInput.placeholder = 'http://127.0.0.1:7644/surface';
        urlInput.value = f.url;
        urlInput.addEventListener('input', () => { f.url = urlInput.value; });
        urlGroup.appendChild(urlInput);

        const actGroup = el('label', 'mcpw-field mcpw-field-compact');
        actGroup.appendChild(el('span', 'mcpw-label', 'Action'));
        const actSel = el('select', 'mcpw-select');
        actSel.id = 'mcpw-browser-action';
        for (const item of BROWSER_ACTION_OPTIONS) {
          const opt = el('option', '', item.label);
          opt.value = item.value;
          actSel.appendChild(opt);
        }
        actSel.value = f.tool || 'browser_snapshot';
        actSel.addEventListener('change', () => { f.tool = actSel.value; });
        actGroup.appendChild(actSel);

        row.appendChild(urlGroup);
        row.appendChild(actGroup);
        formFieldsSlot.appendChild(row);
      }
    };

    const renderPlan = () => {
      const res = state.ailResultByApp[state.activeApp];
      if (!res) {
        planSection.hidden = true;
        planSlot.replaceChildren();
        return;
      }
      planSection.hidden = false;
      renderA2UICardsToDOM(planSlot, res.a2ui_cards, res.chain, res.summary_markdown, doc);
    };

    const renderOutput = () => {
      const out = state.callResultByApp[state.activeApp];
      if (!out) {
        outputSection.hidden = true;
        outputSlot.replaceChildren();
        return;
      }
      outputSection.hidden = false;
      truthBadge.textContent = out.truth || 'CLAIMED';

      const metaParts = [];
      if (out.tool) metaParts.push(out.tool);
      if (out.durationMS !== undefined && out.durationMS !== null) {
        const dur = formatDuration(out.durationMS);
        if (dur) metaParts.push(dur);
      }
      outputMetaText.textContent = metaParts.join(' · ');

      if (out.runRef) {
        copyRefBtn.hidden = false;
        copyRefBtn.setAttribute('data-run-ref', out.runRef);
        copyRefBtn.textContent = out.runRef.length > 56 ? out.runRef.slice(0, 55) + '…' : out.runRef;
        copyRefBtn.title = 'Copy ' + out.runRef;
      } else {
        copyRefBtn.hidden = true;
      }

      const safeDl = safeBlobHref(out.downloadUrl);
      if (safeDl) {
        downloadLink.hidden = false;
        downloadLink.setAttribute('href', safeDl);
        downloadLink.setAttribute('download', out.downloadName || 'output.json');
      } else {
        downloadLink.hidden = true;
      }

      const rawText = out.response || out.previewJSON || '';
      const tab = extractTabularRows(rawText);
      if (tab) {
        viewToggleBtn.hidden = false;
        viewToggleBtn.textContent = state.outputMode === 'table' ? 'Raw JSON' : 'Table view';
      } else {
        viewToggleBtn.hidden = true;
      }

      outputSlot.replaceChildren();
      if (tab && state.outputMode === 'table') {
        const wrap = el('div', 'mcpw-table-wrap');
        const table = el('table', 'mcpw-table');
        const thead = el('thead');
        const trH = el('tr');
        for (const col of tab.columns) trH.appendChild(el('th', '', col));
        thead.appendChild(trH);
        table.appendChild(thead);
        const tbody = el('tbody');
        for (const row of tab.rows) {
          const tr = el('tr');
          for (const col of tab.columns) tr.appendChild(el('td', '', formatCell(row[col])));
          tbody.appendChild(tr);
        }
        table.appendChild(tbody);
        wrap.appendChild(table);
        outputSlot.appendChild(wrap);
      } else {
        const pre = el('pre', 'mcpw-output-pre', formatPrettyOutput(rawText) || '(empty response)');
        outputSlot.appendChild(pre);
      }
    };

    const renderRecentRuns = () => {
      const slug = state.activeApp;
      const runs = state.runsByApp[slug] || [];
      runsSlot.replaceChildren();
      if (!runs.length) {
        runsSlot.appendChild(el('p', 'mcpw-runs-empty', 'No recorded runs yet. Every live connector call saves an immutable world/app-run/v1 record here.'));
        return;
      }
      const ul = el('ul', 'mcpw-runs-list');
      const selectedId = state.selectedRunIdByApp[slug] || '';
      for (const run of runs) {
        const li = el('li', 'mcpw-run-row' + (run.id === selectedId ? ' is-selected' : ''));
        const btn = el('button', 'mcpw-run-btn');
        btn.type = 'button';

        const top = el('div', 'mcpw-run-top');
        top.appendChild(el('span', 'mcpw-run-dot ' + (run.status === 'ok' ? 'is-ok' : 'is-err')));
        top.appendChild(el('span', 'mcpw-run-action', run.action || 'call'));
        top.appendChild(el('span', 'mcpw-run-dur', formatDuration(run.duration_ms)));

        const meta = el('div', 'mcpw-run-meta', `${formatRunTime(run.created_at)} · ${run.id}`);
        btn.appendChild(top);
        btn.appendChild(meta);
        btn.addEventListener('click', () => selectRun(run));
        li.appendChild(btn);

        const outFile = Array.isArray(run.outputs) && run.outputs[0] ? run.outputs[0] : null;
        const dlHref = outFile ? safeBlobHref(outFile.download_url) : '';
        if (dlHref) {
          const dl = el('a', 'mcpw-run-dl', '↓');
          dl.setAttribute('href', dlHref);
          dl.setAttribute('download', outFile.name || 'output.json');
          dl.setAttribute('aria-label', 'Download ' + (outFile.name || 'output.json'));
          dl.title = 'Download ' + (outFile.name || 'output.json');
          li.appendChild(dl);
        }
        ul.appendChild(li);
      }
      runsSlot.appendChild(ul);
    };

    const selectRun = (run) => {
      if (!run || typeof run !== 'object') return;
      const slug = isSupportedMCPApp(run.app) ? String(run.app).toLowerCase() : state.activeApp;
      if (!slug) return;
      const outFile = Array.isArray(run.outputs) && run.outputs[0] ? run.outputs[0] : null;
      state.selectedRunIdByApp[slug] = run.id || '';
      state.callResultByApp[slug] = {
        tool: run.action || '',
        truth: 'CLAIMED',
        durationMS: run.duration_ms,
        runRef: outFile ? formatAppRunRef(slug, run.id, outFile.name) : '',
        downloadUrl: outFile ? outFile.download_url : '',
        downloadName: outFile ? outFile.name : 'output.json',
        previewJSON: run.preview_json || run.error || '',
        response: run.preview_json || run.error || '',
      };
      renderOutput();
      renderRecentRuns();
    };

    // ── Network Actions (ALL credentials: 'omit', cache: 'no-store') ──
    const loadConnectors = async () => {
      if (typeof win.fetch !== 'function') return;
      try {
        const resp = await win.fetch(CONNECTORS_URL, {
          credentials: 'omit',
          cache: 'no-store',
        });
        if (!resp.ok) return;
        const data = await resp.json().catch(() => null);
        if (data && Array.isArray(data.connectors)) {
          const map = {};
          for (const c of data.connectors) {
            if (c && c.name) map[String(c.name).toLowerCase()] = c;
          }
          state.connectorsByName = map;
          state.connectorsLoaded = true;
          renderHeaderAndSetup();
        }
      } catch (_) {}
    };

    const loadRecentRuns = async (slug) => {
      const target = String(slug || state.activeApp || '').trim().toLowerCase();
      if (!isSupportedMCPApp(target) || typeof win.fetch !== 'function') return;
      try {
        const resp = await win.fetch(`${APP_RUNS_BASE_URL}?app=${encodeURIComponent(target)}&limit=10`, {
          credentials: 'omit',
          cache: 'no-store',
        });
        if (!resp.ok) return;
        const data = await resp.json().catch(() => null);
        if (data && Array.isArray(data.runs)) {
          state.runsByApp[target] = data.runs;
          state.runsLoadedByApp[target] = true;
          if (state.activeApp === target) renderRecentRuns();
        }
      } catch (_) {}
    };

    const runAILPlan = async (slug) => {
      const target = String(slug || state.activeApp || '').trim().toLowerCase();
      const payload = buildAILRequest(target, state.forms[target]);
      if (!payload) return { ok: false, error: 'Unsupported app' };
      const resp = await win.fetch(RUN_AIL_URL, {
        method: 'POST',
        credentials: 'omit',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      });
      const data = await resp.json().catch(() => null);
      if (!resp.ok || !data) {
        return {
          ok: false,
          error: (data && (data.reason || data.error)) || `AILANG plan failed (${resp.status})`,
        };
      }
      const res = data.result || data;
      if (!res.ok) {
        return {
          ok: false,
          error: res.error || 'AILANG policy rejected this request',
          result: res,
        };
      }
      state.ailResultByApp[target] = res;
      if (state.activeApp === target) renderPlan();
      return { ok: true, result: res };
    };

    const handlePlanClick = async () => {
      if (state.busy || !isSupportedMCPApp(state.activeApp)) return;
      state.busy = true;
      state.busyKind = 'plan';
      state.noticeText = '';
      renderNotice();
      renderHeaderAndSetup();
      try {
        const res = await runAILPlan(state.activeApp);
        if (!res.ok) {
          state.noticeTone = 'error';
          state.noticeText = res.error;
          renderNotice();
        }
      } catch (err) {
        state.noticeTone = 'error';
        state.noticeText = (err && err.message) ? err.message : 'Network error running AILANG plan';
        renderNotice();
      } finally {
        state.busy = false;
        state.busyKind = '';
        renderHeaderAndSetup();
      }
    };

    const handleRunSubmit = async (ev) => {
      if (ev && typeof ev.preventDefault === 'function') ev.preventDefault();
      const slug = state.activeApp;
      if (state.busy || !isSupportedMCPApp(slug)) return;
      state.busy = true;
      state.busyKind = 'run';
      state.noticeText = '';
      renderNotice();
      renderHeaderAndSetup();
      try {
        // Step 1: Always validate via live AILANG first.
        const planned = await runAILPlan(slug);
        if (!planned.ok) {
          state.noticeTone = 'error';
          state.noticeText = planned.error;
          renderNotice();
          return;
        }

        // Step 2: Ensure connector status is known.
        if (!state.connectorsLoaded) {
          await loadConnectors();
        }
        const status = connectorStatusInfo(state.connectorsByName[slug]);
        if (!status.ready) {
          state.noticeTone = 'warn';
          state.noticeText = `Validated in AILANG. ${status.detail}`;
          renderNotice();
          renderHeaderAndSetup();
          return;
        }

        // Step 3: Invoke generic read-only connector bridge.
        const callPayload = buildConnectorCallRequest(slug, state.forms[slug], planned.result);
        const resp = await win.fetch(CONNECTOR_CALL_URL, {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(callPayload),
        });
        const data = await resp.json().catch(() => null);
        if (!resp.ok || !data) {
          state.noticeTone = 'error';
          state.noticeText = (data && (data.reason || data.error)) || `Connector call failed (${resp.status})`;
          renderNotice();
          return;
        }
        if (data.run && data.run.status === 'error') {
          state.noticeTone = 'error';
          state.noticeText = data.error || data.run.error || 'Connector call returned an error';
          renderNotice();
          await loadRecentRuns(slug);
          return;
        }

        const outArt = data.run && Array.isArray(data.run.outputs) && data.run.outputs[0] ? data.run.outputs[0] : null;
        state.selectedRunIdByApp[slug] = (data.run && data.run.id) || '';
        state.callResultByApp[slug] = {
          tool: data.tool || callPayload.tool,
          truth: data.truth || 'CLAIMED',
          durationMS: data.run ? data.run.duration_ms : 0,
          runRef: data.run_ref || (outArt && data.run ? formatAppRunRef(slug, data.run.id, outArt.name) : ''),
          downloadUrl: outArt ? outArt.download_url : '',
          downloadName: outArt ? outArt.name : 'output.json',
          previewJSON: data.run ? data.run.preview_json : '',
          response: data.response || (data.run ? data.run.preview_json : ''),
        };
        state.outputMode = 'table';
        renderOutput();
        await loadRecentRuns(slug);
      } catch (err) {
        state.noticeTone = 'error';
        state.noticeText = (err && err.message) ? err.message : 'Network error calling connector';
        renderNotice();
      } finally {
        state.busy = false;
        state.busyKind = '';
        renderHeaderAndSetup();
      }
    };

    // ── Wire Events ──
    planBtn.addEventListener('click', handlePlanClick);
    formCard.addEventListener('submit', handleRunSubmit);
    recheckBtn.addEventListener('click', () => loadConnectors());
    refreshRunsBtn.addEventListener('click', () => loadRecentRuns(state.activeApp));

    copySetupBtn.addEventListener('click', () => {
      const text = setupPre.textContent || '';
      if (text && win.navigator && win.navigator.clipboard && win.navigator.clipboard.writeText) {
        win.navigator.clipboard.writeText(text).then(() => {
          copySetupBtn.textContent = 'Copied';
          if (win.setTimeout) win.setTimeout(() => { copySetupBtn.textContent = 'Copy commands'; }, 1400);
        }).catch(() => {});
      }
    });

    copyRefBtn.addEventListener('click', () => {
      const out = state.callResultByApp[state.activeApp];
      const ref = out && out.runRef;
      if (ref && win.navigator && win.navigator.clipboard && win.navigator.clipboard.writeText) {
        win.navigator.clipboard.writeText(ref).then(() => {
          copyRefBtn.textContent = 'Copied ref';
          if (win.setTimeout) win.setTimeout(renderOutput, 1400);
        }).catch(() => {});
      }
    });

    viewToggleBtn.addEventListener('click', () => {
      state.outputMode = state.outputMode === 'table' ? 'json' : 'table';
      renderOutput();
    });

    const activateApp = (slug) => {
      const clean = String(slug || '').trim().toLowerCase();
      if (!isSupportedMCPApp(clean)) return false;
      const changed = state.activeApp !== clean;
      state.activeApp = clean;
      shell.setAttribute('data-mcp-app', clean);
      if (changed) {
        state.noticeText = '';
        renderNotice();
        renderFormFields();
      }
      renderHeaderAndSetup();
      renderPlan();
      renderOutput();
      renderRecentRuns();
      if (!state.connectorsLoaded) loadConnectors();
      if (!state.runsLoadedByApp[clean]) loadRecentRuns(clean);
      return true;
    };

    const mountIntoAppsSpace = () => {
      const space = doc.getElementById('apps-space');
      if (!space) return false;
      if (shell.parentNode !== space) {
        space.appendChild(shell);
      }
      const active = (space.dataset && space.dataset.activeApp)
        ? String(space.dataset.activeApp).trim().toLowerCase()
        : (typeof space.getAttribute === 'function' ? String(space.getAttribute('data-active-app') || '').trim().toLowerCase() : '');
      if (!space.hidden && isSupportedMCPApp(active)) {
        activateApp(active);
      }
      return true;
    };

    mountIntoAppsSpace();

    if (typeof win.MutationObserver === 'function') {
      const space = doc.getElementById('apps-space');
      if (space) {
        const obs = new win.MutationObserver(() => mountIntoAppsSpace());
        obs.observe(space, { childList: true, attributes: true, attributeFilter: ['hidden', 'data-active-app'] });
      }
    }

    const instance = {
      panel: shell,
      state,
      mountIntoAppsSpace,
      activateApp,
      loadConnectors,
      loadRecentRuns,
      runAILPlan,
      handlePlanClick,
      handleRunSubmit,
      selectRun,
    };
    if (globalThis.WorldMCPWorkbench) {
      globalThis.WorldMCPWorkbench._instance = instance;
    }
    return instance;
  }

  globalThis.WorldMCPWorkbench = {
    SUPPORTED_APPS,
    APP_SPECS,
    isSupportedMCPApp,
    safeBlobHref,
    formatAppRunRef,
    formatRunTime,
    formatDuration,
    connectorStatusInfo,
    buildAILRequest,
    buildConnectorCallRequest,
    extractTabularRows,
    formatPrettyOutput,
    renderA2UICardsToDOM,
    initMCPWorkbench,
  };

  if (typeof document !== 'undefined' && typeof window !== 'undefined') {
    const boot = () => initMCPWorkbench(document, window);
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', boot, { once: true });
    } else {
      boot();
    }
  }
})();
