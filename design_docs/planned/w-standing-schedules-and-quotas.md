# w-standing-schedules-and-quotas — Background Tasks, Cron Jobs & Multi-Window Quotas for AILANG World

**Status:** Draft r0 (2026-12-08)
**Builds on:** Row 224 / `D-WORLD-96` ([`w-standing-session-allowances.md`](w-standing-session-allowances.md)), Row 196 (Mission Loops through World), [`w-world-os-assistant.md`](w-world-os-assistant.md), PR #854 (Surface allowances UI), PR #857/#863 (Cost telemetry), PR #877 (`POST /surface/episode-launch`).

---

## 1. Motivation: World's Equivalent of Cron Jobs & Background Daemons

On a traditional OS, recurring work (nightly builds, inbox triage, monitoring, mission loops, an always-on AI companion) runs via `cron` / `launchd` / `systemd` with ambient user credentials and no built-in spend, blast-radius, or failure governance.

Today in AILANG World, **Standing Allowances (`D-WORLD-96`, Row 224)** solve single-day human-initiated launches, but intentionally stop short of autonomous background jobs:
- **Daily session count only:** `max_per_day <= 10`, resetting at UTC midnight — no weekly or monthly windows, and no dollar/call caps.
- **30-day validity / 12h session TTL:** No rolling multi-window budget for long-lived companions or mission loops.
- **No World-native scheduler:** Recurring loops still depend on external `launchd` / cron wrappers and separate quota scripts outside World's authority store.
- **Mission loops excluded:** `D-WORLD-96` holds autonomous loops for **Row 196**.

**Goal:** Bring the battle-tested mission-loop quota & circuit-breaker model natively into AILANG World so **scheduled tasks, mission loops, and AI companion heartbeats** become first-class, confined, observable World citizens.

---

## 2. Core Design Principles

1. **Short bounded wakeups, never immortal tokens:** An always-on AI companion or mission loop should *never* hold a 30-day live session credential. Instead, it runs as **recurring bounded episodes** (e.g. `15m–4h` TTL) drawing from a multi-window standing quota and reading/writing durable state in World's store.
2. **Layered multi-window quotas (AND-semantics):** Every draw must satisfy *all* configured windows simultaneously (daily, weekly, monthly — both run counts and optional USD/call caps). Exceeding any window refuses cleanly without silent overruns.
3. **Automatic circuit breakers:** Consecutive failures, preset/profile digest drift, or provider quota exhaustion automatically pause the schedule and surface a calm notice in `/surface/repos` (and `recent_ui_errors` / `ailang-messages`) until the operator resumes or re-grants via Passkey.
4. **Single audit & Surface home:** Every scheduled wakeup, quota draw, skip/refusal, and pause is recorded in `credentials.db` / `world.db`, visible in Timeline/Heads, and manageable (pause, resume, revoke, inspect remaining daily/weekly/monthly bars) in `/surface/repos`.

---

## 3. Data Model & Contracts

### 3.1 Multi-Window Standing Quotas (`world/allowance/v2`, extending `D-WORLD-96`)
Extends standing per-preset allowances with optional layered limits (all pinned to exact preset SHA-256 + exec profile digest, revocable anytime):

```json
{
  "schema": "world/allowance/v2",
  "preset": "world-assistant-heartbeat",
  "valid_days": 90,
  "max_ttl_s": 7200,
  "quotas": {
    "daily":   { "max_runs": 6,  "max_cost_usd": 5.00 },
    "weekly":  { "max_runs": 25, "max_cost_usd": 20.00 },
    "monthly": { "max_runs": 80, "max_cost_usd": 60.00 }
  },
  "circuit_breaker": {
    "max_consecutive_failures": 2,
    "cooldown_s": 3600,
    "pause_on_drift": true
  },
  "allow_autonomous": true
}
```

- **Backwards-compatible:** Existing v1 allowances (`max_per_day`, `valid_days <= 30`, `allow_autonomous: false`) keep identical semantics.
- **Cost accounting:** Draws check committed `world/task-outcome/v1` `cost` records (`#857`) in the rolling daily/weekly/monthly windows; if an episode's cost is unmeasured, run-count windows still enforce hard upper bounds.
- **Autonomous opt-in (Row 196):** `allow_autonomous: true` requires explicit Passkey / operator confirmation and enables scheduled / mission-loop draws (keeping interactive-only presets protected by default).

### 3.2 Standing Schedules (`world/schedule/v1`)
A schedule binds a **trigger** to a **preset + task template** backed by an active standing allowance:

- **Trigger types:**
  1. **`cron`**: standard 5-field expression with jitter (e.g. `"0 9 * * 1-5"` for weekday morning companion digest, or `"*/30 * * * *"` for mission loop).
  2. **`interval`**: fixed minimum gap after previous run finishes (`every_s`, preventing overlapping runs).
  3. **`event`** *(phase 2)*: wakeup on unread `ailang-messages` inbox arrival or Surface trigger, still strictly rate-limited by the allowance's daily/weekly/monthly quotas.
- **Concurrency law:** At most **1 live episode per schedule** at a time (`overlap: "skip"` by default) so slow runs never pile up.
- **Pause / Resume / Dry-run:** Operators can pause, resume, or trigger a one-off run from CLI (`ailang-worldd schedule list|pause|resume|run-now`) or `/surface/repos` without deleting the schedule or revoking the allowance.

### 3.3 Companion & Mission-Loop Continuity
- **Shared durable memory:** Scheduled episodes read/write a scoped state object in World's store (or a dedicated worktree state path) so an AI companion remembers prior wakeups, open threads, and user preferences across short-TTL sessions.
- **Presenter A2UI integration:** Each completed scheduled run automatically publishes a Review Brief (`episode present`, `#879`), so Mark sees a calm card ("Morning Digest: 2 unread PLE messages, 0 UI errors, $0.18") on the Surface rather than raw logs.

---

## 4. Phased Implementation Plan

| Phase | Scope | Dependencies |
|---|---|---|
| **S1 — Multi-Window Allowances** | Extend `host/approval/allowance.go` + `credentials.db` with optional `weekly` / `monthly` run & cost windows (`world/allowance/v2`), plus daily/weekly/monthly quota bars in `/surface/repos`. | Row 224 (landed), `#854`, `#857` |
| **S2 — Circuit Breakers & Auto-Pause** | Track consecutive failures & preset/profile drift per allowance/schedule; auto-pause + surface actionable notices in `/surface/repos` and `/surface/resources.json`. | S1, `#871` |
| **S3 — World-Native Scheduler (`world/schedule/v1`)** | Lightweight in-daemon scheduler loop (backed by `credentials.db` + `POST /surface/episode-launch` / `agentrun.StartDetached`), CLI `ailang-worldd schedule ...`, and a **Scheduled Tasks** card in `/surface/repos`. | S1, S2, `#877` |
| **S4 — Mission Loop & Companion Cutover** | Ratify `allow_autonomous: true` under Row 196; migrate mission loops (replacing external `launchd` quota scripts) and wire `world-assistant` morning/inbox heartbeats. | S3, Row 196 |

---

## 5. Non-Goals & Guardrails
- **No ambient authority:** Scheduled tasks never bypass preset grants, worktree confinement, or Passkey gates for PRs / external writes (`mode: "write"`).
- **Fail-closed on quota ambiguity:** If `credentials.db` is unreadable or the preset digest drifts, the scheduler skips and pauses rather than launching unchecked.
- **Zero hidden background spend:** Every scheduled draw is visible in `/surface/repos` with live `today / this week / this month` usage bars and a 1-click **Pause** / **Revoke** button.

---

## 6. Phase S4: Provider Fallback Chains, Admission Gates & `mission-world` Cutover

Phase S4 closes the last two operational gaps preventing long-running unattended mission loops (such as `dev.ailang.mission-world`) from migrating off external `launchd` shell scripts into confined World schedules: **provider failover** when a primary model/harness exhausts its quota or refuses a launch, and **pre-flight host resource admission** so background episodes never OOM-thrash the Studio.

### 6.1 Ordered Provider Fallback Chains (`fallback_presets`)

`world/schedule/v1` gains an optional `fallback_presets` field — an ordered list of up to 4 backup preset names (e.g. `["world-agy", "world"]`) tried when the primary `preset` is unavailable:

```json
{
  "schema": "world/schedule/v1",
  "id": "world-mission",
  "name": "World Mission Loop",
  "preset": "world-codex",
  "fallback_presets": ["world-agy", "world"],
  "trigger_kind": "interval",
  "every_seconds": 7200,
  "delivery_mode": "auto_merge_on_green_ci",
  "min_free_memory_mb": 2048
}
```

**Invariants & Authority Rules:**
- **Strict per-preset authority (NEVER weakens standing allowances):** Every candidate preset in `[preset, fallback_presets...]` is independently checked against `credentials.db` for an active, non-revoked, non-expired standing allowance pinned to that preset's exact SHA-256 digest and within its daily draw limit. A fallback preset without its own valid standing allowance is skipped — primary authority never transfers to a backup preset.
- **Validation:** At most 4 entries, each matching the preset name grammar (`<= 64` chars), no duplicates, and no entry equal to the primary `preset`.
- **Fallback triggers:** The scheduler advances to the next candidate when a preset is unavailable due to missing, expired, drifted, or daily-exhausted standing allowance, pending exec-profile retry, or a provider launch refusal.
- **Observability:** `RunRecord.preset_used` records which preset (primary or fallback) actually launched, and the daemon logs fallback transitions to stderr.
- **All-unavailable handling:** When every preset in `[preset, fallback_presets...]` is unavailable due to standing-allowance or exec-profile refusal, the scheduler records `outcome: "skipped"` with the combined per-preset reasons, surfaces the block on `/surface/repos` and `ailang-worldd schedule list`, and **does NOT trip the failure circuit breaker**.

### 6.2 Pre-Flight Memory Admission Gate (`admission_gate` / `min_free_memory_mb`)

`world/schedule/v1` gains an optional `min_free_memory_mb` threshold (`0` = disabled, max `65536` MiB; e.g. `2048` MiB on Mac Studio):

- **Pre-flight check:** After a schedule passes due/overlap/breaker/quota evaluation and before spawning an episode, the daemon reads available host memory (reclaimable free + inactive + speculative pages via scrubbed `vm_stat` on macOS; `MemAvailable` from `/proc/meminfo` on Linux).
- **Non-punitive skip:** When available memory is below `min_free_memory_mb` (or the memory probe fails), the scheduler records `outcome: "skipped"` with `reason: "admission: free memory <X>MB < <Y>MB"`, records a visible `admission` block state, and **does NOT increment `consecutive_failures` or trip the circuit breaker**. The schedule automatically retries on the next tick once memory recovers.

### 6.3 `mission-world` Cutover Checklist

To retire the legacy `dev.ailang.mission-world` `launchd` job (`mission-control.sh`) in favor of a confined World schedule:

1. **Grant standing allowances** for each preset in the chain (`world-codex`, `world-agy`, `world`) at `/surface/repos` (Passkey-signed, SHA-256 pinned, bounded `max_per_day`).
2. **Verify presets & exec profiles** are loaded in `ailang-worldd serve` (`/surface/presets.json`, `/v1/health`).
3. **Register the confined schedule:**
   ```bash
   ailang-worldd schedule add \
     --id world-mission \
     --name "World Mission Loop" \
     --preset world-codex \
     --fallback-preset world-agy \
     --fallback-preset world \
     --every 7200 \
     --min-free-memory-mb 2048 \
     --allow-autonomous \
     --max-day 12 --max-week 60 --max-month 200 \
     --task "<mission brief>"
   ```
   (Or load via `--file` with `"delivery_mode": "auto_merge_on_green_ci"` and `delivery_guardrails`.)
4. **Dry-run and verify** one bounded episode with `ailang-worldd schedule run-now world-mission`, confirming `preset_used`, worktree confinement, and delivery guardrails in `/surface/repos`.
5. **Unload legacy `launchd` plist** once the first confined run succeeds:
   ```bash
   launchctl bootout gui/$(id -u)/dev.ailang.mission-world
   mv ~/Library/LaunchAgents/dev.ailang.mission-world.plist \
      ~/Library/LaunchAgents/dev.ailang.mission-world.plist.retired
   ```
6. **Monitor** `ailang-worldd schedule list` and `/surface/repos` over 24 hours to confirm zero ambient runs, clean fallback behavior on quota exhaustion, and healthy memory admission.
