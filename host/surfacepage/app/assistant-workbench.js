// AILANG World OS Assistant Workbench — mounts at the top of /surface#apps (and #assistant).
// Talks to POST /surface/apps/assistant/run, POST /surface/schedules, POST /surface/episode-launch,
// and read-only health endpoints (/surface/schedules.json, /surface/allowances.json, /surface/ui-feedback.json).
(() => {
  'use strict';

  const ASSISTANT_RUN_URL = '/surface/apps/assistant/run';
  const ASSISTANT_RUNS_URL = '/surface/app-runs.json?app=assistant&limit=5';
  const SCHEDULES_URL = '/surface/schedules';
  const SCHEDULES_JSON_URL = '/surface/schedules.json';
  const ALLOWANCES_JSON_URL = '/surface/allowances.json';
  const UI_FEEDBACK_JSON_URL = '/surface/ui-feedback.json?status=open';
  const EPISODE_LAUNCH_URL = '/surface/episode-launch';

  const MAX_HISTORY_TURNS = 10;
  const MAX_PERSISTED_TURNS = 30;
  const MAX_PROMPT_LEN = 4000;
  const ENGINE_STORAGE_KEY = 'world.assistant.engine';
  const MESSAGES_STORAGE_KEY = 'world.assistant.messages.v1';
  const ENGINE_OPTIONS = [
    { value: 'auto', label: 'AI (Auto — Codex → Claude)' },
    { value: 'codex', label: 'Codex (gpt-6.3-astra)' },
    { value: 'claude', label: 'Claude (read-only)' },
    { value: 'instant', label: 'Fast (No LLM, <20ms)' },
  ];
  const VALID_ENGINES = new Set(ENGINE_OPTIONS.map(o => o.value));

  const QUICK_PROMPTS = [
    { id: 'status', label: 'Status & warnings', prompt: 'Give me a live status summary and any warnings across World.' },
    { id: 'stale-paused', label: 'Stale allowances & paused schedules', prompt: 'Are there any stale standing allowances or paused schedules I should fix?' },
    { id: 'ui-notes', label: 'Open UI notes & errors', prompt: 'Show open UI feedback notes and recent UI errors.' },
    { id: 'app-runs', label: 'Recent Docparse & AgentQ runs', prompt: 'Summarize recent Docparse and AgentQ workbench runs and any failures.' },
  ];

  function buildAssistantPayload(prompt, engine, history) {
    const cleanPrompt = String(prompt || '').trim();
    if (!cleanPrompt) {
      return { error: 'Ask a question or click a quick-prompt chip.' };
    }
    if (cleanPrompt.length > MAX_PROMPT_LEN) {
      return { error: 'Prompt exceeds ' + MAX_PROMPT_LEN + ' characters.' };
    }
    const cleanEngine = String(engine || 'auto').trim().toLowerCase();
    if (cleanEngine !== 'auto' && cleanEngine !== 'instant' && cleanEngine !== 'codex' && cleanEngine !== 'claude') {
      return { error: 'Engine must be auto, instant, codex, or claude.' };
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
    return { payload };
  }

  function formatEngineLabel(engine) {
    const e = String(engine || 'instant').trim().toLowerCase();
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
      if (item.runId) turn.runId = String(item.runId);
      if (item.at) turn.at = String(item.at);
      return turn;
    };

    const readStoredMessages = () => {
      try {
        if (!win.localStorage || typeof win.localStorage.getItem !== 'function') return [];
        const raw = win.localStorage.getItem(MESSAGES_STORAGE_KEY);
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

    const writeStoredMessages = (turns) => {
      try {
        if (!win.localStorage || typeof win.localStorage.setItem !== 'function') return;
        const capped = (Array.isArray(turns) ? turns : []).slice(-MAX_PERSISTED_TURNS).map(t => ({
          role: t.role,
          text: String(t.content !== undefined ? t.content : (t.text || '')),
          content: String(t.content !== undefined ? t.content : (t.text || '')),
          engine: t.engine || '',
          actions: Array.isArray(t.actions) ? t.actions : [],
          fallbackNote: t.fallbackNote || '',
          runId: t.runId || '',
          at: t.at || '',
        }));
        win.localStorage.setItem(MESSAGES_STORAGE_KEY, JSON.stringify(capped));
      } catch (_) {}
    };

    const clearStoredMessages = () => {
      try {
        if (!win.localStorage) return;
        if (typeof win.localStorage.removeItem === 'function') {
          win.localStorage.removeItem(MESSAGES_STORAGE_KEY);
        } else if (typeof win.localStorage.setItem === 'function') {
          win.localStorage.setItem(MESSAGES_STORAGE_KEY, '[]');
        }
      } catch (_) {}
    };

    const initialTurns = readStoredMessages();
    const state = {
      engine: readStoredEngine(),
      dedicated: false,
      running: false,
      listening: false,
      error: '',
      healthLoaded: false,
      historyHydrated: initialTurns.length > 0,
      health: {
        active_episodes: 0,
        paused_schedules: 0,
        stale_allowances: 0,
        open_ui_notes: 0,
      },
      turns: initialTurns,
      get messages() { return this.turns; },
      set messages(v) { this.turns = Array.isArray(v) ? v : []; },
      queue: [],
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

    const panel = el('section', 'asw-panel');
    panel.id = 'assistant-workbench';
    panel.setAttribute('aria-label', 'AILANG World Assistant');

    // Header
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
    const backAppsBtn = el('button', 'asw-back-btn', '← All Apps');
    backAppsBtn.type = 'button';
    backAppsBtn.id = 'asw-back-apps';
    backAppsBtn.hidden = true;

    const fullscreenBtn = el('button', 'asw-fullscreen-btn', 'Open full-screen chat ↗');
    fullscreenBtn.type = 'button';
    fullscreenBtn.id = 'asw-open-fullscreen';

    const newChatBtn = el('button', 'asw-new-chat-btn', 'New chat');
    newChatBtn.type = 'button';
    newChatBtn.id = 'asw-new-chat';

    const refreshBtn = el('button', 'asw-refresh-btn', 'Refresh state');
    refreshBtn.type = 'button';
    refreshBtn.id = 'asw-refresh-health';
    headerActions.append(backAppsBtn, fullscreenBtn, newChatBtn, refreshBtn);
    header.append(titleWrap, headerActions);
    panel.append(header);

    // Live Health Strip
    const healthStrip = el('div', 'asw-health-strip');
    healthStrip.setAttribute('role', 'region');
    healthStrip.setAttribute('aria-label', 'World live health');
    panel.append(healthStrip);

    // Quick-Prompt Chips
    const chipsRow = el('div', 'asw-chips');
    chipsRow.setAttribute('role', 'group');
    chipsRow.setAttribute('aria-label', 'Quick prompts');
    for (const chip of QUICK_PROMPTS) {
      const btn = el('button', 'asw-chip', chip.label);
      btn.type = 'button';
      btn.id = 'asw-chip-' + chip.id;
      btn.addEventListener('click', () => {
        sendPrompt(chip.prompt);
      });
      chipsRow.append(btn);
    }
    panel.append(chipsRow);

    // Chat Thread
    const thread = el('div', 'asw-thread');
    thread.setAttribute('aria-live', 'polite');
    panel.append(thread);

    // Error Banner
    const errorBox = el('div', 'asw-error');
    errorBox.hidden = true;
    panel.append(errorBox);

    // Queued Follow-ups Bar (shown right above composer while state.queue.length > 0)
    const queueBar = el('div', 'asw-queue-bar');
    queueBar.id = 'asw-queue-bar';
    queueBar.hidden = true;
    queueBar.setAttribute('aria-live', 'polite');
    panel.append(queueBar);

    // Composer Bar
    const composer = el('div', 'asw-composer');
    const input = el('textarea', 'asw-input');
    input.id = 'asw-prompt-input';
    input.rows = 2;
    input.placeholder = 'Ask World anything (e.g. "any stale allowances or paused schedules?", "launch world-ui-polish episode", "parse a pdf")…';
    input.setAttribute('aria-label', 'Ask AILANG World Assistant');

    const composerBar = el('div', 'asw-composer-bar');
    const leftTools = el('div', 'asw-composer-tools');

    // Engine / model picker (auto | codex | claude | instant), persisted in localStorage.
    const engineSelect = el('select', 'asw-engine-select');
    engineSelect.id = 'asw-engine-select';
    engineSelect.setAttribute('aria-label', 'Assistant engine');
    engineSelect.title = 'Choose which engine answers your question';
    for (const opt of ENGINE_OPTIONS) {
      const optionEl = el('option', '', opt.label);
      optionEl.value = opt.value;
      engineSelect.append(optionEl);
    }
    engineSelect.value = state.engine;
    engineSelect.addEventListener('change', () => {
      const next = String(engineSelect.value || 'auto').trim().toLowerCase();
      state.engine = VALID_ENGINES.has(next) ? next : 'auto';
      engineSelect.value = state.engine;
      writeStoredEngine(state.engine);
    });
    leftTools.append(engineSelect);

    // Voice Mic button (gracefully hidden if SpeechRecognition unsupported)
    const SpeechRec = win.SpeechRecognition || win.webkitSpeechRecognition || null;
    const micBtn = el('button', 'asw-mic-btn', 'Mic');
    micBtn.type = 'button';
    micBtn.id = 'asw-mic-btn';
    micBtn.setAttribute('aria-label', 'Voice input');
    micBtn.hidden = !SpeechRec;
    let activeRecognition = null;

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
          state.listening = true;
          micBtn.textContent = 'Listening…';
          micBtn.setAttribute('aria-pressed', 'true');
          rec.onresult = (ev) => {
            const transcript = ev && ev.results && ev.results[0] && ev.results[0][0] ? ev.results[0][0].transcript : '';
            if (transcript) {
              input.value = input.value ? (input.value.trimEnd() + ' ' + transcript) : transcript;
              input.focus();
            }
          };
          rec.onerror = () => {
            state.listening = false;
            micBtn.textContent = 'Mic';
            micBtn.setAttribute('aria-pressed', 'false');
            activeRecognition = null;
          };
          rec.onend = () => {
            state.listening = false;
            micBtn.textContent = 'Mic';
            micBtn.setAttribute('aria-pressed', 'false');
            activeRecognition = null;
          };
          rec.start();
        } catch (_) {
          state.listening = false;
          micBtn.textContent = 'Mic';
          micBtn.setAttribute('aria-pressed', 'false');
        }
      });
    }
    leftTools.append(micBtn);

    const sendBtn = el('button', 'asw-send-btn', 'Ask');
    sendBtn.type = 'button';
    sendBtn.id = 'asw-send-btn';

    composerBar.append(leftTools, sendBtn);
    composer.append(input, composerBar);
    panel.append(composer);

    const renderError = () => {
      if (state.error) {
        errorBox.textContent = state.error;
        errorBox.hidden = false;
      } else {
        errorBox.textContent = '';
        errorBox.hidden = true;
      }
    };

    const renderQueue = () => {
      queueBar.textContent = '';
      if (!state.queue.length) {
        queueBar.hidden = true;
        return;
      }
      queueBar.hidden = false;
      queueBar.append(el('span', 'asw-queue-label', 'Queued (' + state.queue.length + ')'));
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
      queueBar.append(list);
    };

    const syncSendButton = () => {
      sendBtn.disabled = false;
      sendBtn.textContent = '';
      if (state.running) {
        sendBtn.className = 'asw-send-btn is-busy';
        sendBtn.append(el('span', 'asw-spinner'), doc.createTextNode('Queue'));
      } else {
        sendBtn.className = 'asw-send-btn';
        sendBtn.textContent = 'Ask';
      }
    };

    const renderHealthStrip = () => {
      healthStrip.textContent = '';
      const h = state.health || {};
      const pills = [
        {
          label: 'Active episodes',
          count: Number(h.active_episodes || 0),
          tone: Number(h.active_episodes || 0) > 0 ? 'ok' : 'neutral',
          prompt: 'What episodes are currently running?',
        },
        {
          label: 'Paused schedules',
          count: Number(h.paused_schedules || 0),
          tone: Number(h.paused_schedules || 0) > 0 ? 'warn' : 'neutral',
          prompt: 'Which schedules are paused and why? Give me resume actions.',
        },
        {
          label: 'Stale allowances',
          count: Number(h.stale_allowances || 0),
          tone: Number(h.stale_allowances || 0) > 0 ? 'warn' : 'neutral',
          prompt: 'Which standing allowances are stale and need Passkey renewal?',
        },
        {
          label: 'Open UI notes',
          count: Number(h.open_ui_notes || 0),
          tone: Number(h.open_ui_notes || 0) > 0 ? 'info' : 'neutral',
          prompt: 'Summarize the open UI feedback notes.',
        },
      ];

      for (const p of pills) {
        const btn = el('button', 'asw-health-pill is-' + p.tone);
        btn.type = 'button';
        btn.append(
          el('span', 'asw-health-count', String(p.count)),
          el('span', 'asw-health-label', p.label)
        );
        btn.addEventListener('click', () => {
          sendPrompt(p.prompt);
        });
        healthStrip.append(btn);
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

    const executeEpisodeLaunch = async (action, cardBtn, statusEl, extraHost) => {
      cardBtn.disabled = true;
      statusEl.textContent = 'Launching…';
      statusEl.className = 'asw-action-status';
      extraHost.textContent = '';
      try {
        const res = await win.fetch(EPISODE_LAUNCH_URL, {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ preset: action.preset, task: action.task || action.label }),
        });
        const data = await res.json().catch(() => ({}));
        if (res.ok) {
          const label = data.episode || data.preset || action.preset;
          statusEl.textContent = 'Launched ' + label + ' ✓';
          statusEl.className = 'asw-action-status is-ok';
          const headsLink = el('a', 'asw-inline-link', 'Open #heads');
          headsLink.href = '#heads';
          extraHost.append(headsLink);
          loadHealth();
          return;
        }
        const approvalUrl = safeActionHref(data && data.approval_url);
        const errClass = data && data.error && data.error.class ? String(data.error.class) : '';
        const errMsg = (data && data.error && data.error.message) || data.reason || ('HTTP ' + res.status);
        statusEl.textContent = errMsg;
        statusEl.className = 'asw-action-status is-err';
        const isAllowanceErr = res.status === 403
          || errClass === 'AllowanceRequired'
          || errClass === 'AllowanceDrift'
          || errClass === 'AllowanceExhausted'
          || /\/surface\/repos|standing allowance/i.test(errMsg);
        if (approvalUrl) {
          const approveBtn = el('a', 'asw-passkey-link', 'Approve with Passkey');
          approveBtn.href = approvalUrl;
          extraHost.append(approveBtn);
        } else if (isAllowanceErr) {
          const presetName = String((action && action.preset) || '').trim();
          const label = presetName
            ? 'Grant "' + presetName + '" allowance on /surface/repos →'
            : 'Grant allowance on /surface/repos →';
          const reposBtn = el('a', 'asw-action-link', label);
          reposBtn.href = presetName
            ? '/surface/repos?preset=' + encodeURIComponent(presetName)
            : '/surface/repos';
          extraHost.append(reposBtn);
        }
        cardBtn.disabled = false;
      } catch (err) {
        statusEl.textContent = 'Failed: ' + (err && err.message ? err.message : 'network error');
        statusEl.className = 'asw-action-status is-err';
        cardBtn.disabled = false;
      }
    };

    const renderActionCard = (action) => {
      const card = el('div', 'asw-action-card');
      const info = el('div', 'asw-action-info');
      info.append(el('div', 'asw-action-title', action.label || 'Action'));
      if (action.description) {
        info.append(el('div', 'asw-action-desc', action.description));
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
        const btn = el('button', 'asw-action-btn', 'Launch');
        btn.type = 'button';
        btn.addEventListener('click', () => executeEpisodeLaunch(action, btn, statusEl, extraHost));
        controls.append(btn, statusEl, extraHost);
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

      card.append(info, controls);
      return card;
    };

    const renderThread = () => {
      thread.textContent = '';
      if (state.turns.length === 0) {
        const empty = el('div', 'asw-empty');
        empty.append(
          el('p', 'asw-empty-title', 'Ask about live World state or pick a quick prompt above.'),
          el('p', 'asw-empty-sub', 'Answers are grounded in live daemon state and paired with safe one-click Action Cards.')
        );
        thread.append(empty);
        return;
      }

      for (const turn of state.turns) {
        const msg = el('article', 'asw-turn is-' + turn.role);
        const meta = el('div', 'asw-turn-meta');
        meta.append(el('span', 'asw-turn-role', turn.role === 'user' ? 'You' : 'World Assistant'));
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

        if (turn.fallbackNote) {
          msg.append(el('div', 'asw-fallback-note', turn.fallbackNote));
        }

        if (Array.isArray(turn.actions) && turn.actions.length > 0) {
          const actionsWrap = el('div', 'asw-actions');
          for (const action of turn.actions) {
            actionsWrap.append(renderActionCard(action));
          }
          msg.append(actionsWrap);
        }

        thread.append(msg);
      }
    };

    const loadHealth = async () => {
      state.healthLoaded = true;
      try {
        const [schedRes, alwRes, fbRes] = await Promise.all([
          win.fetch(SCHEDULES_JSON_URL, { credentials: 'omit', cache: 'no-store' }),
          win.fetch(ALLOWANCES_JSON_URL, { credentials: 'omit', cache: 'no-store' }),
          win.fetch(UI_FEEDBACK_JSON_URL, { credentials: 'omit', cache: 'no-store' }),
        ]);
        const schedDoc = schedRes && schedRes.ok ? await schedRes.json().catch(() => null) : null;
        const alwDoc = alwRes && alwRes.ok ? await alwRes.json().catch(() => null) : null;
        const fbDoc = fbRes && fbRes.ok ? await fbRes.json().catch(() => null) : null;
        state.health = summarizeHealthFromEndpoints(schedDoc, alwDoc, fbDoc);
        renderHealthStrip();
      } catch (_) {
        // Keep last known health strip on transient read errors.
      }
    };

    const hydrateHistoryFromRuns = async () => {
      if (state.historyHydrated || state.turns.length > 0) return;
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
        if (hydrated.length > 0) {
          state.turns = hydrated.slice(-MAX_PERSISTED_TURNS);
          writeStoredMessages(state.turns);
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
      clearStoredMessages();
      renderError();
      renderQueue();
      renderThread();
    };

    const sendPrompt = async (promptText) => {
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

      const historyPayload = state.turns.map(t => ({ role: t.role, content: t.content }));
      const built = buildAssistantPayload(cleanPrompt, state.engine, historyPayload);
      if (built.error) {
        state.error = built.error;
        renderError();
        return;
      }

      state.error = '';
      renderError();
      state.running = true;
      syncSendButton();

      state.turns.push({
        role: 'user',
        content: built.payload.prompt,
        text: built.payload.prompt,
        at: new Date().toISOString(),
      });
      if (state.turns.length > MAX_PERSISTED_TURNS) {
        state.turns = state.turns.slice(-MAX_PERSISTED_TURNS);
      }
      state.historyHydrated = true;
      writeStoredMessages(state.turns);
      renderThread();

      try {
        const res = await win.fetch(ASSISTANT_RUN_URL, {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(built.payload),
        });
        const data = await res.json().catch(() => ({}));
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
          runId: (data.run && data.run.id) || '',
          at: (data.run && data.run.created_at) || new Date().toISOString(),
        });
        if (state.turns.length > MAX_PERSISTED_TURNS) {
          state.turns = state.turns.slice(-MAX_PERSISTED_TURNS);
        }
        writeStoredMessages(state.turns);
        renderThread();
      } catch (err) {
        state.error = 'Assistant request failed: ' + (err && err.message ? err.message : 'network error');
        renderError();
      } finally {
        state.running = false;
        syncSendButton();
        if (state.queue.length > 0) {
          const nextPrompt = state.queue.shift();
          renderQueue();
          void sendPrompt(nextPrompt);
        }
      }
    };

    const handleSubmit = () => {
      const text = input.value;
      if (!String(text || '').trim()) return;
      input.value = '';
      sendPrompt(text);
    };

    sendBtn.addEventListener('click', handleSubmit);
    newChatBtn.addEventListener('click', clearChat);
    refreshBtn.addEventListener('click', () => loadHealth());
    input.addEventListener('keydown', (ev) => {
      if (ev.key === 'Enter' && !ev.shiftKey) {
        ev.preventDefault();
        handleSubmit();
      }
    });

    syncSendButton();
    renderHealthStrip();
    renderThread();

    const syncDedicatedButtons = () => {
      const space = doc.getElementById('apps-space');
      const isDedicated = Boolean(
        space && space.classList && typeof space.classList.contains === 'function'
          ? space.classList.contains('is-assistant-dedicated')
          : state.dedicated
      );
      state.dedicated = isDedicated;
      backAppsBtn.hidden = !isDedicated;
      fullscreenBtn.hidden = isDedicated;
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
      syncDedicatedButtons();
    };

    backAppsBtn.addEventListener('click', () => {
      setDedicatedMode(false);
      if (win.location) win.location.hash = '#apps';
    });

    fullscreenBtn.addEventListener('click', () => {
      setDedicatedMode(true);
      if (win.location) win.location.hash = '#assistant';
    });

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
      } else {
        setDedicatedMode(false);
      }
    };

    mountIntoAppsSpace();
    if (typeof win.MutationObserver === 'function') {
      const space = doc.getElementById('apps-space');
      if (space) {
        const obs = new win.MutationObserver(() => {
          mountIntoAppsSpace();
          syncDedicatedButtons();
        });
        obs.observe(space, { childList: true, attributes: true, attributeFilter: ['hidden', 'class'] });
      }
    }
    if (typeof win.addEventListener === 'function') {
      win.addEventListener('hashchange', handleHash);
    }
    handleHash();

    return {
      panel,
      state,
      mountIntoAppsSpace,
      setDedicatedMode,
      loadHealth,
      hydrateHistoryFromRuns,
      clearChat,
      sendPrompt,
      renderMarkdownDOM,
    };
  }

  globalThis.WorldAssistantWorkbench = {
    QUICK_PROMPTS,
    ENGINE_OPTIONS,
    buildAssistantPayload,
    formatEngineLabel,
    safeActionHref,
    safeHashTarget,
    parseInlineMarkdown,
    parseMarkdownBlocks,
    summarizeHealthFromEndpoints,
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
