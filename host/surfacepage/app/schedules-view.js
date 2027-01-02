// World Schedules & Quotas: dedicated top-level screen at /surface#schedules.
// Monitors fleet schedule & standing-allowance quotas at a glance and supports
// creating, editing, pausing, resuming, running, and removing schedules via
// GET /surface/schedules.json, GET /surface/allowances.json, GET /surface/presets.json,
// and POST /surface/schedules.
//
// Strict CSP: builds all DOM strictly with createElement / textContent / setAttribute
// (no HTML-string injection or inline handlers).
// Tailscale Cookie Rule: every fetch() uses { credentials: 'omit', cache: 'no-store' }.
(() => {
  'use strict';

  const SCHEDULES_JSON_URL = '/surface/schedules.json';
  const SCHEDULES_POST_URL = '/surface/schedules';
  const ALLOWANCES_JSON_URL = '/surface/allowances.json';
  const PRESETS_JSON_URL = '/surface/presets.json';
  const PROVIDER_QUOTAS_JSON_URL = '/surface/provider-quotas.json';
  const SCHEDULE_SCHEMA = 'world/schedule/v1';
  const FETCH_OPTS = Object.freeze({ credentials: 'omit', cache: 'no-store' });

  const INTERVAL_PRESETS = Object.freeze([
    Object.freeze({ label: '1h', seconds: 3600 }),
    Object.freeze({ label: '1.5h', seconds: 5400 }),
    Object.freeze({ label: '3h', seconds: 10800 }),
    Object.freeze({ label: '6h', seconds: 21600 }),
    Object.freeze({ label: '12h', seconds: 43200 }),
    Object.freeze({ label: '24h', seconds: 86400 }),
  ]);

  const DELIVERY_MODES = Object.freeze([
    Object.freeze({ value: 'auto_merge_on_green_ci', label: 'Auto-merge on green CI', short: 'auto-merge' }),
    Object.freeze({ value: 'auto_draft_pr', label: 'Open draft PR', short: 'draft PR' }),
    Object.freeze({ value: 'worktree_only', label: 'Worktree only (local)', short: 'worktree' }),
  ]);

  const BRANCH_MODES = Object.freeze([
    Object.freeze({ value: 'fresh', label: 'Fresh branch each run' }),
    Object.freeze({ value: 'continue', label: 'Continue mission branch' }),
  ]);

  const FILTER_MODES = Object.freeze([
    Object.freeze({ id: 'all', label: 'All' }),
    Object.freeze({ id: 'attention', label: 'Attention' }),
    Object.freeze({ id: 'active', label: 'Active' }),
    Object.freeze({ id: 'running', label: 'Running' }),
    Object.freeze({ id: 'paused', label: 'Paused' }),
    Object.freeze({ id: 'capped', label: 'At Cap / High' }),
  ]);

  const HIGH_SIGNAL_TAGS = new Set([
    '[DECISION]',
    '[ROADMAP-GAP]',
    '[NEEDS-DESIGN]',
    '[QUESTION]',
    '[DELIVERY-FAILED]',
    '[DOWNGRADED]',
    '[REVIEW-HOLD]',
    '[FAILED]',
  ]);

  const SUMMARY_HIGH_SIGNAL_TAGS = new Set([
    '[DECISION]',
    '[ROADMAP-GAP]',
    '[NEEDS-DESIGN]',
    '[QUESTION]',
  ]);

  // Mirrors Z3-verified assistantail/policy.reviewBriefSignalTier(tag).
  function reviewBriefSignalTier(tag) {
    return HIGH_SIGNAL_TAGS.has(String(tag || '').trim()) ? 'high' : 'fyi';
  }

  // Mirrors Z3-verified assistantail/policy.scheduleDeliveryNeedsNotice(deliveryStatus, awaitingReview).
  function scheduleDeliveryNeedsNotice(deliveryStatus, awaitingReview) {
    const st = String(deliveryStatus || '').trim();
    return Boolean(awaitingReview) || st === 'downgraded_to_draft' || st === 'delivery_failed';
  }

  const ID_RE = /^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$/;
  const GITHUB_PR_RE = /^https:\/\/github\.com\/[A-Za-z0-9._-]+\/[A-Za-z0-9._-]+\/pull\/\d+(?:[/?#].*)?$/;

  // ---------- Pure domain helpers (exported for Node tests) ----------

  // Mirrors Z3-verified assistantail/policy.quotaTier(used, limit).
  function quotaTier(used, limit) {
    const u = Math.trunc(Number(used) || 0);
    const l = Math.trunc(Number(limit) || 0);
    if (l <= 0) return 'unlimited';
    if (u >= l) return 'capped';
    if (u * 4 >= l * 3) return 'warn';
    return 'ok';
  }

  function quotaPercent(used, limit) {
    const u = Number(used) || 0;
    const l = Number(limit) || 0;
    if (l <= 0) return 0;
    return Math.max(0, Math.min(100, Math.round((u / l) * 100)));
  }

  function formatInterval(seconds) {
    const s = Math.trunc(Number(seconds) || 0);
    if (s <= 0) return 'interval';
    if (s % 3600 === 0) return `every ${s / 3600}h`;
    if (s < 7200 && s % 60 === 0) return `every ${s / 60}m`;
    if (s >= 3600 && s % 60 === 0) {
      const h = Math.floor(s / 3600);
      const m = Math.floor((s % 3600) / 60);
      return `every ${h}h ${m}m`;
    }
    if (s % 60 === 0) return `every ${s / 60}m`;
    return `every ${s}s`;
  }

  function formatTrigger(spec) {
    if (!spec) return '';
    if (spec.trigger_kind === 'interval') return formatInterval(spec.every_seconds);
    if (spec.trigger_kind === 'cron') return `cron: ${spec.cron_expr || ''}`.trim();
    if (spec.trigger_kind === 'event') return `event: ${spec.event_source || ''}`.trim();
    return String(spec.trigger_kind || '');
  }

  function formatDelivery(spec) {
    const mode = String(spec?.delivery_mode || 'worktree_only');
    const modeEntry = DELIVERY_MODES.find(m => m.value === mode) || DELIVERY_MODES[2];
    const autonomyLabel = spec?.pause_until_finished
      ? 'pause until finished'
      : spec?.allow_autonomous
        ? 'hands-free'
        : 'manual review';
    const branchLabel = spec?.branch_mode === 'continue' ? 'continue branch' : 'fresh branch';
    return {
      mode,
      modeLabel: modeEntry.short,
      autonomyLabel,
      branchLabel,
    };
  }

  function dailyResetCountdown(nowMs) {
    const ms = Number.isFinite(nowMs) ? nowMs : Date.now();
    const d = new Date(ms);
    const next = Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate() + 1, 0, 0, 0);
    const diffMs = Math.max(0, next - ms);
    const totalMin = Math.ceil(diffMs / 60000);
    const hours = Math.floor(totalMin / 60);
    const mins = totalMin % 60;
    const text = hours > 0 ? `Resets in ${hours}h ${mins}m` : `Resets in ${mins}m`;
    return { text, minutesLeft: totalMin, nextUTCISO: new Date(next).toISOString() };
  }

  function weeklyResetCountdown(nowMs) {
    const ms = Number.isFinite(nowMs) ? nowMs : Date.now();
    const d = new Date(ms);
    const dow = d.getUTCDay(); // 0=Sun, 1=Mon, ...
    const daysUntilMon = dow === 0 ? 1 : (8 - dow);
    const next = Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate() + daysUntilMon, 0, 0, 0);
    const diffMs = Math.max(0, next - ms);
    const totalHours = Math.ceil(diffMs / 3600000);
    const days = Math.floor(totalHours / 24);
    const hours = totalHours % 24;
    const detail = days > 0 ? `in ${days}d ${hours}h` : `in ${hours}h`;
    return { text: 'Resets Mon 00:00Z', detail, hoursLeft: totalHours, nextUTCISO: new Date(next).toISOString() };
  }

  function formatUTCShort(unixSec) {
    const sec = Number(unixSec) || 0;
    if (sec <= 0) return '';
    const d = new Date(sec * 1000);
    if (!Number.isFinite(+d)) return '';
    return d.toISOString().slice(0, 16).replace('T', ' ') + 'Z';
  }

  function formatUTCDate(unixSec) {
    const sec = Number(unixSec) || 0;
    if (sec <= 0) return '';
    const d = new Date(sec * 1000);
    if (!Number.isFinite(+d)) return '';
    return d.toISOString().slice(0, 10);
  }

  function formatNextRun(nextUnix, nowUnix) {
    const next = Number(nextUnix) || 0;
    if (next <= 0) return 'Not scheduled';
    const now = Number(nowUnix) || Math.floor(Date.now() / 1000);
    const diff = next - now;
    const utc = formatUTCShort(next);
    if (diff <= 0) return `Due now (${utc})`;
    if (diff < 60) return `in <1m (${utc})`;
    const mins = Math.round(diff / 60);
    if (mins < 60) return `in ${mins}m (${utc})`;
    const hours = Math.floor(mins / 60);
    const remM = mins % 60;
    if (hours < 48) return `in ${hours}h ${remM}m (${utc})`;
    const days = Math.floor(hours / 24);
    return `in ${days}d ${hours % 24}h (${utc})`;
  }

  function isSafeGitHubPRURL(url) {
    return typeof url === 'string' && GITHUB_PR_RE.test(url.trim());
  }

  function providerQuotaStatusMeta(provider) {
    const st = String(provider?.state || 'unknown').trim().toLowerCase();
    const enforced = Boolean(provider?.enforced);
    if (st === 'over') {
      return { label: 'OVER PACE', tone: 'err', blocking: true };
    }
    if (st === 'unknown') {
      return { label: 'UNKNOWN / AUTH', tone: 'warn', blocking: enforced };
    }
    return { label: 'OK', tone: 'ok', blocking: false };
  }

  function formatProviderResetCountdown(isoStr, nowUnix) {
    const raw = String(isoStr || '').trim();
    if (!raw) return '';
    const targetMs = Date.parse(raw);
    if (!Number.isFinite(targetMs) || targetMs <= 86400000) return '';
    const nowMs = (Number(nowUnix) || Math.floor(Date.now() / 1000)) * 1000;
    const diffSec = Math.round((targetMs - nowMs) / 1000);
    if (diffSec <= 0) return 'resets soon';
    if (diffSec < 60) return 'resets in <1m';
    const mins = Math.round(diffSec / 60);
    if (mins < 60) return `resets in ${mins}m`;
    const hours = Math.floor(mins / 60);
    const remM = mins % 60;
    if (hours < 48) return remM > 0 ? `resets in ${hours}h ${remM}m` : `resets in ${hours}h`;
    const days = Math.floor(hours / 24);
    const remH = hours % 24;
    return remH > 0 ? `resets in ${days}d ${remH}h` : `resets in ${days}d`;
  }

  function formatProviderWindowLabel(winObj) {
    if (winObj && winObj.label) return String(winObj.label);
    const mins = Math.trunc(Number(winObj?.window_minutes) || 0);
    if (mins <= 0) return 'window';
    if (mins % 1440 === 0) return `${mins / 1440}d`;
    if (mins % 60 === 0) return `${mins / 60}h`;
    return `${mins}m`;
  }

  function formatPct(n) {
    const v = Number(n) || 0;
    return Number.isInteger(v) ? `${v}%` : `${v.toFixed(1)}%`;
  }

  function formatNextRunCompact(nextUnix, nowUnix) {
    const next = Number(nextUnix) || 0;
    if (next <= 0) return 'Not scheduled';
    const now = Number(nowUnix) || Math.floor(Date.now() / 1000);
    const diff = next - now;
    if (diff <= 0) return 'Due now';
    if (diff < 60) return 'in <1m';
    const mins = Math.round(diff / 60);
    if (mins < 60) return `in ${mins}m`;
    const hours = Math.floor(mins / 60);
    const remM = mins % 60;
    if (hours < 48) return remM > 0 ? `in ${hours}h ${remM}m` : `in ${hours}h`;
    const days = Math.floor(hours / 24);
    const remH = hours % 24;
    return remH > 0 ? `in ${days}d ${remH}h` : `in ${days}d`;
  }

  function summarizeProviderReason(provider) {
    const raw = String(provider?.reason || '').trim();
    if (!raw) return '';
    if (/expired/i.test(raw) && /(token|oauth|keychain)/i.test(raw)) {
      return 'OAuth token expired — run "claude" to re-auth';
    }
    if (/missing/i.test(raw) && /api[_ ]?key/i.test(raw)) {
      return 'API key not configured';
    }
    if (/\b429\b|rate[- ]?limit/i.test(raw)) {
      return 'Rate limited — retry shortly';
    }
    if (/\b401\b|\b403\b|unauth/i.test(raw)) {
      return 'Auth failed — check credentials';
    }
    if (raw.length > 90) return raw.slice(0, 87).trimEnd() + '…';
    return raw;
  }

  function buildScheduleNotices(item, info, primaryAl) {
    const spec = item?.spec || {};
    const preset = String(spec.preset || '').trim();
    const alNeedsRenewal = Boolean(
      primaryAl && (primaryAl.tier === 'missing' || primaryAl.tier === 'stale' || primaryAl.tier === 'expired')
    );
    const alActionLabel = primaryAl?.tier === 'missing' ? 'Grant allowance →' : 'Renew allowance →';
    const notices = [];

    if (info.breakerPaused && item?.breaker?.pause_reason) {
      const actions = [];
      if (preset && alNeedsRenewal) {
        actions.push({ kind: 'allowance', label: alActionLabel, preset });
      }
      actions.push({ kind: 'resume', label: 'Resume' });
      notices.push({
        tone: 'err',
        text: `Circuit breaker: ${item.breaker.pause_reason}`,
        actions,
      });
    } else if (item?.paused && item?.pause_reason) {
      const actions = [];
      if (preset && alNeedsRenewal) {
        actions.push({ kind: 'allowance', label: alActionLabel, preset });
      }
      actions.push({ kind: 'resume', label: 'Resume' });
      notices.push({
        tone: 'warn',
        text: `Paused: ${item.pause_reason}`,
        actions,
      });
    }

    if (info.blocked && info.blockedKind) {
      const kind = info.blockedKind;
      const detail = info.blockedDetail || '';
      if (kind === 'allowance') {
        const actions = preset ? [{ kind: 'allowance', label: alActionLabel, preset }] : [];
        const text = detail === 'AllowanceRequired' && preset
          ? `Standing allowance required for ${preset}`
          : `Blocked (allowance): ${detail || 'standing allowance required'}`;
        notices.push({ tone: 'err', text, actions });
      } else if (kind === 'overlap') {
        const ep = detail.trim();
        const actions = ep ? [{ kind: 'episode', label: 'Open blocking episode →', episode: ep }] : [];
        if (item?.runner_kind !== 'cloud_run' && String(item?.active_episode || '').trim()) {
          actions.push({ kind: 'clear_orphan', label: 'Clear orphaned session' });
        }
        notices.push({
          tone: 'err',
          text: ep ? `Waiting on earlier episode ${ep}` : 'Blocked by an overlapping episode',
          actions,
        });
      } else if (kind === 'provider_quota') {
        notices.push({
          tone: 'warn',
          text: `Provider quota cap reached${detail ? ': ' + detail : ''}`,
          actions: [
            { kind: 'refresh_providers', label: 'Refresh quotas' },
            { kind: 'edit', label: 'Edit fallbacks' },
          ],
        });
      } else if (kind === 'exec_profile') {
        const actions = preset ? [{ kind: 'allowance', label: 'Check preset in Repos →', preset }] : [];
        notices.push({
          tone: 'err',
          text: `Blocked (exec profile): ${detail || 'profile mismatch'}`,
          actions,
        });
      } else if (kind === 'claude_token') {
        notices.push({
          tone: 'warn',
          text: 'Anthropic OAuth expired — run "claude" on Studio to re-authenticate',
          actions: [{ kind: 'edit', label: 'Edit fallbacks' }],
        });
      } else if (kind === 'cloud_concurrency') {
        notices.push({
          tone: 'warn',
          text: `Cloud Run concurrency cap reached${detail ? ': ' + detail : ''}`,
          actions: [{ kind: 'edit', label: 'Edit fallbacks' }],
        });
      } else if (kind === 'cloud_dispatch') {
        notices.push({
          tone: 'warn',
          text: `Cloud Run dispatch unavailable${detail ? ': ' + detail : ''}`,
          actions: [{ kind: 'edit', label: 'Edit fallbacks' }],
        });
      } else if (kind === 'launch_stagger') {
        notices.push({
          tone: 'warn',
          text: `Staggered until next tick${detail ? ': ' + detail : ''}`,
          actions: [],
        });
      } else if (kind === 'credentials_lock') {
        notices.push({
          tone: 'warn',
          text: `Credentials store busy — will retry without tripping breaker${detail ? ': ' + detail : ''}`,
          actions: [],
        });
      } else {
        notices.push({
          tone: 'err',
          text: `Blocked (${kind}): ${detail}`,
          actions: [],
        });
      }
    }

    if (item?.awaiting_review_episode) {
      notices.push({
        tone: 'warn',
        text: `Awaiting review: ${item.awaiting_review_episode}`,
        actions: [{ kind: 'episode', label: 'Review →', episode: item.awaiting_review_episode }],
      });
    }

    const deliveryStatus = String(item?.last_delivery_status || '').trim();
    const deliveryNote = String(item?.last_delivery_note || '').trim();
    if (deliveryStatus === 'downgraded_to_draft') {
      const actions = [];
      if (isSafeGitHubPRURL(item?.last_pr_url)) {
        actions.push({ kind: 'pr_link', label: 'Open draft PR →', url: String(item.last_pr_url).trim() });
      }
      if (!item?.awaiting_review_episode && item?.last_signal_episode) {
        actions.push({ kind: 'episode', label: 'Review brief →', episode: String(item.last_signal_episode).trim() });
      }
      notices.push({
        tone: 'warn',
        text: `Delivery downgraded to draft PR${deliveryNote ? ': ' + deliveryNote : ''}`,
        actions,
      });
    } else if (deliveryStatus === 'delivery_failed') {
      const actions = [];
      if (item?.last_signal_episode) {
        actions.push({ kind: 'episode', label: 'Review brief →', episode: String(item.last_signal_episode).trim() });
      }
      notices.push({
        tone: 'err',
        text: `Delivery failed${deliveryNote ? ': ' + deliveryNote : ''}`,
        actions,
      });
    }

    const signalTag = String(item?.last_signal_tag || '').trim();
    const signalSummary = String(item?.last_signal_summary || '').trim();
    if (SUMMARY_HIGH_SIGNAL_TAGS.has(signalTag)) {
      const ep = String(item?.last_signal_episode || item?.awaiting_review_episode || '').trim();
      const actions = ep ? [{ kind: 'episode', label: 'Review brief →', episode: ep }] : [];
      const text = signalSummary && signalSummary.startsWith(signalTag)
        ? signalSummary
        : `${signalTag} raised in Review Brief${signalSummary ? ': ' + signalSummary : ''}`;
      notices.push({
        tone: 'warn',
        text,
        actions,
      });
    }

    if (item?.early_end_wait && item.early_end_wait.reason) {
      const r = String(item.early_end_wait.reason);
      const text = r === 'count_absent'
        ? 'Waiting for previous episode session to close (no live agent process tracked)'
        : `Finishing wait: ${r}`;
      const ep = String(item.active_episode || '').trim();
      const actions = ep ? [{ kind: 'episode', label: 'Inspect episode →', episode: ep }] : [];
      if (r === 'count_absent' && item?.runner_kind !== 'cloud_run' && ep) {
        actions.push({ kind: 'clear_orphan', label: 'Clear orphaned session' });
      }
      notices.push({ tone: 'warn', text, actions });
    }

    return notices;
  }

  function isOptionalUnconfiguredProvider(provider) {
    if (!provider || typeof provider !== 'object') return false;
    const st = String(provider.state || 'unknown').trim().toLowerCase();
    if (st !== 'unknown' || Boolean(provider.enforced)) return false;
    const hasWindows = Array.isArray(provider.windows) && provider.windows.length > 0;
    const hasSpend = Number(provider.limit_usd) > 0 || Number(provider.allowance_usd) > 0;
    const hasReqs = Number(provider.request_count) > 0 || Boolean(provider.gauge_status);
    return !hasWindows && !hasSpend && !hasReqs;
  }

  function allowanceDrawsToday(al) {
    if (!al || typeof al !== 'object') return 0;
    if (al.draws_today != null) return Number(al.draws_today) || 0;
    if (al.sessions_today != null) return Number(al.sessions_today) || 0;
    return 0;
  }

  function presetAllowanceStatus(presetName, allowanceByPreset, nowUnix) {
    const name = String(presetName || '').trim();
    const al = allowanceByPreset && typeof allowanceByPreset.get === 'function'
      ? allowanceByPreset.get(name)
      : (allowanceByPreset && allowanceByPreset[name]) || null;
    if (!al) {
      return { tier: 'missing', label: 'missing', detail: 'No standing allowance', allowance: null };
    }
    const now = Number(nowUnix) || Math.floor(Date.now() / 1000);
    if (al.expires_at > 0 && now >= al.expires_at) {
      return { tier: 'expired', label: 'expired', detail: 'Standing allowance expired', allowance: al };
    }
    if (al.stale) {
      return {
        tier: 'stale',
        label: 'stale',
        detail: al.stale_reason ? `Stale: ${al.stale_reason}` : 'Standing allowance stale',
        allowance: al,
      };
    }
    const used = allowanceDrawsToday(al);
    const max = Number(al.max_per_day) || 0;
    const qTier = quotaTier(used, max);
    if (qTier === 'capped') {
      return { tier: 'capped', label: 'capped', detail: `${used}/${max} sessions today`, allowance: al };
    }
    if (qTier === 'warn') {
      return { tier: 'warn', label: '≥75%', detail: `${used}/${max} sessions today`, allowance: al };
    }
    return {
      tier: 'ok',
      label: 'ok',
      detail: max > 0 ? `${used}/${max} sessions today` : 'active',
      allowance: al,
    };
  }

  function scheduleQuotaTiers(item) {
    const q = item?.spec?.quotas || {};
    const u = item?.usage || {};
    const daily = quotaTier(u.daily_runs || 0, q.daily?.max_runs || 0);
    const weekly = quotaTier(u.weekly_runs || 0, q.weekly?.max_runs || 0);
    const monthly = quotaTier(u.monthly_runs || 0, q.monthly?.max_runs || 0);
    return { daily, weekly, monthly };
  }

  function scheduleStatusInfo(item) {
    const paused = Boolean(item?.paused);
    const breakerPaused = Boolean(item?.breaker?.paused);
    const running = Boolean(item?.active_episode);
    const blockedKind = String(item?.blocked?.kind || '').trim();
    const blockedDetail = String(item?.blocked?.detail || '').trim();
    const awaitingEp = String(item?.awaiting_review_episode || '').trim();
    const deliveryStatus = String(item?.last_delivery_status || '').trim();
    const deliveryNeedsNotice = scheduleDeliveryNeedsNotice(deliveryStatus, Boolean(awaitingEp));
    const signalTag = String(item?.last_signal_tag || '').trim();
    const signalTier = String(item?.last_signal_tier || '').trim() || (signalTag ? reviewBriefSignalTier(signalTag) : '');
    const hasHighSignal = signalTier === 'high' || reviewBriefSignalTier(signalTag) === 'high';
    const tiers = scheduleQuotaTiers(item);
    const isCapped = tiers.daily === 'capped' || tiers.weekly === 'capped' || tiers.monthly === 'capped';
    const isHighOrCapped = isCapped || tiers.daily === 'warn' || tiers.weekly === 'warn' || tiers.monthly === 'warn';

    let status = 'active';
    let label = 'active';
    let tone = 'ok';
    if (running) {
      status = 'running';
      label = 'running';
      tone = 'live';
    } else if (breakerPaused) {
      status = 'breaker_paused';
      label = 'breaker paused';
      tone = 'err';
    } else if (paused) {
      status = 'paused';
      label = 'paused';
      tone = 'warn';
    } else if (blockedKind) {
      status = 'blocked';
      label = `blocked · ${blockedKind.replace(/_/g, ' ')}`;
      tone = 'err';
    } else if (awaitingEp) {
      status = 'awaiting_review';
      label = 'awaiting review';
      tone = 'warn';
    } else if (deliveryStatus === 'downgraded_to_draft') {
      status = 'downgraded';
      label = 'draft downgraded';
      tone = 'warn';
    } else if (deliveryStatus === 'delivery_failed') {
      status = 'delivery_failed';
      label = 'delivery failed';
      tone = 'err';
    }

    const needsAttention = paused || breakerPaused || isCapped || Boolean(blockedKind) || deliveryNeedsNotice || hasHighSignal;
    return {
      status,
      label,
      tone,
      running,
      paused: paused || breakerPaused,
      breakerPaused,
      blocked: Boolean(blockedKind),
      blockedKind,
      blockedDetail,
      awaitingEp,
      deliveryNeedsNotice,
      signalTag,
      signalTier,
      hasHighSignal,
      tiers,
      isCapped,
      isHighOrCapped,
      needsAttention,
    };
  }

  function computeFleetSummary(schedules, allowances, nowUnix) {
    const list = Array.isArray(schedules) ? schedules : [];
    const alList = Array.isArray(allowances) ? allowances : [];
    const now = Number(nowUnix) || Math.floor(Date.now() / 1000);

    let active = 0;
    let running = 0;
    let paused = 0;
    let blocked = 0;
    let attentionCount = 0;
    let highOrCappedCount = 0;

    let dailyUsed = 0;
    let dailyLimit = 0;
    let dailyUnlimited = 0;
    let weeklyUsed = 0;
    let weeklyLimit = 0;
    let weeklyUnlimited = 0;

    for (const item of list) {
      const info = scheduleStatusInfo(item);
      if (info.running) running++;
      if (info.paused) paused++;
      else active++;
      if (info.blocked && !info.paused) blocked++;
      if (info.needsAttention) attentionCount++;
      if (info.isHighOrCapped) highOrCappedCount++;

      const q = item?.spec?.quotas || {};
      const u = item?.usage || {};
      const dMax = Number(q.daily?.max_runs) || 0;
      const wMax = Number(q.weekly?.max_runs) || 0;
      const dRuns = Number(u.daily_runs) || 0;
      const wRuns = Number(u.weekly_runs) || 0;
      dailyUsed += dRuns;
      if (dMax > 0) dailyLimit += dMax;
      else dailyUnlimited++;
      weeklyUsed += wRuns;
      if (wMax > 0) weeklyLimit += wMax;
      else weeklyUnlimited++;
    }

    let alActive = 0;
    let alStale = 0;
    let alExpired = 0;
    let alCapped = 0;
    for (const al of alList) {
      if (!al) continue;
      if (al.expires_at > 0 && now >= al.expires_at) {
        alExpired++;
      } else if (al.stale) {
        alStale++;
      } else {
        alActive++;
        if (quotaTier(allowanceDrawsToday(al), al.max_per_day) === 'capped') alCapped++;
      }
    }

    return {
      schedules: {
        total: list.length,
        active,
        running,
        paused,
        blocked,
        attentionCount,
        highOrCappedCount,
      },
      daily: {
        used: dailyUsed,
        limit: dailyLimit,
        unlimitedCount: dailyUnlimited,
        tier: quotaTier(dailyUsed, dailyLimit),
      },
      weekly: {
        used: weeklyUsed,
        limit: weeklyLimit,
        unlimitedCount: weeklyUnlimited,
        tier: quotaTier(weeklyUsed, weeklyLimit),
      },
      allowances: {
        total: alList.length,
        active: alActive,
        stale: alStale,
        expired: alExpired,
        capped: alCapped,
      },
    };
  }

  function filterSchedules(schedules, { filter = 'all', query = '' } = {}) {
    const list = Array.isArray(schedules) ? schedules : [];
    const q = String(query || '').trim().toLowerCase();
    return list.filter(item => {
      const info = scheduleStatusInfo(item);
      if (filter === 'attention' && !info.needsAttention) return false;
      if (filter === 'active' && info.paused) return false;
      if (filter === 'running' && !info.running) return false;
      if (filter === 'paused' && !info.paused) return false;
      if (filter === 'capped' && !info.isHighOrCapped) return false;
      if (!q) return true;
      const spec = item?.spec || {};
      const haystack = [
        spec.id,
        spec.name,
        spec.preset,
        ...(Array.isArray(spec.fallback_presets) ? spec.fallback_presets : []),
        spec.task,
        spec.delivery_mode,
        spec.trigger_kind,
        spec.cron_expr,
        item?.last_delivery_status,
        item?.last_delivery_note,
        item?.last_signal_tag,
        item?.last_signal_summary,
        item?.blocked?.kind,
        item?.blocked?.detail,
        item?.pause_reason,
        item?.breaker?.pause_reason,
      ].filter(Boolean).join(' ').toLowerCase();
      return haystack.includes(q);
    });
  }

  function defaultScheduleSpec(presets) {
    const firstPreset = Array.isArray(presets) && presets[0] && presets[0].name ? presets[0].name : '';
    return {
      schema: SCHEDULE_SCHEMA,
      id: '',
      name: '',
      preset: firstPreset,
      fallback_presets: [],
      trigger_kind: 'interval',
      every_seconds: 10800,
      cron_expr: '',
      event_source: '',
      allow_autonomous: true,
      pause_until_finished: false,
      delivery_mode: 'auto_merge_on_green_ci',
      branch_mode: 'fresh',
      min_free_memory_mb: 0,
      quotas: {
        daily: { max_runs: 4 },
        weekly: { max_runs: 20 },
        monthly: { max_runs: 0 },
      },
      task: '',
    };
  }

  function parseFallbackPresets(raw, primaryPreset) {
    const parts = Array.isArray(raw)
      ? raw
      : String(raw || '').split(/[\s,]+/);
    const out = [];
    const seen = new Set();
    const primary = String(primaryPreset || '').trim();
    for (const part of parts) {
      const clean = String(part || '').trim();
      if (!clean || clean === primary || seen.has(clean)) continue;
      seen.add(clean);
      out.push(clean);
    }
    return out;
  }

  function deepClone(obj) {
    return obj && typeof obj === 'object' ? JSON.parse(JSON.stringify(obj)) : {};
  }

  // buildUpsertSpec constructs a ScheduleSpec payload for POST /surface/schedules action="upsert".
  // When existingSpec is provided (Edit mode), all advanced fields not shown in the basic form
  // (such as delivery_guardrails, circuit_breaker, skip_without_open_bad_ui_notes, mission_branch,
  // agent, model, overlap_policy, max_cost_usd, and preset_sha256 when preset is unchanged)
  // are preserved intact.
  function buildUpsertSpec(formValues, existingSpec = null) {
    const isEdit = Boolean(existingSpec && existingSpec.id);
    const base = isEdit ? deepClone(existingSpec) : {};
    const v = formValues || {};

    const id = isEdit ? String(existingSpec.id).trim() : String(v.id || '').trim();
    const name = String(v.name || '').trim();
    const preset = String(v.preset || '').trim();
    const task = String(v.task || '').trim();
    const triggerKind = String(v.trigger_kind || 'interval').trim();

    if (!id || !ID_RE.test(id)) {
      return { spec: null, error: 'Schedule ID is required (letters, numbers, ., _, -).' };
    }
    if (!name) {
      return { spec: null, error: 'Schedule name is required.' };
    }
    if (!preset || !ID_RE.test(preset)) {
      return { spec: null, error: 'Primary preset is required.' };
    }
    if (!task) {
      return { spec: null, error: 'Task prompt is required.' };
    }

    const fallbacks = parseFallbackPresets(v.fallback_presets, preset);
    if (fallbacks.length > 4) {
      return { spec: null, error: 'At most 4 fallback presets are allowed.' };
    }
    for (const fb of fallbacks) {
      if (!ID_RE.test(fb)) {
        return { spec: null, error: `Invalid fallback preset name: ${fb}` };
      }
    }

    const spec = {
      ...base,
      schema: SCHEDULE_SCHEMA,
      id,
      name,
      preset,
      task,
      trigger_kind: triggerKind,
      allow_autonomous: Boolean(v.allow_autonomous),
      pause_until_finished: Boolean(v.pause_until_finished),
      delivery_mode: String(v.delivery_mode || 'auto_merge_on_green_ci'),
      branch_mode: String(v.branch_mode || 'fresh'),
    };

    // Preserve preset_sha256 only when editing and the primary preset did not change.
    if (!isEdit || preset !== String(existingSpec.preset || '').trim()) {
      delete spec.preset_sha256;
    }

    if (fallbacks.length > 0) {
      spec.fallback_presets = fallbacks;
    } else {
      delete spec.fallback_presets;
    }

    const minMem = Math.trunc(Number(v.min_free_memory_mb) || 0);
    if (minMem < 0 || minMem > 65536) {
      return { spec: null, error: 'Min free memory MB must be between 0 and 65536.' };
    }
    if (minMem > 0) {
      spec.min_free_memory_mb = minMem;
    } else {
      delete spec.min_free_memory_mb;
    }

    if (triggerKind === 'interval') {
      const every = Math.trunc(Number(v.every_seconds) || 0);
      if (every <= 0) {
        return { spec: null, error: 'Interval seconds must be greater than 0.' };
      }
      spec.every_seconds = every;
      delete spec.cron_expr;
      delete spec.event_source;
    } else if (triggerKind === 'cron') {
      const expr = String(v.cron_expr || '').trim();
      if (!expr) {
        return { spec: null, error: 'Cron expression is required (5 fields, UTC).' };
      }
      spec.cron_expr = expr;
      delete spec.every_seconds;
      delete spec.event_source;
    } else if (triggerKind === 'event') {
      const src = String(v.event_source || base.event_source || '').trim();
      if (!src) {
        return { spec: null, error: 'Event source is required for event triggers.' };
      }
      spec.event_source = src;
      delete spec.every_seconds;
      delete spec.cron_expr;
    } else {
      return { spec: null, error: `Unsupported trigger kind: ${triggerKind}` };
    }

    const dailyMax = Math.trunc(Number(v.daily_max_runs) || 0);
    const weeklyMax = Math.trunc(Number(v.weekly_max_runs) || 0);
    const monthlyMax = Math.trunc(Number(v.monthly_max_runs) || 0);
    if (dailyMax < 0 || weeklyMax < 0 || monthlyMax < 0) {
      return { spec: null, error: 'Quota run limits cannot be negative (use 0 for unlimited).' };
    }

    const existingQuotas = base.quotas && typeof base.quotas === 'object' ? base.quotas : {};
    const buildWindow = (prev, maxRuns) => {
      const win = {};
      if (maxRuns > 0) win.max_runs = maxRuns;
      if (prev && Number(prev.max_cost_usd) > 0) win.max_cost_usd = Number(prev.max_cost_usd);
      return win;
    };
    const nextQuotas = {};
    const dWin = buildWindow(existingQuotas.daily, dailyMax);
    const wWin = buildWindow(existingQuotas.weekly, weeklyMax);
    const mWin = buildWindow(existingQuotas.monthly, monthlyMax);
    if (Object.keys(dWin).length) nextQuotas.daily = dWin;
    if (Object.keys(wWin).length) nextQuotas.weekly = wWin;
    if (Object.keys(mWin).length) nextQuotas.monthly = mWin;
    spec.quotas = nextQuotas;

    return { spec, error: '' };
  }

  function hasPreservedAdvancedFields(spec) {
    if (!spec || typeof spec !== 'object') return false;
    const g = spec.delivery_guardrails;
    const hasGuardrails = Boolean(
      g && (
        (Array.isArray(g.allowed_paths) && g.allowed_paths.length > 0) ||
        (Array.isArray(g.forbidden_paths) && g.forbidden_paths.length > 0) ||
        (g.max_changed_files || 0) > 0 ||
        (g.max_diff_lines || 0) > 0 ||
        (g.max_commits || 0) > 0 ||
        (g.max_cost_usd || 0) > 0 ||
        (g.max_duration_seconds || 0) > 0
      )
    );
    const b = spec.circuit_breaker;
    const hasBreaker = Boolean(
      b && ((b.max_consecutive_failures || 0) > 0 || (b.cooldown_seconds || 0) > 0 || b.pause_on_drift)
    );
    return hasGuardrails || hasBreaker || Boolean(spec.skip_without_open_bad_ui_notes) || Boolean(spec.mission_branch);
  }

  // ---------- Live View Controller ----------

  function createSchedulesView(doc, win) {
    const state = {
      container: null,
      schedules: [],
      allowances: [],
      presets: [],
      providerQuotas: null,
      providerRefreshing: false,
      nowUnix: 0,
      loading: false,
      error: '',
      statusMsg: '',
      statusTone: '',
      filter: 'all',
      query: '',
      showAllowances: false,
      showAllProviders: false,
      expandedIds: new Set(),
      confirmRemoveId: '',
      busyIds: new Set(),
      drawer: null, // { mode: 'new'|'edit', existingItem, values, error, submitting }
      onBadgeChange: null,
      onNavigateEpisode: null,
      tickTimer: null,
      seq: 0,
    };

    const el = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    function emitBadge() {
      const summary = computeFleetSummary(state.schedules, state.allowances, state.nowUnix || Math.floor(Date.now() / 1000));
      const count = summary.schedules.attentionCount;
      if (typeof state.onBadgeChange === 'function') {
        state.onBadgeChange(count, summary);
      } else {
        const badge = doc.getElementById ? doc.getElementById('schedules-angle-count') : null;
        if (badge) {
          badge.hidden = count === 0;
          badge.textContent = String(count);
          badge.classList.toggle('is-warn', count > 0);
        }
      }
    }

    async function fetchJSON(url) {
      const res = await win.fetch(url, { ...FETCH_OPTS });
      const raw = await res.text();
      let body = null;
      try { body = JSON.parse(raw); } catch (_) { /* handled below */ }
      if (!res.ok) {
        throw new Error((body && body.reason) || `HTTP ${res.status} from ${url}`);
      }
      return body || {};
    }

    async function postScheduleAction(payload) {
      const res = await win.fetch(SCHEDULES_POST_URL, {
        method: 'POST',
        credentials: 'omit',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      });
      const raw = await res.text();
      let body = null;
      try { body = JSON.parse(raw); } catch (_) { /* handled below */ }
      if (!res.ok) {
        throw new Error((body && body.reason) || `HTTP ${res.status}`);
      }
      return body || {};
    }

    async function refreshBadge() {
      try {
        const data = await fetchJSON(SCHEDULES_JSON_URL);
        state.schedules = Array.isArray(data.schedules) ? data.schedules : [];
        if (data.now) state.nowUnix = Number(data.now) || 0;
        emitBadge();
      } catch (_) {
        // Non-fatal on background boot badge check.
      }
    }

    async function load() {
      const seq = ++state.seq;
      state.loading = true;
      state.error = '';
      if (state.container && !state.schedules.length && !state.allowances.length) {
        render();
      }
      // Fire provider-quotas in parallel without blocking the fast schedule/allowance render.
      const provPromise = fetchJSON(PROVIDER_QUOTAS_JSON_URL).then(
        val => {
          if (seq !== state.seq) return;
          state.providerQuotas = val && typeof val === 'object'
            ? val
            : { available: false, reason: 'Provider quotas unavailable', providers: [] };
          render();
        },
        err => {
          if (seq !== state.seq) return;
          state.providerQuotas = {
            available: false,
            reason: err && err.message ? err.message : 'Provider quotas unavailable',
            providers: [],
          };
          render();
        }
      );
      try {
        const [schedRes, alRes, presRes] = await Promise.allSettled([
          fetchJSON(SCHEDULES_JSON_URL),
          fetchJSON(ALLOWANCES_JSON_URL),
          fetchJSON(PRESETS_JSON_URL),
        ]);
        if (seq !== state.seq) return;
        if (schedRes.status === 'rejected') {
          throw schedRes.reason;
        }
        const schedData = schedRes.value || {};
        state.schedules = Array.isArray(schedData.schedules) ? schedData.schedules : [];
        state.nowUnix = Number(schedData.now) || Math.floor(Date.now() / 1000);
        state.allowances = alRes.status === 'fulfilled' && Array.isArray(alRes.value?.allowances)
          ? alRes.value.allowances
          : [];
        state.presets = presRes.status === 'fulfilled' && Array.isArray(presRes.value?.presets)
          ? presRes.value.presets
          : [];
        state.loading = false;
        emitBadge();
        render();
        await provPromise;
      } catch (err) {
        if (seq !== state.seq) return;
        state.loading = false;
        state.error = err && err.message ? err.message : String(err);
        render();
      }
    }

    function startCountdownTimer() {
      stopCountdownTimer();
      if (typeof win.setInterval !== 'function') return;
      state.tickTimer = win.setInterval(() => {
        if (!state.container || state.container.hidden) {
          stopCountdownTimer();
          return;
        }
        const dailyEl = state.container.querySelector('[data-sched-daily-reset]');
        const weeklyEl = state.container.querySelector('[data-sched-weekly-reset]');
        const nowMs = Date.now();
        if (dailyEl) dailyEl.textContent = dailyResetCountdown(nowMs).text;
        if (weeklyEl) {
          const wk = weeklyResetCountdown(nowMs);
          weeklyEl.textContent = `${wk.text} · ${wk.detail}`;
        }
      }, 30000);
    }

    function stopCountdownTimer() {
      if (state.tickTimer != null && typeof win.clearInterval === 'function') {
        win.clearInterval(state.tickTimer);
      }
      state.tickTimer = null;
    }

    function setStatus(msg, tone = '') {
      state.statusMsg = msg;
      state.statusTone = tone;
    }

    async function runCardAction(id, payload, verbLabel) {
      state.busyIds.add(id);
      state.confirmRemoveId = '';
      setStatus(`${verbLabel} ${id}…`, '');
      render();
      try {
        const res = await postScheduleAction(payload);
        state.busyIds.delete(id);
        if (payload.action === 'run-now' && res.episode_id) {
          setStatus(`Launched ${id} as ${res.episode_id}`, 'ok');
        } else if (payload.action === 'clear-orphan' && res.cleared_episode) {
          setStatus(`Cleared orphaned session ${res.cleared_episode} on ${id}`, 'ok');
        } else {
          setStatus(`${verbLabel} ${id} succeeded`, 'ok');
        }
        await load();
      } catch (err) {
        state.busyIds.delete(id);
        setStatus(`${verbLabel} ${id} failed: ${err && err.message ? err.message : String(err)}`, 'err');
        render();
      }
    }

    function openDrawer(existingItem = null) {
      const isEdit = Boolean(existingItem && existingItem.spec);
      const spec = isEdit ? existingItem.spec : defaultScheduleSpec(state.presets);
      const q = spec.quotas || {};
      state.drawer = {
        mode: isEdit ? 'edit' : 'new',
        existingSpec: isEdit ? deepClone(spec) : null,
        error: '',
        submitting: false,
        values: {
          id: spec.id || '',
          name: spec.name || '',
          preset: spec.preset || '',
          fallback_presets: Array.isArray(spec.fallback_presets) ? spec.fallback_presets.join(', ') : '',
          trigger_kind: spec.trigger_kind || 'interval',
          every_seconds: spec.every_seconds || 10800,
          cron_expr: spec.cron_expr || '',
          event_source: spec.event_source || '',
          daily_max_runs: Number(q.daily?.max_runs) || 0,
          weekly_max_runs: Number(q.weekly?.max_runs) || 0,
          monthly_max_runs: Number(q.monthly?.max_runs) || 0,
          delivery_mode: spec.delivery_mode || 'auto_merge_on_green_ci',
          branch_mode: spec.branch_mode || 'fresh',
          allow_autonomous: Boolean(spec.allow_autonomous),
          pause_until_finished: Boolean(spec.pause_until_finished),
          min_free_memory_mb: Number(spec.min_free_memory_mb) || 0,
          task: spec.task || '',
        },
      };
      render();
      const firstInput = state.container?.querySelector(isEdit ? '#sched-form-name' : '#sched-form-id');
      if (firstInput && typeof firstInput.focus === 'function') {
        firstInput.focus({ preventScroll: true });
      }
    }

    function closeDrawer() {
      if (!state.drawer) return;
      state.drawer = null;
      render();
    }

    function handleEscape() {
      if (state.drawer) {
        closeDrawer();
        return true;
      }
      if (state.confirmRemoveId) {
        state.confirmRemoveId = '';
        render();
        return true;
      }
      return false;
    }

    function buildQuotaBar(label, used, limit, costUsd, maxCostUsd, opts = {}) {
      const compact = Boolean(opts && opts.compact);
      const tier = quotaTier(used, limit);
      const pct = quotaPercent(used, limit);
      const row = el('div', 'sched-qbar-row');

      const meta = el('div', 'sched-qbar-meta');
      meta.append(el('span', 'sched-qbar-label', label));

      const countStr = limit > 0 ? `${used} / ${limit}` : `${used} / ∞`;
      let costStr = '';
      const c = Number(costUsd) || 0;
      const mc = Number(maxCostUsd) || 0;
      if (mc > 0) costStr = `$${c.toFixed(2)}/$${mc.toFixed(2)}`;
      else if (c > 0) costStr = `$${c.toFixed(2)}`;

      const valText = !compact && costStr ? `${countStr} · ${costStr}` : countStr;
      const val = el('span', `sched-qbar-val is-${tier}`, valText);
      if (compact && costStr) {
        row.title = `${label}: ${countStr} (${costStr})`;
      }
      meta.append(val);
      row.append(meta);

      const track = el('div', `sched-qbar-track is-${tier}`);
      track.setAttribute('role', 'progressbar');
      track.setAttribute('aria-label', `${label} quota: ${countStr}`);
      track.setAttribute('aria-valuemin', '0');
      track.setAttribute('aria-valuemax', String(limit > 0 ? limit : 100));
      track.setAttribute('aria-valuenow', String(limit > 0 ? used : 0));

      const fill = el('div', `sched-qbar-fill is-${tier}`);
      fill.style.width = tier === 'unlimited' ? '0%' : `${pct}%`;
      track.append(fill);
      row.append(track);
      return row;
    }

    function buildKPISection(summary, nowMs) {
      const strip = el('section', 'sched-summary-strip');
      strip.setAttribute('aria-label', 'Fleet quota summary');

      // 1. Schedules cell
      const schedCell = el('div', 'sched-summary-cell');
      const schedHead = el('div', 'sched-summary-head');
      schedHead.append(el('span', 'sched-kpi-label', 'Schedules'));
      schedHead.append(el('strong', 'sched-summary-num', String(summary.schedules.total)));
      schedCell.append(schedHead);
      const statusParts = [`${summary.schedules.active} active`];
      if (summary.schedules.running > 0) statusParts.push(`${summary.schedules.running} running`);
      if (summary.schedules.paused > 0) statusParts.push(`${summary.schedules.paused} paused`);
      if (summary.schedules.blocked > 0) statusParts.push(`${summary.schedules.blocked} blocked`);
      schedCell.append(el('div', 'sched-summary-sub', statusParts.join(' · ')));
      strip.append(schedCell);

      // 2. Daily Schedule Quota cell
      const dailyCell = el('div', 'sched-summary-cell');
      const dText = summary.daily.limit > 0
        ? `${summary.daily.used} / ${summary.daily.limit}`
        : `${summary.daily.used} / ∞`;
      const dailyHead = el('div', 'sched-summary-head');
      dailyHead.append(el('span', 'sched-kpi-label', 'Today'));
      dailyHead.append(el('strong', `sched-summary-num is-${summary.daily.tier}`, dText));
      dailyCell.append(dailyHead);
      const dTrack = el('div', `sched-qbar-track is-${summary.daily.tier}`);
      const dFill = el('div', `sched-qbar-fill is-${summary.daily.tier}`);
      dFill.style.width = summary.daily.tier === 'unlimited' ? '0%' : `${quotaPercent(summary.daily.used, summary.daily.limit)}%`;
      dTrack.append(dFill);
      dailyCell.append(dTrack);
      const dReset = dailyResetCountdown(nowMs);
      const dNote = el('div', 'sched-summary-sub mono');
      dNote.setAttribute('data-sched-daily-reset', '1');
      dNote.textContent = dReset.text;
      dailyCell.append(dNote);
      strip.append(dailyCell);

      // 3. Weekly Schedule Quota cell
      const weeklyCell = el('div', 'sched-summary-cell');
      const wText = summary.weekly.limit > 0
        ? `${summary.weekly.used} / ${summary.weekly.limit}`
        : `${summary.weekly.used} / ∞`;
      const weeklyHead = el('div', 'sched-summary-head');
      weeklyHead.append(el('span', 'sched-kpi-label', 'Week'));
      weeklyHead.append(el('strong', `sched-summary-num is-${summary.weekly.tier}`, wText));
      weeklyCell.append(weeklyHead);
      const wTrack = el('div', `sched-qbar-track is-${summary.weekly.tier}`);
      const wFill = el('div', `sched-qbar-fill is-${summary.weekly.tier}`);
      wFill.style.width = summary.weekly.tier === 'unlimited' ? '0%' : `${quotaPercent(summary.weekly.used, summary.weekly.limit)}%`;
      wTrack.append(wFill);
      weeklyCell.append(wTrack);
      const wReset = weeklyResetCountdown(nowMs);
      const wNote = el('div', 'sched-summary-sub mono');
      wNote.setAttribute('data-sched-weekly-reset', '1');
      wNote.textContent = `${wReset.text} · ${wReset.detail}`;
      weeklyCell.append(wNote);
      strip.append(weeklyCell);

      // 4. Standing Allowances cell + on-demand toggle
      const alCell = el('div', 'sched-summary-cell');
      const alHead = el('div', 'sched-summary-head');
      alHead.append(el('span', 'sched-kpi-label', 'Allowances'));
      const issueCount = summary.allowances.stale + summary.allowances.expired + summary.allowances.capped;
      const toggleLabel = state.showAllowances
        ? 'Hide ▴'
        : issueCount > 0
          ? `${issueCount} need attention ▾`
          : 'View ▾';
      const toggleBtn = el('button', issueCount > 0 && !state.showAllowances ? 'sched-link-btn is-attn' : 'sched-link-btn', toggleLabel);
      toggleBtn.type = 'button';
      toggleBtn.setAttribute('data-toggle-allowances', '1');
      toggleBtn.setAttribute('aria-expanded', String(state.showAllowances));
      toggleBtn.setAttribute('aria-controls', 'sched-allowances-panel');
      toggleBtn.addEventListener('click', () => {
        state.showAllowances = !state.showAllowances;
        render();
      });
      alHead.append(toggleBtn);
      alCell.append(alHead);
      const alParts = [`${summary.allowances.active} active`];
      if (summary.allowances.stale > 0) alParts.push(`${summary.allowances.stale} stale`);
      if (summary.allowances.expired > 0) alParts.push(`${summary.allowances.expired} expired`);
      if (summary.allowances.capped > 0) alParts.push(`${summary.allowances.capped} capped`);
      alCell.append(el('div', 'sched-summary-sub', alParts.join(' · ')));
      strip.append(alCell);

      return strip;
    }

    async function refreshProviderQuotas() {
      if (state.providerRefreshing) return;
      state.providerRefreshing = true;
      render();
      try {
        const data = await fetchJSON(`${PROVIDER_QUOTAS_JSON_URL}?refresh=1`);
        state.providerQuotas = data;
        if (data && data.now) state.nowUnix = Number(data.now) || state.nowUnix;
      } catch (err) {
        state.providerQuotas = {
          available: false,
          reason: err && err.message ? err.message : 'Failed to refresh provider quotas',
          providers: [],
        };
      } finally {
        state.providerRefreshing = false;
        render();
      }
    }

    function buildProviderBar(label, valueText, pct, tier, pacePct, resetText) {
      const clampedPct = Math.max(0, Math.min(100, Math.round(Number(pct) || 0)));
      const row = el('div', 'sched-qbar-row');

      const meta = el('div', 'sched-qbar-meta');
      meta.append(el('span', 'sched-qbar-label', label));
      meta.append(el('span', `sched-qbar-val is-${tier}`, valueText));
      row.append(meta);

      const track = el('div', 'sched-qbar-track sched-provider-track');
      track.setAttribute('role', 'progressbar');
      track.setAttribute('aria-label', `${label}: ${valueText}`);
      track.setAttribute('aria-valuemin', '0');
      track.setAttribute('aria-valuemax', '100');
      track.setAttribute('aria-valuenow', String(clampedPct));

      const fill = el('div', `sched-qbar-fill is-${tier}`);
      fill.style.width = `${clampedPct}%`;
      track.append(fill);

      const pace = Number(pacePct) || 0;
      if (pace > 0 && pace < 100) {
        const marker = el('span', 'sched-pace-marker');
        marker.style.left = `${Math.max(0, Math.min(100, pace))}%`;
        marker.title = `Pace line: ${formatPct(pace)}`;
        track.append(marker);
      }
      row.append(track);

      if (resetText) {
        row.append(el('div', 'sched-provider-reset mono', resetText));
      }
      return row;
    }

    function buildProviderQuotasPanel(nowUnix) {
      const data = state.providerQuotas;
      if (!data) return null;

      const available = Boolean(data.available);
      const panel = el('section', available ? 'sched-providers-panel' : 'sched-providers-panel is-unavailable');
      panel.id = 'sched-providers-panel';
      panel.setAttribute('aria-label', 'AI provider quotas');
      if (!available) panel.setAttribute('data-provider-quotas-unavailable', '1');

      const allProviders = Array.isArray(data.providers) ? data.providers : [];
      const optionalProviders = allProviders.filter(isOptionalUnconfiguredProvider);
      const visibleProviders = state.showAllProviders
        ? allProviders
        : allProviders.filter(p => !isOptionalUnconfiguredProvider(p));

      const head = el('div', 'sched-panel-head');
      const titleGroup = el('div', 'sched-provider-head-left');
      titleGroup.append(el('h2', '', 'AI Providers'));
      if (available) {
        const fetchedLabel = data.fetched_at ? formatUTCShort(data.fetched_at).slice(11) : (data.at ? String(data.at).slice(11, 16) + 'Z' : '');
        const cacheTag = data.cached ? 'cached' : 'live';
        const metaText = fetchedLabel ? `${cacheTag} · ${fetchedLabel}` : cacheTag;
        titleGroup.append(el('span', 'sched-muted mono sched-provider-meta', metaText));
      } else {
        titleGroup.append(el('span', 'sched-muted sched-provider-meta', 'Unavailable'));
      }
      head.append(titleGroup);

      const headRight = el('div', 'sched-btn-group');
      if (available && optionalProviders.length > 0) {
        const optBtn = el(
          'button',
          'sched-link-btn',
          state.showAllProviders ? 'Hide unconfigured' : `+${optionalProviders.length} unconfigured`
        );
        optBtn.type = 'button';
        optBtn.setAttribute('data-toggle-optional-providers', '1');
        optBtn.setAttribute('aria-expanded', String(state.showAllProviders));
        optBtn.addEventListener('click', () => {
          state.showAllProviders = !state.showAllProviders;
          render();
        });
        headRight.append(optBtn);
      }

      const refreshBtn = el('button', 'sched-btn sched-btn-sm', state.providerRefreshing ? 'Refreshing…' : 'Refresh');
      refreshBtn.type = 'button';
      refreshBtn.disabled = state.providerRefreshing;
      refreshBtn.setAttribute('data-provider-refresh', '1');
      refreshBtn.addEventListener('click', () => { void refreshProviderQuotas(); });
      headRight.append(refreshBtn);
      head.append(headRight);
      panel.append(head);

      if (!available) {
        panel.append(el('p', 'sched-muted sched-provider-unavail-note', data.reason || 'Provider quotas unavailable (ailang-ops not installed).'));
        return panel;
      }

      if (!visibleProviders.length) {
        panel.append(el('p', 'sched-muted sched-provider-unavail-note', 'No provider quota records reported.'));
        return panel;
      }

      const grid = el('div', 'sched-provider-grid');
      for (const p of visibleProviders) {
        const status = providerQuotaStatusMeta(p);
        const card = el('article', `sched-provider-card is-state-${p.state || 'unknown'}`);
        card.setAttribute('data-provider-id', p.id || '');

        const top = el('div', 'sched-provider-top');
        const nameWrap = el('div', 'sched-provider-name');
        nameWrap.append(el('strong', '', p.label || p.id || 'Provider'));
        top.append(nameWrap);

        const pillLabel = p.state === 'unknown' && p.enforced ? 'AUTH' : status.label;
        top.append(el('span', `sched-pill is-${status.tone}`, pillLabel));
        card.append(top);

        const body = el('div', 'sched-provider-body');
        const windows = Array.isArray(p.windows) ? p.windows : [];
        if (windows.length > 0) {
          const primaryWin = windows[0];
          const wLabel = formatProviderWindowLabel(primaryWin);
          const used = Number(primaryWin.used_percent) || 0;
          const pace = Number(primaryWin.allowance_percent) || 0;
          const valText = pace > 0
            ? `${formatPct(used)} / ${formatPct(pace)} pace`
            : `${formatPct(used)} used`;
          let tier = 'ok';
          if (p.state === 'over' || (pace > 0 && used >= pace) || used >= 95) tier = 'capped';
          else if ((pace > 0 && used >= pace * 0.75) || used >= 75) tier = 'warn';
          const resetText = formatProviderResetCountdown(primaryWin.resets_at, nowUnix);
          body.append(buildProviderBar(wLabel, valText, used, tier, pace, resetText));

          if (windows.length > 1) {
            const extras = windows.slice(1).map(w => `${formatProviderWindowLabel(w)}: ${formatPct(w.used_percent)}`);
            body.append(el('div', 'sched-provider-other mono sched-muted', extras.join(' · ')));
          }
        } else if (Number(p.limit_usd) > 0 || Number(p.allowance_usd) > 0) {
          const usedDay = Number(p.used_day_usd) || 0;
          const allowDay = Number(p.allowance_usd) || 0;
          const usedMonth = Number(p.used_month_usd) || 0;
          const limitMonth = Number(p.limit_usd) || 0;
          const remMonth = Number(p.remaining_usd) || 0;
          if (limitMonth > 0) {
            const mPct = (usedMonth / limitMonth) * 100;
            const mTier = usedMonth >= limitMonth ? 'capped' : mPct >= 75 ? 'warn' : 'ok';
            const dayNote = allowDay > 0 ? `Today $${usedDay.toFixed(2)}/$${allowDay.toFixed(2)} · ` : '';
            const resetNote = `${dayNote}$${remMonth.toFixed(2)} left`;
            body.append(buildProviderBar('Month', `$${usedMonth.toFixed(2)} / $${limitMonth.toFixed(2)}`, mPct, mTier, 0, resetNote));
          } else if (allowDay > 0) {
            const dayPct = (usedDay / allowDay) * 100;
            const dayTier = p.state === 'over' || usedDay >= allowDay ? 'capped' : dayPct >= 75 ? 'warn' : 'ok';
            body.append(buildProviderBar('Today', `$${usedDay.toFixed(2)} / $${allowDay.toFixed(2)}`, dayPct, dayTier, 0, ''));
          }
        } else if (Number(p.request_count) > 0 || p.gauge_status) {
          const statRow = el('div', 'sched-provider-stat-row');
          statRow.append(el('span', 'mono sched-provider-count', `${Number(p.request_count || 0).toLocaleString('en-US')} requests (7d)`));
          if (p.gauge_status) {
            statRow.append(el('span', 'sched-pill', p.gauge_status));
          }
          body.append(statRow);
        }

        if (Array.isArray(p.other) && p.other.length > 0) {
          const tooltip = p.other.filter(o => o && o.family).map(o => `${o.family}: ${formatPct(o.remaining_percent)} left`).join(' · ');
          if (tooltip) card.title = tooltip;
        }

        if (p.state !== 'ok' && p.reason) {
          if (p.state === 'over' && windows.length > 0) {
            card.title = card.title ? `${p.reason}\n${card.title}` : p.reason;
          } else {
            const reasonTone = p.state === 'over' ? 'is-err' : 'is-warn';
            const reasonEl = el('div', `sched-provider-reason ${reasonTone}`, summarizeProviderReason(p));
            reasonEl.title = p.reason;
            body.append(reasonEl);
          }
        }
        card.append(body);
        grid.append(card);
      }

      panel.append(grid);
      return panel;
    }

    function buildAllowancesPanel(nowUnix) {
      const panel = el('section', 'sched-allowances-panel');
      panel.id = 'sched-allowances-panel';
      panel.setAttribute('aria-label', 'Standing allowance quotas');
      panel.hidden = !state.showAllowances;

      const head = el('div', 'sched-panel-head');
      head.append(el('h2', '', 'Standing Allowance Quotas'));
      const reposLink = el('a', 'sched-inline-link', 'Manage in Repos →');
      reposLink.href = '/surface/repos';
      head.append(reposLink);
      panel.append(head);

      if (!state.allowances.length) {
        panel.append(el('p', 'sched-muted', 'No active standing allowances. Grant one on the Repos page to allow autonomous scheduled runs.'));
        return panel;
      }

      const list = el('div', 'sched-allowance-grid');
      const sorted = state.allowances.slice().sort((a, b) => {
        const rank = x => (x.expires_at > 0 && nowUnix >= x.expires_at ? 0 : x.stale ? 1 : quotaTier(allowanceDrawsToday(x), x.max_per_day) === 'capped' ? 2 : 3);
        return rank(a) - rank(b) || String(a.preset_name || '').localeCompare(String(b.preset_name || ''));
      });

      for (const al of sorted) {
        const card = el('div', 'sched-allowance-item');
        const expired = al.expires_at > 0 && nowUnix >= al.expires_at;
        const used = allowanceDrawsToday(al);
        const max = Number(al.max_per_day) || 0;
        const tier = quotaTier(used, max);

        const top = el('div', 'sched-allowance-top');
        const nameWrap = el('div', 'sched-allowance-name');
        nameWrap.append(el('strong', 'mono', al.preset_name || 'preset'));
        if (al.repo) nameWrap.append(el('span', 'sched-muted', al.repo));
        top.append(nameWrap);

        const badges = el('div', 'sched-pills');
        if (expired) badges.append(el('span', 'sched-pill is-err', 'EXPIRED'));
        else if (al.stale) badges.append(el('span', 'sched-pill is-err', 'STALE'));
        else if (tier === 'capped') badges.append(el('span', 'sched-pill is-err', 'CAPPED'));
        else if (tier === 'warn') badges.append(el('span', 'sched-pill is-warn', 'HIGH'));
        else badges.append(el('span', 'sched-pill is-ok', 'ACTIVE'));
        top.append(badges);
        card.append(top);

        card.append(buildQuotaBar('Sessions today', used, max, 0, 0));

        const foot = el('div', 'sched-allowance-foot');
        const expText = al.expires_at > 0 ? `exp ${formatUTCDate(al.expires_at)}` : 'no expiry';
        const reason = al.stale && al.stale_reason ? ` · ${al.stale_reason}` : '';
        foot.append(el('span', 'sched-muted mono', expText + reason));
        const renew = el('a', 'sched-renew-link', 'Renew →');
        renew.href = `/surface/repos?preset=${encodeURIComponent(al.preset_name || '')}`;
        foot.append(renew);
        card.append(foot);

        list.append(card);
      }
      panel.append(list);
      return panel;
    }

    function buildScheduleCard(item, allowanceByPreset, nowUnix) {
      const spec = item.spec || {};
      const usage = item.usage || {};
      const quotas = spec.quotas || {};
      const autonomy = item.autonomy || {};
      const info = scheduleStatusInfo(item);
      const delivery = formatDelivery(spec);
      const isBusy = state.busyIds.has(spec.id);
      const isExpanded = state.expandedIds.has(spec.id);

      const card = el('article', `sched-card is-status-${info.status}${isExpanded ? ' is-expanded' : ''}`);
      card.setAttribute('data-schedule-id', spec.id || '');

      const mainRow = el('div', 'sched-row-main');

      // 1. Identity column: Name + status pill, quiet single meta line
      const identCol = el('div', 'sched-row-ident');
      const titleLine = el('div', 'sched-row-title-line');
      titleLine.append(el('h3', 'sched-card-title', spec.name || spec.id || 'Schedule'));

      if (info.running && item.active_episode) {
        const runLink = el('a', 'sched-pill is-live sched-ep-link', '● running');
        runLink.href = `/surface#review/${encodeURIComponent(item.active_episode)}`;
        runLink.title = item.active_episode;
        runLink.setAttribute('data-review-episode', item.active_episode);
        if (typeof state.onNavigateEpisode === 'function') {
          runLink.addEventListener('click', ev => {
            ev.preventDefault();
            state.onNavigateEpisode(item.active_episode);
          });
        }
        titleLine.append(runLink);
      } else {
        titleLine.append(el('span', `sched-pill is-${info.tone}`, info.label));
      }
      if (item.runner_kind === 'cloud_run') {
        const cloudPill = el('span', 'sched-pill is-cloud', 'cloud');
        cloudPill.setAttribute('data-runner-kind', 'cloud_run');
        if (item.cloud_job) cloudPill.title = item.cloud_job;
        titleLine.append(cloudPill);
      }
      identCol.append(titleLine);

      const metaLine = el('div', 'sched-row-meta');
      const trig = formatTrigger(spec);
      const fbCount = Array.isArray(spec.fallback_presets) ? spec.fallback_presets.length : 0;
      const metaParts = [trig, delivery.modeLabel].filter(Boolean);
      if (spec.preset) {
        metaParts.push(fbCount > 0 ? `${spec.preset} +${fbCount}` : spec.preset);
      }
      metaLine.append(el('span', 'mono', metaParts.join(' · ')));

      const primaryAl = spec.preset ? presetAllowanceStatus(spec.preset, allowanceByPreset, nowUnix) : null;
      if (primaryAl && primaryAl.tier !== 'ok' && info.blockedKind !== 'allowance') {
        const alTag = el('a', `sched-preset-tag is-al-${primaryAl.tier}`, primaryAl.label);
        alTag.href = `/surface/repos?preset=${encodeURIComponent(spec.preset)}`;
        alTag.title = `${spec.preset} — ${primaryAl.detail}`;
        metaLine.append(alTag);
      }
      identCol.append(metaLine);
      mainRow.append(identCol);

      // 2. Quotas & Timing column (configured windows only, compact counts without cost overflow)
      const metricsCol = el('div', 'sched-row-metrics');
      const qBars = el('div', 'sched-row-quotas');
      const dailyLimit = Number(quotas.daily?.max_runs) || 0;
      const weeklyLimit = Number(quotas.weekly?.max_runs) || 0;
      const monthlyLimit = Number(quotas.monthly?.max_runs) || 0;

      if (dailyLimit > 0) {
        qBars.append(buildQuotaBar('Today', usage.daily_runs || 0, dailyLimit, usage.daily_cost_usd, quotas.daily?.max_cost_usd, { compact: true }));
      }
      if (weeklyLimit > 0) {
        qBars.append(buildQuotaBar('Week', usage.weekly_runs || 0, weeklyLimit, usage.weekly_cost_usd, quotas.weekly?.max_cost_usd, { compact: true }));
      }
      if (dailyLimit <= 0 && weeklyLimit <= 0) {
        if (monthlyLimit > 0) {
          qBars.append(buildQuotaBar('Month', usage.monthly_runs || 0, monthlyLimit, usage.monthly_cost_usd, quotas.monthly?.max_cost_usd, { compact: true }));
        } else {
          qBars.append(el('span', 'sched-muted mono sched-uncapped-note', `${usage.daily_runs || 0} today · uncapped`));
        }
      }
      metricsCol.append(qBars);

      const timingLine = el('div', 'sched-row-timing');
      const nextRel = formatNextRunCompact(item.next_run_at_unix, nowUnix);
      const nextCompact = info.paused
        ? 'Paused'
        : spec.trigger_kind === 'event'
          ? `Event (${spec.event_source || 'trigger'})`
          : (nextRel === 'Due now' || nextRel === 'Not scheduled')
            ? nextRel
            : `Next ${nextRel}`;
      const nextSpan = el('span', 'mono sched-muted', nextCompact);
      if (!info.paused && item.next_run_at_unix) {
        nextSpan.title = formatNextRun(item.next_run_at_unix, nowUnix);
      }
      timingLine.append(nextSpan);

      if (isSafeGitHubPRURL(item.last_pr_url)) {
        const prLabel = item.last_pr_number ? `PR #${item.last_pr_number} ↗` : 'PR ↗';
        const prLink = el('a', 'sched-pr-link mono', prLabel);
        prLink.href = item.last_pr_url.trim();
        prLink.target = '_blank';
        prLink.rel = 'noopener noreferrer';
        timingLine.append(prLink);
      }
      metricsCol.append(timingLine);
      mainRow.append(metricsCol);

      // 3. Compact inline actions
      const actionsCol = el('div', 'sched-row-actions');
      const toggleBtn = el('button', 'sched-btn sched-btn-sm', info.paused ? 'Resume' : 'Pause');
      toggleBtn.type = 'button';
      toggleBtn.disabled = isBusy;
      toggleBtn.addEventListener('click', () => {
        const act = info.paused ? 'resume' : 'pause';
        void runCardAction(spec.id, { v: 1, action: act, id: spec.id }, info.paused ? 'Resuming' : 'Pausing');
      });
      actionsCol.append(toggleBtn);

      const runBtn = el('button', 'sched-btn sched-btn-sm', 'Run');
      runBtn.type = 'button';
      runBtn.disabled = isBusy;
      runBtn.addEventListener('click', () => {
        void runCardAction(spec.id, { v: 1, action: 'run-now', id: spec.id }, 'Launching');
      });
      actionsCol.append(runBtn);

      const editBtn = el('button', 'sched-btn sched-btn-sm', 'Edit');
      editBtn.type = 'button';
      editBtn.disabled = isBusy;
      editBtn.addEventListener('click', () => openDrawer(item));
      actionsCol.append(editBtn);

      const detBtn = el('button', 'sched-btn sched-btn-sm sched-btn-ghost', isExpanded ? 'Less ▴' : 'Details ▾');
      detBtn.type = 'button';
      detBtn.setAttribute('data-toggle-details', spec.id || '');
      detBtn.setAttribute('aria-expanded', String(isExpanded));
      detBtn.addEventListener('click', () => {
        if (state.expandedIds.has(spec.id)) {
          state.expandedIds.delete(spec.id);
          if (state.confirmRemoveId === spec.id) state.confirmRemoveId = '';
        } else {
          state.expandedIds.add(spec.id);
        }
        render();
      });
      actionsCol.append(detBtn);
      mainRow.append(actionsCol);
      card.append(mainRow);

      // 4. Concise inline alert strip with direct 1-click unblock actions
      const notices = buildScheduleNotices(item, info, primaryAl);
      for (const n of notices) {
        const noteEl = el('div', `sched-notice is-${n.tone}`);
        noteEl.append(el('span', 'sched-notice-text', n.text));
        if (Array.isArray(n.actions) && n.actions.length > 0) {
          const actWrap = el('div', 'sched-notice-actions');
          for (const act of n.actions) {
            if (act.kind === 'allowance' && act.preset) {
              const link = el('a', 'sched-notice-link', act.label);
              link.href = `/surface/repos?preset=${encodeURIComponent(act.preset)}`;
              link.setAttribute('data-unblock-allowance', act.preset);
              actWrap.append(link);
            } else if (act.kind === 'pr_link' && isSafeGitHubPRURL(act.url)) {
              const link = el('a', 'sched-notice-link', act.label);
              link.href = act.url;
              link.target = '_blank';
              link.rel = 'noopener noreferrer';
              actWrap.append(link);
            } else if (act.kind === 'episode' && act.episode) {
              const link = el('a', 'sched-notice-link', act.label);
              link.href = `/surface#review/${encodeURIComponent(act.episode)}`;
              link.setAttribute('data-review-episode', act.episode);
              if (typeof state.onNavigateEpisode === 'function') {
                link.addEventListener('click', ev => {
                  ev.preventDefault();
                  state.onNavigateEpisode(act.episode);
                });
              }
              actWrap.append(link);
            } else if (act.kind === 'resume') {
              const btn = el('button', 'sched-notice-btn', act.label);
              btn.type = 'button';
              btn.disabled = isBusy;
              btn.setAttribute('data-unblock-resume', spec.id || '');
              btn.addEventListener('click', () => {
                void runCardAction(spec.id, { v: 1, action: 'resume', id: spec.id }, 'Resuming');
              });
              actWrap.append(btn);
            } else if (act.kind === 'refresh_providers') {
              const btn = el('button', 'sched-notice-btn', state.providerRefreshing ? 'Refreshing…' : act.label);
              btn.type = 'button';
              btn.disabled = state.providerRefreshing;
              btn.addEventListener('click', () => { void refreshProviderQuotas(); });
              actWrap.append(btn);
            } else if (act.kind === 'clear_orphan') {
              const btn = el('button', 'sched-notice-btn', act.label);
              btn.type = 'button';
              btn.disabled = isBusy;
              btn.setAttribute('data-clear-orphan', spec.id || '');
              btn.addEventListener('click', () => {
                void runCardAction(spec.id, { v: 1, action: 'clear-orphan', id: spec.id }, 'Clearing orphaned session for');
              });
              actWrap.append(btn);
            } else if (act.kind === 'edit') {
              const btn = el('button', 'sched-notice-btn', act.label);
              btn.type = 'button';
              btn.disabled = isBusy;
              btn.addEventListener('click', () => openDrawer(item));
              actWrap.append(btn);
            }
          }
          noteEl.append(actWrap);
        }
        card.append(noteEl);
      }

      // 5. Progressive-disclosure Details panel (presets chain, 30d harm, delivery, Remove)
      if (isExpanded) {
        const details = el('div', 'sched-card-details');
        details.setAttribute('data-schedule-details', spec.id || '');

        // Preset fallback chain with live allowance status
        const chainRow = el('div', 'sched-chain-row');
        chainRow.append(el('span', 'sched-chain-label', 'Presets'));
        const chain = [spec.preset, ...(Array.isArray(spec.fallback_presets) ? spec.fallback_presets : [])].filter(Boolean);
        const chainChips = el('div', 'sched-chain-chips');
        chain.forEach((pName, idx) => {
          if (idx > 0) {
            const arrow = el('span', 'sched-chain-arrow', '→');
            arrow.setAttribute('aria-hidden', 'true');
            chainChips.append(arrow);
          }
          const alStatus = presetAllowanceStatus(pName, allowanceByPreset, nowUnix);
          const chip = el('a', `sched-preset-chip is-al-${alStatus.tier}`);
          chip.href = `/surface/repos?preset=${encodeURIComponent(pName)}`;
          chip.title = `${pName} — ${alStatus.detail}`;
          chip.append(el('span', 'mono', pName));
          chip.append(el('span', `sched-preset-tag is-al-${alStatus.tier}`, alStatus.label));
          chainChips.append(chip);
        });
        chainRow.append(chainChips);
        details.append(chainRow);

        // Secondary telemetry + Remove
        const detFoot = el('div', 'sched-details-foot');
        const detMeta = el('div', 'sched-details-meta');

        const h0 = Number(autonomy.h0) || 0;
        const h1 = Number(autonomy.h1) || 0;
        const h2 = Number(autonomy.h2) || 0;
        const h3 = Number(autonomy.h3) || 0;
        const streak = Number(autonomy.clean_streak_h0) || 0;
        const winDays = Number(autonomy.window_days) || 30;
        const extraBits = [`id: ${spec.id || ''}`, delivery.autonomyLabel];
        if (spec.branch_mode === 'continue') extraBits.push(delivery.branchLabel);
        if (spec.min_free_memory_mb > 0) extraBits.push(`≥${spec.min_free_memory_mb}MB free`);
        if (monthlyLimit > 0) extraBits.push(`month ${usage.monthly_runs || 0}/${monthlyLimit}`);
        if (item.last_delivery_status) extraBits.push(`last: ${item.last_delivery_status.replace(/_/g, ' ')}`);
        detMeta.append(el('span', 'mono sched-harm-counts', extraBits.join(' · ')));

        if (item.runner_kind === 'cloud_run' || item.cloud_job || item.cloud_execution) {
          const cloudBits = ['runner: cloud_run'];
          if (item.cloud_job) cloudBits.push(`job: ${item.cloud_job}`);
          if (item.cloud_execution) cloudBits.push(`execution: ${item.cloud_execution}`);
          const cloudLine = el('span', 'mono sched-harm-counts sched-cloud-meta', cloudBits.join(' · '));
          cloudLine.setAttribute('data-cloud-details', spec.id || '');
          detMeta.append(cloudLine);
        }

        const harmLine = el('div', 'sched-details-harm');
        harmLine.append(el('span', 'mono sched-harm-counts', `${winDays}d Harm: H0:${h0} H1:${h1} H2:${h2} H3:${h3} · streak ${streak}`));
        if (autonomy.hint === 'promote_ready') {
          harmLine.append(el('span', 'sched-pill is-ok', 'promote_ready'));
        } else if (autonomy.hint === 'demote_watch') {
          harmLine.append(el('span', 'sched-pill is-err', 'demote_watch'));
        } else if (autonomy.hint) {
          harmLine.append(el('span', 'sched-pill', autonomy.hint));
        }
        detMeta.append(harmLine);
        detFoot.append(detMeta);

        // Two-step inline Remove confirm
        const rightBtns = el('div', 'sched-btn-group');
        if (state.confirmRemoveId === spec.id) {
          const confirmBtn = el('button', 'sched-btn sched-btn-sm is-danger', 'Confirm remove');
          confirmBtn.type = 'button';
          confirmBtn.disabled = isBusy;
          confirmBtn.addEventListener('click', () => {
            void runCardAction(spec.id, { v: 1, action: 'remove', id: spec.id }, 'Removing');
          });
          const cancelBtn = el('button', 'sched-btn sched-btn-sm', 'Cancel');
          cancelBtn.type = 'button';
          cancelBtn.disabled = isBusy;
          cancelBtn.addEventListener('click', () => {
            state.confirmRemoveId = '';
            render();
          });
          rightBtns.append(confirmBtn, cancelBtn);
        } else {
          const rmBtn = el('button', 'sched-btn sched-btn-sm is-subtle-danger', 'Remove');
          rmBtn.type = 'button';
          rmBtn.disabled = isBusy;
          rmBtn.addEventListener('click', () => {
            state.confirmRemoveId = spec.id;
            render();
          });
          rightBtns.append(rmBtn);
        }
        detFoot.append(rightBtns);
        details.append(detFoot);
        card.append(details);
      }

      return card;
    }

    function buildDrawer(allowanceByPreset, nowUnix) {
      const d = state.drawer;
      if (!d) return null;
      const isEdit = d.mode === 'edit';
      const vals = d.values;

      const backdrop = el('div', 'sched-drawer-backdrop');
      backdrop.addEventListener('click', ev => {
        if (ev.target === backdrop) closeDrawer();
      });

      const dialog = el('div', 'sched-drawer');
      dialog.setAttribute('role', 'dialog');
      dialog.setAttribute('aria-modal', 'true');
      dialog.setAttribute('aria-labelledby', 'sched-drawer-title');
      dialog.addEventListener('keydown', ev => {
        if (ev.key === 'Escape') {
          ev.preventDefault();
          ev.stopPropagation();
          closeDrawer();
        }
      });

      const header = el('header', 'sched-drawer-head');
      const h2 = el('h2', '', isEdit ? `Edit schedule · ${vals.id}` : 'New schedule');
      h2.id = 'sched-drawer-title';
      const closeBtn = el('button', 'sched-btn', 'Close');
      closeBtn.type = 'button';
      closeBtn.addEventListener('click', closeDrawer);
      header.append(h2, closeBtn);
      dialog.append(header);

      const form = el('form', 'sched-drawer-form');
      form.addEventListener('submit', async ev => {
        ev.preventDefault();
        if (d.submitting) return;
        const { spec, error } = buildUpsertSpec(d.values, d.existingSpec);
        if (error) {
          d.error = error;
          render();
          return;
        }
        d.submitting = true;
        d.error = '';
        render();
        try {
          await postScheduleAction({ v: 1, action: 'upsert', spec });
          state.drawer = null;
          setStatus(isEdit ? `Updated schedule ${spec.id}` : `Created schedule ${spec.id}`, 'ok');
          await load();
        } catch (err) {
          d.submitting = false;
          d.error = err && err.message ? err.message : String(err);
          render();
        }
      });

      if (d.error) {
        const errBox = el('div', 'sched-form-error', d.error);
        errBox.setAttribute('role', 'alert');
        form.append(errBox);
      }

      const field = (labelText, inputEl, hintText, forId) => {
        const wrap = el('div', 'sched-field');
        const lab = el('label', 'sched-field-label', labelText);
        if (forId) lab.setAttribute('for', forId);
        wrap.append(lab, inputEl);
        if (hintText) wrap.append(el('div', 'sched-field-hint', hintText));
        return wrap;
      };

      // Row 1: ID + Name
      const idRow = el('div', 'sched-form-row');
      const idInput = el('input', 'sched-input mono');
      idInput.id = 'sched-form-id';
      idInput.type = 'text';
      idInput.required = true;
      idInput.value = vals.id;
      idInput.placeholder = 'e.g. world-ui-polish';
      idInput.disabled = isEdit;
      idInput.addEventListener('input', () => { vals.id = idInput.value; });
      idRow.append(field('Schedule ID', idInput, isEdit ? 'ID is locked when editing.' : 'Letters, numbers, hyphens, underscores.', 'sched-form-id'));

      const nameInput = el('input', 'sched-input');
      nameInput.id = 'sched-form-name';
      nameInput.type = 'text';
      nameInput.required = true;
      nameInput.value = vals.name;
      nameInput.placeholder = 'e.g. World UI Polish';
      nameInput.addEventListener('input', () => { vals.name = nameInput.value; });
      idRow.append(field('Display Name', nameInput, '', 'sched-form-name'));
      form.append(idRow);

      // Row 2: Primary Preset dropdown
      const presetSelect = el('select', 'sched-select');
      presetSelect.id = 'sched-form-preset';
      presetSelect.required = true;
      const presetNames = new Set();
      if (!vals.preset) {
        const ph = el('option', '', 'Select a preset…');
        ph.value = '';
        presetSelect.append(ph);
      }
      for (const p of state.presets) {
        if (!p || !p.name) continue;
        presetNames.add(p.name);
        const st = presetAllowanceStatus(p.name, allowanceByPreset, nowUnix);
        const opt = el('option', '', `${p.name} (${st.label}${st.allowance ? ' · ' + st.detail : ''})`);
        opt.value = p.name;
        if (p.name === vals.preset) opt.selected = true;
        presetSelect.append(opt);
      }
      if (vals.preset && !presetNames.has(vals.preset)) {
        const opt = el('option', '', `${vals.preset} (current)`);
        opt.value = vals.preset;
        opt.selected = true;
        presetSelect.append(opt);
      }
      presetSelect.addEventListener('change', () => {
        vals.preset = presetSelect.value;
        // Remove primary from fallbacks if it was selected there
        vals.fallback_presets = parseFallbackPresets(vals.fallback_presets, vals.preset).join(', ');
        render();
      });
      form.append(field('Primary Preset', presetSelect, 'Used first when standing allowance is available.', 'sched-form-preset'));

      // Row 3: Trigger kind + interval / cron
      const trigWrap = el('div', 'sched-field');
      trigWrap.append(el('span', 'sched-field-label', 'Trigger'));
      const trigTabs = el('div', 'sched-seg-group');
      trigTabs.setAttribute('role', 'group');
      trigTabs.setAttribute('aria-label', 'Trigger type');
      const trigOptions = [
        { id: 'interval', label: 'Interval' },
        { id: 'cron', label: 'Cron (UTC)' },
      ];
      if (vals.trigger_kind === 'event' || d.existingSpec?.trigger_kind === 'event') {
        trigOptions.push({ id: 'event', label: 'Event' });
      }
      for (const opt of trigOptions) {
        const btn = el('button', 'sched-seg-btn', opt.label);
        btn.type = 'button';
        btn.setAttribute('aria-pressed', String(vals.trigger_kind === opt.id));
        btn.addEventListener('click', () => {
          vals.trigger_kind = opt.id;
          render();
        });
        trigTabs.append(btn);
      }
      trigWrap.append(trigTabs);

      if (vals.trigger_kind === 'interval') {
        const quickRow = el('div', 'sched-quick-row');
        for (const preset of INTERVAL_PRESETS) {
          const qBtn = el('button', 'sched-quick-btn mono', preset.label);
          qBtn.type = 'button';
          qBtn.setAttribute('aria-pressed', String(Number(vals.every_seconds) === preset.seconds));
          qBtn.addEventListener('click', () => {
            vals.every_seconds = preset.seconds;
            render();
          });
          quickRow.append(qBtn);
        }
        trigWrap.append(quickRow);

        const secInput = el('input', 'sched-input mono');
        secInput.id = 'sched-form-every';
        secInput.type = 'number';
        secInput.min = '60';
        secInput.step = '60';
        secInput.value = String(vals.every_seconds || 10800);
        secInput.addEventListener('input', () => {
          vals.every_seconds = Number(secInput.value) || 0;
        });
        trigWrap.append(secInput);
        trigWrap.append(el('div', 'sched-field-hint', `Seconds between runs (${formatInterval(vals.every_seconds)}).`));
      } else if (vals.trigger_kind === 'cron') {
        const cronInput = el('input', 'sched-input mono');
        cronInput.id = 'sched-form-cron';
        cronInput.type = 'text';
        cronInput.value = vals.cron_expr || '';
        cronInput.placeholder = '23 1,13 * * *';
        cronInput.addEventListener('input', () => { vals.cron_expr = cronInput.value; });
        trigWrap.append(cronInput);
        trigWrap.append(el('div', 'sched-field-hint', 'Standard 5-field UTC cron expression (min hour dom mon dow).'));
      } else {
        const evInput = el('input', 'sched-input mono');
        evInput.id = 'sched-form-event';
        evInput.type = 'text';
        evInput.value = vals.event_source || '';
        evInput.placeholder = 'github:issues';
        evInput.addEventListener('input', () => { vals.event_source = evInput.value; });
        trigWrap.append(evInput);
      }
      form.append(trigWrap);

      // Row 4: Primary Quotas (Daily / Weekly) + Delivery Mode
      const qRow = el('div', 'sched-form-row is-3col');
      const numField = (id, labelText, key) => {
        const inp = el('input', 'sched-input mono');
        inp.id = id;
        inp.type = 'number';
        inp.min = '0';
        inp.step = '1';
        inp.value = String(vals[key] ?? 0);
        inp.addEventListener('input', () => { vals[key] = Number(inp.value) || 0; });
        return field(labelText, inp, '0 = unlimited', id);
      };
      const delSel = el('select', 'sched-select');
      delSel.id = 'sched-form-delivery';
      for (const m of DELIVERY_MODES) {
        const opt = el('option', '', m.label);
        opt.value = m.value;
        if (m.value === vals.delivery_mode) opt.selected = true;
        delSel.append(opt);
      }
      delSel.addEventListener('change', () => { vals.delivery_mode = delSel.value; });
      qRow.append(
        numField('sched-form-q-daily', 'Daily Max Runs', 'daily_max_runs'),
        numField('sched-form-q-weekly', 'Weekly Max Runs', 'weekly_max_runs'),
        field('Delivery Mode', delSel, '', 'sched-form-delivery')
      );
      form.append(qRow);

      // Row 5: Task prompt
      const taskArea = el('textarea', 'sched-textarea');
      taskArea.id = 'sched-form-task';
      taskArea.rows = 6;
      taskArea.required = true;
      taskArea.value = vals.task;
      taskArea.placeholder = 'Describe the recurring task and acceptance checks…';
      taskArea.addEventListener('input', () => { vals.task = taskArea.value; });
      form.append(field('Task Prompt', taskArea, '', 'sched-form-task'));

      // Advanced options disclosure (Fallback presets, Monthly cap, Branch mode, Memory gate, Toggles)
      const adv = el('details', 'sched-advanced');
      const hasAdvValues = Boolean(
        vals.fallback_presets ||
        Number(vals.monthly_max_runs) > 0 ||
        vals.branch_mode === 'continue' ||
        Number(vals.min_free_memory_mb) > 0 ||
        vals.pause_until_finished ||
        !vals.allow_autonomous
      );
      if (hasAdvValues) adv.open = true;
      adv.append(el('summary', 'sched-advanced-summary', 'Advanced options'));
      const advBody = el('div', 'sched-advanced-body');

      // Fallback presets + clickable chips
      const fbInput = el('input', 'sched-input mono');
      fbInput.id = 'sched-form-fallbacks';
      fbInput.type = 'text';
      fbInput.value = vals.fallback_presets;
      fbInput.placeholder = 'fallback-1, fallback-2 (optional, max 4)';
      fbInput.addEventListener('input', () => { vals.fallback_presets = fbInput.value; });
      const fbField = field('Fallback Presets', fbInput, 'Backup presets tried in order if primary allowance or provider quota is unavailable.', 'sched-form-fallbacks');
      const availFallbacks = state.presets.filter(p => p && p.name && p.name !== vals.preset);
      if (availFallbacks.length > 0) {
        const selectedFbs = new Set(parseFallbackPresets(vals.fallback_presets, vals.preset));
        const chipBar = el('div', 'sched-fb-chips');
        for (const p of availFallbacks) {
          const active = selectedFbs.has(p.name);
          const chip = el('button', active ? 'sched-fb-chip is-selected mono' : 'sched-fb-chip mono', (active ? '✓ ' : '+ ') + p.name);
          chip.type = 'button';
          chip.setAttribute('aria-pressed', String(active));
          chip.addEventListener('click', () => {
            const cur = parseFallbackPresets(vals.fallback_presets, vals.preset);
            const next = active ? cur.filter(x => x !== p.name) : [...cur, p.name].slice(0, 4);
            vals.fallback_presets = next.join(', ');
            render();
          });
          chipBar.append(chip);
        }
        fbField.append(chipBar);
      }
      advBody.append(fbField);

      const advRow1 = el('div', 'sched-form-row');
      advRow1.append(numField('sched-form-q-monthly', 'Monthly Max Runs', 'monthly_max_runs'));

      const brSel = el('select', 'sched-select');
      brSel.id = 'sched-form-branch';
      for (const m of BRANCH_MODES) {
        const opt = el('option', '', m.label);
        opt.value = m.value;
        if (m.value === vals.branch_mode) opt.selected = true;
        brSel.append(opt);
      }
      brSel.addEventListener('change', () => { vals.branch_mode = brSel.value; });
      advRow1.append(field('Branch Mode', brSel, '', 'sched-form-branch'));
      advBody.append(advRow1);

      const optRow = el('div', 'sched-form-row');
      const toggles = el('div', 'sched-toggles');
      const mkCheck = (id, labelText, key) => {
        const lab = el('label', 'sched-check-label');
        const cb = el('input');
        cb.id = id;
        cb.type = 'checkbox';
        cb.checked = Boolean(vals[key]);
        cb.addEventListener('change', () => { vals[key] = cb.checked; });
        lab.append(cb, el('span', '', labelText));
        return lab;
      };
      toggles.append(
        mkCheck('sched-form-auto', 'Hands-free autonomous execution', 'allow_autonomous'),
        mkCheck('sched-form-pause-fin', 'Pause until previous run is finished', 'pause_until_finished')
      );
      optRow.append(toggles);

      const memInput = el('input', 'sched-input mono');
      memInput.id = 'sched-form-mem';
      memInput.type = 'number';
      memInput.min = '0';
      memInput.max = '65536';
      memInput.step = '256';
      memInput.value = String(vals.min_free_memory_mb || 0);
      memInput.addEventListener('input', () => { vals.min_free_memory_mb = Number(memInput.value) || 0; });
      optRow.append(field('Min Free Memory (MB)', memInput, '0 = no memory gate', 'sched-form-mem'));
      advBody.append(optRow);

      adv.append(advBody);
      form.append(adv);

      if (isEdit && hasPreservedAdvancedFields(d.existingSpec)) {
        form.append(el('div', 'sched-preserve-note', 'Existing delivery guardrails, circuit breaker, and advanced schedule settings will be preserved.'));
      }

      const foot = el('div', 'sched-drawer-foot');
      const cancelBtn = el('button', 'sched-btn', 'Cancel');
      cancelBtn.type = 'button';
      cancelBtn.disabled = d.submitting;
      cancelBtn.addEventListener('click', closeDrawer);
      const saveBtn = el('button', 'sched-btn is-primary', d.submitting ? 'Saving…' : (isEdit ? 'Save changes' : 'Create schedule'));
      saveBtn.type = 'submit';
      saveBtn.disabled = d.submitting;
      foot.append(cancelBtn, saveBtn);
      form.append(foot);

      dialog.append(form);
      backdrop.append(dialog);
      return backdrop;
    }

    function render() {
      const container = state.container;
      if (!container) return;

      const nowMs = Date.now();
      const nowUnix = state.nowUnix || Math.floor(nowMs / 1000);
      const summary = computeFleetSummary(state.schedules, state.allowances, nowUnix);
      const allowanceByPreset = new Map();
      for (const al of state.allowances) {
        if (al && al.preset_name) allowanceByPreset.set(al.preset_name, al);
      }

      const wrap = el('div', 'sched-wrap');

      // Top Header
      const header = el('header', 'sched-header');
      const heading = el('div', 'sched-heading');
      const h1 = el('h1', '', 'Schedules');
      h1.tabIndex = -1;
      heading.append(h1);
      header.append(heading);

      const headerActions = el('div', 'sched-header-actions');
      const refreshBtn = el('button', 'sched-btn', state.loading ? 'Refreshing…' : 'Refresh');
      refreshBtn.type = 'button';
      refreshBtn.disabled = state.loading;
      refreshBtn.addEventListener('click', () => { void load(); });

      const newBtn = el('button', 'sched-btn is-primary', '+ New Schedule');
      newBtn.type = 'button';
      newBtn.addEventListener('click', () => openDrawer(null));

      headerActions.append(refreshBtn, newBtn);
      header.append(headerActions);
      wrap.append(header);

      if (state.error) {
        const errBanner = el('div', 'sched-banner is-err', `Could not load schedules: ${state.error}`);
        errBanner.setAttribute('role', 'alert');
        wrap.append(errBanner);
      } else if (state.statusMsg) {
        const stBanner = el('div', `sched-banner${state.statusTone ? ' is-' + state.statusTone : ''}`, state.statusMsg);
        stBanner.setAttribute('role', 'status');
        wrap.append(stBanner);
      }

      // Fleet Quotas & Allowances Overview
      wrap.append(buildKPISection(summary, nowMs));
      const provPanel = buildProviderQuotasPanel(nowUnix);
      if (provPanel) wrap.append(provPanel);
      wrap.append(buildAllowancesPanel(nowUnix));

      // Filter & Search Toolbar
      const toolbar = el('div', 'sched-toolbar');
      const filterGroup = el('div', 'sched-filter-group');
      filterGroup.setAttribute('role', 'group');
      filterGroup.setAttribute('aria-label', 'Filter schedules');
      const filterCounts = {
        all: summary.schedules.total,
        active: summary.schedules.active,
        running: summary.schedules.running,
        paused: summary.schedules.paused,
        capped: summary.schedules.highOrCappedCount,
      };
      for (const fm of FILTER_MODES) {
        const btn = el('button', 'sched-filter-btn', `${fm.label} (${filterCounts[fm.id] || 0})`);
        btn.type = 'button';
        btn.setAttribute('data-sched-filter', fm.id);
        btn.setAttribute('aria-pressed', String(state.filter === fm.id));
        btn.addEventListener('click', () => {
          state.filter = fm.id;
          render();
        });
        filterGroup.append(btn);
      }
      toolbar.append(filterGroup);

      const searchInput = el('input', 'sched-search');
      searchInput.id = 'sched-search-input';
      searchInput.type = 'search';
      searchInput.placeholder = 'Search schedules, presets, tasks…';
      searchInput.setAttribute('aria-label', 'Search schedules');
      searchInput.value = state.query;
      searchInput.addEventListener('input', () => {
        const pos = searchInput.selectionStart;
        state.query = searchInput.value;
        render();
        const nextInp = container.querySelector('#sched-search-input');
        if (nextInp && typeof nextInp.focus === 'function') {
          nextInp.focus({ preventScroll: true });
          if (pos != null && typeof nextInp.setSelectionRange === 'function') {
            nextInp.setSelectionRange(pos, pos);
          }
        }
      });
      toolbar.append(searchInput);
      wrap.append(toolbar);

      // Schedules Monitor Grid
      const visible = filterSchedules(state.schedules, { filter: state.filter, query: state.query });
      if (state.loading && state.schedules.length === 0) {
        wrap.append(el('div', 'sched-empty', 'Loading schedules and standing allowances…'));
      } else if (visible.length === 0) {
        const empty = el('div', 'sched-empty');
        empty.append(el('p', '', state.schedules.length === 0
          ? 'No standing schedules configured yet.'
          : 'No schedules match the current filter.'));
        const emptyBtns = el('div', 'sched-btn-group');
        if (state.schedules.length > 0 && (state.filter !== 'all' || state.query)) {
          const resetBtn = el('button', 'sched-btn', 'Show all schedules');
          resetBtn.type = 'button';
          resetBtn.addEventListener('click', () => {
            state.filter = 'all';
            state.query = '';
            render();
          });
          emptyBtns.append(resetBtn);
        }
        const addBtn = el('button', 'sched-btn is-primary', '+ New Schedule');
        addBtn.type = 'button';
        addBtn.addEventListener('click', () => openDrawer(null));
        emptyBtns.append(addBtn);
        empty.append(emptyBtns);
        wrap.append(empty);
      } else {
        const list = el('div', 'sched-list');
        for (const item of visible) {
          list.append(buildScheduleCard(item, allowanceByPreset, nowUnix));
        }
        wrap.append(list);
      }

      const nodes = [wrap];
      const drawerEl = buildDrawer(allowanceByPreset, nowUnix);
      if (drawerEl) nodes.push(drawerEl);
      container.replaceChildren(...nodes);
    }

    function open(container, opts = {}) {
      state.container = container;
      if (typeof opts.onBadgeChange === 'function') state.onBadgeChange = opts.onBadgeChange;
      if (typeof opts.onNavigateEpisode === 'function') state.onNavigateEpisode = opts.onNavigateEpisode;
      render();
      startCountdownTimer();
      void load();
    }

    return {
      open,
      load,
      refresh: load,
      refreshProviderQuotas,
      refreshBadge,
      openDrawer,
      closeDrawer,
      handleEscape,
      render,
      state,
    };
  }

  globalThis.WorldSchedulesView = {
    INTERVAL_PRESETS,
    DELIVERY_MODES,
    BRANCH_MODES,
    FILTER_MODES,
    quotaTier,
    quotaPercent,
    reviewBriefSignalTier,
    scheduleDeliveryNeedsNotice,
    providerQuotaStatusMeta,
    summarizeProviderReason,
    buildScheduleNotices,
    isOptionalUnconfiguredProvider,
    formatProviderResetCountdown,
    formatProviderWindowLabel,
    formatInterval,
    formatTrigger,
    formatDelivery,
    dailyResetCountdown,
    weeklyResetCountdown,
    formatUTCShort,
    formatUTCDate,
    formatNextRun,
    formatNextRunCompact,
    isSafeGitHubPRURL,
    allowanceDrawsToday,
    presetAllowanceStatus,
    scheduleQuotaTiers,
    scheduleStatusInfo,
    computeFleetSummary,
    filterSchedules,
    defaultScheduleSpec,
    parseFallbackPresets,
    buildUpsertSpec,
    hasPreservedAdvancedFields,
    createSchedulesView,
  };
})();
