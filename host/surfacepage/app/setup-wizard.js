// World Setup: the checklist at /surface#setup, the "Finish World Setup" banner, and the default
// start view that the checklist and the Appearance popover both set. It only reads
// GET /surface/setup-status.json; every fix is a command the operator copies into a terminal.
(() => {
  'use strict';

  const STATUS_URL = '/surface/setup-status.json';
  const STATUS_SCHEMA = 'world/surface-setup-status/v1';
  const START_KEY = 'world.defaultStartView';
  const DISMISS_KEY = 'world.setupDismissed';
  const START_VIEWS = Object.freeze([
    Object.freeze({ value: 'timeline', label: 'Timeline', note: 'Every step and merge, in order', url: '' }),
    Object.freeze({ value: 'heads', label: 'Heads', note: 'Branches in flight', url: '/surface#heads' }),
    Object.freeze({ value: 'apps', label: 'Apps', note: 'Your apps and their recent runs', url: '/surface#apps' }),
    Object.freeze({ value: 'assistant', label: 'Assistant', note: 'Ask World in plain language', url: '/surface#assistant' }),
    Object.freeze({ value: 'repos', label: 'Repos', note: 'Repositories, presets and allowances', url: '/surface/repos' }),
  ]);
  const START_NOTE = 'Apps is recommended for day-to-day use.';
  const BADGES = Object.freeze({ ready: 'Ready', action: 'Action needed', optional: 'Optional' });

  // ---------- Pure part ----------
  function storageGet(storage, key) {
    try { return storage ? storage.getItem(key) : null; } catch (_) { return null; }
  }
  function storageSet(storage, key, value) {
    try { storage.setItem(key, value); return true; } catch (_) { return false; }
  }
  // The start view this browser chose, or '' when it has not chosen one.
  function chosenStartView(storage) {
    const v = storageGet(storage, START_KEY);
    return START_VIEWS.some(s => s.value === v) ? v : '';
  }
  const readStartView = storage => chosenStartView(storage) || 'timeline';
  function writeStartView(storage, value) {
    return START_VIEWS.some(s => s.value === value) && storageSet(storage, START_KEY, value);
  }

  const isBareSurface = loc => Boolean(loc) && loc.pathname === '/surface' && !loc.search && !loc.hash;

  // Where a page load should go instead of the timeline, or ''. Only a bare /surface moves. A link
  // from the repos page to /surface means the timeline, and Back returns to what was left.
  function startURL({ location: loc, referrer = '', navigation = '', view = 'timeline' }) {
    if (!isBareSurface(loc) || navigation === 'back_forward') return '';
    try {
      const from = new URL(referrer);
      if (from.origin === loc.origin && from.pathname === '/surface/repos') return '';
    } catch (_) { /* no referrer */ }
    return START_VIEWS.find(s => s.value === view)?.url || '';
  }

  const firstLine = s => String(s || '').split('\n')[0].trim();
  const count = (n, one, many) => `${n} ${n === 1 ? one : many || one + 's'}`;
  const isStatus = s => Boolean(s) && s.schema === STATUS_SCHEMA;
  const unread = (s, section) => (s.unavailable || []).includes(section);

  // The same page on localhost, when this one is on a loopback IP address.
  function localhostOrigin(host) {
    const m = /^(?:127\.0\.0\.1|\[::1\])(:\d+)?$/.exec(String(host || ''));
    return m ? `http://localhost${m[1] || ''}` : '';
  }
  function switchOriginURL(host) {
    const origin = localhostOrigin(host);
    return origin && `${origin}/surface#setup`;
  }

  // Setup is unfinished when the page can tell that nobody can approve, or that nothing can launch.
  const noPasskey = s => !unread(s, 'credentials') && !unread(s, 'passkey') && s.passkey.enrolledCount === 0;
  const needsSetup = s => isStatus(s) && (noPasskey(s) || s.repos.presetCount === 0);

  function coreStep(s) {
    const lines = [
      `Daemon ${s.daemon?.version || 'version unknown'}${s.daemon?.build ? ` · build ${s.daemon.build.slice(0, 12)}` : ''}`,
      s.store.interpreterVersion ? `Interpreter pinned: ${firstLine(s.store.interpreterVersion)}` : 'No AILANG interpreter is pinned.',
      s.store.toolVersion ? `Workspace tool pinned: ${firstLine(s.store.toolVersion)}` : 'No workspace AILANG tool is pinned.',
      s.store.hasHead ? 'World head: selected' : 'World head: none yet',
      s.store.hasTransitions ? 'Transitions: published' : 'Transitions: none published yet',
    ];
    if (unread(s, 'store')) lines.push('Part of the store could not be read. The daemon log has the reason.');
    const ok = s.store.hasHead && Boolean(s.store.interpreterVersion) && !unread(s, 'store');
    return { id: 'core', title: 'Core Store & Pins', badge: ok ? 'ready' : 'action', lines,
      commands: [{ label: 'Check the daemon', text: 'ailang-worldd doctor --quick' }] };
  }

  function passkeyStep(s) {
    const { origin, passkey } = s;
    const lines = [], links = [], commands = [];
    const here = switchOriginURL(origin.host);
    if (unread(s, 'credentials') || unread(s, 'passkey')) {
      lines.push('The enrolled passkeys could not be read. The daemon log has the reason.');
      return { id: 'passkey', title: 'Passkey & localhost Origin', badge: 'action', lines, links, commands };
    }
    if (!origin.passkeyOriginReady) {
      lines.push(`This page is open on ${origin.host}. Browsers do not offer passkeys on an IP address.`);
      if (here) links.push({ label: `Switch to ${here}`, href: here, primary: true });
    }
    const active = passkey.approvers.filter(a => a.active);
    if (!passkey.enrolledCount) lines.push('No passkey is enrolled, so nothing can be approved in the browser.');
    else if (passkey.matchingOriginCount) lines.push(`${count(passkey.matchingOriginCount, 'passkey')} can approve from this page.`);
    else lines.push(`${count(passkey.enrolledCount, 'passkey')} enrolled, but not for ${origin.origin}.`);
    for (const a of active) lines.push(`${a.name} · ${a.format}${a.origin ? ` · ${a.origin}` : ''}`);
    const ready = origin.passkeyOriginReady && passkey.matchingOriginCount > 0;
    const target = origin.passkeyOriginReady ? origin.origin : localhostOrigin(origin.host);
    // An enrolled passkey elsewhere needs a switch of page, not another enrolment.
    const enrolledThere = !origin.passkeyOriginReady && active.some(a => a.origin === target);
    if (!enrolledThere && target) {
      const names = new Set(passkey.approvers.map(a => a.name)); // names are never reused
      let name = 'laptop';
      for (let i = 2; names.has(name); i++) name = `laptop-${i}`;
      commands.push({ label: ready ? 'Enroll another passkey' : 'Enroll a passkey', text: `ailang-worldd approver enroll --name ${name} --format webauthn --origin ${target}` });
      lines.push('In Safari or Chrome: 1. open the link the command prints and create the passkey, 2. save the file the page offers, 3. type the code the page shows into the terminal. Save the file before you enter the code.');
    }
    return { id: 'passkey', title: 'Passkey & localhost Origin', badge: ready ? 'ready' : 'action', lines, links, commands };
  }

  const RUNNER_LINES = {
    ready: 'The runner is answering. Start and Finish both work from this page.',
    'start-only': 'The runner can start episodes, but Finish is not ready.',
    'finish-only': 'The runner can finish episodes, but Start is not ready.',
    unavailable: 'The runner is installed but not answering.',
    'not-installed': 'Not installed. Install it to start and finish episodes from the browser.',
    unknown: 'The runner’s state could not be read. The daemon log has the reason.',
  };
  function runnerStep(s) {
    const r = s.runner, commands = [];
    const badge = r.startReady && r.finishReady ? 'ready' : r.status === 'not-installed' ? 'optional' : 'action';
    if (r.installed) commands.push({ label: 'Check the runner', text: 'ailang-worldd service runner status' });
    if (badge !== 'ready') commands.push({ label: 'Install the runner', text: 'ailang-worldd service runner init && ailang-worldd service runner install --config ~/.ailang-world/runner.json' });
    return { id: 'runner', title: 'Operator Runner (UI Start & Finish)', badge, commands,
      lines: [RUNNER_LINES[r.status] || RUNNER_LINES.unknown, `Start: ${r.startReady ? 'ready' : 'not ready'} · Finish: ${r.finishReady ? 'ready' : 'not ready'}`] };
  }

  function reposStep(s) {
    const r = s.repos;
    const commands = [
      { label: 'Add an exec profile', text: 'ailang-worldd profile init --repo /path/to/repo --project my-repo' },
      { label: 'Add a launch preset', text: 'ailang-worldd preset init my-repo --repo /path/to/repo --base dev' },
    ];
    const lines = [`${count(r.profileCount, 'exec profile')} · ${count(r.presetCount, 'launch preset')} · ${count(r.activeAllowanceCount, 'active allowance')}`];
    if (r.staleAllowanceCount) lines.push(`${count(r.staleAllowanceCount, 'allowance')} no longer ${r.staleAllowanceCount === 1 ? 'matches its' : 'match their'} preset or profile. Renew on the Repos page.`);
    if (unread(s, 'credentials') || unread(s, 'allowances')) lines.push('The standing allowances could not be read.');
    return { id: 'repos', title: 'Repositories, Profiles & Allowances', badge: r.profileCount && r.presetCount ? 'ready' : 'action', lines, commands,
      links: [{ label: 'Open Repos', href: '/surface/repos' }] };
  }

  function appsStep(s) {
    const lines = [s.apps.installedCount ? `Installed: ${s.apps.installedNames.join(', ')}` : 'No extra apps are installed.',
      'Assistant, Docparse and AgentQ are built in.'];
    if (unread(s, 'apps')) lines[0] = 'The app catalog could not be read. The daemon log has the reason.';
    return { id: 'apps', title: 'World Apps & Assistant', badge: unread(s, 'apps') ? 'action' : s.apps.installedCount ? 'ready' : 'optional', lines, commands: [],
      links: [{ label: 'Open Apps', href: '/surface#apps' }, { label: 'Open Assistant', href: '/surface#assistant' }] };
  }

  const startStep = chosen => ({ id: 'start', title: 'Default Start Screen', badge: chosen ? 'ready' : 'optional',
    lines: [`What a plain /surface opens in this browser. ${START_NOTE}`], commands: [], links: [], startView: chosen || 'timeline' });

  // The six steps for one status. Without a status only the start screen can be shown.
  function setupSteps(status, chosen) {
    const start = startStep(chosen);
    if (!isStatus(status)) return [start];
    return [coreStep, passkeyStep, runnerStep, reposStep, appsStep].map(f => ({ links: [], ...f(status) })).concat(start);
  }

  // ---------- Page ----------
  function createSetupWizard(doc, win) {
    const store = () => { try { return win.localStorage; } catch (_) { return null; } };
    const state = { space: null, status: null, raw: '', error: '', loading: false, seq: 0, toggled: new Map() };
    const el = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text != null) node.textContent = String(text);
      return node;
    };

    async function fetchStatus() {
      const res = await win.fetch(STATUS_URL, { credentials: 'omit', cache: 'no-store' });
      const raw = await res.text();
      let body = null;
      try { body = JSON.parse(raw); } catch (_) { /* reported below */ }
      if (!res.ok || !isStatus(body)) throw new Error(body?.reason || `the setup status answered HTTP ${res.status}`);
      return { raw, body };
    }

    async function load() {
      const seq = ++state.seq;
      state.loading = true;
      if (!state.status) render();
      try {
        const { raw, body } = await fetchStatus();
        if (seq !== state.seq) return;
        const changed = raw !== state.raw || state.error;
        Object.assign(state, { raw, status: body, error: '', loading: false });
        if (changed) render(); // an unchanged page keeps its focus and selection
        if (!needsSetup(body)) hideBanner();
      } catch (e) {
        if (seq !== state.seq) return;
        Object.assign(state, { error: e?.message || 'network error', loading: false });
        render();
      }
    }

    function copyRow(command) {
      const row = el('div', 'setup-cmd');
      const code = el('code', '', command.text);
      const btn = el('button', 'setup-copy', 'Copy');
      btn.type = 'button';
      btn.setAttribute('aria-label', `Copy: ${command.label}`);
      btn.addEventListener('click', async () => {
        try { await win.navigator.clipboard.writeText(command.text); btn.textContent = 'Copied ✓'; }
        catch (_) { btn.textContent = 'Select the text to copy'; }
        win.setTimeout(() => { btn.textContent = 'Copy'; }, 1800);
      });
      row.append(el('span', 'setup-cmd-label', command.label), code, btn);
      return row;
    }

    function startChoices(current) {
      const group = el('div', 'setup-start');
      group.setAttribute('role', 'radiogroup');
      group.setAttribute('aria-label', 'Default start screen');
      for (const s of START_VIEWS) {
        const label = el('label', 'setup-start-option');
        const input = el('input');
        input.type = 'radio';
        input.name = 'world-start-view';
        input.value = s.value;
        input.checked = s.value === current;
        input.addEventListener('change', () => {
          if (!input.checked) return;
          const saved = writeStartView(store(), s.value);
          syncStart(saved ? '' : 'This browser does not allow the page to keep the choice.');
        });
        const words = el('span', 'setup-start-words');
        words.append(el('strong', '', s.value === 'apps' ? `${s.label} · recommended` : s.label), el('span', '', s.note));
        label.append(input, words);
        group.append(label);
      }
      return group;
    }

    function stepCard(step, number) {
      const item = el('li', 'setup-step');
      item.setAttribute('data-setup-step', step.id);
      item.setAttribute('data-badge', step.badge);
      const box = el('details');
      box.open = state.toggled.has(step.id) ? state.toggled.get(step.id) : step.badge !== 'ready' || step.id === 'start';
      const head = el('summary');
      head.append(el('span', 'setup-num', number), el('span', 'setup-step-title', step.title), el('span', `setup-badge is-${step.badge}`, BADGES[step.badge]));
      head.addEventListener('click', () => state.toggled.set(step.id, !box.open));
      const body = el('div', 'setup-step-body');
      for (const line of step.lines) body.append(el('p', '', line));
      if (step.startView) body.append(startChoices(step.startView));
      if (step.links.length) {
        const links = el('div', 'setup-links');
        for (const l of step.links) {
          const a = el('a', l.primary ? 'setup-link is-primary' : 'setup-link', l.label);
          a.href = l.href;
          links.append(a);
        }
        body.append(links);
      }
      for (const c of step.commands) body.append(copyRow(c));
      box.append(head, body);
      item.append(box);
      return item;
    }

    function render() {
      const space = state.space;
      if (!space) return;
      const steps = setupSteps(state.status, chosenStartView(store()));
      const wrap = el('div', 'setup-wrap');
      const head = el('header', 'setup-head');
      const title = el('h1', '', 'Set up World');
      title.tabIndex = -1;
      const again = el('button', 'setup-again', 'Check again');
      again.type = 'button';
      again.addEventListener('click', () => { void load(); });
      const words = el('p', 'setup-progress');
      words.setAttribute('role', 'status');
      if (state.error) words.textContent = `The setup status could not be read: ${state.error}`;
      else if (!state.status) words.textContent = 'Checking this World…';
      else {
        const todo = steps.filter(s => s.badge === 'action').length;
        words.textContent = todo ? `${count(todo, 'step needs', 'steps need')} action. Run the commands in a terminal, then check again.` : 'Nothing needs action.';
      }
      head.append(title, again, words);
      const list = el('ol', 'setup-steps');
      const first = 7 - steps.length;
      steps.forEach((s, i) => list.append(stepCard(s, first + i)));
      wrap.append(head, list);
      space.replaceChildren(wrap);
    }

    // After a choice: the badge changes, the radios keep their focus.
    function syncStart(problem = '') {
      const chosen = chosenStartView(store());
      const item = state.space?.querySelector('[data-setup-step="start"]');
      if (!item) return;
      const badge = item.querySelector('.setup-badge'), step = startStep(chosen);
      item.setAttribute('data-badge', step.badge);
      badge.className = `setup-badge is-${step.badge}`;
      badge.textContent = BADGES[step.badge];
      item.querySelector('.setup-step-body p').textContent = problem || step.lines[0];
      for (const input of item.querySelectorAll('input')) input.checked = input.value === step.startView;
    }

    function open(space) {
      state.space = space;
      render();
      void load();
    }

    // ---------- Banner ----------
    function hideBanner() {
      const banner = doc.getElementById('setup-banner');
      if (!banner || banner.hidden) return;
      banner.hidden = true;
      win.dispatchEvent(new win.Event('resize')); // the stage below grew
    }
    // A first load of a bare /surface offers the checklist, above the view and never instead of it.
    async function offerBanner() {
      const banner = doc.getElementById('setup-banner');
      if (!banner || storageGet(store(), DISMISS_KEY) === '1') return;
      let body;
      try { ({ body } = await fetchStatus()); } catch (_) { return; }
      if (!needsSetup(body)) return;
      const link = el('a', 'setup-banner-link', 'Finish World Setup →');
      link.href = '/surface#setup';
      const close = el('button', 'setup-banner-close', '×');
      close.type = 'button';
      close.setAttribute('aria-label', 'Dismiss the setup reminder');
      close.addEventListener('click', () => { storageSet(store(), DISMISS_KEY, '1'); hideBanner(); });
      const why = noPasskey(body) ? 'No passkey is enrolled yet.' : 'No launch preset exists yet.';
      banner.replaceChildren(el('span', '', why), link, close);
      banner.hidden = false;
      win.dispatchEvent(new win.Event('resize'));
    }

    // Coming back from the terminal re-checks an open page.
    win.addEventListener('focus', () => { if (state.space && !state.space.hidden && !state.loading) void load(); });

    return { open, load, syncStart, offerBanner, state };
  }

  globalThis.WorldSetupWizard = { START_VIEWS, START_NOTE, START_KEY, DISMISS_KEY, chosenStartView, readStartView, writeStartView,
    isBareSurface, startURL, switchOriginURL, needsSetup, setupSteps, createSetupWizard };
})();
