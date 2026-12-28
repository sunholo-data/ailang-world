// AILANG World OS Assistant Workbench — mounts at the top of /surface#apps (and #assistant)
// AND as a persistent right-hand floating drawer (⌘J / λ Assistant) across /surface and /surface/repos.
// Talks to POST /surface/apps/assistant/stream (or /run without streaming), POST /surface/schedules, POST /surface/episode-launch,
// and read-only health endpoints (/surface/schedules.json, /surface/allowances.json, /surface/ui-feedback.json).
(() => {
  'use strict';

  const ASSISTANT_RUN_URL = '/surface/apps/assistant/run';
  const ASSISTANT_STREAM_URL = '/surface/apps/assistant/stream';
  const ASSISTANT_CLI_URL = '/surface/apps/assistant/cli';
  const ASSISTANT_SCREENSHOT_URL = '/surface/apps/assistant/screenshot';
  const ASSISTANT_RUNS_URL = '/surface/app-runs.json?app=assistant&limit=5';
  const SCHEDULES_URL = '/surface/schedules';
  const SCHEDULES_JSON_URL = '/surface/schedules.json';
  const ALLOWANCES_JSON_URL = '/surface/allowances.json';
  const UI_FEEDBACK_JSON_URL = '/surface/ui-feedback.json?status=open';
  const APP_EVOLUTION_JSON_URL = '/surface/app-evolution.json';
  const HEALTH_JSON_URL = '/v1/health';
  const EPISODE_LAUNCH_URL = '/surface/episode-launch';
  const EPISODE_LAUNCHES_JSON_URL = '/surface/episode-launches.json';

  const MAX_HISTORY_TURNS = 10;
  const MAX_PERSISTED_TURNS = 30;
  const MAX_PROMPT_LEN = 4000;
  const MAX_SCREENSHOT_WIDTH = 1280;
  const MAX_SCREENSHOT_B64_LEN = 2 * 1024 * 1024;
  const ENGINE_STORAGE_KEY = 'world.assistant.engine';
  const MESSAGES_STORAGE_KEY = 'world.assistant.messages.v1';
  const SPOTLIGHT_STORAGE_KEY = 'world.spotlight.v1';
  const SPOTLIGHT_MAX_AGE_MS = 15000;
  const SPOTLIGHT_DURATION_MS = 3500;
  const SPOTLIGHT_RETRY_MS = 150;
  const SPOTLIGHT_RETRY_MAX_MS = 2000;

  const ENGINE_OPTIONS = [
    { value: 'auto', label: 'AI (Auto — Agy → Codex → Claude)', shortLabel: 'Auto' },
    { value: 'agy', label: 'Agy', shortLabel: 'Agy' },
    { value: 'codex', label: 'Codex (gpt-6.3-astra)', shortLabel: 'Codex' },
    { value: 'claude', label: 'Claude (read-only)', shortLabel: 'Claude' },
    { value: 'instant', label: 'Fast (No LLM, <20ms)', shortLabel: 'Fast' },
  ];
  const VALID_ENGINES = new Set(ENGINE_OPTIONS.map(o => o.value));
  const NEAR_BOTTOM_PX = 48;

  const SVG_NS = 'http://www.w3.org/2000/svg';
  function makeIcon(doc, kind, fallbackText) {
    if (!doc || typeof doc.createElementNS !== 'function') {
      return doc.createTextNode(fallbackText || '');
    }
    const svg = doc.createElementNS(SVG_NS, 'svg');
    svg.setAttribute('width', '14');
    svg.setAttribute('height', '14');
    svg.setAttribute('viewBox', '0 0 16 16');
    svg.setAttribute('fill', 'none');
    svg.setAttribute('stroke', 'currentColor');
    svg.setAttribute('stroke-width', '1.6');
    svg.setAttribute('stroke-linecap', 'round');
    svg.setAttribute('stroke-linejoin', 'round');
    svg.setAttribute('aria-hidden', 'true');
    const add = (tag, attrs) => {
      const n = doc.createElementNS(SVG_NS, tag);
      for (const [k, v] of Object.entries(attrs)) n.setAttribute(k, v);
      svg.appendChild(n);
    };
    if (kind === 'expand') {
      add('path', { d: 'M9.5 2.5h4v4' });
      add('path', { d: 'M13.5 2.5L8.5 7.5' });
      add('path', { d: 'M6.5 13.5h-4v-4' });
      add('path', { d: 'M2.5 13.5l5-5' });
    } else if (kind === 'new') {
      add('path', { d: 'M8 3.2v9.6' });
      add('path', { d: 'M3.2 8h9.6' });
    } else if (kind === 'close') {
      add('path', { d: 'M4 4l8 8' });
      add('path', { d: 'M12 4l-8 8' });
    } else if (kind === 'view') {
      add('circle', { cx: '8', cy: '8', r: '3' });
      add('path', { d: 'M8 1.8v2.2M8 12v2.2M1.8 8H4M12 8h2.2' });
    } else if (kind === 'image') {
      add('rect', { x: '2', y: '3', width: '12', height: '10', rx: '2' });
      add('circle', { cx: '5.5', cy: '6.3', r: '1' });
      add('path', { d: 'M2.5 11.5l3.2-3 2.5 2.3 2.3-2 3 2.7' });
    } else if (kind === 'mic') {
      add('rect', { x: '5.8', y: '2', width: '4.4', height: '7', rx: '2.2' });
      add('path', { d: 'M3.5 7.8a4.5 4.5 0 0 0 9 0' });
      add('path', { d: 'M8 12.3V14.2' });
    }
    return svg;
  }

  // Splits server-sent events out of text that arrives in arbitrary pieces.
  function createSSEParser(onEvent) {
    let rest = '';
    return (text) => {
      rest += text;
      for (let end = rest.indexOf('\n\n'); end >= 0; end = rest.indexOf('\n\n')) {
        const frame = rest.slice(0, end);
        rest = rest.slice(end + 2);
        let name = 'message';
        const data = [];
        for (const line of frame.split('\n')) {
          if (line.startsWith('event:')) name = line.slice(6).trim();
          else if (line.startsWith('data:')) data.push(line.slice(5).replace(/^ /, ''));
        }
        if (data.length > 0) onEvent(name, data.join('\n'));
      }
    };
  }

  // The part of an unfinished reply worth showing: its A2UI card and action proposal
  // sources are hidden, and so is a fence that may still turn into one. Cards arrive with
  // the finished reply after AILANG policy validation.
  const HIDDEN_FENCES = ['```world-a2ui', '```world-action'];
  function visibleStreamText(raw) {
    let text = String(raw || '')
      .replace(/```world-a2ui[\s\S]*?\n```/g, '')
      .replace(/```world-action[\s\S]*?\n```/g, '');
    let cut = -1;
    for (const fence of HIDDEN_FENCES) {
      const open = text.indexOf(fence);
      if (open >= 0 && (cut < 0 || open < cut)) cut = open;
    }
    if (cut >= 0) return text.slice(0, cut);
    for (const fence of HIDDEN_FENCES) {
      for (let n = fence.length - 1; n > 3; n--) {
        if (text.endsWith(fence.slice(0, n))) return text.slice(0, -n);
      }
    }
    return text;
  }

  function isThreadNearBottom(threadEl, threshold) {
    if (!threadEl) return true;
    const limit = typeof threshold === 'number' ? threshold : NEAR_BOTTOM_PX;
    const scrollHeight = Number(threadEl.scrollHeight || 0);
    const clientHeight = Number(threadEl.clientHeight || 0);
    const scrollTop = Number(threadEl.scrollTop || 0);
    if (scrollHeight <= clientHeight) return true;
    return (scrollHeight - clientHeight - scrollTop) <= limit;
  }

  const QUICK_PROMPTS = [
    { id: 'status', label: 'Status & warnings', shortLabel: 'Status', prompt: 'Give me a live status summary and any warnings across World.' },
    { id: 'stale-paused', label: 'Stale allowances & paused schedules', shortLabel: 'Allowances & schedules', prompt: 'Are there any stale standing allowances or paused schedules I should fix?' },
    { id: 'ui-notes', label: 'Open UI notes & errors', shortLabel: 'UI notes', prompt: 'Show open UI feedback notes and recent UI errors.' },
    { id: 'app-runs', label: 'Recent Docparse & AgentQ runs', shortLabel: 'Recent runs', prompt: 'Summarize recent Docparse and AgentQ workbench runs and any failures.' },
    { id: 'build-app', label: '+ Build a new app', shortLabel: '+ New app', primary: true, prompt: 'Build a new World App — guide me through creating a new workbench using world/app-run/v1 and #apps, and prepare a confined episode to build it.' },
  ];

  const A2UI_TONES = new Set(['ok', 'warn', 'error', 'neutral']);
  const A2UI_CHECK_STATUSES = new Set(['done', 'pending', 'blocked', 'warn']);

  function normalizeA2UICards(rawCards) {
    if (!Array.isArray(rawCards)) return [];
    const out = [];
    for (const raw of rawCards) {
      if (!raw || typeof raw !== 'object') continue;
      if (out.length >= 4) break;
      const title = String(raw.title || '').trim();
      const subtitle = String(raw.subtitle || '').trim();
      const badge = String(raw.badge || '').trim();
      const kpis = [];
      if (Array.isArray(raw.kpis)) {
        for (const k of raw.kpis) {
          if (!k || typeof k !== 'object' || kpis.length >= 8) continue;
          const label = String(k.label || '').trim();
          const value = String(k.value !== undefined && k.value !== null ? k.value : '').trim();
          if (!label && !value) continue;
          const toneRaw = String(k.tone || 'neutral').trim().toLowerCase();
          kpis.push({ label, value, tone: A2UI_TONES.has(toneRaw) ? toneRaw : 'neutral' });
        }
      }
      const checklist = [];
      if (Array.isArray(raw.checklist)) {
        for (const item of raw.checklist) {
          if (!item || typeof item !== 'object' || checklist.length >= 12) continue;
          const label = String(item.label || '').trim();
          if (!label) continue;
          const statusRaw = String(item.status || 'pending').trim().toLowerCase();
          checklist.push({
            label,
            status: A2UI_CHECK_STATUSES.has(statusRaw) ? statusRaw : 'pending',
            detail: String(item.detail || '').trim(),
          });
        }
      }
      let table = null;
      if (raw.table && typeof raw.table === 'object' && Array.isArray(raw.table.columns) && raw.table.columns.length > 0) {
        const columns = raw.table.columns.slice(0, 8).map(c => String(c || '').trim());
        const rows = [];
        if (Array.isArray(raw.table.rows)) {
          for (const r of raw.table.rows) {
            if (!Array.isArray(r) || rows.length >= 25) continue;
            rows.push(columns.map((_, idx) => String(idx < r.length && r[idx] !== undefined && r[idx] !== null ? r[idx] : '').trim()));
          }
        }
        table = { columns, rows };
      }
      if (!title && kpis.length === 0 && checklist.length === 0 && !table) continue;
      out.push({
        title: title || 'World Overview',
        subtitle,
        badge,
        kpis,
        checklist,
        table,
      });
    }
    return out;
  }

  function buildAssistantPayload(prompt, engine, history, attachment) {
    const cleanPrompt = String(prompt || '').trim();
    if (!cleanPrompt) {
      return { error: 'Ask a question or click a quick-prompt chip.' };
    }
    if (cleanPrompt.length > MAX_PROMPT_LEN) {
      return { error: 'Prompt exceeds ' + MAX_PROMPT_LEN + ' characters.' };
    }
    const cleanEngine = String(engine || 'auto').trim().toLowerCase();
    if (cleanEngine !== 'auto' && cleanEngine !== 'instant' && cleanEngine !== 'agy' && cleanEngine !== 'codex' && cleanEngine !== 'claude') {
      return { error: 'Engine must be auto, instant, agy, codex, or claude.' };
    }
    const payload = {
      prompt: cleanPrompt,
      engine: cleanEngine,
    };
    if (Array.isArray(history) && history.length > 0) {
      const trimmed = history
        .filter(t => t && (t.role === 'user' || t.role === 'assistant') && String(t.content || '').trim() !== '')
        .slice(-MAX_HISTORY_TURNS)
        .map(t => ({
          role: t.role,
          content: String(t.content).trim().slice(0, MAX_PROMPT_LEN),
        }));
      if (trimmed.length > 0) {
        payload.history = trimmed;
      }
    }
    if (attachment && typeof attachment === 'object') {
      if (attachment.viewContext && typeof attachment.viewContext === 'object') {
        payload.view_context = attachment.viewContext;
      }
      if (typeof attachment.screenshotB64 === 'string' && attachment.screenshotB64.trim() !== '') {
        let raw = attachment.screenshotB64.trim();
        const prefix = 'data:image/png;base64,';
        if (raw.toLowerCase().startsWith(prefix)) {
          raw = raw.slice(prefix.length);
        }
        if (raw.length > MAX_SCREENSHOT_B64_LEN) {
          return { error: 'Attached screenshot exceeds 2 MiB limit.' };
        }
        payload.screenshot_png_b64 = raw;
      }
    }
    return { payload };
  }

  function formatEngineLabel(engine) {
    const e = String(engine || 'instant').trim().toLowerCase();
    if (e === 'agy') return 'agy';
    if (e === 'codex') return 'codex';
    if (e === 'claude') return 'claude';
    return 'instant';
  }

  function safeActionHref(url) {
    const u = String(url || '').trim();
    if (u.startsWith('/') && !u.startsWith('//')) return u;
    return '';
  }

  function safeHashTarget(hash) {
    const h = String(hash || '').trim();
    if (/^#[a-z0-9_-]{1,64}$/i.test(h)) return h;
    return '';
  }

  // Parse inline markdown spans (**bold** and `code`) into plain token descriptors.
  function parseInlineMarkdown(text) {
    const src = String(text || '');
    const tokens = [];
    const re = /(\*\*([^*]+)\*\*|`([^`]+)`)/g;
    let last = 0;
    let m;
    while ((m = re.exec(src)) !== null) {
      if (m.index > last) {
        tokens.push({ type: 'text', value: src.slice(last, m.index) });
      }
      if (m[2] !== undefined) {
        tokens.push({ type: 'strong', value: m[2] });
      } else if (m[3] !== undefined) {
        tokens.push({ type: 'code', value: m[3] });
      }
      last = m.index + m[0].length;
    }
    if (last < src.length) {
      tokens.push({ type: 'text', value: src.slice(last) });
    }
    return tokens;
  }

  // Split a GFM pipe table row into trimmed cell strings, honoring escaped pipes (\|).
  function splitTableRow(rawLine) {
    let s = String(rawLine || '').trim();
    if (!s.includes('|')) return null;
    if (s.startsWith('|')) s = s.slice(1);
    if (s.endsWith('|') && !s.endsWith('\\|')) s = s.slice(0, -1);
    const cells = [];
    let cur = '';
    for (let i = 0; i < s.length; i++) {
      if (s[i] === '\\' && i + 1 < s.length && s[i + 1] === '|') {
        cur += '|';
        i++;
      } else if (s[i] === '|') {
        cells.push(cur.trim());
        cur = '';
      } else {
        cur += s[i];
      }
    }
    cells.push(cur.trim());
    return cells;
  }

  // Parse a GFM pipe table separator row (e.g. "| --- | ---: | :---: |") into alignments.
  function parseTableAlignments(sepLine) {
    const cells = splitTableRow(sepLine);
    if (!cells || cells.length === 0) return null;
    const aligns = [];
    for (const c of cells) {
      if (!/^:?-{3,}:?$/.test(c)) return null;
      const left = c.startsWith(':');
      const right = c.endsWith(':');
      if (left && right) aligns.push('center');
      else if (right) aligns.push('right');
      else if (left) aligns.push('left');
      else aligns.push('');
    }
    return aligns;
  }

  // Parse a Markdown string into safe block descriptors (headings, tables, bullet lists, paragraphs).
  function parseMarkdownBlocks(markdown) {
    const lines = String(markdown || '').replace(/\r\n/g, '\n').split('\n');
    const blocks = [];
    let listItems = null;

    const flushList = () => {
      if (listItems && listItems.length > 0) {
        blocks.push({ type: 'list', items: listItems });
      }
      listItems = null;
    };

    for (let i = 0; i < lines.length; i++) {
      const line = lines[i].trim();
      if (!line) {
        flushList();
        continue;
      }

      // Fenced code block (```lang ... ```)
      if (line.startsWith('```')) {
        flushList();
        const lang = line.slice(3).trim();
        const codeLines = [];
        let j = i + 1;
        while (j < lines.length && lines[j].trim() !== '```') {
          codeLines.push(lines[j]);
          j++;
        }
        blocks.push({ type: 'codeblock', lang, text: codeLines.join('\n') });
        i = j < lines.length ? j : lines.length - 1;
        continue;
      }

      // GFM pipe table: header row + separator row + 1+ body rows
      if (i + 2 < lines.length) {
        const headerCells = splitTableRow(line);
        const aligns = headerCells && headerCells.length > 0 ? parseTableAlignments(lines[i + 1]) : null;
        if (headerCells && aligns && aligns.length === headerCells.length) {
          const rows = [];
          let j = i + 2;
          while (j < lines.length) {
            const bodyLine = lines[j].trim();
            if (!bodyLine) break;
            const rowCells = splitTableRow(bodyLine);
            if (!rowCells) break;
            const normalized = [];
            for (let c = 0; c < headerCells.length; c++) {
              normalized.push(c < rowCells.length ? rowCells[c] : '');
            }
            rows.push(normalized);
            j++;
          }
          if (rows.length > 0) {
            flushList();
            blocks.push({ type: 'table', headers: headerCells, alignments: aligns, rows });
            i = j - 1;
            continue;
          }
        }
      }

      const hMatch = line.match(/^(#{1,4})\s+(.+)$/);
      if (hMatch) {
        flushList();
        blocks.push({ type: 'heading', level: hMatch[1].length, text: hMatch[2].trim() });
        continue;
      }
      const liMatch = line.match(/^[-*]\s+(.+)$/);
      if (liMatch) {
        if (!listItems) listItems = [];
        listItems.push(liMatch[1].trim());
        continue;
      }
      flushList();
      blocks.push({ type: 'paragraph', text: line });
    }
    flushList();
    return blocks;
  }

  function summarizeHealthFromEndpoints(schedulesDoc, allowancesDoc, feedbackDoc) {
    const schedules = Array.isArray(schedulesDoc && schedulesDoc.schedules) ? schedulesDoc.schedules : [];
    const allowances = Array.isArray(allowancesDoc && allowancesDoc.allowances) ? allowancesDoc.allowances : [];
    const feedback = Array.isArray(feedbackDoc && feedbackDoc.items) ? feedbackDoc.items : [];

    let activeEpisodes = 0;
    let pausedSchedules = 0;
    for (const s of schedules) {
      if (s && s.paused) pausedSchedules++;
      if (s && s.active_episode) activeEpisodes++;
    }
    let staleAllowances = 0;
    for (const a of allowances) {
      if (a && a.stale) staleAllowances++;
    }
    let openNotes = 0;
    for (const f of feedback) {
      if (f && (!f.status || f.status === 'open')) openNotes++;
    }
    return {
      active_episodes: activeEpisodes,
      paused_schedules: pausedSchedules,
      stale_allowances: staleAllowances,
      open_ui_notes: openNotes,
    };
  }

  function isElementHiddenOrInAssistant(node) {
    let cur = node;
    while (cur) {
      if (cur.hidden) return true;
      if (typeof cur.getAttribute === 'function' && cur.getAttribute('aria-hidden') === 'true') return true;
      if (cur.id === 'asw-drawer' || cur.id === 'assistant-workbench') return true;
      cur = cur.parentNode;
    }
    return false;
  }

  function captureViewContext(doc, win) {
    const loc = (win && win.location) || {};
    const pathname = String(loc.pathname || '/surface');
    const hash = String(loc.hash || '');
    const search = String(loc.search || '');
    const url = String(loc.href || (pathname + search + hash));
    const title = String((doc && doc.title) || '');

    let activeAngle = '';
    if (pathname.startsWith('/surface/repos')) {
      activeAngle = 'repos';
    } else if (hash === '#assistant') {
      activeAngle = 'assistant';
    } else if (hash === '#apps' || hash === '#files' || hash === '#docparse' || hash === '#agentq' || hash.startsWith('#apps/')) {
      activeAngle = 'apps';
    } else if (hash === '#heads') {
      activeAngle = 'heads';
    } else if (doc && typeof doc.querySelector === 'function') {
      const stage = doc.getElementById ? doc.getElementById('stage') : null;
      const stageView = stage && typeof stage.getAttribute === 'function' ? stage.getAttribute('data-view') : '';
      if (stageView) {
        activeAngle = String(stageView);
      } else {
        const curNav = doc.querySelector('.camera-angles a[aria-current="page"]');
        if (curNav && curNav.textContent) activeAngle = String(curNav.textContent).trim().toLowerCase();
      }
    }
    if (!activeAngle) activeAngle = 'timeline';

    let activeEpisode = '';
    try {
      const params = new URLSearchParams(search);
      activeEpisode = String(params.get('episode') || params.get('ep') || '').trim();
    } catch (_) {}
    if (!activeEpisode && doc && typeof doc.querySelector === 'function') {
      const epNode = doc.querySelector('[data-episode].is-selected, [data-episode][aria-current="true"], [data-active-episode]');
      if (epNode && typeof epNode.getAttribute === 'function') {
        activeEpisode = String(epNode.getAttribute('data-episode') || epNode.getAttribute('data-active-episode') || '').trim();
      }
    }

    let selectedPreset = '';
    try {
      const params = new URLSearchParams(search);
      selectedPreset = String(params.get('preset') || '').trim();
    } catch (_) {}
    if (!selectedPreset && doc && typeof doc.getElementById === 'function') {
      const filterEl = doc.getElementById('preset-filter');
      if (filterEl && typeof filterEl.value === 'string' && filterEl.value.trim()) {
        selectedPreset = filterEl.value.trim();
      }
    }

    const visibleHeadings = [];
    const seenHeadings = new Set();
    if (doc && typeof doc.querySelectorAll === 'function') {
      try {
        const headingNodes = doc.querySelectorAll('h1, h2, h3');
        for (const h of headingNodes) {
          if (isElementHiddenOrInAssistant(h)) continue;
          const txt = String(h.textContent || '').replace(/\s+/g, ' ').trim();
          if (!txt || seenHeadings.has(txt)) continue;
          seenHeadings.add(txt);
          visibleHeadings.push(txt.slice(0, 120));
          if (visibleHeadings.length >= 12) break;
        }
      } catch (_) {}
    }

    const visibleAlerts = [];
    const seenAlerts = new Set();
    if (doc && typeof doc.querySelectorAll === 'function') {
      try {
        const alertNodes = doc.querySelectorAll('[role="alert"], .stale-warn, .pill.err, .pill.warn, .asw-error');
        for (const a of alertNodes) {
          if (isElementHiddenOrInAssistant(a)) continue;
          const txt = String(a.textContent || '').replace(/\s+/g, ' ').trim();
          if (!txt || seenAlerts.has(txt)) continue;
          seenAlerts.add(txt);
          visibleAlerts.push(txt.slice(0, 140));
          if (visibleAlerts.length >= 8) break;
        }
      } catch (_) {}
    }

    let activeApp = '';
    if (doc && typeof doc.getElementById === 'function') {
      const appsSpace = doc.getElementById('apps-space');
      if (appsSpace && appsSpace.dataset && appsSpace.dataset.activeApp) {
        activeApp = String(appsSpace.dataset.activeApp).trim().toLowerCase();
      }
    }
    if (!activeApp) {
      if (hash === '#files' || hash === '#apps/files') activeApp = 'files';
      else if (hash === '#docparse' || hash === '#apps/docparse') activeApp = 'docparse';
      else if (hash === '#agentq' || hash === '#apps/agentq') activeApp = 'agentq';
      else if (hash.startsWith('#apps/')) activeApp = hash.slice('#apps/'.length).trim().toLowerCase();
    }

    let appState = null;
    const appRunRefs = [];
    if (activeApp === 'files' && win && win.WorldFilesWorkbench && win.WorldFilesWorkbench._instance) {
      const st = win.WorldFilesWorkbench._instance.state || {};
      appState = {
        filename: st.filename || '',
        format_label: st.formatLabel || '',
        export_ext: st.exportExt || '',
        view_mode: st.viewMode || '',
        chain_trail: Array.isArray(st.chainTrail) ? st.chainTrail : [],
      };
      if (st.bannerText) appState.last_notice = String(st.bannerText).slice(0, 200);
      if (st.lastSavedRef) appRunRefs.push(st.lastSavedRef);
      if (st.parentRunRef && !appRunRefs.includes(st.parentRunRef)) appRunRefs.push(st.parentRunRef);
    } else if (activeApp === 'docparse' && win && win.WorldDocparseWorkbench && win.WorldDocparseWorkbench._instance) {
      const st = win.WorldDocparseWorkbench._instance.state || {};
      appState = {
        action: st.action || 'parse',
        target_ext: st.targetExt || '',
      };
      if (st.error) appState.last_error = String(st.error).slice(0, 200);
      if (st.activeRun && st.activeRun.id) {
        appState.active_run_id = st.activeRun.id;
        const out = Array.isArray(st.activeRun.outputs) && st.activeRun.outputs[0];
        if (out && out.name) appRunRefs.push('app-run:docparse/' + st.activeRun.id + '/' + out.name);
      }
    } else if (activeApp === 'agentq' && win && win.WorldAgentQWorkbench && win.WorldAgentQWorkbench._instance) {
      const st = win.WorldAgentQWorkbench._instance.state || {};
      appState = { query: st.query || '' };
      if (st.error) appState.last_error = String(st.error).slice(0, 200);
      if (st.activeRun && st.activeRun.id) {
        appState.active_run_id = st.activeRun.id;
        const out = Array.isArray(st.activeRun.outputs) && st.activeRun.outputs[0];
        if (out && out.name) appRunRefs.push('app-run:agentq/' + st.activeRun.id + '/' + out.name);
      }
    }

    const vc = {
      url,
      pathname,
      hash,
      title,
      active_angle: activeAngle,
      active_episode: activeEpisode,
      visible_headings: visibleHeadings,
      visible_alerts: visibleAlerts,
      selected_preset: selectedPreset,
      viewport: {
        w: Number((win && win.innerWidth) || 0),
        h: Number((win && win.innerHeight) || 0),
      },
    };
    if (activeApp) vc.active_app = activeApp;
    if (appState) vc.app_state = appState;
    if (appRunRefs.length > 0) vc.app_run_refs = appRunRefs;
    return vc;
  }

  function bytesToBase64(bytes) {
    let bin = '';
    const chunk = 0x8000;
    for (let i = 0; i < bytes.length; i += chunk) {
      bin += String.fromCharCode.apply(null, bytes.subarray(i, i + chunk));
    }
    return btoa(bin);
  }

  async function captureViewportScreenshot(doc, win) {
    const mediaDevices = win && win.navigator && win.navigator.mediaDevices;
    if (!mediaDevices || typeof mediaDevices.getDisplayMedia !== 'function') {
      return {
        unsupported: true,
        error: 'Screen capture is unavailable in this browser — choose an image file, or paste (⌘V) / drop a PNG into the composer.',
      };
    }
    let stream = null;
    try {
      stream = await mediaDevices.getDisplayMedia({
        video: { preferCurrentTab: true },
        audio: false,
      });
      const video = doc.createElement('video');
      video.muted = true;
      video.playsInline = true;
      video.srcObject = stream;
      await new Promise((resolve, reject) => {
        const onReady = () => resolve();
        video.onloadedmetadata = onReady;
        video.onerror = () => reject(new Error('Failed to load captured video stream'));
        if (video.readyState >= 1) onReady();
      });
      if (typeof video.play === 'function') {
        await video.play().catch(() => {});
      }
      const srcW = Number(video.videoWidth || 1280);
      const srcH = Number(video.videoHeight || 720);
      const scale = srcW > MAX_SCREENSHOT_WIDTH ? (MAX_SCREENSHOT_WIDTH / srcW) : 1;
      const dstW = Math.max(1, Math.round(srcW * scale));
      const dstH = Math.max(1, Math.round(srcH * scale));
      const canvas = doc.createElement('canvas');
      canvas.width = dstW;
      canvas.height = dstH;
      const ctx = canvas.getContext('2d');
      ctx.drawImage(video, 0, 0, dstW, dstH);
      const dataUrl = String(canvas.toDataURL('image/png') || '');
      const prefix = 'data:image/png;base64,';
      const pngB64 = dataUrl.toLowerCase().startsWith(prefix) ? dataUrl.slice(prefix.length) : dataUrl;
      if (!pngB64) {
        return { error: 'Could not encode viewport screenshot as PNG.' };
      }
      if (pngB64.length > MAX_SCREENSHOT_B64_LEN) {
        return { error: 'Captured screenshot exceeds 2 MiB limit.' };
      }
      return { pngB64, width: dstW, height: dstH, canvas };
    } catch (err) {
      const name = err && err.name ? String(err.name) : '';
      if (name === 'NotAllowedError' || name === 'AbortError') {
        return { error: 'Screen capture cancelled. You can also paste or drop a PNG image.' };
      }
      return { error: 'Screen capture unavailable: ' + ((err && err.message) || 'unsupported') };
    } finally {
      if (stream && typeof stream.getTracks === 'function') {
        for (const t of stream.getTracks()) {
          try { t.stop(); } catch (_) {}
        }
      }
    }
  }

  async function captureLoopbackScreenshot(win) {
    if (!win || typeof win.fetch !== 'function') {
      return { error: 'Screen capture is unavailable in this browser — choose an image file, or paste (⌘V) / drop a PNG into the composer.' };
    }
    const loc = win.location || {};
    const payload = {
      pathname: String(loc.pathname || '/surface'),
      search: String(loc.search || ''),
      hash: String(loc.hash || ''),
      width: Math.min(MAX_SCREENSHOT_WIDTH, Math.max(320, Number(win.innerWidth || 1280))),
      height: Math.min(1000, Math.max(240, Number(win.innerHeight || 800))),
    };
    try {
      const res = await win.fetch(ASSISTANT_SCREENSHOT_URL, {
        method: 'POST',
        credentials: 'omit',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      });
      const data = res && typeof res.json === 'function' ? await res.json().catch(() => null) : null;
      if (res && res.ok && data && typeof data.png_b64 === 'string' && data.png_b64.length > 0) {
        return {
          pngB64: data.png_b64,
          width: Number(data.width || payload.width),
          height: Number(data.height || payload.height),
          canvas: null,
        };
      }
    } catch (_) {
      // Fall through to file picker / paste guidance.
    }
    return {
      unsupported: true,
      error: 'Screen capture is unavailable in this browser — choose an image file, or paste (⌘V) / drop a PNG into the composer.',
    };
  }

  async function encodeImageFileToPNG(file, doc, win) {
    if (!file) return { error: 'No image file provided.' };
    if (win && typeof win.createImageBitmap === 'function' && doc && typeof doc.createElement === 'function') {
      try {
        const bmp = await win.createImageBitmap(file);
        const srcW = Number(bmp.width || 1);
        const srcH = Number(bmp.height || 1);
        const scale = srcW > MAX_SCREENSHOT_WIDTH ? (MAX_SCREENSHOT_WIDTH / srcW) : 1;
        const dstW = Math.max(1, Math.round(srcW * scale));
        const dstH = Math.max(1, Math.round(srcH * scale));
        const canvas = doc.createElement('canvas');
        canvas.width = dstW;
        canvas.height = dstH;
        const ctx = canvas.getContext('2d');
        ctx.drawImage(bmp, 0, 0, dstW, dstH);
        if (typeof bmp.close === 'function') bmp.close();
        const dataUrl = String(canvas.toDataURL('image/png') || '');
        const prefix = 'data:image/png;base64,';
        const pngB64 = dataUrl.toLowerCase().startsWith(prefix) ? dataUrl.slice(prefix.length) : dataUrl;
        if (pngB64.length > MAX_SCREENSHOT_B64_LEN) {
          return { error: 'Attached image exceeds 2 MiB limit.' };
        }
        return { pngB64, width: dstW, height: dstH, canvas };
      } catch (_) {
        // Fall through to raw PNG buffer encoding.
      }
    }
    if (String(file.type || '').toLowerCase() === 'image/png' && typeof file.arrayBuffer === 'function') {
      const buf = new Uint8Array(await file.arrayBuffer());
      const pngB64 = bytesToBase64(buf);
      if (pngB64.length > MAX_SCREENSHOT_B64_LEN) {
        return { error: 'Attached PNG exceeds 2 MiB limit.' };
      }
      return { pngB64, width: 0, height: 0, canvas: null };
    }
    return { error: 'Please attach a PNG image.' };
  }

  function parseRouteParts(routeStr) {
    const clean = safeActionHref(routeStr);
    if (!clean) return { pathname: '', search: '', hash: '' };
    let pathAndQuery = clean;
    let hash = '';
    const hashIdx = clean.indexOf('#');
    if (hashIdx >= 0) {
      pathAndQuery = clean.slice(0, hashIdx);
      hash = clean.slice(hashIdx);
    }
    let pathname = pathAndQuery;
    let search = '';
    const qIdx = pathAndQuery.indexOf('?');
    if (qIdx >= 0) {
      pathname = pathAndQuery.slice(0, qIdx);
      search = pathAndQuery.slice(qIdx);
    }
    return { pathname, search, hash };
  }

  let activeSpotlightCleanup = null;

  function runSpotlight(spec, doc, win) {
    if (!spec || !spec.selector || !doc || !win) return false;
    const selector = String(spec.selector).trim();
    const label = String(spec.label || '').trim();
    if (!selector) return false;

    const findTarget = () => {
      if (typeof doc.querySelector === 'function') {
        try {
          const found = doc.querySelector(selector);
          if (found) return found;
        } catch (_) {}
      }
      if (selector.startsWith('#') && typeof doc.getElementById === 'function') {
        return doc.getElementById(selector.slice(1));
      }
      return null;
    };

    const applySpotlight = (target) => {
      if (typeof activeSpotlightCleanup === 'function') {
        activeSpotlightCleanup();
      }
      if (typeof target.scrollIntoView === 'function') {
        try { target.scrollIntoView({ behavior: 'smooth', block: 'center' }); } catch (_) {}
      }
      if (target.classList && typeof target.classList.add === 'function') {
        target.classList.add('asw-spotlight-target');
      }

      let tip = null;
      if (doc.body && typeof doc.body.appendChild === 'function') {
        tip = doc.createElement('div');
        tip.className = 'asw-spotlight-tip';
        tip.setAttribute('role', 'status');
        const badge = doc.createElement('span');
        badge.className = 'asw-spotlight-tip-badge';
        badge.textContent = 'Show me';
        const lbl = doc.createElement('span');
        lbl.className = 'asw-spotlight-tip-label';
        lbl.textContent = label || selector;
        tip.append(badge, lbl);

        if (tip.style && typeof target.getBoundingClientRect === 'function') {
          try {
            const rect = target.getBoundingClientRect();
            const top = Math.max(12, Math.min(Number(win.innerHeight || 720) - 64, (rect.top > 72 ? rect.top - 48 : rect.bottom + 12)));
            const left = Math.max(12, Math.min(Number(win.innerWidth || 1280) - 320, rect.left));
            tip.style.top = Math.round(top) + 'px';
            tip.style.left = Math.round(left) + 'px';
          } catch (_) {
            tip.style.top = '16px';
            tip.style.right = '16px';
          }
        } else if (tip.style) {
          tip.style.top = '16px';
          tip.style.right = '16px';
        }
        doc.body.appendChild(tip);
      }

      let timer = null;
      const cleanup = () => {
        if (timer && typeof win.clearTimeout === 'function') win.clearTimeout(timer);
        timer = null;
        if (target.classList && typeof target.classList.remove === 'function') {
          target.classList.remove('asw-spotlight-target');
        }
        if (tip && typeof tip.remove === 'function') {
          tip.remove();
        } else if (tip && tip.parentNode && typeof tip.parentNode.removeChild === 'function') {
          tip.parentNode.removeChild(tip);
        }
        if (typeof doc.removeEventListener === 'function') {
          doc.removeEventListener('click', onDocClick, true);
        }
        if (activeSpotlightCleanup === cleanup) activeSpotlightCleanup = null;
      };
      const onDocClick = () => cleanup();
      activeSpotlightCleanup = cleanup;

      if (tip && typeof tip.addEventListener === 'function') {
        tip.addEventListener('click', cleanup);
      }
      if (typeof doc.addEventListener === 'function') {
        if (typeof win.setTimeout === 'function') {
          win.setTimeout(() => {
            if (activeSpotlightCleanup === cleanup) {
              doc.addEventListener('click', onDocClick, true);
            }
          }, 50);
        }
      }
      if (typeof win.setTimeout === 'function') {
        timer = win.setTimeout(cleanup, SPOTLIGHT_DURATION_MS);
      }
    };

    const immediate = findTarget();
    if (immediate) {
      applySpotlight(immediate);
      return true;
    }

    if (typeof win.setTimeout !== 'function') return false;
    const started = Date.now();
    const retry = () => {
      const found = findTarget();
      if (found) {
        applySpotlight(found);
        return;
      }
      if (Date.now() - started < SPOTLIGHT_RETRY_MAX_MS) {
        win.setTimeout(retry, SPOTLIGHT_RETRY_MS);
      }
    };
    win.setTimeout(retry, SPOTLIGHT_RETRY_MS);
    return true;
  }

  function consumePendingSpotlight(doc, win) {
    if (!win || !win.sessionStorage || typeof win.sessionStorage.getItem !== 'function') return false;
    let raw = '';
    try {
      raw = win.sessionStorage.getItem(SPOTLIGHT_STORAGE_KEY) || '';
      if (typeof win.sessionStorage.removeItem === 'function') {
        win.sessionStorage.removeItem(SPOTLIGHT_STORAGE_KEY);
      }
    } catch (_) {
      return false;
    }
    if (!raw) return false;
    try {
      const parsed = JSON.parse(raw);
      if (!parsed || typeof parsed.selector !== 'string' || !parsed.selector.trim()) return false;
      const ts = Number(parsed.ts || 0);
      if (!ts || (Date.now() - ts) > SPOTLIGHT_MAX_AGE_MS) return false;
      return runSpotlight({ selector: parsed.selector, label: parsed.label || '' }, doc, win);
    } catch (_) {
      return false;
    }
  }

  function triggerShowMe(uiTarget, howTo, doc, win, onLocalNavigate) {
    if (!uiTarget || typeof uiTarget !== 'object' || !win) return false;
    const route = safeActionHref(uiTarget.route);
    const hash = safeHashTarget(uiTarget.hash);
    const selector = String(uiTarget.selector || '').trim();
    const label = String(uiTarget.label || howTo || '').trim();

    const loc = win.location || {};
    const curPath = String(loc.pathname || '/surface');
    const curSearch = String(loc.search || '');
    const targetParts = parseRouteParts(route);
    const targetPath = targetParts.pathname || curPath;
    const targetSearch = targetParts.search || '';
    const targetHash = hash || targetParts.hash || '';

    const needsRouteNav = Boolean(route) && (targetPath !== curPath || (targetSearch && targetSearch !== curSearch));
    if (needsRouteNav) {
      if (selector && win.sessionStorage && typeof win.sessionStorage.setItem === 'function') {
        try {
          win.sessionStorage.setItem(SPOTLIGHT_STORAGE_KEY, JSON.stringify({
            selector,
            label,
            ts: Date.now(),
          }));
        } catch (_) {}
      }
      const dest = targetPath + targetSearch + targetHash;
      if (win.location) win.location.href = dest;
      return true;
    }

    if (typeof onLocalNavigate === 'function') {
      onLocalNavigate();
    }
    if (targetHash && win.location && win.location.hash !== targetHash) {
      win.location.hash = targetHash;
    }
    if (selector) {
      return runSpotlight({ selector, label }, doc, win);
    }
    return true;
  }

  function initAssistantWorkbench(doc, win) {
    if (!doc || !win) return null;

    const readStoredEngine = () => {
      try {
        const stored = win.localStorage && typeof win.localStorage.getItem === 'function'
          ? String(win.localStorage.getItem(ENGINE_STORAGE_KEY) || '').trim().toLowerCase()
          : '';
        return VALID_ENGINES.has(stored) ? stored : 'auto';
      } catch (_) {
        return 'auto';
      }
    };

    const writeStoredEngine = (engine) => {
      try {
        if (win.localStorage && typeof win.localStorage.setItem === 'function') {
          win.localStorage.setItem(ENGINE_STORAGE_KEY, engine);
        }
      } catch (_) {}
    };

    const normalizeStoredTurn = (item) => {
      if (!item || (item.role !== 'user' && item.role !== 'assistant')) return null;
      const text = String(item.content !== undefined ? item.content : (item.text !== undefined ? item.text : ''));
      if (!text.trim() && !(Array.isArray(item.actions) && item.actions.length > 0)) return null;
      const turn = {
        role: item.role,
        content: text,
        text,
      };
      if (item.engine) turn.engine = String(item.engine);
      if (item.fallbackNote) turn.fallbackNote = String(item.fallbackNote);
      if (Array.isArray(item.actions) && item.actions.length > 0) turn.actions = item.actions;
      const storedCards = normalizeA2UICards(item.a2uiCards || item.a2ui_cards);
      if (storedCards.length > 0) turn.a2uiCards = storedCards;
      if (item.runId) turn.runId = String(item.runId);
      if (item.at) turn.at = String(item.at);
      if (item.hasViewContext) turn.hasViewContext = true;
      if (item.hasScreenshot) turn.hasScreenshot = true;
      return turn;
    };

    const threadStorageKey = (scope) => {
      const clean = String(scope || '').trim().toLowerCase();
      if (!clean || clean === 'world' || clean === 'assistant') {
        return MESSAGES_STORAGE_KEY;
      }
      return `${MESSAGES_STORAGE_KEY}.${clean}`;
    };

    const detectThreadScope = () => {
      if (state && state.dedicated) return 'world';
      const vc = captureViewContext(doc, win);
      const slug = vc && vc.active_app ? String(vc.active_app).trim().toLowerCase() : '';
      if (slug && slug !== 'assistant') return slug;
      return 'world';
    };

    const readStoredMessages = (scope) => {
      try {
        if (!win.localStorage || typeof win.localStorage.getItem !== 'function') return [];
        const raw = win.localStorage.getItem(threadStorageKey(scope));
        if (!raw) return [];
        const parsed = JSON.parse(raw);
        if (!Array.isArray(parsed)) return [];
        const out = [];
        for (const item of parsed) {
          const norm = normalizeStoredTurn(item);
          if (norm) out.push(norm);
        }
        return out.slice(-MAX_PERSISTED_TURNS);
      } catch (_) {
        return [];
      }
    };

    const sanitizeActionForStorage = (a) => {
      if (!a || typeof a !== 'object') return a;
      const copy = Object.assign({}, a);
      delete copy._inflightLaunch;
      delete copy.launchState;
      delete copy.launchedAt;
      return copy;
    };

    const writeStoredMessages = (turns, scope) => {
      try {
        if (!win.localStorage || typeof win.localStorage.setItem !== 'function') return;
        const targetScope = scope !== undefined ? scope : (state ? state.threadScope : 'world');
        const capped = (Array.isArray(turns) ? turns : []).slice(-MAX_PERSISTED_TURNS).map(t => ({
          role: t.role,
          text: String(t.content !== undefined ? t.content : (t.text || '')),
          content: String(t.content !== undefined ? t.content : (t.text || '')),
          engine: t.engine || '',
          actions: Array.isArray(t.actions) ? t.actions.map(sanitizeActionForStorage) : [],
          a2uiCards: normalizeA2UICards(t.a2uiCards),
          fallbackNote: t.fallbackNote || '',
          runId: t.runId || '',
          at: t.at || '',
          hasViewContext: Boolean(t.hasViewContext),
          hasScreenshot: Boolean(t.hasScreenshot),
        }));
        win.localStorage.setItem(threadStorageKey(targetScope), JSON.stringify(capped));
      } catch (_) {}
    };

    const clearStoredMessages = (scope) => {
      try {
        if (!win.localStorage) return;
        const key = threadStorageKey(scope !== undefined ? scope : (state ? state.threadScope : 'world'));
        if (typeof win.localStorage.removeItem === 'function') {
          win.localStorage.removeItem(key);
        } else if (typeof win.localStorage.setItem === 'function') {
          win.localStorage.setItem(key, '[]');
        }
      } catch (_) {}
    };

    const initialScope = (() => {
      const vc = captureViewContext(doc, win);
      const slug = vc && vc.active_app ? String(vc.active_app).trim().toLowerCase() : '';
      return slug && slug !== 'assistant' ? slug : 'world';
    })();
    const initialTurns = readStoredMessages(initialScope);
    const state = {
      engine: readStoredEngine(),
      threadScope: initialScope,
      dedicated: false,
      drawerOpen: false,
      running: false,
      live: { status: '', text: '' }, // the streamed reply so far
      listening: false,
      capturing: false,
      error: '',
      healthLoaded: false,
      launchesLoaded: false,
      historyHydrated: initialScope !== 'world' || initialTurns.length > 0,
      health: {
        active_episodes: 0,
        paused_schedules: 0,
        stale_allowances: 0,
        open_ui_notes: 0,
      },
      activeSessions: new Set(),
      launchesById: new Map(),
      episodesById: new Map(),
      runningByPresetTask: new Map(),
      turns: initialTurns,
      get messages() { return this.turns; },
      set messages(v) { this.turns = Array.isArray(v) ? v : []; },
      queue: [],
      attachment: {
        viewContext: null,
        screenshotB64: '',
        screenshotWidth: 0,
        screenshotHeight: 0,
        screenshotCanvas: null,
      },
    };

    const el = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    const appendInlineMarkdown = (parent, text) => {
      const tokens = parseInlineMarkdown(text);
      for (const tok of tokens) {
        if (tok.type === 'strong') {
          parent.append(el('strong', '', tok.value));
        } else if (tok.type === 'code') {
          parent.append(el('code', 'asw-inline-code', tok.value));
        } else {
          parent.append(doc.createTextNode(tok.value));
        }
      }
    };

    const renderMarkdownDOM = (container, markdown) => {
      container.textContent = '';
      const blocks = parseMarkdownBlocks(markdown);
      if (blocks.length === 0) {
        container.append(el('p', 'asw-md-p', 'No response content.'));
        return;
      }
      for (const blk of blocks) {
        if (blk.type === 'heading') {
          const tag = blk.level <= 3 ? 'h3' : 'h4';
          const h = el(tag, 'asw-md-h');
          appendInlineMarkdown(h, blk.text);
          container.append(h);
        } else if (blk.type === 'table') {
          const wrap = el('div', 'asw-table-wrap');
          const table = el('table', 'asw-table');
          const thead = el('thead');
          const headTr = el('tr');
          const aligns = Array.isArray(blk.alignments) ? blk.alignments : [];
          for (let c = 0; c < blk.headers.length; c++) {
            const th = el('th');
            if (aligns[c]) th.className = 'is-align-' + aligns[c];
            appendInlineMarkdown(th, blk.headers[c]);
            headTr.append(th);
          }
          thead.append(headTr);
          table.append(thead);

          const tbody = el('tbody');
          for (const row of blk.rows) {
            const tr = el('tr');
            for (let c = 0; c < blk.headers.length; c++) {
              const td = el('td');
              if (aligns[c]) td.className = 'is-align-' + aligns[c];
              appendInlineMarkdown(td, row[c] !== undefined ? row[c] : '');
              tr.append(td);
            }
            tbody.append(tr);
          }
          table.append(tbody);
          wrap.append(table);
          container.append(wrap);
        } else if (blk.type === 'codeblock') {
          const pre = el('pre', 'asw-md-pre');
          pre.append(el('code', 'asw-md-code', blk.text));
          container.append(pre);
        } else if (blk.type === 'list') {
          const ul = el('ul', 'asw-md-list');
          for (const itemText of blk.items) {
            const li = el('li', 'asw-md-li');
            appendInlineMarkdown(li, itemText);
            ul.append(li);
          }
          container.append(ul);
        } else {
          const p = el('p', 'asw-md-p');
          appendInlineMarkdown(p, blk.text);
          container.append(p);
        }
      }
    };

    const renderA2UICardsDOM = (container, rawCards) => {
      const cards = normalizeA2UICards(rawCards);
      if (cards.length === 0) return false;
      const stack = el('div', 'asw-a2ui-stack');
      const statusGlyph = (st) => {
        if (st === 'done') return '✓';
        if (st === 'blocked') return '✕';
        if (st === 'warn') return '!';
        return '○';
      };
      for (const card of cards) {
        const cardEl = el('section', 'asw-a2ui-card');
        cardEl.setAttribute('aria-label', card.title);

        const head = el('div', 'asw-a2ui-head');
        const titleGroup = el('div', 'asw-a2ui-title-group');
        titleGroup.append(el('h4', 'asw-a2ui-title', card.title));
        if (card.subtitle) {
          titleGroup.append(el('p', 'asw-a2ui-subtitle', card.subtitle));
        }
        head.append(titleGroup);
        if (card.badge) {
          head.append(el('span', 'asw-a2ui-badge', card.badge));
        }
        cardEl.append(head);

        if (card.kpis.length > 0) {
          const kpiGrid = el('div', 'asw-a2ui-kpis');
          for (const k of card.kpis) {
            const tile = el('div', 'asw-a2ui-kpi is-' + k.tone);
            tile.append(
              el('div', 'asw-a2ui-kpi-value', k.value || '—'),
              el('div', 'asw-a2ui-kpi-label', k.label)
            );
            kpiGrid.append(tile);
          }
          cardEl.append(kpiGrid);
        }

        if (card.checklist.length > 0) {
          const ul = el('ul', 'asw-a2ui-checklist');
          for (const item of card.checklist) {
            const li = el('li', 'asw-a2ui-check-item is-' + item.status);
            li.append(el('span', 'asw-a2ui-check-glyph is-' + item.status, statusGlyph(item.status)));
            const body = el('div', 'asw-a2ui-check-body');
            body.append(el('span', 'asw-a2ui-check-label', item.label));
            if (item.detail) {
              body.append(el('span', 'asw-a2ui-check-detail', item.detail));
            }
            li.append(body);
            ul.append(li);
          }
          cardEl.append(ul);
        }

        if (card.table && card.table.columns.length > 0) {
          const wrap = el('div', 'asw-table-wrap asw-a2ui-table-wrap');
          const table = el('table', 'asw-table asw-a2ui-table');
          const thead = el('thead');
          const htr = el('tr');
          for (const col of card.table.columns) {
            htr.append(el('th', '', col));
          }
          thead.append(htr);
          table.append(thead);

          const tbody = el('tbody');
          for (const row of card.table.rows) {
            const tr = el('tr');
            for (let c = 0; c < card.table.columns.length; c++) {
              tr.append(el('td', '', c < row.length ? row[c] : ''));
            }
            tbody.append(tr);
          }
          table.append(tbody);
          wrap.append(table);
          cardEl.append(wrap);
        }

        stack.append(cardEl);
      }
      container.append(stack);
      return true;
    };

    const views = [];
    let drawerView = null;
    let fabBtn = null;

    const syncFabVisibility = () => {
      if (!fabBtn) return;
      fabBtn.hidden = Boolean(state.dedicated || state.drawerOpen);
    };

    const closeDrawer = () => {
      state.drawerOpen = false;
      if (drawerView && drawerView.root) {
        if (drawerView.root.classList && typeof drawerView.root.classList.remove === 'function') {
          drawerView.root.classList.remove('is-open');
        }
        drawerView.root.hidden = true;
        drawerView.root.setAttribute('aria-hidden', 'true');
      }
      syncFabVisibility();
    };

    const syncJumpLatest = (view) => {
      if (!view || !view.jumpLatestBtn) return;
      const shouldShow = !view.stickToBottom && (state.turns.length > 0 || state.running);
      view.jumpLatestBtn.hidden = !shouldShow;
    };

    const scrollThreadToBottom = (view, smooth) => {
      if (!view || !view.thread) return;
      const node = view.thread;
      const apply = () => {
        const maxScroll = Math.max(0, Number(node.scrollHeight || 0));
        if (smooth && typeof node.scrollTo === 'function') {
          try {
            node.scrollTo({ top: maxScroll, behavior: 'smooth' });
          } catch (_) {
            node.scrollTop = maxScroll;
          }
        } else {
          node.scrollTop = maxScroll;
        }
        view.stickToBottom = true;
        syncJumpLatest(view);
      };
      if (typeof win.requestAnimationFrame === 'function') {
        win.requestAnimationFrame(apply);
      } else {
        apply();
      }
    };

    const syncThreadScope = (forceScope) => {
      const nextScope = forceScope !== undefined ? String(forceScope || 'world').trim().toLowerCase() || 'world' : detectThreadScope();
      if (nextScope === state.threadScope) return false;
      if (state.turns.length > 0) {
        writeStoredMessages(state.turns, state.threadScope);
      }
      state.threadScope = nextScope;
      state.turns = readStoredMessages(nextScope);
      state.error = '';
      state.historyHydrated = nextScope !== 'world' || state.turns.length > 0;
      renderError();
      renderThread();
      loadHealth();
      return true;
    };

    const openDrawer = () => {
      if (state.dedicated || !drawerView || !drawerView.root) return;
      syncThreadScope();
      state.drawerOpen = true;
      drawerView.root.hidden = false;
      drawerView.root.setAttribute('aria-hidden', 'false');
      if (drawerView.root.classList && typeof drawerView.root.classList.add === 'function') {
        drawerView.root.classList.add('is-open');
      }
      syncFabVisibility();
      loadHealth();
      if (state.threadScope === 'world' && !state.historyHydrated && state.turns.length === 0) {
        hydrateHistoryFromRuns();
      }
      refreshDrawerAppEvolution();
      scrollThreadToBottom(drawerView, false);
      if (drawerView.input && typeof drawerView.input.focus === 'function') {
        drawerView.input.focus();
      }
    };

    const appDisplayName = (slug) => {
      if (slug === 'files') return 'Document Studio';
      if (slug === 'docparse') return 'Docparse';
      if (slug === 'agentq') return 'Agent Session Search';
      if (slug === 'bigquery') return 'BigQuery';
      if (slug === 'sentry') return 'Sentry';
      if (slug === 'browser') return 'Confined Browser';
      if (slug === 'email') return 'Email Archive';
      if (slug === 'gcs') return 'Cloud Storage';
      if (slug === 'docs') return 'Gemini & Dev Docs';
      if (slug === 'github') return 'GitHub Triage';
      return slug;
    };

    const refreshDrawerAppEvolution = async () => {
      if (!drawerView || !drawerView.appEvoBar) return;
      const bar = drawerView.appEvoBar;
      const vc = captureViewContext(doc, win);
      const slug = vc && vc.active_app ? String(vc.active_app).trim().toLowerCase() : '';
      const setBar = (node) => {
        bar.textContent = '';
        if (node) bar.append(node);
      };
      if (!slug || slug === 'assistant') {
        bar.hidden = true;
        setBar(null);
        if (drawerView.input) drawerView.input.placeholder = 'Ask World anything or capture this view…';
        return;
      }
      const title = appDisplayName(slug);
      if (drawerView.input) {
        drawerView.input.placeholder = `Ask or personalise ${title}…`;
      }
      bar.hidden = false;
      setBar(el('span', 'asw-app-evo-label', `${title} · loading history…`));

      if (typeof win.fetch !== 'function') return;
      try {
        const resp = await win.fetch(`${APP_EVOLUTION_JSON_URL}?app=${encodeURIComponent(slug)}&limit=8`, {
          credentials: 'omit',
          cache: 'no-store',
        });
        if (!resp || !resp.ok) {
          setBar(el('span', 'asw-app-evo-label', `Active app: ${title}`));
          return;
        }
        const data = await resp.json().catch(() => null);
        if (!data) return;
        const commits = Array.isArray(data.commits) ? data.commits : [];
        const notes = Array.isArray(data.notes) ? data.notes : [];

        const details = el('details', 'asw-app-evo-details');
        const summary = el('summary', 'asw-app-evo-summary');
        const metaText = `${commits.length} commit${commits.length === 1 ? '' : 's'}${notes.length ? ` · ${notes.length} note${notes.length === 1 ? '' : 's'}` : ''} ▾`;
        summary.append(
          el('span', 'asw-app-evo-title', title),
          el('span', 'asw-app-evo-meta', metaText)
        );
        details.append(summary);

        const list = el('div', 'asw-app-evo-list');
        for (const n of notes.slice(0, 3)) {
          const item = el('button', 'asw-app-evo-row');
          item.type = 'button';
          item.append(
            el('span', 'asw-app-evo-tag is-note', n.status || 'note'),
            el('span', 'asw-app-evo-text', String(n.note || '').slice(0, 90))
          );
          item.addEventListener('click', () => {
            if (drawerView.input) {
              drawerView.input.value = `Follow up on "${String(n.note || '').slice(0, 70)}": `;
              drawerView.input.focus();
            }
          });
          list.append(item);
        }
        for (const c of commits.slice(0, 6)) {
          const item = el('button', 'asw-app-evo-row');
          item.type = 'button';
          item.append(
            el('span', 'asw-app-evo-tag is-commit', c.short_sha || 'git'),
            el('span', 'asw-app-evo-text', String(c.subject || ''))
          );
          item.addEventListener('click', () => {
            if (drawerView.input) {
              drawerView.input.value = `Personalise ${title} (following ${c.short_sha}): `;
              drawerView.input.focus();
            }
          });
          list.append(item);
        }
        if (!commits.length && !notes.length) {
          list.append(el('span', 'asw-app-evo-empty', 'No recorded changes yet — ask below to evolve this app.'));
        }
        details.append(list);
        setBar(details);
      } catch (_) {
        setBar(el('span', 'asw-app-evo-label', `Active app: ${title}`));
      }
    };

    const toggleDrawer = () => {
      if (state.dedicated) return;
      if (state.drawerOpen) closeDrawer();
      else openDrawer();
    };

    const renderError = () => {
      for (const v of views) {
        if (state.error) {
          v.errorBox.textContent = state.error;
          v.errorBox.hidden = false;
        } else {
          v.errorBox.textContent = '';
          v.errorBox.hidden = true;
        }
      }
    };

    const renderQueue = () => {
      for (const v of views) {
        v.queueBar.textContent = '';
        if (!state.queue.length) {
          v.queueBar.hidden = true;
          continue;
        }
        v.queueBar.hidden = false;
        v.queueBar.append(el('span', 'asw-queue-label', 'Queued (' + state.queue.length + ')'));
        const list = el('div', 'asw-queue-items');
        state.queue.forEach((item, idx) => {
          const chip = el('div', 'asw-queue-item');
          const preview = item.length > 64 ? item.slice(0, 64) + '…' : item;
          chip.append(el('span', 'asw-queue-text', preview));
          const cancelBtn = el('button', 'asw-queue-cancel', '×');
          cancelBtn.type = 'button';
          cancelBtn.setAttribute('aria-label', 'Cancel queued message');
          cancelBtn.title = 'Cancel queued message';
          cancelBtn.addEventListener('click', () => {
            state.queue.splice(idx, 1);
            renderQueue();
          });
          chip.append(cancelBtn);
          list.append(chip);
        });
        v.queueBar.append(list);
      }
    };

    const renderAttachments = () => {
      const hasVC = Boolean(state.attachment.viewContext);
      const hasShot = Boolean(state.attachment.screenshotB64);
      for (const v of views) {
        v.attachBar.textContent = '';
        if (!hasVC && !hasShot) {
          v.attachBar.hidden = true;
        } else {
          v.attachBar.hidden = false;
          if (hasVC) {
            const vc = state.attachment.viewContext;
            const route = (vc.pathname || '') + (vc.hash || '');
            const chip = el('div', 'asw-attach-chip');
            chip.append(el('span', 'asw-attach-label', 'View captured' + (route ? ' · ' + route : '')));
            const rmBtn = el('button', 'asw-attach-remove', '×');
            rmBtn.type = 'button';
            rmBtn.setAttribute('aria-label', 'Remove captured view');
            rmBtn.addEventListener('click', () => {
              state.attachment.viewContext = null;
              renderAttachments();
            });
            chip.append(rmBtn);
            v.attachBar.append(chip);
          }
          if (hasShot) {
            const chip = el('div', 'asw-attach-chip');
            if (state.attachment.screenshotCanvas && typeof doc.createElement === 'function') {
              try {
                const thumb = doc.createElement('canvas');
                thumb.className = 'asw-attach-thumb';
                thumb.width = 44;
                thumb.height = 28;
                const tctx = typeof thumb.getContext === 'function' ? thumb.getContext('2d') : null;
                if (tctx && typeof tctx.drawImage === 'function') {
                  tctx.drawImage(state.attachment.screenshotCanvas, 0, 0, 44, 28);
                  chip.append(thumb);
                }
              } catch (_) {}
            } else if (state.attachment.screenshotB64 && typeof doc.createElement === 'function') {
              const imgThumb = el('img', 'asw-attach-thumb');
              imgThumb.alt = 'Screenshot preview';
              imgThumb.src = 'data:image/png;base64,' + state.attachment.screenshotB64;
              chip.append(imgThumb);
            }
            const dims = state.attachment.screenshotWidth > 0 && state.attachment.screenshotHeight > 0
              ? ' (' + state.attachment.screenshotWidth + '×' + state.attachment.screenshotHeight + ')'
              : '';
            chip.append(el('span', 'asw-attach-label', 'Screenshot PNG' + dims));
            const rmBtn = el('button', 'asw-attach-remove', '×');
            rmBtn.type = 'button';
            rmBtn.setAttribute('aria-label', 'Remove screenshot');
            rmBtn.addEventListener('click', () => {
              state.attachment.screenshotB64 = '';
              state.attachment.screenshotWidth = 0;
              state.attachment.screenshotHeight = 0;
              state.attachment.screenshotCanvas = null;
              renderAttachments();
            });
            chip.append(rmBtn);
            v.attachBar.append(chip);
          }
        }
        if (v.captureBtn) {
          const iconCls = v.mode === 'drawer' ? ' is-icon' : '';
          v.captureBtn.className = 'asw-tool-btn asw-capture-btn' + iconCls + (hasVC ? ' is-active' : '');
        }
        if (v.screenshotBtn) {
          const iconCls = v.mode === 'drawer' ? ' is-icon' : '';
          v.screenshotBtn.disabled = state.capturing;
          v.screenshotBtn.className = 'asw-tool-btn asw-screenshot-btn' + iconCls + (hasShot ? ' is-active' : '');
        }
      }
    };

    const clearAttachment = () => {
      state.attachment = {
        viewContext: null,
        screenshotB64: '',
        screenshotWidth: 0,
        screenshotHeight: 0,
        screenshotCanvas: null,
      };
      renderAttachments();
    };

    const captureCurrentView = () => {
      state.error = '';
      renderError();
      state.attachment.viewContext = captureViewContext(doc, win);
      renderAttachments();
      return state.attachment.viewContext;
    };

    const captureScreenshot = async (fallbackFileInput) => {
      if (state.capturing) return null;
      state.capturing = true;
      state.error = '';
      renderError();
      renderAttachments();
      try {
        const mediaDevices = win && win.navigator && win.navigator.mediaDevices;
        const hasDisplayMedia = Boolean(mediaDevices && typeof mediaDevices.getDisplayMedia === 'function');
        const res = hasDisplayMedia
          ? await captureViewportScreenshot(doc, win)
          : await captureLoopbackScreenshot(win);
        if (res.error) {
          state.error = res.error;
          renderError();
          if (res.unsupported && fallbackFileInput && typeof fallbackFileInput.click === 'function') {
            try { fallbackFileInput.click(); } catch (_) {}
          }
          return null;
        }
        if (!state.attachment.viewContext) {
          state.attachment.viewContext = captureViewContext(doc, win);
        }
        state.attachment.screenshotB64 = res.pngB64;
        state.attachment.screenshotWidth = res.width || 0;
        state.attachment.screenshotHeight = res.height || 0;
        state.attachment.screenshotCanvas = res.canvas || null;
        renderAttachments();
        return res;
      } finally {
        state.capturing = false;
        renderAttachments();
      }
    };

    const attachImageFile = async (file) => {
      state.error = '';
      renderError();
      const res = await encodeImageFileToPNG(file, doc, win);
      if (res.error) {
        state.error = res.error;
        renderError();
        return;
      }
      if (!state.attachment.viewContext) {
        state.attachment.viewContext = captureViewContext(doc, win);
      }
      state.attachment.screenshotB64 = res.pngB64;
      state.attachment.screenshotWidth = res.width || 0;
      state.attachment.screenshotHeight = res.height || 0;
      state.attachment.screenshotCanvas = res.canvas || null;
      renderAttachments();
    };

    const syncSendButton = () => {
      for (const v of views) {
        v.sendBtn.disabled = false;
        v.sendBtn.textContent = '';
        if (state.running) {
          v.sendBtn.className = 'asw-send-btn is-busy';
          v.sendBtn.append(el('span', 'asw-spinner'), doc.createTextNode('Queue'));
        } else {
          v.sendBtn.className = 'asw-send-btn';
          v.sendBtn.textContent = 'Ask';
        }
      }
    };

    const syncEngineSelects = () => {
      for (const v of views) {
        v.engineSelect.value = state.engine;
      }
    };

    const renderHealthStrip = () => {
      const h = state.health || {};
      const pills = [
        {
          label: 'Active episodes',
          shortLabel: 'active',
          count: Number(h.active_episodes || 0),
          tone: Number(h.active_episodes || 0) > 0 ? 'ok' : 'neutral',
          prompt: 'What episodes are currently running?',
        },
        {
          label: 'Paused schedules',
          shortLabel: 'paused',
          count: Number(h.paused_schedules || 0),
          tone: Number(h.paused_schedules || 0) > 0 ? 'warn' : 'neutral',
          prompt: 'Which schedules are paused and why? Give me resume actions.',
        },
        {
          label: 'Stale allowances',
          shortLabel: 'stale',
          count: Number(h.stale_allowances || 0),
          tone: Number(h.stale_allowances || 0) > 0 ? 'warn' : 'neutral',
          prompt: 'Which standing allowances are stale and need Passkey renewal?',
        },
        {
          label: 'Open UI notes',
          shortLabel: 'notes',
          count: Number(h.open_ui_notes || 0),
          tone: Number(h.open_ui_notes || 0) > 0 ? 'info' : 'neutral',
          prompt: 'Summarize the open UI feedback notes.',
        },
      ];

      for (const v of views) {
        v.healthStrip.textContent = '';
        const list = v.mode === 'drawer' ? pills.filter(p => p.count > 0) : pills;
        if (v.mode === 'drawer') {
          v.healthStrip.hidden = list.length === 0;
        }
        for (const p of list) {
          const btn = el('button', 'asw-health-pill is-' + p.tone);
          btn.type = 'button';
          btn.title = p.label;
          btn.append(
            el('span', 'asw-health-count', String(p.count)),
            el('span', 'asw-health-label', v.mode === 'drawer' ? p.shortLabel : p.label)
          );
          btn.addEventListener('click', () => {
            sendPrompt(p.prompt, { source: v.mode });
          });
          v.healthStrip.append(btn);
        }
      }
    };

    const executeScheduleAction = async (action, cardBtn, statusEl) => {
      const apiAction = action.kind === 'schedule_resume' ? 'resume' : 'run-now';
      cardBtn.disabled = true;
      statusEl.textContent = apiAction === 'resume' ? 'Resuming…' : 'Starting…';
      statusEl.className = 'asw-action-status';
      try {
        const res = await win.fetch(SCHEDULES_URL, {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ v: 1, action: apiAction, id: action.schedule_id }),
        });
        const data = await res.json().catch(() => ({}));
        if (!res.ok) {
          const msg = (data && data.error && data.error.message) || data.reason || ('HTTP ' + res.status);
          statusEl.textContent = 'Failed: ' + msg;
          statusEl.className = 'asw-action-status is-err';
          cardBtn.disabled = false;
          return;
        }
        statusEl.textContent = apiAction === 'resume' ? 'Resumed ✓' : 'Started ✓';
        statusEl.className = 'asw-action-status is-ok';
        loadHealth();
      } catch (err) {
        statusEl.textContent = 'Failed: ' + (err && err.message ? err.message : 'network error');
        statusEl.className = 'asw-action-status is-err';
        cardBtn.disabled = false;
      }
    };

    const LAUNCH_AGENT_OPTIONS = [
      { value: 'agy', label: 'Agy' },
      { value: 'codex', label: 'Codex' },
      { value: 'claude', label: 'Claude' },
      { value: '', label: 'Preset default' },
    ];

    const normalizeLaunchAgent = (raw) => {
      const s = String(raw || '').trim().toLowerCase();
      return (s === 'agy' || s === 'codex' || s === 'claude') ? s : '';
    };

    const defaultLaunchAgentFor = (action, turnEngine) => {
      return normalizeLaunchAgent(action && action.agent)
        || normalizeLaunchAgent(turnEngine)
        || normalizeLaunchAgent(state.engine)
        || '';
    };

    const isRealEpisodeId = (ep, preset) => {
      const id = String(ep || '').trim();
      const p = String(preset || '').trim();
      if (!id) return false;
      if (p && id.toLowerCase() === p.toLowerCase()) return false;
      return true;
    };

    const presetTaskKey = (preset, taskDigest) => {
      const p = String(preset || '').trim();
      const d = String(taskDigest || '').trim().toLowerCase();
      if (!p || !d) return '';
      return p + '\u0000' + d;
    };

    // resolveCardServerState derives a launch card's status strictly from
    // server-reported state (launch_id -> episode_id -> server status, or exact
    // preset + task_sha256 match for active runs). Never guesses by preset prefix
    // and never marks an unlaunched card as working.
    const resolveCardServerState = (action) => {
      if (!action || action.kind !== 'episode_launch') {
        return { status: '', episodeId: '', running: false, error: '' };
      }
      if (action._inflightLaunch) {
        return { status: 'launching', episodeId: '', running: true, error: '' };
      }
      const launchId = String(action.launchId || action.launch_id || '').trim();
      if (launchId) {
        const srv = state.launchesById.get(launchId);
        if (srv) {
          const st = String(srv.status || '').trim();
          return {
            status: st,
            episodeId: String(srv.episode_id || '').trim(),
            running: Boolean(srv.running || st === 'launching' || st === 'running'),
            error: String(srv.error || '').trim(),
          };
        }
        if (!state.launchesLoaded) {
          const ep = isRealEpisodeId(action.launchedEpisode, action.preset) ? String(action.launchedEpisode).trim() : '';
          return { status: ep ? 'running' : 'launching', episodeId: ep, running: true, error: '' };
        }
      }
      const legacyEp = isRealEpisodeId(action.launchedEpisode, action.preset) ? String(action.launchedEpisode).trim() : '';
      if (legacyEp) {
        const ep = state.episodesById.get(legacyEp);
        if (ep) {
          const st = String(ep.status || 'unknown').trim();
          return {
            status: st,
            episodeId: legacyEp,
            running: st === 'running',
            error: '',
          };
        }
        if (state.launchesLoaded) {
          return { status: 'unknown', episodeId: legacyEp, running: false, error: '' };
        }
      }
      const key = presetTaskKey(action.preset, action.task_sha256);
      if (key) {
        const active = state.runningByPresetTask.get(key);
        if (active) {
          const st = String(active.status || 'running').trim();
          return {
            status: st,
            episodeId: String(active.episode_id || active.id || '').trim(),
            running: st === 'launching' || st === 'running',
            error: '',
          };
        }
      }
      return { status: '', episodeId: '', running: false, error: '' };
    };

    let episodePollTimer = null;
    const stopEpisodePoll = () => {
      if (episodePollTimer !== null && typeof win.clearInterval === 'function') {
        win.clearInterval(episodePollTimer);
      }
      episodePollTimer = null;
    };

    const hasTrackedWorkingEpisodes = () => {
      for (const t of state.turns) {
        if (!t || !Array.isArray(t.actions)) continue;
        for (const a of t.actions) {
          if (a && a.kind === 'episode_launch') {
            const st = resolveCardServerState(a);
            if (st.running) return true;
          }
        }
      }
      for (const item of state.launchesById.values()) {
        if (item && (item.running || item.status === 'launching' || item.status === 'running')) {
          return true;
        }
      }
      return false;
    };

    const ensureEpisodePoll = () => {
      if (episodePollTimer !== null || typeof win.setInterval !== 'function') return;
      episodePollTimer = win.setInterval(() => {
        if (!hasTrackedWorkingEpisodes()) {
          stopEpisodePoll();
          return;
        }
        loadHealth();
      }, 5000);
    };

    const syncCardsWithServerLaunches = () => {
      let changed = false;
      for (const t of state.turns) {
        if (!t || !Array.isArray(t.actions)) continue;
        for (const a of t.actions) {
          if (!a || a.kind !== 'episode_launch') continue;
          const launchId = String(a.launchId || a.launch_id || '').trim();
          if (launchId) {
            const srv = state.launchesById.get(launchId);
            if (srv && srv.episode_id && a.launchedEpisode !== srv.episode_id) {
              a.launchedEpisode = srv.episode_id;
              changed = true;
            }
          }
        }
      }
      if (changed) {
        writeStoredMessages(state.turns, state.threadScope);
      }
      if (hasTrackedWorkingEpisodes()) {
        ensureEpisodePoll();
      } else {
        stopEpisodePoll();
      }
      return changed;
    };

    const executeEpisodeLaunch = async (action, cardBtn, statusEl, extraHost, chosenAgent, opts) => {
      const confirmDuplicate = Boolean(opts && opts.confirmDuplicate);
      cardBtn.disabled = true;
      action._inflightLaunch = true;
      statusEl.textContent = 'Launching…';
      statusEl.className = 'asw-action-status';
      extraHost.textContent = '';
      try {
        const launchPayload = { preset: action.preset, task: action.task || action.label };
        const agent = normalizeLaunchAgent(chosenAgent);
        if (agent) launchPayload.agent = agent;
        if (confirmDuplicate) launchPayload.confirm_duplicate = true;
        const res = await win.fetch(EPISODE_LAUNCH_URL, {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(launchPayload),
        });
        const data = await res.json().catch(() => ({}));
        action._inflightLaunch = false;
        if (res.ok) {
          const launchId = String(data.launch_id || '').trim();
          const epId = String(data.episode || '').trim();
          const taskDigest = String(data.task_sha256 || action.task_sha256 || '').trim();
          if (launchId) action.launchId = launchId;
          action.launchedEpisode = isRealEpisodeId(epId, action.preset) ? epId : '';
          if (taskDigest) action.task_sha256 = taskDigest;
          delete action.launchState;
          delete action.launchedAt;
          if (agent) action.agent = agent;
          const seeded = {
            launch_id: launchId,
            episode_id: action.launchedEpisode,
            preset: action.preset,
            task_sha256: taskDigest,
            status: action.launchedEpisode ? 'running' : 'launching',
            running: true,
          };
          if (launchId) {
            state.launchesById.set(launchId, seeded);
          }
          const ptKey = presetTaskKey(action.preset, taskDigest);
          if (ptKey) {
            state.runningByPresetTask.set(ptKey, seeded);
          }
          if (action.launchedEpisode) state.activeSessions.add(action.launchedEpisode);
          writeStoredMessages(state.turns, state.threadScope);
          renderThread();
          ensureEpisodePoll();
          loadHealth();
          if (!action.launchedEpisode && typeof win.setTimeout === 'function') {
            win.setTimeout(() => loadHealth(), 2500);
          }
          return;
        }
        const approvalUrl = safeActionHref(data && data.approval_url);
        const errClass = data && typeof data.error === 'string'
          ? data.error
          : (data && data.error && data.error.class ? String(data.error.class) : '');
        const errMsg = (data && data.error && typeof data.error === 'object' && data.error.message)
          || data.reason
          || ('HTTP ' + res.status);
        statusEl.textContent = errMsg;
        statusEl.className = 'asw-action-status is-err';
        const isDuplicateErr = errClass === 'DuplicateEpisodeRunning';
        const isAllowanceErr = !isDuplicateErr && (res.status === 403
          || errClass === 'AllowanceRequired'
          || errClass === 'AllowanceDrift'
          || errClass === 'AllowanceExhausted'
          || /\/surface\/repos|standing allowance/i.test(errMsg));
        if (isDuplicateErr) {
          const runningEp = String((data && data.running_episode) || '').trim();
          const runningLink = el('a', 'asw-inline-link', runningEp ? ('Open running episode (' + runningEp + ') →') : 'View running episodes in #heads →');
          runningLink.href = runningEp ? ('#review/' + encodeURIComponent(runningEp)) : '#heads';
          const launchAnywayBtn = el('button', 'asw-action-btn asw-launch-anyway-btn', 'Launch anyway');
          launchAnywayBtn.type = 'button';
          launchAnywayBtn.addEventListener('click', () => {
            executeEpisodeLaunch(action, cardBtn, statusEl, extraHost, chosenAgent, { confirmDuplicate: true });
          });
          extraHost.append(runningLink, launchAnywayBtn);
        } else if (approvalUrl) {
          const approveBtn = el('a', 'asw-passkey-link', 'Approve with Passkey');
          approveBtn.href = approvalUrl;
          extraHost.append(approveBtn);
        } else if (isAllowanceErr) {
          const presetName = String((action && action.preset) || '').trim();
          const inWorldApp = typeof win.navigator !== 'undefined' && /WorldApp\//.test(String(win.navigator.userAgent || ''));
          const label = presetName
            ? (inWorldApp ? 'Grant "' + presetName + '" allowance with Touch ID →' : 'Grant "' + presetName + '" allowance on /surface/repos →')
            : 'Grant allowance on /surface/repos →';
          const reposBtn = el('a', 'asw-action-link', label);
          reposBtn.href = presetName
            ? '/surface/repos?preset=' + encodeURIComponent(presetName) + (inWorldApp ? '&grant=1&world_open_browser=1' : '')
            : '/surface/repos';
          extraHost.append(reposBtn);
        }
        cardBtn.disabled = false;
      } catch (err) {
        action._inflightLaunch = false;
        statusEl.textContent = 'Failed: ' + (err && err.message ? err.message : 'network error');
        statusEl.className = 'asw-action-status is-err';
        cardBtn.disabled = false;
      }
    };

    const executeCLIInspectAction = async (action, cardBtn, statusEl, extraHost) => {
      cardBtn.disabled = true;
      statusEl.textContent = 'Running…';
      statusEl.className = 'asw-action-status';
      extraHost.textContent = '';
      extraHost.className = 'asw-action-extra is-full';
      try {
        const payload = { command: String(action.command || '').trim() };
        if (action.arg) payload.arg = String(action.arg).trim();
        const res = await win.fetch(ASSISTANT_CLI_URL, {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload),
        });
        const data = await res.json().catch(() => ({}));
        if (!res.ok) {
          const msg = (data && data.error && data.error.message) || data.reason || ('HTTP ' + res.status);
          statusEl.textContent = 'Failed: ' + msg;
          statusEl.className = 'asw-action-status is-err';
          cardBtn.disabled = false;
          return;
        }
        const result = (data && data.result) || {};
        const ok = Boolean(result.ok);
        const dur = typeof result.duration_ms === 'number' ? ' · ' + result.duration_ms + 'ms' : '';
        statusEl.textContent = ok ? ('Done' + dur + ' ✓') : ('Exit error' + dur);
        statusEl.className = ok ? 'asw-action-status is-ok' : 'asw-action-status is-err';

        const details = el('details', 'asw-cli-output');
        details.open = true;
        details.setAttribute('open', '');
        const summary = el('summary', 'asw-cli-summary');
        summary.append(
          el('span', 'asw-cli-cmd', result.display || ('ailang-worldd ' + payload.command)),
          el('span', 'asw-cli-pill ' + (ok ? 'is-ok' : 'is-err'), ok ? 'ok' : 'error')
        );
        const outText = String(result.output || result.error || '(no output)');
        const pre = el('pre', 'asw-cli-pre', outText);
        details.append(summary, pre);
        extraHost.append(details);
        cardBtn.disabled = false;
      } catch (err) {
        statusEl.textContent = 'Failed: ' + (err && err.message ? err.message : 'network error');
        statusEl.className = 'asw-action-status is-err';
        cardBtn.disabled = false;
      }
    };

    const renderActionCard = (action, turnEngine) => {
      const card = el('div', 'asw-action-card');
      const info = el('div', 'asw-action-info');
      info.append(el('div', 'asw-action-title', action.label || 'Action'));
      if (action.description) {
        info.append(el('div', 'asw-action-desc', action.description));
      }
      if (action.how_to) {
        info.append(el('div', 'asw-action-howto', 'How to do this yourself: ' + action.how_to));
      }
      const controls = el('div', 'asw-action-controls');
      const statusEl = el('span', 'asw-action-status');
      const extraHost = el('span', 'asw-action-extra');

      if (action.kind === 'schedule_resume' || action.kind === 'schedule_run_now') {
        const btn = el('button', 'asw-action-btn', action.kind === 'schedule_resume' ? 'Resume' : 'Run now');
        btn.type = 'button';
        btn.addEventListener('click', () => executeScheduleAction(action, btn, statusEl));
        controls.append(btn, statusEl);
      } else if (action.kind === 'episode_launch') {
        if (Array.isArray(action.related_episodes) && action.related_episodes.length > 0) {
          const overlapBox = el('div', 'asw-action-overlap');
          overlapBox.append(el('span', 'asw-action-overlap-label', 'Related active work: '));
          for (let ri = 0; ri < action.related_episodes.length; ri++) {
            const rel = action.related_episodes[ri];
            if (!rel || !rel.id) continue;
            if (ri > 0) overlapBox.append(doc.createTextNode(' · '));
            const relLink = el('a', 'asw-inline-link', rel.id + ' (' + (rel.status || 'active') + ')' + (rel.task_title ? ' — ' + rel.task_title : ''));
            relLink.href = safeHashTarget(rel.url) || ('#review/' + encodeURIComponent(rel.id));
            overlapBox.append(relLink);
          }
          info.append(overlapBox);
        }

        const srvState = resolveCardServerState(action);
        const epLabel = srvState.episodeId;

        if (srvState.running) {
          statusEl.textContent = epLabel
            ? ('● Working · ' + epLabel)
            : ('● Launching · ' + (action.preset || 'episode'));
          statusEl.className = 'asw-action-status is-ok';
          const targetLink = el('a', 'asw-inline-link', epLabel ? 'Open episode →' : 'Watch in #heads');
          targetLink.href = epLabel ? ('#review/' + encodeURIComponent(epLabel)) : '#heads';
          extraHost.append(targetLink);
          controls.append(statusEl, extraHost);
        } else {
          const agentSel = el('select', 'asw-launch-agent-select');
          agentSel.setAttribute('aria-label', 'Episode agent');
          agentSel.title = 'Agent that will run this confined episode';
          for (const opt of LAUNCH_AGENT_OPTIONS) {
            const o = el('option', '', opt.label);
            o.value = opt.value;
            agentSel.append(o);
          }
          agentSel.value = defaultLaunchAgentFor(action, turnEngine);
          const hasPriorStatus = Boolean(srvState.status);
          const btn = el('button', 'asw-action-btn', hasPriorStatus ? 'Run again' : 'Launch');
          btn.type = 'button';
          if (srvState.status === 'awaiting_review') {
            statusEl.textContent = '● Awaiting review · ' + (epLabel || action.preset);
            statusEl.className = 'asw-action-status is-ok';
            const reviewLink = el('a', 'asw-inline-link', epLabel ? 'Review & finish PR →' : 'Review in #heads');
            reviewLink.href = epLabel ? ('#review/' + encodeURIComponent(epLabel)) : '#heads';
            extraHost.append(reviewLink);
          } else if (srvState.status === 'finished') {
            statusEl.textContent = '✓ Finished · ' + (epLabel || action.preset);
            statusEl.className = 'asw-action-status is-ok';
            const reviewLink = el('a', 'asw-inline-link', epLabel ? 'Open episode →' : 'Review in #heads');
            reviewLink.href = epLabel ? ('#review/' + encodeURIComponent(epLabel)) : '#heads';
            extraHost.append(reviewLink);
          } else if (srvState.status === 'failed') {
            statusEl.textContent = 'Failed · ' + (epLabel || action.preset) + (srvState.error ? ' (' + srvState.error + ')' : '');
            statusEl.className = 'asw-action-status is-err';
            if (epLabel) {
              const epLink = el('a', 'asw-inline-link', 'Open episode →');
              epLink.href = '#review/' + encodeURIComponent(epLabel);
              extraHost.append(epLink);
            }
          } else if (srvState.status === 'unknown') {
            statusEl.textContent = 'Status unknown · ' + (epLabel || action.preset);
            statusEl.className = 'asw-action-status';
            if (epLabel) {
              const epLink = el('a', 'asw-inline-link', 'Open episode →');
              epLink.href = '#review/' + encodeURIComponent(epLabel);
              extraHost.append(epLink);
            }
          }
          btn.addEventListener('click', () => executeEpisodeLaunch(action, btn, statusEl, extraHost, agentSel.value));
          controls.append(agentSel, btn, statusEl, extraHost);
        }
      } else if (action.kind === 'cli_inspect') {
        const btn = el('button', 'asw-action-btn', 'Run check');
        btn.type = 'button';
        btn.addEventListener('click', () => executeCLIInspectAction(action, btn, statusEl, extraHost));
        controls.append(btn, statusEl);
      } else if (action.kind === 'open_url') {
        const href = safeActionHref(action.url);
        if (href) {
          const link = el('a', 'asw-action-btn asw-action-link', 'Open');
          link.href = href;
          controls.append(link);
        }
      } else if (action.kind === 'open_hash') {
        const hash = safeHashTarget(action.hash);
        if (hash) {
          const btn = el('button', 'asw-action-btn', 'Jump');
          btn.type = 'button';
          btn.addEventListener('click', () => {
            if (win.location) win.location.hash = hash;
            const targetID = hash === '#docparse' ? 'docparse-workbench' : (hash === '#agentq' ? 'agentq-workbench' : '');
            const target = targetID ? doc.getElementById(targetID) : null;
            if (target && typeof target.scrollIntoView === 'function') {
              target.scrollIntoView({ behavior: 'smooth', block: 'start' });
            }
          });
          controls.append(btn);
        }
      }

      if (action.ui_target && typeof action.ui_target === 'object') {
        const showMeBtn = el('button', 'asw-show-me-btn', 'Show me');
        showMeBtn.type = 'button';
        showMeBtn.setAttribute('aria-label', 'Show me: ' + (action.ui_target.label || action.label || 'target'));
        showMeBtn.addEventListener('click', () => {
          triggerShowMe(action.ui_target, action.how_to || '', doc, win, () => {
            if (state.drawerOpen) closeDrawer();
          });
        });
        controls.append(showMeBtn);
      }

      card.append(info, controls);
      if (action.kind === 'cli_inspect') {
        card.append(extraHost);
      }
      return card;
    };

    // Shows state.live in the thinking turn renderThread made.
    const paintLive = (v) => {
      if (!v.live) return;
      const status = state.live.status || 'Thinking…';
      if (v.live.statusEl.textContent !== status) v.live.statusEl.textContent = status;
      const text = visibleStreamText(state.live.text).trim();
      v.live.partial.hidden = !text;
      if (text) renderMarkdownDOM(v.live.partial, text);
    };

    let liveQueued = false;
    const queueLivePaint = () => {
      if (liveQueued) return;
      liveQueued = true;
      const paint = () => {
        liveQueued = false;
        for (const v of views) {
          paintLive(v);
          if (v.stickToBottom) scrollThreadToBottom(v, false);
          else syncJumpLatest(v);
        }
      };
      if (typeof win.requestAnimationFrame === 'function') win.requestAnimationFrame(paint);
      else paint();
    };

    const renderThread = (opts) => {
      const forceScroll = Boolean(opts && opts.forceScroll);
      const smooth = Boolean(opts && opts.smooth);
      for (const v of views) {
        if (v.mode === 'drawer' && v.chipsRow) {
          v.chipsRow.hidden = state.turns.length > 0 || state.running;
        }
        v.thread.textContent = '';
        v.live = null;
        if (state.turns.length === 0 && !state.running) {
          const empty = el('div', 'asw-empty');
          if (v.mode === 'drawer') {
            empty.append(
              el('p', 'asw-empty-title', 'Ask about World or personalise this app.')
            );
          } else {
            empty.append(
              el('p', 'asw-empty-title', 'Ask about live World state or pick a quick prompt above.'),
              el('p', 'asw-empty-sub', 'Answers are grounded in live daemon state and paired with safe one-click Action Cards.')
            );
          }
          v.thread.append(empty);
          v.stickToBottom = true;
          syncJumpLatest(v);
          continue;
        }

        for (const turn of state.turns) {
          const msg = el('article', 'asw-turn is-' + turn.role);
          const meta = el('div', 'asw-turn-meta');
          meta.append(el('span', 'asw-turn-role', turn.role === 'user' ? 'You' : 'World Assistant'));
          if (turn.role === 'user' && turn.hasViewContext) {
            meta.append(el('span', 'asw-turn-attach-pill', turn.hasScreenshot ? 'view + screenshot' : 'view captured'));
          }
          if (turn.role === 'assistant' && turn.engine) {
            meta.append(el('span', 'asw-engine-pill is-' + formatEngineLabel(turn.engine), formatEngineLabel(turn.engine)));
          }
          msg.append(meta);

          const bodyEl = el('div', 'asw-turn-body');
          if (turn.role === 'user') {
            bodyEl.append(el('p', 'asw-md-p', turn.content));
          } else {
            renderMarkdownDOM(bodyEl, turn.content);
          }
          msg.append(bodyEl);

          if (turn.role === 'assistant' && Array.isArray(turn.a2uiCards) && turn.a2uiCards.length > 0) {
            renderA2UICardsDOM(msg, turn.a2uiCards);
          }

          if (turn.fallbackNote) {
            msg.append(el('div', 'asw-fallback-note', turn.fallbackNote));
          }

          if (Array.isArray(turn.actions) && turn.actions.length > 0) {
            const actionsWrap = el('div', 'asw-actions');
            for (const action of turn.actions) {
              actionsWrap.append(renderActionCard(action, turn.engine));
            }
            msg.append(actionsWrap);
          }

          v.thread.append(msg);
        }

        if (state.running) {
          const thinking = el('article', 'asw-turn is-assistant is-thinking');
          thinking.setAttribute('aria-live', 'polite');
          const meta = el('div', 'asw-turn-meta');
          meta.append(el('span', 'asw-turn-role', 'World Assistant'));
          thinking.append(meta);
          const partial = el('div', 'asw-turn-body asw-stream-body');
          partial.setAttribute('aria-live', 'off'); // the status line is announced, not every piece
          partial.hidden = true;
          const bodyEl = el('div', 'asw-turn-body asw-thinking-body');
          const statusEl = el('span', 'asw-thinking-text', 'Thinking…');
          bodyEl.append(el('span', 'asw-spinner'), statusEl);
          thinking.append(partial, bodyEl);
          v.thread.append(thinking);
          v.live = { partial, statusEl };
          paintLive(v);
        }

        if (forceScroll || v.stickToBottom) {
          scrollThreadToBottom(v, smooth);
        } else {
          syncJumpLatest(v);
        }
      }
    };

    const loadHealth = async () => {
      state.healthLoaded = true;
      try {
        const [schedRes, alwRes, fbRes, healthRes, launchesRes] = await Promise.all([
          win.fetch(SCHEDULES_JSON_URL, { credentials: 'omit', cache: 'no-store' }),
          win.fetch(ALLOWANCES_JSON_URL, { credentials: 'omit', cache: 'no-store' }),
          win.fetch(UI_FEEDBACK_JSON_URL, { credentials: 'omit', cache: 'no-store' }),
          win.fetch(HEALTH_JSON_URL, { credentials: 'omit', cache: 'no-store' }).catch(() => null),
          win.fetch(EPISODE_LAUNCHES_JSON_URL, { credentials: 'omit', cache: 'no-store' }).catch(() => null),
        ]);
        const schedDoc = schedRes && schedRes.ok ? await schedRes.json().catch(() => null) : null;
        const alwDoc = alwRes && alwRes.ok ? await alwRes.json().catch(() => null) : null;
        const fbDoc = fbRes && fbRes.ok ? await fbRes.json().catch(() => null) : null;
        const healthDoc = healthRes && healthRes.ok ? await healthRes.json().catch(() => null) : null;
        const launchesDoc = launchesRes && launchesRes.ok ? await launchesRes.json().catch(() => null) : null;
        const nextHealth = summarizeHealthFromEndpoints(schedDoc, alwDoc, fbDoc);
        const prevSig = JSON.stringify({
          launches: Array.from(state.launchesById.entries()),
          episodes: Array.from(state.episodesById.entries()),
        });
        const nextActiveSet = new Set();
        const sessions = healthDoc && healthDoc.active && Array.isArray(healthDoc.active.sessions)
          ? healthDoc.active.sessions
          : [];
        for (const s of sessions) {
          if (s && s.episode) nextActiveSet.add(String(s.episode));
        }
        state.activeSessions = nextActiveSet;

        if (launchesDoc && typeof launchesDoc === 'object') {
          const nextLaunches = new Map();
          const nextEpisodes = new Map();
          const nextRunningPT = new Map();
          const eps = Array.isArray(launchesDoc.episodes) ? launchesDoc.episodes : [];
          let runningEpCount = 0;
          for (const ep of eps) {
            if (!ep || !ep.id) continue;
            const id = String(ep.id);
            nextEpisodes.set(id, ep);
            if (ep.status === 'running') {
              runningEpCount++;
              const pt = presetTaskKey(ep.preset, ep.task_sha256);
              if (pt && !nextRunningPT.has(pt)) {
                nextRunningPT.set(pt, ep);
              }
            }
          }
          const lns = Array.isArray(launchesDoc.launches) ? launchesDoc.launches : [];
          for (const ln of lns) {
            if (!ln || !ln.launch_id) continue;
            nextLaunches.set(String(ln.launch_id), ln);
            if (ln.running || ln.status === 'launching' || ln.status === 'running') {
              const pt = presetTaskKey(ln.preset, ln.task_sha256);
              if (pt && !nextRunningPT.has(pt)) {
                nextRunningPT.set(pt, ln);
              }
            }
          }
          state.launchesById = nextLaunches;
          state.episodesById = nextEpisodes;
          state.runningByPresetTask = nextRunningPT;
          state.launchesLoaded = true;
          if (runningEpCount > nextHealth.active_episodes) {
            nextHealth.active_episodes = runningEpCount;
          }
        } else if (nextActiveSet.size > nextHealth.active_episodes) {
          nextHealth.active_episodes = nextActiveSet.size;
        }
        state.health = nextHealth;
        renderHealthStrip();
        const nextSig = JSON.stringify({
          launches: Array.from(state.launchesById.entries()),
          episodes: Array.from(state.episodesById.entries()),
        });
        const synced = syncCardsWithServerLaunches();
        if (synced || prevSig !== nextSig) {
          renderThread();
        }
      } catch (_) {
        // Keep last known health strip on transient read errors.
      }
    };

    const hydrateHistoryFromRuns = async () => {
      if (state.threadScope !== 'world' || state.historyHydrated || state.turns.length > 0) return;
      state.historyHydrated = true;
      try {
        const res = await win.fetch(ASSISTANT_RUNS_URL, { credentials: 'omit', cache: 'no-store' });
        if (!res || !res.ok) return;
        const docData = await res.json().catch(() => null);
        if (state.turns.length > 0) return;
        const runs = Array.isArray(docData && docData.runs) ? docData.runs.slice(0, 5).reverse() : [];
        if (runs.length === 0) return;
        const hydrated = [];
        for (const run of runs) {
          if (!run) continue;
          const promptText = Array.isArray(run.inputs) && run.inputs[0] && run.inputs[0].name
            ? String(run.inputs[0].name).trim()
            : '';
          if (promptText) {
            hydrated.push({
              role: 'user',
              content: promptText,
              text: promptText,
              runId: run.id || '',
              at: run.created_at || '',
            });
          }
          const replyText = String(run.preview_markdown || '').trim();
          if (replyText) {
            hydrated.push({
              role: 'assistant',
              content: replyText,
              text: replyText,
              engine: run.action || 'instant',
              fallbackNote: '',
              actions: [],
              runId: run.id || '',
              at: run.created_at || '',
            });
          }
        }
        if (hydrated.length > 0 && state.threadScope === 'world') {
          state.turns = hydrated.slice(-MAX_PERSISTED_TURNS);
          writeStoredMessages(state.turns, 'world');
          renderThread();
        }
      } catch (_) {
        // Best-effort hydration; ignore network errors.
      }
    };

    const clearChat = () => {
      state.turns = [];
      state.queue = [];
      state.error = '';
      state.historyHydrated = true;
      clearAttachment();
      clearStoredMessages();
      renderError();
      renderQueue();
      renderThread();
    };

    // Reads one reply from the stream route into state.live. Resolves to {ok, status, data} like
    // the run route's answer, or to null when this daemon or browser cannot stream.
    const streamReply = async (payload) => {
      if (typeof win.ReadableStream !== 'function' || typeof win.TextDecoder !== 'function') return null;
      const res = await win.fetch(ASSISTANT_STREAM_URL, {
        method: 'POST',
        credentials: 'omit',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json', Accept: 'text/event-stream' },
        body: JSON.stringify(payload),
      });
      if (res.status === 404 || res.status === 405) return null;
      if (!res.ok) return { ok: false, status: res.status, data: await res.json().catch(() => ({})) };
      const type = String((res.headers && res.headers.get && res.headers.get('Content-Type')) || '');
      if (!type.startsWith('text/event-stream') || !res.body || typeof res.body.getReader !== 'function') return null;

      let result = null;
      let events = 0;
      const push = createSSEParser((name, raw) => {
        events++;
        const data = JSON.parse(raw);
        if (name === 'status') {
          // A new engine attempt starts its answer again.
          if (data.stage === 'engine' || data.stage === 'fallback') state.live.text = '';
          state.live.status = String(data.message || '');
        } else if (name === 'delta') {
          state.live.text += String(data.text || '');
        } else if (name === 'done') {
          result = { ok: true, status: res.status, data };
        } else if (name === 'error') {
          result = { ok: false, status: res.status, data };
        }
        if (!result) queueLivePaint();
      });
      const reader = res.body.getReader();
      const decoder = new win.TextDecoder();
      while (!result) {
        const { done, value } = await reader.read();
        if (done) break;
        push(decoder.decode(value, { stream: true }));
      }
      if (result) {
        Promise.resolve(reader.cancel()).catch(() => {});
        return result;
      }
      // Asking again after a reply began could run the engine and record the run twice.
      if (events > 0) throw new Error('the reply stopped before it finished');
      return null;
    };

    const requestReply = async (payload) => {
      if (typeof win.ReadableStream === 'function' && typeof win.TextDecoder === 'function') {
        const streamed = await streamReply(payload);
        if (streamed) return streamed;
      }
      const res = await win.fetch(ASSISTANT_RUN_URL, {
        method: 'POST',
        credentials: 'omit',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      });
      return { ok: res.ok, status: res.status, data: await res.json().catch(() => ({})) };
    };

    const sendPrompt = async (promptText, opts) => {
      const cleanPrompt = String(promptText || '').trim();
      if (!cleanPrompt) {
        state.error = 'Ask a question or click a quick-prompt chip.';
        renderError();
        return;
      }
      if (cleanPrompt.length > MAX_PROMPT_LEN) {
        state.error = 'Prompt exceeds ' + MAX_PROMPT_LEN + ' characters.';
        renderError();
        return;
      }
      if (state.running) {
        state.error = '';
        renderError();
        state.queue.push(cleanPrompt);
        renderQueue();
        return;
      }

      const fromDrawer = Boolean((opts && opts.source === 'drawer') || state.drawerOpen);
      let viewContext = state.attachment.viewContext;
      if (!viewContext && fromDrawer) {
        viewContext = captureViewContext(doc, win);
      }
      const pendingAttach = (viewContext || state.attachment.screenshotB64)
        ? {
            viewContext,
            screenshotB64: state.attachment.screenshotB64,
          }
        : null;

      const historyPayload = state.turns.map(t => ({ role: t.role, content: t.content }));
      const built = buildAssistantPayload(cleanPrompt, state.engine, historyPayload, pendingAttach);
      if (built.error) {
        state.error = built.error;
        renderError();
        return;
      }

      clearAttachment();
      state.error = '';
      renderError();
      state.running = true;
      state.live = { status: '', text: '' };
      syncSendButton();

      state.turns.push({
        role: 'user',
        content: built.payload.prompt,
        text: built.payload.prompt,
        hasViewContext: Boolean(pendingAttach && pendingAttach.viewContext),
        hasScreenshot: Boolean(pendingAttach && pendingAttach.screenshotB64),
        at: new Date().toISOString(),
      });
      if (state.turns.length > MAX_PERSISTED_TURNS) {
        state.turns = state.turns.slice(-MAX_PERSISTED_TURNS);
      }
      state.historyHydrated = true;
      writeStoredMessages(state.turns);
      renderThread({ forceScroll: true, smooth: true });

      let replyRendered = false;
      try {
        const res = await requestReply(built.payload);
        const data = res.data;
        if (!res.ok) {
          const msg = (data && data.error && data.error.message) || data.reason || ('Assistant request failed (HTTP ' + res.status + ')');
          state.error = msg;
          renderError();
          return;
        }
        if (data && data.summary) {
          state.health = {
            active_episodes: Number(data.summary.active_episodes || 0),
            paused_schedules: Number(data.summary.paused_schedules || 0),
            stale_allowances: Number(data.summary.stale_allowances || 0),
            open_ui_notes: Number(data.summary.open_ui_notes || 0),
          };
          renderHealthStrip();
        }
        const replyText = String(data.reply_markdown || '');
        state.turns.push({
          role: 'assistant',
          content: replyText,
          text: replyText,
          engine: data.engine_used || 'instant',
          fallbackNote: data.fallback_note || '',
          actions: Array.isArray(data.actions) ? data.actions : [],
          a2uiCards: normalizeA2UICards(data.a2ui_cards),
          runId: (data.run && data.run.id) || '',
          at: (data.run && data.run.created_at) || new Date().toISOString(),
        });
        if (state.turns.length > MAX_PERSISTED_TURNS) {
          state.turns = state.turns.slice(-MAX_PERSISTED_TURNS);
        }
        writeStoredMessages(state.turns);
        state.running = false;
        replyRendered = true;
        renderThread({ forceScroll: false, smooth: true });
      } catch (err) {
        state.error = 'Assistant request failed: ' + (err && err.message ? err.message : 'network error');
        renderError();
      } finally {
        state.running = false;
        syncSendButton();
        if (!replyRendered && state.queue.length === 0) {
          renderThread({ forceScroll: false, smooth: false });
        }
        if (state.queue.length > 0) {
          const nextPrompt = state.queue.shift();
          renderQueue();
          void sendPrompt(nextPrompt, { source: state.drawerOpen ? 'drawer' : 'inline' });
        }
      }
    };

    const buildViewSurface = (mode) => {
      const isDrawer = mode === 'drawer';
      const root = isDrawer ? el('aside', 'asw-drawer') : el('section', 'asw-panel');
      root.id = isDrawer ? 'asw-drawer' : 'assistant-workbench';
      root.setAttribute('aria-label', 'AILANG World Assistant');
      if (isDrawer) {
        root.hidden = true;
        root.setAttribute('aria-hidden', 'true');
      }

      let backAppsBtn = null;
      let fullscreenBtn = null;

      if (isDrawer) {
        const header = el('div', 'asw-drawer-header');
        header.append(el('h2', 'asw-drawer-title', 'λ Assistant'));
        const actions = el('div', 'asw-drawer-actions');

        const openFull = el('button', 'asw-drawer-btn asw-drawer-icon-btn');
        openFull.type = 'button';
        openFull.id = 'asw-drawer-fullscreen';
        openFull.title = 'Open full screen';
        openFull.setAttribute('aria-label', 'Open full screen');
        openFull.append(makeIcon(doc, 'expand', '↗'));
        openFull.addEventListener('click', () => {
          closeDrawer();
          const loc = win.location || {};
          const curPath = String(loc.pathname || '/surface');
          if (curPath === '/surface') {
            setDedicatedMode(true);
            loc.hash = '#assistant';
          } else if (win.location) {
            win.location.href = '/surface#assistant';
          }
        });

        const newBtn = el('button', 'asw-drawer-btn asw-drawer-icon-btn');
        newBtn.type = 'button';
        newBtn.id = 'asw-drawer-new-chat';
        newBtn.title = 'New chat';
        newBtn.setAttribute('aria-label', 'New chat');
        newBtn.append(makeIcon(doc, 'new', '+'));
        newBtn.addEventListener('click', clearChat);

        const closeBtn = el('button', 'asw-drawer-btn asw-drawer-icon-btn asw-drawer-close');
        closeBtn.type = 'button';
        closeBtn.id = 'asw-drawer-close';
        closeBtn.title = 'Close (Esc)';
        closeBtn.setAttribute('aria-label', 'Close Assistant drawer');
        closeBtn.append(makeIcon(doc, 'close', '×'));
        closeBtn.addEventListener('click', closeDrawer);

        actions.append(openFull, newBtn, closeBtn);
        header.append(actions);
        root.append(header);
      } else {
        const header = el('div', 'asw-header');
        const titleWrap = el('div', 'asw-title-wrap');
        const titleRow = el('div', 'asw-title-row');
        titleRow.append(
          el('h2', 'asw-title', 'AILANG World Assistant'),
          el('span', 'asw-badge', 'live state · read-only')
        );
        titleWrap.append(
          titleRow,
          el('p', 'asw-subtitle', 'Ask about running episodes, paused schedules, stale allowances, presets, UI notes, or launch work directly via verified Action Cards.')
        );

        const headerActions = el('div', 'asw-header-actions');
        backAppsBtn = el('button', 'asw-back-btn', '← All Apps');
        backAppsBtn.type = 'button';
        backAppsBtn.id = 'asw-back-apps';
        backAppsBtn.hidden = true;

        fullscreenBtn = el('button', 'asw-fullscreen-btn', 'Open full-screen chat ↗');
        fullscreenBtn.type = 'button';
        fullscreenBtn.id = 'asw-open-fullscreen';

        const newChatBtn = el('button', 'asw-new-chat-btn', 'New chat');
        newChatBtn.type = 'button';
        newChatBtn.id = 'asw-new-chat';
        newChatBtn.addEventListener('click', clearChat);

        const refreshBtn = el('button', 'asw-refresh-btn', 'Refresh state');
        refreshBtn.type = 'button';
        refreshBtn.id = 'asw-refresh-health';
        refreshBtn.addEventListener('click', () => loadHealth());

        headerActions.append(backAppsBtn, fullscreenBtn, newChatBtn, refreshBtn);
        header.append(titleWrap, headerActions);
        root.append(header);
      }

      // Live Health Strip
      const healthStrip = el('div', 'asw-health-strip');
      healthStrip.setAttribute('role', 'region');
      healthStrip.setAttribute('aria-label', 'World live health');
      root.append(healthStrip);

      // Quiet Active App Evolution Bar (drawer only; hidden outside apps)
      let appEvoBar = null;
      if (isDrawer) {
        appEvoBar = el('div', 'asw-app-evo');
        appEvoBar.id = 'asw-drawer-app-evo';
        appEvoBar.hidden = true;
        root.append(appEvoBar);
      }

      // Quick-Prompt Chips
      const chipsRow = el('div', 'asw-chips');
      chipsRow.setAttribute('role', 'group');
      chipsRow.setAttribute('aria-label', 'Quick prompts');
      for (const chip of QUICK_PROMPTS) {
        const btn = el('button', chip.primary ? 'asw-chip is-primary' : 'asw-chip', isDrawer ? (chip.shortLabel || chip.label) : chip.label);
        btn.type = 'button';
        btn.id = (isDrawer ? 'asw-drawer-chip-' : 'asw-chip-') + chip.id;
        btn.title = chip.label;
        btn.addEventListener('click', () => {
          sendPrompt(chip.prompt, { source: mode });
        });
        chipsRow.append(btn);
      }
      root.append(chipsRow);

      // Chat Thread + Floating "Jump to latest" Pill
      const threadWrap = el('div', 'asw-thread-wrap');
      const thread = el('div', 'asw-thread');
      thread.setAttribute('aria-live', 'polite');
      const jumpLatestBtn = el('button', 'asw-jump-latest', '↓ Jump to latest');
      jumpLatestBtn.type = 'button';
      jumpLatestBtn.id = isDrawer ? 'asw-drawer-jump-latest' : 'asw-jump-latest';
      jumpLatestBtn.hidden = true;
      jumpLatestBtn.setAttribute('aria-label', 'Jump to latest message');
      threadWrap.append(thread, jumpLatestBtn);
      root.append(threadWrap);

      // Error Banner
      const errorBox = el('div', 'asw-error');
      errorBox.hidden = true;
      root.append(errorBox);

      // Queued Follow-ups Bar
      const queueBar = el('div', 'asw-queue-bar');
      queueBar.id = isDrawer ? 'asw-drawer-queue-bar' : 'asw-queue-bar';
      queueBar.hidden = true;
      queueBar.setAttribute('aria-live', 'polite');
      root.append(queueBar);

      // Composer
      const composer = el('div', 'asw-composer');

      // Attachment Bar (captured view / screenshot chip)
      const attachBar = el('div', 'asw-attach-bar');
      attachBar.id = isDrawer ? 'asw-drawer-attach-bar' : 'asw-attach-bar';
      attachBar.hidden = true;
      composer.append(attachBar);

      const input = el('textarea', 'asw-input');
      input.id = isDrawer ? 'asw-drawer-input' : 'asw-prompt-input';
      input.rows = 2;
      input.placeholder = isDrawer
        ? 'Ask World anything or capture this view…'
        : 'Ask World anything (e.g. "any stale allowances or paused schedules?", "launch world-ui-polish episode", "parse a pdf")…';
      input.setAttribute('aria-label', 'Ask AILANG World Assistant');

      const composerBar = el('div', 'asw-composer-bar');
      const leftTools = el('div', 'asw-composer-tools');

      // Engine picker
      const engineSelect = el('select', 'asw-engine-select');
      engineSelect.id = isDrawer ? 'asw-drawer-engine' : 'asw-engine-select';
      engineSelect.setAttribute('aria-label', 'Assistant engine');
      engineSelect.title = 'Choose which engine answers your question (Auto — Agy → Codex → Claude)';
      for (const opt of ENGINE_OPTIONS) {
        const optionEl = el('option', '', isDrawer ? (opt.shortLabel || opt.label) : opt.label);
        optionEl.value = opt.value;
        engineSelect.append(optionEl);
      }
      engineSelect.value = state.engine;
      engineSelect.addEventListener('change', () => {
        const next = String(engineSelect.value || 'auto').trim().toLowerCase();
        state.engine = VALID_ENGINES.has(next) ? next : 'auto';
        syncEngineSelects();
        writeStoredEngine(state.engine);
      });
      leftTools.append(engineSelect);

      // Capture view button (instant, zero browser permission prompt)
      const captureBtn = el('button', isDrawer ? 'asw-tool-btn asw-capture-btn is-icon' : 'asw-tool-btn asw-capture-btn', isDrawer ? '' : 'Capture view');
      captureBtn.type = 'button';
      captureBtn.id = isDrawer ? 'asw-drawer-capture' : 'asw-capture-view-btn';
      captureBtn.setAttribute('aria-label', 'Capture current view context');
      captureBtn.title = 'Capture current view context (route, headings, active app)';
      if (isDrawer) captureBtn.append(makeIcon(doc, 'view', '◎'));
      captureBtn.addEventListener('click', () => {
        captureCurrentView();
      });
      leftTools.append(captureBtn);

      // Hidden image file picker fallback for browsers without getDisplayMedia (e.g. WKWebView / World.app)
      const imageFileInput = el('input', 'asw-hidden-file');
      imageFileInput.type = 'file';
      imageFileInput.accept = 'image/png,image/jpeg,image/webp';
      imageFileInput.hidden = true;
      imageFileInput.setAttribute('aria-hidden', 'true');
      imageFileInput.addEventListener('change', () => {
        const files = imageFileInput.files;
        if (files && files[0]) {
          void attachImageFile(files[0]);
        }
        try { imageFileInput.value = ''; } catch (_) {}
      });
      composer.append(imageFileInput);

      // Optional Screenshot PNG capture / image attach button
      const screenshotBtn = el('button', isDrawer ? 'asw-tool-btn asw-screenshot-btn is-icon' : 'asw-tool-btn asw-screenshot-btn', isDrawer ? '' : 'Screenshot');
      screenshotBtn.type = 'button';
      screenshotBtn.id = isDrawer ? 'asw-drawer-screenshot' : 'asw-screenshot-btn';
      screenshotBtn.setAttribute('aria-label', 'Capture screenshot or attach image');
      screenshotBtn.title = 'Capture screenshot or attach image (or paste ⌘V / drop)';
      if (isDrawer) screenshotBtn.append(makeIcon(doc, 'image', '⬚'));
      screenshotBtn.addEventListener('click', () => {
        void captureScreenshot(imageFileInput);
      });
      leftTools.append(screenshotBtn);

      // Voice Mic button
      const SpeechRec = win.SpeechRecognition || win.webkitSpeechRecognition || null;
      const micBtn = el('button', isDrawer ? 'asw-mic-btn is-icon' : 'asw-mic-btn', isDrawer ? '' : 'Mic');
      micBtn.type = 'button';
      micBtn.id = isDrawer ? 'asw-drawer-mic' : 'asw-mic-btn';
      micBtn.setAttribute('aria-label', 'Voice input');
      micBtn.title = 'Voice input';
      if (isDrawer) micBtn.append(makeIcon(doc, 'mic', '●'));
      micBtn.hidden = !SpeechRec;
      let activeRecognition = null;

      const setMicListening = (active) => {
        state.listening = active;
        micBtn.setAttribute('aria-pressed', active ? 'true' : 'false');
        micBtn.title = active ? 'Stop voice input' : 'Voice input';
        if (!isDrawer) {
          micBtn.textContent = active ? 'Listening…' : 'Mic';
        }
      };

      if (SpeechRec) {
        micBtn.addEventListener('click', () => {
          if (state.listening && activeRecognition) {
            try { activeRecognition.stop(); } catch (_) {}
            return;
          }
          try {
            const rec = new SpeechRec();
            rec.lang = 'en-US';
            rec.interimResults = false;
            rec.maxAlternatives = 1;
            activeRecognition = rec;
            setMicListening(true);
            rec.onresult = (ev) => {
              const transcript = ev && ev.results && ev.results[0] && ev.results[0][0] ? ev.results[0][0].transcript : '';
              if (transcript) {
                input.value = input.value ? (input.value.trimEnd() + ' ' + transcript) : transcript;
                input.focus();
              }
            };
            rec.onerror = () => {
              setMicListening(false);
              activeRecognition = null;
            };
            rec.onend = () => {
              setMicListening(false);
              activeRecognition = null;
            };
            rec.start();
          } catch (_) {
            setMicListening(false);
          }
        });
      }
      leftTools.append(micBtn);

      const sendBtn = el('button', 'asw-send-btn', 'Ask');
      sendBtn.type = 'button';
      sendBtn.id = isDrawer ? 'asw-drawer-send' : 'asw-send-btn';

      const handleSubmit = () => {
        const text = input.value;
        if (!String(text || '').trim()) return;
        input.value = '';
        sendPrompt(text, { source: mode });
      };
      sendBtn.addEventListener('click', handleSubmit);
      input.addEventListener('keydown', (ev) => {
        if (ev.key === 'Enter' && !ev.shiftKey) {
          ev.preventDefault();
          handleSubmit();
        }
      });

      // Paste PNG image directly into composer
      input.addEventListener('paste', (ev) => {
        const items = ev && ev.clipboardData && ev.clipboardData.items;
        if (!items) return;
        for (const item of items) {
          if (item && item.kind === 'file' && String(item.type || '').startsWith('image/')) {
            const file = item.getAsFile && item.getAsFile();
            if (file) {
              if (typeof ev.preventDefault === 'function') ev.preventDefault();
              void attachImageFile(file);
              return;
            }
          }
        }
      });

      // Drag-and-drop PNG image onto composer
      composer.addEventListener('dragover', (ev) => {
        if (typeof ev.preventDefault === 'function') ev.preventDefault();
        if (composer.classList && typeof composer.classList.add === 'function') {
          composer.classList.add('is-dragover');
        }
      });
      composer.addEventListener('dragleave', () => {
        if (composer.classList && typeof composer.classList.remove === 'function') {
          composer.classList.remove('is-dragover');
        }
      });
      composer.addEventListener('drop', (ev) => {
        if (typeof ev.preventDefault === 'function') ev.preventDefault();
        if (composer.classList && typeof composer.classList.remove === 'function') {
          composer.classList.remove('is-dragover');
        }
        const files = ev && ev.dataTransfer && ev.dataTransfer.files;
        if (!files || !files.length) return;
        for (const f of files) {
          if (f && String(f.type || '').startsWith('image/')) {
            void attachImageFile(f);
            return;
          }
        }
      });

      composerBar.append(leftTools, sendBtn);
      composer.append(input, composerBar);
      root.append(composer);

      const view = {
        mode,
        root,
        backAppsBtn,
        fullscreenBtn,
        healthStrip,
        appEvoBar,
        chipsRow,
        threadWrap,
        thread,
        jumpLatestBtn,
        stickToBottom: true,
        errorBox,
        queueBar,
        attachBar,
        input,
        engineSelect,
        captureBtn,
        screenshotBtn,
        micBtn,
        sendBtn,
      };
      thread.addEventListener('scroll', () => {
        view.stickToBottom = isThreadNearBottom(thread);
        syncJumpLatest(view);
      });
      jumpLatestBtn.addEventListener('click', () => {
        view.stickToBottom = true;
        syncJumpLatest(view);
        scrollThreadToBottom(view, true);
      });
      views.push(view);
      return view;
    };

    const inlineView = buildViewSurface('inline');
    const panel = inlineView.root;
    const backAppsBtn = inlineView.backAppsBtn;
    const fullscreenBtn = inlineView.fullscreenBtn;

    // Mount persistent floating Assistant FAB + right-hand drawer when document.body exists.
    if (doc.body && typeof doc.body.appendChild === 'function') {
      fabBtn = el('button', 'asw-drawer-fab');
      fabBtn.type = 'button';
      fabBtn.id = 'asw-drawer-fab';
      fabBtn.setAttribute('aria-label', 'Open World Assistant drawer (⌘J)');
      fabBtn.setAttribute('aria-keyshortcuts', 'Meta+J Control+J');
      fabBtn.append(
        doc.createTextNode('λ Assistant'),
        el('kbd', 'asw-fab-kbd', '⌘J')
      );
      fabBtn.addEventListener('click', toggleDrawer);
      doc.body.appendChild(fabBtn);

      drawerView = buildViewSurface('drawer');
      doc.body.appendChild(drawerView.root);
    }

    syncSendButton();
    renderHealthStrip();
    renderAttachments();
    renderThread();

    const syncDedicatedButtons = () => {
      const space = doc.getElementById('apps-space');
      const isDedicated = Boolean(
        space && space.classList && typeof space.classList.contains === 'function'
          ? space.classList.contains('is-assistant-dedicated')
          : state.dedicated
      );
      state.dedicated = isDedicated;
      if (backAppsBtn) backAppsBtn.hidden = !isDedicated;
      if (fullscreenBtn) fullscreenBtn.hidden = isDedicated;
      if (isDedicated && state.drawerOpen) {
        closeDrawer();
      }
      syncFabVisibility();
    };

    const setDedicatedMode = (on) => {
      const dedicated = Boolean(on);
      state.dedicated = dedicated;
      const space = doc.getElementById('apps-space');
      if (space && space.classList && typeof space.classList.toggle === 'function') {
        space.classList.toggle('is-assistant-dedicated', dedicated);
      }
      if (dedicated && space) {
        space.hidden = false;
        space.inert = false;
        if (typeof space.scrollTop === 'number') space.scrollTop = 0;
      }
      if (dedicated && state.drawerOpen) {
        closeDrawer();
      }
      syncDedicatedButtons();
      if (dedicated) {
        scrollThreadToBottom(inlineView, false);
      }
    };

    if (backAppsBtn) {
      backAppsBtn.addEventListener('click', () => {
        setDedicatedMode(false);
        if (win.location) win.location.hash = '#apps';
      });
    }

    if (fullscreenBtn) {
      fullscreenBtn.addEventListener('click', () => {
        setDedicatedMode(true);
        if (win.location) win.location.hash = '#assistant';
      });
    }

    const mountIntoAppsSpace = () => {
      const space = doc.getElementById('apps-space');
      if (!space) return false;
      if (panel.parentNode !== space || space.firstChild !== panel) {
        if (space.firstChild) {
          space.insertBefore(panel, space.firstChild);
        } else {
          space.appendChild(panel);
        }
      }
      syncDedicatedButtons();
      if (!space.hidden && !state.healthLoaded) {
        loadHealth();
      }
      if (!space.hidden && !state.historyHydrated && state.turns.length === 0) {
        hydrateHistoryFromRuns();
      }
      return true;
    };

    const handleHash = () => {
      const hash = (win.location && win.location.hash) || '';
      if (hash === '#assistant') {
        const space = doc.getElementById('apps-space');
        if (space && space.hidden) {
          const assistantLink = doc.getElementById('assistant-angle');
          if (assistantLink && typeof assistantLink.click === 'function') {
            assistantLink.click();
          } else {
            space.hidden = false;
            space.inert = false;
          }
        }
        mountIntoAppsSpace();
        setDedicatedMode(true);
        syncThreadScope('world');
      } else {
        setDedicatedMode(false);
        syncThreadScope();
        if (state.drawerOpen) refreshDrawerAppEvolution();
      }
    };

    mountIntoAppsSpace();
    if (typeof win.MutationObserver === 'function') {
      const space = doc.getElementById('apps-space');
      if (space) {
        const obs = new win.MutationObserver(() => {
          mountIntoAppsSpace();
          syncDedicatedButtons();
          if (syncThreadScope() && state.drawerOpen) {
            refreshDrawerAppEvolution();
          }
        });
        obs.observe(space, { childList: true, attributes: true, attributeFilter: ['hidden', 'class', 'data-active-app'] });
      }
    }
    if (typeof win.addEventListener === 'function') {
      win.addEventListener('hashchange', handleHash);
      win.addEventListener('storage', (ev) => {
        if (!ev) return;
        if (ev.key === threadStorageKey(state.threadScope)) {
          state.turns = readStoredMessages(state.threadScope);
          renderThread();
          loadHealth();
        } else if (ev.key === ENGINE_STORAGE_KEY) {
          state.engine = readStoredEngine();
          syncEngineSelects();
        }
      });
      win.addEventListener('keydown', (ev) => {
        if (!ev) return;
        const keyLower = String(ev.key || '').toLowerCase();
        if ((ev.metaKey || ev.ctrlKey) && !ev.altKey && keyLower === 'j') {
          if (typeof ev.preventDefault === 'function') ev.preventDefault();
          if (state.dedicated) {
            if (inlineView.input && typeof inlineView.input.focus === 'function') {
              inlineView.input.focus();
            }
          } else {
            toggleDrawer();
          }
        } else if (ev.key === 'Escape' && state.drawerOpen) {
          if (typeof ev.preventDefault === 'function') ev.preventDefault();
          closeDrawer();
        }
      });
    }
    handleHash();
    syncFabVisibility();
    consumePendingSpotlight(doc, win);

    const openWithPrompt = (promptText, autoSend) => {
      syncThreadScope();
      if (!state.dedicated && !state.drawerOpen) {
        openDrawer();
      }
      const text = String(promptText || '').trim();
      if (text) {
        if (autoSend) {
          sendPrompt(text);
        } else if (drawerView && drawerView.input) {
          drawerView.input.value = text;
          if (typeof drawerView.input.focus === 'function') drawerView.input.focus();
        }
      }
      return true;
    };

    const instance = {
      panel,
      drawer: drawerView ? drawerView.root : null,
      fab: fabBtn,
      state,
      mountIntoAppsSpace,
      setDedicatedMode,
      syncThreadScope,
      openDrawer,
      closeDrawer,
      toggleDrawer,
      openWithPrompt,
      captureCurrentView,
      captureScreenshot,
      clearAttachment,
      loadHealth,
      hydrateHistoryFromRuns,
      clearChat,
      sendPrompt,
      renderMarkdownDOM,
      renderA2UICardsDOM,
    };
    if (win) {
      win.WorldOpenAssistantPrompt = (promptText, autoSend) => openWithPrompt(promptText, autoSend);
    }
    if (globalThis.WorldAssistantWorkbench) {
      globalThis.WorldAssistantWorkbench._instance = instance;
    }
    return instance;
  }

  globalThis.WorldAssistantWorkbench = {
    QUICK_PROMPTS,
    ENGINE_OPTIONS,
    SPOTLIGHT_STORAGE_KEY,
    buildAssistantPayload,
    formatEngineLabel,
    createSSEParser,
    visibleStreamText,
    isThreadNearBottom,
    safeActionHref,
    safeHashTarget,
    parseInlineMarkdown,
    parseMarkdownBlocks,
    normalizeA2UICards,
    summarizeHealthFromEndpoints,
    captureViewContext,
    captureViewportScreenshot,
    triggerShowMe,
    consumePendingSpotlight,
    runSpotlight,
    initAssistantWorkbench,
  };

  if (typeof document !== 'undefined' && typeof window !== 'undefined') {
    const boot = () => initAssistantWorkbench(document, window);
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', boot, { once: true });
    } else {
      boot();
    }
  }
})();
