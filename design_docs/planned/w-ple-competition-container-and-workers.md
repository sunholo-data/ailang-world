# w-ple-competition-container-and-workers — Bundling World into the Kaggle PLE submission container, remote taskbridge execution, and unattended `package:<dir>` workers — r0

**Status:** r0 — drafted 2026-12-08 for Mark's review and queue placement.
**Authority:** Mark, attended 2026-12-08 (`ple-harness` session: *"sure we can bundle world - I thought it was helping our performance as the harness was using its tools to help self correct etc? if it needs support we can add that to the world roadmap"* / *"yes please write it up for world so we can support this submission"*).
**Companions:**
- `planned/w-external-harness-long-horizon.md` (row 290, ruled D-WORLD-144)
- `planned/w-package-scoped-grants.md` (row 291, `Workspace.Write@package:<dir>` and `Workspace.Delete@package:<dir>`)
- `sunholo-data/ple-harness` (`ple_harness/*.ail`, `docs/RESULTS.md` Runs 1–12)
**Base:** `ailang-world` `dev` at `cb5e3ae3` (`cb5e3ae39cc437bc637bc486effed8169439e7a0`); every `file:line` below was read at `cb5e3ae3`.

## §1 Why

`ple-harness` — our Z3-verified long-horizon engineering harness written in AILANG and confined by AILANG World (row 290) — has completed 12 real multi-discipline episodes on Physical-Engineering's Last Exam (`PLE-Bench`, `arXiv:2610.30537`). Where the AILANG arm completes its `Design → Verify` Z3 contract gate, it outperforms the paired Python control by **+34.6% on Structural** (`seismic-diaphragm-shear`: `0.176` vs `0.131`) and **+35.8% on Civil** (`frame-extension-method`: `0.2933` vs `0.2159`) at $0 flat-rate model spend, with every read, write, check, Z3 proof and Python emitter execution recorded in World's provenance log (`world/task-outcome/v1`).

We are preparing `ple-harness` for the **Kaggle / Google Cloud Physical-Engineering's Last Exam competition** (Stage 1 deadline **2027-01-05**, $400K prize pool; Stage 2 evaluates the top 100 containers across 56 hidden engineering tasks on Google-sponsored tokens). Rather than bypassing World inside the submission container via `--backend local`, Mark chose to **bundle `ailang-worldd` inside `/opt/harness`** so the competition submission runs the exact same World-brokered, capability-budgeted, self-correcting architecture as our Mac Studio development runs — and so the Stage 1 Kaggle Writeup can report full World transition provenance, budget telemetry and outcome records across all 29 public dev tasks.

Bundling World into PLE's split-container evaluator — and unlocking parallel `package:<dir>` workers and active World-assisted self-correction on both Mac Studio and container runs — exposes four concrete gaps at `cb5e3ae3`.

## §2 Measured facts (2026-12-08, base `cb5e3ae3`)

| # | Fact | Evidence |
|---|---|---|
| F1 | PLE competition submissions run inside an unprivileged `serve` container (`debian:bookworm`, `linux/amd64`, `uid 1000`, read-only rootfs, 2 vCPUs, 4 GiB RAM, 1 GiB `/tmp`, 1 GiB `$HOME`, `/opt/harness` up to 2 GiB packed / 8 GiB unpacked, no `/dev/tty`, egress locked to an HTTP proxy forwarding only model API traffic) | `google-research/ple` `kit/README.md`, `docs/rules.md`, `docs/protocol.md` |
| F2 | In PLE competition evaluation, the task files (`environment/`), the task Python toolchain (`.venv` with `openpyxl`, `ezdxf`, `scipy`, `ifcopenshell`, FreeCAD), the deliverables directory (`output/`) and 12 Expert-Authored Archipelago MCP servers (`localhost:<port>`) live in a **separate `task` container**, reachable from `serve` only over a WebSocket `taskbridge` (`exec`, base64 `read_file`/`write_file` up to 10 MB, `http`, `done`, `cancel`) | `google-research/ple` `docs/protocol.md` |
| F3 | Every `session new` / `episode start` mint requires either an interactive `/dev/tty` `y/N` confirmation (`env.openTerminal()`, `MUT-FENCE-BYPASS`) or a pre-signed SSHSIG `StandingAllowance` binding canonical host-specific absolute paths (`world_db`, `credentials_db`, `workspace_root`, `repos`) and a 10-draws/day cap (`AllowanceMaxPerDay = 10`) | `cmd/ailang-worldd/session_new.go:13-30,77-81`; `host/approval/allowance.go:39-44,54-70` |
| F4 | `Workspace.Exec` (`ExecHandler.Execute`) unconditionally requires Node.js plus `@anthropic-ai/sandbox-runtime` (`srt`), and on `GOOS == "linux"` requires an archived `SeccompDir` (`exec_settings.go:107-112`) and `bwrap` user/mount namespaces (`exec_settings.go:63-71`) — unavailable inside an unprivileged read-only Docker container without nested userns/mount privileges | `host/broker/handlers_exec.go:310-319,345-360,374-376`; `host/broker/exec_settings.go:107-112` |
| F5 | By contrast, World's AILANG file and toolchain handlers (`ailang-read`, `ailang-write`, `ailang-edit`, `ailang-delete`, `ailang-check`, `ailang-verify`, `ailang-run`) execute the pinned `ailang policy-tool` / `ailang run --policy` binary directly via `runBounded` with `os.Root` (`internal/fileguard`) confinement — pure Go, zero Node/`bwrap`/namespace requirements | `host/broker/handlers_ailang.go:697-710,741-744`; `planned/w-package-scoped-grants.md` V07, V27 |
| F6 | Row 184 already computes and returns `worktree_delta` (`changes[{path, op, size, sha256}]`, `total`, `truncated`, `basis`) directly in the JSON handler output of `workspace-exec`, `ailang-check`, `ailang-cli` and `ailang-run` (`finish: false` in `se_tools/{exec,run}.ail`) | `host/broker/worktree_delta.go:80-102`; `host/broker/handlers_exec.go:411`; `host/broker/handlers_ailang.go:553-555,576-580,761`; `packages/se-tools/se_tools/exec.ail:332`; `packages/se-tools/se_tools/run.ail:388` |
| F7 | Row 276 (`#855`) already added `allow_missing` to `se_tools/list.ail`, but a live store created before `#855` refuses `allow_missing` until `se-tools` transitions are republished into that store (observed 2026-12-07 on `ple-seismic-diaphragm-shear-20261207t151818-97b7ea`) | `packages/se-tools/se_tools/list.ail:72-85`; `ple-harness/ple_harness/backend.ail:103-106` |
| F8 | Row 291 (`w-package-scoped-grants`) adds `Workspace.Write@package:<dir>` and `Workspace.Delete@package:<dir>` by re-rooting `policy-tool` at `<dir>`, yet `ple-harness`'s multi-package split rule (`orchestrate.ail` / `workers.ail:132-160`) **fired with `acted: 0`** on 3-plant Mechanical Run 12 (`CUP`/`ANNEX`/`LAB`) because a running lead credential holding `Workspace.Write@worktree` has no unattended API to mint strictly attenuated `package:work/packages/p1..pN` child credentials mid-episode | `planned/w-package-scoped-grants.md` §3.1; `ple-harness` Run 12 `record.json` (`episode ple-heat-rejection-life-cycl-20261208t161843-703cf0`, entries `7985..8171`, `decisions: [{"rule":"split","fired":1,"acted":0}]`) |
| F9 | Across 12 real PLE episodes (up to `242` World entries and `69` min wall clock per run), `workspace-exec` 9 s and `ailang-run` 8 s caps never blocked a completed verified run (`Run 9 e08121`: `0.2933`, 16 Z3 contracts, `ailang-run` max `2.1 s`, `workspace-exec` max `8.4 s`), while `list_dir` / `lookFile` polling accounted for 15–35 extra round-trips (`~1.1 s` mean each) per run because the harness has no single read-only episode status tool | `ple-harness/docs/RESULTS.md` Runs 5–12; Run 12 `record.json` (`list_dir`: `n=15, mean_ms=1105`) |

## §3 The gaps

**G1 — `ailang-worldd` cannot bootstrap or run `Workspace.Exec` inside PLE's unprivileged `serve` container.**
Two blockers hit inside `/opt/harness` (F1, F3, F4):
1. **Bootstrap & allowance limits:** Every PLE task boots a fresh `serve` container with empty `/tmp` and `$HOME`, no `/dev/tty`, and a 29-task Stage 1 eval (or 56-task Stage 2 eval) exceeds `AllowanceMaxPerDay = 10` (F3) even on a single host.
2. **Outer-container sandbox:** `ExecHandler` hard-requires Node.js + `srt` + Linux `bwrap`/seccomp namespaces (F4), which fail inside an unprivileged read-only Docker container and would bloat `/opt/harness` with Node.js. On the Mac Studio, `srt` IS the confinement fence; inside PLE's locked-down `serve`/`task` container, Docker + PLE's egress proxy is ALREADY the OS/network fence, while World provides the capability budget, profile argv matching, protected-path check, `worktree_delta` accounting and provenance hash chain.

**G2 — World assumes a local POSIX worktree, whereas PLE's `task` environment lives across a WebSocket `taskbridge` (F2).**
Inside PLE competition runs:
- AILANG design authoring, `ailang-check`, `ailang-verify` (Z3) and `ailang-run` (`work/design.ail` → `work/design.json` + `work/checks.json`) can run locally inside `serve` (`/tmp/world-ws/<ep>`) using the bundled `ailang` + Z3 binaries (F5).
- However, reading raw `environment/*` files, executing task `.venv/bin/python` scripts (`work/emit.py`, `selfcheck/check.py`), writing final binary deliverables into `output/`, and calling Expert-Authored Archipelago MCP servers (`http` to task-local ports) must cross the evaluator's WebSocket `taskbridge` into the `task` container (F2). Without a World `taskbridge` adapter (or brokered `Task.*` / remote-workspace handlers), those calls either bypass World's transition log or require ad-hoc harness shims.

**G3 — No unattended strict-attenuation child mint (`session narrow`) for `package:<dir>` workers (F8).**
Row 291 gives World `Workspace.Write@package:<dir>`, and `ple-harness` already detects independent engineering subsystems (`CUP` / `ANNEX` / `LAB` in Run 12) and builds per-package plans (`work/packages/p1..pN/PLAN.md`). Yet a confined lead holding `Workspace.Write@worktree:5000` cannot spawn parallel World-confined workers because minting `Workspace.Write@package:work/packages/p1:500` requires `/dev/tty` (F3), and package names/counts are discovered mid-episode after `Plan` rather than fixed at preset-signing time.

**G4 — World's rich episode state is not exposed as a single self-correction MCP read tool (`world-status`, F6, F9).**
World already knows the episode's remaining per-effect budgets (`host/daemon/session_self.go:79-86`), every file mutated so far (`worktree_delta`), declared deliverable presence/hashes, and recent refusals/timeouts. Exposing a single read-only `world-status` MCP transition (`Workspace.Read@episode`) lets external harnesses inject authoritative World ground truth into every turn's state digest without spending dozens of `workspace-list` polling calls — and pairs with `ple-harness` consuming F6's existing inline `worktree_delta` on `workspace-exec` and `ailang-run`.

## §4 Design

### M1 — Ephemeral container mode (`serve --ephemeral-container` + `--exec-sandbox=outer-container`)

A dedicated, opt-in single-episode container lifecycle strictly refused on ordinary host checkouts unless an explicit container sentinel and loopback-only listener are present:

1. **Pre-baked read-only seed + `/tmp` state:** At Docker image build time (`/opt/harness`), `ailang-worldd init-seed --out /opt/harness/world-seed` pre-publishes the verified `se-tools` manifest (including `ailang-verify`, `allow_missing`, and `world-status`) into a template SQLite store. At per-task container startup (`serve.py`), a 50 ms copy into `/tmp/world/` boots `ailang-worldd serve --addr 127.0.0.1:<port> --ephemeral-container` within `< 500 ms` and `< 80 MiB` RSS.
2. **Guardrails against host misuse (preserving `MUT-FENCE-BYPASS` and `D-WORLD-96`):** `--ephemeral-container` and its unattended single-episode mint verb (`episode start --ephemeral-container`) **refuse to start** unless:
   - `GOOS == "linux"`, `--addr` is a canonical loopback IP (`127.0.0.1` or `[::1]`, matching `isLoopbackHost`),
   - root `/` is mounted read-only (`statvfs` `ST_RDONLY`) OR `/opt/harness/.ple-container-sentinel` matches the build digest, and
   - `--workspace-root` and `--db` lie under `/tmp/` (never under a persistent operator `$HOME` or Mac Studio store).
   On macOS and on any persistent Linux host store, `/dev/tty` and `D-WORLD-96` (`AllowanceMaxPerDay = 10`) remain completely unchanged.
3. **`--exec-sandbox=outer-container`:** Under `--ephemeral-container` only, `ExecHandler` may run matched `world/exec-profile/v1` commands directly through `runBounded` with `execHostEnv()` (`env -i`), argv digest verification (`verifyFileDigest`), `checkProtected` before/after checks, and `worktree_delta` — omitting Node.js/`srt`/`bwrap` because the outer read-only container + egress proxy already supplies OS/network isolation. `execResult.Sandbox.Runtime` records `"outer-container"` honestly (never claiming `"@anthropic-ai/sandbox-runtime"` or `ReadFence: true`).

### M2 — `taskbridge` remote workspace & task-MCP handler for split-container runs

Allow an episode in `--ephemeral-container` mode to bind `--taskbridge-ws ws://...` (or a local Unix domain socket Multiplexer held by `serve.py` over PLE's single evaluator WebSocket):

1. **Local `/tmp/world-ws/<ep>` for AILANG + Z3, remote `task` projection for Python & deliverables:**
   - `ailang-check`, `ailang-verify` (Z3) and `ailang-run` execute locally in `/tmp/world-ws/<ep>` at native sub-second speed (`F5`), where `ailang` and `z3` live inside `/opt/harness`.
   - Synced artefacts (`work/design.json`, `work/checks.json`, `work/register.csv`, `work/emit.py`, `selfcheck/check.py`) and raw reads/writes (`environment/*`, `output/*`) bridge seamlessly through the broker's `TaskBridge` transport (`read_file` / `write_file` base64 frames, capped at PLE's 10 MB frame limit).
2. **Brokered remote `workspace-exec` and `task-http`:**
   - `Workspace.Exec` (`command: "py"`) validates command ID and `MatchExecArgs` against the `ple.json` exec profile inside World as usual, then dispatches the normalized `argv` (`[".venv/bin/python", "<script>", ...]`) over `taskbridge` `exec` (`timeout_ms <= 9000`, or configurable up to 30,000 ms in container mode where `HandlerCap` permits), recording exit code, stdout/stderr digests and remote `worktree_delta` as a standard World transition entry.
   - A new optional transition `task-http` (`EffectTaskHTTP = "Task.HTTP"`, scope `"worktree"`, localhost ports declared from PLE's `start.mcp_servers`) brokers Expert-Authored Archipelago MCP calls (`Gitea`, `Plane`, `Nextcloud`, `Cal.com`, etc.) through `taskbridge` `http` so all 44 Expert-Authored tasks are equally budgeted and traced in World.

### M3 — Unattended strict-attenuation child mint (`POST /v1/session/narrow`) for `package:<dir>` workers

Enable row 291 (`w-package-scoped-grants`) for autonomous multi-package runs on **both** the Mac Studio and `/opt/harness` without weakening the attended mint fence:

1. **Pure attenuation law (`design_docs/sketches/narrow.ail`, Z3-verified + Go mirror in `sketch_laws_test.go`):**
   Given a live parent credential $C_p$ on episode $E$ with remaining budget $R_p(e, s)$ and expiry $T_p$, a `narrow` request producing child grants $G_c$ and expiry $T_c$ is admitted **iff**:
   - $T_c \le T_p$ (never outlives parent);
   - `profile` and `profile_digest` equal $C_p$'s verbatim;
   - Every child grant $(e, s_c, b_c) \in G_c$ has $b_c \ge 1$ and maps to a parent grant $(e, s_p)$ where either $s_c = s_p$ (for read/check/run: `worktree`, `episode`) or $(e \in \{\text{Workspace.Write}, \text{Workspace.Delete}\} \land s_p = \text{"worktree"} \land s_c = \text{"package:"}\Vert d)$ with valid package `<dir>` $d$ (§3.1 of row 291);
   - Pairwise sibling reservations on episode $E$ have disjoint package prefixes (no ancestor/descendant overlap `package:a` vs `package:a/b`, matching row 291's nested-package veto); and
   - **Conservation of budget (debit-at-narrow):** For each parent grant $(e, s_p)$, the requested child budget $b_c$ is **atomically debited/reserved** from $C_p$'s remaining budget at narrow time ($\sum b_c \le R_p(e, s_p)$), and unused budget may optionally return on explicit `POST /v1/session/revoke-child`. Thus $N$ workers can never collectively exceed the human-approved (or allowance-approved) episode budget by even 1 call.
2. **Auditability:** Every `narrow` and `revoke-child` records an explicit authority event in the episode journal naming `parent_credential_id`, `child_credential_id`, reserved `package:<dir>`, and carved budgets, visible in `episode report` and `why`.

### M4 — Read-only `world-status` MCP tool (`Workspace.Read@episode`) + live store manifest republish

1. **Republish `se-tools` on the Mac Studio store** so `allow_missing: true` on `workspace-list` (F7) is active live immediately.
2. **Add `world-status` (`se_tools/status.ail`, Z3-contracted `argKeyAllowed`, `Effect: Workspace.Read`, `Scope: "episode"`, `Cost: 1`):**
   Returns one compact JSON snapshot (< 4 KiB) for the caller's credential and episode:
   - `budgets`: remaining and spent counts per `(effect, scope)` for this credential;
   - `dirty_files`: current uncommitted/untracked worktree paths with byte size and `sha256` (reusing `snapshotWorktree` from `worktree_delta.go`);
   - `declared_outputs`: if the preset/episode declares `outputs` globs (e.g. `output/submission.zip`, manifest deliverables), which ones exist right now and whether any were modified since the last `Verify` entry;
   - `recent_anomalies`: counts of timeouts, non-zero exits, and policy refusals in the last $K$ entries.
3. **Harness integration (`ple-harness`):** `ple-harness` reads F6's existing `worktree_delta` directly from `workspace-exec` and `ailang-run` responses (flagging unexpected file deletions or un-emitted deliverables on the same turn) and calls `world-status` at stage gates instead of N separate `workspace-list` probes.

## §5 Acceptance criteria

- **AC1 (M1 — Container boot & host refusal):** Inside a `debian:bookworm` `linux/amd64` container (`--read-only --tmpfs /tmp:rw,size=1g --user 1000:1000 --cap-drop=ALL`), `ailang-worldd` boots from `/opt/harness/world-seed` in `< 500 ms`, mints one ephemeral episode, runs `ailang-write`, `ailang-check`, `ailang-verify` (Z3), `ailang-run` and `workspace-exec` (`--exec-sandbox=outer-container`), and writes a valid `world/task-outcome/v1` record. On macOS or on a writable rootfs without the container sentinel, `--ephemeral-container` refuses before opening any DB (`MUT-CONTAINER-FENCE-BYPASS` mutation test).
- **AC2 (M2 — Split-container `taskbridge`):** Against a mock PLE `taskbridge` WebSocket server implementing `protocol.md` (`exec`, `read_file`, `write_file`, `http`, `done`), an episode executes `ailang-verify` locally in `/tmp/world-ws/<ep>` and `workspace-exec` + `task-http` across the WebSocket; `episode report --json` accounts for every local and remote transition with sha256 digests.
- **AC3 (M3 — `session narrow` conservation & confinement):** A Z3-verified `narrow.ail` law and Go mirror prove zero privilege amplification and budget conservation ($\sum b_{\text{child}} + b_{\text{parent\_rem}} \le B_{\text{initial}}$). Two concurrent child credentials narrowed to `package:work/packages/p1` and `package:work/packages/p2` run `ple_harness/workers.ail` in parallel on `heat-rejection-life-cycle-cost`; each can write its own package, each is refused on its sibling's package (`ok: false`), and exhausting a child's carved budget never consumes the parent's remaining reserve.
- **AC4 (M4 — `world-status` & republish):** Live Mac Studio `workspace-list` accepts `allow_missing: true`; `world-status` returns remaining budgets, dirty files and declared output presence in one call, reducing `ple-harness` `workspace-list` calls per 60-min episode by $\ge 60\%$.

## §6 Risks

| Risk | Mitigation |
|---|---|
| `--ephemeral-container` could be invoked on an operator laptop/Studio to bypass `/dev/tty` | Hard multi-condition gate (`GOOS == "linux"` + loopback `--addr` + `ST_RDONLY` `/` or signed `/opt/harness` build sentinel + `/tmp/` store paths), pinned by `MUT-CONTAINER-FENCE-BYPASS` |
| `--exec-sandbox=outer-container` runs subprocesses without inner `bwrap` | Admitted only inside `--ephemeral-container`, where Docker (`--read-only`, `uid 1000`, egress proxy) is the outer OS/network sandbox; recorded honestly as `runtime: "outer-container"`, `read_fence: false` |
| Parallel `package:<dir>` workers race on budget or overlapping directories | Episode coordinator mutex (`host/coordinator/effectful.go:97-123`) serializes narrow + debit; pure law rejects ancestor/descendant `package:` overlaps |
| `serve` container 4 GiB RAM / 2 GiB packed budget | Static `ailang-worldd` (~40 MB) + `ailang` (~45 MB) + `z3` (~35 MB) + `ailang-parse` + `poppler-utils` total ~160 MB unpacked (< 8% of container limit; no Node.js or PyTorch needed) |

## §7 Decisions for Mark

- **D-PLE-1 — Queue M1–M4 on the World roadmap for the 2027-01-05 PLE submission?**
  - **A (recommended):** Queue in priority order **M4 → M3 → M1 → M2** (M4 and M3 immediately accelerate our Mac Studio `ple-harness` episodes and multi-plant tasks like `heat-rejection-life-cycle-cost`; M1 + M2 package the exact same World substrate into `/opt/harness` for Stage 1 `eval/run.py` before 2027-01-05).
  - **B:** Queue M3 + M4 for Mac Studio R&D only, and run `M1` local-only World sidecar inside `serve` while keeping `taskbridge` calls in `serve.py`.
- **D-PLE-2 — Child budget accounting in `session narrow` (M3)?**
  - **A (recommended):** Carve/debit from parent credential at `narrow` time, with unused balance reclaimable on `revoke-child` (strictly race-free conservation).
  - **B:** Shared dynamic pool capped by the parent credential's grant row.

## §8 Proposed queue row

> **w-ple-competition-container-and-workers** · clauses 3, 4, 5 · **WORLD CANNOT YET BOOT HEADLESS INSIDE PLE'S SPLIT SUBMISSION CONTAINER OR MINT ATTENUATED `package:<dir>` WORKER CREDENTIALS MID-EPISODE.** Supports bundling `ailang-worldd` into `/opt/harness` for the Kaggle Physical-Engineering's Last Exam competition (deadline 2027-01-05) and unlocking `ple-harness` parallel package workers (`F8`, Run 12 `703cf0`). M4 republishes `se-tools` (`allow_missing`) and adds read-only `world-status` (`Workspace.Read@episode`); M3 adds Z3-verified strict-attenuation `POST /v1/session/narrow` for `package:<dir>` child workers; M1 adds Linux-only `--ephemeral-container` + `--exec-sandbox=outer-container` (no `/dev/tty`, no `bwrap`/Node inside read-only Docker); M2 adds `taskbridge` remote workspace + `task-http` handlers for PLE's split `serve`/`task` containers. Design `planned/w-ple-competition-container-and-workers.md` r0.

## §9 Unknown

- Whether PLE's Stage 2 container runtime mounts `/` with `ST_RDONLY` in `statvfs` on GKE/Cloud Run gVisor (M1 tests both `ST_RDONLY` and the `/opt/harness` build-digest sentinel).
- Exact WebSocket round-trip latency of `taskbridge` `exec` and `read_file` under `eval/run.py` for 5–10 MB `.xlsx`/`.dxf` deliverables (to be measured in M2 smoke against `google-research/ple/kit`).
