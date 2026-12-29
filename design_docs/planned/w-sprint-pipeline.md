# w-sprint-pipeline — Native Multi-Stage Sprint Pipeline with Bounded Eval Loopback

**Status**: DRAFT r1 (2026-12-29). Three decisions are OPEN for Mark (§9).

**Base:** `ailang-world` `dev` `279cfa1b` (`AILANG v1.8.0`).

**Clauses:** Determinism (every stage handoff and eval loopback is driven by `ailang-worldd`, never by an LLM remembering to send a message), AILANG-First (stage transitions, termination bounds, auto-merge safety, and provider independence live in Z3-verified AILANG), Independent Judging (generator != evaluator with read-only evaluator grants), Single-Writer Authority (`ailang-worldd` owns `world.db`, branch push, and PR settlement), and Unified Surface (one cohesive pipeline card across Heads, Schedules, and Story).

---

## 1. Why: Triage-Routed Dual Lane

World's single-episode schedules (running locally or on Cloud Run via `#1254`–`#1265`) excel at bounded work: small bug fixes, doc updates, targeted regression tests, and single-PR refactors. Trying to force multi-file architectural features through a single episode — or chaining ad-hoc agents via prompt-emitted `ailang-messages` — fails in two predictable ways:

1. **No structural review loop:** A single episode either ships an under-verified diff or stalls on a complex spec without a disciplined design → plan → execute → evaluate rhythm.
2. **Fragile LLM-driven handoffs:** Relying on an evaluator LLM to remember to notify an executor inbox drops retries, loses structured failure pointers, or loops unboundedly when verdicts are malformed.

**Solution: Triage-Routed Dual Lane.** Every incoming issue or repo message triaged by `ailang-triage` / `ailang-core-triage` emits an explicit lane recommendation (`RECOMMEND: single-episode | sprint-pipeline`):

| Lane | Workload Shape | Execution Path | Delivery |
|---|---|---|---|
| **Fast Single-Agent Lane** | Small bugs, doc fixes, targeted tests, single-PR refactors | Existing single-episode World schedule (low latency, low cost) | `delivery_mode: "auto_merge_on_green_ci"` |
| **Structured Sprint Pipeline Lane** | Complex features, architectural changes, multi-file invariants | Native 4-stage World Sprint Pipeline starting from a design doc | Auto-merge **only** on independent `PASS` + green CI; else draft + `user` inbox escalation |

---

## 2. 4-Stage Deterministic Pipeline & Bounded Eval Loopback

```
  [ailang-triage / ailang-core-triage]
         │
         ├── RECOMMEND: single-episode ──▶ Existing single-episode schedule
         │
         └── RECOMMEND: sprint-pipeline
                     │
                     ▼
        ┌─────────────────────────┐
        │  1. design-doc          │  Writes/links design_docs/planned/<slug>.md
        └────────────┬────────────┘
                     │
                     ▼
        ┌─────────────────────────┐
        │  Gate: Approval         │  human-approval (Surface/inbox) OR
        └────────────┬────────────┘  GitHub `design-approved` label
                     │
                     ▼
        ┌─────────────────────────┐
        │  2. sprint-plan         │  Writes sprint_<slug>.json + ACs on
        └────────────┬────────────┘  branch `world/sprint-<id>`
                     │
                     ▼
    ┌──▶┌─────────────────────────┐
    │   │  3. sprint-execute      │  Implements ACs on `world/sprint-<id>`
    │   │     (round R = 1..3)    │  (Cloud Run or local preset)
    │   └────────────┬────────────┘
    │                │ git bundle settled onto world/sprint-<id>
    │                ▼
    │   ┌─────────────────────────┐
    │   │  4. sprint-eval         │  Independent provider, read-only grants
    │   │     (round R = 1..3)    │  Emits world/sprint-eval-report/v1
    │   └─────┬──────────┬────────┘
    │         │          │
    │ FAIL &  │          ├── PASS (score >= threshold, tests/verify green)
    │ R < max │          │    ▶ Open/update PR (`auto_merge_on_green_ci`)
    └─────────┘          │    ▶ Move design doc `planned/ -> implemented/`
   Deterministic         │    ▶ Emit `settlement_outbox` summary
   re-dispatch           │
   w/ eval report        └── FAIL (R >= max_rounds) OR UNAVAILABLE
   injected into              ▶ Hard-block auto-merge; keep/downgrade PR to draft
   next episode               ▶ Post multi-round score summary to `user` inbox
   request                    ▶ Tag `needs-human-review`
```

### Stage Semantics
1. **`design-doc` → Approval Gate:** Produces (or binds an existing) `design_docs/planned/<slug>.md` with invariants, acceptance criteria, and scope. The pipeline pauses in `awaiting_approval` until either the operator clicks **Approve** in World Surface / replies to `ailang-messages` (`human-approval`), or the source GitHub issue/PR receives the `design-approved` label.
2. **`sprint-plan`:** Creates the shared feature branch `world/sprint-<id>` off the target base branch and commits `sprint_<slug>.json` (ordered milestones, file targets, explicit `AC-*` assertions, verification commands).
3. **`sprint-execute` (Round `1..max_rounds`):** Checks out `world/sprint-<id>`, implements the planned ACs, runs repo tests and `ailang verify` where applicable, and returns its verified git bundle for `ailang-worldd` to settle onto `world/sprint-<id>`.
4. **`sprint-eval` (Round `1..max_rounds`):** Runs on a **different AI provider** with **read-only grants** against the settled `world/sprint-<id>` HEAD, design doc, and `sprint_<slug>.json`. It emits a strict `world/sprint-eval-report/v1` artifact (`verdict`, `score`, `reasons`, `failing_acs`, file/function `pointers`).
   - **`PASS` (`score >= pass_threshold`, default `70`, checks green):** Control plane opens/updates the PR with `auto_merge_on_green_ci`, moves the design doc from `design_docs/planned/` to `design_docs/implemented/`, and emits a `settlement_outbox` summary.
   - **`FAIL` (`round < max_rounds`, default `3`):** `ailang-worldd` **deterministically** increments `round` and dispatches `sprint-execute` on the **same** `world/sprint-<id>` branch, injecting the structured eval report (`reasons`, `failing_acs`, file/function pointers, round counter) directly into the next episode's request payload — never relying on the evaluator LLM to message anyone.
   - **`FAIL` (`round >= max_rounds`) or `UNAVAILABLE` (evaluator crash, timeout, or invalid JSON):** Control plane hard-blocks auto-merge, keeps or downgrades the PR to draft (`auto_draft_pr`), and posts the full multi-round score progression and failure pointers to the `user` inbox tagged `needs-human-review`.

---

## 3. AILANG-First Law Surface (Z3-Verified)

Per Studio standing rules, all pipeline state transitions, termination bounds, auto-merge gating, and provider-independence checks live in a pure Z3-verified AILANG module **`host/assistantail/sprint_pipeline.ail`** (co-verified alongside `host/assistantail/policy.ail` and drift-tested via `host/sketchtest`).

```ailang
module assistantail/sprint_pipeline

export func pipelineNextStage(
  stage: string,         -- "design_doc" | "approval_gate" | "sprint_plan" | "sprint_execute" | "sprint_eval"
  outcome: string,       -- "ok" | "approved" | "failed" | "rejected"
  verdictKind: string,   -- "PASS" | "FAIL" | "UNAVAILABLE" | ""
  score: int,            -- 0..100 (eval score; ignored outside sprint_eval)
  passThreshold: int,    -- default 70, enforced >= 70
  round: int,            -- 1..maxRounds
  maxRounds: int         -- bounded 1..3 (default 3)
) -> string ! {}
requires { round >= 1 && maxRounds >= 1 && maxRounds <= 3 && passThreshold >= 70 && passThreshold <= 100 }
ensures {
  -- 1. Fail-closed auto-merge: NEVER auto-merge on FAIL, UNAVAILABLE, sub-threshold, or non-ok outcome
  (result == "deliver_auto_merge") => (
    stage == "sprint_eval" && outcome == "ok" && verdictKind == "PASS" && score >= passThreshold && score >= 70
  )
}
ensures {
  -- 2. Bounded loopback: retry_execute ONLY from sprint_eval on FAIL strictly below maxRounds
  (result == "retry_execute") => (
    stage == "sprint_eval" && outcome == "ok" && verdictKind == "FAIL" && round < maxRounds
  )
}
ensures {
  -- 3. Exhausted retries or UNAVAILABLE always escalate to human review
  (stage == "sprint_eval" && (verdictKind == "UNAVAILABLE" || (verdictKind == "FAIL" && round >= maxRounds))) => (
    result == "escalate_human_review"
  )
}
```

### Verified Law Table

| Function (`host/assistantail/sprint_pipeline.ail`) | Z3 Contract / Invariant Proved |
|---|---|
| `pipelineNextStage(...) -> NextAction` | Returns one of `await_approval`, `dispatch_plan`, `dispatch_execute`, `dispatch_eval`, `retry_execute`, `deliver_auto_merge`, `escalate_human_review`. Proves fail-closed auto-merge and stage monotonicity (only `sprint_eval -> retry_execute` steps backward). |
| `pipelineNextRound(action, round, maxRounds) -> int` | Proves termination: `action == "retry_execute"` implies `result == round + 1 && result <= maxRounds`; all other actions leave `round` unchanged (`result == round`). |
| `pipelineStageRank(stage) -> int` | Maps stages to `0..4`; proves every non-retry transition strictly increases rank (`rank(next) > rank(stage)`). |
| `pipelineProviderIndependent(execAgent, evalAgent) -> bool` | Reuses `agentProviderBucket` (`policy.ail`); proves `exec` and `eval` belong to distinct provider buckets (`codex` vs `agy` vs `claude`) whenever distinct buckets are configured. |
| `pipelineEvalPasses(verdict, score, threshold, checksGreen) -> bool` | Proves `result == true` iff `verdict == "PASS" && score >= threshold && score >= 70 && checksGreen`. |

### Thin Go Host Adapter Boundary
Go code owns strictly persistence, artifact I/O, and dispatch — **zero** duplicated state-machine branching:
- **`host/schedule/pipeline_store.go` (backed by `world.db` via `host/store`):** Single-writer CRUD for `PipelineRecord` and per-round `PipelineRoundRecord` rows, plus crash-safe resumption on daemon restart.
- **`host/daemon/pipeline.go`:** Consumes `assistantail.PipelineNextStage(...)` on stage completion, handles artifact handoff (`design_doc_path`, `sprint_json_path`, `eval_report_path`, `branch_name`), injects eval feedback into next-round episode requests, manages branch push / PR delivery / `planned/ -> implemented/` move, and emits `settlement_outbox` + Story events.

---

## 4. Data Contracts & Artifact Handoff

### 4.1 `PipelineRecord` (`world/sprint-pipeline/v1` in `world.db`)
```json
{
  "schema": "world/sprint-pipeline/v1",
  "pipeline_id": "sp-20261229-ailang-3142",
  "repo": "sunholo-data/ailang",
  "issue_ref": "#3142",
  "base_branch": "dev",
  "branch_name": "world/sprint-sp-20261229-ailang-3142",
  "stage": "sprint_eval",
  "status": "running",
  "round": 2,
  "max_rounds": 3,
  "pass_threshold": 70,
  "artifacts": {
    "design_doc_path": "design_docs/planned/v1_9_0/stream-backpressure.md",
    "sprint_json_path": "design_docs/planned/v1_9_0/sprint_stream-backpressure.json",
    "eval_report_path": "gs://ailang-multivac-ailang-artifacts/world-episodes/ep-eval-r2/eval_report.json"
  },
  "exec_provider": "codex",
  "eval_provider": "agy",
  "pr_number": 3188,
  "total_cost_usd": 0.42,
  "rounds": [
    { "round": 1, "exec_episode_id": "ep-exec-r1", "eval_episode_id": "ep-eval-r1", "verdict": "FAIL", "score": 58, "cost_usd": 0.21 },
    { "round": 2, "exec_episode_id": "ep-exec-r2", "eval_episode_id": "ep-eval-r2", "verdict": "PASS", "score": 88, "cost_usd": 0.21 }
  ]
}
```

### 4.2 `world/sprint-eval-report/v1` (Structured Eval Verdict & Loopback Payload)
```json
{
  "schema": "world/sprint-eval-report/v1",
  "pipeline_id": "sp-20261229-ailang-3142",
  "round": 1,
  "verdict": "FAIL",
  "score": 58,
  "checks_green": false,
  "reasons": ["Backpressure watermark drops final chunk on EOF"],
  "failing_acs": ["AC-3: flush buffered frames before closing channel"],
  "pointers": [
    { "file": "internal/stream/buffer.go", "symbol": "FlushOnEOF", "note": "returns early when pending < lowWater" }
  ]
}
```
If `sprint-eval` exits non-zero, times out, or emits missing/malformed JSON, `host/daemon/pipeline.go` coerces `verdictKind = "UNAVAILABLE"` and feeds it directly into `pipelineNextStage`, guaranteeing `escalate_human_review`. On `retry_execute`, the control plane renders the verified `eval_report` JSON into a bounded `## Eval Feedback (Round R of M)` block appended to `sprint-execute`'s `task_md` (both `world/cloud-episode-request/v1` and local worktree launches) targeting the exact `HEAD` SHA of `world/sprint-<id>`.

---

## 5. Cross-Provider Independent Judging & Cloud Run Reuse

The pipeline reuses World's existing Cloud Run and scheduler control plane without duplicating execution infrastructure:

- **Cloud Run Executors (`#1254`–`#1265`):** Every stage runs as a standard World episode via `host/cloudrunner` (GCS request/result/bundle exchange, zero push creds or DB access in containers) or local Studio preset fallback.
- **Dynamic Headroom Routing (`#1264`):** `sprint-execute` picks the best candidate preset using existing `cloud_first_headroom` (`headroomCandidateBeats`). `sprint-eval` runs the same selector over the **filtered** candidate pool where `pipelineProviderIndependent(execAgent, candAgent) == true`:
  - Example: Codex (`gpt-6.2-sol`) executes `sprint-execute` → Agy (`gemini-4-neon-high`) or Claude evaluates `sprint-eval` (or vice-versa depending on live provider headroom).
- **Read-Only Evaluator Grants:** `sprint-eval` uses a read-only exec profile (`AILANG_CHILD_GIT_CREDENTIALS=read`, zero write/push grants, no PR mutation authority); it can only inspect the diff, run read-only verification commands, and write `eval_report.json`.
- **Concurrency & Cost Guardrails (`#1260`, `#1264`):** Pipeline stages respect per-job `job_max_concurrent` serialization, provider pace-line quotas (`providerQuotaAllows`), and rolling `max_cost_usd` window caps (accumulating `estimateCloudRunCostMicroUSD` + provider cost into `PipelineRecord.total_cost_usd`). If `total_cost_usd` breaches the pipeline's configured cost cap, the next stage is blocked and escalated rather than spending unbounded retries.

---

## 6. UX & Observability Integration (Heads, Schedules, Story)

Instead of cluttering the UI with 5–8 disconnected episode rows, a pipeline projects as **one unified thread/card** across **Heads**, **Schedules (`/surface#schedules`)**, and **Story (`w-activity-story.md`, `#1262`)**:

```
Sprint #3142 · Stream Backpressure (sunholo-data/ailang)           [$0.42 · PR #3188]
  [Design ✓] → [Plan ✓] → [Exec R2 ✓] → [Eval 88/100 ✓]
  Codex executed (2 rounds) · Agy evaluated (58 → 88) · Auto-merged on green CI
  [design doc]  [eval R1→R2]  [PR #3188 ✓]  [Zoom into Timeline →]
```

- **Schedules & Heads:** Active pipelines render a single row/head with live stage progress badges (`Design ✓ → Plan ✓ → Exec R2 → Eval 88/100 ✓`), active provider pair (`Codex / Agy`), and cumulative Cloud Run + model cost across all rounds. Awaiting-approval pipelines expose a 1-click **Approve Design** action inline.
- **Story (`w-activity-story.md`):** `clusterStoryKey` binds all episodes carrying the same `pipeline_id` into one Story Chapter (`world/story-chapter/v1`) with expandable per-stage/per-round beats (`Exec R1` → `Eval 58/100 FAIL` → `Exec R2` → `Eval 88/100 PASS` → `PR Auto-Merged`) and `Zoom into Timeline →` / `ailang-worldd why` deep links.

---

## 7. Verification Strategy & Failure Modes

- **Z3 Formal Verification:** `ailang verify host/assistantail/sprint_pipeline.ail` must prove all `requires`/`ensures` contracts (termination, fail-closed auto-merge, stage monotonicity, provider independence) with zero unverified obligations.
- **AILANG + Go Drift Parity:** `ailang test host/assistantail/sprint_pipeline.ail` plus `host/assistantail/sprint_pipeline_drift_test.go` using `host/sketchtest` to replay every inline law table row against the Go wrapper.
- **Daemon Integration Tests (`host/daemon/pipeline_test.go`):**
  1. Happy path: `design-doc` → `design-approved` gate → `sprint-plan` → `sprint-execute` (R1) → `sprint-eval` (`PASS`, 88) → PR auto-merge + `planned/ -> implemented/` move + `settlement_outbox`.
  2. Bounded loopback: `sprint-eval` R1 `FAIL` (58) → deterministic `sprint-execute` R2 on same `world/sprint-<id>` branch with injected `eval_report` → `sprint-eval` R2 `PASS` (84) → delivery.
  3. Exhaustion & `UNAVAILABLE`: R3 `FAIL` and crashed/malformed evaluator each hard-block auto-merge, downgrade PR to draft, and send a `needs-human-review` summary with full score progression to `user` inbox.
  4. Restart recovery: daemon restarts mid-`sprint_execute` or mid-`approval_gate` and resumes cleanly from `world.db` without duplicate Cloud Run dispatch.

| Failure Mode | Deterministic Guardrail |
|---|---|
| Evaluator crashes, times out, or emits invalid JSON | Coerced to `verdictKind = "UNAVAILABLE"` → `escalate_human_review`; PR kept/downgraded to draft; auto-merge hard-blocked. |
| Infinite eval-execute loop | Z3-proved `round < maxRounds` with `maxRounds <= 3` and `nextRound == round + 1`. |
| Same provider grades its own code | `pipelineProviderIndependent` rejects same-bucket evaluator; if no alternate provider has headroom, stage waits or escalates rather than self-grading. |
| Pipeline exceeds budget across rounds | Checked against `max_cost_usd` before every stage dispatch; pauses and notifies `user` inbox on breach. |
| Stale base branch during multi-round loopback | `sprint-execute` R2+ always runs on settled `world/sprint-<id>` HEAD (`#1265` base-commit fetch ensures clean unbundle). |

---

## 8. Phased Delivery Plan (M1–M4)

- **M1 — Verified State Machine & Store:** Author `host/assistantail/sprint_pipeline.ail` with Z3 contracts + Go `sketchtest` drift tests; add `PipelineRecord` / `PipelineRoundRecord` SQLite tables in `host/store` + thin manager in `host/schedule/pipeline_store.go`.
- **M2 — Daemon Stage Runner & Loopback:** Implement `host/daemon/pipeline.go` driving `design-doc` → approval gate → `sprint-plan` → `sprint-execute` → `sprint-eval` with deterministic same-branch (`world/sprint-<id>`) feedback injection, cross-provider read-only evaluator selection, and full Cloud Run (`#1254`–`#1265`) + local preset reuse.
- **M3 — Triage Handoff & Delivery Settlement:** Wire `RECOMMEND: single-episode | sprint-pipeline` intake from `ailang-triage` / `ailang-core-triage`, implement `design_docs/planned/ -> implemented/` promotion on `PASS`, and wire `needs-human-review` multi-round progression summaries to `user` inbox via `settlement_outbox`.
- **M4 — Unified Surface UX (Schedules, Heads, Story):** Render single-card pipeline rows with stage badges (`Design ✓ → Plan ✓ → Exec R2 → Eval 88/100 ✓`), inline Approve Design button, per-pipeline Cloud Run + model cost rollup, and Story Chapter clustering (`w-activity-story.md`).

---

## 9. Open Decisions for Mark

1. **D1 — Auto-start after `design-approved` label vs. explicit World Surface click:**
   - **A (Recommended):** Accept **either** GitHub `design-approved` label on the linked issue/PR **or** 1-click Approve in World Surface / `ailang-messages` (both recorded as `world/intent-event/v1` provenance).
   - **B:** Require World Surface Passkey/click approval only.
2. **D2 — Per-pipeline cost cap default:**
   - **A (Recommended):** Default `$2.50` per pipeline across all stages and up to 3 rounds (overridable per schedule/repo), in addition to existing schedule-window `max_cost_usd`.
   - **B:** Rely solely on existing schedule daily/weekly `max_cost_usd` caps.
3. **D3 — Evaluator fallback when only one provider has remaining quota:**
   - **A (Recommended):** Defer `sprint-eval` until an independent provider regains headroom (strict generator != evaluator invariant; zero self-grading).
   - **B:** Allow same-provider evaluation with a different model tier after a 6-hour wait, forcing draft PR (`needs-human-review`).
