// Interactive Document Studio — clean, full-screen-ready multi-format reader & editor
// powered by AILANG Parse (docparse) underneath via world/app-run/v1 app chaining.
// 100% DOM-only construction (createElement / textContent only), credentials: 'omit'.
(() => {
  'use strict';

  const FILES_OPEN_URL = '/surface/apps/files/open';
  const FILES_RUN_URL = '/surface/apps/files/run';
  const APP_RUNS_LIST_URL = '/surface/app-runs.json?limit=25';
  const REPO_FILES_URL = '/surface/repo-files.json';

  const EXPORT_FORMATS = Object.freeze([
    { ext: '.md', label: '.md — Markdown' },
    { ext: '.docx', label: '.docx — Word (AILANG Parse)' },
    { ext: '.pptx', label: '.pptx — PowerPoint (AILANG Parse)' },
    { ext: '.xlsx', label: '.xlsx — Excel (AILANG Parse)' },
    { ext: '.html', label: '.html — HTML (AILANG Parse)' },
    { ext: '.odt', label: '.odt — OpenDocument Text' },
    { ext: '.odp', label: '.odp — OpenDocument Slides' },
    { ext: '.ods', label: '.ods — OpenDocument Sheet' },
    { ext: '.qmd', label: '.qmd — Quarto Markdown' },
    { ext: '.txt', label: '.txt — Plain Text' },
    { ext: '.json', label: '.json — JSON' },
  ]);

  const STARTER_DOC = `# Untitled Document

Welcome to **Document Studio** — a calm, multi-format workspace inside AILANG World.

- **Open any format** from disk, a followed repo, or a previous app run: Markdown, code, Word (\`.docx\`), PDF, PowerPoint, Excel, OpenDocument, EPUB, HTML, or CAD/BIM specs.
- **Automatic AILANG Parse chaining:** rich formats parse deterministically underneath into clean editable Markdown + structured blocks, recorded in \`world/app-run/v1\`.
- **Export anywhere:** save an immutable revision or export directly to \`.docx\`, \`.pptx\`, \`.xlsx\`, \`.html\`, \`.odt\`, or \`.qmd\` with full SHA-256 provenance that AI agents can reuse via \`app-run:\` references.
`;

  function formatWordStats(text) {
    const raw = String(text || '');
    const trimmed = raw.trim();
    const words = trimmed ? trimmed.split(/\s+/).length : 0;
    const lines = raw ? raw.split('\n').length : 0;
    const mins = words > 0 ? Math.max(1, Math.round(words / 220)) : 0;
    return { words, chars: raw.length, lines, readMins: mins };
  }

  function extractHeadings(markdown) {
    const out = [];
    const lines = String(markdown || '').split('\n');
    let inFence = false;
    for (let i = 0; i < lines.length; i++) {
      const line = lines[i];
      if (/^\s*```/.test(line)) {
        inFence = !inFence;
        continue;
      }
      if (inFence) continue;
      const m = line.match(/^(#{1,3})\s+(.+?)\s*#*$/);
      if (m) {
        out.push({ level: m[1].length, text: m[2].trim(), line: i + 1 });
      }
    }
    return out;
  }

  function defaultExportForFilename(filename) {
    const clean = String(filename || '').trim().toLowerCase();
    const dot = clean.lastIndexOf('.');
    const ext = dot >= 0 ? clean.slice(dot) : '';
    switch (ext) {
      case '.docx':
      case '.pptx':
      case '.xlsx':
      case '.odt':
      case '.odp':
      case '.ods':
      case '.html':
      case '.qmd':
        return ext;
      default:
        return '.md';
    }
  }

  function formatAppRunRefJS(app, runId, fileName) {
    const a = String(app || '').trim();
    const r = String(runId || '').trim();
    const f = String(fileName || '').trim();
    if (!a || !r || !f) return '';
    return `app-run:${a}/${r}/${f}`;
  }

  function buildChainTrailLabel(trail) {
    const list = Array.isArray(trail) ? trail.filter(Boolean) : [];
    if (list.length === 0) return 'files';
    return list.join(' → ');
  }

  function safeExternalHref(raw) {
    const u = String(raw || '').trim();
    if (/^https?:\/\//i.test(u)) return u;
    return '';
  }

  function safeBlobHref(raw) {
    const u = String(raw || '').trim();
    if (!u || !u.startsWith('/surface/app-runs/blob')) return '';
    if (u.includes('download=1')) return u;
    return u + (u.includes('?') ? '&download=1' : '?download=1');
  }

  function shortSha(hex) {
    const clean = String(hex || '').replace(/^sha256:/, '').trim();
    return clean ? clean.slice(0, 8) : '';
  }

  // Deduplicate Recent runs so internal chained docparse sub-runs owned by a
  // files run (or redundant parse sidecars) don't flood the sidebar.
  function filterRecentRunsForSidebar(runs) {
    const list = Array.isArray(runs) ? runs.filter(r => r && (r.app === 'files' || r.app === 'docparse')) : [];
    const ownedDocparseIds = new Set();
    for (const r of list) {
      if (r.app === 'files' && r.chained_run_id) {
        ownedDocparseIds.add(r.chained_run_id);
      }
    }
    return list.filter(r => {
      if (r.app === 'docparse' && ownedDocparseIds.has(r.id)) return false;
      // Hide internal parse runs created just by re-opening an existing app-run artifact.
      if (r.app === 'docparse' && r.action === 'parse' && r.parent_run_ref) return false;
      return Array.isArray(r.outputs) && r.outputs.length > 0;
    });
  }

  // Pick the best artifact to display/download vs. the best artifact to edit in Studio.
  function pickRunArtifacts(run) {
    const outs = Array.isArray(run && run.outputs) ? run.outputs : [];
    if (!outs.length) return { primary: null, editable: null };
    const nonJson = outs.find(o => o && o.name && !o.name.toLowerCase().endsWith('.json'));
    const primary = nonJson || outs[0];
    const mdOut = outs.find(o => o && o.name && /\.(md|txt|qmd)$/i.test(o.name));
    const editable = (run.app === 'files' && mdOut) ? mdOut : (mdOut || primary);
    return { primary, editable };
  }

  function formatRunTime(iso) {
    const s = String(iso || '').trim();
    const m = s.match(/^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})/);
    return m ? `${m[1]} ${m[2]}Z` : s;
  }

  // Parse inline Markdown tokens (**bold**, *italic*, `code`, ~~strike~~, [text](url))
  // into structured token objects so DOM rendering never touches innerHTML.
  function parseInlineTokens(line) {
    const text = String(line || '');
    const tokens = [];
    const re = /`([^`]+)`|\*\*([^*]+)\*\*|~~([^~]+)~~|\*([^*]+)\*|\[([^\]]+)\]\(([^)\s]+)\)/g;
    let last = 0;
    let m;
    while ((m = re.exec(text)) !== null) {
      if (m.index > last) {
        tokens.push({ type: 'text', value: text.slice(last, m.index) });
      }
      if (m[1] !== undefined) {
        tokens.push({ type: 'code', value: m[1] });
      } else if (m[2] !== undefined) {
        tokens.push({ type: 'strong', value: m[2] });
      } else if (m[3] !== undefined) {
        tokens.push({ type: 'del', value: m[3] });
      } else if (m[4] !== undefined) {
        tokens.push({ type: 'em', value: m[4] });
      } else if (m[5] !== undefined && m[6] !== undefined) {
        tokens.push({ type: 'link', label: m[5], href: safeExternalHref(m[6]) });
      }
      last = re.lastIndex;
    }
    if (last < text.length) {
      tokens.push({ type: 'text', value: text.slice(last) });
    }
    return tokens;
  }

  function appendInlineDOM(parent, text, doc) {
    const tokens = parseInlineTokens(text);
    for (const tok of tokens) {
      if (tok.type === 'text') {
        parent.appendChild(doc.createTextNode(tok.value));
      } else if (tok.type === 'code') {
        const el = doc.createElement('code');
        el.textContent = tok.value;
        parent.appendChild(el);
      } else if (tok.type === 'strong') {
        const el = doc.createElement('strong');
        el.textContent = tok.value;
        parent.appendChild(el);
      } else if (tok.type === 'em') {
        const el = doc.createElement('em');
        el.textContent = tok.value;
        parent.appendChild(el);
      } else if (tok.type === 'del') {
        const el = doc.createElement('del');
        el.textContent = tok.value;
        parent.appendChild(el);
      } else if (tok.type === 'link') {
        if (tok.href) {
          const a = doc.createElement('a');
          a.setAttribute('href', tok.href);
          a.setAttribute('target', '_blank');
          a.setAttribute('rel', 'noopener noreferrer');
          a.textContent = tok.label;
          parent.appendChild(a);
        } else {
          parent.appendChild(doc.createTextNode(tok.label));
        }
      }
    }
  }

  function splitTableRow(line) {
    let s = line.trim();
    if (s.startsWith('|')) s = s.slice(1);
    if (s.endsWith('|')) s = s.slice(0, -1);
    return s.split('|').map(c => c.trim());
  }

  function isTableDivider(line) {
    return /^\s*\|?\s*:?-{3,}:?\s*(\|\s*:?-{3,}:?\s*)+\|?\s*$/.test(line);
  }

  // Safe DOM-only Markdown renderer (zero innerHTML).
  function renderMarkdownToDOM(container, markdown, doc) {
    if (!container || !doc) return;
    const frag = doc.createElement('div');
    frag.className = 'fsw-prose';

    const lines = String(markdown || '').replace(/\r\n/g, '\n').split('\n');
    let i = 0;

    while (i < lines.length) {
      const line = lines[i];

      // Blank line
      if (!line.trim()) {
        i++;
        continue;
      }

      // Fenced code block
      const fenceMatch = line.match(/^\s*```([A-Za-z0-9_-]*)/);
      if (fenceMatch) {
        const codeLines = [];
        i++;
        while (i < lines.length && !/^\s*```\s*$/.test(lines[i])) {
          codeLines.push(lines[i]);
          i++;
        }
        if (i < lines.length) i++;
        const pre = doc.createElement('pre');
        const code = doc.createElement('code');
        code.textContent = codeLines.join('\n');
        pre.appendChild(code);
        frag.appendChild(pre);
        continue;
      }

      // Heading
      const hMatch = line.match(/^(#{1,6})\s+(.+?)\s*#*$/);
      if (hMatch) {
        const lvl = hMatch[1].length;
        const h = doc.createElement('h' + lvl);
        h.setAttribute('data-heading-line', String(i + 1));
        appendInlineDOM(h, hMatch[2].trim(), doc);
        frag.appendChild(h);
        i++;
        continue;
      }

      // Horizontal rule
      if (/^\s*([-*_])\s*\1\s*\1[\s\1]*$/.test(line)) {
        frag.appendChild(doc.createElement('hr'));
        i++;
        continue;
      }

      // GFM Table
      if (line.includes('|') && i + 1 < lines.length && isTableDivider(lines[i + 1])) {
        const headers = splitTableRow(line);
        i += 2;
        const rows = [];
        while (i < lines.length && lines[i].includes('|') && lines[i].trim() !== '') {
          rows.push(splitTableRow(lines[i]));
          i++;
        }
        const table = doc.createElement('table');
        const thead = doc.createElement('thead');
        const trH = doc.createElement('tr');
        for (const hText of headers) {
          const th = doc.createElement('th');
          appendInlineDOM(th, hText, doc);
          trH.appendChild(th);
        }
        thead.appendChild(trH);
        table.appendChild(thead);
        const tbody = doc.createElement('tbody');
        for (const row of rows) {
          const tr = doc.createElement('tr');
          for (let c = 0; c < headers.length; c++) {
            const td = doc.createElement('td');
            appendInlineDOM(td, row[c] || '', doc);
            tr.appendChild(td);
          }
          tbody.appendChild(tr);
        }
        table.appendChild(tbody);
        frag.appendChild(table);
        continue;
      }

      // Blockquote
      if (/^\s*>\s?/.test(line)) {
        const bq = doc.createElement('blockquote');
        const qLines = [];
        while (i < lines.length && /^\s*>\s?/.test(lines[i])) {
          qLines.push(lines[i].replace(/^\s*>\s?/, ''));
          i++;
        }
        const p = doc.createElement('p');
        appendInlineDOM(p, qLines.join(' '), doc);
        bq.appendChild(p);
        frag.appendChild(bq);
        continue;
      }

      // Unordered list
      if (/^\s*[-*+]\s+/.test(line)) {
        const ul = doc.createElement('ul');
        while (i < lines.length && /^\s*[-*+]\s+/.test(lines[i])) {
          const li = doc.createElement('li');
          appendInlineDOM(li, lines[i].replace(/^\s*[-*+]\s+/, ''), doc);
          ul.appendChild(li);
          i++;
        }
        frag.appendChild(ul);
        continue;
      }

      // Ordered list
      if (/^\s*\d+\.\s+/.test(line)) {
        const ol = doc.createElement('ol');
        while (i < lines.length && /^\s*\d+\.\s+/.test(lines[i])) {
          const li = doc.createElement('li');
          appendInlineDOM(li, lines[i].replace(/^\s*\d+\.\s+/, ''), doc);
          ol.appendChild(li);
          i++;
        }
        frag.appendChild(ol);
        continue;
      }

      // Paragraph
      const pLines = [];
      while (
        i < lines.length &&
        lines[i].trim() !== '' &&
        !/^(#{1,6})\s+/.test(lines[i]) &&
        !/^\s*```/.test(lines[i]) &&
        !/^\s*>\s?/.test(lines[i]) &&
        !/^\s*[-*+]\s+/.test(lines[i]) &&
        !/^\s*\d+\.\s+/.test(lines[i])
      ) {
        pLines.push(lines[i]);
        i++;
      }
      const p = doc.createElement('p');
      appendInlineDOM(p, pLines.join(' '), doc);
      frag.appendChild(p);
    }

    container.replaceChildren(frag);
  }

  function initFilesWorkbench(doc, win) {
    if (!doc || !win) return null;

    const state = {
      filename: 'untitled.md',
      content: STARTER_DOC,
      blocksJSON: '',
      formatMode: 0,
      formatLabel: 'Direct text',
      sourceKind: 'new',
      sourceRepo: '',
      sourcePath: '',
      parentRunRef: '',
      lastSavedRef: '',
      lastDownloadUrl: '',
      lastDownloadName: '',
      lastSHA: '',
      chainTrail: ['files'],
      exportExt: '.md',
      referenceDoc: null,
      viewMode: 'split',
      sidebarOpen: true,
      sidebarTab: 'recent',
      dirty: false,
      busy: false,
      busyLabel: '',
      bannerKind: '',
      bannerText: '',
      bannerDownloadUrl: '',
      bannerDownloadName: '',
      recentRuns: [],
      historyLoaded: false,
      repos: [],
      selectedRepo: '',
      repoQuery: '',
      repoFiles: [],
      reposLoaded: false,
    };

    const el = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    const shell = el('section', 'fsw-shell');
    shell.id = 'files-workbench';
    shell.setAttribute('aria-label', 'Document Studio');

    // Hidden file pickers
    const openFileInput = el('input');
    openFileInput.type = 'file';
    openFileInput.hidden = true;
    openFileInput.id = 'fsw-open-file-input';

    const refFileInput = el('input');
    refFileInput.type = 'file';
    refFileInput.hidden = true;
    refFileInput.accept = '.docx,.pptx,.odt';
    refFileInput.id = 'fsw-ref-file-input';

    // ── Toolbar ──
    const toolbar = el('header', 'fsw-toolbar');

    const tbLeft = el('div', 'fsw-toolbar-left');
    const sidebarBtn = el('button', 'fsw-icon-btn', '☰ Library');
    sidebarBtn.type = 'button';
    sidebarBtn.id = 'fsw-sidebar-toggle';
    sidebarBtn.setAttribute('aria-pressed', 'true');

    const filenameWrap = el('div', 'fsw-filename-wrap');
    const dirtyDot = el('span', 'fsw-dirty-dot');
    dirtyDot.hidden = true;
    dirtyDot.setAttribute('aria-label', 'Unsaved edits');
    const filenameInput = el('input', 'fsw-filename-input');
    filenameInput.type = 'text';
    filenameInput.id = 'fsw-filename-input';
    filenameInput.setAttribute('aria-label', 'Document filename');
    filenameInput.value = state.filename;
    filenameWrap.appendChild(dirtyDot);
    filenameWrap.appendChild(filenameInput);

    const pipelinePill = el('span', 'fsw-pipeline-pill', state.formatLabel);
    pipelinePill.id = 'fsw-pipeline-pill';

    tbLeft.appendChild(sidebarBtn);
    tbLeft.appendChild(filenameWrap);
    tbLeft.appendChild(pipelinePill);

    const tbCenter = el('div', 'fsw-toolbar-center');
    const seg = el('div', 'fsw-seg');
    seg.setAttribute('role', 'group');
    seg.setAttribute('aria-label', 'Studio view mode');
    const modeButtons = {};
    for (const [mKey, mLabel] of [['write', 'Write'], ['split', 'Split'], ['read', 'Read'], ['blocks', 'Blocks']]) {
      const btn = el('button', 'fsw-seg-btn', mLabel);
      btn.type = 'button';
      btn.setAttribute('data-fsw-mode', mKey);
      btn.setAttribute('aria-pressed', String(state.viewMode === mKey));
      if (mKey === 'blocks') btn.hidden = true;
      btn.addEventListener('click', () => {
        state.viewMode = mKey;
        syncViewMode();
      });
      modeButtons[mKey] = btn;
      seg.appendChild(btn);
    }
    tbCenter.appendChild(seg);

    const tbRight = el('div', 'fsw-toolbar-right');
    const saveBtn = el('button', 'fsw-icon-btn', 'Save');
    saveBtn.type = 'button';
    saveBtn.id = 'fsw-save-btn';
    saveBtn.title = 'Save immutable revision to world/app-run/v1 (Cmd/Ctrl+S)';

    const exportSelect = el('select', 'fsw-export-select');
    exportSelect.id = 'fsw-export-select';
    exportSelect.setAttribute('aria-label', 'Export format');
    for (const fmt of EXPORT_FORMATS) {
      const opt = el('option', '', fmt.label);
      opt.value = fmt.ext;
      exportSelect.appendChild(opt);
    }
    exportSelect.value = state.exportExt;

    const exportBtn = el('button', 'fsw-primary-btn', 'Export →');
    exportBtn.type = 'button';
    exportBtn.id = 'fsw-export-btn';

    tbRight.appendChild(saveBtn);
    tbRight.appendChild(exportSelect);
    tbRight.appendChild(exportBtn);

    toolbar.appendChild(tbLeft);
    toolbar.appendChild(tbCenter);
    toolbar.appendChild(tbRight);

    // ── Banner ──
    const banner = el('div', 'fsw-banner');
    banner.id = 'fsw-banner';
    banner.hidden = true;
    const bannerMsg = el('span', 'fsw-banner-msg');
    const bannerActions = el('div', 'fsw-banner-actions');
    const bannerClose = el('button', 'fsw-banner-close', '×');
    bannerClose.type = 'button';
    bannerClose.setAttribute('aria-label', 'Dismiss notice');
    bannerClose.addEventListener('click', () => {
      state.bannerKind = '';
      state.bannerText = '';
      state.bannerDownloadUrl = '';
      state.bannerDownloadName = '';
      renderBanner();
    });
    banner.appendChild(bannerMsg);
    banner.appendChild(bannerActions);
    banner.appendChild(bannerClose);

    // ── Body: Sidebar + Main Canvas ──
    const body = el('div', 'fsw-body');

    const sidebar = el('aside', 'fsw-sidebar');
    sidebar.id = 'fsw-sidebar';
    sidebar.setAttribute('aria-label', 'Document library');

    const sideActions = el('div', 'fsw-sidebar-actions');
    const newDocBtn = el('button', 'fsw-icon-btn', '+ New');
    newDocBtn.type = 'button';
    newDocBtn.id = 'fsw-new-btn';
    const openDiskBtn = el('button', 'fsw-icon-btn', 'Open File…');
    openDiskBtn.type = 'button';
    openDiskBtn.id = 'fsw-open-disk-btn';
    sideActions.appendChild(newDocBtn);
    sideActions.appendChild(openDiskBtn);

    const sideTabs = el('div', 'fsw-side-tabs');
    sideTabs.setAttribute('role', 'tablist');
    const sideTabBtns = {};
    for (const [tKey, tLabel] of [['recent', 'Recent'], ['repos', 'Repos'], ['outline', 'Outline']]) {
      const tBtn = el('button', 'fsw-side-tab', tLabel);
      tBtn.type = 'button';
      tBtn.setAttribute('role', 'tab');
      tBtn.setAttribute('aria-selected', String(state.sidebarTab === tKey));
      tBtn.addEventListener('click', () => {
        state.sidebarTab = tKey;
        for (const [k, b] of Object.entries(sideTabBtns)) {
          b.setAttribute('aria-selected', String(k === tKey));
        }
        if (tKey === 'repos' && !state.reposLoaded) loadRepoFiles();
        if (tKey === 'recent' && !state.historyLoaded) loadHistory();
        renderSidebarContent();
      });
      sideTabBtns[tKey] = tBtn;
      sideTabs.appendChild(tBtn);
    }

    const sideContent = el('div', 'fsw-side-content');
    sideContent.id = 'fsw-side-content';

    sidebar.appendChild(sideActions);
    sidebar.appendChild(sideTabs);
    sidebar.appendChild(sideContent);

    // Main canvas
    const main = el('div', 'fsw-main');

    const formatBar = el('div', 'fsw-format-bar');
    const fmtHelpers = [
      ['H1', '# ', ''],
      ['H2', '## ', ''],
      ['Bold', '**', '**'],
      ['Italic', '*', '*'],
      ['Code', '`', '`'],
      ['List', '- ', ''],
      ['Quote', '> ', ''],
      ['Table', '\n| Column A | Column B |\n| --- | --- |\n| Value 1 | Value 2 |\n', ''],
    ];
    for (const [label, before, after] of fmtHelpers) {
      const fBtn = el('button', 'fsw-fmt-btn', label);
      fBtn.type = 'button';
      fBtn.addEventListener('click', () => insertSnippet(before, after));
      formatBar.appendChild(fBtn);
    }

    const refChip = el('div', 'fsw-ref-chip');
    const refAttachBtn = el('button', 'fsw-fmt-btn', 'Template (.docx/.pptx)');
    refAttachBtn.type = 'button';
    refAttachBtn.title = 'Optional --reference-doc template for Word/Slides export';
    refAttachBtn.addEventListener('click', () => refFileInput.click());
    const refClearBtn = el('button', 'fsw-fmt-btn', '×');
    refClearBtn.type = 'button';
    refClearBtn.hidden = true;
    refClearBtn.addEventListener('click', () => {
      state.referenceDoc = null;
      refFileInput.value = '';
      syncRefUI();
    });
    refChip.appendChild(refAttachBtn);
    refChip.appendChild(refClearBtn);
    formatBar.appendChild(refChip);

    const panes = el('div', 'fsw-panes');
    panes.setAttribute('data-mode', state.viewMode);

    const editorPane = el('div', 'fsw-editor-pane');
    const textarea = el('textarea', 'fsw-textarea');
    textarea.id = 'fsw-textarea';
    textarea.setAttribute('aria-label', 'Document editor');
    textarea.setAttribute('spellcheck', 'true');
    textarea.value = state.content;
    editorPane.appendChild(textarea);

    const previewPane = el('div', 'fsw-preview-pane');
    previewPane.id = 'fsw-preview-pane';
    previewPane.setAttribute('aria-label', 'Rendered document preview');

    const blocksPane = el('div', 'fsw-blocks-pane');
    blocksPane.id = 'fsw-blocks-pane';
    const blocksPre = el('pre', 'fsw-blocks-pre');
    blocksPane.appendChild(blocksPre);

    panes.appendChild(editorPane);
    panes.appendChild(previewPane);
    panes.appendChild(blocksPane);

    main.appendChild(formatBar);
    main.appendChild(panes);

    body.appendChild(sidebar);
    body.appendChild(main);

    // ── Footer: Provenance Chain & Stats ──
    const footer = el('footer', 'fsw-footer');
    const ftLeft = el('div', 'fsw-footer-left');
    const chainPill = el('span', 'fsw-chain-pill');
    chainPill.id = 'fsw-chain-pill';
    const copyRefBtn = el('button', 'fsw-copy-ref-btn', 'Copy app-run ref');
    copyRefBtn.type = 'button';
    copyRefBtn.hidden = true;
    const shaSpan = el('span', 'fsw-sha');
    ftLeft.appendChild(chainPill);
    ftLeft.appendChild(copyRefBtn);
    ftLeft.appendChild(shaSpan);

    const ftRight = el('div', 'fsw-footer-right');
    const statsSpan = el('span', 'fsw-stats');
    statsSpan.id = 'fsw-stats';
    ftRight.appendChild(statsSpan);

    footer.appendChild(ftLeft);
    footer.appendChild(ftRight);

    shell.appendChild(openFileInput);
    shell.appendChild(refFileInput);
    shell.appendChild(toolbar);
    shell.appendChild(banner);
    shell.appendChild(body);
    shell.appendChild(footer);

    // ── UI Sync Functions ──
    const renderBanner = () => {
      if (!state.bannerText) {
        banner.hidden = true;
        return;
      }
      banner.hidden = false;
      banner.className = 'fsw-banner ' + (state.bannerKind === 'error' ? 'is-error' : 'is-ok');
      bannerMsg.textContent = state.bannerText;
      bannerActions.replaceChildren();
      const safeDl = safeBlobHref(state.bannerDownloadUrl);
      if (safeDl) {
        const a = el('a', 'fsw-banner-link', 'Download ' + (state.bannerDownloadName || 'output'));
        a.setAttribute('href', safeDl);
        a.setAttribute('download', state.bannerDownloadName || 'output');
        bannerActions.appendChild(a);
      }
    };

    const syncRefUI = () => {
      if (state.referenceDoc) {
        refAttachBtn.textContent = 'Template: ' + state.referenceDoc.name;
        refClearBtn.hidden = false;
      } else {
        refAttachBtn.textContent = 'Template (.docx/.pptx)';
        refClearBtn.hidden = true;
      }
    };

    const syncViewMode = () => {
      panes.setAttribute('data-mode', state.viewMode);
      formatBar.hidden = state.viewMode === 'read' || state.viewMode === 'blocks';
      for (const [k, btn] of Object.entries(modeButtons)) {
        btn.setAttribute('aria-pressed', String(state.viewMode === k));
      }
      modeButtons.blocks.hidden = !state.blocksJSON;
      if (state.viewMode === 'blocks') {
        blocksPre.textContent = state.blocksJSON || '{}';
      }
    };

    const syncStatusAndFooter = () => {
      dirtyDot.hidden = !state.dirty;
      pipelinePill.textContent = state.formatLabel || 'Direct text';
      pipelinePill.className = 'fsw-pipeline-pill' + (state.formatMode === 1 || state.formatMode === 2 ? ' is-docparse' : '');

      chainPill.textContent = 'Chain: ' + buildChainTrailLabel(state.chainTrail);
      const activeRef = state.lastSavedRef || state.parentRunRef;
      if (activeRef) {
        copyRefBtn.hidden = false;
        copyRefBtn.textContent = 'Copy ' + (activeRef.length > 36 ? activeRef.slice(0, 35) + '…' : activeRef);
        copyRefBtn.title = activeRef;
      } else {
        copyRefBtn.hidden = true;
      }
      shaSpan.textContent = state.lastSHA ? 'sha256:' + shortSha(state.lastSHA) : '';

      const st = formatWordStats(state.content);
      statsSpan.textContent = `${st.words} words · ${st.lines} lines${st.readMins ? ` · ~${st.readMins} min read` : ''}`;

      saveBtn.disabled = state.busy;
      exportBtn.disabled = state.busy;
      exportBtn.textContent = state.busy
        ? (state.busyLabel || 'Working…')
        : ('Export ' + state.exportExt + ' →');
    };

    const renderPreview = () => {
      renderMarkdownToDOM(previewPane, state.content, doc);
      if (state.sidebarTab === 'outline') renderSidebarContent();
    };

    const insertSnippet = (before, after) => {
      const start = textarea.selectionStart || 0;
      const end = textarea.selectionEnd || 0;
      const selected = state.content.slice(start, end);
      const next = state.content.slice(0, start) + before + selected + after + state.content.slice(end);
      state.content = next;
      state.dirty = true;
      textarea.value = next;
      textarea.focus();
      const cursor = start + before.length + selected.length;
      if (typeof textarea.setSelectionRange === 'function') {
        textarea.setSelectionRange(cursor, cursor);
      }
      renderPreview();
      syncStatusAndFooter();
    };

    const applyOpenedDocument = (data) => {
      state.filename = data.filename || 'document.md';
      state.content = typeof data.content === 'string' ? data.content : '';
      state.blocksJSON = typeof data.blocks_json === 'string' ? data.blocks_json : '';
      state.formatMode = Number(data.format_mode) || 0;
      state.formatLabel = data.format_label || 'Direct text';
      state.sourceKind = data.source_kind || 'upload';
      state.sourceRepo = data.source_repo || '';
      state.sourcePath = data.source_path || '';
      state.parentRunRef = data.parent_run_ref || '';
      state.lastSavedRef = '';
      state.lastSHA = data.sha256 || '';
      const trail = Array.isArray(data.chain_trail) && data.chain_trail.length > 0
        ? [...data.chain_trail, 'files']
        : ['files'];
      state.chainTrail = trail;
      state.exportExt = data.default_export_ext || defaultExportForFilename(state.filename);
      state.dirty = false;

      filenameInput.value = state.filename;
      textarea.value = state.content;
      exportSelect.value = state.exportExt;

      if (data.chained_run && data.chained_run.id) {
        state.bannerKind = 'ok';
        state.bannerText = `Opened ${state.filename} via AILANG Parse (${data.chained_run.id}) — edit cleanly and export to any format.`;
        state.bannerDownloadUrl = '';
        state.bannerDownloadName = '';
      } else {
        state.bannerKind = '';
        state.bannerText = '';
        state.bannerDownloadUrl = '';
        state.bannerDownloadName = '';
      }

      if (state.viewMode === 'blocks' && !state.blocksJSON) {
        state.viewMode = 'split';
      }
      renderBanner();
      syncViewMode();
      renderPreview();
      syncStatusAndFooter();
      loadHistory();
    };

    // ── Network Actions (all credentials: 'omit', cache: 'no-store') ──
    const openUploadedFile = async (file) => {
      if (!file || state.busy) return;
      state.busy = true;
      state.busyLabel = 'Opening…';
      syncStatusAndFooter();
      try {
        const fd = new win.FormData();
        fd.append('file', file);
        const resp = await win.fetch(FILES_OPEN_URL, {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          body: fd,
        });
        const data = await resp.json().catch(() => null);
        if (!resp.ok) {
          state.bannerKind = 'error';
          state.bannerText = (data && (data.reason || data.error)) || `Open failed (${resp.status})`;
          state.bannerDownloadUrl = '';
          renderBanner();
          return;
        }
        applyOpenedDocument(data);
      } catch (err) {
        state.bannerKind = 'error';
        state.bannerText = (err && err.message) ? err.message : 'Network error opening file';
        renderBanner();
      } finally {
        state.busy = false;
        state.busyLabel = '';
        syncStatusAndFooter();
      }
    };

    const openRepoFile = async (repo, relPath) => {
      if (!repo || !relPath || state.busy) return;
      state.busy = true;
      state.busyLabel = 'Opening…';
      syncStatusAndFooter();
      try {
        const resp = await win.fetch(FILES_OPEN_URL, {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ action: 'open-repo', repo, path: relPath }),
        });
        const data = await resp.json().catch(() => null);
        if (!resp.ok) {
          state.bannerKind = 'error';
          state.bannerText = (data && (data.reason || data.error)) || `Open repo file failed (${resp.status})`;
          renderBanner();
          return;
        }
        applyOpenedDocument(data);
      } catch (err) {
        state.bannerKind = 'error';
        state.bannerText = (err && err.message) ? err.message : 'Network error opening repo file';
        renderBanner();
      } finally {
        state.busy = false;
        state.busyLabel = '';
        syncStatusAndFooter();
      }
    };

    const openRunRef = async (inputRunRef) => {
      if (!inputRunRef || state.busy) return;
      state.busy = true;
      state.busyLabel = 'Loading run…';
      syncStatusAndFooter();
      try {
        const resp = await win.fetch(FILES_OPEN_URL, {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ action: 'open-run', input_run_ref: inputRunRef }),
        });
        const data = await resp.json().catch(() => null);
        if (!resp.ok) {
          state.bannerKind = 'error';
          state.bannerText = (data && (data.reason || data.error)) || `Open app-run failed (${resp.status})`;
          renderBanner();
          return;
        }
        applyOpenedDocument(data);
      } catch (err) {
        state.bannerKind = 'error';
        state.bannerText = (err && err.message) ? err.message : 'Network error loading app-run artifact';
        renderBanner();
      } finally {
        state.busy = false;
        state.busyLabel = '';
        syncStatusAndFooter();
      }
    };

    const runSaveOrExport = async (action) => {
      if (state.busy) return;
      state.busy = true;
      state.busyLabel = action === 'export' ? 'Exporting…' : 'Saving…';
      syncStatusAndFooter();
      try {
        const targetExt = action === 'export'
          ? state.exportExt
          : (state.filename.toLowerCase().endsWith('.json') ? '.json' : (state.filename.toLowerCase().endsWith('.txt') ? '.txt' : '.md'));

        let resp;
        if (action === 'export' && state.referenceDoc && typeof win.FormData === 'function') {
          const fd = new win.FormData();
          fd.append('action', action);
          fd.append('filename', state.filename || 'document.md');
          fd.append('content', state.content);
          fd.append('target_ext', targetExt);
          if (state.parentRunRef) fd.append('parent_run_ref', state.parentRunRef);
          if (state.sourceRepo) fd.append('source_repo', state.sourceRepo);
          if (state.sourcePath) fd.append('source_path', state.sourcePath);
          fd.append('reference_doc', state.referenceDoc);
          resp = await win.fetch(FILES_RUN_URL, {
            method: 'POST',
            credentials: 'omit',
            cache: 'no-store',
            body: fd,
          });
        } else {
          resp = await win.fetch(FILES_RUN_URL, {
            method: 'POST',
            credentials: 'omit',
            cache: 'no-store',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
              action,
              filename: state.filename || 'document.md',
              content: state.content,
              target_ext: targetExt,
              parent_run_ref: state.parentRunRef || undefined,
              source_repo: state.sourceRepo || undefined,
              source_path: state.sourcePath || undefined,
            }),
          });
        }
        const data = await resp.json().catch(() => null);
        if (!resp.ok || !data || data.status === 'error') {
          state.bannerKind = 'error';
          state.bannerText = (data && (data.error || data.reason)) || `Save/export failed (${resp.status})`;
          state.bannerDownloadUrl = '';
          renderBanner();
          return;
        }

        state.dirty = false;
        const primaryOut = Array.isArray(data.outputs) && data.outputs[0] ? data.outputs[0] : null;
        if (primaryOut) {
          state.lastSavedRef = formatAppRunRefJS(data.app || 'files', data.id, primaryOut.name);
          state.lastSHA = primaryOut.sha256 || '';
          state.lastDownloadUrl = primaryOut.download_url || '';
          state.lastDownloadName = primaryOut.name || '';
        }
        if (Array.isArray(data.chain_trail) && data.chain_trail.length > 0) {
          state.chainTrail = data.chain_trail;
        }
        state.bannerKind = 'ok';
        state.bannerText = data.chained_app === 'docparse'
          ? `Exported ${state.lastDownloadName} by chaining AILANG Parse (${data.chained_run_id}) — provenance saved.`
          : `Saved immutable revision ${data.id} (${state.lastDownloadName}).`;
        state.bannerDownloadUrl = state.lastDownloadUrl;
        state.bannerDownloadName = state.lastDownloadName;
        renderBanner();
        syncStatusAndFooter();
        loadHistory();

        // When explicitly exporting, trigger the safe browser download immediately.
        if (action === 'export') {
          const dlHref = safeBlobHref(state.lastDownloadUrl);
          if (dlHref && typeof doc.createElement === 'function' && doc.body) {
            const a = doc.createElement('a');
            a.setAttribute('href', dlHref);
            a.setAttribute('download', state.lastDownloadName || 'output');
            a.hidden = true;
            doc.body.appendChild(a);
            if (typeof a.click === 'function') a.click();
            a.remove();
          }
        }
      } catch (err) {
        state.bannerKind = 'error';
        state.bannerText = (err && err.message) ? err.message : 'Network error saving document';
        renderBanner();
      } finally {
        state.busy = false;
        state.busyLabel = '';
        syncStatusAndFooter();
      }
    };

    const loadHistory = async () => {
      if (typeof win.fetch !== 'function') return;
      try {
        const resp = await win.fetch(APP_RUNS_LIST_URL, {
          credentials: 'omit',
          cache: 'no-store',
        });
        if (!resp.ok) return;
        const data = await resp.json().catch(() => null);
        if (data && Array.isArray(data.runs)) {
          state.recentRuns = filterRecentRunsForSidebar(data.runs);
          state.historyLoaded = true;
          if (state.sidebarTab === 'recent') renderSidebarContent();
        }
      } catch (_) {}
    };

    const loadRepoFiles = async () => {
      if (typeof win.fetch !== 'function') return;
      try {
        const params = new URLSearchParams();
        if (state.selectedRepo) params.set('repo', state.selectedRepo);
        if (state.repoQuery) params.set('q', state.repoQuery);
        const qs = params.toString();
        const resp = await win.fetch(REPO_FILES_URL + (qs ? '?' + qs : ''), {
          credentials: 'omit',
          cache: 'no-store',
        });
        if (!resp.ok) return;
        const data = await resp.json().catch(() => null);
        if (data) {
          state.repos = Array.isArray(data.repos) ? data.repos : [];
          state.selectedRepo = data.repo || state.repos[0] || '';
          state.repoFiles = Array.isArray(data.files) ? data.files : [];
          state.reposLoaded = true;
          if (state.sidebarTab === 'repos') renderSidebarContent();
        }
      } catch (_) {}
    };

    const renderSidebarContent = () => {
      sideContent.replaceChildren();
      if (state.sidebarTab === 'recent') {
        if (!state.recentRuns.length) {
          sideContent.appendChild(el('p', 'fsw-side-empty', 'No saved documents or parsed runs yet. Drop a file or click Save to create your first revision.'));
          return;
        }
        const ul = el('ul', 'fsw-side-list');
        for (const run of state.recentRuns) {
          const { primary, editable } = pickRunArtifacts(run);
          if (!primary) continue;
          const editTarget = editable || primary;
          const ref = formatAppRunRefJS(run.app, run.id, editTarget.name);
          const li = el('li', 'fsw-side-item-row');
          const btn = el('button', 'fsw-side-item');
          btn.type = 'button';
          btn.title = 'Open in Document Studio';
          btn.appendChild(el('span', 'fsw-side-item-title', primary.name));
          const trail = Array.isArray(run.chain_trail) && run.chain_trail.length
            ? buildChainTrailLabel(run.chain_trail)
            : run.app;
          btn.appendChild(el('span', 'fsw-side-item-meta', `${trail} · ${formatRunTime(run.created_at)}`));
          btn.addEventListener('click', () => {
            openRunRef(ref).then(() => {
              // Keep the exported filename/target format handy when reopening a files export.
              if (run.app === 'files' && primary.name && primary.name !== editTarget.name) {
                state.filename = primary.name;
                state.exportExt = defaultExportForFilename(primary.name);
                filenameInput.value = state.filename;
                exportSelect.value = state.exportExt;
                syncStatusAndFooter();
              }
            });
          });
          li.appendChild(btn);

          const dlHref = safeBlobHref(primary.download_url);
          if (dlHref) {
            const dl = el('a', 'fsw-side-dl', '↓');
            dl.setAttribute('href', dlHref);
            dl.setAttribute('download', primary.name || 'output');
            dl.setAttribute('aria-label', 'Download ' + primary.name);
            dl.title = 'Download ' + primary.name;
            li.appendChild(dl);
          }
          ul.appendChild(li);
        }
        sideContent.appendChild(ul);
        return;
      }

      if (state.sidebarTab === 'repos') {
        if (state.repos.length > 0) {
          const repoSel = el('select', 'fsw-repo-select');
          repoSel.setAttribute('aria-label', 'Repository');
          for (const rId of state.repos) {
            const opt = el('option', '', rId);
            opt.value = rId;
            repoSel.appendChild(opt);
          }
          repoSel.value = state.selectedRepo;
          repoSel.addEventListener('change', () => {
            state.selectedRepo = repoSel.value;
            loadRepoFiles();
          });
          sideContent.appendChild(repoSel);
        }
        const search = el('input', 'fsw-side-search');
        search.type = 'search';
        search.placeholder = 'Filter repo files…';
        search.value = state.repoQuery;
        let timer = null;
        search.addEventListener('input', () => {
          state.repoQuery = search.value;
          if (timer && win.clearTimeout) win.clearTimeout(timer);
          timer = win.setTimeout ? win.setTimeout(loadRepoFiles, 180) : null;
        });
        sideContent.appendChild(search);

        if (!state.repoFiles.length) {
          sideContent.appendChild(el('p', 'fsw-side-empty', state.repos.length ? 'No matching files in this repository.' : 'No followed repositories configured.'));
          return;
        }
        const ul = el('ul', 'fsw-side-list');
        for (const relPath of state.repoFiles.slice(0, 80)) {
          const li = el('li');
          const btn = el('button', 'fsw-side-item');
          btn.type = 'button';
          const base = relPath.split('/').pop() || relPath;
          btn.appendChild(el('span', 'fsw-side-item-title', base));
          btn.appendChild(el('span', 'fsw-side-item-meta', relPath));
          btn.addEventListener('click', () => openRepoFile(state.selectedRepo, relPath));
          li.appendChild(btn);
          ul.appendChild(li);
        }
        sideContent.appendChild(ul);
        return;
      }

      // Outline tab
      const headings = extractHeadings(state.content);
      if (!headings.length) {
        sideContent.appendChild(el('p', 'fsw-side-empty', 'Add # headings in your document to build a live outline.'));
        return;
      }
      for (const h of headings) {
        const btn = el('button', `fsw-outline-item lvl-${h.level}`, h.text);
        btn.type = 'button';
        btn.addEventListener('click', () => {
          const target = previewPane.querySelector(`[data-heading-line="${h.line}"]`);
          if (target && typeof target.scrollIntoView === 'function') {
            target.scrollIntoView({ behavior: 'smooth', block: 'start' });
          }
        });
        sideContent.appendChild(btn);
      }
    };

    // ── Event Wiring ──
    sidebarBtn.addEventListener('click', () => {
      state.sidebarOpen = !state.sidebarOpen;
      sidebar.hidden = !state.sidebarOpen;
      sidebarBtn.setAttribute('aria-pressed', String(state.sidebarOpen));
    });

    newDocBtn.addEventListener('click', () => {
      state.filename = 'untitled.md';
      state.content = '# New Document\n\n';
      state.blocksJSON = '';
      state.formatMode = 0;
      state.formatLabel = 'Direct text';
      state.sourceKind = 'new';
      state.sourceRepo = '';
      state.sourcePath = '';
      state.parentRunRef = '';
      state.lastSavedRef = '';
      state.lastSHA = '';
      state.chainTrail = ['files'];
      state.exportExt = '.md';
      state.dirty = true;
      filenameInput.value = state.filename;
      textarea.value = state.content;
      exportSelect.value = state.exportExt;
      state.bannerText = '';
      renderBanner();
      syncViewMode();
      renderPreview();
      syncStatusAndFooter();
      textarea.focus();
    });

    openDiskBtn.addEventListener('click', () => openFileInput.click());
    openFileInput.addEventListener('change', () => {
      if (openFileInput.files && openFileInput.files[0]) {
        openUploadedFile(openFileInput.files[0]);
        openFileInput.value = '';
      }
    });

    refFileInput.addEventListener('change', () => {
      if (refFileInput.files && refFileInput.files[0]) {
        state.referenceDoc = refFileInput.files[0];
        syncRefUI();
      }
    });

    filenameInput.addEventListener('input', () => {
      state.filename = filenameInput.value;
      state.dirty = true;
      syncStatusAndFooter();
    });

    textarea.addEventListener('input', () => {
      state.content = textarea.value;
      state.dirty = true;
      renderPreview();
      syncStatusAndFooter();
    });

    textarea.addEventListener('keydown', (ev) => {
      if ((ev.metaKey || ev.ctrlKey) && ev.key.toLowerCase() === 's') {
        ev.preventDefault();
        runSaveOrExport('save');
      }
    });

    exportSelect.addEventListener('change', () => {
      state.exportExt = exportSelect.value;
      syncStatusAndFooter();
    });

    saveBtn.addEventListener('click', () => runSaveOrExport('save'));
    exportBtn.addEventListener('click', () => runSaveOrExport('export'));

    copyRefBtn.addEventListener('click', () => {
      const ref = state.lastSavedRef || state.parentRunRef;
      if (ref && win.navigator && win.navigator.clipboard && win.navigator.clipboard.writeText) {
        win.navigator.clipboard.writeText(ref).then(() => {
          copyRefBtn.textContent = 'Copied app-run ref';
          if (win.setTimeout) win.setTimeout(syncStatusAndFooter, 1500);
        }).catch(() => {});
      }
    });

    shell.addEventListener('dragover', (ev) => {
      ev.preventDefault();
      shell.classList.add('is-dragover');
    });
    shell.addEventListener('dragleave', (ev) => {
      if (ev.target === shell) shell.classList.remove('is-dragover');
    });
    shell.addEventListener('drop', (ev) => {
      ev.preventDefault();
      shell.classList.remove('is-dragover');
      const files = ev.dataTransfer && ev.dataTransfer.files;
      if (files && files[0]) openUploadedFile(files[0]);
    });

    const mountIntoAppsSpace = () => {
      const space = doc.getElementById('apps-space');
      if (!space) return false;
      if (shell.parentNode !== space) {
        space.appendChild(shell);
      }
      const isActive = Boolean(space.dataset && space.dataset.activeApp === 'files');
      if (!space.hidden && isActive && !state.historyLoaded) {
        loadHistory();
      }
      return true;
    };

    const selectRun = (run) => {
      if (!run || typeof run !== 'object') return;
      const { primary, editable } = pickRunArtifacts(run);
      const target = editable || primary;
      if (target) {
        const ref = formatAppRunRefJS(run.app || 'files', run.id, target.name);
        if (ref) openRunRef(ref);
      }
    };

    // Initial render
    syncViewMode();
    syncRefUI();
    renderPreview();
    syncStatusAndFooter();
    renderSidebarContent();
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
      loadHistory,
      loadRepoFiles,
      openRunRef,
      openRepoFile,
      openUploadedFile,
      runSaveOrExport,
      selectRun,
    };
    if (globalThis.WorldFilesWorkbench) {
      globalThis.WorldFilesWorkbench._instance = instance;
    }
    return instance;
  }

  globalThis.WorldFilesWorkbench = {
    EXPORT_FORMATS,
    formatWordStats,
    extractHeadings,
    defaultExportForFilename,
    formatAppRunRefJS,
    buildChainTrailLabel,
    filterRecentRunsForSidebar,
    pickRunArtifacts,
    safeExternalHref,
    safeBlobHref,
    parseInlineTokens,
    renderMarkdownToDOM,
    initFilesWorkbench,
  };

  if (typeof document !== 'undefined' && typeof window !== 'undefined') {
    const boot = () => initFilesWorkbench(document, window);
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', boot, { once: true });
    } else {
      boot();
    }
  }
})();
