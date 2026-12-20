// In-Surface Click-to-Report UI Feedback Picker.
// Lets operators click any element in /surface, mark it 👍 Looks good or 👎 Needs work,
// attach a short note, and persist it to GET /surface/ui-feedback.json + POST /surface/ui-feedback.
(() => {
  'use strict';

  const FEEDBACK_GET_URL = '/surface/ui-feedback.json';
  const FEEDBACK_POST_URL = '/surface/ui-feedback';
  const TELEMETRY_POST_URL = '/surface/ui-telemetry';

  const MAX_SELECTOR_LEN = 200;
  const MAX_LABEL_LEN = 120;
  const MAX_ROUTE_LEN = 200;
  const MAX_VIEW_MODE_LEN = 40;
  const MAX_VIEWPORT_LEN = 40;
  const MAX_COMMENT_LEN = 500;
  const MAX_TELEMETRY_MSG_LEN = 180;
  const MAX_CLICK_TRAIL = 12;
  const MAX_RECENT_ERRORS = 10;
  const ATTACH_CLICK_TRAIL = 10;
  const ATTACH_RECENT_ERRORS = 8;

  function clampText(s, maxLen) {
    const clean = String(s || '').replace(/\s+/g, ' ').trim();
    if (clean.length <= maxLen) return clean;
    return clean.slice(0, Math.max(0, maxLen - 1)).trimEnd() + '…';
  }

  function isSimpleIdent(s) {
    return /^[A-Za-z_-][A-Za-z0-9_-]*$/.test(s);
  }

  function buildCompactSelector(el) {
    if (!el || !el.tagName) return '';
    const parts = [];
    let cur = el;
    let depth = 0;
    while (cur && cur.nodeType === 1 && depth < 4) {
      const tag = String(cur.tagName || '').toLowerCase();
      if (!tag || tag === 'html' || tag === 'body') break;
      if (cur.id && isSimpleIdent(cur.id)) {
        parts.unshift('#' + cur.id);
        break;
      }
      let seg = tag;
      if (cur.classList && cur.classList.length > 0) {
        const classes = [];
        for (let i = 0; i < cur.classList.length && classes.length < 2; i++) {
          const c = cur.classList[i];
          if (c && c !== 'ui-picker-hover' && isSimpleIdent(c)) {
            classes.push(c);
          }
        }
        if (classes.length > 0) {
          seg += '.' + classes.join('.');
        }
      }
      if (cur.parentElement && cur.parentElement.children) {
        let sameTagCount = 0;
        let index = 0;
        const siblings = cur.parentElement.children;
        for (let i = 0; i < siblings.length; i++) {
          if (siblings[i].tagName === cur.tagName) {
            sameTagCount++;
            if (siblings[i] === cur) index = sameTagCount;
          }
        }
        if (sameTagCount > 1 && index > 0 && seg === tag) {
          seg += ':nth-of-type(' + index + ')';
        }
      }
      parts.unshift(seg);
      cur = cur.parentElement;
      depth++;
    }
    return clampText(parts.join(' > '), MAX_SELECTOR_LEN);
  }

  function extractElementLabel(el) {
    if (!el || el.nodeType !== 1) return '';
    const direct =
      (el.getAttribute && (el.getAttribute('aria-label') || el.getAttribute('title') || el.getAttribute('data-label'))) ||
      '';
    if (direct.trim()) return clampText(direct, MAX_LABEL_LEN);

    const text = String(el.innerText || el.textContent || '').replace(/\s+/g, ' ').trim();
    if (text) return clampText(text, MAX_LABEL_LEN);

    let cur = el.parentElement;
    let hops = 0;
    while (cur && hops < 5) {
      const pLabel = cur.getAttribute && cur.getAttribute('aria-label');
      if (pLabel && pLabel.trim()) return clampText(pLabel, MAX_LABEL_LEN);
      cur = cur.parentElement;
      hops++;
    }
    return clampText(String(el.tagName || '').toLowerCase(), MAX_LABEL_LEN);
  }

  function computePopoverPosition(rect, viewportW, viewportH, popW, popH) {
    const pad = 12;
    const w = Math.min(popW || 340, Math.max(220, viewportW - pad * 2));
    const h = popH || 240;
    let left = (rect ? rect.right : pad) + 10;
    if (left + w + pad > viewportW) {
      left = (rect ? rect.left : viewportW) - w - 10;
    }
    if (left < pad) {
      left = Math.max(pad, Math.min(viewportW - w - pad, (rect ? rect.left : pad)));
    }
    let top = rect ? rect.top : 70;
    if (top + h + pad > viewportH) {
      top = viewportH - h - pad;
    }
    if (top < 62) top = 62;
    return { left: Math.round(left), top: Math.round(top) };
  }

  function isEditableTarget(target) {
    if (!target) return false;
    const tag = String(target.tagName || '').toUpperCase();
    if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return true;
    return Boolean(target.isContentEditable);
  }

  function extractSafeClickLabel(el) {
    if (!el || el.nodeType !== 1) return '';
    if (isEditableTarget(el)) {
      const attr =
        (el.getAttribute &&
          (el.getAttribute('aria-label') ||
            el.getAttribute('title') ||
            el.getAttribute('data-label') ||
            el.getAttribute('name'))) ||
        '';
      if (attr.trim()) return clampText(attr, MAX_LABEL_LEN);
      return clampText(String(el.tagName || '').toLowerCase(), MAX_LABEL_LEN);
    }
    return extractElementLabel(el);
  }

  function currentRoute(win) {
    const loc = (win && win.location) || { pathname: '/surface', hash: '' };
    return clampText((loc.pathname || '/surface') + (loc.hash || ''), MAX_ROUTE_LEN);
  }

  function extractSurfaceFetchPath(input, win) {
    let rawUrl = '';
    if (typeof input === 'string') {
      rawUrl = input;
    } else if (input && typeof input === 'object') {
      if (typeof input.url === 'string') rawUrl = input.url;
      else if (typeof input.href === 'string') rawUrl = input.href;
    }
    if (!rawUrl) return '';
    try {
      const base =
        (win && win.location && (win.location.href || (win.location.origin ? win.location.origin + '/surface' : ''))) ||
        'http://127.0.0.1/surface';
      const parsed = new URL(rawUrl, base);
      if (win && win.location && win.location.origin && parsed.origin !== win.location.origin) {
        return '';
      }
      const pathname = parsed.pathname || '';
      if (!pathname.startsWith('/surface/') || pathname === TELEMETRY_POST_URL) {
        return '';
      }
      return clampText(pathname, MAX_SELECTOR_LEN);
    } catch (_) {
      return '';
    }
  }

  function parseErrorReason(rawText, status, statusText) {
    const trimmed = String(rawText || '').trim();
    if (trimmed) {
      try {
        const parsed = JSON.parse(trimmed);
        if (parsed && typeof parsed === 'object') {
          const picked = parsed.reason || parsed.error || parsed.message;
          if (typeof picked === 'string' && picked.trim()) {
            return clampText(picked, MAX_TELEMETRY_MSG_LEN);
          }
        }
      } catch (_) {}
      return clampText(trimmed, MAX_TELEMETRY_MSG_LEN);
    }
    const fallback = statusText ? String(statusText) : status ? `HTTP ${status}` : 'HTTP error';
    return clampText(fallback, MAX_TELEMETRY_MSG_LEN);
  }

  function pushRing(buf, item, maxLen) {
    buf.push(item);
    if (buf.length > maxLen) {
      buf.splice(0, buf.length - maxLen);
    }
  }

  function formatShortTime(iso) {
    if (!iso) return '';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return String(iso);
    const pad = (n) => String(n).padStart(2, '0');
    return `${d.getUTCFullYear()}-${pad(d.getUTCMonth() + 1)}-${pad(d.getUTCDate())} ${pad(d.getUTCHours())}:${pad(d.getUTCMinutes())}Z`;
  }

  function currentViewMode(doc) {
    const stage = doc.getElementById('stage');
    if (stage && stage.dataset && stage.dataset.view) {
      return clampText(stage.dataset.view, MAX_VIEW_MODE_LEN);
    }
    return 'timeline';
  }

  function findActiveModalDialog(doc) {
    if (!doc || typeof doc.querySelectorAll !== 'function') return null;
    const openDialogs = doc.querySelectorAll('dialog[open]');
    if (!openDialogs || openDialogs.length === 0) return null;
    return openDialogs[openDialogs.length - 1];
  }

  function shouldShowFallbackFab(doc, btn, win) {
    if (findActiveModalDialog(doc)) return true;
    if (doc && typeof doc.querySelector === 'function') {
      if (doc.querySelector('.a2ui-appmode-shell:not([hidden]), .modal:not([hidden])')) {
        return true;
      }
    }
    if (!btn) return true;
    if (btn.hidden) return true;
    if (typeof btn.closest === 'function' && btn.closest('[hidden]')) return true;
    if (win && typeof win.getComputedStyle === 'function') {
      try {
        const cs = win.getComputedStyle(btn);
        if (cs && (cs.display === 'none' || cs.visibility === 'hidden' || cs.opacity === '0')) {
          return true;
        }
      } catch (_) {}
    }
    if (typeof btn.getBoundingClientRect === 'function') {
      const rect = btn.getBoundingClientRect();
      if (rect) {
        const vw = (win && win.innerWidth) || 1280;
        const vh = (win && win.innerHeight) || 800;
        if (rect.width <= 0 || rect.height <= 0) return true;
        if (rect.bottom <= 0 || rect.top >= vh || rect.right <= 0 || rect.left >= vw) return true;
      }
    }
    return false;
  }

  function initUIFeedback(doc, win) {
    if (!doc || !doc.body) return null;
    const btn = typeof doc.getElementById === 'function' ? doc.getElementById('ui-note-btn') : null;
    const badge = typeof doc.getElementById === 'function' ? doc.getElementById('ui-note-count') : null;
    if (!btn) return null;

    let pickerActive = false;
    let hoveredEl = null;
    let selectedTarget = null;
    let sentiment = 'bad';
    let drawerFilter = 'open';
    let items = [];
    let toastTimer = null;

    // Lightweight, secret-free local ring buffers for click trail and recent JS/HTTP errors.
    const clickTrail = [];
    const recentErrors = [];
    let telemetryInFlight = false;
    const origFetch =
      typeof win.fetch === 'function'
        ? win.fetch.__worldOrigFetch || win.fetch
        : null;

    function sendTelemetry(ev) {
      if (!origFetch || telemetryInFlight) return;
      telemetryInFlight = true;
      try {
        const p = origFetch.call(win, TELEMETRY_POST_URL, {
          method: 'POST',
          credentials: 'omit',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(ev),
        });
        if (p && typeof p.then === 'function') {
          p.then(
            () => { telemetryInFlight = false; },
            () => { telemetryInFlight = false; }
          );
        } else {
          telemetryInFlight = false;
        }
      } catch (_) {
        telemetryInFlight = false;
      }
    }

    function recordClick(target) {
      if (!target || target.nodeType !== 1) return;
      const selector = buildCompactSelector(target);
      const label = extractSafeClickLabel(target);
      if (!selector && !label) return;
      pushRing(
        clickTrail,
        {
          kind: 'click',
          at: new Date().toISOString(),
          route: currentRoute(win),
          selector,
          label,
        },
        MAX_CLICK_TRAIL
      );
    }

    function recordError(ev) {
      pushRing(recentErrors, ev, MAX_RECENT_ERRORS);
      sendTelemetry(ev);
    }

    if (typeof win.fetch === 'function' && !win.fetch.__worldTelemetryWrapped) {
      const wrappedFetch = function worldTelemetryFetch(input) {
        const urlPath = extractSurfaceFetchPath(input, win);
        if (!urlPath) {
          return origFetch.apply(this, arguments);
        }
        let promise;
        try {
          promise = origFetch.apply(this, arguments);
        } catch (err) {
          recordError({
            kind: 'http_error',
            at: new Date().toISOString(),
            route: currentRoute(win),
            selector: urlPath,
            status: 0,
            message: clampText((err && err.message) || String(err || 'Fetch failed'), MAX_TELEMETRY_MSG_LEN),
          });
          throw err;
        }
        if (!promise || typeof promise.then !== 'function') return promise;
        return promise.then(
          (resp) => {
            if (resp && typeof resp.status === 'number' && resp.status >= 400) {
              const at = new Date().toISOString();
              const route = currentRoute(win);
              const status = resp.status;
              const statusText = resp.statusText || '';
              if (typeof resp.clone === 'function') {
                try {
                  const cloned = resp.clone();
                  if (cloned && typeof cloned.text === 'function') {
                    cloned.text().then(
                      (txt) => {
                        recordError({
                          kind: 'http_error',
                          at,
                          route,
                          selector: urlPath,
                          status,
                          message: parseErrorReason(txt, status, statusText),
                        });
                      },
                      () => {
                        recordError({
                          kind: 'http_error',
                          at,
                          route,
                          selector: urlPath,
                          status,
                          message: parseErrorReason('', status, statusText),
                        });
                      }
                    );
                    return resp;
                  }
                } catch (_) {}
              }
              recordError({
                kind: 'http_error',
                at,
                route,
                selector: urlPath,
                status,
                message: parseErrorReason('', status, statusText),
              });
            }
            return resp;
          },
          (err) => {
            recordError({
              kind: 'http_error',
              at: new Date().toISOString(),
              route: currentRoute(win),
              selector: urlPath,
              status: 0,
              message: clampText((err && err.message) || String(err || 'Fetch failed'), MAX_TELEMETRY_MSG_LEN),
            });
            throw err;
          }
        );
      };
      wrappedFetch.__worldTelemetryWrapped = true;
      wrappedFetch.__worldOrigFetch = origFetch;
      win.fetch = wrappedFetch;
    }

    // Build floating fallback FAB for App Mode, modals, or when topbar button is obstructed/hidden.
    const fab = doc.createElement('button');
    fab.type = 'button';
    fab.id = 'ui-note-fab';
    fab.className = 'ui-note-fab';
    fab.setAttribute('data-ui-feedback-ui', '1');
    fab.setAttribute('aria-label', 'UI Note (Shift+F)');
    fab.setAttribute('aria-pressed', 'false');
    fab.setAttribute('aria-keyshortcuts', 'Shift+F');
    fab.setAttribute('title', 'Click any element to leave a UI note (Shift+F)');
    fab.hidden = true;

    const fabLabel = doc.createElement('span');
    fabLabel.textContent = 'UI Note';
    const fabBadge = doc.createElement('span');
    fabBadge.id = 'ui-note-fab-count';
    fabBadge.className = 'ui-note-badge';
    fabBadge.hidden = true;
    fabBadge.textContent = '0';
    fab.append(fabLabel, fabBadge);

    // Build slim picker banner
    const banner = doc.createElement('div');
    banner.id = 'ui-picker-banner';
    banner.className = 'ui-picker-banner';
    banner.setAttribute('data-ui-feedback-ui', '1');
    banner.setAttribute('role', 'status');
    banner.hidden = true;

    const bannerDot = doc.createElement('span');
    bannerDot.className = 'ui-picker-banner-dot';
    bannerDot.setAttribute('aria-hidden', 'true');

    const bannerText = doc.createElement('span');
    bannerText.className = 'ui-picker-banner-text';
    bannerText.textContent = 'Click any element to leave a 👍/👎 UI note · Esc to cancel';

    const bannerNotesBtn = doc.createElement('button');
    bannerNotesBtn.type = 'button';
    bannerNotesBtn.id = 'ui-picker-notes-btn';
    bannerNotesBtn.className = 'ui-picker-banner-btn';
    bannerNotesBtn.textContent = 'Notes (0)';

    const bannerDoneBtn = doc.createElement('button');
    bannerDoneBtn.type = 'button';
    bannerDoneBtn.className = 'ui-picker-banner-btn';
    bannerDoneBtn.textContent = 'Done';

    banner.append(bannerDot, bannerText, bannerNotesBtn, bannerDoneBtn);

    // Build popover
    const popover = doc.createElement('form');
    popover.id = 'ui-feedback-popover';
    popover.className = 'ui-feedback-popover';
    popover.setAttribute('data-ui-feedback-ui', '1');
    popover.setAttribute('role', 'dialog');
    popover.setAttribute('aria-label', 'Leave a UI note');
    popover.hidden = true;

    const targetBox = doc.createElement('div');
    targetBox.className = 'ui-feedback-target';
    const targetLabelEl = doc.createElement('div');
    targetLabelEl.className = 'ui-feedback-target-label';
    const targetSelEl = doc.createElement('div');
    targetSelEl.className = 'ui-feedback-target-sel';
    targetBox.append(targetLabelEl, targetSelEl);

    const segRow = doc.createElement('div');
    segRow.className = 'ui-feedback-sentiment';
    const goodBtn = doc.createElement('button');
    goodBtn.type = 'button';
    goodBtn.className = 'ui-feedback-seg';
    goodBtn.dataset.sentiment = 'good';
    goodBtn.setAttribute('aria-pressed', 'false');
    goodBtn.textContent = '👍 Looks good';

    const badBtn = doc.createElement('button');
    badBtn.type = 'button';
    badBtn.className = 'ui-feedback-seg';
    badBtn.dataset.sentiment = 'bad';
    badBtn.setAttribute('aria-pressed', 'true');
    badBtn.textContent = '👎 Needs work';
    segRow.append(goodBtn, badBtn);

    const commentInput = doc.createElement('textarea');
    commentInput.id = 'ui-feedback-comment';
    commentInput.className = 'ui-feedback-comment';
    commentInput.maxLength = MAX_COMMENT_LEN;
    commentInput.placeholder = 'What looks good or needs work?';
    commentInput.setAttribute('aria-label', 'UI feedback note');

    const errMsg = doc.createElement('p');
    errMsg.className = 'ui-feedback-err';
    errMsg.hidden = true;

    const actRow = doc.createElement('div');
    actRow.className = 'ui-feedback-actions';
    const cancelBtn = doc.createElement('button');
    cancelBtn.type = 'button';
    cancelBtn.className = 'ui-feedback-cancel';
    cancelBtn.textContent = 'Cancel';
    const saveBtn = doc.createElement('button');
    saveBtn.type = 'submit';
    saveBtn.className = 'ui-feedback-save';
    saveBtn.textContent = 'Save';
    actRow.append(cancelBtn, saveBtn);

    popover.append(targetBox, segRow, commentInput, errMsg, actRow);

    // Build slide-over notes drawer
    const drawer = doc.createElement('aside');
    drawer.id = 'ui-feedback-drawer';
    drawer.className = 'ui-feedback-drawer';
    drawer.setAttribute('data-ui-feedback-ui', '1');
    drawer.setAttribute('aria-label', 'Saved UI notes');
    drawer.hidden = true;

    const drawerHdr = doc.createElement('div');
    drawerHdr.className = 'ui-feedback-drawer-hdr';
    const drawerTitle = doc.createElement('h2');
    drawerTitle.className = 'ui-feedback-drawer-title';
    drawerTitle.textContent = 'UI Notes';

    const filterGroup = doc.createElement('div');
    filterGroup.className = 'ui-feedback-filter';
    const filterOpenBtn = doc.createElement('button');
    filterOpenBtn.type = 'button';
    filterOpenBtn.setAttribute('aria-pressed', 'true');
    filterOpenBtn.textContent = 'Open';
    const filterAllBtn = doc.createElement('button');
    filterAllBtn.type = 'button';
    filterAllBtn.setAttribute('aria-pressed', 'false');
    filterAllBtn.textContent = 'All';
    filterGroup.append(filterOpenBtn, filterAllBtn);

    const drawerCloseBtn = doc.createElement('button');
    drawerCloseBtn.type = 'button';
    drawerCloseBtn.className = 'ui-picker-banner-btn';
    drawerCloseBtn.textContent = 'Close';
    drawerHdr.append(drawerTitle, filterGroup, drawerCloseBtn);

    const drawerList = doc.createElement('div');
    drawerList.className = 'ui-feedback-drawer-list';
    drawer.append(drawerHdr, drawerList);

    // Toast
    const toast = doc.createElement('div');
    toast.id = 'ui-feedback-toast';
    toast.className = 'ui-feedback-toast';
    toast.setAttribute('data-ui-feedback-ui', '1');
    toast.setAttribute('role', 'status');
    toast.setAttribute('aria-live', 'polite');
    toast.hidden = true;

    const overlayEls = [fab, banner, popover, drawer, toast];
    doc.body.append(...overlayEls);

    function syncOverlayMount() {
      const targetHost = findActiveModalDialog(doc) || doc.body;
      if (targetHost && fab.parentNode !== targetHost) {
        targetHost.append(...overlayEls);
      }
      const nextHidden = !shouldShowFallbackFab(doc, btn, win);
      if (fab.hidden !== nextHidden) {
        fab.hidden = nextHidden;
      }
    }

    function showToast(msg) {
      toast.textContent = msg;
      toast.hidden = false;
      if (toastTimer) win.clearTimeout(toastTimer);
      toastTimer = win.setTimeout(() => {
        toast.hidden = true;
      }, 2600);
    }

    function clearHover() {
      if (hoveredEl && hoveredEl.classList) {
        hoveredEl.classList.remove('ui-picker-hover');
      }
      hoveredEl = null;
    }

    function setSentiment(next) {
      sentiment = next === 'good' ? 'good' : 'bad';
      goodBtn.setAttribute('aria-pressed', String(sentiment === 'good'));
      badBtn.setAttribute('aria-pressed', String(sentiment === 'bad'));
    }

    function updateBadge() {
      const openItems = items.filter((it) => it && it.status === 'open');
      const openCount = openItems.length;
      const hasBad = openItems.some((it) => it.sentiment === 'bad');
      bannerNotesBtn.textContent = `Notes (${openCount})`;
      for (const b of [badge, fabBadge]) {
        if (!b) continue;
        b.textContent = String(openCount);
        b.hidden = openCount === 0;
        b.classList.toggle('has-bad', hasBad);
      }
    }

    function closePopover() {
      popover.hidden = true;
      selectedTarget = null;
      errMsg.hidden = true;
      errMsg.textContent = '';
    }

    function setPickerActive(active) {
      pickerActive = Boolean(active);
      if (pickerActive) syncOverlayMount();
      doc.body.classList.toggle('ui-picker-active', pickerActive);
      btn.setAttribute('aria-pressed', String(pickerActive));
      fab.setAttribute('aria-pressed', String(pickerActive));
      banner.hidden = !pickerActive;
      if (!pickerActive) {
        clearHover();
        closePopover();
      }
    }

    function renderDrawer() {
      while (drawerList.firstChild) drawerList.removeChild(drawerList.firstChild);
      const visible = drawerFilter === 'open'
        ? items.filter((it) => it && it.status === 'open')
        : items;

      if (visible.length === 0) {
        const empty = doc.createElement('div');
        empty.className = 'ui-feedback-empty';
        empty.textContent = drawerFilter === 'open'
          ? 'No open UI notes. Click "UI Note" to tag any element.'
          : 'No UI notes recorded yet.';
        drawerList.appendChild(empty);
        return;
      }

      for (const it of visible) {
        const card = doc.createElement('article');
        card.className = 'ui-feedback-card' + (it.status === 'resolved' ? ' is-resolved' : '');

        const top = doc.createElement('div');
        top.className = 'ui-feedback-card-top';

        const pill = doc.createElement('span');
        pill.className = 'ui-feedback-pill ' + (it.sentiment === 'good' ? 'is-good' : 'is-bad');
        pill.textContent = it.sentiment === 'good' ? '👍 Looks good' : '👎 Needs work';

        const st = doc.createElement('span');
        st.className = 'ui-feedback-status';
        st.textContent = it.status || 'open';

        const tm = doc.createElement('span');
        tm.className = 'ui-feedback-time';
        tm.textContent = formatShortTime(it.created_at);

        top.append(pill, st, tm);

        const body = doc.createElement('div');
        body.className = 'ui-feedback-card-comment';
        body.textContent = it.comment || '';

        const meta = doc.createElement('div');
        meta.className = 'ui-feedback-card-meta';
        if (it.label) {
          const s = doc.createElement('span');
          s.textContent = it.label;
          meta.appendChild(s);
        }
        if (it.selector) {
          const s = doc.createElement('span');
          s.textContent = it.selector;
          meta.appendChild(s);
        }
        if (it.route) {
          const s = doc.createElement('span');
          s.textContent = it.route;
          meta.appendChild(s);
        }
        if (it.view_mode) {
          const s = doc.createElement('span');
          s.textContent = it.view_mode;
          meta.appendChild(s);
        }
        if (it.viewport) {
          const s = doc.createElement('span');
          s.textContent = it.viewport;
          meta.appendChild(s);
        }

        const foot = doc.createElement('div');
        foot.className = 'ui-feedback-card-foot';
        const actBtn = doc.createElement('button');
        actBtn.type = 'button';
        actBtn.className = 'ui-feedback-resolve-btn';
        const nextAction = it.status === 'resolved' ? 'reopen' : 'resolve';
        actBtn.textContent = nextAction === 'resolve' ? 'Resolve' : 'Reopen';
        actBtn.addEventListener('click', () => {
          updateItemStatus(it.id, nextAction, actBtn);
        });
        foot.appendChild(actBtn);

        card.append(top, body, meta, foot);
        drawerList.appendChild(card);
      }
    }

    async function fetchFeedback() {
      if (typeof win.fetch !== 'function') return;
      try {
        const res = await win.fetch(FEEDBACK_GET_URL, { credentials: 'omit' });
        if (!res.ok) return;
        const data = await res.json();
        if (data && Array.isArray(data.items)) {
          items = data.items;
          updateBadge();
          if (!drawer.hidden) renderDrawer();
        }
      } catch (_) {
        // Quietly ignore when served statically or offline.
      }
    }

    async function updateItemStatus(id, action, triggerBtn) {
      if (typeof win.fetch !== 'function') return;
      if (triggerBtn) triggerBtn.disabled = true;
      try {
        const res = await win.fetch(FEEDBACK_POST_URL, {
          method: 'POST',
          credentials: 'omit',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ action, id }),
        });
        if (!res.ok) {
          showToast('Could not update note');
          return;
        }
        const updated = await res.json();
        items = items.map((it) => (it.id === updated.id ? updated : it));
        updateBadge();
        renderDrawer();
        showToast(action === 'resolve' ? 'Marked note resolved' : 'Reopened note');
      } catch (_) {
        showToast('Network error updating note');
      } finally {
        if (triggerBtn) triggerBtn.disabled = false;
      }
    }

    function openDrawer() {
      syncOverlayMount();
      drawer.hidden = false;
      renderDrawer();
      fetchFeedback();
    }

    function closeDrawer() {
      drawer.hidden = true;
    }

    function isOwnUI(target) {
      if (!target || typeof target.closest !== 'function') return false;
      return Boolean(
        target.closest('[data-ui-feedback-ui="1"]') ||
        target.closest('#ui-note-btn') ||
        target.closest('#ui-note-fab')
      );
    }

    function openPopoverForElement(el) {
      const selector = buildCompactSelector(el);
      const label = extractElementLabel(el);
      const loc = win.location || { pathname: '/surface', hash: '' };
      const route = clampText((loc.pathname || '/surface') + (loc.hash || ''), MAX_ROUTE_LEN);
      const viewMode = currentViewMode(doc);
      const viewport = clampText(`${win.innerWidth || 0}x${win.innerHeight || 0}`, MAX_VIEWPORT_LEN);

      selectedTarget = { selector, label, route, view_mode: viewMode, viewport };
      targetLabelEl.textContent = label || '(element)';
      targetSelEl.textContent = selector || '(no selector)';
      commentInput.value = '';
      errMsg.hidden = true;
      errMsg.textContent = '';
      setSentiment('bad');

      const rect = typeof el.getBoundingClientRect === 'function' ? el.getBoundingClientRect() : null;
      const pos = computePopoverPosition(rect, win.innerWidth || 1280, win.innerHeight || 800, 340, 250);
      popover.style.left = pos.left + 'px';
      popover.style.top = pos.top + 'px';
      popover.hidden = false;
      commentInput.focus();
    }

    // Event wiring
    btn.addEventListener('click', (e) => {
      if (badge && (e.target === badge) && !badge.hidden) {
        e.stopPropagation();
        if (drawer.hidden) openDrawer();
        else closeDrawer();
        return;
      }
      setPickerActive(!pickerActive);
    });

    fab.addEventListener('click', (e) => {
      if (fabBadge && (e.target === fabBadge) && !fabBadge.hidden) {
        e.stopPropagation();
        if (drawer.hidden) openDrawer();
        else closeDrawer();
        return;
      }
      setPickerActive(!pickerActive);
    });

    bannerNotesBtn.addEventListener('click', () => {
      if (drawer.hidden) openDrawer();
      else closeDrawer();
    });

    bannerDoneBtn.addEventListener('click', () => setPickerActive(false));
    drawerCloseBtn.addEventListener('click', () => closeDrawer());

    filterOpenBtn.addEventListener('click', () => {
      drawerFilter = 'open';
      filterOpenBtn.setAttribute('aria-pressed', 'true');
      filterAllBtn.setAttribute('aria-pressed', 'false');
      renderDrawer();
    });

    filterAllBtn.addEventListener('click', () => {
      drawerFilter = 'all';
      filterOpenBtn.setAttribute('aria-pressed', 'false');
      filterAllBtn.setAttribute('aria-pressed', 'true');
      renderDrawer();
    });

    for (const button of [goodBtn, badBtn]) {
      button.addEventListener('click', (e) => {
        setSentiment(button.dataset.sentiment);
        // Resume typing after a pointer click. Keyboard activation keeps its tab position.
        if (e.detail > 0) commentInput.focus();
      });
    }
    cancelBtn.addEventListener('click', () => closePopover());

    commentInput.addEventListener('keydown', (e) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
        e.preventDefault();
        e.stopPropagation();
        popover.requestSubmit();
      }
    });

    // Prevent global surface hotkeys (e.g. 'n', '/', '?') from hijacking typing inside the popover.
    for (const evName of ['keydown', 'keyup', 'keypress']) {
      popover.addEventListener(evName, (e) => {
        if (e.key === 'Escape') return;
        e.stopPropagation();
      });
    }

    popover.addEventListener('submit', async (e) => {
      e.preventDefault();
      if (!selectedTarget) return;
      const comment = commentInput.value.trim();
      if (!comment) {
        errMsg.textContent = 'Please add a short comment.';
        errMsg.hidden = false;
        commentInput.focus();
        return;
      }
      errMsg.hidden = true;
      saveBtn.disabled = true;
      try {
        const payload = {
          action: 'add',
          sentiment,
          comment,
          selector: selectedTarget.selector,
          label: selectedTarget.label,
          route: selectedTarget.route,
          view_mode: selectedTarget.view_mode,
          viewport: selectedTarget.viewport,
        };
        if (clickTrail.length > 0) {
          payload.click_trail = clickTrail.slice(-ATTACH_CLICK_TRAIL);
        }
        if (recentErrors.length > 0) {
          payload.recent_errors = recentErrors.slice(-ATTACH_RECENT_ERRORS);
        }
        const res = await win.fetch(FEEDBACK_POST_URL, {
          method: 'POST',
          credentials: 'omit',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload),
        });
        if (!res.ok) {
          let reason = 'Could not save UI note';
          try {
            const j = await res.json();
            if (j && j.reason) reason = j.reason;
          } catch (_) {}
          errMsg.textContent = reason;
          errMsg.hidden = false;
          return;
        }
        const created = await res.json();
        items = [created, ...items];
        updateBadge();
        if (!drawer.hidden) renderDrawer();
        closePopover();
        setPickerActive(false);
        showToast(sentiment === 'good' ? 'Saved 👍 Looks good note' : 'Saved 👎 Needs work note');
      } catch (_) {
        errMsg.textContent = 'Network error while saving note.';
        errMsg.hidden = false;
      } finally {
        saveBtn.disabled = false;
      }
    });

    doc.addEventListener('mousemove', (e) => {
      if (!pickerActive || !popover.hidden) return;
      const target = e.target;
      if (!target || target === hoveredEl || isOwnUI(target)) {
        if (isOwnUI(target)) clearHover();
        return;
      }
      clearHover();
      if (target.classList) {
        hoveredEl = target;
        hoveredEl.classList.add('ui-picker-hover');
      }
    }, true);

    doc.addEventListener('click', (e) => {
      if (!pickerActive) {
        if (!isOwnUI(e.target)) recordClick(e.target);
        return;
      }
      if (isOwnUI(e.target)) return;
      e.preventDefault();
      e.stopPropagation();
      clearHover();
      openPopoverForElement(e.target);
    }, true);

    doc.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') {
        if (!popover.hidden) {
          e.preventDefault();
          e.stopPropagation();
          closePopover();
          return;
        }
        if (!drawer.hidden) {
          e.preventDefault();
          e.stopPropagation();
          closeDrawer();
          return;
        }
        if (pickerActive) {
          e.preventDefault();
          e.stopPropagation();
          setPickerActive(false);
          return;
        }
      }
      if (e.shiftKey && !e.metaKey && !e.ctrlKey && !e.altKey && (e.key === 'F' || e.key === 'f')) {
        if (isEditableTarget(e.target)) return;
        e.preventDefault();
        setPickerActive(!pickerActive);
      }
    }, true);

    syncOverlayMount();
    if (typeof win.addEventListener === 'function') {
      win.addEventListener('resize', syncOverlayMount);
      win.addEventListener('hashchange', syncOverlayMount);
      win.addEventListener('scroll', syncOverlayMount, { passive: true });
      win.addEventListener('error', (e) => {
        const baseMsg =
          (e && e.message) ||
          (e && e.error && e.error.message) ||
          'Script error';
        const locPart = e && e.filename ? ` (${String(e.filename).split('/').pop()}${e.lineno ? ':' + e.lineno : ''})` : '';
        recordError({
          kind: 'js_error',
          at: new Date().toISOString(),
          route: currentRoute(win),
          message: clampText(baseMsg + locPart, MAX_TELEMETRY_MSG_LEN),
        });
      });
      win.addEventListener('unhandledrejection', (e) => {
        const reason = e ? e.reason : null;
        const msg =
          reason && typeof reason === 'object' && typeof reason.message === 'string'
            ? reason.message
            : String(reason || 'Unhandled promise rejection');
        recordError({
          kind: 'js_error',
          at: new Date().toISOString(),
          route: currentRoute(win),
          message: clampText(msg, MAX_TELEMETRY_MSG_LEN),
        });
      });
    }
    if (typeof win.MutationObserver === 'function') {
      const obs = new win.MutationObserver((mutations) => {
        for (const m of mutations) {
          const t = m.target;
          if (t && typeof t.closest === 'function' && t.closest('[data-ui-feedback-ui="1"]')) {
            continue;
          }
          syncOverlayMount();
          return;
        }
      });
      obs.observe(doc.body, {
        childList: true,
        subtree: true,
        attributes: true,
        attributeFilter: ['open', 'hidden', 'class', 'style'],
      });
    }

    fetchFeedback();

    return {
      setPickerActive,
      openDrawer,
      closeDrawer,
      fetchFeedback,
      syncOverlayMount,
      getTelemetrySnapshot: () => ({
        clickTrail: clickTrail.slice(),
        recentErrors: recentErrors.slice(),
      }),
    };
  }

  const api = {
    buildCompactSelector,
    extractElementLabel,
    extractSafeClickLabel,
    extractSurfaceFetchPath,
    parseErrorReason,
    computePopoverPosition,
    isEditableTarget,
    formatShortTime,
    findActiveModalDialog,
    shouldShowFallbackFab,
    initUIFeedback,
  };

  if (typeof globalThis !== 'undefined') {
    globalThis.WorldUIFeedback = api;
  }

  if (typeof document !== 'undefined' && typeof window !== 'undefined') {
    const start = () => initUIFeedback(document, window);
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', start, { once: true });
    } else {
      start();
    }
  }
})();
