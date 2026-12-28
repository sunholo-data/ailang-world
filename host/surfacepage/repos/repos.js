(function () {
  const resourcesEl = document.getElementById('resources');
  const directoryEl = document.getElementById('directory');
  const schedulesEl = document.getElementById('schedules');
  const presetsEl = document.getElementById('presets');
  const profilesEl = document.getElementById('profiles');
  const statusEl = document.getElementById('status');
  const refreshBtn = document.getElementById('refresh');
  const presetFilterEl = document.getElementById('preset-filter');
  const presetSortEl = document.getElementById('preset-sort');
  const presetFocusBannerEl = document.getElementById('preset-focus-banner');

  const repoFilterEl = document.getElementById('repo-filter');
  const shortcuts = document.getElementById('repo-shortcuts');
  const views = document.getElementById('repo-views');
  for (const button of views.children) {
    button.addEventListener('click', () => {
      for (const choice of views.children) {
        const selected = choice === button;
        choice.setAttribute('aria-pressed', String(selected));
        document.getElementById(choice.getAttribute('aria-controls')).hidden = !selected;
      }
    });
  }

  function allowanceRank(preset, allowances) {
    const allowance = allowances.get(preset.name);
    return allowance ? (allowance.stale ? 0 : 1) : 2;
  }

  // Keep each repository together, ranked by its most urgent preset.
  function summarizeRepos(presets, allowances) {
    const repos = new Map();
    for (const p of presets) {
      const summary = repos.get(p.repo) || { count: 0, rank: 2, stale: 0 };
      const rank = allowanceRank(p, allowances);
      summary.count++;
      summary.rank = Math.min(summary.rank, rank);
      if (rank === 0) summary.stale++;
      repos.set(p.repo, summary);
    }
    return repos;
  }

  function compareRepos(repos, a, b) {
    return repos.get(a).rank - repos.get(b).rank || cmpStr(a, b) ||
      String(a).localeCompare(String(b));
  }

  function updateRepoFilter(presets, allowances) {
    const previous = repoFilterEl.value;
    const repos = summarizeRepos(presets, allowances);
    const names = Array.from(repos.keys()).filter(Boolean);
    repoFilterEl.textContent = '';
    const all = el('option', '', 'All repositories (' + names.length + ')');
    all.value = '';
    repoFilterEl.appendChild(all);
    for (const repo of names.sort((a, b) => compareRepos(repos, a, b))) {
      const { count, rank, stale } = repos.get(repo);
      const status = stale ? ' · ' + stale + ' stale' : rank === 1 ? ' · active' : '';
      const option = el('option', '', repo + ' (' + count + ')' + status);
      option.value = repo;
      repoFilterEl.appendChild(option);
    }
    repoFilterEl.value = repos.has(previous) ? previous : '';

    shortcuts.textContent = '';
    shortcuts.hidden = names.length < 2;
    if (!shortcuts.hidden) {
      for (const option of repoFilterEl.childNodes) {
        const button = el('button', '', option.textContent);
        button.type = 'button';
        button.value = option.value;
        button.addEventListener('click', () => {
          repoFilterEl.value = button.value;
          selectRepo();
        });
        shortcuts.appendChild(button);
      }
    }
    syncShortcuts();
  }

  function syncShortcuts() {
    for (const button of shortcuts.childNodes) {
      const selected = button.value === repoFilterEl.value;
      button.setAttribute('aria-pressed', String(selected));
      if (selected) {
        // Reveal the choice without scrolling the page vertically.
        const offset = button.offsetLeft;
        if (offset < shortcuts.scrollLeft) shortcuts.scrollLeft = offset;
        else if (offset + button.offsetWidth > shortcuts.scrollLeft + shortcuts.clientWidth) {
          shortcuts.scrollLeft = offset + button.offsetWidth - shortcuts.clientWidth;
        }
      }
    }
  }

  function selectRepo() {
    syncShortcuts();
    rerenderLastPresets();
  }

  function cmpStr(a, b) {
    return String(a || '').localeCompare(String(b || ''), undefined, { sensitivity: 'base' });
  }

  function getFocusedPresetFromLocation() {
    if (typeof location === 'undefined' || !location || typeof location.search !== 'string') {
      return '';
    }
    try {
      const v = new URLSearchParams(location.search).get('preset');
      return v ? v.trim() : '';
    } catch (_) {
      return '';
    }
  }

  function wantsAutoGrantFromLocation() {
    if (typeof location === 'undefined' || !location || typeof location.search !== 'string') {
      return false;
    }
    try {
      return new URLSearchParams(location.search).get('grant') === '1';
    } catch (_) {
      return false;
    }
  }

  function isWorldAppWebView() {
    return typeof navigator !== 'undefined' && /WorldApp\//.test(String(navigator.userAgent || ''));
  }

  let autoGrantHandled = false;
  let browserGrantPollTimer = null;

  function sortPresets(presets, allowanceByPreset, sortMode) {
    const mode = sortMode || 'alpha';
    const list = Array.isArray(presets) ? presets.slice() : [];
    const byPreset = allowanceByPreset instanceof Map ? allowanceByPreset : new Map();
    const priority = mode === 'priority' ? summarizeRepos(list, byPreset) : null;
    const statusRank = (p) => allowanceRank(p, byPreset);
    list.sort((a, b) => {
      if (priority) {
        const diff = compareRepos(priority, a.repo, b.repo);
        if (diff) return diff;
      }
      if (priority || mode === 'status') {
        const diff = statusRank(a) - statusRank(b);
        if (diff !== 0) return diff;
        return cmpStr(a && a.name, b && b.name);
      }
      if (mode === 'repo') {
        const diff = cmpStr(a && a.repo, b && b.repo);
        if (diff !== 0) return diff;
        return cmpStr(a && a.name, b && b.name);
      }
      return cmpStr(a && a.name, b && b.name);
    });
    return list;
  }

  function filterPresets(presets, query) {
    const list = Array.isArray(presets) ? presets : [];
    const q = String(query || '').trim().toLowerCase();
    if (!q) return list.slice();
    return list.filter((p) => {
      if (!p) return false;
      const fields = [p.name, p.repo, p.agent, p.profile];
      for (const f of fields) {
        if (f && String(f).toLowerCase().includes(q)) return true;
      }
      return false;
    });
  }

  function sortProfiles(profiles) {
    const list = Array.isArray(profiles) ? profiles.slice() : [];
    list.sort((a, b) => cmpStr(a && a.project, b && b.project));
    return list;
  }

  let focusedPreset = getFocusedPresetFromLocation();
  let hasScrolledToFocused = false;
  let lastPresetsState = null;

  function renderFocusBanner(name) {
    if (!presetFocusBannerEl) return;
    presetFocusBannerEl.textContent = '';
    if (!name) {
      presetFocusBannerEl.hidden = true;
      return;
    }
    presetFocusBannerEl.hidden = false;
    presetFocusBannerEl.appendChild(el('span', '', 'Showing preset: ' + name));
    const clearBtn = el('button', 'preset-focus-clear', 'Clear');
    clearBtn.type = 'button';
    clearBtn.addEventListener('click', () => {
      focusedPreset = '';
      renderFocusBanner('');
      if (typeof history !== 'undefined' && history && typeof history.replaceState === 'function' && typeof location !== 'undefined' && location) {
        try {
          const url = new URL(location.href);
          url.searchParams.delete('preset');
          history.replaceState(null, '', url.pathname + url.search + url.hash);
        } catch (_) {}
      }
      if (lastPresetsState) {
        renderPresets(
          lastPresetsState.presets,
          lastPresetsState.profileByName,
          lastPresetsState.allowanceByPreset,
          lastPresetsState.passkeyGroup
        );
      }
    });
    presetFocusBannerEl.appendChild(clearBtn);
  }

  function isDomNode(v) {
    if (!v || typeof v !== 'object') return false;
    if (typeof Node !== 'undefined' && v instanceof Node) return true;
    return typeof v.nodeType === 'number';
  }

  function appendContent(n, content) {
    if (content === undefined || content === null) return;
    if (Array.isArray(content)) {
      for (const item of content) {
        appendContent(n, item);
      }
      return;
    }
    if (isDomNode(content)) {
      n.appendChild(content);
      return;
    }
    n.appendChild(document.createTextNode(String(content)));
  }

  function el(tag, cls, content) {
    const n = document.createElement(tag);
    if (typeof cls === 'string') {
      if (cls) n.className = cls;
    } else if (cls && typeof cls === 'object') {
      if (cls.className) n.className = cls.className;
      if (cls.text !== undefined && cls.text !== null) {
        n.textContent = String(cls.text);
      }
    }
    if (content !== undefined && content !== null) {
      if (Array.isArray(content) || isDomNode(content)) {
        appendContent(n, content);
      } else {
        n.textContent = String(content);
      }
    }
    return n;
  }

  function badgeClass(status) {
    if (status === 'loaded' || status === 'active') return 'pill ok';
    if (status === 'excluded') return 'pill err';
    return 'pill warn';
  }

  function b64u(buf) {
    let s = '';
    for (const b of new Uint8Array(buf)) s += String.fromCharCode(b);
    return btoa(s).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
  }

  function unb64u(s) {
    return Uint8Array.from(atob(s.replace(/-/g, '+').replace(/_/g, '/')), (c) => c.charCodeAt(0));
  }

  function unhex(s) {
    return Uint8Array.from(s.match(/../g), (x) => parseInt(x, 16));
  }

  function assertionJSON(c) {
    return {
      id: c.id,
      rawId: b64u(c.rawId),
      type: c.type,
      response: {
        clientDataJSON: b64u(c.response.clientDataJSON),
        authenticatorData: b64u(c.response.authenticatorData),
        signature: b64u(c.response.signature),
        userHandle: c.response.userHandle ? b64u(c.response.userHandle) : null,
      },
    };
  }

  // Browsers refuse passkeys on an IP-address origin: link to the same page on localhost.
  function renderPasskeyOriginBanner(loc) {
    const banner = document.getElementById('passkey-origin-banner');
    if (!banner || !loc) return;
    const show = ['127.0.0.1', '[::1]', '::1'].includes(loc.hostname);
    banner.hidden = !show;
    banner.textContent = '';
    if (!show) return;
    const link = el('a', 'inline-link', 'Open this page on localhost');
    link.href = 'http://localhost' + (loc.port ? ':' + loc.port : '') + loc.pathname + (loc.search || '') + (loc.hash || '');
    appendContent(banner, ['Passkeys need localhost and do not work at ' + loc.hostname + '. ', link]);
  }

  function requestAllowanceAssertion(passkeyGroup, hash) {
    return navigator.credentials.get({
      publicKey: {
        challenge: hash,
        rpId: location.hostname,
        allowCredentials: passkeyGroup.allow.map((a) => ({ type: 'public-key', id: unb64u(a) })),
        userVerification: 'required',
        timeout: 120000,
      },
    });
  }

  async function recordAllowanceGrant(presetName, prep, cred) {
    statusEl.textContent = 'Recording standing allowance…';
    const grantRes = await fetch('/surface/allowances', {
      method: 'POST',
      credentials: 'omit',
      cache: 'no-store',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ v: 1, action: 'grant', challenge: prep.challenge, webauthn: assertionJSON(cred) }),
    });
    const granted = await grantRes.json();
    if (!grantRes.ok) {
      throw new Error(granted.reason || ('HTTP ' + grantRes.status));
    }
    await load();
    const tail = wantsAutoGrantFromLocation() ? ' — you can return to World.app' : '';
    statusEl.textContent = 'Granted standing allowance ' + granted.allowance_id + ' for ' + presetName + ' (' + granted.approved_by + ')' + tail;
  }

  async function prepareAllowanceChallenge(presetName) {
    const prepRes = await fetch('/surface/allowances', {
      method: 'POST',
      credentials: 'omit',
      cache: 'no-store',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ v: 1, action: 'prepare', preset: presetName, max_per_day: 10, valid_days: 30 }),
    });
    const prep = await prepRes.json();
    if (!prepRes.ok) {
      throw new Error(prep.reason || ('HTTP ' + prepRes.status));
    }
    const msg = new Uint8Array(90);
    msg.set(new TextEncoder().encode('world-approval/v1'), 0);
    msg.set(unhex(prep.digest), 18);
    msg.set(unhex(prep.challenge), 50);
    new DataView(msg.buffer).setBigUint64(82, BigInt(prep.expires_at));
    const hash = new Uint8Array(await crypto.subtle.digest('SHA-256', msg));
    return { prep, hash };
  }

  async function prepareAllowanceForConfirm(presetName, passkeyGroup, btn, row) {
    btn.disabled = true;
    statusEl.textContent = 'Preparing Touch ID confirmation for ' + presetName + '…';
    try {
      const { prep, hash } = await prepareAllowanceChallenge(presetName);
      offerPasskeyConfirm(presetName, passkeyGroup, prep, hash, btn, row);
    } catch (err) {
      statusEl.textContent = 'Allowance prepare failed: ' + (err && err.message ? err.message : String(err));
      btn.disabled = false;
    }
  }

  function handoffAllowanceGrantToBrowser(presetName, btn) {
    btn.disabled = true;
    statusEl.textContent = 'Opened Touch ID confirmation in your browser for ' + presetName + ' — waiting for completion…';
    const handoff = location.origin + '/surface/repos?preset=' + encodeURIComponent(presetName) + '&grant=1&world_open_browser=1';
    location.href = handoff;
    if (browserGrantPollTimer) {
      clearInterval(browserGrantPollTimer);
      browserGrantPollTimer = null;
    }
    let attempts = 0;
    browserGrantPollTimer = setInterval(async () => {
      attempts++;
      try {
        const res = await fetch('/surface/allowances.json', { cache: 'no-store', credentials: 'omit' });
        if (res && res.ok) {
          const data = await res.json();
          const found = (data.allowances || []).find((a) => a.preset_name === presetName && !a.stale);
          if (found) {
            clearInterval(browserGrantPollTimer);
            browserGrantPollTimer = null;
            await load();
            statusEl.textContent = 'Granted standing allowance ' + found.allowance_id + ' for ' + presetName + ' (' + found.approved_by + ')';
            return;
          }
        }
      } catch (_) {}
      if (attempts >= 60) {
        clearInterval(browserGrantPollTimer);
        browserGrantPollTimer = null;
        btn.disabled = false;
        statusEl.textContent = 'Timed out waiting for browser Touch ID confirmation for ' + presetName + '. Click Grant allowance to try again.';
      }
    }, 1500);
  }

  // A slow prepare outlives the click's user activation, and the browser then answers
  // NotAllowedError. Keep the prepared challenge and ask for one fresh click, whose handler calls
  // credentials.get() before it awaits anything. The daemon refuses a challenge that has expired
  // by then, and startOver brings the Grant button back.
  function offerPasskeyConfirm(presetName, passkeyGroup, prep, hash, btn, row) {
    const confirmBtn = el('button', '', 'Confirm with Touch ID');
    confirmBtn.type = 'button';
    const ask = 'Click “Confirm with Touch ID” to grant the allowance for ' + presetName;
    const startOver = (text) => {
      confirmBtn.hidden = true;
      btn.hidden = false;
      btn.disabled = false;
      statusEl.textContent = text;
    };
    const stallHintFor = (preset) =>
      'Waiting for Touch ID… If no prompt appeared (unsigned World.app does not support passkeys yet), open ' +
      location.origin + '/surface/repos in Safari/Chrome, or run: ailang-worldd allowance grant --preset ' + preset;

    confirmBtn.addEventListener('click', async () => {
      confirmBtn.disabled = true;
      let stallTimer = null;
      try {
        const pending = requestAllowanceAssertion(passkeyGroup, hash);
        statusEl.textContent = 'Waiting for passkey to grant allowance for ' + presetName + '…';
        stallTimer = setTimeout(() => {
          statusEl.textContent = stallHintFor(presetName);
          confirmBtn.disabled = false;
        }, 5000);
        const cred = await pending;
        if (stallTimer) clearTimeout(stallTimer);
        await recordAllowanceGrant(presetName, prep, cred);
      } catch (err) {
        if (stallTimer) clearTimeout(stallTimer);
        if (err && err.name === 'NotAllowedError') {
          confirmBtn.disabled = false;
          statusEl.textContent = ask;
          return;
        }
        startOver('Allowance grant failed: ' + (err && err.message ? err.message : String(err)));
      }
    });
    btn.hidden = true;
    row.appendChild(confirmBtn);
    statusEl.textContent = ask;
  }

  async function grantAllowanceWithPasskey(presetName, passkeyGroup, btn, row) {
    if (isWorldAppWebView()) {
      handoffAllowanceGrantToBrowser(presetName, btn);
      return;
    }
    btn.disabled = true;
    statusEl.textContent = 'Preparing allowance for ' + presetName + '…';
    try {
      const { prep, hash } = await prepareAllowanceChallenge(presetName);

      statusEl.textContent = 'Waiting for passkey to grant allowance for ' + presetName + '…';
      let stallTimer = setTimeout(() => {
        statusEl.textContent =
          'Waiting for Touch ID… If no prompt appeared (unsigned World.app does not support passkeys yet), open ' +
          location.origin + '/surface/repos in Safari/Chrome, or run: ailang-worldd allowance grant --preset ' + presetName;
      }, 5000);
      let cred;
      try {
        cred = await requestAllowanceAssertion(passkeyGroup, hash);
      } catch (err) {
        clearTimeout(stallTimer);
        if (!err || err.name !== 'NotAllowedError') throw err;
        offerPasskeyConfirm(presetName, passkeyGroup, prep, hash, btn, row);
        return;
      }
      clearTimeout(stallTimer);
      await recordAllowanceGrant(presetName, prep, cred);
    } catch (err) {
      statusEl.textContent = 'Allowance grant failed: ' + (err && err.message ? err.message : String(err));
      btn.disabled = false;
    }
  }

  async function revokeAllowance(allowanceId, presetName, btn) {
    btn.disabled = true;
    statusEl.textContent = 'Revoking allowance for ' + presetName + '…';
    try {
      const res = await fetch('/surface/allowances', {
        method: 'POST',
        credentials: 'omit',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ v: 1, action: 'revoke', id: allowanceId, reason: 'revoked from /surface/repos' }),
      });
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.reason || ('HTTP ' + res.status));
      }
      await load();
      statusEl.textContent = 'Revoked standing allowance ' + allowanceId + ' for ' + presetName;
    } catch (err) {
      statusEl.textContent = 'Allowance revoke failed: ' + (err && err.message ? err.message : String(err));
      btn.disabled = false;
    }
  }

  const expandedRepos = new Set();

  function appendRepoGroup(repo, summary, group, searching) {
    const details = el('details', 'repo-group');
    const heading = el('summary', '', repo || 'Unspecified repository');
    const { count, stale, rank } = summary;
    heading.appendChild(el('span', 'meta', count + (count === 1 ? ' preset' : ' presets')));
    const status = stale ? stale + ' stale' : rank === 1 ? 'Active allowance' : 'No allowance';
    heading.appendChild(el('span', stale ? 'pill err' : 'pill', status));
    if (group.hasError) heading.appendChild(el('span', 'pill err', 'Preset error'));
    details.appendChild(heading);
    details.appendChild(group.cards);

    const reveal = searching || group.focused || group.hasError || stale > 0;
    details.open = reveal || expandedRepos.has(repo);
    if (!reveal) {
      details.addEventListener('toggle', () => {
        if (details.open) expandedRepos.add(repo);
        else expandedRepos.delete(repo);
      });
    }
    presetsEl.appendChild(details);
  }

  function renderPresets(presets, profileByName, allowanceByPreset, passkeyGroup, opts) {
    const options = opts || {};
    const filterQuery = options.filter !== undefined
      ? String(options.filter)
      : (presetFilterEl && typeof presetFilterEl.value === 'string' ? presetFilterEl.value : '');
    const sortMode = options.sort !== undefined
      ? String(options.sort)
      : (presetSortEl && typeof presetSortEl.value === 'string' && presetSortEl.value ? presetSortEl.value : 'alpha');
    const highlightName = options.focusedPreset !== undefined
      ? String(options.focusedPreset || '').trim()
      : focusedPreset;

    if (!lastPresetsState || lastPresetsState.presets !== presets ||
        lastPresetsState.allowanceByPreset !== allowanceByPreset) {
      updateRepoFilter(presets, allowanceByPreset);
    }
    lastPresetsState = { presets, profileByName, allowanceByPreset, passkeyGroup };
    renderFocusBanner(highlightName);

    presetsEl.textContent = '';
    if (!presets.length) {
      presetsEl.appendChild(el('div', 'status', 'No presets configured. Run ailang-worldd preset init ...'));
      return;
    }
    const repo = repoFilterEl.value;
    const scoped = repo ? presets.filter((p) => p.repo === repo) : presets;
    const visible = sortPresets(filterPresets(scoped, filterQuery), allowanceByPreset, sortMode);
    if (!visible.length) {
      presetsEl.appendChild(el('div', 'status', 'No presets match "' + filterQuery.trim() + '".'));
      return;
    }
    // Global preset sorts and single-repository views keep a flat grid.
    const summaries = sortMode === 'priority' || sortMode === 'repo'
      ? summarizeRepos(visible, allowanceByPreset) : null;
    const groups = new Map();
    let highlightedCard = null;
    for (const p of visible) {
      const isMatch = Boolean(highlightName && p.name && p.name.toLowerCase() === highlightName.toLowerCase());
      const card = el('div', isMatch ? 'card is-highlighted' : 'card');
      if (p.name && typeof card.setAttribute === 'function') {
        card.setAttribute('data-preset', p.name);
      }
      if (isMatch) highlightedCard = card;
      const top = el('div', 'row');
      top.appendChild(el('span', 'title', p.name));
      const pills = el('div', 'pills');
      if (p.agent) pills.appendChild(el('span', 'pill', p.agent));
      if (p.mode) pills.appendChild(el('span', 'pill', p.mode));
      const prof = p.profile ? profileByName.get(p.profile) : null;
      if (p.profile) {
        const st = prof ? prof.probe_status : 'missing';
        pills.appendChild(el('span', badgeClass(st), p.profile + ': ' + st));
      }
      const al = allowanceByPreset.get(p.name);
      if (al) {
        const exp = new Date(al.expires_at * 1000).toISOString().slice(0, 10);
        if (al.stale) {
          pills.appendChild(el('span', 'pill err', 'STALE' + (al.stale_reason ? ' (' + al.stale_reason + ')' : '')));
        } else {
          pills.appendChild(el('span', 'pill ok', 'allowance: ' + al.draws_today + '/' + al.max_per_day + ' today · exp ' + exp));
        }
      }
      top.appendChild(pills);
      card.appendChild(top);

      if (p.error) {
        card.appendChild(el('div', 'pill err', p.error));
      } else {
        card.appendChild(el('div', 'meta', (p.repo || '') + (p.base ? ' · base ' + p.base : '') + ' · ' + p.grants_count + ' grants'));
        const alRow = el('div', 'row');
        if (al) {
          if (al.stale) {
            alRow.appendChild(el('div', 'meta stale-warn', 'STALE allowance ' + al.allowance_id + ' (' + (al.stale_reason || 'binding changed') + ') — Revoke & Re-grant (Passkey)'));
            const revBtn = el('button', 'btn-warn', 'Revoke stale allowance');
            revBtn.type = 'button';
            revBtn.addEventListener('click', () => { revokeAllowance(al.allowance_id, p.name, revBtn); });
            alRow.appendChild(revBtn);
          } else {
            alRow.appendChild(el('div', 'meta', 'Standing allowance ' + al.allowance_id + ' · approved by ' + al.approved_by));
            const revBtn = el('button', '', 'Revoke allowance');
            revBtn.type = 'button';
            revBtn.addEventListener('click', () => { revokeAllowance(al.allowance_id, p.name, revBtn); });
            alRow.appendChild(revBtn);
          }
        } else if (passkeyGroup) {
          alRow.appendChild(el('div', 'meta', 'No active standing allowance (max 10/day · 30d)'));
          const grantBtn = el('button', '', 'Grant allowance (Passkey)');
          grantBtn.type = 'button';
          grantBtn.addEventListener('click', () => { grantAllowanceWithPasskey(p.name, passkeyGroup, grantBtn, alRow); });
          alRow.appendChild(grantBtn);
          if (highlightName && p.name === highlightName && wantsAutoGrantFromLocation() && !isWorldAppWebView() && !autoGrantHandled) {
            autoGrantHandled = true;
            prepareAllowanceForConfirm(p.name, passkeyGroup, grantBtn, alRow);
          }
        } else {
          alRow.appendChild(el('div', 'meta', 'No active standing allowance · enroll a passkey for this origin or run ailang-worldd allowance grant --preset ' + p.name));
        }
        card.appendChild(alRow);
        const cmdText = 'ailang-worldd episode start <ep> --preset ' + p.name + ' --task <file> --launch';
        const cmdRow = el('div', 'row');
        const cmdBox = el('div', 'cmd', cmdText);
        cmdBox.style.flex = '1';
        const copyBtn = el('button', '', 'Copy');
        copyBtn.type = 'button';
        copyBtn.addEventListener('click', () => {
          if (navigator.clipboard) navigator.clipboard.writeText(cmdText);
          copyBtn.textContent = 'Copied';
          setTimeout(() => { copyBtn.textContent = 'Copy'; }, 1200);
        });
        cmdRow.appendChild(cmdBox);
        cmdRow.appendChild(copyBtn);
        card.appendChild(cmdRow);
      }
      if (summaries && summaries.size > 1) {
        if (!groups.has(p.repo)) groups.set(p.repo, { cards: el('div', 'grid') });
        const group = groups.get(p.repo);
        group.cards.appendChild(card);
        if (isMatch) group.focused = true;
        if (p.error) group.hasError = true;
      } else {
        presetsEl.appendChild(card);
      }
    }
    for (const [name, group] of groups) {
      appendRepoGroup(name, summaries.get(name), group, Boolean(filterQuery.trim()));
    }
    if (highlightedCard && !hasScrolledToFocused) {
      hasScrolledToFocused = true;
      if (typeof highlightedCard.scrollIntoView === 'function') {
        highlightedCard.scrollIntoView({ behavior: 'smooth', block: 'center' });
      }
    }
  }

  function renderProfiles(profiles) {
    profilesEl.textContent = '';
    if (!profiles.length) {
      profilesEl.appendChild(el('div', 'status', 'No exec profiles configured. Run ailang-worldd profile init ...'));
      return;
    }
    for (const pr of sortProfiles(profiles)) {
      const card = el('div', 'card');
      const top = el('div', 'row');
      top.appendChild(el('span', 'title', pr.project));
      const pills = el('div', 'pills');
      pills.appendChild(el('span', badgeClass(pr.state), pr.state));
      pills.appendChild(el('span', badgeClass(pr.probe_status), pr.probe_status));
      if (pr.check) {
        const judged = pr.check === 'ok' || pr.check === 'review';
        const cls = pr.check === 'ok' ? 'pill ok' : pr.check === 'review' ? 'pill err' : 'pill';
        const notice = judged && !pr.check_loaded ? ' · checked file on disk is not the loaded profile' : '';
        pills.appendChild(el('span', cls, pr.check + notice));
      }
      top.appendChild(pills);
      card.appendChild(top);

      if (pr.error) {
        card.appendChild(el('div', 'pill err', pr.error));
      } else {
        card.appendChild(el('div', 'meta', 'root: ' + (pr.root || '.') + (pr.digest ? ' · ' + pr.digest.slice(0, 19) : '')));
        if (pr.commands && pr.commands.length) {
          const cmds = el('div', 'pills');
          for (const c of pr.commands) cmds.appendChild(el('span', 'pill', c));
          card.appendChild(cmds);
        }
      }
      if (pr.exclude_reason) {
        card.appendChild(el('div', 'meta', 'Excluded: ' + pr.exclude_reason));
      }
      for (const finding of pr.findings || []) {
        const path = finding.path ? ' · ' + finding.path : '';
        card.appendChild(el('div', 'meta', finding.code + ' · commands: ' + finding.commands.join(', ') +
          ' · presets: ' + finding.presets.join(', ') + path));
      }
      profilesEl.appendChild(card);
    }
  }

  function fmtBytes(n) {
    const v = Number(n) || 0;
    if (v >= 1073741824) return (v / 1073741824).toFixed(2) + ' GiB';
    if (v >= 1048576) return (v / 1048576).toFixed(1) + ' MiB';
    if (v >= 1024) return (v / 1024).toFixed(1) + ' KiB';
    return v + ' B';
  }

  function renderResources(data) {
    if (!resourcesEl) return;
    resourcesEl.textContent = '';
    if (!data || !Array.isArray(data.buckets)) {
      resourcesEl.appendChild(el('div', 'card', [
        el('div', 'meta', 'System resource telemetry unavailable.'),
      ]));
      return;
    }
    const warnings = Array.isArray(data.warnings) ? data.warnings : [];
    const summaryCard = el('div', 'card', [
      el('div', 'row', [
        el('div', 'title', 'World Storage · ' + fmtBytes(data.total_bytes) + (data.truncated ? '+' : '')),
        el('span', warnings.length ? 'pill warn' : 'pill ok', warnings.length ? warnings.length + ' warning' + (warnings.length === 1 ? '' : 's') : 'healthy'),
      ]),
    ]);
    const bucketPills = el('div', 'pills');
    for (const b of data.buckets) {
      const countText = b.entry_count ? ' (' + b.entry_count + ')' : '';
      bucketPills.appendChild(el('span', 'pill', b.label + ': ' + fmtBytes(b.bytes) + countText));
    }
    summaryCard.appendChild(bucketPills);
    for (const w of warnings) {
      summaryCard.appendChild(el('div', 'meta', '⚠ ' + w));
    }
    resourcesEl.appendChild(summaryCard);

    if (data.daemon) {
      const d = data.daemon;
      const runtimeCard = el('div', 'card', [
        el('div', 'row', [
          el('div', 'title', 'Daemon Runtime'),
          el('span', 'pill ok', 'heap ' + fmtBytes(d.heap_alloc_bytes)),
        ]),
        el('div', 'pills', [
          el('span', 'pill', 'sys ' + fmtBytes(d.sys_bytes)),
          el('span', 'pill', (d.goroutines || 0) + ' goroutines'),
          el('span', 'pill', 'uptime ' + Math.floor((d.uptime_s || 0) / 60) + 'm'),
        ]),
      ]);
      resourcesEl.appendChild(runtimeCard);
    }

    if (Array.isArray(data.top_worktrees) && data.top_worktrees.length > 0) {
      const wtCard = el('div', 'card', [
        el('div', 'title', 'Largest Episode Worktrees'),
      ]);
      const wtPills = el('div', 'pills');
      for (const wt of data.top_worktrees) {
        wtPills.appendChild(el('span', 'pill', wt.name + ' · ' + fmtBytes(wt.bytes)));
      }
      wtCard.appendChild(wtPills);
      resourcesEl.appendChild(wtCard);
    }

    const uiErrors = Array.isArray(data.recent_ui_errors) ? data.recent_ui_errors : [];
    const errCard = el('div', 'card', [
      el('div', 'row', [
        el('div', 'title', 'Recent UI & Surface Errors'),
        el('span', uiErrors.length ? 'pill warn' : 'pill ok', uiErrors.length ? uiErrors.length + ' recent' : '0 errors'),
      ]),
    ]);
    if (uiErrors.length === 0) {
      errCard.appendChild(el('div', 'meta', 'No recent 4xx/5xx Surface refusals or browser errors.'));
    } else {
      for (const e of uiErrors.slice(0, 8)) {
        const prefix = '[' + (e.source || 'ui') + (e.status ? ' ' + e.status : '') + '] ' + (e.path || '');
        errCard.appendChild(el('div', 'meta', prefix.trim() + ': ' + (e.message || '')));
      }
    }
    resourcesEl.appendChild(errCard);
  }

  function renderDirectory(data) {
    if (!directoryEl) return;
    directoryEl.textContent = '';
    if (!data) {
      const card = el('div', 'card');
      card.appendChild(el('div', 'meta', 'Directory catalog unavailable.'));
      directoryEl.appendChild(card);
      return;
    }

    const apps = Array.isArray(data.apps) ? data.apps : [];
    const connectors = Array.isArray(data.connectors) ? data.connectors : [];
    const packages = Array.isArray(data.packages) ? data.packages : [];
    const pkgsTruncated = Boolean(data.truncated && data.truncated.packages);

    // 1. Installed World Apps
    const appsCard = el('div', 'card');
    const appsHead = el('div', 'row');
    appsHead.appendChild(el('span', 'title', 'Installed Apps'));
    appsHead.appendChild(el('span', apps.length ? 'pill ok' : 'pill', apps.length + ' installed'));
    appsCard.appendChild(appsHead);
    if (!apps.length) {
      const appsLink = el('a', 'inline-link', '/surface#apps');
      appsLink.href = '/surface#apps';
      appsCard.appendChild(el('div', 'meta', [
        'No published World Apps installed. Built-in workbenches (Assistant, Docparse, and AgentQ) are available on ',
        appsLink,
        '.',
      ]));
    } else {
      for (const app of apps) {
        const item = el('div', 'item');
        const row = el('div', 'row');
        row.appendChild(el('span', 'item-name', app.title || app.name));
        const pills = el('div', 'pills');
        if (app.version) pills.appendChild(el('span', 'pill', 'v' + app.version));
        if (app.state) pills.appendChild(el('span', app.launchable ? 'pill ok' : 'pill', app.state));
        if (app.agent) pills.appendChild(el('span', 'pill', app.agent));
        if (app.mode) pills.appendChild(el('span', 'pill', app.mode));
        row.appendChild(pills);
        item.appendChild(row);
        if (app.description) {
          item.appendChild(el('div', 'meta', app.description));
        }
        const metaParts = [];
        if (app.name && app.title && app.title !== app.name) metaParts.push(app.name);
        if (app.inputs_summary) metaParts.push('inputs: ' + app.inputs_summary);
        if (app.outputs_summary) metaParts.push('outputs: ' + app.outputs_summary);
        if (metaParts.length) {
          item.appendChild(el('div', 'meta', metaParts.join(' · ')));
        }
        appsCard.appendChild(item);
      }
    }
    directoryEl.appendChild(appsCard);

    // 2. Active MCP Connectors
    const connCard = el('div', 'card');
    const connHead = el('div', 'row');
    connHead.appendChild(el('span', 'title', 'Active MCP Connectors'));
    connHead.appendChild(el('span', connectors.length ? 'pill ok' : 'pill', connectors.length + ' configured'));
    connCard.appendChild(connHead);
    if (!connectors.length) {
      connCard.appendChild(el('div', 'meta', 'No MCP connectors configured.'));
    } else {
      for (const conn of connectors) {
        const item = el('div', 'item');
        const row = el('div', 'row');
        row.appendChild(el('span', 'item-name', conn.name));
        const pills = el('div', 'pills');
        if (conn.transport) pills.appendChild(el('span', 'pill', conn.transport));
        if (conn.command_summary && conn.command_summary !== conn.transport) {
          pills.appendChild(el('span', 'pill', conn.command_summary));
        }
        pills.appendChild(el('span', 'pill ok', (conn.tool_count || 0) + ' tools'));
        row.appendChild(pills);
        item.appendChild(row);
        if (Array.isArray(conn.tools) && conn.tools.length) {
          const toolPills = el('div', 'pills');
          for (const t of conn.tools) {
            toolPills.appendChild(el('span', 'pill', t));
          }
          item.appendChild(toolPills);
        }
        connCard.appendChild(item);
      }
    }
    directoryEl.appendChild(connCard);

    // 3. Reusable AILANG Packages
    const pkgCard = el('div', 'card');
    const pkgHead = el('div', 'row');
    pkgHead.appendChild(el('span', 'title', 'Reusable AILANG Packages'));
    pkgHead.appendChild(el('span', packages.length ? 'pill ok' : 'pill', packages.length + (pkgsTruncated ? '+' : '') + ' packages'));
    pkgCard.appendChild(pkgHead);
    if (!packages.length) {
      pkgCard.appendChild(el('div', 'meta', 'No cached AILANG packages configured.'));
    } else {
      for (const pkg of packages) {
        const item = el('div', 'item');
        const row = el('div', 'row');
        row.appendChild(el('span', 'item-name', pkg.name));
        if (pkg.version) {
          const pills = el('div', 'pills');
          pills.appendChild(el('span', 'pill', 'v' + pkg.version));
          row.appendChild(pills);
        }
        item.appendChild(row);
        if (pkg.description) {
          item.appendChild(el('div', 'meta', pkg.description));
        }
        pkgCard.appendChild(item);
      }
    }
    directoryEl.appendChild(pkgCard);
  }

  async function mutateSchedule(payload, label, btn) {
    btn.disabled = true;
    statusEl.textContent = label + '…';
    try {
      const res = await fetch('/surface/schedules', {
        method: 'POST',
        credentials: 'omit',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      });
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.reason || ('HTTP ' + res.status));
      }
      await load();
      statusEl.textContent = label + ' succeeded';
    } catch (err) {
      statusEl.textContent = label + ' failed: ' + (err && err.message ? err.message : String(err));
      btn.disabled = false;
    }
  }

  function fmtQuotaWindow(label, runs, maxRuns, cost, maxCost) {
    const r = Number(runs) || 0;
    const mr = Number(maxRuns) || 0;
    const c = Number(cost) || 0;
    const mc = Number(maxCost) || 0;
    let out = label + ': ' + (mr > 0 ? r + '/' + mr : String(r));
    if (mc > 0) {
      out += ' · $' + c.toFixed(2) + '/$' + mc.toFixed(2);
    } else if (c > 0) {
      out += ' · $' + c.toFixed(2);
    }
    return out;
  }

  function fmtTrigger(spec) {
    if (!spec) return '';
    if (spec.trigger_kind === 'cron') return 'cron: ' + (spec.cron_expr || '');
    if (spec.trigger_kind === 'interval') return 'every ' + (spec.every_seconds || 0) + 's';
    if (spec.trigger_kind === 'event') return 'event: ' + (spec.event_source || '');
    return spec.trigger_kind || '';
  }

  function renderSchedules(schedules) {
    if (!schedulesEl) return;
    schedulesEl.textContent = '';
    if (!schedules.length) {
      const card = el('div', 'card');
      card.appendChild(el('div', 'meta', 'No standing schedules configured. Add one with ailang-worldd schedule add ...'));
      schedulesEl.appendChild(card);
      return;
    }
    for (const s of schedules) {
      const spec = s.spec || {};
      const usage = s.usage || {};
      const quotas = spec.quotas || {};
      const breaker = s.breaker || {};

      const card = el('div', 'card');
      const top = el('div', 'row');
      top.appendChild(el('span', 'title', spec.name || spec.id || 'schedule'));
      const pills = el('div', 'pills');
      if (spec.preset) pills.appendChild(el('span', 'pill', spec.preset));
      const trig = fmtTrigger(spec);
      if (trig) pills.appendChild(el('span', 'pill', trig));
      if (spec.allow_autonomous) pills.appendChild(el('span', 'pill ok', 'autonomous'));
      if (s.paused) {
        const label = breaker.paused ? 'breaker paused' : 'paused';
        pills.appendChild(el('span', breaker.paused ? 'pill err' : 'pill warn', label));
      } else if (s.active_episode) {
        pills.appendChild(el('span', 'pill ok', 'running'));
      } else {
        pills.appendChild(el('span', 'pill ok', 'active'));
      }
      top.appendChild(pills);
      card.appendChild(top);

      const reasonText = s.pause_reason || breaker.pause_reason || '';
      if (reasonText) {
        card.appendChild(el('div', 'meta', 'Status: ' + reasonText));
      }

      const qDaily = quotas.daily || {};
      const qWeekly = quotas.weekly || {};
      const qMonthly = quotas.monthly || {};
      const usagePills = el('div', 'pills');
      usagePills.appendChild(el('span', 'pill', fmtQuotaWindow('Today', usage.daily_runs, qDaily.max_runs, usage.daily_cost_usd, qDaily.max_cost_usd)));
      usagePills.appendChild(el('span', 'pill', fmtQuotaWindow('Week', usage.weekly_runs, qWeekly.max_runs, usage.weekly_cost_usd, qWeekly.max_cost_usd)));
      usagePills.appendChild(el('span', 'pill', fmtQuotaWindow('Month', usage.monthly_runs, qMonthly.max_runs, usage.monthly_cost_usd, qMonthly.max_cost_usd)));
      card.appendChild(usagePills);

      const metaParts = [];
      if (spec.id) metaParts.push('id: ' + spec.id);
      if (s.next_run_at_unix > 0) {
        metaParts.push('next: ' + new Date(s.next_run_at_unix * 1000).toISOString().replace('.000Z', 'Z'));
      }
      if (s.last_outcome) metaParts.push('last: ' + s.last_outcome);
      if (s.active_episode) metaParts.push('episode: ' + s.active_episode);
      if (metaParts.length) {
        card.appendChild(el('div', 'meta', metaParts.join(' · ')));
      }

      const actions = el('div', 'row');
      const btnGroup = el('div', 'pills');
      const toggleBtn = el('button', '', s.paused ? 'Resume' : 'Pause');
      toggleBtn.type = 'button';
      toggleBtn.addEventListener('click', () => {
        mutateSchedule(
          { v: 1, action: s.paused ? 'resume' : 'pause', id: spec.id },
          (s.paused ? 'Resuming ' : 'Pausing ') + spec.id,
          toggleBtn
        );
      });
      btnGroup.appendChild(toggleBtn);

      const runBtn = el('button', '', 'Run now');
      runBtn.type = 'button';
      runBtn.addEventListener('click', () => {
        mutateSchedule(
          { v: 1, action: 'run-now', id: spec.id },
          'Launching ' + spec.id,
          runBtn
        );
      });
      btnGroup.appendChild(runBtn);

      const rmBtn = el('button', '', 'Remove');
      rmBtn.type = 'button';
      rmBtn.addEventListener('click', () => {
        mutateSchedule(
          { v: 1, action: 'remove', id: spec.id },
          'Removing ' + spec.id,
          rmBtn
        );
      });
      btnGroup.appendChild(rmBtn);

      actions.appendChild(btnGroup);
      card.appendChild(actions);
      schedulesEl.appendChild(card);
    }
  }

  async function load() {
    statusEl.textContent = 'Loading…';
    try {
      const [presRes, profRes, alRes, resRes, dirRes, schedRes] = await Promise.all([
        fetch('/surface/presets.json', { cache: 'no-store', credentials: 'omit' }),
        fetch('/surface/profiles.json', { cache: 'no-store', credentials: 'omit' }),
        fetch('/surface/allowances.json', { cache: 'no-store', credentials: 'omit' }),
        fetch('/surface/resources.json', { cache: 'no-store', credentials: 'omit' }),
        fetch('/surface/directory.json', { cache: 'no-store', credentials: 'omit' }),
        fetch('/surface/schedules.json', { cache: 'no-store', credentials: 'omit' }),
      ]);
      if (!presRes.ok || !profRes.ok) {
        throw new Error('HTTP ' + presRes.status + '/' + profRes.status);
      }
      const [presData, profData] = await Promise.all([presRes.json(), profRes.json()]);
      const alData = alRes.ok ? await alRes.json() : { allowances: [], passkeys: [] };
      const resData = resRes.ok ? await resRes.json() : null;
      const dirData = dirRes.ok ? await dirRes.json() : null;
      const schedData = schedRes.ok ? await schedRes.json() : { schedules: [] };
      const profiles = profData.profiles || [];
      const presets = presData.presets || [];
      const allowances = alData.allowances || [];
      const schedules = schedData.schedules || [];
      const passkeyGroup = (alData.passkeys || []).find((g) => g.origin === location.origin) || null;
      const byName = new Map();
      for (const pr of profiles) {
        if (pr.state === 'active') byName.set(pr.project, pr);
      }
      const allowanceByPreset = new Map();
      for (const a of allowances) {
        allowanceByPreset.set(a.preset_name, a);
      }
      renderResources(resData);
      renderDirectory(dirData);
      renderSchedules(schedules);
      renderPresets(presets, byName, allowanceByPreset, passkeyGroup);
      renderProfiles(profiles);
      const staleCount = allowances.filter((a) => a.stale).length;
      const staleSuffix = staleCount > 0 ? ' (' + staleCount + ' stale)' : '';
      statusEl.textContent = schedules.length + ' schedules · ' + presets.length + ' presets · ' + allowances.length + ' active allowances' + staleSuffix + ' · ' + profiles.length + ' profiles';
    } catch (err) {
      statusEl.textContent = 'Error: ' + err.message;
    }
  }

  globalThis.WorldReposPage = {
    el,
    sortPresets,
    filterPresets,
    sortProfiles,
    getFocusedPresetFromLocation,
    renderResources,
    renderDirectory,
    renderSchedules,
    renderPresets,
    renderProfiles,
    renderPasskeyOriginBanner,
  };
  if (typeof location !== 'undefined') renderPasskeyOriginBanner(location);

  function rerenderLastPresets() {
    if (!lastPresetsState) return;
    renderPresets(
      lastPresetsState.presets,
      lastPresetsState.profileByName,
      lastPresetsState.allowanceByPreset,
      lastPresetsState.passkeyGroup
    );
  }

  repoFilterEl.addEventListener('change', selectRepo);
  if (presetFilterEl) presetFilterEl.addEventListener('input', rerenderLastPresets);
  if (presetSortEl) presetSortEl.addEventListener('change', rerenderLastPresets);
  if (refreshBtn) refreshBtn.addEventListener('click', load);
  if (typeof window !== 'undefined' && typeof fetch === 'function' && presetsEl && profilesEl) {
    load();
  }
})();
