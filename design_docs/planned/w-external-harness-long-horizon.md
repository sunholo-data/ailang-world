# w-external-harness-long-horizon — World as the tool and trace layer for an external AILANG harness on 6-hour engineering tasks — r0

**Status:** r0 — drafted and **RULED in the same attended session, 2026-12-06** (Mark: "I agree with all the
recommended decisions. you can add them to the world queue"). Queue **row 290**; ledger **D-WORLD-144** RESOLVED
(D-EXT-1 = A, D-EXT-2 = A conditional on M0). D-145-4 is not reopened: promotion (M3) is a separate, opt-in
transition per grant, and the snapshot rule stays the default.
**Authority:** Mark, attended 2026-12-06 (in the `ailang` repo session that planned the PLE pilot): build our own
AILANG harness, use World as the substrate ("it has tracing etc that may make harness work better long term and
would be a great first test eval for it"), no Docker, no API tokens.
**Companion:** `sunholo-data/ailang` → `design_docs/planned/v1_1_0/m-eval-long-horizon-ple.md` (the harness, the
MCP client package, the pilot and its grading).
**Base:** ailang-world `dev` at the commit this doc lands on; every file:line below was read at the 2026-12-06 tip.

## §1 Why

The ailang-side pilot builds a new agent harness **written in AILANG** and runs it on three long engineering tasks
from Physical-Engineering's Last Exam (PLE). Each task gives the agent up to 6 hours, no network, a 10–75 MB
project folder of PDFs, spreadsheets and drawings, and asks for 4–6 deliverables in exact formats
(xlsx with named sheets, dxf with named layers, json, csv, markdown) zipped as `output/submission.zip`. PLE's own
graders score the result 0–1.

The harness reaches its tools through World: every read, write and command is a brokered, budgeted, recorded
effect, and each graded run ends in a `world/task-outcome/v1` record a provenance walk can reach. That makes this
**World's first long-horizon eval** and the first time a harness that is not an agent CLI drives an episode. Both
are clause-relevant: clause 3 (every effect brokered and recorded), clause 4 (the floor's World arm) and clause 5
(real "why" questions about real runs).

What is different from every episode so far: the run is **six hours** long, it is driven by **our own program**
rather than Claude Code, codex or agy, and its heavy work is **Python producing binary files** in the worktree.

## §2 Measured facts (2026-12-06)

| # | Fact | Evidence |
|---|---|---|
| F1 | An external client attaches to an episode with the minted session token as `Authorization: Bearer` on `http://<addr>/mcp/`, exactly as World's own Claude launch does | `cmd/ailang-worldd/episode.go:587-591`; `cmd/ailang-worldd/mcp_stdio.go:20-24` |
| F2 | Ordinary `workspace-exec` is capped at 9,000 ms per call | `host/broker/exec_profile.go:33` (`ExecMaxTimeoutMS = 9000`); `HandlerCap = 10 * time.Second`, `host/coordinator/effectful.go:47` |
| F3 | `ailang-run` runs a worktree AILANG program with an 8 s timeout | `packages/se-tools/transitions.json` (`ailang-run` description) |
| F4 | The long lane (`workspace-exec-start` / `-collect`) defaults to 1,800,000 ms and runs on a snapshot; **a long run never changes the live worktree** | `cmd/ailang-worldd/main.go:659`; `design_docs/planned/w-workspace-exec-long-run-lane.md:327` (D-145-4 = A, ruled D-WORLD-84) |
| F5 | Switching the long lane on live is an attended step: republish transitions, restart worldd with `--exec-long-max-ms`, mint with `Workspace.ExecLong` | `docs/QUICKSTART.md:1502-1507`; long-run doc status block |
| F6 | Session lifetime defaults to 3,600 s and each preset grant's budget to 50 | `cmd/ailang-worldd/episode.go:228,240` |
| F7 | Standing allowances cap a session at 12 h; app manifests allow lifetimes 60–604,800 s and launch deadlines 60–86,400 s | `host/approval/allowance.go:41`; `host/appmanifest/manifest.go:105-106` |
| F8 | `ailang-write` creates or overwrites any worktree text file; `ailang-read` refuses over 40,000 characters; reads and writes are text | `packages/se-tools/transitions.json`; `host/broker/read_cap.go:10` |
| F9 | `scripts/trial/trial.py` already records the log range, runs graders unsandboxed in the worktree (900 s default, per-grader `timeout_s`), and commits one `outcome record` per grader | `scripts/trial/trial.py:59-60,145`; `scripts/trial/README.md` |
| F10 | Exec has no network; packages must be installed and warmed before the session | `docs/QUICKSTART.md` §10; `design_docs/planned/w-real-project-trials.md` F4/F8 |
| F11 | A daemon restart marks running long runs `abandoned`; the session survives | long-run doc |
| F12 | No episode has yet run for 6 hours, and no non-CLI harness has driven one | absence in `design_docs/verification/` and the trial and floor evidence — a negative claim from the files read, not a search of every record |

## §3 The gaps

**G1 — Heavy Python cannot write its results.** The deliverables are produced by Python scripts the agent writes
(openpyxl, ezdxf, reportlab, scipy). A warm script may finish inside F2's 9 s; a cold scipy or ifcopenshell import,
or a large xlsx, may not. The only lane above 9 s, F4, discards every write by ruling. Today such a step can only
be split into ≤ 9 s pieces by the harness.

**G2 — The AILANG arm's design model must run inside 8 s** (F3). A design model that runs Z3-verified code over
many load cases may not.

**G3 — Six-hour sessions are untested.** The defaults (F6) are an hour and 50 calls a grant; a 6-hour run needs
thousands. The ceilings allow it (F7), but nothing has exercised a session, the broker, the transition log or
`episode report` at that length or call count.

**G4 — The long lane is not switched on** (F5).

**Not gaps:**
- Attaching an external harness (F1). The ailang side builds a native AILANG MCP client (`sunholo/mcp_client`) that sends the Bearer header.
- Recording graded outcomes (F9).
- Token and cost accounting: the harness records its own model calls, as the floor reads them from transcripts today.

## §4 Design

**M0 — Measure before changing anything** (no World code). With the pilot's task venv warmed, run the three tasks'
typical emission and calculation steps through `workspace-exec` and `ailang-run` in a minted episode, and record
each step's wall time against F2/F3's caps. Output: a readings file under `design_docs/verification/`. This decides
whether G1 and G2 need World changes at all, or whether harness-side splitting is enough.

**M1 — A long-session preset** (small). An app manifest or preset for "external harness, long task":
- lifetime 21,600 s plus margin;
- grant budgets sized from M0's measured call rate;
- the exec profile `.venv/bin/python <relpath>` and the task's read roots;
- declared `outputs` globs for `output/submission.zip` and the deliverables, so `episode report` checks them.

Minted from a standing allowance, so a driver needs no TTY.

**M2 — One six-hour soak** (no new code). An episode driven by a scripted client making calls at the pilot's
expected rate for six hours, then `episode report --json`, `provenance` and `why` on entries from the first and
last hour. Measure: log growth, report latency, memory of `ailang-worldd`. This closes G3.

**M3 — Only if M0 shows G1 is real: write-back for long runs.** Two options, both amending D-145-4 and so
offered as a new decision (§7), not as an edit to the ruling:
- **(A) Promote on collect, opt-in.** The collect of a terminal long run may, when the grant says so, apply the
  run's `worktree_delta` to the live worktree as its own recorded transition, refused if the live tree changed
  under the snapshot's base. The snapshot rule stays the default; promotion is a separate, visible, budgeted
  effect.
- **(B) Harness-side only.** No World change: the harness splits heavy work into ≤ 9 s steps and persists
  intermediate state in the worktree. Costs harness complexity and risks steps that cannot be split, such as a
  single slow import.

**M4 — Only if M0 shows G2 is real: a longer `ailang-run` lane.** Mirror M3's choice for AILANG programs: run
through the long lane with promotion, or keep the 8 s cap and have the harness split.

**G4** is the attended activation of the long lane, already planned by row 145; this doc only depends on it.

## §5 Acceptance criteria

- AC1 (M0): a readings file with the wall time of every measured step against its cap, and a verdict on G1 and G2.
- AC2 (M1): the external-harness preset mints without a TTY and runs a smoke episode whose `episode report` lists the declared outputs with sha256.
- AC3 (M2): a 6-hour soak episode completes; `episode report`, `provenance` and `why` answer for entries in the first and last hour; `ailang-worldd` memory and log growth are recorded.
- AC4 (M3, if built): a terminal long run promoted on collect changes the live worktree exactly by its recorded delta, and a promotion over a changed live tree is refused.
- AC5: one PLE pilot run (ailang side) completes through World with an `outcome record` reachable from `provenance --episode`.

## §6 Risks

| Risk | Mitigation |
|---|---|
| M3 weakens D-145-4's guarantee that the live tree is never written by a long run | Opt-in per grant, a separate recorded transition, refusal on a moved base; offered as a named decision, not an edit |
| A 6-hour session exposes broker, store or report scaling limits | M2 soak before the pilot spends quota |
| The rig is shared with the mission fleet and ollama | Rig lock; the pilot runs at most 2 episodes at once at first |
| World's mission loop is idle pending three of Mark's decisions | This doc is sized for an attended session; M0 and M2 need no code |

## §7 Decisions — RULED (D-WORLD-144, attended 2026-12-06: both A)

- **D-EXT-1 — Queue this work?** A: add the row in §8, attended, at the position Mark chooses. B: leave it as a reference doc and run M0 and M2 attended, without a row.
- **D-EXT-2 — If M0 shows G1 is real, which remedy?** A (recommended): promote on collect, opt-in, as a new decision amending D-145-4 for that grant only. B: harness-side splitting, with no World change.

## §8 Queue row (added as row 290, attended 2026-12-06)

> **w-external-harness-long-horizon** · clauses 3, 4, 5 · **WORLD HAS NOT HOSTED A SIX-HOUR EPISODE OR A HARNESS
> THAT IS NOT AN AGENT CLI.** The ailang-side PLE pilot (`m-eval-long-horizon-ple.md`) drives episodes from an AILANG
> harness through `/mcp/` with a Bearer token (F1) for six hours, with Python producing binary deliverables. M0
> measures step times against the 9 s exec and 8 s `ailang-run` caps; M1 a long-session preset; M2 a six-hour soak;
> M3/M4 only if M0 shows the caps bind (D-EXT-2). Design `planned/w-external-harness-long-horizon.md` r0.

## §9 Unknown

- Whether the warm task venv's heaviest import (`ifcopenshell`, `scipy`) fits inside 9 s under srt on the rig (M0).
- The pilot's real call rate over six hours, which sizes M1's budgets (M0, then the first pilot run).
- Whether `episode report` stays fast over a six-hour log (M2).
