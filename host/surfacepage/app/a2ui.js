// Closed-catalog A2UI renderer and App Mode World strip (Rows 151 & 276).
//
// Enforces World's UI invariants before anything reaches the DOM:
// - Closed catalog: 15 Row 151 components (+ 4 App Mode input primitives in app mode).
//   Unknown components are refused and rendered as explicit refusal notices.
// - No raw HTML, scripts, styles, external URLs, or data: URIs.
// - Unbound text, checklist states, timeline events, and chart data carry a visible CLAIMED badge.
// - grade-badge refuses payload-supplied grades and renders only host-supplied verified grades.
// - action-button and choice emit structured proposal/decision payloads only, collecting App Mode
//   input values into the proposal and never invoking effects directly.
// - App Mode World strip is owned by World, rendered outside/above the app viewport, showing
//   app name/version, episode live state, Needs-you indicator, and Quit (without stopping episode).
(() => {
  'use strict';

  const BASE_CATALOG = Object.freeze(new Set([
    'text',
    'row',
    'column',
    'list',
    'table',
    'card',
    'checklist',
    'timeline',
    'chart',
    'media',
    'output-link',
    'object-link',
    'grade-badge',
    'choice',
    'action-button',
  ]));

  const APP_INPUT_CATALOG = Object.freeze(new Set([
    'text-input',
    'number-input',
    'toggle',
    'file-picker',
  ]));

  const LIMITS = Object.freeze({
    maxComponents: 200,
    maxPayloadBytes: 65536,
    maxChartSeries: 2,
    maxChartPoints: 200,
    maxDepth: 16,
  });

  const VALID_CHECKLIST_STATES = new Set(['done', 'working', 'waiting', 'blocked']);
  const VALID_LIVE_STATES = new Set(['working', 'waiting', 'done', 'blocked', 'failed', 'idle']);
  const SCHEME_RE = /^[a-zA-Z][a-zA-Z0-9+.-]*:/;

  function esc(value) {
    return String(value ?? '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function isAllowedType(type, mode) {
    if (typeof type !== 'string') return false;
    if (BASE_CATALOG.has(type)) return true;
    return mode === 'app' && APP_INPUT_CATALOG.has(type);
  }

  function isSafeWorktreePath(p) {
    if (typeof p !== 'string' || p.length === 0 || p.length > 256) return false;
    if (p.startsWith('/') || p.startsWith('-') || p.startsWith('//')) return false;
    if (p.includes('\\') || /[\x00-\x1f\x7f]/.test(p)) return false;
    if (SCHEME_RE.test(p)) return false;
    if (p === '..' || p.startsWith('../') || p.endsWith('/..') || p.includes('/../')) return false;
    return true;
  }

  function isSafeBlobURL(url) {
    if (typeof url !== 'string' || url.length === 0 || url.length > 1024) return false;
    if (/[\s\x00-\x1f\x7f]/.test(url)) return false;
    if (SCHEME_RE.test(url) || url.startsWith('//')) return false;
    if (!url.startsWith('/surface/blob')) return false;
    const pathPart = url.split('?')[0];
    if (pathPart !== '/surface/blob' && !pathPart.startsWith('/surface/blob/')) return false;
    if (pathPart.includes('..') || pathPart.includes('\\')) return false;
    return true;
  }

  function utf8ByteLength(str) {
    if (typeof TextEncoder !== 'undefined') return new TextEncoder().encode(str).length;
    if (typeof Buffer !== 'undefined') return Buffer.byteLength(str, 'utf8');
    return str.length;
  }

  function claimedBadgeHTML() {
    return '<span class="a2ui-badge a2ui-claimed" data-a2ui-badge="claimed" title="Unbound claim from agent or app">CLAIMED</span>';
  }

  function refusedHTML(type, reason) {
    const label = typeof type === 'string' && type ? type : 'unknown';
    return `<div class="a2ui-refused" role="alert" data-a2ui-refused="true" data-a2ui-refused-type="${esc(label)}">` +
      `<span class="a2ui-badge a2ui-refused-badge">REFUSED</span>` +
      `<span class="a2ui-refused-type mono">${esc(label)}</span>` +
      `<span class="a2ui-refused-reason">${esc(reason)}</span>` +
      `</div>`;
  }

  function rootComponentsOf(view) {
    if (!view || typeof view !== 'object') return [];
    if (Array.isArray(view.components)) return view.components;
    if (view.root && typeof view.root === 'object') return [view.root];
    return [];
  }

  function resolveObjectCheck(objectRef, hostContext) {
    if (typeof objectRef !== 'string' || !objectRef.trim()) return false;
    const resolved = hostContext?.resolvedObjects;
    if (!resolved) return true;
    if (resolved instanceof Set) return resolved.has(objectRef);
    if (Array.isArray(resolved)) return resolved.includes(objectRef);
    if (typeof resolved === 'object') return Boolean(resolved[objectRef]);
    return false;
  }

  function resolveOutputBlob(node, hostContext) {
    const ref = node.outputRef ?? node.path;
    if (!isSafeWorktreePath(ref)) {
      return { ok: false, reason: 'media must name a safe same-state output path' };
    }
    if (typeof node.url === 'string' || typeof node.src === 'string') {
      const raw = node.url ?? node.src;
      if (!isSafeBlobURL(raw)) {
        return { ok: false, reason: 'media refuses external, inline, or non-blob URLs' };
      }
    }
    const entry = hostContext?.outputs?.[ref];
    const blobUrl = entry?.blobUrl ?? (typeof node.blobUrl === 'string' ? node.blobUrl : null);
    if (!blobUrl || !isSafeBlobURL(blobUrl)) {
      return { ok: false, reason: `output ${ref} is not resolved to a same-state blob route` };
    }
    return { ok: true, ref, blobUrl, mediaKind: node.mediaKind || entry?.kind || 'image' };
  }

  function validateChartData(node) {
    const kind = node.kind === 'line' ? 'line' : node.kind === 'bar' ? 'bar' : null;
    if (!kind) return { ok: false, reason: 'chart kind must be bar or line' };
    const series = Array.isArray(node.series) ? node.series : [];
    if (series.length === 0) return { ok: false, reason: 'chart requires at least 1 series' };
    if (series.length > LIMITS.maxChartSeries) {
      return { ok: false, reason: `chart exceeds ${LIMITS.maxChartSeries} series limit` };
    }
    let totalPoints = 0;
    for (const s of series) {
      const pts = Array.isArray(s?.points) ? s.points : [];
      totalPoints += pts.length;
    }
    if (totalPoints > LIMITS.maxChartPoints) {
      return { ok: false, reason: `chart exceeds ${LIMITS.maxChartPoints} points limit` };
    }
    return { ok: true, kind, series, totalPoints };
  }

  function validateView(view, opts = {}) {
    const mode = opts.mode === 'app' ? 'app' : 'agent';
    const hostContext = opts.hostContext || {};
    const problems = [];
    let byteLength = 0;
    try {
      byteLength = utf8ByteLength(JSON.stringify(view ?? null));
    } catch (_) {
      return { ok: false, problems: [{ path: '$', reason: 'view is not serializable JSON' }], componentCount: 0, byteLength: 0 };
    }
    if (byteLength > LIMITS.maxPayloadBytes) {
      problems.push({ path: '$', reason: `payload ${byteLength} bytes exceeds ${LIMITS.maxPayloadBytes} byte cap` });
    }
    let componentCount = 0;

    function walk(node, path, depth) {
      if (!node || typeof node !== 'object') {
        problems.push({ path, reason: 'component must be an object' });
        return;
      }
      componentCount++;
      if (componentCount > LIMITS.maxComponents) {
        if (componentCount === LIMITS.maxComponents + 1) {
          problems.push({ path, reason: `view exceeds ${LIMITS.maxComponents} component cap` });
        }
        return;
      }
      if (depth > LIMITS.maxDepth) {
        problems.push({ path, reason: `nesting depth exceeds ${LIMITS.maxDepth}` });
        return;
      }
      const type = node.type;
      if (!isAllowedType(type, mode)) {
        const reason = APP_INPUT_CATALOG.has(type)
          ? `input component "${type}" requires app mode`
          : `component "${String(type)}" is not in World's closed catalog`;
        problems.push({ path, reason });
        return;
      }
      if (type === 'grade-badge') {
        if (Object.prototype.hasOwnProperty.call(node, 'grade') || Object.prototype.hasOwnProperty.call(node, 'value')) {
          problems.push({ path, reason: 'grade value in payload is unrepresentable' });
        }
      } else if (type === 'object-link') {
        if (node.resolved === false || !resolveObjectCheck(node.objectRef, hostContext)) {
          problems.push({ path, reason: `object-link "${String(node.objectRef ?? '')}" does not resolve` });
        }
      } else if (type === 'output-link') {
        const ref = node.outputRef ?? node.path;
        if (!isSafeWorktreePath(ref)) {
          problems.push({ path, reason: `output-link "${String(ref ?? '')}" is not a safe same-state output path` });
        }
      } else if (type === 'media') {
        const res = resolveOutputBlob(node, hostContext);
        if (!res.ok) problems.push({ path, reason: res.reason });
      } else if (type === 'chart') {
        const res = validateChartData(node);
        if (!res.ok) problems.push({ path, reason: res.reason });
      }
      if (Array.isArray(node.children)) {
        node.children.forEach((child, idx) => walk(child, `${path}.children[${idx}]`, depth + 1));
      }
    }

    const roots = rootComponentsOf(view);
    roots.forEach((node, idx) => walk(node, `components[${idx}]`, 0));
    return { ok: problems.length === 0, problems, componentCount, byteLength };
  }

  function renderTextContent(item, hostContext) {
    if (typeof item === 'string') {
      return `<span class="a2ui-text-span">${esc(item)}</span>${claimedBadgeHTML()}`;
    }
    if (!item || typeof item !== 'object') return '';
    if (Array.isArray(item.spans) && item.spans.length > 0) {
      let hasUnbound = false;
      const parts = item.spans.map(span => {
        if (typeof span === 'string') {
          hasUnbound = true;
          return `<span class="a2ui-text-span">${esc(span)}</span>`;
        }
        const bound = Boolean(span?.bound || span?.objectRef) &&
          (!span?.objectRef || resolveObjectCheck(span.objectRef, hostContext));
        if (bound && span.objectRef) {
          return `<button type="button" class="a2ui-inline-link" data-a2ui-object-ref="${esc(span.objectRef)}">${esc(span.text ?? span.objectRef)}</button>`;
        }
        if (!bound) hasUnbound = true;
        return `<span class="a2ui-text-span">${esc(span?.text ?? '')}</span>`;
      });
      return parts.join('') + (hasUnbound ? claimedBadgeHTML() : '');
    }
    const isBound = Boolean(item.bound || item.objectRef) &&
      (!item.objectRef || resolveObjectCheck(item.objectRef, hostContext));
    if (isBound && item.objectRef) {
      return `<button type="button" class="a2ui-inline-link" data-a2ui-object-ref="${esc(item.objectRef)}">${esc(item.text ?? item.objectRef)}</button>`;
    }
    const body = `<span class="a2ui-text-span">${esc(item.text ?? '')}</span>`;
    return isBound ? body : body + claimedBadgeHTML();
  }

  function renderChartSVG(kind, series) {
    const width = 420;
    const height = 160;
    const padL = 32;
    const padR = 12;
    const padT = 14;
    const padB = 24;
    const plotW = width - padL - padR;
    const plotH = height - padT - padB;
    const palette = ['var(--ran, #0d9488)', 'var(--read, #7c3aed)'];

    const maxLen = Math.max(1, ...series.map(s => (Array.isArray(s.points) ? s.points.length : 0)));
    let maxVal = 0;
    for (const s of series) {
      for (const pt of s.points || []) {
        const v = Number(typeof pt === 'object' ? pt?.y ?? pt?.value : pt);
        if (Number.isFinite(v) && v > maxVal) maxVal = v;
      }
    }
    if (maxVal <= 0) maxVal = 1;

    const shapes = [];
    shapes.push(`<line x1="${padL}" y1="${padT + plotH}" x2="${padL + plotW}" y2="${padT + plotH}" stroke="var(--line, #e4e0d8)" stroke-width="1"/>`);

    if (kind === 'bar') {
      const groupW = plotW / maxLen;
      const barW = Math.max(4, Math.min(28, (groupW - 6) / series.length));
      series.forEach((s, si) => {
        const fill = palette[si % palette.length];
        (s.points || []).forEach((pt, pi) => {
          const raw = Number(typeof pt === 'object' ? pt?.y ?? pt?.value : pt);
          const v = Number.isFinite(raw) ? Math.max(0, raw) : 0;
          const h = (v / maxVal) * plotH;
          const x = padL + pi * groupW + 3 + si * barW;
          const y = padT + plotH - h;
          shapes.push(`<rect x="${x.toFixed(1)}" y="${y.toFixed(1)}" width="${barW.toFixed(1)}" height="${h.toFixed(1)}" rx="2" fill="${fill}"/>`);
        });
      });
    } else {
      series.forEach((s, si) => {
        const stroke = palette[si % palette.length];
        const pts = (s.points || []).map((pt, pi) => {
          const raw = Number(typeof pt === 'object' ? pt?.y ?? pt?.value : pt);
          const v = Number.isFinite(raw) ? Math.max(0, raw) : 0;
          const x = padL + (maxLen === 1 ? plotW / 2 : (pi / (maxLen - 1)) * plotW);
          const y = padT + plotH - (v / maxVal) * plotH;
          return `${x.toFixed(1)},${y.toFixed(1)}`;
        });
        if (pts.length > 0) {
          shapes.push(`<polyline fill="none" stroke="${stroke}" stroke-width="2" points="${pts.join(' ')}"/>`);
        }
      });
    }

    const labels = (series[0]?.points || []).slice(0, 6).map((pt, pi) => {
      const label = typeof pt === 'object' && pt?.x != null ? String(pt.x) : String(pi + 1);
      const x = padL + ((pi + 0.5) / maxLen) * plotW;
      return `<text x="${x.toFixed(1)}" y="${height - 6}" text-anchor="middle" font-size="10" fill="var(--sub, #57534e)">${esc(label.slice(0, 10))}</text>`;
    });

    return `<svg class="a2ui-chart-svg" viewBox="0 0 ${width} ${height}" role="img" aria-label="${esc(kind)} chart">${shapes.join('')}${labels.join('')}</svg>`;
  }

  function renderComponentHTML(node, ctx, depth = 0) {
    if (!node || typeof node !== 'object') {
      return refusedHTML('invalid', 'component must be an object');
    }
    ctx.count++;
    if (ctx.count > LIMITS.maxComponents) {
      return refusedHTML(node.type, `view exceeds ${LIMITS.maxComponents} component cap`);
    }
    if (depth > LIMITS.maxDepth) {
      return refusedHTML(node.type, `nesting depth exceeds ${LIMITS.maxDepth}`);
    }

    const type = node.type;
    if (!isAllowedType(type, ctx.mode)) {
      const reason = APP_INPUT_CATALOG.has(type)
        ? `input component "${type}" requires app mode`
        : `component "${String(type)}" is not in World's closed catalog`;
      return refusedHTML(type, reason);
    }

    const host = ctx.hostContext;
    const readOnly = Boolean(ctx.readOnly);

    switch (type) {
      case 'text': {
        const cls = node.emphasis === 'strong' ? 'a2ui-text a2ui-text-strong' : 'a2ui-text';
        return `<p class="${cls}" data-a2ui-type="text">${renderTextContent(node, host)}</p>`;
      }

      case 'row': {
        const children = (node.children || []).map(c => renderComponentHTML(c, ctx, depth + 1)).join('');
        return `<div class="a2ui-row" data-a2ui-type="row">${children}</div>`;
      }

      case 'column': {
        const children = (node.children || []).map(c => renderComponentHTML(c, ctx, depth + 1)).join('');
        return `<div class="a2ui-column" data-a2ui-type="column">${children}</div>`;
      }

      case 'list': {
        const tag = node.ordered ? 'ol' : 'ul';
        const items = (node.items || []).map(item => `<li class="a2ui-list-item">${renderTextContent(item, host)}</li>`).join('');
        return `<${tag} class="a2ui-list" data-a2ui-type="list">${items}</${tag}>`;
      }

      case 'table': {
        const cols = Array.isArray(node.columns) ? node.columns : [];
        const headers = cols.map(c => {
          const label = typeof c === 'string' ? c : c?.label ?? c?.key ?? '';
          return `<th>${esc(label)}</th>`;
        }).join('');
        const rows = (node.rows || []).map(row => {
          const cells = cols.map((c, idx) => {
            const key = typeof c === 'string' ? c : c?.key;
            const cell = Array.isArray(row) ? row[idx] : (row && key != null ? row[key] : '');
            return `<td>${renderTextContent(cell, host)}</td>`;
          }).join('');
          return `<tr>${cells}</tr>`;
        }).join('');
        return `<div class="a2ui-table-wrap" data-a2ui-type="table"><table class="a2ui-table"><thead><tr>${headers}</tr></thead><tbody>${rows}</tbody></table></div>`;
      }

      case 'card': {
        const head = node.title
          ? `<header class="a2ui-card-head"><h3 class="a2ui-card-title">${esc(node.title)}</h3>${node.subtitle ? `<span class="a2ui-card-sub">${esc(node.subtitle)}</span>` : ''}</header>`
          : '';
        const children = (node.children || []).map(c => renderComponentHTML(c, ctx, depth + 1)).join('');
        return `<section class="a2ui-card" data-a2ui-type="card">${head}<div class="a2ui-card-body">${children}</div></section>`;
      }

      case 'checklist': {
        const steps = (node.steps || node.items || []).map(step => {
          const boundState = step?.objectRef && host.states && typeof host.states[step.objectRef] === 'string'
            ? host.states[step.objectRef]
            : null;
          const isBound = Boolean(boundState || (step?.bound && step?.objectRef && resolveObjectCheck(step.objectRef, host)));
          const rawState = boundState || step?.state || 'waiting';
          const state = VALID_CHECKLIST_STATES.has(rawState) ? rawState : 'waiting';
          const badge = isBound ? '' : claimedBadgeHTML();
          return `<li class="a2ui-step a2ui-step-${esc(state)}" data-a2ui-step-state="${esc(state)}">` +
            `<span class="a2ui-step-dot" aria-hidden="true"></span>` +
            `<span class="a2ui-step-label">${esc(step?.label ?? step?.text ?? '')}</span>` +
            `<span class="a2ui-step-state mono">${esc(state)}</span>${badge}</li>`;
        }).join('');
        return `<ul class="a2ui-checklist" data-a2ui-type="checklist">${steps}</ul>`;
      }

      case 'timeline': {
        const events = (node.events || []).map(ev => {
          const isBound = Boolean((ev?.bound || ev?.objectRef) && (!ev?.objectRef || resolveObjectCheck(ev.objectRef, host)));
          const badge = isBound ? '' : claimedBadgeHTML();
          return `<li class="a2ui-timeline-item">` +
            `<span class="a2ui-timeline-at mono">${esc(ev?.at ?? '')}</span>` +
            `<span class="a2ui-timeline-label">${esc(ev?.label ?? '')}</span>` +
            `${ev?.detail ? `<span class="a2ui-timeline-detail">${esc(ev.detail)}</span>` : ''}${badge}</li>`;
        }).join('');
        return `<ol class="a2ui-timeline" data-a2ui-type="timeline">${events}</ol>`;
      }

      case 'chart': {
        const check = validateChartData(node);
        if (!check.ok) return refusedHTML('chart', check.reason);
        const isBound = Boolean(node.bound && node.objectRef && resolveObjectCheck(node.objectRef, host));
        const badge = isBound ? '' : claimedBadgeHTML();
        const title = node.title ? `<span class="a2ui-chart-title">${esc(node.title)}</span>` : '';
        return `<figure class="a2ui-chart" data-a2ui-type="chart"><figcaption class="a2ui-chart-head">${title}${badge}</figcaption>${renderChartSVG(check.kind, check.series)}</figure>`;
      }

      case 'media': {
        const res = resolveOutputBlob(node, host);
        if (!res.ok) return refusedHTML('media', res.reason);
        const alt = esc(node.alt ?? res.ref);
        let el;
        if (res.mediaKind === 'video') {
          el = `<video class="a2ui-media-el" controls preload="metadata" src="${esc(res.blobUrl)}"></video>`;
        } else if (res.mediaKind === 'audio') {
          el = `<audio class="a2ui-media-el" controls preload="metadata" src="${esc(res.blobUrl)}"></audio>`;
        } else {
          el = `<img class="a2ui-media-el" src="${esc(res.blobUrl)}" alt="${alt}">`;
        }
        return `<figure class="a2ui-media" data-a2ui-type="media" data-a2ui-output-ref="${esc(res.ref)}">${el}<figcaption class="a2ui-media-cap mono">${esc(res.ref)}</figcaption></figure>`;
      }

      case 'output-link': {
        const ref = node.outputRef ?? node.path;
        if (!isSafeWorktreePath(ref)) {
          return refusedHTML('output-link', `output-link "${String(ref ?? '')}" is not a safe same-state output path`);
        }
        const label = node.label || ref;
        return `<button type="button" class="a2ui-output-link" data-a2ui-type="output-link" data-a2ui-output-ref="${esc(ref)}"><span class="mono">${esc(label)}</span></button>`;
      }

      case 'object-link': {
        if (node.resolved === false || !resolveObjectCheck(node.objectRef, host)) {
          return refusedHTML('object-link', `object-link "${String(node.objectRef ?? '')}" does not resolve`);
        }
        const label = node.label || node.objectRef;
        return `<button type="button" class="a2ui-object-link" data-a2ui-type="object-link" data-a2ui-object-ref="${esc(node.objectRef)}">${esc(label)}</button>`;
      }

      case 'grade-badge': {
        if (Object.prototype.hasOwnProperty.call(node, 'grade') || Object.prototype.hasOwnProperty.call(node, 'value')) {
          return refusedHTML('grade-badge', 'grade value in payload is unrepresentable');
        }
        const ref = node.objectRef;
        const verified = typeof ref === 'string' && host.grades && typeof host.grades[ref] === 'string'
          ? host.grades[ref]
          : null;
        if (!verified) {
          return `<span class="a2ui-badge a2ui-grade a2ui-grade-missing" data-a2ui-type="grade-badge" data-a2ui-object-ref="${esc(ref ?? '')}">UNVERIFIED</span>`;
        }
        return `<span class="a2ui-badge a2ui-grade a2ui-grade-verified" data-a2ui-type="grade-badge" data-a2ui-object-ref="${esc(ref)}" data-a2ui-grade="${esc(verified)}">${esc(verified)}</span>`;
      }

      case 'choice': {
        const choiceId = node.id || node.choiceId || 'choice';
        const options = (node.options || []).map(opt => {
          const optId = typeof opt === 'string' ? opt : opt?.id ?? opt?.value ?? '';
          const optLabel = typeof opt === 'string' ? opt : opt?.label ?? optId;
          const desc = typeof opt === 'object' && opt?.description ? `<span class="a2ui-choice-desc">${esc(opt.description)}</span>` : '';
          const dis = readOnly ? ' disabled' : '';
          return `<button type="button" class="a2ui-choice-btn" data-a2ui-choice-id="${esc(choiceId)}" data-a2ui-option-id="${esc(optId)}" data-a2ui-component-id="${esc(node.id ?? choiceId)}"${dis}>` +
            `<span class="a2ui-choice-label">${esc(optLabel)}</span>${desc}</button>`;
        }).join('');
        const note = readOnly ? '<p class="a2ui-static-note">Answer in the app</p>' : '';
        return `<fieldset class="a2ui-choice" data-a2ui-type="choice" data-a2ui-choice-id="${esc(choiceId)}">` +
          `<legend class="a2ui-choice-q">${esc(node.question ?? 'Choose an option')}</legend>` +
          `<div class="a2ui-choice-opts">${options}</div>${note}</fieldset>`;
      }

      case 'action-button': {
        const compId = node.id || node.action || 'action';
        const action = typeof node.action === 'string' ? node.action : '';
        if (!action) return refusedHTML('action-button', 'action-button requires an action name');
        const paramsJSON = node.params && typeof node.params === 'object' ? JSON.stringify(node.params) : '{}';
        const variant = node.variant === 'primary' ? ' a2ui-btn-primary' : '';
        const dis = readOnly ? ' disabled' : '';
        const note = readOnly ? ' <span class="a2ui-static-note">Answer in the app</span>' : '';
        return `<span class="a2ui-action-wrap" data-a2ui-type="action-button">` +
          `<button type="button" class="a2ui-action-btn${variant}" data-a2ui-action="${esc(action)}" data-a2ui-component-id="${esc(compId)}" data-a2ui-params="${esc(paramsJSON)}"${dis}>${esc(node.label ?? action)}</button>${note}</span>`;
      }

      case 'text-input': {
        const name = node.name || node.id || 'text';
        const maxLen = Number.isInteger(node.maxLength) && node.maxLength > 0 ? ` maxlength="${node.maxLength}"` : '';
        const placeholder = node.placeholder ? ` placeholder="${esc(node.placeholder)}"` : '';
        const value = node.value != null ? ` value="${esc(node.value)}"` : '';
        return `<label class="a2ui-field" data-a2ui-type="text-input">` +
          `<span class="a2ui-field-label">${esc(node.label ?? name)}</span>` +
          `<input type="text" class="a2ui-input" data-a2ui-input="${esc(name)}" data-a2ui-input-kind="text"${placeholder}${value}${maxLen}></label>`;
      }

      case 'number-input': {
        const name = node.name || node.id || 'number';
        const min = Number.isFinite(node.min) ? ` min="${node.min}"` : '';
        const max = Number.isFinite(node.max) ? ` max="${node.max}"` : '';
        const step = Number.isFinite(node.step) ? ` step="${node.step}"` : '';
        const value = Number.isFinite(node.value) ? ` value="${node.value}"` : '';
        return `<label class="a2ui-field" data-a2ui-type="number-input">` +
          `<span class="a2ui-field-label">${esc(node.label ?? name)}</span>` +
          `<input type="number" class="a2ui-input mono" data-a2ui-input="${esc(name)}" data-a2ui-input-kind="number"${min}${max}${step}${value}></label>`;
      }

      case 'toggle': {
        const name = node.name || node.id || 'toggle';
        const checked = node.checked || node.value === true ? ' checked' : '';
        return `<label class="a2ui-toggle" data-a2ui-type="toggle">` +
          `<input type="checkbox" class="a2ui-toggle-input" data-a2ui-input="${esc(name)}" data-a2ui-input-kind="toggle"${checked}>` +
          `<span class="a2ui-field-label">${esc(node.label ?? name)}</span></label>`;
      }

      case 'file-picker': {
        const name = node.name || node.id || 'file';
        const rawFiles = Array.isArray(host.worktreeFiles) ? host.worktreeFiles : [];
        const safeFiles = rawFiles.filter(isSafeWorktreePath);
        const selected = typeof node.value === 'string' && isSafeWorktreePath(node.value) ? node.value : '';
        const optsHTML = ['<option value="">Select worktree file…</option>'].concat(
          safeFiles.map(f => `<option value="${esc(f)}"${f === selected ? ' selected' : ''}>${esc(f)}</option>`)
        ).join('');
        return `<label class="a2ui-field" data-a2ui-type="file-picker">` +
          `<span class="a2ui-field-label">${esc(node.label ?? name)}</span>` +
          `<select class="a2ui-input mono" data-a2ui-input="${esc(name)}" data-a2ui-input-kind="file-picker">${optsHTML}</select></label>`;
      }

      default:
        return refusedHTML(type, `component "${String(type)}" is not in World's closed catalog`);
    }
  }

  function renderViewHTML(view, opts = {}) {
    const mode = opts.mode === 'app' ? 'app' : 'agent';
    const hostContext = opts.hostContext || {};
    const readOnly = Boolean(opts.readOnly);
    let byteLength = 0;
    try {
      byteLength = utf8ByteLength(JSON.stringify(view ?? null));
    } catch (_) {
      return refusedHTML('view', 'view is not serializable JSON');
    }
    if (byteLength > LIMITS.maxPayloadBytes) {
      return refusedHTML('view', `payload ${byteLength} bytes exceeds ${LIMITS.maxPayloadBytes} byte cap`);
    }
    const ctx = { mode, hostContext, readOnly, count: 0 };
    const roots = rootComponentsOf(view);
    const body = roots.map(node => renderComponentHTML(node, ctx, 0)).join('');
    const surfaceId = view?.surfaceId ? ` data-a2ui-surface="${esc(view.surfaceId)}"` : '';
    const title = view?.title ? `<header class="a2ui-view-head"><h2 class="a2ui-view-title">${esc(view.title)}</h2></header>` : '';
    return `<div class="a2ui-view a2ui-mode-${esc(mode)}" data-a2ui-mode="${esc(mode)}"${surfaceId}>${title}<div class="a2ui-view-body">${body}</div></div>`;
  }

  function renderWorldStripHTML(stripOpts = {}) {
    const appName = stripOpts.appName || 'World app';
    const appVersion = stripOpts.appVersion || '';
    const episodeId = stripOpts.episodeId || '';
    const actor = stripOpts.actor || '';
    const rawState = typeof stripOpts.liveState === 'string' ? stripOpts.liveState.toLowerCase() : 'working';
    const liveState = VALID_LIVE_STATES.has(rawState) ? rawState : 'working';
    const needsYouCount = Number.isInteger(stripOpts.needsYouCount) && stripOpts.needsYouCount > 0
      ? stripOpts.needsYouCount
      : (stripOpts.needsYou ? 1 : 0);

    const metaParts = [];
    if (actor) metaParts.push(actor);
    if (episodeId) metaParts.push(episodeId);
    const metaHTML = metaParts.length
      ? `<span class="a2ui-strip-meta mono">${esc(metaParts.join(' · '))}</span>`
      : '';

    const needsHTML = needsYouCount > 0
      ? `<button type="button" class="a2ui-strip-needs" data-world-strip-needs-you="true" aria-label="Needs you: ${needsYouCount} pending">` +
        `Needs you <span class="a2ui-strip-needs-count">${needsYouCount}</span></button>`
      : '';

    return `<header class="a2ui-world-strip" data-world-strip="true" data-world-strip-state="${esc(liveState)}" role="banner" aria-label="World application strip">` +
      `<div class="a2ui-strip-id">` +
      `<span class="a2ui-strip-brand">World</span>` +
      `<strong class="a2ui-strip-name">${esc(appName)}</strong>` +
      `${appVersion ? `<span class="a2ui-strip-ver mono">${esc(appVersion)}</span>` : ''}` +
      `${metaHTML}` +
      `</div>` +
      `<div class="a2ui-strip-status">` +
      `<span class="a2ui-strip-state a2ui-strip-state-${esc(liveState)}" data-world-strip-live-state="${esc(liveState)}">${esc(liveState)}</span>` +
      `${needsHTML}` +
      `<button type="button" class="a2ui-strip-quit" data-world-strip-quit="true" title="Return to episode card without stopping the episode (Esc)">Quit</button>` +
      `</div>` +
      `</header>`;
  }

  function buildProposal({ kind, surfaceId, episodeId, componentId, action, params, choiceId, optionId, inputs }) {
    const cleanInputs = {};
    if (inputs && typeof inputs === 'object') {
      for (const [k, v] of Object.entries(inputs)) {
        if (typeof v === 'string' || typeof v === 'number' || typeof v === 'boolean') {
          cleanInputs[k] = v;
        }
      }
    }
    if (kind === 'decision') {
      return Object.freeze({
        kind: 'decision',
        surfaceId: surfaceId || '',
        episodeId: episodeId || '',
        componentId: componentId || '',
        choiceId: choiceId || '',
        optionId: optionId || '',
        inputs: Object.freeze(cleanInputs),
      });
    }
    let cleanParams = {};
    if (params && typeof params === 'object') {
      try { cleanParams = JSON.parse(JSON.stringify(params)); } catch (_) { cleanParams = {}; }
    }
    return Object.freeze({
      kind: 'proposal',
      surfaceId: surfaceId || '',
      episodeId: episodeId || '',
      componentId: componentId || '',
      action: action || '',
      params: Object.freeze(cleanParams),
      inputs: Object.freeze(cleanInputs),
    });
  }

  function collectInitialInputs(view) {
    const inputs = {};
    function walk(node) {
      if (!node || typeof node !== 'object') return;
      const name = node.name || node.id;
      if (node.type === 'text-input' && name) {
        inputs[name] = typeof node.value === 'string' ? node.value : '';
      } else if (node.type === 'number-input' && name) {
        inputs[name] = Number.isFinite(node.value) ? node.value : 0;
      } else if (node.type === 'toggle' && name) {
        inputs[name] = Boolean(node.checked || node.value === true);
      } else if (node.type === 'file-picker' && name) {
        inputs[name] = typeof node.value === 'string' && isSafeWorktreePath(node.value) ? node.value : '';
      }
      if (Array.isArray(node.children)) node.children.forEach(walk);
    }
    rootComponentsOf(view).forEach(walk);
    return inputs;
  }

  function mountView(container, view, opts = {}) {
    let currentView = view;
    let inputs = collectInitialInputs(view);

    function syncInput(target) {
      if (!target || !target.getAttribute) return;
      const name = target.getAttribute('data-a2ui-input');
      if (!name) return;
      const kind = target.getAttribute('data-a2ui-input-kind');
      if (kind === 'toggle') {
        inputs[name] = Boolean(target.checked);
      } else if (kind === 'number') {
        const n = Number(target.value);
        inputs[name] = Number.isFinite(n) ? n : 0;
      } else if (kind === 'file-picker') {
        const v = String(target.value || '');
        inputs[name] = isSafeWorktreePath(v) ? v : '';
      } else {
        inputs[name] = String(target.value ?? '');
      }
    }

    function render() {
      container.innerHTML = renderViewHTML(currentView, opts);
    }

    function onInput(event) {
      syncInput(event.target);
    }

    function onClick(event) {
      const target = event.target?.closest?.('[data-a2ui-action], [data-a2ui-option-id], [data-a2ui-object-ref], [data-a2ui-output-ref]');
      if (!target) return;
      const surfaceId = currentView?.surfaceId || '';
      const episodeId = opts.hostContext?.episodeId || '';

      if (target.hasAttribute('data-a2ui-action')) {
        let params = {};
        try { params = JSON.parse(target.getAttribute('data-a2ui-params') || '{}'); } catch (_) { params = {}; }
        const proposal = buildProposal({
          kind: 'proposal',
          surfaceId,
          episodeId,
          componentId: target.getAttribute('data-a2ui-component-id') || '',
          action: target.getAttribute('data-a2ui-action') || '',
          params,
          inputs,
        });
        opts.onProposal?.(proposal);
        return;
      }
      if (target.hasAttribute('data-a2ui-option-id')) {
        const decision = buildProposal({
          kind: 'decision',
          surfaceId,
          episodeId,
          componentId: target.getAttribute('data-a2ui-component-id') || '',
          choiceId: target.getAttribute('data-a2ui-choice-id') || '',
          optionId: target.getAttribute('data-a2ui-option-id') || '',
          inputs,
        });
        opts.onProposal?.(decision);
        return;
      }
      if (target.hasAttribute('data-a2ui-object-ref')) {
        opts.onObjectOpen?.({ objectRef: target.getAttribute('data-a2ui-object-ref') });
        return;
      }
      if (target.hasAttribute('data-a2ui-output-ref')) {
        opts.onOutputOpen?.({ outputRef: target.getAttribute('data-a2ui-output-ref') });
      }
    }

    render();
    container.addEventListener?.('input', onInput);
    container.addEventListener?.('change', onInput);
    container.addEventListener?.('click', onClick);

    return {
      getInputs() { return { ...inputs }; },
      update(nextView) {
        currentView = nextView;
        inputs = { ...collectInitialInputs(nextView), ...inputs };
        render();
      },
      destroy() {
        container.removeEventListener?.('input', onInput);
        container.removeEventListener?.('change', onInput);
        container.removeEventListener?.('click', onClick);
      },
    };
  }

  function mountAppMode(container, opts = {}) {
    let stripOpts = { ...(opts.strip || {}) };
    const doc = container.ownerDocument || (typeof document !== 'undefined' ? document : null);
    if (!doc) throw new Error('mountAppMode requires a DOM container');

    const shell = doc.createElement('div');
    shell.className = 'a2ui-appmode-shell';
    shell.setAttribute('data-a2ui-appmode', 'true');

    const stripHost = doc.createElement('div');
    stripHost.className = 'a2ui-world-strip-host';
    stripHost.innerHTML = renderWorldStripHTML(stripOpts);

    const viewport = doc.createElement('div');
    viewport.className = 'a2ui-appmode-viewport';
    viewport.setAttribute('data-a2ui-viewport', 'true');

    shell.appendChild(stripHost);
    shell.appendChild(viewport);
    container.innerHTML = '';
    container.appendChild(shell);

    const viewCtrl = mountView(viewport, opts.view, {
      mode: 'app',
      hostContext: { ...(opts.hostContext || {}), episodeId: stripOpts.episodeId || opts.hostContext?.episodeId || '' },
      readOnly: Boolean(opts.readOnly),
      onProposal: opts.onProposal,
      onObjectOpen: opts.onObjectOpen,
      onOutputOpen: opts.onOutputOpen,
    });

    function triggerQuit() {
      opts.onQuit?.({
        episodeId: stripOpts.episodeId || '',
        appName: stripOpts.appName || '',
        stopEpisode: false,
      });
    }

    function onStripClick(event) {
      const target = event.target?.closest?.('[data-world-strip-quit], [data-world-strip-needs-you]');
      if (!target) return;
      if (target.hasAttribute('data-world-strip-quit')) {
        triggerQuit();
      } else if (target.hasAttribute('data-world-strip-needs-you')) {
        opts.onNeedsYou?.({
          episodeId: stripOpts.episodeId || '',
          count: stripOpts.needsYouCount || (stripOpts.needsYou ? 1 : 0),
        });
      }
    }

    function onKeyDown(event) {
      if (event.key === 'Escape') {
        event.preventDefault?.();
        triggerQuit();
      }
    }

    stripHost.addEventListener?.('click', onStripClick);
    doc.addEventListener?.('keydown', onKeyDown);

    return {
      getInputs: () => viewCtrl.getInputs(),
      updateView: nextView => viewCtrl.update(nextView),
      updateStrip(nextStrip) {
        stripOpts = { ...stripOpts, ...(nextStrip || {}) };
        stripHost.innerHTML = renderWorldStripHTML(stripOpts);
      },
      quit: triggerQuit,
      destroy() {
        stripHost.removeEventListener?.('click', onStripClick);
        doc.removeEventListener?.('keydown', onKeyDown);
        viewCtrl.destroy();
        shell.remove?.();
      },
    };
  }

  function safeOutputExample(glob, fallback) {
    if (typeof glob !== 'string' || !glob.trim()) return fallback;
    const sample = glob
      .replace(/\*\*\//g, '')
      .replace(/\*/g, 'latest');
    return isSafeWorktreePath(sample) ? sample : fallback;
  }

  function buildGrantsTable(app) {
    const detailed = Array.isArray(app?.grantDetails) && app.grantDetails.length
      ? app.grantDetails
      : (Array.isArray(app?.grants) ? app.grants : []);
    const rows = detailed.map(g => {
      if (typeof g === 'string') {
        return { effect: g, scope: 'worktree', budget: 'manifest' };
      }
      return {
        effect: g?.effect || 'unknown',
        scope: g?.scope || 'worktree',
        budget: g?.budget != null ? String(g.budget) : 'manifest',
      };
    });
    if (!rows.length) {
      rows.push({ effect: 'Workspace.Read', scope: 'worktree', budget: 'declared' });
    }
    return {
      type: 'table',
      columns: [
        { key: 'effect', label: 'Effect' },
        { key: 'scope', label: 'Scope' },
        { key: 'budget', label: 'Budget' },
      ],
      rows,
    };
  }

  function buildDeclaredOutputsRow(app, fallbackPaths) {
    const rawOutputs = Array.isArray(app?.outputs) && app.outputs.length ? app.outputs : fallbackPaths;
    const links = [];
    for (const item of rawOutputs) {
      const glob = typeof item === 'string' ? item : item?.glob;
      const sample = safeOutputExample(glob, fallbackPaths[0] || 'out/report.md');
      links.push({
        type: 'output-link',
        outputRef: sample,
        label: glob && glob !== sample ? `${sample} (${glob})` : sample,
      });
    }
    return { type: 'row', children: links };
  }

  function buildChecksChecklist(app, fallbackChecks) {
    const names = Array.isArray(app?.checks) && app.checks.length
      ? app.checks.map(c => (typeof c === 'string' ? c : c?.name)).filter(Boolean)
      : fallbackChecks;
    return {
      type: 'checklist',
      steps: names.map((name, idx) => ({
        label: `Check: ${name}`,
        state: idx === 0 ? 'working' : 'waiting',
      })),
    };
  }

  function buildAppPreviewView(app, opts = {}) {
    const name = String(app?.name || 'world-app');
    const title = String(app?.title || name);
    const version = app?.version ? `v${app.version}` : 'preview';
    const summary = String(app?.summary || 'Manifest-driven World application preview.');
    const agent = String(app?.agent || 'claude');
    const mode = String(app?.mode || 'headless');
    const episodeId = String(opts.episodeId || `preview-${name}`);
    const extraFiles = Array.isArray(opts.worktreeFiles) ? opts.worktreeFiles.filter(isSafeWorktreePath) : [];
    const mergeFiles = defaults => Array.from(new Set([...defaults, ...extraFiles])).filter(isSafeWorktreePath);

    const headerCard = {
      type: 'card',
      title,
      subtitle: `${name} · ${version} · ${agent} (${mode})`,
      children: [
        { type: 'text', text: summary },
        {
          type: 'row',
          children: [
            { type: 'grade-badge', objectRef: `preview:${name}:ungraded` },
            { type: 'text', text: 'Interactive App Mode preview — sample data is CLAIMED and actions emit proposal JSON only.' },
          ],
        },
      ],
    };

    const contractCard = {
      type: 'card',
      title: 'Authority & declared contract',
      subtitle: app?.launchable ? 'Published manifest' : 'Preview manifest (read-only)',
      children: [
        buildGrantsTable(app),
        buildDeclaredOutputsRow(app, [`out/${name}-preview.md`]),
      ],
    };

    let worktreeFiles;
    let bodyCards;

    if (name === 'docparse-convert') {
      worktreeFiles = mergeFiles([
        'docs/examples/quarterly-brief.docx',
        'docs/examples/architecture-notes.pdf',
        'docs/examples/release-checklist.pptx',
        'docs/QUICKSTART.md',
      ]);
      bodyCards = [
        {
          type: 'card',
          title: 'Conversion inputs',
          subtitle: 'App Mode input primitives',
          children: [
            {
              type: 'row',
              children: [
                { type: 'file-picker', name: 'source', label: 'Source document', value: worktreeFiles[0] || '' },
                { type: 'text-input', name: 'outputDir', label: 'Output folder', value: 'out/converted', placeholder: 'out/...' },
                { type: 'number-input', name: 'maxPages', label: 'Max pages', value: 50, min: 1, max: 500, step: 1 },
              ],
            },
            { type: 'toggle', name: 'strictTables', label: 'Preserve strict Markdown table alignment', checked: true },
          ],
        },
        {
          type: 'card',
          title: 'Conversion batch (preview)',
          subtitle: 'CLAIMED sample plan',
          children: [
            buildChecksChecklist(app, ['ailang-test']),
            {
              type: 'table',
              columns: [
                { key: 'source', label: 'Source' },
                { key: 'format', label: 'Format' },
                { key: 'output', label: 'Declared output' },
                { key: 'status', label: 'Preview status' },
              ],
              rows: [
                { source: 'docs/examples/quarterly-brief.docx', format: 'DOCX', output: 'out/quarterly-brief.md', status: 'queued' },
                { source: 'docs/examples/architecture-notes.pdf', format: 'PDF', output: 'out/architecture-notes.md', status: 'queued' },
                { source: 'docs/examples/release-checklist.pptx', format: 'PPTX', output: 'out/release-checklist.md', status: 'queued' },
              ],
            },
            {
              type: 'chart',
              kind: 'bar',
              title: 'Estimated pages per document (preview)',
              series: [
                { name: 'pages', points: [{ x: 'brief', y: 12 }, { x: 'arch', y: 28 }, { x: 'release', y: 9 }] },
              ],
            },
          ],
        },
        {
          type: 'card',
          title: 'Proposal & decision',
          children: [
            {
              type: 'choice',
              id: 'conflict-policy',
              question: 'If an output Markdown file already exists?',
              options: [
                { id: 'overwrite', label: 'Overwrite in worktree', description: 'Replace existing out/**/*.md in episode worktree' },
                { id: 'versioned', label: 'Write versioned copy', description: 'Append -v2 suffix before checking' },
                { id: 'skip', label: 'Skip existing', description: 'Convert only missing outputs' },
              ],
            },
            {
              type: 'row',
              children: [
                { type: 'action-button', id: 'btn-convert', action: 'convert-batch', label: 'Propose conversion run', variant: 'primary', params: { app: name, check: 'ailang-test' } },
                { type: 'action-button', id: 'btn-dry-run', action: 'dry-run', label: 'Propose dry-run scan', params: { app: name, writeOutputs: false } },
              ],
            },
          ],
        },
      ];
    } else if (name === 'repo-health-audit') {
      worktreeFiles = mergeFiles([
        'go.mod',
        'host/surfacepage/app.go',
        'host/appmanifest/manifest.go',
        'design_docs/world-mission.md',
      ]);
      bodyCards = [
        {
          type: 'card',
          title: 'Audit scope',
          subtitle: 'App Mode input primitives',
          children: [
            {
              type: 'row',
              children: [
                { type: 'file-picker', name: 'focusPath', label: 'Focus path', value: worktreeFiles[0] || '' },
                { type: 'text-input', name: 'packagePattern', label: 'Go test pattern', value: './host/...', placeholder: './...' },
                { type: 'number-input', name: 'todoLimit', label: 'Max open TODOs', value: 25, min: 1, max: 200, step: 1 },
              ],
            },
            { type: 'toggle', name: 'includeVet', label: 'Include go vet static analysis', checked: true },
          ],
        },
        {
          type: 'card',
          title: 'Health checks & signals (preview)',
          subtitle: 'CLAIMED sample telemetry',
          children: [
            buildChecksChecklist(app, ['go-test', 'go-vet']),
            {
              type: 'chart',
              kind: 'bar',
              title: 'Sample check timings in seconds (preview)',
              series: [
                { name: 'seconds', points: [{ x: 'lawratchet', y: 1 }, { x: 'surface', y: 4 }, { x: 'daemon', y: 7 }, { x: 'go-vet', y: 2 }] },
              ],
            },
            {
              type: 'table',
              columns: [
                { key: 'area', label: 'Area' },
                { key: 'check', label: 'Check' },
                { key: 'signal', label: 'Preview note' },
              ],
              rows: [
                { area: 'host/appmanifest', check: 'go-test', signal: 'manifest & drift checks queued' },
                { area: 'host/surfacepage', check: 'go-test', signal: 'A2UI catalog & bundle checks queued' },
                { area: 'workspace TODOs', check: 'go-vet', signal: 'inventory written to reports/repo-health-latest.md' },
              ],
            },
          ],
        },
        {
          type: 'card',
          title: 'Proposal & decision',
          children: [
            {
              type: 'choice',
              id: 'severity-gate',
              question: 'Which findings should the health brief highlight?',
              options: [
                { id: 'errors-only', label: 'Failures only', description: 'Only failing tests or vet diagnostics' },
                { id: 'warnings-and-todos', label: 'Warnings & TODOs', description: 'Include open TODOs and skipped suites' },
                { id: 'full-inventory', label: 'Full inventory', description: 'Complete package-by-package summary' },
              ],
            },
            {
              type: 'row',
              children: [
                { type: 'action-button', id: 'btn-audit', action: 'run-audit', label: 'Propose health audit', variant: 'primary', params: { app: name, checks: ['go-test', 'go-vet'] } },
                { type: 'action-button', id: 'btn-report', action: 'draft-report', label: 'Propose Markdown report', params: { app: name, output: 'reports/repo-health-latest.md' } },
              ],
            },
          ],
        },
      ];
    } else if (name === 'docs-brief') {
      worktreeFiles = mergeFiles([
        'README.md',
        'docs/QUICKSTART.md',
        'design_docs/world-mission.md',
        'CLAUDE.md',
      ]);
      bodyCards = [
        {
          type: 'card',
          title: 'Brief parameters',
          subtitle: 'App Mode input primitives',
          children: [
            {
              type: 'row',
              children: [
                { type: 'file-picker', name: 'anchorDoc', label: 'Anchor document', value: worktreeFiles[0] || '' },
                { type: 'text-input', name: 'sinceRef', label: 'Changes since ref', value: 'origin/dev', placeholder: 'origin/dev' },
                { type: 'number-input', name: 'maxCommits', label: 'Max commits', value: 30, min: 5, max: 200, step: 5 },
              ],
            },
            { type: 'toggle', name: 'includeReleaseNotes', label: 'Also generate docs/release-notes-*.md', checked: true },
          ],
        },
        {
          type: 'card',
          title: 'Change synthesis plan (preview)',
          subtitle: 'CLAIMED outline & timeline',
          children: [
            {
              type: 'timeline',
              events: [
                { at: 'Step 1', label: 'Read recent commits & merged PR summaries', detail: 'Workspace.Read + git-read' },
                { at: 'Step 2', label: 'Draft docs/brief.md and release notes', detail: 'Workspace.Write' },
                { at: 'Step 3', label: 'Verify brief-nonempty check', detail: 'test -s docs/brief.md' },
              ],
            },
            {
              type: 'list',
              items: [
                'Headline product & surface capabilities',
                'Operator setup, flags, and safety notes',
                'Open follow-ups and linked checks',
              ],
            },
            buildChecksChecklist(app, ['brief-nonempty']),
          ],
        },
        {
          type: 'card',
          title: 'Proposal & decision',
          children: [
            {
              type: 'choice',
              id: 'audience',
              question: 'Target audience for the synthesized brief?',
              options: [
                { id: 'operator', label: 'Operator brief', description: 'Concise commands, invariants, and rollout notes' },
                { id: 'contributors', label: 'Contributor changelog', description: 'Package changes, tests, and architecture' },
                { id: 'release', label: 'Release notes', description: 'External-ready highlights and migration guidance' },
              ],
            },
            {
              type: 'row',
              children: [
                { type: 'action-button', id: 'btn-brief', action: 'synthesize-brief', label: 'Propose docs brief', variant: 'primary', params: { app: name, output: 'docs/brief.md' } },
                { type: 'action-button', id: 'btn-release', action: 'draft-release-notes', label: 'Propose release notes', params: { app: name, glob: 'docs/release-notes-*.md' } },
              ],
            },
          ],
        },
      ];
    } else if (name === 'pr-review-packet') {
      worktreeFiles = mergeFiles([
        'host/daemon/surface_blob.go',
        'host/surfacepage/app/a2ui.js',
        'host/surfacepage/app/app.js',
        'host/appmanifest/manifest.go',
      ]);
      bodyCards = [
        {
          type: 'card',
          title: 'Review target',
          subtitle: 'App Mode input primitives',
          children: [
            {
              type: 'row',
              children: [
                { type: 'file-picker', name: 'entryFile', label: 'Primary file to inspect', value: worktreeFiles[0] || '' },
                { type: 'text-input', name: 'baseBranch', label: 'Base branch', value: 'dev', placeholder: 'dev' },
                { type: 'number-input', name: 'maxFindings', label: 'Max findings', value: 15, min: 1, max: 100, step: 1 },
              ],
            },
            { type: 'toggle', name: 'requireTests', label: 'Require go-test green before approval recommendation', checked: true },
          ],
        },
        {
          type: 'card',
          title: 'Review checklist & risk matrix (preview)',
          subtitle: 'CLAIMED preview structure',
          children: [
            buildChecksChecklist(app, ['go-test']),
            {
              type: 'table',
              columns: [
                { key: 'surface', label: 'Review axis' },
                { key: 'risk', label: 'Focus' },
                { key: 'artifact', label: 'Packet section' },
              ],
              rows: [
                { surface: 'Correctness & edge cases', risk: 'Boundary conditions & error handling', artifact: 'Findings table' },
                { surface: 'Tests & non-vacuous gates', risk: 'Coverage of failure modes', artifact: 'Verification summary' },
                { surface: 'Contract & law ratchet', risk: 'No new pure Go policy drift', artifact: 'Open decisions' },
              ],
            },
          ],
        },
        {
          type: 'card',
          title: 'Review posture & actions',
          children: [
            {
              type: 'choice',
              id: 'review-stance',
              question: 'Recommended packet posture?',
              options: [
                { id: 'approve-if-green', label: 'Approve if checks pass', description: 'Ready to merge once go-test is green' },
                { id: 'request-changes', label: 'Request changes', description: 'Hold merge until blocking items resolve' },
                { id: 'comment-only', label: 'Comment only', description: 'Emit structured notes without a merge verdict' },
              ],
            },
            {
              type: 'row',
              children: [
                { type: 'action-button', id: 'btn-packet', action: 'build-review-packet', label: 'Propose PR review packet', variant: 'primary', params: { app: name, output: 'reports/pr-review-latest.md' } },
                { type: 'action-button', id: 'btn-questions', action: 'list-open-decisions', label: 'Propose open-decisions list', params: { app: name } },
              ],
            },
          ],
        },
      ];
    } else {
      worktreeFiles = mergeFiles([
        'README.md',
        'docs/QUICKSTART.md',
        'design_docs/world-mission.md',
      ]);
      bodyCards = [
        {
          type: 'card',
          title: 'Inputs',
          subtitle: 'Generic manifest-driven App Mode controls',
          children: [
            {
              type: 'row',
              children: [
                { type: 'file-picker', name: 'targetFile', label: 'Worktree file', value: worktreeFiles[0] || '' },
                { type: 'text-input', name: 'taskNote', label: 'Task note', value: '', placeholder: 'Describe focus for this run…' },
                { type: 'number-input', name: 'limit', label: 'Item limit', value: 20, min: 1, max: 500, step: 1 },
              ],
            },
            { type: 'toggle', name: 'dryRun', label: 'Dry-run proposal only', checked: true },
          ],
        },
        {
          type: 'card',
          title: 'Declared checks',
          children: [
            buildChecksChecklist(app, ['manifest-check']),
          ],
        },
        {
          type: 'card',
          title: 'Proposal & decision',
          children: [
            {
              type: 'choice',
              id: 'run-posture',
              question: 'How should this app prepare its work?',
              options: [
                { id: 'standard', label: 'Standard run', description: 'Follow declared grants and checks' },
                { id: 'dry-run', label: 'Dry-run first', description: 'Report planned changes before writing outputs' },
              ],
            },
            {
              type: 'row',
              children: [
                { type: 'action-button', id: 'btn-propose', action: 'propose-app-run', label: 'Propose app action', variant: 'primary', params: { app: name } },
              ],
            },
          ],
        },
      ];
    }

    const view = {
      surfaceId: `preview:${name}`,
      title: `${title} · App Mode Preview`,
      components: [headerCard, contractCard, ...bodyCards],
    };
    const strip = {
      appName: name,
      appVersion: version,
      episodeId,
      actor: agent,
      liveState: 'idle',
      needsYouCount: 0,
    };
    const hostContext = {
      episodeId,
      grades: {},
      resolvedObjects: new Set(),
      states: {},
      outputs: {},
      worktreeFiles,
    };
    return { view, strip, hostContext };
  }

  const api = {
    BASE_CATALOG,
    APP_INPUT_CATALOG,
    LIMITS,
    isAllowedType,
    isSafeWorktreePath,
    isSafeBlobURL,
    validateView,
    renderViewHTML,
    renderWorldStripHTML,
    buildProposal,
    collectInitialInputs,
    buildAppPreviewView,
    mountView,
    mountAppMode,
  };

  if (typeof window !== 'undefined') window.WorldA2UI = api;
  if (typeof module !== 'undefined') module.exports = api;
})();
