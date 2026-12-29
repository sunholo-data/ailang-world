# w-intent-ledger — Capturing, Replaying, and Ratifying User Intent Over Time

**Status**: DRAFT r1 (2026-12-29). Three decisions are OPEN for Mark (§7).

**Base:** `ailang-world` `dev` `4629efde` (`AILANG v1.8.0`).

**Clauses:** Provenance (every preference traces to concrete operator events in `world.db`), Non-Silent Governance (World proposes typed rule diffs and never mutates policy invisibly), AILANG-First (intent classification, shadow replay, and drift/expiry detection live in Z3-verified AILANG modules), and Reversibility (every ratified intent rule is inspectable via `ailang-worldd why` and revocable in one step).

---

## 1. Why Traditional Operating Systems (and Generic AI Memory) Fail Here

A traditional OS observes only low-level mechanical events — syscalls, file opens, button clicks, process exits. It throws away *why* the user intervened, forgets overrides the moment a dialog closes, and has no causal graph linking a manual action today to an autonomous consequence hours later.

Generic AI "memory" systems swing to the opposite extreme: dumping free-form prose into an opaque `memory.md` or vector store that silently steers future prompts, drifts without notice, cannot be tested against history, and cannot explain *why* an action was blocked or allowed.

**AILANG World sits at a unique boundary:**
- Every schedule edit, standing-allowance grant/revoke, PR merge/revert, harm grade (`H0–H3`), UI note (`good`/`bad`), `ailang-messages` reply, and World Assistant exchange already flows through a **single-writer, content-addressed causal ledger** (`world.db`).
- Operational intent surfaced repeatedly in a single day of real usage (2026-12-29):
  - *"Remove awaiting reviews — we are hands-free auto-merge and rely on rollbacks."*
  - *"Do not use Codex on `symbiosis-mission` (agy or Claude only)."*
  - *"Land the Tern `std/terminal` bug fix automatically, but confirm `TerminalEvent.Reply(string)` public ADT changes first."*
  - *"Burst high-volume `ailang` missions to Cloud Run, and monitor closely that quota is spent on real landed PRs."*
- Today those preferences either live as scattered edits across JSON/charters or vanish when a chat session ends. World can turn them into **first-class, replayable, Z3-checkable, revocable governance objects**.

---

## 2. Core Design Invariants

1. **No opaque personalization weights:** Inferred intent is never hidden inside an uninspectable system prompt. Every synthesized rule is a typed diff against a real World artifact (schedule guardrails, routing constraints, autonomy thresholds, or a repo charter PR).
2. **Human ratification before enforcement:** The World Assistant may *propose* an `IntentHypothesis`, backed by replay evidence over `world.db`, but nothing changes enforcement until the operator clicks **Accept** (or replies via `ailang-messages`).
3. **Causal provenance (`ailang-worldd why`):** Every ratified rule stores the exact `IntentEvent` hashes that produced it. Asking `ailang-worldd why` on a future refusal, escalation, or routing decision traces all the way back to the operator's original interaction.
4. **Bounded lifetime & drift detection:** Tactical intent (e.g. *"prioritize `ohmyailang`/Tern tickets this week"*) carries a TTL or activity decay so yesterday's urgency never permanently warps next month's fleet.

---

## 3. Architecture: The 3-Layer Intent Loop

```
┌─────────────────────────────────────────────────────────────────────────┐
│  Layer 1: Passive Intent Capture (world/intent-event/v1 in world.db)    │
│                                                                         │
│  Typed events appended automatically on every operator intervention:    │
│   - schedule.edit / pause / resume / run_now / clear_orphan             │
│   - allowance.grant / revoke / renew                                    │
│   - delivery.revert / pr_close / pr_merge_override (H2/H3 feedback)     │
│   - ui_note.create (good / bad + screenshot + surface path)             │
│   - message.decision_reply ([DECISION] / [NEEDS-DESIGN] answer)         │
│   - assistant.directive (explicit user ruling in World Assistant chat)  │
└───────────────────────────────┬─────────────────────────────────────────┘
                                │ causal links (repo, schedule, episode, PR)
                                ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  Layer 2: Intent Synthesis & Shadow Replay (World Assistant + AILANG)   │
│                                                                         │
│  Periodic read-only pass (e.g. daily before morning brief):             │
│   1. Groups recurring interventions & friction signals by repo/scope.   │
│   2. Drafts typed `IntentHypothesis` cards (world/intent-hypothesis/v1).│
│   3. Shadow-replays the candidate AILANG rule over the last 30 days of  │
│      `world.db` episodes to measure exact counterfactual impact:        │
│      "Would have caught 3/3 H3 reverts and blocked 0 H0 PRs."           │
└───────────────────────────────┬─────────────────────────────────────────┘
                                │ Accept / Snooze / Reject (UI or inbox)
                                ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  Layer 3: Ratified Executable Governance & Drift Watch                  │
│                                                                         │
│  Ratified hypotheses compile into one of three concrete artifacts:      │
│   - Schedule/policy rule (guardrails, forbidden_providers, priorities)  │
│   - Autonomy-ladder threshold (auto-merge vs [DECISION] escalation)     │
│   - Repo charter PR (AGENTS.md / design_docs/*-mission.md)              │
│                                                                         │
│  AILANG drift detector watches subsequent events and proposes expiry    │
│  when focus shifts or an accepted rule causes repeated overrides.       │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 4. Data Contracts

### 4.1 `world/intent-event/v1` (Append-Only Ledger Object)
```json
{
  "schema": "world/intent-event/v1",
  "at_unix": 1798553700,
  "actor": "operator",
  "kind": "schedule.edit | delivery.revert | ui_note.bad | decision.reply | assistant.directive",
  "scope": {
    "repo": "sunholo-data/ailang",
    "schedule_id": "ailang-backlog",
    "episode_id": "sched-20261229t135955z-aceb15e4",
    "pr_number": 3104
  },
  "delta": {
    "summary": "Keep public std/*.ail ADT changes behind [DECISION]; auto-merge internal bug fixes",
    "before_ref": "sha256:...",
    "after_ref": "sha256:..."
  }
}
```

### 4.2 `world/intent-hypothesis/v1` (Proposed Rule + Counterfactual Proof)
```json
{
  "schema": "world/intent-hypothesis/v1",
  "id": "ih-20261229-std-adt-gate",
  "category": "guardrail | routing | focus_priority | autonomy_threshold",
  "title": "Escalate public std/*.ail type changes for [DECISION]",
  "rationale": "Operator approved 14/14 internal bug fixes hands-free but confirmed std/terminal.ail ADT additions explicitly.",
  "evidence_refs": ["sha256:...", "sha256:..."],
  "target_kind": "schedule_policy | autonomy_rule | charter_pr",
  "proposed_diff": {
    "schedule_id": "ailang-backlog",
    "escalate_paths": ["std/*.ail"]
  },
  "replay_30d": {
    "episodes_scanned": 64,
    "h2_h3_caught": 2,
    "h0_false_positives": 0
  },
  "ttl_days": 0,
  "state": "proposed | accepted | snoozed | rejected | expired"
}
```

---

## 5. AILANG-First Pure Logic (`host/assistantail/intent.ail`)

All pure decision, scoring, replay, and drift logic belongs in AILANG (verified with `ailang test` and Z3 contracts), keeping Go strictly as the ledger/UI/message adapter:

- `classifyIntentKind(eventKind: string, harmGrade: string) -> string` — separates durable guardrail preferences from transient operational workarounds (e.g. a one-off rig reboot must not become a permanent rule).
- `evaluateHypothesisReplay(rule: IntentRule, episodes: [EpisodeSummary]) -> ReplayReport` — deterministic counterfactual counts (`caught_harm`, `false_positives`, `quota_saved`).
- `intentDriftStatus(rule: RatifiedRule, recentEvents: [IntentEvent], nowUnix: int) -> string` — returns `"active"`, `"stale_focus"`, or `"overridden_frequently"`, prompting clean retirement.
- `quotaEfficiencyVerdict(runs: int, landedPRs: int, noOps: int) -> string` — flags schedules spending quota without landing real PRs (directly encoding the *"monitor that quota buys real landed work"* guardrail).

---

## 6. Phased Rollout

- **M1 — Passive Capture + `why` Linkage:** Emit `world/intent-event/v1` from existing daemon mutation handlers (`schedule`, `allowance`, `ui_notes`, `clear-orphan`, `settlement_outbox` replies) into `world.db`. Zero UI clutter; pure observational substrate.
- **M2 — Daily Distillation + Shadow Replay:** Add `host/assistantail/intent.ail` + morning-brief / Assistant `IntentHypothesis` cards (capped at max 3 proposals/day so it never nags) with 30-day counterfactual replay stats.
- **M3 — 1-Click Ratification + Drift/Expiry:** Wire Accept / Snooze / Reject actions in `/surface` and `ailang-messages`, compile accepted rules into schedule guardrails / routing / charter PRs, and expose provenance in `ailang-worldd why`.

---

## 7. Open Decisions for Mark

1. **D1 — Capture boundary for chat directives:**
   - **A (Recommended):** Capture structured daemon mutations automatically (schedules, allowances, PR reverts, UI notes, `[DECISION]` replies) + explicit World Assistant chat turns; do *not* scrape arbitrary external terminal/IDE transcripts.
   - **B:** Also ingest opt-in repo `ailang-messages` threads tagged `[RULING]` / `[DECISION]`.
2. **D2 — Proposal cadence & surface:**
   - **A (Recommended):** Batch hypotheses into the daily morning brief (via `ailang-messages` / Daneel) + a collapsible "Proposed rules (N)" tray in `/surface` (max 3/day, never interrupting active work).
   - **B:** Surface immediately as a toast/card in `/surface` after 2+ matching interventions.
3. **D3 — Default TTL for focus/priority rules:**
   - **A (Recommended):** Permanent (`ttl_days: 0`) for safety/routing rules (e.g. `forbidden_providers`, `escalate_paths`) with drift monitoring; **7-day auto-expiry** for priority/focus boosts (e.g. *"prioritize Tern tickets"*).
   - **B:** Require explicit expiry on every ratified rule.
