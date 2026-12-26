// Calm Slide-Over App Evolution & Personalisation Drawer.
// 100% DOM-only construction (createElement / textContent only), credentials: 'omit'.
(() => {
  'use strict';

  const EVOLUTION_GET_URL = '/surface/app-evolution.json';
  const EVOLUTION_POST_URL = '/surface/app-evolution';

  function formatEvoDate(iso) {
    const s = String(iso || '').trim();
    const m = s.match(/^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})/);
    return m ? `${m[1]} ${m[2]}` : s;
  }

  function captureActiveAppContext(appSlug, win) {
    const slug = String(appSlug || '').trim().toLowerCase();
    const snapshot = { app: slug };
    const runRefs = [];
    if (!win) return { contextJSON: JSON.stringify(snapshot), runRefs };

    if (slug === 'files' && win.WorldFilesWorkbench && win.WorldFilesWorkbench._instance) {
      const st = win.WorldFilesWorkbench._instance.state || {};
      snapshot.filename = st.filename || '';
      snapshot.formatMode = st.formatMode;
      snapshot.formatLabel = st.formatLabel || '';
      snapshot.exportExt = st.exportExt || '';
      snapshot.viewMode = st.viewMode || '';
      snapshot.chainTrail = Array.isArray(st.chainTrail) ? st.chainTrail : [];
      if (st.bannerText) snapshot.lastNotice = st.bannerText;
      if (st.lastSavedRef) runRefs.push(st.lastSavedRef);
      if (st.parentRunRef && !runRefs.includes(st.parentRunRef)) runRefs.push(st.parentRunRef);
    } else if (slug === 'docparse' && win.WorldDocparseWorkbench && win.WorldDocparseWorkbench._instance) {
      const st = win.WorldDocparseWorkbench._instance.state || {};
      snapshot.action = st.action || 'parse';
      snapshot.targetExt = st.targetExt || '';
      if (st.error) snapshot.lastError = st.error;
      if (st.activeRun && st.activeRun.id) {
        snapshot.activeRunId = st.activeRun.id;
        const out = Array.isArray(st.activeRun.outputs) && st.activeRun.outputs[0];
        if (out && out.name) runRefs.push(`app-run:docparse/${st.activeRun.id}/${out.name}`);
      }
    } else if (slug === 'agentq' && win.WorldAgentQWorkbench && win.WorldAgentQWorkbench._instance) {
      const st = win.WorldAgentQWorkbench._instance.state || {};
      snapshot.query = st.query || '';
      if (st.error) snapshot.lastError = st.error;
      if (st.activeRun && st.activeRun.id) {
        snapshot.activeRunId = st.activeRun.id;
        const out = Array.isArray(st.activeRun.outputs) && st.activeRun.outputs[0];
        if (out && out.name) runRefs.push(`app-run:agentq/${st.activeRun.id}/${out.name}`);
      }
    }
    return {
      contextJSON: JSON.stringify(snapshot, null, 2),
      runRefs: runRefs.slice(0, 6),
    };
  }

  function initAppEvolutionDrawer(doc, win) {
    if (!doc || !win) return null;

    const state = {
      open: false,
      appSlug: '',
      appTitle: '',
      tab: 'personalise',
      loading: false,
      saving: false,
      sourceFiles: [],
      notes: [],
      commits: [],
      contextJSON: '',
      runRefs: [],
      noticeKind: '',
      noticeText: '',
      lastPrompt: '',
    };

    const el = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    const backdrop = el('div', 'apev-backdrop');
    backdrop.id = 'app-evolution-drawer';
    backdrop.hidden = true;
    backdrop.setAttribute('role', 'dialog');
    backdrop.setAttribute('aria-modal', 'true');
    backdrop.setAttribute('aria-label', 'Personalise app and evolution history');

    const drawer = el('aside', 'apev-drawer');

    const head = el('header', 'apev-head');
    const headId = el('div', 'apev-head-id');
    const titleEl = el('h2', 'apev-title', 'Personalise App');
    const subEl = el('span', 'apev-sub', '');
    headId.appendChild(titleEl);
    headId.appendChild(subEl);

    const closeBtn = el('button', 'apev-close', '×');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close');
    head.appendChild(headId);
    head.appendChild(closeBtn);

    const tabs = el('div', 'apev-tabs');
    tabs.setAttribute('role', 'tablist');
    const tabBtns = {};
    for (const [key, label] of [['personalise', 'Personalise'], ['history', 'History']]) {
      const b = el('button', 'apev-tab', label);
      b.type = 'button';
      b.setAttribute('role', 'tab');
      b.setAttribute('aria-selected', String(state.tab === key));
      b.addEventListener('click', () => {
        state.tab = key;
        syncTabs();
        renderBody();
      });
      tabBtns[key] = b;
      tabs.appendChild(b);
    }

    const body = el('div', 'apev-body');

    drawer.appendChild(head);
    drawer.appendChild(tabs);
    drawer.appendChild(body);
    backdrop.appendChild(drawer);
    if (doc.body) doc.body.appendChild(backdrop);

    let noteDraft = '';

    const syncTabs = () => {
      for (const [k, b] of Object.entries(tabBtns)) {
        b.setAttribute('aria-selected', String(state.tab === k));
      }
      const cCount = state.commits.length;
      const nCount = state.notes.length;
      subEl.textContent = `${state.appSlug || 'app'} · ${cCount} commit${cCount === 1 ? '' : 's'} · ${nCount} note${nCount === 1 ? '' : 's'}`;
    };

    const close = () => {
      state.open = false;
      backdrop.hidden = true;
    };

    const loadEvolution = async (slug) => {
      if (!slug || typeof win.fetch !== 'function') return;
      state.loading = true;
      try {
        const resp = await win.fetch(`${EVOLUTION_GET_URL}?app=${encodeURIComponent(slug)}&limit=15`, {
          credentials: 'omit',
          cache: 'no-store',
        });
        if (!resp.ok) return;
        const data = await resp.json().catch(() => null);
        if (data && data.app === state.appSlug) {
          state.sourceFiles = Array.isArray(data.source_files) ? data.source_files : [];
          state.notes = Array.isArray(data.notes) ? data.notes : [];
          state.commits = Array.isArray(data.commits) ? data.commits : [];
          syncTabs();
          renderBody();
        }
      } catch (_) {
      } finally {
        state.loading = false;
      }
    };

    const submitEvolution = async (mode) => {
      const note = noteDraft.trim();
      if (!note || state.saving) return;
      state.saving = true;
      state.noticeKind = '';
      state.noticeText = '';
      renderBody();
      try {
        const status = mode === 'launch' ? 'launched' : 'noted';
        const resp = await win.fetch(EVOLUTION_POST_URL, {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            app: state.appSlug,
            note,
            status,
            run_refs: state.runRefs,
            context_json: state.contextJSON,
          }),
        });
        const data = await resp.json().catch(() => null);
        if (!resp.ok || !data) {
          state.noticeKind = 'error';
          state.noticeText = (data && (data.reason || data.error)) || `Save failed (${resp.status})`;
          renderBody();
          return;
        }

        noteDraft = '';
        state.lastPrompt = data.episode_prompt || '';
        await loadEvolution(state.appSlug);

        if (mode === 'launch' && win.WorldComposer && typeof win.WorldComposer.open === 'function') {
          close();
          win.WorldComposer.open({
            mode: 'preset',
            task: data.episode_prompt || note,
            inputs: state.runRefs,
          });
          return;
        }
        state.noticeKind = 'ok';
        state.noticeText = mode === 'launch'
          ? 'Recorded in App Evolution history. Copy the grounded prompt below to run in an episode.'
          : 'Saved to this app’s evolution history.';
        renderBody();
      } catch (err) {
        state.noticeKind = 'error';
        state.noticeText = (err && err.message) ? err.message : 'Network error saving evolution note';
        renderBody();
      } finally {
        state.saving = false;
        renderBody();
      }
    };

    const renderBody = () => {
      body.replaceChildren();
      if (state.tab === 'personalise') {
        const label = el('label', 'apev-label', `What should ${state.appTitle || state.appSlug} do differently?`);
        label.setAttribute('for', 'apev-note-input');
        const ta = el('textarea', 'apev-textarea');
        ta.id = 'apev-note-input';
        ta.placeholder = 'e.g. Auto-download exports, tweak layout, support another format…';
        ta.value = noteDraft;
        ta.addEventListener('input', () => { noteDraft = ta.value; });

        const details = el('details', 'apev-context-details');
        const summary = el('summary', 'apev-context-summary',
          `Attached context (${state.sourceFiles.length} source files · ${state.runRefs.length} run ref${state.runRefs.length === 1 ? '' : 's'})`
        );
        const pre = el('pre', 'apev-context-pre',
          `Files:\n${state.sourceFiles.map(f => '  ' + f).join('\n') || '  (loading…)'}\n\nState:\n${state.contextJSON || '{}'}`
        );
        details.appendChild(summary);
        details.appendChild(pre);

        const actions = el('div', 'apev-actions');
        const saveBtn = el('button', 'apev-quiet-btn', 'Save note');
        saveBtn.type = 'button';
        saveBtn.disabled = state.saving;
        saveBtn.addEventListener('click', () => submitEvolution('note'));

        const launchBtn = el('button', 'apev-primary-btn', state.saving ? 'Working…' : 'Launch Episode →');
        launchBtn.type = 'button';
        launchBtn.disabled = state.saving;
        launchBtn.addEventListener('click', () => submitEvolution('launch'));

        actions.appendChild(saveBtn);
        actions.appendChild(launchBtn);

        body.appendChild(label);
        body.appendChild(ta);
        body.appendChild(details);
        body.appendChild(actions);

        if (state.noticeText) {
          const notice = el('div', 'apev-notice' + (state.noticeKind === 'error' ? ' is-error' : ''));
          notice.appendChild(el('span', '', state.noticeText));
          if (state.lastPrompt && state.noticeKind === 'ok') {
            const copyBtn = el('button', 'apev-quiet-btn', 'Copy episode prompt');
            copyBtn.type = 'button';
            copyBtn.addEventListener('click', () => {
              if (win.navigator && win.navigator.clipboard && win.navigator.clipboard.writeText) {
                win.navigator.clipboard.writeText(state.lastPrompt).then(() => {
                  copyBtn.textContent = 'Copied';
                }).catch(() => {});
              }
            });
            notice.appendChild(copyBtn);
          }
          body.appendChild(notice);
        }
        return;
      }

      // History tab
      if (state.notes.length > 0) {
        body.appendChild(el('h3', 'apev-section-title', 'Personalisation Requests'));
        const nList = el('ul', 'apev-list');
        for (const n of state.notes) {
          const li = el('li', 'apev-item');
          const top = el('div', 'apev-item-top');
          top.appendChild(el('span', `apev-pill is-${n.status || 'noted'}`, n.status || 'noted'));
          top.appendChild(el('span', 'apev-date', formatEvoDate(n.created_at)));
          li.appendChild(top);
          li.appendChild(el('p', 'apev-item-text', n.note));
          const follow = el('button', 'apev-followup', 'Follow up →');
          follow.type = 'button';
          follow.addEventListener('click', () => {
            noteDraft = `Follow up on "${n.note.slice(0, 80)}": `;
            state.tab = 'personalise';
            syncTabs();
            renderBody();
          });
          li.appendChild(follow);
          nList.appendChild(li);
        }
        body.appendChild(nList);
      }

      body.appendChild(el('h3', 'apev-section-title', 'App Evolution Commits'));
      if (!state.commits.length) {
        body.appendChild(el('p', 'apev-empty', state.loading ? 'Loading evolution history…' : 'No recorded commits for this app yet.'));
        return;
      }
      const cList = el('ul', 'apev-list');
      for (const c of state.commits) {
        const li = el('li', 'apev-item');
        const top = el('div', 'apev-item-top');
        top.appendChild(el('span', 'apev-pill is-commit', c.short_sha || 'commit'));
        top.appendChild(el('span', 'apev-date', formatEvoDate(c.date)));
        li.appendChild(top);
        li.appendChild(el('p', 'apev-item-text', c.subject));
        const follow = el('button', 'apev-followup', 'Build on this →');
        follow.type = 'button';
        follow.addEventListener('click', () => {
          noteDraft = `Following ${c.short_sha} (${c.subject}): `;
          state.tab = 'personalise';
          syncTabs();
          renderBody();
        });
        li.appendChild(follow);
        cList.appendChild(li);
      }
      body.appendChild(cList);
    };

    const open = (appSlug, appTitle, initialTab = 'personalise') => {
      state.appSlug = String(appSlug || '').trim().toLowerCase();
      state.appTitle = String(appTitle || state.appSlug);
      state.tab = initialTab === 'history' ? 'history' : 'personalise';
      state.noticeText = '';
      state.lastPrompt = '';
      const captured = captureActiveAppContext(state.appSlug, win);
      state.contextJSON = captured.contextJSON;
      state.runRefs = captured.runRefs;
      titleEl.textContent = state.appTitle;
      state.open = true;
      backdrop.hidden = false;
      syncTabs();
      renderBody();
      loadEvolution(state.appSlug);
      const input = doc.getElementById('apev-note-input');
      if (input && typeof input.focus === 'function') input.focus();
    };

    closeBtn.addEventListener('click', close);
    backdrop.addEventListener('click', (ev) => {
      if (ev.target === backdrop) close();
    });
    doc.addEventListener('keydown', (ev) => {
      if (state.open && ev.key === 'Escape') {
        ev.stopPropagation();
        close();
      }
    });

    const api = { open, close, state };
    if (globalThis.WorldAppEvolution) {
      globalThis.WorldAppEvolution._instance = api;
    }
    return api;
  }

  globalThis.WorldAppEvolution = {
    formatEvoDate,
    captureActiveAppContext,
    initAppEvolutionDrawer,
  };

  if (typeof document !== 'undefined' && typeof window !== 'undefined') {
    const boot = () => initAppEvolutionDrawer(document, window);
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', boot, { once: true });
    } else {
      boot();
    }
  }
})();
