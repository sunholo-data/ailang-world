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
  const VALID_LIVE_STATES = new Set(['working', 'waiting', 'done', 'blocked', 'failed', 'idle', 'preview', 'published', 'running']);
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
        const layoutCls = node.layout === 'workspace'
          ? ' a2ui-workspace'
          : node.layout === 'banner'
            ? ' a2ui-banner-row'
            : node.layout === 'actions'
              ? ' a2ui-actions-row'
              : '';
        const children = (node.children || []).map(c => renderComponentHTML(c, ctx, depth + 1)).join('');
        return `<div class="a2ui-row${layoutCls}" data-a2ui-type="row">${children}</div>`;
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
        const toneCls = node.tone === 'banner'
          ? ' a2ui-card-banner'
          : node.tone === 'subtle'
            ? ' a2ui-card-subtle'
            : '';
        const head = node.title
          ? `<header class="a2ui-card-head"><h3 class="a2ui-card-title">${esc(node.title)}</h3>${node.subtitle ? `<span class="a2ui-card-sub">${esc(node.subtitle)}</span>` : ''}</header>`
          : '';
        const children = (node.children || []).map(c => renderComponentHTML(c, ctx, depth + 1)).join('');
        return `<section class="a2ui-card${toneCls}" data-a2ui-type="card">${head}<div class="a2ui-card-body">${children}</div></section>`;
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
    const appTitle = typeof stripOpts.appTitle === 'string' && stripOpts.appTitle.trim()
      ? stripOpts.appTitle.trim()
      : appName;
    const appVersion = stripOpts.appVersion || '';
    const episodeId = stripOpts.episodeId || '';
    const actor = stripOpts.actor || '';
    const rawState = typeof stripOpts.liveState === 'string' ? stripOpts.liveState.toLowerCase() : 'working';
    const liveState = VALID_LIVE_STATES.has(rawState) ? rawState : 'working';
    const stateLabel = typeof stripOpts.stateLabel === 'string' && stripOpts.stateLabel.trim()
      ? stripOpts.stateLabel.trim()
      : liveState;
    const runningCount = Number.isInteger(stripOpts.runningCount) && stripOpts.runningCount > 0
      ? stripOpts.runningCount
      : 0;
    const quitTitle = typeof stripOpts.quitTitle === 'string' && stripOpts.quitTitle.trim()
      ? stripOpts.quitTitle.trim()
      : 'Back to Apps (Esc)';
    const needsYouCount = Number.isInteger(stripOpts.needsYouCount) && stripOpts.needsYouCount > 0
      ? stripOpts.needsYouCount
      : (stripOpts.needsYou ? 1 : 0);

    const metaParts = [];
    if (actor) metaParts.push(actor);
    if (episodeId) metaParts.push(episodeId);
    const metaHTML = metaParts.length
      ? `<span class="a2ui-strip-meta mono">${esc(metaParts.join(' · '))}</span>`
      : '';

    const runningHTML = runningCount > 0
      ? `<span class="a2ui-strip-state a2ui-strip-state-running" data-world-strip-running="${runningCount}"><i class="live-pulse" aria-hidden="true"></i>Running · ${runningCount}</span>`
      : '';

    const needsHTML = needsYouCount > 0
      ? `<button type="button" class="a2ui-strip-needs" data-world-strip-needs-you="true" aria-label="Needs you: ${needsYouCount} pending">` +
        `Needs you <span class="a2ui-strip-needs-count">${needsYouCount}</span></button>`
      : '';

    return `<header class="a2ui-world-strip" data-world-strip="true" data-world-strip-state="${esc(liveState)}" aria-label="Application bar">` +
      `<div class="a2ui-strip-id">` +
      `<button type="button" class="a2ui-strip-back" data-world-strip-quit="true" title="${esc(quitTitle)}">← Apps</button>` +
      `<nav class="a2ui-strip-crumb" aria-label="Application breadcrumb">` +
      `<span class="a2ui-strip-crumb-root">Apps</span>` +
      `<span class="a2ui-strip-crumb-sep" aria-hidden="true">/</span>` +
      `<strong class="a2ui-strip-name">${esc(appTitle)}</strong>` +
      `</nav>` +
      `${appVersion ? `<span class="a2ui-strip-ver mono">${esc(appVersion)}</span>` : ''}` +
      `${metaHTML}` +
      `</div>` +
      `<div class="a2ui-strip-status">` +
      `<span class="a2ui-strip-state a2ui-strip-state-${esc(liveState)}" data-world-strip-live-state="${esc(liveState)}">${esc(stateLabel)}</span>` +
      `${runningHTML}` +
      `${needsHTML}` +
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

  function friendlyCheckLabel(name) {
    switch (name) {
      case 'ailang-test': return 'ailang test (package verification)';
      case 'go-test': return 'go test ./...';
      case 'go-vet': return 'go vet ./...';
      case 'brief-nonempty': return 'Non-empty output check (out/brief.md)';
      default: return `Check: ${name}`;
    }
  }

  function buildChecksChecklist(app, fallbackChecks) {
    const names = Array.isArray(app?.checks) && app.checks.length
      ? app.checks.map(c => (typeof c === 'string' ? c : c?.name)).filter(Boolean)
      : fallbackChecks;
    return {
      type: 'checklist',
      steps: names.map((name, idx) => ({
        label: friendlyCheckLabel(name),
        state: idx === 0 ? 'done' : 'waiting',
      })),
    };
  }

  function buildAppPreviewView(app, opts = {}) {
    const name = String(app?.name || 'world-app');
    const title = String(app?.title || name);
    const version = app?.version ? `v${app.version}` : 'preview';
    const summary = String(app?.summary || 'Manifest-driven World application preview.');
    const agent = String(app?.agent || 'claude');
    const episodeId = String(opts.episodeId || `preview-${name}`);
    const extraFiles = Array.isArray(opts.worktreeFiles) ? opts.worktreeFiles.filter(isSafeWorktreePath) : [];
    const mergeFiles = (defaults, filterFn) => {
      const filteredExtra = typeof filterFn === 'function' ? extraFiles.filter(filterFn) : extraFiles;
      return Array.from(new Set([...defaults, ...filteredExtra])).filter(isSafeWorktreePath);
    };

    const previewBanner = {
      type: 'card',
      tone: 'banner',
      children: [
        {
          type: 'row',
          layout: 'banner',
          children: [
            { type: 'grade-badge', objectRef: `preview:${name}:ungraded` },
            {
              type: 'text',
              text: `Sample preview of ${title} — live app launching lands with Row 274 M2. Actions below show the exact typed proposal World will check.`,
            },
          ],
        },
      ],
    };

    let worktreeFiles;
    let leftCard;
    let rightCard;

    if (name === 'docparse-convert') {
      const docExtRe = /\.(docx|pptx|xlsx|pdf|md)$/i;
      worktreeFiles = mergeFiles([
        'docs/examples/quarterly-brief.docx',
        'docs/examples/roadmap-deck.pptx',
        'docs/examples/budget-summary.xlsx',
        'docs/QUICKSTART.md',
      ], f => docExtRe.test(f));

      leftCard = {
        type: 'card',
        title: '1. Pick documents to convert',
        subtitle: 'Inputs & actions',
        children: [
          { type: 'file-picker', name: 'source', label: 'Source document', value: worktreeFiles[0] || '' },
          { type: 'toggle', name: 'preserveTablesAndHeadings', label: 'Preserve tables & headings', checked: true },
          {
            type: 'row',
            layout: 'actions',
            children: [
              {
                type: 'action-button',
                id: 'btn-convert',
                action: 'convert-documents',
                label: 'Convert selected files',
                variant: 'primary',
                params: { app: name, check: 'ailang-test' },
              },
            ],
          },
        ],
      };

      rightCard = {
        type: 'card',
        title: '2. Converted Markdown & verification',
        subtitle: 'Outputs & checks',
        children: [
          {
            type: 'table',
            columns: [
              { key: 'file', label: 'Converted file' },
              { key: 'status', label: 'Status' },
              { key: 'size', label: 'Size' },
            ],
            rows: [
              { file: 'out/quarterly-brief.md', status: 'converted', size: '18 KB' },
              { file: 'out/roadmap-deck.md', status: 'converted', size: '11 KB' },
              { file: 'out/budget-summary.md', status: 'converted', size: '9 KB' },
            ],
          },
          {
            type: 'row',
            children: [
              { type: 'output-link', outputRef: 'out/quarterly-brief.md', label: 'out/quarterly-brief.md' },
              { type: 'output-link', outputRef: 'out/roadmap-deck.md', label: 'out/roadmap-deck.md' },
              { type: 'output-link', outputRef: 'out/budget-summary.md', label: 'out/budget-summary.md' },
            ],
          },
          buildChecksChecklist(app, ['ailang-test']),
        ],
      };
    } else if (name === 'repo-health-audit') {
      worktreeFiles = mergeFiles([
        'go.mod',
        'host/surfacepage/app.go',
        'host/appmanifest/manifest.go',
      ]);

      leftCard = {
        type: 'card',
        title: '1. Audit scope',
        subtitle: 'Inputs & actions',
        children: [
          { type: 'text-input', name: 'targetPath', label: 'Target path', value: './host/...', placeholder: './...' },
          {
            type: 'column',
            children: [
              { type: 'toggle', name: 'goTest', label: 'go test', checked: true },
              { type: 'toggle', name: 'goVet', label: 'go vet', checked: true },
              { type: 'toggle', name: 'todoScan', label: 'TODO scan', checked: true },
            ],
          },
          {
            type: 'row',
            layout: 'actions',
            children: [
              {
                type: 'action-button',
                id: 'btn-audit',
                action: 'run-health-audit',
                label: 'Run health audit',
                variant: 'primary',
                params: { app: name, output: 'out/health-report.md' },
              },
            ],
          },
        ],
      };

      rightCard = {
        type: 'card',
        title: '2. Findings & report',
        subtitle: 'Outputs & checks',
        children: [
          {
            type: 'table',
            columns: [
              { key: 'severity', label: 'Severity' },
              { key: 'check', label: 'Check' },
              { key: 'finding', label: 'Summary' },
            ],
            rows: [
              { severity: 'Pass', check: 'go test', finding: 'All tested packages passing' },
              { severity: 'Pass', check: 'go vet', finding: '0 static analysis warnings' },
              { severity: 'Info', check: 'TODO scan', finding: '4 open TODOs listed for triage' },
            ],
          },
          {
            type: 'row',
            children: [
              { type: 'output-link', outputRef: 'out/health-report.md', label: 'out/health-report.md' },
            ],
          },
          buildChecksChecklist(app, ['go-test', 'go-vet']),
        ],
      };
    } else if (name === 'docs-brief') {
      worktreeFiles = mergeFiles([
        'README.md',
        'docs/QUICKSTART.md',
        'design_docs/world-mission.md',
      ]);

      leftCard = {
        type: 'card',
        title: '1. Brief inputs',
        subtitle: 'Inputs & actions',
        children: [
          { type: 'text-input', name: 'rangeOrTopic', label: 'Commit range or topic', value: 'origin/dev..HEAD', placeholder: 'e.g. origin/dev..HEAD or Row 276' },
          {
            type: 'choice',
            id: 'audience',
            question: 'Audience',
            options: [
              { id: 'maintainers', label: 'Maintainers', description: 'Architecture, tests, and operator notes' },
              { id: 'release-notes', label: 'Release notes', description: 'User-facing highlights and changes' },
            ],
          },
          {
            type: 'row',
            layout: 'actions',
            children: [
              {
                type: 'action-button',
                id: 'btn-draft-brief',
                action: 'draft-brief',
                label: 'Draft brief',
                variant: 'primary',
                params: { app: name, output: 'out/brief.md' },
              },
            ],
          },
        ],
      };

      rightCard = {
        type: 'card',
        title: '2. Output brief & checks',
        subtitle: 'Outputs & checks',
        children: [
          {
            type: 'card',
            tone: 'subtle',
            title: 'Sample brief summary',
            children: [
              { type: 'text', text: 'Synthesizes recent commits into clear highlights, operational notes, and open follow-ups.' },
              {
                type: 'list',
                items: [
                  'Surface UX updates and workspace improvements',
                  'Safety gates and check verification status',
                  'Open decisions ready for review',
                ],
              },
            ],
          },
          {
            type: 'row',
            children: [
              { type: 'output-link', outputRef: 'out/brief.md', label: 'out/brief.md' },
            ],
          },
          buildChecksChecklist(app, ['brief-nonempty']),
        ],
      };
    } else if (name === 'pr-review-packet') {
      worktreeFiles = mergeFiles([
        'host/surfacepage/app/a2ui.js',
        'host/surfacepage/app/app.js',
        'host/appmanifest/manifest.go',
      ]);

      leftCard = {
        type: 'card',
        title: '1. Review checklist',
        subtitle: 'Checks & notes',
        children: [
          {
            type: 'checklist',
            steps: [
              { label: 'Tests passing (go test ./...)', state: 'done' },
              { label: 'Law ratchet clean (host/lawratchet)', state: 'done' },
              { label: 'Diff scope matches PR goal', state: 'working' },
            ],
          },
          { type: 'text-input', name: 'reviewNotes', label: 'Optional notes', value: '', placeholder: 'Add context or follow-up notes for the author…' },
        ],
      };

      rightCard = {
        type: 'card',
        title: '2. Review decision',
        subtitle: 'Findings & verdict',
        children: [
          {
            type: 'table',
            columns: [
              { key: 'severity', label: 'Severity' },
              { key: 'area', label: 'Area' },
              { key: 'finding', label: 'Finding' },
            ],
            rows: [
              { severity: 'Pass', area: 'host/surfacepage', finding: 'Closed-catalog and App Mode tests green' },
              { severity: 'Pass', area: 'host/lawratchet', finding: 'Zero new pure Go policy functions' },
              { severity: 'Note', area: 'diff scope', finding: 'Changes stay focused inside preview face files' },
            ],
          },
          {
            type: 'choice',
            id: 'review-decision',
            question: 'Decision',
            options: [
              { id: 'approve-pr', label: 'Approve PR', description: 'Checks pass and diff is ready to merge' },
              { id: 'request-changes', label: 'Request changes', description: 'Hold merge until listed items resolve' },
            ],
          },
          {
            type: 'row',
            children: [
              { type: 'output-link', outputRef: 'out/review.md', label: 'out/review.md' },
            ],
          },
        ],
      };
    } else {
      worktreeFiles = mergeFiles([
        'README.md',
        'docs/QUICKSTART.md',
        'design_docs/world-mission.md',
      ]);
      const firstOutput = Array.isArray(app?.outputs) && app.outputs.length
        ? safeOutputExample(typeof app.outputs[0] === 'string' ? app.outputs[0] : app.outputs[0]?.glob, `out/${name}.md`)
        : `out/${name}.md`;

      leftCard = {
        type: 'card',
        title: '1. Run inputs',
        subtitle: 'Inputs & actions',
        children: [
          { type: 'file-picker', name: 'targetFile', label: 'Worktree file', value: worktreeFiles[0] || '' },
          { type: 'text-input', name: 'taskNote', label: 'Focus or note', value: '', placeholder: 'Optional note for this run…' },
          { type: 'toggle', name: 'dryRun', label: 'Dry-run proposal only', checked: true },
          {
            type: 'row',
            layout: 'actions',
            children: [
              {
                type: 'action-button',
                id: 'btn-propose',
                action: 'propose-app-run',
                label: 'Run app',
                variant: 'primary',
                params: { app: name },
              },
            ],
          },
        ],
      };

      rightCard = {
        type: 'card',
        title: '2. Output & checks',
        subtitle: 'Outputs & checks',
        children: [
          { type: 'text', text: summary },
          {
            type: 'row',
            children: [
              { type: 'output-link', outputRef: firstOutput, label: firstOutput },
            ],
          },
          buildChecksChecklist(app, ['manifest-check']),
        ],
      };
    }

    const view = {
      surfaceId: `preview:${name}`,
      title,
      components: [
        previewBanner,
        {
          type: 'row',
          layout: 'workspace',
          children: [leftCard, rightCard],
        },
      ],
    };
    const strip = {
      appName: name,
      appTitle: title,
      appVersion: version,
      episodeId,
      actor: agent,
      liveState: 'preview',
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
