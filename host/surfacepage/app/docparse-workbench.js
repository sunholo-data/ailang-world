// Interactive Docparse Workbench — mounts inside /surface#apps.
// Talks to POST /surface/apps/docparse/run, GET /surface/app-runs.json, and GET /surface/app-runs/blob.
(() => {
  'use strict';

  const DOCPARSE_RUN_URL = '/surface/apps/docparse/run';
  const APP_RUNS_LIST_URL = '/surface/app-runs.json?app=docparse&limit=20';

  const CONVERT_FORMATS = [
    { ext: '.docx', label: '.docx — Word Document' },
    { ext: '.md', label: '.md — Markdown' },
    { ext: '.html', label: '.html — HTML Document' },
    { ext: '.pptx', label: '.pptx — PowerPoint' },
    { ext: '.xlsx', label: '.xlsx — Excel Spreadsheet' },
    { ext: '.odt', label: '.odt — OpenDocument Text' },
    { ext: '.dxf', label: '.dxf — AutoCAD DXF' },
    { ext: '.ifc', label: '.ifc — BIM IFC' },
    { ext: '.odp', label: '.odp — OpenDocument Presentation' },
    { ext: '.ods', label: '.ods — OpenDocument Spreadsheet' },
    { ext: '.qmd', label: '.qmd — Quarto Markdown' },
  ];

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

  function pickDefaultPreviewTab(run) {
    if (!run || typeof run !== 'object') return 'markdown';
    if (run.preview_markdown) return 'markdown';
    if (run.preview_json) return 'json';
    return 'markdown';
  }

  function buildDocparseFormData(state, FormDataCtor) {
    const Ctor = FormDataCtor || (typeof FormData !== 'undefined' ? FormData : null);
    if (!state || !state.file) {
      return { error: 'Drop or select a document first.' };
    }
    const action = state.action === 'convert' ? 'convert' : 'parse';
    const targetExt = String(state.targetExt || '').trim().toLowerCase();
    if (action === 'convert') {
      const allowed = CONVERT_FORMATS.some(f => f.ext === targetExt);
      if (!allowed) {
        return { error: 'Select a supported target format for conversion.' };
      }
    }
    if (!Ctor) {
      return { error: 'FormData is unavailable in this environment.' };
    }
    const fd = new Ctor();
    fd.append('file', state.file);
    fd.append('action', action);
    if (action === 'convert') {
      fd.append('target_ext', targetExt);
      if (state.referenceDoc) {
        fd.append('reference_doc', state.referenceDoc);
      }
    }
    return { formData: fd };
  }

  function initDocparseWorkbench(doc, win) {
    if (!doc || !win) return null;

    const state = {
      file: null,
      referenceDoc: null,
      action: 'parse',
      targetExt: '.docx',
      running: false,
      elapsedTimer: null,
      startedAt: 0,
      error: '',
      activeRun: null,
      previewTab: 'markdown',
      history: [],
      historyLoaded: false,
    };

    const el = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    const panel = el('section', 'dpw-panel');
    panel.id = 'docparse-workbench';
    panel.setAttribute('aria-label', 'Docparse Workbench');

    // Header
    const header = el('div', 'dpw-header');
    const titleWrap = el('div', 'dpw-title-wrap');
    const titleRow = el('div', 'dpw-title-row');
    titleRow.append(
      el('h2', 'dpw-title', 'Docparse Workbench — Upload, Parse & Convert'),
      el('span', 'dpw-badge', 'world/app-run/v1')
    );
    titleWrap.append(
      titleRow,
      el('p', 'dpw-subtitle', 'Drop any PDF, Office, Markdown, or CAD/BIM JSON file to parse inline or convert and download in one click.')
    );
    header.append(titleWrap);
    panel.append(header);

    // Body (left controls, right result)
    const body = el('div', 'dpw-body');
    const controls = el('div', 'dpw-controls');

    // Dropzone + hidden file input
    const fileInput = el('input');
    fileInput.type = 'file';
    fileInput.hidden = true;
    fileInput.id = 'dpw-file-input';

    const dropzone = el('div', 'dpw-dropzone');
    dropzone.id = 'dpw-dropzone';
    dropzone.setAttribute('role', 'button');
    dropzone.setAttribute('tabindex', '0');
    dropzone.setAttribute('aria-label', 'Drop a file or click to choose a document');

    const renderDropzone = () => {
      dropzone.innerHTML = '';
      if (!state.file) {
        dropzone.append(
          el('span', 'dpw-dropzone-label', 'Drop document here or click to browse'),
          el('span', 'dpw-dropzone-hint', 'PDF, DOCX, PPTX, XLSX, MD, HTML, CAD/BIM JSON — up to 25 MiB')
        );
        return;
      }
      const chip = el('div', 'dpw-file-chip');
      const meta = el('div', 'dpw-file-chip-meta');
      meta.append(
        el('span', 'dpw-file-chip-name', state.file.name || 'document'),
        el('span', 'dpw-file-chip-size', formatBytes(state.file.size || 0))
      );
      const clearBtn = el('button', 'dpw-clear-btn', 'Clear');
      clearBtn.type = 'button';
      clearBtn.addEventListener('click', (ev) => {
        ev.stopPropagation();
        state.file = null;
        fileInput.value = '';
        renderDropzone();
        syncRunButton();
      });
      chip.append(meta, clearBtn);
      dropzone.append(chip);
    };

    const setSelectedFile = (f) => {
      if (!f) return;
      state.file = f;
      state.error = '';
      renderError();
      renderDropzone();
      syncRunButton();
    };

    dropzone.addEventListener('click', () => fileInput.click());
    dropzone.addEventListener('keydown', (ev) => {
      if (ev.key === 'Enter' || ev.key === ' ') {
        ev.preventDefault();
        fileInput.click();
      }
    });
    dropzone.addEventListener('dragover', (ev) => {
      ev.preventDefault();
      dropzone.classList.add('is-dragover');
    });
    dropzone.addEventListener('dragleave', () => {
      dropzone.classList.remove('is-dragover');
    });
    dropzone.addEventListener('drop', (ev) => {
      ev.preventDefault();
      dropzone.classList.remove('is-dragover');
      const files = ev.dataTransfer && ev.dataTransfer.files;
      if (files && files.length > 0) setSelectedFile(files[0]);
    });
    fileInput.addEventListener('change', () => {
      if (fileInput.files && fileInput.files.length > 0) setSelectedFile(fileInput.files[0]);
    });

    // Mode toggle
    const modeField = el('div', 'dpw-field');
    modeField.append(el('span', 'dpw-label', 'Mode'));
    const modeToggle = el('div', 'dpw-mode-toggle');
    modeToggle.setAttribute('role', 'group');
    modeToggle.setAttribute('aria-label', 'Docparse mode');

    const parseBtn = el('button', 'dpw-mode-btn', 'Parse to Markdown + JSON');
    parseBtn.type = 'button';
    parseBtn.id = 'dpw-mode-parse';
    const convertBtn = el('button', 'dpw-mode-btn', 'Convert to Format');
    convertBtn.type = 'button';
    convertBtn.id = 'dpw-mode-convert';
    modeToggle.append(parseBtn, convertBtn);
    modeField.append(modeToggle);

    // Convert options
    const convertOpts = el('div', 'dpw-convert-opts');
    convertOpts.id = 'dpw-convert-opts';
    const targetField = el('div', 'dpw-field');
    const targetLabel = el('label', 'dpw-label', 'Target format');
    targetLabel.setAttribute('for', 'dpw-target-ext');
    const targetSelect = el('select', 'dpw-select');
    targetSelect.id = 'dpw-target-ext';
    for (const fmt of CONVERT_FORMATS) {
      const opt = el('option', '', fmt.label);
      opt.value = fmt.ext;
      targetSelect.append(opt);
    }
    targetSelect.value = state.targetExt;
    targetSelect.addEventListener('change', () => {
      state.targetExt = targetSelect.value;
      syncRunButton();
    });
    targetField.append(targetLabel, targetSelect);

    // Optional reference_doc picker
    const refField = el('div', 'dpw-field');
    refField.append(el('span', 'dpw-label', 'Reference template (optional)'));
    const refInput = el('input');
    refInput.type = 'file';
    refInput.hidden = true;
    refInput.accept = '.docx,.pptx,.odt';
    const refRow = el('div', 'dpw-ref-row');
    const refPickBtn = el('button', 'dpw-ref-pick-btn', 'Choose .docx / .pptx / .odt');
    refPickBtn.type = 'button';
    const refNameEl = el('span', 'dpw-ref-name', 'None');
    const refClearBtn = el('button', 'dpw-clear-btn', 'Clear');
    refClearBtn.type = 'button';
    refClearBtn.hidden = true;

    const syncRefUI = () => {
      if (state.referenceDoc) {
        refNameEl.textContent = state.referenceDoc.name || 'template';
        refClearBtn.hidden = false;
      } else {
        refNameEl.textContent = 'None';
        refClearBtn.hidden = true;
      }
    };
    refPickBtn.addEventListener('click', () => refInput.click());
    refInput.addEventListener('change', () => {
      if (refInput.files && refInput.files.length > 0) {
        state.referenceDoc = refInput.files[0];
        syncRefUI();
      }
    });
    refClearBtn.addEventListener('click', () => {
      state.referenceDoc = null;
      refInput.value = '';
      syncRefUI();
    });
    refRow.append(refPickBtn, refNameEl, refClearBtn);
    refField.append(refRow, refInput);
    convertOpts.append(targetField, refField);

    const syncModeUI = () => {
      parseBtn.setAttribute('aria-pressed', String(state.action === 'parse'));
      convertBtn.setAttribute('aria-pressed', String(state.action === 'convert'));
      convertOpts.hidden = state.action !== 'convert';
      syncRunButton();
    };
    parseBtn.addEventListener('click', () => { state.action = 'parse'; syncModeUI(); });
    convertBtn.addEventListener('click', () => { state.action = 'convert'; syncModeUI(); });

    // Run button & error banner
    const runBtn = el('button', 'dpw-run-btn', 'Run Parse');
    runBtn.type = 'button';
    runBtn.id = 'dpw-run-btn';

    const errorBox = el('div', 'dpw-error');
    errorBox.id = 'dpw-error';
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
          el('span', 'dpw-spinner'),
          el('span', '', 'Running… ' + elapsed + 's')
        );
        return;
      }
      runBtn.disabled = !state.file;
      runBtn.textContent = state.action === 'convert'
        ? 'Convert to ' + state.targetExt
        : 'Parse Document';
    };

    controls.append(fileInput, dropzone, modeField, convertOpts, runBtn, errorBox);

    // Result panel
    const resultPane = el('div', 'dpw-result');
    resultPane.id = 'dpw-result';

    const renderResult = () => {
      resultPane.innerHTML = '';
      const run = state.activeRun;
      if (!run) {
        const empty = el('div', 'dpw-result-empty');
        empty.append(
          el('strong', '', 'Ready to run Docparse'),
          el('span', '', 'Upload a document on the left or pick a recent run below to inspect outputs and download artifacts.')
        );
        resultPane.append(empty);
        return;
      }

      const meta = el('div', 'dpw-result-meta');
      const statusWrap = el('div', 'dpw-result-status');
      const pill = el('span', 'dpw-status-pill ' + (run.status === 'ok' ? 'is-ok' : 'is-error'), run.status || 'ok');
      const summaryLabel = run.action === 'convert' && run.target_format
        ? 'convert → ' + run.target_format
        : (run.action || 'parse');
      statusWrap.append(pill, el('span', '', summaryLabel));
      if (run.duration_ms !== undefined) {
        statusWrap.append(el('span', 'dpw-result-id', '· ' + formatDuration(run.duration_ms)));
      }
      meta.append(statusWrap, el('span', 'dpw-result-id', run.id || ''));
      resultPane.append(meta);

      if (run.error) {
        const errEl = el('div', 'dpw-error', run.error);
        resultPane.append(errEl);
      }

      const outputs = Array.isArray(run.outputs) ? run.outputs : [];
      if (outputs.length > 0) {
        const outList = el('div', 'dpw-outputs');
        for (const art of outputs) {
          const item = el('div', 'dpw-output-pill');
          item.append(
            el('span', 'dpw-output-name', art.name || 'output'),
            el('span', 'dpw-output-meta', formatBytes(art.bytes) + (art.sha256 ? ' · ' + shortSha(art.sha256) : ''))
          );
          if (art.download_url) {
            const link = el('a', 'dpw-download-link', 'Download');
            link.href = ensureDownloadURL(art.download_url);
            link.setAttribute('download', art.name || '');
            item.append(link);
          }
          if (run.id && art.name && typeof win.WorldOpenInFilesStudio === 'function') {
            const editBtn = el('button', 'dpw-copy-btn', 'Open in Studio →');
            editBtn.type = 'button';
            editBtn.addEventListener('click', () => {
              win.WorldOpenInFilesStudio('app-run:docparse/' + run.id + '/' + art.name);
            });
            item.append(editBtn);
          }
          outList.append(item);
        }
        resultPane.append(outList);
      }

      const hasMd = Boolean(run.preview_markdown);
      const hasJson = Boolean(run.preview_json);
      if (hasMd || hasJson) {
        const bar = el('div', 'dpw-preview-bar');
        const tabs = el('div', 'dpw-tabs');
        tabs.setAttribute('role', 'tablist');

        const mdTab = el('button', 'dpw-tab-btn', 'Markdown');
        mdTab.type = 'button';
        mdTab.setAttribute('role', 'tab');
        mdTab.setAttribute('aria-selected', String(state.previewTab === 'markdown'));
        mdTab.disabled = !hasMd;
        mdTab.addEventListener('click', () => { state.previewTab = 'markdown'; renderResult(); });

        const jsonTab = el('button', 'dpw-tab-btn', 'Raw JSON');
        jsonTab.type = 'button';
        jsonTab.setAttribute('role', 'tab');
        jsonTab.setAttribute('aria-selected', String(state.previewTab === 'json'));
        jsonTab.disabled = !hasJson;
        jsonTab.addEventListener('click', () => { state.previewTab = 'json'; renderResult(); });

        tabs.append(mdTab, jsonTab);
        bar.append(tabs);

        if (hasMd) {
          const copyBtn = el('button', 'dpw-copy-btn', 'Copy Markdown');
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

        const pre = el('pre', 'dpw-preview-pre');
        pre.textContent = state.previewTab === 'json'
          ? (run.preview_json || '(no JSON preview)')
          : (run.preview_markdown || '(no Markdown preview)');
        resultPane.append(pre);
      }
    };

    body.append(controls, resultPane);
    panel.append(body);

    // Recent runs history
    const historySection = el('div', 'dpw-history');
    const historyHead = el('div', 'dpw-history-head');
    historyHead.append(el('span', 'dpw-history-title', 'Recent Docparse Runs'));
    const historyList = el('div', 'dpw-history-list');
    historyList.id = 'dpw-history-list';
    historySection.append(historyHead, historyList);
    panel.append(historySection);

    const renderHistory = () => {
      historyList.innerHTML = '';
      if (!state.history.length) {
        historyList.append(el('span', 'dpw-history-empty', 'No runs recorded yet.'));
        return;
      }
      for (const run of state.history) {
        const inputName = (run.inputs && run.inputs[0] && run.inputs[0].name) || run.id;
        const btn = el('button', 'dpw-history-item' + (state.activeRun && state.activeRun.id === run.id ? ' is-selected' : ''));
        btn.type = 'button';
        btn.append(
          el('span', 'dpw-status-pill ' + (run.status === 'ok' ? 'is-ok' : 'is-error'), run.status === 'ok' ? 'ok' : 'err'),
          el('span', 'dpw-history-file', inputName),
          el('span', 'dpw-history-meta', (run.action === 'convert' && run.target_format ? run.target_format : run.action) + ' · ' + formatRunTime(run.created_at))
        );
        btn.addEventListener('click', () => {
          state.activeRun = run;
          state.previewTab = pickDefaultPreviewTab(run);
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
        const resp = await win.fetch(APP_RUNS_LIST_URL, {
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
      const built = buildDocparseFormData(state, win.FormData);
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
        const resp = await win.fetch(DOCPARSE_RUN_URL, {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          body: built.formData,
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
          state.previewTab = pickDefaultPreviewTab(data);
          if (data.status === 'error' && data.error) {
            state.error = data.error;
            renderError();
          }
          renderResult();
          loadHistory();
        }
      } catch (err) {
        state.error = (err && err.message) ? err.message : 'Network error running docparse';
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

    renderDropzone();
    syncModeUI();
    syncRefUI();
    renderResult();
    renderHistory();

    const mountIntoAppsSpace = () => {
      const space = doc.getElementById('apps-space');
      if (!space) return false;
      const activeBar = doc.getElementById('apps-active-bar');
      const assistantEl = doc.getElementById('assistant-workbench');
      const agentqEl = doc.getElementById('agentq-workbench');
      const catalogSlot = doc.getElementById('apps-catalog-slot');

      if (activeBar && activeBar.parentNode === space) {
        if (panel.parentNode !== space || activeBar.nextSibling !== panel) {
          space.insertBefore(panel, activeBar.nextSibling);
        }
      } else if (assistantEl && assistantEl.parentNode === space) {
        if (panel.parentNode !== space || assistantEl.nextSibling !== panel) {
          space.insertBefore(panel, assistantEl.nextSibling);
        }
      } else if (agentqEl && agentqEl.parentNode === space) {
        if (panel.parentNode !== space || panel.nextSibling !== agentqEl) {
          space.insertBefore(panel, agentqEl);
        }
      } else if (catalogSlot && catalogSlot.parentNode === space) {
        if (panel.parentNode !== space || panel.nextSibling !== catalogSlot) {
          space.insertBefore(panel, catalogSlot);
        }
      } else if (panel.parentNode !== space) {
        space.appendChild(panel);
      }
      const isDocparseActive = Boolean(space.dataset && space.dataset.activeApp === 'docparse');
      if (!space.hidden && isDocparseActive && !state.historyLoaded) {
        loadHistory();
      }
      return true;
    };

    const selectRun = (run) => {
      if (!run || typeof run !== 'object') return;
      state.activeRun = run;
      state.previewTab = pickDefaultPreviewTab(run);
      state.error = '';
      renderError();
      renderResult();
      renderHistory();
    };

    const handleHash = () => {
      const hash = (win.location && win.location.hash) || '';
      if (hash === '#docparse' || hash === '#apps/docparse') {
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
    if (globalThis.WorldDocparseWorkbench) {
      globalThis.WorldDocparseWorkbench._instance = instance;
    }
    return instance;
  }

  globalThis.WorldDocparseWorkbench = {
    CONVERT_FORMATS,
    formatBytes,
    shortSha,
    formatDuration,
    formatRunTime,
    ensureDownloadURL,
    pickDefaultPreviewTab,
    buildDocparseFormData,
    initDocparseWorkbench,
  };

  if (typeof document !== 'undefined' && typeof window !== 'undefined') {
    const boot = () => initDocparseWorkbench(document, window);
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', boot, { once: true });
    } else {
      boot();
    }
  }
})();
