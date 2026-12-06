// The dialog drafts a delegation against a published preset snapshot or a World application manifest.
// Native dialog focus handling leaves the underlying state stack and pan intact.
(() => {
  if (typeof document === 'undefined') return;
  const byId = id => document.getElementById(id);
  const dialog = byId('episode-draft');
  if (!dialog) return;

  let catalog = [];
  if (dialog.dataset.catalog) {
    try {
      const parsed = JSON.parse(dialog.dataset.catalog);
      if (Array.isArray(parsed)) catalog = parsed;
    } catch (_) { catalog = []; }
  }

  const form = byId('draft-form'), review = byId('draft-review'), title = byId('draft-title');
  const model = byId('draft-model'), ttl = byId('draft-ttl'), task = byId('draft-task');
  const modeTabs = byId('draft-mode-tabs'), modeAppBtn = byId('draft-mode-app'), modePresetBtn = byId('draft-mode-preset'), modeAppCount = byId('draft-mode-app-count');
  const appsFieldset = byId('draft-apps-fieldset'), appsArea = byId('draft-apps');
  const presetsFieldset = byId('draft-presets-fieldset');
  const reposArea = byId('draft-repos'), authorityArea = byId('draft-authority'), hostsArea = byId('draft-hosts');
  const openBtn = byId('compose-btn');
  const hosts = {agy: 'Antigravity (agy)', claude: 'Claude Code', codex: 'Codex'};
  const DEFAULT_TASK_PLACEHOLDER = 'Describe the outcome and how you’ll know it’s ready.';

  let apps = [];
  let modelRepos = [];
  let mode = catalog.length ? 'preset' : 'app';
  let preset = catalog[0] || null;
  let selectedApp = null;
  let selectedAppRepo = null;
  let narrowedBudgets = new Map();
  let host = preset?.host && hosts[preset.host] ? preset.host : 'claude';

  const text = (tag, value) => {
    const item = document.createElement(tag);
    item.textContent = value;
    return item;
  };
  const repoName = p => String(p?.repo || p?.id || 'workspace').split('/').filter(Boolean).pop() || 'workspace';
  const shellQuote = s => /^[A-Za-z0-9_./:@=-]+$/.test(s) ? s : "'" + String(s).replace(/'/g, `'\\''`) + "'";

  function makeAppGlyph(size) {
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.setAttribute('viewBox', '0 0 16 16');
    svg.setAttribute('width', String(size));
    svg.setAttribute('height', String(size));
    svg.setAttribute('aria-hidden', 'true');
    svg.setAttribute('class', 'g app-glyph');
    for (const [x, y, op] of [[1,1,'1'],[9,1,'0.55'],[1,9,'0.55'],[9,9,'1']]) {
      const r = document.createElementNS('http://www.w3.org/2000/svg', 'rect');
      r.setAttribute('x', String(x));
      r.setAttribute('y', String(y));
      r.setAttribute('width', '6');
      r.setAttribute('height', '6');
      r.setAttribute('rx', '1.6');
      r.setAttribute('fill', '#0f766e');
      if (op !== '1') r.setAttribute('opacity', op);
      svg.append(r);
    }
    return svg;
  }

  function buildLaunchScript(p, chosenHost, chosenModel, seconds, taskText) {
    const slug = 'ep-' + new Date().toISOString().slice(2, 16).replace(/[-:T]/g, '');
    const taskFile = `/tmp/${slug}.task.md`;
    const args = [
      'ailang-worldd episode start',
      `--episode ${shellQuote(slug)}`,
      `--repo ${shellQuote(p.repo)}`,
      p.name ? `--preset ${shellQuote(p.name)}` : '',
      `--agent ${shellQuote(chosenHost)}`,
      chosenModel ? `--model ${shellQuote(chosenModel)}` : '',
      seconds ? `--ttl ${seconds}s` : '',
      `--task ${shellQuote(taskFile)}`,
    ].filter(Boolean).join(' \\\n  ');
    return `cat <<'WORLD_TASK' > ${taskFile}\n${taskText}\nWORLD_TASK\n${args}`;
  }

  function buildAppLaunchScript(app, repoObj, chosenHost, chosenModel, seconds, taskText, grants) {
    const cleanName = String(app.name || 'app').replace(/[^A-Za-z0-9-]+/g, '-').slice(0, 20);
    const slug = `app-${cleanName}-` + new Date().toISOString().slice(2, 16).replace(/[-:T]/g, '');
    const taskFile = `/tmp/${slug}.task.md`;
    const header = `World app: ${app.name} v${app.version || 1} (${app.title || app.name})`;
    const body = taskText.includes('World app:') ? taskText : `${header}\n\n${taskText}`;
    const args = [
      'ailang-worldd episode start',
      `--episode ${shellQuote(slug)}`,
      repoObj?.repo ? `--repo ${shellQuote(repoObj.repo)}` : '',
      `--agent ${shellQuote(chosenHost)}`,
      chosenModel ? `--model ${shellQuote(chosenModel)}` : '',
      seconds ? `--ttl ${seconds}s` : '',
      ...grants.map(g => `--grant ${shellQuote(`${g.effect}:${g.scope}:${g.budget}`)}`),
      `--task ${shellQuote(taskFile)}`,
    ].filter(Boolean).join(' \\\n  ');
    return `cat <<'WORLD_TASK' > ${taskFile}\n${body}\nWORLD_TASK\n${args}`;
  }

  function authority(p) {
    const effects = new Set((p.grants || []).map(g => g.Effect));
    const actions = [];
    for (const [effect, name] of [['Workspace.Read','Read files'],['Workspace.Write','edit files'],['Workspace.Delete','delete files'],['Workspace.Exec','run profiled commands'],['Ailang.RunNet','run AILANG with network access']]) {
      if (effects.has(effect)) actions.push(name);
    }
    return actions.join(', ') || 'Use the grants listed below';
  }

  function consent(p) {
    const section = document.createElement('div');
    const grants = p.grants || [];
    const effects = new Set(grants.map(g => g.Effect));
    const permissions = [
      ['Files', [ ['Workspace.Read','read'], ['Workspace.Write','write'], ['Workspace.Delete','delete'] ]
        .filter(([effect]) => effects.has(effect)).map(([,verb]) => verb).join(', ') || 'No file grant'],
      ['Execution', effects.has('Workspace.Exec') ? 'Commands in the '+p.profile+' profile' : 'No profiled commands'],
      ['Network', effects.has('Ailang.RunNet') ? 'Network-enabled AILANG runs' : 'No Ailang.RunNet grant']
    ];
    const table = text('dl', ''); table.className='draft-permissions';
    for (const [label,value] of permissions) table.append(text('dt',label),text('dd',value));
    section.append(table);
    const checks = p.checks || [];
    const outside = checks.filter(c => c.unsandboxed);
    if (outside.length) {
      const warning = text('p','Separate terminal approval required for unsandboxed checks: ' + outside.map(c => c.name).join(', '));
      warning.className = 'draft-caution';
      section.append(warning);
    }
    const detail = document.createElement('details');
    detail.append(text('summary',grants.length+' grants · '+checks.length+' finish checks'));
    const list = document.createElement('ul');
    for (const g of grants) list.append(text('li',g.Effect+' · '+g.Scope+' · '+g.Budget+' calls'));
    for (const c of checks) list.append(text('li',c.name+' · '+(c.argv || []).join(' ')+' · '+c.timeout_s+' s · '+c.sandbox));
    detail.append(list);
    section.append(detail);
    return section;
  }

  function normalizedAppGrants(app) {
    const raw = Array.isArray(app?.grantDetails) && app.grantDetails.length
      ? app.grantDetails
      : (app?.grants || []).map(g => (typeof g === 'string' ? { effect: g, budget: 0 } : g));
    return raw.map((g, idx) => {
      const effect = g.effect || g.Effect || '';
      const scope = g.scope || g.Scope || (effect === 'Workspace.Exec' ? (app.repoKind || 'profile') : 'worktree');
      const maxBudget = Number(g.budget ?? g.Budget ?? 0);
      const key = `${app.name}:${idx}:${effect}`;
      const chosen = narrowedBudgets.has(key) ? Math.min(maxBudget, Math.max(0, narrowedBudgets.get(key))) : maxBudget;
      return { key, effect, scope, maxBudget, budget: chosen };
    }).filter(g => g.effect);
  }

  function appAuthorityPanel(app, { editable = true } = {}) {
    const section = document.createElement('div');
    section.className = 'draft-app-authority';
    const lockNote = text('p', 'Grants come from the app manifest and can never widen.');
    lockNote.className = 'draft-manifest-lock';
    section.append(lockNote);

    const grants = normalizedAppGrants(app);
    const gHead = text('h3', `Declared grants (${grants.length})`);
    gHead.className = 'draft-subhead';
    section.append(gHead);
    if (grants.length) {
      const list = document.createElement('ul');
      list.className = 'draft-grant-list';
      for (const g of grants) {
        const li = document.createElement('li');
        li.className = 'draft-grant-row';
        const info = document.createElement('div');
        info.className = 'draft-grant-info';
        info.append(text('strong', g.effect));
        const sc = text('span', g.scope);
        sc.className = 'draft-grant-scope mono';
        info.append(sc);
        li.append(info);
        if (editable && g.maxBudget > 0) {
          const capWrap = document.createElement('label');
          capWrap.className = 'draft-grant-narrow';
          const inp = document.createElement('input');
          inp.type = 'number';
          inp.min = '0';
          inp.max = String(g.maxBudget);
          inp.step = '1';
          inp.value = String(g.budget);
          inp.setAttribute('aria-label', `Narrow ${g.effect} budget (max ${g.maxBudget})`);
          inp.addEventListener('input', () => {
            const val = Number(inp.value);
            if (!Number.isFinite(val)) return;
            const clamped = Math.max(0, Math.min(g.maxBudget, Math.floor(val)));
            if (clamped !== val) inp.value = String(clamped);
            narrowedBudgets.set(g.key, clamped);
          });
          capWrap.append(inp, text('span', `/ ${g.maxBudget} max`));
          li.append(capWrap);
        } else {
          const cap = text('span', g.maxBudget > 0 ? `${g.budget} / ${g.maxBudget} calls` : 'declared');
          cap.className = 'draft-grant-cap mono';
          li.append(cap);
        }
        list.append(li);
      }
      section.append(list);
    } else {
      section.append(text('p', 'No effect grants declared.'));
    }

    const outputs = Array.isArray(app?.outputs) ? app.outputs : [];
    const oHead = text('h3', 'Expected outputs');
    oHead.className = 'draft-subhead';
    section.append(oHead);
    if (outputs.length) {
      const wrap = document.createElement('div');
      wrap.className = 'draft-pill-row';
      for (const o of outputs) {
        const chip = text('span', typeof o === 'string' ? o : (o.glob || o.path || ''));
        chip.className = 'draft-contract-pill mono';
        wrap.append(chip);
      }
      section.append(wrap);
    } else {
      const none = text('p', 'No explicit output globs declared.');
      none.className = 'draft-muted';
      section.append(none);
    }

    const checks = Array.isArray(app?.checks) ? app.checks : [];
    const cHead = text('h3', 'Verification checks');
    cHead.className = 'draft-subhead';
    section.append(cHead);
    if (checks.length) {
      const wrap = document.createElement('div');
      wrap.className = 'draft-pill-row';
      for (const c of checks) {
        const chip = text('span', typeof c === 'string' ? c : (c.name || ''));
        chip.className = 'draft-contract-pill mono';
        wrap.append(chip);
      }
      section.append(wrap);
    } else {
      const none = text('p', 'No finish checks declared.');
      none.className = 'draft-muted';
      section.append(none);
    }

    return section;
  }

  function radio(parent, group, label, hint, selected, change) {
    const row = document.createElement('label');
    const input = document.createElement('input');
    input.type='radio'; input.name=group; input.checked=selected;
    const body=text('span','');
    body.append(text('strong',label),text('small',hint));
    input.addEventListener('change',change);
    row.append(input, body);
    parent.append(row);
  }

  function availableRepos() {
    const byKey = new Map();
    for (const p of catalog) {
      const key = `${p.repo}|${p.base}`;
      if (!byKey.has(key)) byKey.set(key, { id: repoName(p), repo: p.repo, base: p.base || 'main', commit: p.commit || 'HEAD', preset: p });
    }
    for (const r of modelRepos) {
      const repoPath = r.repo || r.path || (r.id ? `sunholo-data/${r.id}` : '');
      const base = r.branch || 'main';
      if (!repoPath) continue;
      const already = [...byKey.values()].find(x => x.repo === repoPath || repoName(x) === r.id || x.id === r.id);
      if (!already) {
        byKey.set(`${repoPath}|${base}`, { id: r.id || repoName({ repo: repoPath }), repo: repoPath, base, commit: r.head || 'HEAD', preset: null });
      }
    }
    return [...byKey.values()];
  }

  function matchRepoForApp(app, repos) {
    if (!repos.length) return { id: 'workspace', repo: 'workspace', base: 'main', commit: 'HEAD' };
    const kind = String(app?.repoKind || '').toLowerCase();
    const appName = String(app?.name || '').toLowerCase();
    if (kind) {
      const direct = repos.find(r =>
        String(r.repo).toLowerCase().includes(kind) ||
        String(r.id).toLowerCase().includes(kind)
      );
      if (direct) return direct;
    }
    if (appName.includes('parse') || appName.includes('docparse')) {
      const parseRepo = repos.find(r => String(r.repo).toLowerCase().includes('parse') || String(r.id).toLowerCase().includes('parse'));
      if (parseRepo) return parseRepo;
    }
    return repos[0];
  }

  function showHosts(defaultHost, defaultLabel) {
    hostsArea.replaceChildren();
    for (const [key,label] of Object.entries(hosts)) {
      radio(hostsArea,'host',label,key===defaultHost ? defaultLabel : 'Host override',key===host,()=>{
        host=key;
        if (mode === 'preset' && preset) {
          model.value = host===preset.host ? (preset.model||'') : '';
        }
      });
    }
  }

  function choosePreset(p) {
    preset=p; host=p.host && hosts[p.host] ? p.host : 'claude';
    byId('draft-parent').textContent=repoName(p)+' / '+p.base+' @ '+(p.commit||'HEAD').slice(0,8);
    ttl.value=String((p.seconds||3600)/60); model.value=p.model||'';
    authorityArea.replaceChildren(consent(p));
    showHosts(preset.host, 'Preset host');
  }

  function showPresetRepos() {
    reposArea.replaceChildren();
    const locations = new Map();
    for (const p of catalog) {
      const key = JSON.stringify([p.repo, p.base]);
      if (!locations.has(key)) locations.set(key, p);
    }
    for (const p of locations.values()) {
      radio(reposArea, 'repo', repoName(p), p.base + ' @ ' + (p.commit || 'HEAD').slice(0, 8), preset && p.repo === preset.repo && p.base === preset.base, () => showPresets(p));
    }
  }

  function showPresets(first) {
    const area=byId('draft-presets');
    area.replaceChildren();
    if (!first) return;
    for (const p of catalog.filter(p=>p.repo===first.repo && p.base===first.base)) {
      radio(area,'preset',p.name,authority(p),p===first,()=>choosePreset(p));
    }
    choosePreset(first);
  }

  function renderAppRepos(repos, chosen) {
    reposArea.replaceChildren();
    for (const r of repos) {
      radio(reposArea, 'repo', repoName(r), `${r.base} @ ${String(r.commit || 'HEAD').slice(0, 8)}`, r === chosen, () => {
        selectedAppRepo = r;
        byId('draft-parent').textContent = `${repoName(r)} / ${r.base} @ ${String(r.commit || 'HEAD').slice(0, 8)}`;
      });
    }
    if (chosen) {
      byId('draft-parent').textContent = `${repoName(chosen)} / ${chosen.base} @ ${String(chosen.commit || 'HEAD').slice(0, 8)}`;
    }
  }

  function chooseApp(app) {
    if (!app) return;
    selectedApp = app;
    const repos = availableRepos();
    selectedAppRepo = matchRepoForApp(app, repos);
    renderAppRepos(repos, selectedAppRepo);
    const defaultHost = app.agent && hosts[app.agent] ? app.agent : 'claude';
    host = defaultHost;
    ttl.value = String((app.seconds || 3600) / 60);
    model.value = app.model || '';
    title.textContent = `New episode · ${app.title || app.name}`;
    task.placeholder = `Describe what to run with ${app.title || app.name}…`;
    authorityArea.replaceChildren(appAuthorityPanel(app, { editable: true }));
    showHosts(defaultHost, 'App default');
    renderAppCards();
  }

  function renderAppCards() {
    if (!appsArea) return;
    appsArea.replaceChildren();
    for (const a of apps) {
      const card = document.createElement('label');
      card.className = 'draft-app-card' + (selectedApp?.name === a.name ? ' is-selected' : '');
      const input = document.createElement('input');
      input.type = 'radio';
      input.name = 'draft-app-choice';
      input.value = a.name;
      input.checked = selectedApp?.name === a.name;
      input.addEventListener('change', () => chooseApp(a));
      const body = document.createElement('div');
      body.className = 'draft-app-card-body';
      const head = document.createElement('div');
      head.className = 'draft-app-card-head';
      head.append(makeAppGlyph(16), text('strong', a.title || a.name));
      const ver = text('span', `v${a.version || 1}`);
      ver.className = 'draft-app-ver mono';
      head.append(ver);
      body.append(head);
      if (a.summary) {
        const sum = text('small', a.summary);
        sum.className = 'draft-app-sum';
        body.append(sum);
      }
      const meta = text('div', `${hosts[a.agent] || a.agent || 'Claude Code'} · ${Math.round((a.seconds || 3600) / 60)} min${a.repoKind ? ' · ' + a.repoKind : ''}`);
      meta.className = 'draft-app-meta mono';
      body.append(meta);
      card.append(input, body);
      appsArea.append(card);
    }
  }

  function syncModeTabs() {
    if (!modeTabs) return;
    const hasApps = apps.length > 0;
    const hasPresets = catalog.length > 0;
    modeTabs.hidden = !hasApps;
    if (modeAppCount) modeAppCount.textContent = hasApps ? ` (${apps.length})` : '';
    if (modeAppBtn) {
      modeAppBtn.setAttribute('aria-selected', String(mode === 'app'));
      modeAppBtn.disabled = !hasApps;
    }
    if (modePresetBtn) {
      modePresetBtn.setAttribute('aria-selected', String(mode === 'preset'));
      modePresetBtn.hidden = !hasPresets;
    }
    if (appsFieldset) appsFieldset.hidden = mode !== 'app';
    if (presetsFieldset) presetsFieldset.hidden = mode !== 'preset';
  }

  function setMode(nextMode, preferredAppName = '') {
    if (nextMode === 'app' && apps.length > 0) {
      mode = 'app';
      syncModeTabs();
      const target = (preferredAppName && apps.find(a => a.name === preferredAppName)) || selectedApp || apps[0];
      chooseApp(target);
      return;
    }
    if (catalog.length > 0) {
      mode = 'preset';
      syncModeTabs();
      title.textContent = 'New episode';
      task.placeholder = DEFAULT_TASK_PLACEHOLDER;
      if (!preset) preset = catalog[0];
      showPresetRepos();
      showPresets(preset);
      return;
    }
    if (apps.length > 0) {
      mode = 'app';
      syncModeTabs();
      chooseApp(selectedApp || apps[0]);
    }
  }

  function syncComposeButton() {
    if (!openBtn) return;
    openBtn.hidden = !(catalog.length > 0 || apps.length > 0);
  }

  function edit() {
    form.hidden = false;
    review.hidden = true;
    title.textContent = mode === 'app' && selectedApp ? `New episode · ${selectedApp.title || selectedApp.name}` : 'New episode';
    task.focus();
  }

  modeAppBtn?.addEventListener('click', () => setMode('app'));
  modePresetBtn?.addEventListener('click', () => setMode('preset'));

  if (catalog.length > 0) {
    showPresetRepos();
    showPresets(preset);
  }
  syncModeTabs();
  syncComposeButton();

  if (openBtn) {
    openBtn.onclick = () => {
      edit();
      if (mode === 'app' && apps.length > 0) setMode('app', selectedApp?.name || '');
      else if (catalog.length > 0) setMode('preset');
      dialog.showModal();
    };
  }
  byId('draft-close').onclick = () => dialog.close();

  form.onsubmit = event => {
    event.preventDefault();
    const promptText = task.value.trim();
    if (!promptText) { task.setCustomValidity('Enter a task for this episode.'); task.reportValidity(); return; }
    const seconds = Math.round(Number(ttl.value) * 60);
    if (!Number.isSafeInteger(seconds) || seconds < 1) { ttl.setCustomValidity('Choose a valid session lifetime.'); ttl.reportValidity(); return; }

    form.hidden = true;
    review.hidden = false;
    const chosenModel = model.value.trim();

    if (mode === 'app' && selectedApp) {
      title.textContent = `Review app episode · ${selectedApp.title || selectedApp.name}`;
      const repoObj = selectedAppRepo || availableRepos()[0] || { repo: 'workspace', base: 'main', commit: 'HEAD' };
      const grants = normalizedAppGrants(selectedApp);
      const summary = text('dl', '');
      for (const [label, value] of [
        ['Application', `${selectedApp.title || selectedApp.name} (${selectedApp.name} v${selectedApp.version || 1})`],
        ['Launch status', selectedApp.launchable ? 'Published (launchable via World)' : 'Read-only preview (direct app launching lands in Row 274 M2)'],
        ['Repository', repoObj.repo],
        ['Base', `${repoObj.base} @ ${repoObj.commit || 'HEAD'}`],
        ['Agent', `${hosts[host] || host} · ${chosenModel || 'Host default'}`],
        ['Lifetime', `${seconds} seconds`],
        ...(selectedApp.mode ? [['Mode', selectedApp.mode]] : []),
      ]) {
        summary.append(text('dt', label), text('dd', value));
      }

      const scriptText = buildAppLaunchScript(selectedApp, repoObj, host, chosenModel, seconds, promptText, grants);
      const cmdBox = document.createElement('div');
      cmdBox.className = 'draft-launch-box';
      const cmdHead = text('h3', 'Attended terminal launch command');
      const cmdPre = text('pre', scriptText);
      cmdPre.className = 'draft-launch-pre';
      cmdBox.append(cmdHead, cmdPre);

      const actions = document.createElement('div');
      actions.className = 'draft-review-actions';

      const previewBtn = text('button', 'Open in App Mode preview →');
      previewBtn.type = 'button';
      previewBtn.className = 'draft-primary';
      previewBtn.onclick = () => {
        const appName = selectedApp.name;
        dialog.close();
        edit();
        window.__worldOpenAppPreview?.(appName, openBtn);
      };

      const copyBtn = text('button', 'Copy launch command');
      copyBtn.type = 'button';
      copyBtn.onclick = () => {
        navigator.clipboard?.writeText?.(scriptText)?.then(() => {
          copyBtn.textContent = 'Copied launch command ✓';
          setTimeout(() => { copyBtn.textContent = 'Copy launch command'; }, 2200);
        });
      };

      const pinBtn = text('button', 'Pin draft card on Heads');
      pinBtn.type = 'button';
      pinBtn.onclick = () => {
        if (typeof window.__worldPinDraft === 'function') {
          const pinned = window.__worldPinDraft(repoObj.commit || '', `World app: ${selectedApp.name} — ${promptText.split('\n')[0]}`);
          if (pinned) {
            dialog.close();
            edit();
            return;
          }
        }
        pinBtn.textContent = 'Base commit not in visible window';
      };

      const editButton = text('button', 'Edit draft');
      editButton.type = 'button';
      editButton.onclick = edit;
      actions.append(previewBtn, copyBtn, pinBtn, editButton);

      const note = text('p', selectedApp.launchable
        ? 'Minting a session token is a human-attended act: paste the ailang-worldd command above in a Studio / Herdr pane (then approve with your passkey in Needs you), or open App Mode preview.'
        : 'Preview confirmation (no host mutation): open this app in full-screen App Mode preview now, or copy the ailang-worldd command above to run it in an attended Studio / Herdr terminal.');
      note.className = 'draft-note';

      review.replaceChildren(
        text('h2', promptText),
        summary,
        appAuthorityPanel(selectedApp, { editable: false }),
        cmdBox,
        note,
        actions
      );
      title.focus();
      byId('draft-review').parentElement.scrollTop = 0;
      return;
    }

    if (!preset) return;
    title.textContent = 'Review & launch episode';
    const summary = text('dl', '');
    for (const [label, value] of [['Repository', preset.repo], ['Base', preset.base + ' @ ' + (preset.commit || 'HEAD')], ['Preset', preset.name], ['Agent', (hosts[host] || host) + ' · ' + (chosenModel || 'Host default')], ['Lifetime', seconds + ' seconds'], ['Exec profile', preset.profile || 'None']]) {
      summary.append(text('dt', label), text('dd', value));
    }
    const scriptText = buildLaunchScript(preset, host, chosenModel, seconds, promptText);
    const cmdBox = document.createElement('div');
    cmdBox.className = 'draft-launch-box';
    const cmdHead = text('h3', 'Attended terminal launch command');
    const cmdPre = text('pre', scriptText);
    cmdPre.className = 'draft-launch-pre';
    cmdBox.append(cmdHead, cmdPre);

    const actions = document.createElement('div');
    actions.className = 'draft-review-actions';
    const copyBtn = text('button', 'Copy launch command');
    copyBtn.type = 'button';
    copyBtn.className = 'draft-primary';
    copyBtn.onclick = () => {
      navigator.clipboard?.writeText?.(scriptText)?.then(() => {
        copyBtn.textContent = 'Copied launch command ✓';
        setTimeout(() => { copyBtn.textContent = 'Copy launch command'; }, 2200);
      });
    };
    const pinBtn = text('button', 'Pin draft card on Heads');
    pinBtn.type = 'button';
    pinBtn.onclick = () => {
      if (typeof window.__worldPinDraft === 'function') {
        const pinned = window.__worldPinDraft(preset.commit || '', promptText.split('\n')[0]);
        if (pinned) {
          dialog.close();
          edit();
          return;
        }
      }
      pinBtn.textContent = 'Base commit not in visible window';
    };
    const editButton = text('button', 'Edit draft');
    editButton.type = 'button';
    editButton.onclick = edit;
    actions.append(copyBtn, pinBtn, editButton);

    const note = text('p', 'Minting a session token is a human-attended act: paste the launch command in a Studio / Herdr pane (then approve with your passkey in Needs you), or pin the draft on Heads.');
    note.className = 'draft-note';
    review.replaceChildren(text('h2', promptText), summary, consent(preset), cmdBox, note, actions);
    title.focus();
    byId('draft-review').parentElement.scrollTop = 0;
  };

  task.oninput = () => task.setCustomValidity('');
  ttl.oninput = () => ttl.setCustomValidity('');

  window.WorldComposer = {
    setApps(list, repos) {
      apps = Array.isArray(list) ? list : [];
      if (Array.isArray(repos)) modelRepos = repos;
      if (selectedApp) {
        selectedApp = apps.find(a => a.name === selectedApp.name) || apps[0] || null;
      } else if (apps.length) {
        selectedApp = apps[0];
      }
      if (!catalog.length && apps.length) mode = 'app';
      syncModeTabs();
      syncComposeButton();
      if (mode === 'app' && selectedApp && dialog.open && !form.hidden) {
        renderAppCards();
      }
    },
    open({ mode: reqMode, appName, task: reqTask, inputs: reqInputs } = {}) {
      edit();
      if (reqMode === 'app' || appName) {
        setMode('app', appName || '');
      } else if (reqMode === 'preset') {
        setMode('preset');
      } else if (catalog.length) {
        setMode('preset');
      } else if (apps.length) {
        setMode('app');
      }
      const safeInputs = Array.isArray(reqInputs)
        ? reqInputs.map(s => String(s || '').trim()).filter((s, i, arr) => s && arr.indexOf(s) === i)
        : [];
      let finalTask = typeof reqTask === 'string' ? reqTask : '';
      if (safeInputs.length && !finalTask.includes('Inputs:')) {
        const inputsLine = `Inputs: ${safeInputs.join(', ')}`;
        finalTask = finalTask ? `${finalTask}\n${inputsLine}` : inputsLine;
      }
      if (finalTask || typeof reqTask === 'string') {
        task.value = finalTask;
        task.setCustomValidity('');
      }
      if (!dialog.open) dialog.showModal();
    },
    openApp(appName, opts = {}) {
      this.open({ mode: 'app', appName, task: opts?.task, inputs: opts?.inputs });
    },
    openForApp(appName, opts = {}) {
      this.open({ mode: 'app', appName, task: opts?.task, inputs: opts?.inputs });
    },
    openPreset() {
      this.open({ mode: 'preset' });
    },
  };

  if (typeof window.__worldAppsSnapshot === 'function') {
    const snap = window.__worldAppsSnapshot();
    if (snap?.apps?.length) window.WorldComposer.setApps(snap.apps, snap.repos);
  }
})();
