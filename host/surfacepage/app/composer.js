// The dialog drafts a delegation against a published preset snapshot or a World application manifest.
// Native dialog focus handling leaves the underlying state stack and pan intact.
// Guided startup adds browser-native voice input/readback, starter brief templates,
// live intent matching against repos/presets/standing allowances, and a structured preview card.
(() => {
  const HOSTS = { agy: 'Antigravity (agy)', claude: 'Claude Code', codex: 'Codex' };
  const DEFAULT_TASK_PLACEHOLDER = 'Describe the outcome and how you’ll know it’s ready.';

  const STARTER_TEMPLATES = [
    {
      id: 'feature-pr',
      label: 'Feature PR',
      summary: 'Scoped feature with verification',
      template: 'Goal:\n\nScope & files:\n\nVerification:\n- Run tests and verify edge cases',
    },
    {
      id: 'bug-fix',
      label: 'Bug fix + test',
      summary: 'Reproduce, fix, and add regression test',
      template: 'Bug / symptom:\n\nExpected behavior:\n\nRegression test:\n- Add a focused test reproducing the fix',
    },
    {
      id: 'design-review',
      label: 'Design review',
      summary: 'Architecture and security review',
      template: 'Review target:\n\nFocus areas:\n- Architecture, security, and edge cases\n\nOutput:\n- Concise written review',
    },
    {
      id: 'package-swarm',
      label: 'Package swarm',
      summary: 'Parallel multi-package workflow',
      template: 'Package / goal:\n\nWorkstreams:\n1. \n2. \n\nVerification:\n- Build and test all touched packages',
    },
    {
      id: 'fix-ui-issue',
      label: 'Fix UI issue',
      summary: 'Diagnose a Surface UI issue with errors & loopback screenshots',
      template: 'UI issue:\n\nPage: /surface\n\nVerification:\n- Capture before/after screenshots via loopback_screenshot into out/review/',
    },
  ];

  function buildFixUIIssueTemplate(win, resources) {
    const loc = win?.location;
    const pagePath = (loc ? `${loc.pathname || ''}${loc.hash || ''}` : '') || '/surface';
    const warnings = Array.isArray(resources?.warnings) ? resources.warnings : [];
    const uiErrors = Array.isArray(resources?.recent_ui_errors) ? resources.recent_ui_errors : [];
    const lines = [
      'UI issue:',
      '',
      `Page: ${pagePath}`,
    ];
    if (warnings.length) {
      lines.push('', 'Warnings:');
      for (const w of warnings.slice(0, 5)) {
        lines.push(`- ${String(w)}`);
      }
    }
    if (uiErrors.length) {
      lines.push('', 'Recent UI errors:');
      for (const e of uiErrors.slice(0, 5)) {
        const kind = e?.kind ? `[${e.kind}] ` : '';
        const msg = e?.message || (typeof e === 'string' ? e : 'UI error');
        lines.push(`- ${kind}${msg}`);
      }
    }
    lines.push(
      '',
      'Verification:',
      '- Capture before/after screenshots via loopback_screenshot into out/review/ (e.g. out/review/before.png and out/review/after.png)',
      '- Confirm zero recent UI errors and run surfacepage tests'
    );
    return lines.join('\n');
  }

  const repoShortName = p => String(p?.repo || p?.id || 'workspace').split('/').filter(Boolean).pop() || 'workspace';

  function applyTemplateText(currentText, templateText) {
    const cur = String(currentText || '').trim();
    const tpl = String(templateText || '');
    if (!cur) return tpl;
    const isExistingTemplate = STARTER_TEMPLATES.some(t => t.template.trim() === cur);
    if (isExistingTemplate) return tpl;
    const idx = tpl.indexOf('\n');
    if (idx === -1) return `${tpl}\n${cur}`;
    return `${tpl.slice(0, idx + 1)}${cur}${tpl.slice(idx + 1)}`;
  }

  function mergeLivePresets(catalogPresets, livePresets) {
    const base = Array.isArray(catalogPresets) ? catalogPresets.map(p => ({ ...p })) : [];
    const live = Array.isArray(livePresets) ? livePresets : [];
    const byName = new Map();
    for (const p of base) {
      if (p?.name) byName.set(p.name, p);
    }
    for (const lp of live) {
      if (!lp || !lp.name || lp.error) continue;
      const existing = byName.get(lp.name);
      if (existing) {
        if (!existing.repo && lp.repo) existing.repo = lp.repo;
        if (!existing.base && lp.base) existing.base = lp.base;
        if (!existing.host && lp.agent) existing.host = lp.agent;
        if (!existing.model && lp.model) existing.model = lp.model;
        if (!existing.profile && lp.profile) existing.profile = lp.profile;
        if (!existing.seconds && lp.ttl_s) existing.seconds = lp.ttl_s;
        if (lp.mode) existing.mode = lp.mode;
        if (typeof lp.grants_count === 'number') existing.grants_count = lp.grants_count;
        if (Array.isArray(lp.checks) && (!Array.isArray(existing.checks) || !existing.checks.length)) {
          existing.checks = lp.checks.map(c => (typeof c === 'string' ? { name: c } : c));
        }
      } else {
        const entry = {
          name: lp.name,
          repo: lp.repo || 'workspace',
          base: lp.base || 'main',
          commit: lp.commit || 'HEAD',
          host: lp.agent || 'claude',
          model: lp.model || '',
          profile: lp.profile || '',
          mode: lp.mode || '',
          seconds: Number(lp.ttl_s) || 3600,
          grants: Array.isArray(lp.grants) ? lp.grants : [],
          grants_count: typeof lp.grants_count === 'number' ? lp.grants_count : 0,
          checks: Array.isArray(lp.checks) ? lp.checks.map(c => (typeof c === 'string' ? { name: c } : c)) : [],
          liveOnly: true,
        };
        base.push(entry);
        byName.set(entry.name, entry);
      }
    }
    return base;
  }

  function allowanceStatus(presetName, allowances, nowSec = Math.floor(Date.now() / 1000)) {
    const list = Array.isArray(allowances) ? allowances : [];
    const name = String(presetName || '').trim();
    if (!name) {
      return {
        covered: false,
        tone: 'neutral',
        remaining: 0,
        maxPerDay: 0,
        drawsToday: 0,
        allowance: null,
        label: 'Requires Passkey approval',
      };
    }
    const al = list.find(a => a && a.preset_name === name && (!a.expires_at || Number(a.expires_at) > nowSec));
    if (!al) {
      return {
        covered: false,
        tone: 'neutral',
        remaining: 0,
        maxPerDay: 0,
        drawsToday: 0,
        allowance: null,
        label: 'Requires Passkey approval',
      };
    }
    const maxPerDay = Number(al.max_per_day || 0);
    const drawsToday = Number(al.draws_today || 0);
    if (maxPerDay > 0) {
      const remaining = Math.max(0, maxPerDay - drawsToday);
      if (remaining > 0) {
        return {
          covered: true,
          tone: 'ok',
          remaining,
          maxPerDay,
          drawsToday,
          allowance: al,
          label: `Covered by standing allowance · ${remaining} left today`,
        };
      }
      return {
        covered: false,
        tone: 'warn',
        remaining: 0,
        maxPerDay,
        drawsToday,
        allowance: al,
        label: `Daily allowance used (${drawsToday}/${maxPerDay}) · Requires Passkey approval`,
      };
    }
    return {
      covered: true,
      tone: 'ok',
      remaining: null,
      maxPerDay: 0,
      drawsToday,
      allowance: al,
      label: 'Covered by standing allowance',
    };
  }

  function escapeRegExp(s) {
    return String(s || '').replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  }

  function hasToken(haystack, needle) {
    const n = String(needle || '').trim().toLowerCase();
    if (!n || n.length < 2) return false;
    const re = new RegExp(`(^|[^a-z0-9])${escapeRegExp(n)}([^a-z0-9]|$)`, 'i');
    return re.test(haystack);
  }

  const INTENT_STOP_WORDS = new Set([
    'that', 'with', 'from', 'this', 'into', 'your', 'have', 'will', 'make',
    'uses', 'using', 'about', 'calm', 'text', 'voice', 'file', 'files',
    'world', 'apps', 'routes', 'requests', 'confined', 'episodes', 'episode',
    'front', 'door', 'then', 'when', 'what', 'where', 'which', 'some', 'more',
  ]);

  function tokenizeKeywords(s) {
    return String(s || '')
      .toLowerCase()
      .split(/[^a-z0-9]+/)
      .filter(tok => tok.length >= 4 && !INTENT_STOP_WORDS.has(tok));
  }

  function parseIntent(rawText, ctx = {}) {
    const text = String(rawText || '').trim();
    const presets = Array.isArray(ctx.presets) ? ctx.presets : [];
    const repos = Array.isArray(ctx.repos) ? ctx.repos : [];
    const apps = Array.isArray(ctx.apps) ? ctx.apps : [];
    const connectors = Array.isArray(ctx.connectors) ? ctx.connectors : [];
    const allowances = Array.isArray(ctx.allowances) ? ctx.allowances : [];
    const hostsMap = ctx.hosts || HOSTS;

    if (!text) {
      return { host: null, repo: null, preset: null, app: null, connector: null, allowance: null, reasons: [] };
    }

    const lower = text.toLowerCase();
    const reasons = [];

    // 1. Detect agent host
    let matchedHost = null;
    if (hasToken(lower, 'agy') || hasToken(lower, 'antigravity')) {
      if (hostsMap.agy) matchedHost = 'agy';
    } else if (hasToken(lower, 'codex')) {
      if (hostsMap.codex) matchedHost = 'codex';
    } else if (hasToken(lower, 'claude') || hasToken(lower, 'claude code')) {
      if (hostsMap.claude) matchedHost = 'claude';
    }
    if (matchedHost) reasons.push(`Agent: ${hostsMap[matchedHost]}`);

    // 2. Detect repo (prefer longest specific match so "ailang-world" beats "ailang")
    let matchedRepo = null;
    let bestRepoScore = 0;
    for (const r of repos) {
      const full = String(r.repo || '').toLowerCase();
      const short = repoShortName(r).toLowerCase();
      const spaced = short.replace(/[-_]+/g, ' ');
      let score = 0;
      if (full && hasToken(lower, full)) score = 100 + full.length;
      else if (short && hasToken(lower, short)) score = 80 + short.length;
      else if (spaced !== short && spaced.length >= 4 && hasToken(lower, spaced)) score = 60 + spaced.length;
      if (score > bestRepoScore) {
        bestRepoScore = score;
        matchedRepo = r;
      }
    }
    if (matchedRepo) reasons.push(`Repo: ${repoShortName(matchedRepo)}`);

    // 3. Detect preset
    let matchedPreset = null;
    let bestPresetScore = 0;
    for (const p of presets) {
      if (!p || !p.name) continue;
      const pName = String(p.name).toLowerCase();
      const pSpaced = pName.replace(/[-_]+/g, ' ');
      const pRepoShort = repoShortName(p).toLowerCase();
      const pProfile = String(p.profile || '').toLowerCase();
      const pHost = String(p.host || p.agent || '').toLowerCase();
      let score = 0;

      if (hasToken(lower, pName)) score += 120 + pName.length;
      else if (pSpaced !== pName && pSpaced.length >= 4 && hasToken(lower, pSpaced)) score += 90 + pSpaced.length;

      if (matchedRepo && (p.repo === matchedRepo.repo || pRepoShort === repoShortName(matchedRepo).toLowerCase())) {
        score += 35;
      } else if (pRepoShort && hasToken(lower, pRepoShort)) {
        score += 30;
      }

      if (pProfile && pProfile !== pRepoShort && hasToken(lower, pProfile)) {
        score += 30;
      }

      if (matchedHost && pHost === matchedHost) {
        score += 20;
      }

      for (const kw of ['benchmark', 'review', 'swarm', 'readonly', 'read-only', 'docs', 'eval', 'test']) {
        if (hasToken(lower, kw) && (pName.includes(kw) || String(p.mode || '').toLowerCase().includes(kw))) {
          score += 25;
        }
      }

      if (score > bestPresetScore) {
        bestPresetScore = score;
        matchedPreset = p;
      }
    }
    if (bestPresetScore < 30) matchedPreset = null;
    if (matchedPreset) reasons.push(`Preset: ${matchedPreset.name}`);

    // If a preset matched directly by name and no repo was matched yet, infer repo from preset.
    if (!matchedRepo && matchedPreset && matchedPreset.repo) {
      matchedRepo = repos.find(r => r.repo === matchedPreset.repo) || {
        id: repoShortName(matchedPreset),
        repo: matchedPreset.repo,
        base: matchedPreset.base || 'main',
        commit: matchedPreset.commit || 'HEAD',
      };
    }

    // 4. Detect app (exact name/title or distinctive title/summary keywords)
    let matchedApp = null;
    let bestAppScore = 0;
    for (const a of apps) {
      if (!a || !a.name) continue;
      const aName = String(a.name).toLowerCase();
      const aTitle = String(a.title || '').toLowerCase();
      const aSummary = String(a.summary || a.description || '').toLowerCase();
      let score = 0;
      if (hasToken(lower, aName)) {
        score = 100 + aName.length;
      } else if (aTitle && hasToken(lower, aTitle)) {
        score = 85 + aTitle.length;
      } else {
        const seen = new Set();
        for (const kw of [...tokenizeKeywords(aName), ...tokenizeKeywords(aTitle)]) {
          if (seen.has(kw)) continue;
          seen.add(kw);
          if (hasToken(lower, kw)) score += 35;
        }
        for (const kw of tokenizeKeywords(aSummary)) {
          if (seen.has(kw)) continue;
          seen.add(kw);
          if (hasToken(lower, kw)) score += 18;
        }
      }
      if (score >= 35 && score > bestAppScore) {
        bestAppScore = score;
        matchedApp = a;
      }
    }
    if (matchedApp) reasons.push(`App: ${matchedApp.title || matchedApp.name}`);

    // 5. Detect active MCP connector
    let matchedConnector = null;
    let bestConnectorScore = 0;
    for (const c of connectors) {
      if (!c || !c.name) continue;
      const cName = String(c.name).toLowerCase();
      const cSpaced = cName.replace(/[-_]+/g, ' ');
      const cTransport = String(c.transport || '').toLowerCase();
      let score = 0;
      if (hasToken(lower, cName) || (cSpaced !== cName && hasToken(lower, cSpaced))) {
        score += 100 + cName.length;
      }
      if (cTransport === 'ailang-messages' || cName.includes('message')) {
        for (const kw of ['messages', 'message', 'inbox', 'inboxes', 'unread', 'feedback', 'mission-world']) {
          if (hasToken(lower, kw)) score += 45;
        }
      }
      if (cTransport === 'gh-read' || cName.includes('github')) {
        for (const kw of ['github', 'issue', 'issues', 'pull request', 'pull requests', 'pr', 'prs']) {
          if (hasToken(lower, kw)) score += 45;
        }
      }
      if (cTransport === 'world-inspect' || cName.includes('inspect')) {
        for (const kw of ['screenshot', 'screenshots', 'loopback_screenshot', 'service status', 'world-inspect']) {
          if (hasToken(lower, kw)) score += 45;
        }
      }
      const tools = Array.isArray(c.tools) ? c.tools : [];
      for (const toolName of tools) {
        const tn = String(toolName || '').toLowerCase();
        const tnSpaced = tn.replace(/[-_]+/g, ' ');
        if ((tn && hasToken(lower, tn)) || (tnSpaced !== tn && tnSpaced.length >= 4 && hasToken(lower, tnSpaced))) {
          score += 50;
        }
      }
      if (score >= 45 && score > bestConnectorScore) {
        bestConnectorScore = score;
        matchedConnector = c;
      }
    }
    if (matchedConnector) reasons.push(`Connector: ${matchedConnector.name}`);

    const allowance = matchedPreset ? allowanceStatus(matchedPreset.name, allowances) : null;
    return {
      host: matchedHost,
      repo: matchedRepo,
      preset: matchedPreset,
      app: matchedApp,
      connector: matchedConnector,
      allowance,
      reasons,
    };
  }

  function buildReadbackText(summary) {
    if (!summary) return '';
    const parts = [];
    if (summary.mode === 'app' && summary.appTitle) {
      parts.push(`App ${summary.appTitle} on ${summary.repo || 'workspace'}`);
    } else {
      const repoPart = summary.repo ? `on ${summary.repo}` : '';
      const presetPart = summary.preset ? `using preset ${summary.preset}` : '';
      parts.push(['Episode', repoPart, presetPart].filter(Boolean).join(' '));
    }
    if (summary.agent) {
      parts.push(`with ${summary.agent}${summary.model ? ` model ${summary.model}` : ''}`);
    }
    if (summary.minutes) {
      parts.push(`for ${summary.minutes} minutes`);
    }
    const lead = parts.join(', ') + '.';
    const tail = [];
    if (summary.grantsText) {
      tail.push(summary.grantsText.replace(/\s*·\s*/g, ', ') + '.');
    }
    if (summary.allowanceLabel) {
      tail.push(summary.allowanceLabel.replace(/\s*·\s*/g, ', ') + '.');
    }
    return [lead, ...tail].join(' ').trim();
  }

  function mountComposer(doc, win) {
    if (!doc) return null;
    const byId = id => doc.getElementById(id);
    const dialog = byId('episode-draft');
    if (!dialog) return null;

    let catalog = [];
    if (dialog.dataset?.catalog) {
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
    const hosts = HOSTS;

    let apps = [];
    let modelRepos = [];
    let liveAllowances = [];
    let liveDirectory = null;
    let liveResources = null;
    let liveLoaded = false;
    let mode = catalog.length ? 'preset' : 'app';
    let preset = catalog[0] || null;
    let selectedApp = null;
    let selectedAppRepo = null;
    let narrowedBudgets = new Map();
    let host = preset?.host && hosts[preset.host] ? preset.host : 'claude';

    // Voice & Readback state
    let recognition = null;
    let isListening = false;
    let readbackEnabled = false;
    let capturedVoiceInSession = false;

    const text = (tag, value) => {
      const item = doc.createElement(tag);
      item.textContent = value;
      return item;
    };
    const repoName = repoShortName;
    const shellQuote = s => /^[A-Za-z0-9_./:@=-]+$/.test(s) ? s : "'" + String(s).replace(/'/g, `'\\''`) + "'";

    function makeSvgIcon(paths, size = 16, viewBox = '0 0 24 24') {
      const ns = 'http://www.w3.org/2000/svg';
      const svg = typeof doc.createElementNS === 'function'
        ? doc.createElementNS(ns, 'svg')
        : doc.createElement('svg');
      svg.setAttribute('viewBox', viewBox);
      svg.setAttribute('width', String(size));
      svg.setAttribute('height', String(size));
      svg.setAttribute('fill', 'none');
      svg.setAttribute('stroke', 'currentColor');
      svg.setAttribute('stroke-width', '1.9');
      svg.setAttribute('stroke-linecap', 'round');
      svg.setAttribute('stroke-linejoin', 'round');
      svg.setAttribute('aria-hidden', 'true');
      for (const spec of paths) {
        const node = typeof doc.createElementNS === 'function'
          ? doc.createElementNS(ns, spec.tag)
          : doc.createElement(spec.tag);
        for (const [k, v] of Object.entries(spec.attrs || {})) {
          node.setAttribute(k, String(v));
        }
        svg.append(node);
      }
      return svg;
    }

    function makeMicIcon() {
      return makeSvgIcon([
        { tag: 'rect', attrs: { x: 9, y: 2.5, width: 6, height: 11, rx: 3 } },
        { tag: 'path', attrs: { d: 'M5 10.5a7 7 0 0 0 14 0' } },
        { tag: 'path', attrs: { d: 'M12 17.5v4' } },
        { tag: 'path', attrs: { d: 'M8.5 21.5h7' } },
      ], 15);
    }

    function makeSpeakerIcon() {
      return makeSvgIcon([
        { tag: 'polygon', attrs: { points: '11 5 6 9 2 9 2 15 6 15 11 19 11 5' } },
        { tag: 'path', attrs: { d: 'M15.5 8.5a5 5 0 0 1 0 7' } },
        { tag: 'path', attrs: { d: 'M18.5 5.5a9 9 0 0 1 0 13' } },
      ], 15);
    }

    function makeAppGlyph(size) {
      const ns = 'http://www.w3.org/2000/svg';
      const svg = typeof doc.createElementNS === 'function'
        ? doc.createElementNS(ns, 'svg')
        : doc.createElement('svg');
      svg.setAttribute('viewBox', '0 0 16 16');
      svg.setAttribute('width', String(size));
      svg.setAttribute('height', String(size));
      svg.setAttribute('aria-hidden', 'true');
      svg.setAttribute('class', 'g app-glyph');
      for (const [x, y, op] of [[1, 1, '1'], [9, 1, '0.55'], [1, 9, '0.55'], [9, 9, '1']]) {
        const r = typeof doc.createElementNS === 'function'
          ? doc.createElementNS(ns, 'rect')
          : doc.createElement('rect');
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
      const grants = p?.grants || [];
      if (!grants.length && typeof p?.grants_count === 'number' && p.grants_count > 0) {
        return `${p.grants_count} grants${p.profile ? ' · ' + p.profile + ' profile' : ''}`;
      }
      const effects = new Set(grants.map(g => g.Effect));
      const actions = [];
      for (const [effect, name] of [['Workspace.Read', 'Read files'], ['Workspace.Write', 'edit files'], ['Workspace.Delete', 'delete files'], ['Workspace.Exec', 'run profiled commands'], ['Ailang.RunNet', 'run AILANG with network access']]) {
        if (effects.has(effect)) actions.push(name);
      }
      return actions.join(', ') || 'Use the grants listed below';
    }

    function consent(p) {
      const section = doc.createElement('div');
      const grants = p.grants || [];
      const effects = new Set(grants.map(g => g.Effect));
      const permissions = [
        ['Files', [['Workspace.Read', 'read'], ['Workspace.Write', 'write'], ['Workspace.Delete', 'delete']]
          .filter(([effect]) => effects.has(effect)).map(([, verb]) => verb).join(', ') || (p.grants_count ? `${p.grants_count} preset grants` : 'No file grant')],
        ['Execution', effects.has('Workspace.Exec') || p.profile ? 'Commands in the ' + (p.profile || 'configured') + ' profile' : 'No profiled commands'],
        ['Network', effects.has('Ailang.RunNet') ? 'Network-enabled AILANG runs' : 'No Ailang.RunNet grant'],
      ];
      const table = text('dl', '');
      table.className = 'draft-permissions';
      for (const [label, value] of permissions) table.append(text('dt', label), text('dd', value));
      section.append(table);
      const checks = p.checks || [];
      const outside = checks.filter(c => c.unsandboxed);
      if (outside.length) {
        const warning = text('p', 'Separate terminal approval required for unsandboxed checks: ' + outside.map(c => c.name).join(', '));
        warning.className = 'draft-caution';
        section.append(warning);
      }
      const detail = doc.createElement('details');
      const grantCount = grants.length || Number(p.grants_count || 0);
      detail.append(text('summary', grantCount + ' grants · ' + checks.length + ' finish checks'));
      const list = doc.createElement('ul');
      for (const g of grants) list.append(text('li', g.Effect + ' · ' + g.Scope + ' · ' + g.Budget + ' calls'));
      for (const c of checks) list.append(text('li', c.name + (c.argv ? ' · ' + (c.argv || []).join(' ') : '') + (c.timeout_s ? ' · ' + c.timeout_s + ' s' : '') + (c.sandbox ? ' · ' + c.sandbox : '')));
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
      const section = doc.createElement('div');
      section.className = 'draft-app-authority';
      const lockNote = text('p', 'Grants come from the app manifest and can never widen.');
      lockNote.className = 'draft-manifest-lock';
      section.append(lockNote);

      const grants = normalizedAppGrants(app);
      const gHead = text('h3', `Declared grants (${grants.length})`);
      gHead.className = 'draft-subhead';
      section.append(gHead);
      if (grants.length) {
        const list = doc.createElement('ul');
        list.className = 'draft-grant-list';
        for (const g of grants) {
          const li = doc.createElement('li');
          li.className = 'draft-grant-row';
          const info = doc.createElement('div');
          info.className = 'draft-grant-info';
          info.append(text('strong', g.effect));
          const sc = text('span', g.scope);
          sc.className = 'draft-grant-scope mono';
          info.append(sc);
          li.append(info);
          if (editable && g.maxBudget > 0) {
            const capWrap = doc.createElement('label');
            capWrap.className = 'draft-grant-narrow';
            const inp = doc.createElement('input');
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
              renderPreviewCard();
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
        const wrap = doc.createElement('div');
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
        const wrap = doc.createElement('div');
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
      const row = doc.createElement('label');
      const input = doc.createElement('input');
      input.type = 'radio';
      input.name = group;
      input.checked = selected;
      const body = text('span', '');
      body.append(text('strong', label), text('small', hint));
      input.addEventListener('change', change);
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

    // ---------- Guided Startup UI elements (safe DOM construction) ----------
    const SpeechRecCtor = win ? (win.SpeechRecognition || win.webkitSpeechRecognition || null) : null;
    const speechSynth = win && win.speechSynthesis ? win.speechSynthesis : null;

    // 1. Task header with Mic button + Read back toggle
    const taskHead = doc.createElement('div');
    taskHead.className = 'draft-task-head';

    const existingLabel = form ? form.querySelector?.('label[for="draft-task"]') : null;
    const voiceControls = doc.createElement('div');
    voiceControls.className = 'draft-voice-controls';

    const micBtn = doc.createElement('button');
    micBtn.type = 'button';
    micBtn.id = 'draft-voice-mic';
    micBtn.className = 'draft-voice-btn';
    micBtn.setAttribute('aria-pressed', 'false');
    const micLabel = text('span', 'Speak');
    micBtn.append(makeMicIcon(), micLabel);
    if (!SpeechRecCtor) {
      micBtn.disabled = true;
      micBtn.setAttribute('aria-disabled', 'true');
      micBtn.title = 'Voice input is not supported in this browser — type your task below.';
    } else {
      micBtn.title = 'Dictate your task using browser speech recognition';
    }

    const readbackBtn = doc.createElement('button');
    readbackBtn.type = 'button';
    readbackBtn.id = 'draft-voice-readback';
    readbackBtn.className = 'draft-voice-btn';
    readbackBtn.setAttribute('aria-pressed', 'false');
    const readbackLabel = text('span', 'Read back');
    readbackBtn.append(makeSpeakerIcon(), readbackLabel);
    if (!speechSynth) {
      readbackBtn.disabled = true;
      readbackBtn.setAttribute('aria-disabled', 'true');
      readbackBtn.title = 'Spoken readback is not supported in this browser.';
    } else {
      readbackBtn.title = 'Toggle spoken readback of the interpreted launch summary';
    }

    voiceControls.append(micBtn, readbackBtn);

    const voiceStatus = doc.createElement('div');
    voiceStatus.id = 'draft-voice-status';
    voiceStatus.className = 'draft-voice-indicator';
    voiceStatus.setAttribute('role', 'status');
    voiceStatus.setAttribute('aria-live', 'polite');
    voiceStatus.hidden = true;
    const voiceDot = doc.createElement('span');
    voiceDot.className = 'draft-voice-dot';
    voiceDot.setAttribute('aria-hidden', 'true');
    const voiceStatusText = text('span', '');
    voiceStatus.append(voiceDot, voiceStatusText);

    // 2. Starter templates row
    const templatesBar = doc.createElement('div');
    templatesBar.id = 'draft-templates';
    templatesBar.className = 'draft-templates';
    templatesBar.setAttribute('aria-label', 'Starter brief templates');
    const tplLead = text('span', 'Quick start');
    tplLead.className = 'draft-templates-lead';
    templatesBar.append(tplLead);
    for (const tpl of STARTER_TEMPLATES) {
      const chip = text('button', tpl.label);
      chip.type = 'button';
      chip.className = 'draft-chip';
      chip.dataset.templateId = tpl.id;
      chip.title = tpl.summary;
      chip.addEventListener('click', () => {
        const tplText = tpl.id === 'fix-ui-issue'
          ? buildFixUIIssueTemplate(win, liveResources)
          : tpl.template;
        task.value = applyTemplateText(task.value, tplText);
        task.setCustomValidity('');
        onTaskChanged();
        task.focus?.();
      });
      templatesBar.append(chip);
    }

    // 3. Smart suggestions bar
    const suggestionsBar = doc.createElement('div');
    suggestionsBar.id = 'draft-suggestions';
    suggestionsBar.className = 'draft-suggestions';
    suggestionsBar.setAttribute('role', 'region');
    suggestionsBar.setAttribute('aria-label', 'Smart configuration suggestions');
    suggestionsBar.hidden = true;

    // 3b. World Assistant intent routing banner (World Apps & active MCP Connectors)
    const assistantIntentBar = doc.createElement('div');
    assistantIntentBar.id = 'draft-assistant-intent';
    assistantIntentBar.className = 'draft-assistant-intent';
    assistantIntentBar.setAttribute('role', 'status');
    assistantIntentBar.setAttribute('aria-live', 'polite');
    assistantIntentBar.hidden = true;

    // 3c. World Assistant context strip (Directory counts, Connector pills, Self-observability health)
    const assistantStrip = doc.createElement('section');
    assistantStrip.id = 'draft-assistant-strip';
    assistantStrip.className = 'draft-assistant-strip';
    assistantStrip.setAttribute('role', 'region');
    assistantStrip.setAttribute('aria-label', 'World Assistant directory and health');
    assistantStrip.hidden = true;

    // 4. Structured launch preview card (placed at top of .draft-boundary)
    const previewCard = doc.createElement('section');
    previewCard.id = 'draft-preview-card';
    previewCard.className = 'draft-preview-card';
    previewCard.setAttribute('aria-label', 'Launch configuration preview');

    // 4b. Collapsible Extensions (MCP Connectors) checkbox list
    const selectedConnectors = new Set();
    const extensionsBox = doc.createElement('details');
    extensionsBox.id = 'draft-extensions';
    extensionsBox.className = 'draft-extensions';
    extensionsBox.hidden = true;
    const extensionsSummary = doc.createElement('summary');
    extensionsSummary.className = 'draft-extensions-summary';
    const extensionsTitle = text('span', 'Extensions (MCP Connectors)');
    const extensionsCount = doc.createElement('span');
    extensionsCount.id = 'draft-extensions-count';
    extensionsCount.className = 'draft-extensions-count';
    extensionsSummary.append(extensionsTitle, extensionsCount);
    const extensionsList = doc.createElement('div');
    extensionsList.id = 'draft-extensions-list';
    extensionsList.className = 'draft-extensions-list';
    extensionsBox.append(extensionsSummary, extensionsList);

    if (form) {
      if (form.firstChild) {
        form.insertBefore(assistantStrip, form.firstChild);
      } else {
        form.append(assistantStrip);
      }
    }

    if (task && task.parentElement) {
      const taskSection = task.parentElement;
      if (existingLabel && existingLabel.parentElement === taskSection) {
        taskSection.insertBefore(taskHead, existingLabel);
        taskHead.append(existingLabel, voiceControls);
      } else {
        taskHead.append(voiceControls);
        taskSection.insertBefore(taskHead, task);
      }
      taskSection.insertBefore(voiceStatus, task);
      taskSection.insertBefore(templatesBar, task);
      if (task.nextSibling) {
        taskSection.insertBefore(suggestionsBar, task.nextSibling);
      } else {
        taskSection.append(suggestionsBar);
      }
      if (suggestionsBar.nextSibling) {
        taskSection.insertBefore(assistantIntentBar, suggestionsBar.nextSibling);
      } else {
        taskSection.append(assistantIntentBar);
      }
    }

    const boundarySection = authorityArea?.parentElement || null;
    if (boundarySection) {
      if (boundarySection.firstChild) {
        boundarySection.insertBefore(previewCard, boundarySection.firstChild);
      } else {
        boundarySection.append(previewCard);
      }
      boundarySection.append(extensionsBox);
    }

    // ---------- Configuration summary & Readback ----------
    function currentSummary() {
      const chosenModel = (model?.value || '').trim();
      const minutes = Math.max(1, Math.round(Number(ttl?.value || 60)));
      const promptText = (task?.value || '').trim();
      if (mode === 'app' && selectedApp) {
        const repoObj = selectedAppRepo || availableRepos()[0] || { repo: 'workspace', base: 'main' };
        const grants = normalizedAppGrants(selectedApp);
        return {
          mode: 'app',
          appTitle: selectedApp.title || selectedApp.name,
          repo: repoName(repoObj),
          repoFull: repoObj.repo,
          base: repoObj.base || 'main',
          preset: '',
          agent: hosts[host] || host,
          model: chosenModel,
          minutes,
          grantsText: `${grants.length} manifest grants`,
          allowance: allowanceStatus('', liveAllowances),
          allowanceLabel: 'Requires Passkey approval',
          taskSnippet: promptText,
        };
      }
      const p = preset;
      const al = allowanceStatus(p?.name, liveAllowances);
      const grantCount = (p?.grants?.length || 0) || Number(p?.grants_count || 0);
      const grantsText = p
        ? `${grantCount} grants · ${authority(p)}`
        : 'No preset selected';
      return {
        mode: 'preset',
        appTitle: '',
        repo: p ? repoName(p) : 'workspace',
        repoFull: p?.repo || '',
        base: p?.base || 'main',
        preset: p?.name || '',
        agent: hosts[host] || host,
        model: chosenModel,
        minutes,
        grantsText,
        allowance: al,
        allowanceLabel: al.label,
        taskSnippet: promptText,
      };
    }

    function speakSummary() {
      if (!speechSynth) return false;
      const spoken = buildReadbackText(currentSummary());
      if (!spoken) return false;
      try {
        speechSynth.cancel?.();
        const Utterance = win?.SpeechSynthesisUtterance;
        const utt = typeof Utterance === 'function' ? new Utterance(spoken) : { text: spoken, rate: 1 };
        utt.rate = 1.0;
        speechSynth.speak(utt);
        return true;
      } catch (_) {
        return false;
      }
    }

    function stopSpeech() {
      try {
        speechSynth?.cancel?.();
      } catch (_) { /* ignore */ }
    }

    function renderPreviewCard() {
      const s = currentSummary();
      previewCard.replaceChildren();

      const head = doc.createElement('div');
      head.className = 'draft-preview-head';
      head.append(text('h3', 'Launch summary'));

      const badge = text('span', s.allowanceLabel);
      badge.id = 'draft-allowance-badge';
      badge.className = 'draft-allowance-badge';
      badge.dataset.allowanceTone = s.allowance?.tone || 'neutral';
      head.append(badge);
      previewCard.append(head);

      const dl = doc.createElement('dl');
      dl.className = 'draft-preview-grid';
      const rows = [
        ['Target', `${s.repo} · ${s.base}`],
        [s.mode === 'app' ? 'App' : 'Preset', s.mode === 'app' ? (s.appTitle || 'None') : (s.preset || 'None')],
        ['Agent', `${s.agent}${s.model ? ' · ' + s.model : ' · Host default'}`],
        ['Grants', s.grantsText],
        ['Lifetime', `${s.minutes} min`],
      ];
      for (const [k, v] of rows) {
        dl.append(text('dt', k), text('dd', v));
      }
      previewCard.append(dl);

      const snippet = text(
        'p',
        s.taskSnippet
          ? (s.taskSnippet.length > 160 ? s.taskSnippet.slice(0, 157) + '…' : s.taskSnippet)
          : 'Describe or speak a task to configure this episode.'
      );
      snippet.className = 'draft-preview-task' + (s.taskSnippet ? '' : ' is-empty');
      previewCard.append(snippet);

      if (speechSynth) {
        const foot = doc.createElement('div');
        foot.className = 'draft-preview-foot';
        const readNow = text('button', 'Read summary aloud');
        readNow.type = 'button';
        readNow.className = 'draft-chip';
        readNow.addEventListener('click', () => speakSummary());
        foot.append(readNow);
        previewCard.append(foot);
      }
    }

    // ---------- Smart Intent Suggestions ----------
    function applySuggestedPreset(targetPreset) {
      if (!targetPreset) return;
      if (mode !== 'preset') {
        mode = 'preset';
        syncModeTabs();
        title.textContent = 'New episode';
        task.placeholder = DEFAULT_TASK_PLACEHOLDER;
      }
      preset = targetPreset;
      showPresetRepos();
      showPresets(targetPreset);
      renderSuggestions();
      renderPreviewCard();
    }

    function applySuggestedRepo(targetRepo) {
      if (!targetRepo) return;
      if (mode === 'app' && selectedApp) {
        selectedAppRepo = targetRepo;
        renderAppRepos(availableRepos(), selectedAppRepo);
        renderSuggestions();
        renderPreviewCard();
        return;
      }
      const match = catalog.find(p => p.repo === targetRepo.repo || repoName(p) === repoName(targetRepo));
      if (match) {
        applySuggestedPreset(match);
      }
    }

    function applySuggestedHost(targetHost) {
      if (!targetHost || !hosts[targetHost]) return;
      host = targetHost;
      if (mode === 'preset' && preset) {
        model.value = host === preset.host ? (preset.model || '') : '';
        showHosts(preset.host, 'Preset host');
      } else if (mode === 'app' && selectedApp) {
        const defHost = selectedApp.agent && hosts[selectedApp.agent] ? selectedApp.agent : 'claude';
        showHosts(defHost, 'App default');
      }
      renderSuggestions();
      renderPreviewCard();
    }

    function combinedApps() {
      const byName = new Map();
      for (const a of apps) {
        if (a && a.name) byName.set(a.name, a);
      }
      const dirApps = Array.isArray(liveDirectory?.apps) ? liveDirectory.apps : [];
      for (const da of dirApps) {
        if (!da || !da.name || byName.has(da.name)) continue;
        byName.set(da.name, {
          name: da.name,
          title: da.title || da.name,
          summary: da.description || da.summary || '',
          version: da.version || 1,
          launchable: Boolean(da.launchable),
          agent: da.agent || '',
          mode: da.mode || '',
          outputs: Array.isArray(da.outputs) ? da.outputs : [],
          views: Array.isArray(da.views) ? da.views : [],
        });
      }
      return [...byName.values()];
    }

    function switchToMatchedApp(targetApp) {
      if (!targetApp || !targetApp.name) return;
      if (!apps.some(a => a && a.name === targetApp.name)) {
        apps = [...apps, targetApp];
        syncModeTabs();
        syncComposeButton();
      }
      setMode('app', targetApp.name);
      renderSuggestions();
      renderPreviewCard();
    }

    function renderAssistantStrip() {
      assistantStrip.replaceChildren();
      if (!liveDirectory && !liveResources) {
        assistantStrip.hidden = true;
        return;
      }
      assistantStrip.hidden = false;

      const metaRow = doc.createElement('div');
      metaRow.className = 'draft-assistant-meta';

      const dirApps = Array.isArray(liveDirectory?.apps) ? liveDirectory.apps : apps;
      const dirConnectors = Array.isArray(liveDirectory?.connectors) ? liveDirectory.connectors : [];
      const dirPackages = Array.isArray(liveDirectory?.packages) ? liveDirectory.packages : [];

      if (liveDirectory) {
        const counts = doc.createElement('span');
        counts.id = 'draft-assistant-counts';
        counts.className = 'draft-assistant-counts';
        const appLabel = `${dirApps.length} ${dirApps.length === 1 ? 'World App' : 'World Apps'}`;
        const connLabel = `${dirConnectors.length} ${dirConnectors.length === 1 ? 'connector' : 'connectors'}`;
        const pkgLabel = `${dirPackages.length} ${dirPackages.length === 1 ? 'package' : 'packages'}`;
        counts.textContent = `${appLabel} · ${connLabel} · ${pkgLabel}`;
        metaRow.append(counts);

        if (dirConnectors.length) {
          const pills = doc.createElement('div');
          pills.id = 'draft-assistant-connectors';
          pills.className = 'draft-assistant-pills';
          for (const c of dirConnectors) {
            if (!c || !c.name) continue;
            const pill = text('span', c.name);
            pill.className = 'draft-assistant-pill mono';
            const toolCount = typeof c.tool_count === 'number'
              ? c.tool_count
              : (Array.isArray(c.tools) ? c.tools.length : 0);
            pill.title = `${c.name}${toolCount ? ` (${toolCount} tools)` : ''}`;
            pills.append(pill);
          }
          metaRow.append(pills);
        }
      }

      if (liveResources) {
        const warnings = Array.isArray(liveResources.warnings) ? liveResources.warnings : [];
        const uiErrors = Array.isArray(liveResources.recent_ui_errors) ? liveResources.recent_ui_errors : [];
        const noticeCount = warnings.length + uiErrors.length;
        if (noticeCount > 0) {
          const healthLink = text('a', `${noticeCount} UI/storage ${noticeCount === 1 ? 'notice' : 'notices'}`);
          healthLink.id = 'draft-assistant-health';
          healthLink.className = 'draft-assistant-health is-warn';
          healthLink.setAttribute('href', '/surface/repos');
          healthLink.dataset.healthTone = 'warn';
          healthLink.title = [...warnings, ...uiErrors.map(e => e?.message || e?.kind || 'UI error')].slice(0, 4).join(' · ');
          metaRow.append(healthLink);
        } else {
          const healthBadge = text('span', 'System healthy');
          healthBadge.id = 'draft-assistant-health';
          healthBadge.className = 'draft-assistant-health is-ok';
          healthBadge.dataset.healthTone = 'ok';
          metaRow.append(healthBadge);
        }
      }

      assistantStrip.append(metaRow);
      renderExtensions();
    }

    function renderExtensions() {
      extensionsList.replaceChildren();
      const dirConnectors = Array.isArray(liveDirectory?.connectors) ? liveDirectory.connectors : [];
      if (!dirConnectors.length) {
        extensionsBox.hidden = true;
        return;
      }
      extensionsBox.hidden = false;
      const syncCount = () => {
        extensionsCount.textContent = selectedConnectors.size > 0
          ? `${selectedConnectors.size} selected`
          : `${dirConnectors.length} available`;
      };
      syncCount();
      for (const c of dirConnectors) {
        if (!c || !c.name) continue;
        const row = doc.createElement('label');
        row.className = 'draft-ext-row';
        row.dataset.connectorRow = c.name;

        const cb = doc.createElement('input');
        cb.type = 'checkbox';
        cb.className = 'draft-ext-check';
        cb.dataset.connectorName = c.name;
        cb.checked = selectedConnectors.has(c.name);
        cb.addEventListener('change', () => {
          if (cb.checked) selectedConnectors.add(c.name);
          else selectedConnectors.delete(c.name);
          syncCount();
          renderPreviewCard();
        });

        const info = doc.createElement('span');
        info.className = 'draft-ext-info';
        const nameEl = text('span', c.name);
        nameEl.className = 'draft-ext-name mono';
        info.append(nameEl);

        const toolNames = Array.isArray(c.tools)
          ? c.tools.map(t => (typeof t === 'string' ? t : (t && t.name) || '')).filter(Boolean)
          : [];
        const toolsText = toolNames.length
          ? toolNames.join(', ')
          : (c.description || (typeof c.tool_count === 'number' && c.tool_count > 0 ? `${c.tool_count} tools` : ''));
        if (toolsText) {
          const toolsEl = text('span', toolsText);
          toolsEl.className = 'draft-ext-tools';
          info.append(toolsEl);
        }

        row.append(cb, info);
        extensionsList.append(row);
      }
    }

    function renderAssistantIntentBanner(intent) {
      assistantIntentBar.replaceChildren();
      const matchedApp = intent?.app || null;
      const matchedConnector = intent?.connector || null;
      const showApp = Boolean(matchedApp && !(mode === 'app' && selectedApp?.name === matchedApp.name));
      const showConn = Boolean(matchedConnector);

      if (!showApp && !showConn) {
        assistantIntentBar.hidden = true;
        return;
      }

      assistantIntentBar.hidden = false;
      if (showApp) {
        const row = doc.createElement('div');
        row.className = 'draft-assistant-intent-row';
        row.append(text('span', `Matches World App: ${matchedApp.title || matchedApp.name}`));
        const switchBtn = text('button', `Switch to ${matchedApp.title || matchedApp.name}`);
        switchBtn.type = 'button';
        switchBtn.id = 'draft-assistant-switch-app';
        switchBtn.className = 'draft-assistant-intent-btn';
        switchBtn.addEventListener('click', () => switchToMatchedApp(matchedApp));
        row.append(switchBtn);
        assistantIntentBar.append(row);
      }

      if (showConn) {
        const row = doc.createElement('div');
        row.className = 'draft-assistant-intent-row';
        const tools = Array.isArray(matchedConnector.tools) ? matchedConnector.tools : [];
        const label = `Available MCP connector: ${matchedConnector.name}`;
        row.append(text('span', label));
        if (tools.length) {
          const toolHint = text('span', tools.slice(0, 4).join(', '));
          toolHint.className = 'draft-assistant-pill mono';
          row.append(toolHint);
        }
        assistantIntentBar.append(row);
      }
    }

    function renderSuggestions() {
      const allApps = combinedApps();
      const activeConnectors = Array.isArray(liveDirectory?.connectors) ? liveDirectory.connectors : [];
      const intent = parseIntent(task?.value || '', {
        presets: catalog,
        repos: availableRepos(),
        apps: allApps,
        connectors: activeConnectors,
        allowances: liveAllowances,
        hosts,
      });

      renderAssistantIntentBanner(intent);

      const chips = [];
      const pendingApplies = [];

      if (intent.app && allApps.length) {
        const already = mode === 'app' && selectedApp?.name === intent.app.name;
        chips.push({
          label: `App: ${intent.app.title || intent.app.name}`,
          applied: already,
          onClick: () => switchToMatchedApp(intent.app),
        });
        if (!already) pendingApplies.push(() => switchToMatchedApp(intent.app));
      }

      if (intent.repo) {
        const curRepo = mode === 'app' ? selectedAppRepo?.repo : preset?.repo;
        const already = curRepo === intent.repo.repo || repoName({ repo: curRepo }) === repoName(intent.repo);
        chips.push({
          label: `Repo: ${repoName(intent.repo)}`,
          applied: already,
          onClick: () => applySuggestedRepo(intent.repo),
        });
        if (!already) pendingApplies.push(() => applySuggestedRepo(intent.repo));
      }

      if (intent.preset) {
        const already = mode === 'preset' && preset?.name === intent.preset.name;
        chips.push({
          label: `Preset: ${intent.preset.name}`,
          applied: already,
          onClick: () => applySuggestedPreset(intent.preset),
        });
        if (!already) pendingApplies.push(() => applySuggestedPreset(intent.preset));
      }

      if (intent.host) {
        const already = host === intent.host;
        chips.push({
          label: `Agent: ${hosts[intent.host]}`,
          applied: already,
          onClick: () => applySuggestedHost(intent.host),
        });
        if (!already) pendingApplies.push(() => applySuggestedHost(intent.host));
      }

      suggestionsBar.replaceChildren();
      if (!chips.length) {
        suggestionsBar.hidden = true;
        return;
      }

      suggestionsBar.hidden = false;
      const lead = text('span', pendingApplies.length ? 'Suggested' : 'Matched');
      lead.className = 'draft-suggestions-lead';
      suggestionsBar.append(lead);

      for (const c of chips) {
        const btn = text('button', c.applied ? `${c.label} ✓` : c.label);
        btn.type = 'button';
        btn.className = 'draft-chip' + (c.applied ? ' is-applied' : ' is-suggested');
        btn.setAttribute('aria-pressed', String(c.applied));
        btn.addEventListener('click', c.onClick);
        suggestionsBar.append(btn);
      }

      if (pendingApplies.length > 1) {
        const applyAll = text('button', 'Apply all');
        applyAll.type = 'button';
        applyAll.className = 'draft-chip is-apply-all';
        applyAll.addEventListener('click', () => {
          for (const fn of pendingApplies) fn();
          renderSuggestions();
          renderPreviewCard();
        });
        suggestionsBar.append(applyAll);
      }
    }

    function onTaskChanged() {
      task?.setCustomValidity?.('');
      renderSuggestions();
      renderPreviewCard();
    }

    // ---------- Voice Input Controls ----------
    function setListeningUI(active, statusMessage = '') {
      isListening = active;
      micBtn.setAttribute('aria-pressed', String(active));
      micBtn.className = 'draft-voice-btn' + (active ? ' is-listening' : '');
      micLabel.textContent = active ? 'Stop' : 'Speak';
      if (active) {
        voiceStatus.hidden = false;
        voiceStatus.className = 'draft-voice-indicator is-listening';
        voiceStatusText.textContent = statusMessage || 'Listening… speak your task clearly';
      } else if (statusMessage) {
        voiceStatus.hidden = false;
        voiceStatus.className = 'draft-voice-indicator';
        voiceStatusText.textContent = statusMessage;
      } else {
        voiceStatus.hidden = true;
        voiceStatusText.textContent = '';
      }
    }

    function stopListening(quiet = false) {
      if (recognition) {
        try { recognition.stop(); } catch (_) { /* ignore */ }
      }
      if (quiet) setListeningUI(false, '');
    }

    if (SpeechRecCtor) {
      micBtn.addEventListener('click', () => {
        if (isListening) {
          stopListening(false);
          return;
        }
        try {
          recognition = new SpeechRecCtor();
          recognition.continuous = true;
          recognition.interimResults = true;
          recognition.lang = win?.navigator?.language || 'en-US';
          capturedVoiceInSession = false;

          recognition.onstart = () => {
            setListeningUI(true, 'Listening… speak what you want the agent to do');
          };

          recognition.onresult = event => {
            let interim = '';
            let finalChunk = '';
            const startIdx = typeof event.resultIndex === 'number' ? event.resultIndex : 0;
            for (let i = startIdx; i < event.results.length; i++) {
              const res = event.results[i];
              const transcript = String(res?.[0]?.transcript || '').trim();
              if (!transcript) continue;
              if (res.isFinal) {
                finalChunk += (finalChunk ? ' ' : '') + transcript;
              } else {
                interim += (interim ? ' ' : '') + transcript;
              }
            }
            if (finalChunk) {
              capturedVoiceInSession = true;
              const existing = task.value;
              const sep = existing && !/\s$/.test(existing) ? ' ' : '';
              task.value = existing + sep + finalChunk;
              onTaskChanged();
            }
            if (isListening) {
              voiceStatusText.textContent = interim ? `Listening: ${interim}` : 'Listening…';
            }
          };

          recognition.onerror = event => {
            const code = event?.error || 'error';
            const msg = code === 'not-allowed' || code === 'service-not-allowed'
              ? 'Microphone access was denied — type your task below.'
              : code === 'no-speech'
                ? 'No speech heard — click Speak to try again or type below.'
                : `Voice input paused (${code}) — you can edit by keyboard.`;
            setListeningUI(false, msg);
            recognition = null;
          };

          recognition.onend = () => {
            const hadVoice = capturedVoiceInSession;
            recognition = null;
            if (isListening) {
              setListeningUI(false, hadVoice ? 'Transcription added — edit freely below.' : '');
            }
            if (hadVoice && readbackEnabled) {
              speakSummary();
            }
          };

          recognition.start();
        } catch (_) {
          setListeningUI(false, 'Could not start voice input — type your task below.');
          recognition = null;
        }
      });
    }

    if (speechSynth) {
      readbackBtn.addEventListener('click', () => {
        readbackEnabled = !readbackEnabled;
        readbackBtn.setAttribute('aria-pressed', String(readbackEnabled));
        readbackBtn.className = 'draft-voice-btn' + (readbackEnabled ? ' is-active' : '');
        if (readbackEnabled) {
          speakSummary();
        } else {
          stopSpeech();
        }
      });
    }

    // ---------- Live Surface Metadata Fetch (/surface/presets.json, /surface/allowances.json, /surface/directory.json, /surface/resources.json) ----------
    async function refreshLiveSurfaceData() {
      const fetchFn = win?.fetch;
      if (typeof fetchFn !== 'function') return;
      const opts = { cache: 'no-store', credentials: 'omit' };
      try {
        const [presRes, alRes, dirRes, resRes] = await Promise.all([
          fetchFn('/surface/presets.json', opts).catch(() => null),
          fetchFn('/surface/allowances.json', opts).catch(() => null),
          fetchFn('/surface/directory.json', opts).catch(() => null),
          fetchFn('/surface/resources.json', opts).catch(() => null),
        ]);
        let changed = false;
        if (presRes && presRes.ok) {
          const data = await presRes.json().catch(() => null);
          if (data && Array.isArray(data.presets)) {
            catalog = mergeLivePresets(catalog, data.presets);
            if (preset?.name) {
              preset = catalog.find(p => p.name === preset.name) || catalog[0] || preset;
            } else if (!preset && catalog.length) {
              preset = catalog[0];
            }
            changed = true;
          }
        }
        if (alRes && alRes.ok) {
          const data = await alRes.json().catch(() => null);
          if (data && Array.isArray(data.allowances)) {
            liveAllowances = data.allowances;
            changed = true;
          }
        }
        if (dirRes && dirRes.ok) {
          const data = await dirRes.json().catch(() => null);
          if (data && typeof data === 'object') {
            liveDirectory = {
              apps: Array.isArray(data.apps) ? data.apps : [],
              connectors: Array.isArray(data.connectors) ? data.connectors : [],
              packages: Array.isArray(data.packages) ? data.packages : [],
            };
            changed = true;
          }
        }
        if (resRes && resRes.ok) {
          const data = await resRes.json().catch(() => null);
          if (data && typeof data === 'object') {
            liveResources = data;
            changed = true;
          }
        }
        liveLoaded = true;
        if (changed) {
          renderAssistantStrip();
          syncModeTabs();
          syncComposeButton();
          if (mode === 'preset' && preset && !form.hidden) {
            showPresetRepos();
            showPresets(preset);
          } else {
            renderSuggestions();
            renderPreviewCard();
          }
        }
      } catch (_) {
        // Non-fatal: composer works offline/standalone with embedded data-catalog.
      }
    }

    // ---------- Existing Composer Selection Logic ----------
    function showHosts(defaultHost, defaultLabel) {
      hostsArea.replaceChildren();
      for (const [key, label] of Object.entries(hosts)) {
        radio(hostsArea, 'host', label, key === defaultHost ? defaultLabel : 'Host override', key === host, () => {
          host = key;
          if (mode === 'preset' && preset) {
            model.value = host === preset.host ? (preset.model || '') : '';
          }
          renderSuggestions();
          renderPreviewCard();
        });
      }
    }

    function choosePreset(p) {
      preset = p;
      host = p.host && hosts[p.host] ? p.host : 'claude';
      const parentEl = byId('draft-parent');
      if (parentEl) parentEl.textContent = repoName(p) + ' / ' + p.base + ' @ ' + (p.commit || 'HEAD').slice(0, 8);
      ttl.value = String((p.seconds || 3600) / 60);
      model.value = p.model || '';
      authorityArea.replaceChildren(consent(p));
      showHosts(preset.host, 'Preset host');
      renderSuggestions();
      renderPreviewCard();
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
      const area = byId('draft-presets');
      if (!area) return;
      area.replaceChildren();
      if (!first) return;
      for (const p of catalog.filter(p => p.repo === first.repo && p.base === first.base)) {
        radio(area, 'preset', p.name, authority(p), p === first, () => choosePreset(p));
      }
      choosePreset(first);
    }

    function renderAppRepos(repos, chosen) {
      reposArea.replaceChildren();
      for (const r of repos) {
        radio(reposArea, 'repo', repoName(r), `${r.base} @ ${String(r.commit || 'HEAD').slice(0, 8)}`, r === chosen, () => {
          selectedAppRepo = r;
          const parentEl = byId('draft-parent');
          if (parentEl) parentEl.textContent = `${repoName(r)} / ${r.base} @ ${String(r.commit || 'HEAD').slice(0, 8)}`;
          renderSuggestions();
          renderPreviewCard();
        });
      }
      if (chosen) {
        const parentEl = byId('draft-parent');
        if (parentEl) parentEl.textContent = `${repoName(chosen)} / ${chosen.base} @ ${String(chosen.commit || 'HEAD').slice(0, 8)}`;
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
      renderSuggestions();
      renderPreviewCard();
    }

    function renderAppCards() {
      if (!appsArea) return;
      appsArea.replaceChildren();
      for (const a of apps) {
        const card = doc.createElement('label');
        card.className = 'draft-app-card' + (selectedApp?.name === a.name ? ' is-selected' : '');
        const input = doc.createElement('input');
        input.type = 'radio';
        input.name = 'draft-app-choice';
        input.value = a.name;
        input.checked = selectedApp?.name === a.name;
        input.addEventListener('change', () => chooseApp(a));
        const body = doc.createElement('div');
        body.className = 'draft-app-card-body';
        const head = doc.createElement('div');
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
      renderSuggestions();
      renderPreviewCard();
      task.focus?.();
    }

    modeAppBtn?.addEventListener('click', () => setMode('app'));
    modePresetBtn?.addEventListener('click', () => setMode('preset'));

    if (catalog.length > 0) {
      showPresetRepos();
      showPresets(preset);
    } else {
      renderPreviewCard();
    }
    syncModeTabs();
    syncComposeButton();

    if (openBtn) {
      openBtn.onclick = () => {
        edit();
        if (mode === 'app' && apps.length > 0) setMode('app', selectedApp?.name || '');
        else if (catalog.length > 0) setMode('preset');
        refreshLiveSurfaceData();
        dialog.showModal();
      };
    }

    const closeBtn = byId('draft-close');
    if (closeBtn) {
      closeBtn.onclick = () => {
        stopListening(true);
        stopSpeech();
        dialog.close();
      };
    }
    dialog.addEventListener?.('close', () => {
      stopListening(true);
      stopSpeech();
    });

    form.onsubmit = event => {
      event.preventDefault();
      stopListening(true);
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
        const cmdBox = doc.createElement('div');
        cmdBox.className = 'draft-launch-box';
        const cmdHead = text('h3', 'Attended terminal launch command');
        const cmdPre = text('pre', scriptText);
        cmdPre.className = 'draft-launch-pre';
        cmdBox.append(cmdHead, cmdPre);

        const actions = doc.createElement('div');
        actions.className = 'draft-review-actions';

        const previewBtn = text('button', 'Open in App Mode preview →');
        previewBtn.type = 'button';
        previewBtn.className = 'draft-primary';
        previewBtn.onclick = () => {
          const appName = selectedApp.name;
          dialog.close();
          edit();
          win?.__worldOpenAppPreview?.(appName, openBtn);
        };

        const copyBtn = text('button', 'Copy launch command');
        copyBtn.type = 'button';
        copyBtn.onclick = () => {
          win?.navigator?.clipboard?.writeText?.(scriptText)?.then(() => {
            copyBtn.textContent = 'Copied launch command ✓';
            setTimeout(() => { copyBtn.textContent = 'Copy launch command'; }, 2200);
          });
        };

        const pinBtn = text('button', 'Pin draft card on Heads');
        pinBtn.type = 'button';
        pinBtn.onclick = () => {
          if (typeof win?.__worldPinDraft === 'function') {
            const pinned = win.__worldPinDraft(repoObj.commit || '', `World app: ${selectedApp.name} — ${promptText.split('\n')[0]}`);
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
        title.focus?.();
        if (review.parentElement) review.parentElement.scrollTop = 0;
        if (readbackEnabled) speakSummary();
        return;
      }

      if (!preset) return;
      title.textContent = 'Review & launch episode';
      const al = allowanceStatus(preset.name, liveAllowances);
      const summary = text('dl', '');
      let agentSummaryDd = null;
      for (const [label, value] of [
        ['Repository', preset.repo],
        ['Base', preset.base + ' @ ' + (preset.commit || 'HEAD')],
        ['Preset', preset.name],
        ['Approval', al.label],
        ['Agent', (hosts[host] || host) + ' · ' + (chosenModel || 'Host default')],
        ['Lifetime', seconds + ' seconds'],
        ['Exec profile', preset.profile || 'None'],
      ]) {
        const dd = text('dd', value);
        if (label === 'Agent') agentSummaryDd = dd;
        summary.append(text('dt', label), dd);
      }

      const overridesBox = doc.createElement('div');
      overridesBox.className = 'draft-launch-overrides';

      const agentField = doc.createElement('div');
      agentField.className = 'draft-override-field';
      const agentLabel = text('label', 'Agent');
      agentLabel.setAttribute('for', 'draft-agent-select');
      const agentSelect = doc.createElement('select');
      agentSelect.id = 'draft-agent-select';
      agentSelect.className = 'draft-override-select';
      const presetDefaultText = preset.host && hosts[preset.host]
        ? `Preset default (${hosts[preset.host]})`
        : 'Preset default';
      for (const [val, label] of [
        ['', presetDefaultText],
        ['agy', 'Antigravity (agy)'],
        ['claude', 'Claude Code'],
        ['codex', 'Codex'],
      ]) {
        const opt = text('option', label);
        opt.value = val;
        agentSelect.append(opt);
      }
      agentSelect.value = host && host !== preset.host ? host : '';
      agentField.append(agentLabel, agentSelect);

      const modelField = doc.createElement('div');
      modelField.className = 'draft-override-field';
      const modelLabel = text('label', 'Model');
      modelLabel.setAttribute('for', 'draft-model-input');
      const modelInput = doc.createElement('input');
      modelInput.id = 'draft-model-input';
      modelInput.type = 'text';
      modelInput.className = 'draft-override-input';
      modelInput.placeholder = preset.model || 'Model override (optional)';
      modelInput.value = chosenModel && chosenModel !== (preset.model || '') ? chosenModel : '';
      modelField.append(modelLabel, modelInput);

      overridesBox.append(agentField, modelField);

      const effectiveLaunchAgent = () => (agentSelect.value || '').trim() || preset.host || '';
      const effectiveLaunchModel = () => (modelInput.value || '').trim() || preset.model || '';
      const currentLaunchScript = () => buildLaunchScript(
        preset,
        effectiveLaunchAgent() || host,
        effectiveLaunchModel(),
        seconds,
        promptText
      );

      let scriptText = currentLaunchScript();
      const cmdBox = doc.createElement('div');
      cmdBox.className = 'draft-launch-box';
      const cmdHead = text('h3', 'Attended terminal launch command');
      const cmdPre = text('pre', scriptText);
      cmdPre.className = 'draft-launch-pre';
      cmdBox.append(cmdHead, cmdPre);

      const syncLaunchOverrides = () => {
        const effAgent = effectiveLaunchAgent() || host;
        const effModel = effectiveLaunchModel();
        if (agentSummaryDd) {
          agentSummaryDd.textContent = (hosts[effAgent] || effAgent) + ' · ' + (effModel || 'Host default');
        }
        scriptText = currentLaunchScript();
        cmdPre.textContent = scriptText;
      };
      agentSelect.addEventListener('change', syncLaunchOverrides);
      modelInput.addEventListener('input', syncLaunchOverrides);

      const launchStatus = doc.createElement('div');
      launchStatus.id = 'draft-launch-status';
      launchStatus.className = 'draft-launch-status';
      launchStatus.setAttribute('role', 'status');
      launchStatus.setAttribute('aria-live', 'polite');
      launchStatus.hidden = true;

      const actions = doc.createElement('div');
      actions.className = 'draft-review-actions';

      const launchBtn = text('button', 'Launch episode');
      launchBtn.type = 'button';
      launchBtn.id = 'draft-launch-btn';
      launchBtn.className = 'draft-primary';
      launchBtn.onclick = async () => {
        const fetchFn = win?.fetch;
        if (typeof fetchFn !== 'function') {
          launchStatus.hidden = false;
          launchStatus.dataset.tone = 'error';
          launchStatus.replaceChildren(text('span', 'Browser fetch is unavailable — copy the terminal launch command above.'));
          return;
        }
        launchBtn.disabled = true;
        launchBtn.textContent = 'Launching…';
        launchStatus.hidden = false;
        launchStatus.dataset.tone = 'pending';
        launchStatus.replaceChildren(text('span', 'Launching episode…'));
        const payload = {
          preset: preset.name,
          task: promptText,
        };
        if (selectedConnectors.size > 0) payload.connectors = [...selectedConnectors];
        const selectedAgent = effectiveLaunchAgent();
        const selectedModel = effectiveLaunchModel();
        if (selectedAgent) payload.agent = selectedAgent;
        if (selectedModel) payload.model = selectedModel;
        try {
          const res = await fetchFn('/surface/episode-launch', {
            method: 'POST',
            credentials: 'omit',
            cache: 'no-store',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload),
          });
          const data = await res.json().catch(() => null);
          if (res.ok) {
            launchStatus.dataset.tone = 'ok';
            const headsLink = text('a', 'Open Heads →');
            headsLink.setAttribute('href', '/surface#heads');
            headsLink.className = 'draft-launch-link';
            headsLink.onclick = () => {
              dialog.close();
              edit();
            };
            launchStatus.replaceChildren(
              text('span', 'Launched! Appearing on Heads shortly… '),
              headsLink
            );
            launchBtn.textContent = 'Launched ✓';
            return;
          }
          const reason = (data && (data.reason || data.error)) || `Launch refused (HTTP ${res.status})`;
          launchStatus.dataset.tone = 'error';
          const nodes = [text('span', reason)];
          const errClass = data?.error || '';
          if (res.status === 403 || errClass.startsWith('Allowance') || String(reason).includes('/surface/repos')) {
            const reposLink = text('a', 'Manage standing allowances →');
            reposLink.setAttribute('href', '/surface/repos');
            reposLink.className = 'draft-launch-link';
            nodes.push(text('span', ' '), reposLink);
          }
          launchStatus.replaceChildren(...nodes);
          launchBtn.disabled = false;
          launchBtn.textContent = 'Launch episode';
        } catch (_) {
          launchStatus.dataset.tone = 'error';
          launchStatus.replaceChildren(text('span', 'Could not reach the World daemon — check that ailang-worldd is running.'));
          launchBtn.disabled = false;
          launchBtn.textContent = 'Launch episode';
        }
      };

      const copyBtn = text('button', 'Copy launch command');
      copyBtn.type = 'button';
      copyBtn.onclick = () => {
        win?.navigator?.clipboard?.writeText?.(scriptText)?.then(() => {
          copyBtn.textContent = 'Copied launch command ✓';
          setTimeout(() => { copyBtn.textContent = 'Copy launch command'; }, 2200);
        });
      };
      const pinBtn = text('button', 'Pin draft card on Heads');
      pinBtn.type = 'button';
      pinBtn.onclick = () => {
        if (typeof win?.__worldPinDraft === 'function') {
          const pinned = win.__worldPinDraft(preset.commit || '', promptText.split('\n')[0]);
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
      actions.append(launchBtn, copyBtn, pinBtn, editButton);

      const note = text('p', al.covered
        ? 'This preset is covered by an active standing allowance: click Launch episode to start immediately from the browser, or copy the terminal command above.'
        : 'Launching from the browser requires an active standing allowance on /surface/repos. You can also copy the terminal command above and approve with your passkey in Needs you.');
      note.className = 'draft-note';
      review.replaceChildren(text('h2', promptText), summary, overridesBox, consent(preset), cmdBox, note, launchStatus, actions);
      title.focus?.();
      if (review.parentElement) review.parentElement.scrollTop = 0;
      if (readbackEnabled) speakSummary();
    };

    task.oninput = () => onTaskChanged();
    ttl.oninput = () => { ttl.setCustomValidity(''); renderPreviewCard(); };
    model.oninput = () => renderPreviewCard();

    const api = {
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
        renderSuggestions();
        renderPreviewCard();
      },
      setLiveSurfaceData({ presets, allowances, directory, resources } = {}) {
        if (Array.isArray(presets)) {
          catalog = mergeLivePresets(catalog, presets);
          if (preset?.name) {
            preset = catalog.find(p => p.name === preset.name) || catalog[0] || preset;
          } else if (!preset && catalog.length) {
            preset = catalog[0];
          }
        }
        if (Array.isArray(allowances)) {
          liveAllowances = allowances;
        }
        if (directory && typeof directory === 'object') {
          liveDirectory = {
            apps: Array.isArray(directory.apps) ? directory.apps : [],
            connectors: Array.isArray(directory.connectors) ? directory.connectors : [],
            packages: Array.isArray(directory.packages) ? directory.packages : [],
          };
        }
        if (resources && typeof resources === 'object') {
          liveResources = resources;
        }
        renderAssistantStrip();
        syncModeTabs();
        syncComposeButton();
        if (mode === 'preset' && preset) {
          showPresetRepos();
          showPresets(preset);
        } else {
          renderSuggestions();
          renderPreviewCard();
        }
      },
      refreshLiveSurfaceData,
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
        onTaskChanged();
        if (!liveLoaded) refreshLiveSurfaceData();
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
      getSummary: currentSummary,
      getSelectedConnectors: () => [...selectedConnectors],
    };

    if (win) {
      win.WorldComposer = api;
      if (typeof win.__worldAppsSnapshot === 'function') {
        const snap = win.__worldAppsSnapshot();
        if (snap?.apps?.length) api.setApps(snap.apps, snap.repos);
      }
    }
    return api;
  }

  if (typeof document !== 'undefined' && typeof window !== 'undefined') {
    mountComposer(document, window);
  }

  if (typeof module === 'object' && module.exports && Object.keys(module.exports).length === 0) {
    module.exports = {
      STARTER_TEMPLATES,
      buildFixUIIssueTemplate,
      applyTemplateText,
      mergeLivePresets,
      allowanceStatus,
      parseIntent,
      buildReadbackText,
      mountComposer,
    };
  }
})();
