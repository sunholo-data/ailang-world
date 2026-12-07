// A lightweight preview of the same records that the Heads links open.
(() => {
  'use strict';

  const CONFIRM_ID = /^vr-[0-9a-f]{16}$/;
  const exactTime = new Intl.DateTimeFormat(undefined, {
    dateStyle:'medium', timeStyle:'long', timeZone:'UTC',
  });
  let nextID = 0;

  function formatUSD(value) {
    if (typeof value !== 'number' || !Number.isFinite(value) || value < 0) return '';
    if (value === 0) return '$0.00';
    if (value < 0.01) return '$' + value.toFixed(4);
    return '$' + value.toFixed(2);
  }

  function formatTokens(n) {
    if (typeof n !== 'number' || !Number.isFinite(n) || n < 0) return '';
    if (n >= 1000000) return (n / 1000000).toFixed(1).replace(/\.0$/, '') + 'M tok';
    if (n >= 1000) return (n / 1000).toFixed(1).replace(/\.0$/, '') + 'k tok';
    return Math.round(n) + ' tok';
  }

  function totalTokensOf(cost) {
    if (!cost || typeof cost !== 'object') return 0;
    if (typeof cost.tokens === 'number' && Number.isFinite(cost.tokens) && cost.tokens >= 0) return cost.tokens;
    const sum = (Number(cost.tokens_in) || 0) + (Number(cost.tokens_out) || 0) + (Number(cost.tokens_cached) || 0);
    return Number.isFinite(sum) && sum >= 0 ? sum : 0;
  }

  function formatCostPill(cost) {
    if (!cost || typeof cost !== 'object') return '';
    const hasBilled = typeof cost.billed_usd === 'number' && Number.isFinite(cost.billed_usd) && cost.billed_usd >= 0;
    const hasList = typeof cost.list_price_usd === 'number' && Number.isFinite(cost.list_price_usd) && cost.list_price_usd >= 0;
    const primaryUSD = hasBilled && cost.billed_usd > 0
      ? cost.billed_usd
      : (hasList && cost.list_price_usd > 0 ? cost.list_price_usd : (hasBilled ? cost.billed_usd : (hasList ? cost.list_price_usd : NaN)));
    const parts = [];
    const usdText = formatUSD(primaryUSD);
    if (usdText) parts.push(usdText);
    const tok = totalTokensOf(cost);
    if (tok > 0) parts.push(formatTokens(tok));
    if (typeof cost.model_calls === 'number' && Number.isFinite(cost.model_calls) && cost.model_calls > 0) {
      parts.push(cost.model_calls === 1 ? '1 call' : cost.model_calls + ' calls');
    }
    return parts.join(' · ');
  }

  function elText(doc, tag, className, value) {
    const el = doc.createElement(tag);
    if (className) el.className = className;
    if (value != null) el.textContent = String(value);
    return el;
  }

  function createCostPill(doc, cost) {
    const label = formatCostPill(cost);
    if (!label) return null;
    const pill = elText(doc, 'span', 'hc-cost-pill', label);
    pill.setAttribute('data-cost-pill', '');
    if (cost.billing_source) pill.setAttribute('data-billing-source', String(cost.billing_source));
    return pill;
  }

  function createCostBreakdown(doc, cost) {
    if (!cost || typeof cost !== 'object' || !formatCostPill(cost)) return null;
    const row = doc.createElement('div');
    row.className = 'hc-cost-breakdown';
    row.setAttribute('data-cost-breakdown', '');

    const addItem = (k, v) => {
      if (!v) return;
      const item = doc.createElement('span');
      item.className = 'hc-cost-item';
      item.append(elText(doc, 'span', 'hc-cost-k', k), doc.createTextNode(' '), elText(doc, 'span', 'hc-cost-v', v));
      row.append(item);
    };

    const billed = formatUSD(cost.billed_usd);
    if (billed) {
      const src = cost.billing_source ? ' (' + cost.billing_source + ')' : '';
      addItem('Billed', billed + src);
    }
    const list = formatUSD(cost.list_price_usd);
    if (list) addItem('List', list);
    if (typeof cost.grading_usd === 'number' && Number.isFinite(cost.grading_usd) && cost.grading_usd > 0) {
      addItem('Grading', formatUSD(cost.grading_usd));
    }
    const hasSplit = (cost.tokens_in || 0) > 0 || (cost.tokens_out || 0) > 0 || (cost.tokens_cached || 0) > 0;
    if (hasSplit) {
      const tokParts = [];
      if (cost.tokens_in > 0) tokParts.push(formatTokens(cost.tokens_in).replace(/ tok$/, '') + ' in');
      if (cost.tokens_cached > 0) tokParts.push(formatTokens(cost.tokens_cached).replace(/ tok$/, '') + ' cached');
      if (cost.tokens_out > 0) tokParts.push(formatTokens(cost.tokens_out).replace(/ tok$/, '') + ' out');
      if (tokParts.length) addItem('Tokens', tokParts.join(' · '));
    } else {
      const tot = totalTokensOf(cost);
      if (tot > 0) addItem('Tokens', formatTokens(tot));
    }
    if (typeof cost.model_calls === 'number' && Number.isFinite(cost.model_calls) && cost.model_calls > 0) {
      addItem('Calls', String(cost.model_calls));
    }
    return row.childNodes.length ? row : null;
  }

  function isCompletedWithoutPR(node) {
    if (!node || typeof node !== 'object') return false;
    const ep = node.run?.episode || node.episode || '';
    if (!ep) return false;
    if (node.pr && Number(node.pr) > 0) return false;
    const isOpen = node.kind === 'open' || Boolean(node.open);
    if (!isOpen) return false;
    const isLive = Boolean(node.sessionLive || node.open?.sessionLive);
    if (isLive) return false;
    if (node.open?.state === 'pr-open') return false;
    return true;
  }

  function finishCommand(node) {
    const ep = String(node?.run?.episode || node?.episode || '').trim();
    const rawPreset = String(node?.run?.preset || node?.preset || '').trim();
    const preset = rawPreset || '<preset>';
    return 'ailang-worldd episode finish ' + ep + ' --preset ' + preset + ' --ready --confirm-on-surface';
  }

  function matchingConfirmation(node, options) {
    const ep = node?.run?.episode || node?.episode || '';
    if (!ep) return null;
    const list = Array.isArray(options?.confirmations)
      ? options.confirmations
      : (typeof options?.confirmations === 'function' ? options.confirmations(node) : []);
    if (!Array.isArray(list)) return null;
    for (const row of list) {
      if (!row || typeof row !== 'object' || row.refused) continue;
      if (row.episode === ep && CONFIRM_ID.test(String(row.id || ''))) return row;
    }
    return null;
  }

  function createFinishAction(doc, node, options) {
    const opts = options || {};
    const confirm = matchingConfirmation(node, opts);
    if (confirm) {
      const box = doc.createElement('div');
      box.className = 'hc-finish-action is-confirm';
      box.setAttribute('data-finish-action', 'confirm');

      const link = doc.createElement('a');
      link.className = 'hc-finish-confirm-link finish-link';
      link.id = 'node-confirm-' + confirm.id;
      const frag = typeof opts.returnFragment === 'string' ? opts.returnFragment : '';
      link.setAttribute('href', '/surface/confirm/' + confirm.id + frag);
      link.textContent = 'Confirm & Open PR (Passkey)';
      box.append(link);

      const details = [
        confirm.repository,
        confirm.head && (confirm.head + (confirm.sha ? ' @ ' + String(confirm.sha).slice(0, 8) : '')),
      ].filter(Boolean).join(' · ');
      if (details) {
        box.append(elText(doc, 'div', 'hc-finish-meta', details));
      }
      return box;
    }

    if (!isCompletedWithoutPR(node)) return null;

    const cmd = finishCommand(node);
    const box = doc.createElement('div');
    box.className = 'hc-finish-action is-cli';
    box.setAttribute('data-finish-action', 'cli');

    box.append(elText(doc, 'div', 'hc-finish-heading', 'Finish & Open PR'));

    const row = doc.createElement('div');
    row.className = 'hc-finish-cmd-row';

    const code = elText(doc, 'code', 'hc-finish-cmd', cmd);
    const btn = elText(doc, 'button', 'hc-finish-copy-btn', 'Copy');
    btn.type = 'button';
    btn.setAttribute('data-copy-cli', cmd);
    btn.setAttribute('aria-label', 'Copy finish command');
    if (typeof btn.addEventListener === 'function') {
      btn.addEventListener('click', event => {
        if (event && typeof event.stopPropagation === 'function') event.stopPropagation();
        const copyFn = opts.copy || (text => typeof navigator !== 'undefined' && navigator.clipboard?.writeText?.(text));
        const res = copyFn(cmd);
        const markCopied = () => {
          btn.textContent = 'Copied';
          btn.setAttribute('data-copied', 'true');
          if (typeof setTimeout === 'function') {
            setTimeout(() => {
              btn.textContent = 'Copy';
              btn.removeAttribute('data-copied');
            }, 1800);
          }
        };
        if (res && typeof res.then === 'function') res.then(markCopied, () => {});
        else markCopied();
      });
    }

    row.append(code, btn);
    box.append(row);
    return box;
  }

  function create(scene, options) {
    const opts = options || {};
    const doc = scene.ownerDocument || (typeof document !== 'undefined' ? document : null);
    const tip = scene.querySelector('.hc-inspect-tip');
    tip.id = 'hc-node-preview-' + (++nextID);
    tip.removeAttribute('aria-hidden');
    tip.setAttribute('role', 'tooltip');

    let source, trigger, shownModel, shownID, dismissed, lastPointer;
    const events = new AbortController();
    const title = node => opts.title?.(node) || node.title || node.episode || node.label || node.id;
    function text(tag, className, value) {
      return elText(doc, tag, className, value);
    }

    function describe(nodes, ids, label) {
      const titles = [...new Set(ids || [])].map(id => nodes[id]).filter(Boolean).map(title);
      if (!titles.length) return;
      const list = doc.createElement('div');
      list.className = 'hc-preview-relationship';
      list.append(text('b', '', label + ' '), doc.createTextNode(titles.slice(0, 2).join(' · ')));
      if (titles.length > 2) list.append(doc.createTextNode(' · +' + (titles.length - 2) + ' more'));
      tip.append(list);
    }

    function render(model, id) {
      const node = model.N[id];
      const lane = model.laneTitle(node.lane);
      const laneColour = model.LANES[node.lane]?.colour;
      if (/^#[0-9a-f]{3}([0-9a-f]{3})?$/i.test(laneColour)) tip.style.setProperty('--hc-lane', laneColour);
      else tip.style.removeProperty('--hc-lane');
      const record = model.recordKind(node);
      const live = Boolean(node.sessionLive || node.open?.sessionLive);
      const kindBadge = doc.createElement('div');
      kindBadge.className = 'hc-preview-kind ' + (live ? 'is-live' : record === 'episode' || record === 'draft' ? 'is-episode' : 'is-baseline');
      kindBadge.textContent = live ? '● Live World episode'
        : record === 'episode' ? 'λ World episode'
        : record === 'draft' ? 'Draft episode'
        : model.isWorldMerge?.(node) ? 'GitHub merge · λ World attested'
        : model.recordLabel(node);
      const status = node.open?.label || (node.sessionLive ? 'Session live' : node.status);
      const context = [...new Set([lane, status, opts.lastRunDetail?.(node.open?.lastRun)].filter(Boolean))].join(' · ');
      const meta = text('div', 'hc-preview-meta', context);
      const stamp = Date.parse(node.at);
      if (Number.isFinite(stamp)) {
        if (context) meta.append(doc.createTextNode(' · '));
        const time = text('time', '', exactTime.format(stamp));
        time.dateTime = node.at;
        meta.append(time);
      }
      const heading = title(node);
      const headerRow = doc.createElement('div');
      headerRow.className = 'hc-preview-header';
      headerRow.append(kindBadge);
      const costPill = createCostPill(doc, node.cost);
      if (costPill) headerRow.append(costPill);

      tip.replaceChildren(headerRow, text('strong', 'hc-preview-title', heading), meta);
      const episode = node.episode && !heading.toLowerCase().includes(node.episode.toLowerCase()) ? node.episode : '';
      const agent = opts.headAgent?.(node) || opts.agent?.(node) || node.agent;
      const identity = [episode, node.pr && 'PR #' + node.pr, agent, opts.mergeFileSummary?.(node)].filter(Boolean).join(' · ');
      if (identity) tip.append(text('div', 'hc-preview-meta', identity));
      const breakdown = createCostBreakdown(doc, node.cost);
      if (breakdown) tip.append(breakdown);
      const summary = opts.summary?.(node) ?? (node.summary || '').trim();
      if (summary && summary.toLowerCase() !== heading.toLowerCase()) tip.append(text('p', 'hc-preview-summary', summary));
      const finishEl = createFinishAction(doc, node, { confirmations: opts.confirmations || model.confirmations, copy: opts.copy });
      if (finishEl) tip.append(finishEl);
      describe(model.N, model.parents[id], 'From');
      describe(model.N, model.kids[id], 'Leads to');
    }

    function setTrigger(next) {
      if (trigger === next) return;
      if (trigger) {
        const ids = (trigger.getAttribute('aria-describedby') || '').split(/\s+/).filter(id => id && id !== tip.id);
        if (ids.length) trigger.setAttribute('aria-describedby', ids.join(' '));
        else trigger.removeAttribute('aria-describedby');
      }
      trigger = next;
      if (trigger) {
        const ids = (trigger.getAttribute('aria-describedby') || '').split(/\s+/).filter(Boolean);
        trigger.setAttribute('aria-describedby', [...new Set([...ids, tip.id])].join(' '));
      }
    }

    function hide() {
      tip.hidden = true;
      setTrigger(null);
      source = null;
      dismissed = null;
    }

    function place() {
      const box = scene.getBoundingClientRect();
      const rect = source.getBoundingClientRect();
      const viewport = doc.documentElement;
      const margin = 8;
      const left = Math.max(0, box.left), top = Math.max(0, box.top);
      const right = Math.min(viewport.clientWidth, box.right), bottom = Math.min(viewport.clientHeight, box.bottom);
      if (right - left < margin * 2 || bottom - top < margin * 2) return false;
      if (!lastPointer && (rect.right < left || rect.left > right || rect.bottom < top || rect.top > bottom)) return false;
      tip.style.maxWidth = Math.min(340, right - left - margin * 2) + 'px';
      tip.style.maxHeight = bottom - top - margin * 2 + 'px';
      const x = lastPointer ? lastPointer.clientX + 12 : rect.left + rect.width / 2;
      const below = lastPointer ? lastPointer.clientY + 14 : rect.bottom + margin;
      const above = (lastPointer ? lastPointer.clientY : rect.top) - tip.offsetHeight - margin;
      const y = below + tip.offsetHeight <= bottom - margin || above < top + margin ? below : above;
      tip.style.left = Math.max(left + margin, Math.min(x, right - tip.offsetWidth - margin)) - box.left + 'px';
      tip.style.top = Math.max(top + margin, Math.min(y, bottom - tip.offsetHeight - margin)) - box.top + 'px';
      return true;
    }

    function show(model, id, anchor, pointer) {
      if (!model?.N[id] || !anchor?.isConnected) return hide();
      if (anchor === dismissed && id === shownID) return;
      dismissed = null;
      source = anchor;
      lastPointer = pointer;
      if (model !== shownModel || id !== shownID) render(model, id);
      shownModel = model;
      shownID = id;
      tip.hidden = false;
      if (!place()) return hide();
      setTrigger(anchor);
    }

    if (typeof window !== 'undefined' && typeof window.addEventListener === 'function') {
      window.addEventListener('keydown', event => {
        if (event.key !== 'Escape' || tip.hidden || event.defaultPrevented ||
            event.target.closest?.('dialog, [role="dialog"], input, textarea, [contenteditable="true"]')) return;
        dismissed = source;
        tip.hidden = true;
        setTrigger(null);
        event.preventDefault();
        event.stopPropagation();
      }, {capture:true, signal:events.signal});
    }

    return {element:tip, show, hide, render, destroy() { hide(); events.abort(); }};
  }

  const api = {
    create,
    formatUSD,
    formatTokens,
    formatCostPill,
    createCostPill,
    createCostBreakdown,
    isCompletedWithoutPR,
    finishCommand,
    createFinishAction,
  };
  if (typeof window !== 'undefined') window.WorldHeadNodePreview = api;
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
})();
