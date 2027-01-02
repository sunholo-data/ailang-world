(function (root) {
  'use strict';

  const schema = 'world/surface-trajectory/v1';
  const labels = {
    'session-started': 'Session started', 'turn-started': 'Turn started', 'turn-completed': 'Turn completed',
    'turn-failed': 'Turn failed', 'item-completed': 'Item completed', 'assistant-event': 'Assistant event',
    'run-result': 'Run result', 'tool-called': 'Tool called', 'tool-result': 'Tool result'
  };

  function trajectoryPath(brane, at) {
    return '/surface/trajectory.json?brane=' + encodeURIComponent(brane) + '&at=' + encodeURIComponent(at);
  }

  function append(parent, tag, text, className) {
    const el = parent.ownerDocument.createElement(tag);
    if (className) el.className = className;
    if (text !== undefined) el.textContent = text;
    parent.append(el);
    return el;
  }

  function baseTarget(target) {
    return typeof target === 'string' ? target.replace(/:\d+-\d+$/, '') : '';
  }

  function shortTime(iso) {
    if (typeof iso !== 'string' || !iso) return '';
    const match = /T(\d{2}:\d{2}:\d{2})/.exec(iso);
    return match ? match[1] + ' UTC' : iso;
  }

  // Collapse consecutive calls to the same tool, surface, status, and base file path
  // so ranged file reads or repeated searches scan as one high-signal row.
  // Egress proxy and MCP connector calls carry per-call audit/truth metadata and stay unmerged.
  function collapseCalls(calls) {
    if (!Array.isArray(calls)) return [];
    const groups = [];
    for (const row of calls) {
      const base = baseTarget(row.target);
      const status = row.status && row.status !== 'ok' ? row.status : '';
      const prev = groups.at(-1);
      if (!row.egress && !row.connector && prev && !prev.egress && !prev.connector && prev.tool === row.tool && prev.surface === row.surface && prev.status === status && prev.base === base) {
        prev.contiguous = prev.contiguous !== false && row.entry === prev.lastEntry + 1;
        prev.count++;
        prev.lastEntry = row.entry;
        prev.at = row.at || prev.at;
        if (row.target !== prev.target) prev.target = base;
      } else {
        groups.push({
          tool: row.tool, surface: row.surface, status, base,
          target: row.target || '', count: 1, contiguous: true,
          firstEntry: row.entry, lastEntry: row.entry, at: row.at || '',
          egress: row.egress || null,
          connector: row.connector || null
        });
      }
    }
    return groups;
  }

  function isHighSignalCall(c) {
    return Boolean(c && (c.egress || c.connector || (c.status && c.status !== 'ok') || /write|edit|delete|exec|run|cli|egress|proxy|connector|workspace-checkpoint(?!-diff)|workspace-restore/i.test(c.tool || '')));
  }

  function looksLikeFilePath(s) {
    return Boolean(s && !s.startsWith('-') && !/\s/.test(s) && (s.includes('/') || /\.[a-z0-9]{1,8}$/i.test(s)));
  }

  function renderEgressBadges(li, eg) {
    if (!eg || typeof eg !== 'object') return;
    if (eg.handle) {
      li.append(' ');
      const badge = append(li, 'span', 'secret: ' + eg.handle, 'trajectory-secret-badge');
      badge.setAttribute('title', 'Blind secret handle injected host-side (never exposed to episode)');
    }
    if (Number.isSafeInteger(eg.statusCode) && eg.statusCode > 0) {
      li.append(' ');
      append(li, 'span', 'HTTP ' + eg.statusCode, 'trajectory-http-status');
    }
    if (Number.isSafeInteger(eg.budgetRemaining) && eg.budgetRemaining >= 0) {
      li.append(' ');
      append(li, 'span', eg.budgetRemaining + ' left', 'trajectory-budget-badge');
    }
    if (Number.isSafeInteger(eg.redactionCount) && eg.redactionCount > 0) {
      li.append(' ');
      const red = append(li, 'span', 'redacted ×' + eg.redactionCount, 'trajectory-redacted-badge');
      red.setAttribute('title', 'Echoed secret bytes were scrubbed before returning to the episode');
    }
    if (eg.replayed === true) {
      li.append(' ');
      append(li, 'span', 'replayed', 'trajectory-replay-badge');
    }
  }

  function renderConnectorBadges(li, conn) {
    if (!conn || typeof conn !== 'object') return;
    const truth = conn.truth === 'CLAIMED' ? 'CLAIMED' : 'CLAIMED';
    li.append(' ');
    const truthBadge = append(li, 'span', truth, 'trajectory-claimed-badge');
    truthBadge.setAttribute('title', 'External connector output: World verified what was asked and returned, not remote service internals');
    if (conn.mode) {
      li.append(' ');
      append(li, 'span', String(conn.mode), 'trajectory-mode-badge');
    }
    if (Number.isSafeInteger(conn.durationMs) && conn.durationMs >= 0) {
      li.append(' ');
      append(li, 'span', conn.durationMs + 'ms', 'trajectory-http-status');
    }
    if (conn.replayed === true) {
      li.append(' ');
      const rep = append(li, 'span', 'replayed', 'trajectory-replay-badge');
      rep.setAttribute('title', 'Served offline from recorded redacted connector provenance');
    }
  }

  function renderCallRow(list, item) {
    const cpCls = item.tool === 'workspace-checkpoint' ? ' is-checkpoint' : (item.tool === 'workspace-restore' ? ' is-restore' : '');
    const li = append(list, 'li', undefined, 'trajectory-row' + cpCls);
    append(li, 'span', item.tool, 'trajectory-tool' + cpCls);
    const targetText = item.target
      || (item.egress ? [item.egress.method, (item.egress.host || '') + (item.egress.path || '')].filter(Boolean).join(' ') : '')
      || (item.connector ? [item.connector.connector, item.connector.tool].filter(Boolean).join(':') : '');
    if (targetText) {
      li.append(' ');
      const cleanPath = baseTarget(targetText);
      if (!item.egress && !item.connector && looksLikeFilePath(cleanPath)) {
        const btn = append(li, 'button', targetText, 'trajectory-target trajectory-file-btn');
        btn.type = 'button';
        btn.setAttribute('data-file-path', cleanPath);
        btn.setAttribute('data-file-source', /write|edit|delete/i.test(item.tool) ? 'episode-write' : 'episode-read');
      } else {
        append(li, 'code', targetText, 'trajectory-target');
      }
    }
    if (item.egress) renderEgressBadges(li, item.egress);
    if (item.connector) renderConnectorBadges(li, item.connector);
    if (item.count > 1) {
      li.append(' ');
      append(li, 'span', '×' + item.count, 'trajectory-burst');
    }
    if (item.status) {
      li.append(' ');
      append(li, 'span', item.status, 'trajectory-status');
    }
    const entryLabel = item.count > 1 && item.contiguous !== false ? 'entries ' + item.firstEntry + '–' + item.lastEntry : 'entry ' + item.lastEntry;
    li.append(' ');
    const metaWrap = append(li, 'span', undefined, 'trajectory-meta');
    if (item.lastEntry != null) {
      const whyBtn = append(metaWrap, 'button', entryLabel, 'trajectory-why-btn');
      whyBtn.type = 'button';
      whyBtn.setAttribute('data-verb', 'why ' + item.lastEntry);
      whyBtn.setAttribute('title', 'Explain why World allowed ' + entryLabel);
    }
    const tm = shortTime(item.at);
    if (tm) append(metaWrap, 'span', ' · ' + tm);
  }

  function renderEgressCalls(body, egress) {
    const calls = Array.isArray(egress?.calls) ? egress.calls : [];
    if (!egress?.available || !calls.length) return;
    const section = append(body, 'section', undefined, 'trajectory-source');
    section.setAttribute('aria-label', 'Egress proxy calls');
    const head = append(section, 'div', undefined, 'trajectory-source-head');
    append(head, 'h3', 'Egress proxy calls · ' + calls.length);
    const list = append(section, 'ol', undefined, 'trajectory-list');
    for (const eg of calls) {
      const li = append(list, 'li', undefined, 'trajectory-row');
      append(li, 'span', 'Net.Proxy', 'trajectory-tool');
      li.append(' ');
      append(li, 'code', [eg.method, (eg.host || '') + (eg.path || '')].filter(Boolean).join(' '), 'trajectory-target');
      renderEgressBadges(li, eg);
      if (eg.refusal) {
        li.append(' ');
        append(li, 'span', eg.refusal, 'trajectory-status');
      }
      const tm = shortTime(eg.at);
      if (tm) {
        li.append(' ');
        const metaWrap = append(li, 'span', undefined, 'trajectory-meta');
        append(metaWrap, 'span', tm);
      }
    }
    if (egress.truncated) append(section, 'p', 'Only the first recorded egress proxy calls are shown.', 'muted');
  }

  function renderConnectorCalls(body, connectors) {
    const calls = Array.isArray(connectors?.calls) ? connectors.calls : [];
    if (!connectors?.available || !calls.length) return;
    const section = append(body, 'section', undefined, 'trajectory-source');
    section.setAttribute('aria-label', 'Connector calls');
    const head = append(section, 'div', undefined, 'trajectory-source-head');
    append(head, 'h3', 'Connector calls · ' + calls.length);
    const list = append(section, 'ol', undefined, 'trajectory-list');
    for (const cc of calls) {
      const li = append(list, 'li', undefined, 'trajectory-row');
      append(li, 'span', 'Mcp.Call', 'trajectory-tool');
      li.append(' ');
      append(li, 'code', [cc.connector, cc.tool].filter(Boolean).join(':'), 'trajectory-target');
      renderConnectorBadges(li, cc);
      if (cc.refusal) {
        li.append(' ');
        append(li, 'span', cc.refusal, 'trajectory-status');
      }
      const tm = shortTime(cc.at);
      if (tm) {
        li.append(' ');
        const metaWrap = append(li, 'span', undefined, 'trajectory-meta');
        append(metaWrap, 'span', tm);
      }
    }
    if (connectors.truncated) append(section, 'p', 'Only the first recorded connector calls are shown.', 'muted');
  }

  function renderWorldCalls(body, state, source) {
    const section = append(body, 'section', undefined, 'trajectory-source');
    const calls = Array.isArray(source?.calls) ? source.calls : [];
    const total = Number.isSafeInteger(source?.total) && source.total > 0 ? source.total : calls.length;
    const heading = total ? 'World tool calls · ' + total : 'World tool calls';
    section.setAttribute('aria-label', 'World tool calls');
    const head = append(section, 'div', undefined, 'trajectory-source-head');
    append(head, 'h3', heading);
    if (!source?.available) {
      append(section, 'p', 'World tool calls unavailable.', 'muted');
      return;
    }
    if (!calls.length) {
      append(section, 'p', 'No recorded World tool calls.', 'muted');
      return;
    }
    const sigCalls = calls.filter(isHighSignalCall);
    const hasFilter = calls.length > 5 && sigCalls.length > 0 && sigCalls.length < calls.length;
    const onlySig = hasFilter && state.showAllCalls !== true;
    const active = onlySig ? sigCalls : calls;
    if (calls.length > 1) {
      const controls = append(head, 'div', undefined, 'trajectory-controls');
      if (hasFilter) {
        const sigBtn = append(controls, 'button', onlySig ? 'Changes & exec · ' + sigCalls.length + ' ✓' : 'All calls · ' + calls.length);
        sigBtn.type = 'button';
        sigBtn.setAttribute('aria-pressed', String(onlySig));
        sigBtn.addEventListener('click', () => { state.showAllCalls = onlySig; render(state); });
      }
      const newestBtn = append(controls, 'button', state.oldestFirst ? 'Newest first' : 'Newest first ✓');
      newestBtn.type = 'button';
      newestBtn.setAttribute('aria-pressed', String(!state.oldestFirst));
      newestBtn.addEventListener('click', () => { state.oldestFirst = !state.oldestFirst; render(state); });
      const groupBtn = append(controls, 'button', state.ungrouped ? 'Group bursts' : 'Grouped ✓');
      groupBtn.type = 'button';
      groupBtn.setAttribute('aria-pressed', String(!state.ungrouped));
      groupBtn.addEventListener('click', () => { state.ungrouped = !state.ungrouped; render(state); });
    }
    const rows = state.ungrouped
      ? active.map(c => ({ tool: c.tool, surface: c.surface, status: c.status && c.status !== 'ok' ? c.status : '', target: c.target || '', count: 1, firstEntry: c.entry, lastEntry: c.entry, at: c.at || '', egress: c.egress || null }))
      : collapseCalls(active);
    const ordered = state.oldestFirst ? rows : rows.slice().reverse();
    const list = append(section, 'ol', undefined, 'trajectory-list');
    for (const item of ordered) renderCallRow(list, item);
    if (source.truncated) {
      const note = source.total > calls.length
        ? 'Showing the latest ' + calls.length + ' of ' + source.total + ' recorded entries.'
        : 'Only the first recorded entries are shown.';
      append(section, 'p', note, 'muted');
    }
  }

  function group(body, heading, source, items, line, empty) {
    const section = append(body, 'section', undefined, 'trajectory-source');
    section.setAttribute('aria-label', heading);
    const head = append(section, 'div', undefined, 'trajectory-source-head');
    append(head, 'h3', items?.length ? heading + ' · ' + items.length : heading);
    if (!source?.available) {
      append(section, 'p', heading + ' unavailable.', 'muted');
      return;
    }
    if (!Array.isArray(items) || !items.length) {
      append(section, 'p', empty, 'muted');
    } else {
      const list = append(section, 'ol', undefined, 'trajectory-list');
      for (const row of items) {
        const li = append(list, 'li', line(row), 'trajectory-row');
        li.setAttribute('data-harness-row', '1');
      }
    }
    if (source.truncated) append(section, 'p', 'Only the ' + (source.latest ? 'latest' : 'first') + ' recorded entries are shown.', 'muted');
  }

  let current = null;

  function clear() {
    current?.request?.abort();
    current = null;
  }

  function renderOverview(state) {
    const slot = state.overview;
    if (!slot) return;
    slot.replaceChildren();
    if (state.failure) {
      append(slot, 'p', state.failure, 'muted');
      return;
    }
    if (!state.result) {
      append(slot, 'p', 'Loading live tool activity…', 'muted');
      return;
    }
    const world = state.result.world;
    const calls = Array.isArray(world?.calls) ? world.calls : [];
    const total = Number.isSafeInteger(world?.total) && world.total > 0 ? world.total : calls.length;
    if (!world?.available) {
      append(slot, 'p', 'Tool activity unavailable.', 'muted');
      return;
    }
    if (!calls.length) {
      append(slot, 'p', 'No World tool calls recorded yet.', 'muted');
      return;
    }
    const groups = collapseCalls(calls).slice(-6).reverse();
    const list = append(slot, 'ol', undefined, 'overview-trajectory-list');
    for (const item of groups) renderCallRow(list, item);
    const foot = append(slot, 'div', undefined, 'overview-trajectory-foot');
    append(foot, 'span', total + (total === 1 ? ' World call recorded' : ' World calls recorded'), 'muted');
    const openBtn = append(foot, 'button', 'Open full trajectory →', 'link-btn');
    openBtn.type = 'button';
    openBtn.setAttribute('data-jump-tab', 'trajectory');
  }

  function render(state) {
    renderOverview(state);
    const body = state.body;
    if (!body) return;
    body.replaceChildren();
    if (state.failure && !state.result) {
      append(body, 'p', state.failure, 'muted').setAttribute('role', 'status');
      const retry = append(body, 'button', 'Retry');
      retry.type = 'button';
      retry.addEventListener('click', () => load(state));
      return;
    }
    if (!state.result) {
      append(body, 'p', 'Loading recorded trajectory…', 'muted').setAttribute('role', 'status');
      return;
    }
    const { world, harness, egress, connectors } = state.result;
    renderWorldCalls(body, state, world);
    renderEgressCalls(body, egress);
    renderConnectorCalls(body, connectors);
    const harnessNote = !harness?.available
      ? 'Available once the interactive session closes and writes its verified transcript.'
      : 'No recorded harness events.';
    if (harness?.available && Array.isArray(harness.events) && harness.events.length) {
      group(body, 'Harness events', harness, harness.events,
        row => ['Launch ' + row.launch, labels[row.kind] || row.kind, shortTime(row.at)].filter(Boolean).join(' · '),
        'No recorded harness events.');
    }
  }

  async function load(state, background = false) {
    if (state.request || current !== state) return;
    const request = new AbortController();
    state.request = request;
    if (!background) {
      state.failure = '';
      render(state);
    }
    try {
      const response = await state.getJSON(trajectoryPath(state.brane, state.id), request.signal);
      if (current !== state || request.signal.aborted) return;
      if (response.ok && response.body?.schema === schema && response.body.episode === state.episode) {
        state.result = response.body;
        state.failure = '';
        state.loadedAt = Date.now();
      } else if (!background || !state.result) {
        state.failure = response.status === 404 ? 'No verified episode trajectory is available.' : 'The recorded trajectory could not be loaded.';
      }
    } catch (_) {
      if (current !== state || request.signal.aborted) return;
      if (!background || !state.result) state.failure = 'The recorded trajectory could not be loaded.';
    } finally {
      state.request = null;
    }
    render(state);
  }

  function refresh() {
    if (!current || current.request || !current.getJSON) return;
    if (current.loadedAt && Date.now() - current.loadedAt < 800) return;
    load(current, Boolean(current.result));
  }

  function mount(front, node, getJSON, visible) {
    const body = front?.querySelector('[data-trajectory-body]');
    const overview = front?.querySelector('[data-overview-trajectory]') || null;
    const episode = node?.trajectoryEpisode || node?.run?.episode;
    if ((!body && !overview) || !episode || !node.id || !node.brane) return clear();
    if (!current || current.id !== node.id || current.brane !== node.brane || current.episode !== episode) {
      clear();
      current = { id: node.id, brane: node.brane, episode, loadedAt: 0 };
    }
    const state = current;
    if (body && state.body !== body) {
      body.addEventListener('keydown', event => {
        if (event.target.closest?.('input, button, pre')) event.stopPropagation();
      });
    }
    state.body = body;
    state.overview = overview;
    state.getJSON = getJSON;
    if (!visible) return;
    if (state.result || state.failure || state.request) render(state);
    else load(state);
  }

  root.WorldNodeTrajectory = { mount, clear, refresh };
  if (typeof module === 'object' && module.exports) {
    module.exports = { ...module.exports, trajectoryPath, collapseCalls };
  }
})(globalThis);
