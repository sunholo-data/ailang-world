// Interactive Agent Session Search (agentq) Workbench — mounts inside /surface#apps.
// Talks to POST /surface/apps/agentq/run, GET /surface/app-runs.json, and GET /surface/app-runs/blob.
(() => {
  'use strict';

  const AGENTQ_RUN_URL = '/surface/apps/agentq/run';
  const AGENTQ_RUNS_LIST_URL = '/surface/app-runs.json?app=agentq&limit=20';

  const QUERY_MODES = [
    { id: 'weekly', label: 'Weekly Tokens', hint: 'Weekly token totals & session counts across classes' },
    { id: 'projects', label: 'Top Projects', hint: 'Top repositories ranked by token usage & sessions' },
    { id: 'models', label: 'Models', hint: 'Model & tool call breakdown across local archive' },
    { id: 'sessions', label: 'Repo Sessions', hint: 'Individual sessions for a specific repository' },
    { id: 'grep', label: 'Transcript Grep', hint: 'Full-text search across redacted session transcripts' },
  ];

  const CLASS_OPTIONS = [
    { value: '', label: 'All classes' },
    { value: 'interactive', label: 'interactive' },
    { value: 'automated', label: 'automated' },
    { value: 'eval', label: 'eval' },
  ];

  const COLUMN_PRIORITY = [
    'week', 'repo', 'started', 'ts', 'month', 'host', 'tool', 'model',
    'class', 'launch', 'type', 'interactive', 'automated', 'eval', 'total',
    'calls', 'output', 'input', 'cache_read', 'sessions', 'first', 'last',
    'session_id', 'session', 'context',
  ];

  const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

  function formatBytes(bytes) {
    const n = Number(bytes);
    if (!Number.isFinite(n) || n < 0) return '0 B';
    if (n < 1024) return n + ' B';
    if (n < 1024 * 1024) return (n / 1024).toFixed(1) + ' KB';
    return (n / (1024 * 1024)).toFixed(2) + ' MB';
  }

  function shortSha(hex) {
    const clean = String(hex || '').replace(/^sha256:/, '').trim();
    return clean ? clean.slice(0, 8) : '';
  }

  function formatDuration(ms) {
    const n = Number(ms);
    if (!Number.isFinite(n) || n < 0) return '';
    if (n < 1000) return Math.round(n) + ' ms';
    return (n / 1000).toFixed(1) + ' s';
  }

  function formatRunTime(iso) {
    const s = String(iso || '').trim();
    const m = s.match(/^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})/);
    return m ? m[1] + ' ' + m[2] + 'Z' : s;
  }

  function ensureDownloadURL(rawUrl) {
    const u = String(rawUrl || '').trim();
    if (!u) return '';
    if (u.includes('download=1')) return u;
    return u + (u.includes('?') ? '&download=1' : '?download=1');
  }

  function formatCellValue(val) {
    if (val === null || val === undefined) return '';
    if (typeof val === 'number' && Number.isFinite(val)) {
      return val.toLocaleString('en-US');
    }
    if (typeof val === 'object') {
      try { return JSON.stringify(val); } catch (_) { return String(val); }
    }
    return String(val);
  }

  function parseTableRows(previewJson) {
    if (!previewJson || typeof previewJson !== 'string') return null;
    try {
      const parsed = JSON.parse(previewJson);
      if (!Array.isArray(parsed)) return null;
      return parsed.filter(row => row && typeof row === 'object' && !Array.isArray(row));
    } catch (_) {
      return null;
    }
  }

  function orderColumns(rows) {
    if (!Array.isArray(rows) || rows.length === 0) return [];
    const seen = new Set();
    for (const row of rows) {
      for (const k of Object.keys(row)) seen.add(k);
    }
    const cols = [];
    for (const k of COLUMN_PRIORITY) {
      if (seen.has(k)) {
        cols.push(k);
        seen.delete(k);
      }
    }
    const rest = Array.from(seen).sort();
    return cols.concat(rest);
  }

  function pickDefaultTab(run) {
    if (!run || typeof run !== 'object') return 'table';
    const rows = parseTableRows(run.preview_json);
    if (rows !== null) return 'table';
    if (run.preview_markdown) return 'markdown';
    if (run.preview_json) return 'json';
    return 'table';
  }

  function visibleFiltersForMode(mode) {
    switch (mode) {
      case 'weekly':
        return { since: true, repo: false, repoRequired: false, className: false, text: false, limit: false };
      case 'projects':
        return { since: true, repo: false, repoRequired: false, className: true, text: false, limit: true };
      case 'models':
        return { since: true, repo: false, repoRequired: false, className: false, text: false, limit: true };
      case 'sessions':
        return { since: true, repo: true, repoRequired: true, className: false, text: false, limit: true };
      case 'grep':
        return { since: true, repo: true, repoRequired: false, className: false, text: true, limit: true };
      default:
        return { since: true, repo: false, repoRequired: false, className: false, text: false, limit: true };
    }
  }

  function buildAgentQPayload(state) {
    if (!state || typeof state !== 'object') {
      return { error: 'Missing query state.' };
    }
    const query = String(state.query || '').trim().toLowerCase();
    if (!QUERY_MODES.some(m => m.id === query)) {
      return { error: 'Select a valid query mode.' };
    }
    const payload = { query };

    const since = String(state.since || '').trim();
    if (since) {
      if (!DATE_RE.test(since)) {
        return { error: 'Since date must match YYYY-MM-DD.' };
      }
      payload.since = since;
    }

    const repo = String(state.repo || '').trim();
    if (query === 'sessions' || query === 'grep') {
      if (repo.startsWith('-')) {
        return { error: 'Repo filter cannot start with "-".' };
      }
      if (query === 'sessions' && !repo) {
        return { error: 'Enter a repository name for Repo Sessions.' };
      }
      if (repo) payload.repo = repo;
    }

    if (query === 'projects') {
      const cls = String(state.classFilter || '').trim().toLowerCase();
      if (cls) {
        if (!CLASS_OPTIONS.some(o => o.value === cls)) {
          return { error: 'Select a valid class filter.' };
        }
        payload.class = cls;
      }
    }

    if (query === 'grep') {
      const text = String(state.text || '').trim();
      if (!text) {
        return { error: 'Enter search text for Transcript Grep.' };
      }
      if (text.startsWith('-')) {
        return { error: 'Search text cannot start with "-".' };
      }
      if (text.length > 200) {
        return { error: 'Search text must be 200 characters or fewer.' };
      }
      payload.text = text;
    }

    if (query !== 'weekly') {
      const rawLimit = state.limit;
      if (rawLimit !== '' && rawLimit !== null && rawLimit !== undefined) {
        const parsed = Number(rawLimit);
        if (!Number.isInteger(parsed) || parsed < 1 || parsed > 500) {
          return { error: 'Limit must be a whole number between 1 and 500.' };
        }
        payload.limit = parsed;
      }
    }

    return { payload };
  }

  function initAgentQWorkbench(doc, win) {
    if (!doc || !win) return null;

    const state = {
      query: 'weekly',
      since: '',
      repo: '',
      classFilter: '',
      text: '',
      limit: 50,
      running: false,
      elapsedTimer: null,
      startedAt: 0,
      error: '',
      activeRun: null,
      previewTab: 'table',
      history: [],
      historyLoaded: false,
    };

    const el = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    const panel = el('section', 'aqw-panel');
    panel.id = 'agentq-workbench';
    panel.setAttribute('aria-label', 'Agent Session Search (agentq) Workbench');

    // Header
    const header = el('div', 'aqw-header');
    const titleWrap = el('div', 'aqw-title-wrap');
    const titleRow = el('div', 'aqw-title-row');
    titleRow.append(
      el('h2', 'aqw-title', 'Agent Session Search (agentq) Workbench'),
      el('span', 'aqw-badge', 'offline · --local')
    );
    titleWrap.append(
      titleRow,
      el('p', 'aqw-subtitle', 'Query the local redacted DuckDB/Parquet session archive and export CSV, Markdown, or JSON results.')
    );
    header.append(titleWrap);
    panel.append(header);

    // Body (left controls, right result)
    const body = el('div', 'aqw-body');
    const controls = el('div', 'aqw-controls');

    // Query mode pills
    const modeField = el('div', 'aqw-field');
    modeField.append(el('span', 'aqw-label', 'Query mode'));
    const modePills = el('div', 'aqw-mode-pills');
    modePills.setAttribute('role', 'group');
    modePills.setAttribute('aria-label', 'AgentQ query mode');

    const modeHint = el('span', 'aqw-mode-hint', QUERY_MODES[0].hint);
    const modeButtons = new Map();

    for (const mode of QUERY_MODES) {
      const btn = el('button', 'aqw-mode-pill', mode.label);
      btn.type = 'button';
      btn.id = 'aqw-mode-' + mode.id;
      btn.dataset.mode = mode.id;
      btn.addEventListener('click', () => {
        state.query = mode.id;
        state.error = '';
        renderError();
        syncControlsUI();
      });
      modeButtons.set(mode.id, btn);
      modePills.append(btn);
    }
    modeField.append(modePills, modeHint);

    // Dynamic filters
    const filtersBox = el('div', 'aqw-filters');

    const sinceField = el('div', 'aqw-field');
    const sinceLabel = el('label', 'aqw-label', 'Since (optional)');
    sinceLabel.setAttribute('for', 'aqw-since');
    const sinceInput = el('input', 'aqw-input');
    sinceInput.type = 'date';
    sinceInput.id = 'aqw-since';
    sinceInput.addEventListener('input', () => { state.since = sinceInput.value; });
    sinceField.append(sinceLabel, sinceInput);

    const repoField = el('div', 'aqw-field');
    const repoLabel = el('label', 'aqw-label', 'Repo');
    repoLabel.setAttribute('for', 'aqw-repo');
    const repoInput = el('input', 'aqw-input');
    repoInput.type = 'text';
    repoInput.id = 'aqw-repo';
    repoInput.placeholder = 'e.g. ailang-world';
    repoInput.addEventListener('input', () => { state.repo = repoInput.value; });
    repoField.append(repoLabel, repoInput);

    const classField = el('div', 'aqw-field');
    const classLabel = el('label', 'aqw-label', 'Class');
    classLabel.setAttribute('for', 'aqw-class');
    const classSelect = el('select', 'aqw-select');
    classSelect.id = 'aqw-class';
    for (const opt of CLASS_OPTIONS) {
      const o = el('option', '', opt.label);
      o.value = opt.value;
      classSelect.append(o);
    }
    classSelect.addEventListener('change', () => { state.classFilter = classSelect.value; });
    classField.append(classLabel, classSelect);

    const textField = el('div', 'aqw-field');
    const textLabel = el('label', 'aqw-label', 'Search text');
    textLabel.setAttribute('for', 'aqw-text');
    const textInput = el('input', 'aqw-input');
    textInput.type = 'text';
    textInput.id = 'aqw-text';
    textInput.maxLength = 200;
    textInput.placeholder = 'Search redacted transcripts…';
    textInput.addEventListener('input', () => { state.text = textInput.value; });
    textField.append(textLabel, textInput);

    const limitField = el('div', 'aqw-field');
    const limitLabel = el('label', 'aqw-label', 'Limit (1–500)');
    limitLabel.setAttribute('for', 'aqw-limit');
    const limitInput = el('input', 'aqw-input');
    limitInput.type = 'number';
    limitInput.id = 'aqw-limit';
    limitInput.min = '1';
    limitInput.max = '500';
    limitInput.value = String(state.limit);
    limitInput.addEventListener('input', () => { state.limit = limitInput.value; });
    limitField.append(limitLabel, limitInput);

    filtersBox.append(textField, repoField, classField, sinceField, limitField);

    // Run button & error banner
    const runBtn = el('button', 'aqw-run-btn', 'Run Query');
    runBtn.type = 'button';
    runBtn.id = 'aqw-run-btn';

    const errorBox = el('div', 'aqw-error');
    errorBox.id = 'aqw-error';
    errorBox.setAttribute('role', 'alert');
    errorBox.hidden = true;

    const renderError = () => {
      if (!state.error) {
        errorBox.hidden = true;
        errorBox.textContent = '';
      } else {
        errorBox.hidden = false;
        errorBox.textContent = state.error;
      }
    };

    const syncRunButton = () => {
      runBtn.innerHTML = '';
      if (state.running) {
        runBtn.disabled = true;
        const elapsed = ((Date.now() - state.startedAt) / 1000).toFixed(1);
        runBtn.append(
          el('span', 'aqw-spinner'),
          el('span', '', 'Running… ' + elapsed + 's')
        );
        return;
      }
      runBtn.disabled = false;
      const activeMode = QUERY_MODES.find(m => m.id === state.query);
      runBtn.textContent = 'Run ' + (activeMode ? activeMode.label : 'Query');
    };

    const syncControlsUI = () => {
      for (const [id, btn] of modeButtons.entries()) {
        btn.setAttribute('aria-pressed', String(state.query === id));
      }
      const activeMode = QUERY_MODES.find(m => m.id === state.query);
      modeHint.textContent = activeMode ? activeMode.hint : '';

      const vis = visibleFiltersForMode(state.query);
      sinceField.hidden = !vis.since;
      repoField.hidden = !vis.repo;
      repoLabel.textContent = vis.repoRequired ? 'Repo (required)' : 'Repo (optional)';
      classField.hidden = !vis.className;
      textField.hidden = !vis.text;
      limitField.hidden = !vis.limit;
      syncRunButton();
    };

    for (const inp of [repoInput, textInput, limitInput, sinceInput]) {
      inp.addEventListener('keydown', (ev) => {
        if (ev.key === 'Enter') {
          ev.preventDefault();
          executeRun();
        }
      });
    }

    controls.append(modeField, filtersBox, runBtn, errorBox);

    // Result panel
    const resultPane = el('div', 'aqw-result');
    resultPane.id = 'aqw-result';

    const renderTable = (rows) => {
      if (!rows || rows.length === 0) {
        const empty = el('div', 'aqw-table-empty', 'No matching rows returned.');
        return empty;
      }
      const cols = orderColumns(rows);
      const wrap = el('div', 'aqw-table-wrap');
      const table = el('table', 'aqw-table');
      const thead = el('thead');
      const headTr = el('tr');
      for (const col of cols) {
        headTr.append(el('th', '', col));
      }
      thead.append(headTr);
      table.append(thead);

      const tbody = el('tbody');
      for (const row of rows) {
        const tr = el('tr');
        for (const col of cols) {
          const val = row[col];
          const isNum = typeof val === 'number' && Number.isFinite(val);
          const td = el('td', isNum ? 'is-num' : (col === 'context' ? 'is-context' : ''), formatCellValue(val));
          tr.append(td);
        }
        tbody.append(tr);
      }
      table.append(tbody);
      wrap.append(table);
      return wrap;
    };

    const renderResult = () => {
      resultPane.innerHTML = '';
      const run = state.activeRun;
      if (!run) {
        const empty = el('div', 'aqw-result-empty');
        empty.append(
          el('strong', '', 'Ready to search agent sessions'),
          el('span', '', 'Choose a query mode on the left and click Run Query, or select a recent run below.')
        );
        resultPane.append(empty);
        return;
      }

      const rows = parseTableRows(run.preview_json);
      const meta = el('div', 'aqw-result-meta');
      const statusWrap = el('div', 'aqw-result-status');
      const pill = el('span', 'aqw-status-pill ' + (run.status === 'ok' ? 'is-ok' : 'is-error'), run.status || 'ok');
      const inputSummary = (run.inputs && run.inputs[0] && run.inputs[0].name) || run.action || 'query';
      statusWrap.append(pill, el('span', 'aqw-result-summary', inputSummary));
      if (rows !== null) {
        statusWrap.append(el('span', 'aqw-row-badge', rows.length + (rows.length === 1 ? ' row' : ' rows')));
      }
      if (run.duration_ms !== undefined) {
        statusWrap.append(el('span', 'aqw-result-id', '· ' + formatDuration(run.duration_ms)));
      }
      meta.append(statusWrap, el('span', 'aqw-result-id', run.id || ''));
      resultPane.append(meta);

      if (run.error) {
        resultPane.append(el('div', 'aqw-error', run.error));
      }

      const outputs = Array.isArray(run.outputs) ? run.outputs : [];
      if (outputs.length > 0) {
        const outList = el('div', 'aqw-outputs');
        for (const art of outputs) {
          const item = el('div', 'aqw-output-pill');
          item.append(
            el('span', 'aqw-output-name', art.name || 'output'),
            el('span', 'aqw-output-meta', formatBytes(art.bytes) + (art.sha256 ? ' · ' + shortSha(art.sha256) : ''))
          );
          if (art.download_url) {
            const link = el('a', 'aqw-download-link', 'Download');
            link.href = ensureDownloadURL(art.download_url);
            link.setAttribute('download', art.name || '');
            item.append(link);
          }
          outList.append(item);
        }
        resultPane.append(outList);
      }

      const hasTable = rows !== null;
      const hasMd = Boolean(run.preview_markdown);
      const hasJson = Boolean(run.preview_json);
      if (hasTable || hasMd || hasJson) {
        const bar = el('div', 'aqw-preview-bar');
        const tabs = el('div', 'aqw-tabs');
        tabs.setAttribute('role', 'tablist');

        const addTab = (id, label, enabled) => {
          const btn = el('button', 'aqw-tab-btn', label);
          btn.type = 'button';
          btn.setAttribute('role', 'tab');
          btn.setAttribute('aria-selected', String(state.previewTab === id));
          btn.disabled = !enabled;
          btn.addEventListener('click', () => { state.previewTab = id; renderResult(); });
          tabs.append(btn);
        };

        addTab('table', 'Table' + (hasTable ? ' (' + rows.length + ')' : ''), hasTable);
        addTab('markdown', 'Markdown', hasMd);
        addTab('json', 'Raw JSON', hasJson);
        bar.append(tabs);

        if (hasMd) {
          const copyBtn = el('button', 'aqw-copy-btn', 'Copy Markdown');
          copyBtn.type = 'button';
          copyBtn.addEventListener('click', async () => {
            try {
              if (win.navigator && win.navigator.clipboard && win.navigator.clipboard.writeText) {
                await win.navigator.clipboard.writeText(run.preview_markdown);
                copyBtn.textContent = 'Copied!';
                win.setTimeout(() => { copyBtn.textContent = 'Copy Markdown'; }, 1500);
              }
            } catch (_) {
              copyBtn.textContent = 'Copy failed';
            }
          });
          bar.append(copyBtn);
        }
        resultPane.append(bar);

        if (state.previewTab === 'table' && hasTable) {
          resultPane.append(renderTable(rows));
        } else {
          const pre = el('pre', 'aqw-preview-pre');
          pre.textContent = state.previewTab === 'json'
            ? (run.preview_json || '(no JSON preview)')
            : (run.preview_markdown || '(no Markdown preview)');
          resultPane.append(pre);
        }
      }
    };

    body.append(controls, resultPane);
    panel.append(body);

    // Recent runs history
    const historySection = el('div', 'aqw-history');
    const historyHead = el('div', 'aqw-history-head');
    historyHead.append(el('span', 'aqw-history-title', 'Recent AgentQ Runs'));
    const historyList = el('div', 'aqw-history-list');
    historyList.id = 'aqw-history-list';
    historySection.append(historyHead, historyList);
    panel.append(historySection);

    const renderHistory = () => {
      historyList.innerHTML = '';
      if (!state.history.length) {
        historyList.append(el('span', 'aqw-history-empty', 'No agentq runs recorded yet.'));
        return;
      }
      for (const run of state.history) {
        const label = (run.inputs && run.inputs[0] && run.inputs[0].name) || run.action || run.id;
        const btn = el('button', 'aqw-history-item' + (state.activeRun && state.activeRun.id === run.id ? ' is-selected' : ''));
        btn.type = 'button';
        btn.append(
          el('span', 'aqw-status-pill ' + (run.status === 'ok' ? 'is-ok' : 'is-error'), run.status === 'ok' ? 'ok' : 'err'),
          el('span', 'aqw-history-query', label),
          el('span', 'aqw-history-meta', formatRunTime(run.created_at))
        );
        btn.addEventListener('click', () => {
          state.activeRun = run;
          state.previewTab = pickDefaultTab(run);
          state.error = '';
          renderError();
          renderResult();
          renderHistory();
        });
        historyList.append(btn);
      }
    };

    const loadHistory = async () => {
      if (typeof win.fetch !== 'function') return;
      try {
        const resp = await win.fetch(AGENTQ_RUNS_LIST_URL, {
          cache: 'no-store',
          credentials: 'omit',
        });
        if (!resp.ok) return;
        const data = await resp.json();
        if (data && Array.isArray(data.runs)) {
          state.history = data.runs;
          state.historyLoaded = true;
          renderHistory();
        }
      } catch (_) {}
    };

    const executeRun = async () => {
      if (state.running) return;
      const built = buildAgentQPayload(state);
      if (built.error) {
        state.error = built.error;
        renderError();
        return;
      }
      state.running = true;
      state.startedAt = Date.now();
      state.error = '';
      renderError();
      syncRunButton();
      if (win.setInterval) {
        state.elapsedTimer = win.setInterval(syncRunButton, 200);
      }

      try {
        const resp = await win.fetch(AGENTQ_RUN_URL, {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(built.payload),
        });
        const data = await resp.json().catch(() => null);
        if (!resp.ok) {
          const msg = (data && (data.reason || data.error)) || ('Request failed (' + resp.status + ')');
          state.error = msg;
          renderError();
          return;
        }
        if (data && data.schema === 'world/app-run/v1') {
          state.activeRun = data;
          state.previewTab = pickDefaultTab(data);
          if (data.status === 'error' && data.error) {
            state.error = data.error;
            renderError();
          }
          renderResult();
          loadHistory();
        }
      } catch (err) {
        state.error = (err && err.message) ? err.message : 'Network error running agentq';
        renderError();
      } finally {
        state.running = false;
        if (state.elapsedTimer && win.clearInterval) {
          win.clearInterval(state.elapsedTimer);
          state.elapsedTimer = null;
        }
        syncRunButton();
      }
    };

    runBtn.addEventListener('click', executeRun);

    syncControlsUI();
    renderResult();
    renderHistory();

    const mountIntoAppsSpace = () => {
      const space = doc.getElementById('apps-space');
      if (!space) return false;
      const activeBar = doc.getElementById('apps-active-bar');
      const docparseEl = doc.getElementById('docparse-workbench');
      const assistantEl = doc.getElementById('assistant-workbench');
      const catalogSlot = doc.getElementById('apps-catalog-slot');

      if (docparseEl && docparseEl.parentNode === space) {
        if (panel.parentNode !== space || docparseEl.nextSibling !== panel) {
          space.insertBefore(panel, docparseEl.nextSibling);
        }
      } else if (activeBar && activeBar.parentNode === space) {
        if (panel.parentNode !== space || activeBar.nextSibling !== panel) {
          space.insertBefore(panel, activeBar.nextSibling);
        }
      } else if (assistantEl && assistantEl.parentNode === space) {
        if (panel.parentNode !== space || assistantEl.nextSibling !== panel) {
          space.insertBefore(panel, assistantEl.nextSibling);
        }
      } else if (catalogSlot && catalogSlot.parentNode === space) {
        if (panel.parentNode !== space || panel.nextSibling !== catalogSlot) {
          space.insertBefore(panel, catalogSlot);
        }
      } else if (panel.parentNode !== space) {
        space.appendChild(panel);
      }
      const isAgentqActive = Boolean(space.dataset && space.dataset.activeApp === 'agentq');
      if (!space.hidden && isAgentqActive && !state.historyLoaded) {
        loadHistory();
      }
      return true;
    };

    const selectRun = (run) => {
      if (!run || typeof run !== 'object') return;
      state.activeRun = run;
      state.previewTab = pickDefaultTab(run);
      state.error = '';
      renderError();
      renderResult();
      renderHistory();
    };

    const handleHash = () => {
      const hash = (win.location && win.location.hash) || '';
      if (hash === '#agentq' || hash === '#apps/agentq') {
        mountIntoAppsSpace();
        if (!state.historyLoaded) loadHistory();
      }
    };

    mountIntoAppsSpace();
    if (typeof win.MutationObserver === 'function') {
      const space = doc.getElementById('apps-space');
      if (space) {
        const obs = new win.MutationObserver(() => mountIntoAppsSpace());
        obs.observe(space, { childList: true, attributes: true, attributeFilter: ['hidden', 'data-active-app'] });
      }
    }
    if (typeof win.addEventListener === 'function') {
      win.addEventListener('hashchange', handleHash);
    }
    handleHash();

    const instance = {
      panel,
      state,
      mountIntoAppsSpace,
      loadHistory,
      executeRun,
      selectRun,
    };
    if (globalThis.WorldAgentQWorkbench) {
      globalThis.WorldAgentQWorkbench._instance = instance;
    }
    return instance;
  }

  globalThis.WorldAgentQWorkbench = {
    QUERY_MODES,
    CLASS_OPTIONS,
    formatBytes,
    shortSha,
    formatDuration,
    formatRunTime,
    ensureDownloadURL,
    formatCellValue,
    parseTableRows,
    orderColumns,
    pickDefaultTab,
    visibleFiltersForMode,
    buildAgentQPayload,
    initAgentQWorkbench,
  };

  if (typeof document !== 'undefined' && typeof window !== 'undefined') {
    const boot = () => initAgentQWorkbench(document, window);
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', boot, { once: true });
    } else {
      boot();
    }
  }
})();
