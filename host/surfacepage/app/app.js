// World: the surface app (row 188 N2b). The approved v3 working copy, ported onto live data: it
// renders GET /surface/model.json and GET /surface/stack.json (N1's world/surface-model/v1 and
// world/surface-stack/v1), following POST /agui/ from the model's cursor. A field the records do not hold stays absent and
// shows as an honest gap. The data adapters, the layout maths and the brane card are pure and
// exported for node, as /surface/surface.js's seams are; the address grammar and the stored
// look are those seams (window.WorldSurface).
(() => {
  'use strict';
  if (typeof window !== 'undefined' && typeof window.addEventListener === 'function' && typeof fetch === 'function') {
    let lastClientErr = '', lastClientErrAt = 0;
    const reportClientErr = (kind, msg) => {
      const text = String(msg || '').trim().slice(0, 300);
      if (!text) return;
      const now = Date.now();
      if (text === lastClientErr && now - lastClientErrAt < 5000) return;
      lastClientErr = text; lastClientErrAt = now;
      try {
        const path = (typeof location !== 'undefined' && location.pathname) ? location.pathname : '/surface';
        fetch('/surface/client-error', {
          method: 'POST', credentials: 'omit', cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ kind, path, message: text }),
        }).catch(() => {});
      } catch (_) {}
    };
    window.addEventListener('error', (ev) => reportClientErr('error', (ev && ev.message) || 'script error'));
    window.addEventListener('unhandledrejection', (ev) => {
      const r = ev && ev.reason;
      reportClientErr('unhandledrejection', (r && r.message) ? r.message : String(r || 'unhandled rejection'));
    });
  }
  const esc = s => String(s == null ? '' : s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
  const MON = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  const DOW = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
  const pad = n => String(n).padStart(2, '0');
  const hm = iso => { if (iso == null) return ''; const d = new Date(iso); return Number.isFinite(+d) ? pad(d.getUTCHours()) + ':' + pad(d.getUTCMinutes()) : ''; };
  const dayOf = iso => { if (iso == null) return ''; const d = new Date(iso); return Number.isFinite(+d) ? d.getUTCDate() + ' ' + MON[d.getUTCMonth()] : ''; };
  const exactOf = iso => dayOf(iso) ? dayOf(iso) + ' ' + hm(iso) + ' UTC' : 'Time unrecorded';
  const lastRunLabel = run => run ? (run.failed ? 'Last run failed' : 'Last run finished') : '';
  const lastRunDetail = run => run ? lastRunLabel(run) + ' · ' + exactOf(run.endedAt) : '';
  function mergeFileSummary(node) {
    const n = node.landedFileCount;
    if (!Number.isSafeInteger(n) || n < 0) return '';
    if (n === 0) return 'No file changes in merge';
    return n + (n === 1 ? ' file changed in merge' : ' files changed in merge');
  }
  const prettyModel = m => (m || '').split('-').filter(Boolean).reduce((a, w, i, all) => {
    if (/^\d+$/.test(w) && /^\d+$/.test(all[i - 1] || '')) return a + '.' + w;
    const word = /^gpt$/i.test(w) ? 'GPT' : /^\d/.test(w) ? w : w[0].toUpperCase() + w.slice(1);
    return a + (a ? ' ' : '') + word;
  }, '');
  const cap = s => s ? s[0].toUpperCase() + s.slice(1) : '';
  const agentLine = n => { if (!n.model) return ''; const m = prettyModel(n.model); return m.toLowerCase().startsWith(String(n.agent || '').toLowerCase()) ? m : `${cap(n.agent)} · ${m}`; };
  // PR titles carry rig bookkeeping ("(through World, w189c)", "— made through World (w190)"): keep what was done.
  const cleanTitle = t => String(t || '').replace(/`/g, '')
    .replace(/\s*[—–-]\s*(?:made|built) (?:through|inside) World\b.*$/i, '')
    .replace(/\s*\([^()]*\b(?:through World|made through World|built inside World|attended|trial w\d)[^()]*\)/gi, '')
    .replace(/\s+:/g, ':').replace(/\s{2,}/g, ' ').trim();
  const shortTitle = (t, max = 44) => { const c = cleanTitle(t); if (c.length <= max) return c; const cut = c.slice(0, max); return cut.slice(0, Math.max(cut.lastIndexOf(' '), max - 10)).replace(/[\s,;:—–-]+$/, '') + '…'; };
  const summaryOf = n => String(n.summary || '').replace(/\s+-\s+/g, ' ').replace(/\s{2,}/g, ' ').trim();
  // A lane's label: its name and, for a row whose name is not already "row N", the row.
  const rowLabel = (name, row) => row && name !== 'row ' + row ? `${name} · row ${row}` : String(name || '');
  // A shared world's lane: "shared" in v1, "<repo>:brane:shared" in follow mode (row 220 M4).
  const isSharedKey = k => k === 'shared' || /^[a-z][a-z0-9-]*:brane:shared$/.test(String(k == null ? '' : k));

  // ---------- Glyphs (one shape per brane; colour from the data) ----------
  const CLIP = { square: 'none', triangle: 'polygon(50% 4%, 100% 96%, 0 96%)', diamond: 'polygon(50% 0, 100% 50%, 50% 100%, 0 50%)',
    hexagon: 'polygon(25% 4%, 75% 4%, 100% 50%, 75% 96%, 25% 96%, 0 50%)', pentagon: 'polygon(50% 0, 100% 38%, 81% 100%, 19% 100%, 0 38%)',
    star: 'polygon(50% 0, 62% 35%, 99% 36%, 69% 58%, 80% 95%, 50% 73%, 20% 95%, 31% 58%, 1% 36%, 38% 35%)' };
  const SHARED_INK = '#526677';
  function gl(shape, colour, size, extra = '') {
    if (!shape) return `<span class="g" style="width:${size - 2}px;height:${size - 2}px;border-radius:50%;background:#8496a5;margin:1px;${extra}"></span>`;
    if (shape === 'circle') return `<span class="g" style="width:${size}px;height:${size}px;border-radius:50%;border:2px solid ${colour || SHARED_INK};${extra}"></span>`;
    return `<span class="g" style="width:${size}px;height:${size}px;background:${colour};clip-path:${CLIP[shape] || 'none'};border-radius:${shape === 'square' ? '2px' : '0'};${extra}"></span>`;
  }

  const RECORD_LABEL = {
    'github-merge': 'GitHub merge', 'shared-commit': 'Shared commit',
    episode: 'World episode', draft: 'World draft', step: 'Work step',
    app: 'World app', 'app-run': 'App run',
  };
  const mergeGlyph = (size, timeline = false) => `<svg class="g merge-glyph" viewBox="0 0 16 16" width="${size}" height="${size}" aria-hidden="true" focusable="false"${timeline ? ' style="color:var(--text)"' : ''}>
      <path d="M2 4h3c3 0 3 4 6 4h3M2 12h3c3 0 3-4 6-4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
    </svg>`;

  // ---------- Time axis: one slot per instant, shared by both views ----------
  const BREAK_H = 72;                           // longer quiet gaps are drawn as an axis break, not as empty weeks
  const LEVELS = [{ name: 'Close', G: 84, P: 0 }, { name: 'Steps', G: 50, P: 0 }, { name: 'Hours', G: 14, P: 16 }, { name: 'Days', G: 3, P: 6 }, { name: 'Weeks', G: 0, P: 2.4 }];
  const breakAt = (TT, i) => i > 0 && (TT[i] - TT[i - 1]) / 3.6e6 > BREAK_H;
  // levelXs blends evenly spaced instants into elapsed time as you zoom out.
  function levelXs(TT, presentIndex = TT.length - 1, undated = false) {
    const NS = TT.length - 1;
    return LEVELS.map(L => {
      const xs = [220];
      for (let i = 1; i <= NS; i++) {
        const dth = (TT[i] - TT[i - 1]) / 3.6e6;
        const gap = (undated && i === 1) || breakAt(TT, i) ? Math.max(L.G, 64) : i === presentIndex ? Math.max(L.G * 1.44, dth * L.P, 28) : Math.max(L.G, dth * L.P);
        xs.push(xs[i - 1] + gap);
      }
      return xs;
    });
  }
  // blendXS is the x of every point at zoom u, between two levels.
  function blendXS(LX, u) { const k = Math.min(LX.length - 2, Math.floor(u)), f = u - k; return LX[k].map((x, i) => x + (LX[k + 1][i] - x) * f); }

  function timeAxis(nodes, now) {
    const entries = nodes.map(n => [n, n.draft ? NaN : Date.parse(n.at)]);
    const times = entries.map(([, t]) => t).filter(Number.isFinite);
    const measured = Date.parse(now);
    const nowKnown = Number.isFinite(measured);
    const TNOW = nowKnown ? measured : times.reduce((latest, time) => Math.max(latest, time), -Infinity);
    const present = Number.isFinite(TNOW) ? TNOW : 0;
    const TT = [...new Set([...times, present])].sort((a, b) => a - b);
    const undated = entries.some(([n, t]) => !n.draft && !Number.isFinite(t));
    // Undated states get one slot outside recorded history. Its ordering key
    // is synthetic and never shown as a timestamp. Local drafts sit at now.
    if (undated) TT.unshift(TT[0] - 1);
    const indexes = new Map(TT.map((t, i) => [t, i]));
    const presentIndex = indexes.get(present);
    const timeIndex = new Map(entries.map(([n, t]) => [n.id, n.draft ? presentIndex : indexes.get(t) ?? 0]));
    const LX = levelXs(TT, presentIndex, undated);
    return { TT, LX, timeIndex, undated, nowKnown, dated: nowKnown || times.length > 0, presentIndex, TNOW:present, NOW_D:new Date(present), NS:TT.length - 1 };
  }

  // ---------- Canvas geometry (fluid desktop width × 936 height; mobile <= 700px) ----------
  const DESIGN_H = 936;
  const DESKTOP_PL = 262;
  const NOW_GAP = 22;
  const NOW_W = 302;
  const NOW_MARGIN = 14;
  const DESKTOP_RIGHT_RAIL = NOW_GAP + NOW_W + NOW_MARGIN; // 338
  const MIN_DESKTOP_CW = 1200; // guarantees PW >= 600 on desktop
  const DEFAULT_CW = 1600;

  function computeTimelineGeometry(viewportWidth, viewportHeight = DESIGN_H, isNarrow = false, railCollapsed = false) {
    const w = Number.isFinite(viewportWidth) && viewportWidth > 0 ? viewportWidth : DEFAULT_CW;
    const h = Number.isFinite(viewportHeight) && viewportHeight > 0 ? viewportHeight : DESIGN_H;
    if (isNarrow) {
      const PL = Math.min(128, Math.round(w * 0.32));
      const PR = Math.max(PL + 1, Math.round(w));
      const PW = PR - PL;
      return { CW: PR, CH: DESIGN_H, PL, PR, PW, scale: 1, nowLeft: 0, nowWidth: 0, narrow: true };
    }
    const scale = Math.min(1, h / DESIGN_H, w / MIN_DESKTOP_CW);
    const CW = Math.max(MIN_DESKTOP_CW, Math.floor(w / scale));
    const PL = DESKTOP_PL;
    const rightSpace = railCollapsed ? 20 : DESKTOP_RIGHT_RAIL;
    const PR = CW - rightSpace;
    const PW = Math.max(1, PR - PL);
    return { CW, CH: DESIGN_H, PL, PR, PW, scale, nowLeft: PR + NOW_GAP, nowWidth: railCollapsed ? 0 : NOW_W, narrow: false, railCollapsed: Boolean(railCollapsed) };
  }

  let CW = DEFAULT_CW, PL = DESKTOP_PL, PR = DEFAULT_CW - DESKTOP_RIGHT_RAIL, PW = PR - PL;
  const TICK_T = 768, MINI_T = 818, MINI_H = 36, LEGEND_T = 892;

  const APP_TASK_RE = /(?:\bWorld app:\s*[A-Za-z0-9._-]+|\bapps\/[a-z0-9][a-z0-9-]{0,31}\/)/;
  function isAppState(s, lane) {
    if (!s) return false;
    if (lane?.apps || lane?.key === APPS_KEY) return true;
    if (s.app || s.appRun) return true;
    const text = [s.title, s.label, s.open?.label].filter(Boolean).join(' ');
    return APP_TASK_RE.test(text);
  }

  // projectHeadsModel filters and projects a v2 follow model for #heads so the street
  // defaults to genuinely active work + repo baselines instead of merged row-N history
  // and piles of expired open-episode bricks, while pinning live sessions to Now (Z=1).
  function projectHeadsModel(D, mode = 'current', { keepID = '', pendingEpisodes = new Set() } = {}) {
    if (!D || !Array.isArray(D.lanes) || D.schema !== 'world/surface-model/v2') {
      return { model: D, counts: countHeadCategories(D, pendingEpisodes) };
    }
    const counts = countHeadCategories(D, pendingEpisodes);
    const includeEnded = mode === 'ended' || mode === 'all';
    const includeMerged = mode === 'all';
    const appsOnly = mode === 'apps';
    const isActiveOpen = s => Boolean(
      s.open?.sessionLive || s.sessionLive ||
      s.open?.state === 'pr-open' || s.open?.state === 'push-failed' ||
      s.open?.state === 'pr-failed' || s.open?.state === 'ambiguous' ||
      (s.episode && pendingEpisodes.has(s.episode))
    );
    const pinLiveState = (s, canonicalLane) => {
      const pinnedLive = Boolean(s.open?.sessionLive || s.sessionLive);
      return pinnedLive && D.now
        ? { ...s, startedAt: s.at, at: D.now, rel: s.rel ? 'started ' + s.rel : s.rel, canonicalLane }
        : { ...s, canonicalLane };
    };
    const keepIds = new Set();
    const laneRewrites = new Map();
    const lanes = [];
    for (const lane of D.lanes) {
      if (appsOnly) {
        if (lane.apps || lane.key === APPS_KEY) {
          const states = lane.states || [];
          if (states.length) {
            lanes.push(lane);
            for (const s of states) keepIds.add(s.id);
          }
          continue;
        }
        if (lane.draft) {
          const draftAppStates = (lane.states || []).filter(s => isAppState(s, lane) || s.id === keepID);
          if (draftAppStates.length) {
            lanes.push({ ...lane, states: draftAppStates });
            for (const s of draftAppStates) keepIds.add(s.id);
          }
          continue;
        }
        const matched = (lane.states || []).filter(s => isAppState(s, lane) || s.id === keepID);
        if (!matched.length) continue;
        if (/:brane:open$/.test(lane.key)) {
          const liveOrActive = matched.filter(s => isActiveOpen(s) || s.id === keepID);
          const endedRest = matched.filter(s => !liveOrActive.includes(s));
          liveOrActive.forEach((s, idx) => {
            const pinnedLive = Boolean(s.open?.sessionLive || s.sessionLive);
            const projected = pinLiveState(s, lane.key);
            const key = idx === 0 ? lane.key : `${lane.key}~${s.episode || idx}`;
            if (key !== lane.key) laneRewrites.set(s.id, key);
            lanes.push({
              ...lane,
              key,
              name: pinnedLive ? 'Live app episode' : (s.open?.state === 'pr-open' ? 'Open app PR' : lane.name),
              colour: pinnedLive ? APP_INK : lane.colour,
              states: [projected],
            });
            keepIds.add(s.id);
          });
          if (endedRest.length) {
            const key = liveOrActive.length ? `${lane.key}~ended` : lane.key;
            lanes.push({
              ...lane,
              key,
              name: 'Ended app episodes',
              states: endedRest.map(s => ({ ...s, canonicalLane: lane.key })),
            });
            for (const s of endedRest) keepIds.add(s.id);
          }
          continue;
        }
        const projectedStates = matched.map(s => s.kind === 'open' ? pinLiveState(s, lane.key) : s);
        lanes.push({ ...lane, states: projectedStates });
        for (const s of projectedStates) keepIds.add(s.id);
        continue;
      }
      if (lane.draft) {
        lanes.push(lane);
        for (const s of lane.states || []) keepIds.add(s.id);
        continue;
      }
      if (isSharedKey(lane.key)) {
        const sharedStates = (lane.states || []).filter(s => includeMerged || s.kind === 'shared' || s.id === keepID);
        if (sharedStates.length) {
          lanes.push({ ...lane, states: sharedStates });
          for (const s of sharedStates) keepIds.add(s.id);
        }
        continue;
      }
      const laneHasKeep = Boolean(keepID && (lane.states || []).some(s => s.id === keepID));
      const openStates = (lane.states || []).filter(s => s.kind === 'open');
      const keptOpen = openStates.filter(s => isActiveOpen(s) || (includeEnded && s.open?.state === 'ended') || s.id === keepID);
      // Give each live/active open episode on the shared "open" lane its own stable track across all filter modes.
      if (keptOpen.length > 0 && /:brane:open$/.test(lane.key)) {
        const liveOrActive = keptOpen.filter(s => isActiveOpen(s) || s.id === keepID);
        const endedRest = keptOpen.filter(s => !liveOrActive.includes(s));
        liveOrActive.forEach((s, idx) => {
          const pinnedLive = Boolean(s.open?.sessionLive || s.sessionLive);
          const projected = pinLiveState(s, lane.key);
          const key = idx === 0 ? lane.key : `${lane.key}~${s.episode || idx}`;
          if (key !== lane.key) laneRewrites.set(s.id, key);
          lanes.push({
            ...lane,
            key,
            name: pinnedLive ? 'Live episode' : (s.open?.state === 'pr-open' ? 'Open PR' : lane.name),
            colour: pinnedLive ? '#2c7a7b' : lane.colour,
            states: [projected],
          });
          keepIds.add(s.id);
        });
        if (endedRest.length) {
          const key = liveOrActive.length ? `${lane.key}~ended` : lane.key;
          lanes.push({
            ...lane,
            key,
            name: 'Ended episodes',
            states: endedRest.map(s => ({ ...s, canonicalLane: lane.key })),
          });
          for (const s of endedRest) keepIds.add(s.id);
        }
        continue;
      }
      if (includeMerged) {
        const allStates = (lane.states || []).map(s => s.kind === 'open' ? pinLiveState(s, lane.key) : s);
        if (allStates.length) {
          lanes.push({ ...lane, states: allStates });
          for (const s of allStates) keepIds.add(s.id);
        }
        continue;
      }
      if (keptOpen.length > 0) {
        const projectedStates = keptOpen.map(s => pinLiveState(s, lane.key));
        lanes.push({ ...lane, states: projectedStates });
        for (const s of projectedStates) keepIds.add(s.id);
        continue;
      }
      if (laneHasKeep) {
        lanes.push(lane);
        for (const s of lane.states || []) keepIds.add(s.id);
      }
    }
    const links = (D.links || []).filter(k => keepIds.has(k.from) && keepIds.has(k.to));
    let nowEdge = D.nowEdge;
    if ((laneRewrites.size > 0 || appsOnly) && D.nowEdge?.open?.live) {
      nowEdge = {
        ...D.nowEdge,
        open: {
          ...D.nowEdge.open,
          live: D.nowEdge.open.live
            .filter(sess => !appsOnly || keepIds.has(sess.id))
            .map(sess => laneRewrites.has(sess.id) ? { ...sess, lane: laneRewrites.get(sess.id) } : sess),
        },
      };
    }
    return { model: { ...D, lanes, links, nowEdge }, counts };
  }

  function countHeadCategories(D, pendingEpisodes = new Set()) {
    let active = 0, ended = 0, mergedTracks = 0, baselines = 0, appEpisodes = 0, appPublished = 0;
    for (const lane of D?.lanes || []) {
      if (lane.draft) continue;
      if (lane.apps || lane.key === APPS_KEY) {
        appPublished += lane.published != null ? lane.published : (lane.catalog ? lane.catalog.length : (lane.states || []).filter(s => !s.appRun).length);
        continue;
      }
      if (isSharedKey(lane.key)) { baselines++; continue; }
      const states = lane.states || [];
      let laneHasOpen = false;
      for (const s of states) {
        if (isAppState(s, lane)) appEpisodes++;
        if (s.kind === 'open') {
          laneHasOpen = true;
          if (s.open?.sessionLive || s.sessionLive || s.open?.state === 'pr-open' ||
              s.open?.state === 'push-failed' || s.open?.state === 'pr-failed' ||
              s.open?.state === 'ambiguous' || (s.episode && pendingEpisodes.has(s.episode))) {
            active++;
          } else {
            ended++;
          }
        }
      }
      if (!laneHasOpen && states.length) mergedTracks++;
    }
    return { active, ended, mergedTracks, baselines, apps: appEpisodes + appPublished, appRuns: appEpisodes };
  }

  // ---------- Apps as a category (the Apps lane) ----------
  // APPS_KEY is the Apps lane: every published app at its publish time, and each episode that ran it
  // as an app run linked down to that episode ("ran on"). An episode does not yet record which app
  // launched it (row 274 M2 adds that), so a run is matched from the episode's task naming
  // "World app: <name>", and the link says it was matched.
  const APPS_KEY = 'apps:brane:apps';
  const APP_INK = '#0f766e';
  // The app mark: a 2×2 tile grid, so an app never reads as a commit or an episode step.
  const appGlyph = (size, colour = APP_INK) => `<svg class="g app-glyph" viewBox="0 0 16 16" width="${size}" height="${size}" aria-hidden="true" focusable="false"><rect x="1" y="1" width="6" height="6" rx="1.6" fill="${colour}"/><rect x="9" y="1" width="6" height="6" rx="1.6" fill="${colour}" opacity="0.55"/><rect x="1" y="9" width="6" height="6" rx="1.6" fill="${colour}" opacity="0.55"/><rect x="9" y="9" width="6" height="6" rx="1.6" fill="${colour}"/></svg>`;
  function withApps(D, apps) {
    const list = (Array.isArray(apps) ? apps : []).filter(a => a && a.name && (a.state === 'published' || a.state === 'published-local-differs'));
    if (!D || !Array.isArray(D.lanes) || !list.length) return D;
    const states = [], links = [], catalog = [];
    for (const a of list) {
      const title = a.title || a.name;
      const pub = { id: 'apps:app:' + a.name, kind: 'step', app: a.name, at: a.published_at, rank: 0, badge: 0,
        label: a.name, title: `${title} · ${a.name} v${a.version} published`, rel: '', appTitle: title, version: a.version };
      states.push(pub);
      const runs = [];
      const name = new RegExp('World app:\\s*' + a.name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '(?![\\w-])');
      for (const lane of D.lanes) for (const s of lane.states || []) {
        if (!s.episode || lane.apps) continue;
        const matchedApp = s.open?.appName === a.name || s.appName === a.name || name.test([s.title, s.label, s.open?.label].filter(Boolean).join(' '));
        if (!matchedApp) continue;
        const id = 'apps:run:' + s.id;
        states.push({ id, kind: 'step', app: a.name, appRun: true, at: s.startedAt || s.at, rank: s.rank, badge: 0,
          label: a.name, title: `${title} · ran as ${s.episode}`, rel: s.rel, ranAs: s.episode, appTitle: title });
        links.push({ from: pub.id, to: id }, { from: id, to: s.id, ran: true });
        runs.push({ id, nodeId: s.id, episode: s.episode, at: s.startedAt || s.at, rel: s.rel || '', live: Boolean(s.open?.sessionLive), status: s.open?.label || '' });
      }
      runs.sort((x, y) => String(y.at).localeCompare(String(x.at)));
      // What the app is, so it stays reachable from the lane head wherever the timeline is scrolled.
      catalog.push({ name: a.name, title, version: a.version, summary: a.summary || '', publishedAt: a.published_at || '', publishId: pub.id,
        agent: a.agent || '', mode: a.mode || '', repoKind: a.repo_kind || '', state: a.state || '',
        grants: (a.grants || []).map(g => g.effect).filter(Boolean),
        grantDetails: Array.isArray(a.grants) ? a.grants : [],
        views: Array.isArray(a.views) ? a.views : [],
        checks: a.checks || [], outputs: a.outputs || [], launchable: Boolean(a.launchable),
        launchPresets: Array.isArray(a.launch_presets) ? a.launch_presets : (Array.isArray(a.launchPresets) ? a.launchPresets : []),
        launchReason: a.launch_reason || a.launchReason || '',
        runs });
    }
    // The shelf leads with the apps used most recently (last run, else publish time).
    const lastUse = c => String((c.runs[0] && c.runs[0].at) || c.publishedAt || '');
    catalog.sort((x, y) => lastUse(y).localeCompare(lastUse(x)));
    const apps1 = { key: APPS_KEY, name: 'Apps', glyph: 'square', colour: APP_INK, apps: true, published: list.length, catalog, states };
    return { ...D, lanes: [apps1, ...D.lanes], links: [...(D.links || []), ...links] };
  }

  // appsCatalogOf normalizes installed & published apps together with matched runs from D.
  function appsCatalogOf(D, apps) {
    const laneCat = D?.lanes?.find(l => l.apps || l.key === APPS_KEY)?.catalog || [];
    const byName = new Map();
    for (const c of laneCat) {
      if (c && c.name) byName.set(c.name, { ...c, runs: Array.isArray(c.runs) ? c.runs : [] });
    }
    for (const a of (Array.isArray(apps) ? apps : [])) {
      if (!a || !a.name || a.valid === false || byName.has(a.name)) continue;
      const title = a.title || a.name;
      const runs = [];
      if (Array.isArray(D?.lanes)) {
        const re = new RegExp('World app:\\s*' + a.name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '(?![\\w-])');
        for (const lane of D.lanes) for (const s of lane.states || []) {
          if (!s.episode || lane.apps) continue;
          const matchedApp = s.open?.appName === a.name || s.appName === a.name || re.test([s.title, s.label, s.open?.label].filter(Boolean).join(' '));
          if (!matchedApp) continue;
          runs.push({ id: s.id, nodeId: s.id, episode: s.episode, at: s.startedAt || s.at, rel: s.rel || '', live: Boolean(s.open?.sessionLive), status: s.open?.label || '' });
        }
        runs.sort((x, y) => String(y.at).localeCompare(String(x.at)));
      }
      byName.set(a.name, {
        name: a.name,
        title,
        version: a.version || 1,
        summary: a.summary || '',
        publishedAt: a.published_at || '',
        publishId: 'apps:app:' + a.name,
        agent: a.agent || '',
        mode: a.mode || '',
        repoKind: a.repo_kind || '',
        state: a.state || 'local',
        grants: (a.grants || []).map(g => g.effect || g.Effect).filter(Boolean),
        grantDetails: Array.isArray(a.grants) ? a.grants : [],
        views: Array.isArray(a.views) ? a.views : [],
        checks: Array.isArray(a.checks) ? a.checks : [],
        outputs: Array.isArray(a.outputs) ? a.outputs : [],
        launchable: Boolean(a.launchable),
        launchPresets: Array.isArray(a.launch_presets) ? a.launch_presets : (Array.isArray(a.launchPresets) ? a.launchPresets : []),
        launchReason: a.launch_reason || a.launchReason || '',
        runs,
      });
    }
    const list = [...byName.values()];
    const lastUse = c => String((c.runs[0] && c.runs[0].at) || c.publishedAt || '');
    list.sort((x, y) => {
      const xl = x.runs.some(r => r.live) ? 1 : 0;
      const yl = y.runs.some(r => r.live) ? 1 : 0;
      if (xl !== yl) return yl - xl;
      return lastUse(y).localeCompare(lastUse(x)) || x.title.localeCompare(y.title);
    });
    return list;
  }

  function appStateBadgeHTML(c) {
    const liveCount = (c.runs || []).filter(r => r.live).length;
    if (liveCount > 0) {
      return `<span class="app-state-pill is-running"><i class="live-pulse" aria-hidden="true"></i>Running · ${liveCount}</span>`;
    }
    if (c.state === 'published' || c.state === 'published-local-differs') {
      return c.launchable
        ? '<span class="app-state-pill is-published">Published</span>'
        : '<span class="app-state-pill is-preview">Preview</span>';
    }
    return `<span class="app-state-pill is-local">${esc(c.state || 'Local')}</span>`;
  }

  // appsViewHTML renders the first-class Applications home view (#apps-space).
  function appsViewHTML(catalog, filter = 'all') {
    const list = Array.isArray(catalog) ? catalog : [];
    const runningList = list.filter(c => (c.runs || []).some(r => r.live));
    const publishedList = list.filter(c => c.state === 'published' || c.state === 'published-local-differs');
    const mode = filter === 'running' || filter === 'published' ? filter : 'all';
    const shown = mode === 'running' ? runningList : mode === 'published' ? publishedList : list;
    const pills = (xs, cls) => (xs || []).map(x => `<span class="app-card-pill${cls ? ' ' + cls : ''}">${esc(x)}</span>`).join('');
    const cards = shown.length ? `<div class="apps-grid">${shown.map(c => {
      const runs = c.runs || [];
      const lastRel = runs[0]?.rel || '';
      const runText = runs.length
        ? `${runs.length} run${runs.length === 1 ? '' : 's'}${lastRel ? ' · last ' + lastRel : ''}`
        : 'No runs yet';
      const recentRuns = runs.length
        ? `<div class="app-card-runs">${runs.slice(0, 2).map(r => `<button type="button" class="app-card-run-link" data-app-run="${esc(r.id)}">${r.live ? '<span class="tl-legend-live" aria-hidden="true"></span>' : '<span class="ap-dot" aria-hidden="true"></span>'}<span class="app-card-run-ep mono">${esc(r.episode)}</span><span class="app-card-run-rel">${esc(r.rel || r.status || '')}</span></button>`).join('')}</div>`
        : '';
      return `<article class="app-card${runs.some(r => r.live) ? ' is-running' : ''}" data-app-card="${esc(c.name)}" role="button" tabindex="0" aria-label="${esc(`Open ${c.title} full screen`)}">
        <div class="app-card-head">
          <span class="app-card-glyph">${appGlyph(24)}</span>
          <div class="app-card-titles">
            <h2 class="app-card-title">${esc(c.title)}</h2>
            <div class="app-card-sub mono">${esc(c.name)} · v${esc(String(c.version || 1))}${c.agent ? ' · ' + esc(c.agent) : ''}</div>
          </div>
          ${appStateBadgeHTML(c)}
        </div>
        ${c.summary ? `<p class="app-card-summary">${esc(c.summary)}</p>` : ''}
        <div class="app-card-specs">
          ${(c.grants || []).length ? `<div class="app-card-spec"><span class="app-card-k">May use</span><span class="app-card-v">${pills(c.grants, '')}</span></div>` : ''}
          ${(c.outputs || []).length ? `<div class="app-card-spec"><span class="app-card-k">Outputs</span><span class="app-card-v">${pills(c.outputs, 'mono')}</span></div>` : ''}
          ${(c.checks || []).length ? `<div class="app-card-spec"><span class="app-card-k">Checks</span><span class="app-card-v">${pills(c.checks, 'mono')}</span></div>` : ''}
        </div>
        ${recentRuns}
        <div class="app-card-foot">
          <span class="app-card-stat">${esc(runText)}</span>
          <div class="app-card-actions">
            <button type="button" class="app-card-launch-btn" data-app-launch="${esc(c.name)}">+ New run</button>
            <span class="app-card-open" aria-hidden="true">Open →</span>
          </div>
        </div>
      </article>`;
    }).join('')}</div>` : `<div class="apps-empty">
      <p>${mode === 'running' ? 'No app episodes are running right now.' : mode === 'published' ? 'No published applications yet.' : 'No World applications found in the catalog.'}</p>
      <div class="apps-empty-actions">
        ${mode !== 'all' && list.length ? `<button type="button" class="apps-empty-btn" data-apps-filter="all">Show all (${list.length})</button>` : ''}
        ${list.length ? '<button type="button" class="apps-new-btn" data-apps-launch-new="1">+ New app episode</button>' : ''}
      </div>
    </div>`;
    return `<div class="apps-view">
      <header class="apps-view-header">
        <div class="apps-view-heading">
          <h1>Applications</h1>
          <p class="apps-view-sub">Installed &amp; published World apps — hover to inspect, click to open full screen</p>
        </div>
        <div class="apps-view-controls">
          <div class="apps-filter-group" role="group" aria-label="Filter applications">
            <button type="button" class="apps-filter-btn" data-apps-filter="all" aria-pressed="${mode === 'all'}">All (${list.length})</button>
            <button type="button" class="apps-filter-btn" data-apps-filter="running" aria-pressed="${mode === 'running'}">Running (${runningList.length})</button>
            <button type="button" class="apps-filter-btn" data-apps-filter="published" aria-pressed="${mode === 'published'}">Published (${publishedList.length})</button>
          </div>
          ${list.length ? '<button type="button" class="apps-new-btn" data-apps-launch-new="1">+ New app episode</button>' : ''}
        </div>
      </header>
      ${cards}
    </div>`;
  }

  // ---------- OS App Launcher Homescreen (#apps) ----------
  const BUILTIN_OS_APPS = Object.freeze([
    Object.freeze({
      slug: 'assistant',
      icon: 'λ',
      title: 'World Assistant',
      summary: 'Ask about episodes, schedules, allowances & launch work',
      badge: 'OS Copilot',
      badgeTone: 'copilot',
      hash: '#assistant',
      runAppKey: 'assistant',
    }),
    Object.freeze({
      slug: 'files',
      icon: '✎',
      title: 'Document Studio',
      summary: 'Read, write & convert Markdown, Word, PDF, Excel, slides & repo files via AILANG Parse',
      badge: 'Studio',
      badgeTone: 'studio',
      hash: '#apps/files',
      runAppKey: 'files',
      defaultFullScreen: true,
    }),
    Object.freeze({
      slug: 'docparse',
      icon: '📄',
      title: 'Docparse',
      summary: 'Convert & parse PDFs, Office docs, CAD & images with structured outputs',
      badge: 'Workbench',
      badgeTone: 'workbench',
      hash: '#apps/docparse',
      runAppKey: 'docparse',
    }),
    Object.freeze({
      slug: 'agentq',
      icon: '⌕',
      title: 'Agent Session Search',
      summary: 'Query & analyze cross-host agent sessions via local DuckDB',
      badge: 'Workbench',
      badgeTone: 'workbench',
      hash: '#apps/agentq',
      runAppKey: 'agentq',
    }),
    Object.freeze({
      slug: 'analytics',
      icon: '◔',
      title: 'Google Analytics',
      summary: 'Read-only GA4 traffic & realtime reports with Z3-verified AILANG guardrails & blind ADC',
      badge: 'MCP App',
      badgeTone: 'workbench',
      hash: '#apps/analytics',
      runAppKey: 'analytics',
    }),
    Object.freeze({
      slug: 'bigquery',
      icon: '▦',
      title: 'BigQuery',
      summary: 'Read-only BigQuery SQL explorer with Z3-verified AILANG guardrails & blind credentials',
      badge: 'MCP App',
      badgeTone: 'workbench',
      hash: '#apps/bigquery',
      runAppKey: 'bigquery',
    }),
    Object.freeze({
      slug: 'blender',
      icon: '◈',
      title: 'Blender Studio',
      summary: 'On-prem Blender scene inspection, confined renders (.png) & 3D exports (.glb) with zero Python exec',
      badge: 'MCP App',
      badgeTone: 'workbench',
      hash: '#apps/blender',
      runAppKey: 'blender',
    }),
    Object.freeze({
      slug: 'sentry',
      icon: '△',
      title: 'Sentry',
      summary: 'Read-only Sentry issue triage with AILANG policy & confined fix-episode briefs',
      badge: 'MCP App',
      badgeTone: 'workbench',
      hash: '#apps/sentry',
      runAppKey: 'sentry',
    }),
    Object.freeze({
      slug: 'browser',
      icon: '◎',
      title: 'Confined Browser',
      summary: 'Domain-allowlisted headless browser sessions for inspection, snapshots & screenshots',
      badge: 'Browser MCP',
      badgeTone: 'workbench',
      hash: '#apps/browser',
      runAppKey: 'browser',
    }),
    Object.freeze({
      slug: 'email',
      icon: '✉',
      title: 'Email Archive',
      summary: 'Read-only MailMate search, PDF attachment lookup & Document Studio chaining via eparse MCP',
      badge: 'MCP App',
      badgeTone: 'workbench',
      hash: '#apps/email',
      runAppKey: 'email',
    }),
    Object.freeze({
      slug: 'gcs',
      icon: '◫',
      title: 'Cloud Storage',
      summary: 'Read-only Google Cloud Storage explorer with Z3 path guards & Document Studio chaining',
      badge: 'MCP App',
      badgeTone: 'workbench',
      hash: '#apps/gcs',
      runAppKey: 'gcs',
    }),
    Object.freeze({
      slug: 'docs',
      icon: '§',
      title: 'Gemini & Dev Docs',
      summary: 'Grounded official Google Gemini API & SDK documentation lookup via hosted MCP',
      badge: 'MCP App',
      badgeTone: 'workbench',
      hash: '#apps/docs',
      runAppKey: 'docs',
    }),
    Object.freeze({
      slug: 'github',
      icon: '⎇',
      title: 'GitHub Triage',
      summary: 'Read-only GitHub issue & PR triage with Z3 mutation guards & linked World fix briefs',
      badge: 'MCP App',
      badgeTone: 'workbench',
      hash: '#apps/github',
      runAppKey: 'github',
    }),
  ]);

  function builtinAppBySlug(slug) {
    const clean = typeof slug === 'string' ? slug.trim().toLowerCase() : '';
    if (!clean) return null;
    return BUILTIN_OS_APPS.find(a => a.slug === clean) || null;
  }

  function parseDirectAppHash(hash) {
    const fromApps = parseAppHash(hash);
    if (fromApps) return fromApps;
    const raw = typeof hash === 'string' ? hash.trim() : '';
    if (raw === '#files') return 'files';
    if (raw === '#docparse') return 'docparse';
    if (raw === '#agentq') return 'agentq';
    if (raw === '#analytics') return 'analytics';
    if (raw === '#bigquery') return 'bigquery';
    if (raw === '#blender') return 'blender';
    if (raw === '#sentry') return 'sentry';
    if (raw === '#browser') return 'browser';
    if (raw === '#email') return 'email';
    if (raw === '#gcs') return 'gcs';
    if (raw === '#docs') return 'docs';
    if (raw === '#github') return 'github';
    return '';
  }

  function formatRecentRunTime(iso) {
    const s = String(iso || '').trim();
    const m = s.match(/^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})/);
    return m ? `${m[1]} ${m[2]}Z` : s;
  }

  function safeSurfaceBlobURL(raw) {
    const u = typeof raw === 'string' ? raw.trim() : '';
    if (!u || !u.startsWith('/surface/app-runs/blob')) return '';
    if (u.includes('download=1')) return u;
    return u + (u.includes('?') ? '&download=1' : '?download=1');
  }

  function osLauncherModel(catalog, recentRuns) {
    const catList = Array.isArray(catalog) ? catalog : [];
    const rawRuns = Array.isArray(recentRuns) ? recentRuns.filter(r => r && typeof r === 'object') : [];
    const builtinSlugs = new Set(BUILTIN_OS_APPS.map(a => a.slug));
    const catalogTitleBySlug = new Map();
    for (const c of catList) {
      if (c && c.name) catalogTitleBySlug.set(c.name, c.title || c.name);
    }

    const runsByApp = new Map();
    for (const r of rawRuns) {
      const k = String(r.app || '').trim().toLowerCase();
      if (!k) continue;
      if (!runsByApp.has(k)) runsByApp.set(k, []);
      runsByApp.get(k).push(r);
    }

    const builtins = BUILTIN_OS_APPS.map(b => {
      const appRuns = runsByApp.get(b.runAppKey) || [];
      return {
        ...b,
        recentRunCount: appRuns.length,
        lastRunAt: appRuns[0]?.created_at || '',
      };
    });

    const installed = catList
      .filter(c => c && c.name && !builtinSlugs.has(String(c.name).toLowerCase()))
      .map(c => {
        const runs = Array.isArray(c.runs) ? c.runs : [];
        const runningCount = runs.filter(r => r && r.live).length;
        const badge = runningCount > 0
          ? `Running · ${runningCount}`
          : (c.state === 'published' || c.state === 'published-local-differs')
            ? (c.launchable ? 'Published' : 'Preview')
            : (c.state || 'Local');
        const badgeTone = runningCount > 0
          ? 'running'
          : (c.state === 'published' || c.state === 'published-local-differs')
            ? (c.launchable ? 'published' : 'preview')
            : 'local';
        return {
          slug: c.name,
          title: c.title || c.name,
          summary: c.summary || '',
          badge,
          badgeTone,
          runningCount,
          runCount: runs.length,
          lastRel: runs[0]?.rel || '',
          version: c.version || 1,
          agent: c.agent || '',
          launchable: Boolean(c.launchable),
          hash: appHashURL(c.name),
        };
      });

    const recent = rawRuns.slice(0, 6).map(r => {
      const appSlug = String(r.app || '').trim();
      const builtin = builtinAppBySlug(appSlug);
      const appTitle = builtin ? builtin.title : (catalogTitleBySlug.get(appSlug) || appSlug || 'App');
      const targetHash = builtin ? builtin.hash : appHashURL(appSlug);
      const inputName = (Array.isArray(r.inputs) && r.inputs[0] && r.inputs[0].name) ? String(r.inputs[0].name).trim() : '';
      const actionText = r.action === 'convert' && r.target_format
        ? `convert → ${r.target_format}`
        : String(r.action || '').trim();
      const summaryParts = [];
      if (inputName) summaryParts.push(inputName);
      if (actionText && actionText !== inputName) summaryParts.push(actionText);
      const summary = summaryParts.join(' · ') || r.id || 'Run';
      const firstOut = (Array.isArray(r.outputs) && r.outputs[0]) ? r.outputs[0] : null;
      const downloadUrl = firstOut ? safeSurfaceBlobURL(firstOut.download_url) : '';
      const downloadName = firstOut && firstOut.name ? String(firstOut.name) : '';
      return {
        id: String(r.id || ''),
        app: appSlug,
        appTitle,
        targetHash,
        status: r.status === 'ok' ? 'ok' : 'error',
        summary,
        timestamp: formatRecentRunTime(r.created_at),
        downloadUrl,
        downloadName,
        raw: r,
      };
    });

    return { builtins, installed, recentRuns: recent };
  }

  function createLauncherAppGlyphSVG(doc, size = 22) {
    const svgNS = 'http://www.w3.org/2000/svg';
    const svg = typeof doc.createElementNS === 'function'
      ? doc.createElementNS(svgNS, 'svg')
      : doc.createElement('svg');
    svg.setAttribute('class', 'g app-glyph');
    svg.setAttribute('viewBox', '0 0 16 16');
    svg.setAttribute('width', String(size));
    svg.setAttribute('height', String(size));
    svg.setAttribute('aria-hidden', 'true');
    svg.setAttribute('focusable', 'false');
    const rects = [
      { x: '1', y: '1', opacity: '' },
      { x: '9', y: '1', opacity: '0.55' },
      { x: '1', y: '9', opacity: '0.55' },
      { x: '9', y: '9', opacity: '' },
    ];
    for (const r of rects) {
      const rect = typeof doc.createElementNS === 'function'
        ? doc.createElementNS(svgNS, 'rect')
        : doc.createElement('rect');
      rect.setAttribute('x', r.x);
      rect.setAttribute('y', r.y);
      rect.setAttribute('width', '6');
      rect.setAttribute('height', '6');
      rect.setAttribute('rx', '1.6');
      rect.setAttribute('fill', 'currentColor');
      if (r.opacity) rect.setAttribute('opacity', r.opacity);
      svg.appendChild(rect);
    }
    return svg;
  }

  function renderAppsLauncherDOM(slot, model, doc = typeof document !== 'undefined' ? document : null) {
    if (!slot || !doc) return;
    const el = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    const root = el('div', 'os-launcher');

    // Header
    const header = el('header', 'os-launcher-header');
    const heading = el('div', 'os-launcher-heading');
    heading.appendChild(el('h1', '', 'Applications'));
    header.appendChild(heading);

    const controls = el('div', 'os-launcher-controls');
    const searchInput = el('input', 'os-launcher-search');
    searchInput.type = 'search';
    searchInput.id = 'os-launcher-search';
    searchInput.setAttribute('aria-label', 'Filter applications');
    searchInput.setAttribute('placeholder', 'Search apps…');
    searchInput.value = String(model.query || '');
    controls.appendChild(searchInput);
    if (model.installed.length > 0) {
      const newBtn = el('button', 'apps-new-btn', '+ New app episode');
      newBtn.type = 'button';
      newBtn.setAttribute('data-apps-launch-new', '1');
      controls.appendChild(newBtn);
    }
    header.appendChild(controls);
    root.appendChild(header);

    // Compact OS Icon Grid (details revealed cleanly on hover / keyboard focus)
    const grid = el('div', 'os-apps-grid');
    grid.setAttribute('role', 'list');
    grid.setAttribute('aria-label', 'Applications');

    const appendTooltip = (tile, titleText, badgeText, badgeTone, summaryText, metaText) => {
      const tip = el('div', 'os-app-tooltip');
      tip.setAttribute('role', 'tooltip');
      const tipHead = el('div', 'os-app-tip-head');
      tipHead.appendChild(el('strong', 'os-app-tip-title', titleText));
      tipHead.appendChild(el('span', `os-app-badge is-${badgeTone}`, badgeText));
      tip.appendChild(tipHead);
      if (summaryText) tip.appendChild(el('p', 'os-app-tip-summary', summaryText));
      if (metaText) tip.appendChild(el('span', 'os-app-tip-meta', metaText));
      tile.appendChild(tip);
    };

    for (const appItem of model.builtins) {
      const tile = el('button', 'os-app-tile is-builtin');
      tile.type = 'button';
      tile.setAttribute('role', 'listitem');
      tile.setAttribute('data-launcher-app', appItem.slug);
      tile.setAttribute('aria-label', `${appItem.title} — ${appItem.summary}`);

      const icon = el('span', `os-app-icon is-${appItem.badgeTone}`, appItem.icon);
      icon.setAttribute('aria-hidden', 'true');
      const title = el('span', 'os-app-title', appItem.title);

      const metaText = appItem.recentRunCount > 0
        ? `${appItem.recentRunCount} recent run${appItem.recentRunCount === 1 ? '' : 's'}`
        : 'Ready';

      tile.appendChild(icon);
      tile.appendChild(title);
      appendTooltip(tile, appItem.title, appItem.badge, appItem.badgeTone, appItem.summary, metaText);
      grid.appendChild(tile);
    }

    for (const appItem of model.installed) {
      const tile = el('button', `os-app-tile is-installed${appItem.runningCount > 0 ? ' is-running' : ''}`);
      tile.type = 'button';
      tile.setAttribute('role', 'listitem');
      tile.setAttribute('data-app-card', appItem.slug);
      tile.setAttribute('aria-label', `${appItem.title} — ${appItem.summary || appItem.slug}`);

      const icon = el('span', 'os-app-icon is-installed');
      icon.setAttribute('aria-hidden', 'true');
      icon.appendChild(createLauncherAppGlyphSVG(doc, 26));
      if (appItem.runningCount > 0) {
        const dot = el('span', 'os-app-live-dot');
        icon.appendChild(dot);
      }
      const title = el('span', 'os-app-title', appItem.title);

      const summaryText = appItem.summary || `${appItem.slug} · v${appItem.version}`;
      const runText = appItem.runCount > 0
        ? `${appItem.runCount} run${appItem.runCount === 1 ? '' : 's'}${appItem.lastRel ? ' · ' + appItem.lastRel : ''}`
        : `v${appItem.version}${appItem.agent ? ' · ' + appItem.agent : ''}`;

      tile.appendChild(icon);
      tile.appendChild(title);
      appendTooltip(tile, appItem.title, appItem.badge, appItem.badgeTone, summaryText, runText);
      grid.appendChild(tile);
    }

    root.appendChild(grid);

    if (model.installed.length === 0) {
      const hint = el('p', 'os-launcher-footer-hint');
      hint.appendChild(doc.createTextNode('No additional World Apps installed · '));
      const reposLink = el('a', 'os-launcher-repos-link', 'Browse repositories →');
      reposLink.setAttribute('href', '/surface/repos');
      hint.appendChild(reposLink);
      root.appendChild(hint);
    }

    // Recent App Runs shelf
    const shelf = el('section', 'os-recent-runs');
    shelf.setAttribute('aria-label', 'Recent app runs');
    const shelfHead = el('div', 'os-recent-head');
    shelfHead.appendChild(el('h2', 'os-recent-title', 'Recent App Runs'));
    shelfHead.appendChild(el('span', 'os-recent-sub', 'Jump straight back to recent outputs'));
    shelf.appendChild(shelfHead);

    if (model.recentRuns.length === 0) {
      shelf.appendChild(el('p', 'os-recent-empty', 'No recent app runs recorded yet.'));
    } else {
      const list = el('ul', 'os-recent-list');
      for (const run of model.recentRuns) {
        const li = el('li', 'os-recent-row');
        const jumpBtn = el('button', 'os-recent-jump');
        jumpBtn.type = 'button';
        jumpBtn.setAttribute('data-recent-app', run.app);
        jumpBtn.setAttribute('data-recent-run-id', run.id);

        const dot = el('span', `os-recent-dot ${run.status === 'ok' ? 'is-ok' : 'is-error'}`);
        dot.setAttribute('aria-hidden', 'true');
        jumpBtn.appendChild(dot);
        jumpBtn.appendChild(el('span', 'os-recent-app', run.appTitle));
        jumpBtn.appendChild(el('span', 'os-recent-summary', run.summary));
        jumpBtn.appendChild(el('span', 'os-recent-time mono', run.timestamp));
        li.appendChild(jumpBtn);

        if (run.downloadUrl) {
          const dl = el('a', 'os-recent-download', run.downloadName ? `↓ ${run.downloadName}` : '↓ Output');
          dl.setAttribute('href', run.downloadUrl);
          if (run.downloadName) dl.setAttribute('download', run.downloadName);
          li.appendChild(dl);
        }
        list.appendChild(li);
      }
      shelf.appendChild(list);
    }
    root.appendChild(shelf);

    if (typeof slot.replaceChildren === 'function') {
      slot.replaceChildren(root);
    } else {
      while (slot.firstChild) slot.removeChild(slot.firstChild);
      slot.appendChild(root);
    }
  }

  // headAppsDockHTML renders the compact apps dock shown inside Heads when filtered to Apps.
  // Shows both published World Apps (catalog) and built-in OS Apps + recent world/app-run/v1 runs.
  function headAppsDockHTML(catalog, recentRuns) {
    const list = Array.isArray(catalog) ? catalog : [];
    const runs = Array.isArray(recentRuns) ? recentRuns.filter(r => r && typeof r === 'object') : [];
    const liveRuns = list.reduce((sum, c) => sum + (c.runs || []).filter(r => r.live).length, 0);
    const catalogNames = new Set(list.map(c => c.name));
    const builtinList = BUILTIN_OS_APPS.filter(a => a.slug !== 'assistant' && !catalogNames.has(a.slug));

    const runCountByApp = new Map();
    for (const r of runs) {
      const k = String(r.app || '').toLowerCase();
      if (k) runCountByApp.set(k, (runCountByApp.get(k) || 0) + 1);
    }

    const catalogPills = list.map(c => {
      const live = (c.runs || []).some(r => r.live);
      return `<button type="button" class="head-app-pill${live ? ' is-running' : ''}" data-app-preview="${esc(c.name)}" title="${esc(c.summary || `Open ${c.title} full screen`)}">${appGlyph(14)}<span class="hap-title">${esc(c.title)}</span>${live ? '<span class="hap-live" aria-label="running"></span>' : ''}</button>`;
    });
    const builtinPills = builtinList.map(a => {
      const cnt = runCountByApp.get(a.slug) || 0;
      const badge = cnt > 0 ? `<span class="hap-count">${cnt}</span>` : '';
      return `<button type="button" class="head-app-pill" data-launcher-app="${esc(a.slug)}" title="${esc(a.summary || `Open ${a.title}`)}"><span class="hap-glyph" aria-hidden="true">${esc(a.icon)}</span><span class="hap-title">${esc(a.title)}</span>${badge}</button>`;
    });
    const recentRunPills = runs.slice(0, 3).map(r => {
      const appDef = builtinAppBySlug(r.app);
      const appLabel = appDef ? appDef.title : String(r.app || 'app');
      const when = formatRecentRunTime(r.created_at);
      return `<button type="button" class="head-app-pill is-recent-run" data-recent-run-id="${esc(r.id)}" data-recent-run-app="${esc(r.app)}" title="${esc(`${appLabel} · ${r.action || 'run'} · ${when}`)}"><span class="hap-title">${esc(appLabel)}: ${esc(r.action || 'run')}</span></button>`;
    });

    const totalApps = list.length + builtinList.length;
    const metaParts = [`${totalApps} ready`];
    if (liveRuns > 0) metaParts.push(`${liveRuns} running`);
    if (runs.length > 0) metaParts.push(`${runs.length} recent run${runs.length === 1 ? '' : 's'}`);
    const pills = [...catalogPills, ...builtinPills, ...recentRunPills].join('');
    return `<div class="head-apps-dock-inner">
      <span class="head-apps-dock-label">${appGlyph(13)}<strong>Apps</strong><span class="head-apps-dock-meta">${metaParts.join(' · ')}</span></span>
      <div class="head-apps-dock-pills">${pills || '<span class="head-apps-dock-empty">No apps installed yet</span>'}</div>
      <div class="head-apps-dock-actions">
        ${list.length ? '<button type="button" class="head-app-new-btn" data-apps-launch-new="1">+ New app</button>' : ''}
        <button type="button" class="head-app-all-btn" data-open-apps="1">All Apps →</button>
      </div>
    </div>`;
  }

  const WS_SCHEME_RE = /^[a-zA-Z][a-zA-Z0-9+.-]*:/;

  function isSafeWorkspacePath(p) {
    if (typeof p !== 'string' || p.length === 0 || p.length > 256) return false;
    if (p.startsWith('/') || p.startsWith('-') || p.startsWith('//')) return false;
    if (p.includes('\\') || /[\x00-\x1f\x7f]/.test(p)) return false;
    if (WS_SCHEME_RE.test(p)) return false;
    if (p === '..' || p.startsWith('../') || p.endsWith('/..') || p.includes('/../')) return false;
    return true;
  }

  function cleanWorkspacePath(raw) {
    let s = String(raw || '').trim();
    while (s.startsWith('./')) s = s.slice(2);
    return isSafeWorkspacePath(s) ? s : '';
  }

  function defaultOutputDirOf(entry) {
    const rawOutputs = Array.isArray(entry?.outputs) ? entry.outputs : [];
    for (const o of rawOutputs) {
      const glob = String(typeof o === 'string' ? o : (o?.glob || '')).trim();
      if (!glob) continue;
      const wild = glob.search(/[*?[{]/);
      const base = wild >= 0 ? glob.slice(0, wild) : glob;
      let dir = '';
      if (base.endsWith('/')) dir = base;
      else {
        const slash = base.lastIndexOf('/');
        if (slash >= 0) dir = base.slice(0, slash + 1);
      }
      const clean = cleanWorkspacePath(dir);
      if (clean) return clean;
    }
    return '';
  }

  // appRunTaskBrief builds a clean structured task brief for WorldComposer.openForApp.
  function appRunTaskBrief(entry, opts = {}) {
    const title = String(entry?.title || entry?.name || 'World app').trim();
    const name = String(entry?.name || '').trim();
    const rawInputs = Array.isArray(opts?.inputs) ? opts.inputs : [];
    const inputs = [];
    for (const item of rawInputs) {
      const clean = cleanWorkspacePath(item);
      if (clean && !inputs.includes(clean)) inputs.push(clean);
    }
    const outputDir = cleanWorkspacePath(opts?.outputDir || '');
    const notes = String(opts?.notes || '').trim();
    const head = name && title !== name ? `Run ${title} (${name})` : `Run ${title}`;
    const lines = [head];
    if (inputs.length) lines.push(`Inputs: ${inputs.join(', ')}`);
    if (outputDir) lines.push(`Output folder: ${outputDir}`);
    if (notes) lines.push(`Instructions: ${notes}`);
    if (!inputs.length && !outputDir && !notes && entry?.summary) {
      lines.push(String(entry.summary).trim());
    }
    return lines.join('\n');
  }

  // appChainBrief builds a clean, safe structured brief for chaining outputs from one app run into another app.
  function appChainBrief(sourceApp, sourceEpisode, targetApp, outputs = []) {
    const targetEntry = typeof targetApp === 'string' ? { name: targetApp, title: targetApp } : (targetApp || {});
    const sourceEntry = typeof sourceApp === 'string' ? { name: sourceApp, title: sourceApp } : (sourceApp || {});
    const targetTitle = String(targetEntry.title || targetEntry.name || 'World app').trim();
    const targetName = String(targetEntry.name || '').trim();
    const sourceTitle = String(sourceEntry.title || sourceEntry.name || '').trim();
    const sourceName = String(sourceEntry.name || '').trim();
    const ep = String(sourceEpisode || '').trim();
    const safeOutputs = [];
    for (const item of (Array.isArray(outputs) ? outputs : [])) {
      const raw = typeof item === 'string' ? item : item?.path;
      const clean = cleanWorkspacePath(raw);
      if (clean && !safeOutputs.includes(clean)) safeOutputs.push(clean);
    }
    const head = targetName && targetTitle !== targetName
      ? `Run ${targetTitle} (${targetName})`
      : `Run ${targetTitle}`;
    const lines = [head];
    const sourceLabel = sourceName && sourceTitle && sourceTitle !== sourceName
      ? `${sourceTitle} (${sourceName})`
      : (sourceTitle || sourceName);
    if (sourceLabel && ep) {
      lines.push(`Chained from: ${sourceLabel} · episode ${ep}`);
    } else if (ep) {
      lines.push(`Chained from: episode ${ep}`);
    } else if (sourceLabel) {
      lines.push(`Chained from: ${sourceLabel}`);
    }
    if (safeOutputs.length) lines.push(`Inputs: ${safeOutputs.join(', ')}`);
    const outDir = defaultOutputDirOf(targetEntry);
    if (outDir) lines.push(`Output folder: ${outDir}`);
    return lines.join('\n');
  }

  // appWorkspaceRunsOf collects all real episodes in D belonging to a published app entry.
  function appWorkspaceRunsOf(entry, D) {
    if (!entry || !entry.name) return [];
    const byEpisode = new Map();
    const knownEpisodes = new Set();
    for (const r of (Array.isArray(entry.runs) ? entry.runs : [])) {
      if (!r || !r.episode) continue;
      knownEpisodes.add(r.episode);
      byEpisode.set(r.episode, {
        id: r.id || '',
        nodeId: r.nodeId || (typeof r.id === 'string' && !r.id.startsWith('apps:run:') ? r.id : ''),
        lane: r.lane || r.brane || '',
        brane: r.brane || r.lane || '',
        episode: r.episode,
        at: r.at || '',
        rel: r.rel || '',
        live: Boolean(r.live),
        source: r.source || (r.live ? 'episode-write' : 'committed'),
        status: r.status || '',
        agent: r.agent || '',
        model: r.model || '',
        files: Array.isArray(r.files) ? r.files : [],
        landedFiles: Array.isArray(r.landedFiles) ? r.landedFiles : [],
        checks: Array.isArray(r.checks) ? r.checks : [],
        a2uiView: r.a2uiView || r.view || null,
      });
    }
    const nameRe = new RegExp('World app:\\s*' + entry.name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '(?![\\w-])');
    for (const lane of (Array.isArray(D?.lanes) ? D.lanes : [])) {
      if (lane.apps || lane.key === APPS_KEY) continue;
      for (const s of (lane.states || [])) {
        if (!s || !s.episode) continue;
        const matched = knownEpisodes.has(s.episode)
          || s.open?.appName === entry.name
          || s.appName === entry.name
          || nameRe.test([s.title, s.label, s.open?.label].filter(Boolean).join(' '));
        if (!matched) continue;
        const prev = byEpisode.get(s.episode) || {};
        const runChecks = Array.isArray(s.run?.checks) && s.run.checks.length
          ? s.run.checks
          : (Array.isArray(s.checks) && s.checks.length ? s.checks : (prev.checks || []));
        byEpisode.set(s.episode, {
          id: prev.id || s.id,
          nodeId: s.id || prev.nodeId || '',
          lane: lane.key || prev.lane || '',
          brane: lane.key || prev.brane || prev.lane || '',
          episode: s.episode,
          at: s.startedAt || s.at || prev.at || '',
          rel: s.rel || prev.rel || '',
          live: Boolean(s.open?.sessionLive || s.sessionLive || prev.live),
          source: s.kind === 'open' ? 'episode-write' : (prev.source || 'committed'),
          status: s.open?.label || prev.status || (s.kind === 'open' ? 'open episode' : 'completed'),
          agent: s.agent || prev.agent || '',
          model: s.model || prev.model || '',
          files: Array.isArray(s.files) && s.files.length ? s.files : (prev.files || []),
          landedFiles: Array.isArray(s.landedFiles) && s.landedFiles.length ? s.landedFiles : (prev.landedFiles || []),
          checks: runChecks,
          a2uiView: s.a2uiView || s.open?.a2uiView || prev.a2uiView || null,
        });
      }
    }
    const list = [...byEpisode.values()];
    list.sort((x, y) => {
      const xl = x.live ? 1 : 0;
      const yl = y.live ? 1 : 0;
      if (xl !== yl) return yl - xl;
      return String(y.at || '').localeCompare(String(x.at || ''));
    });
    return list;
  }

  function workspaceRunFilesOf(run, liveData) {
    const seen = new Map();
    const add = (path, label, source) => {
      if (typeof path !== 'string' || !path.trim()) return;
      const p = path.trim();
      if (!seen.has(p)) seen.set(p, { path: p, label: label || '', source: source || 'committed' });
    };
    for (const f of (Array.isArray(run?.landedFiles) ? run.landedFiles : [])) {
      const p = typeof f === 'string' ? f : f?.path;
      const st = typeof f === 'object' && f?.status ? (FILE_STATUS.get(f.status) || f.status) : 'committed';
      add(p, st, 'committed');
    }
    const defaultSrc = run?.source || (run?.live ? 'episode-write' : 'committed');
    for (const f of (Array.isArray(run?.files) ? run.files : [])) {
      const p = typeof f === 'string' ? f : f?.path;
      const st = typeof f === 'object' && f?.status ? (FILE_STATUS.get(f.status) || f.status) : 'changed';
      add(p, st, defaultSrc);
    }
    for (const item of (Array.isArray(liveData?.entries) ? liveData.entries : [])) {
      if (!item || typeof item.target !== 'string') continue;
      const t = item.target.trim();
      if (!t || /\s/.test(t) || (!t.includes('/') && !/\.[a-z0-9]{1,8}$/i.test(t))) continue;
      add(t, item.tool || item.kind || 'touched', 'episode-write');
    }
    return [...seen.values()];
  }

  function normalizeCheckVerdict(raw) {
    if (raw === true) return 'passed';
    if (raw === false) return 'failed';
    const v = String(raw || '').trim().toLowerCase();
    if (v === 'pass' || v === 'passed' || v === 'ok' || v === 'success') return 'passed';
    if (v === 'fail' || v === 'failed' || v === 'error') return 'failed';
    return 'not_run';
  }

  function workspaceChecksOf(entry, run, liveData) {
    const byName = new Map();
    const record = list => {
      if (!Array.isArray(list)) return;
      for (const c of list) {
        if (!c) continue;
        const name = typeof c === 'string' ? c.trim() : String(c.name || c.id || '').trim();
        if (!name) continue;
        const verdict = typeof c === 'string'
          ? 'not_run'
          : normalizeCheckVerdict(c.verdict ?? c.result ?? c.status ?? c.passed);
        if (!byName.has(name) || byName.get(name) === 'not_run') {
          byName.set(name, verdict);
        }
      }
    };
    record(liveData?.checks);
    record(run?.checks);
    for (const c of (Array.isArray(entry?.checks) ? entry.checks : [])) {
      const name = typeof c === 'string' ? c.trim() : String(c?.name || '').trim();
      if (name && !byName.has(name)) byName.set(name, 'not_run');
    }
    return [...byName.entries()].map(([name, verdict]) => ({ name, verdict }));
  }

  const WS_IMAGE_EXTS = new Set(['.png', '.jpg', '.jpeg', '.gif', '.webp', '.svg', '.avif']);

  function workspaceOutputPreviewHTML(run, file, preview) {
    if (!file || !file.path) return '';
    const ext = fileExt(file.path);
    const isImg = WS_IMAGE_EXTS.has(ext);
    const isMd = ext === '.md' || ext === '.markdown';
    const brane = run?.brane || run?.lane || '';
    const node = run?.nodeId || '';
    const source = file.source || run?.source || (run?.live ? 'episode-write' : 'committed');
    const url = preview?.blobUrl || (brane && node ? blobPath(brane, node, file.path, 'after', source) : '');
    const ctx = brane && node ? { brane, node, source } : null;
    const downloadLink = url ? fileDownloadLinkHTML(url, file.path, 'ws-preview-dl') : '';
    let body = '';
    if (preview?.loading) {
      body = '<p class="ws-muted">Loading output preview…</p>';
    } else if (preview?.error) {
      body = `<p class="ws-muted">${esc(preview.error)}</p>`;
    } else if (preview?.evidence) {
      if (preview.evidence.kind === 'text' && isMd && typeof preview.evidence.text === 'string') {
        body = `<div class="ws-md-preview file-markdown">${renderMarkdownHTML(preview.evidence.text)}</div>`;
      } else {
        body = `<div class="ws-file-preview-box">${filePreviewHTML(preview.evidence, ctx)}</div>`;
      }
    } else if (isImg && url) {
      body = `<div class="ws-file-preview-box">${filePreviewHTML({ path: file.path, kind: 'image', status: 'A', sourceLabel: 'Output preview' }, ctx)}</div>`;
    } else if (typeof preview?.text === 'string') {
      if (isMd) {
        body = `<div class="ws-md-preview file-markdown">${renderMarkdownHTML(preview.text)}</div>`;
      } else if (ext === '.json' && preview.text.trim()) {
        let formatted = preview.text;
        try { formatted = JSON.stringify(JSON.parse(preview.text), null, 2); } catch (_) {}
        body = `<pre class="ws-preview-code"><code>${esc(formatted)}</code></pre>`;
      } else {
        body = `<div class="ws-file-preview-box">${filePreviewHTML({ path: file.path, kind: 'text', text: preview.text, sourceLabel: 'Output preview' }, ctx)}</div>`;
      }
    } else if (url) {
      body = '<p class="ws-muted">Select this file to load its output preview.</p>';
    } else {
      body = '<p class="ws-muted">Preview will appear once World records this output state.</p>';
    }
    return `<div class="ws-output-preview" data-ws-preview-pane="${esc(file.path)}">
      <div class="ws-preview-head"><code class="mono">${esc(file.path)}</code>${downloadLink}</div>
      <div class="ws-preview-body">${body}</div>
    </div>`;
  }

  function formatInputBytes(bytes) {
    const n = Number(bytes);
    if (!Number.isFinite(n) || n < 0) return '';
    if (n < 1024) return `${Math.round(n)} B`;
    if (n < 1024 * 1024) return `${(n / 1024).toFixed(n < 10 * 1024 ? 1 : 0)} KB`;
    return `${(n / (1024 * 1024)).toFixed(1)} MB`;
  }

  function workspaceInputChipsHTML(inputs, inputMeta = null) {
    const list = Array.isArray(inputs) ? inputs.map(cleanWorkspacePath).filter(Boolean) : [];
    if (!list.length) return '';
    const metaMap = (inputMeta && typeof inputMeta === 'object') ? inputMeta : {};
    return list.map(p => {
      const meta = metaMap[p];
      const sizeStr = meta && Number.isFinite(Number(meta.bytes)) ? formatInputBytes(meta.bytes) : '';
      const sizeBadge = sizeStr ? `<span class="ws-chip-size mono">${esc(sizeStr)}</span>` : '';
      return `<span class="ws-chip" data-ws-chip="${esc(p)}"><code class="mono">${esc(p)}</code>${sizeBadge}<button type="button" class="ws-chip-x" data-ws-input-remove="${esc(p)}" aria-label="Remove ${esc(p)}">×</button></span>`;
    }).join('');
  }

  function workspaceRepoBrowserHTML(state, selectedInputs) {
    const s = (state && typeof state === 'object') ? state : {};
    const chosen = new Set((Array.isArray(selectedInputs) ? selectedInputs : []).map(cleanWorkspacePath).filter(Boolean));
    const repos = Array.isArray(s.repos) ? s.repos.filter(Boolean) : [];
    const repoSelect = repos.length > 1
      ? `<select class="ws-repo-select mono" data-ws-repo-select="1" aria-label="Repository">${repos.map(r => `<option value="${esc(r)}"${r === s.repo ? ' selected' : ''}>${esc(r)}</option>`).join('')}</select>`
      : (s.repo ? `<span class="ws-repo-badge mono">${esc(s.repo)}</span>` : '');
    const files = (Array.isArray(s.files) ? s.files : []).map(cleanWorkspacePath).filter(Boolean);
    let bodyHTML = '';
    if (s.loading) {
      bodyHTML = '<p class="ws-repo-note">Loading repository files…</p>';
    } else if (s.error) {
      bodyHTML = `<p class="ws-repo-note ws-repo-err">${esc(s.error)}</p>`;
    } else if (!files.length) {
      bodyHTML = `<p class="ws-repo-note">${s.query ? 'No repository files match that filter.' : 'No repository files available.'}</p>`;
    } else {
      bodyHTML = `<div class="ws-repo-list" role="list">${files.map(p => {
        const added = chosen.has(p);
        return `<button type="button" class="ws-repo-item mono${added ? ' is-added' : ''}" data-ws-repo-file="${esc(p)}" aria-pressed="${added ? 'true' : 'false'}"><span class="ws-repo-mark" aria-hidden="true">${added ? '✓' : '+'}</span><span class="ws-repo-path">${esc(p)}</span></button>`;
      }).join('')}</div>`;
      if (s.truncated) {
        bodyHTML += `<p class="ws-repo-note">Showing first ${files.length} of ${esc(String(s.total || files.length))} files — type to narrow results.</p>`;
      }
    }
    return `<div class="ws-repo-browser-head">
      <input type="search" class="ws-input ws-repo-filter mono" data-ws-repo-filter="1" value="${esc(s.query || '')}" placeholder="Filter repository files…" autocomplete="off" aria-label="Filter repository files">
      ${repoSelect}
    </div>
    ${bodyHTML}`;
  }

  function workspaceQuickAddHTML(worktreeFiles, selectedInputs) {
    const chosen = new Set(Array.isArray(selectedInputs) ? selectedInputs : []);
    const candidates = (Array.isArray(worktreeFiles) ? worktreeFiles : [])
      .map(cleanWorkspacePath)
      .filter(p => p && !chosen.has(p))
      .slice(0, 6);
    if (!candidates.length) return '';
    return `<span class="ws-quick-label">Recent files:</span>${candidates.map(p => `<button type="button" class="ws-quick-chip mono" data-ws-input-quick="${esc(p)}">+ ${esc(p)}</button>`).join('')}`;
  }

  function normalizeEpisodeViews(run, liveData, fetchedViews) {
    const out = [];
    const seen = new Set();
    const push = v => {
      if (!v || typeof v !== 'object') return;
      const viewObj = (v.view && typeof v.view === 'object') ? v.view : v;
      if (!viewObj || typeof viewObj !== 'object') return;
      const key = viewObj.surfaceId || v.surfaceId || v.id || '';
      if (key && seen.has(key)) return;
      if (key) seen.add(key);
      out.push(viewObj);
    };
    if (Array.isArray(fetchedViews)) {
      for (const item of fetchedViews) push(item);
    }
    push(run?.a2uiView);
    push(liveData?.a2uiView);
    push(liveData?.view);
    if (Array.isArray(liveData?.views)) {
      for (const item of liveData.views) push(item);
    }
    return out;
  }

  // appWorkspaceLiveHTML renders the right-hand Live Outputs & Activity panel for a published app.
  function appWorkspaceLiveHTML(entry, run, liveData, opts = {}) {
    if (!run) {
      const inputs = (Array.isArray(opts?.inputs) ? opts.inputs : []).map(cleanWorkspacePath).filter(Boolean);
      const outputDir = cleanWorkspacePath(opts?.outputDir !== undefined ? opts.outputDir : defaultOutputDirOf(entry));
      const inputsSummary = inputs.length
        ? `<div class="ws-ready-inputs"><span class="ws-ready-k">Selected inputs</span><div class="ws-ready-chips">${inputs.map(p => `<code class="ws-ready-pill mono">${esc(p)}</code>`).join('')}</div></div>`
        : '<p class="ws-empty-msg">Add input files or a folder on the left, or launch directly to start a confined run.</p>';
      const destSummary = outputDir
        ? `<p class="ws-ready-dest">Verified outputs will appear here from <code class="mono">${esc(outputDir)}</code> once the run finishes.</p>`
        : '<p class="ws-ready-dest">Verified outputs and check results will appear here once you run this app.</p>';
      return `<div class="ws-empty-outputs" data-ws-ready="1">
        <h4 class="ws-ready-title">Ready to run</h4>
        <div class="ws-ready-summary" data-ws-ready-summary="1">
          ${inputsSummary}
          ${destSummary}
        </div>
        <div class="ws-empty-actions">
          <button type="button" class="a2ui-action-btn ws-secondary-btn" data-ws-mockup="${esc(entry?.name || '')}">View static UI mockup</button>
        </div>
      </div>`;
    }
    const fakeFront = { episode: run.episode, agent: run.agent, model: run.model, at: run.at, open: { sessionLive: run.live } };
    const status = liveStatusMeta(fakeFront, liveData);
    const pulse = status.pulse ? '<span class="live-pulse" aria-hidden="true"></span>' : '';
    const statusPill = `<span class="live-status ${status.cls}" data-live-state="${esc(liveData?.agentState || '')}">${pulse}${esc(status.label)}</span>`;
    const agentText = liveData?.agent ? prettyModel(liveData.agent) : (run.agent ? prettyModel(run.agent) : '');
    const modelText = liveData?.model ? prettyModel(liveData.model) : (run.model ? prettyModel(run.model) : '');
    const whoMeta = [agentText, modelText && modelText !== agentText ? modelText : ''].filter(Boolean).join(' · ');
    const calls = Number(liveData?.callCount || 0);
    const notes = Number(liveData?.noteCount || 0);
    const pending = Number(liveData?.pendingCount || 0);
    const elapsed = liveElapsedText(liveData?.startedAt || run.at, liveData?.updatedAt);
    const metaBits = [
      whoMeta ? `<span class="live-meta">${esc(whoMeta)}</span>` : '',
      liveData && !liveData.unavailable ? `<span class="live-meta">${calls} call${calls === 1 ? '' : 's'}</span>` : '',
      notes > 0 ? `<span class="live-meta">${notes} note${notes === 1 ? '' : 's'}</span>` : '',
      pending > 0 ? `<span class="live-meta is-alert">${pending} pending approval${pending === 1 ? '' : 's'}</span>` : '',
      elapsed ? `<span class="live-meta">${esc(elapsed)}</span>` : '',
    ].filter(Boolean).join('');
    const timelineId = run.nodeId || run.id || '';
    const timelineBtn = timelineId
      ? `<button type="button" class="ws-timeline-btn" data-ws-open-timeline="${esc(timelineId)}">Open in Timeline →</button>`
      : '';
    const files = workspaceRunFilesOf(run, liveData);
    const checks = workspaceChecksOf(entry, run, liveData);
    const a2uiViews = normalizeEpisodeViews(run, liveData, opts?.episodeViews);
    const activeTab = opts?.activeTab === 'outputs' || opts?.activeTab === 'activity'
      ? opts.activeTab
      : (files.length > 0 || a2uiViews.length > 0 ? 'outputs' : ((run.live || liveData?.live) ? 'activity' : 'outputs'));

    let tabBodyHTML = '';
    if (activeTab === 'outputs') {
      const selectedFilePath = opts?.selectedFile && files.some(f => f.path === opts.selectedFile)
        ? opts.selectedFile
        : (files[0]?.path || '');
      const selectedFileObj = files.find(f => f.path === selectedFilePath) || null;
      const previewObj = opts?.filePreview && opts.filePreview.path === selectedFilePath ? opts.filePreview : null;
      const a2uiHTML = a2uiViews.length
        ? `<div class="ws-a2ui-host" data-ws-a2ui="1">${a2uiViews.map((_, i) => `<div class="ws-a2ui-slot" data-ws-a2ui-slot="${i}"></div>`).join('')}</div>`
        : '';
      const filesHTML = files.length
        ? `<div class="ws-files-list" role="list">${files.slice(0, 16).map(f => {
            const isSel = f.path === selectedFilePath;
            return `<button type="button" class="ws-file-row${isSel ? ' is-selected' : ''}" data-ws-preview-file="${esc(f.path)}" data-ws-preview-source="${esc(f.source || 'committed')}" aria-pressed="${isSel ? 'true' : 'false'}"><code class="mono">${esc(f.path)}</code>${f.label ? `<span class="ws-file-tag">${esc(f.label)}</span>` : ''}</button>`;
          }).join('')}</div>${selectedFileObj ? workspaceOutputPreviewHTML(run, selectedFileObj, previewObj) : ''}`
        : '<p class="ws-muted">No output files recorded yet for this run.</p>';
      const chainTargets = (Array.isArray(opts?.chainApps) ? opts.chainApps : (Array.isArray(opts?.apps) ? opts.apps : []))
        .filter(a => a && a.name && a.name !== entry?.name);
      const selectedChainTarget = opts?.chainTarget && chainTargets.some(a => a.name === opts.chainTarget)
        ? opts.chainTarget
        : (chainTargets[0]?.name || '');
      const chainBarHTML = files.length > 0 && chainTargets.length > 0
        ? `<div class="ws-chain-bar" data-ws-chain="1">
            <label class="ws-chain-label" for="ws-chain-select">Send outputs to app →</label>
            <div class="ws-chain-controls">
              <select id="ws-chain-select" class="ws-chain-select" data-ws-chain-target="1" aria-label="Target app for chaining">${chainTargets.map(a => {
                const lbl = a.title && a.title !== a.name ? `${a.title} (${a.name})` : (a.title || a.name);
                return `<option value="${esc(a.name)}"${a.name === selectedChainTarget ? ' selected' : ''}>${esc(lbl)}</option>`;
              }).join('')}</select>
              <button type="button" class="a2ui-action-btn a2ui-btn-primary ws-chain-btn" data-ws-chain-run="1">Chain run →</button>
            </div>
          </div>`
        : '';
      const checksHTML = checks.length
        ? `<div class="ws-subsec">
            <h4 class="ws-subsec-title">Checks</h4>
            <ul class="ws-checks-list">${checks.map(c => `<li class="ws-check-row"><code class="mono">${esc(c.name)}</code><span class="ws-check-badge is-${esc(c.verdict)}" data-ws-check-verdict="${esc(c.verdict)}">${esc(c.verdict)}</span></li>`).join('')}</ul>
          </div>`
        : '';
      tabBodyHTML = `<div class="ws-tab-panel" data-ws-panel="outputs">
        ${a2uiHTML}
        <div class="ws-subsec">
          <h4 class="ws-subsec-title">Output files</h4>
          ${filesHTML}
          ${chainBarHTML}
        </div>
        ${checksHTML}
      </div>`;
    } else {
      let activityHTML = '';
      if (!liveData) {
        activityHTML = '<p class="ws-muted">Loading live episode activity from World records…</p>';
      } else if (liveData.unavailable || liveData.error) {
        activityHTML = `<p class="ws-muted">${esc(liveData.reason || 'Live episode feed is unavailable.')}</p>`;
      } else {
        const entries = Array.isArray(liveData.entries) ? liveData.entries : [];
        if (!entries.length) {
          activityHTML = '<p class="ws-muted">No committed World steps recorded for this episode yet.</p>';
        } else {
          const recent = entries.slice(-24).reverse();
          activityHTML = `<ol class="ws-activity-list">${recent.map(item => {
            const actor = item.actor === 'human' || item.actor === 'agent' ? item.actor : 'world';
            const tm = convTimeOf(item.at);
            const summaryHTML = item.summary
              ? `<div class="ws-entry-summary">${esc(item.summary).replace(/\n/g, '<br>')}</div>`
              : '';
            const approvalLink = item.kind === 'approval-pending' && typeof item.ref === 'string' && item.ref.startsWith('/surface/')
              ? `<a class="live-approval-link" href="${esc(item.ref)}">Review &amp; decide →</a>`
              : '';
            const toolMeta = [item.tool, item.target].filter(Boolean).join(' · ');
            return `<li class="ws-activity-row" data-ws-kind="${esc(item.kind || 'step')}">
              <div class="ws-activity-head">${liveActorBadge(actor)}<span class="ws-activity-title">${esc(item.title || item.kind || 'Step')}</span>${liveEntryStatusHTML(item.status)}${tm ? `<span class="ws-activity-time mono">${esc(tm)}</span>` : ''}</div>
              ${toolMeta ? `<div class="ws-activity-meta mono">${esc(toolMeta)}</div>` : ''}
              ${summaryHTML}
              ${approvalLink}
            </li>`;
          }).join('')}</ol>`;
        }
      }
      tabBodyHTML = `<div class="ws-tab-panel" data-ws-panel="activity">
        <div class="ws-subsec">
          <h4 class="ws-subsec-title">Live activity</h4>
          ${activityHTML}
        </div>
      </div>`;
    }

    return `<div class="ws-run-detail" data-ws-selected-episode="${esc(run.episode)}" data-ws-active-tab="${esc(activeTab)}">
      <div class="ws-run-bar">
        <div class="ws-run-bar-left">
          <code class="ws-run-ep mono">${esc(run.episode)}</code>
          ${statusPill}
          ${metaBits}
        </div>
        <div class="ws-run-bar-actions">
          <button type="button" class="ws-refresh-btn" data-ws-refresh="1">Refresh</button>
          ${timelineBtn}
        </div>
      </div>
      <div class="ws-tabs" role="tablist" aria-label="Run view">
        <button type="button" role="tab" class="ws-tab${activeTab === 'outputs' ? ' is-active' : ''}" data-ws-tab="outputs" aria-selected="${activeTab === 'outputs' ? 'true' : 'false'}">Outputs${files.length ? `<span class="ws-tab-count">${files.length}</span>` : ''}</button>
        <button type="button" role="tab" class="ws-tab${activeTab === 'activity' ? ' is-active' : ''}" data-ws-tab="activity" aria-selected="${activeTab === 'activity' ? 'true' : 'false'}">Live activity${calls > 0 ? `<span class="ws-tab-count">${calls}</span>` : ''}</button>
      </div>
      ${tabBodyHTML}
    </div>`;
  }

  // appWorkspaceHTML renders the calm 2-column Real App Workspace for a published app.
  function appWorkspaceHTML(entry, runs = [], selectedEpisode = '', liveData = null, opts = {}) {
    const list = Array.isArray(runs) ? runs : [];
    const selectedRun = opts?.preferReady && !selectedEpisode
      ? null
      : ((selectedEpisode ? list.find(r => r.episode === selectedEpisode) : null) || list[0] || null);
    const version = entry?.version || 1;
    const title = entry?.title || entry?.name || 'World app';
    const pills = (xs, cls) => (xs || []).map(x => `<span class="app-card-pill${cls ? ' ' + cls : ''}">${esc(x)}</span>`).join('');
    const grants = Array.isArray(entry?.grants)
      ? entry.grants.map(g => (typeof g === 'string' ? g : (g?.effect || g?.Effect || ''))).filter(Boolean)
      : [];
    const outputs = Array.isArray(entry?.outputs)
      ? entry.outputs.map(o => (typeof o === 'string' ? o : (o?.glob || ''))).filter(Boolean)
      : [];
    const checks = Array.isArray(entry?.checks)
      ? entry.checks.map(c => (typeof c === 'string' ? c : (c?.name || ''))).filter(Boolean)
      : [];
    const launchPresets = Array.isArray(entry?.launch_presets) ? entry.launch_presets
      : (Array.isArray(entry?.launchPresets) ? entry.launchPresets : []);
    const launchReason = entry?.launch_reason || entry?.launchReason || '';
    const readinessText = launchPresets.length
      ? `Launch presets: ${launchPresets.map(p => (typeof p === 'string' ? p : (p?.name || p?.id || ''))).filter(Boolean).join(', ')}`
      : (launchReason || (entry?.launchable
        ? 'Published in World registry — ready to launch a confined episode.'
        : 'Published in World registry — review grants before launching.'));

    const inputs = (Array.isArray(opts?.inputs) ? opts.inputs : []).map(cleanWorkspacePath).filter(Boolean);
    const inputMeta = (opts?.inputMeta && typeof opts.inputMeta === 'object') ? opts.inputMeta : {};
    const repoBrowser = (opts?.repoBrowser && typeof opts.repoBrowser === 'object') ? opts.repoBrowser : null;
    const repoBrowserOpen = Boolean(repoBrowser?.open);
    const outputDir = cleanWorkspacePath(opts?.outputDir !== undefined ? opts.outputDir : defaultOutputDirOf(entry));
    const notes = typeof opts?.notes === 'string' ? opts.notes : '';
    const worktreeFiles = Array.isArray(opts?.worktreeFiles) ? opts.worktreeFiles : [];
    const chipsHTML = workspaceInputChipsHTML(inputs, inputMeta);
    const repoBrowserHTML = repoBrowserOpen ? workspaceRepoBrowserHTML(repoBrowser, inputs) : '';
    const quickHTML = workspaceQuickAddHTML(worktreeFiles, inputs);
    const configSummary = `Authority & config · ${grants.length} grant${grants.length === 1 ? '' : 's'}${entry?.agent ? ' · ' + entry.agent : ''}`;

    const runsHTML = list.length
      ? `<div class="ws-runs-list" role="list">${list.map(r => {
          const isSel = selectedRun && r.episode === selectedRun.episode;
          return `<button type="button" class="ws-run-item${r.live ? ' is-live' : ''}${isSel ? ' is-selected' : ''}" data-ws-run="${esc(r.episode)}" aria-pressed="${isSel ? 'true' : 'false'}">
            <span class="ws-run-dot">${r.live ? '<span class="tl-legend-live" aria-hidden="true"></span>' : '<span class="ap-dot" aria-hidden="true"></span>'}</span>
            <span class="ws-run-main"><span class="ws-run-id mono">${esc(r.episode)}</span><span class="ws-run-status">${esc(r.status || (r.live ? 'live' : 'episode'))}</span></span>
            <span class="ws-run-rel">${esc(r.rel || (r.at ? dayOf(r.at) : ''))}</span>
          </button>`;
        }).join('')}</div>`
      : '<p class="ws-muted ws-runs-empty">No recent runs yet — launch your first run above.</p>';

    return `<div class="a2ui-view ws-view" data-ws-app="${esc(entry?.name || '')}">
      <header class="ws-head">
        <span class="ws-head-glyph">${appGlyph(24)}</span>
        <div class="ws-head-titles">
          <h2 class="a2ui-view-title">${esc(title)}</h2>
          <div class="ws-head-meta mono">${esc(entry?.name || '')} · v${esc(String(version))}${entry?.agent ? ' · ' + esc(entry.agent) : ''}${entry?.publishedAt ? ' · published ' + esc(dayOf(entry.publishedAt)) : ''}</div>
        </div>
      </header>
      <div class="a2ui-row a2ui-workspace">
        <div class="a2ui-column ws-left">
          <section class="a2ui-card ws-run-card">
            <header class="a2ui-card-head">
              <h3 class="a2ui-card-title">New run</h3>
              <span class="a2ui-card-sub">Published · v${esc(String(version))}</span>
            </header>
            <div class="a2ui-card-body">
              ${entry?.summary ? `<p class="ws-summary">${esc(entry.summary)}</p>` : ''}
              <div class="ws-form">
                <div class="ws-field ws-dropzone" data-ws-dropzone="1">
                  <label class="ws-label" for="ws-input-field">Input files or folder</label>
                  <div class="ws-input-actions">
                    <button type="button" class="ws-picker-btn" data-ws-choose-files="1">Choose files…</button>
                    <input type="file" class="ws-file-input" data-ws-file-input="1" multiple hidden>
                    <button type="button" class="ws-picker-btn" data-ws-browse-repo="1" aria-expanded="${repoBrowserOpen ? 'true' : 'false'}">Browse repo…</button>
                    <span class="ws-drop-hint">or drop files here</span>
                  </div>
                  <div class="ws-input-row">
                    <input id="ws-input-field" type="text" class="ws-input mono" data-ws-input-field="1" placeholder="e.g. docs/report.pdf or inbox/" autocomplete="off">
                    <button type="button" class="ws-add-btn" data-ws-input-add="1">+ Add</button>
                  </div>
                  <div class="ws-upload-status" data-ws-upload-status="1" aria-live="polite" hidden></div>
                  <div class="ws-input-err" data-ws-input-err="1" role="alert" hidden></div>
                  <div class="ws-chips" data-ws-input-chips="1"${chipsHTML ? '' : ' hidden'}>${chipsHTML}</div>
                  <div class="ws-repo-browser" data-ws-repo-browser="1"${repoBrowserOpen ? '' : ' hidden'}>${repoBrowserHTML}</div>
                  <div class="ws-quick-add" data-ws-quick-add="1"${quickHTML ? '' : ' hidden'}>${quickHTML}</div>
                </div>
                <div class="ws-field">
                  <label class="ws-label" for="ws-output-dir">Output folder</label>
                  <input id="ws-output-dir" type="text" class="ws-input mono" data-ws-output-dir="1" value="${esc(outputDir)}" placeholder="e.g. out/">
                </div>
                <div class="ws-field">
                  <label class="ws-label" for="ws-notes">Instructions (optional)</label>
                  <textarea id="ws-notes" class="ws-textarea" rows="2" data-ws-notes="1" placeholder="Any extra instructions for this run...">${esc(notes)}</textarea>
                </div>
                <div class="a2ui-row a2ui-actions-row">
                  <button type="button" class="a2ui-action-btn a2ui-btn-primary" data-ws-launch="${esc(entry?.name || '')}">Launch run →</button>
                </div>
              </div>
              <details class="ws-config">
                <summary class="ws-config-summary">${esc(configSummary)}</summary>
                <div class="ws-config-body">
                  <div class="app-card-specs">
                    ${grants.length ? `<div class="app-card-spec"><span class="app-card-k">May use</span><span class="app-card-v">${pills(grants, '')}</span></div>` : ''}
                    ${outputs.length ? `<div class="app-card-spec"><span class="app-card-k">Outputs</span><span class="app-card-v">${pills(outputs, 'mono')}</span></div>` : ''}
                    ${checks.length ? `<div class="app-card-spec"><span class="app-card-k">Checks</span><span class="app-card-v">${pills(checks, 'mono')}</span></div>` : ''}
                  </div>
                  <p class="ws-readiness">${esc(readinessText)}</p>
                </div>
              </details>
            </div>
          </section>
          <section class="a2ui-card">
            <header class="a2ui-card-head">
              <h3 class="a2ui-card-title">Recent runs</h3>
              <span class="a2ui-card-sub">${list.length} run${list.length === 1 ? '' : 's'}</span>
            </header>
            <div class="a2ui-card-body">
              ${runsHTML}
            </div>
          </section>
        </div>
        <div class="a2ui-column ws-right">
          <section class="a2ui-card">
            <header class="a2ui-card-head">
              <h3 class="a2ui-card-title">Outputs &amp; Activity</h3>
              <span class="a2ui-card-sub">${selectedRun ? esc(selectedRun.episode) : 'Ready to run'}</span>
            </header>
            <div class="a2ui-card-body" data-ws-live-panel="true">
              ${appWorkspaceLiveHTML(entry, selectedRun, liveData, { ...opts, inputs, outputDir })}
            </div>
          </section>
        </div>
      </div>
    </div>`;
  }

  function adaptModel(D, opts = {}) {
    const LANES = {}, N = {};
    (D.lanes || []).forEach(l => { LANES[l.key] = l; (l.states || []).forEach(s => { N[s.id] = Object.assign({}, s, { lane: l.key }); }); });
    const parents = {}, kids = {};
    const addEdge = (p, c) => { (kids[p] = kids[p] || []).push(c); (parents[c] = parents[c] || []).push(p); };
    (D.links || []).forEach(k => { if (N[k.from] && N[k.to]) addEdge(k.from, k.to); }); // links run parent (from) → child (to)
    // Groups: follow mode's repos in config order, each with its own shared world and branes; else the one world.
    const repos = Array.isArray(D.repos) ? D.repos.filter(r => r.shared && LANES[r.shared]) : [];
    const GROUPS = repos.length
      ? repos.map((r, i) => ({ id: r.id, shared: r.shared, repo: r, index: i, accent: repoAccentFor(i) }))
      : [{ id: '', shared: 'shared', repo: null, index: 0, accent: repoAccentFor(0) }];
    const multi = GROUPS.length > 1;
    const groupOf = key => { const l = LANES[key]; return (l && l.repo && GROUPS.find(g => g.id === l.repo)) || GROUPS[0]; };
    const repoAccentOf = key => groupOf(key)?.accent || REPO_ACCENTS[0];
    const dipOf = g => multi ? 'dip|' + g.id : 'dip', otherOf = g => multi ? 'other|' + g.id : 'other';
    const SH = Object.values(N).filter(n => n.kind === 'shared').sort((a, b) => a.rank - b.rank).map(n => n.id);
    GROUPS.forEach(g => {   // each shared world's own first-parent line; no edge joins two repos
      const line = SH.filter(id => N[id].lane === g.shared);
      for (let i = 1; i < line.length; i++) addEdge(line[i - 1], line[i]);
    });
    const nameOf = key => { const l = LANES[key]; return l ? l.name || l.title || key : String(key); };
    const laneTitle = key => rowLabel(nameOf(key), LANES[key] && LANES[key].row);
    const glyphOf = (key, size) => { const l = LANES[key] || {}; return gl(l.glyph, l.glyph === 'circle' ? SHARED_INK : l.colour, size); };
    const recordKind = n => {
      if (n.app) return n.appRun ? 'app-run' : 'app';
      if (n.kind === 'shared') return n.pr && parents[n.id]?.some(id => N[id]?.kind === 'step')
        ? 'github-merge' : 'shared-commit';
      if (n.draft) return 'draft';
      return n.kind === 'open' || n.episode ? 'episode' : 'step';
    };
    const isWorldMerge = n => Boolean(n && n.kind === 'shared' && parents[n.id]?.some(id => N[id]?.episode));
    const recordLabel = n => {
      const kind = recordKind(n);
      if (kind === 'github-merge' && isWorldMerge(n)) return 'GitHub merge (via World)';
      return RECORD_LABEL[kind];
    };
    const activityLabel = n => D.nowEdge?.activityUntil?.[n.id] ? 'Tool activity observed at ' + hm(D.now) + ' UTC' : '';
    const glyphOfNode = (n, size) => {
      if (n.kind === 'shared') return recordKind(n) === 'github-merge' ? mergeGlyph(size) : gl('circle', SHARED_INK, size);
      if (n.kind === 'open') {
        const colour = LANES[n.lane]?.colour || SHARED_INK;
        return gl('circle', colour, size, 'border-style:dashed;background:' + (n.open?.sessionLive ? colour + '55' : 'var(--shellBg)') + ';');
      }
      return isSharedKey(n.lane) ? gl(null, null, size) : glyphOf(n.lane, size);
    };
    const mergeOf = id => (kids[id] || []).find(c => N[c].kind === 'shared');
    const nodes = Object.values(N);
    const STEPS = nodes.filter(n => n.kind === 'step');
    const OPEN = nodes.filter(n => n.kind === 'open');
    const axis = timeAxis(nodes, D.now);
    // Rows: the most recent brane above the shared world, the next three below, the rest share one quiet lane.
    // Several repos: each repo's shared world, then its newest branes, then its quiet lane, in config order.
    const recent = {};
    nodes.filter(n => n.kind !== 'shared').forEach(n => { if (!isSharedKey(n.lane)) recent[n.lane] = Math.max(recent[n.lane] == null ? -1 : recent[n.lane], n.rank); });
    const appsKey = LANES[APPS_KEY] ? APPS_KEY : null;
    const byRecent = Object.keys(recent).filter(k => k !== appsKey).sort((a, b) => recent[b] - recent[a]);
    const LY = {}, QUIET = {}, HOME = {};
    let above = [], below = [], quiet = [], ROWS = [], GAP = 98;
    const isOpenWorldBrane = lane => {
      if (!lane || !Array.isArray(lane.states) || !lane.states.length) return false;
      return lane.states.some(s => s && (
        s.kind === 'open' ||
        Boolean(s.open) ||
        (Boolean(s.episode) && (s.open?.state === 'live' || s.open?.state === 'idle' || s.open?.state === 'done' || s.open?.state === 'pr-open' || s.open?.state === 'ended' || s.open?.sessionLive))
      ));
    };
    if (!multi) {
      const g = GROUPS[0];
      above = appsKey ? [appsKey] : byRecent.slice(0, 1); below = byRecent.slice(appsKey ? 0 : 1, appsKey ? 3 : 4);
      const openUnshown = Object.keys(LANES).filter(k => !isSharedKey(k) && k !== appsKey && !above.includes(k) && !below.includes(k) && isOpenWorldBrane(LANES[k]));
      below = below.concat(openUnshown);
      quiet = Object.keys(LANES).filter(k => !isSharedKey(k) && !above.includes(k) && !below.includes(k));
      above.forEach(k => { LY[k] = 182; }); LY[g.shared] = 320; below.forEach((k, i) => { LY[k] = 440 + i * 98; }); LY[otherOf(g)] = 440 + below.length * 98 - 6;
      ROWS = above.concat(LANES[g.shared] ? [g.shared] : [], below, quiet.length ? [otherOf(g)] : []);
      QUIET[otherOf(g)] = quiet; HOME[dipOf(g)] = g.shared;
    } else {
      const per = GROUPS.length === 2 ? 2 : GROUPS.length === 3 ? 1 : 0;
      GROUPS.forEach(g => {
        const groupLanes = Object.keys(LANES).filter(k => k !== appsKey && groupOf(k) === g && !isSharedKey(k));
        const openWorld = groupLanes.filter(k => isOpenWorldBrane(LANES[k]));
        const recentNonOpen = byRecent.filter(k => groupOf(k) === g && !openWorld.includes(k)).slice(0, per);
        const shown = openWorld.concat(recentNonOpen);
        const q = groupLanes.filter(k => !shown.includes(k));
        ROWS.push(g.shared, ...shown); below.push(...shown); quiet.push(...q);
        if (q.length) { ROWS.push(otherOf(g)); QUIET[otherOf(g)] = q; }
        HOME[dipOf(g)] = g.shared;
      });
      if (appsKey) ROWS.unshift(appsKey);
      // Grouped by app: the lanes holding the episodes that ran an app sit right under the Apps lane.
      if (appsKey && opts.group === 'app') {
        const ran = [...new Set((D.links || []).filter(k => k.ran && N[k.to]).map(k => N[k.to].lane))].filter(k => k !== appsKey && !isSharedKey(k));
        ran.forEach(k => {
          if (ROWS.includes(k)) ROWS.splice(ROWS.indexOf(k), 1);
          quiet = quiet.filter(x => x !== k);
          Object.keys(QUIET).forEach(r => {
            QUIET[r] = QUIET[r].filter(x => x !== k);
            if (!QUIET[r].length) { delete QUIET[r]; ROWS.splice(ROWS.indexOf(r), 1); }
          });
          if (!below.includes(k)) below.push(k);
        });
        ROWS.splice(1, 0, ...ran);
      }
      GAP = Math.min(98, (716 - 160) / Math.max(1, ROWS.length - 1));
      ROWS.forEach((r, i) => { LY[r] = 160 + i * GAP; });
    }
    const rowOf = id => { const n = N[id], g = groupOf(n.lane); return n.kind === 'shared' ? g.shared : isSharedKey(n.lane) ? dipOf(g) : LY[n.lane] != null ? n.lane : otherOf(g); };
    const rowY = r => HOME[r] ? LY[HOME[r]] + (multi ? Math.round(GAP * 0.45) : 44) : LY[r];
    const isDip = r => !!HOME[r], isOther = r => !!QUIET[r] || r === 'other';
    const homeRow = r => HOME[r] || r;
    const lastStep = key => STEPS.filter(n => n.lane === key).sort((a, b) => b.rank - a.rank)[0];
    const lastState = key => ((LANES[key] && LANES[key].states) || []).reduce((a, s) => !a || s.rank > a.rank ? s : a, null);
    const aliasOf = {}; (D.aliases || []).forEach(a => { if (N[a.target]) aliasOf[a.id] = a.target; });
    const ranLinks = (D.links || []).filter(k => k.ran && N[k.from] && N[k.to]).length;
    return { D, LANES, N, parents, kids, SH, ...axis, MAXU: axis.LX.length - 1, STEPS, OPEN, above, below, quiet, LY, ROWS,
      GROUPS, multi, GAP, QUIET, groupOf, repoAccentOf, activityElevationOf, isOpenWorldBrane, isDip, isOther, homeRow, aliasOf, appsKey, ranLinks,
      nameOf, laneTitle, glyphOf, glyphOfNode, recordKind, recordLabel, isWorldMerge, activityLabel, mergeOf, rowOf, rowY, lastStep, lastState };
  }

  // ---------- Layout of the visible graph at one zoom (XS) ----------
  const isCluster = id => typeof id === 'string' && id.startsWith('c:');
  function layoutGraph(T, XS, selectedID) {
    const { N, timeIndex } = T, POS = {}, REP = {}, DISP = {};
    Object.keys(N).forEach(id => {
      POS[id] = [XS[timeIndex.get(id)], T.rowY(T.rowOf(id))];
    });
    // Collapse dense runs on each row into a count bubble.
    const byRow = {};
    Object.keys(POS).forEach(id => { (byRow[T.rowOf(id)] = byRow[T.rowOf(id)] || []).push(id); });
    Object.entries(byRow).forEach(([row, ids]) => {
      ids.sort((a, b) => POS[a][0] - POS[b][0] || N[a].rank - N[b].rank);
      const SEP = isSharedKey(row) ? 15 : 19;
      let g = [];
      const flush = () => {
        if (!g.length) return;
        const separate = g.length > 1 && g.includes(selectedID);
        if (separate) {
          REP[selectedID] = selectedID;
          DISP[selectedID] = {x:POS[selectedID][0], y:POS[selectedID][1], ids:[selectedID], row};
          g = g.filter(id => id !== selectedID);
        }
        const rep = g.length === 1 ? g[0] : 'c:' + g[0];
        const x = g.reduce((sum, id) => sum + POS[id][0], 0) / g.length;
        const y = POS[g[0]][1] + (separate && Math.abs(x - POS[selectedID][0]) < 24 ? 24 : 0);
        g.forEach(id => { REP[id] = rep; });
        DISP[rep] = {x, y, ids:g, row};
        g = [];
      };
      ids.forEach(id => { if (g.length && POS[id][0] - POS[g[g.length - 1]][0] >= SEP) flush(); g.push(id); });
      flush();
    });
    // Labels thin out: newest first, one per ~112 px on a row.
    const LABELED = new Set();
    const lastX = {};
    Object.keys(DISP).filter(id => !isCluster(id)).sort((a, b) => DISP[b].x - DISP[a].x).forEach(id => {
      const d = DISP[id], n = N[id];
      if (n.kind === 'shared' || T.isDip(d.row)) return;
      if (lastX[d.row] == null || lastX[d.row] - d.x >= 112) { LABELED.add(id); lastX[d.row] = d.x; }
    });
    return { POS, REP, DISP, LABELED };
  }

  // ---------- Brane view: world/surface-stack/v1 as bars, the front card and the rail ----------
  const tagOf = c => c.kind === 'shared' ? `Shared ${c.pr ? '#' + c.pr : c.label}` : (c.episode || c.label);
  function stackBars(cols, dir) {
    const shown = (cols || []).slice(0, 3), nc = Math.max(1, shown.length), cw = (1180 - (nc - 1) * 12) / nc, out = [];
    shown.forEach((col, c) => {
      const near = dir < 0 ? col.cards.slice().reverse() : col.cards;
      near.slice(0, 3).forEach((card, i) => {
        const dd = i + 1, shrink = (dd - 1) * 24;
        out.push({ key: (dir < 0 ? 'u:' : 'd:') + card.id, card, col, dd,
          width: cw - shrink, ml: -590 + c * (cw + 12) + shrink / 2, top: dir < 0 ? 106 - (dd - 1) * 46 : 796 + (dd - 1) * 46,
          op: Math.max(0.35, 1 - (dd - 1) * 0.28), z: 39 - dd, dir, laneLab: nc > 1 && dd === 1 ? (col.brane === 'shared' ? 'Shared world' : col.name || col.brane) : '' });
      });
    });
    return out;
  }
  function barHTML(b) {
    const c = b.card, g = c.kind === 'shared' ? gl('circle', SHARED_INK, 11) : isSharedKey(b.col.brane) ? gl(null, null, 11) : gl(b.col.glyph, b.col.colour, 11);
    const t = cleanTitle(c.title);
    return `<span class="a">${b.dir < 0 ? '↑' : '↓'}</span>${g}<span class="tag">${esc(tagOf(c))}</span>${t ? `<span class="ttl">${esc(t)}</span>` : ''}<span style="flex:1"></span><span class="w">${esc(c.rel)}</span>${c.badge > 0 ? `<span class="nb inl">${c.badge}</span>` : ''}${b.laneLab ? `<span class="ln">${esc(b.laneLab)}</span>` : ''}`;
  }

  const chip = (id, label, glyphHtml, via, mono, tip, extra = '') => `<button type="button" class="chip${mono ? ' mono-l' : ''}" data-go="${esc(id)}"${tip ? ` data-tip="${esc(tip)}"` : ''}${extra}>${glyphHtml}<span class="lb">${esc(label)}</span>${via ? `<span class="via">${esc(via)}</span>` : ''}</button>`;
  // stateChip names a state from the stack, glyphed by its lane in the model when the model has it.
  const stateChip = (T, s, via) => {
    if (!s) return '';
    const n = (T && T.N[s.id]) || s;
    const g = n.kind === 'shared' ? gl('circle', SHARED_INK, 10) : T && n.lane && !isSharedKey(n.lane) ? T.glyphOf(n.lane, 10) : gl(null, null, 10);
    return chip(n.id, n.kind === 'shared' ? (n.pr ? `#${n.pr}` : n.label) : (n.episode || n.label), g, via, false, 'node:' + n.id);
  };
  const ACT = { you: ['var(--you)', 'var(--onYou)', 'var(--you)'], agent: ['#eaf1f7', '#2f6690', '#b9cfe1'], world: ['#f6f8fa', '#526677', '#dce3e8'], review: ['#f1edf6', '#6b4f8a', '#d6cbe4'], loop: ['#eaf3ee', '#3f7a5e', '#c3dccf'] };
  const WHO = { you: 'You', agent: 'Agent', world: 'World', review: 'Review', loop: 'Loop' };

  function verdict(graders, rounds, firstPass, minutes) {
    if (!graders) return '';
    const [a, b] = String(graders).split('/').map(Number);
    let s = a === b ? `Passed all ${b} checks` : `${a} of ${b} checks passed`;
    s += firstPass ? ' on the first round' : rounds > 1 ? ` after ${rounds} rounds` : rounds === 1 ? ' in one round' : '';
    return s + (minutes != null ? ` · ${minutes} agent-minutes` : '');
  }

  const FILE_STATUS = new Map([['A', 'Added'], ['M', 'Modified'], ['D', 'Deleted']]);

  function pathAttribute(path) {
    // HTML normalizes literal CR before tokenizing attributes.
    return esc(path).replace(/\r/g, '&#13;');
  }

  function filePathHTML(path, source, origin = '') {
    const name = `<code>${esc(path)}</code>`;
    if (!source) return name;
    const version = source === 'episode-read' ? 'recorded read' : source === 'episode-write' ? 'recorded write' : '';
    return `<button type="button" class="file-path" data-file-path="${pathAttribute(path)}" data-file-source="${source}"${origin ? ` data-file-origin="${esc(origin)}"` : ''}${version ? ` aria-label="Preview ${version} of ${pathAttribute(path)}"` : ''}>${name}</button>`;
  }

  function dirOfPath(path) {
    const clean = String(path || '');
    const slash = clean.lastIndexOf('/');
    return slash > 0 ? clean.slice(0, slash) : '(worktree root)';
  }

  const LIVE_READ_TOOLS = /^(?:ailang-read|workspace-read|workspace-read-image|workspace-list|workspace-search|workspace-glob|workspace-grep|workspace-stat|workspace-checkpoint-diff|app-run-list|app-run-read|read|read_file|list_dir|find_by_name|grep|grep_search|glob|search|ls|cat|stat|episode-summary)$/i;

  function liveCheckpointKind(item) {
    if (!item || typeof item !== 'object') return '';
    const kind = String(item.kind || '').toLowerCase();
    if (kind === 'checkpoint' || kind === 'workspace-checkpoint') return 'checkpoint';
    if (kind === 'restore' || kind === 'workspace-restore') return 'restore';
    const tool = String(item.tool || '').toLowerCase();
    if (tool === 'workspace-checkpoint') return 'checkpoint';
    if (tool === 'workspace-restore') return 'restore';
    const title = String(item.title || '');
    if (/\bworkspace-restore\b/i.test(title)) return 'restore';
    if (/\bworkspace-checkpoint\b(?!-diff)/i.test(title)) return 'checkpoint';
    return '';
  }

  function checkpointIdOf(item) {
    if (!item || typeof item !== 'object') return '';
    const direct = String(item.checkpointId || item.checkpoint_id || '').trim();
    if (direct) return direct;
    for (const field of [item.target, item.title, item.summary, item.detail, item.ref]) {
      const m = /\b(cp-\d{2,}-[a-z0-9]{4,32})\b/i.exec(String(field || ''));
      if (m) return m[1];
    }
    return '';
  }

  function checkpointLabelOf(item, cpKind, cpId) {
    const direct = String(item?.label || '').trim();
    if (direct) return direct;
    let raw = String(item?.title || '').trim();
    raw = raw.replace(/\bworkspace-(?:checkpoint|restore)\b/gi, '').trim();
    if (cpId) raw = raw.replace(cpId, '').trim();
    raw = raw.replace(/^[:\-·–—\s]+|[:\-·–—\s]+$/g, '');
    if (raw) return raw;
    const failed = ['denied', 'failed', 'refused'].includes(String(item?.status || '').toLowerCase());
    if (cpKind === 'restore') return failed ? 'Restore workspace checkpoint' : 'Restored workspace checkpoint';
    return failed ? 'Workspace checkpoint' : 'Saved workspace checkpoint';
  }

  function checkpointEventsOf(F, activity, liveFeed) {
    const out = [], seen = new Set();
    const push = (item, fallbackKind = '') => {
      if (!item || typeof item !== 'object') return;
      const cpKind = liveCheckpointKind(item) || (fallbackKind === 'restore' ? 'restore' : (fallbackKind === 'checkpoint' ? 'checkpoint' : ''));
      if (!cpKind) return;
      const cpId = checkpointIdOf(item);
      const label = checkpointLabelOf(item, cpKind, cpId);
      const entry = Number.isSafeInteger(item.entry) && item.entry > 0 ? item.entry : 0;
      const at = String(item.at || item.created_at || item.createdAt || '');
      const status = String(item.status || '');
      const key = cpId ? `${cpKind}\0${cpId}\0${entry || at}` : `${cpKind}\0${entry}\0${at}\0${label}`;
      if (seen.has(key)) return;
      seen.add(key);
      const summaryBits = [];
      if (item.summary) summaryBits.push(String(item.summary));
      else {
        if (Number.isSafeInteger(item.files_changed)) summaryBits.push(`${item.files_changed} file${item.files_changed === 1 ? '' : 's'} changed`);
        if (Number.isSafeInteger(item.total_reverted)) summaryBits.push(`${item.total_reverted} file${item.total_reverted === 1 ? '' : 's'} reverted`);
      }
      out.push({ kind: cpKind, cpId, label, summary: summaryBits.join(' · '), status, entry, at });
    };
    for (const cp of (Array.isArray(activity?.checkpoints) ? activity.checkpoints : [])) push(cp, 'checkpoint');
    for (const cp of (Array.isArray(F?.checkpoints) ? F.checkpoints : [])) push(cp, 'checkpoint');
    for (const item of (Array.isArray(liveFeed?.entries) ? liveFeed.entries : [])) push(item);
    return out;
  }

  function filesTabHTML(F, activity, liveFeed = null) {
    const groups = [], options = [];
    const episode = F.trajectoryEpisode || F.run?.episode;
    const checkpoints = checkpointEventsOf(F, activity, liveFeed);
    if (checkpoints.length) {
      const cpRows = checkpoints.map(ev => {
        const failed = ['denied', 'failed', 'refused'].includes(ev.status.toLowerCase());
        const pill = ev.kind === 'restore'
          ? `<span class="live-checkpoint-pill is-restore">${failed ? '↺ Restore' : '↺ Restored'}</span>`
          : `<span class="live-checkpoint-pill is-checkpoint">◆ Checkpoint</span>`;
        const idChip = ev.cpId ? `<code class="live-checkpoint-id">${esc(ev.cpId)}</code>` : '';
        const statusChip = liveEntryStatusHTML(ev.status);
        const summary = ev.summary ? `<span class="file-checkpoint-summary">${esc(ev.summary)}</span>` : '';
        const tm = convTimeOf(ev.at);
        const meta = [ev.entry ? `#${ev.entry}` : '', tm].filter(Boolean).join(' · ');
        const searchKey = [ev.kind === 'restore' ? 'workspace-restore' : 'workspace-checkpoint', ev.cpId, ev.label, ev.summary].filter(Boolean).join(' ');
        return `<li class="file-change file-checkpoint-row is-${ev.kind}" data-file-row="${pathAttribute(searchKey)}" data-file-checkpoint="${ev.kind}">
          <span class="file-checkpoint-lead">${pill}</span>
          <span class="file-checkpoint-main">${idChip}<span class="file-checkpoint-label">${esc(ev.label)}</span>${statusChip}${summary}</span>
          ${meta ? `<span class="file-activity-meta file-checkpoint-meta">${esc(meta)}</span>` : ''}
        </li>`;
      }).join('');
      options.push('<option value="checkpoints">Checkpoints &amp; restores</option>');
      groups.push(`<section class="file-activity-group file-checkpoints-group" data-file-group="checkpoints" data-files-checkpoints="1"><h3>Checkpoints &amp; restores <span>${checkpoints.length}</span></h3><ul class="file-list">${cpRows}</ul></section>`);
    }
    const addGroup = (kind, title, rows, describe, source = '', groupByDir = false) => {
      if (!rows.length) return;
      const renderRow = (row, index) => {
        const metadata = describe(row);
        const side = source === 'committed' && row.status === 'D' ? 'before' : 'after';
        const dlHref = source && F?.brane && F?.id && row.path ? blobPath(F.brane, F.id, row.path, side, source, true) : '';
        return `<li class="file-change file-activity-row" data-file-row="${pathAttribute(row.path)}">
          <span class="file-activity-meta">${esc(metadata)}</span>${filePathHTML(row.path, source, kind + ':' + index)}${fileDownloadLinkHTML(dlHref, row.path, 'file-row-download')}</li>`;
      };
      let body = '';
      if (groupByDir && rows.length > 8) {
        const byDir = new Map();
        rows.forEach((row, index) => {
          const dir = dirOfPath(row.path);
          if (!byDir.has(dir)) byDir.set(dir, { rows: [], totalCount: 0 });
          const bucket = byDir.get(dir);
          bucket.rows.push(renderRow(row, index));
          bucket.totalCount += Number.isSafeInteger(row.count) && row.count > 0 ? row.count : 1;
        });
        const dirs = [...byDir.entries()].sort((a, b) => b[1].totalCount - a[1].totalCount || a[0].localeCompare(b[0]));
        body = dirs.map(([dir, bucket], dirIdx) => {
          const countNote = `${bucket.rows.length} file${bucket.rows.length === 1 ? '' : 's'}${bucket.totalCount > bucket.rows.length ? ' · ' + bucket.totalCount + ' reads' : ''}`;
          return `<details class="file-dir-group" data-file-dir${dirIdx < 2 ? ' open' : ''}><summary><span>${esc(dir)}</span><small>${esc(countNote)}</small></summary><ul class="file-list">${bucket.rows.join('')}</ul></details>`;
        }).join('');
      } else {
        body = `<ul class="file-list">${rows.map(renderRow).join('')}</ul>`;
      }
      options.push(`<option value="${kind}">${title}</option>`);
      groups.push(`<section class="file-activity-group" data-file-group="${kind}"><h3>${title} <span>${rows.length}</span></h3>${body}</section>`);
    };
    const mentions = (row, word) => Number.isSafeInteger(row.count) && row.count > 0 ? `${row.count} ${word}${row.count === 1 ? '' : 's'}` : '';
    const writeActions = new Map([['workspace-write', 'write'], ['workspace-edit', 'edit'], ['write', 'write'], ['edit', 'edit'], ['patch', 'patch']]);
    const writeDescription = row => {
      const action = writeActions.get(row.op);
      return [mentions(row, 'write'), action ? 'Last: ' + action : ''].filter(Boolean).join(' · ');
    };
    let message = '';
    if (episode) {
      if (activity == null) {
        message = '<p class="muted" role="status">Loading episode file activity…</p>';
      } else if (activity.status === 'complete' || activity.status === 'partial') {
        const reads = activity.reads || [], writes = activity.writes || [], produced = activity.produced || [];
        addGroup('writes', 'Written', writes, writeDescription, 'episode-write');
        addGroup('produced', 'Changes observed after commands', produced, row => mentions(row, 'observation'));
        addGroup('reads', 'Read', reads, row => mentions(row, 'read'), 'episode-read', true);
        if (activity.status === 'partial') {
          const omitted = Object.values(activity.omitted || {}).reduce((a,n) => a + (Number(n) || 0), 0);
          message = `<p class="muted">Episode file activity is partial.${omitted ? ' Some path records were omitted.' : ''}${activity.deltaGaps ? ' Some command changes could not be enumerated.' : ''}</p>`;
        } else if (!reads.length && !writes.length && !produced.length) {
          message = '<p class="muted">No file activity was recorded for this episode.</p>';
        } else if (reads.length && !writes.length && !produced.length) {
          message = '<p class="muted">No writes recorded.</p>';
        }
      } else {
        message = '<p class="muted">Episode file activity is unavailable.</p>';
      }
    }

    const landed = F.landedFiles || [];
    const merge = F.kind === 'step' || F.parents?.length > 1 || F.commits?.some(commit => commit.kinds?.includes('merge'));
    addGroup('committed', merge ? 'In the merge' : 'In the commit', landed, row => FILE_STATUS.get(row.status) || 'Changed', 'committed');
    const historical = !episode || activity?.status === 'unavailable';
    const recordedReads = historical ? (F.reads || []).flatMap(group => (group.files || []).map(file => ({...file, from: group.label}))) : [];
    addGroup('recorded-reads', 'Recorded step reads', recordedReads, row => [mentions(row, 'read'), row.from].filter(Boolean).join(' · '));
    const recordedWrites = historical && Array.isArray(F.files);
    if (recordedWrites) addGroup('recorded', 'Recorded step changes', F.files, row => FILE_STATUS.get(row.status) || 'Changed');
    const missing = Math.max(0, (F.landedFileCount || 0) - landed.length);
    const landedGap = missing ? `<p class="muted">${missing} committed file path${missing === 1 ? '' : 's'} unavailable.</p>`
      : F.landedFileCount === 0 ? '<p class="muted">No committed file changes.</p>' : '';

    const recordedGap = recordedWrites
      ? F.filesTruncated > 0 ? `<p class="muted">${F.filesTruncated} recorded step file path${F.filesTruncated === 1 ? '' : 's'} unavailable.</p>`
        : !F.files.length ? '<p class="muted">No recorded step file changes.</p>' : ''
      : '';
    const filters = groups.length ? `<div class="file-activity-filters">
        <label>Filter paths <input type="search" data-file-filter spellcheck="false" autocomplete="off"></label>
        ${options.length > 1 ? `<label>Activity <select data-file-kind><option value="">All activity</option>${options.join('')}</select></label>` : ''}
      </div><p class="muted" data-file-empty role="status" hidden>No paths match these filters.</p>` : '';
    return `<div class="node-files-tab">${filters}${message}${landedGap}${recordedGap}${groups.join('')}${!groups.length && !message && !landedGap && !recordedGap ? '<p class="muted">No file records are available for this node.</p>' : ''}</div>`;
  }

  // Render the recorded request as a document. Text is escaped before any markup is added.
  // Links, images and embedded HTML remain inert in an agent-supplied request.
  function taskDocument(text) {
    const inline = line => line.split(/(`[^`\n]+`|\*\*[^*\n]+\*\*)/g).map(part => {
      if (part.startsWith('`') && part.endsWith('`') && part.length > 2) return '<code>' + esc(part.slice(1,-1)) + '</code>';
      if (part.startsWith('**') && part.endsWith('**') && part.length > 4) return '<strong>' + esc(part.slice(2,-2)) + '</strong>';
      return esc(part);
    }).join('');
    const lines = text.replace(/\r\n?/g, '\n').split('\n'), blocks = [];
    const fence = /^ {0,3}(`{3,}|~{3,})(.*)$/;
    const heading = /^ {0,3}(#{1,6})\s+(.*)$/;
    const list = /^\s*(?:(\d+)\.|[-*+])\s+(.*)$/;
    for (let i = 0; i < lines.length;) {
      const line = lines[i++];
      if (!line.trim()) continue;
      const marker = line.match(fence);
      if (marker) {
        const code = [];
        while (i < lines.length) {
          const next = lines[i++], closing = next.match(fence);
          if (closing && closing[1][0] === marker[1][0] && closing[1].length >= marker[1].length && !closing[2].trim()) break;
          code.push(next);
        }
        blocks.push('<pre><code>' + esc(code.join('\n')) + '</code></pre>');
        continue;
      }
      const h = line.match(heading);
      if (h) {
        const level = Math.min(6, 3 + h[1].length);
        blocks.push('<h' + level + '>' + inline(h[2]) + '</h' + level + '>');
        continue;
      }
      const item = line.match(list);
      if (item) {
        const tag = item[1] ? 'ol' : 'ul';
        const items = [item[2]];
        while (i < lines.length) {
          const next = lines[i].match(list);
          if (!next || Boolean(next[1]) !== Boolean(item[1])) break;
          items.push(next[2]); i++;
        }
        const start = item[1] && item[1] !== '1' ? ' start="' + Number(item[1]) + '"' : '';
        blocks.push('<' + tag + start + '>' + items.map(v => '<li>' + inline(v) + '</li>').join('') + '</' + tag + '>');
        continue;
      }
      const paragraph = [line];
      while (i < lines.length && lines[i].trim() && !heading.test(lines[i]) && !list.test(lines[i]) && !fence.test(lines[i])) paragraph.push(lines[i++]);
      blocks.push('<p>' + paragraph.map(inline).join('\n') + '</p>');
    }
    return blocks.join('');
  }

  function taskHTML(F) {
    const text = F.taskBody || F.task;
    if (!text) return '';
    return `<section class="task-request"><h3>${F.taskBody ? 'Task request' : 'Task title'}</h3>
      <div class="task-document">${taskDocument(text)}</div>
      ${F.taskRedacted ? '<p class="muted">Sensitive task text was redacted.</p>' : ''}</section>`;
  }

  function commitHTML(F) {
    if (!F.commits?.length) return '';
    return F.commits.map(c => {
      const kind = c.kinds.includes('episode-finish') ? 'Episode finish commit' : c.kinds.includes('branch-tip') ? 'Branch tip commit' : 'Merge commit';
      return `<section class="commit-message"><h3>${kind} <code>${esc(c.id.split(':').pop().slice(0, 8))}</code></h3>
        <p class="commit-subject">${esc(c.subject)}</p>${c.body ? `<div class="commit-body">${esc(c.body)}</div>` : ''}
        ${c.redacted ? '<p class="muted">Sensitive commit text was redacted.</p>' : ''}</section>`;
    }).join('');
  }

  function recordedHeadingHTML(F, title, summary) {
    const rawTitle = F.fullTitle || F.title || '';
    const rawSummary = F.fullSummary || F.summary || '';
    const fullTitle = rawTitle && (rawTitle !== title || rawTitle.length > 60);
    const fullSummary = rawSummary && (rawSummary !== summary || rawSummary.length > 100);
    const titleLabel = F.kind === 'shared' ? (F.pr ? 'Recorded merge title' : 'Recorded commit title') : 'Recorded title';
    if (!fullTitle && !fullSummary) return '';
    return `<details class="stack-disclosure recorded-heading"><summary>${fullTitle && fullSummary ? titleLabel + ' and summary' : fullTitle ? titleLabel : 'Recorded summary'}</summary>
      ${fullTitle ? `<div class="recorded-text">${esc(rawTitle)}</div>` : ''}
      ${fullSummary ? `<div class="recorded-text">${esc(rawSummary)}</div>` : ''}</details>`;
  }

  function runTime(seconds) {
    if (seconds < 60) return seconds + ' s';
    const h = Math.floor(seconds / 3600), m = Math.floor(seconds / 60) % 60;
    return h ? h + ' h ' + m + ' min' : m + ' min ' + (seconds % 60) + ' s';
  }

  const EFFECT_LABELS = {
    'Workspace.Read': 'Read files', 'Workspace.Write': 'Write files',
    'Workspace.Delete': 'Delete files', 'Workspace.Exec': 'Run commands',
    'Ailang.Check': 'Check AILANG', 'Ailang.Run': 'Run AILANG',
    'Ailang.RunEnv': 'Run AILANG (env)', 'Ailang.RunNet': 'Run AILANG (net)',
    'Ailang.CLI': 'AILANG CLI', 'Ailang.Discover': 'Search AILANG docs',
    'Net.Proxy': 'Egress proxy',
  };
  const effectLabel = effect => Object.hasOwn(EFFECT_LABELS, effect) ? EFFECT_LABELS[effect] : effect;

  function collectPermissions(permissions) {
    const sessions = permissions?.sessions || [];
    const byScope = new Map();
    let overlapping = false;
    const key = g => JSON.stringify([g.effect, g.scopeKey ?? g.scope]);
    // One episode spends against a shared counter for each permission and scope.
    // Simultaneous credentials offer alternative ceilings, never additive credit.
    for (const session of sessions) {
      for (const grant of session.grants || []) {
        const id = key(grant), prev = byScope.get(id), active = (grant.state || session.state) === 'active';
        if (prev?.active && active) overlapping = true;
        if (!prev || (active && !prev.active) || (active === prev.active &&
            (active ? grant.budget > prev.grant.budget : (session.createdAt || '') > (prev.session.createdAt || '')))) {
          byScope.set(id, {grant, session, active});
        }
      }
    }
    for (const grant of permissions?.observed || []) {
      if (!byScope.has(key(grant))) byScope.set(key(grant), {grant, session: {}, active:false});
    }
    const list = [...byScope.values()].sort((a,b) => a.grant.effect.localeCompare(b.grant.effect) || a.grant.scope.localeCompare(b.grant.scope));
    return { sessions, list, overlapping };
  }

  function overviewPermissionsHTML(permissions) {
    if (!permissions) return '';
    const { list } = collectPermissions(permissions);
    if (!list.length) return '';
    const number = n => n.toLocaleString('en-US');
    const used = list.filter(({grant:g}) => (g.used || 0) > 0 || Boolean(g.reserved))
      .sort((a,b) => (b.grant.used || 0) - (a.grant.used || 0));
    if (!used.length) return '';
    const chips = used.map(({grant:g}) =>
      `<span class="budget-chip"><b>${esc(effectLabel(g.effect))}</b> <code>${esc(number(g.used || 0))}${g.budget != null ? ' / ' + esc(number(g.budget)) : ''}</code></span>`
    );
    return `<div class="sect overview-budgets"><div class="overview-budgets-head"><span class="l">Active budgets</span><button type="button" class="link-btn" data-jump-tab="audit">Audit →</button></div>
      <div class="budget-chips">${chips.join('')}</div></div>`;
  }

  function permissionsHTML(permissions) {
    if (!permissions) return '';
    const { sessions, list, overlapping } = collectPermissions(permissions);
    const number = n => n.toLocaleString('en-US');
    const stateLabel = state => ({active:'Active',expired:'Expired',revoked:'Revoked',unavailable:'Grant details unavailable',observed:'Historical use','revoked-or-unavailable':'Credential unavailable'})[state] || 'Recorded';
    const renderRow = ({grant:g, session, active}) => {
      const metrics = [];
      metrics.push(g.used != null ? number(g.used) + ' used' : 'Limit only');
      if (g.budget != null) metrics.push('limit ' + number(g.budget));
      if (g.reserved) metrics.push(number(g.reserved) + ' reserved');
      if (active && g.remaining != null) metrics.push(number(g.remaining) + ' left');
      if (!active) {
        if (g.ledgerRemaining != null) metrics.push(number(g.ledgerRemaining) + ' unused');
        metrics.push(stateLabel(g.state || session.state));
      }
      const isUsed = (g.used || 0) > 0 || Boolean(g.reserved);
      const hasMeter = active && isUsed && Number.isFinite(g.used) && Number.isFinite(g.budget) && g.budget > 0;
      const pct = hasMeter ? Math.min(100, Math.max(1, Math.round((g.used / g.budget) * 1000) / 10)) : 0;
      const warn = hasMeter && g.remaining != null && g.remaining <= g.budget * 0.15;
      const meter = hasMeter ? `<span class="perm-meter${warn ? ' is-warn' : ''}" aria-hidden="true"><i style="width:${pct}%"></i></span>` : '';
      return `<li class="perm-row${isUsed ? ' is-used' : ''}"><span class="perm-name"><b>${esc(effectLabel(g.effect))}</b> <small class="perm-scope muted">${esc(g.scope)}</small></span> <span class="perm-metrics">${esc(metrics.join(' · '))}</span>${meter}</li>`;
    };
    const isQuietActive = ({grant:g, active}) => active && !g.reserved && (g.used === 0 || g.used == null);
    const primary = list.filter(item => !isQuietActive(item))
      .sort((a, b) => (b.grant.used || 0) - (a.grant.used || 0) || a.grant.effect.localeCompare(b.grant.effect) || a.grant.scope.localeCompare(b.grant.scope));
    const quiet = list.filter(isQuietActive);
    const allUnmeasured = quiet.length > 0 && quiet.every(({grant:g}) => g.used == null);
    const collapseQuiet = quiet.length > 0 && (primary.length > 0 || quiet.length >= 3);
    let bodyHTML = '';
    if (!list.length) {
      bodyHTML = '<p class="muted">Grant details unavailable.</p>';
    } else if (collapseQuiet) {
      const summaryLabel = allUnmeasured ? `Capability limits · ${quiet.length}` : `Unused capabilities · ${quiet.length}`;
      const calmNote = primary.length ? '' : (allUnmeasured
        ? `<p class="perm-calm muted">${quiet.length} active capability grants enforced (live usage counters require daemon upgrade).</p>`
        : `<p class="perm-calm">No budget spent yet across ${quiet.length} active grants.</p>`);
      bodyHTML = (primary.length ? `<ol class="permission-totals">${primary.map(renderRow).join('')}</ol>` : calmNote) +
        `<details class="stack-disclosure perm-unused" data-detail="unused-grants"><summary>${summaryLabel}</summary><ol class="permission-totals">${quiet.map(renderRow).join('')}</ol></details>`;
    } else {
      bodyHTML = `<ol class="permission-totals">${list.map(renderRow).join('')}</ol>`;
    }
    const history = sessions.map(session => {
      const when = [];
      if (session.createdAt) when.push('Issued ' + exactOf(session.createdAt));
      if (session.expiresAt) when.push((session.state === 'expired' ? 'expired ' : 'expires ') + exactOf(session.expiresAt));
      const grants = (session.grants || []).map(g => {
        const expires = g.expiresAt && g.expiresAt !== session.expiresAt ? ' · expires ' + exactOf(g.expiresAt) : '';
        return `<li><span>${esc(g.effect)} · ${esc(g.scope)}</span> <span>${g.budget != null ? 'Limit ' + esc(number(g.budget)) : 'Limit unavailable'}${esc(expires)}</span></li>`;
      }).join('');
      return `<section class="sect"><b>${esc(stateLabel(session.state))}</b>${when.length ? `<span class="muted">${esc(when.join(' · '))}</span>` : ''}${grants ? `<ol>${grants}</ol>` : ''}</section>`;
    }).join('');
    return `<div class="node-decisions node-permissions">
      ${bodyHTML}
      ${history ? `<details class="stack-disclosure" data-detail="grant-history"><summary>Grant history · ${sessions.length}</summary>${overlapping ? '<p class="muted">Active grants for the same permission and scope share one usage counter. The summary shows the highest active limit. Each credential enforces its own limit.</p>' : ''}${history}</details>` : ''}</div>`;
  }

  function inspectionHTML(F) {
    const run = F.run, github = F.githubChecks;
    const section = (label, body) => `<section class="col node-run-section"><h2 class="colh">${esc(label)}</h2>${body}</section>`;
    const rows = items => `<dl class="node-facts">${items.map(([k,v,note]) => `<dt>${esc(k)}</dt><dd>${esc(v)}${note ? `<div class="muted">${esc(note)}</div>` : ''}</dd>`).join('')}</dl>`;
    let html = '';
    if (run) {
      const harness = [prettyModel(run.harness), prettyModel(run.model)].filter(Boolean).join(' · ');
      const metrics = [['Harness', harness || 'Unrecorded']];
      if (run.launches) {
        metrics.push(['Completed launches', run.launches]);
        metrics.push(['Completed turns', run.turns ?? 'Unreported']);
        if (run.tokens) {
          const tokens = run.tokens, count = n => n.toLocaleString('en-US');
          const cache = [];
          if (tokens.cacheRead != null) cache.push(count(tokens.cacheRead) + ' read from cache');
          if (tokens.cacheWrite != null) cache.push(count(tokens.cacheWrite) + ' written to cache');
          if (tokens.input != null) metrics.push(['Input tokens', count(tokens.input), cache.join(' · ')]);
          else if (cache.length) metrics.push(['Input cache', cache.join(' · ')]);
          if (tokens.output != null) metrics.push(['Output tokens', count(tokens.output), tokens.reasoning != null ? count(tokens.reasoning) + ' reasoning' : '']);
          else if (tokens.reasoning != null) metrics.push(['Reasoning tokens', count(tokens.reasoning)]);
        }
        if (run.costUsd != null) {
          metrics.push(['Provider cost', new Intl.NumberFormat('en-US', {style:'currency',currency:'USD',maximumFractionDigits:6}).format(run.costUsd)]);
        } else {
          metrics.push(['Provider cost', 'Unreported']);
        }
      } else if (F.open?.sessionLive || F.sessionLive) {
        metrics.push(['Session state', 'Active interactive session (seals on finish)']);
      }
      if (run.runtime != null) metrics.push(['Harness runtime',runTime(run.runtime)]);
      if (run.elapsed != null) metrics.push(['Start to finish',runTime(run.elapsed)]);
      html += section('Session & harness', rows(metrics) + (F.cost ? '<div data-episode-cost-breakdown-mount hidden></div>' : ''));
      if (run.permissions) html += section('Permissions & budgets', permissionsHTML(run.permissions));
      if (run.checks?.length) {
        html += section('World finish checks · ' + run.checks.length, rows(run.checks.map(c => [c.name, c.result === 'PASS' ? 'Passed' : 'Failed'])));
      }
    }
    if (github) {
      const checks = github.checks || [];
      const passed = checks.filter(c => (c.conclusion || c.status || '').toUpperCase() === 'SUCCESS').length;
      const label = checks.length ? `GitHub checks · ${passed}/${checks.length} passed` : 'GitHub checks';
      const url = /^https:\/\/github\.com\/[\w.-]+\/[\w.-]+\/pull\/[0-9]+(?:\/checks)?$/.test(github.url) ? github.url.replace(/(?:\/checks)?$/, '/checks') : '';
      const detail = checks.length ? rows(checks.map(c => [c.name, cap(String(c.conclusion || c.status || 'Unknown').toLowerCase().replace(/_/g,' '))])) : '<p>No checks in this snapshot.</p>';
      html += section(label, detail + `<p>Captured ${esc(exactOf(github.capturedAt))}${url ? ` · <a href="${esc(url)}" target="_blank" rel="noopener noreferrer">Open on GitHub</a>` : ''}</p>`);
    }
    return html;
  }

  function humanDecisionsHTML(run) {
    if (!run?.decisions?.length) return '';
    return '<section class="node-decisions"><h3>Human decisions</h3><ol>' + run.decisions.map(d =>
      `<li><span>${esc(d.action)}</span><time datetime="${esc(d.at)}">${esc(exactOf(d.at))}</time></li>`).join('') + '</ol></section>';
  }

  const CONFIRM_ID = /^vr-[0-9a-f]{16}$/;
  const FINISH_NODE_ID = /^([a-z][a-z0-9-]{0,31}):(?:episode|commit):/;
  const finishEpisode = F => F && FINISH_NODE_ID.test(F.id) && (F.kind === 'open' || F.kind === 'step') ? (F.run?.episode || F.episode || '') : '';

  function finishMatchesNode(href, F, aliases) {
    const episode = finishEpisode(F);
    if (!episode || typeof href !== 'string' || !href.startsWith('/surface?')) return false;
    const place = parseAppQuery(href.slice('/surface'.length));
    const repo = FINISH_NODE_ID.exec(F.id)?.[1];
    return !!repo && !!place && place.brane === F.brane && place.brane.startsWith(repo + ':brane:') &&
      place.at === repo + ':episode:' + episode &&
      (place.at === F.id || aliases?.[place.at] === F.id);
  }

  function finishPlaceholder(F) {
    return finishEpisode(F) ? '<section class="node-decisions" data-node-confirmations hidden><h3>Awaiting approval</h3><div data-finish-links></div></section>' : '';
  }

  function trustStripHTML(F, T) {
    const pills = [];
    const isOpen = F.kind === 'open';
    const isEp = Boolean(isOpen || F.episode || F.run);
    if (isEp) {
      const confined = Boolean(F.run || isOpen);
      pills.push(confined
        ? '<span class="trust-seal is-confined" title="Tools and commands execute inside an AILANG World confined worktree"><i>λ</i>World Confined</span>'
        : '<span class="trust-seal is-episode"><i>λ</i>World Episode</span>');
      const humanCount = F.run?.decisions?.length || 0;
      if (humanCount > 0) {
        pills.push(`<span class="trust-seal is-signed" title="Authorized by cryptographic human decision">✓ Human Signed · ${humanCount}</span>`);
      }
      if (F.run?.permissions) {
        const { list } = collectPermissions(F.run.permissions);
        const effects = new Set(list.map(x => x.grant.effect));
        const canWrite = effects.has('Workspace.Write') || effects.has('Workspace.Delete');
        const canRead = effects.has('Workspace.Read');
        const hasExec = effects.has('Workspace.Exec');
        const hasNet = effects.has('Ailang.RunNet');
        pills.push(`<span class="blast-pill ${canWrite ? 'is-neutral' : 'is-safe'}">FS: ${canWrite ? 'worktree R/W' : canRead ? 'read-only' : 'isolated'}</span>`);
        pills.push(`<span class="blast-pill ${hasExec ? 'is-neutral' : 'is-safe'}">Exec: ${hasExec ? 'sandboxed profile' : 'off'}</span>`);
        pills.push(`<span class="blast-pill ${hasNet ? 'is-warn' : 'is-safe'}">${hasNet ? '⚠ Net: allowed' : 'Net: blocked'}</span>`);
        let used = 0, budget = 0;
        for (const { grant } of list) {
          used += Number(grant.used || 0);
          if (Number.isFinite(grant.budget) && grant.budget > 0) budget += grant.budget;
        }
        if (budget > 0) {
          const warn = used / budget >= 0.85;
          pills.push(`<span class="blast-pill is-mono${warn ? ' is-warn' : ''}">Budget: ${used}/${budget} calls</span>`);
        }
      }
      if (F.checks?.graders) {
        const pass = Boolean(F.checks.firstRoundPass);
        pills.push(`<span class="blast-pill ${pass ? 'is-safe' : 'is-neutral'}">✓ ${esc(F.checks.graders)} graders${pass ? ' · 1st pass' : ''}</span>`);
      } else if (isOpen && !F.pr) {
        pills.push('<span class="blast-pill is-gate">Merge gate: Passkey required</span>');
      }
    } else if (F.kind === 'shared') {
      const worldAttested = Boolean(T?.isWorldMerge?.(F));
      if (worldAttested) {
        pills.push('<span class="trust-seal is-signed">✓ World-Attested Merge</span>');
        if (F.pr) pills.push(`<span class="blast-pill is-safe">PR #${esc(F.pr)} · Landed from confined episode</span>`);
      } else {
        pills.push('<span class="trust-seal is-external">○ External Git Commit</span>');
        pills.push('<span class="blast-pill is-muted">No World confinement receipt attached</span>');
      }
    } else {
      pills.push('<span class="trust-seal is-external">○ Unattested Work Step</span>');
    }
    return `<div class="trust-strip" data-trust-strip aria-label="Trust and confinement boundary">${pills.join('')}</div>`;
  }

  function summarizeConvTools(tools) {
    if (!Array.isArray(tools) || !tools.length) return '';
    const groups = new Map();
    for (const raw of tools) {
      let item = typeof raw === 'string' ? { name: raw } : (raw || {});
      if (typeof raw === 'string' && raw.includes(' ')) {
        const sp = raw.indexOf(' '), n = raw.slice(0, sp), rest = raw.slice(sp + 1).trim();
        const isFile = rest && !rest.startsWith('"') && !rest.startsWith('-') && (rest.includes('/') || /\.[a-z0-9]{1,8}$/i.test(rest));
        const parts = rest.split('/').filter(Boolean);
        item = { name: n, target: isFile && parts.length > 2 ? parts.slice(-2).join('/') : rest, file: isFile ? rest : '' };
      }
      const name = String(item.name || '').trim();
      if (!name) continue;
      const target = String(item.target || '').trim();
      const file = String(item.file || '').trim();
      const key = `${name}\0${target}\0${file}`;
      const prev = groups.get(key);
      if (prev) prev.count++;
      else groups.set(key, { name, target, file, count: 1 });
    }
    if (!groups.size) return '';
    const all = [...groups.values()];
    const pills = all.slice(0, 10).map(({ name, target, file, count }) => {
      const isWrite = /write|edit|delete/i.test(name);
      const cls = 'conv-tool-pill' + (isWrite ? ' is-write' : '') + (file ? ' is-clickable' : '');
      const inner = `<b>${esc(name)}</b>${target ? ` <span>${esc(target)}</span>` : ''}${count > 1 ? ` <i>×${count}</i>` : ''}`;
      if (file) {
        return `<button type="button" class="${cls}" data-file-path="${esc(file)}" data-file-source="${isWrite ? 'episode-write' : 'episode-read'}">${inner}</button>`;
      }
      return `<span class="${cls}">${inner}</span>`;
    }).join('');
    const rest = all.length > 10 ? `<span class="conv-tool-pill is-muted">+${all.length - 10} more</span>` : '';
    return `<div class="conv-tools" aria-label="Tools invoked in turn">${pills}${rest}</div>`;
  }

  function convMediaHTML(media, compact = false) {
    if (!Array.isArray(media) || !media.length) return '';
    const imgs = media.filter(x => x && typeof x.url === 'string' && x.url.startsWith('/surface/conversation-media?')).map(x =>
      `<a class="conv-media-link" href="${esc(x.url)}" target="_blank" rel="noopener noreferrer" title="${esc(x.name || 'Attachment')}"><img class="conv-media-img${compact ? ' is-compact' : ''}" src="${esc(x.url)}" loading="lazy" alt="${esc(x.name || 'Uploaded image')}"></a>`
    ).join('');
    return imgs ? `<div class="conv-media">${imgs}</div>` : '';
  }

  function convTimeOf(at) {
    if (!at) return '';
    const ms = Date.parse(at);
    if (!Number.isFinite(ms)) return '';
    const d = new Date(ms);
    const pad = n => String(n).padStart(2, '0');
    return `${pad(d.getUTCHours())}:${pad(d.getUTCMinutes())}:${pad(d.getUTCSeconds())} UTC`;
  }

  function cleanConvLinks(text) {
    return String(text || '').replace(/\[([^\]\n]+)\]\(([^)\s]+)\)/g, (_, label) => label);
  }

  function conversationTabHTML(F, conv, newestFirst = true) {
    const ep = F.trajectoryEpisode || F.run?.episode || F.episode || '';
    if (!conv) {
      return `<div class="conv-tab" data-conv-root><div class="muted">Loading conversation${ep ? ` for ${esc(ep)}` : ''}…</div></div>`;
    }
    const msgs = Array.isArray(conv.messages) ? conv.messages : [];
    const live = conv.status === 'live' || Boolean(F.open?.sessionLive || F.sessionLive);
    const statusBadge = conv.status === 'verified'
      ? '<span class="conv-status is-verified" title="Sealed and SHA-256 verified episode transcript">✓ Verified transcript</span>'
      : conv.status === 'live'
      ? '<span class="conv-status is-live" title="Streaming live from active host session">● Live stream</span>'
      : '<span class="conv-status is-muted">Transcript unavailable</span>';
    const agentBadge = conv.agent ? `<span class="conv-meta">${esc(prettyModel(conv.agent))}</span>` : '';
    const totalCount = Number(conv.total || msgs.length || 0);
    const countBadge = msgs.length ? `<span class="conv-meta" data-conv-count>${totalCount} turn${totalCount === 1 ? '' : 's'}${conv.truncated ? ` (showing latest ${msgs.length})` : ''}</span>` : '';
    const searchRow = msgs.length > 2 ? `<div class="conv-filter-row">
      <input type="search" class="conv-search" data-conv-search placeholder="Search conversation or tools…" aria-label="Search conversation" spellcheck="false" autocomplete="off">
      <div class="conv-order" role="group" aria-label="Speaker filter">
        <button type="button" class="conv-order-btn" data-conv-role="" aria-pressed="true">All</button>
        <button type="button" class="conv-order-btn" data-conv-role="user" aria-pressed="false">You</button>
        <button type="button" class="conv-order-btn" data-conv-role="assistant" aria-pressed="false">Agent</button>
      </div>
    </div>` : '';
    const controls = `<div class="conv-controls">
      ${msgs.length > 1 ? `<div class="conv-order" role="group" aria-label="Turn order">
        <button type="button" class="conv-order-btn" data-conv-order="newest" aria-pressed="${newestFirst}">Newest first</button>
        <button type="button" class="conv-order-btn" data-conv-order="oldest" aria-pressed="${!newestFirst}">Chronological</button>
      </div>
      <button type="button" class="conv-refresh-btn" data-conv-scroll="end" title="Jump to bottom / top">↕ Jump</button>` : ''}
      <button type="button" class="conv-refresh-btn" data-conv-refresh>${live ? 'Refresh' : 'Reload'}</button>
    </div>`;
    const bar = `<div class="conv-bar"><div class="conv-bar-top"><div class="conv-bar-left">${statusBadge}${agentBadge}${countBadge}</div>${controls}</div>${searchRow}</div>`;
    if (!msgs.length) {
      const reason = conv.reason || 'No conversation messages recorded for this episode yet.';
      return `<div class="conv-tab" data-conv-root>${bar}<div class="conv-empty muted">${esc(reason)}</div></div>`;
    }
    const startTurn = Math.max(1, totalCount - msgs.length + 1);
    const indexed = msgs.map((m, idx) => ({ m, turnNo: startTurn + idx }));
    const ordered = newestFirst ? [...indexed].reverse() : indexed;
    const rows = ordered.map(({ m, turnNo }) => {
      const isUser = m.role === 'user';
      const who = isUser ? 'You' : (conv.agent ? prettyModel(conv.agent) : 'Agent');
      const tm = convTimeOf(m.at);
      const toolSearch = (m.tools || []).map(t => typeof t === 'string' ? t : [t?.name, t?.target, t?.file].filter(Boolean).join(' '));
      const hay = [m.text || '', ...toolSearch, '#' + turnNo].join(' ').toLowerCase();
      const body = m.text ? `<div class="task-document conv-body">${taskDocument(cleanConvLinks(m.text))}</div>` : '<div class="muted conv-tool-only">Tool execution step</div>';
      return `<article class="conv-turn ${isUser ? 'is-user' : 'is-assistant'}" data-turn="${turnNo}" data-role="${isUser ? 'user' : 'assistant'}" data-conv-hay="${esc(hay)}">
        <header class="conv-turn-head">
          <span class="conv-role ${isUser ? 'is-user' : 'is-assistant'}">${esc(who)}</span>
          <span class="conv-turn-num">#${turnNo}</span>
          ${tm ? `<span class="conv-time">${esc(tm)}</span>` : ''}
        </header>
        ${body}
        ${convMediaHTML(m.media, false)}
        ${summarizeConvTools(m.tools)}
      </article>`;
    }).join('');
    return `<div class="conv-tab" data-conv-root>${bar}<p class="muted" data-conv-empty hidden>No turns match your filter.</p><div class="conv-list">${rows}</div></div>`;
  }

  function overviewConversationHTML(F, conv) {
    if (!conv) {
      return '<div class="overview-conv-box is-empty"><span class="muted">Loading conversation…</span></div>';
    }
    const msgs = Array.isArray(conv.messages) ? conv.messages : [];
    if (!msgs.length) {
      const note = conv.reason || 'No conversation transcript recorded for this episode.';
      return `<div class="overview-conv-box is-empty"><span class="muted">${esc(note)}</span><button type="button" class="link-btn" data-jump-tab="audit">Inspect Audit →</button></div>`;
    }
    const total = Number(conv.total || msgs.length);
    const recent = msgs.slice(-5);
    const isLive = conv.status === 'live';
    const items = recent.map(m => {
      const isUser = m.role === 'user';
      const who = isUser ? 'You' : (conv.agent ? prettyModel(conv.agent) : 'Agent');
      const cleaned = cleanConvLinks(m.text || '').trim();
      const clipped = cleaned.length > 420 ? cleaned.slice(0, 419).replace(/\s+\S*$/, '') + '…' : cleaned;
      const rendered = clipped
        ? `<div class="task-document overview-conv-md">${taskDocument(clipped)}</div>`
        : '';
      const media = convMediaHTML(m.media, true);
      const tools = !isUser ? summarizeConvTools(m.tools) : '';
      return `<div class="overview-conv-item ${isUser ? 'is-user' : 'is-assistant'}"><span class="conv-role ${isUser ? 'is-user' : 'is-assistant'}">${esc(who)}</span><div class="overview-conv-body">${rendered}${media}${tools}</div></div>`;
    }).join('');
    return `<div class="overview-conv-box">
      <div class="overview-conv-head"><span class="l">${isLive ? '● Live conversation' : '✓ Conversation'} · ${total} turn${total === 1 ? '' : 's'}</span><button type="button" class="link-btn" data-jump-tab="conversation">Open full thread →</button></div>
      <div class="overview-conv-list">${items}</div>
    </div>`;
  }

  function episodeLivePath(episode, brane, at) {
    if (episode) return '/surface/episode-live.json?' + new URLSearchParams({episode});
    if (brane && at) return '/surface/episode-live.json?' + new URLSearchParams({brane, at});
    return '';
  }

  function episodeViewsPath(episode) {
    const ep = String(episode || '').trim();
    if (!ep) return '';
    return '/surface/episode-views.json?' + new URLSearchParams({episode: ep});
  }

  function liveElapsedText(startedAt, updatedAt) {
    const startMs = Date.parse(startedAt || '');
    const endMs = Date.parse(updatedAt || '');
    if (!Number.isFinite(startMs) || !Number.isFinite(endMs) || endMs < startMs) return '';
    const mins = Math.floor((endMs - startMs) / 60000);
    if (mins < 1) return '<1m elapsed';
    if (mins < 60) return `${mins}m elapsed`;
    const hrs = Math.floor(mins / 60), rem = mins % 60;
    return rem ? `${hrs}h ${rem}m elapsed` : `${hrs}h elapsed`;
  }

  function liveStatusMeta(F, liveData) {
    if (!liveData) {
      return F?.open?.sessionLive || F?.sessionLive
        ? { cls: 'is-working', pulse: true, label: 'Connecting…' }
        : { cls: 'is-muted', pulse: false, label: 'Loading…' };
    }
    if (liveData.unavailable || liveData.error) {
      return { cls: 'is-muted', pulse: false, label: 'Unavailable' };
    }
    switch (liveData.agentState) {
      case 'working': return { cls: 'is-working', pulse: true, label: 'Working' };
      case 'waiting-approval': return { cls: 'is-waiting', pulse: true, label: 'Waiting for approval' };
      case 'idle': return { cls: 'is-idle', pulse: Boolean(liveData.live), label: 'Live · Idle' };
      case 'finished': return { cls: 'is-finished', pulse: false, label: '✓ Finished' };
      default: return { cls: 'is-muted', pulse: false, label: 'Session ended' };
    }
  }

  function liveHeaderHTML(F, liveData, opts = {}) {
    const actorFilter = opts.actor || '';
    const autoFollow = opts.autoFollow !== false;
    const status = liveStatusMeta(F, liveData);
    const pulse = status.pulse ? '<span class="live-pulse" aria-hidden="true"></span>' : '';
    const statusPill = `<span class="live-status ${status.cls}" data-live-state="${esc(liveData?.agentState || '')}">${pulse}${esc(status.label)}</span>`;
    const agentText = liveData?.agent ? prettyModel(liveData.agent) : (F?.agent ? prettyModel(F.agent) : '');
    const modelText = liveData?.model ? prettyModel(liveData.model) : (F?.model ? prettyModel(F.model) : '');
    const whoMeta = [agentText, modelText && modelText !== agentText ? modelText : ''].filter(Boolean).join(' · ');
    const calls = Number(liveData?.callCount || 0);
    const notes = Number(liveData?.noteCount || 0);
    const pending = Number(liveData?.pendingCount || 0);
    const liveEntries = Array.isArray(liveData?.entries) ? liveData.entries : [];
    let checkpointCount = 0, restoreCount = 0;
    for (const item of liveEntries) {
      const k = liveCheckpointKind(item);
      if (k === 'checkpoint') checkpointCount++;
      else if (k === 'restore') restoreCount++;
    }
    const elapsed = liveElapsedText(liveData?.startedAt || F?.at, liveData?.updatedAt);
    const meta = [
      whoMeta ? `<span class="live-meta">${esc(whoMeta)}</span>` : '',
      liveData && !liveData.unavailable ? `<span class="live-meta" data-live-calls>${calls} call${calls === 1 ? '' : 's'}</span>` : '',
      checkpointCount > 0 ? `<span class="live-meta is-checkpoint" data-live-checkpoints>${checkpointCount} checkpoint${checkpointCount === 1 ? '' : 's'}</span>` : '',
      restoreCount > 0 ? `<span class="live-meta is-restore" data-live-restores>${restoreCount} restore${restoreCount === 1 ? '' : 's'}</span>` : '',
      notes > 0 ? `<span class="live-meta" data-live-notes>${notes} note${notes === 1 ? '' : 's'}</span>` : '',
      pending > 0 ? `<span class="live-meta is-alert" data-live-pending>${pending} pending approval${pending === 1 ? '' : 's'}</span>` : '',
      elapsed ? `<span class="live-meta">${esc(elapsed)}</span>` : '',
    ].filter(Boolean).join('');
    const filters = `<div class="conv-order" role="group" aria-label="Actor filter">
      <button type="button" class="conv-order-btn" data-live-actor="" aria-pressed="${actorFilter === ''}">All</button>
      <button type="button" class="conv-order-btn" data-live-actor="agent" aria-pressed="${actorFilter === 'agent'}">Agent</button>
      <button type="button" class="conv-order-btn" data-live-actor="human" aria-pressed="${actorFilter === 'human'}">You</button>
      <button type="button" class="conv-order-btn" data-live-actor="world" aria-pressed="${actorFilter === 'world'}">World</button>
    </div>`;
    const controls = `<div class="live-controls">
      ${filters}
      <button type="button" class="conv-refresh-btn live-auto-btn" data-live-autofollow aria-pressed="${autoFollow}">${autoFollow ? '● Auto-follow' : 'Auto-follow off'}</button>
      <button type="button" class="conv-refresh-btn" data-live-refresh>Refresh</button>
    </div>`;
    return `<div class="live-bar-top"><div class="live-bar-left">${statusPill}${meta}</div>${controls}</div>`;
  }

  function liveActorBadge(actor) {
    if (actor === 'human') return '<span class="live-actor is-human">You</span>';
    if (actor === 'agent') return '<span class="live-actor is-agent">Agent</span>';
    return '<span class="live-actor is-world">World</span>';
  }

  function liveEntryStatusHTML(status) {
    if (!status || status === 'ok') return '';
    const safe = ['denied', 'failed', 'refused', 'pending', 'approved', 'recorded', 'done'].includes(status) ? status : 'muted';
    return `<span class="live-entry-status is-${safe}">${esc(status)}</span>`;
  }

  function isCollapsibleLiveRead(item) {
    if (!item || item.kind !== 'tool') return false;
    if (liveCheckpointKind(item)) return false;
    if (item.status && item.status !== 'ok') return false;
    if (item.summary) return false;
    return LIVE_READ_TOOLS.test(String(item.tool || '').trim());
  }

  function liveBaseTarget(target) {
    return typeof target === 'string' ? target.replace(/:\d+-\d+$/, '').trim() : '';
  }

  function groupLiveFeedEntries(entries) {
    const out = [];
    let burst = null;
    const flush = () => {
      if (!burst) return;
      if (burst.items.length >= 2) out.push(burst);
      else out.push({ kind: 'entry', item: burst.items[0] });
      burst = null;
    };
    for (const item of entries) {
      if (isCollapsibleLiveRead(item)) {
        const actor = item.actor === 'human' || item.actor === 'agent' ? item.actor : 'world';
        if (burst && burst.actor === actor) burst.items.push(item);
        else {
          flush();
          burst = { kind: 'read-burst', actor, items: [item] };
        }
      } else {
        flush();
        out.push({ kind: 'entry', item });
      }
    }
    flush();
    return out;
  }

  function liveReadBurstHTML(burst, actorFilter, index) {
    const { actor, items } = burst;
    const hidden = actorFilter && actor !== actorFilter ? ' hidden' : '';
    const first = items[0], last = items[items.length - 1];
    const burstKey = first.id || first.entry || String(index);
    const targets = [], seenTargets = new Set();
    const tools = [], seenTools = new Set();
    for (const it of items) {
      const base = liveBaseTarget(it.target);
      if (base && !seenTargets.has(base)) { seenTargets.add(base); targets.push(base); }
      const tool = String(it.tool || '').trim();
      if (tool && !seenTools.has(tool)) { seenTools.add(tool); tools.push(tool); }
    }
    let headline = '';
    if (targets.length === 1) {
      headline = `<span class="live-entry-title">Read ${esc(targets[0])}</span><span class="live-burst-count">×${items.length}</span>`;
    } else if (targets.length > 1) {
      const preview = targets.slice(0, 2).map(p => p.split('/').pop() || p).join(', ');
      const extra = targets.length > 2 ? ` +${targets.length - 2}` : '';
      headline = `<span class="live-entry-title">Read burst</span><span class="live-burst-count">${items.length} calls · ${targets.length} files</span><span class="live-burst-preview">${esc(preview + extra)}</span>`;
    } else {
      const toolPreview = tools.slice(0, 2).join(', ');
      headline = `<span class="live-entry-title">Inspect burst</span><span class="live-burst-count">×${items.length}</span>${toolPreview ? `<span class="live-burst-preview">${esc(toolPreview)}</span>` : ''}`;
    }
    const nums = items.map(x => Number(x.entry)).filter(n => Number.isSafeInteger(n) && n > 0);
    const entryRange = nums.length
      ? `<span class="live-entry-num">#${nums[0]}${nums[nums.length - 1] !== nums[0] ? `–#${nums[nums.length - 1]}` : ''}</span>`
      : '';
    const tm = convTimeOf(last.at || first.at);
    const innerRows = items.map(it => {
      const itTm = convTimeOf(it.at);
      const itNum = it.entry ? `<span class="live-entry-num">#${esc(it.entry)}</span>` : '';
      const label = it.tool ? `<code class="live-burst-tool">${esc(it.tool)}</code>` : '';
      const target = it.target ? `<code class="live-burst-target">${esc(it.target)}</code>` : `<span class="live-burst-target">${esc(it.title || 'read')}</span>`;
      return `<li class="live-burst-row">${label}${target}${itNum}${itTm ? `<span class="live-entry-time">${esc(itTm)}</span>` : ''}</li>`;
    }).join('');
    return `<details class="live-entry live-read-burst is-${actor}" data-live-read-burst="1" data-live-burst-count="${items.length}" data-live-entry-actor="${actor}" data-detail="burst:${esc(burstKey)}"${hidden}>
      <summary class="live-entry-head live-burst-summary">
        ${liveActorBadge(actor)}
        ${headline}
        ${entryRange}
        ${tm ? `<span class="live-entry-time">${esc(tm)}</span>` : ''}
      </summary>
      <ol class="live-burst-list">${innerRows}</ol>
    </details>`;
  }

  function liveFeedEntriesHTML(liveData, opts = {}) {
    if (!liveData) {
      return '<div class="live-empty muted">Loading live episode feed from World records…</div>';
    }
    if (liveData.unavailable || liveData.error) {
      return `<div class="live-empty muted">${esc(liveData.reason || 'Live episode feed is unavailable.')}</div>`;
    }
    const actorFilter = opts.actor || '';
    const entries = Array.isArray(liveData.entries) ? liveData.entries : [];
    if (!entries.length) {
      return '<div class="live-empty muted">No committed World steps recorded for this episode yet.</div>';
    }
    const grouped = groupLiveFeedEntries(entries);
    const rows = grouped.map((node, index) => {
      if (node.kind === 'read-burst') return liveReadBurstHTML(node, actorFilter, index);
      const item = node.item;
      const actor = item.actor === 'human' || item.actor === 'agent' ? item.actor : 'world';
      const kind = item.kind || 'step';
      const cpKind = liveCheckpointKind(item);
      const hidden = actorFilter && actor !== actorFilter ? ' hidden' : '';
      const tm = convTimeOf(item.at);
      const entryNo = item.entry ? `<span class="live-entry-num">#${esc(item.entry)}</span>` : '';
      const summaryHTML = item.summary
        ? (kind === 'note'
          ? `<div class="live-note-body">${esc(item.summary).replace(/\n/g, '<br>')}</div>`
          : `<div class="live-summary">${esc(item.summary)}</div>`)
        : '';
      const approvalLink = kind === 'approval-pending' && typeof item.ref === 'string' && item.ref.startsWith('/surface/')
        ? `<a class="live-approval-link" href="${esc(item.ref)}">Review &amp; decide →</a>`
        : '';
      const detailBits = [
        item.detail ? `<div class="live-detail-line">${esc(item.detail)}</div>` : '',
        item.tool ? `<div class="live-detail-kv"><span>Tool</span><code>${esc(item.tool)}</code></div>` : '',
        item.target ? `<div class="live-detail-kv"><span>Target</span><code>${esc(item.target)}</code></div>` : '',
        item.surface ? `<div class="live-detail-kv"><span>Surface</span><code>${esc(item.surface)}</code></div>` : '',
        item.ref && !approvalLink ? `<div class="live-detail-kv"><span>Ref</span><code>${esc(item.ref)}</code></div>` : '',
      ].filter(Boolean).join('');
      const detailHTML = detailBits
        ? `<details class="live-detail" data-detail="live:${esc(item.id || '')}"><summary>Step details</summary><div class="live-detail-body">${detailBits}</div></details>`
        : '';
      const cpId = cpKind ? checkpointIdOf(item) : '';
      const cpFailed = cpKind && ['denied', 'failed', 'refused'].includes(String(item.status || '').toLowerCase());
      const cpPill = cpKind === 'restore'
        ? `<span class="live-checkpoint-pill is-restore">${cpFailed ? '↺ Restore' : '↺ Restored'}</span>`
        : cpKind === 'checkpoint'
        ? '<span class="live-checkpoint-pill is-checkpoint">◆ Checkpoint</span>'
        : '';
      const cpIdChip = cpId ? `<code class="live-checkpoint-id">${esc(cpId)}</code>` : '';
      const titleText = cpKind ? checkpointLabelOf(item, cpKind, cpId) : (item.title || kind);
      const cpClasses = cpKind ? ` is-checkpoint-event is-kind-${cpKind}` : '';
      const cpAttr = cpKind ? ` data-live-checkpoint="${cpKind}"` : '';
      return `<article class="live-entry is-${actor} is-kind-${esc(kind)}${cpClasses}" data-live-entry-actor="${actor}"${cpAttr}${hidden}>
        <header class="live-entry-head">
          ${liveActorBadge(actor)}
          ${cpPill}
          <span class="live-entry-title">${esc(titleText)}</span>
          ${cpIdChip}
          ${liveEntryStatusHTML(item.status)}
          ${entryNo}
          ${tm ? `<span class="live-entry-time">${esc(tm)}</span>` : ''}
        </header>
        ${summaryHTML}${approvalLink}${detailHTML}
      </article>`;
    }).join('');
    const trunc = liveData.truncated ? `<div class="live-trunc muted">Showing latest ${entries.length} committed entries.</div>` : '';
    const emptyFilter = `<p class="muted" data-live-filter-empty${!actorFilter || entries.some(e => (e.actor === 'human' || e.actor === 'agent' ? e.actor : 'world') === actorFilter) ? ' hidden' : ''}>No steps match this actor filter.</p>`;
    return `<div class="live-feed" data-live-feed>${rows}</div>${emptyFilter}${trunc}`;
  }

  function liveTabHTML(F, liveData, opts = {}) {
    const ep = F?.episode || F?.trajectoryEpisode || F?.run?.episode || '';
    const header = liveHeaderHTML(F, liveData, opts);
    const body = liveFeedEntriesHTML(liveData, opts);
    const composer = ep ? `<form class="live-composer" data-live-form data-episode="${esc(ep)}">
      <textarea class="live-input" data-live-input rows="2" maxlength="4000" placeholder="Send guidance to episode ${esc(ep)}…" aria-label="Send guidance to episode"></textarea>
      <div class="live-composer-foot">
        <span class="live-composer-note">Recorded as an immutable human note (<code>world/episode-note/v1</code>) in this episode’s history. Never approves grants or executes effects.</span>
        <button type="submit" class="live-send-btn" data-live-send>Send guidance</button>
      </div>
      <div class="live-feedback" data-live-feedback role="status" aria-live="polite"></div>
    </form>` : '';
    return `<div class="live-tab" data-live-root><div class="live-bar" data-live-bar>${header}</div><div class="live-feed-wrap" data-live-feed-wrap>${body}</div>${composer}</div>`;
  }

  const overviewEpisode = node => node.episode || node.trajectoryEpisode || node.run?.episode || '';

  function overviewViewsHTML(node) {
    const episode = overviewEpisode(node);
    if (!episode) return '';
    const finished = node.kind !== 'open' || agentStateOf(node) === 'done' ||
      ['merged', 'closed', 'ended', 'failed'].includes(node.open?.state);
    const brief = [summaryOf(node) || node.open?.label || node.title || episode];
    const files = node.landedFileCount ?? node.landedFiles?.length;
    if (files != null) brief.push(files + (files === 1 ? ' changed file' : ' changed files'));
    const empty = finished ? '<strong>Episode brief</strong> · ' + esc(brief.join(' · ')) : 'No views yet';
    return `<section class="overview-views" aria-label="Episode views" data-overview-views="${esc(episode)}"><div class="muted" data-views-empty hidden>${empty}</div><div class="review-a2ui-grid" data-views-grid></div></section>`;
  }

  // Keep the mounted cards across unchanged stack refreshes. A replaced panel
  // or a new selection must never receive the previous episode's response.
  function createOverviewViews(read, renderer) {
    let host, request, signature, controllers = [];
    function unmount() {
      for (const ctrl of controllers) ctrl?.destroy?.();
      controllers = [];
      signature = null;
    }
    function clear() {
      request?.abort();
      request = null;
      unmount();
      host = null;
    }
    async function show(front, node, tab, refresh = false) {
      const next = front?.querySelector('[data-overview-views]');
      if (host !== next) clear();
      if (!next || tab !== 'overview' || !renderer?.mountView) return;
      if (refresh && host && (request || (signature && !isLiveEpisodeState(node)))) return;
      host = next;
      const episode = host.dataset.overviewViews;
      request?.abort();
      const ctrl = request = new AbortController();
      const res = await read(episodeViewsPath(episode), ctrl.signal).catch(() => null);
      if (ctrl.signal.aborted) return;
      request = null;
      const empty = host.querySelector('[data-views-empty]');
      const grid = host.querySelector('[data-views-grid]');
      const body = res?.body;
      if (!res?.ok || body?.schema !== 'world/surface-episode-views/v1' ||
          body.episode !== episode || !Array.isArray(body.views)) {
        if (!signature) {
          empty.hidden = true;
          grid.classList.add('muted');
          grid.textContent = 'Episode views unavailable';
        }
        return;
      }
      const views = normalizeEpisodeViews(node, null, body.views);
      const key = JSON.stringify(views);
      if (signature === key) return;
      unmount();
      grid.classList.remove('muted');
      grid.replaceChildren();
      empty.hidden = views.length > 0;
      for (const view of views) {
        const card = grid.ownerDocument.createElement('div');
        card.className = 'review-a2ui-card';
        grid.append(card);
        controllers.push(renderer.mountView(card, view, {
          mode: 'agent', hostContext: {episodeId: episode, grades: {}, resolvedObjects: new Set(), states: {}, outputs: {}},
        }));
      }
      signature = key;
    }
    return {show, clear};
  }

  function nodeLayout(F, bar, head, overview, tab, activity, trust = '', conv = null, convNewest = true, liveFeed = null) {
    if (tab === 'run' || tab === 'trajectory') tab = F.run || F.trajectoryEpisode ? 'audit' : 'checks';
    const run = inspectionHTML(F);
    const hasTraj = Boolean(F.trajectoryEpisode || F.run?.episode);
    const hasLive = F.kind === 'open' || Boolean(F.open?.sessionLive || F.sessionLive);
    const hasConv = F.kind === 'open' || Boolean(hasTraj || F.episode);
    const fileCount = (activity?.writes?.length || 0) || (F.landedFileCount || F.landedFiles?.length || 0);
    const filesLabel = fileCount > 0 ? `Files · ${fileCount}` : 'Files';
    const sections = [
      ['overview', 'Overview', overviewViewsHTML(F) + overview],
    ];
    if (hasLive) {
      const liveCount = liveFeed?.entries?.length || 0;
      const isLive = Boolean(liveFeed?.live || F.open?.sessionLive || F.sessionLive);
      const dot = isLive ? '<span class="tab-live-dot" aria-hidden="true"></span>' : '';
      const liveLabel = `${dot}Live${liveCount > 0 ? ` · ${liveCount}` : ''}`;
      sections.push(['live', liveLabel, liveTabHTML(F, liveFeed)]);
    }
    if (hasConv) {
      const count = conv?.total || conv?.messages?.length || 0;
      const convLabel = count > 0 ? `Conversation · ${count}` : 'Conversation';
      sections.push(['conversation', convLabel, conversationTabHTML(F, conv, convNewest)]);
    }
    sections.push(['files', filesLabel, filesTabHTML(F, activity, liveFeed)]);
    if (run || hasTraj) {
      const pureChecks = Boolean(run && !F.run && !hasTraj);
      const tabId = pureChecks ? 'checks' : 'audit';
      const tabLabel = pureChecks ? 'Checks' : 'Audit';
      const trajLabel = F.kind === 'shared' ? 'Linked episode tool log' : 'World tool log';
      const trajBlock = hasTraj ? `<section class="audit-trajectory"><h2 class="node-panel-title">${trajLabel}</h2><div data-trajectory-body></div></section>` : '';
      const runBlock = run ? `<div class="node-run-grid">${run}</div>` : '';
      sections.push([tabId, tabLabel, `<div class="node-audit-stack">${runBlock}${trajBlock}</div>`]);
    }
    if (!sections.some(([id]) => id === tab)) tab = 'overview';
    const buttons = sections.map(([id,label]) =>
      `<button type="button" role="tab" data-node-tab="${id}" id="node-tab-${id}" aria-controls="node-panel-${id}" aria-selected="${tab === id}" tabindex="${tab === id ? 0 : -1}">${label}</button>`).join('');
    const panels = sections.map(([id,,content]) =>
      `<section role="tabpanel" tabindex="0" data-node-panel="${id}" id="node-panel-${id}" aria-labelledby="node-tab-${id}"${tab === id ? '' : ' hidden'}>${content}</section>`).join('');
    return bar + trust + `<nav class="node-tabs" role="tablist" aria-label="Node sections">${buttons}</nav><div class="fbody stack-body" tabindex="0" role="region" aria-label="Node summary"><div class="stack-inner">${head}${panels}</div></div>`;
  }

  function overviewHTML(inputs, history, outputs, openThreeCol = false) {
    if (openThreeCol && history && outputs) {
      return `<div class="node-overview node-open-overview">${inputs}${history}${outputs}</div>`;
    }
    return `<div class="node-overview">${inputs}${history || outputs ? `<div class="node-outcome">${history}${outputs}</div>` : ''}</div>`;
  }

  function openOutputsSummaryHTML(F, activity) {
    if (!activity || (activity.status !== 'complete' && activity.status !== 'partial')) return '';
    const writes = activity.writes || [], produced = activity.produced || [], reads = activity.reads || [];
    if (writes.length || produced.length) {
      const shown = writes.slice(0, 6).map((row, idx) => {
        const dlHref = F?.brane && F?.id && row.path ? blobPath(F.brane, F.id, row.path, 'after', 'episode-write', true) : '';
        return `<li class="file-change file-activity-row"><span class="file-activity-meta">${row.count > 1 ? row.count + ' writes' : 'Modified'}</span>${filePathHTML(row.path, 'episode-write', 'overview-write:' + idx)}${fileDownloadLinkHTML(dlHref, row.path, 'file-row-download')}</li>`;
      }).join('');
      const extra = writes.length > 6 ? `<div class="muted">+${writes.length - 6} more modified in worktree</div>` : '';
      const prodNote = produced.length ? `<div class="muted">${produced.length} file${produced.length === 1 ? '' : 's'} changed after commands</div>` : '';
      return `<div class="overview-files-summary">
        <div class="l">Modified in worktree · ${writes.length}</div>
        ${shown ? `<ul class="file-list">${shown}</ul>` : ''}${extra}${prodNote}
        <button type="button" class="link-btn" data-jump-tab="files">Inspect all files (${writes.length + reads.length}) →</button>
      </div>`;
    }
    if (reads.length) {
      const dirs = new Map();
      for (const r of reads) {
        const d = dirOfPath(r.path);
        dirs.set(d, (dirs.get(d) || 0) + 1);
      }
      const topDirs = [...dirs.entries()].sort((a, b) => b[1] - a[1]).slice(0, 4)
        .map(([d, n]) => `<span class="dir-chip">${esc(d)} · ${n}</span>`).join('');
      return `<div class="overview-files-summary">
        <div class="l">Read-only so far · ${reads.length} file${reads.length === 1 ? '' : 's'} inspected</div>
        <div class="dir-chips">${topDirs}</div>
        <button type="button" class="link-btn" data-jump-tab="files">Browse inspected files →</button>
      </div>`;
    }
    return '';
  }

  // frontHTML is the front card for the stack's front state. T (the adapted model) only names
  // and glyphs other states; every value on the card is the stack's own, or an honest gap.
  function frontHTML(S, T, tab = 'overview', activity = null, conv = null, convNewest = true, liveFeed = null) {
    const F = S.front, step = F.kind === 'step';
    const none = t => `<div class="muted">${esc(t)}</div>`;
    if (F.kind === 'open') return openFrontHTML(S, T, none, tab, activity, conv, convNewest, liveFeed);
    const tag = F.episode ? F.episode + (F.model ? ' · ' + prettyModel(F.model) : '') : F.label;
    const bar = `<div class="fbar"><span id="cb-tag" style="font-weight:700">${esc(tag)}</span><span class="sub" id="cb-when">${esc(`${F.rel} · ${F.exact}`)}</span><span style="flex:1"></span><span class="sub" style="display:inline-flex;align-items:center;gap:7px">${gl(F.glyph, F.glyph === 'circle' ? SHARED_INK : F.colour, 11)}${esc(rowLabel(F.name, F.row))}</span><span class="sub" id="cb-pos">${esc(F.position)}</span></div>`;
    const summ = summaryOf(F);
    const title = cleanTitle(F.title) || F.label;
    const reviewBtn = F.episode ? `<a class="ep-act-btn review-entry-btn" href="${esc(reviewHashURL(F.episode))}" data-review-episode="${esc(F.episode)}">Review &amp; approve →</a>` : '';
    const head = `<div class="head"><div class="head-row"><div class="h">${esc(title)}</div>${reviewBtn ? `<div class="ep-actions">${reviewBtn}</div>` : ''}</div>${summ ? `<div class="outcome\">${esc(summ)}</div>` : ''}${recordedHeadingHTML(F, title, summ)}</div>`;
    // Inputs: the agent, the task, then what it came from and read.
    let grid = '';
    if (F.model) grid += `<span class="k">Agent</span><div>${esc(agentLine(F))}</div>`;
    const gaps = !step || F.run ? [] : F.episode ? ['Grants: not recorded yet.'] : ['No episode record for this step: its agent, task, grants and reads are not recorded.'];
    const came = [];
    if (F.builtOn) came.push(stateChip(T, F.builtOn, 'built on'));
    (F.parents || []).forEach(p => came.push(stateChip(T, p, 'parent')));
    (F.reads || []).forEach(rd => {
      const g = rd.via === 'commit' || !rd.glyph ? gl(null, null, 10) : gl(rd.glyph, rd.colour, 10);
      came.push(chip(rd.fromId, rd.label, g, 'read', rd.via === 'commit', 'reads:' + rd.via + ':' + rd.fromId, ` data-read="${esc(rd.fromId)}"`));
    });
    const reads = F.readCalls != null ? ` · ${F.readCalls} read${F.readCalls === 1 ? '' : 's'} over ${F.readFiles} file${F.readFiles === 1 ? '' : 's'}` : '';
    const readGap = step && F.episode && !F.reads && !F.run ? none('Reads: not recorded for this step.') : '';
    const inputs = F.taskBody || F.task || grid || gaps.length || came.length || reads || readGap ? `<section class="col" aria-labelledby="front-inputs"><h2 class="colh" id="front-inputs">Inputs</h2>${taskHTML(F)}${grid ? `<div class="ingrid">${grid}</div>` : ''}${gaps.map(none).join('')}
      ${came.length || reads ? `<div class="sect"><div class="l">↑ Came from${reads}</div><div class="chips">${came.join('')}</div></div>` : ''}${readGap}</section>` : '';

    const pr = F.pr ? `<div class="prpill">PR #${F.pr}</div>` : '';
    const led = F.mergedInto ? `<div class="sect"><div class="l">↓ Led to</div><div class="chips">${stateChip(T, F.mergedInto, '')}</div></div>` : '';
    const outputBody = commitHTML(F) + pr + led;
    const outputs = outputBody ? `<section class="col" aria-labelledby="front-outputs"><h2 class="colh" id="front-outputs">Outputs</h2>${outputBody}</section>` : '';

    const acts = (F.decisions || []).map(a => {
      const [bg, fg, bd] = ACT[a.actor] || ACT.world;
      return `<li class="act"${a.source ? ` data-tip="src:${esc(a.source)}"` : ''}><span class="who" style="background:${bg};color:${fg};border-color:${bd}">${WHO[a.actor] || esc(a.actor)}</span><span class="tx">${esc(a.text)}<span class="tm">${esc(a.rel)}</span></span></li>`;
    }).join('');
    const ck = F.checks || {};
    const totals = [[ck.graders, 'graders'], [ck.rounds, ck.rounds === 1 ? 'round' : 'rounds'], [ck.minutes, 'agent-minutes'], [ck.calls, 'World calls']]
      .filter(([value]) => value != null && value !== '').map(([value, label]) => `${esc(value)} ${label}`).join(' · ');
    const decisions = humanDecisionsHTML(F.run);
    const finish = finishPlaceholder(F);
    const hasHistory = acts || totals || decisions;
    const happened = hasHistory || finish
      ? `<section class="col" aria-labelledby="front-history"${hasHistory ? '' : ' data-finish-history-only hidden'}><h2 class="colh" id="front-history">What happened</h2>${finish}${acts ? `<ol class="front-history">${acts}</ol>` : ''}${totals ? `<div class="check-totals">${totals}</div>` : ''}${decisions}</section>`
      : '';

    return nodeLayout(F, bar, head, overviewHTML(inputs, happened, outputs), tab, activity, trustStripHTML(F, T), conv, convNewest, liveFeed);
  }

  function episodeLifecyclePill(F, pendingConfirms = []) {
    if (!F) return { cls: 'is-local', label: 'Local worktree · Not pushed', state: 'local' };
    const o = F.open || {};
    const ep = F.episode || '';
    const hasPendingConfirm = (Array.isArray(pendingConfirms) && pendingConfirms.some(c => c && !c.refused && (!ep || c.episode === ep) && CONFIRM_ID.test(c.id || '')))
      || F.blockedReason === 'confirmation' || o.blockedReason === 'confirmation';
    if (hasPendingConfirm) return { cls: 'is-passkey', label: 'Awaiting Passkey', state: 'awaiting-passkey' };
    if (F.kind === 'shared' || F.merged || o.state === 'merged' || F.status === 'merged') {
      return { cls: 'is-merged', label: 'Merged', state: 'merged' };
    }
    if (F.pr) return { cls: 'is-pr', label: `PR #${F.pr} open`, state: 'pr-open' };
    if (o.sessionLive || F.sessionLive) return { cls: 'is-live', label: 'Live · Local worktree', state: 'live' };
    return { cls: 'is-local', label: 'Local worktree · Not pushed', state: 'local' };
  }

  function episodePrimaryActionHTML(F, pendingConfirms = [], { isWorking = false, finishHint = '' } = {}) {
    if (!F || !F.episode) return '';
    const ep = F.episode;
    const prURL = typeof (F.prUrl || F.prURL) === 'string' && /^https?:\/\//i.test(F.prUrl || F.prURL) ? (F.prUrl || F.prURL) : '';
    if (F.pr) {
      if (prURL) {
        return `<a class="ep-act-btn is-primary" href="${esc(prURL)}" target="_blank" rel="noopener noreferrer" data-ep-primary-action="view-pr">View PR #${esc(F.pr)} ↗</a>`;
      }
      return `<button type="button" class="ep-act-btn is-primary" data-verb="episode report ${esc(ep)}" data-ep-primary-action="view-pr">View PR #${esc(F.pr)} ↗</button>`;
    }
    const pending = Array.isArray(pendingConfirms)
      ? pendingConfirms.find(c => c && !c.refused && (!ep || c.episode === ep) && CONFIRM_ID.test(c.id || ''))
      : null;
    if (pending) {
      return `<a class="ep-act-btn is-primary is-passkey" href="/surface/confirm/${esc(pending.id)}" data-ep-primary-action="approve-passkey">Approve with Passkey</a>`;
    }
    // Finish itself lives on the review screen, beside the evidence it approves.
    const reviewClass = isWorking ? 'ep-act-btn is-working-soft' : 'ep-act-btn is-primary';
    return `<a class="${reviewClass}" href="${esc(reviewHashURL(ep))}" data-review-episode="${esc(ep)}" data-ep-primary-action="review"${finishHint ? ` title="${esc(finishHint)}"` : ''}>Review &amp; finish →</a>`;
  }

  // openFrontHTML is an open episode's live mission card: human dialogue + task intent on the left,
  // and concrete worktree impact + compact session context on the right.
  function openFrontHTML(S, T, none, tab, activity, conv = null, convNewest = true, liveFeed = null, pendingConfirms = []) {
    const F = S.front, o = F.open || {};
    const runHarness = F.run?.harness ? [prettyModel(F.run.harness), F.run.model ? prettyModel(F.run.model) : ''].filter(Boolean).join(' · ') : '';
    const shownAgent = agentLine(F) || runHarness || cap(F.agent || '');
    const aState = agentStateOf(F);
    const bReason = F.blockedReason || o.blockedReason || '';
    const stateBadge = agentStatePillHTML(aState, bReason);
    const liveBadge = o.sessionLive ? '<span class="live-pill">Live</span>' : '';
    const lifecycle = episodeLifecyclePill(F, pendingConfirms);
    const lifecycleBadge = `<span class="lifecycle-pill ${lifecycle.cls}" data-lifecycle-state="${lifecycle.state}">${esc(lifecycle.label)}</span>`;
    const isVagueOutcome = /outcome unknown/i.test(String(o.label || ''));
    const posHidden = o.sessionLive || isVagueOutcome ? ' hidden' : '';
    const bar = `<div class="fbar">${stateBadge}${liveBadge}${lifecycleBadge}<span id="cb-tag" style="font-weight:700">${esc(F.episode || F.label)}</span><span class="sub" id="cb-when">${esc(`started ${F.rel} · ${F.exact}`)}</span><span style="flex:1"></span><span class="sub" style="display:inline-flex;align-items:center;gap:7px">${gl(F.glyph, F.colour, 11)}${esc(rowLabel(F.name, F.row))}</span><span class="sub" id="cb-pos" data-open-state="${esc(o.state)}"${posHidden}>${esc(o.label)}</span></div>`;
    const headTitle = F.title || (o.sessionLive ? (shownAgent ? `Interactive session · ${shownAgent}` : 'Interactive session') : F.episode);
    const isWorking = aState === 'working';
    const finishHint = isWorking && !F.pr ? 'Agent is still working — wait until it finishes before opening a PR' : '';
    const primaryAction = episodePrimaryActionHTML(F, pendingConfirms, { isWorking, finishHint });
    const epActions = F.episode ? `<div class="ep-actions" data-episode-actions>
      <span data-ep-primary-slot>${primaryAction}</span>
      <details class="ep-more" data-detail="ep-more">
        <summary class="ep-act-btn">More</summary>
        <div class="ep-more-menu">
          <a class="ep-more-item" href="${esc(reviewHashURL(F.episode))}" data-review-episode="${esc(F.episode)}">Open review</a>
          <button type="button" class="ep-more-item" data-verb="episode report ${esc(F.episode)}">Episode report</button>
          ${o.sessionLive ? '<button type="button" class="ep-more-item" data-verb="why head">Why latest call</button>' : ''}
          <button type="button" class="ep-more-item" data-copy-cli="ailang-worldd episode report ${esc(F.episode)}">Copy CLI command</button>
          <button type="button" class="ep-more-item" data-copy-cli="ailang-worldd episode finish ${esc(F.episode)}">Copy finish CLI</button>
        </div>
      </details>
    </div>` : '';
    const endedSub = o.ended ? `Ended ${o.ended}` : (!o.sessionLive && o.label && !isVagueOutcome ? o.label : '');
    const workingSub = finishHint ? `<div class="ep-working-hint" data-working-hint>${esc(finishHint)}</div>` : '';
    const head = `<div class="head"><div class="head-row"><div class="h">${esc(headTitle)}</div>${epActions}</div>${workingSub}${endedSub ? `<div class="outcome">${esc(endedSub)}</div>` : ''}</div>`;

    const finish = finishPlaceholder(F);
    const task = taskHTML(F);
    const hasConv = Boolean(F.episode || F.trajectoryEpisode || F.run?.episode);
    const convFeed = hasConv ? `<div class="overview-conv" data-overview-conversation>${overviewConversationHTML(F, conv)}</div>` : '';
    const mainCol = `<section class="col open-main-col"><h2 class="colh">${task ? 'Task &amp; conversation' : 'Conversation'}${o.sessionLive ? '<span class="n">Live</span>' : ''}</h2>${finish}${task}${convFeed}</section>`;

    const filesSummary = openOutputsSummaryHTML(F, activity);
    const commits = commitHTML(F);
    const prBadge = F.pr ? `<div class="prpill">PR #${F.pr} · waiting for merge</div>` : '';
    const decisions = humanDecisionsHTML(F.run);
    const budgets = overviewPermissionsHTML(F.run?.permissions);

    const sessions = F.run?.permissions?.sessions || [];
    const activeSess = sessions.find(s => s.current && s.state === 'active') || sessions.find(s => s.state === 'active');
    let metaGrid = '';
    if (shownAgent && !headTitle.includes(shownAgent)) metaGrid += `<span class="k">Agent</span><div>${esc(shownAgent)}</div>`;
    if (o.lastRun) metaGrid += `<span class="k">Last run</span><div>${esc(lastRunDetail(o.lastRun))}</div>`;
    if (o.branch) metaGrid += `<span class="k">Branch</span><div><code>${esc(o.branch)}</code></div>`;
    if (F.builtOn) metaGrid += `<span class="k">Base</span><div>${stateChip(T, F.builtOn, 'built on')}</div>`;
    else if (o.base) metaGrid += `<span class="k">Base</span><div><code>${esc(o.base)}</code></div>`;
    if (activeSess?.expiresAt) metaGrid += `<span class="k">Expires</span><div>${esc(exactOf(activeSess.expiresAt))}</div>`;
    const contextSect = metaGrid ? `<div class="sect"><div class="l">Session context</div><div class="ingrid is-compact">${metaGrid}</div></div>` : '';

    const impactEmpty = !filesSummary && !commits && !prBadge ? '<div class="muted">No worktree changes recorded yet.</div>' : '';
    const costMount = F.cost ? '<div data-episode-cost-mount hidden></div>' : '';
    const sideCol = `<section class="col g6 open-side-col"><h2 class="colh">Impact &amp; context</h2>${costMount}<div data-overview-files>${filesSummary || impactEmpty}</div>${commits}${prBadge}${decisions}${budgets}${contextSect}</section>`;

    return nodeLayout(F, bar, head, `<div class="node-overview node-open-clean">${mainCol}${sideCol}</div>`, tab, activity, trustStripHTML(F, T), conv, convNewest, liveFeed);
  }

  // railHTML is the whole brane, newest at the top; a long lane shows a window around the front.
  const RAIL_ROWS = 15;
  function railHTML(S) {
    const F = S.front, rail = S.rail || [], fi = Math.max(0, rail.findIndex(r => r.id === F.id));
    let lo = 0, hi = rail.length;
    if (rail.length > RAIL_ROWS) { lo = Math.max(0, Math.min(fi - Math.floor(RAIL_ROWS / 2), rail.length - RAIL_ROWS)); hi = lo + RAIL_ROWS; }
    const rows = rail.slice(lo, hi).map((r, j) => ({ r, k: lo + j })).reverse().map(({ r, k }) => {
      const handle = r.episode || r.label;
      return `<button type="button" class="rrow" data-k="${k}" data-tip="node:${esc(r.id)}" aria-current="${r.id === F.id}"><span class="lb"><span class="rt">${esc(cleanTitle(r.title) || r.label)}</span><span class="rid">${esc(handle)}${r.pr && '#' + r.pr !== handle ? ' · #' + r.pr : ''}</span></span>${r.badge > 0 ? `<span class="nb inl">${r.badge}</span>` : ''}<span class="tm">${esc(r.rel)}</span></button>`;
    }).join('');
    const foot = hi - lo < rail.length ? `<div class="rail-foot">${hi - lo} of ${rail.length} states on this brane · ↑ ↓ to move</div>` : '';
    return `<div class="rail-h">${gl(F.glyph, F.glyph === 'circle' ? SHARED_INK : F.colour, 11)}${esc(rowLabel(F.name, F.row))}</div>` + rows + foot;
  }

  // ---------- Places: the URL follows the view; the address bar is M4a's grammar ----------
  const appPath = (brane, at) => brane == null ? '/surface' : '/surface?brane=' + encodeURIComponent(brane) + '&at=' + encodeURIComponent(at);
  const stackPath = (brane, at) => '/surface/stack.json?brane=' + encodeURIComponent(brane) + '&at=' + encodeURIComponent(at);
  const filePath = (brane, at, path, source = 'committed') => '/surface/file.json?brane=' + encodeURIComponent(brane) + '&at=' + encodeURIComponent(at) + '&path=' + encodeURIComponent(path) +
    (source === 'committed' ? '' : '&source=' + encodeURIComponent(source));
  const blobPath = (brane, at, path, side = 'after', source = 'committed', download = false) => '/surface/blob?brane=' + encodeURIComponent(brane) + '&at=' + encodeURIComponent(at) + '&path=' + encodeURIComponent(path) +
    (side && side !== 'after' ? '&side=' + encodeURIComponent(side) : '') +
    (source && source !== 'committed' ? '&source=' + encodeURIComponent(source) : '') +
    (download ? '&download=1' : '');

  function blobBasename(path) {
    const clean = String(path || '').replace(/\\/g, '/');
    const slash = clean.lastIndexOf('/');
    const base = slash >= 0 ? clean.slice(slash + 1) : clean;
    return base || 'download';
  }

  function blobDownloadURL(url) {
    if (!url) return '';
    if (/(?:[?&])download=1(?:&|$)/.test(url)) return url;
    return url + (url.includes('?') ? '&' : '?') + 'download=1';
  }

  function fileDownloadLinkHTML(href, path, extraClass = '') {
    const dl = blobDownloadURL(href);
    if (!dl) return '';
    const cls = extraClass ? `btn-download ${extraClass}` : 'btn-download';
    const base = blobBasename(path);
    return `<a class="${cls}" href="${esc(dl)}" download="${esc(base)}" aria-label="Download ${pathAttribute(base)}">Download</a>`;
  }

  function patchLines(source) {
    const lines = source.split('\n');
    if (lines.at(-1) === '') lines.pop();
    let old = 0, next = 0, oldLeft = 0, newLeft = 0;
    return lines.map(text => {
      const hunk = /^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@/.exec(text);
      if (hunk) {
        old = Number(hunk[1]); oldLeft = Number(hunk[2] ?? 1);
        next = Number(hunk[3]); newLeft = Number(hunk[4] ?? 1);
        return { text, type: 'hunk' };
      }
      const marker = text[0];
      if (oldLeft > 0 && marker === '-') {
        oldLeft--;
        return { text, type: 'removed', before: old++ };
      }
      if (newLeft > 0 && marker === '+') {
        newLeft--;
        return { text, type: 'added', after: next++ };
      }
      if (oldLeft > 0 && newLeft > 0 && marker === ' ') {
        oldLeft--; newLeft--;
        return { text, type: 'context', before: old++, after: next++ };
      }
      return { text, type: 'meta' };
    });
  }

  function fileSizeLabel(bytes) {
    if (!Number.isSafeInteger(bytes) || bytes < 0) return '';
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KiB';
    return (bytes / (1024 * 1024)).toFixed(1) + ' MiB';
  }

  function fileExt(path) {
    const clean = String(path || '');
    const dot = clean.lastIndexOf('.');
    const slash = Math.max(clean.lastIndexOf('/'), clean.lastIndexOf('\\'));
    return dot > slash ? clean.slice(dot).toLowerCase() : '';
  }

  function safeMarkdownHref(raw) {
    const href = String(raw || '').trim();
    if (/^(https?:\/\/|mailto:|#)/i.test(href)) return href;
    return null;
  }

  function renderMarkdownInline(text) {
    const s = String(text || '');
    let out = '', i = 0;
    while (i < s.length) {
      if (s[i] === '`') {
        const end = s.indexOf('`', i + 1);
        if (end > i) {
          out += `<code>${esc(s.slice(i + 1, end))}</code>`;
          i = end + 1;
          continue;
        }
      }
      if (s[i] === '[') {
        const mid = s.indexOf('](', i + 1);
        const end = mid > i ? s.indexOf(')', mid + 2) : -1;
        if (mid > i && end > mid) {
          const label = s.slice(i + 1, mid), href = safeMarkdownHref(s.slice(mid + 2, end));
          out += href ? `<a href="${esc(href)}" target="_blank" rel="noopener noreferrer">${esc(label)}</a>` : esc(s.slice(i, end + 1));
          i = end + 1;
          continue;
        }
      }
      if (s.startsWith('**', i)) {
        const end = s.indexOf('**', i + 2);
        if (end > i + 2) {
          out += `<strong>${esc(s.slice(i + 2, end))}</strong>`;
          i = end + 2;
          continue;
        }
      }
      if (s[i] === '*' && s[i + 1] !== '*' && s[i + 1] !== ' ') {
        const end = s.indexOf('*', i + 1);
        if (end > i + 1 && s[end - 1] !== ' ') {
          out += `<em>${esc(s.slice(i + 1, end))}</em>`;
          i = end + 1;
          continue;
        }
      }
      out += esc(s[i]);
      i++;
    }
    return out;
  }

  // renderMarkdownHTML renders Markdown with zero raw HTML passthrough: every
  // character outside recognized Markdown tokens is escaped via esc().
  function renderMarkdownHTML(source) {
    const allLines = String(source || '').replace(/\r\n?/g, '\n').split('\n');
    const maxLines = 2000;
    const lines = allLines.slice(0, maxLines);
    const blocks = [];
    let i = 0;
    while (i < lines.length) {
      const line = lines[i];
      if (/^\s*$/.test(line)) { i++; continue; }
      const fence = /^```([^\n]*)$/.exec(line);
      if (fence) {
        const code = [];
        i++;
        while (i < lines.length && !/^```\s*$/.test(lines[i])) { code.push(lines[i]); i++; }
        if (i < lines.length) i++;
        blocks.push(`<pre class="md-code"><code>${esc(code.join('\n'))}</code></pre>`);
        continue;
      }
      const heading = /^(#{1,6})\s+(.+?)\s*#*\s*$/.exec(line);
      if (heading) {
        const level = Math.min(6, heading[1].length + 2);
        blocks.push(`<h${level}>${renderMarkdownInline(heading[2])}</h${level}>`);
        i++;
        continue;
      }
      if (/^\s*(?:[-*_]\s*){3,}$/.test(line)) {
        blocks.push('<hr>');
        i++;
        continue;
      }
      if (/^>\s?/.test(line)) {
        const quote = [];
        while (i < lines.length && /^>\s?/.test(lines[i])) {
          quote.push(renderMarkdownInline(lines[i].replace(/^>\s?/, '')));
          i++;
        }
        blocks.push(`<blockquote>${quote.join('<br>')}</blockquote>`);
        continue;
      }
      if (/^\s*[-*+]\s+/.test(line)) {
        const items = [];
        while (i < lines.length && /^\s*[-*+]\s+/.test(lines[i])) {
          items.push(`<li>${renderMarkdownInline(lines[i].replace(/^\s*[-*+]\s+/, ''))}</li>`);
          i++;
        }
        blocks.push(`<ul>${items.join('')}</ul>`);
        continue;
      }
      if (/^\s*\d+\.\s+/.test(line)) {
        const items = [];
        while (i < lines.length && /^\s*\d+\.\s+/.test(lines[i])) {
          items.push(`<li>${renderMarkdownInline(lines[i].replace(/^\s*\d+\.\s+/, ''))}</li>`);
          i++;
        }
        blocks.push(`<ol>${items.join('')}</ol>`);
        continue;
      }
      const para = [];
      while (i < lines.length && !/^\s*$/.test(lines[i]) && !/^```|^#{1,6}\s|^>\s?|^\s*[-*+]\s+|^\s*\d+\.\s+/.test(lines[i])) {
        para.push(renderMarkdownInline(lines[i]));
        i++;
      }
      blocks.push(`<p>${para.join(' ')}</p>`);
    }
    if (allLines.length > maxLines) {
      blocks.push(`<div class="muted">${allLines.length - maxLines} more lines</div>`);
    }
    return blocks.join('\n');
  }

  function fileBlobURL(evidence, ctx, side = 'after', download = false) {
    if (!ctx || !ctx.brane || !ctx.node || !evidence?.path) return '';
    return blobPath(ctx.brane, ctx.node, evidence.path, side, ctx.source || 'committed', download);
  }

  function filePreviewHTML(evidence, ctx = null) {
    const patch = typeof evidence.diff === 'string' ? patchLines(evidence.diff) : [];
    const first = patch.findIndex(line => line.type === 'added' || line.type === 'removed');
    const status = evidence.sourceLabel ? '' : FILE_STATUS.get(evidence.status);
    const size = fileSizeLabel(evidence.status === 'D' ? evidence.size?.before : evidence.size?.after);
    const meta = [status, evidence.mime && evidence.kind !== 'text' ? evidence.mime : '', size].filter(Boolean).join(' · ');
    const header = `<div class="file-preview-label">${esc(evidence.sourceLabel || 'Committed file preview')}${meta ? ' · ' + esc(meta) : ''}</div>`;
    if (evidence.kind === 'image') {
      const side = evidence.status === 'D' ? 'before' : 'after';
      const src = fileBlobURL(evidence, ctx, side);
      if (src) {
        return `${header}<img class="file-hover-thumb" src="${esc(src)}" alt="${esc(evidence.path || 'Image preview')}">`;
      }
      return `${header}<div>Open to view image.</div>`;
    }
    if (evidence.kind === 'video') return `${header}<div>Video output · open to play in card.</div>`;
    if (evidence.kind === 'audio') return `${header}<div>Audio output · open to play in card.</div>`;
    const sample = first >= 0 ? patch.slice(Math.max(0, first - 1), first + 6)
      : evidence.text && typeof evidence.text === 'string' ? evidence.text.split('\n', 6).map(text => ({text, type: 'context'})) : [];
    const lines = sample.map(({text, type}) => `<span class="patch-${type}">${esc(text) || ' '}</span>`).join('\n');
    return `${header}
      ${lines ? `<pre>${lines}</pre>` : evidence.text === '' ? '<div>Empty file.</div>' : evidence.kind === 'unavailable' ? '<div>Retained file contents unavailable.</div>' : '<div>Open for file details.</div>'}`;
  }

  function fileEvidenceHTML(evidence, mode, ctx = null) {
    const messages = {
      binary: 'Binary content has no text preview.',
      symlink: 'This path is a symbolic link.',
      submodule: 'This path is a Git submodule.',
      'too-large': 'This file exceeds the preview limit.',
      unavailable: 'Retained file contents unavailable.',
    };
    const ext = fileExt(evidence.path);
    const isMedia = evidence.kind === 'image' || evidence.kind === 'video' || evidence.kind === 'audio';
    const hasText = (evidence.kind === 'text' || (evidence.kind === 'image' && evidence.mime === 'image/svg+xml')) && typeof evidence.text === 'string';
    const hasDiff = typeof evidence.diff === 'string' && evidence.diff.length > 0;
    const isMarkdown = evidence.kind === 'text' && (ext === '.md' || ext === '.markdown') && hasText;
    let formattedJSON = null;
    if (evidence.kind === 'text' && ext === '.json' && hasText && evidence.text.trim().length > 0) {
      try { formattedJSON = JSON.stringify(JSON.parse(evidence.text), null, 2); } catch (_) {}
    }
    const isJSON = formattedJSON !== null;

    let active = mode;
    if (!active || active === 'auto') {
      if (isMedia) active = 'preview';
      else if (isMarkdown) active = 'rendered';
      else if (hasDiff) active = 'diff';
      else if (isJSON) active = 'formatted';
      else active = 'file';
    }
    if (active === 'diff' && !hasDiff) active = isMedia ? 'preview' : isMarkdown ? 'rendered' : isJSON ? 'formatted' : 'file';
    if (active === 'rendered' && !isMarkdown) active = hasDiff ? 'diff' : 'file';
    if (active === 'formatted' && !isJSON) active = hasDiff ? 'diff' : 'file';
    if (active === 'preview' && !isMedia) active = hasDiff ? 'diff' : 'file';

    const modeButtons = [];
    if (isMedia && (hasDiff || hasText)) {
      modeButtons.push(['preview', 'Preview']);
      if (hasDiff) modeButtons.push(['diff', 'Diff']);
      if (hasText) modeButtons.push(['file', 'Source']);
    } else if (isMarkdown) {
      modeButtons.push(['rendered', 'Rendered']);
      if (hasDiff) modeButtons.push(['diff', 'Diff']);
      modeButtons.push(['file', 'File']);
    } else if (isJSON) {
      if (hasDiff) modeButtons.push(['diff', 'Diff']);
      modeButtons.push(['formatted', 'Formatted']);
      modeButtons.push(['file', 'File']);
    } else if (hasText && hasDiff) {
      modeButtons.push(['diff', 'Diff']);
      modeButtons.push(['file', 'File']);
    }

    const defaultSide = evidence.status === 'D' ? 'before' : 'after';
    const downloadHref = evidence.blobAvailable ? fileBlobURL(evidence, ctx, defaultSide, true) : '';
    const downloadHTML = fileDownloadLinkHTML(downloadHref, evidence.path, 'file-download-btn');
    const controls = modeButtons.length || downloadHTML ? `<div class="file-modes" role="group" aria-label="File view">${
      modeButtons.map(([id, label]) => `<button type="button" data-file-mode="${id}" aria-pressed="${active === id}">${label}</button>`).join('')
    }${downloadHTML}</div>` : '';

    const rev = evidence.commit || evidence.merge;
    const origin = evidence.sourceLabel || (evidence.merge ? 'Merge' : '');
    const commit = origin || rev ? `<span>${esc(origin)}${rev ? ` <code>${esc(rev)}</code>` : ''}</span>` : '';
    const before = fileSizeLabel(evidence.size?.before), after = fileSizeLabel(evidence.size?.after);
    const size = before && after ? `${before} → ${after}` : before || after;
    const mimeTag = evidence.mime ? `<span><code>${esc(evidence.mime)}</code></span>` : '';
    const diff = active === 'diff' && hasDiff;
    const patch = diff ? patchLines(evidence.diff) : [];
    const visiblePatch = patch.slice(0, 5000);
    const clippedPatch = evidence.truncated || visiblePatch.length < patch.length;
    const added = visiblePatch.filter(line => line.type === 'added').length;
    const removed = visiblePatch.filter(line => line.type === 'removed').length;
    const changes = added || removed ? `<span class="patch-count"><span class="patch-added">+${added}</span> <span class="patch-removed">−${removed}</span>${clippedPatch ? ' shown' : ''}</span>` : '';
    const facts = commit || mimeTag || size || changes ? `<div class="file-evidence-facts muted">${commit}${mimeTag}${size ? `<span>${size}</span>` : ''}${changes}</div>` : '';

    if (isMedia && active === 'preview') {
      const committedCompare = evidence.status === 'M' && evidence.size?.before != null && evidence.size?.after != null &&
        ctx && (!ctx.source || ctx.source === 'committed');
      const mediaEl = (src, label) => {
        if (evidence.kind === 'image') {
          return `<img class="file-evidence-image" src="${esc(src)}" alt="${esc(label)}">`;
        }
        if (evidence.kind === 'video') {
          return `<video class="file-evidence-video" controls preload="metadata" src="${esc(src)}"></video>`;
        }
        return `<audio class="file-evidence-audio" controls preload="metadata" src="${esc(src)}"></audio>`;
      };
      let preview = '';
      if (committedCompare) {
        const beforeSrc = fileBlobURL(evidence, ctx, 'before');
        const afterSrc = fileBlobURL(evidence, ctx, 'after');
        preview = beforeSrc && afterSrc ? `<div class="file-media-compare">
          <figure class="file-media-figure"><figcaption class="muted">Before${before ? ' · ' + esc(before) : ''}</figcaption>${mediaEl(beforeSrc, (evidence.path || 'Output') + ' (before)')}</figure>
          <figure class="file-media-figure"><figcaption class="muted">After${after ? ' · ' + esc(after) : ''}</figcaption>${mediaEl(afterSrc, (evidence.path || 'Output') + ' (after)')}</figure>
        </div>` : '<div class="muted">Media preview unavailable.</div>';
      } else {
        const src = fileBlobURL(evidence, ctx, defaultSide);
        const cap = evidence.status === 'D' ? 'Deleted in this merge. Showing the first-parent version.' : '';
        preview = src ? `<figure class="file-media-figure">${cap ? `<figcaption class="muted">${cap}</figcaption>` : ''}${mediaEl(src, evidence.path || 'Output')}</figure>`
          : '<div class="muted">Media preview unavailable.</div>';
      }
      return facts + controls + preview;
    }

    if (active === 'rendered' && isMarkdown) {
      const hint = evidence.status === 'D' ? '<div class="muted">Deleted in this merge. Showing the first-parent version.</div>' : '';
      return facts + controls + hint + `<div class="file-evidence-markdown" aria-label="Rendered Markdown">${renderMarkdownHTML(evidence.text)}</div>`;
    }

    if (active === 'formatted' && isJSON) {
      const hint = evidence.status === 'D' ? '<div class="muted">Deleted in this merge. Showing the first-parent version.</div>' : '';
      return facts + controls + hint + `<pre class="file-evidence-code" aria-label="Formatted JSON"><code>${esc(formattedJSON)}</code></pre>`;
    }

    if (!hasText && !diff) {
      const msg = Object.hasOwn(messages, evidence.kind) ? messages[evidence.kind] : 'File preview unavailable.';
      if (ctx && (evidence.kind === 'binary' || evidence.kind === 'too-large')) {
        const rows = [];
        if (evidence.mime) rows.push(`<dt>Type</dt><dd><code>${esc(evidence.mime)}</code></dd>`);
        if (before) rows.push(`<dt>Before</dt><dd>${esc(before)}</dd>`);
        if (after) rows.push(`<dt>After</dt><dd>${esc(after)}</dd>`);
        if (evidence.sha256?.before) rows.push(`<dt>SHA-256 (before)</dt><dd><code title="${esc(evidence.sha256.before)}">${esc(evidence.sha256.before.slice(0, 16))}…</code></dd>`);
        if (evidence.sha256?.after) rows.push(`<dt>SHA-256 (after)</dt><dd><code title="${esc(evidence.sha256.after)}">${esc(evidence.sha256.after.slice(0, 16))}…</code></dd>`);
        return facts + controls + `<div class="file-binary-card"><div class="muted">${msg}</div>${rows.length ? `<dl class="file-binary-meta">${rows.join('')}</dl>` : ''}</div>`;
      }
      return facts + controls + `<div class="muted">${msg}</div>`;
    }

    const content = diff ? evidence.diff : evidence.text;
    const hint = diff ? (clippedPatch ? 'Only part of the diff is shown.' : '') :
      evidence.status === 'D' && hasText ? 'Deleted in this merge. Showing the first-parent version.' : hasText && !evidence.sourceLabel ? 'Version at the merge.' : '';
    const details = hint ? `<div class="muted">${hint}</div>` : '';
    let preview = '';
    if (content === '') {
      preview = '<div class="muted">Empty file.</div>';
    } else if (diff) {
      preview = `<pre class="file-evidence-code rich-patch" aria-label="Git diff"><code>${visiblePatch.map(line =>
        `<span class="patch-row patch-${line.type}" data-before="${line.before ?? ''}" data-after="${line.after ?? ''}">${esc(line.text) || ' '}</span>`
      ).join('\n')}</code></pre>`;
    } else {
      const fileLines = content.split('\n');
      const maxFileLines = 2000;
      const clippedFile = fileLines.length > maxFileLines;
      const shown = clippedFile ? fileLines.slice(0, maxFileLines).join('\n') : content;
      preview = `<pre class="file-evidence-code" aria-label="File contents"><code>${esc(shown)}</code></pre>${clippedFile ? `<div class="muted">${fileLines.length - maxFileLines} more lines</div>` : ''}`;
    }
    return facts + controls + details + preview;
  }

  // parseAppQuery is /surface's query grammar: none ({}), or exactly one brane and one at; else null.
  function parseAppQuery(search) {
    const p = new URLSearchParams(String(search || '').replace(/^\?/, ''));
    const keys = [...p.keys()];
    if (keys.length === 0) return {};
    // Links World.app opens in the system browser for a Passkey step name no state.
    if (keys.every(k => k === 'upgrade' || k === 'allow_domain' || k === 'subdomains')) return {};
    if (keys.length !== 2 || p.getAll('brane').length !== 1 || p.getAll('at').length !== 1) return null;
    return { brane: p.get('brane'), at: p.get('at') };
  }
  // parseAppHash extracts the decoded app name from a #apps/<name> location hash, or ''.
  function parseAppHash(hash) {
    const raw = typeof hash === 'string' ? hash.trim() : '';
    const m = /^#apps\/([^/?#]+)$/.exec(raw);
    if (!m) return '';
    try {
      return decodeURIComponent(m[1]).trim();
    } catch (_) {
      return '';
    }
  }
  function appHashURL(name) {
    const clean = typeof name === 'string' ? name.trim() : '';
    return clean ? `/surface#apps/${encodeURIComponent(clean)}` : '/surface#apps';
  }
  // parseReviewHash extracts the decoded episode id from a #review/<episode-id> location hash, or ''.
  function parseReviewHash(hash) {
    const raw = typeof hash === 'string' ? hash.trim() : '';
    const m = /^#review\/([^/?#]+)$/.exec(raw);
    if (!m) return '';
    try {
      return decodeURIComponent(m[1]).trim();
    } catch (_) {
      return '';
    }
  }
  function reviewHashURL(episodeId) {
    const clean = typeof episodeId === 'string' ? episodeId.trim() : '';
    return clean ? `/surface#review/${encodeURIComponent(clean)}` : '/surface';
  }

  // ---------- Evidence-Backed Approvals (#review/<episode-id>, Row 295 M1+M2) ----------
  const REVIEW_IMAGE_EXT = /\.(png|jpe?g|gif|webp|svg|avif)$/i;
  const REVIEW_MARKDOWN_EXT = /\.(md|markdown|mdx)$/i;
  const EVIDENCE_DIGEST_RE = /^sha256:[0-9a-f]{64}$/;

  function approvalEvidencePath(episodeId) {
    const clean = String(episodeId || '').trim();
    return clean ? '/surface/approval-evidence.json?' + new URLSearchParams({ episode: clean }) : '';
  }

  function evidenceDigestShapeOk(digest) {
    return typeof digest === 'string' && EVIDENCE_DIGEST_RE.test(digest);
  }

  function shortEvidenceDigest(digest) {
    return evidenceDigestShapeOk(digest) ? digest.slice(0, 19) : '';
  }

  // Mirrors design_docs/sketches/approvalevidence.ail :: evidenceFreshness.
  function evaluateEvidenceFreshness(pinned, current) {
    const pinnedDigest = String(pinned?.evidence_digest || '');
    const currentDigest = String(current?.evidence_digest || '');
    if (!evidenceDigestShapeOk(pinnedDigest)) return 'missing_pin';
    if (!evidenceDigestShapeOk(currentDigest)) return 'unavailable';
    const pinnedHead = String(pinned?.head_sha || '').trim();
    const currentHead = String(current?.head_sha || '').trim();
    if (pinnedHead !== currentHead) return 'head_changed';
    if (pinnedDigest !== currentDigest) return 'evidence_changed';
    return 'fresh';
  }

  // Mirrors design_docs/sketches/approvalevidence.ail :: evidenceApprovalGate.
  function evaluateApprovalGate(pinned, current, boundDigest) {
    const hasPin = Boolean(pinned && evidenceDigestShapeOk(pinned.evidence_digest));
    const freshness = hasPin ? evaluateEvidenceFreshness(pinned, current) : 'missing_pin';
    const isFresh = freshness === 'fresh';
    if (hasPin && !isFresh) return 'stale_evidence';
    const cleanBound = String(boundDigest || '').trim();
    const hasBound = cleanBound !== '';
    const liveDigest = String(current?.evidence_digest || pinned?.evidence_digest || '');
    const boundMatches = hasBound && evidenceDigestShapeOk(cleanBound) && cleanBound === liveDigest;
    if (hasBound && !boundMatches) return 'digest_mismatch';
    return 'allow';
  }

  // Mirrors design_docs/sketches/approvalevidence.ail :: reviewNotificationTarget.
  function reviewNotificationTarget(isConfirm, isMint, isDecision, hasEpisode, preferReview) {
    if (isConfirm) return hasEpisode && preferReview ? 'review_hash' : 'none';
    if (isMint) return hasEpisode && preferReview ? 'review_hash' : 'approve_card';
    if (isDecision) return hasEpisode && preferReview ? 'review_hash' : 'decide_card';
    return 'none';
  }

  // Row 295 M3: pure payload builder for POST /surface/review-followup mirroring
  // design_docs/sketches/approvalevidence.ail :: changeRequestRefusal.
  function buildReviewFollowUpPayload({ episode, message, selectedRefIds = [], evidence = null, resume = false } = {}) {
    const ep = String(episode || '').trim();
    if (!ep || !EPISODE_ID.test(ep)) return { error: 'invalid_episode' };
    const msg = String(message || '').replace(/\r\n?/g, '\n').trim();
    if (!msg || msg.includes('\0') || new TextEncoder().encode(msg).length > 4000) {
      return { error: 'empty_message' };
    }
    const want = new Set(Array.from(selectedRefIds || []).map(x => String(x || '').trim()).filter(Boolean));
    if (want.size > 16) return { error: 'too_many_refs' };
    const items = Array.isArray(evidence?.evidence) ? evidence.evidence : [];
    const refs = [];
    for (const item of items) {
      if (!item || !want.has(String(item.id || ''))) continue;
      const ref = { id: String(item.id || '') };
      if (item.kind) ref.kind = String(item.kind);
      if (item.title) ref.title = String(item.title);
      if (item.path) ref.path = String(item.path);
      if (evidenceDigestShapeOk(item.digest)) ref.digest = String(item.digest);
      refs.push(ref);
      if (refs.length >= 16) break;
    }
    const payload = { episode: ep, message: msg };
    if (refs.length) payload.evidence_refs = refs;
    const evDigest = String(evidence?.evidence_digest || '').trim();
    if (evDigest) {
      if (!evidenceDigestShapeOk(evDigest)) return { error: 'invalid_digest' };
      payload.evidence_digest = evDigest;
    }
    if (resume) payload.resume = true;
    return { payload };
  }

  // Row 295 M3: 100% DOM-only "Request changes" composer & mobile alert opt-in
  // mounted into [data-review-followup-slot] (zero innerHTML).
  function renderReviewFollowUpPanel(container, state = {}, doc = globalThis.document) {
    if (!container || !doc || typeof doc.createElement !== 'function') return;
    const nodes = [];
    const setChildren = (list) => {
      if (typeof container.replaceChildren === 'function') {
        container.replaceChildren(...list);
      } else {
        while (container.firstChild) container.removeChild(container.firstChild);
        for (const n of list) container.appendChild(n);
      }
    };
    if (state.hasPR) {
      setChildren([]);
      return;
    }
    if (!state.open) {
      const row = doc.createElement('div');
      row.className = 'review-followup-collapsed';
      const toggleBtn = doc.createElement('button');
      toggleBtn.type = 'button';
      toggleBtn.className = 'review-secondary-btn review-followup-toggle';
      toggleBtn.setAttribute('data-review-followup-toggle', '1');
      toggleBtn.setAttribute('aria-expanded', 'false');
      toggleBtn.textContent = 'Request changes…';
      row.appendChild(toggleBtn);
      if (state.notifyPermission === 'default') {
        const notifyBtn = doc.createElement('button');
        notifyBtn.type = 'button';
        notifyBtn.className = 'review-secondary-btn review-notify-btn';
        notifyBtn.setAttribute('data-review-enable-notify', '1');
        notifyBtn.textContent = 'Enable Passkey alerts';
        row.appendChild(notifyBtn);
      }
      nodes.push(row);
      if (state.statusText) {
        const stEl = doc.createElement('div');
        stEl.className = 'review-followup-status';
        stEl.setAttribute('role', 'status');
        stEl.setAttribute('aria-live', 'polite');
        stEl.setAttribute('data-review-followup-status', '1');
        if (state.statusKind) stEl.setAttribute('data-state', state.statusKind);
        stEl.textContent = String(state.statusText);
        nodes.push(stEl);
      }
      setChildren(nodes);
      return;
    }

    const form = doc.createElement('form');
    form.className = 'review-followup-form';
    form.setAttribute('data-review-followup-form', '1');

    const head = doc.createElement('div');
    head.className = 'review-followup-head';
    const title = doc.createElement('span');
    title.className = 'review-followup-title';
    title.textContent = 'Request changes';
    head.appendChild(title);
    form.appendChild(head);

    const items = Array.isArray(state.evidence?.evidence) ? state.evidence.evidence : [];
    const selected = state.selectedRefs instanceof Set ? state.selectedRefs : new Set(Array.isArray(state.selectedRefs) ? state.selectedRefs : []);
    if (items.length) {
      const refsWrap = doc.createElement('div');
      refsWrap.className = 'review-ev-refs';
      refsWrap.setAttribute('data-review-ev-refs', '1');
      const refsLbl = doc.createElement('div');
      refsLbl.className = 'review-followup-sub';
      refsLbl.textContent = 'Attach verified evidence items:';
      refsWrap.appendChild(refsLbl);
      const chipList = doc.createElement('div');
      chipList.className = 'review-ev-chip-list';
      for (const item of items.slice(0, 16)) {
        if (!item || !item.id) continue;
        const lbl = doc.createElement('label');
        lbl.className = 'review-ev-chip';
        const cb = doc.createElement('input');
        cb.type = 'checkbox';
        cb.className = 'review-ev-cb';
        cb.setAttribute('data-review-ev-ref', String(item.id));
        cb.checked = selected.has(String(item.id));
        const kindTag = doc.createElement('span');
        kindTag.className = 'review-ev-chip-kind mono';
        kindTag.textContent = String(item.kind || 'item');
        const textSpan = doc.createElement('span');
        textSpan.className = 'review-ev-chip-label';
        textSpan.textContent = String(item.title || item.path || item.id);
        lbl.appendChild(cb);
        lbl.appendChild(kindTag);
        lbl.appendChild(textSpan);
        chipList.appendChild(lbl);
      }
      refsWrap.appendChild(chipList);
      form.appendChild(refsWrap);
    }

    const textarea = doc.createElement('textarea');
    textarea.className = 'review-followup-input';
    textarea.rows = 3;
    textarea.placeholder = 'Describe the changes needed (⌘↵ to send)…';
    textarea.setAttribute('aria-label', 'Requested changes');
    textarea.setAttribute('data-review-followup-input', '1');
    textarea.value = String(state.draftMessage || '');
    if (state.busy) textarea.disabled = true;
    form.appendChild(textarea);

    if (state.sessionLive) {
      const hint = doc.createElement('p');
      hint.className = 'review-followup-hint';
      hint.textContent = 'Episode is live — follow-up turn posts directly to its feed.';
      form.appendChild(hint);
    } else {
      const opt = doc.createElement('label');
      opt.className = 'review-resume-opt';
      const resumeCb = doc.createElement('input');
      resumeCb.type = 'checkbox';
      resumeCb.setAttribute('data-review-followup-resume', '1');
      resumeCb.checked = state.resume !== false;
      if (state.busy) resumeCb.disabled = true;
      const optText = doc.createElement('span');
      optText.textContent = 'Resume paused episode on branch';
      opt.appendChild(resumeCb);
      opt.appendChild(optText);
      form.appendChild(opt);
    }

    const btnRow = doc.createElement('div');
    btnRow.className = 'review-followup-actions';
    const submitBtn = doc.createElement('button');
    submitBtn.type = 'submit';
    submitBtn.className = 'review-followup-submit';
    submitBtn.setAttribute('data-review-followup-submit', '1');
    submitBtn.textContent = state.busy ? 'Sending…' : 'Send change request';
    if (state.busy) submitBtn.disabled = true;
    const cancelBtn = doc.createElement('button');
    cancelBtn.type = 'button';
    cancelBtn.className = 'review-secondary-btn';
    cancelBtn.setAttribute('data-review-followup-cancel', '1');
    cancelBtn.textContent = 'Cancel';
    if (state.busy) cancelBtn.disabled = true;
    btnRow.appendChild(submitBtn);
    btnRow.appendChild(cancelBtn);
    form.appendChild(btnRow);

    const statusEl = doc.createElement('div');
    statusEl.className = 'review-followup-status';
    statusEl.setAttribute('role', 'status');
    statusEl.setAttribute('aria-live', 'polite');
    statusEl.setAttribute('data-review-followup-status', '1');
    if (state.statusKind) statusEl.setAttribute('data-state', state.statusKind);
    statusEl.textContent = String(state.statusText || '');
    form.appendChild(statusEl);

    nodes.push(form);
    setChildren(nodes);
  }

  // Row 277 M3: 100% DOM-only MCP connector audit cards carrying CLAIMED truth
  // badges mounted into [data-review-connectors-slot] on #review/<id> (zero innerHTML).
  function renderReviewConnectorCalls(container, connectors, doc = globalThis.document) {
    if (!container || !doc || typeof doc.createElement !== 'function') return;
    const setChildren = (list) => {
      if (typeof container.replaceChildren === 'function') {
        container.replaceChildren(...list);
      } else {
        while (container.firstChild) container.removeChild(container.firstChild);
        for (const n of list) container.appendChild(n);
      }
    };
    const calls = Array.isArray(connectors) ? connectors.filter(c => c && typeof c === 'object' && c.connector && c.tool) : [];
    if (!calls.length) {
      setChildren([]);
      return;
    }

    const section = doc.createElement('section');
    section.className = 'review-connectors-card';
    section.setAttribute('aria-label', 'Connector calls');
    section.setAttribute('data-review-connectors', '1');

    const head = doc.createElement('div');
    head.className = 'review-connectors-head';
    const title = doc.createElement('h3');
    title.className = 'review-connectors-title';
    title.textContent = `Connector calls · ${calls.length}`;
    head.appendChild(title);
    const note = doc.createElement('span');
    note.className = 'review-connectors-note';
    note.textContent = 'External outputs are CLAIMED (World verified request & redacted response)';
    head.appendChild(note);
    section.appendChild(head);

    const list = doc.createElement('ol');
    list.className = 'review-connectors-list';
    for (const cc of calls) {
      const li = doc.createElement('li');
      li.className = 'review-connector-row';
      li.setAttribute('data-connector-name', String(cc.connector));
      li.setAttribute('data-connector-tool', String(cc.tool));

      const eff = doc.createElement('span');
      eff.className = 'trajectory-tool';
      eff.textContent = 'Mcp.Call';
      li.appendChild(eff);

      const target = doc.createElement('code');
      target.className = 'trajectory-target';
      target.textContent = `${cc.connector}:${cc.tool}`;
      li.appendChild(target);

      const truth = doc.createElement('span');
      truth.className = 'trajectory-claimed-badge';
      truth.setAttribute('data-connector-truth', 'CLAIMED');
      truth.setAttribute('title', 'External connector output: World verified what was asked and returned, not remote service internals');
      truth.textContent = 'CLAIMED';
      li.appendChild(truth);

      if (cc.mode) {
        const mode = doc.createElement('span');
        mode.className = 'trajectory-mode-badge';
        mode.textContent = String(cc.mode);
        li.appendChild(mode);
      }

      if (cc.replayed === true) {
        const rep = doc.createElement('span');
        rep.className = 'trajectory-replay-badge';
        rep.setAttribute('data-connector-replayed', '1');
        rep.textContent = 'replayed';
        li.appendChild(rep);
      } else if (cc.statusBadge === 'draft' || cc.status === 'draft') {
        const dr = doc.createElement('span');
        dr.className = 'trajectory-mode-badge';
        dr.textContent = 'draft';
        li.appendChild(dr);
      }

      if (cc.refusal) {
        const ref = doc.createElement('span');
        ref.className = 'trajectory-status';
        ref.textContent = String(cc.refusal);
        li.appendChild(ref);
      }

      const shortDig = shortEvidenceDigest(cc.responseDigest || cc.requestDigest || '');
      if (shortDig) {
        const dig = doc.createElement('code');
        dig.className = 'trajectory-http-status';
        dig.setAttribute('title', String(cc.responseDigest || cc.requestDigest));
        dig.textContent = shortDig;
        li.appendChild(dig);
      }

      if (Number.isSafeInteger(cc.durationMs) && cc.durationMs >= 0) {
        const dur = doc.createElement('span');
        dur.className = 'trajectory-meta';
        dur.textContent = `${cc.durationMs}ms`;
        li.appendChild(dur);
      }

      list.appendChild(li);
    }
    section.appendChild(list);
    setChildren([section]);
  }

  // Row 295 M2: 100% DOM-only evidence digest badge and anti-TOCTOU stale-evidence
  // banner rendered into [data-review-evidence-slot] (zero innerHTML).
  function renderReviewEvidencePanel(container, evidence, staleReason, doc = globalThis.document) {
    if (!container || !doc || typeof doc.createElement !== 'function') return;
    const nodes = [];
    const digest = String(evidence?.evidence_digest || '');
    const shortDig = shortEvidenceDigest(digest);
    const items = Array.isArray(evidence?.evidence) ? evidence.evidence : [];
    if (shortDig) {
      const badge = doc.createElement('div');
      badge.className = 'review-digest-badge';
      badge.setAttribute('data-review-evidence-digest', digest);
      const label = doc.createElement('span');
      label.className = 'review-head-label';
      label.textContent = 'EVIDENCE';
      const code = doc.createElement('code');
      code.className = 'mono';
      code.setAttribute('title', digest);
      code.textContent = shortDig;
      const count = doc.createElement('span');
      count.className = 'review-digest-count';
      count.textContent = `${items.length} verified`;
      badge.appendChild(label);
      badge.appendChild(code);
      badge.appendChild(count);
      nodes.push(badge);
    }
    const reason = String(staleReason || '').trim();
    if (reason) {
      const banner = doc.createElement('div');
      banner.className = 'review-stale-banner';
      banner.setAttribute('role', 'alert');
      banner.setAttribute('data-review-stale-banner', reason);
      const title = doc.createElement('div');
      title.className = 'review-stale-title';
      title.textContent = reason === 'head_changed'
        ? 'Branch HEAD changed during review'
        : reason === 'digest_mismatch'
          ? 'Confirmation digest no longer matches live evidence'
          : 'Evidence changed during review';
      const body = doc.createElement('p');
      body.className = 'review-stale-body';
      body.textContent = 'Signing is paused so you never approve uninspected changes. Refresh to load the updated evidence manifest.';
      const btn = doc.createElement('button');
      btn.type = 'button';
      btn.className = 'review-stale-refresh-btn';
      btn.setAttribute('data-review-refresh-evidence', '1');
      btn.textContent = 'Refresh evidence';
      banner.appendChild(title);
      banner.appendChild(body);
      banner.appendChild(btn);
      nodes.push(banner);
    }
    if (typeof container.replaceChildren === 'function') {
      container.replaceChildren(...nodes);
    } else {
      while (container.firstChild) container.removeChild(container.firstChild);
      for (const n of nodes) container.appendChild(n);
    }
  }

  function reviewStatusMeta(F, opts = {}) {
    const pendingCount = Number(opts?.pendingCount || 0);
    const aState = F ? agentStateOf(F) : '';
    if (F?.pr) {
      return { key: 'pr', label: 'PR OPEN', cls: 'is-pr', isWorking: false, canFinish: false, finishDisabledReason: '' };
    }
    if (aState === 'working') {
      return {
        key: 'working',
        label: 'WORKING',
        cls: 'is-working',
        isWorking: true,
        canFinish: false,
        finishDisabledReason: 'Agent still working… wait until it finishes before opening a PR.',
      };
    }
    if (aState === 'waiting-approval' || pendingCount > 0) {
      return { key: 'needs-you', label: 'NEEDS YOU', cls: 'is-needs', isWorking: false, canFinish: true, finishDisabledReason: '' };
    }
    return { key: 'done', label: 'DONE', cls: 'is-done', isWorking: false, canFinish: true, finishDisabledReason: '' };
  }

  function reviewArtifactsOf(F, opts = {}) {
    const out = [];
    const seen = new Set();
    const brane = F?.brane || '';
    const at = F?.id || '';
    const push = (raw, source = 'committed') => {
      if (!raw) return;
      const obj = typeof raw === 'string' ? { path: raw } : raw;
      const p = String(obj.path || obj.file || '').trim();
      if (!p || seen.has(p)) return;
      seen.add(p);
      const kind = obj.kind || (REVIEW_IMAGE_EXT.test(p) ? 'image' : REVIEW_MARKDOWN_EXT.test(p) ? 'markdown' : 'artifact');
      const src = obj.source || source || 'committed';
      const url = obj.url || (brane && at ? blobPath(brane, at, p, 'after', src) : '');
      out.push({
        path: p,
        title: obj.title || p.split('/').pop() || p,
        kind,
        mime: obj.mime || '',
        source: src,
        url,
        digest: obj.digest || '',
      });
    };
    const explicitOutputs = Array.isArray(opts?.outputs) ? opts.outputs : (Array.isArray(F?.outputs) ? F.outputs : []);
    for (const item of explicitOutputs) push(item, 'episode-write');
    if (Array.isArray(opts?.liveData?.outputs)) {
      for (const item of opts.liveData.outputs) push(item, 'episode-write');
    }
    const writes = opts?.activity?.writes || [];
    const produced = opts?.activity?.produced || [];
    for (const row of [...writes, ...produced]) {
      const p = String(row?.path || '');
      if (REVIEW_IMAGE_EXT.test(p) || REVIEW_MARKDOWN_EXT.test(p)) push(row, 'episode-write');
    }
    const landed = Array.isArray(F?.landedFiles) ? F.landedFiles : (Array.isArray(F?.files) ? F.files : []);
    for (const row of landed) {
      const p = String(row?.path || '');
      if (REVIEW_IMAGE_EXT.test(p) || REVIEW_MARKDOWN_EXT.test(p)) push(row, 'committed');
    }
    return out;
  }

  function reviewTouchedCount(F, activity) {
    const paths = new Set();
    for (const r of (activity?.writes || [])) if (r?.path) paths.add(r.path);
    for (const r of (activity?.produced || [])) if (r?.path) paths.add(r.path);
    for (const r of (F?.landedFiles || [])) if (r?.path) paths.add(r.path);
    for (const r of (F?.files || [])) if (r?.path) paths.add(r.path);
    return Math.max(paths.size, Number(F?.landedFileCount || 0));
  }

  function reviewViewHTML(episodeId, state = {}) {
    const ep = String(episodeId || '').trim();
    const F = state.stack?.front || state.node || null;
    const activeTab = ['evidence', 'files', 'conversation'].includes(state.tab) ? state.tab : 'evidence';
    const activity = state.activity ?? null;
    const conv = state.conv ?? null;
    const liveData = state.liveData ?? null;
    const reqs = state.requests || null;
    const artifactPreviews = state.artifactPreviews || {};

    const matchingPending = (reqs?.pending || []).filter(q => q.episode === ep && !q.refused);
    const matchingConfirms = (reqs?.confirmations || []).filter(c => c.episode === ep && !c.refused && CONFIRM_ID.test(c.id || ''));
    const pendingCount = matchingPending.length + matchingConfirms.length + Number(liveData?.pendingCount || 0);
    const status = reviewStatusMeta(F, { pendingCount });

    const a2uiViews = normalizeEpisodeViews(F, liveData, state.views);
    const artifacts = reviewArtifactsOf(F, { activity, liveData, outputs: state.outputs });
    const touchedCount = reviewTouchedCount(F, activity);
    const convCount = Array.isArray(conv?.messages) ? Number(conv.total || conv.messages.length) : 0;

    const backBar = `<div class="review-topbar">
      <button type="button" class="review-back-btn" data-review-back>← Back</button>
      <span class="review-crumb-sep" aria-hidden="true">/</span>
      <span class="review-crumb-current mono">review / ${esc(ep)}</span>
    </div>`;

    if (!F && state.loading) {
      return `<div class="review-view" data-review-view="${esc(ep)}">${backBar}<div class="review-loading" role="status">Loading review evidence for <code class="mono">${esc(ep)}</code>…</div></div>`;
    }
    if (!F) {
      return `<div class="review-view" data-review-view="${esc(ep)}">${backBar}<div class="review-not-found">
        <h1>Episode not found</h1>
        <p class="muted">No episode matching <code class="mono">${esc(ep)}</code> is currently in the surface model.</p>
        <div class="review-empty-actions">
          <button type="button" class="review-secondary-btn" data-review-back>← Return to surface</button>
          <button type="button" class="review-secondary-btn" data-verb="episode report ${esc(ep)}">Try episode report</button>
        </div>
      </div></div>`;
    }

    const title = cleanTitle(F.title) || F.episode || F.label || ep;
    const repo = F.repo || F.repository || (String(F.brane || '').includes(':') ? String(F.brane).split(':')[0] : '');
    const branch = F.open?.branch || F.branch || F.name || '';
    const baseRef = F.open?.base || F.builtOn || '';
    const commitId = String(F.commits?.[0]?.id || '');
    const commitIdSHA = commitId.includes(':commit:') ? commitId.split(':commit:').pop() : '';
    const headSHA = F.sha || F.commit || F.headSha || (F.commits?.[0]?.sha) || commitIdSHA || '';
    const shownAgent = agentLine(F) || (F.run?.harness ? [prettyModel(F.run.harness), F.run.model ? prettyModel(F.run.model) : ''].filter(Boolean).join(' · ') : cap(F.agent || ''));

    const ck = F.checks || {};
    const verifiedBits = [];
    if (ck.graders != null && ck.graders !== '') verifiedBits.push(`${ck.graders} graders`);
    if (ck.calls != null && ck.calls !== '') verifiedBits.push(`${ck.calls} World calls`);
    verifiedBits.push(`${touchedCount} file${touchedCount === 1 ? '' : 's'} touched`);
    if (a2uiViews.length) verifiedBits.push(`${a2uiViews.length} A2UI view${a2uiViews.length === 1 ? '' : 's'}`);
    if (artifacts.length) verifiedBits.push(`${artifacts.length} artifact${artifacts.length === 1 ? '' : 's'}`);

    const claimedSummary = summaryOf(F) || (convCount ? `${convCount} conversation turn${convCount === 1 ? '' : 's'} recorded` : 'No agent narrative summary yet');

    const headerHTML = `<header class="review-header">
      <div class="review-header-top">
        <span class="review-status-badge ${status.cls}" data-review-status="${esc(status.key)}">${esc(status.label)}</span>
        <span class="review-ep-id mono">${esc(ep)}</span>
        ${repo ? `<span class="review-meta-pill mono">${esc(repo)}</span>` : ''}
        ${branch ? `<span class="review-meta-pill mono">${esc(branch)}</span>` : ''}
        ${shownAgent ? `<span class="review-meta-pill">${esc(shownAgent)}</span>` : ''}
      </div>
      <h1 class="review-title">${esc(title)}</h1>
      <div class="review-verify-strip" data-review-verify-strip>
        <div class="review-verify-item is-verified">
          <span class="review-verify-tag">VERIFIED</span>
          <span class="review-verify-text">${esc(verifiedBits.join(' · '))}</span>
        </div>
        <div class="review-verify-item is-claimed">
          <span class="review-verify-tag">CLAIMED</span>
          <span class="review-verify-text">${esc(claimedSummary)}</span>
        </div>
      </div>
    </header>`;

    const evidenceCount = a2uiViews.length + artifacts.length;
    const tabsHTML = `<nav class="review-tabs" role="tablist" aria-label="Review evidence">
      <button type="button" role="tab" class="review-tab" data-review-tab="evidence" aria-selected="${activeTab === 'evidence'}">Evidence${evidenceCount ? ` <span class="review-tab-count">${evidenceCount}</span>` : ''}</button>
      <button type="button" role="tab" class="review-tab" data-review-tab="files" aria-selected="${activeTab === 'files'}">Files &amp; Diff${touchedCount ? ` <span class="review-tab-count">${touchedCount}</span>` : ''}</button>
      <button type="button" role="tab" class="review-tab" data-review-tab="conversation" aria-selected="${activeTab === 'conversation'}">Conversation &amp; Tools${convCount ? ` <span class="review-tab-count">${convCount}</span>` : ''}</button>
    </nav>`;

    // Evidence tab content
    let evidencePanelBody = '';
    if (a2uiViews.length) {
      evidencePanelBody += `<section class="review-evidence-section" data-review-a2ui="1">
        <h2 class="review-section-title">Interactive A2UI Views</h2>
        <div class="review-a2ui-grid">${a2uiViews.map((v, idx) => `<div class="review-a2ui-card"><div class="review-a2ui-slot" data-review-a2ui-slot="${idx}"></div></div>`).join('')}</div>
      </section>`;
    }
    if (artifacts.length) {
      const cards = artifacts.map(art => {
        const preview = artifactPreviews[art.path];
        let body = '';
        if (art.kind === 'image' && art.url) {
          body = `<div class="review-artifact-media"><img class="review-artifact-img" src="${esc(art.url)}" alt="${esc(art.title)}" loading="lazy"></div>`;
        } else if (art.kind === 'markdown' && preview?.text) {
          body = `<div class="review-artifact-md">${renderMarkdownHTML(preview.text)}</div>`;
        } else if (preview?.text) {
          body = `<pre class="review-artifact-pre">${esc(preview.text.slice(0, 4000))}</pre>`;
        } else if (art.url) {
          body = `<div class="review-artifact-placeholder"><span class="muted">Verified output artifact ready to inspect.</span></div>`;
        }
        return `<article class="review-artifact-card" data-review-artifact="${esc(art.path)}" data-review-artifact-kind="${esc(art.kind)}">
          <header class="review-artifact-head">
            <span class="review-artifact-kind mono">${esc(art.kind)}</span>
            <span class="review-artifact-path mono">${esc(art.path)}</span>
            ${art.url ? `<div class="review-artifact-actions">${fileDownloadLinkHTML(art.url, art.path, 'review-artifact-dl')}<a class="review-artifact-link" href="${esc(art.url)}" target="_blank" rel="noopener">Open blob ↗</a></div>` : ''}
          </header>
          ${body}
        </article>`;
      }).join('');
      evidencePanelBody += `<section class="review-evidence-section" data-review-artifacts="1">
        <h2 class="review-section-title">Verified Output Previews</h2>
        <div class="review-artifacts-list">${cards}</div>
      </section>`;
    }
    if (!a2uiViews.length && !artifacts.length) {
      evidencePanelBody = `<div class="review-evidence-empty" data-review-evidence-empty="1">
        <h2>No visual artifacts or A2UI views attached yet</h2>
        <p class="muted">This episode has ${touchedCount} touched file${touchedCount === 1 ? '' : 's'}${ck.calls ? ` and ${ck.calls} recorded World calls` : ''}. Inspect the code diff or agent conversation before approving.</p>
        <div class="review-empty-actions">
          <button type="button" class="review-secondary-btn" data-review-tab="files">Inspect Files &amp; Diff →</button>
          <button type="button" class="review-secondary-btn" data-review-tab="conversation">Read Conversation &amp; Tools →</button>
        </div>
      </div>`;
    }

    // Files & Diff tab content
    const filesPanelBody = `<div class="review-files-wrap">${commitHTML(F)}${filesTabHTML(F, activity, liveData)}</div>`;

    // Conversation & Tools tab content
    const convPanelBody = `<div class="review-conv-wrap"><div class="review-connectors-slot" data-review-connectors-slot></div>${conversationTabHTML(F, conv, true)}</div>`;

    const activePanelHTML = activeTab === 'files'
      ? `<section class="review-tabpanel" role="tabpanel" data-review-panel="files">${filesPanelBody}</section>`
      : activeTab === 'conversation'
        ? `<section class="review-tabpanel" role="tabpanel" data-review-panel="conversation">${convPanelBody}</section>`
        : `<section class="review-tabpanel" role="tabpanel" data-review-panel="evidence">${evidencePanelBody}</section>`;

    // Right rail — Sticky Decision Card
    const sessions = F.run?.permissions?.sessions || [];
    const activeSess = sessions.find(s => s.current && s.state === 'active') || sessions.find(s => s.state === 'active');
    const grantsCount = Array.isArray(F.run?.permissions?.grants) ? F.run.permissions.grants.length : 0;
    const scopeRows = [
      repo ? ['Repository', repo, true] : null,
      branch ? ['Branch', branch, true] : null,
      baseRef ? ['Base', baseRef, true] : null,
      ['Files touched', `${touchedCount} file${touchedCount === 1 ? '' : 's'}`, false],
      grantsCount ? ['Grants', `${grantsCount} active grant${grantsCount === 1 ? '' : 's'}`, false] : null,
      activeSess?.expiresAt ? ['Session expires', exactOf(activeSess.expiresAt), false] : null,
    ].filter(Boolean).map(([k, v, mono]) => `<div class="review-scope-row"><dt>${esc(k)}</dt><dd${mono ? ' class="mono"' : ''}>${esc(v)}</dd></div>`).join('');

    const headBadgeHTML = headSHA
      ? `<div class="review-head-badge" data-review-head-badge><span class="review-head-label">HEAD</span><code class="mono">${esc(String(headSHA).slice(0, 12))}</code></div>`
      : '';

    const pendingHTML = (!F.pr && (matchingPending.length || matchingConfirms.length))
      ? `<div class="review-pending-box" data-review-pending>
          <div class="review-pending-title">Pending approvals (${matchingPending.length + matchingConfirms.length})</div>
          ${matchingPending.map(q => `<a class="review-pending-link" href="/surface/approve/${esc(q.id)}">Approve mint · ${q.grants} grant${q.grants === 1 ? '' : 's'} ↗</a>`).join('')}
          ${matchingConfirms.map(c => `<a class="review-pending-link" href="/surface/confirm/${esc(c.id)}">Confirm finish · ${esc(String(c.sha || '').slice(0, 12))} ↗</a>`).join('')}
        </div>`
      : '';

    const primaryConfirm = (!F.pr && matchingConfirms.length) ? matchingConfirms[0] : null;
    const prLink = F.prUrl || F.prURL || '';
    const primaryActionHTML = F.pr
      ? (prLink
          ? `<a class="review-pr-done" data-review-pr-badge href="${esc(prLink)}" target="_blank" rel="noopener">Approved · View PR #${esc(F.pr)} ↗</a>`
          : `<div class="review-pr-done" data-review-pr-badge>Approved · PR #${esc(F.pr)} open</div>`)
      : primaryConfirm
        ? `<button type="button" class="review-primary-btn" data-review-inline-confirm="${esc(primaryConfirm.id)}" data-review-finish-btn>Approve &amp; sign PR with Passkey</button>
           <div class="review-working-note" data-review-inline-status role="status" aria-live="polite"></div>`
        : status.isWorking
          ? `<button type="button" class="review-primary-btn is-disabled" disabled aria-disabled="true" data-review-finish-btn>Finish &amp; review PR</button>
             <p class="review-working-note" data-review-working-note>${esc(status.finishDisabledReason)}</p>`
          : `<button type="button" class="review-primary-btn" data-verb="episode finish ${esc(ep)}" data-review-finish-btn>Finish &amp; review PR</button>`;

    const reviewURL = reviewHashURL(ep);
    const railHTMLOut = `<aside class="review-rail" aria-label="Approval decision">
      <div class="review-decision-card" data-review-decision-card>
        <div class="review-card-head">
          <h2>Decision</h2>
          <span class="review-status-badge ${status.cls}">${esc(status.label)}</span>
        </div>
        ${headBadgeHTML}
        <div class="review-evidence-slot" data-review-evidence-slot></div>
        <dl class="review-scope-list">${scopeRows}</dl>
        ${pendingHTML}
        <div class="review-card-actions">
          ${primaryActionHTML}
          <div class="review-followup-slot" data-review-followup-slot></div>
          <div class="review-secondary-row">
            <button type="button" class="review-secondary-btn" data-review-copy-link="${esc(reviewURL)}">Copy review link</button>
            <button type="button" class="review-secondary-btn" data-verb="episode report ${esc(ep)}">Episode report</button>
          </div>
        </div>
      </div>
    </aside>`;

    const mobileBarHTML = `<div class="review-mobile-bar" data-review-mobile-bar>
      <span class="review-status-badge ${status.cls}">${esc(status.label)}</span>
      <div class="review-mobile-actions">
        <button type="button" class="review-secondary-btn" data-review-copy-link="${esc(reviewURL)}">Copy link</button>
        ${F.pr
          ? `<span class="review-pr-done">PR #${esc(F.pr)}</span>`
          : primaryConfirm
            ? `<button type="button" class="review-primary-btn" data-review-inline-confirm="${esc(primaryConfirm.id)}">Approve with Passkey</button>`
            : status.isWorking
              ? `<button type="button" class="review-primary-btn is-disabled" disabled aria-disabled="true">Agent still working…</button>`
              : `<button type="button" class="review-primary-btn" data-verb="episode finish ${esc(ep)}">Finish &amp; review PR</button>`}
      </div>
    </div>`;

    return `<div class="review-view" data-review-view="${esc(ep)}">
      ${backBar}
      <div class="review-layout">
        <div class="review-main">
          ${headerHTML}
          ${tabsHTML}
          ${activePanelHTML}
        </div>
        ${railHTMLOut}
      </div>
      ${mobileBarHTML}
    </div>`;
  }
  // addressTarget resolves what was typed after "world>" through parse (surface.js's parseAddress).
  function addressTarget(raw, index, parse) {
    const t = String(raw == null ? '' : raw).trim();
    if (t === '') return { home: true };
    if (typeof parse !== 'function') return { error: 'the address bar is not loaded (/surface/surface.js)' };
    const r = parse(/^(world|back)(\s|$)/i.test(t) ? t : 'world ' + t, index) || {};
    if (!r.href) return { error: r.error || 'unknown address' };
    const i = r.href.indexOf('?'), q = parseAppQuery(i < 0 ? '' : r.href.slice(i));
    if (!q) return { error: 'unknown address' };
    return q.brane == null ? { home: true } : { open: q };
  }
  // lookOf is v3's two choices from M4a's stored look: Paper or Slate, full or reduced motion.
  function lookOf(look, prefersDark, prefersReduced) {
    const l = look && typeof look === 'object' ? look : {};
    const theme = l.theme === 'night' || l.theme === 'slate' || (l.theme === 'system' && prefersDark) ? 'night' : 'paper';
    const motion = l.motion === 'reduced' || (l.motion === 'system' && prefersReduced) ? 'reduced' : 'full';
    return { theme, motion };
  }

  // crumbsHTML is the header's crumbs: none on the timeline (the brand is the way home), and in a
  // brane only its address (row-189@6), current.
  const crumbsHTML = addr => addr == null ? '' : `<button type="button" class="crumb" aria-current="true">${esc(addr)}</button>`;

  function splitFrames(tail, chunk) {
    const frames = (tail + chunk).split("\n\n");
    const rest = frames.pop();
    const events = frames.flatMap(frame => frame.split("\n")
      .filter(line => line.startsWith("data: ")).map(line => JSON.parse(line.slice(6))));
    return {events, tail: rest};
  }
  function applyDelta(state, delta) {
    for (const op of delta) {
      if (op.op !== "replace") throw new Error("unsupported state delta");
      if (op.path === "/lastIndex") state.lastIndex = op.value;
      else if (op.path === "/logHead") state.logHead = op.value;
      else throw new Error("unknown state path");
    }
    return state;
  }
  function nextBackoff(retryAfter, previous = 0) {
    const parsed = Number(retryAfter);
    const first = Number.isFinite(parsed) && parsed > 0 ? parsed : 1;
    return Math.min(30, previous > 0 ? previous * 2 : first);
  }
  // Live refreshes: the first event waits LIVE_SETTLE_MS so a burst becomes one read, a later one waits out
  // LIVE_REFRESH_MS since the last refresh ended, and none starts within VIEW_SETTLE_MS of a view change.
  const LIVE_SETTLE_MS = 300, LIVE_REFRESH_MS = 2000, VIEW_SETTLE_MS = 600;
  function liveRefreshDelay(now, refreshedAt, viewChangedAt) {
    return Math.max(LIVE_SETTLE_MS, refreshedAt + LIVE_REFRESH_MS - now, viewChangedAt + VIEW_SETTLE_MS - now);
  }
  // clampTip keeps a measured tooltip 8 px inside a w × h stage; one larger than the stage starts at 8.
  function clampTip(x, y, tipW, tipH, w, h) {
    const inside = (v, size, max) => Math.max(8, Math.min(v, Math.max(8, max - size - 8)));
    return { x: inside(x, tipW, w), y: inside(y, tipH, h) };
  }
  function liveRequest(cursor, run) {
    return {threadId: 'surface', runId: 'surface-' + run, messages: [], state: {schema: 'world/agui-state/v1', lastIndex: cursor}};
  }
  function liveStatus(s) {
    if (s.mode === 'unavailable') return 'Live updates unavailable: ' + s.reason;
    if (s.mode === 'stopped') return 'Live stopped: ' + s.reason;
    if (s.mode === 'hidden') return 'Paused while the tab is hidden';
    if (s.mode === 'paused') return 'Paused: ' + s.reason + ' · retrying in ' + s.wait + ' s';
    if (s.count) return 'Live · ' + s.count + ' new entr' + (s.count === 1 ? 'y' : 'ies') + ' · refreshing';
    return 'Live · up to entry ' + s.cursor + ' · checked ' + s.checked;
  }

  // ---------- Follow mode (row 220 M4): sources, running, polling ----------
  // sourcesHTML is each repo's freshness, collapsed into an expandable summary unless opened.
  function sourcesHTML(repos, service) {
    const status = serviceLineHTML(service);
    if (!Array.isArray(repos) || !repos.length) return status;
    const okCount = repos.filter(r => r && !r.warn && r.state !== 'refused' && r.state !== 'stale' && r.state !== 'error').length;
    const summary = `${okCount}/${repos.length} repos ok`;
    const rows = repos.map(r => `<div class="nl sub" data-repo="${esc(r.id)}" data-state="${esc(r.state)}"${r.warn ? ' style="color:var(--you)"' : ''}>${esc(r.line)}</div>`).join('');
    return `${service?.warn ? status : ''}<div class="nsec" data-sources><details class="sources-details"><summary class="nh sources-summary"><span>Sources</span><span class="sources-counts">${esc(summary)}</span></summary><div class="sources-list">${service?.warn ? '' : status}${rows}</div></details></div>`;
  }
  function todayHTML(td, expanded = false) {
    if (!td) return '';
    const by = Object.entries(td.byAgent || {}).map(([a, n]) => `${cap(a)} ${n}`).join(', ');
    return `<div class="nsec" data-today><details id="now-today"${expanded ? ' open' : ''}>
      <summary id="now-today-summary" class="nl"><b>Today · ${td.landed} step${td.landed === 1 ? '' : 's'} landed</b></summary>
      ${by ? `<div class="nl">${esc(by)}</div>` : ''}
      <div class="nl sub">${td.firstRound} first-round pass${td.firstRound === 1 ? '' : 'es'} · ${td.fixRounds} fix round${td.fixRounds === 1 ? '' : 's'} · ${Math.round(td.agentMinutes)} agent-minutes</div>
    </details></div>`;
  }
  function refusedReposOf(repos, healthText = '') {
    const out = [];
    const seen = new Set();
    for (const r of (Array.isArray(repos) ? repos : [])) {
      if (!r || !r.id) continue;
      const isRefused = r.state === 'refused' || (r.warn && /\brefused\b/i.test(String(r.line || r.reason || r.cause || '')));
      if (!isRefused || seen.has(r.id)) continue;
      seen.add(r.id);
      const cause = String(r.cause || r.reason || r.line || 'refused').trim();
      out.push({ id: r.id, cause });
    }
    if (typeof healthText === 'string' && /\brefused\b/i.test(healthText)) {
      const re = /([A-Za-z0-9._-]+)\s+refused(?:\s*\(([^)]+)\))?/gi;
      let m;
      while ((m = re.exec(healthText)) !== null) {
        const id = m[1];
        if (!id || seen.has(id)) continue;
        seen.add(id);
        out.push({ id, cause: (m[2] && m[2].trim()) || 'refused by surface-follow daemon' });
      }
    }
    return out;
  }
  function nowHealthHTML(repos, health = '', checked) {
    const healthy = /^(?:World )?healthy$/i.test(health);
    // followHealth lists each repo state. The disclosure below already names
    // refused repos, so keep only the other states in the visible health line.
    const prefix = 'World serving · ';
    let label = healthy ? 'Healthy' : health;
    if (health.startsWith(prefix)) {
      const remaining = health.slice(prefix.length).split(', ').filter(item => !/^[A-Za-z0-9._-]+ refused$/.test(item));
      label = remaining.length ? prefix + remaining.join(', ') : 'World serving';
    }
    return `<div class="now-health" style="display:flex;gap:9px;align-items:center"><span style="width:9px;height:9px;border-radius:5px;background:${healthy ? 'var(--okDot)' : 'var(--you)'};flex:none"></span><span data-health tabindex="-1" style="font-weight:700;color:${healthy ? 'var(--ok)' : 'var(--you)'}">${esc(label)}</span><span style="font-size:12.5px;color:var(--sub)">checked ${esc(checked)}</span></div>
      ${refusedReposHTML(repos, health)}`;
  }
  // A new check time alone can replace the whole Now card. Keep diagnostics
  // open by choice and follow the focused repo even if the list reorders.
  function replaceNowCard(slot, html) {
    const doc = slot.ownerDocument;
    const focused = slot.contains(doc.activeElement) && doc.activeElement;
    const previous = slot.querySelector('[data-refusal-diagnostics]');
    const inspecting = focused && previous?.contains(focused);
    slot.innerHTML = html;
    const current = slot.querySelector('[data-refusal-diagnostics]');
    if (previous?.open && current) current.open = true;
    if (!focused) return;
    let action;
    if (inspecting) {
      const repo = focused.dataset.fixRefusedRepo;
      if (repo && current?.open) {
        action = Array.from(current.querySelectorAll('[data-fix-refused-repo]'))
          .find(button => button.dataset.fixRefusedRepo === repo);
      }
      action ??= current?.querySelector('summary') ?? slot.querySelector('[data-health]');
    } else {
      action = focused.id ? doc.getElementById(focused.id) : focused.dataset.go &&
        slot.querySelector('[data-go="' + CSS.escape(focused.dataset.go) + '"]');
    }
    action?.focus({preventScroll:true});
  }
  function refusedReposHTML(repos, healthText = '') {
    const list = refusedReposOf(repos, healthText);
    if (!list.length) return '';
    const items = list.map(r => `<div class="refusal-item" data-refused-repo="${esc(r.id)}"><div class="refusal-head"><b>${esc(r.id)}</b><span class="refusal-cause">${esc(r.cause)}</span></div><button type="button" class="refusal-fix-btn" data-fix-refused-repo="${esc(r.id)}" data-fix-refused-cause="${esc(r.cause)}">Fix with World Assistant</button></div>`).join('');
    return `<details class="refusal-diag" data-refusal-diagnostics data-head-refusals="${list.length} refused"><summary class="refusal-summary">${list.length} refused repo${list.length === 1 ? '' : 's'} — inspect &amp; fix</summary><div class="refusal-list">${items}</div></details>`;
  }
  // Row 207 (w-world-agent-states): typed per-episode agent attention states derived
  // purely from World's own records (never terminal scraping).
  const AGENT_STATES = Object.freeze({ blocked: 'BLOCKED', working: 'WORKING', idle: 'IDLE', done: 'DONE' });
  const BLOCKED_REASONS = Object.freeze({ decision: 'decision', approval: 'approval', confirmation: 'confirmation' });
  function agentStateOf(n) {
    const raw = (n && (n.agentState || n.open?.agentState)) || '';
    return Object.prototype.hasOwnProperty.call(AGENT_STATES, raw) ? raw : '';
  }
  function agentStatePillHTML(state, blockedReason = '') {
    if (!Object.prototype.hasOwnProperty.call(AGENT_STATES, state)) return '';
    const reason = Object.prototype.hasOwnProperty.call(BLOCKED_REASONS, blockedReason) ? blockedReason : '';
    const title = state === 'blocked' ? (reason ? `Waiting on you (${reason})` : 'Waiting on you')
      : state === 'working' ? 'Working in World'
      : state === 'idle' ? 'Session open · idle'
      : 'Episode finished';
    const reasonAttr = state === 'blocked' && reason ? ` data-blocked-reason="${reason}"` : '';
    return `<span class="agent-pill is-${state}" data-agent-state="${state}"${reasonAttr} title="${esc(title)}">${AGENT_STATES[state]}</span>`;
  }
  function blockedEpisodesOf(model) {
    const out = [];
    for (const lane of (model && Array.isArray(model.lanes) ? model.lanes : [])) {
      for (const s of (Array.isArray(lane.states) ? lane.states : [])) {
        if (agentStateOf(s) === 'blocked') {
          out.push({ id: s.id, episode: s.episode || s.label || '', lane: lane.key, blockedReason: s.blockedReason || s.open?.blockedReason || '' });
        }
      }
    }
    return out;
  }
  // Deterministic per-project accent palette for multi-repo main threads.
  const REPO_ACCENTS = Object.freeze([
    '#0d9488', // repo 0: deep teal
    '#4f46e5', // repo 1: indigo
    '#b45309', // repo 2: amber / ochre
    '#be185d', // repo 3: plum / rose
    '#2563eb', // repo 4: royal blue
    '#047857', // repo 5: emerald
    '#7c3aed', // repo 6: violet
    '#c2410c', // repo 7: burnt sienna
  ]);
  function repoAccentFor(index) {
    const i = Number.isInteger(index) ? index : 0;
    const len = REPO_ACCENTS.length;
    return REPO_ACCENTS[((i % len) + len) % len];
  }

  // Vertical activity elevation (Y/Z lift off the ground plane):
  //   ground (0px)  : settled shared commits, done/ended episodes, quiet steps
  //   low    (12px) : idle or pr-open open episodes, drafts
  //   high   (26px) : working (live tool activity) or blocked (needs you) episodes
  const ACTIVITY_ELEVATIONS = Object.freeze({
    ground: Object.freeze({ level: 'ground', liftPx: 0 }),
    low: Object.freeze({ level: 'low', liftPx: 12 }),
    high: Object.freeze({ level: 'high', liftPx: 26 }),
  });
  function activityElevationOf(node, opts = {}) {
    if (!node) return ACTIVITY_ELEVATIONS.ground;
    if (node.kind === 'shared') return ACTIVITY_ELEVATIONS.ground;
    const state = agentStateOf(node);
    if (state === 'blocked' || opts.attention) return ACTIVITY_ELEVATIONS.high;
    if (state === 'working') return ACTIVITY_ELEVATIONS.high;
    if (state === 'done') return ACTIVITY_ELEVATIONS.ground;
    if (state === 'idle') return ACTIVITY_ELEVATIONS.low;
    const openState = node.open?.state || '';
    if (openState === 'ended') return ACTIVITY_ELEVATIONS.ground;
    const live = Boolean(opts.live || node.open?.sessionLive || node.sessionLive);
    if (live) return ACTIVITY_ELEVATIONS.high;
    if (node.kind === 'open' || node.draft) return ACTIVITY_ELEVATIONS.low;
    return ACTIVITY_ELEVATIONS.ground;
  }

  function waitingOnYouLabel(attention, model = null) {
    const count = attention && Number.isFinite(attention.blockedCount) ? attention.blockedCount : blockedEpisodesOf(model).length;
    return count > 0 ? `Waiting on you (${count})` : '';
  }

  // Show observed launch history beside the credential count. Only a complete read can confirm zero live sessions.
  function openRunningHTML(o) {
    const rawLive = Array.isArray(o.live) ? o.live : [];
    const seenKeys = new Set();
    const live = [];
    for (const r of rawLive) {
      if (!r) continue;
      const key = String(r.episode || r.id || '').trim();
      if (key && seenKeys.has(key)) continue;
      if (key) seenKeys.add(key);
      if (r.id) seenKeys.add(String(r.id));
      live.push(r);
    }
    const run = o.lastRun;
    const runMatches = r => Boolean(run && r && ((run.episode && r.episode && String(run.episode) === String(r.episode)) || (run.id && r.id && String(run.id) === String(r.id))));
    const runDup = live.some(runMatches);
    const known = o.status === 'complete' || o.status === 'incomplete';
    const rows = live.slice(0, 4).map(r => {
      const pill = agentStatePillHTML(r.agentState, r.blockedReason);
      const extraRun = runMatches(r) ? ' · ' + lastRunDetail(run) : '';
      return r.id
        ? `<button type="button" class="nl run" data-go="${esc(r.id)}">${pill}<b>${esc(r.episode)}</b>${r.repo ? ' · ' + esc(r.repo) : ''} · ${esc(r.label)}${esc(extraRun)}</button>`
        : `<div class="nl sub">${pill}<b>${esc(r.episode)}</b> · ${esc(r.reason)}${esc(extraRun)}</div>`;
    }).join('');
    const counts = [o.prOpen ? `${o.prOpen} PR open` : '', o.ended ? `${o.ended} sessions ended` : '', o.failed ? `${o.failed} finish not landed` : ''].filter(Boolean).join(' · ');
    const head = known ? `Live sessions · ${live.length}${o.status === 'incomplete' ? '+' : ''}` : 'Live sessions';
    const latest = run && !runDup ? `<button type="button" class="nl run" data-go="${esc(run.id)}"><span><b>${esc(run.episode)}</b> · ${esc(lastRunDetail(run))}</span></button>` : '';
    return `<div class="nsec" data-running><div class="nh">${head}</div>${latest}${rows}${live.length > 4 ? `<div class="nl sub">+${live.length - 4} more</div>` : ''}` +
      `${!live.length && o.status === 'complete' ? '<div class="nl sub">No live sessions</div>' : ''}${counts ? `<div class="nl sub">${esc(counts)}</div>` : ''}${o.note ? `<div class="nl sub">${esc(o.note)}</div>` : ''}</div>`;
  }
  // fetchCoherent reads the model and, with a brane open, its stack from ONE generation. "same": the generation on
  // screen, nothing to re-render; "apply": a coherent pair (stack null with missing when the selection is gone);
  // "keep": the generations disagreed twice, keep the previous view; "fail": the model answered an error.
  async function fetchCoherent(get, selection, shown) {
    let missing = null;
    for (let attempt = 0; attempt < 2; attempt++) {
      const model = await get('/surface/model.json');
      if (!model.ok || !model.body || !Array.isArray(model.body.lanes)) return { kind: 'fail', status: model.status, body: model.body };
      const gen = model.body.generation;
      if (gen != null && gen === shown) return { kind: 'same', model: model.body };
      if (!selection) return { kind: 'apply', model: model.body, stack: null };
      const stack = await get(stackPath(selection.brane, selection.at));
      if (stack.ok && stack.body && stack.body.front) {
        if (stack.body.generation === gen) return { kind: 'apply', model: model.body, stack: stack.body };
        missing = null;
      } else {
        if (gen == null) return { kind: 'fail', status: stack.status, body: stack.body };
        missing = (stack.body && stack.body.reason) || 'the selection could not be read (HTTP ' + stack.status + ')';
      }
    }
    return missing ? { kind: 'apply', missing } : { kind: 'keep' };
  }
  function serviceLineHTML(service) {
    if (!service) return '';
    return '<div class="nl sub" data-service' + (service.warn ? ' style="color:var(--you)"' : '') + '>' + esc(service.line) + '</div>';
  }

  // needsYouHTML is the now card's Needs you (row 201 A3, design §2.8): the pending mint requests of
  // GET /surface/requests.json, each a link to its card; a request the daemon could not read shows why;
  // then the notification opt-in for this browser's permission (design §2.9).
  // Row 201 A4 (design §2.8): then the pending Human.Approve decisions of the same read, each a link to
  // its decision card; a reserved one names its typed owner and a refused one its reason, with no link.
  // Row 243 V3 (design §2.5): then the pending finish confirmations, each a link to its card; a refused one
  // shows its reason with no link; confirmationsUnavailable is said, never hidden.
  function needsYouHTML(r, now, permission, fromHeads = false, withReviewLinks = false) {
    const p = r && Array.isArray(r.pending) ? r.pending : [];
    const ds = r && Array.isArray(r.decisions) ? r.decisions : [];
    const cs = r && Array.isArray(r.confirmations) ? r.confirmations : [];
    const n = p.length + ds.length + cs.length;
    const head = `<div class="nh" style="color:${n ? 'var(--youShell)' : 'var(--sub)'}">Needs you · ${n}</div>`;
    const more = (r && r.confirmationsUnavailable ? `<div class="nl sub">Confirm · unavailable: ${esc(r.confirmationsUnavailable)}</div>` : '')
      + (r && r.decisionsTruncated ? '<div class="nl sub">Older approval requests are not listed; decide them at a terminal with ailang-worldd approve &lt;request-ref&gt;</div>' : '');
    if (!n) return `<div class="nsec" data-needs>${head}<div class="nl sub">${esc(r && r.unavailable || 'Nothing needs you')}</div>${more}${notifyHTML(permission)}</div>`;
    const revLink = ep => withReviewLinks && ep ? ` · <a class="needs-review-link" href="${esc(reviewHashURL(ep))}" data-review-episode="${esc(ep)}">Review &amp; approve →</a>` : '';
    return `<div class="nsec" data-needs>${head}` + p.map(q => q.refused ? `<div class="nl sub">${esc(q.id)} · refused: ${esc(q.refused)}</div>`
      : `<div class="nl"><a id="needs-${esc(q.id)}" href="/surface/approve/${esc(q.id)}"><b>${esc(q.episode)}</b> · ${esc(q.agent)} · ${q.grants} grant${q.grants === 1 ? '' : 's'} · expires in ${Math.max(0, Math.ceil((q.expires - now) / 60))} min</a>`
        + (q.recorded ? ` · approved by ${esc(q.recorded)}, waiting for the minter` : '') + revLink(q.episode) + '</div>').join('') + ds.map(decisionLineHTML).join('') + cs.map(c => confirmLineHTML(c, fromHeads, withReviewLinks)).join('')
      + more + notifyHTML(permission) + '</div>';
  }
  // RESERVED_OWNERS is the typed command that owns a reserved decision (design §2.6 L1).
  const RESERVED_OWNERS = { publish: 'world-publish approve', finish: 'ailang-worldd episode finish' };
  // decisionLineHTML is one decision's Needs-you line (design §2.8).
  function decisionLineHTML(x) {
    if (x.reserved) return `<div class="nl sub">${esc(x.reserved)} approval — use ${esc(RESERVED_OWNERS[x.reserved] || 'its typed owner')} at a terminal</div>`;
    if (x.refusal) return `<div class="nl sub">Decide · ${esc(x.scope)} · refused: ${esc(x.refusal)}</div>`;
    const ref = String(x.request || '').replace(/^sha256:/, '');
    return `<div class="nl"><a id="decide-${esc(ref)}" href="/surface/decide/sha256:${esc(ref)}">Decide · ${esc(x.scope)} · requested by ${esc(x.requester)} · deadline ${hm(new Date(x.deadline * 1000))}</a></div>`;
  }
  // confirmLineHTML is one finish confirmation's Needs-you line (row 243 V3 §2.5): a link to its card only for
  // a summarised row whose id is a confirmation id (store.VerbRequestIDPattern); otherwise its reason, no link.
  function confirmLineHTML(c, fromHeads, withReviewLinks = false) {
    if (c.refused || !CONFIRM_ID.test(c.id)) return `<div class="nl sub">Confirm · ${esc(c.id)} · refused: ${esc(c.refused || 'not a confirmation id')}</div>`;
    const rev = withReviewLinks && c.episode ? ` · <a class="needs-review-link" href="${esc(reviewHashURL(c.episode))}" data-review-episode="${esc(c.episode)}">Review &amp; approve →</a>` : '';
    return `<div class="nl"><a id="confirm-${esc(c.id)}" href="/surface/confirm/${esc(c.id)}#${fromHeads ? 'heads/activity' : 'activity'}">Confirm · episode finish ${esc(c.episode)} · ${esc(c.repository)} ${esc(c.head)}@${esc(String(c.sha || '').slice(0, 12))}`
      + ` · ${c.draft ? 'draft' : 'ready'} · expires ${hm(new Date(c.expires * 1000))}</a>${rev}</div>`;
  }
  // notifyHTML is the opt-in: "Notify me" while this browser has not been asked (permission "default"),
  // its answer once it has, and nothing where the browser has no notifications.
  function notifyHTML(permission) {
    if (permission === 'default') return '<button type="button" class="nl run" id="notify-me">Notify me</button>';
    if (permission === 'granted') return '<div class="nl sub" data-notify>Notifications on</div>';
    return permission === 'denied' ? '<div class="nl sub" data-notify>Notifications are blocked for this page</div>' : '';
  }
  // notifications is what one read of GET /surface/requests.json raises (design §2.9): a "World needs you"
  // for each pending request this tab has not seen, while notifications are granted; each opens its card.
  // seen is null before the page's first read, which raises nothing (the page itself shows those); a read
  // that failed changes nothing. Refused and already-recorded requests are seen but raise nothing.
  // A decision (row 201 A4) is keyed by its request ref; a reserved or refused one is seen but raises nothing.
  function notifications(r, seen, permission, opts = {}) {
    if (!r || !Array.isArray(r.pending)) return { notes: [], seen };
    const ds = Array.isArray(r.decisions) ? r.decisions : [];
    const cs = Array.isArray(r.confirmations) ? r.confirmations : [];
    const preferReview = Boolean(opts && opts.reviewDeepLinks);
    const fresh = seen ? r.pending.filter(q => !seen.has(q.id) && !q.refused && !q.recorded) : [];
    const freshD = seen ? ds.filter(x => !seen.has(x.request) && !x.reserved && !x.refusal) : [];
    const freshC = (seen && preferReview)
      ? cs.filter(c => !seen.has(c.id) && !c.refused && CONFIRM_ID.test(c.id || '') && Boolean(c.episode))
      : [];
    const nextSeen = new Set([
      ...(seen || []),
      ...r.pending.map(q => q.id),
      ...ds.map(x => x.request),
      ...(preferReview ? cs.map(c => c.id) : []),
    ]);
    if (permission !== 'granted') return { seen: nextSeen, notes: [] };
    const notes = [];
    for (const q of fresh) {
      const target = reviewNotificationTarget(false, true, false, Boolean(q.episode), preferReview);
      const href = target === 'review_hash' ? reviewHashURL(q.episode) : ('/surface/approve/' + q.id);
      const note = {
        title: 'World needs you',
        tag: q.id,
        body: `Approve mint request for ${q.episode} (${q.grants} grant${q.grants === 1 ? '' : 's'}), expires ${hm(new Date(q.expires * 1000))}`,
        href,
      };
      if (preferReview) {
        note.requireInteraction = true;
        if (q.episode) note.episode = q.episode;
      }
      notes.push(note);
    }
    for (const x of freshD) {
      const target = reviewNotificationTarget(false, false, true, Boolean(x.episode), preferReview);
      const href = target === 'review_hash' ? reviewHashURL(x.episode) : ('/surface/decide/' + x.request);
      const note = {
        title: 'World needs you',
        tag: x.request,
        body: `Decide ${x.scope} requested by ${x.requester}, deadline ${hm(new Date(x.deadline * 1000))}`,
        href,
      };
      if (preferReview) {
        note.requireInteraction = true;
        if (x.episode) note.episode = x.episode;
      }
      notes.push(note);
    }
    for (const c of freshC) {
      if (reviewNotificationTarget(true, false, false, Boolean(c.episode), preferReview) !== 'review_hash') continue;
      const sha8 = String(c.sha || '').slice(0, 8);
      const refBits = [c.repository, c.head ? (sha8 ? `${c.head}@${sha8}` : c.head) : sha8].filter(Boolean).join(' ');
      notes.push({
        title: `Approve PR · ${c.episode}`,
        tag: c.id,
        body: `Tap to review evidence & sign with Passkey${refBits ? ` (${refBits})` : ''}, expires ${hm(new Date(c.expires * 1000))}`,
        href: reviewHashURL(c.episode),
        episode: c.episode,
        requireInteraction: true,
      });
    }
    return { seen: nextSeen, notes };
  }
  // decidedHTML is the decision list under Needs you (design §2.8): the last few of GET
  // /surface/requests.json's decided requests (newest first; the daemon sends 20), and all of them on request.
  const DECIDED_FEW = 3;
  function decidedHTML(r, all) {
    const d = r && Array.isArray(r.decided) ? r.decided : [];
    if (!d.length) return '';
    return '<div class="nsec" data-decided><div class="nh">Decided</div>' + (all ? d : d.slice(0, DECIDED_FEW)).map(x =>
      `<button type="button" class="nl run decided-item" data-decided-episode="${esc(x.episode)}">You · Minted · ${esc(x.episode)} · ${esc(x.approvedBy)} · ${hm(new Date(x.at * 1000))}</button>`).join('')
      + (d.length > DECIDED_FEW ? `<button type="button" class="nl run" id="decided-all" aria-expanded="${!!all}">${all ? 'Show fewer' : 'Show all ' + d.length}</button>` : '') + '</div>';
  }
  function decisionNodesOf(model, reqs = null) {
    const decidedEps = new Set((Array.isArray(reqs?.decided) ? reqs.decided : []).map(x => x && x.episode).filter(Boolean));
    const out = [];
    const seen = new Set();
    for (const lane of (model && Array.isArray(model.lanes) ? model.lanes : [])) {
      for (const s of (Array.isArray(lane.states) ? lane.states : [])) {
        if (!s || !s.id || seen.has(s.id)) continue;
        const count = Number(s.badge || 0) || (Array.isArray(s.run?.decisions) ? s.run.decisions.length : 0);
        if (count > 0 || (s.episode && decidedEps.has(s.episode))) {
          seen.add(s.id);
          out.push({ id: s.id, episode: s.episode || '', lane: lane.key, count: count || 1 });
        }
      }
    }
    return out;
  }

  // ---------- The bar's verbs (row 243 V1): GET /surface/verb.json decides; only a schema-valid address navigates ----------
  const VERB_ROUTE_BUDGET_MS = 15000;   // above the daemon's 10 s read deadline; a named constant, not a setting
  const VERB_NEEDS = { address: [], result: ['cli'], navigate: ['href'], terminal: ['cli', 'reason'], refused: ['reason'], review: ['text'] };
  const OPERATOR_DRAFT = 'world.operator-request.v1';
  const OPERATOR_PATH = '/surface/operator-actions';
  const OPERATOR_ID = /^oa-[0-9a-f]{32}(?![\s\S])/;
  const EPISODE_ID = /^[a-z0-9][a-z0-9-]{0,63}(?![\s\S])/;
  const PRESET_ID = /^[a-z0-9][a-z0-9-]{0,50}(?![\s\S])/;
  const OPERATION_ID = /^[0-9a-f]{32}(?![\s\S])/;
  const taskValid = task => typeof task === 'string' && task.length > 0 && !task.includes('\0') &&
    new TextEncoder().encode(task).length <= 8192;
  function reviewValid(argv, catalogueGeneration) {
    if (!Array.isArray(argv) || argv[0] !== 'ailang-worldd' || argv[1] !== 'episode' ||
        typeof argv[3] !== 'string' || !EPISODE_ID.test(argv[3]) || argv[4] !== '--preset' ||
        typeof argv[5] !== 'string' || !PRESET_ID.test(argv[5]) || argv[5] === 'se-tools' ||
        !Number.isSafeInteger(catalogueGeneration) || catalogueGeneration <= 0) return false;
    if (argv[2] === 'start') return argv[6] === '--launch' && (argv.length === 7 || (argv.length === 8 && argv[7] === '--headless'));
    return argv[2] === 'finish' && argv[6] === '--confirm-on-surface' &&
      (argv.length === 7 || (argv.length === 8 && argv[7] === '--ready'));
  }
  const operatorTaskValid = (argv, task) => argv[2] === 'finish' ? task === '' : taskValid(task);
  function operatorDraft(storage) {
    try {
      const d = JSON.parse(storage.getItem(OPERATOR_DRAFT));
      const r = d?.request;
      if (typeof d?.body === 'string' && d.body && r && reviewValid(r.argv, r.catalogueGeneration) &&
          typeof r.operationId === 'string' && OPERATION_ID.test(r.operationId) && operatorTaskValid(r.argv, r.task)) return d;
    } catch (_) { /* page stays readable */ }
    return null;
  }
  function operatorCardHref(b, episode, kind = 'start') {
    if (!b || b.v !== 1 || b.kind !== kind || b.episode !== episode || typeof b.id !== 'string' || !OPERATOR_ID.test(b.id) ||
        !['requested', 'confirmed', 'claimed', 'running', 'succeeded', 'failed', 'expired', 'cancelled', 'uncertain'].includes(b.state) ||
        ![b.now, b.createdAt, b.expiresAt].every(Number.isSafeInteger)) return '';
    const path = OPERATOR_PATH + '/' + b.id;
    return b.href === path && b.statusHref === path + '/status.json' ? path : '';
  }
  function operatorRequestControl(panel, io) {
    let draft = operatorDraft(io.storage), busy = false;
    let request = draft?.request;
    return { get request() { return request; }, async submit(task) {
      if (busy || !io.current()) return {};
      if (!request) {
        if (!operatorTaskValid(panel.argv, task)) return { error: 'Enter a task of 1–8192 UTF-8 bytes without NUL.' };
        const operationId = Array.from(io.random(new Uint8Array(16)), n => n.toString(16).padStart(2, '0')).join('');
        request = { argv: panel.argv, operationId, catalogueGeneration: panel.catalogueGeneration, task };
      }
      try {
        io.storage.setItem(OPERATOR_DRAFT, JSON.stringify({ body: draft?.body ?? panel.body, request }));
      } catch (_) {
        return { error: 'Request could not be saved for reconnect. Restore browser storage and retry.' };
      }
      busy = true;
      try {
        const res = await io.fetch(OPERATOR_PATH, {method: 'POST', headers: {'Content-Type': 'application/json'},
          redirect: 'error', credentials: 'omit', signal: io.timeout(VERB_ROUTE_BUDGET_MS), body: JSON.stringify(request)});
        const b = await res.json();
        if (!io.current()) return {};
        const href = res.status === 200 && operatorCardHref(b, request.argv[3], request.argv[2]);
        if (!href) {
          const reason = typeof b?.error === 'string' && typeof b?.reason === 'string' ? b.error + ': ' + b.reason + ' ' : '';
          return { error: reason + 'Request outcome unavailable. Use Reconnect to read or retry this request.' };
        }
        io.storage.removeItem(OPERATOR_DRAFT);
        return { href };
      } catch (_) {
        return { error: 'Request outcome unavailable. Use Reconnect to read or retry this request.' };
      } finally {
        busy = false;
      }
    } };
  }
  const UNREADABLE = { say: 'the verb route answered something this page cannot read', retry: true };
  // verbOutcome maps the route's answer (HTTP status, body text) to one action; anything else is a refusal.
  function verbOutcome(status, text) {
    if (status !== 200) return { say: 'the verb route did not answer: HTTP ' + status, retry: true };
    let b = null;
    try { b = JSON.parse(text); } catch (_) { return UNREADABLE; }
    const need = b && typeof b === 'object' && b.schema === 'world/surface-verb/v1' && b.v === 1 && Object.prototype.hasOwnProperty.call(VERB_NEEDS, b.outcome) ? VERB_NEEDS[b.outcome] : null;
    if (!need || !need.every(k => typeof b[k] === 'string' && b[k] !== '')) return UNREADABLE;
    if (b.outcome === 'review') return reviewValid(b.argv, b.catalogueGeneration)
      ? { review: { argv: b.argv, catalogueGeneration: b.catalogueGeneration, body: b.text } } : UNREADABLE;
    if (b.outcome === 'address') return { address: true };
    if (b.outcome === 'refused') return typeof b.cli === 'string' && b.cli !== '' ? { panel: { head: '$ ' + b.cli, body: b.reason, copy: b.cli } } : { say: b.reason };
    if (b.outcome === 'navigate') return b.href.startsWith('/surface/approve/mr-') || b.href.startsWith('/surface/decide/sha256:') || b.href.startsWith('/surface/confirm/vr-') ? { assign: b.href } : { say: 'refused: unexpected target' };
    if (b.outcome === 'terminal') return { panel: { head: '$ ' + b.cli, body: b.reason + '\nAt a terminal: ' + b.cli, copy: b.cli } };
    const shown = [b.text, b.json, b.stderr].filter(x => typeof x === 'string' && x !== '');
    if (shown.length !== 1 || (b.exit !== undefined && b.exit !== 1 && b.exit !== 3) || (b.stderr !== undefined) !== (b.exit === 1)) return UNREADABLE;
    return { panel: { head: '$ ' + b.cli, body: shown[0] + (b.exit ? 'exit ' + b.exit : ''), copy: '' } };
  }
  // askVerb asks the route under one budget, across the fetch and the body (io carries fetch, the
  // clock and AbortController). A newer ask supersedes an older one: the older is aborted and its
  // answer dropped, never acted on; the newer answers for the bar.
  let verbJob = null;
  function dropVerb() { if (verbJob) { verbJob.superseded = true; verbJob.ctl.abort(); } }
  async function askVerb(raw, io) {
    dropVerb();
    const job = { ctl: new io.AbortController(), superseded: false, late: false };
    verbJob = job;
    const stop = new Promise((_, reject) => job.ctl.signal.addEventListener('abort', () => reject(new Error('aborted'))));
    stop.catch(() => {});
    const timer = io.setTimeout(() => { job.late = true; job.ctl.abort(); }, VERB_ROUTE_BUDGET_MS);
    try {
      const res = await Promise.race([io.fetch('/surface/verb.json?q=' + encodeURIComponent(raw), { signal: job.ctl.signal, headers: { Accept: 'application/json' } }), stop]);
      const text = await Promise.race([res.text(), stop]);
      return job.superseded ? { superseded: true } : verbOutcome(res.status, text);   // an answer that beat the abort is still dropped
    } catch (e) {
      if (job.superseded) return { superseded: true };
      if (job.late) return { say: 'the verb route did not answer in time', retry: true };
      return { say: 'the verb route is unreachable: ' + (e && e.message ? e.message : String(e)), retry: true };
    } finally {
      io.clearTimeout(timer);
      if (verbJob === job) verbJob = null;
    }
  }
  // verbAct runs one action through fx: only an address reaches the address path; only an address,
  // a navigation or a panel clears the bar; a refusal says why and leaves the view and the input.
  function verbAct(act, raw, fx) {
    if (act.superseded) return;
    if (act.review) return fx.review(act.review);
    if (act.address) { fx.clear(); return fx.address(raw); }
    if (act.assign) { fx.clear(); return fx.assign(act.assign); }
    if (act.panel) { fx.clear(); return fx.panel(act.panel); }
    if (act.retry && fx.retry) return fx.retry(act.say);
    fx.say(act.say);
  }
  // goWith is the bar's Enter over fx (design A4): every Enter owns the bar. An empty line supersedes a pending ask and goes
  // home; an answer that arrives after a newer Enter is dropped, and the address path re-checks after its own await.
  let barTurn = 0;
  async function goWith(raw, fx) {
    const turn = ++barTurn, current = () => turn === barTurn;
    if (String(raw == null ? '' : raw).trim() === '') { dropVerb(); return fx.out(); }
    const act = await fx.ask(raw);
    if (!current()) return;
    return verbAct(act, raw, { ...fx.act, address: r => fx.address(r, current), review: p => fx.act.review(p, current) });
  }
  // addressGo is the address bar's own path (M4a's grammar), reached only through the route's address answer; after the
  // index loads it acts only for the current Enter.
  async function addressGo(raw, current, fx) {
    let r = addressTarget(raw, null, fx.parse);
    if (r.error && typeof fx.parse === 'function') {
      try { r = addressTarget(raw, await fx.loadIndex(), fx.parse); } catch (e) { r = { error: 'the surface index could not be read: ' + e.message }; }
      if (!current()) return;
    }
    if (r.home) return fx.out();
    if (r.open) return fx.openState(r.open.brane, r.open.at);
    fx.say(r.error);
  }
  function finishFallbackExplain(body) {
    const raw = String(body || '').replace(/\nAt a terminal:[\s\S]*$/, '').trim();
    if (!raw) return 'Browser finish is unavailable — finish this episode from a terminal instead.';
    if (/^finish blocked:/i.test(raw)) {
      const detail = raw.replace(/^finish blocked:\s*/i, '').trim();
      return detail
        ? `Browser finish is blocked (${detail}) — finish this episode from a terminal instead.`
        : 'Browser finish is blocked — finish this episode from a terminal instead.';
    }
    if (raw === 'changes World' || /runner|unavailable/i.test(raw)) {
      return `Browser finish is unavailable (${raw}) — finish this episode from a terminal instead.`;
    }
    return `Browser finish could not run (${raw}) — finish this episode from a terminal instead.`;
  }
  // verbPanel builds the panel's nodes with textContent only: a report or a reason is never markup.
  function verbPanel(doc, p) {
    const el = doc.createElement('div'), head = doc.createElement('div');
    el.id = 'verb'; el.className = 'pop verb-sheet'; el.setAttribute('role', 'dialog'); el.setAttribute('aria-label', 'Verb');
    if (p.copy && /^ailang-worldd episode finish\b/.test(p.copy)) {
      el.className = 'pop verb-sheet is-cli-fallback';
      head.className = 'verb-head'; head.textContent = 'Finish in terminal';
      const explain = doc.createElement('p');
      explain.className = 'verb-explain';
      explain.textContent = finishFallbackExplain(p.body);
      const details = doc.createElement('details');
      details.className = 'verb-cli-details';
      const summary = doc.createElement('summary');
      summary.className = 'verb-cli-summary';
      summary.textContent = 'Run in terminal ▾';
      const row = doc.createElement('div');
      row.className = 'verb-cli-row';
      const body = doc.createElement('pre');
      body.className = 'verb-body verb-cli-cmd';
      body.textContent = p.copy;
      const b = doc.createElement('button');
      b.type = 'button'; b.className = 'verb-copy-btn'; b.textContent = 'Copy command'; b.dataset.copy = p.copy;
      row.append(body, b);
      details.append(summary, row);
      el.append(head, explain, details);
      return el;
    }
    const body = doc.createElement('pre');
    head.className = 'mono verb-head'; head.textContent = p.head;
    body.className = 'verb-body'; body.textContent = p.body;
    el.append(head, body);
    if (p.copy) { const b = doc.createElement('button'); b.type = 'button'; b.className = 'verb-copy-btn'; b.textContent = 'Copy the line'; b.dataset.copy = p.copy; el.append(b); }
    return el;
  }

  // ---------- Project Filter Bar, Pinned Projects, Quiet Projects Tray & Routine Scheduled Toggle ----------
  const PINNED_PROJECTS_STORAGE_KEY = 'world.pinnedProjects.v1';
  const HIDE_SCHEDULED_STORAGE_KEY = 'world.hideScheduled.v1';
  const PROJECT_FILTER_ACTIVE_THRESHOLD = 4;
  const PROJECT_RECENT_WINDOW_MS = 24 * 60 * 60 * 1000;
  const ROUTINE_SCHEDULED_PREFIXES = Object.freeze(['sched-', 'docs-mission', 'mission-', 'heartbeat', 'ple-']);

  function resolveStorage(storage) {
    if (storage !== undefined) return storage;
    try { return typeof localStorage !== 'undefined' ? localStorage : null; } catch (_) { return null; }
  }

  function loadPinnedProjects(storage) {
    const out = new Set();
    const store = resolveStorage(storage);
    if (!store || typeof store.getItem !== 'function') return out;
    try {
      const raw = store.getItem(PINNED_PROJECTS_STORAGE_KEY);
      if (!raw) return out;
      const parsed = JSON.parse(raw);
      if (Array.isArray(parsed)) {
        for (const item of parsed) {
          if (typeof item === 'string' && item.trim()) out.add(item.trim());
        }
      }
    } catch (_) {}
    return out;
  }

  function savePinnedProjects(pinned, storage) {
    const store = resolveStorage(storage);
    if (!store || typeof store.setItem !== 'function') return false;
    try {
      const list = [...new Set([...(pinned || [])].filter(x => typeof x === 'string' && x.trim()).map(x => x.trim()))].sort();
      store.setItem(PINNED_PROJECTS_STORAGE_KEY, JSON.stringify(list));
      return true;
    } catch (_) {
      return false;
    }
  }

  function togglePinnedProject(pinned, projectId, storage) {
    const next = new Set(pinned || []);
    const id = typeof projectId === 'string' ? projectId.trim() : '';
    if (!id) return next;
    if (next.has(id)) next.delete(id);
    else next.add(id);
    savePinnedProjects(next, storage);
    return next;
  }

  function loadHideScheduled(storage) {
    const store = resolveStorage(storage);
    if (!store || typeof store.getItem !== 'function') return false;
    try { return store.getItem(HIDE_SCHEDULED_STORAGE_KEY) === '1'; } catch (_) { return false; }
  }

  function saveHideScheduled(hide, storage) {
    const store = resolveStorage(storage);
    if (!store || typeof store.setItem !== 'function') return false;
    try { store.setItem(HIDE_SCHEDULED_STORAGE_KEY, hide ? '1' : '0'); return true; } catch (_) { return false; }
  }

  function isLiveEpisodeState(s) {
    if (!s || typeof s !== 'object') return false;
    return Boolean(s.open?.sessionLive || s.sessionLive || agentStateOf(s) === 'working');
  }

  function isPendingEpisodeState(s, pendingEpisodes = new Set()) {
    if (!s || typeof s !== 'object') return false;
    const ep = typeof s.episode === 'string' ? s.episode : '';
    return Boolean((ep && pendingEpisodes && pendingEpisodes.has(ep)) || agentStateOf(s) === 'blocked' || s.open?.state === 'pr-open');
  }

  function isFailedEpisodeState(s) {
    if (!s || typeof s !== 'object') return false;
    const st = s.open?.state || s.state || '';
    return Boolean(
      st === 'push-failed' || st === 'pr-failed' || st === 'ambiguous' || st === 'failed' ||
      s.failed === true || s.lastRun?.failed === true
    );
  }

  const HIGH_SIGNAL_REVIEW_TAGS = Object.freeze([
    '[DECISION]',
    '[ROADMAP-GAP]',
    '[NEEDS-DESIGN]',
    '[QUESTION]',
    '[DELIVERY-FAILED]',
    '[DOWNGRADED]',
    '[REVIEW-HOLD]',
    '[FAILED]',
  ]);

  function hasHighSignalTag(s) {
    if (!s || typeof s !== 'object') return false;
    if (s.signalTier === 'high' || s.open?.signalTier === 'high') return true;
    const explicit = [s.signalTag, s.open?.signalTag];
    for (const raw of explicit) {
      if (typeof raw === 'string' && HIGH_SIGNAL_REVIEW_TAGS.includes(raw.trim())) return true;
    }
    const labels = [s.title, s.label, s.open?.label];
    for (const raw of labels) {
      if (typeof raw !== 'string') continue;
      const t = raw.trim();
      if (!t) continue;
      for (const tag of HIGH_SIGNAL_REVIEW_TAGS) {
        if (t.startsWith(tag)) return true;
      }
    }
    return false;
  }

  function isProtectedEpisodeState(s, pendingEpisodes = new Set()) {
    return isLiveEpisodeState(s) || isPendingEpisodeState(s, pendingEpisodes) || isFailedEpisodeState(s) || hasHighSignalTag(s);
  }

  function isRoutineScheduledEpisode(s) {
    if (!s || typeof s !== 'object') return false;
    if (s.scheduled === true || s.routine === true) return true;
    const fields = [s.episode, s.title, s.label, s.id];
    for (const raw of fields) {
      if (typeof raw !== 'string') continue;
      const lower = raw.trim().toLowerCase();
      if (!lower) continue;
      for (const prefix of ROUTINE_SCHEDULED_PREFIXES) {
        if (lower.startsWith(prefix)) return true;
      }
    }
    return false;
  }

  function shouldHideScheduledState(s, pendingEpisodes = new Set()) {
    if (!s || typeof s !== 'object') return false;
    if (s.kind === 'shared') return false;
    if (isProtectedEpisodeState(s, pendingEpisodes)) return false;
    return isRoutineScheduledEpisode(s);
  }

  function summarizeProjects(D, opts = {}) {
    const pendingEpisodes = opts.pendingEpisodes instanceof Set ? opts.pendingEpisodes : new Set(opts.pendingEpisodes || []);
    const pinned = opts.pinned instanceof Set ? opts.pinned : new Set(opts.pinned || []);
    const hideScheduled = Boolean(opts.hideScheduled);
    const recentWindowMs = Number.isFinite(opts.recentWindowMs) ? opts.recentWindowMs : PROJECT_RECENT_WINDOW_MS;
    const nowMs = Number.isFinite(opts.nowMs) ? opts.nowMs : Date.parse(D?.now || '');
    const lanes = Array.isArray(D?.lanes) ? D.lanes : [];
    const activityUntil = D?.nowEdge?.activityUntil || {};

    const rawRepos = Array.isArray(D?.repos) && D.repos.length
      ? D.repos.filter(r => r && typeof r.id === 'string' && r.id.trim())
      : [];

    const specs = [];
    const seenIds = new Set();
    if (rawRepos.length) {
      rawRepos.forEach((r, idx) => {
        const id = r.id.trim();
        if (seenIds.has(id)) return;
        seenIds.add(id);
        specs.push({
          id,
          name: (typeof r.name === 'string' && r.name.trim()) || (typeof r.label === 'string' && r.label.trim()) || id,
          shared: r.shared || '',
          accent: repoAccentFor(idx),
        });
      });
    } else {
      let idx = 0;
      for (const lane of lanes) {
        if (!lane || lane.draft || lane.apps || lane.key === APPS_KEY) continue;
        const id = typeof lane.repo === 'string' && lane.repo.trim() ? lane.repo.trim() : '';
        if (!id || seenIds.has(id)) continue;
        seenIds.add(id);
        specs.push({
          id,
          name: id,
          shared: isSharedKey(lane.key) ? lane.key : '',
          accent: repoAccentFor(idx++),
        });
      }
    }

    let activeCount = 0, pinnedCount = 0, quietCount = 0, scheduledHiddenTotal = 0;
    const projects = specs.map(spec => {
      const ownedLanes = lanes.filter(l => l && !l.draft && !l.apps && l.key !== APPS_KEY && (l.repo === spec.id || (spec.shared && l.key === spec.shared)));
      let liveCount = 0, pendingCount = 0, failedCount = 0, recentCount = 0, scheduledHiddenCount = 0;
      for (const lane of ownedLanes) {
        for (const s of lane.states || []) {
          const routineHide = shouldHideScheduledState(s, pendingEpisodes);
          if (routineHide) scheduledHiddenCount++;
          if (hideScheduled && routineHide) continue;
          const live = isLiveEpisodeState(s);
          const pending = isPendingEpisodeState(s, pendingEpisodes);
          const failed = isFailedEpisodeState(s);
          if (live) liveCount++;
          if (pending) pendingCount++;
          if (failed) failedCount++;
          if (s.kind !== 'shared') {
            const hasToolAct = Boolean(activityUntil[s.id]);
            const ts = Date.parse(s.at || '');
            const withinWindow = Number.isFinite(nowMs) && Number.isFinite(ts) && (nowMs - ts) <= recentWindowMs;
            if (hasToolAct || withinWindow || (!Number.isFinite(nowMs) && s.kind === 'open')) {
              recentCount++;
            }
          }
        }
      }
      const isActive = liveCount > 0 || pendingCount > 0 || failedCount > 0 || recentCount > 0;
      const isPinned = pinned.has(spec.id);
      const status = (pendingCount > 0 || failedCount > 0) ? 'pending'
        : liveCount > 0 ? 'live'
        : recentCount > 0 ? 'recent'
        : 'quiet';
      if (isActive) activeCount++; else quietCount++;
      if (isPinned) pinnedCount++;
      scheduledHiddenTotal += scheduledHiddenCount;
      return {
        ...spec,
        liveCount,
        pendingCount,
        failedCount,
        recentCount,
        scheduledHiddenCount,
        isActive,
        isPinned,
        status,
      };
    });

    return { projects, activeCount, pinnedCount, quietCount, scheduledHiddenTotal };
  }

  function isWorldAuditedState(s, worldParentIds = null) {
    if (!s || typeof s !== 'object') return false;
    if (s.kind === 'open' || Boolean(s.open) || Boolean(s.episode) || Boolean(s.app) || Boolean(s.appRun) || Boolean(s.run) || Boolean(s.draft)) return true;
    if (worldParentIds && s.id && worldParentIds.has(s.id)) return true;
    return false;
  }

  function filterProjectsAndModel(D, filterState = {}, opts = {}) {
    const pendingEpisodes = opts.pendingEpisodes instanceof Set ? opts.pendingEpisodes : new Set(opts.pendingEpisodes || []);
    const pinned = filterState.pinned instanceof Set ? filterState.pinned : new Set(filterState.pinned || []);
    const hideScheduled = Boolean(filterState.hideScheduled);
    const worldOnly = Boolean(filterState.worldOnly);
    const query = String(filterState.query || '').trim();
    const qLower = query.toLowerCase();
    const summary = summarizeProjects(D, { ...opts, pendingEpisodes, pinned, hideScheduled });

    const requestedMode = filterState.mode;
    const effectiveMode = (requestedMode === 'active' || requestedMode === 'pinned' || requestedMode === 'all')
      ? requestedMode
      : (summary.projects.length > PROJECT_FILTER_ACTIVE_THRESHOLD ? 'active' : 'all');

    const projectById = new Map(summary.projects.map(p => [p.id, p]));
    const focusedProject = filterState.focusedProject && projectById.has(filterState.focusedProject) ? filterState.focusedProject : '';

    const matchesQuery = p => !qLower || p.id.toLowerCase().includes(qLower) || p.name.toLowerCase().includes(qLower);
    const searched = summary.projects.filter(matchesQuery);

    let visibleProjects = [];
    let quietProjects = [];
    if (effectiveMode === 'active') {
      visibleProjects = searched.filter(p => p.isActive || p.id === focusedProject);
      quietProjects = searched.filter(p => !p.isActive && p.id !== focusedProject);
    } else if (effectiveMode === 'pinned') {
      visibleProjects = searched.filter(p => p.isPinned || p.id === focusedProject);
      quietProjects = [];
    } else {
      visibleProjects = searched;
      quietProjects = [];
    }

    const includedProjectIds = focusedProject && (!qLower || matchesQuery(projectById.get(focusedProject)))
      ? new Set([focusedProject])
      : new Set(visibleProjects.map(p => p.id));

    if (!D || !Array.isArray(D.lanes)) {
      return { model: D, summary, effectiveMode, visibleProjects, quietProjects, includedProjectIds, focusedProject, query, hideScheduled, worldOnly };
    }

    const filterByProject = summary.projects.length > 0;
    const sharedToRepo = new Map();
    for (const p of summary.projects) {
      if (p.shared) sharedToRepo.set(p.shared, p.id);
    }

    let worldMergeIds = null;
    if (worldOnly) {
      const epIds = new Set();
      for (const lane of D.lanes) {
        for (const s of lane?.states || []) {
          if (s && (s.kind === 'open' || s.episode || s.run)) epIds.add(s.id);
        }
      }
      worldMergeIds = new Set();
      for (const k of (Array.isArray(D.links) ? D.links : [])) {
        if (k && epIds.has(k.from) && k.to) worldMergeIds.add(k.to);
      }
    }

    const keptStateIds = new Set();
    const keptLaneKeys = new Set();
    const keptRepos = new Set();
    const nextLanes = [];
    for (const lane of D.lanes) {
      if (!lane) continue;
      if (lane.apps || lane.key === APPS_KEY || lane.draft) {
        const states = Array.isArray(lane.states) ? lane.states : [];
        nextLanes.push(lane);
        keptLaneKeys.add(lane.key);
        for (const s of states) if (s && s.id) keptStateIds.add(s.id);
        continue;
      }
      const laneRepo = (typeof lane.repo === 'string' && lane.repo.trim()) || sharedToRepo.get(lane.key) || '';
      if (filterByProject && laneRepo && !includedProjectIds.has(laneRepo)) {
        continue;
      }
      const rawStates = Array.isArray(lane.states) ? lane.states : [];
      let states = hideScheduled ? rawStates.filter(s => !shouldHideScheduledState(s, pendingEpisodes)) : rawStates;
      if (worldOnly) {
        states = states.filter(s => isWorldAuditedState(s, worldMergeIds));
        if (states.length === 0 && !isSharedKey(lane.key)) continue;
      }
      if (hideScheduled && !isSharedKey(lane.key) && states.length === 0 && rawStates.length > 0) {
        continue;
      }
      nextLanes.push(states === rawStates ? lane : { ...lane, states });
      keptLaneKeys.add(lane.key);
      if (laneRepo && states.length > 0) keptRepos.add(laneRepo);
      for (const s of states) if (s && s.id) keptStateIds.add(s.id);
    }

    const finalLanes = worldOnly
      ? nextLanes.filter(lane => {
          if (!isSharedKey(lane.key)) return true;
          const laneRepo = (typeof lane.repo === 'string' && lane.repo.trim()) || sharedToRepo.get(lane.key) || '';
          return (lane.states && lane.states.length > 0) || (laneRepo && keptRepos.has(laneRepo));
        })
      : nextLanes;

    const nextRepos = Array.isArray(D.repos)
      ? D.repos.filter(r => (!filterByProject || (r && includedProjectIds.has(r.id))) && (!worldOnly || (r && keptRepos.has(r.id))))
      : D.repos;
    const nextLinks = Array.isArray(D.links)
      ? D.links.filter(k => k && keptStateIds.has(k.from) && keptStateIds.has(k.to))
      : D.links;

    let nextNowEdge = D.nowEdge;
    if (D.nowEdge?.open?.live && Array.isArray(D.nowEdge.open.live)) {
      const live = D.nowEdge.open.live.filter(sess => sess && (keptStateIds.has(sess.id) || (sess.lane && keptLaneKeys.has(sess.lane))));
      nextNowEdge = { ...D.nowEdge, open: { ...D.nowEdge.open, live } };
    }

    const model = { ...D, repos: nextRepos, lanes: finalLanes, links: nextLinks, nowEdge: nextNowEdge };
    return { model, summary, effectiveMode, visibleProjects, quietProjects, includedProjectIds, focusedProject, query, hideScheduled, worldOnly };
  }

  function clearChildren(el) {
    while (el && el.firstChild) el.removeChild(el.firstChild);
  }

  function buildProjectPillEl(doc, project, { focused = false, onFocus, onPin } = {}) {
    const wrap = doc.createElement('span');
    wrap.className = 'pfb-pill-wrap' + (focused ? ' is-focused' : '') + (project.isPinned ? ' is-pinned' : '');
    wrap.setAttribute('data-pfb-project-wrap', project.id);

    const btn = doc.createElement('button');
    btn.type = 'button';
    btn.className = 'pfb-pill';
    btn.setAttribute('data-pfb-project', project.id);
    btn.setAttribute('aria-pressed', String(Boolean(focused)));
    btn.setAttribute('title', focused ? `Clear focus on ${project.name}` : `Focus ${project.name}`);

    const dot = doc.createElement('span');
    dot.className = `pfb-dot is-${project.status}`;
    dot.setAttribute('aria-hidden', 'true');
    btn.appendChild(dot);

    const name = doc.createElement('span');
    name.className = 'pfb-pill-name';
    name.textContent = project.name;
    btn.appendChild(name);

    const badgeCount = project.pendingCount > 0 ? project.pendingCount : project.liveCount;
    if (badgeCount > 0) {
      const count = doc.createElement('span');
      count.className = 'pfb-pill-count' + (project.pendingCount > 0 ? ' is-pending' : ' is-live');
      count.textContent = String(badgeCount);
      btn.appendChild(count);
    }

    if (typeof onFocus === 'function') {
      btn.addEventListener('click', () => onFocus(project.id));
    }

    const pin = doc.createElement('button');
    pin.type = 'button';
    pin.className = 'pfb-pin' + (project.isPinned ? ' is-pinned' : '');
    pin.setAttribute('data-pfb-pin', project.id);
    pin.setAttribute('aria-pressed', String(Boolean(project.isPinned)));
    pin.setAttribute('aria-label', project.isPinned ? `Unpin ${project.name}` : `Pin ${project.name}`);
    pin.setAttribute('title', project.isPinned ? `Unpin ${project.name}` : `Pin ${project.name}`);
    pin.textContent = project.isPinned ? '★' : '☆';
    if (typeof onPin === 'function') {
      pin.addEventListener('click', e => {
        if (e && typeof e.stopPropagation === 'function') e.stopPropagation();
        onPin(project.id);
      });
    }

    wrap.appendChild(btn);
    wrap.appendChild(pin);
    return wrap;
  }

  // Keep search results, focused projects and the empty-state reset reachable.
  function syncProjectDisclosure(bar, heads) {
    const button = bar._pfbDisclosure;
    if (!button) return false;
    const pills = bar._pfbPills;
    const compact = heads && bar._pfbCanCollapse;
    const collapsed = compact && !bar._pfbExpanded;
    const quiet = bar._pfbQuietSlot._pfbQuietDetails;
    const label = `${heads ? 'Quiet' : 'Quiet projects'} (${bar._pfbQuietCount})`;
    const relabel = Boolean(quiet && quiet.summaryEl.textContent !== label);
    if (relabel) quiet.summaryEl.textContent = label;
    const changed = relabel || button.hidden !== !compact || pills.hidden !== collapsed;
    button.hidden = !compact;
    pills.hidden = collapsed;
    button.setAttribute('aria-expanded', String(!collapsed));
    button.textContent = `Projects (${bar._pfbCount}) ${collapsed ? '▾' : '▴'}`;
    return changed;
  }

  function renderProjectFilterBar(container, doc, result, handlers = {}) {
    if (!container || !doc || !result) return;
    container._pfbHandlers = handlers;

    let controls = container._pfbControls;
    let modesWrap = container._pfbModes;
    let searchInput = container._pfbSearchInput;
    let worldOnlyBtn = container._pfbWorldOnlyBtn;
    let schedBtn = container._pfbSchedBtn;
    let quietSlot = container._pfbQuietSlot;
    let pillsWrap = container._pfbPills;

    if (!controls || controls.parentNode !== container) {
      clearChildren(container);
      controls = doc.createElement('div');
      controls.className = 'pfb-controls';

      modesWrap = doc.createElement('div');
      modesWrap.className = 'pfb-modes';
      modesWrap.setAttribute('role', 'group');
      modesWrap.setAttribute('aria-label', 'Project scope');

      const searchWrap = doc.createElement('label');
      searchWrap.className = 'pfb-search-wrap';
      searchInput = doc.createElement('input');
      searchInput.type = 'search';
      searchInput.id = 'project-filter-search';
      searchInput.className = 'pfb-search';
      searchInput.setAttribute('placeholder', 'Filter projects…');
      searchInput.setAttribute('aria-label', 'Filter projects');
      searchInput.setAttribute('autocomplete', 'off');
      searchInput.setAttribute('spellcheck', 'false');
      searchInput.addEventListener('input', () => {
        container._pfbHandlers?.onSearch?.(searchInput.value);
      });
      searchInput.addEventListener('keydown', e => {
        if (e && typeof e.stopPropagation === 'function') e.stopPropagation();
        if (e && e.key === 'Escape' && searchInput.value) {
          searchInput.value = '';
          container._pfbHandlers?.onSearch?.('');
        }
      });
      searchWrap.appendChild(searchInput);

      worldOnlyBtn = doc.createElement('button');
      worldOnlyBtn.type = 'button';
      worldOnlyBtn.className = 'pfb-toggle-btn pfb-world-only-btn';
      worldOnlyBtn.setAttribute('data-pfb-world-only', '1');
      worldOnlyBtn.textContent = 'λ World only';
      worldOnlyBtn.setAttribute('title', 'Show only World-audited episodes and merges');
      worldOnlyBtn.addEventListener('click', () => {
        container._pfbHandlers?.onToggleWorldOnly?.();
      });

      schedBtn = doc.createElement('button');
      schedBtn.type = 'button';
      schedBtn.className = 'pfb-toggle-btn';
      schedBtn.setAttribute('data-pfb-toggle-scheduled', '1');
      schedBtn.addEventListener('click', () => {
        container._pfbHandlers?.onToggleScheduled?.();
      });

      quietSlot = doc.createElement('div');
      quietSlot.className = 'pfb-quiet-slot';

      controls.appendChild(modesWrap);
      controls.appendChild(searchWrap);
      controls.appendChild(worldOnlyBtn);
      controls.appendChild(schedBtn);
      controls.appendChild(quietSlot);

      const disclosure = doc.createElement('button');
      disclosure.type = 'button';
      disclosure.className = 'pfb-toggle-btn';
      disclosure.addEventListener('click', () => {
        container._pfbExpanded = !container._pfbExpanded;
        syncProjectDisclosure(container, true);
        container._pfbHandlers?.onResize?.();
      });
      controls.appendChild(disclosure);
      container._pfbDisclosure = disclosure;

      pillsWrap = doc.createElement('div');
      pillsWrap.className = 'pfb-pills';
      pillsWrap.setAttribute('role', 'group');
      pillsWrap.setAttribute('aria-label', 'Projects');

      container.appendChild(controls);
      container.appendChild(pillsWrap);

      container._pfbControls = controls;
      container._pfbModes = modesWrap;
      container._pfbSearchInput = searchInput;
      container._pfbWorldOnlyBtn = worldOnlyBtn;
      container._pfbSchedBtn = schedBtn;
      container._pfbQuietSlot = quietSlot;
      container._pfbPills = pillsWrap;
    }

    // 1. Mode pills: Active, Pinned, All
    clearChildren(modesWrap);
    const modeDefs = [
      ['active', 'Active', result.summary.activeCount],
      ['pinned', 'Pinned', result.summary.pinnedCount],
      ['all', 'All', result.summary.projects.length],
    ];
    for (const [modeId, label, count] of modeDefs) {
      const btn = doc.createElement('button');
      btn.type = 'button';
      btn.className = 'pfb-mode-btn';
      btn.setAttribute('data-pfb-mode', modeId);
      btn.setAttribute('aria-pressed', String(result.effectiveMode === modeId));
      const lbl = doc.createElement('span');
      lbl.textContent = label;
      const cnt = doc.createElement('span');
      cnt.className = 'pfb-mode-count';
      cnt.textContent = String(count);
      btn.appendChild(lbl);
      btn.appendChild(cnt);
      btn.addEventListener('click', () => {
        container._pfbHandlers?.onMode?.(modeId);
      });
      modesWrap.appendChild(btn);
    }

    // 2. Sync search input without disturbing focus
    if (doc.activeElement !== searchInput && searchInput.value !== result.query) {
      searchInput.value = result.query;
    }

    // 3. World only & Hide routine scheduled runs toggles
    if (worldOnlyBtn) {
      worldOnlyBtn.setAttribute('aria-pressed', String(Boolean(result.worldOnly)));
    }
    schedBtn.setAttribute('aria-pressed', String(Boolean(result.hideScheduled)));
    schedBtn.textContent = result.summary.scheduledHiddenTotal > 0
      ? `Hide scheduled (${result.summary.scheduledHiddenTotal})`
      : 'Hide scheduled';

    // Keep the disclosure mounted so a live refresh preserves summary focus and open state.
    if (result.effectiveMode === 'active' && result.quietProjects.length > 0) {
      if (!quietSlot._pfbQuietDetails) {
        const details = doc.createElement('details');
        details.className = 'pfb-quiet';
        details.setAttribute('data-pfb-quiet', '1');

        const summaryEl = doc.createElement('summary');
        summaryEl.className = 'pfb-quiet-summary';
        details.appendChild(summaryEl);
        details.addEventListener('keydown', event => {
          if (event.key !== 'Escape' || !details.open || event.defaultPrevented || event.isComposing) return;
          event.preventDefault();
          event.stopPropagation(); // Keep Escape out of the page navigation handler.
          details.open = false;
          summaryEl.focus({ preventScroll: true });
        });

        const tray = doc.createElement('div');
        tray.className = 'pfb-quiet-tray';
        details.appendChild(tray);
        quietSlot.appendChild(details);
        quietSlot._pfbQuietDetails = { summaryEl, tray };
      }
      const { summaryEl, tray } = quietSlot._pfbQuietDetails;
      container._pfbQuietCount = result.quietProjects.length;
      summaryEl.setAttribute('aria-label', `Quiet projects (${container._pfbQuietCount})`);
      clearChildren(tray);
      for (const qp of result.quietProjects) {
        tray.appendChild(buildProjectPillEl(doc, qp, {
          focused: qp.id === result.focusedProject,
          onFocus: id => container._pfbHandlers?.onFocusProject?.(id),
          onPin: id => container._pfbHandlers?.onTogglePin?.(id),
        }));
      }
    } else {
      clearChildren(quietSlot);
      quietSlot._pfbQuietDetails = null;
    }
    // 5. Per-project pills
    container._pfbCount = result.visibleProjects.length;
    container._pfbCanCollapse = container._pfbCount > 0 && !result.query && !result.focusedProject;
    syncProjectDisclosure(container, Boolean(handlers.heads));
    clearChildren(pillsWrap);
    if (result.visibleProjects.length > 0) {
      for (const proj of result.visibleProjects) {
        pillsWrap.appendChild(buildProjectPillEl(doc, proj, {
          focused: proj.id === result.focusedProject,
          onFocus: id => container._pfbHandlers?.onFocusProject?.(id),
          onPin: id => container._pfbHandlers?.onTogglePin?.(id),
        }));
      }
    } else {
      const empty = doc.createElement('span');
      empty.className = 'pfb-empty';
      empty.textContent = result.effectiveMode === 'pinned'
        ? 'No pinned projects yet'
        : result.query
          ? `No projects matching "${result.query}"`
          : 'No active projects right now';
      pillsWrap.appendChild(empty);

      const reset = doc.createElement('button');
      reset.type = 'button';
      reset.className = 'pfb-reset-btn';
      reset.setAttribute('data-pfb-reset', '1');
      reset.textContent = 'Show all';
      reset.addEventListener('click', () => {
        container._pfbHandlers?.onReset?.();
      });
      pillsWrap.appendChild(reset);
    }
  }

  if (typeof module !== 'undefined') module.exports = { needsYouHTML, decidedHTML, decisionNodesOf, notifications, isSharedKey, sourcesHTML, todayHTML, nowHealthHTML, replaceNowCard, refusedReposHTML, openRunningHTML, agentStateOf, agentStatePillHTML, episodeLifecyclePill, episodePrimaryActionHTML, blockedEpisodesOf, waitingOnYouLabel, REPO_ACCENTS, repoAccentFor, activityElevationOf, fetchCoherent, finishMatchesNode, serviceLineHTML, splitFrames, applyDelta, nextBackoff, liveRefreshDelay, clampTip, liveRequest, liveStatus, esc, cleanTitle, shortTitle, prettyModel, agentLine, summaryOf, rowLabel, verdict, LEVELS, levelXs, blendXS,
    adaptModel, projectHeadsModel, isAppState, layoutGraph, withApps, appsCatalogOf, appsViewHTML, headAppsDockHTML, appRunTaskBrief, appChainBrief, appWorkspaceRunsOf, appWorkspaceLiveHTML, appWorkspaceHTML, APPS_KEY, stackBars, barHTML, frontHTML, railHTML, appPath, stackPath, filePath, blobPath, episodeLivePath, episodeViewsPath, approvalEvidencePath, evidenceDigestShapeOk, shortEvidenceDigest, evaluateEvidenceFreshness, evaluateApprovalGate, reviewNotificationTarget, buildReviewFollowUpPayload, renderReviewEvidencePanel, renderReviewFollowUpPanel, renderReviewConnectorCalls, createOverviewViews, filePreviewHTML, fileEvidenceHTML, renderMarkdownHTML, filesTabHTML, liveTabHTML, parseAppQuery, parseAppHash, appHashURL, parseReviewHash, reviewHashURL, reviewViewHTML, addressTarget, lookOf, crumbsHTML, geometry: { PL, PR, PW, CW, CH: DESIGN_H, NOW_W, NOW_GAP, NOW_MARGIN, compute: computeTimelineGeometry },
    VERB_ROUTE_BUDGET_MS, verbOutcome, askVerb, verbAct, verbPanel, goWith, addressGo, operatorDraft, operatorRequestControl, operatorCardHref, showOperatorReview,
    projectFilter: {
      PINNED_PROJECTS_STORAGE_KEY, HIDE_SCHEDULED_STORAGE_KEY, PROJECT_FILTER_ACTIVE_THRESHOLD, ROUTINE_SCHEDULED_PREFIXES,
      loadPinnedProjects, savePinnedProjects, togglePinnedProject, loadHideScheduled, saveHideScheduled,
      isLiveEpisodeState, isPendingEpisodeState, isFailedEpisodeState, hasHighSignalTag, isProtectedEpisodeState, isRoutineScheduledEpisode, shouldHideScheduledState, isWorldAuditedState,
      summarizeProjects, filterProjectsAndModel, renderProjectFilterBar, syncProjectDisclosure,
    },
    osLauncher: {
      BUILTIN_OS_APPS, builtinAppBySlug, parseDirectAppHash, formatRecentRunTime, safeSurfaceBlobURL, osLauncherModel, renderAppsLauncherDOM,
    } };
  if (typeof document === 'undefined') return;

  // ================= The page =================
  const $ = id => document.getElementById(id);
  // setHTML writes markup only when it differs from the last markup this element was given, so a live
  // refresh that changes nothing leaves the nodes, their animations and the focus alone.
  const painted = new WeakMap();
  function setHTML(el, html) {
    if (painted.get(el) === html) return false;
    el.innerHTML = html;
    painted.set(el, html);
    return true;
  }
  const SEAMS = window.WorldSurface || {};
  let T = null, D = null, LANES = {}, N = {}, parents = {}, kids = {}, SH = [], NS = 0, TT = [], LX = [], MAXU = LEVELS.length - 1;
  let STEPS = [], TNOW = 0, NOW_D = new Date(), quiet = [], LY = {}, ROWS = [], MXS = [], XS = [];
  let nameOf, laneTitle, glyphOf, glyphOfNode, lastStep, lastState;
  let recordedModel;
  const arrivals = new Map();
  const arrivalButton = document.querySelector('#episode-arrivals button');
  function updateArrivals(model) {
    if (T && recordedModel && model.generation && model.generation !== recordedModel.generation) {
      const previous = new Set(T.OPEN.map(n => n.id));
      const open = model.lanes.flatMap(lane => lane.states).filter(n => n.kind === 'open');
      const current = new Set(open.map(n => n.id));
      for (const id of arrivals.keys()) if (!current.has(id)) arrivals.delete(id);
      for (const node of open) {
        if (!previous.has(node.id) && node.open?.sessionLive) arrivals.set(node.id, node.at);
      }
    }
    arrivalButton.hidden = !arrivals.size;
    arrivalButton.textContent = arrivals.size === 1 ? '1 new episode · Show' : arrivals.size + ' new episodes · Show latest';
  }
  arrivalButton.addEventListener('click', () => {
    const latest = [...arrivals].sort((a, b) => b[1].localeCompare(a[1]))[0]?.[0];
    if (!latest || !N[latest]) return;
    arrivals.clear();
    arrivalButton.hidden = true;
    if (camera.active) {
      camera.followLane(N[latest].lane);
    } else {
      pinnedTimelineState = latest;
      relayout();
      chooseTimelineNode(latest);
      goNow(false);
      const button = document.querySelector('#tl .node[data-state="' + CSS.escape(latest) + '"]');
      button?.focus({preventScroll:true});
      if (narrow.matches && button) button.scrollIntoView({block:'nearest', inline:'nearest'});
    }
  });
  const activityStyle = document.createElement('style');
  document.head.append(activityStyle);
  let activityTimer;
  function showRecentCalls(model) {
    clearTimeout(activityTimer);
    // Translate server time to elapsed browser time so device clock skew cannot keep a pulse alive.
    const serverNow = Date.parse(model.now), received = performance.now();
    const signals = Object.entries(model.nowEdge?.activityUntil || {});
    function paint() {
      const now = serverNow + performance.now() - received;
      const active = signals.filter(([, until]) => until > now);
      const selectors = active.flatMap(([id]) => {
        const value = CSS.escape(id);
        return [`.node[data-state="${value}"]`, `.node.bub-n:has(>[data-state="${value}"])`,
          `.hc-face[data-head-state="${value}"]`, `.hc-rear[data-rear-state="${value}"]`];
      });
      const rule = selectors.length ? selectors.join(',') + '{--world-call-ring:block;--world-mini-pulse:world-call-mini}' : '';
      if (activityStyle.textContent !== rule) activityStyle.textContent = rule;
      if (active.length) activityTimer = setTimeout(paint, Math.max(1, Math.min(...active.map(([, until]) => until)) - now));
    }
    paint();
  }
  const drafts = WorldHeadDrafts.create(({id, parent, discarded}) => {
    if (!recordedModel) return;
    setModel(recordedModel);
    st.focus = discarded ? parent : id;
    renderTimeline(true);
    applyView();
    camera.present();
    chooseAngle(true, {instant:true, keyboard:true, anchor:st.focus});
  });
  // The published apps (GET /surface/apps.json), drawn as the Apps lane by withApps.
  let APPS = [], appsFilter = 'all';
  const appsViewActive = () => $('stage')?.dataset.view === 'apps';
  const schedulesViewActive = () => $('stage')?.dataset.view === 'schedules';
  const reviewViewActive = () => $('stage')?.dataset.view === 'review';
  const setupViewActive = () => $('stage')?.dataset.view === 'setup';
  // setup-wizard.js and schedules-view.js, or null where this script runs without them.
  const setupWizard = globalThis.WorldSetupWizard?.createSetupWizard(document, window) || null;
  const schedulesView = globalThis.WorldSchedulesView?.createSchedulesView(document, window) || null;
  const reviewState = {
    episodeId: '',
    tab: 'evidence',
    priorURL: '/surface',
    views: [],
    activity: null,
    conv: null,
    liveData: null,
    stack: null,
    evidence: null,
    pinnedEvidence: null,
    staleReason: '',
    followUpOpen: false,
    followUpDraft: '',
    followUpRefs: new Set(),
    followUpResume: true,
    followUpBusy: false,
    followUpStatus: '',
    followUpStatusKind: '',
    artifactPreviews: {},
    loading: false,
    abort: null,
    a2uiCtrls: [],
  };

  function findReviewNode(episodeId) {
    const ep = String(episodeId || '').trim();
    if (!ep) return null;
    const all = Object.values(N);
    return all.find(n => n.episode === ep || n.run?.episode === ep || n.trajectoryEpisode === ep)
      || all.find(n => n.id === ep || n.label === ep)
      || null;
  }

  function stopReviewA2UI() {
    for (const ctrl of reviewState.a2uiCtrls) {
      try { ctrl?.destroy?.(); } catch (_) {}
    }
    reviewState.a2uiCtrls = [];
  }

  function closeReviewView({ navigate = false } = {}) {
    if (reviewState.abort) { reviewState.abort.abort(); reviewState.abort = null; }
    stopReviewA2UI();
    const space = $('review-space');
    if (space) { space.hidden = true; space.inert = true; }
    if (navigate) {
      const target = reviewState.priorURL && !parseReviewHash(reviewState.priorURL.split('#')[1] ? '#' + reviewState.priorURL.split('#')[1] : '')
        ? reviewState.priorURL
        : '/surface';
      if (target.includes('#apps')) {
        openAppsView({ navigate: true });
      } else if (target.includes('#schedules')) {
        openSchedulesView({ navigate: true });
      } else if (target.includes('#heads')) {
        chooseAngle(true, { navigate: true });
      } else {
        chooseAngle(false, { navigate: true });
      }
    }
  }

  function mountReviewA2UI(space, F) {
    stopReviewA2UI();
    if (!space || reviewState.tab !== 'evidence') return;
    const A2UI = window.WorldA2UI;
    if (!A2UI || typeof A2UI.mountView !== 'function') return;
    const a2uiViews = normalizeEpisodeViews(F, reviewState.liveData, reviewState.views);
    a2uiViews.forEach((viewObj, idx) => {
      const slot = space.querySelector(`[data-review-a2ui-slot="${idx}"]`);
      if (!slot) return;
      try {
        const ctrl = A2UI.mountView(slot, viewObj, {
          mode: 'app',
          hostContext: {
            episodeId: reviewState.episodeId,
            grades: {},
            resolvedObjects: new Set(),
            states: {},
            outputs: {},
          },
        });
        if (ctrl) reviewState.a2uiCtrls.push(ctrl);
      } catch (_) {}
    });
  }

  function mountReviewEvidenceDOM(space) {
    if (!space) return;
    const slot = space.querySelector('[data-review-evidence-slot]');
    if (slot) {
      renderReviewEvidencePanel(slot, reviewState.evidence, reviewState.staleReason, document);
    }
    const connSlot = space.querySelector('[data-review-connectors-slot]');
    if (connSlot) {
      renderReviewConnectorCalls(connSlot, reviewState.conv?.connectors, document);
    }
    const followSlot = space.querySelector('[data-review-followup-slot]');
    if (followSlot) {
      const node = findReviewNode(reviewState.episodeId);
      const F = reviewState.stack?.front || node || null;
      const sessions = F?.run?.permissions?.sessions || [];
      const sessionLive = Boolean(reviewState.liveData?.live) || sessions.some(s => s && s.state === 'active');
      renderReviewFollowUpPanel(followSlot, {
        hasPR: Boolean(F?.pr),
        open: reviewState.followUpOpen,
        evidence: reviewState.evidence,
        selectedRefs: reviewState.followUpRefs,
        draftMessage: reviewState.followUpDraft,
        sessionLive,
        resume: reviewState.followUpResume,
        busy: reviewState.followUpBusy,
        statusText: reviewState.followUpStatus,
        statusKind: reviewState.followUpStatusKind,
        notifyPermission: notifyPermission(),
      }, document);
    }
    const stale = Boolean(reviewState.staleReason);
    for (const btn of space.querySelectorAll('[data-review-inline-confirm]')) {
      btn.disabled = stale;
      btn.setAttribute('aria-disabled', String(stale));
    }
  }

  function renderReviewSpace() {
    const space = $('review-space');
    if (!space || !reviewState.episodeId) return;
    const node = findReviewNode(reviewState.episodeId);
    const F = reviewState.stack?.front || node || null;
    space.innerHTML = reviewViewHTML(reviewState.episodeId, {
      node,
      stack: reviewState.stack,
      tab: reviewState.tab,
      views: reviewState.views,
      activity: reviewState.activity,
      conv: reviewState.conv,
      liveData: reviewState.liveData,
      requests: REQS,
      artifactPreviews: reviewState.artifactPreviews,
      loading: reviewState.loading,
    });
    mountReviewA2UI(space, F);
    mountReviewEvidenceDOM(space);
  }

  async function openReviewView(episodeId, { navigate = true } = {}) {
    const ep = String(episodeId || '').trim();
    if (!ep) return;
    yieldToView();
    openSeq++;
    if (appModeHost) closeAppPreview({ navigate: false });
    hideAppPops();
    $('stage').classList.remove('head-approach', 'head-return');
    stackFlight?.cancel();
    if (!reviewViewActive()) {
      const cur = location.pathname + location.search + location.hash;
      reviewState.priorURL = parseReviewHash(location.hash) ? '/surface' : (cur || '/surface');
    }
    if (st.d === 1) {
      resetFinishLinks();
      dismissFilePreview();
      closeFile(false);
      st.d = 0;
      $('root').classList.remove('zoomed');
      $('L1').inert = true;
      renderCrumbs();
    }
    if (camera.active) camera.hide();
    $('L0').inert = true;
    $('head-space').hidden = true;
    $('head-space').inert = true;
    const appsEl = $('apps-space');
    if (appsEl) { appsEl.hidden = true; appsEl.inert = true; appsEl.classList.remove('is-assistant-dedicated'); }
    const schedEl = $('schedules-stage');
    if (schedEl) { schedEl.hidden = true; schedEl.inert = true; }
    $('L1').inert = true;
    $('tip').hidden = true;

    if (reviewState.abort) reviewState.abort.abort();
    const ctrl = new AbortController();
    reviewState.abort = ctrl;
    reviewState.episodeId = ep;
    reviewState.tab = 'evidence';
    reviewState.views = [];
    reviewState.activity = null;
    reviewState.conv = null;
    reviewState.liveData = null;
    reviewState.stack = null;
    reviewState.evidence = null;
    reviewState.pinnedEvidence = null;
    reviewState.staleReason = '';
    reviewState.followUpOpen = false;
    reviewState.followUpDraft = '';
    reviewState.followUpRefs = new Set();
    reviewState.followUpResume = true;
    reviewState.followUpBusy = false;
    reviewState.followUpStatus = '';
    reviewState.followUpStatusKind = '';
    reviewState.artifactPreviews = {};
    reviewState.loading = !findReviewNode(ep);

    const space = $('review-space');
    if (space) {
      renderReviewSpace();
      space.hidden = false;
      space.inert = false;
      space.scrollTop = 0;
    }
    setView('review');
    markAngle(null);
    if (navigate) cameraURL(reviewHashURL(ep), true);
    fromHeads = false;
    fromApps = false;

    const node = findReviewNode(ep);
    const viewsURL = episodeViewsPath(ep);
    const liveURL = episodeLivePath(ep);
    const evidenceURL = approvalEvidencePath(ep);
    const filesURL = node?.brane && node?.id ? '/surface/episode-files.json?' + new URLSearchParams({ brane: node.brane, at: node.id }) : '';
    const stackURL = node?.brane && node?.id ? stackPath(node.brane, node.id) : '';
    const convURL = node?.brane && node?.id ? '/surface/conversation.json?' + new URLSearchParams({ brane: node.brane, at: node.id }) : '';

    await Promise.all([
      viewsURL ? getJSON(viewsURL, ctrl.signal).then(res => {
        if (res.ok && res.body?.schema === 'world/surface-episode-views/v1' && Array.isArray(res.body.views)) {
          reviewState.views = res.body.views;
        }
      }).catch(() => {}) : Promise.resolve(),
      evidenceURL ? fetch(evidenceURL, {
        cache: 'no-store', credentials: 'omit', signal: ctrl.signal, headers: { Accept: 'application/json' },
      }).then(async res => {
        const body = await res.json().catch(() => null);
        if (res.ok && body?.schema === 'world/approval-evidence/v1' && evidenceDigestShapeOk(body.evidence_digest)) {
          reviewState.evidence = body;
          reviewState.pinnedEvidence = { head_sha: String(body.head_sha || ''), evidence_digest: body.evidence_digest };
        }
      }).catch(() => {}) : Promise.resolve(),
      liveURL ? getJSON(liveURL, ctrl.signal).then(res => {
        if (res.ok && res.body?.schema === 'world/surface-episode-live/v1') reviewState.liveData = res.body;
      }).catch(() => {}) : Promise.resolve(),
      filesURL ? getJSON(filesURL, ctrl.signal).then(res => {
        if (res.ok && res.body?.schema === 'world/surface-episode-files/v1') reviewState.activity = res.body;
      }).catch(() => {}) : Promise.resolve(),
      stackURL ? getJSON(stackURL, ctrl.signal).then(res => {
        if (res.ok && res.body?.front) reviewState.stack = res.body;
      }).catch(() => {}) : Promise.resolve(),
      convURL ? getJSON(convURL, ctrl.signal).then(res => {
        if (res.ok && res.body?.schema === 'world/surface-conversation/v1') reviewState.conv = res.body;
      }).catch(() => {}) : Promise.resolve(),
    ]);

    if (ctrl.signal.aborted || reviewState.episodeId !== ep) return;
    reviewState.loading = false;
    renderReviewSpace();

    // Fetch inline Markdown previews from /surface/blob for up to 3 Markdown artifacts.
    const F = reviewState.stack?.front || findReviewNode(ep);
    const mdArtifacts = reviewArtifactsOf(F, { activity: reviewState.activity, liveData: reviewState.liveData })
      .filter(a => a.kind === 'markdown' && a.url)
      .slice(0, 3);
    if (mdArtifacts.length) {
      await Promise.all(mdArtifacts.map(art =>
        fetch(art.url, { cache: 'no-store', signal: ctrl.signal })
          .then(r => r.ok ? r.text() : '')
          .then(text => {
            if (text && !ctrl.signal.aborted) reviewState.artifactPreviews[art.path] = { text };
          })
          .catch(() => {})
      ));
      if (!ctrl.signal.aborted && reviewState.episodeId === ep && reviewViewActive()) {
        renderReviewSpace();
      }
    }
  }
  let RECENT_APP_RUNS = [], recentAppRunsLoadedAt = 0, recentAppRunsInFlight = false;
  let activeBuiltinApp = '', activeBuiltinOpener = null, appFullScreen = false, appsLauncherQuery = '';
  function setAppFullScreen(on) {
    appFullScreen = Boolean(on);
    const space = $('apps-space');
    if (space) space.classList.toggle('is-fullscreen', appFullScreen);
    if (document.body) document.body.classList.toggle('is-app-fullscreen', appFullScreen);
    const fsBtn = document.getElementById('apps-active-fullscreen');
    if (fsBtn) {
      fsBtn.setAttribute('aria-pressed', String(appFullScreen));
      fsBtn.title = appFullScreen ? 'Exit full screen' : 'Full screen';
      fsBtn.setAttribute('aria-label', appFullScreen ? 'Exit full screen' : 'Full screen');
      fsBtn.textContent = appFullScreen ? '⤢' : '⛶';
    }
  }
  function currentAppsCatalog() { return appsCatalogOf(unfilteredModel || D, APPS); }
  function ensureActiveAppBar(space, appDef) {
    if (!space || !appDef) return null;
    let bar = space.querySelector('#apps-active-bar');
    if (!bar) {
      bar = document.createElement('header');
      bar.id = 'apps-active-bar';
      bar.className = 'os-active-bar';
      bar.setAttribute('aria-label', 'Active application');

      const backBtn = document.createElement('button');
      backBtn.type = 'button';
      backBtn.id = 'apps-active-back';
      backBtn.className = 'os-back-btn';
      backBtn.setAttribute('data-apps-back', '1');
      backBtn.title = 'Back to All Apps (Esc)';
      backBtn.textContent = '← All Apps';

      const idWrap = document.createElement('div');
      idWrap.className = 'os-active-id';
      const iconEl = document.createElement('span');
      iconEl.className = 'os-active-icon';
      iconEl.setAttribute('aria-hidden', 'true');
      const titleEl = document.createElement('strong');
      titleEl.className = 'os-active-title';
      idWrap.appendChild(iconEl);
      idWrap.appendChild(titleEl);

      const actionsWrap = document.createElement('div');
      actionsWrap.className = 'os-active-actions';

      const fsBtn = document.createElement('button');
      fsBtn.type = 'button';
      fsBtn.id = 'apps-active-fullscreen';
      fsBtn.className = 'os-fullscreen-btn';
      fsBtn.setAttribute('data-apps-fullscreen', '1');
      fsBtn.setAttribute('aria-pressed', String(appFullScreen));
      fsBtn.title = appFullScreen ? 'Exit full screen' : 'Full screen';
      fsBtn.setAttribute('aria-label', appFullScreen ? 'Exit full screen' : 'Full screen');
      fsBtn.textContent = appFullScreen ? '⤢' : '⛶';

      actionsWrap.appendChild(fsBtn);

      bar.appendChild(backBtn);
      bar.appendChild(idWrap);
      bar.appendChild(actionsWrap);
    }
    const iconEl = bar.querySelector('.os-active-icon');
    const titleEl = bar.querySelector('.os-active-title');
    const fsBtn = bar.querySelector('#apps-active-fullscreen');
    if (iconEl) iconEl.textContent = appDef.icon || '';
    if (titleEl) titleEl.textContent = appDef.title || appDef.slug;
    if (fsBtn) {
      fsBtn.setAttribute('aria-pressed', String(appFullScreen));
      fsBtn.title = appFullScreen ? 'Exit full screen' : 'Full screen';
      fsBtn.setAttribute('aria-label', appFullScreen ? 'Exit full screen' : 'Full screen');
      fsBtn.textContent = appFullScreen ? '⤢' : '⛶';
    }
    const assistantEl = space.querySelector('#assistant-workbench');
    if (assistantEl && assistantEl.parentNode === space) {
      if (bar.parentNode !== space || assistantEl.nextSibling !== bar) {
        space.insertBefore(bar, assistantEl.nextSibling);
      }
    } else if (bar.parentNode !== space || space.firstChild !== bar) {
      space.insertBefore(bar, space.firstChild);
    }
    return bar;
  }
  function closeBuiltinApp({ restoreFocus = false } = {}) {
    const opener = activeBuiltinOpener;
    activeBuiltinApp = '';
    activeBuiltinOpener = null;
    setAppFullScreen(false);
    const space = $('apps-space');
    if (space) {
      space.classList.remove('is-app-active');
      if (space.dataset) delete space.dataset.activeApp;
    }
    if (restoreFocus && opener && opener.isConnected) {
      opener.focus({ preventScroll: true });
    }
  }
  function openBuiltinApp(slug, { navigate = true, openerEl = null, selectRun = null, openRunRef = '' } = {}) {
    const appDef = builtinAppBySlug(slug);
    if (!appDef) return false;
    if (appDef.slug === 'assistant') {
      openAppsView({ navigate, dedicatedAssistant: true });
      return true;
    }
    if (appModeHost) closeAppPreview({ navigate: false });
    if (reviewViewActive()) closeReviewView({ navigate: false });
    openAppsView({ navigate: false, dedicatedAssistant: false, keepActiveApp: true });
    activeBuiltinApp = appDef.slug;
    activeBuiltinOpener = openerEl || document.activeElement;
    const space = $('apps-space');
    if (space) {
      ensureActiveAppBar(space, appDef);
      space.classList.remove('is-assistant-dedicated');
      space.classList.add('is-app-active');
      if (space.dataset) space.dataset.activeApp = appDef.slug;
      space.hidden = false;
      space.inert = false;
      space.scrollTop = 0;
    }
    setAppFullScreen(Boolean(appDef.defaultFullScreen));
    markAngle('apps');
    if (navigate) cameraURL(appHashURL(appDef.slug), true);
    if (appDef.slug === 'files') {
      const inst = window.WorldFilesWorkbench?._instance;
      if (inst) {
        if (openRunRef && typeof inst.openRunRef === 'function') inst.openRunRef(openRunRef);
        else if (selectRun && typeof inst.selectRun === 'function') inst.selectRun(selectRun);
        if (!inst.state?.historyLoaded && typeof inst.loadHistory === 'function') inst.loadHistory();
      }
    } else if (
      (window.WorldMCPWorkbench && typeof window.WorldMCPWorkbench.isSupportedMCPApp === 'function' && window.WorldMCPWorkbench.isSupportedMCPApp(appDef.slug))
      || appDef.slug === 'analytics' || appDef.slug === 'bigquery' || appDef.slug === 'blender' || appDef.slug === 'sentry' || appDef.slug === 'browser'
      || appDef.slug === 'email' || appDef.slug === 'gcs' || appDef.slug === 'docs' || appDef.slug === 'github'
    ) {
      const inst = window.WorldMCPWorkbench?._instance;
      if (inst && typeof inst.activateApp === 'function') {
        inst.activateApp(appDef.slug);
        if (selectRun && typeof inst.selectRun === 'function') inst.selectRun(selectRun);
      }
    } else if (appDef.slug === 'docparse') {
      const inst = window.WorldDocparseWorkbench?._instance;
      if (inst) {
        if (selectRun && typeof inst.selectRun === 'function') inst.selectRun(selectRun);
        if (!inst.state?.historyLoaded && typeof inst.loadHistory === 'function') inst.loadHistory();
      }
    } else if (appDef.slug === 'agentq') {
      const inst = window.WorldAgentQWorkbench?._instance;
      if (inst) {
        if (selectRun && typeof inst.selectRun === 'function') inst.selectRun(selectRun);
        if (!inst.state?.historyLoaded && typeof inst.loadHistory === 'function') inst.loadHistory();
      }
    }
    return true;
  }
  window.WorldOpenInFilesStudio = (runRef) => {
    if (!runRef) return false;
    return openBuiltinApp('files', { navigate: true, openRunRef: String(runRef) });
  };
  async function loadRecentAppRuns(force = false) {
    if (typeof fetch !== 'function' || recentAppRunsInFlight) return;
    const now = Date.now();
    if (!force && recentAppRunsLoadedAt > 0 && now - recentAppRunsLoadedAt < 5000) return;
    recentAppRunsInFlight = true;
    try {
      const resp = await fetch('/surface/app-runs.json?limit=6', {
        credentials: 'omit',
        cache: 'no-store',
      });
      if (!resp.ok) return;
      const data = await resp.json().catch(() => null);
      if (data && Array.isArray(data.runs)) {
        RECENT_APP_RUNS = data.runs;
        recentAppRunsLoadedAt = Date.now();
        if (appsViewActive()) renderAppsSpace();
        if (headFilter === 'apps') renderHeadAppsDock();
      }
    } catch (_) {
    } finally {
      recentAppRunsInFlight = false;
    }
  }
  function renderAppsSpace() {
    const space = $('apps-space');
    if (!space) return;
    let slot = space.querySelector('#apps-catalog-slot');
    if (!slot) {
      for (const child of Array.from(space.children || [])) {
        if (child.classList && child.classList.contains('apps-view')) child.remove();
      }
      slot = document.createElement('div');
      slot.id = 'apps-catalog-slot';
      slot.className = 'apps-catalog-slot';
      space.appendChild(slot);
    }
    const rawModel = osLauncherModel(currentAppsCatalog(), RECENT_APP_RUNS);
    const q = String(appsLauncherQuery || '').trim().toLowerCase();
    const matchesQ = (x) => !q || String(x.title || '').toLowerCase().includes(q) || String(x.summary || '').toLowerCase().includes(q) || String(x.slug || '').toLowerCase().includes(q);
    const model = {
      query: appsLauncherQuery,
      builtins: rawModel.builtins.filter(matchesQ),
      installed: rawModel.installed.filter(matchesQ),
      recentRuns: rawModel.recentRuns,
    };
    const nextHTML = JSON.stringify({
      q,
      b: model.builtins.map(x => [x.slug, x.recentRunCount]),
      i: model.installed.map(x => [x.slug, x.title, x.badge, x.runCount, x.lastRel, x.summary]),
      r: model.recentRuns.map(x => [x.id, x.status, x.app, x.summary, x.timestamp, x.downloadUrl]),
    });
    if (slot._lastHTML !== nextHTML) {
      const activeSearch = document.activeElement && document.activeElement.id === 'os-launcher-search';
      const selPos = activeSearch ? document.activeElement.selectionStart : null;
      slot._lastHTML = nextHTML;
      renderAppsLauncherDOM(slot, model, document);
      if (activeSearch) {
        const nextSearch = slot.querySelector('#os-launcher-search');
        if (nextSearch) {
          nextSearch.focus({ preventScroll: true });
          if (selPos !== null && typeof nextSearch.setSelectionRange === 'function') {
            nextSearch.setSelectionRange(selPos, selPos);
          }
        }
      }
    }
  }
  function renderHeadAppsDock() {
    const dock = $('head-apps-dock');
    if (!dock) return;
    const show = headFilter === 'apps';
    dock.hidden = !show;
    if (show) {
      loadRecentAppRuns();
      dock.innerHTML = headAppsDockHTML(currentAppsCatalog(), RECENT_APP_RUNS);
    }
  }
  function syncAppsUI() {
    const cat = currentAppsCatalog();
    const badge = $('apps-angle-count');
    if (badge) {
      const live = cat.some(c => (c.runs || []).some(r => r.live));
      badge.hidden = cat.length === 0;
      badge.textContent = String(cat.length);
      badge.classList.toggle('has-live', live);
    }
    window.WorldComposer?.setApps?.(cat, (unfilteredModel || D)?.repos || []);
    if (appsViewActive()) renderAppsSpace();
    renderHeadAppsDock();
  }
  async function loadApps() {
    try { const r = await getJSON('/surface/apps.json'); APPS = r.ok && r.body && Array.isArray(r.body.apps) ? r.body.apps : []; } catch (_) { APPS = []; }
    syncAppsUI();
    if (appsViewActive() && !activeBuiltinApp && !$('apps-space')?.classList.contains('is-assistant-dedicated') && !appModeHost) {
      loadRecentAppRuns();
    }
  }
  let unfilteredModel = null, lastProjectFilterResult = null;
  const projectFilterState = {
    mode: 'auto',
    query: '',
    focusedProject: '',
    pinned: loadPinnedProjects(),
    hideScheduled: loadHideScheduled(),
    worldOnly: false,
  };
  function syncProjectFilterBarVisibility(viewName) {
    const bar = $('project-filter-bar');
    if (!bar) return;
    const v = viewName || $('stage')?.dataset.view || '';
    const hasProjects = Boolean(lastProjectFilterResult && lastProjectFilterResult.summary.projects.length > 0);
    const show = Boolean(unfilteredModel && hasProjects && st.d === 0 && (v === 'timeline' || v === 'heads' || v === 'turning'));
    const disclosureChanged = syncProjectDisclosure(bar, v === 'heads' || v === 'turning');
    const changed = bar.hidden === show || disclosureChanged;
    bar.hidden = !show;
    if (changed && T) {
      fit();
      if (camera.active) camera.update();
    }
  }
  function syncProjectFilterBar() {
    const bar = $('project-filter-bar');
    if (!bar || !lastProjectFilterResult) {
      syncProjectFilterBarVisibility();
      return;
    }
    renderProjectFilterBar(bar, document, lastProjectFilterResult, {
      heads: ['heads', 'turning'].includes($('stage')?.dataset.view),
      onResize: () => { fit(); if (camera.active) camera.update(); },
      onMode: mode => {
        projectFilterState.mode = mode;
        projectFilterState.focusedProject = '';
        reapplyProjectFilter();
      },
      onSearch: q => {
        projectFilterState.query = q;
        reapplyProjectFilter();
      },
      onFocusProject: id => {
        projectFilterState.focusedProject = projectFilterState.focusedProject === id ? '' : id;
        reapplyProjectFilter();
      },
      onTogglePin: id => {
        projectFilterState.pinned = togglePinnedProject(projectFilterState.pinned, id);
        reapplyProjectFilter();
      },
      onToggleWorldOnly: () => {
        projectFilterState.worldOnly = !projectFilterState.worldOnly;
        reapplyProjectFilter();
      },
      onToggleScheduled: () => {
        projectFilterState.hideScheduled = !projectFilterState.hideScheduled;
        saveHideScheduled(projectFilterState.hideScheduled);
        reapplyProjectFilter();
      },
      onReset: () => {
        projectFilterState.mode = 'all';
        projectFilterState.query = '';
        projectFilterState.focusedProject = '';
        projectFilterState.worldOnly = false;
        reapplyProjectFilter();
      },
    });
    syncProjectFilterBarVisibility();
  }
  function applyFilteredModel() {
    lastProjectFilterResult = filterProjectsAndModel(unfilteredModel, projectFilterState, {
      pendingEpisodes: pendingEpisodeSet(),
    });
    // Apps on top, the episodes that ran them right under, then each repo: the order is fixed, not a setting.
    T = adaptModel(lastProjectFilterResult.model, { group: 'app' });
    ({ D, LANES, N, parents, kids, SH, NS, TT, LX, MAXU, STEPS, TNOW, NOW_D, quiet, LY, ROWS, nameOf, laneTitle, glyphOf, glyphOfNode, lastStep, lastState } = T);
    headModelCache = null;
    measureStops();
    computeXS(view.u);
    syncProjectFilterBar();
  }
  function reapplyProjectFilter() {
    if (!unfilteredModel) return;
    const pinned = atNow();
    applyFilteredModel();
    if (st.focus && !N[st.focus]) st.focus = defaultFocus();
    renderTimeline(true);
    if (pinned) goNow(false); else applyView();
    repaintHeadTriage();
    if (camera.active) camera.update();
  }
  function setModel(m) {
    updateArrivals(m);
    showRecentCalls(m);
    recordedModel = m;
    unfilteredModel = withApps(drafts.project(m), APPS);
    applyFilteredModel();
    syncAppsUI();
  }
  function measureMini(width) {
    const a = LX[3][0], z = LX[3][NS];
    MXS = LX[3].map(x => 8 + (x - a) / ((z - a) || 1) * Math.max(1, width - 16));
  }
  // The open stack (world/surface-stack/v1), when a brane is open.
  let S = null, F = null, RAIL = [], READS = new Map();
  function setStack(s) { S = s; F = s.front; RAIL = s.rail || []; READS = new Map((F.reads || []).map(r => [r.via + ':' + r.fromId, r])); }
  const railIdx = () => F ? Math.max(0, RAIL.findIndex(r => r.id === F.id)) : 0;
  const setView = v => {
    $('stage').dataset.view = v;
    const setup = $('setup-space');
    if (setup && v !== 'setup') { setup.hidden = true; setup.inert = true; }
    const sched = $('schedules-stage');
    if (sched && v !== 'schedules') { sched.hidden = true; sched.inert = true; }
    if (v === 'brane' || v === 'apps' || v === 'setup' || v === 'schedules' || !T) { showHeadRibbon(false); placeNow(false); }
    syncProjectFilterBarVisibility(v);
  };

  const isBreak = i => breakAt(TT, i);
  const breaksBetween = (a, b) => {
    for (let i = Math.min(a, b) + 1; i <= Math.max(a, b); i++) if (isBreak(i)) return true;
    return false;
  };
  // Enumerate ticks within drawn time spans to skip over unbounded quiet gaps.
  function* tickTimes(step) {
    if (!T.dated) return;
    const first = T.undated ? 1 : 0;
    for (let i = first; i <= NS; i++) {
      if (i > first && !isBreak(i)) {
        for (let t = (Math.floor(TT[i - 1] / step) + 1) * step; t < TT[i]; t += step) {
          yield [t, i - 1 + (t - TT[i - 1]) / (TT[i] - TT[i - 1])];
        }
      }
      if (TT[i] % step === 0) yield [TT[i], i];
    }
  }
  const computeXS = u => { XS = blendXS(LX, u); };
  const posF = f => { f = Math.max(0, Math.min(NS, f)); const i = Math.floor(f), j = Math.min(NS, i + 1); return XS[i] + (XS[j] - XS[i]) * (f - i); };
  const fAt = x => {
    if (x <= XS[0]) return 0; if (x >= XS[NS]) return NS;
    let lo = 0, hi = NS; while (hi - lo > 1) { const m = (lo + hi) >> 1; if (XS[m] <= x) lo = m; else hi = m; }
    return lo + (XS[hi] === XS[lo] ? 0 : (x - XS[lo]) / (XS[hi] - XS[lo]));
  };
  const level = () => view.u < 1.5 ? 'steps' : view.u < 2.5 ? 'hours' : view.u < 3.5 ? 'days' : 'weeks';
  const levelName = () => LEVELS[Math.round(view.u)].name;

  // ---------- Zoom/fit ----------
  const narrow = window.matchMedia('(max-width: 700px)');
  let scale = 1;
  let railCollapsed = false;
  try { railCollapsed = localStorage.getItem('world.railCollapsed') === '1'; } catch (_) {}
  function setRailCollapsed(collapsed) {
    railCollapsed = Boolean(collapsed);
    try { localStorage.setItem('world.railCollapsed', railCollapsed ? '1' : '0'); } catch (_) {}
    const tl = $('tl');
    if (tl) {
      if (railCollapsed) tl.dataset.railCollapsed = '1';
      else delete tl.dataset.railCollapsed;
    }
    fit();
    if (T) renderTimeline(true);
  }
  let decisionsFilterActive = false, decisionsCycleIndex = 0;
  function applyDecisionsFilter() {
    const tl = $('tl'), btn = $('decisions-btn');
    if (tl) {
      if (decisionsFilterActive) tl.dataset.decisionsFilter = '1';
      else delete tl.dataset.decisionsFilter;
    }
    if (btn) btn.setAttribute('aria-pressed', String(decisionsFilterActive));
  }
  function updateDecisionsChip() {
    const btn = $('decisions-btn');
    if (!btn || !D) return;
    const list = decisionNodesOf(D, REQS);
    const count = list.length;
    btn.hidden = count === 0;
    btn.textContent = count > 0 ? `Decisions · ${count}` : 'Decisions';
    btn.title = count > 0 ? `Filter and jump through ${count} node${count === 1 ? '' : 's'} with human decisions` : 'No recorded human decisions';
    if (!count && decisionsFilterActive) {
      decisionsFilterActive = false;
      decisionsCycleIndex = 0;
    }
    applyDecisionsFilter();
  }
  function jumpToDecisionNode() {
    const list = decisionNodesOf(D, REQS);
    if (!list.length) {
      decisionsFilterActive = false;
      decisionsCycleIndex = 0;
      applyDecisionsFilter();
      return;
    }
    if (!decisionsFilterActive) {
      decisionsFilterActive = true;
      decisionsCycleIndex = 0;
    } else if (decisionsCycleIndex + 1 < list.length) {
      decisionsCycleIndex++;
    } else {
      decisionsFilterActive = false;
      decisionsCycleIndex = 0;
      applyDecisionsFilter();
      return;
    }
    applyDecisionsFilter();
    const target = list[decisionsCycleIndex];
    if (!target || !N[target.id]) return;
    const rep = REP[target.id] || target.id;
    chooseTimelineNode(rep);
    ensureVisible(rep);
  }
  function jumpToDecidedEpisode(episode) {
    if (!episode || !N) return;
    const node = Object.values(N).find(n => n && n.episode === episode);
    if (!node) {
      say(`${episode} is not on the current timeline`);
      return;
    }
    if (camera.active) chooseAngle(false, { navigate: true, instant: true });
    if (st.d === 1) out();
    const rep = REP[node.id] || node.id;
    chooseTimelineNode(rep);
    ensureVisible(rep);
    const el = document.querySelector(`#tl .node[data-id="${CSS.escape(rep)}"]`);
    if (el) {
      el.classList.add('is-decision-ping');
      setTimeout(() => el.classList.remove('is-decision-ping'), 1400);
    }
  }

  function fit() {
    const stg = $('stage'), w = stg.clientWidth, h = stg.clientHeight;
    const g = computeTimelineGeometry(w, h, narrow.matches, railCollapsed);
    const changed = g.PL !== PL || g.PR !== PR || g.CW !== CW;
    scale = g.scale;
    const tl = $('tl');
    tl.style.width = g.narrow ? '' : `${g.CW}px`;
    tl.style.transform = scale === 1 ? '' : `scale(${scale})`;
    if (changed) {
      const pinned = T && atNow();
      CW = g.CW; PL = g.PL; PR = g.PR; PW = g.PW;
      if (T) {
        renderTimeline(true);
        if (pinned) goNow(false); else applyView();
      } else {
        const v = tl.querySelector('[data-void]');
        if (v) { v.style.left = `${PL}px`; v.style.width = `${PW}px`; }
      }
    }
    $('br').style.transform = '';
    $('L1').style.background = '';
    if (st.d === 1 && S) placeBars(false);
  }

  // ---------- State ----------
  const st = { d: 0, focus: null };
  const view = { u: 1, L: 0 };
  const reduced = () => $('root').classList.contains('reduced');

  let POS = {}, REP = {}, DISP = {}, LABELED = new Set();
  let pinnedTimelineState = null;
  function layout() { ({ POS, REP, DISP, LABELED } = layoutGraph(T, XS, pinnedTimelineState)); }

  let fromHeads = false, fromApps = false, timelineAnchor = '', stackFlight;
  function chooseTimelineNode(id) {
    timelineAnchor = N[id]?.id || DISP[id]?.ids?.at(-1) || '';
    if (st.focus === id) return;
    st.focus = id;
    applyFocus();
  }
  function sidePoints() {
    const points = new Map(), stageBox = $('stage').getBoundingClientRect();
    const world = $('world')?.getBoundingClientRect();
    if (world) {
      for (const [id, rep] of Object.entries(REP)) {
        const d = DISP[rep];
        points.set(id, {x:world.left - stageBox.left + d.x * scale, y:world.top - stageBox.top - toolbar.offsetHeight + d.y * scale});
      }
    }
    return points;
  }

  function pendingEpisodeSet() {
    const requests = [...(REQS?.pending || []), ...(REQS?.decisions || []), ...(REQS?.confirmations || [])];
    return new Set(requests.filter(r => !r.refused && !r.recorded && (!r.expires || r.expires > REQS.now)).map(r => r.episode).filter(Boolean));
  }
  // Only attribute a pending request to a lane when its episode has one owner.
  function attentionLanes() {
    const pending = pendingEpisodeSet();
    const activeGraph = headModelCache?.graph || T;
    const episodes = new Map(), lanes = new Set();
    for (const node of Object.values(activeGraph?.N || N)) {
      if (!pending.has(node.episode)) continue;
      if (!episodes.has(node.episode)) episodes.set(node.episode, new Set());
      episodes.get(node.episode).add(node.lane);
    }
    for (const owners of episodes.values()) if (owners.size === 1) owners.forEach(lane => lanes.add(lane));
    return lanes;
  }
  let headFilter = 'current', headExplicitKeep = '';
  let headModelCache = null;
  function currentHeadGraph() {
    if (!T || !D) return T;
    if (!followMode) return T;
    const mode = headFilter || 'current';
    const pending = pendingEpisodeSet();
    const key = JSON.stringify([D.generation || '', D.now || '', mode, headExplicitKeep, [...pending].sort(), D.lanes?.length || 0]);
    if (headModelCache?.key === key) return headModelCache.graph;
    const projected = projectHeadsModel(D, mode, { keepID: headExplicitKeep, pendingEpisodes: pending });
    const graph = adaptModel(projected.model);
    if (mode !== 'current' && typeof WorldHeadCamera !== 'undefined') {
      const baseProjected = projectHeadsModel(D, 'current', { keepID: headExplicitKeep, pendingEpisodes: pending });
      const baseGraph = adaptModel(baseProjected.model);
      const baseScene = WorldHeadCamera.layout(baseGraph, { width: 1280, height: 720, attention: attentionLanes() });
      const preferredSides = new Map();
      for (const [lane, info] of baseScene.plan?.lanes || []) {
        preferredSides.set(lane, Math.sign(info.origin));
      }
      graph.preferredSides = preferredSides;
    }
    headModelCache = { key, graph, counts: projected.counts };
    return graph;
  }
  const headAgent = n => agentLine(n) || cap(n?.agent || '');
  const camera = WorldCameraController.create($('stage'), $('head-space'), {
    model:() => currentHeadGraph(), timeXs:() => (currentHeadGraph() || T)?.LX?.[1] || XS, sidePoints, attention:attentionLanes, reduced,
    glyph:(n, size) => glyphOfNode(n, size), title:n => cleanTitle(n.title) || n.episode || n.label || n.id,
    summary:summaryOf, agent:agentLine, headAgent, tag:tagOf, lastRunLabel, lastRunDetail, mergeFileSummary, stops:() => miniStops,
    confirmations:() => (Array.isArray(REQS?.confirmations) ? REQS.confirmations : []),
    copy:text => navigator.clipboard?.writeText?.(text)?.then(() => say('Copied CLI command')),
    open:id => open(id),
    select:id => { if (N[id]) { st.focus = id; camera.select(id); } },
    placeStatus:placeNow,
    timeChanged: (index, active) => updateHeadRibbon(index, active && st.d === 0),
    sideVisible:keyboard => {
      $('L0').inert = false;
      if (keyboard) $('timeline-angle').focus({preventScroll:true});
    }
  });

  function markAngle(which) {
    const active = which === 'assistant' ? 'apps' : which;
    for (const [id, name] of [['timeline-angle','timeline'], ['head-angle','heads'], ['apps-angle','apps'], ['schedules-angle','schedules']]) {
      const el = $(id);
      if (!el) continue;
      if (name === active) el.setAttribute('aria-current', 'page');
      else el.removeAttribute('aria-current');
    }
  }
  function cameraURL(url, push) {
    if (location.pathname + location.search + location.hash === url) return;
    history[push ? 'pushState' : 'replaceState'](null, '', url);
  }
  function faceFor(id) {
    const space = $('head-space');
    const exact = space.querySelector(`[data-head-state="${CSS.escape(id)}"],[data-rear-state="${CSS.escape(id)}"],[data-lineage-state="${CSS.escape(id)}"]`);
    if (exact) return exact;
    const lane = N[id]?.lane;
    return lane && space.querySelector(`[data-head-lane="${CSS.escape(lane)}"]`);
  }
  function animateStack(face, back) {
    stackFlight?.cancel();
    if (reduced() || !face || !face.width) return;
    const front = $('front').getBoundingClientRect();
    if (!front.width || !front.height) return;
    const zoom = face.width / front.width;
    const x = face.left + face.width / 2 - (front.left + front.width / 2), y = face.top - front.top;
    const crop = Math.max(0, front.height - face.height / zoom);
    const small = {transform:`translate(${x}px,${y}px) scale(${zoom})`, transformOrigin:'50% 0', clipPath:`inset(0 0 ${crop}px)`,opacity:.4};
    const full = {transform:'none', transformOrigin:'50% 0', clipPath:'inset(0 0 0px)',opacity:1};
    stackFlight = $('front').animate(back ? [full,small] : [small,full], {duration:640, easing:'cubic-bezier(.34,.04,.21,1)'});
    return stackFlight;
  }
  function openAppsView({navigate=true, keyboard=false, dedicatedAssistant=null, keepActiveApp=false} = {}) {
    yieldToView();
    openSeq++;
    if (appModeHost) closeAppPreview({ navigate: false });
    if (reviewViewActive()) closeReviewView({ navigate: false });
    if (!keepActiveApp) closeBuiltinApp({ restoreFocus: false });
    hideAppPops();
    $('stage').classList.remove('head-approach','head-return');
    stackFlight?.cancel();
    if (st.d === 1) {
      resetFinishLinks();
      dismissFilePreview();
      closeFile(false);
      st.d = 0;
      $('root').classList.remove('zoomed');
      $('L1').inert = true;
      renderCrumbs();
    }
    if (camera.active) camera.hide();
    $('L0').inert = true;
    $('head-space').hidden = true;
    $('head-space').inert = true;
    const schedEl = $('schedules-stage');
    if (schedEl) { schedEl.hidden = true; schedEl.inert = true; }
    $('L1').inert = true;
    $('tip').hidden = true;
    const isAssistant = dedicatedAssistant === null ? (location.hash === '#assistant' && !navigate) : Boolean(dedicatedAssistant);
    if (isAssistant) closeBuiltinApp({ restoreFocus: false });
    const space = $('apps-space');
    if (space) {
      const wasHidden = space.hidden;
      renderAppsSpace();
      space.classList.toggle('is-assistant-dedicated', isAssistant);
      space.hidden = false;
      space.inert = false;
      if (wasHidden) space.scrollTop = 0;
    }
    setView('apps');
    markAngle('apps');
    if (navigate) cameraURL(isAssistant ? '/surface#assistant' : '/surface#apps', true);
    if (!isAssistant && !keepActiveApp) loadRecentAppRuns();
    fromHeads = false;
    fromApps = false;
    if (keyboard) $('apps-angle')?.focus({preventScroll:true});
  }
  // The setup checklist (setup-wizard.js) over the stage. It needs no model, so a new World with
  // nothing on its timeline can still open it.
  function openSetupView({navigate=true, keyboard=false} = {}) {
    const space = $('setup-space');
    if (!space || !setupWizard) return;
    yieldToView();
    openSeq++;
    if (appModeHost) closeAppPreview({ navigate: false });
    if (reviewViewActive()) closeReviewView({ navigate: false });
    closeBuiltinApp({ restoreFocus: false });
    hideAppPops();
    for (const id of ['keys', 'look']) { $(id).hidden = true; $(id + '-btn').setAttribute('aria-expanded', 'false'); }
    $('stage').classList.remove('head-approach','head-return');
    stackFlight?.cancel();
    if (st.d === 1) {
      resetFinishLinks();
      dismissFilePreview();
      closeFile(false);
      st.d = 0;
      $('root').classList.remove('zoomed');
      renderCrumbs();
    }
    if (camera.active) camera.hide();
    $('L0').inert = true;
    $('L1').inert = true;
    $('head-space').hidden = true;
    $('head-space').inert = true;
    const appsEl = $('apps-space');
    if (appsEl) { appsEl.hidden = true; appsEl.inert = true; appsEl.classList.remove('is-assistant-dedicated'); }
    const schedEl = $('schedules-stage');
    if (schedEl) { schedEl.hidden = true; schedEl.inert = true; }
    $('tip').hidden = true;
    space.hidden = false;
    space.inert = false;
    space.scrollTop = 0;
    setView('setup');
    markAngle('setup');
    if (navigate) cameraURL('/surface#setup', true);
    fromHeads = false;
    fromApps = false;
    setupWizard.open(space);
    if (keyboard) space.querySelector('h1')?.focus({preventScroll:true});
  }
  function openSchedulesView({navigate=true, keyboard=false} = {}) {
    const space = $('schedules-stage');
    if (!space || !schedulesView) return;
    yieldToView();
    openSeq++;
    if (appModeHost) closeAppPreview({ navigate: false });
    if (reviewViewActive()) closeReviewView({ navigate: false });
    closeBuiltinApp({ restoreFocus: false });
    hideAppPops();
    for (const id of ['keys', 'look']) { $(id).hidden = true; $(id + '-btn').setAttribute('aria-expanded', 'false'); }
    $('stage').classList.remove('head-approach','head-return');
    stackFlight?.cancel();
    if (st.d === 1) {
      resetFinishLinks();
      dismissFilePreview();
      closeFile(false);
      st.d = 0;
      $('root').classList.remove('zoomed');
      renderCrumbs();
    }
    if (camera.active) camera.hide();
    $('L0').inert = true;
    $('L1').inert = true;
    $('head-space').hidden = true;
    $('head-space').inert = true;
    const appsEl = $('apps-space');
    if (appsEl) { appsEl.hidden = true; appsEl.inert = true; appsEl.classList.remove('is-assistant-dedicated'); }
    const setupEl = $('setup-space');
    if (setupEl) { setupEl.hidden = true; setupEl.inert = true; }
    $('tip').hidden = true;
    space.hidden = false;
    space.inert = false;
    space.scrollTop = 0;
    setView('schedules');
    markAngle('schedules');
    if (navigate) cameraURL('/surface#schedules', true);
    fromHeads = false;
    fromApps = false;
    schedulesView.open(space, {
      onNavigateEpisode: ep => openReviewView(ep, { navigate: true }),
    });
    if (keyboard) space.querySelector('h1')?.focus({preventScroll:true});
  }
  function chooseAngle(heads, {navigate=true, instant=false, keyboard=false, anchor=null} = {}) {
    if (!T) {
      // Nothing to draw, but Setup, Apps, and Schedules still close onto the page that says so.
      if (!setupViewActive() && !appsViewActive() && !schedulesViewActive()) return;
      if (appModeHost) closeAppPreview({ navigate: false });
      closeBuiltinApp({ restoreFocus: false });
      hideAppPops();
      const appsEl = $('apps-space');
      if (appsEl) { appsEl.hidden = true; appsEl.inert = true; appsEl.classList.remove('is-assistant-dedicated'); }
      const schedEl = $('schedules-stage');
      if (schedEl) { schedEl.hidden = true; schedEl.inert = true; }
      $('L0').inert = false;
      setView(voidKind);
      markAngle('timeline');
      if (navigate) cameraURL('/surface', true);
      return;
    }
    yieldToView();
    openSeq++;
    if (appModeHost) closeAppPreview({ navigate: false });
    if (reviewViewActive()) closeReviewView({ navigate: false });
    closeBuiltinApp({ restoreFocus: false });
    hideAppPops();
    const appsEl = $('apps-space');
    if (appsEl) { appsEl.hidden = true; appsEl.inert = true; appsEl.classList.remove('is-assistant-dedicated'); }
    const setupEl = $('setup-space');   // the camera sets its own view name, so setView may not run
    if (setupEl) { setupEl.hidden = true; setupEl.inert = true; }
    const schedEl = $('schedules-stage');
    if (schedEl) { schedEl.hidden = true; schedEl.inert = true; }
    const wasStack = st.d === 1;
    $('stage').classList.remove('head-approach','head-return');
    stackFlight?.cancel();
    if (wasStack && heads && !instant && !reduced()) $('stage').classList.add('head-return');
    if (wasStack) {
      resetFinishLinks();
      dismissFilePreview();
      closeFile(false);
      timelineAnchor = N[F.id]?.id || T.aliasOf[F.id] || '';
      st.d = 0;
      $('root').classList.remove('zoomed');
      $('L1').inert = true;
      renderCrumbs();
    }
    const chosen = anchor || timelineAnchor;
    const node = N[chosen] || N[T.aliasOf[chosen]];
    if (node) st.focus = node.id;
    headExplicitKeep = heads && node ? node.id : '';
    headModelCache = null;
    if (wasStack && fromHeads && !heads && !camera.active) camera.turn(true, st.focus, {instant:true});
    if (!heads && st.focus && REP[st.focus]) {
      pinnedTimelineState = st.focus;
      relayout();
      ensureVisible(st.focus, false);
      if (narrow.matches) {
        const y = DISP[REP[st.focus]].y;
        const layer = $('L0');
        if (y < layer.scrollTop + 40 || y > layer.scrollTop + layer.clientHeight - 40) layer.scrollTop = y - layer.clientHeight / 2;
      }
      applyFocus();
    }
    $('L0').inert = heads || camera.active;
    $('tip').hidden = true;
    markAngle(heads ? 'heads' : 'timeline');
    if (navigate) cameraURL(heads ? '/surface#heads' : '/surface', true);
    const id = N[st.focus] ? st.focus : DISP[st.focus]?.ids?.at(-1);
    const frameNode = heads && Boolean(node);
    if (heads) timelineAnchor = '';
    camera.turn(heads, id, {instant:instant || wasStack && heads, keyboard, frameNode});
    if (!heads && !camera.active) { setView('timeline'); $('L0').inert = false; }
    syncProjectFilterBarVisibility(heads ? 'heads' : 'timeline');
    if ($('stage').classList.contains('head-return')) {
      const face = faceFor(st.focus)?.getBoundingClientRect();
      const flight = animateStack(face, true);
      const finish = () => $('stage').classList.remove('head-return');
      if (flight) flight.finished.then(finish, () => {}); else finish();
    }
    fromHeads = false;
    fromApps = false;
  }

  // ---------- Timeline (static frame) ----------
  const readFrom = id => [...READS.values()].some(rd => rd.fromId === id);
  const linksOf = id => {
    const r = new Map();
    if (isCluster(id)) return r;
    (parents[id] || []).forEach(p => r.set(p, 'built on'));
    (kids[id] || []).forEach(c => r.set(c, 'built on'));
    if (F && id === F.id) READS.forEach(rd => { if (N[rd.fromId] && !r.has(rd.fromId)) r.set(rd.fromId, 'read'); });
    if (F && readFrom(id) && !r.has(F.id)) r.set(F.id, 'read');
    return r;
  };
  const dayDiff = iso => { const a = new Date(iso), b = NOW_D; return Math.round((Date.UTC(b.getUTCFullYear(), b.getUTCMonth(), b.getUTCDate()) - Date.UTC(a.getUTCFullYear(), a.getUTCMonth(), a.getUTCDate())) / 864e5); };
  const lastShared = key => ((LANES[key] && LANES[key].states) || []).filter(s => s.kind === 'shared').reduce((a, s) => !a || s.rank > a.rank ? s : a, null);
  function statusOf(key) {
    const run = T.OPEN.find(n => n.lane === key && n.open && n.open.sessionLive);
    if (run) return `<span class="stat on" data-tip="node:${esc(run.id)}">session live</span>`;
    const s = isSharedKey(key) ? (key === 'shared' ? N[SH.at(-1)] : lastShared(key)) : lastStep(key);
    const on = s && dayDiff(s.at) <= 1;
    return `<span class="stat${on ? ' on' : ''}" data-tip="${s ? 'node:' + s.id : ''}">${on ? 'active' : 'quiet'}</span>`;
  }
  function progressOf(key) {
    const l = LANES[key];
    if (l.apps) { const runs = (l.states || []).filter(s => s.appRun).length; return `<div class="prog">${l.published} published app${l.published === 1 ? '' : 's'} · ${runs} run${runs === 1 ? '' : 's'}</div>`; }
    if (isSharedKey(key)) { const g = T.groupOf(key), n = (l.states || []).filter(s => s.kind === 'shared').length; return `<div class="prog">${n} shared record${n === 1 ? '' : 's'} on ${esc(g.repo ? g.repo.branch : 'dev')}</div>`; }
    const ms = l.milestones;
    if (ms && ms.names) {
      const dots = ms.names.map(nm => {
        const done = ms.doneNames.includes(nm), rev = ms.inReview === nm, nx = ms.next === nm;
        const style = done ? `background:${l.colour};border-color:${l.colour}` : rev ? `background:linear-gradient(90deg, ${l.colour} 50%, transparent 50%);border-color:${l.colour}` : nx ? `border-color:${l.colour}` : 'border-color:var(--line)';
        return `<span class="msd" style="${style}"></span>`;
      }).join('');
      return `<div class="prog" data-tip="ms:${key}"><span class="mst">${dots}</span><b>${ms.done} of ${ms.total}</b></div>
        <div class="prog sub">${esc(ms.inReview)} in review · next ${esc(ms.next)}</div>`;
    }
    const n = l.stepsLanded != null ? l.stepsLanded : l.states.length;
    return `<div class="prog">${n} step${n === 1 ? '' : 's'} landed</div>`;
  }
  // The Apps lane head is a clean, breathable gateway to #apps with live status,
  // avoiding cramped truncated chips in the 236px sidebar column.
  function appsHead(key, y) {
    const l = LANES[key], cat = l.catalog || [], runs = cat.reduce((a, c) => a + c.runs.length, 0);
    const live = cat.reduce((a, c) => a + c.runs.filter(r => r.live).length, 0);
    return `<div class="apps-head" data-lane="${esc(key)}" style="top:${y - 34}px">
      <span class="l1"><span class="apps-tag">${appGlyph(11, '#fff')}Apps</span><span class="ah-c">${cat.length} app${cat.length === 1 ? '' : 's'} · ${runs} run${runs === 1 ? '' : 's'}</span></span>
      <span class="apps-head-actions"><button type="button" class="apps-open-btn" data-open-apps="1">Open Apps <span aria-hidden="true">→</span></button>${live > 0 ? `<span class="apps-live-badge"><i class="live-pulse" aria-hidden="true"></i>${live} running</span>` : ''}</span></div>`;
  }
  function appCardHTML(c, y) {
    const day = c.publishedAt ? `${dayOf(c.publishedAt)}` : '';
    const runs = c.runs.length ? c.runs.map(r => `<div class="ap-run" data-app-run="${esc(r.id)}" role="button" tabindex="0">${r.live ? '<span class="tl-legend-live"></span>' : '<span class="ap-dot"></span>'}<span class="qn"><b>${esc(r.episode)}</b><span class="qg">${esc(r.status || 'episode')}</span></span><span class="w">${esc(r.rel)}</span></div>`).join('')
      : '<div class="ap-none">No runs yet</div>';
    const tags = (xs, cls) => xs.map(x => `<span class="ap-tag${cls ? ' ' + cls : ''}">${esc(x)}</span>`).join('');
    return `<div class="app-pop" data-app-pop="${esc(c.name)}" style="left:16px;top:${y + 30}px" hidden>
      <div class="ap-h">${appGlyph(22)}<div class="qn"><b>${esc(c.title)}</b><span class="qg">${esc(c.name)} · v${esc(String(c.version))} · published ${esc(day)}</span></div></div>
      ${c.summary ? `<div class="ap-sum">${esc(c.summary)}</div>` : ''}
      <div class="ap-row"><span class="ap-k">May use</span><span class="ap-v">${tags(c.grants)}</span></div>
      ${c.outputs.length ? `<div class="ap-row"><span class="ap-k">Makes</span><span class="ap-v">${tags(c.outputs, 'mono')}</span></div>` : ''}
      ${c.checks.length ? `<div class="ap-row"><span class="ap-k">Checked by</span><span class="ap-v">${tags(c.checks, 'mono')}</span></div>` : ''}
      <div class="ap-actions"><button type="button" class="ap-preview-btn" data-app-preview="${esc(c.name)}">Open full screen</button><span class="ap-hint">Click app to open full screen</span></div>
      <div class="ap-sec">Runs · ${c.runs.length}</div>${runs}
      <div class="ap-foot">${c.launchable ? 'Published, so it can be launched once launching from an app lands (row 274 M2).' : 'Not launchable: only published apps launch.'}${c.runs.length ? ' Runs are matched by the app named in the episode task.' : ''}</div>
    </div>`;
  }
  let appHoverTimer = null;
  function clearAppHoverTimer() {
    if (appHoverTimer) { clearTimeout(appHoverTimer); appHoverTimer = null; }
  }
  function hideAppPops(opts = {}) {
    clearAppHoverTimer();
    const keepList = Boolean(opts.keepList);
    document.querySelectorAll('[data-app-pop]').forEach(p => {
      if (keepList && p.dataset.appPop === '*') return;
      p.hidden = true;
      p.classList.remove('beside-list');
    });
    document.querySelectorAll('.app-chip').forEach(b => {
      if (keepList && b.dataset.appChip === '*') return;
      b.setAttribute('aria-expanded', 'false');
    });
  }
  function showAppPop(name, opts = {}) {
    if (!name || name === '*' || appModeHost) return;
    clearAppHoverTimer();
    const keepList = Boolean(opts.besideList);
    document.querySelectorAll('[data-app-pop]').forEach(p => {
      if (keepList && p.dataset.appPop === '*') { p.hidden = false; return; }
      const match = p.dataset.appPop === name;
      p.hidden = !match;
      p.classList.toggle('beside-list', match && keepList);
    });
    document.querySelectorAll('.app-chip').forEach(b => {
      if (keepList && b.dataset.appChip === '*') return;
      b.setAttribute('aria-expanded', String(b.dataset.appChip === name));
    });
  }
  function scheduleHideAppPops(opts = {}) {
    clearAppHoverTimer();
    appHoverTimer = setTimeout(() => {
      appHoverTimer = null;
      hideAppPops(opts);
    }, 160);
  }
  let appModeCtrl = null, appModeHost = null, appModeOpener = null, appWorkspaceCleanup = null;
  let appModeAppName = '', appModePriorURL = '';
  function closeAppPreview(opts = {}) {
    const navigate = opts.navigate !== false;
    const toApps = Boolean(opts.toApps);
    const hadHost = Boolean(appModeHost || appModeCtrl || appWorkspaceCleanup);
    const priorURL = appModePriorURL;
    if (appWorkspaceCleanup) { try { appWorkspaceCleanup(); } catch (_) {} appWorkspaceCleanup = null; }
    if (appModeCtrl) { try { appModeCtrl.destroy(); } catch (_) {} appModeCtrl = null; }
    if (appModeHost) { appModeHost.remove(); appModeHost = null; }
    appModeAppName = '';
    appModePriorURL = '';
    const opener = appModeOpener;
    appModeOpener = null;
    if (hadHost && navigate) {
      if (toApps || !priorURL || priorURL === '/surface#apps') {
        if (!appsViewActive()) openAppsView({ navigate: true });
        else cameraURL('/surface#apps', true);
      } else {
        cameraURL(priorURL, true);
        markAngle(camera.active ? 'heads' : (appsViewActive() ? 'apps' : 'timeline'));
      }
    }
    if (opener && opener.isConnected && !toApps) opener.focus({ preventScroll: true });
  }
  function recentPreviewWorktreeFiles() {
    const out = [];
    if (!T || !N) return out;
    for (const node of Object.values(N)) {
      if (!Array.isArray(node.files)) continue;
      for (const f of node.files) {
        const p = typeof f === 'string' ? f : f?.path;
        if (typeof p === 'string' && window.WorldA2UI?.isSafeWorktreePath?.(p) && !out.includes(p)) {
          out.push(p);
          if (out.length >= 12) return out;
        }
      }
    }
    return out;
  }
  function openAppWorkspace(entry, openerEl, initOpts = {}) {
    const A2UI = window.WorldA2UI;
    const savedPriorURL = appModePriorURL || (parseAppHash(location.hash) ? '/surface#apps' : (location.pathname + location.search + location.hash || '/surface'));
    closeAppPreview({ navigate: false });
    appModeOpener = openerEl || document.activeElement;
    appModeAppName = entry.name || '';
    appModePriorURL = savedPriorURL;
    const runs = appWorkspaceRunsOf(entry, D);
    const worktreeFiles = recentPreviewWorktreeFiles();
    const allApps = (() => {
      const cat = currentAppsCatalog();
      return cat.length ? cat : (Array.isArray(APPS) ? APPS : []);
    })();
    const chainApps = allApps.filter(a => a && a.name && a.name !== entry.name);
    let selectedInputs = (Array.isArray(initOpts?.inputs) ? initOpts.inputs : [])
      .map(cleanWorkspacePath)
      .filter((p, i, arr) => p && arr.indexOf(p) === i);
    let outputDir = defaultOutputDirOf(entry);
    let notes = typeof initOpts?.notes === 'string' ? initOpts.notes : '';
    let selectedEpisode = initOpts?.preferReady ? '' : (runs[0]?.episode || '');
    let latestLiveData = null;
    let latestEpisodeViews = [];
    let activeTab = '';
    let selectedFile = '';
    let filePreview = null;
    let selectedChainTarget = chainApps[0]?.name || '';
    let a2uiMountCtrls = [];
    const liveCount = runs.filter(r => r.live).length;
    const version = entry.version || 1;
    const stripOpts = {
      appName: entry.name,
      appTitle: entry.title || entry.name,
      appVersion: `v${version}`,
      actor: entry.agent || '',
      liveState: 'published',
      stateLabel: `Published · v${version}`,
      runningCount: liveCount,
      needsYouCount: 0,
      quitTitle: 'Back to Apps (Esc)',
    };
    const host = document.createElement('div');
    host.id = 'app-mode-host';
    host.className = 'a2ui-preview-host ws-host';
    host.setAttribute('role', 'region');
    host.setAttribute('aria-label', `${entry.title || entry.name} workspace`);

    const shell = document.createElement('div');
    shell.className = 'a2ui-appmode-shell';
    shell.setAttribute('data-a2ui-appmode', 'true');

    const stripHost = document.createElement('div');
    stripHost.className = 'a2ui-world-strip-host';
    const renderStrip = () => {
      if (A2UI && typeof A2UI.renderWorldStripHTML === 'function') {
        stripHost.innerHTML = A2UI.renderWorldStripHTML(stripOpts);
      } else {
        stripHost.innerHTML = `<header class="a2ui-world-strip" data-world-strip="true"><div class="a2ui-strip-id"><button type="button" class="a2ui-strip-back" data-world-strip-quit="true" title="Back to Apps (Esc)">← Apps</button><nav class="a2ui-strip-crumb" aria-label="Application breadcrumb"><span class="a2ui-strip-crumb-root">Apps</span><span class="a2ui-strip-crumb-sep" aria-hidden="true">/</span><strong class="a2ui-strip-name">${esc(entry.title || entry.name)}</strong></nav></div><div class="a2ui-strip-status"><span class="a2ui-strip-state a2ui-strip-state-published">Published · v${esc(String(version))}</span></div></header>`;
      }
    };
    renderStrip();

    const viewport = document.createElement('div');
    viewport.className = 'a2ui-appmode-viewport';
    viewport.setAttribute('data-a2ui-viewport', 'true');
    viewport.innerHTML = appWorkspaceHTML(entry, runs, selectedEpisode, null, {
      inputs: selectedInputs,
      outputDir,
      notes,
      worktreeFiles,
      activeTab,
      selectedFile,
      filePreview,
      chainApps,
      chainTarget: selectedChainTarget,
      episodeViews: latestEpisodeViews,
      preferReady: Boolean(initOpts?.preferReady),
    });

    shell.appendChild(stripHost);
    shell.appendChild(viewport);
    host.appendChild(shell);
    ($('stage') || document.body).appendChild(host);
    appModeHost = host;
    markAngle('apps');
    if (initOpts?.navigate !== false && entry.name) cameraURL(appHashURL(entry.name), true);

    let liveAbort = null;
    let previewAbort = null;
    let pollTimer = null;
    let repoFetchAbort = null;
    let repoFilterTimer = null;
    let uploadInFlight = false;
    const inputMeta = {};
    const repoBrowser = {
      open: false,
      loaded: false,
      loading: false,
      repo: '',
      repos: [],
      query: '',
      files: [],
      total: 0,
      truncated: false,
      error: '',
    };
    const stopPreview = () => {
      if (previewAbort) { previewAbort.abort(); previewAbort = null; }
    };
    const stopA2UI = () => {
      for (const ctrl of a2uiMountCtrls) {
        try { ctrl?.destroy?.(); } catch (_) {}
      }
      a2uiMountCtrls = [];
    };
    const stopRepoBrowser = () => {
      if (repoFilterTimer) { clearTimeout(repoFilterTimer); repoFilterTimer = null; }
      if (repoFetchAbort) { repoFetchAbort.abort(); repoFetchAbort = null; }
    };
    const stopLive = () => {
      if (pollTimer) { clearTimeout(pollTimer); pollTimer = null; }
      if (liveAbort) { liveAbort.abort(); liveAbort = null; }
      stopPreview();
      stopRepoBrowser();
      stopA2UI();
    };

    const currentRun = () => runs.find(r => r.episode === selectedEpisode) || null;

    const paintLivePanel = (run, liveData) => {
      stopA2UI();
      const panel = viewport.querySelector('[data-ws-live-panel]');
      if (panel) {
        panel.innerHTML = appWorkspaceLiveHTML(entry, run, liveData, {
          inputs: selectedInputs,
          outputDir,
          activeTab,
          selectedFile,
          filePreview,
          chainApps,
          chainTarget: selectedChainTarget,
          episodeViews: latestEpisodeViews,
        });
      }
      const sub = viewport.querySelector('.ws-right .a2ui-card-sub');
      if (sub) sub.textContent = run ? run.episode : 'Ready to run';
      const pendingCount = Number(liveData?.pendingCount || 0);
      if (stripOpts.needsYouCount !== pendingCount) {
        stripOpts.needsYouCount = pendingCount;
        renderStrip();
      }
      const a2uiViews = normalizeEpisodeViews(run, liveData, latestEpisodeViews);
      if (a2uiViews.length && panel && A2UI && typeof A2UI.mountView === 'function') {
        a2uiViews.forEach((viewObj, idx) => {
          const slot = panel.querySelector(`[data-ws-a2ui-slot="${idx}"]`);
          if (!slot) return;
          try {
            const ctrl = A2UI.mountView(slot, viewObj, {
              mode: 'app',
              hostContext: {
                episodeId: run?.episode || '',
                grades: {},
                resolvedObjects: new Set(),
                states: {},
                outputs: {},
              },
              onOutputOpen: ({ outputRef } = {}) => {
                if (run && outputRef) fetchOutputPreview(run, outputRef);
              },
            });
            if (ctrl) a2uiMountCtrls.push(ctrl);
          } catch (_) {}
        });
      }
    };

    const syncRepoBrowser = () => {
      const box = viewport.querySelector('[data-ws-repo-browser]');
      const toggleBtn = viewport.querySelector('[data-ws-browse-repo]');
      if (toggleBtn) toggleBtn.setAttribute('aria-expanded', repoBrowser.open ? 'true' : 'false');
      if (!box) return;
      box.hidden = !repoBrowser.open;
      if (!repoBrowser.open) return;
      const active = document.activeElement;
      const wasFilter = Boolean(active && active.matches && active.matches('[data-ws-repo-filter]'));
      const selStart = wasFilter ? active.selectionStart : null;
      const selEnd = wasFilter ? active.selectionEnd : null;
      box.innerHTML = workspaceRepoBrowserHTML(repoBrowser, selectedInputs);
      if (wasFilter) {
        const nextFilter = box.querySelector('[data-ws-repo-filter]');
        if (nextFilter) {
          nextFilter.focus({ preventScroll: true });
          if (selStart !== null && selEnd !== null) {
            try { nextFilter.setSelectionRange(selStart, selEnd); } catch (_) {}
          }
        }
      }
    };

    const syncInputControls = () => {
      const chipsEl = viewport.querySelector('[data-ws-input-chips]');
      if (chipsEl) {
        const html = workspaceInputChipsHTML(selectedInputs, inputMeta);
        chipsEl.innerHTML = html;
        chipsEl.hidden = !html;
      }
      const quickEl = viewport.querySelector('[data-ws-quick-add]');
      if (quickEl) {
        const html = workspaceQuickAddHTML(worktreeFiles, selectedInputs);
        quickEl.innerHTML = html;
        quickEl.hidden = !html;
      }
      if (repoBrowser.open) syncRepoBrowser();
      if (!selectedEpisode) paintLivePanel(null, null);
    };

    const showInputError = msg => {
      const errEl = viewport.querySelector('[data-ws-input-err]');
      if (!errEl) return;
      errEl.textContent = msg || '';
      errEl.hidden = !msg;
    };

    const showUploadStatus = (msg, state = '') => {
      const statusEl = viewport.querySelector('[data-ws-upload-status]');
      if (!statusEl) return;
      statusEl.textContent = msg || '';
      statusEl.dataset.state = state;
      statusEl.hidden = !msg;
    };

    const fetchRepoFiles = async (repo = repoBrowser.repo, query = repoBrowser.query) => {
      if (repoFetchAbort) { repoFetchAbort.abort(); repoFetchAbort = null; }
      repoBrowser.repo = repo || '';
      repoBrowser.query = query || '';
      repoBrowser.loading = true;
      repoBrowser.error = '';
      syncRepoBrowser();
      const ctrl = new AbortController();
      repoFetchAbort = ctrl;
      try {
        const params = new URLSearchParams();
        if (repoBrowser.repo) params.set('repo', repoBrowser.repo);
        if (repoBrowser.query.trim()) params.set('q', repoBrowser.query.trim());
        const qs = params.toString();
        const url = '/surface/repo-files.json' + (qs ? '?' + qs : '');
        const res = await getJSON(url, ctrl.signal);
        if (ctrl.signal.aborted || appModeHost !== host) return;
        repoBrowser.loading = false;
        repoBrowser.loaded = true;
        if (!res.ok || !res.body) {
          repoBrowser.error = res.body?.reason || 'Could not load repository files.';
          repoBrowser.files = [];
          repoBrowser.total = 0;
          repoBrowser.truncated = false;
        } else {
          repoBrowser.repo = res.body.repo || repoBrowser.repo;
          repoBrowser.repos = Array.isArray(res.body.repos) ? res.body.repos : [];
          repoBrowser.files = Array.isArray(res.body.files) ? res.body.files : [];
          repoBrowser.total = Number(res.body.total || repoBrowser.files.length);
          repoBrowser.truncated = Boolean(res.body.truncated);
          repoBrowser.error = '';
        }
        syncRepoBrowser();
      } catch (_) {
        if (ctrl.signal.aborted || appModeHost !== host) return;
        repoBrowser.loading = false;
        repoBrowser.error = 'Could not reach the World daemon to list repository files.';
        syncRepoBrowser();
      }
    };

    const uploadLocalFiles = async fileList => {
      if (uploadInFlight) return;
      const files = Array.from(fileList || []).filter(Boolean);
      if (!files.length) return;
      if (files.length > 10) {
        showInputError('Upload at most 10 files at a time.');
        return;
      }
      const maxBytes = 25 * 1024 * 1024;
      const oversized = files.find(f => Number(f.size) > maxBytes);
      if (oversized) {
        showInputError(`${oversized.name} exceeds the 25 MiB per-file upload limit.`);
        return;
      }
      showInputError('');
      uploadInFlight = true;
      const chooseBtn = viewport.querySelector('[data-ws-choose-files]');
      if (chooseBtn) chooseBtn.disabled = true;
      showUploadStatus(`Uploading ${files.length} file${files.length === 1 ? '' : 's'}…`, 'busy');
      try {
        const fd = new FormData();
        for (const f of files) fd.append('files', f, f.name);
        const res = await fetch('/surface/app-inputs', {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          body: fd,
        });
        let body = null;
        try { body = await res.json(); } catch (_) {}
        if (appModeHost !== host) return;
        if (!res.ok) {
          showUploadStatus('', '');
          showInputError(body?.reason || `Upload refused (HTTP ${res.status}).`);
          return;
        }
        const returned = Array.isArray(body?.files) ? body.files : [];
        let addedCount = 0;
        for (const item of returned) {
          const clean = cleanWorkspacePath(item?.path || '');
          if (!clean) continue;
          inputMeta[clean] = { bytes: Number(item?.bytes || 0), stagedRef: item?.staged_ref || '' };
          if (!selectedInputs.includes(clean)) {
            selectedInputs = [...selectedInputs, clean];
            addedCount++;
          }
        }
        syncInputControls();
        showUploadStatus(
          returned.length
            ? `Uploaded ${returned.length} file${returned.length === 1 ? '' : 's'} to inbox/${addedCount < returned.length ? ' (updated existing)' : ''}.`
            : 'No files were added.',
          'ok'
        );
      } catch (_) {
        if (appModeHost !== host) return;
        showUploadStatus('', '');
        showInputError('Could not reach the World daemon to upload files.');
      } finally {
        uploadInFlight = false;
        if (chooseBtn) chooseBtn.disabled = false;
      }
    };

    const addInputPath = raw => {
      const text = String(raw || '').trim();
      if (!text) { showInputError(''); return; }
      const clean = cleanWorkspacePath(text);
      if (!clean) {
        showInputError('Enter a safe relative path (e.g. docs/report.pdf or inbox/) without leading / or ..');
        return;
      }
      showInputError('');
      if (!selectedInputs.includes(clean)) {
        selectedInputs = [...selectedInputs, clean];
        syncInputControls();
      }
      const inputEl = viewport.querySelector('[data-ws-input-field]');
      if (inputEl) inputEl.value = '';
    };

    const fetchOutputPreview = async (run, pathStr, source) => {
      stopPreview();
      if (!run || !pathStr) return;
      const brane = run.brane || run.lane || '';
      const node = run.nodeId || '';
      const src = source || run.source || (run.live ? 'episode-write' : 'committed');
      selectedFile = pathStr;
      const ext = fileExt(pathStr);
      const url = brane && node ? blobPath(brane, node, pathStr, 'after', src) : '';
      if (!url) {
        filePreview = { path: pathStr, error: 'Output preview is unavailable until World commits or records the episode state.' };
        paintLivePanel(run, latestLiveData);
        return;
      }
      if (WS_IMAGE_EXTS.has(ext)) {
        filePreview = { path: pathStr, kind: 'image', blobUrl: url };
        paintLivePanel(run, latestLiveData);
        return;
      }
      filePreview = { path: pathStr, loading: true, blobUrl: url };
      paintLivePanel(run, latestLiveData);
      const ctrl = new AbortController();
      previewAbort = ctrl;
      try {
        const res = await fetch(url, { signal: ctrl.signal, credentials: 'same-origin' });
        if (ctrl.signal.aborted || appModeHost !== host || selectedEpisode !== run.episode || selectedFile !== pathStr) return;
        if (res.ok) {
          const text = await res.text();
          if (ctrl.signal.aborted || appModeHost !== host || selectedEpisode !== run.episode || selectedFile !== pathStr) return;
          filePreview = { path: pathStr, kind: 'text', text: text.length > 200000 ? text.slice(0, 200000) + '\n… (truncated)' : text, blobUrl: url };
          paintLivePanel(run, latestLiveData);
          return;
        }
        const metaRes = await getJSON(filePath(brane, node, pathStr, src), ctrl.signal);
        if (ctrl.signal.aborted || appModeHost !== host || selectedEpisode !== run.episode || selectedFile !== pathStr) return;
        if (metaRes.ok && metaRes.body) {
          filePreview = { path: pathStr, evidence: metaRes.body, blobUrl: url };
        } else {
          filePreview = { path: pathStr, error: 'Output content is not available for preview yet.', blobUrl: url };
        }
        paintLivePanel(run, latestLiveData);
      } catch (_) {
        if (ctrl.signal.aborted || appModeHost !== host || selectedEpisode !== run.episode || selectedFile !== pathStr) return;
        filePreview = { path: pathStr, error: 'Could not load output preview.', blobUrl: url };
        paintLivePanel(run, latestLiveData);
      }
    };

    const ensureInitialPreview = (run, liveData) => {
      if (!run) return;
      const files = workspaceRunFilesOf(run, liveData);
      if (!files.length) return;
      const target = (selectedFile && files.find(f => f.path === selectedFile)) || files[0];
      if (!target) return;
      if (filePreview && filePreview.path === target.path && !filePreview.loading) return;
      fetchOutputPreview(run, target.path, target.source);
    };

    const fetchRunLive = async ep => {
      stopLive();
      const run = runs.find(r => r.episode === ep) || null;
      if (!run) { latestLiveData = null; latestEpisodeViews = []; paintLivePanel(null, null); return; }
      const path = episodeLivePath(run.episode);
      const viewsPath = episodeViewsPath(run.episode);
      if (!path) {
        latestLiveData = { unavailable: true, reason: 'Live episode feed path unavailable.' };
        latestEpisodeViews = [];
        paintLivePanel(run, latestLiveData);
        ensureInitialPreview(run, latestLiveData);
        return;
      }
      const ctrl = new AbortController();
      liveAbort = ctrl;
      let data = null;
      let fetchedViews = [];
      const livePromise = getJSON(path, ctrl.signal)
        .then(res => {
          if (res.ok && res.body?.schema === 'world/surface-episode-live/v1') data = res.body;
          else if (res.body?.reason) data = { unavailable: true, reason: res.body.reason };
        })
        .catch(() => {});
      const viewsPromise = viewsPath
        ? getJSON(viewsPath, ctrl.signal)
            .then(res => {
              if (res.ok && res.body?.schema === 'world/surface-episode-views/v1' && Array.isArray(res.body.views)) {
                fetchedViews = res.body.views;
              }
            })
            .catch(() => {})
        : Promise.resolve();
      await Promise.all([livePromise, viewsPromise]);
      if (ctrl.signal.aborted || appModeHost !== host || selectedEpisode !== ep) return;
      data ||= { unavailable: true, reason: 'Live episode feed unavailable.' };
      latestLiveData = data;
      latestEpisodeViews = fetchedViews;
      paintLivePanel(run, data);
      ensureInitialPreview(run, data);
      if (data.live || run.live) {
        pollTimer = setTimeout(() => {
          if (appModeHost === host && selectedEpisode === ep) fetchRunLive(ep);
        }, 4000);
      }
    };

    const onHostClick = ev => {
      if (ev.target.closest('[data-world-strip-quit]')) {
        closeAppPreview({ navigate: true, toApps: true });
        return;
      }
      if (ev.target.closest('[data-world-strip-needs-you]')) {
        const run = currentRun();
        closeAppPreview({ navigate: !(run && (run.nodeId || run.id)) });
        if (run && (run.nodeId || run.id)) open(run.nodeId || run.id);
        return;
      }
      if (ev.target.closest('[data-ws-choose-files]')) {
        viewport.querySelector('[data-ws-file-input]')?.click();
        return;
      }
      if (ev.target.closest('[data-ws-browse-repo]')) {
        repoBrowser.open = !repoBrowser.open;
        syncRepoBrowser();
        if (repoBrowser.open && !repoBrowser.loaded && !repoBrowser.loading) {
          fetchRepoFiles(repoBrowser.repo, repoBrowser.query);
        }
        return;
      }
      const repoFileBtn = ev.target.closest('[data-ws-repo-file]');
      if (repoFileBtn) {
        const target = cleanWorkspacePath(repoFileBtn.dataset.wsRepoFile || '');
        if (!target) return;
        if (selectedInputs.includes(target)) {
          selectedInputs = selectedInputs.filter(p => p !== target);
        } else {
          selectedInputs = [...selectedInputs, target];
        }
        syncInputControls();
        return;
      }
      if (ev.target.closest('[data-ws-input-add]')) {
        const inputEl = viewport.querySelector('[data-ws-input-field]');
        addInputPath(inputEl?.value || '');
        inputEl?.focus();
        return;
      }
      const quickBtn = ev.target.closest('[data-ws-input-quick]');
      if (quickBtn) {
        addInputPath(quickBtn.dataset.wsInputQuick || '');
        return;
      }
      const removeBtn = ev.target.closest('[data-ws-input-remove]');
      if (removeBtn) {
        const target = removeBtn.dataset.wsInputRemove || '';
        selectedInputs = selectedInputs.filter(p => p !== target);
        syncInputControls();
        return;
      }
      const launchBtn = ev.target.closest('[data-ws-launch]');
      if (launchBtn) {
        const appToLaunch = launchBtn.dataset.wsLaunch || entry.name;
        const outEl = viewport.querySelector('[data-ws-output-dir]');
        const notesEl = viewport.querySelector('[data-ws-notes]');
        const pendingInputEl = viewport.querySelector('[data-ws-input-field]');
        const extra = cleanWorkspacePath(pendingInputEl?.value || '');
        const finalInputs = extra && !selectedInputs.includes(extra) ? [...selectedInputs, extra] : selectedInputs;
        outputDir = outEl ? outEl.value.trim() : outputDir;
        notes = notesEl ? notesEl.value : notes;
        const task = appRunTaskBrief(entry, { inputs: finalInputs, outputDir, notes });
        closeAppPreview();
        const composer = window.WorldComposer;
        if (typeof composer?.openForApp === 'function') composer.openForApp(appToLaunch, { task, inputs: finalInputs });
        else if (typeof composer?.openApp === 'function') composer.openApp(appToLaunch, { task, inputs: finalInputs });
        return;
      }
      if (ev.target.closest('[data-ws-chain-run]')) {
        const selectEl = viewport.querySelector('[data-ws-chain-target]');
        const targetName = selectEl?.value || selectedChainTarget || '';
        const targetEntry = chainApps.find(a => a.name === targetName) || null;
        const run = currentRun();
        if (!targetName || !run) return;
        const outputPaths = workspaceRunFilesOf(run, latestLiveData)
          .map(f => cleanWorkspacePath(f.path))
          .filter((p, i, arr) => p && arr.indexOf(p) === i);
        if (!outputPaths.length) return;
        const savedOpener = appModeOpener;
        if (targetEntry && targetEntry.state === 'published') {
          const srcLabel = entry.title && entry.title !== entry.name
            ? `${entry.title} (${entry.name})`
            : (entry.title || entry.name);
          const chainNote = `Chained from ${srcLabel} · episode ${run.episode}`;
          openAppWorkspace(targetEntry, savedOpener, {
            inputs: outputPaths,
            notes: chainNote,
            preferReady: true,
          });
          return;
        }
        const task = appChainBrief(entry, run.episode, targetEntry || targetName, outputPaths);
        closeAppPreview();
        const composer = window.WorldComposer;
        if (typeof composer?.openForApp === 'function') composer.openForApp(targetName, { task, inputs: outputPaths });
        else if (typeof composer?.openApp === 'function') composer.openApp(targetName, { task, inputs: outputPaths });
        return;
      }
      const tabBtn = ev.target.closest('[data-ws-tab]');
      if (tabBtn) {
        const nextTab = tabBtn.dataset.wsTab || '';
        if (nextTab === 'outputs' || nextTab === 'activity') {
          activeTab = nextTab;
          const run = currentRun();
          paintLivePanel(run, latestLiveData);
          if (activeTab === 'outputs') ensureInitialPreview(run, latestLiveData);
        }
        return;
      }
      const fileBtn = ev.target.closest('[data-ws-preview-file]');
      if (fileBtn) {
        const pathStr = fileBtn.dataset.wsPreviewFile || '';
        const src = fileBtn.dataset.wsPreviewSource || '';
        const run = currentRun();
        if (run && pathStr) fetchOutputPreview(run, pathStr, src);
        return;
      }
      const runBtn = ev.target.closest('[data-ws-run]');
      if (runBtn) {
        const ep = runBtn.dataset.wsRun || '';
        if (!ep) return;
        selectedEpisode = ep;
        activeTab = '';
        selectedFile = '';
        filePreview = null;
        latestLiveData = null;
        latestEpisodeViews = [];
        viewport.querySelectorAll('[data-ws-run]').forEach(btn => {
          const sel = btn.dataset.wsRun === ep;
          btn.classList.toggle('is-selected', sel);
          btn.setAttribute('aria-pressed', sel ? 'true' : 'false');
        });
        const run = currentRun();
        paintLivePanel(run, null);
        fetchRunLive(ep);
        return;
      }
      if (ev.target.closest('[data-ws-refresh]')) {
        if (selectedEpisode) fetchRunLive(selectedEpisode);
        return;
      }
      const tlBtn = ev.target.closest('[data-ws-open-timeline]');
      if (tlBtn) {
        const targetId = tlBtn.dataset.wsOpenTimeline || '';
        closeAppPreview({ navigate: !targetId });
        if (targetId) open(targetId);
        return;
      }
      const mockupBtn = ev.target.closest('[data-ws-mockup]');
      if (mockupBtn) {
        const name = mockupBtn.dataset.wsMockup || entry.name;
        openAppPreview(name, openerEl, { forcePreview: true, navigate: false });
      }
    };

    const onHostInput = ev => {
      if (ev.target.matches('[data-ws-output-dir]')) {
        outputDir = ev.target.value;
        if (!selectedEpisode) paintLivePanel(null, null);
      } else if (ev.target.matches('[data-ws-notes]')) {
        notes = ev.target.value;
      } else if (ev.target.matches('[data-ws-input-field]')) {
        showInputError('');
      } else if (ev.target.matches('[data-ws-repo-filter]')) {
        const val = ev.target.value;
        repoBrowser.query = val;
        if (repoFilterTimer) clearTimeout(repoFilterTimer);
        repoFilterTimer = setTimeout(() => {
          repoFilterTimer = null;
          fetchRepoFiles(repoBrowser.repo, val);
        }, 180);
      }
    };

    const onHostChange = ev => {
      if (ev.target.matches('[data-ws-chain-target]')) {
        selectedChainTarget = ev.target.value || selectedChainTarget;
      } else if (ev.target.matches('[data-ws-file-input]')) {
        const files = ev.target.files;
        if (files && files.length) uploadLocalFiles(files);
        ev.target.value = '';
      } else if (ev.target.matches('[data-ws-repo-select]')) {
        fetchRepoFiles(ev.target.value || '', repoBrowser.query);
      }
    };

    const dropzoneOf = ev => ev.target && ev.target.closest ? ev.target.closest('[data-ws-dropzone]') : null;
    const onHostDragOver = ev => {
      const dz = dropzoneOf(ev);
      if (!dz) return;
      ev.preventDefault();
      if (ev.dataTransfer) ev.dataTransfer.dropEffect = 'copy';
      dz.classList.add('is-dragover');
    };
    const onHostDragLeave = ev => {
      const dz = dropzoneOf(ev);
      if (!dz) return;
      if (ev.relatedTarget && dz.contains(ev.relatedTarget)) return;
      dz.classList.remove('is-dragover');
    };
    const onHostDrop = ev => {
      const dz = dropzoneOf(ev);
      if (!dz) return;
      ev.preventDefault();
      dz.classList.remove('is-dragover');
      const files = ev.dataTransfer?.files;
      if (files && files.length) uploadLocalFiles(files);
    };

    const onKeyDown = ev => {
      if (ev.key === 'Escape') {
        ev.preventDefault();
        closeAppPreview();
        return;
      }
      if (ev.key === 'Enter' && ev.target && ev.target.matches && ev.target.matches('[data-ws-input-field]')) {
        ev.preventDefault();
        addInputPath(ev.target.value);
      }
    };

    host.addEventListener('click', onHostClick);
    host.addEventListener('input', onHostInput);
    host.addEventListener('change', onHostChange);
    host.addEventListener('dragenter', onHostDragOver);
    host.addEventListener('dragover', onHostDragOver);
    host.addEventListener('dragleave', onHostDragLeave);
    host.addEventListener('drop', onHostDrop);
    document.addEventListener('keydown', onKeyDown);
    appWorkspaceCleanup = () => {
      stopLive();
      host.removeEventListener('click', onHostClick);
      host.removeEventListener('input', onHostInput);
      host.removeEventListener('change', onHostChange);
      host.removeEventListener('dragenter', onHostDragOver);
      host.removeEventListener('dragover', onHostDragOver);
      host.removeEventListener('dragleave', onHostDragLeave);
      host.removeEventListener('drop', onHostDrop);
      document.removeEventListener('keydown', onKeyDown);
    };

    if (selectedEpisode) fetchRunLive(selectedEpisode);
    host.querySelector('[data-ws-input-field]')?.focus({ preventScroll: true });
  }
  function openAppPreview(appName, openerEl, opts = {}) {
    const builtin = builtinAppBySlug(appName);
    if (builtin) {
      if (builtin.slug === 'assistant') {
        openAppsView({ navigate: opts.navigate !== false, dedicatedAssistant: true });
      } else {
        openBuiltinApp(builtin.slug, { navigate: opts.navigate !== false, openerEl });
      }
      return;
    }
    const A2UI = window.WorldA2UI;
    const cat = (T && T.appsKey && LANES[T.appsKey]?.catalog) || [];
    const entry = cat.find(c => c.name === appName) || APPS.find(a => a && a.name === appName);
    if (!entry) { say(`App ${appName} not found`); return; }
    if (entry.state === 'published' && !opts.forcePreview) {
      return openAppWorkspace(entry, openerEl, opts);
    }
    if (!A2UI || typeof A2UI.mountAppMode !== 'function' || typeof A2UI.buildAppPreviewView !== 'function') {
      say('App Mode preview is unavailable');
      return;
    }
    const savedPriorURL = appModePriorURL || (parseAppHash(location.hash) ? '/surface#apps' : (location.pathname + location.search + location.hash || '/surface'));
    closeAppPreview({ navigate: false });
    appModeOpener = openerEl || document.activeElement;
    appModeAppName = entry.name || '';
    appModePriorURL = savedPriorURL;
    const spec = A2UI.buildAppPreviewView(entry, { worktreeFiles: recentPreviewWorktreeFiles() });
    const host = document.createElement('div');
    host.id = 'app-mode-host';
    host.className = 'a2ui-preview-host';
    host.setAttribute('role', 'region');
    host.setAttribute('aria-label', `${entry.title || entry.name} App Mode preview`);
    const mountEl = document.createElement('div');
    mountEl.className = 'a2ui-preview-mount';
    const receiptEl = document.createElement('aside');
    receiptEl.className = 'a2ui-preview-receipt';
    receiptEl.setAttribute('aria-live', 'polite');
    receiptEl.hidden = true;
    host.appendChild(mountEl);
    host.appendChild(receiptEl);
    ($('stage') || document.body).appendChild(host);
    appModeHost = host;
    markAngle('apps');
    if (opts?.navigate !== false && entry.name) cameraURL(appHashURL(entry.name), true);
    const showReceipt = (badge, meta, payload) => {
      const json = JSON.stringify(payload, null, 2);
      receiptEl.innerHTML = `<div class="a2ui-receipt-head">` +
        `<span class="a2ui-badge a2ui-receipt-badge">${esc(badge)}</span>` +
        `<span class="a2ui-receipt-meta">${esc(meta)}</span>` +
        `<button type="button" class="a2ui-receipt-close" data-a2ui-receipt-dismiss="true">Dismiss</button>` +
        `</div><pre class="a2ui-receipt-json mono">${esc(json)}</pre>`;
      receiptEl.hidden = false;
      host.classList.add('has-receipt');
    };
    receiptEl.addEventListener('click', ev => {
      if (ev.target.closest('[data-a2ui-receipt-dismiss]')) {
        receiptEl.hidden = true;
        host.classList.remove('has-receipt');
      }
    });
    appModeCtrl = A2UI.mountAppMode(mountEl, {
      strip: spec.strip,
      view: spec.view,
      hostContext: spec.hostContext,
      onProposal: packet => {
        const label = packet.kind === 'decision'
          ? `Decision "${packet.choiceId}" -> "${packet.optionId}" (preview only — no effects executed)`
          : `Action "${packet.action}" (preview only — no effects executed)`;
        showReceipt(packet.kind === 'decision' ? 'DECISION RECEIPT' : 'PROPOSAL RECEIPT', label, packet);
      },
      onOutputOpen: ({ outputRef }) => {
        showReceipt('OUTPUT LINK', 'Same-state output path (opened via /surface/blob in a live episode)', {
          kind: 'output-open-preview',
          app: entry.name,
          outputRef,
          note: 'Preview only — no effects executed',
        });
      },
      onObjectOpen: ({ objectRef }) => {
        showReceipt('OBJECT LINK', 'Bound World object reference (preview)', {
          kind: 'object-open-preview',
          app: entry.name,
          objectRef,
        });
      },
      onNeedsYou: ({ episodeId, count }) => {
        showReceipt('NEEDS YOU', 'World strip routes to pending approvals without stopping the episode', {
          kind: 'needs-you-preview',
          episodeId,
          pendingCount: count,
        });
      },
      onQuit: () => {
        closeAppPreview();
      },
    });
    host.querySelector('[data-world-strip-quit]')?.focus({ preventScroll: true });
  }
  function laneHead(key, y) {
    const l = LANES[key];
    if (l.apps) return appsHead(key, y);
    const repoMain = isSharedKey(key);
    const repoAccent = repoMain ? T.repoAccentOf(key) : '';
    const openWorld = !repoMain && T.isOpenWorldBrane?.(l);
    const epCount = openWorld ? (l.states || []).filter(s => s && (s.kind === 'open' || s.episode)).length : 0;
    const style = repoMain ? `top:${y - 32}px;--repo-accent:${repoAccent}` : `top:${y - 32}px`;
    const dot = repoMain ? `<span class="repo-accent-dot" style="background:${repoAccent}" aria-hidden="true"></span>`
      : openWorld ? '<span class="world-lane-seal" aria-hidden="true">λ</span>'
      : glyphOf(key, 11);
    const labelText = openWorld ? `${epCount} World episode${epCount === 1 ? '' : 's'}` : nameOf(key);
    return `<button type="button" class="lhead${repoMain ? ' is-repo-main' : ''}${openWorld ? ' is-world-ep-lane' : ''}" data-lane="${esc(key)}" data-brane="${esc(key)}"${repoMain ? ` data-repo-main="${esc(T.groupOf(key)?.id || '')}"` : ''}${openWorld ? ` data-world-episodes="${epCount}"` : ''} style="${style}">
      <span class="l1">${dot}<span class="nm"${T.multi && l.goal ? ` data-tip="goal:${esc(key)}"` : ''}>${esc(labelText)}</span></span>
      ${l.goal && !T.multi ? `<span class="goal" data-tip="goal:${esc(key)}">${esc(l.goal)}</span>` : ''}
      ${progressOf(key).replace('</div>', statusOf(key) + '</div>')}</button>`;
  }
  function otherHead(y, row) {
    const quiet = T.QUIET[row] || [];
    const steps = quiet.reduce((a, k) => a + (LANES[k].stepsLanded != null ? LANES[k].stepsLanded : LANES[k].states.length), 0);
    const last = quiet.map(lastStep).filter(Boolean).sort((a, b) => b.rank - a.rank)[0];
    return `<button type="button" class="lhead" data-quiet="${esc(row)}" aria-expanded="false" style="top:${y - 24}px">
      <span class="l1"><span class="nm">${quiet.length} quieter branes</span><span class="gs">${quiet.map(k => glyphOf(k, 9)).join('')}</span></span>
      <span class="prog">${steps} steps landed${last ? ' · last ' + esc(last.rel) : ''}</span></button>`;
  }

  function renderTimeline(keepView = false) {
    let h = '';
    ROWS.forEach((key, k) => {
      const y = LY[key], tall = T.multi ? T.GAP : T.isOther(key) ? 72 : 98;
      const repoMain = isSharedKey(key);
      const repoAccent = repoMain ? T.repoAccentOf(key) : '';
      h += key === T.appsKey
        ? `<div class="band apps-band" style="top:${y - tall / 2 - 4}px;height:${tall}px;width:${PR}px"></div>`
        : repoMain
          ? `<div class="band repo-main-band" style="top:${y - tall / 2 - 4}px;height:${tall}px;width:${PR}px;--repo-accent:${repoAccent}"></div>`
          : `<div class="band" style="top:${y - tall / 2 - 4}px;height:${tall}px;width:${PR}px;background:${k % 2 === 0 ? 'var(--laneBand)' : 'transparent'}"></div>`;
      h += `<div class="lrule${repoMain ? ' repo-main-rule' : ''}" style="top:${y}px;left:${PL}px;width:${PW}px${repoMain ? `;--repo-accent:${repoAccent}` : ''}"></div>`;
      h += T.isOther(key) ? otherHead(y, key) : laneHead(key, y);
    });
    h += `<div class="pedge" style="left:${PL - 1}px;top:96px;height:${TICK_T + 36 - 96}px"></div><div class="pedge" style="left:${PR}px;top:96px;height:${TICK_T + 36 - 96}px"></div>`;
    h += `<div class="plot" id="plot" style="left:${PL}px;top:0;width:${PW}px;height:${TICK_T + 40}px"><div class="world" id="world"></div></div>`;
    h += `<div class="tlbar" style="width:${PR - 16}px">
      <button type="button" class="phone-view" id="phone-activity">Activity</button><span class="range" id="range"></span><span id="tl-live-triage" class="tl-live-triage"></span><span style="flex:1"></span>
      <button type="button" class="cb decisions-chip" id="decisions-btn" data-decisions-btn="1" aria-pressed="${decisionsFilterActive}" hidden>Decisions</button>
      <span class="legend-wrap">
        <button type="button" class="cb legend-toggle" id="legend-btn" aria-expanded="false" aria-controls="legend-pop" title="Show timeline legend">? Legend</button>
        <div class="legend-pop" id="legend-pop" role="region" aria-label="Legend" hidden>
          <span><span class="tl-legend-live"></span>Live World episode</span>
          <span><span class="node-world-seal inl">λ</span>World-audited node</span>
          <span>${gl('square', 'var(--sub)', 10)}World episode / step</span>
          <span>${mergeGlyph(11, true)}GitHub merge</span>
          <span><span class="nb inl">1</span>your decisions</span>
          <span><span style="width:14px;height:14px;border-radius:7px;box-shadow:0 0 0 4px var(--halo)"></span>connected to the step you point at</span>
          <span><span style="width:18px;border-top:2px dotted var(--read)"></span>read</span>
          <span><span class="bub inl">4</span>several records · click to open up</span>
          ${T.ranLinks ? `<span data-tip="k:An episode does not record its app yet; the run is matched from its task naming the app."><span style="width:18px;border-top:2px dashed var(--ran)"></span>ran as <i>· matched by app name</i></span>`
            : '<span class="off"><span style="width:18px;border-top:2px dashed var(--ran)"></span>ran on <i>· not recorded yet</i></span>'}
        </div>
      </span>
      <span class="ctl">
        <button type="button" class="cb" id="pg-back" aria-label="Back in time" data-tip="k:← back a page · drag or scroll to pan">‹</button>
        <button type="button" class="cb" id="pg-fwd" aria-label="Forward in time" data-tip="k:→ forward a page">›</button>
        <button type="button" class="cb now-b" id="now-b" aria-label="Back to now" data-tip="k:End · back to the newest state">Now</button>
      </span>
      <span id="timeline-zoom"></span>
      <button type="button" class="cb rail-toggle" id="rail-toggle" aria-expanded="${!railCollapsed}" aria-label="${railCollapsed ? 'Expand right inspector' : 'Collapse right inspector'}" title="${railCollapsed ? 'Expand right inspector' : 'Collapse right inspector'}">${railCollapsed ? '«' : '»'}</button>
    </div>`;
    h += '<div id="timeline-now"></div>';
    h += `<div class="mini-lab" style="top:${MINI_T + 2}px">Overview<span>drag the window · click to jump</span></div>`;
    h += '<div id="timeline-mini"></div>';
    ROWS.filter(T.isOther).forEach(row => {
      h += `<div class="quiet-list" data-quiet-list="${esc(row)}" style="left:16px;bottom:${936 - (LY[row] - 28)}px" hidden>${(T.QUIET[row] || []).map(k => {
        const s = lastStep(k);
        return `<div data-brane="${esc(k)}">${glyphOf(k, 11)}<span class="qn"><b>${esc(nameOf(k))}</b><span class="qg">${esc(LANES[k].goal || (LANES[k].row ? 'row ' + LANES[k].row : ''))}</span></span><span class="w">${esc(s ? s.rel : '')}</span></div>`;
      }).join('')}</div>`;
    });
    if (T.appsKey) {
      const cat = LANES[T.appsKey].catalog || [], ay = LY[T.appsKey];
      cat.forEach(c => { h += appCardHTML(c, ay); });
      if (cat.length > 2) h += `<div class="app-pop" data-app-pop="*" style="left:16px;top:${ay + 30}px" hidden>${cat.map(c => `<div class="ap-run" data-app-open="${esc(c.name)}" role="button" tabindex="0">${appGlyph(14)}<span class="qn"><b>${esc(c.title)}</b><span class="qg">${esc(c.name)} · v${esc(String(c.version))}</span></span><span class="w">${c.runs.length} run${c.runs.length === 1 ? '' : 's'}</span></div>`).join('')}</div>`;
    }
    const tlEl = $('tl');
    if (railCollapsed) tlEl.dataset.railCollapsed = '1';
    else delete tlEl.dataset.railCollapsed;
    const rebuilt = setHTML(tlEl, h);
    repaintNow();
    // The plot clips; it must never scroll itself (focus() or scrollIntoView on a node would).
    if (rebuilt) $('plot').addEventListener('scroll', e => { e.target.scrollTop = 0; e.target.scrollLeft = 0; });
    mini.style.cssText = `left:${PL}px;top:${MINI_T}px;width:${PW}px;height:${MINI_H}px`;
    placeRibbon();
    drawMini();
    relayout();
    // A rebuilt #world has no transform: place it in the same frame, or the timeline flashes at its left end.
    if (keepView) applyView(true); else goNow(false);
  }

  // Keep the operator's disclosure choice across live repaints and timeline rebuilds.
  let todayExpanded = false;
  document.addEventListener('toggle', event => {
    if (event.target.id === 'now-today' && event.target.isConnected) todayExpanded = event.target.open;
  }, true);

  function nowCard() {
    const ne = D.nowEdge || {}, now = NOW_D, sess = ne.sessions || [], td = ne.today;
    const today = todayHTML(td, todayExpanded);
    const run = sess[0], runLane = run && Object.keys(LANES).find(k => LANES[k].row && new RegExp('^w' + LANES[k].row + '[a-z]?$').test(run.episode));
    const running = ne.open ? openRunningHTML(ne.open) : ne.sessionsUnavailable ? `<div class="nsec" data-running><div class="nh">Live sessions</div><div class="nl sub">${esc(ne.sessionsUnavailable)}</div></div>`
      : `<div class="nsec" data-running><div class="nh">Live sessions · ${sess.length}</div>
        ${run ? `<div class="nl"><b>${esc(run.episode)}</b>${runLane ? ` · ${esc(nameOf(runLane))}` : ''}</div><div class="nl sub">started ${esc(run.started)}</div>` : '<div class="nl sub">No live sessions</div>'}</div>`;
    const activity = running + needsYouHTML(REQS, REQS ? REQS.now : 0, notifyPermission(), !toolbar.hidden, true);
    return `<div class="now" data-now style="left:${PR + NOW_GAP}px;top:56px">
      <button type="button" class="phone-view" id="activity-back">← Timeline</button>
      <div class="now-overview"><div class="now-clock"><div class="nh">Now</div><div style="font-size:15px;font-weight:700">${T.nowKnown ? DOW[now.getUTCDay()] + ' ' + dayOf(now) + ' · ' + hm(now) : 'Time unavailable'}</div></div>
      ${nowHealthHTML(D.repos, ne.health, ne.checked)}
      <div class="nl sub" data-live>${esc(liveStatus(live))}</div>
      ${poll.note ? `<div class="nl sub" data-poll style="color:var(--you)">${esc(poll.note)}</div>` : ''}
      </div>
      ${sourcesHTML(D.repos, ne.service)}
      ${today}
      ${activity}
      ${decidedHTML(REQS, decidedAll)}
    </div>`;
  }

  // The empty and refused states: the reason, quietly, where the timeline would be.
  let voidKind = 'error';
  function renderVoid(kind, reason, repos) {
    T = null;
    voidKind = kind;
    painted.delete($('tl'));
    $('tl').innerHTML = `<div data-void style="position:absolute;left:${PL}px;top:360px;width:${PW}px;display:flex;flex-direction:column;align-items:center;gap:6px;text-align:center">
      <div style="font-size:15px;font-weight:700;color:var(--sub)">${kind === 'empty' ? 'Nothing to show yet' : 'The world could not be read'}</div>
      <div style="font-size:13px;color:var(--sub);max-width:640px">${esc(reason)}</div>
      ${(repos || []).map(r => `<div style="font-size:12.5px;color:${r.warn ? 'var(--you)' : 'var(--sub)'};max-width:640px" data-repo="${esc(r.id)}">${esc(r.line)}</div>`).join('')}</div>`;
    // A poll that still finds nothing must not close Setup, Schedules, or Apps under the reader.
    setView(setupViewActive() ? 'setup' : schedulesViewActive() ? 'schedules' : appsViewActive() ? 'apps' : kind);
    return false;
  }

  // ---------- The moving part: nodes, labels, axis ----------
  function relayout() {
    computeXS(view.u); layout();
    const W = Math.ceil(XS[NS] + 260);
    let h = `<svg class="edges" id="edges" width="${W}" height="936" style="position:absolute;left:0;top:0;pointer-events:none"></svg>`;
    // Axis breaks (long quiet gaps).
    for (let i = 1; i <= NS; i++) if (isBreak(i)) {
      const days = Math.round((TT[i] - TT[i - 1]) / 864e5), mx = (XS[i - 1] + XS[i]) / 2;
      const sy = LY[T.GROUPS[0].shared];
      h += `<div class="brk" style="left:${mx - 40}px;top:${sy - 30}px">${days} quiet days</div><div class="brk-z" style="left:${mx - 4}px;top:${sy - 9}px"></div>`;
    }
    Object.entries(DISP).forEach(([id, d]) => {
      const { x, y } = d;
      if (isCluster(id)) {
        const ns = d.ids.map(k => N[k]), shared = isSharedKey(d.row);
        const word = shared ? 'shared records' : 'work records';
        const col = shared || T.isDip(d.row) || T.isOther(d.row) ? 'var(--edge)' : LANES[d.row].colour;
        const badge = ns.reduce((a, n) => a + (n.badge || 0), 0);
        h += `<button type="button" class="node bub-n" data-id="${id}" data-tip="node:${id}" style="left:${x}px;top:${y}px" aria-label="${ns.length} ${word}, ${esc(exactOf(ns[0].at))} to ${esc(exactOf(ns[ns.length - 1].at))}"><span class="halo"><span class="bub" style="border-color:${col}">${ns.length}</span></span>${d.ids.map(k => `<span data-state="${esc(k)}" hidden></span>`).join('')}</button>`;
        if (badge) h += `<div class="nb" style="left:${x + 8}px;top:${y - 21}px">${badge}</div>`;
        return;
      }
      const n = N[id], shared = n.kind === 'shared', unfiled = !shared && isSharedKey(n.lane), opened = n.kind === 'open';
      const l = LANES[n.lane];
      if (n.app) {
        // An app is not a step: a tile (published) or a run pill, never a dot on the line. Like every
        // other lane, only points with room (LABELED) carry words; crowded ones shrink to the bare mark,
        // so a busy Apps lane stays one readable row.
        const run = Boolean(n.appRun), recordA = T.recordKind(n), roomy = LABELED.has(id);
        const text = run ? `${n.appTitle || n.app} · ${n.ranAs || ''}` : `${n.appTitle || n.app} · v${n.version ?? ''}`;
        const icon = run ? '<svg class="g" viewBox="0 0 10 10" width="9" height="9" aria-hidden="true" focusable="false"><path d="M2 1 L9 5 L2 9 Z" fill="currentColor"/></svg>' : appGlyph(13, '#fff');
        h += `<button type="button" class="node app-node${run ? ' run' : ' pub'}${roomy ? '' : ' bare'}" data-id="${id}" data-state="${esc(id)}" data-record-kind="${recordA}" data-tip="node:${id}" style="left:${x}px;top:${y}px" aria-label="${esc(`${T.recordLabel(n)}, ${cleanTitle(n.title) || n.app}${n.rel ? ', ' + n.rel : ''}`)}"><span class="halo"><span class="app-pill">${icon}${roomy ? `<span class="ap-tx">${esc(text)}</span>` : ''}</span></span></button>`;
        if (run && n.rel) h += `<div class="nlab" data-r="${id}" style="left:${x - 56}px;top:${y + 16}px"><div class="rel"></div></div>`;
        return;
      }
      const size = shared ? 9 : unfiled ? 9 : l.glyph === 'square' ? 15 : 18;
      // An open episode: a dashed ring in its lane's colour, filled while its session is live. Never a commit glyph.
      const record = T.recordKind(n);
      const inner = record === 'github-merge' ? mergeGlyph(13, true)
        : shared ? gl('circle', SHARED_INK, size, 'background:var(--shellBg);')
        : opened ? glyphOfNode(n, 14)
        : unfiled ? gl(null, null, 9) : gl(l.glyph, l.colour, size);
      const title = cleanTitle(n.title) || n.episode || n.label;
      const pr = n.pr && title !== '#' + n.pr && 'PR #' + n.pr;
      const aState = agentStateOf(n);
      const bReason = n.blockedReason || n.open?.blockedReason || '';
      const what = [T.recordLabel(n), aState ? AGENT_STATES[aState] : '', T.activityLabel(n), opened && n.open?.label, lastRunDetail(n.open?.lastRun), title, pr].filter(Boolean).join(', ');
      const isLiveNode = Boolean(opened && (n.open?.sessionLive || n.sessionLive));
      const worldMerge = Boolean(shared && T.isWorldMerge(n));
      const elev = T.activityElevationOf(n, { live: isLiveNode, attention: aState === 'blocked' });
      const stateAttr = aState ? ` data-agent-state="${aState}"` : '';
      const blockedAttr = aState === 'blocked' && bReason ? ` data-blocked-reason="${esc(bReason)}"` : '';
      const isWorldAudited = Boolean(opened || n.episode || worldMerge);
      const hasDecision = Boolean(n.badge || n.run?.decisions?.length);
      const worldSeal = isWorldAudited ? '<span class="node-world-seal" aria-hidden="true">λ</span>' : '';
      h += `<button type="button" class="node${shared ? ' sh' : ''}${isLiveNode ? ' is-live-ep' : ''}${aState === 'blocked' ? ' is-blocked-ep' : ''}${isWorldAudited ? ' is-world-audited' : ''}" data-id="${id}" data-state="${esc(id)}" data-record-kind="${record}" data-elevation="${elev.level}"${opened ? ` data-open="${esc(n.open?.state || '')}"` : ''}${stateAttr}${blockedAttr}${isLiveNode ? ' data-session-live="1"' : ''}${worldMerge ? ' data-world-merge="1"' : ''}${isWorldAudited ? ' data-world-audited="1"' : ''}${hasDecision ? ' data-has-decision="1"' : ''} data-tip="node:${id}" style="left:${x}px;top:${y}px" aria-label="${esc(nameOf(n.lane) + ', ' + what + (n.rel ? ', ' + n.rel : '') + (n.badge ? ', ' + n.badge + ' of your decisions' : ''))}"><span class="halo">${inner}</span>${worldSeal}</button>`;
      if (n.badge > 0) h += `<div class="nb" style="left:${x + 6}px;top:${y - 19}px">${n.badge}</div>`;
      if (LABELED.has(id) || aState === 'blocked') {
        const pill = opened ? agentStatePillHTML(aState, bReason) : '';
        h += `<div class="nlab${aState === 'blocked' ? ' is-blocked-lab' : ''}" data-l="${id}"${stateAttr} style="left:${x - 56}px;bottom:${936 - (y - 18)}px"><span class="tx">${pill}${esc(opened ? n.episode + ' · ' + (lastRunLabel(n.open.lastRun) || n.open.label) : shortTitle(n.title || '') || n.episode || n.label)}</span></div>`;
      }
      h += `<div class="nlab" data-r="${id}" style="left:${x - 56}px;top:${y + (shared ? 9 : 14)}px"><div class="rel"></div></div>`;
    });
    h += `<div class="nowline" style="left:${XS[T.presentIndex]}px;top:92px;height:${TICK_T + 30 - 92}px"></div>`;
    h += ticksHTML();
    $('world').style.width = W + 'px';
    setHTML($('world'), h);
    $('zl').textContent = levelName();
    $('z-in').disabled = view.u <= 0.001; $('z-out').disabled = view.u >= MAXU - 0.001;
    applyFocus();
  }

  function ticksHTML() {
    const lv = level(), out = [];
    const place = (x, text, cls, sep, placed) => { if (placed.some(p => Math.abs(p - x) < sep)) return false; placed.push(x); out.push(`<div class="${cls}" style="left:${x - 40}px;top:${cls === 'tick-d' ? TICK_T + 16 : TICK_T}px">${text}</div>`); return true; };
    const pt = [], pd = [];
    if (lv === 'steps') {
      let lastDay = '';
      const times = T.dated ? TT.map((t, i) => ({t, i})).slice(T.undated ? 1 : 0) : [];
      if (T.undated) place(XS[0], 'Undated', 'tick-d', 76, pd);
      times.forEach(({t, i}) => {
        const d = dayOf(t), x = XS[i];
        if (d !== lastDay) { place(x, d, 'tick-d', 76, pd); lastDay = d; place(x, hm(t), 'tick-t', 44, pt); }
      });
      times.forEach(({t, i}) => place(XS[i], hm(t), 'tick-t', 44, pt));
    } else {
      if (T.undated) place(XS[0], 'Undated', 'tick-d', 84, pd);
      const cands = [];
      for (const [t, f] of tickTimes(lv === 'weeks' ? 864e5 : lv === 'days' ? 12 * 3.6e6 : 3.6e6)) {
        const d = new Date(t), hh = d.getUTCHours(), mid = hh === 0, mon = mid && d.getUTCDay() === 1;
        const pri = lv === 'weeks' ? (mon ? 0 : mid ? 1 : 9) : mid ? 0 : hh % 12 === 0 ? 1 : hh % 6 === 0 ? 2 : hh % 3 === 0 ? 3 : 4;
        if (pri < 9) cands.push({ t, x: posF(f), pri, d, mid, mon });
      }
      cands.sort((a, b) => a.pri - b.pri || a.t - b.t).forEach(c => {
        const ds = `${DOW[c.d.getUTCDay()]} ${c.d.getUTCDate()} ${MON[c.d.getUTCMonth()]}`;
        if (lv === 'weeks') {
          if (c.mon) { place(c.x, 'w/c ' + c.d.getUTCDate() + ' ' + MON[c.d.getUTCMonth()], 'tick-d', 90, pd); }
          place(c.x, `${DOW[c.d.getUTCDay()][0]} ${c.d.getUTCDate()}`, 'tick-t', 30, pt);
        } else if (c.mid) { place(c.x, ds, 'tick-d', 84, pd); if (lv === 'hours') place(c.x, '00:00', 'tick-t', 46, pt); else pt.push(c.x); }
        else if (lv === 'hours' || c.pri <= 1) place(c.x, pad(c.d.getUTCHours()) + ':00', 'tick-t', lv === 'days' ? 60 : 46, pt);
      });
      // Tick marks on the axis rule.
      cands.filter(c => c.mid).forEach(c => out.push(`<div class="tmark" style="left:${c.x}px;top:${TICK_T - 8}px"></div>`));
    }
    return out.join('');
  }

  function applyFocus() {
    const f = st.focus, fr = REP[f] || f, linked = linksOf(f);
    const linkedR = new Set([...linked.keys()].map(k => REP[k]).filter(Boolean));
    const lit = (pr, cr) => (pr === fr && linkedR.has(cr)) || (cr === fr && linkedR.has(pr));
    let e = '';
    const W = XS[NS] + 260;
    T.GROUPS.forEach(g => {
      if (LANES[g.shared]) e += `<path d="M 0 ${LY[g.shared]} L ${XS[0]} ${LY[g.shared]}" fill="none" stroke="${T.multi ? g.accent : 'var(--edge)'}" stroke-width="${T.multi ? '1.8' : '1.4'}" stroke-dasharray="3 5" opacity="${T.multi ? '0.65' : '1'}"></path>`;
    });
    const seen = new Set();
    Object.keys(POS).forEach(c => {
      const n = N[c], rc = REP[c], [x2, y2] = [DISP[rc].x, DISP[rc].y];
      const ps = parents[c] || [];
      if ((n.kind === 'step' || n.kind === 'open') && !ps.length && !n.app && !T.isDip(T.rowOf(c))) {  // its base is further back than this data: it arrives from the left
        e += `<path d="M ${x2 - 70} ${y2} L ${x2} ${y2}" fill="none" stroke="${isSharedKey(n.lane) ? 'var(--edge)' : LANES[n.lane].colour}" stroke-width="1.4" stroke-dasharray="3 5" opacity="0.6"></path>`;
      }
      ps.forEach(p => {
        const rp = REP[p]; if (!rp || rp === rc) return;
        const key = rp + '>' + rc; if (seen.has(key)) return; seen.add(key);
        const [x1, y1] = [DISP[rp].x, DISP[rp].y], L = lit(rp, rc);
        const stepish = k => k === 'step' || k === 'open';
        const ownKey = stepish(n.kind) ? n.lane : stepish(N[p].kind) ? N[p].lane : 'shared';
        const ran = Boolean(N[p].appRun && !n.app);   // an app run → the episode that ran it
        const col = L ? 'var(--lit)' : ran ? 'var(--ran)' : isSharedKey(ownKey) ? (T.multi ? T.repoAccentOf(n.lane) : 'var(--edge)') : LANES[ownKey].colour;
        const w = L ? 2.6 : isSharedKey(ownKey) && T.multi ? 2.0 : 1.6, op = L || ran || isSharedKey(ownKey) ? 1 : 0.6;
        let d;
        const brk = (n.kind === 'shared' && N[p].kind === 'shared' && breaksBetween(T.timeIndex.get(p), T.timeIndex.get(c))) || n.kind === 'open' || ran;
        if (x1 === x2 || y1 === y2) d = `M ${x1} ${y1} L ${x2} ${y2}`;
        else if (n.kind === 'shared') d = `M ${x1} ${y1} C ${x2} ${y1}, ${x2} ${y2}, ${x2} ${y2}`;
        else { const k = Math.sign(x2 - x1) * Math.min(30, Math.abs(x2 - x1) / 2); d = `M ${x1} ${y1} C ${x1 + k} ${y1}, ${x1} ${y2}, ${x1 + k} ${y2} L ${x2} ${y2}`; }
        e += `<path d="${d}" fill="none" stroke="${col}" stroke-width="${w}" opacity="${op}"${brk ? ' stroke-dasharray="3 5"' : ''}></path>`;
      });
    });
    // Read arcs: dotted purple, lifted above both ends (the artifact's Q curve).
    linked.forEach((via, o) => {
      if (via !== 'read' || !REP[o] || !REP[f]) return;
      const a = DISP[REP[o]], b = DISP[REP[f]];
      if (a === b) return;
      e += `<path d="M ${a.x} ${a.y} Q ${(a.x + b.x) / 2} ${Math.min(a.y, b.y) - 70}, ${b.x} ${b.y}" fill="none" stroke="var(--read)" stroke-width="2" stroke-dasharray="2 4"></path>`;
    });
    $('edges').setAttribute('width', W);
    setHTML($('edges'), e);
    document.querySelectorAll('#tl .node').forEach(b => {
      const id = b.dataset.id, isF = id === fr, isL = linkedR.has(id);
      b.querySelector('.halo').style.boxShadow = isF ? '0 0 0 3px var(--shellBg), 0 0 0 5px var(--lit)' : isL ? '0 0 0 4px var(--halo)' : 'none';
      const ring = b.querySelector('.ring'); if (ring) ring.style.borderColor = isF || isL ? 'var(--lit)' : 'var(--edge)';
    });
    document.querySelectorAll('#tl .nlab[data-l]').forEach(el => {
      const id = el.dataset.l, isF = id === fr, isL = linkedR.has(id);
      el.style.color = isF || isL ? 'var(--text)' : 'var(--sub)';
      el.style.fontWeight = isF ? '700' : '500';
    });
    document.querySelectorAll('#tl .nlab[data-r]').forEach(el => {
      const id = el.dataset.r; el.querySelector('.rel').textContent = id === fr ? (N[id].kind === 'shared' ? `${dayOf(N[id].at)} · ${hm(N[id].at)}` : N[id].rel) : '';
    });
  }

  // ---------- Panning, zooming, the overview strip ----------
  const minL = () => XS[0] - 150, maxL = () => XS[NS] + 4 - PW;
  const clampL = L => { const lo = minL(), hi = maxL(); return hi < lo ? hi : Math.max(lo, Math.min(hi, L)); };
  const nowL = () => XS[T.presentIndex] + 4 - PW;
  const atNow = () => T != null && Math.abs(view.L - clampL(nowL())) < 1;
  let anim = 0;
  const ease = t => 1 - Math.pow(1 - t, 3);
  function applyView(keepPosition = false) {
    if (!keepPosition) view.L = clampL(view.L);
    $('world').style.transform = `translateX(${-view.L}px)`;
    const fL = fAt(view.L), fR = fAt(view.L + PW), mw = $('mwin');
    if (mw && headRibbon.hidden) updateMiniWindow(fL, fR);
    const tL = timeOfF(fL), tR = timeOfF(fR), nowIn = T.nowKnown && (atNow() || tR === TNOW);
    $('range').innerHTML = `<b>${fmtRange(tL)}</b> → <b>${nowIn ? 'now' : fmtRange(tR)}</b>${atNow() ? '' : `<span class="behind">${behindText(tR)}</span>`}`;
    $('now-b').classList.toggle('live', !atNow());
    $('pg-fwd').disabled = view.L >= clampL(maxL()) - 1; $('pg-back').disabled = view.L <= minL() + 1;
  }
  const timeOfF = f => { const i = Math.floor(Math.max(0, Math.min(NS, f))), j = Math.min(NS, i + 1); return !T.dated || (T.undated && i === 0) ? null : TT[i] + (TT[j] - TT[i]) * (f - i); };
  const fmtRange = t => { if (t == null) return 'Undated'; const d = new Date(t); return `${DOW[d.getUTCDay()]} ${d.getUTCDate()} ${MON[d.getUTCMonth()]} ${pad(d.getUTCHours())}:${pad(d.getUTCMinutes())}`; };
  const behindText = tR => { if (tR == null || !T.nowKnown) return ''; const h = (TNOW - tR) / 3.6e6; return h < 1 ? '' : h < 36 ? `${Math.round(h)} h before now` : `${Math.round(h / 24)} days before now`; };
  function panTo(L, animate = true) {
    cancelAnimationFrame(anim);
    L = clampL(L);
    if (!animate || reduced()) { view.L = L; applyView(); return; }
    const L0 = view.L, t0 = performance.now(), dur = 420;
    const step = now => { const k = Math.min(1, (now - t0) / dur); view.L = L0 + (L - L0) * ease(k); applyView(); if (k < 1) anim = requestAnimationFrame(step); };
    anim = requestAnimationFrame(step);
  }
  const goNow = (animate = true) => panTo(nowL(), animate);
  function setZoom(u, ax) {   // ax: the design-x on screen that stays put
    const f = fAt(view.L + (ax - PL));
    view.u = Math.max(0, Math.min(MAXU, u));
    relayout();
    view.L = clampL(posF(f) - (ax - PL));
    applyView();
    if (!headRibbon.hidden) camera.update();
  }
  let zanim = 0;
  function zoomTo(u, ax, animate = true) {
    cancelAnimationFrame(zanim); cancelAnimationFrame(anim);
    u = Math.max(0, Math.min(MAXU, u));
    if (!animate || reduced()) return setZoom(u, ax);
    const u0 = view.u, t0 = performance.now(), dur = 260;
    const step = now => { const k = Math.min(1, (now - t0) / dur); setZoom(u0 + (u - u0) * ease(k), ax); if (k < 1) zanim = requestAnimationFrame(step); };
    zanim = requestAnimationFrame(step);
  }
  const screenX = id => { const d = DISP[REP[id] || id]; return d ? PL + d.x - view.L : null; };
  const keyAnchor = () => { const x = screenX(st.focus); return x != null && x >= PL && x <= PR ? x : PL + PW / 2; };
  const zoomStep = dir => {
    const target = dir < 0 ? Math.ceil(view.u - 0.01) - 1 : Math.floor(view.u + 0.01) + 1;
    zoomTo(target, keyAnchor(), headRibbon.hidden);
  };
  function ensureVisible(id, animate = true) {
    const x = screenX(id); if (x == null) return;
    if (x < PL + 60) panTo(view.L - (PL + 60 - x) - PW * 0.25, animate);
    else if (x > PR - 40) panTo(view.L + (x - (PR - 40)) + PW * 0.25, animate);
  }

  // Overview: a fixed real-time layout of the whole history (the Days level), normalised to the strip.
  const mini = document.createElement('div'), zoom = document.createElement('span'), headRibbon = document.createElement('div');
  mini.id = 'mini';
  mini.className = 'mini';
  zoom.className = 'ctl zoom';
  zoom.setAttribute('role', 'group');
  zoom.setAttribute('aria-label', 'Zoom');
  zoom.innerHTML = `
    <button type="button" class="cb" id="z-out" aria-label="Zoom out" data-tip="k:− · ⌘-scroll or pinch to zoom">−</button>
    <span class="zl" id="zl">Steps</span>
    <button type="button" class="cb" id="z-in" aria-label="Zoom in" data-tip="k:+ · ⌘-scroll or pinch to zoom">+</button>`;
  headRibbon.id = 'head-ribbon';
  headRibbon.hidden = true;
  $('keys').before(headRibbon);

  let miniWidth = 0, headIndex, miniStops = [];
  function measureStops() {
    const at = new Map();
    for (const n of Object.values(N)) {
      const i = T.timeIndex.get(n.id);
      if (n.draft || (T.undated && i === 0) || i >= T.presentIndex || at.has(i)) continue;
      at.set(i, n.id);
    }
    at.set(T.presentIndex, '');
    miniStops = [...at].map(([index, id]) => ({index, id})).sort((a, b) => a.index - b.index);
  }
  function placeRibbon() {
    const inHeads = !headRibbon.hidden;
    const miniSlot = inHeads ? headRibbon : $('timeline-mini');
    const zoomSlot = inHeads ? headRibbon : $('timeline-zoom');
    if (miniSlot && mini.parentElement !== miniSlot) miniSlot.append(mini);
    if (zoomSlot && zoom.parentElement !== zoomSlot) zoomSlot.append(zoom);
  }
  function showHeadRibbon(show) {
    if (show === !headRibbon.hidden) return;
    headRibbon.hidden = !show;
    placeRibbon();
    if (show) {
      mini.tabIndex = 0;
      mini.setAttribute('role', 'slider');
      mini.setAttribute('aria-label', 'Recorded time');
    } else {
      for (const attr of ['tabindex', 'role', 'aria-label', 'aria-valuemin', 'aria-valuemax', 'aria-valuenow', 'aria-valuetext']) mini.removeAttribute(attr);
    }
    if (!T) return;
    for (const [id, key] of [['z-out', '−'], ['z-in', '+']]) {
      $(id).dataset.tip = show ? '' : `k:${key} · ⌘-scroll or pinch to zoom`;
    }
    drawMini();
  }
  function drawMini() {
    miniWidth = headRibbon.hidden ? PW : mini.clientWidth;
    measureMini(miniWidth);
    renderMini();
    if (headRibbon.hidden) updateMiniWindow(fAt(view.L), fAt(view.L + PW));
    else updateMiniMarker();
  }
  function updateMiniWindow(fL, fR) {
    const a = MX(fL), b = MX(fR), mw = $('mwin');
    mw.style.left = a + 'px';
    mw.style.width = Math.max(8, b - a) + 'px';
  }
  function updateHeadRibbon(index, active) {
    headIndex = index;
    if (!T || !mini.isConnected) return;
    const changed = active === headRibbon.hidden;
    showHeadRibbon(active);
    if (active && !changed) {
      if (miniWidth !== mini.clientWidth) drawMini();
      else updateMiniMarker();
    }
  }
  function updateMiniMarker() {
    const x = MXS[headIndex];
    if (x == null) return;
    const text = headIndex === T.presentIndex ? 'Present' : fmtRange(timeOfF(headIndex));
    mini.style.setProperty('--mini-cursor', x + 'px');
    $('mhead-date').textContent = text;
    mini.setAttribute('aria-valuemin', String(miniStops[0].index));
    mini.setAttribute('aria-valuemax', String(T.presentIndex));
    mini.setAttribute('aria-valuenow', String(Math.max(headIndex, miniStops[0].index)));
    mini.setAttribute('aria-valuetext', headIndex === T.presentIndex || timeOfF(headIndex) == null ? text : text + ' UTC');
  }
  let miniDragId = null, miniDragIndex = null;
  function scrubHeadTime(event) {
    const x = event.clientX - mini.getBoundingClientRect().left - mini.clientLeft;
    const stop = miniStops.reduce((best, next) =>
      Math.abs(MXS[next.index] - x) <= Math.abs(MXS[best.index] - x) ? next : best);
    if (stop.index === miniDragIndex) return;
    miniDragIndex = stop.index;
    camera.seek(stop.id);
  }
  mini.addEventListener('pointerdown', event => {
    if (headRibbon.hidden || event.button !== 0 || !event.isPrimary) return;
    event.stopPropagation();
    event.preventDefault();
    mini.focus({preventScroll:true});
    miniDragId = event.pointerId;
    miniDragIndex = null;
    mini.setPointerCapture(event.pointerId);
    scrubHeadTime(event);
  });
  mini.addEventListener('pointermove', event => {
    if (event.pointerId === miniDragId && !headRibbon.hidden) scrubHeadTime(event);
  });
  mini.addEventListener('pointerup', event => {
    if (event.pointerId === miniDragId && !headRibbon.hidden) scrubHeadTime(event);
  });
  mini.addEventListener('lostpointercapture', event => {
    if (event.pointerId === miniDragId) miniDragId = null;
  });
  mini.addEventListener('keydown', event => {
    if (headRibbon.hidden || event.ctrlKey || event.altKey || event.metaKey) return;
    const key = event.key;
    let stop;
    if (key === 'Home') stop = miniStops[0];
    else if (key === 'End') stop = miniStops.at(-1);
    else if (key === 'ArrowRight' || key === 'ArrowUp') stop = miniStops.find(s => s.index > headIndex);
    else if (key === 'ArrowLeft' || key === 'ArrowDown') stop = miniStops.findLast(s => s.index < headIndex);
    else return;
    event.preventDefault();
    event.stopPropagation();
    if (stop) camera.seek(stop.id);
  });
  const MX = f => { f = Math.max(0, Math.min(NS, f)); const i = Math.floor(f), j = Math.min(NS, i + 1); return MXS[i] + (MXS[j] - MXS[i]) * (f - i); };
  const fOfMX = mx => { if (mx <= MXS[0]) return 0; if (mx >= MXS[NS]) return NS; let i = 0; while (i < NS && MXS[i + 1] < mx) i++; return i + (MXS[i + 1] === MXS[i] ? 0 : (mx - MXS[i]) / (MXS[i + 1] - MXS[i])); };
  function renderMini() {
    const rowH = T.multi ? 3 : 4, top = 5;
    let h = '', lastDateX = -Infinity;
    for (const [t, f] of tickTimes(864e5)) {
      const x = MX(f), d = new Date(t);
      h += `<div class="mday" style="left:${x}px"></div>`;
      if (x - lastDateX >= 64 && x + 48 <= miniWidth) {
        h += `<div class="mdl" style="left:${x + 3}px">${d.getUTCDate()} ${MON[d.getUTCMonth()]}</div>`;
        lastDateX = x;
      }
    }
    for (let i = 1; i <= NS; i++) if (isBreak(i)) h += `<div class="mbrk" style="left:${(MXS[i - 1] + MXS[i]) / 2 - 6}px">≈</div>`;
    ROWS.forEach((r, k) => { h += `<div class="mrow" style="top:${top + k * (rowH + 1)}px"></div>`; });
    for (const n of Object.values(N)) {
      const x = MXS[T.timeIndex.get(n.id)], k = ROWS.indexOf(T.homeRow(T.rowOf(n.id)));
      const width = n.kind === 'shared' ? 1 : 3, colour = isSharedKey(n.lane) ? 'var(--edge)' : LANES[n.lane].colour;
      h += `<div class="mk" style="left:${x - (width - 1) / 2}px;top:${top + k * (rowH + 1)}px;height:${rowH}px;width:${width}px;background:${colour}"></div>`;
    }
    h += `<div class="mnow" style="left:${MXS[T.presentIndex]}px"></div><div class="mwin" id="mwin"></div>
      <div class="mhead" aria-hidden="true"><span id="mhead-date"></span></div>`;
    setHTML(mini, h);
  }

  // ---------- Brane view ----------
  function placeBars(animate) {
    const host = $('bstage'), front = $('front');
    if (!host || !front || !S) return;
    const bars = stackBars(S.earlier, -1).concat(stackBars(S.later, 1));
    const maxEarlier = bars.reduce((m, b) => b.dir < 0 ? Math.max(m, b.dd) : m, 0);
    const maxLater = bars.reduce((m, b) => b.dir > 0 ? Math.max(m, b.dd) : m, 0);
    const step = 36;
    const topPad = narrow.matches ? 0 : (maxEarlier ? 14 + maxEarlier * step : 18);
    const botPad = narrow.matches ? 0 : (maxLater ? 14 + maxLater * step : 18);
    if (!narrow.matches) {
      front.style.top = topPad + 'px';
      front.style.bottom = botPad + 'px';
    } else {
      front.style.top = '';
      front.style.bottom = '';
    }
    const hostW = Math.max(320, Math.min(1440, (host.clientWidth || 1080) - 40));
    const have = new Map([...host.querySelectorAll('.strip')].map(el => [el.dataset.key, el]));
    const keep = new Set();
    bars.forEach(b => {
      keep.add(b.key);
      const group = ((b.dir < 0 ? S.earlier : S.later) || []).slice(0, 3);
      const nc = Math.max(1, group.length);
      const colIdx = Math.max(0, group.indexOf(b.col));
      const cw = (hostW - (nc - 1) * 10) / nc;
      const shrink = (b.dd - 1) * 22;
      const width = Math.max(150, cw - shrink);
      const ml = -hostW / 2 + colIdx * (cw + 10) + shrink / 2;
      const targetTop = b.dir < 0
        ? (topPad - b.dd * step + 2) + 'px'
        : `calc(100% - ${botPad - (b.dd - 1) * step - 4}px)`;
      const startTop = b.dir < 0
        ? (topPad - b.dd * step - 26) + 'px'
        : `calc(100% - ${botPad - (b.dd - 1) * step - 32}px)`;
      let el = have.get(b.key);
      const fresh = !el;
      if (fresh) {
        el = document.createElement('button');
        el.type = 'button';
        el.className = 'strip ' + (b.dir < 0 ? 'is-past' : 'is-future');
        el.dataset.key = b.key;
        el.dataset.id = b.card.id;
        el.dataset.lane = b.col.brane;
        el.style.top = startTop;
        el.style.opacity = '0';
        el.style.width = width + 'px';
        el.style.marginLeft = ml + 'px';
        host.appendChild(el);
      } else {
        el.className = 'strip ' + (b.dir < 0 ? 'is-past' : 'is-future');
      }
      el.innerHTML = barHTML(b);
      el.setAttribute('aria-label', (b.dir < 0 ? 'Back to ' : 'Ahead to ') + tagOf(b.card) + (b.card.title ? ': ' + cleanTitle(b.card.title) : ''));
      el.dataset.tip = N[b.card.id] ? 'node:' + b.card.id : '';
      el.style.zIndex = b.z;
      const apply = () => { el.style.top = targetTop; el.style.width = width + 'px'; el.style.marginLeft = ml + 'px'; el.style.opacity = b.op; };
      if (fresh && animate) requestAnimationFrame(() => requestAnimationFrame(apply)); else apply();
    });
    have.forEach((el, k) => { if (!keep.has(k)) { if (animate) { el.style.opacity = '0'; setTimeout(() => el.remove(), 260); } else el.remove(); } });
  }

  let selectedFile = null, filePreview = null, restoringFileFocus = false;

  function dismissFilePreview() {
    if (!filePreview) return;
    const { button, timer, leave, request, bubble } = filePreview;
    filePreview = null;
    clearTimeout(timer);
    clearTimeout(leave);
    request.abort();
    button.removeAttribute('aria-describedby');
    bubble?.remove();
  }

  function leaveFilePreview(target) {
    const preview = filePreview;
    if (!preview || preview.button === document.activeElement || preview.button.contains(target) ||
        preview.bubble?.contains(target)) return;
    clearTimeout(preview.leave);
    preview.leave = setTimeout(() => { if (filePreview === preview) dismissFilePreview(); }, 120);
  }

  function placeFilePreview() {
    if (!filePreview?.bubble) return;
    const { button, bubble } = filePreview;
    const rect = button.getBoundingClientRect();
    const visible = button.closest('.stack-body')?.getBoundingClientRect();
    if (!visible || rect.bottom <= Math.max(0, visible.top) ||
        rect.top >= Math.min(window.innerHeight, visible.bottom)) {
      dismissFilePreview();
      return;
    }
    const width = bubble.offsetWidth, height = bubble.offsetHeight;
    const x = rect.left - width >= 16 ? rect.left - width - 8 :
      Math.max(8, Math.min(rect.left, window.innerWidth - width - 8));
    const y = rect.left - width >= 16 ? rect.top : rect.bottom + 8;
    bubble.style.left = x + 'px';
    bubble.style.top = Math.max(8, Math.min(y, window.innerHeight - height - 8)) + 'px';
  }

  function fileSelection(button) {
    const { filePath: path, fileSource: source = 'committed', fileOrigin: origin = '' } = button.dataset;
    const tab = button.closest('[data-node-panel]')?.dataset.nodePanel || '';
    if (source === 'committed' && F.landedFiles?.some(file => file.path === path)) return {path, source, tab, origin};
    if ((tab === 'files' || tab === 'overview' || tab === 'audit' || tab === 'conversation') && (source === 'episode-read' || source === 'episode-write')) return {path, source, tab, origin};
    return null;
  }

  function applyFileFilters(root) {
    const query = (root.querySelector('[data-file-filter]')?.value || '').trim().toLowerCase();
    const kind = root.querySelector('[data-file-kind]')?.value || '';
    let visible = 0;
    for (const group of root.querySelectorAll('[data-file-group]')) {
      let matches = 0;
      for (const row of group.querySelectorAll('[data-file-row]')) {
        row.hidden = (kind && kind !== group.dataset.fileGroup) || !row.dataset.fileRow.toLowerCase().includes(query);
        if (!row.hidden) matches++;
      }
      for (const dir of group.querySelectorAll('[data-file-dir]')) {
        const dirMatches = Array.from(dir.querySelectorAll('[data-file-row]')).some(row => !row.hidden);
        dir.hidden = !dirMatches;
        if (query && dirMatches) dir.open = true;
      }
      group.hidden = !matches;
      visible += matches;
    }
    const empty = root.querySelector('[data-file-empty]');
    if (empty) empty.hidden = visible !== 0;
    if (filePreview?.button.closest('[hidden]')) dismissFilePreview();
  }

  function startFilePreview(button) {
    if (!button || restoringFileFocus || selectedFile || st.d !== 1 || !$('front')?.contains(button)) return;
    if (filePreview?.button === button) {
      clearTimeout(filePreview.leave);
      return;
    }
    dismissFilePreview();
    const selection = fileSelection(button);
    if (!selection) return;
    const {path, source} = selection;
    const request = new AbortController();
    const preview = { button, request };
    filePreview = preview;
    preview.timer = setTimeout(async () => {
      if (filePreview !== preview || !button.isConnected) return;
      const bubble = document.createElement('aside');
      bubble.id = 'file-hover-preview';
      bubble.className = 'file-hover-preview';
      bubble.setAttribute('role', 'tooltip');
      bubble.addEventListener('pointerenter', () => clearTimeout(preview.leave));
      bubble.addEventListener('pointerleave', event => leaveFilePreview(event.relatedTarget));
      bubble.textContent = 'Loading file preview…';
      preview.bubble = bubble;
      document.body.append(bubble);
      button.setAttribute('aria-describedby', bubble.id);
      placeFilePreview();
      if (filePreview !== preview) return;
      try {
        const result = await getJSON(filePath(F.brane, F.id, path, source), request.signal);
        if (filePreview !== preview) return;
        if (!result.ok || result.body?.path !== path) {
          bubble.textContent = 'File preview unavailable.';
        } else {
          preview.evidence = result.body;
          bubble.innerHTML = filePreviewHTML(result.body, { brane: F.brane, node: F.id, source });
        }
      } catch (_) {
        if (filePreview === preview) bubble.textContent = 'File preview unavailable.';
      }
      if (filePreview === preview) placeFilePreview();
    }, 220);
  }

  function fileButton(front, selection) {
    const buttons = Array.from(front.querySelectorAll('[data-file-path]')).filter(button =>
      button.dataset.filePath === selection.path && (button.dataset.fileSource || 'committed') === selection.source &&
      (button.closest('[data-node-panel]')?.dataset.nodePanel || '') === selection.tab);
    return buttons.find(button => (button.dataset.fileOrigin || '') === selection.origin) || buttons[0];
  }

  function focusFileSource(element) {
    restoringFileFocus = true;
    element.focus({preventScroll:true});
    restoringFileFocus = false;
  }

  function closeFile(restoreFocus = true) {
    if (!selectedFile) return;
    const closing = selectedFile;
    const { panel, sectionTop, layerTop, request } = closing;
    selectedFile = null;
    request.abort();
    panel.remove();
    if ($('phone-back')) $('phone-back').textContent = fromHeads ? '← Heads' : '← Timeline';
    const front = $('front'), summary = front.querySelector('.stack-body');
    if (summary) {
      summary.hidden = false;
      if (restoreFocus) {
        const button = fileButton(front, closing);
        focusFileSource(button || summary);
        summary.scrollTop = sectionTop;
        if (narrow.matches) $('L1').scrollTop = layerTop;
      }
    }
  }

  async function openFile(button) {
    if (st.d !== 1 || !F || !$('front').contains(button) || selectedFile) return;
    const selection = fileSelection(button);
    if (!selection) return;
    const {path, source, tab} = selection;
    const previewed = filePreview?.button === button && filePreview.evidence;
    dismissFilePreview();

    const front = $('front'), summary = front.querySelector('.stack-body');
    const panel = document.createElement('section');
    panel.className = 'fbody file-evidence';
    panel.setAttribute('aria-labelledby', 'file-evidence-path');
    panel.tabIndex = 0;
    panel.innerHTML = '<div class="file-evidence-head"><button type="button" data-file-summary>Back to summary</button><h2 id="file-evidence-path"></h2></div>' +
      '<div role="status" class="muted">Loading file…</div><div class="file-evidence-body"></div>';
    panel.querySelector('#file-evidence-path').textContent = path;
    if (tab === 'files') panel.querySelector('[data-file-summary]').textContent = 'Back to files';
    const request = new AbortController();
    const selected = { ...selection, node: F.id, brane: F.brane, panel, request, sectionTop: summary.scrollTop, layerTop: $('L1').scrollTop };
    selectedFile = selected;
    summary.hidden = true;
    front.append(panel);
    $('phone-back').textContent = tab === 'files' ? '← Files' : '← Summary';
    if (narrow.matches) $('L1').scrollTop = 0;
    panel.querySelector('[data-file-summary]').focus({preventScroll:true});

    const loading = panel.querySelector('[role="status"]'), body = panel.querySelector('.file-evidence-body');
    try {
      const result = previewed ? {ok: true, body: previewed} :
        await getJSON(filePath(selected.brane, selected.node, path, source), request.signal);
      if (selectedFile !== selected) return;
      if (!result.ok || result.body?.path !== path) {
        loading.textContent = 'File preview unavailable.';
        return;
      }
      loading.textContent = '';
      const ctx = { brane: selected.brane, node: selected.node, source };
      body.innerHTML = fileEvidenceHTML(result.body, 'auto', ctx);
      body.addEventListener('click', event => {
        const mode = event.target.closest('[data-file-mode]')?.dataset.fileMode;
        if (!mode || !['preview', 'rendered', 'formatted', 'diff', 'file'].includes(mode)) return;
        body.innerHTML = fileEvidenceHTML(result.body, mode, ctx);
        body.querySelector(`[data-file-mode="${mode}"]`)?.focus({preventScroll:true});
      });
    } catch (_) {
      if (selectedFile === selected) loading.textContent = 'File preview unavailable.';
    }
  }

  let selectedNodeTab = 'overview';
  let episodeFiles = null;

  function tabLocation() {
    const parts = location.hash.slice(1).split('/');
    return {heads: parts[0] === 'heads', tab: (parts[0] === 'heads' ? parts[1] : parts[0]) || 'overview'};
  }

  function nodeURL() {
    const fragment = [fromHeads ? 'heads' : '', selectedNodeTab === 'overview' ? '' : selectedNodeTab].filter(Boolean).join('/');
    return appPath(F.brane, F.id) + (fragment ? '#' + fragment : '');
  }

  function finishReturnFragment(F) {
    const place = new URLSearchParams({brane:F.brane, at:F.id});
    const view = [fromHeads ? 'heads' : '', selectedNodeTab === 'overview' ? '' : selectedNodeTab].filter(Boolean).join('/');
    if (view) place.set('view', view);
    return '#' + place;
  }

  let finishCheck = null;
  function resetFinishLinks() {
    finishCheck?.request?.abort();
    finishCheck = null;
  }

  function hydrateEpisodeCost(front, node) {
    if (!front || !node?.cost || typeof WorldHeadNodePreview === 'undefined') return;
    const strip = front.querySelector('[data-trust-strip]');
    if (strip && !strip.querySelector('[data-cost-pill]')) {
      const pill = WorldHeadNodePreview.createCostPill(document, node.cost);
      if (pill) strip.append(pill);
    }
    const mount = front.querySelector('[data-episode-cost-mount]');
    if (mount) {
      const breakdown = WorldHeadNodePreview.createCostBreakdown(document, node.cost);
      if (breakdown) {
        mount.replaceChildren(breakdown);
        mount.hidden = false;
      } else {
        mount.replaceChildren();
        mount.hidden = true;
      }
    }
    const auditMount = front.querySelector('[data-episode-cost-breakdown-mount]');
    if (auditMount) {
      const breakdown = WorldHeadNodePreview.createCostBreakdown(document, node.cost);
      if (breakdown) {
        auditMount.replaceChildren(breakdown);
        auditMount.hidden = false;
      } else {
        auditMount.replaceChildren();
        auditMount.hidden = true;
      }
    }
  }

  function paintFinishLinks(rows) {
    const section = $('front')?.querySelector('[data-node-confirmations]');
    if (!section || st.d !== 1) return;
    const links = section.querySelector('[data-finish-links]');
    const heading = section.querySelector('h3');
    const href = finishReturnFragment(F);
    const copyFn = text => navigator.clipboard?.writeText?.(text)?.then(() => say('Copied CLI command'));
    const key = JSON.stringify([F?.id, F?.pr || 0, F?.open?.state || '', F?.run?.preset || '', rows.map(c => c.id)]);
    if (links.dataset.markup !== key) {
      const nodes = [];
      if (typeof WorldHeadNodePreview !== 'undefined') {
        if (rows.length) {
          for (const c of rows) {
            const el = WorldHeadNodePreview.createFinishAction(document, F, {
              confirmations: [c],
              returnFragment: href,
              copy: copyFn,
            });
            if (el) nodes.push(el);
          }
        } else {
          const el = WorldHeadNodePreview.createFinishAction(document, F, {
            confirmations: [],
            returnFragment: href,
            copy: copyFn,
          });
          if (el) nodes.push(el);
        }
      }
      links.replaceChildren(...nodes);
      links.dataset.markup = key;
    }
    if (heading) heading.hidden = !rows.length;
    section.hidden = !links.childNodes.length;
    const history = section.closest('[data-finish-history-only]');
    if (history) history.hidden = section.hidden;
    const frontEl = $('front');
    if (frontEl && F) {
      const lifecycle = episodeLifecyclePill(F, rows);
      const pillEl = frontEl.querySelector('[data-lifecycle-state]');
      if (pillEl) {
        pillEl.className = `lifecycle-pill ${lifecycle.cls}`;
        pillEl.dataset.lifecycleState = lifecycle.state;
        pillEl.textContent = lifecycle.label;
      }
      const primarySlot = frontEl.querySelector('[data-ep-primary-slot]');
      if (primarySlot) {
        const aState = agentStateOf(F);
        const isWorking = aState === 'working';
        const finishHint = isWorking && !F.pr ? 'Agent is still working — wait until it finishes before opening a PR' : '';
        setHTML(primarySlot, episodePrimaryActionHTML(F, rows, { isWorking, finishHint }));
      }
    }
  }

  async function showFinishRequests(retry = false) {
    const episode = st.d === 1 && finishEpisode(F);
    const queue = Array.isArray(REQS?.confirmations) ? REQS.confirmations : [];
    const rows = episode ? queue.filter(row => row.episode === episode && !row.refused && CONFIRM_ID.test(row.id)).slice(0, 3) : [];
    if (!rows.length) {
      resetFinishLinks();
      paintFinishLinks([]);
      return;
    }

    const node = F, key = JSON.stringify([node.brane, node.id, rows.map(row => row.id)]);
    if (finishCheck?.key === key && (finishCheck.request || finishCheck.rows.length || !retry)) {
      paintFinishLinks(finishCheck.rows);
      return;
    }
    resetFinishLinks();
    paintFinishLinks([]);
    const request = new AbortController();
    const check = {key, request, rows: []};
    finishCheck = check;
    const timer = setTimeout(() => request.abort(), 5000);
    const results = await Promise.all(rows.map(async row => {
      try {
        const res = await getJSON('/surface/confirmations/' + row.id, request.signal);
        return res.ok && res.body?.id === row.id && res.body.state === 'pending' &&
          finishMatchesNode(res.body.episodeHref, node, T?.aliasOf) ? row : null;
      } catch (_) { return null; }
    }));
    clearTimeout(timer);
    if (finishCheck !== check) return;
    check.request = null;
    check.rows = results.filter(Boolean);
    paintFinishLinks(check.rows);
  }

  let episodeConv = null, convNewestFirst = true, convLiveTimer = null;
  let episodeLive = null, liveActorFilter = '', liveAutoFollow = true, liveFeedTimer = null;

  function resetEpisodeLive() {
    episodeLive?.request?.abort();
    episodeLive = null;
    if (liveFeedTimer) { clearInterval(liveFeedTimer); liveFeedTimer = null; }
  }

  function syncLiveFeedTimer() {
    const wantsLive = Boolean(st.d === 1 && F && (F.kind === 'open' || F.open?.sessionLive || F.sessionLive) &&
      selectedNodeTab === 'live' && liveAutoFollow);
    if (!wantsLive) {
      if (liveFeedTimer) { clearInterval(liveFeedTimer); liveFeedTimer = null; }
      return;
    }
    if (!liveFeedTimer) {
      liveFeedTimer = setInterval(() => {
        if (!liveVisible() || st.d !== 1 || !F || !$('front') || selectedNodeTab !== 'live') return;
        loadEpisodeLive($('front'), true);
      }, 4000);
    }
  }

  function applyLiveActorFilter(panel) {
    if (!panel) return;
    let visible = 0;
    for (const row of panel.querySelectorAll('[data-live-entry-actor]')) {
      row.hidden = Boolean(liveActorFilter) && row.dataset.liveEntryActor !== liveActorFilter;
      if (!row.hidden) visible++;
    }
    const empty = panel.querySelector('[data-live-filter-empty]');
    if (empty) empty.hidden = visible !== 0;
  }

  function repaintLiveDOM(front, scrollToEnd = false) {
    if (!front || !episodeLive?.data) return;
    const data = episodeLive.data;
    const tabBtn = front.querySelector('[data-node-tab="live"]');
    if (tabBtn) {
      const count = data.entries?.length || 0;
      const isLive = Boolean(data.live || F?.open?.sessionLive || F?.sessionLive);
      const dot = isLive ? '<span class="tab-live-dot" aria-hidden="true"></span>' : '';
      tabBtn.innerHTML = `${dot}Live${count > 0 ? ` · ${count}` : ''}`;
    }
    const filesPanel = front.querySelector('[data-node-panel="files"]');
    if (filesPanel && F) {
      const prevHasCp = Boolean(filesPanel.querySelector('[data-files-checkpoints]'));
      const nextHasCp = checkpointEventsOf(F, episodeFiles?.data, data).length > 0;
      if (prevHasCp || nextHasCp) {
        const focused = document.activeElement;
        const pathControl = focused?.matches?.('[data-file-filter]'), kindControl = focused?.matches?.('[data-file-kind]');
        const focusedFile = filesPanel.contains(focused) && focused?.matches?.('[data-file-path]') ? fileSelection(focused) : null;
        const filters = fileFilters(filesPanel);
        if (filePreview && filesPanel.contains(filePreview.button)) dismissFilePreview();
        filesPanel.innerHTML = filesTabHTML(F, episodeFiles?.data, data);
        restoreFilters(filesPanel, filters);
        if (focusedFile) focusFileSource(fileButton(front, focusedFile) || filesPanel);
        else if (pathControl || kindControl) filesPanel.querySelector(pathControl ? '[data-file-filter]' : '[data-file-kind]')?.focus({preventScroll:true});
      }
    }
    const panel = front.querySelector('[data-node-panel="live"]');
    if (!panel) return;
    const opts = { actor: liveActorFilter, autoFollow: liveAutoFollow };
    const barEl = panel.querySelector('[data-live-bar]');
    const feedWrap = panel.querySelector('[data-live-feed-wrap]');
    if (barEl && feedWrap) {
      const openKeys = new Set([...feedWrap.querySelectorAll('details[open]')].map(d => d.dataset.detail).filter(Boolean));
      barEl.innerHTML = liveHeaderHTML(F, data, opts);
      feedWrap.innerHTML = liveFeedEntriesHTML(data, opts);
      for (const d of feedWrap.querySelectorAll('details')) {
        if (openKeys.has(d.dataset.detail)) d.open = true;
      }
      applyLiveActorFilter(panel);
    } else {
      panel.innerHTML = liveTabHTML(F, data, opts);
    }
    if (scrollToEnd && liveAutoFollow) {
      const feed = panel.querySelector('[data-live-feed]');
      if (feed) feed.scrollTop = feed.scrollHeight;
    }
  }

  async function loadEpisodeLive(front, force = false, scrollToEnd = false) {
    const episode = F?.episode || F?.trajectoryEpisode || F?.run?.episode;
    if (!episode || (selectedNodeTab !== 'live' && selectedNodeTab !== 'files')) return;
    if (!episodeLive) episodeLive = { id: F.id, brane: F.brane, episode, checked: 0 };
    const state = episodeLive;
    const cooldown = force ? 800 : 3000;
    if (state.request || (!force && Date.now() - state.checked < cooldown)) return;
    const request = new AbortController();
    state.request = request;
    let data;
    try {
      const path = episodeLivePath(episode, state.brane, state.id);
      const response = await getJSON(path, request.signal);
      if (response.ok && response.body?.schema === 'world/surface-episode-live/v1') data = response.body;
      else if (response.body?.reason) data = { unavailable: true, reason: response.body.reason };
    } catch (_) { /* Live feed stays optional on static or offline hosts. */ }
    if (episodeLive !== state || request.signal.aborted) return;
    state.request = null;
    state.checked = Date.now();
    data ||= { unavailable: true, reason: 'Live episode feed unavailable.' };
    const changed = JSON.stringify(state.data) !== JSON.stringify(data);
    state.data = data;
    if (!F || F.id !== state.id || F.brane !== state.brane) return;
    if (changed || scrollToEnd) repaintLiveDOM(front, scrollToEnd);
  }

  async function submitEpisodeLiveNote(form) {
    const ep = form?.dataset.episode || F?.episode || '';
    const input = form?.querySelector('[data-live-input]');
    const btn = form?.querySelector('[data-live-send]');
    const fb = form?.querySelector('[data-live-feedback]');
    if (!ep || !input || !btn) return;
    const message = input.value.trim();
    if (!message) {
      if (fb) { fb.textContent = 'Type a message before sending.'; fb.dataset.state = 'err'; }
      input.focus();
      return;
    }
    btn.disabled = true;
    if (fb) { fb.textContent = 'Recording human note…'; fb.dataset.state = 'busy'; }
    try {
      const response = await fetch('/surface/episode-live.json', {
        method: 'POST',
        credentials: 'omit',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ episode: ep, message }),
      });
      let body = null;
      try { body = await response.json(); } catch (_) {}
      if (!response.ok) {
        const reason = body?.reason || `Refused (HTTP ${response.status})`;
        if (fb) { fb.textContent = reason; fb.dataset.state = 'err'; }
        return;
      }
      input.value = '';
      if (fb) { fb.textContent = 'Recorded in episode history.'; fb.dataset.state = 'ok'; }
      if (episodeLive) episodeLive.checked = 0;
      await loadEpisodeLive($('front'), true, true);
    } catch (_) {
      if (fb) { fb.textContent = 'Could not reach the World daemon to record this note.'; fb.dataset.state = 'err'; }
    } finally {
      btn.disabled = false;
    }
  }

  function resetEpisodeConversation() {
    episodeConv?.request?.abort();
    episodeConv = null;
    if (convLiveTimer) { clearInterval(convLiveTimer); convLiveTimer = null; }
  }

  function syncConvLiveTimer() {
    const wantsLive = Boolean(st.d === 1 && F && (F.kind === 'open' || F.open?.sessionLive || F.sessionLive) &&
      (selectedNodeTab === 'conversation' || selectedNodeTab === 'overview'));
    if (!wantsLive) {
      if (convLiveTimer) { clearInterval(convLiveTimer); convLiveTimer = null; }
      return;
    }
    if (!convLiveTimer) {
      convLiveTimer = setInterval(() => {
        if (!liveVisible() || st.d !== 1 || !F || !$('front')) return;
        loadEpisodeConversation($('front'), true);
      }, 4500);
    }
  }

  function applyConvFilters(root) {
    if (!root) return;
    const query = (root.querySelector('[data-conv-search]')?.value || '').trim().toLowerCase();
    const roleBtn = root.querySelector('[data-conv-role][aria-pressed="true"]');
    const role = roleBtn ? roleBtn.dataset.convRole : '';
    let visible = 0;
    for (const row of root.querySelectorAll('.conv-turn')) {
      const roleMatch = !role || row.dataset.role === role;
      const textMatch = !query || (row.dataset.convHay || '').includes(query);
      row.hidden = !(roleMatch && textMatch);
      if (!row.hidden) visible++;
    }
    const empty = root.querySelector('[data-conv-empty]');
    if (empty) empty.hidden = visible !== 0;
  }

  function repaintConversationDOM(front) {
    if (!front || !episodeConv?.data) return;
    const data = episodeConv.data;
    const tabBtn = front.querySelector('[data-node-tab="conversation"]');
    if (tabBtn) {
      const count = data.total || data.messages?.length || 0;
      tabBtn.textContent = count > 0 ? `Conversation · ${count}` : 'Conversation';
    }
    const ov = front.querySelector('[data-overview-conversation]');
    if (ov) ov.innerHTML = overviewConversationHTML(F, data);
    const panel = front.querySelector('[data-node-panel="conversation"]');
    if (panel) {
      const summary = front.querySelector('.stack-body');
      const prevTop = summary ? summary.scrollTop : 0;
      const prevSearch = panel.querySelector('[data-conv-search]')?.value || '';
      const prevRole = panel.querySelector('[data-conv-role][aria-pressed="true"]')?.dataset.convRole || '';
      const hadSearchFocus = document.activeElement?.matches?.('[data-conv-search]');
      panel.innerHTML = conversationTabHTML(F, data, convNewestFirst);
      const searchEl = panel.querySelector('[data-conv-search]');
      if (searchEl && prevSearch) searchEl.value = prevSearch;
      if (prevRole) {
        for (const b of panel.querySelectorAll('[data-conv-role]')) {
          b.setAttribute('aria-pressed', String(b.dataset.convRole === prevRole));
        }
      }
      applyConvFilters(panel);
      if (hadSearchFocus) panel.querySelector('[data-conv-search]')?.focus({preventScroll:true});
      if (summary) summary.scrollTop = prevTop;
    }
  }

  async function loadEpisodeConversation(front, force = false) {
    const episode = F?.trajectoryEpisode || F?.run?.episode || F?.episode;
    const wantsOverview = selectedNodeTab === 'overview' && F?.kind === 'open';
    if (!episode || (selectedNodeTab !== 'conversation' && !wantsOverview)) return;
    if (!episodeConv) episodeConv = {id:F.id, brane:F.brane, episode, checked:0};
    const state = episodeConv;
    const cooldown = force ? 900 : 3500;
    if (state.request || Date.now() - state.checked < cooldown) return;
    const request = new AbortController();
    state.request = request;
    let data;
    try {
      const query = new URLSearchParams({brane: state.brane, at: state.id});
      const response = await getJSON('/surface/conversation.json?' + query, request.signal);
      if (response.ok && response.body?.schema === 'world/surface-conversation/v1') data = response.body;
    } catch (_) { /* Conversation stays optional on static or offline hosts. */ }
    if (episodeConv !== state || request.signal.aborted) return;
    state.request = null;
    state.checked = Date.now();
    data ||= {status:'unavailable', reason:'Conversation stream unavailable.'};
    if (JSON.stringify(state.data) === JSON.stringify(data)) return;
    state.data = data;
    if (!F || F.id !== state.id || F.brane !== state.brane) return;
    repaintConversationDOM(front);
  }

  function resetEpisodeFiles() {
    episodeFiles?.request?.abort();
    episodeFiles = null;
  }

  function fileFilters(panel) {
    return {path: panel?.querySelector('[data-file-filter]')?.value || '', kind: panel?.querySelector('[data-file-kind]')?.value || ''};
  }

  function restoreFilters(panel, saved) {
    const root = panel?.querySelector('.node-files-tab');
    if (!root) return;
    const path = root.querySelector('[data-file-filter]'), kind = root.querySelector('[data-file-kind]');
    if (path) path.value = saved.path;
    if (kind) kind.value = saved.kind;
    applyFileFilters(root);
  }

  async function loadEpisodeFiles(front, force = false) {
    const episode = F.trajectoryEpisode || F.run?.episode;
    const wantsOverview = selectedNodeTab === 'overview' && F.kind === 'open';
    if (!episode || (selectedNodeTab !== 'files' && !wantsOverview)) return;
    if (!episodeFiles) episodeFiles = {id:F.id, brane:F.brane, episode, checked:0};
    const state = episodeFiles;
    const cooldown = force ? 1200 : 10000;
    if (state.request || Date.now() - state.checked < cooldown) return;
    const request = new AbortController();
    state.request = request;
    let data;
    try {
      const query = new URLSearchParams({brane: state.brane, at: state.id});
      const response = await getJSON('/surface/episode-files.json?' + query, request.signal);
      if (response.ok && response.body?.schema === 'world/surface-episode-files/v1' && response.body.episode === episode) data = response.body;
    } catch (_) { /* The manifest can still supply committed paths. */ }
    if (episodeFiles !== state || request.signal.aborted) return;
    state.request = null;
    state.checked = Date.now();
    data ||= {status:'unavailable'};
    if (JSON.stringify(state.data) === JSON.stringify(data)) return;
    state.data = data;
    if (F.id !== state.id || F.brane !== state.brane) return;
    const overviewFiles = front.querySelector('[data-overview-files]');
    if (overviewFiles) {
      const summaryHTML = openOutputsSummaryHTML(F, data);
      overviewFiles.innerHTML = summaryHTML || (!F.commits?.length && !F.pr ? '<div class="muted">No worktree changes recorded yet.</div>' : '');
    }
    const filesBtn = front.querySelector('[data-node-tab="files"]');
    if (filesBtn) {
      const writeCount = (data.writes?.length || 0) || (F.landedFileCount || F.landedFiles?.length || 0);
      filesBtn.textContent = writeCount > 0 ? `Files · ${writeCount}` : 'Files';
    }
    const panel = front.querySelector('[data-node-panel=files]');
    if (!panel) return;
    const focused = document.activeElement;
    const pathControl = focused.matches?.('[data-file-filter]'), kindControl = focused.matches?.('[data-file-kind]');
    const focusedFile = panel.contains(focused) && focused.matches?.('[data-file-path]') ? fileSelection(focused) : null;
    const filters = fileFilters(panel);
    if (filePreview && panel.contains(filePreview.button)) dismissFilePreview();
    panel.innerHTML = filesTabHTML(F, data, episodeLive?.data);
    restoreFilters(panel, filters);
    if (focusedFile) focusFileSource(fileButton(front, focusedFile) || panel);
    else if (pathControl || kindControl) panel.querySelector(pathControl ? '[data-file-filter]' : '[data-file-kind]')?.focus({preventScroll:true});
  }

  const trajectoryVisible = tab => tab === 'audit';

  const overviewViews = createOverviewViews(getJSON, globalThis.WorldA2UI);

  function selectNodeTab(tab) {
    if (tab === 'run' || tab === 'trajectory') tab = $('front')?.querySelector('[data-node-tab="audit"]') ? 'audit' : 'checks';
    const front = $('front'), chosen = front?.querySelector(`[data-node-tab="${tab}"]`);
    if (!chosen || st.d !== 1) return;
    yieldToView();
    const wasFile = Boolean(selectedFile);
    if (wasFile) closeFile(false);
    dismissFilePreview();
    for (const button of front.querySelectorAll('[data-node-tab]')) {
      const selected = button === chosen;
      button.setAttribute('aria-selected', String(selected));
      button.tabIndex = selected ? 0 : -1;
    }
    for (const panel of front.querySelectorAll('[data-node-panel]')) panel.hidden = panel.dataset.nodePanel !== tab;
    selectedNodeTab = tab;
    overviewViews.show(front, F, tab);
    if (finishCheck?.rows) paintFinishLinks(finishCheck.rows);
    const summary = front.querySelector('.stack-body');
    summary.scrollTop = 0;
    if (narrow.matches) $('L1').scrollTop = 0;
    if (wasFile && narrow.matches) $('phone-back').textContent = fromHeads ? '← Heads' : '← Timeline';
    cameraURL(nodeURL(), false);
    globalThis.WorldNodeTrajectory?.mount(front, F, getJSON, trajectoryVisible(tab));
    loadEpisodeFiles(front);
    loadEpisodeConversation(front);
    loadEpisodeLive(front);
    syncConvLiveTimer();
    syncLiveFeedTimer();
  }

  // frontPartEls names the parts of a front card; the tab buttons and each node panel are one part each.
  function frontPartEls(root) {
    const parts = new Map([['bar', '.fbar'], ['trust', '[data-trust-strip]'], ['tabs', '.node-tabs'], ['head', '.stack-inner > .head']]
      .map(([key, selector]) => [key, root.querySelector(selector)]));
    for (const panel of root.querySelectorAll('[data-node-panel]')) parts.set(panel.dataset.nodePanel, panel);
    return parts;
  }
  function frontTemplate(...loaded) {
    const template = document.createElement('template');
    template.innerHTML = frontHTML(S, T, ...loaded);
    return frontPartEls(template.content);
  }
  // frontShape is the front state's own markup by part, without the feeds its tabs load for themselves.
  function frontShape() {
    const shape = new Map();
    for (const [key, el] of frontTemplate('overview')) shape.set(key, el ? el.outerHTML : '');
    shape.set('cost', JSON.stringify(F.cost || null));
    return shape;
  }
  let shownFront = null;
  // These parts hold no typed input, so a live refresh can replace them alone.
  const LIVE_PARTS = new Set(['bar', 'trust', 'head', 'overview', 'audit', 'checks', 'cost']);

  // updateNode turns was into now, replacing only the nodes that differ. The trajectory loads itself.
  function updateNode(was, now) {
    // The grid owns mounted A2UI controllers. Preserve it when only the
    // surrounding overview changes, and replace the whole host for a new brief.
    if (was.nodeType === 1 && was.matches('[data-overview-views]')) {
      if (was.dataset.overviewViews !== now.dataset?.overviewViews ||
          was.querySelector('[data-views-empty]').textContent !== now.querySelector('[data-views-empty]').textContent) was.replaceWith(now);
      return;
    }
    if (was.isEqualNode(now) || (was.nodeType === 1 && was.matches('[data-trajectory-body]'))) return;
    if (was.nodeType !== 1 || was.nodeName !== now.nodeName || !now.childNodes.length ||
        was.childNodes.length !== now.childNodes.length) { was.replaceWith(now); return; }
    painted.delete(was);
    for (const name of was.getAttributeNames()) if (!now.hasAttribute(name)) was.removeAttribute(name);
    for (const name of now.getAttributeNames()) was.setAttribute(name, now.getAttribute(name));
    const next = [...now.childNodes];
    [...was.childNodes].forEach((child, i) => updateNode(child, next[i]));
  }

  // patchFront brings the front card up to date in place: nothing is touched when its state did not change.
  // It returns false when the card must be rebuilt: another state, a changed set of tabs, or focus in a stale part.
  function patchFront(shape) {
    const front = $('front');
    if (!front || !shownFront || front.dataset.front !== F.id || shownFront.brane !== F.brane) return false;
    const before = shownFront.shape;
    if (shape.size !== before.size || [...shape.keys()].some(key => !before.has(key))) return false;
    const changed = [...shape.keys()].filter(key => shape.get(key) !== before.get(key));
    if (!changed.length) return true;
    if (changed.some(key => !LIVE_PARTS.has(key))) return false;
    const stale = changed.filter(key => key !== 'cost'), old = frontPartEls(front);
    if (stale.some(key => !old.get(key) || !shape.get(key) || old.get(key).contains(document.activeElement))) return false;
    const body = front.querySelector('.stack-body'), top = body.scrollTop;
    const trajectory = front.querySelector('[data-trajectory-body]');
    front.querySelector('[data-cost-pill]')?.remove();
    if (stale.length) {
      if (stale.includes('bar')) front.querySelector('.state-branch')?.remove();
      const next = frontTemplate(selectedNodeTab, episodeFiles?.data, episodeConv?.data, convNewestFirst, episodeLive?.data);
      for (const key of stale) {
        const was = old.get(key), now = next.get(key);
        const open = new Set([...was.querySelectorAll('details[open]')].map(detailKey));
        for (const detail of now.querySelectorAll('details')) if (open.has(detailKey(detail))) detail.open = true;
        updateNode(was, now);
      }
      if (stale.includes('bar')) addForkButton(front);
      if (front.querySelector('[data-trajectory-body]') !== trajectory) {
        globalThis.WorldNodeTrajectory?.mount(front, F, getJSON, trajectoryVisible(selectedNodeTab));
      }
    }
    hydrateEpisodeCost(front, F);
    body.scrollTop = top;
    if (filePreview && !front.contains(filePreview.button)) dismissFilePreview();
    if (selectedFile && selectedFile.tab !== 'files' && !fileButton(front, selectedFile)) closeFile();
    return true;
  }

  const detailKey = el => el.dataset.detail || el.querySelector('summary')?.textContent;

  function addForkButton(front) {
    if (!N[F.id]) return;
    const fork = document.createElement('button');
    fork.type = 'button'; fork.className = 'state-branch'; fork.textContent = 'Branch…';
    fork.setAttribute('aria-label', 'Draft a branch from this state');
    fork.setAttribute('aria-haspopup', 'dialog');
    fork.addEventListener('click', () => drafts.edit(N[F.id]));
    front.querySelector('.fbar')?.append(fork);
  }

  // renderBrane draws the open stack; a live refresh of the same state patches its front card instead.
  function renderBrane(animate, live = false) {
    const shape = frontShape();
    if (!live || !patchFront(shape)) rebuildFront();
    shownFront = {brane: F.brane, shape};
    overviewViews.show($('front'), F, selectedNodeTab, live);
    loadEpisodeFiles($('front'));
    loadEpisodeConversation($('front'));
    loadEpisodeLive($('front'));
    syncConvLiveTimer();
    syncLiveFeedTimer();
    showFinishRequests();
    $('front').setAttribute('aria-label', cleanTitle(F.title) || F.label);
    const pos = railIdx();
    if (!$('phone-step-nav')) {
      $('br').insertAdjacentHTML('afterbegin', '<nav id="phone-step-nav" class="phone-view" aria-label="State navigation"><button type="button" id="phone-back">← Timeline</button><button type="button" id="phone-earlier">Earlier</button><button type="button" id="phone-later">Later</button></nav>');
    }
    $('phone-back').textContent = selectedFile ? (selectedFile.tab === 'files' ? '← Files' : '← Summary') : fromHeads ? '← Heads' : '← Timeline';
    $('phone-earlier').disabled = pos === 0;
    $('phone-later').disabled = pos >= RAIL.length - 1;
    placeBars(animate);
    setHTML($('rail'), railHTML(S));
  }

  function rebuildFront() {
    dismissFilePreview();
    if (!$('bstage')) {
      $('br').innerHTML = `<div class="bstage" id="bstage"><article class="front" id="front"></article></div><nav class="rail" id="rail" aria-label="Brane timeline"></nav>`;
    }
    const front = $('front');
    if (selectedFile && (selectedFile.node !== F.id || selectedFile.brane !== F.brane)) closeFile(false);
    const activeFileControl = selectedFile?.panel.contains(document.activeElement) ? document.activeElement : null;
    const sameNode = front.dataset.front === F.id;
    const openDetails = sameNode ? new Set([...front.querySelectorAll('details[open]')].map(detailKey)) : new Set();
    const focusedDetail = sameNode && document.activeElement?.matches('#front summary') ? detailKey(document.activeElement.parentElement) : null;
    const activeFileButton = sameNode && document.activeElement?.closest('#front [data-file-path]');
    const focusedFile = activeFileButton ? fileSelection(activeFileButton) : null;
    const readingPosition = sameNode ? front.querySelector('.stack-body')?.scrollTop : 0;
    if (episodeFiles && (episodeFiles.id !== F.id || episodeFiles.brane !== F.brane)) resetEpisodeFiles();
    if (episodeConv && (episodeConv.id !== F.id || episodeConv.brane !== F.brane)) resetEpisodeConversation();
    if (episodeLive && (episodeLive.id !== F.id || episodeLive.brane !== F.brane)) resetEpisodeLive();
    const savedLiveDraft = sameNode ? front.querySelector('[data-live-input]')?.value || '' : '';
    const hadLiveInputFocus = sameNode && document.activeElement?.matches?.('[data-live-input]');
    const savedFilters = fileFilters(sameNode && front.querySelector('[data-node-panel=files]') || null);
    const focusedTab = sameNode && document.activeElement?.dataset.nodeTab;
    const oldFilter = sameNode && document.activeElement?.matches?.('[data-file-filter], [data-file-kind]') ? document.activeElement : null;
    front.innerHTML = frontHTML(S, T, selectedNodeTab, episodeFiles?.data, episodeConv?.data, convNewestFirst, episodeLive?.data);
    selectedNodeTab = front.querySelector('[data-node-tab][aria-selected=true]').dataset.nodeTab;
    if (savedLiveDraft) {
      const liveIn = front.querySelector('[data-live-input]');
      if (liveIn) liveIn.value = savedLiveDraft;
    }
    if (liveActorFilter) applyLiveActorFilter(front.querySelector('[data-node-panel="live"]'));
    restoreFilters(front.querySelector('[data-node-panel=files]'), savedFilters);
    if (focusedTab) front.querySelector(`[data-node-tab="${focusedTab}"]`)?.focus({preventScroll:true});
    if (oldFilter) front.querySelector(oldFilter.matches('[data-file-kind]') ? '[data-file-kind]' : '[data-file-filter]')?.focus({preventScroll:true});
    if (hadLiveInputFocus) front.querySelector('[data-live-input]')?.focus({preventScroll:true});
    for (const detail of front.querySelectorAll('details')) {
      const key = detailKey(detail);
      if (openDetails.has(key)) detail.open = true;
      if (key === focusedDetail) detail.querySelector('summary')?.focus({preventScroll:true});
    }
    globalThis.WorldNodeTrajectory?.mount(front, F, getJSON, trajectoryVisible(selectedNodeTab));
    if (readingPosition) front.querySelector('.stack-body').scrollTop = readingPosition;
    if (focusedFile && !selectedFile) focusFileSource(fileButton(front, focusedFile) || front.querySelector('.stack-body'));
    if (selectedFile) {
      if (fileButton(front, selectedFile) || (selectedFile.tab === 'files' && front.querySelector('[data-node-panel=files]'))) {
        front.querySelector('.stack-body').hidden = true;
        front.append(selectedFile.panel);
        activeFileControl?.focus({preventScroll:true});
      } else closeFile();
    }
    addForkButton(front);
    front.dataset.front = F.id;
    hydrateEpisodeCost(front, F);
  }

  // ---------- Header ----------
  const addrOf = () => F.kind === 'open' ? String(F.id).replace(/:episode:/, ':') : `${String(F.brane).replace(/^([a-z][a-z0-9-]*):brane:/, '$1:')}@${railIdx() + 1}`;
  function renderCrumbs() {
    $('crumbs').innerHTML = crumbsHTML(st.d === 1 && F ? addrOf() : null);
    $('addr').placeholder = st.d !== 0 ? '' : (T && T.GROUPS[0].id ? 'go to a place — ' + T.GROUPS.map(g => g.id).join(' · ') + ' · ' + T.GROUPS[0].id + ':row-N@1' : 'go to a place — row-189@6 · shared@0ffbb9c') + ' · episode report <episode> · why <target>';
  }
  let msgT;
  function say(t) { const m = $('hmsg'); m.textContent = t; m.style.opacity = '1'; clearTimeout(msgT); msgT = setTimeout(() => { m.style.opacity = '0'; }, 2600); }
  function follow(path) { try { if (location.pathname + location.search !== path) history.replaceState(null, '', path); } catch (_) { /* the view still moves */ } }

  // ---------- Live data ----------
  async function getJSON(url, signal) {
    const r = await fetch(url, { headers: { Accept: 'application/json' }, cache: 'no-store', signal });
    let body = null;
    try { body = await r.json(); } catch (_) { body = null; }
    return { ok: r.ok, status: r.status, body };
  }
  // REQS is GET /surface/requests.json, read with the model and on every refresh (no timer of its own);
  // decidedAll is the decision list's "show all".
  let REQS = null, decidedAll = false, seenIds = null;
  const notifyPermission = () => typeof Notification === 'undefined' ? '' : Notification.permission;
  async function loadRequests() {
    try { REQS = (await getJSON('/surface/requests.json')).body; } catch (_) { REQS = null; }
    showFinishRequests(true);
    const n = notifications(REQS, seenIds, notifyPermission(), { reviewDeepLinks: true });
    seenIds = n.seen;
    n.notes.forEach(x => {
      const note = new Notification(x.title, {
        body: x.body,
        tag: x.tag,
        requireInteraction: Boolean(x.requireInteraction),
      });
      note.onclick = () => {
        window.focus();
        const hashIdx = typeof x.href === 'string' ? x.href.indexOf('#') : -1;
        const revEp = hashIdx >= 0 ? parseReviewHash(x.href.slice(hashIdx)) : '';
        if (revEp) {
          openReviewView(revEp, { navigate: true });
        } else if (x.href) {
          location.assign(x.href);
        }
        note.close?.();
      };
    });
  }
  // askNotify asks this browser for notifications, only from a user gesture.
  function askNotify() {
    Promise.resolve(Notification.requestPermission()).then(() => {
      repaintNow();
      if (reviewViewActive()) mountReviewEvidenceDOM($('review-space'));
    }, () => {
      repaintNow();
      if (reviewViewActive()) mountReviewEvidenceDOM($('review-space'));
    });
  }
  const FOLLOW_MODEL = 'world/surface-model/v2', POLL_MS = 15000;
  let followMode = false, shownGen = null, shownLiveIndex = null, shownAt = '', pollTimer = null, liveStarted = false;
  const poll = { note: '' };
  async function loadModel() {
    let res;
    await Promise.all([loadRequests(), loadApps()]);
    try { res = await getJSON('/surface/model.json'); } catch (e) { return renderVoid('error', 'the surface model could not be fetched: ' + e.message); }
    const b = res.body || {};
    followMode = b.schema === FOLLOW_MODEL;
    if (!res.ok) return renderVoid('error', b.reason || `the surface model answered HTTP ${res.status}`, b.repos);
    if (b.empty) return renderVoid('empty', b.reason || 'the surface index is empty');
    if (!Array.isArray(b.lanes) || !b.lanes.some(l => l.states && l.states.length)) return renderVoid('empty', 'The surface index holds no states yet.', b.repos);
    setModel(b);
    shownGen = b.generation == null ? null : b.generation;
    shownLiveIndex = b.nowEdge?.live?.lastIndex ?? null;
    shownAt = hm(new Date());
    st.focus = defaultFocus();
    renderTimeline(); renderCrumbs();
    setView('timeline');
    return true;
  }

  const live = {mode: 'unavailable', reason: 'the log could not be read', count: 0};
  let liveActive = null, liveRetry = null, liveRefresh = null, refreshing = false, queued = false, backoff = 0, liveRun = 0;
  let refreshedAt = -Infinity, viewChangedAt = -Infinity;
  const liveVisible = () => document.visibilityState !== 'hidden';
  function livePaint() {
    const el = document.querySelector('[data-live]');
    if (el) el.textContent = liveStatus(live);
  }
  function livePause(reason, retryAfter) {
    if (live.mode === 'stopped') return;
    if (liveRetry) clearTimeout(liveRetry);
    if (liveActive) liveActive.abort();
    backoff = nextBackoff(retryAfter, backoff);
    Object.assign(live, {mode: liveVisible() ? 'paused' : 'hidden', reason, wait: backoff});
    livePaint();
    if (liveVisible()) liveRetry = setTimeout(() => { liveRetry = null; if (live.count) queueRefresh(); liveFollow(); }, backoff * 1000);
  }
  function queueRefresh() {
    if (refreshing) { queued = true; return; }
    if (liveRefresh) return;
    liveRefresh = setTimeout(refreshLive, liveRefreshDelay(performance.now(), refreshedAt, viewChangedAt));
  }
  // A view or tab change goes first: a refresh still waiting is put back behind it, never dropped.
  function yieldToView() {
    viewChangedAt = performance.now();
    if (!liveRefresh) return;
    clearTimeout(liveRefresh); liveRefresh = null;
    queueRefresh();
  }
  const refreshLive = () => refresh('live');
  // One live Now card moves between the Timeline sidebar and the Heads header.
  const toolbar = $('head-toolbar'), statusToggle = $('head-status-toggle'), statusDetail = $('head-status-detail');
  let statusPreference;
  try { statusPreference = localStorage.getItem('world.headStatus'); } catch (_) {}
  function statusExpanded() {
    return statusPreference == null ? !narrow.matches : statusPreference === 'expanded';
  }
  function setStatusExpanded(expanded) {
    statusPreference = expanded ? 'expanded' : 'compact';
    try { localStorage.setItem('world.headStatus', statusPreference); } catch (_) {}
    applyStatusSize();
  }
  function applyStatusSize() {
    const expanded = statusExpanded();
    statusToggle.setAttribute('aria-expanded', String(expanded));
    statusToggle.title = expanded ? 'Minimise world status' : 'Expand world status';
    statusDetail.hidden = !expanded;
  }
  statusToggle.addEventListener('click', () => setStatusExpanded(!statusExpanded()));
  const toolbarResize = new ResizeObserver(() => {
    if (!toolbar.hidden && !toolbar.closest('[inert]')) camera.update();
  });
  toolbarResize.observe(toolbar);

  function focusActivity() {
    if (!toolbar.hidden && statusDetail.hidden) setStatusExpanded(true);
    const card = document.querySelector('[data-now]'), needs = card?.querySelector('[data-needs]');
    if (!needs) return false;
    needs.tabIndex = -1;
    needs.focus({preventScroll:true});
    if (narrow.matches && toolbar.hidden) card.scrollIntoView({block:'start'});
    else needs.scrollIntoView({block:'nearest', inline:'nearest'});
    return true;
  }

  function placeNow(inHeads) {
    if (toolbar.hidden === !inHeads) return;
    toolbar.hidden = !inHeads;
    const card = document.querySelector('[data-now]');
    const slot = inHeads ? statusDetail : $('timeline-now');
    if (card && slot) {
      slot.append(card);
      for (const link of card.querySelectorAll('a[id^=confirm-]')) link.hash = inHeads ? 'heads/activity' : 'activity';
    }
    applyStatusSize();
  }
  function renderHeadFilterButtons() {
    const filters = $('head-filter-bar');
    if (!filters) return;
    if (!followMode || !D) {
      filters.hidden = true;
      renderHeadAppsDock();
      return;
    }
    filters.hidden = false;
    const counts = countHeadCategories(D, pendingEpisodeSet());
    const cat = currentAppsCatalog();
    const liveAppRuns = cat.reduce((sum, c) => sum + (c.runs || []).filter(r => r.live).length, 0);
    const appsLabel = liveAppRuns > 0 ? `Apps · ${liveAppRuns} live` : cat.length > 0 ? `Apps · ${cat.length}` : 'Apps';
    const options = [
      ['current', `Current · ${counts.active + counts.baselines}`],
      ...(counts.ended > 0 ? [['ended', `+ Ended (${counts.ended})`]] : []),
      ['all', `All history${counts.mergedTracks ? ' (+' + counts.mergedTracks + ' merged)' : ''}`],
      ['apps', appsLabel],
    ];
    if (!options.some(([val]) => val === headFilter)) headFilter = 'current';
    const hs = $('head-space');
    if (hs) hs.dataset.headFilter = headFilter;
    setHTML(filters, options.map(([val, label]) =>
      `<button type="button" data-head-filter-btn="${val}" data-head-filter="${val}" aria-pressed="${headFilter === val}">${esc(label)}</button>`
    ).join(''));
    renderHeadAppsDock();
  }

  function ensureHeadControls() {
    if (!toolbar || $('head-quick-triage')) return;
    const triage = document.createElement('div');
    triage.id = 'head-quick-triage';
    triage.className = 'head-quick-triage';
    triage.setAttribute('aria-label', 'Active work');
    triage.addEventListener('click', event => {
      const epBtn = event.target.closest('[data-triage-go]');
      if (epBtn) {
        event.stopPropagation();
        const id = epBtn.dataset.triageGo;
        if (N[id]) open(id);
        return;
      }
      const needsBtn = event.target.closest('[data-triage-needs]');
      if (needsBtn) {
        event.stopPropagation();
        focusActivity();
      }
    });
    const filters = document.createElement('div');
    filters.id = 'head-filter-bar';
    filters.className = 'head-filter-bar';
    filters.setAttribute('role', 'group');
    filters.setAttribute('aria-label', 'Heads scope');
    filters.addEventListener('click', event => {
      const btn = event.target.closest('[data-head-filter-btn]');
      if (!btn) return;
      event.stopPropagation();
      headFilter = btn.dataset.headFilterBtn;
      headExplicitKeep = '';
      headModelCache = null;
      renderHeadFilterButtons();
      if (camera.active) camera.update();
    });
    const viewToggle = document.createElement('div');
    viewToggle.id = 'head-view-toggle';
    viewToggle.className = 'head-view-toggle';
    viewToggle.setAttribute('role', 'group');
    viewToggle.setAttribute('aria-label', 'Heads view projection');
    const syncViewToggle = () => {
      const mode = typeof WorldHeadCamera !== 'undefined' && WorldHeadCamera.loadViewMode ? WorldHeadCamera.loadViewMode() : 'plane';
      const hs = $('head-space');
      if (hs) hs.dataset.headView = mode;
      camera.setViewMode?.(mode);
      viewToggle.innerHTML = [
        ['plane', 'Plane'],
        ['cylinder', 'Cylinder'],
      ].map(([val, label]) =>
        `<button type="button" data-head-view-btn="${val}" aria-pressed="${mode === val}">${label}</button>`
      ).join('');
    };
    viewToggle.addEventListener('click', event => {
      const btn = event.target.closest('[data-head-view-btn]');
      if (!btn) return;
      event.stopPropagation();
      const nextMode = btn.dataset.headViewBtn === 'cylinder' ? 'cylinder' : 'plane';
      WorldHeadCamera?.saveViewMode?.(nextMode);
      syncViewToggle();
    });
    const dock = document.createElement('div');
    dock.id = 'head-apps-dock';
    dock.className = 'head-apps-dock';
    dock.setAttribute('aria-label', 'Installed applications');
    dock.hidden = true;
    toolbar.insertBefore(triage, statusDetail);
    toolbar.insertBefore(filters, statusDetail);
    toolbar.insertBefore(viewToggle, statusDetail);
    toolbar.insertBefore(dock, statusDetail);
    syncViewToggle();
    renderHeadFilterButtons();
  }

  function repaintHeadTriage() {
    ensureHeadControls();
    renderHeadFilterButtons();
    const triage = $('head-quick-triage');
    if (!triage || !T) return;
    const ne = D.nowEdge || {};
    const pendingCount = (REQS?.pending?.length || 0) + (REQS?.decisions?.length || 0) + (REQS?.confirmations?.length || 0);
    const liveItems = ne.open?.live || [];
    const chips = [];
    if (pendingCount > 0) {
      chips.push(`<button type="button" class="triage-pill is-needs" data-triage-needs="1">Needs you · ${pendingCount}</button>`);
    }
    for (const item of liveItems.slice(0, 4)) {
      const target = item.id && N[item.id] ? item.id : '';
      const node = target ? N[target] : null;
      const agent = node ? headAgent(node) : '';
      const shortEp = String(item.episode || '').length > 26 ? String(item.episode).slice(0, 24) + '…' : String(item.episode || '');
      const text = `${shortEp}${agent ? ' · ' + agent : ''}`;
      if (target) {
        chips.push(`<button type="button" class="triage-pill is-live" data-triage-go="${esc(target)}" title="Open ${esc(item.episode)}">${esc(text)}</button>`);
      } else {
        chips.push(`<span class="triage-pill is-live">${esc(text)}</span>`);
      }
    }
    if (liveItems.length > 4) {
      chips.push(`<span class="triage-more">+${liveItems.length - 4} live</span>`);
    }
    setHTML(triage, chips.join(''));
    triage.hidden = chips.length === 0;
  }

  let waitingFilterActive = false, waitingCycleIndex = 0;
  function applyWaitingFilter() {
    const tl = $('tl'), hs = $('head-space'), btn = $('waiting-btn');
    if (tl) {
      if (waitingFilterActive) tl.dataset.waitingFilter = '1';
      else delete tl.dataset.waitingFilter;
    }
    if (hs) {
      if (waitingFilterActive) hs.dataset.waitingFilter = '1';
      else delete hs.dataset.waitingFilter;
    }
    if (btn) btn.setAttribute('aria-pressed', String(waitingFilterActive));
  }
  function updateWaitingBar() {
    const btn = $('waiting-btn');
    if (!btn) return;
    const label = waitingOnYouLabel(D?.nowEdge?.attention, D);
    if (!label) {
      btn.hidden = true;
      btn.innerHTML = '';
      if (waitingFilterActive) {
        waitingFilterActive = false;
        waitingCycleIndex = 0;
        applyWaitingFilter();
      }
      return;
    }
    btn.hidden = false;
    btn.innerHTML = `<span class="waiting-dot" aria-hidden="true"></span><span>${esc(label)}</span>`;
    btn.title = 'Jump to and highlight episodes waiting on you';
    applyWaitingFilter();
  }
  function jumpToWaitingEpisode() {
    const blocked = blockedEpisodesOf(D);
    if (!blocked.length) {
      waitingFilterActive = false;
      waitingCycleIndex = 0;
      applyWaitingFilter();
      return;
    }
    if (!waitingFilterActive) {
      waitingFilterActive = true;
      waitingCycleIndex = 0;
    } else if (waitingCycleIndex + 1 < blocked.length) {
      waitingCycleIndex++;
    } else {
      waitingFilterActive = false;
      waitingCycleIndex = 0;
      applyWaitingFilter();
      return;
    }
    applyWaitingFilter();
    const target = blocked[waitingCycleIndex];
    if (!target || !N[target.id]) return;
    if (st.d === 1) {
      openState(target.lane, target.id);
      return;
    }
    if (camera.active) {
      open(target.id);
      return;
    }
    const rep = REP[target.id] || target.id;
    chooseTimelineNode(rep);
    ensureVisible(rep);
  }

  function repaintNow() {
    if (!T) return;
    updateWaitingBar();
    updateDecisionsChip();
    const slot = toolbar.hidden ? $('timeline-now') : statusDetail;
    if (!slot) return;
    // livePaint owns the live line, so a moving cursor alone never rebuilds the card.
    const html = nowCard(), key = html.replace(esc(liveStatus(live)), '');
    if (slot.firstElementChild && painted.get(slot.firstElementChild) === key) livePaint();
    else {
      replaceNowCard(slot, html);
      painted.set(slot.firstElementChild, key);
    }
    const card = slot.firstElementChild;
    const health = $('head-status-health');
    const refusals = card.querySelector('[data-head-refusals]')?.dataset.headRefusals;
    health.textContent = refusals || card.querySelector('[data-health]')?.textContent || '';
    health.classList.toggle('has-refusals', Boolean(refusals));
    const needs = card.querySelector('[data-needs] .nh')?.textContent;
    const running = card.querySelector('[data-running] .nh')?.textContent;
    const active = [needs, lastRunLabel(D.nowEdge?.open?.lastRun), running].filter(label => label && !/ · 0$/.test(label));
    $('head-status-activity').textContent = active.join(' · ');
    repaintHeadTriage();
    const tlTriage = $('tl-live-triage');
    if (tlTriage) {
      const blockedItems = blockedEpisodesOf(D);
      const blockedSet = new Set(blockedItems.map(b => b.id));
      const liveItems = (D.nowEdge?.open?.live || []).filter(item => !blockedSet.has(item.id));
      const triageItems = [
        ...blockedItems.map(b => ({ id: b.id, episode: b.episode, agentState: 'blocked', blockedReason: b.blockedReason })),
        ...liveItems,
      ];
      setHTML(tlTriage, triageItems.slice(0, 3).map(item => {
        const target = item.id && N[item.id] ? item.id : '';
        const shortEp = String(item.episode || '').length > 24 ? String(item.episode).slice(0, 22) + '…' : String(item.episode || '');
        const isBlocked = item.agentState === 'blocked';
        const cls = isBlocked ? 'tl-live-pill is-blocked' : 'tl-live-pill';
        const pill = agentStatePillHTML(item.agentState, item.blockedReason);
        return target
          ? `<button type="button" class="${cls}" data-go="${esc(target)}" title="Open ${isBlocked ? 'blocked' : 'live'} episode ${esc(item.episode)}">${pill}${esc(shortEp)}</button>`
          : `<span class="${cls}">${pill}${esc(shortEp)}</span>`;
      }).join(''));
    }
    applyStatusSize();
  }
  // schedulePoll: follow mode polls the model every 15 s while the page is visible, independently of AG-UI.
  function schedulePoll(delay) {
    clearTimeout(pollTimer); pollTimer = null;
    if (!followMode || !liveVisible()) return;
    pollTimer = setTimeout(() => { pollTimer = null; refresh('poll'); }, delay == null ? POLL_MS : delay);
  }
  // applyModel replaces the render with a coherent model (and stack), keeping pan, zoom, focus and address.
  function defaultFocus() {
    const work = STEPS.length ? STEPS : T.OPEN;
    const newest = work.reduce((a, n) => !a || n.rank > a.rank ? n : a, null);
    return newest?.id || SH.at(-1) || null;
  }
  function applyModel(r, selection) {
    if (!T) {
      setModel(r.model);
      st.focus = defaultFocus();
      renderTimeline(); renderCrumbs(); setView('timeline');
      const appHash = parseDirectAppHash(location.hash);
      if (location.hash === '#heads') chooseAngle(true, {navigate:false, instant:true});
      else if (location.hash === '#setup') openSetupView({navigate:false});
      else if (location.hash === '#schedules') openSchedulesView({navigate:false});
      else if (location.hash === '#apps' || location.hash === '#assistant' || appHash) {
        if (appHash && builtinAppBySlug(appHash) && appHash !== 'assistant') {
          openBuiltinApp(appHash, { navigate: false });
        } else {
          openAppsView({navigate:false, dedicatedAssistant: location.hash === '#assistant'});
          if (appHash && !appModeHost) openAppPreview(appHash, null, {navigate:false});
        }
      }
      if (!liveStarted) startLive();
      return;
    }
    const active = document.activeElement, activeId = active && active.id;
    const activeKey = active && ['data-id', 'data-state', 'data-go', 'data-rail', 'data-lane'].find(k => active.hasAttribute(k));
    const activeValue = activeKey && active.getAttribute(activeKey);
    const focus = st.focus, u = view.u, L = view.L, pinned = atNow(), depth = st.d, inApps = appsViewActive(), inSetup = setupViewActive(), inSchedules = schedulesViewActive();
    const railTop = $('rail') ? $('rail').scrollTop : 0, address = $('addr').value;
    setModel(r.model);
    st.focus = N[focus] ? focus : T.aliasOf[focus] || defaultFocus();
    view.u = u; view.L = L;
    renderTimeline(true);
    if (pinned) goNow(false);
    else applyView(true);
    if (depth === 1 && selection && selection.seq === openSeq) {
      if (!r.stack) { say(r.missing || 'the selection is no longer on the surface'); out(); return; }
      setStack(r.stack); renderBrane(false, true); $('rail').scrollTop = railTop;
      if (N[F.id]) st.focus = F.id;
      cameraURL(nodeURL(), false); renderCrumbs();
    }
    st.d = depth;
    setView(depth === 1 ? 'brane' : camera.active ? 'heads' : inSetup ? 'setup' : inSchedules ? 'schedules' : inApps ? 'apps' : 'timeline');
    if (inApps) {
      renderAppsSpace();
      if (!activeBuiltinApp && !$('apps-space')?.classList.contains('is-assistant-dedicated') && !appModeHost) {
        loadRecentAppRuns();
      }
    }
    $('addr').value = address;
    if (active && active.isConnected) active.focus({preventScroll: true});
    else {
      const replacement = activeId ? $(activeId) : activeKey ? Array.from(document.querySelectorAll('[' + activeKey + ']')).find(e => e.getAttribute(activeKey) === activeValue && e.tabIndex >= 0) : null;
      if (replacement) replacement.focus({preventScroll: true});
    }
  }
  // refresh is N2c's refresh on a committed log entry ("live") and follow mode's model poll ("poll"): fetch
  // everything before touching the old render; an unchanged generation keeps the stack.
  async function refresh(trigger) {
    if (trigger === 'live') liveRefresh = null;
    if (refreshing) { if (trigger === 'live') queued = true; return; }
    refreshing = true;
    let applied = false;
    const count = live.count;
    try {
      const selection = T && st.d === 1 && F ? {brane: F.brane, at: F.id, seq: openSeq} : null;
      const liveEpisodeOpen = Boolean(selection && F && (F.kind === 'open' || F.sessionLive || F.open?.sessionLive || T?.D?.nowEdge?.activityUntil?.[F.id]));
      await Promise.all([loadRequests(), loadApps()]);
      let r = await fetchCoherent(getJSON, selection, (T && !(liveEpisodeOpen && trigger === 'live')) ? shownGen : null);
      const nextLiveIndex = r.model?.nowEdge?.live?.lastIndex ?? null;
      if (r.kind === 'same' && liveEpisodeOpen && nextLiveIndex != null && nextLiveIndex !== shownLiveIndex) {
        r = await fetchCoherent(getJSON, selection, null);
      }
      const liveMoved = trigger === 'live' || (nextLiveIndex != null && nextLiveIndex !== shownLiveIndex);
      if (r.kind === 'fail') {
        if (!followMode) throw new Error('refresh failed (HTTP ' + r.status + ')');
        const reason = (r.body && r.body.reason) || 'HTTP ' + r.status;
        if (!T) renderVoid('error', reason, r.body && r.body.repos);
        poll.note = 'Model refresh failed: ' + reason + (T ? ' · showing the view from ' + shownAt : '');
      } else if (r.kind === 'keep') {
        poll.note = 'The graph changed during the refresh · showing the view from ' + shownAt;
      } else {
        if (r.kind === 'same') applyModel(r, null);
        else { applyModel(r, selection); indexP = null; }
        applied = true;
        if (r.model) {
          shownGen = r.model.generation == null ? null : r.model.generation;
          if (nextLiveIndex != null) shownLiveIndex = nextLiveIndex;
          shownAt = hm(new Date());
        }
        if (liveEpisodeOpen && liveMoved && st.d === 1 && $('front')) {
          if (trajectoryVisible(selectedNodeTab)) globalThis.WorldNodeTrajectory?.refresh?.();
          loadEpisodeFiles($('front'), true);
          loadEpisodeConversation($('front'), true);
          loadEpisodeLive($('front'), true, true);
        }
        poll.note = '';
        const cursor = r.model && r.model.nowEdge && r.model.nowEdge.live;
        if (cursor && live.cursor != null) live.cursor = Math.max(live.cursor, cursor.lastIndex);
        if (trigger === 'live') { live.count = Math.max(0, live.count - count); live.checked = hm(new Date()); }
      }
    } catch (e) {
      queued = false;
      if (followMode) poll.note = 'Model refresh failed: the daemon could not be reached · showing the view from ' + shownAt;
      else livePause(/^refresh failed/.test(e.message) ? e.message : 'refresh failed (HTTP 0)');
    } finally {
      refreshing = false;
      refreshedAt = performance.now();
      // The requests were read even when no model was applied: the filter still follows them.
      if (!applied && T) reapplyProjectFilter();
      if (queued) { queued = false; queueRefresh(); }
      if (camera.active) camera.update();
      repaintNow();
      livePaint();
      if (followMode) schedulePoll();
    }
  }
  async function liveFollow() {
    if (!liveVisible() || liveActive || liveRetry || live.mode === 'stopped' || live.mode === 'unavailable') return;
    const controller = new AbortController(); liveActive = controller;
    let terminal = false, failure = null, retryAfter;
    try {
      const response = await fetch('/agui/', {method: 'POST', headers: {'Content-Type': 'application/json'},
        body: JSON.stringify(liveRequest(live.cursor, liveRun++)), signal: controller.signal});
      if (response.status === 404) { live.mode = 'stopped'; live.reason = 'unknown cursor'; livePaint(); return; }
      if (!response.ok) {
        retryAfter = response.headers.get('Retry-After');
        throw new Error(response.status === 503 ? 'stream limit' : 'stream HTTP ' + response.status);
      }
      live.mode = 'live'; livePaint();
      const reader = response.body.getReader(), decoder = new TextDecoder();
      let tail = '';
      while (!controller.signal.aborted) {
        const chunk = await reader.read();
        if (controller.signal.aborted) break;
        const parsed = splitFrames(tail, decoder.decode(chunk.value || new Uint8Array(), {stream: !chunk.done}));
        tail = parsed.tail;
        for (const event of parsed.events) {
          if (event.type === 'STATE_DELTA') {
            const next = applyDelta({lastIndex: live.cursor}, event.delta);
            live.cursor = Math.max(live.cursor, next.lastIndex);
          } else if (event.type === 'CUSTOM' && event.name === 'world.entry.committed') {
            live.count++; queueRefresh();
          } else if (event.type === 'RUN_FINISHED') {
            live.cursor = Math.max(live.cursor, event.result.lastIndex);
            live.checked = hm(new Date()); terminal = true;
          } else if (event.type === 'RUN_ERROR') throw new Error(event.code || 'stream error');
        }
        livePaint();
        if (terminal || chunk.done) break;
      }
      if (!terminal && !controller.signal.aborted) throw new Error('connection ended');
    } catch (e) { if (!controller.signal.aborted) failure = e.message; }
    finally { controller.abort(); liveActive = null; }
    if (!liveVisible()) return;
    if (failure) livePause(failure, retryAfter);
    else if (terminal) { backoff = 0; liveFollow(); }
    else if (live.mode === 'live') liveFollow();
  }
  function startLive() {
    liveStarted = true;
    const ne = D.nowEdge || {};
    if (!ne.live) {
      Object.assign(live, {mode: 'unavailable', reason: ne.liveUnavailable || 'the log could not be read'});
    } else {
      Object.assign(live, {mode: liveVisible() ? 'live' : 'hidden', cursor: ne.live.lastIndex, checked: hm(new Date())});
      liveFollow();
    }
    livePaint();
  }
  document.addEventListener('visibilitychange', () => {
    if (live.mode === 'unavailable' || live.mode === 'stopped') return;
    if (!liveVisible()) {
      if (liveActive) liveActive.abort();
      if (liveRetry) clearTimeout(liveRetry);
      liveRetry = null; live.mode = 'hidden'; livePaint();
    } else { live.mode = 'live'; livePaint(); if (live.count) queueRefresh(); liveFollow(); }
  });

  // Follow mode's poll is independent of the stream: hidden pauses it, visible fetches at once.
  document.addEventListener('visibilitychange', () => {
    if (liveVisible()) {
      schedulePoll(0);
      if (reviewViewActive() && reviewState.episodeId) openReviewView(reviewState.episodeId, { navigate: false });
    } else { clearTimeout(pollTimer); pollTimer = null; }
  });
  window.addEventListener('pageshow', (e) => {
    if (e.persisted && reviewViewActive() && reviewState.episodeId) {
      openReviewView(reviewState.episodeId, { navigate: false });
    }
  });

  let indexP = null;
  function loadIndex() {
    if (!indexP) {
      indexP = getJSON('/surface/index.json').then(r => { if (!r.ok || !r.body) throw new Error('HTTP ' + r.status); return r.body; });
      indexP.catch(() => { indexP = null; });
    }
    return indexP;
  }

  // ---------- Navigation between timeline and brane ----------
  function setOrigin(x, y) {
    const o = `${x * scale}px ${y * scale}px`;
    $('L0').style.transformOrigin = o; $('L1').style.transformOrigin = o;
  }
  function openCluster(cluster) {
    if (view.u > 0.001) return zoomTo(Math.ceil(view.u - 0.01) - 1, PL + cluster.x - view.L);
    const dialog = document.createElement('dialog'), heading = document.createElement('h2');
    heading.id = 'timeline-cluster-title';
    heading.textContent = 'States at this position';
    dialog.setAttribute('aria-labelledby', heading.id);
    dialog.append(heading);
    const list = document.createElement('ul');
    for (const id of cluster.ids) {
      const item = document.createElement('li'), button = document.createElement('button'), state = N[id];
      button.textContent = nameOf(state.lane) + ' · ' + (cleanTitle(state.title) || tagOf(state)) + ' · ' + exactOf(state.at);
      button.addEventListener('click', () => { dialog.close(); open(id); });
      item.append(button);
      list.append(item);
    }
    const close = document.createElement('button');
    close.textContent = 'Close';
    close.addEventListener('click', () => dialog.close());
    dialog.append(list, close);
    dialog.addEventListener('close', () => dialog.remove(), {once: true});
    $('stage').append(dialog);
    dialog.showModal();
  }
  function open(id) {
    if (!T) return;
    if (isCluster(id)) { if (DISP[id]) openCluster(DISP[id]); return; }
    const n = N[id];
    if (!n) { say('That state is not on the timeline'); return; }
    if (n.draft) return drafts.edit(N[n.parent], id);
    // An app run opens the episode that ran it; a published app tile opens full-screen App Mode straight away.
    if (n.app) {
      const to = (kids[id] || []).find(k => N[k] && !N[k].app);
      if (n.appRun && to) return openState(N[to].lane, to);
      hideAppPops();
      return openAppPreview(n.app, document.querySelector(`#tl .node[data-id="${CSS.escape(id)}"]`));
    }
    return openState(n.lane, id);
  }
  // openState fetches the state's stack and zooms into it; a newer open supersedes an older one.
  let openSeq = 0;
  async function openState(brane, at, navigate = true, tab) {
    if (N[at]?.draft) return drafts.edit(N[N[at].parent], at);
    const seq = ++openSeq;
    yieldToView();
    let res;
    try { res = await getJSON(stackPath(brane, at)); } catch (e) { if (seq === openSeq) say('the stack could not be fetched: ' + e.message); return false; }
    if (seq !== openSeq) return false;
    const b = res.body || {};
    if (!res.ok || !b.front) { say(b.reason || `no such state (HTTP ${res.status})`); if (st.d === 0 && !camera.active) follow(appPath()); return false; }
    const was = st.d === 1;
    $('stage').classList.remove('head-return');
    const face = camera.active && faceFor(b.front.id)?.getBoundingClientRect();
    if (!was) {
      fromHeads = camera.heads && camera.active || tabLocation().heads;
      fromApps = !fromHeads && appsViewActive();
    }
    const appsEl = $('apps-space');
    if (appsEl) { appsEl.hidden = true; appsEl.inert = true; appsEl.classList.remove('is-assistant-dedicated'); }
    const schedEl = $('schedules-stage');
    if (schedEl) { schedEl.hidden = true; schedEl.inert = true; }
    if (reviewViewActive()) closeReviewView({ navigate: false });
    if (tab != null || !was) selectedNodeTab = tab || 'overview';
    setStack(b);
    if (!was && T) { const sx = screenX(F.id), d = DISP[REP[F.id]]; setOrigin(sx != null ? Math.max(PL, Math.min(PR, sx)) : PL, d ? d.y : LY[T.GROUPS[0].shared]); }
    st.d = 1; st.focus = F.id; $('tip').hidden = true;
    renderBrane(was);
    if (narrow.matches) $('L1').scrollTop = 0;
    $('root').classList.add('zoomed'); setView('brane');
    $('L0').inert = true;
    $('L1').inert = false;
    markAngle(null);
    if (camera.active) {
      $('head-space').inert = true;
      $('stage').classList.add('head-approach');
      const flight = animateStack(face, false);
      const finish = () => {
        if (st.d !== 1) return;
        camera.hide();
        $('stage').classList.remove('head-approach');
      };
      if (flight) flight.finished.then(finish, () => {}); else finish();
    }
    renderCrumbs();
    if (fromHeads) {
      if (navigate) cameraURL(nodeURL(), !was);
    } else cameraURL(nodeURL(), false);
    $('root').focus({ preventScroll: true });
    return true;
  }
  function out(focusId) {
    yieldToView();
    resetFinishLinks();
    resetEpisodeFiles();
    resetEpisodeConversation();
    resetEpisodeLive();
    selectedNodeTab = 'overview';
    overviewViews.clear();
    globalThis.WorldNodeTrajectory?.clear();
    if (st.d === 0) {
      if (camera.active) chooseAngle(false, {keyboard:headRibbon.contains(document.activeElement)});
      else if (appsViewActive() || setupViewActive() || schedulesViewActive()) chooseAngle(false);
      return;
    }
    if (fromHeads) { chooseAngle(true, {keyboard:true}); return; }
    if (fromApps) { openAppsView({navigate:true, keyboard:true}); return; }
    dismissFilePreview();
    closeFile(false);
    $('L0').inert = false; $('L1').inert = true; markAngle('timeline');
    openSeq++;
    const id = focusId || (F && F.id);
    if (T && id && POS[id]) {
      st.focus = timelineAnchor = id;
      const x = screenX(id); if (x == null || x < PL + 40 || x > PR - 40) panTo(view.L + (x - (PL + PW / 2)), false);
      applyFocus(); setOrigin(screenX(id), DISP[REP[id]].y);
    }
    st.d = 0; $('root').classList.remove('zoomed'); $('tip').hidden = true;
    setView(T ? 'timeline' : $('stage').dataset.view);
    renderCrumbs(); follow(appPath()); $('root').focus({ preventScroll: true });
  }
  function openRail(k) {
    k = Math.max(0, Math.min(RAIL.length - 1, k));
    if (!F || !RAIL[k] || RAIL[k].id === F.id) return;
    openState(F.brane, RAIL[k].id);
  }
  // go is the bar's Enter: empty is home (no fetch); anything else asks the verb route first.
  function go(raw) {
    if ($('operator-task')) $('verb').remove();
    return goWith(raw, { out, address: goAddress,
      ask: q => askVerb(q, { fetch: (u, o) => fetch(u, o), AbortController, setTimeout: (f, ms) => setTimeout(f, ms), clearTimeout: t => clearTimeout(t) }),
      act: { assign: h => {
        const suffix = !/^\/surface\/confirm\/vr-[0-9a-f]{16}$/.test(h) ? ''
          : st.d === 1 && F ? finishReturnFragment(F)
          : camera.active ? (location.hash === '#heads/activity' ? '#heads/activity' : '#heads')
          : location.hash === '#activity' ? '#activity' : '';
        location.assign(h + suffix);
      }, review: showOperatorReview, panel: showVerbPanel, say,
      retry: message => {
        say(message + '. Press Enter to reconnect.');
        if ($('addr').value === raw) $('addr').focus({preventScroll: true});
      },
      clear: () => { if ($('addr').value === raw) $('addr').value = ''; } } });
  }
  function showVerbPanel(p) {
    const old = $('verb'), el = verbPanel(document, p);
    const closeBtn = document.createElement('button');
    closeBtn.type = 'button';
    closeBtn.className = 'verb-close';
    closeBtn.textContent = 'Close';
    closeBtn.setAttribute('aria-label', 'Close command output');
    closeBtn.addEventListener('click', () => {
      el.remove();
      if (p.argv) $('addr').focus({preventScroll: true});
    });
    el.append(closeBtn);
    if (old) old.replaceWith(el); else $('stage').appendChild(el);
    const b = el.querySelector('button[data-copy]');
    if (b) b.addEventListener('click', () => { try { navigator.clipboard.writeText(b.dataset.copy).then(() => say('Copied command'), () => say('Copy it from the panel')); } catch (_) { say('Copy it from the panel'); } });
    return el;
  }
  let operatorStorage;
  try { operatorStorage = window.sessionStorage; } catch (_) { /* request stays inert */ }
  function showOperatorReview(panel, current, ui = {
    doc: document, show: showVerbPanel, storage: operatorStorage, fetch: (...args) => fetch(...args),
    random: b => crypto.getRandomValues(b), timeout: ms => AbortSignal.timeout(ms), assign: href => location.assign(href),
  }) {
    const draft = operatorDraft(ui.storage);
    if (draft) panel = { ...draft.request, body: draft.body };
    const el = ui.show({ ...panel, head: 'Review ' + panel.argv[3] });
    const body = el.querySelector('.verb-body'), area = ui.doc.createElement('div');
    area.className = body.className;
    area.textContent = body.textContent;
    body.replaceWith(area);
    const label = ui.doc.createElement('label'), task = ui.doc.createElement('textarea');
    const request = ui.doc.createElement('button'), info = ui.doc.createElement('p');
    task.id = 'operator-task'; task.rows = 3; task.cols = 26;
    label.textContent = 'Task (1–8192 UTF-8 bytes)'; label.htmlFor = task.id;
    request.id = 'operator-request'; request.type = 'button';
    info.id = 'operator-request-info'; info.setAttribute('role', 'status');
    const finish = panel.argv[2] === 'finish';
    if (!finish) area.append(label, ui.doc.createElement('br'), task, ui.doc.createElement('br'));
    area.append(request, info);
    const live = () => current() && el.isConnected;
    const control = operatorRequestControl(panel, {...ui, current: live});
    const repaint = () => {
      task.readOnly = !!control.request;
      request.textContent = control.request ? 'Reconnect' : finish ? 'Request approval' : 'Request action';
    };
    task.value = control.request?.task || '';
    repaint();
    request.addEventListener('click', async () => {
      request.disabled = true;
      task.readOnly = true;
      await control.submit(task.value).then(result => {
        if (!live()) return;
        if (result.href) return ui.assign(result.href);
        info.textContent = result.error || '';
      });
      repaint();
      request.disabled = false;
      if (live()) (task.readOnly ? request : task).focus();
    });
    (finish || task.readOnly ? request : task).focus();
  }
  const outstandingOperatorRequest = operatorDraft(operatorStorage);
  if (outstandingOperatorRequest) {
    const turn = barTurn;
    showOperatorReview(outstandingOperatorRequest.request, () => turn === barTurn);
  }
  function goAddress(raw, current) { return addressGo(raw, current, { parse: SEAMS.parseAddress, loadIndex, out, openState, say }); }

  // ---------- Popovers ----------
  const KEYROWS = [['← →', 'back · forward a page', '—'], ['⇧← ⇧→', 'previous · next state', '—'], ['↑ ↓ / k j', 'lane above · below', 'back in time · toward now'], ['+ −', 'zoom in · out', '—'], ['End', 'back to now', 'most recent'], ['Home', 'the oldest state', 'earliest'], ['Enter', 'open brane', '—'], ['Esc', '—', 'close the file view or return to the timeline'], ['N', 'what needs you', 'what needs you'], ['/', 'address bar', 'address bar'], ['Enter', 'in the bar: a place, episode report E, why T, approve ID', 'the same'], [',', 'appearance', 'appearance'], ['?', 'these keys', 'these keys']];
  function renderKeys() {
    if (camera.heads && camera.active && st.d === 0) {
      const rows = [['← →', 'Bring the neighboring lane’s latest entry forward'], ['↑ / k / +', 'Move into history'],
        ['↓ / j / −', 'Move toward the present'],
        ['Enter', 'Open the focused state'], ['Esc', 'Return to Timeline'], ['/', 'Address bar'],
        ['N', 'What needs you'], [',', 'Settings'], ['?', 'These keys']];
      $('keys').innerHTML = '<div class="kgrid heads-keys"><strong>Heads</strong>' +
        rows.map(([key, action]) => `<span><span class="kbd">${key}</span></span><span>${action}</span>`).join('') +
        '</div><p>Hold an arrow to keep moving. Drag sideways to switch threads or vertically to travel in time. Double-click the grid to hop there.</p>';
      return;
    }
    $('keys').innerHTML = `<div class="kgrid"><span></span><span style="font-size:12px;font-weight:700;color:${st.d === 0 ? 'var(--text)' : 'var(--faint)'}">Timeline</span><span style="font-size:12px;font-weight:700;color:${st.d === 1 ? 'var(--text)' : 'var(--faint)'}">Brane</span>` +
      KEYROWS.map(([k, a, b]) => `<span><span class="kbd">${k}</span></span><span>${a}</span><span>${b}</span>`).join('') +
      `</div><div style="margin-top:10px;font-size:12px;color:var(--sub)">Drag or scroll sideways to pan. ⌘-scroll or pinch to zoom around the pointer.</div>`;
  }
  // Appearance is stored under M4a's key (world.appearance) through its seams; failures are swallowed.
  let storage = null;
  try { storage = window.localStorage; } catch (_) { storage = null; }
  const media = q => { try { return typeof matchMedia === 'function' ? matchMedia(q) : null; } catch (_) { return null; } };
  const darkQ = media('(prefers-color-scheme: dark)'), reducedQ = media('(prefers-reduced-motion: reduce)');
  function readLook() {
    if (typeof SEAMS.loadLook === 'function') return SEAMS.loadLook(storage);
    try { return JSON.parse(storage.getItem('world.appearance') || '{}') || {}; } catch (_) { return {}; }
  }
  let stored = readLook();
  const look = lookOf(stored, !!(darkQ && darkQ.matches), !!(reducedQ && reducedQ.matches));
  function applyLook() {
    document.documentElement.dataset.theme = 'paper';
    document.documentElement.dataset.motion = look.motion;
    $('root').classList.toggle('reduced', look.motion === 'reduced');
  }
  function saveLook() {
    stored = Object.assign({}, stored, look);
    if (typeof SEAMS.saveLook === 'function') SEAMS.saveLook(storage, stored);
    else try { storage.setItem('world.appearance', JSON.stringify(stored)); } catch (_) { /* this browser keeps no look */ }
  }
  // The same choice as Setup's last step: what a plain /surface opens in this browser.
  function startViewHTML() {
    const wizard = globalThis.WorldSetupWizard;
    if (!wizard) return '';
    const current = wizard.readStartView(storage);
    const options = wizard.START_VIEWS.map(s => `<option value="${esc(s.value)}"${s.value === current ? ' selected' : ''}>${esc(s.label)}</option>`).join('');
    return `<label class="look-row"><span class="look-label">Start on</span><select class="look-select" data-start-select aria-label="Default start screen">${options}</select></label>
      <div class="look-div" role="separator"></div>
      <a class="look-setup" href="/surface#setup"><span>Setup checklist</span><span aria-hidden="true">→</span></a>`;
  }
  let upgradeUIState = {
    status: null,
    prepared: null,
    busy: false,
    pause: false,
    message: '',
    tone: '',
  };

  function upgradeB64u(buf) {
    let s = '';
    for (const b of new Uint8Array(buf)) s += String.fromCharCode(b);
    return btoa(s).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
  }
  function upgradeUnb64u(s) {
    return Uint8Array.from(atob(s.replace(/-/g, '+').replace(/_/g, '/')), c => c.charCodeAt(0));
  }
  function upgradeUnhex(s) {
    return Uint8Array.from(s.match(/../g), x => parseInt(x, 16));
  }

  function renderUpgradeBox(container) {
    if (!container) return;
    container.textContent = '';
    const st = upgradeUIState.status;
    const prep = upgradeUIState.prepared;
    const mk = (tag, cls, txt) => {
      const n = document.createElement(tag);
      if (cls) n.className = cls;
      if (txt !== undefined && txt !== null) n.textContent = String(txt);
      return n;
    };
    const head = mk('div', 'look-row look-upgrade-head');
    head.append(mk('span', 'look-label', 'World build'));
    const badge = mk('span', 'look-upgrade-badge mono');
    if (!st) {
      badge.textContent = 'Checking…';
    } else if (st.update_available) {
      const n = Number(st.commits_ahead || 0);
      badge.textContent = n > 0 ? `${n} ahead` : 'Update ready';
      badge.classList.add('is-update');
    } else {
      const cur = (st.running_commit || '').slice(0, 8) || 'live';
      badge.textContent = `${cur} · Up to date`;
    }
    head.append(badge);
    container.append(head);

    if (st && st.update_available) {
      const sub = mk('div', 'look-upgrade-sub');
      const cur = (st.running_commit || '').slice(0, 8);
      const next = (st.repo_commit || '').slice(0, 8);
      sub.textContent = next && cur ? `${cur} → ${next}${st.latest_subject ? ' · ' + st.latest_subject.slice(0, 48) : ''}` : (st.latest_subject || 'Newer commit available');
      container.append(sub);

      const inWorldApp = typeof navigator !== 'undefined' && /WorldApp\//.test(String(navigator.userAgent || ''));
      const isIP = ['127.0.0.1', '[::1]', '::1'].includes(location.hostname);
      if (inWorldApp || isIP) {
        const label = inWorldApp ? 'Upgrade in browser with Touch ID →' : 'Open on localhost to upgrade with Touch ID →';
        const link = mk('a', 'look-upgrade-link', label);
        const targetSearch = inWorldApp ? '?upgrade=1&world_open_browser=1' : '?upgrade=1';
        link.href = 'http://localhost' + (location.port ? ':' + location.port : '') + '/surface' + targetSearch;
        container.append(link);
      } else {
        if (Number(st.active_episodes || 0) > 0 && !prep) {
          const lbl = mk('label', 'look-upgrade-pause');
          const chk = document.createElement('input');
          chk.type = 'checkbox';
          chk.checked = Boolean(upgradeUIState.pause);
          chk.addEventListener('change', () => { upgradeUIState.pause = chk.checked; renderUpgradeBox(container); });
          lbl.append(chk, document.createTextNode(` Pause ${st.active_episodes} active episode(s)`));
          container.append(lbl);
        }
        const actions = mk('div', 'look-upgrade-actions');
        if (prep) {
          const btn = mk('button', 'look-upgrade-btn is-primary', upgradeUIState.busy ? 'Upgrading…' : 'Approve with Touch ID');
          btn.type = 'button';
          btn.disabled = upgradeUIState.busy;
          btn.addEventListener('click', () => confirmWorldUpgrade(container));
          actions.append(btn);
        } else {
          const btn = mk('button', 'look-upgrade-btn', upgradeUIState.busy ? 'Building…' : 'Build update');
          btn.type = 'button';
          btn.disabled = upgradeUIState.busy || (Number(st.active_episodes || 0) > 0 && !upgradeUIState.pause) || !st.passkey_ready;
          btn.addEventListener('click', () => prepareWorldUpgrade(container));
          actions.append(btn);
        }
        container.append(actions);
      }
    }
    if (upgradeUIState.message) {
      const msg = mk('div', 'look-upgrade-msg' + (upgradeUIState.tone ? ' is-' + upgradeUIState.tone : ''), upgradeUIState.message);
      container.append(msg);
    }
  }

  async function refreshUpgradeStatus(container) {
    try {
      const res = await fetch('/surface/upgrade-status.json', { credentials: 'omit', cache: 'no-store' });
      if (!res.ok) return;
      upgradeUIState.status = await res.json();
      renderUpgradeBox(container);
    } catch (_) {}
  }

  async function prepareWorldUpgrade(container) {
    upgradeUIState.busy = true;
    upgradeUIState.message = 'Building candidate binary…';
    upgradeUIState.tone = '';
    renderUpgradeBox(container);
    try {
      const res = await fetch('/surface/upgrade', {
        method: 'POST',
        credentials: 'omit',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ v: 1, action: 'prepare', pause: Boolean(upgradeUIState.pause) }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        upgradeUIState.prepared = null;
        upgradeUIState.message = data.reason || `Build failed (HTTP ${res.status})`;
        upgradeUIState.tone = 'err';
      } else {
        upgradeUIState.prepared = data;
        upgradeUIState.message = `Ready: ${(data.from_sha256 || '').replace('sha256:', '').slice(0, 8)} → ${(data.to_sha256 || '').replace('sha256:', '').slice(0, 8)}`;
        upgradeUIState.tone = 'ok';
      }
    } catch (err) {
      upgradeUIState.message = (err && err.message) ? err.message : 'Network error';
      upgradeUIState.tone = 'err';
    } finally {
      upgradeUIState.busy = false;
      renderUpgradeBox(container);
    }
  }

  async function confirmWorldUpgrade(container) {
    const prep = upgradeUIState.prepared;
    if (!prep) return;
    const groups = Array.isArray(prep.passkeys) ? prep.passkeys : [];
    const group = groups.find(g => g && g.origin === location.origin) || groups[0];
    if (!group || !Array.isArray(group.allow) || group.allow.length === 0) {
      upgradeUIState.message = 'No Passkey enrolled for ' + location.origin;
      upgradeUIState.tone = 'err';
      renderUpgradeBox(container);
      return;
    }
    upgradeUIState.busy = true;
    upgradeUIState.message = 'Waiting for Touch ID…';
    upgradeUIState.tone = '';
    renderUpgradeBox(container);
    try {
      const msg = new Uint8Array(90);
      msg.set(new TextEncoder().encode('world-approval/v1'), 0);
      msg.set(upgradeUnhex(prep.digest), 18);
      msg.set(upgradeUnhex(prep.challenge), 50);
      new DataView(msg.buffer).setBigUint64(82, BigInt(prep.expires_at));
      const hash = new Uint8Array(await crypto.subtle.digest('SHA-256', msg));
      const cred = await navigator.credentials.get({
        publicKey: {
          challenge: hash,
          rpId: location.hostname,
          allowCredentials: group.allow.map(a => ({ type: 'public-key', id: upgradeUnb64u(a) })),
          userVerification: 'required',
          timeout: 120000,
        },
      });
      if (!cred) throw new Error('Touch ID cancelled');
      const webauthn = {
        id: cred.id,
        rawId: upgradeB64u(cred.rawId),
        type: cred.type,
        response: {
          clientDataJSON: upgradeB64u(cred.response.clientDataJSON),
          authenticatorData: upgradeB64u(cred.response.authenticatorData),
          signature: upgradeB64u(cred.response.signature),
          userHandle: cred.response.userHandle ? upgradeB64u(cred.response.userHandle) : null,
        },
      };
      upgradeUIState.message = 'Swapping binary & restarting…';
      renderUpgradeBox(container);
      const res = await fetch('/surface/upgrade', {
        method: 'POST',
        credentials: 'omit',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ v: 1, action: 'confirm', challenge: prep.challenge, webauthn }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.reason || `Confirm failed (HTTP ${res.status})`);

      const wantSHA = prep.to_sha256;
      const deadline = Date.now() + 45000;
      const poll = async () => {
        if (Date.now() > deadline) {
          upgradeUIState.busy = false;
          upgradeUIState.prepared = null;
          upgradeUIState.message = 'Restart timed out — reload to check status';
          upgradeUIState.tone = 'err';
          renderUpgradeBox(container);
          return;
        }
        try {
          const hRes = await fetch('/v1/health', { credentials: 'omit', cache: 'no-store' });
          if (hRes.ok) {
            const h = await hRes.json();
            if (h && h.build && h.build.executable_sha256 === wantSHA) {
              upgradeUIState.message = 'Upgraded ✓ — reloading…';
              upgradeUIState.tone = 'ok';
              renderUpgradeBox(container);
              setTimeout(() => location.reload(), 400);
              return;
            }
          }
          const stRes = await fetch('/surface/upgrade-status.json', { credentials: 'omit', cache: 'no-store' });
          if (stRes.ok) {
            const st = await stRes.json();
            if (st && st.state === 'failed') {
              upgradeUIState.busy = false;
              upgradeUIState.prepared = null;
              upgradeUIState.message = st.error || 'Upgrade failed — check upgrade log';
              upgradeUIState.tone = 'err';
              renderUpgradeBox(container);
              return;
            }
          }
        } catch (_) {}
        setTimeout(poll, 1000);
      };
      setTimeout(poll, 1500);
    } catch (err) {
      upgradeUIState.busy = false;
      upgradeUIState.message = (err && err.message) ? err.message : 'Upgrade failed';
      upgradeUIState.tone = 'err';
      renderUpgradeBox(container);
    }
  }

  function renderLook() {
    const opt = (key, v, label) => `<button type="button" data-look="${key}:${v}" aria-pressed="${look[key] === v}">${label}</button>`;
    $('look').innerHTML = `<div class="look-row"><span class="look-label">Motion</span><div class="look-seg" role="group" aria-label="Motion" aria-describedby="look-motion-hint">${opt('motion', 'full', 'Full')}${opt('motion', 'reduced', 'Reduced')}</div></div>
      <p class="look-hint" id="look-motion-hint">Controls 3D camera flights, pan/zoom easing, and status pulses.</p>
      ${startViewHTML()}
      <div class="look-div" role="separator"></div>
      <div class="look-upgrade" id="look-upgrade"></div>`;
    const box = document.getElementById('look-upgrade');
    renderUpgradeBox(box);
    refreshUpgradeStatus(box);
  }
  function toggle(which) {
    const other = which === 'keys' ? 'look' : 'keys';
    $(other).hidden = true;
    $(which).hidden = !$(which).hidden;
    if (!$(which).hidden) (which === 'keys' ? renderKeys : renderLook)();
    $('keys-btn').setAttribute('aria-expanded', String(!$('keys').hidden));
    $('look-btn').setAttribute('aria-expanded', String(!$('look').hidden));
  }

  // ---------- Hover cards: the main way a human reads the timeline ----------
  function nodeCard(id) {
    if (isCluster(id)) {
      const d = DISP[id]; if (!d) return '';
      const ns = d.ids.map(k => N[k]).sort((a, b) => b.rank - a.rank), shared = ns.every(n => n.kind === 'shared');
      const t0 = ns[ns.length - 1].at, t1 = ns[0].at;
      const span = dayOf(t0) === dayOf(t1) ? `${dayOf(t0)} · ${hm(t0)}–${hm(t1)}` : `${exactOf(t0)} → ${exactOf(t1)}`;
      return `<div class="hc"><div class="hk">${ns.length} ${shared ? 'shared records' : 'work records'} · ${esc(span)}</div>` +
        ns.slice(0, 6).map(n => `<div class="hli">${glyphOfNode(n, 9)}<span>${esc(shortTitle(n.title, 64) || n.episode || n.label)}</span></div>`).join('') +
        `<div class="hid">${ns.length > 6 ? `+${ns.length - 6} more · ` : ''}click or zoom in to open them up</div></div>`;
    }
    const n = N[id]; if (!n) return '';
    const shared = n.kind === 'shared';
    const fileSummary = mergeFileSummary(n);
    const files = fileSummary ? `<div class="hm">${esc(fileSummary)}</div>` : '';
    const ids = [n.episode, n.pr ? '#' + n.pr : '', String(id).replace(/^.*:commit:/, '').slice(0, 7)].filter(Boolean).join(' · ');
    if (shared) {
      const from = (parents[id] || []).map(p => N[p]).find(p => p.kind === 'step');
      return `<div class="hc"><div class="hk">${glyphOfNode(n, 11)}${T.recordLabel(n)} · ${esc(nameOf(n.lane))} · ${esc(n.rel)}</div>
        ${n.title ? `<div class="ht">${esc(cleanTitle(n.title))}</div>` : ''}
        ${files}
        ${from && !isSharedKey(from.lane) ? `<div class="hm">from ${esc(nameOf(from.lane))}${from.episode ? ' · ' + esc(from.episode) : ''}</div>` : ''}
        <div class="hw">${esc(exactOf(n.at))}</div><div class="hid">${esc(ids)}</div></div>`;
    }
    if (n.kind === 'open') {
      const o = n.open || {}, base = o.baseOutsideWindow ? `base ${o.base || 'unrecorded'} is outside the retained window` : o.base ? 'built on ' + o.base : '';
      return `<div class="hc"><div class="hk">${glyphOfNode(n, 9)}${T.recordLabel(n)} · ${esc(nameOf(n.lane))} · ${esc(o.label)}</div>
        <div class="ht">${esc(n.title || n.episode)}</div>
        ${o.lastRun ? `<div class="hm">${esc(lastRunDetail(o.lastRun))}</div>` : ''}
        ${n.model ? `<div class="hm"><b>${esc(agentLine(n))}</b></div>` : ''}
        <div class="hm">${esc([o.branch, base, n.pr ? 'PR #' + n.pr : ''].filter(Boolean).join(' · '))}</div>
        <div class="hw">started ${esc(n.rel)}${o.ended ? ' · ended ' + esc(o.ended) : ''}</div><div class="hid">${esc(n.episode)}</div></div>`;
    }
    const s = summaryOf(n);
    const g = n.graders ? `${esc(n.graders)} graders · ${n.firstRoundPass ? 'first round ✓' : `${n.rounds} round${n.rounds === 1 ? '' : 's'}`}` : '';
    return `<div class="hc"><div class="hk">${glyphOfNode(n, 9)}${T.recordLabel(n)} · ${esc(nameOf(n.lane))}</div>
      <div class="ht">${esc(cleanTitle(n.title) || n.episode || n.label)}</div>
      ${s ? `<div class="hs">${esc(s)}</div>` : ''}
      ${files}
      ${n.model ? `<div class="hm"><b>${esc(agentLine(n))}</b>${g ? ' · ' + g : ''}${n.minutes != null ? ` · ${n.minutes} agent-min` : ''}</div>` : ''}
      ${n.badge ? `<div class="hm"><span class="nb inl">${n.badge}</span> ${n.badge === 1 ? 'decision' : 'decisions'} of yours</div>` : ''}
      ${n.sessionLive ? '<div class="hm">its episode\'s session is still live</div>' : ''}
      <div class="hw">${esc(n.rel)} · ${esc(exactOf(n.at))}</div><div class="hid">${esc(ids)}</div></div>`;
  }
  function tipHTML(spec) {
    const [kind, ...rest] = spec.split(':'), v = rest.join(':');
    if (kind === 'node') return T ? nodeCard(v) : '';
    if (kind === 'reads') {
      const r = READS.get(v); if (!r) return '';
      const n = r.files.reduce((a, f) => a + f.count, 0), s = N[r.fromId], title = (s && s.title) || r.title;
      const head = title ? `<div class="th">${esc(cleanTitle(title))}</div><div style="color:var(--sub);margin-bottom:6px">${esc(r.label)}${s ? ' · ' + esc(s.rel) : ''} · read ${r.files.length} file${r.files.length === 1 ? '' : 's'}, ${n} time${n === 1 ? '' : 's'}</div>`
        : `<div class="th">${esc(r.label)} <span style="font-weight:500;color:var(--sub)">· ${r.files.length} file${r.files.length === 1 ? '' : 's'}, ${n} read${n === 1 ? '' : 's'}</span></div>`;
      return head + r.files.map(f => `<div class="tf"><span>${esc(f.path)}</span><span class="c">×${f.count}</span></div>`).join('');
    }
    if (kind === 'goal') return LANES[v] ? `<div class="hc"><div class="hk">${esc(laneTitle(v))} · why it exists</div><div class="ht" style="font-weight:500">${esc(LANES[v].goal)}</div></div>` : '';
    if (kind === 'ms') {
      const ms = LANES[v] && LANES[v].milestones; if (!ms) return '';
      const rest2 = ms.names.filter(x => !ms.doneNames.includes(x) && x !== ms.inReview && x !== ms.next);
      return `<div class="hc"><div class="hk">${esc(nameOf(v))} · milestones</div><div class="hm"><b>Done</b> ${esc(ms.doneNames.join(', '))}</div><div class="hm"><b>In review</b> ${esc(ms.inReview)}</div><div class="hm"><b>Next</b> ${esc(ms.next)}${rest2.length ? ` · then ${esc(rest2.join(', '))}` : ''}</div></div>`;
    }
    if (kind === 'k') return `<div>${esc(v)}</div>`;
    if (kind === 'path') return `<div class="tf"><span>${esc(v)}</span></div>`;
    if (kind === 'src') return `<div>Source: ${esc(v)}</div>`;
    return '';
  }
  let dragging = false;
  document.addEventListener('pointerover', e => {
    const t = e.target.closest && e.target.closest('[data-tip]'), tip = $('tip');
    if (dragging || !t || !t.dataset.tip) { tip.hidden = true; return; }
    const html = tipHTML(t.dataset.tip); if (!html) { tip.hidden = true; return; }
    tip.innerHTML = html; tip.hidden = false;
    tip.classList.toggle('wide', /^(node|goal|ms):/.test(t.dataset.tip));
    const sr = $('stage').getBoundingClientRect(), r = t.getBoundingClientRect();
    const toRight = t.classList.contains('node') || t.classList.contains('rrow');
    let x = toRight ? r.right - sr.left + 10 : r.left - sr.left, y = toRight ? r.top - sr.top - 4 : r.bottom - sr.top + 6;
    // Measure from the origin: a tip left near the right edge would shrink to the room beside it.
    tip.style.left = tip.style.top = '0px';
    const tw = tip.offsetWidth, th = tip.offsetHeight;
    if (x + tw > sr.width - 8) x = toRight ? r.left - sr.left - tw - 8 : sr.width - 8 - tw;
    if (y + th > sr.height - 8) y = toRight ? sr.height - 8 - th : r.top - sr.top - th - 6;
    const at = clampTip(x, y, tw, th, sr.width, sr.height);
    tip.style.left = at.x + 'px'; tip.style.top = at.y + 'px';
  });

  // ---------- Events ----------
  function inspectTimelineNode(e) {
    const n = e.target.closest('#tl .node');
    if (n && T && st.d === 0 && !camera.active && !dragging) chooseTimelineNode(n.dataset.id);
  }
  $('stage').addEventListener('pointerover', inspectTimelineNode);
  $('stage').addEventListener('focusin', inspectTimelineNode);
  $('stage').addEventListener('pointerover', event => {
    if (event.pointerType !== 'touch') startFilePreview(event.target.closest('[data-file-path]'));
    if (event.pointerType === 'touch') return;
    const chip = event.target.closest('[data-app-chip]');
    if (chip && chip.dataset.appChip && chip.dataset.appChip !== '*') { showAppPop(chip.dataset.appChip); return; }
    const row = event.target.closest('[data-app-open]');
    if (row && row.dataset.appOpen) { showAppPop(row.dataset.appOpen, { besideList: true }); return; }
    const nodeEl = event.target.closest('#tl .node.app-node.pub');
    if (nodeEl && N[nodeEl.dataset.id]?.app && !N[nodeEl.dataset.id]?.appRun) { showAppPop(N[nodeEl.dataset.id].app); return; }
    if (event.target.closest('[data-app-pop]')) clearAppHoverTimer();
  });
  $('stage').addEventListener('pointerout', event => {
    if (filePreview?.button.contains(event.target)) leaveFilePreview(event.relatedTarget);
    if (event.pointerType === 'touch') return;
    const fromApp = event.target.closest('[data-app-chip], [data-app-open], #tl .node.app-node.pub, [data-app-pop]');
    if (!fromApp) return;
    const to = event.relatedTarget;
    if (to && typeof to.closest === 'function' && to.closest('[data-app-chip], [data-app-open], #tl .node.app-node.pub, [data-app-pop]')) return;
    const listOpen = !document.querySelector('[data-app-pop="*"]')?.hidden;
    scheduleHideAppPops({ keepList: listOpen });
  });
  $('stage').addEventListener('focusin', event => {
    startFilePreview(event.target.closest('[data-file-path]'));
    const chip = event.target.closest('[data-app-chip]');
    if (chip && chip.dataset.appChip && chip.dataset.appChip !== '*') { showAppPop(chip.dataset.appChip); return; }
    const row = event.target.closest('[data-app-open]');
    if (row && row.dataset.appOpen) { showAppPop(row.dataset.appOpen, { besideList: true }); return; }
    const nodeEl = event.target.closest('#tl .node.app-node.pub');
    if (nodeEl && N[nodeEl.dataset.id]?.app && !N[nodeEl.dataset.id]?.appRun) { showAppPop(N[nodeEl.dataset.id].app); }
  });
  function filterNodeFiles(event) {
    const filter = event.target.closest('[data-file-filter], [data-file-kind]');
    if (filter) applyFileFilters(filter.closest('.node-files-tab'));
    const convSearch = event.target.closest('[data-conv-search]');
    if (convSearch) applyConvFilters(convSearch.closest('[data-node-panel="conversation"]'));
  }
  $('stage').addEventListener('input', filterNodeFiles);
  $('stage').addEventListener('change', filterNodeFiles);
  $('stage').addEventListener('focusout', event => {
    const button = filePreview?.button;
    if (button?.contains(event.target) && !button.contains(event.relatedTarget)) dismissFilePreview();
  });
  $('stage').addEventListener('scroll', placeFilePreview, true);
  window.addEventListener('resize', placeFilePreview);
  let suppressClick = false;
  $('stage').addEventListener('click', e => {
    if (e.target.closest?.('#app-mode-host')) return;
    if (suppressClick) { suppressClick = false; e.stopPropagation(); return; }
    if (e.target.closest('#phone-back')) return selectedFile ? closeFile() : out();
    if (e.target.closest('#phone-earlier')) return openRail(railIdx() - 1);
    if (e.target.closest('#phone-later')) return openRail(railIdx() + 1);
    if (e.target.closest('#phone-activity')) {
      cameraURL('/surface#activity', false);
      return focusActivity();
    }
    if (e.target.closest('#activity-back')) {
      cameraURL('/surface', false);
      $('L0').scrollTop = 0;
      return $('phone-activity').focus({preventScroll:true});
    }
    const n = e.target.closest('#tl .node');
    if (n) return open(n.dataset.id);
    const afs = e.target.closest('[data-apps-fullscreen]');
    if (afs) {
      e.stopPropagation();
      setAppFullScreen(!appFullScreen);
      return;
    }
    const aback = e.target.closest('[data-apps-back]');
    if (aback) {
      e.stopPropagation();
      const opener = activeBuiltinOpener;
      openAppsView({ navigate: true, dedicatedAssistant: false });
      if (opener && opener.isConnected) opener.focus({ preventScroll: true });
      return;
    }
    const lapp = e.target.closest('[data-launcher-app]');
    if (lapp) {
      e.stopPropagation();
      hideAppPops();
      const slug = lapp.dataset.launcherApp || '';
      if (slug === 'assistant') return openAppsView({ navigate: true, dedicatedAssistant: true });
      return openBuiltinApp(slug, { navigate: true, openerEl: lapp });
    }
    const rrun = e.target.closest('[data-recent-run-id]');
    if (rrun) {
      e.stopPropagation();
      hideAppPops();
      const appSlug = rrun.dataset.recentApp || '';
      const runId = rrun.dataset.recentRunId || '';
      const matchedRun = RECENT_APP_RUNS.find(r => r && r.id === runId) || null;
      if (appSlug === 'assistant') return openAppsView({ navigate: true, dedicatedAssistant: true });
      if (builtinAppBySlug(appSlug)) return openBuiltinApp(appSlug, { navigate: true, openerEl: rrun, selectRun: matchedRun });
      if (appSlug) return openAppPreview(appSlug, rrun);
      return;
    }
    const af = e.target.closest('[data-apps-filter]');
    if (af) { e.stopPropagation(); appsFilter = af.dataset.appsFilter || 'all'; renderAppsSpace(); return; }
    const aln = e.target.closest('[data-apps-launch-new]');
    if (aln) { e.stopPropagation(); window.WorldComposer?.open?.({ mode: 'app' }); return; }
    const al = e.target.closest('[data-app-launch]');
    if (al) { e.stopPropagation(); window.WorldComposer?.openApp?.(al.dataset.appLaunch); return; }
    const oa = e.target.closest('[data-open-apps]');
    if (oa) { e.stopPropagation(); hideAppPops(); return openAppsView({ navigate: true }); }
    const ap = e.target.closest('[data-app-preview]');
    if (ap) { e.stopPropagation(); hideAppPops(); return openAppPreview(ap.dataset.appPreview, ap); }
    const ar = e.target.closest('[data-app-run]');
    if (ar) { e.stopPropagation(); hideAppPops(); return open(ar.dataset.appRun); }
    const acard = e.target.closest('[data-app-card]');
    if (acard) { e.stopPropagation(); hideAppPops(); return openAppPreview(acard.dataset.appCard, acard); }
    const ac = e.target.closest('[data-app-chip], [data-app-open]');
    if (ac) {
      const name = ac.dataset.appChip || ac.dataset.appOpen;
      if (name === '*') {
        clearAppHoverTimer();
        const listPop = document.querySelector('[data-app-pop="*"]');
        const openNow = listPop ? listPop.hidden : false;
        hideAppPops();
        if (listPop && openNow) {
          listPop.hidden = false;
          ac.setAttribute('aria-expanded', 'true');
        }
        return;
      }
      hideAppPops();
      return openAppPreview(name, ac);
    }
    if (!e.target.closest('[data-app-pop]')) hideAppPops();
    const qb = e.target.closest('[data-quiet]');
    if (qb) { const l = [...document.querySelectorAll('[data-quiet-list]')].find(x => x.dataset.quietList === qb.dataset.quiet); if (l) { l.hidden = !l.hidden; qb.setAttribute('aria-expanded', String(!l.hidden)); } return; }
    if (e.target.closest('#decided-all')) { decidedAll = !decidedAll; return repaintNow(); }
    const decEp = e.target.closest('[data-decided-episode]');
    if (decEp) { e.stopPropagation(); return jumpToDecidedEpisode(decEp.dataset.decidedEpisode); }
    const fixRef = e.target.closest('[data-fix-refused-repo]');
    if (fixRef) {
      e.stopPropagation();
      const repoId = fixRef.dataset.fixRefusedRepo || '';
      const cause = fixRef.dataset.fixRefusedCause || 'refused';
      window.WorldComposer?.open?.({
        mode: 'preset',
        task: `Diagnose and fix refused surface-follow repo ${repoId}: ${cause}`,
      });
      return;
    }
    if (e.target.closest('#decisions-btn')) { e.stopPropagation(); return jumpToDecisionNode(); }
    if (e.target.closest('#rail-toggle')) { e.stopPropagation(); return setRailCollapsed(!railCollapsed); }
    const legBtn = e.target.closest('#legend-btn');
    if (legBtn) {
      e.stopPropagation();
      const pop = $('legend-pop');
      if (pop) {
        pop.hidden = !pop.hidden;
        legBtn.setAttribute('aria-expanded', String(!pop.hidden));
      }
      return;
    }
    if (!e.target.closest('.legend-wrap')) {
      const pop = $('legend-pop'), lb = $('legend-btn');
      if (pop && !pop.hidden) { pop.hidden = true; lb?.setAttribute('aria-expanded', 'false'); }
    }
    if (e.target.closest('#notify-me')) return askNotify();
    const lab = e.target.closest('.lhead');
    if (lab) { const key = lab.dataset.lane, s = lastState(key); return s ? (LANES[key]?.apps ? open(s.id) : openState(key, s.id)) : say(`${nameOf(key)} has no states yet`); }
    if (e.target.closest('#now-b')) return goNow();
    if (e.target.closest('#pg-back')) return panTo(view.L - PW * 0.8);
    if (e.target.closest('#pg-fwd')) return panTo(view.L + PW * 0.8);
    if (e.target.closest('#z-in')) return zoomStep(-1);
    if (e.target.closest('#z-out')) return zoomStep(1);
    const rr = e.target.closest('.rrow'); if (rr) return openRail(+rr.dataset.k);
    const bar = e.target.closest('.strip');
    if (bar) return openState(bar.dataset.lane, bar.dataset.id);
    if (e.target.closest('[data-file-summary]')) return closeFile();
    const file = e.target.closest('[data-file-path]');
    if (file) return openFile(file);
    const ch = e.target.closest('[data-go]');
    if (ch) {
      const id = ch.dataset.go, k = RAIL.findIndex(r => r.id === id);
      if (st.d === 1 && F && id === F.id) return;
      if (ch.closest('#head-status-detail') && N[id]) return open(id);
      const to = T && T.aliasOf[id] ? T.aliasOf[id] : id;
      return k >= 0 ? openRail(k) : N[to] ? openState(N[to].lane, to) : say(`${ch.textContent.trim() || id.slice(0, 7)} is outside the timeline`);
    }
  }, true);

  // Drag to pan (the plot), drag/click the overview window.
  let drag = null;
  $('stage').addEventListener('pointerdown', e => {
    if (appModeHost || !T || st.d !== 0 || camera.active || appsViewActive() || schedulesViewActive() || e.button !== 0) return;
    const plot = e.target.closest('#plot'), mini = e.target.closest('#mini');
    if (!plot && !mini) return;
    cancelAnimationFrame(anim);
    if (mini) {
      const r = $('mini').getBoundingClientRect(), mx = (e.clientX - r.left) / scale, mw = $('mwin');
      const wl = parseFloat(mw.style.left), ww = parseFloat(mw.style.width);
      if (mx < wl || mx > wl + ww) {   // click outside the window: jump there, then keep dragging
        const f = fOfMX(mx); panTo(posF(f) - PW / 2);
        drag = { kind: 'mini', x0: e.clientX, f0: fOfMX(mx), grab: 0.5, moved: true, jumped: true };
      } else drag = { kind: 'mini', x0: e.clientX, f0: null, grabL: wl, moved: false };
    } else drag = { kind: 'plot', x0: e.clientX, L0: view.L, moved: false };
    drag.pid = e.pointerId;
    if (mini) $('stage').setPointerCapture(e.pointerId);
  });
  $('stage').addEventListener('pointermove', e => {
    if (!drag) return;
    const dx = (e.clientX - drag.x0) / scale;
    if (!drag.moved && Math.abs(dx) < 4) return;
    if (!drag.moved) { try { $('stage').setPointerCapture(drag.pid); } catch (_) {} }
    drag.moved = true; dragging = true; $('tip').hidden = true;
    if (drag.kind === 'plot') { view.L = drag.L0 - dx; applyView(); $('plot').classList.add('grab'); }
    else if (drag.jumped) { const f = fOfMX(MX(drag.f0) + dx); cancelAnimationFrame(anim); view.L = posF(f) - PW / 2; applyView(); }
    else { const f = fOfMX(drag.grabL + dx); cancelAnimationFrame(anim); view.L = posF(f); applyView(); }
  });
  const endDrag = () => { if (drag && drag.moved && drag.kind === 'plot') suppressClick = true; drag = null; dragging = false; const p = $('plot'); if (p) p.classList.remove('grab'); setTimeout(() => { suppressClick = false; }, 0); };
  $('stage').addEventListener('pointerup', endDrag);
  $('stage').addEventListener('pointercancel', endDrag);

  // Scroll / trackpad: sideways (or plain wheel) pans; ⌘/Ctrl-wheel and pinch zoom around the pointer.
  let wq = null;
  $('stage').addEventListener('wheel', e => {
    if (appModeHost || !T || camera.active || appsViewActive() || setupViewActive() || schedulesViewActive() || st.d !== 0 || narrow.matches) return;
    e.preventDefault();
    const r = $('tl').getBoundingClientRect(), ax = Math.max(PL, Math.min(PR, (e.clientX - r.left) / scale));
    const unit = e.deltaMode === 1 ? 16 : 1;
    if (e.ctrlKey || e.metaKey) {
      const du = e.deltaY * unit * (e.ctrlKey && !e.metaKey && Math.abs(e.deltaY) < 50 ? 0.012 : 0.004);
      wq = wq || { du: 0, ax }; wq.du += du; wq.ax = ax;
    } else {
      const d = (Math.abs(e.deltaX) > Math.abs(e.deltaY) ? e.deltaX : e.deltaY) * unit / scale;
      wq = wq || { du: 0, ax }; wq.dL = (wq.dL || 0) + d;
    }
    if (!wq.raf) wq.raf = requestAnimationFrame(() => {
      const q = wq; wq = null;
      cancelAnimationFrame(anim); cancelAnimationFrame(zanim);
      if (q.du) setZoom(view.u + q.du, q.ax);
      if (q.dL) { view.L += q.dL; applyView(); }
    });
  }, { passive: false });

  // The brand is the way home: in a brane it does what Esc does, on the timeline it goes to Now.
  // A modified or middle click keeps the link's own default (/surface in a new tab or window).
  $('home').addEventListener('click', e => {
    if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    if (appModeHost) { closeAppPreview({ navigate: false }); chooseAngle(false); return; }
    if (reviewViewActive()) { closeReviewView({ navigate: false }); chooseAngle(false); return; }
    if (st.d === 1) out(); else if (camera.active || appsViewActive() || setupViewActive() || schedulesViewActive()) chooseAngle(false); else if (T) goNow();
  });
  for (const [id, heads] of [['head-angle',true],['timeline-angle',false]]) {
    $(id).addEventListener('click', event => {
      if (event.button || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
      event.preventDefault();
      if (appModeHost) closeAppPreview({ navigate: false });
      chooseAngle(heads, {keyboard:event.detail === 0});
    });
  }
  $('apps-angle')?.addEventListener('click', event => {
    if (event.button || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    if (appModeHost) closeAppPreview({ navigate: false });
    openAppsView({keyboard:event.detail === 0, dedicatedAssistant:false});
  });
  $('schedules-angle')?.addEventListener('click', event => {
    if (event.button || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    if (appModeHost) closeAppPreview({ navigate: false });
    openSchedulesView({keyboard:event.detail === 0});
  });
  $('assistant-angle')?.addEventListener('click', event => {
    if (event.button || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    if (appModeHost) closeAppPreview({ navigate: false });
    openAppsView({keyboard:event.detail === 0, dedicatedAssistant:true});
  });
  $('apps-space')?.addEventListener('input', event => {
    if (event.target && event.target.id === 'os-launcher-search') {
      appsLauncherQuery = event.target.value || '';
      renderAppsSpace();
    }
  });
  $('apps-space')?.addEventListener('keydown', event => {
    if (event.key !== 'Enter' && event.key !== ' ') return;
    const card = event.target?.closest?.('[data-app-card]');
    if (!card || event.target !== card) return;
    event.preventDefault();
    event.stopPropagation();
    openAppPreview(card.dataset.appCard, card);
  });
  $('br').addEventListener('click', event => {
    const tab = event.target.closest('[data-node-tab]');
    if (tab) return selectNodeTab(tab.dataset.nodeTab);
    const jump = event.target.closest('[data-jump-tab]');
    if (jump) return selectNodeTab(jump.dataset.jumpTab);
    const liveActor = event.target.closest('[data-live-actor]');
    if (liveActor) {
      event.stopPropagation();
      liveActorFilter = liveActor.dataset.liveActor || '';
      const panel = liveActor.closest('[data-node-panel="live"]');
      if (panel) {
        for (const b of panel.querySelectorAll('[data-live-actor]')) b.setAttribute('aria-pressed', String(b === liveActor));
        applyLiveActorFilter(panel);
      }
      return;
    }
    const liveAuto = event.target.closest('[data-live-autofollow]');
    if (liveAuto) {
      event.stopPropagation();
      liveAutoFollow = !liveAutoFollow;
      liveAuto.setAttribute('aria-pressed', String(liveAutoFollow));
      liveAuto.textContent = liveAutoFollow ? '● Auto-follow' : 'Auto-follow off';
      syncLiveFeedTimer();
      return;
    }
    const liveRef = event.target.closest('[data-live-refresh]');
    if (liveRef) {
      event.stopPropagation();
      if (episodeLive) episodeLive.checked = 0;
      loadEpisodeLive($('front'), true);
      return;
    }
    const convOrd = event.target.closest('[data-conv-order]');
    if (convOrd) {
      event.stopPropagation();
      convNewestFirst = convOrd.dataset.convOrder !== 'oldest';
      repaintConversationDOM($('front'));
      return;
    }
    const convRole = event.target.closest('[data-conv-role]');
    if (convRole) {
      event.stopPropagation();
      const panel = convRole.closest('[data-node-panel="conversation"]');
      if (panel) {
        for (const b of panel.querySelectorAll('[data-conv-role]')) b.setAttribute('aria-pressed', String(b === convRole));
        applyConvFilters(panel);
      }
      return;
    }
    const convScroll = event.target.closest('[data-conv-scroll]');
    if (convScroll) {
      event.stopPropagation();
      const scroller = $('front')?.querySelector('.stack-body');
      if (scroller) scroller.scrollTo({ top: scroller.scrollTop > 120 ? 0 : scroller.scrollHeight, behavior: 'smooth' });
      return;
    }
    const convRef = event.target.closest('[data-conv-refresh]');
    if (convRef) {
      event.stopPropagation();
      if (episodeConv) episodeConv.checked = 0;
      loadEpisodeConversation($('front'), true);
      return;
    }
    const verbBtn = event.target.closest('[data-verb]');
    if (verbBtn) {
      event.stopPropagation();
      return go(verbBtn.dataset.verb);
    }
    const copyBtn = event.target.closest('[data-copy-cli]');
    if (copyBtn) {
      event.stopPropagation();
      navigator.clipboard?.writeText?.(copyBtn.dataset.copyCli)?.then(() => say('Copied CLI command'));
    }
  });
  $('br').addEventListener('submit', event => {
    const form = event.target.closest('[data-live-form]');
    if (!form) return;
    event.preventDefault();
    event.stopPropagation();
    submitEpisodeLiveNote(form);
  });
  $('br').addEventListener('keydown', event => {
    const liveInput = event.target.closest('[data-live-input]');
    if (liveInput && (event.metaKey || event.ctrlKey) && event.key === 'Enter') {
      event.preventDefault();
      event.stopPropagation();
      const form = liveInput.closest('[data-live-form]');
      if (form) submitEpisodeLiveNote(form);
      return;
    }
    const tab = event.target.closest('[data-node-tab]');
    if (!tab) return;
    if (event.key === 'Enter' || event.key === ' ') { event.stopPropagation(); return; }
    const tabs = Array.from(tab.parentElement.querySelectorAll('[data-node-tab]'));
    const index = tabs.indexOf(tab);
    const next = {Home:0, End:tabs.length - 1, ArrowLeft:(index + tabs.length - 1) % tabs.length, ArrowRight:(index + 1) % tabs.length}[event.key];
    if (next == null) return;
    event.stopPropagation();
    event.preventDefault();
    selectNodeTab(tabs[next].dataset.nodeTab);
    tabs[next].focus({preventScroll:true});
  });
  $('review-space')?.addEventListener('click', event => {
    const backBtn = event.target.closest('[data-review-back]');
    if (backBtn) {
      event.preventDefault();
      closeReviewView({ navigate: true });
      return;
    }
    const tabBtn = event.target.closest('[data-review-tab]');
    if (tabBtn) {
      event.preventDefault();
      const nextTab = tabBtn.dataset.reviewTab;
      if (nextTab && nextTab !== reviewState.tab) {
        reviewState.tab = nextTab;
        renderReviewSpace();
      }
      return;
    }
    const copyLinkBtn = event.target.closest('[data-review-copy-link]');
    if (copyLinkBtn) {
      event.preventDefault();
      const rel = copyLinkBtn.dataset.reviewCopyLink || reviewHashURL(reviewState.episodeId);
      const full = (location.origin && location.origin !== 'null' ? location.origin : '') + rel;
      navigator.clipboard?.writeText?.(full)?.then(() => say('Copied review link'));
      return;
    }
    const refreshEvidenceBtn = event.target.closest('[data-review-refresh-evidence]');
    if (refreshEvidenceBtn) {
      event.preventDefault();
      if (reviewState.episodeId) openReviewView(reviewState.episodeId, { navigate: false });
      return;
    }
    const toggleFollowBtn = event.target.closest('[data-review-followup-toggle]');
    if (toggleFollowBtn) {
      event.preventDefault();
      reviewState.followUpOpen = true;
      reviewState.followUpStatus = '';
      reviewState.followUpStatusKind = '';
      mountReviewEvidenceDOM($('review-space'));
      $('review-space')?.querySelector('[data-review-followup-input]')?.focus?.();
      return;
    }
    const cancelFollowBtn = event.target.closest('[data-review-followup-cancel]');
    if (cancelFollowBtn) {
      event.preventDefault();
      reviewState.followUpOpen = false;
      mountReviewEvidenceDOM($('review-space'));
      return;
    }
    const enableNotifyBtn = event.target.closest('[data-review-enable-notify]');
    if (enableNotifyBtn) {
      event.preventDefault();
      askNotify();
      return;
    }
    const inlineConfirmBtn = event.target.closest('[data-review-inline-confirm]');
    if (inlineConfirmBtn && !inlineConfirmBtn.disabled) {
      event.preventDefault();
      confirmFinishInlineWithPasskey(inlineConfirmBtn.dataset.reviewInlineConfirm, inlineConfirmBtn);
      return;
    }
    const verbBtn = event.target.closest('[data-verb]');
    if (verbBtn && !verbBtn.disabled) {
      event.preventDefault();
      return go(verbBtn.dataset.verb);
    }
  });
  $('review-space')?.addEventListener('input', event => {
    const inp = event.target.closest('[data-review-followup-input]');
    if (inp) reviewState.followUpDraft = inp.value;
  });
  $('review-space')?.addEventListener('change', event => {
    const refCb = event.target.closest('[data-review-ev-ref]');
    if (refCb) {
      const id = refCb.getAttribute('data-review-ev-ref') || '';
      if (id) {
        if (refCb.checked) reviewState.followUpRefs.add(id);
        else reviewState.followUpRefs.delete(id);
      }
      return;
    }
    const resumeCb = event.target.closest('[data-review-followup-resume]');
    if (resumeCb) reviewState.followUpResume = Boolean(resumeCb.checked);
  });
  $('review-space')?.addEventListener('keydown', event => {
    const inp = event.target.closest('[data-review-followup-input]');
    if (inp && (event.metaKey || event.ctrlKey) && event.key === 'Enter') {
      event.preventDefault();
      event.stopPropagation();
      const form = inp.closest('[data-review-followup-form]');
      if (form) submitReviewFollowUp(form);
    }
  });
  $('review-space')?.addEventListener('submit', event => {
    const form = event.target.closest('[data-review-followup-form]');
    if (!form) return;
    event.preventDefault();
    event.stopPropagation();
    submitReviewFollowUp(form);
  });

  // Row 295 M3: submit a structured "Request changes" follow-up turn to POST /surface/review-followup
  // with credentials: 'omit' and referenced verified evidence items.
  async function submitReviewFollowUp(form) {
    if (reviewState.followUpBusy || !reviewState.episodeId) return;
    const inp = form?.querySelector('[data-review-followup-input]');
    if (inp) reviewState.followUpDraft = inp.value;
    const resumeCb = form?.querySelector('[data-review-followup-resume]');
    const wantResume = resumeCb ? Boolean(resumeCb.checked) : false;
    const built = buildReviewFollowUpPayload({
      episode: reviewState.episodeId,
      message: reviewState.followUpDraft,
      selectedRefIds: reviewState.followUpRefs,
      evidence: reviewState.evidence,
      resume: wantResume,
    });
    if (built.error) {
      reviewState.followUpStatus = built.error === 'empty_message'
        ? 'Describe the requested changes before sending.'
        : `Refused locally (${built.error}).`;
      reviewState.followUpStatusKind = 'err';
      mountReviewEvidenceDOM($('review-space'));
      $('review-space')?.querySelector('[data-review-followup-input]')?.focus?.();
      return;
    }
    reviewState.followUpBusy = true;
    reviewState.followUpStatus = wantResume ? 'Recording change request & resuming episode…' : 'Recording change request…';
    reviewState.followUpStatusKind = 'busy';
    mountReviewEvidenceDOM($('review-space'));
    try {
      const res = await fetch('/surface/review-followup', {
        method: 'POST',
        credentials: 'omit',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify(built.payload),
      });
      const body = await res.json().catch(() => null);
      if (!res.ok) {
        reviewState.followUpBusy = false;
        reviewState.followUpStatus = body?.reason || `Change request refused (HTTP ${res.status}).`;
        reviewState.followUpStatusKind = 'err';
        mountReviewEvidenceDOM($('review-space'));
        return;
      }
      reviewState.followUpBusy = false;
      reviewState.followUpOpen = false;
      reviewState.followUpDraft = '';
      reviewState.followUpRefs = new Set();
      const shortRef = shortEvidenceDigest(body?.noteRef || '');
      reviewState.followUpStatus = body?.mode === 'note_and_resume'
        ? `Changes requested & follow-up run started${body.launchId ? ` (${body.launchId})` : ''}.`
        : `Change request recorded on episode${shortRef ? ` (${shortRef})` : ''}.`;
      reviewState.followUpStatusKind = 'ok';
      say(reviewState.followUpStatus);
      mountReviewEvidenceDOM($('review-space'));
      const liveURL = episodeLivePath(reviewState.episodeId);
      if (liveURL) {
        fetch(liveURL, { cache: 'no-store', credentials: 'omit', headers: { Accept: 'application/json' } })
          .then(r => r.ok ? r.json() : null)
          .then(d => {
            if (d?.schema === 'world/surface-episode-live/v1') reviewState.liveData = d;
          })
          .catch(() => {});
      }
    } catch (_) {
      reviewState.followUpBusy = false;
      reviewState.followUpStatus = 'Could not reach the World daemon to send this change request.';
      reviewState.followUpStatusKind = 'err';
      mountReviewEvidenceDOM($('review-space'));
    }
  }

  // Row 295 M2: inline WebAuthn Passkey confirmation directly inside #review/<id>
  // using the exact 86-byte world-verb/v1 message and /surface/confirm/<id> contract.
  async function confirmFinishInlineWithPasskey(confirmId, triggerBtn) {
    const space = $('review-space');
    const statusEl = space?.querySelector('[data-review-inline-status]');
    const setNote = (msg) => {
      if (statusEl) statusEl.textContent = msg;
      say(msg);
    };
    const b64u = (buf) => {
      let s = '';
      for (const b of new Uint8Array(buf)) s += String.fromCharCode(b);
      return btoa(s).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
    };
    const unb64u = (s) => Uint8Array.from(atob(String(s).replace(/-/g, '+').replace(/_/g, '/')), c => c.charCodeAt(0));
    const unhex = (s) => (typeof s === 'string' && /^[0-9a-f]{64}$/.test(s) ? Uint8Array.from(s.match(/../g), x => parseInt(x, 16)) : null);
    const hex = (b) => Array.from(b, x => x.toString(16).padStart(2, '0')).join('');

    if (!navigator.credentials?.get || !crypto?.subtle?.digest) {
      location.assign('/surface/confirm/' + encodeURIComponent(confirmId));
      return;
    }
    if (triggerBtn) triggerBtn.disabled = true;
    setNote('Loading confirmation digest…');
    try {
      const res = await fetch('/surface/confirmations/' + encodeURIComponent(confirmId), {
        cache: 'no-store', credentials: 'omit', headers: { Accept: 'application/json' },
      });
      const s = await res.json().catch(() => null);
      if (!res.ok || !s || s.state !== 'pending') {
        setNote(s?.state ? `Request is ${s.state}. Refreshing…` : 'Confirmation unavailable; opening standalone card…');
        if (reviewState.episodeId) openReviewView(reviewState.episodeId, { navigate: false });
        return;
      }
      const reqBytes = unb64u(s.request);
      const digest = new Uint8Array(await crypto.subtle.digest('SHA-256', reqBytes));
      if (hex(digest) !== s.digest) {
        setNote('Digest mismatch — refused locally.');
        if (triggerBtn) triggerBtn.disabled = false;
        return;
      }
      // Row 295 M2 anti-TOCTOU guard: re-verify live evidence digest & HEAD before Passkey prompt.
      if (reviewState.episodeId && reviewState.pinnedEvidence) {
        setNote('Verifying evidence freshness…');
        const evRes = await fetch(approvalEvidencePath(reviewState.episodeId), {
          cache: 'no-store', credentials: 'omit', headers: { Accept: 'application/json' },
        }).catch(() => null);
        const liveEv = evRes && evRes.ok ? await evRes.json().catch(() => null) : null;
        let boundDigest = '';
        try {
          const parsedReq = JSON.parse(new TextDecoder().decode(reqBytes));
          if (typeof parsedReq?.evidence_digest === 'string') boundDigest = parsedReq.evidence_digest;
        } catch (_) {}
        const freshness = evaluateEvidenceFreshness(reviewState.pinnedEvidence, liveEv);
        const gate = evaluateApprovalGate(reviewState.pinnedEvidence, liveEv, boundDigest);
        if (gate !== 'allow') {
          reviewState.staleReason = gate === 'digest_mismatch' ? 'digest_mismatch' : freshness;
          mountReviewEvidenceDOM(space);
          setNote('Evidence changed since review — refresh and inspect updated evidence before signing.');
          return;
        }
      }
      const challenge = unhex(s.challenge);
      const group = (s.passkeys || []).find(g => g.origin === location.origin) || null;
      if (!challenge || !group) {
        location.assign('/surface/confirm/' + encodeURIComponent(confirmId));
        return;
      }
      const msg = new Uint8Array(86);
      msg.set(new TextEncoder().encode('world-verb/v1'), 0);
      msg.set(digest, 14);
      msg.set(challenge, 46);
      new DataView(msg.buffer).setBigUint64(78, BigInt(s.expires));
      const hash = new Uint8Array(await crypto.subtle.digest('SHA-256', msg));

      setNote('Waiting for Passkey / TouchID…');
      const cred = await navigator.credentials.get({
        publicKey: {
          challenge: hash,
          rpId: group.rp,
          allowCredentials: (group.allow || []).map(a => ({ type: 'public-key', id: unb64u(a) })),
          userVerification: 'required',
          timeout: 240000,
        },
      });
      const webauthn = {
        id: cred.id,
        rawId: b64u(cred.rawId),
        type: cred.type,
        response: {
          clientDataJSON: b64u(cred.response.clientDataJSON),
          authenticatorData: b64u(cred.response.authenticatorData),
          signature: b64u(cred.response.signature),
          userHandle: cred.response.userHandle ? b64u(cred.response.userHandle) : null,
        },
      };
      setNote('Submitting Passkey approval…');
      const post = await fetch('/surface/confirm/' + encodeURIComponent(confirmId), {
        method: 'POST',
        cache: 'no-store',
        credentials: 'omit',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify({ v: 1, digest: s.digest, webauthn }),
      });
      const b = await post.json().catch(() => ({}));
      if (post.ok && b.confirmed === true) {
        setNote(`Approved by ${b.approvedBy} — opening PR…`);
        if (reviewState.episodeId) {
          setTimeout(() => openReviewView(reviewState.episodeId, { navigate: false }), 1500);
        }
      } else {
        setNote(`Not confirmed (${post.status}): ${b.reason || b.error || 'refused'}`);
        if (triggerBtn) triggerBtn.disabled = false;
      }
    } catch (e) {
      setNote(`Passkey cancelled or failed (${e?.name || 'error'}).`);
      if (triggerBtn) triggerBtn.disabled = false;
    }
  }
  document.addEventListener('click', event => {
    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    const revEl = event.target?.closest?.('[data-review-episode]');
    if (!revEl) return;
    const ep = revEl.dataset.reviewEpisode || '';
    if (!ep) return;
    event.preventDefault();
    event.stopPropagation();
    openReviewView(ep, { navigate: true });
  });
  function syncLocationFromHistory() {
    const q = parseAppQuery(location.search);
    const appName = parseDirectAppHash(location.hash);
    const reviewEp = parseReviewHash(location.hash);
    if (q?.brane) {
      if (appModeHost) closeAppPreview({ navigate: false });
      if (reviewViewActive()) closeReviewView({ navigate: false });
      closeBuiltinApp({ restoreFocus: false });
      const place = tabLocation(); fromHeads = place.heads; openState(q.brane, q.at, false, place.tab);
    } else if (location.hash === '#setup') {
      if (!setupViewActive()) openSetupView({ navigate: false });
    } else if (location.hash === '#schedules') {
      if (!schedulesViewActive()) openSchedulesView({ navigate: false });
    } else if (reviewEp) {
      closeBuiltinApp({ restoreFocus: false });
      if (!reviewViewActive() || reviewState.episodeId !== reviewEp) {
        openReviewView(reviewEp, { navigate: false });
      }
    } else if (appName) {
      if (reviewViewActive()) closeReviewView({ navigate: false });
      if (builtinAppBySlug(appName)) {
        if (appName === 'assistant') {
          openAppsView({ navigate: false, dedicatedAssistant: true });
        } else if (activeBuiltinApp !== appName || !appsViewActive() || st.d === 1) {
          openBuiltinApp(appName, { navigate: false });
        }
      } else {
        closeBuiltinApp({ restoreFocus: false });
        if (!appsViewActive() || st.d === 1) openAppsView({ navigate: false });
        if (!appModeHost || appModeAppName !== appName) {
          openAppPreview(appName, null, { navigate: false });
        }
      }
    } else if (location.hash === '#apps' || location.hash === '#assistant') {
      const isAssistant = location.hash === '#assistant';
      if (appModeHost) closeAppPreview({ navigate: false });
      if (reviewViewActive()) closeReviewView({ navigate: false });
      closeBuiltinApp({ restoreFocus: false });
      if (!appsViewActive() || st.d === 1) openAppsView({ navigate: false, dedicatedAssistant: isAssistant });
      else {
        const space = $('apps-space');
        if (space) space.classList.toggle('is-assistant-dedicated', isAssistant);
        markAngle(isAssistant ? 'assistant' : 'apps');
        if (!isAssistant) loadRecentAppRuns();
      }
    } else {
      if (appModeHost) closeAppPreview({ navigate: false });
      if (reviewViewActive()) closeReviewView({ navigate: false });
      closeBuiltinApp({ restoreFocus: false });
      const activity = location.hash === '#activity' || location.hash === '#heads/activity';
      chooseAngle(location.hash === '#heads' || location.hash === '#heads/activity', {navigate:false, instant:activity});
      if (activity) focusActivity();
    }
  }
  window.addEventListener('popstate', syncLocationFromHistory);
  window.addEventListener('hashchange', syncLocationFromHistory);
  $('waiting-btn')?.addEventListener('click', jumpToWaitingEpisode);
  $('keys-btn').addEventListener('click', () => toggle('keys'));
  $('look-btn').addEventListener('click', () => toggle('look'));
  $('look').addEventListener('click', e => {
    if (e.target.closest('.look-setup') && !e.button && !e.ctrlKey && !e.metaKey && !e.shiftKey && !e.altKey) {
      e.preventDefault();
      openSetupView({keyboard: e.detail === 0});
      return;
    }
    const b = e.target.closest('[data-look]');
    if (!b) return;
    const [k, v] = b.dataset.look.split(':');
    look[k] = v;
    saveLook();
    applyLook();
    renderLook();
  });
  $('look').addEventListener('change', e => {
    const sel = e.target.closest('[data-start-select]');
    if (!sel) return;
    if (!globalThis.WorldSetupWizard.writeStartView(storage, sel.value)) { say('This browser does not keep the choice'); return; }
    setupWizard?.syncStart();
  });
  $('addr').addEventListener('keydown', e => {
    e.stopPropagation();
    if (e.key === 'Enter') { go(e.target.value); $('root').focus({ preventScroll: true }); }
    if (e.key === 'Escape') { e.target.value = ''; $('root').focus({ preventScroll: true }); }
  });
  const onRow = row => Object.keys(DISP).filter(id => DISP[id].row === row).sort((a, b) => DISP[a].x - DISP[b].x);
  document.addEventListener('keydown', e => {
    if (appModeCtrl || appModeHost) return;
    if (e.target && (e.target.tagName === 'SELECT' || e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA' || e.target.isContentEditable || e.target.closest?.('dialog, [contenteditable="true"], [data-ui-feedback-ui="1"], #compose-btn, .state-branch, #verb:has(#operator-task)'))) return;
    let k = e.key, done = true;
    // Heads handles its own travel keys on window. Leave typing and browser shortcuts alone.
    if (k === 'j' || k === 'k') {
      if (e.defaultPrevented || e.isComposing || e.ctrlKey || e.metaKey || e.altKey || e.shiftKey ||
          (camera.active && st.d === 0) || document.querySelector('#keys:not([hidden]), #look:not([hidden]), dialog[open]') ||
          e.target.closest?.('[role="dialog"], [role="textbox"]')) return;
      k = k === 'j' ? 'ArrowDown' : 'ArrowUp';
    }
    if (e.target.closest?.('.camera-angles, #setup-banner, #look') && k === 'Enter') return;
    if (e.target.closest?.('#project-filter-bar') && (k === 'Enter' || k === ' ')) return;
    if (e.target.closest?.('.stack-disclosure summary, .file-path, .file-evidence button') && k === 'Enter') return;
    if (e.target.closest?.('.file-evidence') && ['ArrowUp', 'ArrowDown', 'Home', 'End'].includes(k)) return;
    if (e.target.matches?.('.stack-body, [role=tabpanel]') && ['ArrowUp', 'ArrowDown', 'Home', 'End'].includes(k)) return;
    if ((camera.active || appsViewActive() || reviewViewActive() || setupViewActive() || schedulesViewActive()) && st.d === 0 && !['Escape','?',',','/','n','N'].includes(k)) return;
    if (k === 'Enter' && e.target && e.target.id === 'home') return;   // the link's own activation: its click goes home
    if (k === 'Enter' && e.target && e.target.closest && e.target.closest('[data-now]')) return;   // the now card's links and buttons activate themselves
    if (k === '?') toggle('keys');
    else if (k === ',') toggle('look');
    else if (k === '/') $('addr').focus();
    else if (k === 'Escape') { if ($('verb')) $('verb').remove(); else if (schedulesViewActive() && schedulesView?.handleEscape?.()) { /* closed schedule drawer/confirm */ } else if (activeBuiltinApp) { const opener = activeBuiltinOpener; openAppsView({ navigate: true, dedicatedAssistant: false }); if (opener && opener.isConnected) opener.focus({ preventScroll: true }); } else if (appsViewActive() && $('apps-space')?.classList.contains('is-assistant-dedicated')) { openAppsView({ navigate: true, dedicatedAssistant: false }); } else if (reviewViewActive()) closeReviewView({ navigate: true }); else if (waitingFilterActive) { waitingFilterActive = false; waitingCycleIndex = 0; applyWaitingFilter(); } else if (!$('keys').hidden || !$('look').hidden) { $('keys').hidden = true; $('look').hidden = true; } else if (selectedFile) closeFile(); else if (filePreview) dismissFilePreview(); else out(); }
    else if (k === 'n' || k === 'N') {
      const a = document.querySelector('[data-needs] a');
      if (a) {
        if (st.d === 1) out();
        if (!toolbar.hidden && statusDetail.hidden) setStatusExpanded(true);
        a.focus();
      }
    }   // design §2.8: N jumps to what needs you
    else if (st.d === 1 && k === 'ArrowUp') openRail(railIdx() - 1);
    else if (st.d === 1 && k === 'ArrowDown') openRail(railIdx() + 1);
    else if (st.d === 1 && k === 'Home') openRail(0);
    else if (st.d === 1 && k === 'End') openRail(RAIL.length - 1);
    else if (!T) done = false;
    else if (k === 'Enter' && e.target.closest?.('.phone-view, .lhead, .rrow, .node, .cb')) done = false;
    else if (st.d === 0 && k === 'Enter') { if (st.focus) open(REP[st.focus] && isCluster(REP[st.focus]) ? REP[st.focus] : st.focus); }
    else if (st.d === 0 && (k === '+' || k === '=')) zoomStep(-1);
    else if (st.d === 0 && (k === '-' || k === '_')) zoomStep(1);
    else if (st.d === 0 && k === 'End') goNow();
    else if (st.d === 0 && k === 'Home') panTo(minL());
    else if (st.d === 0 && (k === 'ArrowLeft' || k === 'ArrowRight') && !e.shiftKey) panTo(view.L + (k === 'ArrowLeft' ? -1 : 1) * PW * 0.8);
    else if (st.d === 0 && ['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown'].includes(k)) {
      const cur = REP[st.focus] || st.focus, d = DISP[cur]; if (!d) return;
      const list = onRow(d.row), i = list.indexOf(cur);
      let nx = cur;
      if (k === 'ArrowLeft') nx = list[Math.max(0, i - 1)];
      else if (k === 'ArrowRight') nx = list[Math.min(list.length - 1, i + 1)];
      else {
        const j = ROWS.indexOf(T.homeRow(d.row)) + (k === 'ArrowUp' ? -1 : 1);
        if (ROWS[j]) { const cand = onRow(ROWS[j]); if (cand.length) nx = cand.reduce((b, id) => Math.abs(DISP[id].x - d.x) < Math.abs(DISP[b].x - d.x) ? id : b); }
      }
      if (nx && nx !== cur) { chooseTimelineNode(nx); ensureVisible(nx); }
    } else done = false;
    if (done) e.preventDefault();
  });
  window.addEventListener('resize', () => { fit(); camera.update(); });

  window.__worldOpenAppPreview = (name, opener) => openAppPreview(name, opener);
  window.__worldAppsSnapshot = () => ({ apps: currentAppsCatalog(), repos: D?.repos || [] });
  window.__worldPinDraft = (commitPrefix, rawTitle) => {
    if (!T) return false;
    const prefix = String(commitPrefix || '').trim();
    let parentID = '';
    if (prefix) {
      const match = Object.keys(N).find(id => id === prefix || id.endsWith(':' + prefix) || id.split(':').pop().startsWith(prefix));
      if (match) parentID = match;
    }
    if (!parentID) parentID = SH.at(-1) || Object.keys(N).find(id => !N[id].draft) || '';
    return parentID ? Boolean(drafts.createDraft(parentID, rawTitle)) : false;
  };
  // Exposed for the screenshot driver.
  window.World = { open: label => { const n = Object.values(N).find(x => x.id === label || x.episode === label || x.label === label) || (T && N[T.aliasOf[label]]); if (n) open(n.id); return !!n; }, out: () => out(), rail: k => openRail(k),
    poll: () => refresh('poll'), generation: () => shownGen,
    focus: chooseTimelineNode, zoom: (u, ax) => zoomTo(u, ax == null ? PL + PW / 2 : ax, false), pan: L => panTo(L, false), now: () => goNow(false),
    view: () => ({ u: view.u, L: view.L, level: levelName(), atNow: atNow() }), screenX: id => screenX(id) };

  async function boot() {
    applyLook();
    $('L1').inert = true;
    // A plain /surface opens the start view this browser chose, through the hash routes below.
    const wizard = globalThis.WorldSetupWizard;
    const bare = Boolean(wizard?.isBareSurface(location));
    const start = bare ? wizard.startURL({ location, referrer: document.referrer, view: wizard.readStartView(storage),
      navigation: performance.getEntriesByType?.('navigation')?.[0]?.type || '' }) : '';
    if (start && !start.includes('#')) { location.replace(start); return; }
    if (start) history.replaceState(null, '', start);
    const heads = location.hash === '#heads' || location.hash === '#heads/activity';
    const appHashName = parseDirectAppHash(location.hash);
    const reviewHashEp = parseReviewHash(location.hash);
    const appsHash = location.hash === '#apps' || location.hash === '#assistant' || Boolean(appHashName);
    const activity = location.hash === '#activity' || location.hash === '#heads/activity';
    if (heads || location.hash.startsWith('#draft=')) $('stage').classList.add('camera-loading');
    try { await document.fonts.ready; } catch (_) {}
    renderCrumbs(); fit();
    const q = parseAppQuery(location.search);
    const ok = await loadModel();
    if (ok) startLive();
    if (followMode) schedulePoll();
    if (ok && q && q.brane != null) await openState(q.brane, q.at, true, tabLocation().tab);   // a deep link, or a reload inside a brane
    if (!q?.brane && reviewHashEp) {
      await openReviewView(reviewHashEp, { navigate: false });
    } else if (!q?.brane && location.hash === '#setup') {
      if (!setupViewActive()) openSetupView({ navigate: false });
    } else if (!q?.brane && location.hash === '#schedules') {
      if (!schedulesViewActive()) openSchedulesView({ navigate: false });
    } else if (!q?.brane && appsHash) {
      if (appHashName && builtinAppBySlug(appHashName) && appHashName !== 'assistant') {
        openBuiltinApp(appHashName, { navigate: false });
      } else {
        openAppsView({navigate:false, dedicatedAssistant: location.hash === '#assistant'});
        if (appHashName) openAppPreview(appHashName, null, {navigate:false});
      }
    } else if (ok && !q?.brane && (heads || location.hash.startsWith('#draft='))) {
      chooseAngle(true, {navigate:false, instant:true});
      if (location.hash.startsWith('#draft=')) {
        const id = new URLSearchParams(location.hash.slice(1)).get('draft');
        cameraURL('/surface#heads', false);
        if (N[id]?.draft) drafts.edit(N[N[id].parent], id); else say('This draft belongs to its original tab');
      }
    }
    $('stage').classList.remove('camera-loading');
    document.documentElement.dataset.ready = '1';
    try {
      const sp = new URLSearchParams(location.search || '');
      const inWorldApp = typeof navigator !== 'undefined' && /WorldApp\//.test(String(navigator.userAgent || ''));
      if (sp.get('upgrade') === '1' && !inWorldApp && !['127.0.0.1', '[::1]', '::1'].includes(location.hostname)) {
        sp.delete('upgrade');
        sp.delete('world_open_browser');
        const nextSearch = sp.toString();
        history.replaceState(null, '', location.pathname + (nextSearch ? '?' + nextSearch : '') + (location.hash || ''));
        if ($('look').hidden) toggle('look');
      }
    } catch (_) {}
    if (bare) void setupWizard?.offerBanner();
    if (!schedulesViewActive()) void schedulesView?.refreshBadge?.();
    if (!(ok && !q?.brane && activity && focusActivity()) && !document.querySelector('dialog[open]') && !$('verb')?.contains(document.activeElement)) $('root').focus({ preventScroll: true });
  }
  boot();
})();
