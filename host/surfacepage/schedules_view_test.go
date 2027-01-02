package surfacepage

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

func TestSchedulesViewMarkupAndCSP(t *testing.T) {
	for _, want := range []string{
		`<a href="/surface#schedules" id="schedules-angle">Schedules<span class="angle-count" id="schedules-angle-count" hidden></span></a>`,
		`<section id="schedules-stage" aria-label="Schedules and quotas" hidden inert></section>`,
	} {
		if !bytes.Contains(AppShell, []byte(want)) {
			t.Errorf("AppShell missing %s", want)
		}
	}
	if !bytes.Contains(ReposPage, []byte(`<a href="/surface#schedules" id="schedules-angle">Schedules</a>`)) {
		t.Error("ReposPage missing top-nav Schedules link")
	}
	schedIdx, appIdx := bytes.Index(AppScript, schedulesViewScript), bytes.Index(AppScript, timelineScript)
	if schedIdx < 0 || schedIdx > appIdx {
		t.Error("schedules-view.js must be embedded in AppScript before app.js")
	}
	for _, want := range []string{
		`#schedules-stage[hidden]`,
		`#stage[data-view="schedules"] #L0`,
		`.sched-qbar-fill`,
		`.sched-drawer`,
		`.sched-providers-panel`,
		`.sched-pace-marker`,
		`.sched-pill.is-cloud`,
		`prefers-reduced-motion: reduce`,
	} {
		if !bytes.Contains(AppStyle, []byte(want)) {
			t.Errorf("AppStyle missing %s", want)
		}
	}

	src := string(schedulesViewScript)
	if m := regexp.MustCompile(`\b(innerHTML|outerHTML|insertAdjacentHTML|eval)\b`).FindString(src); m != "" {
		t.Errorf("schedules-view.js violates strict CSP by using %q", m)
	}
	if !strings.Contains(src, "credentials: 'omit'") || !strings.Contains(src, "cache: 'no-store'") {
		t.Error("schedules-view.js must pass credentials: 'omit' and cache: 'no-store' on fetches")
	}
}

func TestSchedulesViewNode(t *testing.T) {
	runNodeHarness(t, schedulesViewHarness, map[string][]byte{
		"schedules-view.js": schedulesViewScript,
	})
}

const schedulesViewHarness = `
'use strict';
const assert = require('node:assert/strict');
require('./schedules-view.js');
const sv = globalThis.WorldSchedulesView;
assert.ok(sv, 'WorldSchedulesView must be exported');

// 1. quotaTier matches Z3-verified assistantail/policy.quotaTier inline rows
const tierRows = [
  [0, 0, 'unlimited'],
  [5, 0, 'unlimited'],
  [0, -1, 'unlimited'],
  [0, 4, 'ok'],
  [2, 4, 'ok'],
  [3, 4, 'warn'],
  [4, 4, 'capped'],
  [6, 4, 'capped'],
  [14, 20, 'ok'],
  [15, 20, 'warn'],
  [20, 20, 'capped'],
];
for (const [used, limit, want] of tierRows) {
  assert.equal(sv.quotaTier(used, limit), want, 'quotaTier(' + used + ',' + limit + ')');
}

// 2. Formatting helpers
assert.equal(sv.formatInterval(3600), 'every 1h');
assert.equal(sv.formatInterval(5400), 'every 90m');
assert.equal(sv.formatInterval(10800), 'every 3h');
assert.equal(sv.formatInterval(86400), 'every 24h');
assert.equal(sv.formatInterval(90), 'every 90s');
assert.equal(sv.formatTrigger({ trigger_kind: 'interval', every_seconds: 10800 }), 'every 3h');
assert.equal(sv.formatTrigger({ trigger_kind: 'cron', cron_expr: '23 1,13 * * *' }), 'cron: 23 1,13 * * *');
assert.equal(sv.formatTrigger({ trigger_kind: 'event', event_source: 'github:pr' }), 'event: github:pr');

assert.deepEqual(sv.formatDelivery({ delivery_mode: 'auto_merge_on_green_ci', allow_autonomous: true, pause_until_finished: false, branch_mode: 'fresh' }), {
  mode: 'auto_merge_on_green_ci',
  modeLabel: 'auto-merge',
  autonomyLabel: 'hands-free',
  branchLabel: 'fresh branch',
});
assert.equal(sv.formatDelivery({ delivery_mode: 'auto_draft_pr', pause_until_finished: true }).modeLabel, 'draft PR');
assert.equal(sv.formatDelivery({ delivery_mode: 'auto_draft_pr', pause_until_finished: true }).autonomyLabel, 'pause until finished');

// 3. UTC reset countdowns (2026-12-28T20:15:00Z is a Monday)
const monEvening = Date.UTC(2026, 11, 28, 20, 15, 0);
const dailyReset = sv.dailyResetCountdown(monEvening);
assert.equal(dailyReset.text, 'Resets in 3h 45m');
assert.equal(dailyReset.nextUTCISO, '2026-12-29T00:00:00.000Z');
const weeklyReset = sv.weeklyResetCountdown(monEvening);
assert.equal(weeklyReset.text, 'Resets Mon 00:00Z');
assert.equal(weeklyReset.nextUTCISO, '2027-01-04T00:00:00.000Z');

// 4. Safe GitHub PR URL validation
assert.equal(sv.isSafeGitHubPRURL('https://github.com/sunholo-data/ailang-world/pull/1234'), true);
assert.equal(sv.isSafeGitHubPRURL('javascript:alert(1)'), false);
assert.equal(sv.isSafeGitHubPRURL('http://github.com/sunholo-data/ailang-world/pull/1234'), false);
assert.equal(sv.isSafeGitHubPRURL('https://evil.example/sunholo-data/ailang-world/pull/1234'), false);

// 4b. Provider quota status & reset helpers
assert.deepEqual(sv.providerQuotaStatusMeta({ state: 'ok', enforced: false }), { label: 'OK', tone: 'ok', blocking: false });
assert.deepEqual(sv.providerQuotaStatusMeta({ state: 'over', enforced: false }), { label: 'OVER PACE', tone: 'err', blocking: true });
assert.deepEqual(sv.providerQuotaStatusMeta({ state: 'unknown', enforced: true }), { label: 'UNKNOWN / AUTH', tone: 'warn', blocking: true });
assert.deepEqual(sv.providerQuotaStatusMeta({ state: 'unknown', enforced: false }), { label: 'UNKNOWN / AUTH', tone: 'warn', blocking: false });
assert.equal(sv.formatProviderResetCountdown('1970-01-01T00:00:00Z', Math.floor(monEvening / 1000)), '');
assert.equal(sv.formatProviderResetCountdown('2026-12-28T21:15:00Z', Math.floor(monEvening / 1000)), 'resets in 1h');
assert.equal(
  sv.summarizeProviderReason({ reason: 'Anthropic usage endpoint returned HTTP 401 — the keychain access token EXPIRED 2026-12-23' }),
  'OAuth token expired — run "claude" to re-auth'
);
assert.equal(
  sv.summarizeProviderReason({ reason: 'OPENROUTER_API_KEY missing; cannot read OpenRouter quota' }),
  'API key not configured'
);
assert.equal(sv.isOptionalUnconfiguredProvider({ state: 'unknown', enforced: false }), true);
assert.equal(sv.isOptionalUnconfiguredProvider({ state: 'unknown', enforced: true }), false);
assert.equal(sv.isOptionalUnconfiguredProvider({ state: 'ok', enforced: false }), false);

// 4c. Inline unblock notice actions
{
  const alItem = {
    spec: { id: 'daneel-roadmap', preset: 'daneel-roadmap-codex' },
    blocked: { kind: 'allowance', detail: 'AllowanceRequired' },
  };
  const alNotices = sv.buildScheduleNotices(alItem, sv.scheduleStatusInfo(alItem), { tier: 'missing', label: 'missing' });
  assert.equal(alNotices.length, 1);
  assert.equal(alNotices[0].actions[0].kind, 'allowance');
  assert.equal(alNotices[0].actions[0].label, 'Grant allowance →');
  assert.equal(alNotices[0].actions[0].preset, 'daneel-roadmap-codex');

  const ovItem = {
    spec: { id: 'aipla-ux', preset: 'cphu-aipla-app-codex' },
    active_episode: 'sched-ep-99',
    blocked: { kind: 'overlap', detail: 'sched-ep-99' },
    early_end_wait: { reason: 'count_absent' },
  };
  const ovNotices = sv.buildScheduleNotices(ovItem, sv.scheduleStatusInfo(ovItem), { tier: 'ok', label: 'ok' });
  assert.equal(ovNotices.length, 2);
  assert.equal(ovNotices[0].actions[0].kind, 'episode');
  assert.equal(ovNotices[0].actions[0].episode, 'sched-ep-99');
  assert.equal(ovNotices[0].actions[1].kind, 'clear_orphan');
  assert.equal(ovNotices[0].actions[1].label, 'Clear orphaned session');
  assert.ok(ovNotices[1].text.includes('no live agent process tracked'));
  assert.equal(ovNotices[1].actions[0].label, 'Inspect episode →');
  assert.equal(ovNotices[1].actions[1].kind, 'clear_orphan');
  assert.equal(ovNotices[1].actions[1].label, 'Clear orphaned session');

  // Cloud Run overlap must NOT show Clear orphaned session (reconciles via Cloud Run API)
  const cloudOvItem = {
    spec: { id: 'cloud-ov', preset: 'ailang-cloud' },
    runner_kind: 'cloud_run',
    active_episode: 'sched-cloud-99',
    blocked: { kind: 'overlap', detail: 'sched-cloud-99' },
  };
  const cloudOvNotices = sv.buildScheduleNotices(cloudOvItem, sv.scheduleStatusInfo(cloudOvItem), { tier: 'ok', label: 'ok' });
  assert.equal(cloudOvNotices.length, 1);
  assert.equal(cloudOvNotices[0].actions.length, 1);
  assert.equal(cloudOvNotices[0].actions[0].kind, 'episode');

  const pqItem = {
    spec: { id: 'twilight', preset: 'twilightgame' },
    paused: true,
    pause_reason: 'auto-paused',
  };
  const pqNotices = sv.buildScheduleNotices(pqItem, sv.scheduleStatusInfo(pqItem), { tier: 'stale', label: 'stale' });
  assert.equal(pqNotices[0].actions[0].kind, 'allowance');
  assert.equal(pqNotices[0].actions[0].label, 'Renew allowance →');
  assert.equal(pqNotices[0].actions[1].kind, 'resume');

  // Cloud Run non-punitive block notices
  const ccItem = {
    spec: { id: 'ailang-backlog', preset: 'ailang-backlog-cloud' },
    runner_kind: 'cloud_run',
    cloud_job: 'ailang-agent-executor-codex-go',
    blocked: { kind: 'cloud_concurrency', detail: 'ailang-backlog-cloud (4/4 active)' },
  };
  const ccNotices = sv.buildScheduleNotices(ccItem, sv.scheduleStatusInfo(ccItem), { tier: 'ok', label: 'ok' });
  assert.equal(ccNotices.length, 1);
  assert.equal(ccNotices[0].tone, 'warn');
  assert.ok(ccNotices[0].text.includes('Cloud Run concurrency cap reached'));
  assert.equal(ccNotices[0].actions[0].kind, 'edit');

  const cdItem = {
    spec: { id: 'ailang-triage', preset: 'ailang-triage-cloud' },
    runner_kind: 'cloud_run',
    cloud_job: 'ailang-agent-executor-codex-go',
    blocked: { kind: 'cloud_dispatch', detail: 'gcloud token expired' },
  };
  const cdNotices = sv.buildScheduleNotices(cdItem, sv.scheduleStatusInfo(cdItem), { tier: 'ok', label: 'ok' });
  assert.equal(cdNotices.length, 1);
  assert.equal(cdNotices[0].tone, 'warn');
  assert.ok(cdNotices[0].text.includes('Cloud Run dispatch unavailable'));
  assert.equal(cdNotices[0].actions[0].kind, 'edit');

  // Row 322 non-punitive local catch-up stagger and credentials lock contention notices
  const staggerItem = {
    spec: { id: 'symbiosis-mission', preset: 'ailang-symbiosis-agy' },
    blocked: { kind: 'launch_stagger', detail: '1 local launch per tick (after aipla-ux)' },
  };
  const staggerNotices = sv.buildScheduleNotices(staggerItem, sv.scheduleStatusInfo(staggerItem), { tier: 'ok', label: 'ok' });
  assert.equal(staggerNotices.length, 1);
  assert.equal(staggerNotices[0].tone, 'warn');
  assert.ok(staggerNotices[0].text.includes('Staggered until next tick'));
  assert.ok(staggerNotices[0].text.includes('aipla-ux'));

  const lockItem = {
    spec: { id: 'symbiosis-mission', preset: 'ailang-symbiosis-agy' },
    blocked: { kind: 'credentials_lock', detail: 'store: another process already holds the writer lock for "credentials.db"' },
  };
  const lockNotices = sv.buildScheduleNotices(lockItem, sv.scheduleStatusInfo(lockItem), { tier: 'ok', label: 'ok' });
  assert.equal(lockNotices.length, 1);
  assert.equal(lockNotices[0].tone, 'warn');
  assert.ok(lockNotices[0].text.includes('Credentials store busy'));
  assert.ok(lockNotices[0].text.includes('without tripping breaker'));

  // Row 296(b) + Row 317: reviewBriefSignalTier, scheduleDeliveryNeedsNotice, downgrade & high-signal notices
  assert.equal(sv.reviewBriefSignalTier('[DECISION]'), 'high');
  assert.equal(sv.reviewBriefSignalTier('[ROADMAP-GAP]'), 'high');
  assert.equal(sv.reviewBriefSignalTier('[DOWNGRADED]'), 'high');
  assert.equal(sv.reviewBriefSignalTier('[REVIEW-HOLD]'), 'high');
  assert.equal(sv.reviewBriefSignalTier('[fyi]'), 'fyi');
  assert.equal(sv.reviewBriefSignalTier(''), 'fyi');
  assert.equal(sv.scheduleDeliveryNeedsNotice('downgraded_to_draft', false), true);
  assert.equal(sv.scheduleDeliveryNeedsNotice('delivery_failed', false), true);
  assert.equal(sv.scheduleDeliveryNeedsNotice('merged', true), true);
  assert.equal(sv.scheduleDeliveryNeedsNotice('merged', false), false);

  const downgradedItem = {
    spec: { id: 'docs-mission', preset: 'docs-codex' },
    last_delivery_status: 'downgraded_to_draft',
    last_delivery_note: 'outside allowed_paths: design_docs/docs-mission-log.md',
    last_pr_url: 'https://github.com/sunholo-data/ailang-world/pull/2793',
    last_signal_tag: '[DOWNGRADED]',
    last_signal_tier: 'high',
    last_signal_episode: 'sched-docs-1',
  };
  const dgInfo = sv.scheduleStatusInfo(downgradedItem);
  assert.equal(dgInfo.status, 'downgraded');
  assert.equal(dgInfo.needsAttention, true);
  const dgNotices = sv.buildScheduleNotices(downgradedItem, dgInfo, { tier: 'ok', label: 'ok' });
  assert.equal(dgNotices.length, 1);
  assert.equal(dgNotices[0].tone, 'warn');
  assert.ok(dgNotices[0].text.includes('Delivery downgraded to draft PR'));
  assert.equal(dgNotices[0].actions[0].kind, 'pr_link');
  assert.equal(dgNotices[0].actions[0].url, 'https://github.com/sunholo-data/ailang-world/pull/2793');
  assert.equal(dgNotices[0].actions[1].kind, 'episode');
  assert.equal(dgNotices[0].actions[1].episode, 'sched-docs-1');

  // Unsafe PR URL is never emitted as pr_link action
  const badURLItem = { ...downgradedItem, last_pr_url: 'javascript:alert(1)' };
  const badURLNotices = sv.buildScheduleNotices(badURLItem, sv.scheduleStatusInfo(badURLItem), { tier: 'ok', label: 'ok' });
  assert.equal(badURLNotices[0].actions.some(a => a.kind === 'pr_link'), false);

  // High-signal [ROADMAP-GAP] raises notice + attention; routine [fyi] stays quiet
  const gapItem = {
    spec: { id: 'world-mission', preset: 'world-codex' },
    last_delivery_status: 'merged',
    last_signal_tag: '[ROADMAP-GAP]',
    last_signal_tier: 'high',
    last_signal_episode: 'sched-gap-1',
    last_signal_summary: '[ROADMAP-GAP] Need regex capture groups',
  };
  const gapInfo = sv.scheduleStatusInfo(gapItem);
  assert.equal(gapInfo.needsAttention, true);
  assert.equal(gapInfo.hasHighSignal, true);
  const gapNotices = sv.buildScheduleNotices(gapItem, gapInfo, { tier: 'ok', label: 'ok' });
  assert.equal(gapNotices.length, 1);
  assert.equal(gapNotices[0].tone, 'warn');
  assert.equal(gapNotices[0].text, '[ROADMAP-GAP] Need regex capture groups');
  assert.equal(gapNotices[0].actions[0].kind, 'episode');
  assert.equal(gapNotices[0].actions[0].episode, 'sched-gap-1');

  const fyiItem = {
    spec: { id: 'quiet-audit', preset: 'world-codex' },
    last_delivery_status: 'merged',
    last_signal_tag: '[fyi]',
    last_signal_tier: 'fyi',
    last_signal_episode: 'sched-fyi-1',
  };
  const fyiInfo = sv.scheduleStatusInfo(fyiItem);
  assert.equal(fyiInfo.needsAttention, false);
  assert.equal(fyiInfo.hasHighSignal, false);
  assert.equal(sv.buildScheduleNotices(fyiItem, fyiInfo, { tier: 'ok', label: 'ok' }).length, 0);

  // Attention filter keeps high-signal & downgraded schedules while hiding quiet [fyi]
  const mixed = [gapItem, downgradedItem, fyiItem];
  assert.equal(sv.filterSchedules(mixed, { filter: 'attention' }).length, 2);
  assert.equal(sv.filterSchedules(mixed, { query: '[roadmap-gap]' }).length, 1);
}

// 5. buildUpsertSpec preserves advanced fields on edit and handles trigger switching
const existingSpec = {
  schema: 'world/schedule/v1',
  id: 'world-ui-polish',
  name: 'World UI Polish',
  preset: 'world-ui',
  preset_sha256: 'a'.repeat(64),
  fallback_presets: ['world-ui-codex'],
  task: 'Polish UI notes',
  trigger_kind: 'interval',
  every_seconds: 10800,
  allow_autonomous: true,
  pause_until_finished: false,
  skip_without_open_bad_ui_notes: true,
  delivery_mode: 'auto_merge_on_green_ci',
  branch_mode: 'fresh',
  delivery_guardrails: {
    allowed_paths: ['host/surfacepage/**'],
    max_changed_files: 12,
    max_diff_lines: 600,
  },
  circuit_breaker: {
    max_consecutive_failures: 3,
    cooldown_seconds: 1800,
    pause_on_drift: true,
  },
  quotas: {
    daily: { max_runs: 4, max_cost_usd: 15.0 },
    weekly: { max_runs: 20 },
  },
};

{
  const { spec, error } = sv.buildUpsertSpec({
    id: 'attempted-change',
    name: 'World UI Polish v2',
    preset: 'world-ui',
    fallback_presets: 'world-ui-codex, world-ui-agy',
    trigger_kind: 'cron',
    every_seconds: 10800,
    cron_expr: '23 1,13 * * *',
    daily_max_runs: 6,
    weekly_max_runs: 24,
    monthly_max_runs: 0,
    delivery_mode: 'auto_merge_on_green_ci',
    branch_mode: 'fresh',
    allow_autonomous: true,
    pause_until_finished: false,
    min_free_memory_mb: 2048,
    task: 'Polish UI notes updated',
  }, existingSpec);
  assert.equal(error, '');
  assert.equal(spec.id, 'world-ui-polish', 'ID stays locked on edit');
  assert.equal(spec.preset_sha256, 'a'.repeat(64), 'preset_sha256 preserved when preset unchanged');
  assert.deepEqual(spec.delivery_guardrails, existingSpec.delivery_guardrails, 'delivery_guardrails preserved');
  assert.deepEqual(spec.circuit_breaker, existingSpec.circuit_breaker, 'circuit_breaker preserved');
  assert.equal(spec.skip_without_open_bad_ui_notes, true, 'skip_without_open_bad_ui_notes preserved');
  assert.equal(spec.quotas.daily.max_runs, 6);
  assert.equal(spec.quotas.daily.max_cost_usd, 15.0, 'max_cost_usd preserved');
  assert.equal(spec.quotas.weekly.max_runs, 24);
  assert.equal(spec.quotas.monthly, undefined);
  assert.equal(spec.trigger_kind, 'cron');
  assert.equal(spec.cron_expr, '23 1,13 * * *');
  assert.equal('every_seconds' in spec, false, 'cron trigger clears every_seconds');
  assert.deepEqual(spec.fallback_presets, ['world-ui-codex', 'world-ui-agy']);
}

{
  const { spec, error } = sv.buildUpsertSpec({
    name: 'Switched preset',
    preset: 'world-ui-codex',
    fallback_presets: '',
    trigger_kind: 'interval',
    every_seconds: 5400,
    daily_max_runs: 4,
    weekly_max_runs: 20,
    monthly_max_runs: 0,
    delivery_mode: 'auto_draft_pr',
    branch_mode: 'continue',
    allow_autonomous: true,
    pause_until_finished: true,
    task: 'Run task',
  }, existingSpec);
  assert.equal(error, '');
  assert.equal('preset_sha256' in spec, false, 'preset_sha256 cleared when preset changes');
  assert.equal('cron_expr' in spec, false);
  assert.equal(spec.every_seconds, 5400);
}

// Validation failures
assert.ok(sv.buildUpsertSpec({ id: '', name: 'x', preset: 'p', task: 't', trigger_kind: 'interval', every_seconds: 3600 }, null).error);
assert.ok(sv.buildUpsertSpec({ id: 'ok', name: 'x', preset: 'p', task: 't', trigger_kind: 'interval', every_seconds: 3600, fallback_presets: 'a,b,c,d,e' }, null).error);

// 6. Fleet summary & filtering
const nowUnix = Math.floor(monEvening / 1000);
const sampleSchedules = [
  {
    spec: existingSpec,
    paused: false,
    active_episode: 'sched-ep-1',
    runner_kind: 'cloud_run',
    cloud_job: 'ailang-agent-executor-codex-go',
    cloud_execution: 'projects/sunholo-world-dev/locations/europe-west1/jobs/ailang-agent-executor-codex-go/executions/exec-1',
    next_run_at_unix: nowUnix + 3600,
    last_delivery_status: 'merged',
    last_pr_number: 1205,
    last_pr_url: 'https://github.com/sunholo-data/ailang-world/pull/1205',
    usage: { daily_runs: 3, weekly_runs: 15, monthly_runs: 40, daily_cost_usd: 1.5 },
    autonomy: { clean_streak_h0: 8, h0: 8, h1: 0, h2: 0, h3: 0, window_days: 30, hint: 'promote_ready' },
  },
  {
    spec: {
      schema: 'world/schedule/v1',
      id: 'nightly-audit',
      name: 'Nightly Audit',
      preset: 'world-audit',
      task: 'Run audit checks',
      trigger_kind: 'cron',
      cron_expr: '0 2 * * *',
      allow_autonomous: true,
      delivery_mode: 'auto_draft_pr',
      quotas: { daily: { max_runs: 2 }, weekly: { max_runs: 10 } },
    },
    paused: true,
    pause_reason: 'paused from surface',
    usage: { daily_runs: 2, weekly_runs: 10, monthly_runs: 22 },
    autonomy: { clean_streak_h0: 0, h0: 4, h1: 2, h2: 1, h3: 0, window_days: 30, hint: 'demote_watch' },
  },
];
const sampleAllowances = [
  { allowance_id: 'al-1', preset_name: 'world-ui', repo: 'sunholo-data/ailang-world', draws_today: 8, max_per_day: 10, expires_at: nowUnix + 864000, stale: false },
  { allowance_id: 'al-2', preset_name: 'world-audit', repo: 'sunholo-data/ailang-world', draws_today: 0, max_per_day: 10, expires_at: nowUnix + 864000, stale: true, stale_reason: 'preset changed' },
];
const samplePresets = [
  { name: 'world-ui', repo: 'sunholo-data/ailang-world', agent: 'claude' },
  { name: 'world-ui-codex', repo: 'sunholo-data/ailang-world', agent: 'codex' },
  { name: 'world-audit', repo: 'sunholo-data/ailang-world', agent: 'claude' },
];

const sampleProviderQuotas = {
  schema: 'world/provider-quotas/v1',
  now: nowUnix,
  at: '2026-12-28T20:14:00Z',
  fetched_at: nowUnix,
  cached: true,
  available: true,
  providers: [
    {
      id: 'google',
      label: 'Google / Agy',
      agents: ['agy'],
      state: 'over',
      allowed: false,
      reason: 'Google AI subscription usage 45.0% exceeds 15%/day pace line 30.0%',
      windows: [
        { label: '7d', used_percent: 45, window_minutes: 10080, resets_at: '2026-12-29T07:20:47Z', allowance_percent: 30 },
        { label: '5h', used_percent: 3, window_minutes: 300, resets_at: '2026-12-28T23:15:00Z', allowance_percent: 100 },
      ],
      other: [{ family: 'Claude and GPT models', window: 'Weekly Limit Remaining', remaining_percent: 100, resets_at: '1970-01-01T00:00:00Z' }],
    },
    {
      id: 'codex',
      label: 'Codex',
      agents: ['codex'],
      state: 'ok',
      allowed: true,
      windows: [{ label: '7d', used_percent: 0, window_minutes: 10080, resets_at: '2027-01-04T23:37:08Z', allowance_percent: 5.62 }],
    },
    {
      id: 'anthropic',
      label: 'Anthropic',
      agents: ['claude'],
      state: 'unknown',
      allowed: false,
      enforced: true,
      reason: 'Anthropic usage endpoint returned HTTP 401',
    },
    {
      id: 'openrouter',
      label: 'OpenRouter',
      state: 'ok',
      allowed: true,
      limit_usd: 150,
      remaining_usd: 51.685,
      used_day_usd: 0,
      used_month_usd: 98.314,
      allowance_usd: 3.5,
      limit_reset: 'monthly',
    },
    {
      id: 'ollama',
      label: 'Ollama',
      state: 'ok',
      allowed: true,
      gauge_status: 'UNMEASURED',
      request_count: 7575,
    },
  ],
};

const sum = sv.computeFleetSummary(sampleSchedules, sampleAllowances, nowUnix);
assert.equal(sum.schedules.total, 2);
assert.equal(sum.schedules.active, 1);
assert.equal(sum.schedules.running, 1);
assert.equal(sum.schedules.paused, 1);
assert.equal(sum.schedules.attentionCount, 1);
assert.equal(sum.daily.used, 5);
assert.equal(sum.daily.limit, 6);
assert.equal(sum.daily.tier, 'warn');
assert.equal(sum.allowances.active, 1);
assert.equal(sum.allowances.stale, 1);

assert.equal(sv.filterSchedules(sampleSchedules, { filter: 'running' }).length, 1);
assert.equal(sv.filterSchedules(sampleSchedules, { filter: 'paused' }).length, 1);
assert.equal(sv.filterSchedules(sampleSchedules, { filter: 'capped' }).length, 2);
assert.equal(sv.filterSchedules(sampleSchedules, { query: 'audit' }).length, 1);

// 7. Full DOM rendering & interaction test
class FakeNode {
  constructor(tag) {
    this.tagName = String(tag).toUpperCase();
    this.id = '';
    this.className = '';
    this.children = [];
    this.attrs = {};
    this.style = {};
    this.on = {};
    this.hidden = false;
    this.disabled = false;
    this.checked = false;
    this.selected = false;
    this.value = '';
    this.href = '';
    this._text = '';
    const classes = new Set();
    this.classList = {
      add: (...cs) => cs.forEach(c => classes.add(c)),
      remove: (...cs) => cs.forEach(c => classes.delete(c)),
      toggle: (c, force) => { const next = force === undefined ? !classes.has(c) : Boolean(force); if (next) classes.add(c); else classes.delete(c); return next; },
      contains: c => classes.has(c),
    };
  }
  get textContent() { return this.children.length ? this.children.map(c => c.textContent).join(' ') : this._text; }
  set textContent(v) { this._text = String(v); this.children = []; }
  append(...kids) { this.children.push(...kids); }
  replaceChildren(...kids) { this._text = ''; this.children = kids; }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  getAttribute(k) { return this.attrs[k]; }
  addEventListener(ev, fn) { (this.on[ev] ||= []).push(fn); }
  focus() {}
  async fire(ev, payload = {}) {
    for (const fn of this.on[ev] || []) await fn({ target: this, preventDefault() {}, stopPropagation() {}, ...payload });
  }
  findAll(pred, out = []) {
    for (const c of this.children) {
      if (pred(c)) out.push(c);
      c.findAll(pred, out);
    }
    return out;
  }
  querySelector(sel) { return this.querySelectorAll(sel)[0] || null; }
  querySelectorAll(sel) {
    if (sel.startsWith('#')) return this.findAll(c => c.id === sel.slice(1));
    if (sel.startsWith('.')) return this.findAll(c => String(c.className).split(/\s+/).includes(sel.slice(1)));
    const m = /^\[([\w-]+)="([^"]+)"\]$/.exec(sel);
    if (m) return this.findAll(c => c.attrs[m[1]] === m[2]);
    return this.findAll(c => c.tagName === sel.toUpperCase());
  }
}

const settle = () => new Promise(r => setImmediate(r));

(async () => {
  const badge = new FakeNode('span');
  badge.id = 'schedules-angle-count';
  badge.hidden = true;
  const stage = new FakeNode('section');
  const fetches = [];
  const doc = {
    createElement: tag => new FakeNode(tag),
    getElementById: id => id === 'schedules-angle-count' ? badge : null,
  };
  const win = {
    setInterval: () => 1,
    clearInterval: () => {},
    fetch: async (url, opts) => {
      fetches.push({ url, opts });
      if (opts && opts.method === 'POST') {
        return { ok: true, status: 200, text: async () => JSON.stringify({ v: 1, ok: true }) };
      }
      if (url === '/surface/schedules.json') {
        return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/surface-schedules/v1', now: nowUnix, schedules: sampleSchedules }) };
      }
      if (url === '/surface/allowances.json') {
        return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/surface-allowances/v1', now: nowUnix, allowances: sampleAllowances }) };
      }
      if (url === '/surface/presets.json') {
        return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/surface-presets/v1', presets: samplePresets }) };
      }
      if (url === '/surface/provider-quotas.json') {
        return { ok: true, status: 200, text: async () => JSON.stringify(sampleProviderQuotas) };
      }
      if (url === '/surface/provider-quotas.json?refresh=1') {
        return { ok: true, status: 200, text: async () => JSON.stringify({ ...sampleProviderQuotas, cached: false }) };
      }
      return { ok: false, status: 404, text: async () => '{}' };
    },
  };

  const view = sv.createSchedulesView(doc, win);
  view.open(stage);
  await settle();
  await settle();

  // Every fetch used Tailscale-safe credentials: 'omit' & cache: 'no-store'
  assert.equal(fetches.length, 4);
  for (const f of fetches) {
    assert.equal(f.opts.credentials, 'omit', f.url + ' must omit credentials');
    assert.equal(f.opts.cache, 'no-store', f.url + ' must set cache: no-store');
  }

  // AI Provider Quotas strip renders all 5 active/configured providers with concise reason & pace marker
  const provPanel = stage.querySelector('#sched-providers-panel');
  assert.ok(provPanel, 'AI Provider Quotas panel rendered');
  const provCards = provPanel.querySelectorAll('.sched-provider-card');
  assert.equal(provCards.length, 5, 'all 5 active/configured providers rendered');
  assert.ok(provPanel.textContent.includes('Google / Agy'));
  assert.ok(provPanel.textContent.includes('OVER PACE'));
  assert.ok(provPanel.textContent.includes('Codex'));
  assert.ok(provPanel.textContent.includes('Anthropic'));
  assert.ok(provPanel.textContent.includes('AUTH'));
  assert.ok(provPanel.textContent.includes('Auth failed — check credentials'));
  assert.ok(provPanel.textContent.includes('OpenRouter'));
  assert.ok(provPanel.textContent.includes('$98.31 / $150.00'));
  assert.ok(provPanel.textContent.includes('Ollama'));
  assert.ok(provPanel.textContent.includes('7,575 requests (7d)'));
  assert.ok(provPanel.textContent.includes('UNMEASURED'));
  assert.ok(provPanel.querySelectorAll('.sched-pace-marker').length >= 1, 'pace marker rendered');

  // Refresh providers button fetches ?refresh=1 with credentials: 'omit' & cache: 'no-store'
  const provRefreshBtn = provPanel.querySelector('[data-provider-refresh="1"]');
  assert.ok(provRefreshBtn, 'Refresh providers button rendered');
  await provRefreshBtn.fire('click');
  await settle();
  const refreshCall = fetches.find(f => f.url === '/surface/provider-quotas.json?refresh=1');
  assert.ok(refreshCall, 'Refresh providers calls ?refresh=1');
  assert.equal(refreshCall.opts.credentials, 'omit');
  assert.equal(refreshCall.opts.cache, 'no-store');

  // Graceful unavailable state when available: false
  const unavailWin = {
    setInterval: () => 1,
    clearInterval: () => {},
    fetch: async (url) => {
      if (url === '/surface/schedules.json') return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/surface-schedules/v1', now: nowUnix, schedules: [] }) };
      if (url === '/surface/allowances.json') return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/surface-allowances/v1', now: nowUnix, allowances: [] }) };
      if (url === '/surface/presets.json') return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/surface-presets/v1', presets: [] }) };
      if (url === '/surface/provider-quotas.json') return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/provider-quotas/v1', available: false, reason: 'ailang-ops not installed', providers: [] }) };
      return { ok: false, status: 404, text: async () => '{}' };
    },
  };
  const unavailDoc = {
    createElement: tag => new FakeNode(tag),
    getElementById: () => null,
  };
  const unavailStage = new FakeNode('section');
  const unavailView = sv.createSchedulesView(unavailDoc, unavailWin);
  unavailView.open(unavailStage);
  await settle();
  await settle();
  const unavailPanel = unavailStage.querySelector('#sched-providers-panel');
  assert.ok(unavailPanel && unavailPanel.getAttribute('data-provider-quotas-unavailable') === '1', 'unavailable panel marked gracefully');
  assert.ok(unavailPanel.textContent.includes('ailang-ops not installed'));

  // Optional unconfigured providers collapse into "+N unconfigured" until toggled
  const optWin = {
    setInterval: () => 1,
    clearInterval: () => {},
    fetch: async (url) => {
      if (url === '/surface/schedules.json') return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/surface-schedules/v1', now: nowUnix, schedules: [] }) };
      if (url === '/surface/allowances.json') return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/surface-allowances/v1', now: nowUnix, allowances: [] }) };
      if (url === '/surface/presets.json') return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/surface-presets/v1', presets: [] }) };
      if (url === '/surface/provider-quotas.json') {
        return {
          ok: true,
          status: 200,
          text: async () => JSON.stringify({
            schema: 'world/provider-quotas/v1',
            available: true,
            now: nowUnix,
            fetched_at: nowUnix,
            providers: [
              { id: 'google', label: 'Google / Agy', state: 'ok', allowed: true, windows: [{ label: '7d', used_percent: 2, allowance_percent: 15 }] },
              { id: 'openrouter', label: 'OpenRouter', state: 'unknown', allowed: true, enforced: false, reason: 'OPENROUTER_API_KEY missing' },
              { id: 'ollama', label: 'Ollama', state: 'unknown', allowed: true, enforced: false, reason: 'OLLAMA_API_KEY missing' },
            ],
          }),
        };
      }
      return { ok: false, status: 404, text: async () => '{}' };
    },
  };
  const optStage = new FakeNode('section');
  const optView = sv.createSchedulesView({ createElement: tag => new FakeNode(tag), getElementById: () => null }, optWin);
  optView.open(optStage);
  await settle();
  await settle();
  assert.equal(optStage.querySelectorAll('.sched-provider-card').length, 1, 'optional unconfigured providers hidden by default');
  const optToggle = optStage.querySelector('[data-toggle-optional-providers="1"]');
  assert.ok(optToggle && optToggle.textContent.includes('+2 unconfigured'), 'optional toggle shows hidden count');
  await optToggle.fire('click');
  assert.equal(optStage.querySelectorAll('.sched-provider-card').length, 3, 'all providers visible after toggle');
  assert.ok(optStage.textContent.includes('API key not configured'));

  // Badge updated with attention count
  assert.equal(badge.hidden, false);
  assert.equal(badge.textContent, '1');

  // Rendered unified summary strip (4 cells), allowances panel collapsed by default until toggled
  assert.equal(stage.querySelectorAll('.sched-summary-cell').length, 4);
  const alPanelBefore = stage.querySelector('#sched-allowances-panel');
  assert.ok(alPanelBefore && alPanelBefore.hidden === true, 'allowances panel stays collapsed by default');
  const alToggleBtn = stage.querySelector('[data-toggle-allowances="1"]');
  assert.ok(alToggleBtn && alToggleBtn.textContent.includes('1 need attention'), 'attention badge shown on allowances toggle');
  await alToggleBtn.fire('click');
  const alPanel = stage.querySelector('#sched-allowances-panel');
  assert.ok(alPanel && alPanel.hidden === false, 'allowances panel opens on demand');
  assert.ok(alPanel.textContent.includes('STALE'));
  assert.ok(alPanel.querySelector('.sched-renew-link').href.includes('/surface/repos?preset=world-audit'));

  const cards = stage.querySelectorAll('.sched-card');
  assert.equal(cards.length, 2);
  assert.ok(cards[0].textContent.includes('World UI Polish'));
  assert.ok(cards[0].textContent.includes('PR #1205'));
  assert.equal(cards[0].querySelector('[data-schedule-details]'), null, 'details collapsed by default');

  // Cloud Run badge renders on cloud_run schedule with job title, and not on local schedule
  const cloudPill0 = cards[0].querySelector('[data-runner-kind="cloud_run"]');
  assert.ok(cloudPill0, 'cloud pill rendered on cloud_run schedule');
  assert.equal(cloudPill0.textContent, 'cloud');
  assert.equal(cloudPill0.title, 'ailang-agent-executor-codex-go');
  assert.equal(cards[1].querySelector('[data-runner-kind="cloud_run"]'), null, 'local schedule must not render cloud pill');

  // Paused card with stale allowance renders inline Renew allowance link + Resume button in the notice bar
  const renewNoticeLink = cards[1].querySelector('[data-unblock-allowance="world-audit"]');
  assert.ok(renewNoticeLink && renewNoticeLink.href.includes('/surface/repos?preset=world-audit'), 'inline Renew allowance link rendered');
  assert.ok(cards[1].querySelector('[data-unblock-resume="nightly-audit"]'), 'inline Resume button rendered');

  // Expanding details shows 30d Harm / promote_ready, preset fallback chain, and Cloud Run job/execution
  const detBtn0 = cards[0].querySelector('[data-toggle-details="world-ui-polish"]');
  assert.ok(detBtn0, 'Details toggle present');
  await detBtn0.fire('click');
  const expandedCard0 = stage.querySelectorAll('.sched-card')[0];
  assert.ok(expandedCard0.textContent.includes('promote_ready'), 'expanded details show promote_ready');
  assert.ok(expandedCard0.textContent.includes('world-ui-codex'), 'expanded details show fallback preset');
  const cloudDetails0 = expandedCard0.querySelector('[data-cloud-details="world-ui-polish"]');
  assert.ok(cloudDetails0, 'cloud details line rendered in expanded tray');
  assert.ok(cloudDetails0.textContent.includes('job: ailang-agent-executor-codex-go'));
  assert.ok(cloudDetails0.textContent.includes('executions/exec-1'));

  // Two-step remove lives inside Details and does NOT post on first click
  const detBtn1 = stage.querySelectorAll('.sched-card')[1].querySelector('[data-toggle-details="nightly-audit"]');
  await detBtn1.fire('click');
  const removeBtn = stage.querySelectorAll('.sched-card')[1].querySelectorAll('button').find(b => b.textContent === 'Remove');
  assert.ok(removeBtn, 'Remove button present in expanded details');
  const postCountBefore = fetches.filter(f => f.opts.method === 'POST').length;
  await removeBtn.fire('click');
  assert.equal(fetches.filter(f => f.opts.method === 'POST').length, postCountBefore, 'first Remove click only asks confirmation');
  const confirmBtn = stage.querySelectorAll('button').find(b => b.textContent === 'Confirm remove');
  assert.ok(confirmBtn, 'Confirm remove button rendered');
  await confirmBtn.fire('click');
  await settle();
  const rmPost = fetches.find(f => f.opts.method === 'POST' && JSON.parse(f.opts.body).action === 'remove');
  assert.ok(rmPost, 'Confirm remove posts remove action');
  assert.equal(JSON.parse(rmPost.opts.body).id, 'nightly-audit');

  // Edit drawer preserves delivery_guardrails and submits upsert
  const editBtn = stage.querySelectorAll('.sched-card')[0].querySelectorAll('button').find(b => b.textContent === 'Edit');
  await editBtn.fire('click');
  assert.ok(stage.querySelector('.sched-drawer'), 'Edit opens drawer');
  assert.equal(stage.querySelector('#sched-form-id').disabled, true, 'ID locked on edit');
  const dailyInp = stage.querySelector('#sched-form-q-daily');
  dailyInp.value = '8';
  await dailyInp.fire('input');
  await stage.querySelector('.sched-drawer-form').fire('submit');
  await settle();
  const upsertPost = fetches.find(f => f.opts.method === 'POST' && JSON.parse(f.opts.body).action === 'upsert');
  assert.ok(upsertPost, 'Submitting drawer posts upsert');
  const upsertBody = JSON.parse(upsertPost.opts.body);
  assert.equal(upsertBody.spec.quotas.daily.max_runs, 8);
  assert.deepEqual(upsertBody.spec.delivery_guardrails, existingSpec.delivery_guardrails, 'upsert preserves delivery_guardrails');
  assert.equal(stage.querySelector('.sched-drawer'), null, 'drawer closes on success');

  // Escape closes drawer when open
  view.openDrawer(null);
  assert.ok(stage.querySelector('.sched-drawer'));
  assert.equal(view.handleEscape(), true);
  assert.equal(stage.querySelector('.sched-drawer'), null);
  assert.equal(view.handleEscape(), false);

  // 1-click Clear orphaned session button POSTs clear-orphan and reloads schedules
  const orphanFetches = [];
  const orphanSchedule = {
    spec: {
      schema: 'world/schedule/v1',
      id: 'stuck-local',
      name: 'Stuck Local',
      preset: 'world-ui',
      task: 'Run task',
      trigger_kind: 'interval',
      every_seconds: 3600,
    },
    runner_kind: 'local',
    active_episode: 'sched-orphan-1',
    blocked: { kind: 'overlap', detail: 'sched-orphan-1' },
    early_end_wait: { reason: 'count_absent' },
  };
  const orphanWin = {
    setInterval: () => 1,
    clearInterval: () => {},
    fetch: async (url, opts) => {
      orphanFetches.push({ url, opts });
      if (opts && opts.method === 'POST') {
        return { ok: true, status: 200, text: async () => JSON.stringify({ v: 1, cleared_episode: 'sched-orphan-1', schedule: { ...orphanSchedule, active_episode: '', blocked: {}, early_end_wait: null } }) };
      }
      if (url === '/surface/schedules.json') return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/surface-schedules/v1', now: nowUnix, schedules: [orphanSchedule] }) };
      if (url === '/surface/allowances.json') return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/surface-allowances/v1', now: nowUnix, allowances: [] }) };
      if (url === '/surface/presets.json') return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/surface-presets/v1', presets: [] }) };
      if (url === '/surface/provider-quotas.json') return { ok: true, status: 200, text: async () => JSON.stringify({ schema: 'world/provider-quotas/v1', available: false, providers: [] }) };
      return { ok: false, status: 404, text: async () => '{}' };
    },
  };
  const orphanStage = new FakeNode('section');
  const orphanView = sv.createSchedulesView({ createElement: tag => new FakeNode(tag), getElementById: () => null }, orphanWin);
  orphanView.open(orphanStage);
  await settle();
  await settle();
  const clearBtn = orphanStage.querySelector('[data-clear-orphan="stuck-local"]');
  assert.ok(clearBtn, 'Clear orphaned session button rendered');
  assert.equal(clearBtn.textContent, 'Clear orphaned session');
  await clearBtn.fire('click');
  await settle();
  await settle();
  const clearPost = orphanFetches.find(f => f.opts && f.opts.method === 'POST');
  assert.ok(clearPost, 'Clear orphaned session posted to /surface/schedules');
  assert.deepEqual(JSON.parse(clearPost.opts.body), { v: 1, action: 'clear-orphan', id: 'stuck-local' });
  const schedLoads = orphanFetches.filter(f => f.url === '/surface/schedules.json').length;
  assert.ok(schedLoads >= 2, 'schedules list reloaded after clear-orphan');

  console.log('HARNESS PASS');
})().catch(err => {
  console.error(err);
  process.exit(1);
});
`
