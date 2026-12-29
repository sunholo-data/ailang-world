# w-cloud-run-executors — Coordinate Cloud Run Job Executors from AILANG World

**Status**: DRAFT r1 (2026-12-29). Three decisions are OPEN for Mark (§6).

**Base:** `ailang-world` `dev` `81f5df56` (`AILANG v1.8.0`).

**Clauses:** Confinement (single-writer ledger, zero DB or push credentials in child containers), Authority (standing allowance covers runner target via `preset_sha256`), and Unified Surface (Cloud Run episodes appear identically in `/surface#schedules`, Harm Grading, and Delivery).

---

## 1. Why (Measured Backpressure, 2026-12-29)

1. **Mac Studio CPU/RAM contention stalls scheduled missions:**
   - On 2026-12-29 at 10:08 local, Mac Studio load spiked to **79.14** (and sat at **26.90** at 11:16 with **0 World schedules running**) due to concurrent MLX GPU runs (`qwen4_grpo_mlx`), PLE harness replays, and interactive Claude benchmark suites sharing the same host.
   - That contention caused pre-mint launch timeouts that auto-paused `ailang-backlog`, `aipla-ux`, and `twilightgame-mission`, and timed out `ailang-worldd`'s 15-profile startup probe during `service upgrade`.
2. **Queue depth outstrips single-host execution:**
   - `sunholo-data/ailang` alone had **76 open issues** and **52 open PRs** on 2026-12-29.
   - Meanwhile, `ailang-multivac` already operates isolated `linux/amd64` Cloud Run v2 Jobs with Go/Codex/Agy/Claude/Pi images and read-only child git credentials (`child_git.tf`), but those jobs currently run outside World's scheduler, provider pace-line gate, harm grader, and hands-free auto-merge pipeline.
3. **Clear split of workloads:**
   - **Mac Studio (local runner):** GPU/MLX fine-tuning, PLE local harness runs, local filesystem/desktop tools, and interactive sessions.
   - **Cloud Run Jobs (`cloud_run` runner):** Stateless repo missions (`ailang-backlog`, `ailang-v1`, `ailang-triage`, `docs-mission`, `ailang-motoko`, `aipla-ux`, `twilightgame-mission`) that can safely fan out 5–10 parallel runs with zero Studio contention.

---

## 2. Core Security & Architecture Invariant: No Shared DB for Executors

Ephemeral Cloud Run Job executions **must never** open `world.db`, `credentials.db`, or a shared cloud database directly, and **must never** hold repo push credentials:

- **`ailang-worldd` remains the sole writer** to `world.db` and `credentials.db` (whether hosted on Studio in M1/M2 or later on Cloud Run + Cloud SQL in M3).
- **Zero push credentials in containers:** Reuses `ailang-multivac/terraform/child_git.tf` (`AILANG_CHILD_GIT_CREDENTIALS=none|read`, read-only GitHub App `5553522`). Containers produce a verified `git bundle` + signed receipt manifest; the World control plane inspects guardrails and pushes the branch / opens the PR / arms `auto_merge_on_green_ci`.
- **Standing allowance binds the runner:** The `runner` block lives inside the preset JSON and is covered by `preset_sha256`, so changing a preset from `local` to `cloud_run` (or changing its GCP project/job/bucket) requires an explicit human Passkey re-grant.

---

## 3. Architecture Overview

```
┌──────────────────────────────────────────────────────────────────────┐
│  AILANG World Control Plane (ailang-worldd — sole world.db writer)   │
│                                                                      │
│  1. Scheduler + AILANG Policy (assistantail/policy.ail, Z3-verified) │
│     - Checks standing allowance, daily/weekly caps, AI provider      │
│       pace line (20%/day), and selects preset (primary -> fallback)  │
│  2. host/cloudrunner (thin GCP adapter)                              │
│     - Writes signed request.json to GCS                              │
│     - Triggers Cloud Run v2 Job execution (env: WORLD_EPISODE_URI)   │
│  3. Settlement & Delivery (unchanged)                                │
│     - Polls/receives completion -> verifies result.json + bundle     │
│     - Ingests receipts into world.db -> Harm Grade (H0..H3)          │
│     - Checks delivery_guardrails -> pushes branch -> PR + auto-merge │
└───────────────┬──────────────────────────────────────▲───────────────┘
                │ GCS request.json + Run v2 API        │ GCS result.json
                ▼                                      │ + diff.bundle
┌──────────────────────────────────────────────────────────────────────┐
│  Existing ailang-multivac Cloud Run v2 Jobs (linux/amd64)            │
│  - ailang-agent-executor-codex-go                                    │
│  - ailang-agent-executor-agy-go                                      │
│  - ailang-agent-executor-go / -pi-go / -motoko                       │
│                                                                      │
│  Runs: ailang-worldd episode run-remote --request "$WORLD_EPISODE_URI"│
│  - Clones pinned base_sha using read-only child git cred             │
│  - Runs confined agent + local exec profile inside container         │
│  - Writes signed receipts + git bundle to GCS (no world.db, no push) │
└──────────────────────────────────────────────────────────────────────┘
```

### 3.1 Preset Schema Extension (`world/preset/v1`)

Optional `runner` block (omitted or `kind: "local"` preserves current behavior identically):

```json
{
  "runner": {
    "kind": "cloud_run",
    "project": "ailang-multivac",
    "region": "europe-west1",
    "job": "ailang-agent-executor-codex-go",
    "gcs_bucket": "ailang-multivac-ailang-artifacts",
    "timeout_s": 3600,
    "max_concurrent": 4
  }
}
```

### 3.2 Wire Contracts (GCS Artifact Exchange)

- **Request:** `gs://<bucket>/world-episodes/<episode_id>/request.json` (`schema: "world/cloud-episode-request/v1"`)
  - `episode_id`, `schedule_id`, `preset_name`, `preset_sha256`
  - `repo_url`, `base_branch`, `base_sha`, `target_branch`
  - `agent`, `model`, `task_md`, `exec_profile_json`, `grants`, `deadline_unix`
  - `result_uri` (`gs://<bucket>/world-episodes/<episode_id>/result.json`)
  - `hmac_sha256` (or Ed25519 signature) minted by the control plane
- **Result:** `gs://<bucket>/world-episodes/<episode_id>/result.json` (`schema: "world/cloud-episode-result/v1"`)
  - `episode_id`, `execution_name`, `started_at`, `finished_at`, `exit_code`, `outcome`
  - `base_sha`, `head_sha`, `bundle_uri`, `bundle_sha256`, `changed_files`, `diff_lines`
  - `receipts_uri` (signed JSONL effect ledger for ingestion into `world.db`)
  - `summary_md`, `failure_line`

### 3.3 AILANG-First Logic Placement

Per the Studio AILANG-First rule, pure decision logic belongs in AILANG with Z3 contracts rather than Go:

- `host/assistantail/policy.ail`:
  - `selectRunnerKind(presetRunnerKind, localLoadPct, cloudEnabled) -> string`
  - `cloudConcurrencyAllows(activeCloud, maxCloud) -> bool`
  - `validateCloudResultBounds(changedFiles, diffLines, maxFiles, maxLines, bundleMatch) -> string`
- Go (`host/cloudrunner/`) stays strictly the thin I/O adapter for GCS upload/download, Cloud Run Jobs v2 REST calls, and `git bundle unbundle`.

---

## 4. Phased Milestones

### M1 — Control-Plane Cloud Run Dispatcher & Schedule Integration (~2–3 days)
- Extend preset schema with optional `runner` block (included in `preset_sha256` digest).
- Add pure AILANG runner admission/concurrency predicates in `host/assistantail/policy.ail` + Z3 verification.
- Implement `host/cloudrunner/` (GCP Cloud Run Jobs v2 `executions.create` + status poll + GCS request/result store, injected via `toolprobe` / Google ADC or 1Password service account).
- Wire `cloud_run` dispatch into `host/daemon/surface_schedules.go` alongside existing local launch (sharing standing allowances, provider pace-line gate, fallback presets, and circuit breaker).
- Show a crisp `cloud` badge on `/surface#schedules` rows and link to the Cloud Run execution ID in `Details ▾`.

### M2 — In-Container `ailang-worldd episode run-remote` & Receipt Settlement (~2–3 days)
- Add `ailang-worldd episode run-remote --request <gs://...>` subcommand (builds cleanly for `linux/amd64`).
- Ship `ailang-worldd` (`linux/amd64`) into `ailang-multivac` executor images (`Dockerfile.agent-codex-go`, `Dockerfile.agent-agy-go`, `Dockerfile.agent-go`).
- On completion, control plane downloads `result.json` + `diff.bundle`, verifies `bundle_sha256` and `base_sha`, ingests receipts into `world.db`, grades harm (`H0`–`H3`), applies `delivery_guardrails`, pushes the branch, opens the PR, and arms `auto_merge_on_green_ci`.
- Pilot on `ailang-backlog`, `ailang-v1`, `ailang-triage`, and `docs-mission` (leaving Studio presets as local fallback if GCP is unreachable).

### M3 (Optional Later) — 24/7 Cloud Control Plane
- Extract `host/store` behind a storage interface and add a Cloud SQL (Postgres) backend (or Litestream-replicated SQLite on GCS) so `ailang-worldd` itself can run as a single-instance Cloud Run Service (`max_instances = 1`).
- Mac Studio registers as a local runner (matching `eval-rig` in `~/.ailang/config.yaml`) exclusively for GPU/MLX/PLE workloads.
- Even in M3, Cloud Run Job executors **never** connect directly to the database — the GCS/API boundary from M1/M2 stays unchanged.

---

## 5. Failure Modes & Guardrails

| Failure Mode | Handling |
|---|---|
| Cloud Run Job OOM or timeout | Poller observes terminal failed execution → records `failure_line`, grades harm (`H0`), does not push, lets scheduler retry/failover on next tick |
| Duplicate execution / race | Episode ID is idempotency key on GCS prefix & Cloud Run execution; control plane tracks active `execution_name` on schedule state |
| Credential leakage in container | Container receives read-only git cred only (`child_git.tf`), zero `world.db` access, zero `AILANG_REGISTRY_API_KEY`, zero push token |
| Provider quota exhaustion across parallel Cloud Run jobs | Control plane runs pre-flight `providerQuotaAllows` before each dispatch AND enforces per-preset `max_concurrent` |
| GCP unreachable from Studio | Preset `fallback_presets` can fall back to local Studio preset (or defer with non-punitive `blocked: cloud_dispatch`) |

---

## 6. Open Decisions for Mark

- **D1 — Git push authority:**
  - **(A — Recommended)** Cloud Run Job produces a verified `git bundle` in GCS; World control plane validates guardrails and pushes the branch (zero push creds in Cloud Run; matches `child_git.tf`).
  - **(B)** Cloud Run Job pushes `world/sched-*` branch directly using a branch-scoped token.
- **D2 — Completion signal:**
  - **(A — Recommended for M1)** Control plane polls Cloud Run Jobs v2 execution status every 30s (zero new GCP infra; works behind NAT on Mac Studio). Add Pub/Sub push in M2/M3.
  - **(B)** Pub/Sub subscription from M1.
- **D3 — First pilot schedules:**
  - **(A — Recommended)** `ailang-backlog`, `ailang-v1`, `ailang-triage`, `docs-mission` (highest backpressure on `sunholo-data/ailang`, pure Go/AILANG repos, matches existing `ailang-agent-executor-*-go` images).
  - **(B)** Start with a single schedule (`ailang-backlog`) first.
