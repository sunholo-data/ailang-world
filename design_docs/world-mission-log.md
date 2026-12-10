# Ailang World Mission — iteration log

Append-only. One entry per outer-loop iteration. Newest at the bottom.

---

> **Older entries are ARCHIVED.** This file holds the newest 20. The full record of every
> iteration is in `world-mission-log-archive.md`, and a one-line index of ALL of them —
> the thing to grep before picking work, so the loop never repeats itself — is in
> `world-mission-index.md`.

## 482 — 2026-12-04 — row 145 `w-workspace-exec-long-run-lane` S1 LANDED (PR #817, merge `2ee0152d`): persistence, restart, launch gate, snapshot git isolation and the daemon-side `Workspace.ExecLong` handler; design r3 by `claude:claude-opus-5-5` (kimi's turn died on quota); judge sonnet R1 FAIL 66 → R2 PASS 84 → R3 PASS 86; two Linux-only launch-gate defects caught by PR CI and fixed [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Daily OS v1 (D-WORLD-130) needs "a check longer than 9 s inside World" (row 145). The long-run lane's core (#783, attended) now has everything below the agent tools:
- runs survive a daemon restart through a durable registry and per-state recovery;
- a launch gate guarantees the command never runs unrecorded;
- the snapshot's git metadata is isolated from the live worktree;
- the effect is bound in the daemon.

The agent-facing tools are S2.

**Pick:** row 145, the remaining scope after #783's core.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 130 rows, 3 OPEN (D-WORLD-141, D-WORLD-142, D-WORLD-143); none filed or resolved this fire.
- **Why row 145:** iteration 481's Next was "r5 if D-WORLD-143 is answered, otherwise a rule (d) block report". D-WORLD-143 is unanswered. Re-deriving from rulings, not from that Next prose (481's own friction 1), row 145 is loop-routable:
  - D-WORLD-131 = A re-gated it to "after row 274 M2", and #797 (274 M2) merged on 2026-12-02;
  - D-WORLD-84 answered its design decisions (all A);
  - #783 satisfied "each item started attended" for the attended-track listing in `w-world-daily-os-path`.
- **Independent check:** the Gate-2 evaluator (`agent-tool sonnet`, 81,527 tok, given the charter and no stated answer) returned PICK row 145 (S1-M4/M5 unbuilt). It flagged that the row sits on D-WORLD-130's attended track. That ambiguity is reported on #752 with a "say stop" note, not assumed away.
- **CLAIM** to controlplane before routing: `inbox_1796347026827_181e637b`.
- **Gate 0:** `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #752 had 0 allowlisted directives in 34 comments; the watermark file is absent, so this was a DEGRADED whole-issue read. Step 6a: 0 crash notices (control 107:4).
- **Gate 1:** base `1e5851af` (the iteration-481 record merge); dev CI 4/4; all 14 skill files match `ailang` origin/dev; no open PRs.

**Routing evidence:** base=2ee0152db7a19b8b17a719b2dcb906586343d253@2026-12-04T05:32:41Z (Gate 1 base `1e5851af6d11ce3f2688a54421832891acc9b3a7`@2026-12-04T01:13:20Z). Fire `world-1796346722-26913`; over ration: google.
- **Resolver output:**
  - designer seed `recipe claude:claude-opus-5-5`;
  - planner `recipe codex:gpt-6.2-sol`;
  - executor `recipe codex:gpt-6.2-sol`;
  - evaluator `agent-tool sonnet declared:alias-pin`.
- **Designer rotation:**
  - 481 used `pi:ollama/glm-5.3:cloud`. The rotation file still held `codex:gpt-6.2-sol` because 481's record never advanced it, so the log was taken as the last-used entry.
  - Next was **`pi:ollama/kimi-k3:cloud`**, which **died: provider_quota rc=19** (Ollama weekly limit, 573 s, 0 files). Recorded with `mission-lane-dead.sh`. This is a capacity park, not a judgment park.
  - It fell to the next rotation entry, **`claude:claude-opus-5-5`**, which ran r1 and r2 through `mission_scoped_run.sh claude-role`. The rotation file now holds `claude:claude-opus-5-5`.
- **Every role the routing table names was spawned on its resolved lane.**
  - Planner and executor: `codex exec` through `mission_scoped_run.sh codex-role`.
  - Evaluator: the Agent tool, model sonnet, every round in its own judge slot. It ran at Gate 2, then R1, R2 and R3.
  - No role fell back except the designer (above). The judge was never skipped.
- **Token use:**
  - controller `claude-opus-5-5`: not reported
  - designer `pi:ollama/kimi-k3:cloud`: dead, 573 s, tok not reported
  - designer `claude:claude-opus-5-5`: r1 89,934 out (815 s; $6.50 list-equivalent, subscription); r2 74,988 out (667 s; $4.10 list-equivalent)
  - planner `codex:gpt-6.2-sol`: 482,903
  - executor `codex:gpt-6.2-sol`: 50,981 apply + 82,140 round-3 fix
  - evaluator Agent `sonnet`: Gate 2 81,527; R1 64,866; R2 55,793; R3 39,601
- **Metered:** quorum $0.311 over two rounds (r1 $0.123, r2 $0.188); otherwise $0.00.

**Design** (`design_docs/planned/w-workspace-exec-long-run-lane.md`; probes under `design_docs/verification/world-row145-design-2026-12-04/`):
- **r1** (`e1193145`, opus): a built-so-far map of #783, 35 H-rows, slices S1/S2. Quorum **BLOCKED 2/2 present** (artifact `w-workspace-exec-long-run-lane-2026-12-04T01-42-53Z`):
  - astra: the run record is written after the spawn, so a daemon death in that window orphans an unrecorded child;
  - gemini: the linked-worktree premises are deferred to sprint tests.

  glm and kimi were ABSENT (unreachable); fable was benched as the author's vendor.
- **Controller measurements before r2** (`8e6337f9`, real srt 0.0.78, cli.js sha = `ExecSandboxCLISHA256`):
  - **H36:** under the rendered fence, the child cannot read or write the live gitdir. The no-sandbox control mutates the live index.
  - **H37:** a child in its own process group survives the parent's kill -9.
  - **H38:** the stdin gate releases on `go`, exits 125 on EOF and when the holder is killed. Instrument lesson: the write end must have exactly one holder.
- **r2** (`de93518c`, opus):
  - an A12 launch gate with intent → gated → running states and per-state Recover;
  - an A13 private gitdir;
  - H39–H42.

  Re-quorum **BLOCKED 2/2** (artifact `…T02-02-12Z`). Both objections were narrow, with fixes, and neither disputed the direction:
  - astra: the handler never checks `req.Cost`;
  - gemini: copying the live index races live staging and fails when there is no index.
- **H43/H44, then r3, the narrow-refinement carve-out** (`2d9ee18d`, the reviewers' fixes verbatim):
  - admit only (start, 1) / (collect, 0);
  - capture `base_sha` before the clone; build the index with `GIT_DIR=<pg> GIT_WORK_TREE=<snap> git read-tree <base_sha>`;
  - unborn HEAD gets a symbolic `refs/world-exec/unborn` and no index.

  Measured:
  - H43: 0 stdin bytes after release;
  - H44a: `read-tree` works without a live index;
  - H44b: immune to a live commit between capture and clone (the copied-index control shows the skew);
  - H44e: today's probe does not refuse on unborn HEAD.

**Plan** (`320cc9ea`, codex): `w-workspace-exec-long-run-lane-s1-sprint-plan.md`. 16 increments (M1…M5-a), 2,381 changed lines, 65 named mutants killed locally, sealed apply and commit fences.

**Execution:**
- The executor applied all 16 increments with FINAL_APPLY_RC 0.
- The controller built one commit per increment from the stage snapshots; each passed its own `COMMIT M<k> PASS` fence (count 24 → 65). The final tree verified byte-identical to the executor's last stage (`STAGE_INVENTORY_OK`).
- **Outside the sandbox, on the final stage:**
  - paired whole-package legs: `cmd/ailang-worldd`, `host/broker` and `host/why` new_red=[]; `host/daemon` new_red=[`TestWorkspaceTwoEpisodeConcurrentRegistryExecRace`];
  - census (cmd, coordinator, daemon, world-publish, verifygate), context-root, session-root, subprocess-guard, the five known-flake legs, Python floor/trial and bench-smoke: all new_red=[];
  - crash base control and `crash-race3` (`-race -count=3`) PASS;
  - 7/7 named crash mutants KILLED (run separately, because the 3300 s bound cut the combined run after bench-smoke; the uncovered tail is CI's own legs, which ran on the PR).
- **Controller CI-derived gates:** vet, build, test-compile, `verify_ail.sh`, semantic-share check, lawratchet, no-personal-email and contract-quality (3 → 3, with its PR base) all rc 0. The `gofmt` hits are in two files this PR never touched, already on dev; CI has no gofmt gate.

**Judge** (sonnet, every round in its own judge slot):
- **R1 FAIL 66:**
  - blocker R1-F1, the stale daemon test above. The sprint moved `requireOnlyExec` to the exec pair but missed this inline copy;
  - 8/8 mutants killed.
- **Round-2 fix:** `8a8f699c`, controller, test only. The full `host/daemon` passes (rc 0).
- **R2 PASS 84:**
  - R1-F1 CLOSED, and judged the right fix: S1-M5 says a refusal handler passes through;
  - rule-3o milestone reversals on M1b, M1b-b, M2b and M3 all red, then green;
  - the `read-tree` and intent-first call sites were confirmed at `file:line`.
- **PR CI then went red on Linux** (run 47265503437) on two launch-gate defects macOS timing hid:
  - **(A)** the release write returned EPIPE because the gated sandbox (the subprocess guard's probe) had already exited, and `Start` failed;
  - **(B)** a failed `Start` returned while a SIGKILLed non-leader was still in the group.
- **Round-3 fix:** `aadda04a`, routed to the codex executor:
  - EPIPE commits the run to supervision, which collects the sandbox's real exit, since the `running` record is already durable;
  - the failure cleanup polls `procbound.GroupEmpty` under the same `2*pipeCloseGrace` timer;
  - two regression tests, each red without its fix.

  Outside: full broker rc 0, guard rc 0, `-race -count=5` rc 0.
- **R3 PASS 86:** both fixes judged correct and bounded, the A12 invariants intact under EPIPE, and no `t.Parallel` racing the `killGroup` seam swap.

**CI:**
- PR #817: `8a8f699c` red (A, B).
- `aadda04a`: attempt 1 had host and real-binary green, and the race job red only on the charter-listed load-sensitive `TestMarketingSupervisorFakeDaemonCleanup/shell-hup` (`scripts/marketingcheck`, untouched). Attempt 2 was 4/4.
- Merged `--match-head-commit` → `2ee0152d`. Merge CI **4/4 success at attempt 1** (run 47272995720) → **LANDED**.

**Ruled out:**
- A rule (d) block report: row 145 is routable by ruling (D-WORLD-131 = A plus #797), not by log prose.
- Answering the r2 objections with a third design round or a SPLIT: both were narrow with proposed fixes, so the carve-out applies.
- Writing the round-3 production fix in the controller: it was routed to the executor so the judge stays independent of its author.
- Treating PR CI's Linux reds as flakes: both reproduce deterministically once the timing is staged (the new tests).

**Logged, not sprinted:**
- F3: a distinct reason when the sandbox exits before release (Collect today shows the sandbox's exit as the run result);
- F4: log a group still present at the cleanup timeout;
- F5: a dead `var cancel` declaration in the forked-member test;
- R1-F2: split `Start` (~480 lines) and `exec_long.go` (~1,350).

**Frictions (for the retro):**
1. **Ollama's weekly limit was a single point of failure for three seats.** It killed the kimi designer turn, and the glm and kimi quorum seats were absent in both rounds. Every quorum round had two reviewers. A capacity park, with a clock-based resume.
2. **The designer-rotation pointer was left stale by 481.** The file said codex while 481's log said glm. Gate 4 should write the rotation file whenever a designer runs.
3. **The local outside lane runs on macOS, so two Linux-only timing defects passed every local gate and two judge rounds.** PR CI was the only Linux arbiter. The design had already flagged the Linux launch gate as unmeasured (R-145-12, S2-M5).
4. **The outside run's 3300 s bound was too short for the full leg list** (whole `cmd/ailang-worldd` alone is about 546 s per arm). The named mutants had to be re-run on their own.
5. **The codex lane probe needs a git cwd** ("Not inside a trusted directory" from `/tmp`).
6. **Judge slots have no per-slot release.** A third judge round needs either `release-fire`, which would drop every slot, or a hand reset of a clean slot. judge-1 was moved by hand after verifying it was clean.

**Next:** row 145 **S2**, the two agent tools end to end:
- `workspace-exec-start` / `workspace-exec-collect` se-tools modules and census;
- grants and preset refusals;
- the real-srt launch gate on Linux (R-145-12);
- the QUICKSTART section.

It needs a plan from design r3 §6.2, not a new design, unless Mark redirects on #752. **Attended, Mark's:** restart worldd on the new binary and grant `Workspace.ExecLong` to use the lane; D-WORLD-141, D-WORLD-142, D-WORLD-143.

## 483 — 2026-12-04 — row 145 `w-workspace-exec-long-run-lane` S2 LANDED (PR #819, merge `201ecf3c`): `workspace-exec-start` / `workspace-exec-collect` end to end under an explicit `Workspace.ExecLong` grant (published 17 → 19, default stays twelve), the real-srt launch gate proven on CI Linux; judge sonnet R1 PASS 90 → R2 PASS 93; one Linux-only test assertion fixed after PR CI [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. For daily OS v1 (D-WORLD-130, "a check longer than 9 s inside World"), an agent can now start a long check and collect it later:
- `workspace-exec-start` (cost 1) and `workspace-exec-collect` (cost 0) are published se-tools transitions;
- they are granted only by an explicit `Workspace.ExecLong@worktree` grant;
- they are proven under real srt on darwin and Linux, through MCP, and replayed with zero spawns.

Row 145's loop scope is done. The live use needs Mark's republish, a worldd restart and a grant.

**Pick:** row 145 S2, the record-482 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 130 rows, 3 OPEN (D-WORLD-141, D-WORLD-142, D-WORLD-143); none filed or resolved this fire.
- **Why row 145 S2:** it is loop-routable by ruling, not by log prose:
  - D-WORLD-131 = A, with #797 merged;
  - D-WORLD-84 = all A;
  - S1 landed in #817.
- **Independent check:** the Gate-2 evaluator (`agent-tool sonnet`, 46,300 tok) returned PICK row 145 S2, with rows 151, 269 and 273 Phase 3 parked on D-WORLD-143, 141 and 142.
- **CLAIM** to controlplane: `inbox_1796364690039_e0e0dd04`.
- **Gate 0:**
  - `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
  - #752 had 0 allowlisted directives in 36 comments. The issue-scoped watermark is absent, so this was a DEGRADED whole-issue read.
  - Step 6a: 0 crash notices (control 107:4).
  - The previous fire's slot verdict was REAPED at gate-5, after its record (#818) merged and its #752 report posted.
- **Gate 1:** base `5191913f` (the iteration-482 record merge); dev CI 4/4; all 14 skill files match `ailang` origin/dev; no open PRs.

**Routing evidence:** base=201ecf3ca070cc76816f7915ab4d6ede7720b938@2026-12-04T09:25:55Z (Gate 1 base `5191913f5a0cc915236680e79c26d2244291141b`@2026-12-04T06:09:43Z). Fire `world-1796364519-79784`. Over ration: google. Codex quota was 13.0% used against 17.5% allowed; the lane probe returned rc=0.
- **Resolver output:**
  - planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`;
  - executor `recipe codex:gpt-6.2-sol declared:provider-pin`;
  - evaluator `agent-tool sonnet declared:alias-pin`.
- **The designer was not spawned.** Design r3 is FINAL and its quorum artifact exists (`w-workspace-exec-long-run-lane-2026-12-04T01-42-53Z`). S2 is a plan from §6.2.
- **Every role the routing table names was spawned on its resolved lane.**
  - Planner and executor: `codex exec` through `mission_scoped_run.sh codex-role`.
  - Evaluator: the Agent tool, model sonnet. It ran at Gate 2, then for R1 and R2, each round in its own judge slot.
  - No fallbacks.
- **Token use:**
  - controller `claude-opus-5-5`: not reported
  - planner `codex:gpt-6.2-sol`: 656,404
  - executor `codex:gpt-6.2-sol`: 32,967 (attempt 1, refused) + 63,864 (attempt 2)
  - evaluator Agent `sonnet`: Gate 2 46,300; R1 103,133; R2 32,512
- **Metered:** $0.00 (no quorum this fire).

**Plan** (`eab365a6`, codex): `w-workspace-exec-long-run-lane-s2-sprint-plan.md` + `sprint_w-workspace-exec-long-run-lane-s2.json`.
- PLAN_STATUS FINAL, outcome A.
- 10 increments: M1, M2, M3, M4, M5a–M5e, M6.
- 1,734 changed lines (+1,697/−37, 32 files), against the design's ~1,800.
- Se-tools named tests 911 → 990 → 1,048; verifygate counts 38/36 → 40/38.
- 56/56 local mutants killed, 12 pending outside. The apply rehearsal returned FINAL_APPLY_RC 0.

**Execution:**
- **Attempt 1 refused** ("expected detached HEAD", FINAL_APPLY_RC 2). The controller had acquired exec-1 on the sprint branch, while the plan's apply fence requires a detached HEAD. The controller detached it and re-ran (friction 1).
- **Attempt 2:** FINAL_APPLY_RC 0, with every APPLY_OK / ACCEPT_OK / SNAPSHOT_OK.
- **Commits:** the controller built one commit per increment (`f58d4359` … `dc5f67bd`), each passing its own commit fence. The final tree is byte-identical to the executor's last stage.
- **Outside the sandbox, on the final stage:**
  - new_red=[] on the paired whole-package legs (`cmd/world-publish`, broker, coordinator, daemon, verifygate, why), the real-srt pair, real-binary MCP, `-race` daemon/broker, Python floor/trial, `verify_ail`, lawratchet, context-roots, subprocess-guard, session-roots, bench-smoke, and the gate0/gate1/queue instruments;
  - `kernel-mutation-controls` was red at base and stage alike (pre-existing);
  - the one new red was `cmd/ailang-worldd` `TestDemoSeedProofStage/{safe-refusal,lost-response-after-commit}` on the stage arm at load ~15. Run alone, base passed 1/1 and stage 3/3. It was handed to the judge.
- **Named mutants outside:** 10 KILLED. E03 and E06 came back INSTRUMENT, but the altered logs show both named assertions fired (`exec_long_srt_test.go:240` exit=125 want=0; `handlers_exec_srt_test.go:645` "sandbox allowed metadata write"). They are counted as KILLED-by-log-read. The classifier misses markers in subtest output (friction 2).
- **Controller CI-derived gates:** semantic-share check, contract ratchet 3 → 3, and the email gate with its self-test all returned rc 0. Secret scans were clean, and there are no closing keywords.

**Judge** (sonnet, each round in its own judge slot):
- **R1 PASS 90** on `dc5f67bd`, 0 blocking:
  - 22 of its own mutants, all KILLED: the MCP binding, owner check, collect budget, live replay, pool admission, settings target, read fence, stdin, index write fence, the `why` op/link, preset opt-in, declared cost, access row, and the `.ail` laws (run_id length and alphabet, wait bound, cancel type, optional-key omission, start op, cwd);
  - rule-3o reversals: M5c/M5d have no production change, so it defended them by mutating the earlier code they guard, and they went red. M5e: with the `why.go` wiring disabled, the E2E test goes red at `exec_long_mcp_test.go:148`;
  - census: 19 published, the default 12 unchanged, no `sePresetGrants` hunk;
  - Z3 `verified` for all 15 functions, none skipped;
  - item 7 (`TestDemoSeedProofStage`): it ran base and stage twice each at load 15–21 and all passed (4.5–6.3 s against a 30 s bound). It judged the red load-induced and not caused by the diff.
- **PR CI went red on Linux** (run 47301607361), in `TestExecLongSrtConfinementMatrix`. Bubblewrap does not mount the live gitdir, so git prints "gitfile does not point to a valid repository" where darwin Seatbelt prints "not a git repository". Both exit 128. The Linux launch gate (R-145-12) PASSED on the same run, for both release arms.
- **Round-2 fix:** `6ea3cda7`, controller, test only. The assertion accepts either message, and the `git:128` stdout check is unchanged. It passes on darwin with real srt; vet passes natively and with `GOOS=linux`.
- **R2 PASS 93** on `6ea3cda7`, 0 blocking:
  - with the read fence emptied it is KILLED at `read:allowed`;
  - with the read fence emptied and the matrix loop disabled, the git assertion alone goes red (`git:0`), so the widened assertion does not admit a breach;
  - the Linux message was confirmed from the CI log.

**CI:**
- PR #819: `dc5f67bd` red on the Linux text above; `6ea3cda7` 4/4 success (run 47303677665).
- Merged `--match-head-commit` → `201ecf3c`. Merge CI 4/4 success at attempt 1 (run 47306412194) → **LANDED**.

**Ruled out:**
- A new design round: r3 §6.2 is FINAL and S2 needed only a plan.
- Treating the Linux red as a flake: it is deterministic platform text, fixed in the test.
- Routing the test-only assertion fix to the executor: it changes no production code, and a second judge round reviewed the controller's change independently.
- Attributing `TestDemoSeedProofStage` to the diff: alone and under the judge's re-runs it passes on both trees.

**Logged, not sprinted:**
- R1-N1: `TestWhyExecLongStartJoinsByRunIDAndEpisode` covers only the helpers. The wiring is guarded only by the real-binary test.
- R1-N2: `why.go:887` silently omits the `exec-long-start` link when the start is outside the scan budget.
- R1-N3: `TestSeToolsGateArmsAreLoadBearing` exceeds the 10-minute `go test` default under heavy load.
- Carries from 482: F3, F4, F5 and R1-F2.

**Frictions (for the retro):**
1. **The controller acquired the executor slot on a branch, while the plan's apply fence requires a detached HEAD.** One codex attempt (32,967 tok) was wasted. Acquire exec slots without a branch, and create the branch after the commit build.
2. **The named-mutant classifier misses assertion markers printed in subtest output.** Two real kills came back INSTRUMENT and needed a hand log read.
3. **Linux-only platform text again passed every local macOS gate and R1, and only PR CI caught it** (the third Linux-only catch in two fires, after 482's two). The design had predicted the Linux arm as unmeasured (R-145-12). A Linux outside leg would close the gap.
4. **`TestDemoSeedProofStage` is load-sensitive in the whole-package arm** (load ~15). It is rig-only and skips in CI.
5. **The previous fire's slot verdict was REAPED at gate-5,** after its record and report had already landed. No work was lost.

**Next:** row 145's loop scope is done. Its remaining items are Mark's:
- republish transitions;
- restart worldd on the new binary and grant `Workspace.ExecLong=worktree:N`;
- the M6 live re-measure, where an episode runs `go test ./...` and `verify_ail.sh` through the lane.

Rows 151, 269 Phase 2 and 273 Phase 3 are parked on D-WORLD-143, D-WORLD-141 and D-WORLD-142. The next fire re-derives Gate 2 from rulings and merged PRs. If no row is loop-routable, it writes a rule (d) block report, unless Mark redirects on #752.

## 484 — 2026-12-04 — no pick: rule (d) block report; row 145's loop scope closed at 483 and nothing is loop-routable without an answer from Mark (rows 151, 269 Phase 2 and 273 Phase 3 wait on D-WORLD-143/141/142; 276/277/286 sit behind 151; row 150's NEXT is the attended A1); the independent Gate-2 judge returned NONE on its own derivation; undegraded, so Gate 5 records the idle fingerprint [ADMIN]

**Kind:** no-pick iteration. Nothing is loop-routable without an answer from Mark, so standing rule (d) applies (D-WORLD-46 = A). The deliverable is this record: the STATUS stamp (481 moved to the archive), this entry, the regenerated index and the dashboard. An independent judge reviews the record commit before merge. Gate 5 records the idle fingerprint. This is an undegraded fire with no lane park. Gate 5 does not rotate the thread: #752 is this week's.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. Daily OS v1 (D-WORLD-130): the loop track's buildable parts are done through row 145. What remains is attended, or waits on D-WORLD-141/142/143.

**Pick and why:** none. Clause map at `cb12ce08`: clauses 1–7 MET, so there is no UNMET clause and no critical-path row.
- **Since 483's Gate-1 base `5191913f`:** merges #819 (row 145 S2, `201ecf3c`) and #820 (the 483 record, `cb12ce08`) only. `gh pr list --state merged --search "merged:>=2026-12-03"` lists #805–#820, all loop `sprint/` or `mission/world-iter4xx` branches, plus #801, which was attended and already recorded at 481. There are no open PRs.
- **Ledger:** `--check` valid (130 rows); `--open` lists D-WORLD-141, D-WORLD-142 and D-WORLD-143. None was filed or resolved since 483.
- **Exclusions.** Each comes from a ruling or a merged PR (the iter-481 process fix), not from 483's `Next` prose:
  - **145:** loop scope DONE (#817, #819). Republish, restart, grant and the M6 re-measure are attended.
  - **151:** PARKED on D-WORLD-143 (OPEN).
  - **269 Phase 2:** waits on D-WORLD-141.
  - **273 Phase 3:** waits on D-WORLD-142.
  - **272 Phases 2/3:** deferred to separate designs, and no ruling puts them on the loop track.
  - **274:** M1–M3 BUILT attended (#797, #798); M4's exit is attended.
  - **275:** LANDED.
  - **276:** behind 151. **277:** behind 276.
  - **286:** behind 276 and the upstream AI host-handler (D-WORLD-140 = B).
  - **243 V4:** loop scope DONE (S15, #806).
  - **150:** release row under D-WORLD-64's scoped exception. Its row head reads "NEXT on this row: the attended A1 (descriptor publish + `session mint` + capture + promotion)", so only attended work is left.
  - **258, 288, 289:** hygiene, under rule (d) (D-WORLD-109 (2)).
- **Independent check:** the Gate-2 evaluator (`agent-tool sonnet`, foreground, read-only, 58,687 tok, 8 tool calls) got the sources and the method but **not** the controller's verdict. It returned **NONE** with the same exclusions. It flagged rows 150 and 156 for a check: the controller read 150 as above, and 156 is CLOSED (iteration 312, D-WORLD-86 = A). It also flagged that row 243's head still carries a stale "NEXT for the loop: row 287, then 269 Phase 2, 272, 273" from iteration 476. That is prose, not a ruling, and every row it names is landed or parked.

**Gate 0:**
- Stamped first. The kill switch is armed (`mission-world.disabled` absent), `gh` is `sunholo-voight-kampff` and billing is CLEAN. The env was read by name, then for specific non-secret values.
- **Directives:** 0 allowlisted on #752 out of 37 comments. The issue-scoped watermark is absent, so this was a whole-issue DEGRADED read. Nothing to `--mark`.
- **Step 6a:** rc 0. #752 has 37 comments and #635 has 51, all from the fleet account, with 0 crash notices (control 107:4 ok). The 5 transcript notices on #635 are the 2026-11-27/28 ones already reported, not new this fire. Watermarks: 1 of 2 readable.
- **Weekly sweep:** not due, because #752 was created 2026-11-30T08:03Z, after Monday's 07:00 boundary, and its first fire ran the sweep.
- **Inbox:** 0 unread for `mission-world`. The global unread list is other agents' traffic.

**Gate 1:**
- Gate-1 base `cb12ce088739b234c8b82e1fbc0542a382cfc269@2026-12-04T10:09:29Z`; local `dev` equals `origin/dev`.
- Skill drift: `SKILL.md` and every `resources/*.md`, at both the resolved symlink target and the pin, against ailang `origin/dev`: 0 `DRIFT` lines.
- Dev CI at `cb12ce08` (the docs-only 483 record merge): `ailang-code verify gate` success; the three Go jobs were pending at Gate 1.

**Died-mid-flight:** none. The previous fire (483) ended `slot-verdict: COMPLETED rc=0` at 11:01:46, and its record merged as #820. The record-1 slot held 483's merged branch and was reset by `acquire`. The main checkout carries the same two untracked attended paths as before (`.wt-world-iter427-record/`, `_preview/`).

**Designer / planner / executor:** not spawned. A no-pick iteration has no doc, plan or code, so the routing table sends them nothing. No spawn was attempted, so none failed.

**Routing evidence:** base=cb12ce088739b234c8b82e1fbc0542a382cfc269@2026-12-04T10:12:10Z (Gate 4; Gate-1 base the same SHA @10:09:29Z). Fire `world-1796378918-93572`. Over ration: google. Codex quota window `state=ok`, used 16.0% against 20.8% allowed (start margin 2.0 pp). Anthropic quota was unreadable, so the driver probed the lane, and the probe passed. `MISSION_ROUTING_NOTE` was empty.
- Controller `claude:claude-opus-5-5` (tok: not reported to the controller).
- Designer `claude:claude-opus-5-5`, planner `codex:gpt-6.2-sol` and executor `codex:gpt-6.2-sol`: resolved, not spawned (0 tok).
- Evaluator Agent `sonnet` (`agent-tool`): Gate 2 58,687 tok; the record judge's tokens are in the follow-through. Generator ≠ judge: opus controller, sonnet judge. No fallbacks.
- Quorum: none (no doc). Metered $0.

**Ruled out:**
- Picking 150, 151, 156, 243, 258, 269, 272, 273, 274, 275, 276, 277, 286, 288 or 289, for the measured reasons above.
- Sprinting the 482/483 judge carries (R1-N1 to N3, F3 to F5, R1-F2): D-WORLD-109 (2) says log, not row, and rule (d) forbids side work.
- Rotating the log: 23 live entries with this one, below about 40. The index was regenerated with `--index-only`.

**Frictions (for the retro):** none new. Row 243's stale "NEXT for the loop" prose (476) is the iter-481 class: prose that outlives its measurement. The process fix already in the Repo Profile (loop scope comes from rulings and merged PRs) handled it, and the judge caught it independently.

**Next:** answering any of D-WORLD-141, 142 or 143 unblocks loop work. For example, 143 = A leads to row 151 r5 (the ruling plus the narrow fixes verbatim), one re-quorum, then an S1 plan. Otherwise the idle fingerprint holds, and identical fires exit at the driver's pre-check until an input changes.

**Follow-through (record judge):** Agent `sonnet`, fresh read-only context (57,556 tok, 5 tool calls), on `8b24ce85`: **PASS 91, 0 blocking.**
- It re-derived the NONE pick, the rotation integrity (3 stamps; the 481 line is byte-identical in the archive), the dashboard's three decision rows against the ledger, and the format checks.
- Non-blocking: it could not check the "already reported" transcript notices or the `5191913f` base from the diff alone. The controller had verified both: log entries 477–480 report the same five notices, and 483's Gate-1 line records base `5191913f`.
- Gate-2 judge 58,687 tok + record judge 57,556 tok = 116,243 evaluator tok this fire.

## 485 — 2026-12-05 — no pick: rule (d) block report on the driver's 24-hour idle-record expiry; nothing changed since 484 except its own record, and nothing is loop-routable without an answer from Mark (rows 151, 269 Phase 2 and 273 Phase 3 wait on D-WORLD-143/141/142; 276/277/286 sit behind 151; row 150's NEXT is the attended A1); the independent Gate-2 judge returned NONE on its own derivation; undegraded, so Gate 5 records the idle fingerprint [ADMIN]

**Kind:** no-pick iteration. The driver logged `no-pick idle record expired — proceeding with a full fire` at 15:07:57 (the 24-hour ceiling on 484's idle record), so this fire re-derived Gate 2 in full instead of exiting at the pre-check. Nothing is loop-routable without an answer from Mark, so standing rule (d) applies (D-WORLD-46 = A). The deliverable is this record: the STATUS stamp (482 moved to the archive), this entry, the regenerated index and the dashboard. An independent judge reviews the record commit before merge. Gate 5 records the idle fingerprint. Undegraded fire, no lane park. #752 is still this week's thread, so no rotation.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. Daily OS v1 (D-WORLD-130): the loop track's buildable parts are done through row 145. What remains is attended, or waits on D-WORLD-141/142/143.

**Pick and why:** none. Clause map at `e30e5484`: clauses 1–7 MET, so there is no UNMET clause and no critical-path row.
- **Since 484's Gate-1 base `cb12ce08`:** merge #821 (the 484 record, `e30e5484`) only. `gh pr list --state merged --search "merged:>=2026-12-04"` lists #817–#821, all loop `sprint/` or `mission/world-iter48x` branches. No open PRs.
- **Idle fingerprint:** the driver's snapshot for this fire (`6557b331…`, head `6ea3cda`, ledger 130, open 3, directives 0, inbox 0, red 0) equals the one 484 recorded. The only reason this fire ran is the 24-hour expiry.
- **Ledger:** `--check` valid (130 rows); `--open` lists D-WORLD-141, D-WORLD-142 and D-WORLD-143. None was filed or resolved since 484.
- **Exclusions** (from rulings and merged PRs, the iter-481 process fix): unchanged from 484. 145 loop scope DONE (#817, #819; republish, restart, grant and M6 are attended). 151 PARKED on D-WORLD-143. 269 Phase 2 on D-WORLD-141. 273 Phase 3 on D-WORLD-142. 272 Phases 2/3 deferred to separate designs with no ruling on the loop track. 274 M1–M3 BUILT attended (#797, #798), M4 exit attended. 275 LANDED. 276 behind 151; 277 behind 276. 286 behind 276 and upstream. 243 V4 loop scope DONE (#806). 150 has only the attended A1 left. 258, 288, 289 hygiene under rule (d) (D-WORLD-109 (2)).
- **External predicate run as a command (Gate 2's blocked-external rule):** row 286's upstream, `gh issue view 2512 --repo sunholo-data/ailang` → `OPEN` (the `--ai-host` AI host-handler, D-WORLD-140 = B); control `#2511` on the same repo read `MERGED`, so the instrument answers.
- **Independent check:** the Gate-2 evaluator (`agent-tool sonnet`, foreground, read-only, 59,036 tok, 13 tool calls) got the sources and the method but **not** the controller's verdict. It returned **NONE** with the same exclusions and ran the #2512 predicate itself (OPEN). Its notes: (1) row 150 still carries long "Was: NEXT … designer + quorum" strings beside its head; the head ("NEXT on this row: the attended A1") governs. (2) D-WORLD-141's default text says "the loop works rows 272/273", which routes nowhere today (272 Phases 2/3 have no design or ruling; 273 Phase 3 is on D-WORLD-142), so it grants no pick. (3) Row 286's head says both "AI host-handler server BUILT attended" (#784, World's NDJSON server) and "S1 waits on" the upstream handler: two different things, and #2512 is the live predicate. (4) `exec-1` still holds the merged branch `sprint/world-iter483-row145-s2`; the next `acquire` resets it.

**Gate 0:**
- Stamped first. Kill switch armed (`mission-world.disabled` absent), `gh` is `sunholo-voight-kampff`, billing CLEAN. The env was read by name, then specific non-secret values.
- Running skill: resolved symlink target `ailang/.claude/skills/mission-control`; `SKILL.md` and all 13 `resources/*.md` byte-identical to ailang `origin/dev` (per-file verdicts; driver pin `de575c0b1`, 0 behind).
- **Directives:** 0 allowlisted on #752 out of 38 comments. The issue-scoped watermark is absent, so this was a whole-issue DEGRADED read. Nothing to `--mark`.
- **Step 6a:** rc 0. #752 has 38 comments and #635 has 51, all the fleet account's, 0 crash notices (control 107:4 ok). The 5 transcript notices on #635 are the 2026-11-27/28 ones already reported (fires `world-1795730668-41608`, `-1795769251-75944`, `-1795786215-30397`, `-1795842267-52962`, `-1795875747-15818`), not new. Watermarks: 1 of 2 readable.
- **Weekly sweep:** not due (#752 was created after Monday 2026-11-30's 07:00 boundary and its first fire ran it; the next boundary is Monday 2026-12-07).
- **Inbox:** 0 unread for `mission-world`. The global unread list is other agents' traffic.
- Main checkout was 4 commits behind origin (the 484 record); clean tracked tree, fast-forwarded with `--ff-only`.

**Gate 1:**
- Gate-1 base `e30e5484e0050be801b21145ad2d229ed34f56ee@2026-12-05T14:09:46Z`; local `dev` equals `origin/dev`.
- Dev CI at `e30e5484`: `CI` success; `commits/<sha>/check-runs` checks=4, 0 not-green.

**Died-mid-flight:** none. 484 merged its record (#821) and recorded the idle fingerprint; the six fires between (2026-12-04 15:08 → 2026-12-05 11:08) each logged "nothing changed since the last no-pick fire — idle, nothing spent". The record-1 slot held 484's merged branch and was reset by `acquire`. The main checkout carries the same two untracked attended paths as before (`.wt-world-iter427-record/`, `_preview/`).

**Designer / planner / executor:** not spawned. A no-pick iteration has no doc, plan or code, so the routing table sends them nothing. No spawn was attempted, so none failed.

**Routing evidence:** base=e30e5484e0050be801b21145ad2d229ed34f56ee@2026-12-05T14:11:44Z (Gate 4; Gate-1 base the same SHA @14:09:46Z). Fire `world-1796479714-15095`. Ration gate blocked buckets: anthropic, google (anthropic quota unreadable, so the driver probed the lane; probe ok). Codex quota window `state=ok`, used 19.0% against 31.6% allowed (start margin 2.0 pp). `MISSION_ROUTING_NOTE` empty.
- Controller `claude:claude-opus-5-5` (tok: not reported to the controller).
- Designer `claude:claude-opus-5-5`, planner `codex:gpt-6.2-sol` and executor `codex:gpt-6.2-sol`: resolved, not spawned (0 tok).
- Evaluator Agent `sonnet` (`agent-tool`): Gate 2 59,036 tok; the record judge's tokens are in the follow-through. Generator ≠ judge: opus controller, sonnet judge. No fallbacks.
- Quorum: none (no doc). Metered $0.

**Ruled out:**
- Picking 150, 151, 156, 243, 258, 269, 272, 273, 274, 275, 276, 277, 286, 288 or 289, for the measured reasons above.
- Reading D-WORLD-141's default ("the loop works rows 272/273") as a pick: neither row has loop-routable scope today.
- Sprinting the 482/483 judge carries (R1-N1 to N3, F3 to F5, R1-F2): D-WORLD-109 (2) says log, not row, and rule (d) forbids side work.
- Rotating the log: 24 live entries with this one, below about 40. The index was regenerated with `--index-only`.

**Frictions (for the retro):** none new. The 24-hour expiry costs one full no-pick fire per day while Mark's three decisions stay open; that is the driver's designed ceiling (Gate 5 IDLE RECORD: "A record older than 24 h forces a full fire"), not a defect.

**Next:** answering any of D-WORLD-141, 142 or 143 unblocks loop work. For example, 143 = A leads to row 151 r5 (the ruling plus the narrow fixes verbatim), one re-quorum, then an S1 plan. Otherwise the idle fingerprint holds, and identical fires exit at the driver's pre-check until the next 24-hour expiry.

**Follow-through (record judge):** Agent `sonnet`, fresh read-only context (37,187 tok, 6 tool calls), on `27490bb8`: **PASS 93, 0 blocking.**
- It re-derived rotation integrity (3 stamps; the 482 line byte-identical in the archive; queue row control intact), both heading formats, the merge list since `cb12ce08`, the 3 OPEN ledger rows (130 valid), upstream #2512 OPEN, the driver's expiry and quota lines, and dev CI 4/4 at `e30e5484`.
- Non-blocking: the queue has no machine-listable status column, so its NONE check spot-checked the named rows plus the ledger; it could not verify the metered spend or the judge count from first-party sources (both are the controller's own spawn record).
- Gate-2 judge 59,036 tok + record judge 37,187 tok = 96,223 evaluator tok this fire.

## 486 — 2026-12-06 — no pick: rule (d) block report; inputs changed attended (row 290 queued with D-WORLD-144 resolved both A; PRs #823–#825 merged), but row 290's M0 needs Mark's World setup (a PLE exec profile with a Python command, a minted episode) and PR #824 built row 151's path A while D-WORLD-143 is still OPEN; the independent Gate-2 judge returned NONE on its own derivation; undegraded, so Gate 5 records the idle fingerprint [ADMIN]

**Kind:** no-pick iteration. The driver logged `inputs changed since the last no-pick fire … proceeding with a full fire` at 15:08:03 (head `8cc99c8`, ledger 131, open 3). The changes were all attended. None makes a row loop-routable, so standing rule (d) applies (D-WORLD-46 = A). The deliverable is this record: the STATUS stamp (483 moved to the archive), this entry, the regenerated index and the dashboard. An independent judge reviews the record commit before merge. Gate 5 records the idle fingerprint. Undegraded fire, no lane park. #752 is still this week's thread (Monday 2026-12-07 07:00 local has not passed; 40 comments), so no rotation and no weekly sweep.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. Daily OS v1 (D-WORLD-130): the loop track's buildable parts are done through row 145. Row 290 opens a new attended-first track (World under an external AILANG harness for six-hour PLE tasks).

**Pick and why:** none. Clause map at `0b418b8d`: clauses 1–7 MET, so there is no UNMET clause and no critical-path row. Row 290 cites clauses 3, 4 and 5, all MET.
- **Since 485's Gate-1 base `e30e5484`:** #822 (the 485 record), #823 `feat/app-chaining-from-outputs` (app chaining from outputs, A2UI view auto-fetch on the surface), #824 `feat/row151-agent-a2ui-views` (commits `3cc1ba3c`, `1acc7584`), #825 `world/world-agy-2612061332` (an agy episode: top navigation and URL routing in App Mode), and two direct commits, `c24b07c8` (row 290 design r0) and `1ec5f02c` (row 290 + D-WORLD-144). Open: #826 and #827, both `world/world-agy-*` episode branches from attended work, not this loop's; left alone (Gate 2 PR-attribution rule (c)).
- **Row 290 (`w-external-harness-long-horizon`, D-WORLD-144 RESOLVED: D-EXT-1 = A, D-EXT-2 = A conditional on M0), per milestone:**
  - **M0** must time the pilot's steps "through `workspace-exec` and `ailang-run` in a minted episode" with the task venv warmed (design §4). Measured this fire: the live daemon's `/v1/health` `exec_tools` are `ailang`, `go`, `gofmt`, `grep`, `ls`, `node`, `sh` (no Python), and `~/.ailang-world-exec/profiles/` holds 10 profiles (plus one `.bak` file), none for PLE. Minting is `session new` / `episode start` with a y/N, and QUICKSTART lists `allowance`, `approver`, `session`, `service`, `serve` among the commands that "stay at a terminal". The companion (`ailang` `m-eval-long-horizon-ple.md`, Phase 2) says the World backend "waits on the attended World setup (PLE exec profile with a `py` command, daemon restart, launch presets, allowance grants)". So M0 is not loop-runnable today.
  - **M1** sizes its budgets from M0, and its AC2 smoke episode needs a mint. **M2** is a six-hour soak in a minted episode (the design sizes it for an attended session). **M3/M4** are conditional on M0, and M3 also needs row 145's attended long-lane activation.
  - A proxy M0 (timing Python under `srt` outside World, on synthetic steps) was considered and ruled out below.
- **Ledger and code disagree on D-WORLD-143 (row 151).** The ledger row is OPEN, "Default if unanswered: row 151 stays parked and nothing is built". PR #824 (merged 2026-12-06 12:22Z, attended) opens "Implements Row 151 (D-WORLD-143 = A)" and adds `host/surface/views.go` (the 15-component `world/a2ui-view/v1` catalog, caps, revisions), `host/daemon/surface_views.go` and the `POST /surface/episode-views.json` commit route (moved by `1acc7584` to keep the frozen `/v1/` table). No allowlisted directive and no ledger commit records the ruling. The recording contract forbids inferring a resolution from code, so D-WORLD-143 stays OPEN and row 151 stays PARKED. Mark is asked to record it (Gate 5).
- **Exclusions,** re-derived from rulings and merged PRs: 145 loop scope DONE (#817, #819; republish, restart, grant and M6 are attended). 151 on D-WORLD-143 (above). 269 Phase 2 on D-WORLD-141. 273 Phase 3 on D-WORLD-142. 272 Phases 2/3 have no design or ruling on the loop track. 274 M1–M3 built attended, M4 exit attended. 275 LANDED. 276 behind 151; 277 behind 276. 286 behind 276 and upstream. 243 V4 loop scope DONE (#806). 150 has only the attended A1 left. 258, 288, 289 hygiene under rule (d) (D-WORLD-109 (2)). 290 as above.
- **External predicate run as a command:** `gh issue view 2512 --repo sunholo-data/ailang` → `OPEN`; control #2511 → `MERGED`, so the instrument answers.
- **Independent check:** the Gate-2 evaluator (`agent-tool sonnet`, foreground, read-only, 59,253 tok, 7 tool calls) got the sources and the method but **not** the controller's verdict. It returned **NONE** with the same exclusions, decomposed row 290 M0–M4 with the same prerequisites, ran the #2512 predicate itself (OPEN, control MERGED), and independently raised the #824 / D-WORLD-143 disagreement. It also called a proxy M0 scope the loop inventing scope.

**Gate 0:**
- Stamped first. Kill switch armed (`mission-world.disabled` absent), `gh` is `sunholo-voight-kampff`, billing CLEAN. The env was read by name, then specific non-secret values.
- Running skill: resolved symlink target `ailang/.claude/skills/mission-control`; `SKILL.md` and all 13 `resources/*.md` byte-identical to ailang `origin/dev` (per-file verdicts; driver pin `e2e4c0afa`, 0 behind).
- **Directives:** 0 allowlisted on #752 out of 40 comments. The issue-scoped watermark is absent, so this was a whole-issue DEGRADED read. Nothing to `--mark`.
- **Attended ledger edit:** D-WORLD-144, created and RESOLVED in `1ec5f02c` (direct push to dev, 13:26 local). `mission_ledger_provenance.sh --id D-WORLD-144` → `verdict=fleet flip=1ec5f02c creation=1ec5f02c`. On this rig the fleet bot is also the identity of Mark's attended sessions, the commit body quotes Mark's ruling, and no World fire was live at 13:26, so the row is **not re-opened**; flagged here, as log 461 did for D-WORLD-140. Acknowledged in the report.
- **Step 6a:** #752 has 40 comments and #635 has 51, all the fleet account's, 0 crash notices (control 107:4 ok). The 5 transcript notices on #635 are the 2026-11-27/28 ones already reported, not new. Watermarks: 1 of 2 readable.
- **Inbox:** 0 unread for `mission-world`. The global unread list is other agents' traffic.
- Main checkout was 2 commits behind origin (`1ec5f02c`, #825); clean tracked tree, fast-forwarded with `--ff-only`.

**Gate 1:**
- Gate-1 base `0b418b8da79b77ea1547cec373454967aa6db488@2026-12-06T14:11:04Z`; local `dev` equals `origin/dev`.
- Dev CI at `0b418b8d`: `CI` success; `commits/<sha>/check-runs` checks=4, 0 not-green.

**Died-mid-flight:** none. 485 merged its record (#822). The fires since logged idle exits until this one. The main checkout carries the same two untracked attended paths as before (`.wt-world-iter427-record/`, `_preview/`).

**Designer / planner / executor:** not spawned. A no-pick iteration has no doc, plan or code, so the routing table sends them nothing. No spawn was attempted, so none failed.

**Routing evidence:** base=0b418b8da79b77ea1547cec373454967aa6db488@2026-12-06T14:14:27Z (Gate 4; Gate-1 base the same SHA @14:11:04Z). Fire `world-1796566125-3759`. Ration gate blocked bucket: anthropic (quota unreadable, so the driver probed the lane; probe ok). Codex quota window `state=ok`, used 21.0% against 31.6% allowed (start margin 2.0 pp). `MISSION_ROUTING_NOTE` empty.
- Controller `claude:claude-opus-5-5` (tok: not reported to the controller).
- Designer `claude:claude-opus-5-5`, planner `codex:gpt-6.2-sol` and executor `codex:gpt-6.2-sol`: resolved, not spawned (0 tok).
- Evaluator Agent `sonnet` (`agent-tool`): Gate 2 59,253 tok; the record judge's tokens are in the follow-through. Generator ≠ judge: opus controller, sonnet judge. No fallbacks.
- Quorum: none (no doc routed; row 290's r0 was not picked, so quorum-at-pick did not run). Metered $0.

**Ruled out:**
- **A proxy M0 for row 290** (timing Python steps under `srt` outside World, or on synthetic steps). The row and design specify the measurement through `workspace-exec` and `ailang-run` in a minted episode; a proxy would be the loop inventing scope and would not measure the broker path the 9 s cap sits on. Also, building the task venv from PLE task files risks the pilot's fair-play rule (no person or agent reads grader files) without the pilot's own driver doing the copy.
- **Treating #824 as resolving D-WORLD-143**: the ledger contract forbids inferring a ruling from code.
- Picking 150, 151, 243, 258, 269, 272, 273, 274, 275, 276, 277, 286, 288 or 289, for the measured reasons above.
- Touching open PRs #826/#827: attended agy episode branches, not attributable to this loop.
- Rotating the log: 25 live entries with this one, below about 40. The index is regenerated with `--index-only`.

**Frictions (for the retro):** none new for the skill. Process note: attended code landing under an OPEN ledger row (#824 under D-WORLD-143) is a new shape for this mission; the loop's only correct move is to ask for the ruling, which this record does.

**Next:** Mark recording D-WORLD-143 (A, as #824 built) unparks row 151; the next fire then re-derives which row-151 slices #823/#824 already cover before planning the rest (and row 276 behind it). Mark's row 290 setup (PLE exec profile with a `py` command loaded by the daemon, a launch preset and a standing allowance) makes M0 runnable. Otherwise the idle fingerprint holds until the next 24-hour expiry.

**Follow-through (record judge):** Agent `sonnet`, fresh read-only context (47,351 tok, 5 tool calls), on `1e34731f`: **PASS 90, 0 blocking.**
- It re-derived rotation integrity (3 stamps; the 483 line byte-identical in the archive; charter 6,459 lines before and after; row `290.` present), both heading formats, the merges since `e30e5484`, #824's body and two commits, the 3 OPEN ledger rows (131 valid), D-WORLD-144's provenance (`verdict=fleet`, flip = creation = `1ec5f02c`), the log-461 precedent, #2512 OPEN (control #2511 MERGED), the daemon's `exec_tools` (no Python), dev CI 4/4 at `0b418b8d`, and the codex quota line.
- Non-blocking, applied before push: the profiles directory holds 10 profiles plus one `.bak` file, not 11 profiles. Not verifiable first-party by the judge: "no World fire live at 13:26", metered $0 and the judge token counts (the controller's own spawn record).
- Gate-2 judge 59,253 tok + record judge 47,351 tok = 106,604 evaluator tok this fire.

## 487 — 2026-12-06 — row 291 `w-package-scoped-grants` picked (filed attended NEXT, design first; rows 292/294/295/277 found built or designed attended since 486); design r0 → r1 → r2 (carve-out), pick-time quorum BLOCKED 2/2 present on r0 and r1; judge sonnet PASS 84 on the design; S1 sprint plan landed (judge PASS 80); D-WORLD-145 filed (A recommended); the codex designer was refused by a provider content filter and both Ollama lanes hit the weekly limit [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291 (package-scoped write grants for an AILANG package swarm under World) now has a measured design and a ready S1 plan: the scoped mutation is the pinned `policy-tool` child re-rooted at the package directory, with host-side checks only.

**Pick:** row 291, tagged NEXT and filed attended 2026-12-06 (Mark: "yes put it in the queue rows"); no ruling excludes it.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 132 rows after this record, 4 OPEN (D-WORLD-141, D-WORLD-142, D-WORLD-143, D-WORLD-145 filed here).
- **Attended merges since 486, mapped to rows (charter rule (b), iter-481):** #831 built row 292 (`cc671867`); #830 is row 294's r0 design (`3da04bcc`); #833 and #836 are row 295's r0 design and M1 (`600b4d10`, `cbecb294`); #837 is row 277's r0 design (`aa6e0bde`), with M1 built attended in PR #838 (merged `31584875` during this fire); #826, #827, #829, #832, #834, #835 are attended agy episode fixes with no queue row; direct commit `1216b036` queued rows 291–293. Rows 292, 294, 295 and 277 heads now say so.
- **Other NEXT rows:** 290 still needs Mark's PLE exec-profile setup (unchanged since 486); 292 built; 294 waits on its own §7 decisions; 295 M2 has no approved design; 277 is attended. 151/276/286, 269 Ph2, 273 Ph3 unchanged on D-WORLD-143/141/142.
- **Independent Gate-2 judge** (sonnet, given the sources and not the controller's verdict): `PICK row 291, design first`, calling it a judgment call against a strict reading of rule (d); its merge→row map matches the one above.
- **Gate 0:** `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent; 0 allowlisted directives on #752 (42 comments, all the fleet account's; watermark file absent → whole-issue read); step 6a rc 0, 0 crash notices (control 107:4), the same five #635 transcript-scan notices as earlier fires (fires `world-1795730668-41608` … `world-1795875747-15818`). Weekly sweep not due (next boundary Monday 2026-12-07).
- **Gate 1:** base `aa6e0bde` (= origin/dev); all 14 skill files match `ailang` origin/dev in both the resolved and pinned copies. Open PRs #838 and `fix/ple-smoke-refusal-and-approve-await` are attended, not this loop's.

**Routing evidence:** base=aa6e0bde16f8e25daf8f03d8658a91a9babb178b@2026-12-06T18:09:32Z
- Resolver: designer `recipe claude:claude-opus-5-5 declared:provider-pin` (seed); the rotation's next entry after 482's `claude:claude-opus-5-5` is `codex:gpt-6.2-sol` (probe rc 0) — followed; pointer now `codex:gpt-6.2-sol`. planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`. executor `recipe codex:gpt-6.2-sol` — not spawned (no build this fire). evaluator `agent-tool sonnet declared:alias-pin`.
- **Dead lanes, recorded with `mission-lane-dead.sh`:** designer `codex:gpt-6.2-sol` on the r1 revision — rc 1, the provider's content filter ("This content was flagged for possible cybersecurity risk", twice) while building a policy-tool symlink-escape fixture; designer `pi:ollama/glm-5.3:cloud` and `pi:ollama/kimi-k3:cloud` — probe rc 0 but a 429 "reached your weekly usage limit" (the same bucket made the oc-glm-5-3 and oc-kimi-k3 quorum seats unreachable). r1 then ran on the chain's next link `pi:openrouter/z-ai/glm-5.3` (`mission_pi_run.sh` verdict `ok`, 245 s, fenced).
- The standing request asked for every role exactly as the routing table specifies, with the evaluator required. Designer and planner ran on their resolved lanes (via the recipes the table names; the Agent tool is not a valid path for a provider-pinned role); the evaluator ran through the Agent tool three times (Gate 2, design, plan). **No role was skipped; the judge ran on every artifact that lands.**
- Token use: controller `claude-opus-5-5` (tok: not reported) · designer `codex:gpt-6.2-sol` r0 214,232 + failed r1 83,675 · designer `pi:openrouter/z-ai/glm-5.3` r1 56,170 in / 26,773 out (1,708,032 cache-read) · planner `codex:gpt-6.2-sol` 175,010 · evaluator Agent `sonnet` 53,488 (Gate 2) + 56,750 (design) + 94,191 cumulative after the plan round (plan).
- **Metered:** quorum $0.126 (r0 $0.064, r1 $0.061; the fable seat runs on the subscription), OpenRouter glm r1 $0.436; total $0.56 of the $5 ceiling.

**Design** (`design_docs/planned/w-package-scoped-grants.md`, r2):
- **r0** (`5034a94a`, codex): option A (package grants in one shared worktree) over B (worktree per package) and C (per-agent OS profile), with a broker-native Go file-mutation engine. Quorum **BLOCKED 2/2 present** (artifact `…T18-26-12Z`): fable and gemini both — a second Go mutation engine beside the pinned child, re-rooting the child never weighed; unverified anchors.
- **r1** (`57b57b11`, glm-5.3 via OpenRouter): measured option D with the pinned v0.64.1 child (V24–V25, R1–R11) and adopted it — no Go mutation code; host keeps only the root-identity, nested-package and missing-leaf checks; added V26–V30. Re-quorum **BLOCKED 2/2 present** (artifact `…T18-35-52Z`), both on one surface: D's path frame (worktree-relative arguments vs a package-rooted child), a textual nested veto, build-time-cached checks; fable also the leaf mkdir ordering.
- **Controller measurements before r2 (rule 3f), pinned v0.64.1 child, World's own `RenderEpisodePolicy`:** V31 an unrewritten `packages/san/x.ail` lands at `packages/san/packages/san/x.ail`; R12 an in-root link `alias -> sub` and R13 a case variant `SUB/` both write into the nested package `sub/`; V32 `RebaseProtectedForSandbox` (`exec_protected.go:261`, `TestProtectedRebase` ok).
- **r2** (`8d72056a`) = the narrow-refinement carve-out: neither objection disputes D and both carry a concrete fix; §3.3a applies both verbatim (prefix check and strip, a per-request no-follow walk under the V26 fold, empty-remainder refusal), §3.4 the leaf ordering, S2 the mutants and arms. The judge (sonnet PASS 84, 0 blocking) reproduced V31/R12/R13 on its own fixture and found one controller error, fixed in `6ea14db1`: the unrewritten frame is not a `packageSourceContains` law row (that path is beneath the root, so the law is true there; only the Go strip catches it), plus stale build-time wording in §3.3/§4/§8.

**Plan** (`w-package-scoped-grants-s1-sprint-plan.md` + JSON, `6b3eace7`; codex, one round): M1 grammar and issuance refusals (~233 lines), M2 the four `.ail` contracts with parsed Go drift tests and the verify-gate censuses (~254), M3 the bind-time selector with exact-triple checks and live dispatch disabled (~282). The planner verified the bounded slash + non-empty-remainder prefix contract on v0.64.1 (`ai-check`), with the slash-removed mutant producing a counterexample. Its in-sandbox `verify_ail.sh` rc 1 (PUB011 "Extra data") is the known observatory.db pollution: the controller's outside re-run with an isolated `AILANG_STATE_DIR` is rc 0 (9/9 package steps, 16 identities, 1048 se-tools tests). Judge: sonnet PASS 80, 0 blocking; it rebuilt the prefix contract on v0.64.1 (`ai-check --strict` verified; the `ensures` restates the body, so the named rows and mutants carry the weight, as the plan says) and spot-checked five mutants as killed. Its fixes were applied in `0b02fae9`: G6 runs with an isolated `AILANG_STATE_DIR` and its baseline is rc 0; the S1 staging refusals (issuance disabled, descriptor stays inert) are labelled S2-reversible; design §5 notes the empty-remainder refusal.

**CI:** dev `aa6e0bde` — 1 check success and the three Go jobs pending at Gate 1 (docs-only merge #837). This fire lands docs only (design, plan, record).

**Ruled out:**
- Picking NONE under rule (d): no ruling excludes row 291, and the independent judge derived the same pick.
- Picking row 292: built attended (#831). Row 294: its own decisions are open. Row 277: attended (#837 design, #838 M1 merged during this fire).
- A third design round instead of the carve-out: both r1 objections were narrow with verbatim fixes and neither disputed D.
- Executing S1 this fire: D-WORLD-145 (A vs one worktree per package) decides whether S1's grammar is needed at all; the default lets the next fire build it.
- Treating the planner's `verify_ail.sh` rc 1 as a red base: refuted outside the sandbox.

**Logged, not sprinted:** none.

**Frictions (for the retro):**
1. **A provider content filter killed the codex designer mid-revision** — a sandbox-escape fixture (symlinks, `..`, root swaps) reads as offensive security to OpenAI's filter. First instance; the lane was right to be recorded dead, and the pi fallback worked.
2. **Ollama Cloud's weekly limit took out two designer lanes and two of the four quorum seats again** (third fire after 482/480); every round had two voters.
3. **The controller wrote a wrong law row while applying the carve-out** (the unrewritten frame as a `packageSourceContains` row); the judge caught it. The carve-out is controller-authored text and needs the judge exactly as a designer's revision does.

**Next:** if D-WORLD-145 is answered A, or unanswered at the next full fire (default A), execute S1 M1–M3 (`codex:gpt-6.2-sol` executor, isolated `AILANG_STATE_DIR` for the pinned gate) → judge → land. If B, park row 291 for a worktree-per-package design.

## 488 — 2026-12-07 — row 291 `w-package-scoped-grants` S1 (M1–M3) built under D-WORLD-145's default A: grammar + staged issuance refusals, four Z3-verified `.ail` laws with Go mirrors, an inert bind-time selector; every plan gate green outside the sandbox; judge sonnet PASS 88, 0 blocking; PR #843 [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291's S1 groundwork exists and is inert by construction. Package grants now have a grammar and four verified laws, but cannot be issued or used.

**Pick:** row 291 S1, the Next named by 487's record. D-WORLD-145 (A: package grants in one worktree; B: one worktree per package) was unanswered at this fire. Its recorded default is "A — the loop executes S1 at its next full fire", so this is a default, not a ruling, and the row stays OPEN.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 132 rows, 4 OPEN (D-WORLD-141, D-WORLD-142, D-WORLD-143, D-WORLD-145).
- **Since 487's base `aa6e0bde`:** #839 (attended ple-smoke fixes), #840 (487's own record), #841 (row 277 M1b, `host/projection`) and #842 (row 295 M2, `host/surfacepage`). None touches an S1 file, so the plan's apply parent still holds.
- **Gate 0:** `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent; 0 allowlisted directives on #752 (43 comments, all the fleet account's; the watermark file is absent, so the whole issue was read); step 6a rc 0, 0 crash notices (control 107:4), the same five #635 transcript-scan notices as earlier fires (fires `world-1795730668-41608` … `world-1795875747-15818`). The weekly sweep is not due (the boundary is Monday 2026-12-07 07:00).
- **Inbox:** 3 unread on `mission-world`. Two came from attended World sessions (row 290's `ple.json` profile is live; #839 opened). One came from the PLE harness (`cli`) with feedback on #839. Recorded on row 290, not routed: it is not a directive, and nothing in it outranks the queue.
- **Gate 1:** base `4a6080ef` (= origin/dev); all 14 skill files match `ailang` origin/dev in both the resolved and the pinned copies. No open PR from this loop.

**Routing evidence:** base=4a6080efc7e9bec0d38f4df088658011a5e1b1b9@2026-12-06T23:17:27Z
- **Resolver:** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. Designer and planner were not spawned (design r2 and the S1 plan landed at 487).
- **Executor:** `codex:gpt-6.2-sol`, one 30-minute-capped run per milestone, codex probe rc 0. M1 rc 0 (172,002 tok), M2 rc 0 (164,315 tok), M3 rc 0 (155,634 tok). Each run snapshotted to `.snap/M<k>/`. The controller committed each milestone after `cmp`-checking every file against its snapshot, because the codex sandbox cannot commit.
- **Evaluator:** Agent `sonnet`, foreground, in its own `judge` slot at `604dc522` (126,907 tok, 31 tool calls, 7.1 min). generator ≠ judge: cross-vendor.
- The standing request asked for every role as the routing table specifies, with the evaluator required. Every role this pick needed (executor and evaluator) ran on its resolved lane. The designer and planner had nothing to do. **No role was skipped, and the judge ran on everything that lands.**
- Token use: controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` 491,951 (three runs) · evaluator Agent `sonnet` 126,907.
- **Metered:** $0. Codex 24.0% used of 31.6% allowed at Gate 3 (resets 2026-12-10).

**Build** (branch `sprint/world-iter488-row291-s1`, PR #843):
- **M1** `218f55e1` (+338/−1): `host/broker/package_scope_codec.go` holds one `ValidateGrantScope` used by `parseGrant` and by a new `Capability.UnmarshalJSON`. `parseGrants`, `mintRecorded`, `MintFromAllowance` and `MintOperatorStart` refuse reserved scopes before any side effect. `ResolveContext` denies a stored credential carrying one, including an expired one. Executor: 19/19 named mutants killed. Out of its own initiative it also found that `TestMint_GrantsRoundTrip` (effect names only) misses a scope rewrite.
- **M2** `dc011019` (+184/−10): `se_tools/package_scope` has four laws. `ai-check --strict` verifies all four on pinned v0.64.1, and 24/24 named rows pass. Also in M2: Go mirrors, a `packageSourceRemainder` frame rewrite, `TestPackageScopeLawDrift`, and the `semantic-laws.json` binding plus `ratchet.scope`. `verify_ail.sh` now counts 39 modules and 1,072 se-tools rows, and the verifygate census is 41/39. Executor: 39 named + 20 Go counterpart mutants killed.
- **M3** `604dc522` (+317/−19): `Allows` gets a selector path for cost-zero Write/Delete only. `Manifest.TransitionID` is filled from the registry snapshot. `validateFileSelector` checks the exact triples, and the private resolver refuses expired and ambiguous grants. Staging refusals sit in `validateRequirement` and in `Session.invoke` (replay exempt). Also changed: `host/authority/mint_test.go`, off the M3 list, so that it compares whole grants. Executor: 26/26 named mutants killed. Cumulative size is ~869 changed lines against the plan's 850-line cap (estimate 769).
- **Judge follow-up** `80164937` (test only, +2): a legacy row `" /Tmp/B/ x "`. Measured red under JSON-decode `ToLower`, CLI `ToLower` and CLI `TrimSpace` of non-reserved scopes, then restored green.

**Verification** (controller, outside the sandbox, pinned v0.64.1, isolated `AILANG_STATE_DIR`):
- **Executor-side full-package runs are not evidence:** all three codex runs reported their full-package gate rc 1 as UNINFORMATIVE UNDER SANDBOX (loopback binds and `ps` denied; M1 also saw `TestOrdinaryOverflowCarriesNoESRCH` fail on base sources in the sandbox). Only the controller runs below count.
- **Pristine base `4a6080ef` (rule 3e):** G1–G5 and G8 rc 0; G6 `verify_ail.sh` rc 0 (16 proofs, 42 kernel tests, 1,048 se-tools rows); full `./host/broker ./host/authority ./cmd/ailang-worldd` rc 0 (broker 284 s, cmd 364 s). Without `AILANG_BIN`, the cmd package refuses (`TestOutcomeRecordRefusals`: "AILANG_BIN unset … never skip"). That was a directive bug of mine, corrected before M1 ran.
- **M1 `218f55e1`:** G1, G3 and G5 rc 0. A full `go test ./...` run *concurrent with the codex M2 run* timed out `cmd/ailang-worldd` at 10 m and timed out the `host/verifygate` default-flow fixture at its 10 s deadline. Both passed later on the quiet M3 run, so they were load, not code.
- **M2 `dc011019`:** G1, G4, G5, G6 (1,072 rows), G8, G9a/b and `semantic_share.sh` all rc 0.
- **M3 `604dc522`, plan acceptance list:** G1, G2a/b, G3, G4, G5a/b, G6, G7, G8, G9a/b rc 0; `go build ./...` and `go vet ./...` rc 0. `go test ./...`: 45 packages ok and one red, `host/daemon` `TestCommitInvocationReceiptIdentity/A_landed_uncertain_then_B_on_top` (`commit_budget_test.go:323` HeadConflict, the row-265 signature). Run alone with `-count=10` it passed 10/10 on both `604dc522` and base. S1 has no `host/daemon` diff. Recorded as row 265 instance 6, its first non-race one.
- **Judge (sonnet) PASS 88/100, 0 blocking.** It re-ran 40 mutants itself across M1–M3 and the `.ail` laws, all killed except the ones it built wrongly and redid, and checked non-vacuity per milestone. Its traces found the staging closed on every live path (`parseGrants` via `session mint`, `sessionNewGrants`, the three typed mints, the resolver, `validateRequirement`, `Session.invoke`), with replay exempt. It also found `Capability` is JSON-decoded only from grants, while requirements use `Requirement`, so the selector is not blocked in requirements. Non-blocking: (1) the weak legacy-bytes witness, closed by `80164937`; (2) the `ensures` restate the bodies (the plan prescribed this); (3) the Go mirror accepts `root=""` outside the `.ail` `requires` (latent until S2); (4) `episode status` fails the whole listing on one stored package grant (unreachable in S1); (5) `empty_declaration` panics rather than refusing when the `len != 1` check is removed; (6) size and the off-list test file; (7) `GRAMMAR-ISSUE-SELECTOR` is an equivalent mutant. Items (3) and (4), plus the undecoded `approval.FactGrant`/`approval.Grant`, are carried into row 291's S2 head.

**CI:** dev `4a6080ef` 4/4 checks success at Gate 1. PR #843 is gated by Gate 3b. The verdict is in the report.

**Ruled out:**
- Waiting for an answer on D-WORLD-145 before building: its recorded default is A, and S1 is inert groundwork that a B answer would park, not unwind.
- Re-planning or re-quorum: no S1 file changed since the plan's apply parent, and the plan's gates were re-baselined green on `4a6080ef`.
- Attributing the M1 full-suite reds (cmd timeout, verifygate 10 s fixture) to M1: they appeared only while codex ran M2 in parallel, and the same packages passed on the quiet cumulative run.
- Attributing the `host/daemon` red to S1: untouched package, and 10/10 alone on branch and base.
- A second judge round for `80164937`: it is a 2-line test addition, proven by three mutants and the pristine re-run. The judge's verdict covered every production line.

**Logged, not sprinted:** the PLE harness's three #839 follow-ups, recorded on row 290.

**Frictions (for the retro):**
1. **My own directive's full-package gate was red at base before baselining.** `cmd/ailang-worldd` refuses without `AILANG_BIN`. Codex-lane false-green (4) caught it, because I baselined before sending.
2. **Running `go test ./...` beside a codex run made two timing reds.** Overlapping the controller's full suite with the executor's sandboxed gates saves wall-clock but costs a re-run. Run the full suite only on a quiet machine.
3. **Row 265's flake is not `-race`-only.** It fired in a non-race full run under load. That is the first measurement against the iteration-226 hypothesis, which names `-race` CPU contention specifically.

**Next:** row 291 S2's sprint plan (planner) at the next full fire, unless D-WORLD-145 = B, which parks S2 for a worktree-per-package design.

## 490 — 2026-12-07 — row 291 `w-package-scoped-grants` S2a (M1–M5) landed: iteration 489's orphaned build (M1–M4b, dead on the Anthropic weekly limit) verified and committed, M5 scope-keyed A2A built; every plan gate G1–G14 green outside the sandbox; judge sonnet round 1 78 FAIL (law ratchet) → fix → round 2 PASS 90; PR #844 [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291's S2a groundwork exists and is still inert. Package grants now have a shared codec, a verified worker-set law, a per-request path preflight, a scoped child adapter and scope-keyed A2A receipts. They still cannot be issued or dispatched.

**Iteration 489 (credited here; it wrote no record).** Fire `world-1796609319-33289` started 03:08 local. It planned S2a: planner `codex:gpt-6.2-sol` (217,276 tok); plan judge sonnet PASS 79, 0 blocking; controller amendments A1–A8 in `9f95fcf5`. It then ran the executor through M1, M2, M3a, M3b, M4a and M4b, committing all but M4b. The controller then hit `You've hit your weekly limit · resets 6am (Europe/Copenhagen)` and died: slot verdict `CRASHED at=gate-3 rc=1 … elapsed_s=7790`. Nothing was pushed. The driver logged it as `iteration exited rc=1 AFTER recording itself — late kill, work landed`. That is false. The fire's own 03:09:09 fast-forward pulled iteration 488's record into the checkout, and the driver read that heading change as 489's record (ticket below). Gate 0 step 6a therefore found 0 crash notices, and Gate 2's worktree trace (b) is what found the work: slot `exec-1` on `sprint/world-iter489-row291-s2a`, 8 commits ahead of `origin/dev`, plus an untracked `protected_parity_test.go` and its `.snap/M4b` copy.

**Pick:** verify and land iteration 489's S2a (Gate 2's died-mid-flight rule). It is row 291's Next under D-WORLD-145's default A, which is still unanswered, so it is a default, not a ruling.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 132 rows (`--check` valid), 4 OPEN (D-WORLD-141, D-WORLD-142, D-WORLD-143, D-WORLD-145).
- **Since 488's base `4a6080ef`:** only #843 (488's S1 and record, merge `0f202d05`). That is 489's plan apply parent, so the plan still applies.
- **Gate 0:** `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. 0 allowlisted directives on #752 (45 comments, all the fleet account's; no watermark file, so the whole issue was read). Step 6a rc 0, 0 crash notices (control 107:4), and the same five #635 transcript-scan notices as earlier fires (`world-1795730668-41608` … `world-1795875747-15818`). The unread `mission-world` inbox is empty.
- **Weekly sweep (due: first fire after Monday 2026-12-07 07:00):** 2 open issues enumerated (the `gh issue list` length is also 2). Counts across charter / log / status archive / dashboard: `#752: 3 52 8 1`, `#792: 0 0 0 0`. The negative control fired (0), so 1 orphan of 2. #792 (`TestExecProbeForeignListenerOnTheReversePortDoesNotRefuse/control`, filed by iteration 470) was triaged by running it `-count=10` at `6077d41d`: 10/10 pass at load ≈ 5–8, not reproduced. It is queued as row 296 and its verdict was posted on #792.
- **Gate 1:** base `0f202d05` (= origin/dev). All 14 skill files match `ailang` origin/dev. No open PR from this loop. Dev `0f202d05`: CI push success.

**Routing evidence:** base=0f202d056716afc1f34893acc3278927b41fbca6@2026-12-07T06:09:47Z
- **Resolver:** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. Designer and planner were not spawned: the doc is r2, and the plan plus A1–A8 came from 489.
- **Executor:** `codex:gpt-6.2-sol` M5, one 30-minute-capped run, probe rc 0, run rc 0, 96,132 tok. It snapshotted to `.snap/M5/`, and the controller `cmp`-checked all four files before committing. The run reused slot `exec-1` *without* `acquire`, because acquiring would have salvaged and reset 489's uncommitted M4b. The slot was not held by any fire (`held` rc 1).
- **Evaluator:** Agent `sonnet`, foreground, twice, each in its own `judge` slot. Round 1 in `judge-1` at `24859022`: 131,689 tok, 41 tool calls, 13.7 min. Round 2 in `judge-2` at `6077d41d`: 46,050 tok, 8 tool calls, 6.9 min. generator ≠ judge: cross-vendor.
- The standing request asked for every role as the routing table specifies, with the evaluator required. Both roles this pick needed (executor and evaluator) ran on their resolved lanes. **No role was skipped, and the judge ran on everything that lands.**
- Token use: controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` 96,132 · evaluator Agent `sonnet` 177,739 (two rounds). Iteration 489's spend, for the record: planner 217,276 and executor 630,773 (six runs).
- **Metered:** $0. Codex 27.0% used of 38.3% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota --bucket codex`, observed 07:07Z). The driver's 06:08Z banner read 37.5% allowed.

**Build** (branch `sprint/world-iter489-row291-s2a`, PR #844):
- **489's commits, verified rather than re-done:** M1 `115b25d9`, M2 `e058baad`, M3a `74297947`, M3b `ea448cd9`, M4a `8e228e23`, plus 489's controller test commit `6c167d01`.
- **M4b** `634bc628` (test only, +94): `TestProtectedMatcherParity`, Go matcher vs the pinned child, 22 subtests. Committed by this controller after a snapshot `cmp`, G4 rc 0 (120 PASS, 0 SKIP) and G12 rc 0. The `RebaseProtectedForSandbox`-identity mutant reds exactly `scoped-rebase/{ancestor,disjoint,in-scope}`, as 489's executor reported; restored byte-identical.
- **M5** `24859022` (+234/−2): `ScopedInvocationID` and `Call.InvocationScope` in `host/coordinator`. The in-flight map, receipt path and projection refusal log share one key; MCP and the lead keep `InvocationID`. Controller checks: the episode (`^[a-z0-9][a-z0-9-]{0,63}$`), task (`validTaskID`) and package-component (`^[a-z0-9][a-z0-9_-]*$`) grammars all exclude `:`. `Call.Grants` comes from the authenticated binding on A2A and MCP. Nothing splits invocation IDs, and the journal's `<surface>:<ep>:` range scan still covers scoped IDs. Executor: all five plan M5 mutants red on their named rows.
- **Judge fix** `6077d41d` (+35, no production Go): two `ratchet.exempt` rows (`Call.InvocationScope`, `ScopedInvocationID`) in the `EffectInvocationID` class, and `TestPackageA2AInvocationScope`. Dropping the surface guard reds `mcp-keeps-legacy`; dropping the `ValidateGrantScope` conjunct reds `a2a-wrong-effect` and `a2a-misspelled-namespace`. Both mutants run by the controller and restored.
- **Record** `d7b1ce2b`: the sprint JSON's iteration-490 results.

**Verification** (controller, outside the sandbox, pinned v0.64.1, isolated `AILANG_STATE_DIR`):
- **Pre-M5 baseline:** G6 rc 0 (5 PASS) and G11 rc 0 (3 PASS, both new names absent), matching the plan. Done before the directive went out (codex-lane false-green (4)).
- **At `24859022`:** G1–G7 and G9–G14 rc 0. **G8 rc 1:** `TestLawRatchetHoldsAtHEAD` failed (`2 problems`). Round 1 of the judge found the same red independently, from its own run, before seeing mine. `go test ./...` also reported reds in `cmd/ailang-worldd` (10 m package timeout), `host/daemon` (10 m) and `host/verifygate` (the default-flow fixture's 10 s timeout), all while the judge ran concurrently at load 12–13.
- **At `6077d41d`:** G1–G14 all rc 0 (G7: 16 required identities, 42 kernel rows, 1,086 se-tools rows, package gate 9/9, PUB011 `uncontracted_exports=3`; G8 3 PASS, `59 policy files, 82 exemptions, 0 problems`; G13 5 verified identities; G14 `tests[]` 38). `go build ./...`, `go vet ./...` and gofmt on the changed files are clean. `go test ./...`: 45 ok. `cmd/ailang-worldd` hit the 600 s default again (load 12–13), then passed alone in 457 s. No file in that package changed.
- **Judge round 1 (sonnet): 78, FAIL**, one blocker: the ratchet. About 45 mutants run, at least two plan rows per milestone and all five M5 rows. Non-vacuity was measured per milestone, by neutering only M2's validator and only M5's ID derivation. Safety: every staging refusal is intact, nothing is wired to the daemon, and nothing writes under `~/.ailang`. It also confirmed A3: a malformed stored row is listed with `grants: []` and `MalformedSessionGrants`.
- **Judge round 2 (sonnet): PASS 90, 0 blocking** (28/26/19/17). BLOCKING-1 and NB-3 are closed. It removed one exemption row, and the ratchet then failed naming exactly that function. **Open, non-blocking, carried to S2b on row 291:**
  - NB-1: `IsReservedGrantScope` case-fold/trim has no test.
  - NB-2: `package_scope_tool.go`'s `CheckPolicyOutsideRoot` fences and 0600 policy mode have no test.
  - NB-4: stale ID-shape comments in `host/daemon/episode_report.go:11,19` and `host/store/invocation_intents.go:46`.
  - NB-5: the plan named `exec_protected_test.go`; the implementation used `protected_parity_test.go`.

**CI:** dev `0f202d05` CI success at Gate 1. PR #844 head `d7b1ce2b`: CI run 47767935063 success, all 4 jobs (`ailang-code verify gate` 1m17s, `go host build + test gate` 13m15s, `go race gate` 12m56s, `go real AILANG binary gate` 14m8s). Merged as `7f4060a4`. The merge commit's CI verdict is in the report on #845.

**Bookkeeping:** the weekly rotation was due (#752 was created 2026-11-30, before this Monday's 07:00 boundary). New thread #845, opened with the weekly report. #752 got "→ continues in #845" (comment count 45 → 46) and is closed. The state files now read `mission-world-gh-issue`=845 and `-prev`=752. On #792, the sweep verdict was posted and the comment count went 0 → 1.

**Ruled out:**
- Re-running 489's milestones: its commits exist, and the cumulative gates plus two judge rounds now cover them.
- Acquiring a fresh `exec` slot: that would have reset `exec-1` and salvaged M4b away.
- Attributing the `verifygate` reds to code. The full-suite one at `24859022` was `TestMissionConfigDefaultFlowIntegration`'s 10 s fixture timeout under load, and the package passed in the quiet `6077d41d` run. The two module-manifest arms that failed once after the fix came from my own call, which lacked the `AILANG_BIN` export; with it, G8 is 3/3 (instrument).
- Attributing the `cmd/ailang-worldd` timeout to S2a: untouched package, 457 s alone. Its headroom under `go test ./...`'s default 600 s is thin on a loaded rig (76%).
- Binding `ScopedInvocationID` / `Call.InvocationScope` to `.ail` laws: they are a constructor and a selection over the shared codec. The one decision (one package root per worker) is already the bound `packageWorkerGrantAllowed` law, and the round-2 judge agreed independently.

**Harness ticket filed:** `driver:late-kill-misreads-ff-pulled-record-as-landed` (`--blocking none`). The FINAL RC NOTICE treats any change of the log's last heading as "this fire recorded itself". The fire's own fast-forward can import the previous iteration's record, which turns a crash into "work landed" and suppresses the crash notice.

**Frictions (for the retro):**
1. **A dead fire was reported as landed.** This is the ticket above, and the second time the self-notice read was blind to a death (step 6a counted 0).
2. **My own secret-scan call was the instrument failure, not the scanner.** I passed the 26 branch paths as an unquoted `$files` in the zsh tool shell. zsh does not word-split, so the scanner got one newline-joined argument and correctly answered `verdict=instrument-failure scanned=0`. With a bash array the same 26 paths scan `verdict=clean scanned=26 hits=0 control=ok` in one call, and each also scanned clean alone. Known class (controller shell is zsh); no scanner ticket.
3. **Running the judge concurrently with the controller's `go test ./...` reproduced 488's friction 2** (load-timed reds). That makes 2 instances, so it gets a process fix: one line under the charter's World-local evidence hygiene says to run the whole-repo suite only on a quiet rig and to treat a concurrent timeout red as load until the package passes alone.

**Next:** a row 291 S2b sprint plan (planner) at the next full fire: issuance, scoped dispatch, provenance/replay and rollout, carrying NB-1, NB-2, NB-4 and the plan's design findings 1–4. Activation stays attended. D-WORLD-145 = B would park S2b for a worktree-per-package design.

## 491 — 2026-12-07 — row 291 `w-package-scoped-grants` S2b sprint plan landed: six milestones that stage the reservation, the attended reuse mint and worker hydration behind the existing fences (package grants still unusable end-to-end), plus an S2c outline; judge sonnet PASS 77, 0 blocking; seven findings reproduced and applied as controller amendments B1–B7 [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291 now has an executable S2b contract. Nothing new is live.

**Pick:** row 291 S2b sprint plan, which was 490's **Next**. D-WORLD-145 is still OPEN, so its default A applies again; that is a default, not a ruling.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 132 rows (`--check` valid), 4 OPEN (D-WORLD-141, D-WORLD-142, D-WORLD-143, D-WORLD-145).
- **Since 490's base `0f202d05`:** #844 and #847 (490's sprint and record), then attended #846 (row 277 M1c), #848 (all six AILANG binary roles moved from v0.64.1 to **v1.0.0-rc.4**), #849, #850, #851, and #852 (mint-request dismiss; merged during this fire). #852 touches `cmd/ailang-worldd/approve.go`, `host/daemon/surface_approve.go` and `host/store/mint_requests.go`; none of the plan's M1–M6 files. Every directive and gate this fire uses the rc.4 pin at `~/.pinned-ailang/v1.0.0-rc.4/ailang` (`AILANG v1.0.0-rc.4`, commit `a3572ea`). CLAUDE.md still names v0.64.1; `pins/ailang-releases.json` is authoritative.
- **Gate 0:** `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. 0 allowlisted directives on #845 (2 comments) and, for the rotation week, on #752 (46 comments); no watermark files, so both issues were read whole. Step 6a rc 0: 0 crash notices on #845/#752 (control 107:4), 0 transcript notices. Weekly sweep already done by 490.
- **Inbox:** 3 unread messages on `mission-world` from attended PLE-harness sessions (one on the stub run end to end plus the `ple-run` preset proposal; one on the first real run, grade 0.136, with four asks; one carrying two follow-ons on #839 (refusals carry no MCP `isError`; provenance records a refused call as `status: "ok"`). All are recorded on row 290, not routed. None is a directive, and none outranks the queue.
- **Gate 1:** base `b70b6ec1` (= origin/dev). All 14 skill files match `ailang` origin/dev, and the pin copy matches the resolved copy. Dev `b70b6ec1`: 4/4 checks success. No open PR from this loop; #852 was attended (merged mid-fire).
- **Orphan traces:** none. The `exec-1` slot holds only 489/490's `.snap/`, and `plan-1` holds 489's two S2a plan files (both landed in #844).

**Routing evidence:** base=712d1dcf3c3127148822d2b921d4f0b5506aa843@2026-12-07T10:37:35Z
- **Resolver:** planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (and `derive-planner-lane.sh` returned the same lane); executor `recipe codex:gpt-6.2-sol declared:provider-pin` (not spawned); evaluator `agent-tool sonnet declared:alias-pin`.
- **Planner:** `codex:gpt-6.2-sol` in slot `plan-1` (detached at `b70b6ec1`). Probe rc 0; run rc 0 in about 20 min under a 30-min cap; 258,686 tok. Directive `/tmp/codex_planner_directive_iter491.txt` (≥200 B asserted, stdin closed). Post-run checks: `jq -e` ok, no `MILESTONE_ID`/`auto-parse failed` placeholders, the plan names the design doc, scratch removed.
- **Evaluator:** Agent `sonnet` in slot `judge-1` at `42fc5294`, background with a bounded controller poll; 121,398 tok, 36 tool calls, 4.4 min. generator ≠ judge: cross-vendor.
- The standing request asked for every role as the routing table specifies, with the evaluator required. Both roles this pick needed (planner and evaluator) ran on their resolved lanes. The designer was not needed (design r2 is quorum-reviewed), and no executor runs on a planning fire. **The judge ran on everything that lands, and the record judge reviews the controller-authored amendments and record.**
- Token use: controller `claude-opus-5-5` (tok: not reported) · planner `codex:gpt-6.2-sol` 258,686 · evaluator Agent `sonnet` 121,398 (plan) + 63,426 (record judge, slot `judge-2` at `72ba846c`, foreground, 12 tool calls: **ACCURATE**, 0 blocking; its notes 1, 3 and 4 applied in the follow-up commit).
- **Metered:** $0. Codex 34.0% used of 40.9% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, observed 10:10Z). Anthropic usage was unreadable (HTTP 429, `[ENFORCED]` unknown).

**The plan** (`42fc5294`, `design_docs/planned/w-package-scoped-grants-s2b-sprint-plan.md` + `sprint_w-package-scoped-grants-s2b.json`), apply parent `b70b6ec1`:
- **M1** credentials schema v12 with an episode- and scope-keyed reservation table, written in the SAME credentials transaction as the credential (design finding 1 resolved: `host/store/credentials.go:531` `BeginTx` … `:555` `Commit`). **M2** physical leaf review, exclusive `os.Root.Mkdir` create and identity-checked cleanup. **M3** the pure `packageReservationOverlap` law (Z3, Go mirror, drift rows; se-tools rows 1,086 → 1,090) and a staged transactional worker mint. **M4** a staged attended `session new` reuse path (fake terminal in tests). **M5** staged worker hydration. **M6** NB-1, NB-2 (scoped policy fences and atomic 0600), NB-4 (comments) and the cut-witness tests.
- **The cut:** S2b ends with package grants unusable end-to-end. The CLI `parseGrants` fence, `mintRecorded`'s reserved-scope guard, the resolver refusal, the descriptor refusal and the broker refusal all stay closed. `TestPackageGrantCutCLIFence`, `TestPackageWorkerHydration/live-resolver-closed`, `TestPackageGrantCutDescriptorFence` and `TestPackageGrantCutBrokerFence` witness each at a public boundary with a positive control.
- **S2c outline:** selector descriptor admission and bound dispatch, handler and per-scope ledger, archived-descriptor and original-request replay (design finding 4), enumeration and coherent enablement, help and docs.
- **Design findings 2, 3 and 4** were settled as directed: a final symlink is refused on Delete (§3.3a); A3 closes episode status; replay validates the archived descriptor and request hash, and selector-free plans replay the legacy way. **New findings 5 and 6:** the terminal lock (file) and the dispatch lock (in-process channel) are different domains; and the landed preflight refuses a missing INTERMEDIATE directory (`packageUnverifiedPath`), so a first write to `packages/san/src/x.ail` under a fresh leaf needs an S2c witness.

**Verification** (controller, outside the sandbox, pinned rc.4, isolated `AILANG_STATE_DIR`):
- **G9** (the planner's `UNINFORMATIVE UNDER SANDBOX` socket gate) at `b70b6ec1`: rc 0, 5/5 PASS, 0 SKIP (`TestEpisodeStatusListsPackageGrants`, `TestSeToolsDescriptorLiveExactEight`, `TestSeToolsMCPEndToEnd`, `TestSeToolsA2AEndToEnd`, `TestCLIAgainstSeToolsDaemon`).
- **G7** `verify_ail.sh`: rc 0; 39 modules, 16/16 identities, 42 kernel rows, 1,086 se-tools rows, PUB011 `uncontracted_exports=3`. This matches the plan's baseline.
- **G13:** red at base as the plan says (`anchor=1 scoped=0` at `episode_report.go:19` and `invocation_intents.go:46`).
- **Instrument failure first:** my first G9/G7 script wrapped both in `timeout`, which this Mac does not have. Both exited 127 having run nothing, while the background task notified exit 0; the per-gate rc files showed it. Re-run with `go test -timeout`.

**Judge (sonnet), round 1: PASS 77, 0 blocking.** It found no refutation of rulings 1–4, re-ran V2, V4, V5, V6, V7, V9 and V10 (all CONFIRMED) and the G1, G8 and G13 baselines, and found no half-wired cut and no unsafe write. Seven non-blocking findings, each reproduced by the controller before it was applied as an amendment (`658d1ca8`):
- **B1:** `host/store/credentials_test.go:121–122` pins `want 11`, so M1's bump reds G1 unless M1 also lists that file. Added. The upgrade-review tests go in M1's check; baselined at `42fc5294`: rc 0, 4 PASS, 0 SKIP.
- **B2:** the rig's volume is case-insensitive (`touch aB; ls ab` resolves), so `REVIEW-SPELLING` is equivalent here. It needs an injected listing seam, and a skip in a new arm counts as a fail.
- **B3:** M3 and M4 run as a/b pairs (the plan's V11 S2a comparators were 223–255 lines for simpler logic).
- **B4:** `DELETE-FINAL-LINK` targets `walkPackageScopeTarget` (`package_scope_preflight.go:94`), and `delete-final-symlink` is a NEW subtest (none exists today). `RESERVED-FOLD` uses the Kelvin sign U+212A.
- **B5:** design finding 6 joins S2c item 2, and S2c needs its own plan (≈1,230 lines).
- **B6:** G13's anchor must stay unique.
- **B7:** credentials v12 is one-way for the installed daemon, and arrives only at Mark's next attended upgrade.

**Ruled out:**
- Executing S2b in this fire. Planning took this slot's budget; iteration 489 died planning and building in one fire; the plan's eight runs are a full fire on their own.
- Re-judging the amendments with a second plan judge. The record judge reviews them, since they are controller-authored text.
- My first B1 gate (`TestOperatorUpgrade|TestOperatorPairUpgrade`). Those names do not exist, and `go test` answered `[no tests to run]` with rc 0. It was caught by baselining with `-v` and replaced with `TestOperatorServiceUpgrade|TestOperatorPairedUpgradeRefusals`.
- Treating #852 as a collision. Its files are disjoint from M1–M6's. M3's request-mint refusal arm reads `host/store/mint_requests.go`, which #852 extended with dismissal; the executor rebases onto it.

**Frictions (for the retro):**
1. **`timeout` is absent on this rig.** A background gate exited 127 and notified exit 0. That is standing rule 7's launcher-vs-work class, caught by the per-gate rc file.
2. **A controller-written gate selected zero tests and returned rc 0.** That is codex-lane false-green (4) aimed at an amendment, caught by baselining.
Both are the controller's own instruments in one fire, so they get one process-fix line under the charter's evidence hygiene: count `--- PASS` against the names selected, and never use `timeout`.

**Next:** execute row 291 S2b M1–M6 (M3 and M4 as a/b pairs: eight `codex:gpt-6.2-sol` runs) at the next full fire, unless D-WORLD-145 = B. The apply parent rebases onto current dev (`712d1dcf` or later). After M1 lands, the live credentials store moves to v12 only at Mark's next attended daemon upgrade.

## 492 — 2026-12-07 — row 291 `w-package-scoped-grants` S2b M1–M3b landed: credentials v12 package reservations, physical leaf review/create/cleanup, the `packageReservationOverlap` law and a staged transactional worker mint, all still unreachable from production; judge sonnet PASS 84, 0 blocking; six surviving judge mutations carried as plan amendment B8 [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291 S2b is 4 of 8 executor runs done (M1, M2, M3a, M3b), plus B8. Nothing new is live.

**Pick:** row 291 S2b execution, which was 491's **Next**. D-WORLD-145 is still OPEN, so its default A applies again; that is a default, not a ruling.
- **Scope:** M1–M3b only. The codex budget and fire length make the remaining four runs (M4a, M4b, M5, M6) the next fire's work.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 132 rows (`--check` valid), 4 OPEN (D-WORLD-141, D-WORLD-142, D-WORLD-143, D-WORLD-145).
- **Since 491's record:** attended #854 (standing-allowances Surface UI), #855 (PLE `allow_missing` and model name; row 290 ask 7b), #856 (connectors-dir in service install), #857 (outcome cost section; row 290 cost ask (a)), #858, #859, #861, #862, #863, #864, #865, #866, #867, #868 (Surface UI and PLE ergonomics), **#860 (all AILANG roles pinned to v1.0.0-rc.5)**, #869 (se-tools `workspace-list` `allow_missing`).
  - The plan was written for rc.4. Every directive and gate this fire used `~/.pinned-ailang/v1.0.0-rc.5/ailang`. CLAUDE.md still names v0.64.1; `pins/ailang-releases.json` is authoritative.
  - #869 and M3a both moved `scripts/verify_ail.sh`'s `EXACT_SE_TESTS` (1086 → 1089, and 1086 → 1090). The merge `09f22b50` resolves it to 1093, and G7 on the merged tree counts 1093.
  - #857 touches `episode_report.go`, which is M6's G13 file, so M6 rebases over it.
- **Gate 0:** `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #845 had 0 allowlisted directives (3 comments, no watermark file, read whole). Step 6a rc 0: 0 crash notices (control 107:4). The weekly sweep was already done by 490.
- **Inbox:** 6 unread on `mission-world`, none a directive, none outranking the queue. All are recorded on row 290 except the harness-resolved ticket:
  - The harness-resolved ticket `driver:late-kill-misreads-ff-pulled-record-as-landed` (fixed upstream by ailang #2669). No World row is tagged with it; acked.
  - studio-ops: #855 and #857 merged.
  - Standing allowance `sa-984bdea5aa89ea0a` granted for `ple-run`.
  - Two PLE feedback messages: trust features ranked 1–7, and a cost addendum (a)–(c).
  - Attended answers to the four PLE asks plus the `ple-run` preset.
- **Gate 1:** base `769c8b8f` (= origin/dev). 0 of the 28 skill files differ, and the negative control fires. Dev's last 4 completed runs were success; the earlier `e8c505c1` red is the row 265 race flake `TestCommitInvocationReceiptIdentity`. No open PR from this loop.
- **Orphan traces:** none.

**Routing evidence:** base=769c8b8fd79a876fb0e0fdefc52e60207adb34d3@2026-12-07T14:11:16Z
- **Resolver:** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. Designer and planner were not needed: design r2 is quorum-reviewed and the S2b plan landed in 491.
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1`, branch `sprint/world-iter492-row291-s2b`. There were four runs, each a probe plus a 30-min-capped `codex exec --sandbox workspace-write`, with stdin closed and the directive asserted at ≥200 B. All four exited rc 0:
  - M1: 162,133 tok.
  - M2: 161,881 tok.
  - M3a: 92,467 tok.
  - M3b: 127,520 tok.
  - The executor made no git writes. It snapshotted to `.snap/M<k>/`, and the controller committed after `cmp` against the snapshot.
- **Evaluator:** Agent `sonnet` in slot `judge-1`, detached at `1454d118`, run in the foreground: 135,270 tok, 33 tool calls, 8.4 min. generator ≠ judge: cross-vendor.
- The standing request asked for every role as the routing table specifies, with the evaluator required. Both roles this pick needed (executor and evaluator) ran on their resolved lanes, with no fallback. **The judge ran on all four milestone commits.** The B8 amendment, the merge resolution and the census pin are controller-authored, so the record judge reviews them.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` 544,001 · evaluator Agent `sonnet` 135,270, plus the record judge (below).
- **Metered:** $0. Codex was 36.0% used of 45.8% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, observed 16:08Z). Anthropic usage was unreadable (HTTP 429, `[ENFORCED]` unknown).

**The landing** (PR #874):
- **`aa353b74` M1:** credentials schema **v12**.
  - Adds `package_reservations`, keyed by episode and scope, with dev/ino stored as decimal TEXT (round-trips `MaxUint64`).
  - `MintSessionWithPackageReservation` writes the reservation in the SAME transaction as the credential, through an identity-checked `ON CONFLICT … RETURNING` upsert. `RevokeSession` leaves it in place.
  - Upgrade v11 → v12 is idempotent. 11 legacy-schema fixtures also drop the new table (amendment B1).
  - 268 changed lines against a 250 cap; accepted by the judge.
- **`3296ee50` M2:** `ReviewPackageReservation`.
  - Walks every ancestor with no-follow directory checks and exact plus folded spelling over an injected listing seam (B2). Then `os.OpenRoot` with an identity check.
  - `Create` revalidates and calls `Mkdir(leaf, 0o700)`. Cleanup is identity-checked `unlinkat(AT_REMOVEDIR)`, returned only for a NEW leaf.
  - The landed preflight's `packageExactEntry` now takes an `fs.FS` and a listing function. The judge confirmed the S1/S2a callers behave as before.
  - 265 lines.
- **`f9ba303b` M3a:** `packageReservationOverlap` in `packages/se-tools/se_tools/package_scope.ail`.
  - Strict slash-bounded containment in either order; equality is the reissue case. Z3 `ensures`, 4 inline rows.
  - Go mirror `PackageReservationOverlap`, bound in `semantic-laws.json`.
  - Drift replay 42 rows / 6 laws; se-tools rows 1086 → 1090.
- **`1454d118` M3b:** private `mintPackageWorker` in `host/authority/package_mint.go`.
  - Validates the whole set and builds the session through the shared `newMintSession` core; `mintRecorded` was refactored onto it with unchanged order and messages.
  - Under the episode and writer locks it re-checks the approved review, applies the overlap law to the episode census, creates or reuses the leaf, commits, and only then delivers the token.
  - A commit error reads back the credential and census before any cleanup. A delivery failure revokes the credential and keeps the reservation.
  - 268 lines. No production caller.
- **`eb4e8521` B8**, **`09f22b50`** merge of dev `ba9fa859`, and **`e0be1bab`**, the census pin (below).

**Verification** (controller, outside the sandbox, pinned rc.5, isolated `AILANG_STATE_DIR`/`TMPDIR`, from a copied gate script):
- **Merged tree:** G1 5/5, G2 4, G3 4 (the 4 of its 5 names that exist before M5), G8 4 (`replayed 42 inline rows across 6 laws`; `ratchet: 59 policy files, 82 exemptions, 0 problems`). G7 rc 0 (1093 se-tools rows, 16 identities, 42 kernel rows, package gate 9/9, PUB011 3). G11, G12, SHARE, KERNEL, and QUALITY (`RATCHET_PR_BASE=ba9fa859`, monotonic 3 → 3) all pass. 0 SKIP everywhere.
- **Whole packages:** `host/store` (M1, and the final tree), `host/broker` and `host/verifygate` (M2/M3a trees, unchanged since), and `host/authority`, `host/daemon` and `cmd/ailang-worldd` (M3b tree) all ok. `host/coordinator` and `host/projection` ok; compile fence `go test -run '^$' ./...` rc 0; Linux cross-vet ok. Full `go test ./...` on the final tree: rc 1 under the full parallel run, from 3 load flakes in packages this sprint did not touch: `host/verifygate` `TestMissionConfigDefaultFlowIntegration` (row 289); `host/daemon` `TestRegistryPhaseHasItsOwnClock/probe-spends-the-startup-clock` (`node --version` timed out after 5 s); and `host/surfacepage` `TestApprovePageScript`/`TestDecidePageScript` (`'loading' !== 'ready'`). Each passes alone on the same tree, surfacepage twice. That is iteration 490's quiet-rig rule. PR CI on `e0be1bab`: 4/4 success.
- **Executor mutations:** every named plan mutation for its milestone was killed and restored byte-identically (M1 4, M2 7, M3a 8, M3b 7). The executor's in-sandbox whole-package runs were UNINFORMATIVE (TMPDIR inside the worktree), so the controller re-ran them outside.

**Judge (sonnet), round 1: PASS 84/100, 0 blocking.**
- **Named mutations:** it re-ran 20, all red on their own assertion, including RESERVATION-ATOMIC, -RETENTION, REVIEW-SPELLING, CREATE-PARENT-IDENTITY, RECOVERY-CLEANUP-EMPTY, OVERLAP-AIL-3, GATE-OMIT-OVERLAP-BINDING, MINT-CENSUS, MINT-ROLLBACK-CALL, MINT-AMBIGUOUS and MINT-REQUEST-FENCE.
- **Deviations accepted:** rc.5, the three cap overages, the preflight refactor, and `newMintSession`.
- **Reachability:** confirmed nothing is reachable from production.
- **Six of its own mutations survived** (findings 1–5). The controller reproduced finding 1 (`(found || !found)` stays green). These are carried as **B8**, the next fire's first, test-only run:
  - readback `!found`;
  - readback `slices.Equal(census, after)`;
  - the delivery-failure revoke;
  - the `review != approved.review` recheck;
  - M2's module-root refusal;
  - M2's ancestor `Lstat`.
- **Findings 6 and 7** go to S2c's review as design questions: the folded-spelling walk runs to `/` and fails closed, and cleanup has a residual empty-directory TOCTOU.

**A red caught before CI reported it:** M3b's two `context.WithoutCancel` roots tripped `host/store`'s `TestProductionContextRoots`, the repo-wide census that charter rule (iter-292) names.
- The executor, the judge and the controller each ran only `host/authority` after M3b, so all three missed it. It surfaced while writing this record, when that rule was re-read.
- Fixed in `e0be1bab`: both roots are pinned with their 3 s bound. `host/store` ok; PR head re-polled.

**Ruled out:**
- Running M4a–M6 this fire (budget and fire length).
- A second codex round for the judge's test gaps. The staged code is unreachable, and B8 orders them first next fire.
- Rebasing the judged commits onto dev. A merge keeps the judged SHAs.

**Frictions (for the retro):**
1. I edited `gates.sh` while a run was reading it, which left a stray `BROKER rc=126` line (the real log was ok). Every later run used a copied script.
2. zsh did not split an unquoted `$F`, so the first M3a commit staged nothing (memory `controller-shell-is-zsh`, again). The commit was re-run under `/bin/bash -c`.
3. The QUALITY leg answers rc 1 `missing ratchet base` without `RATCHET_PR_BASE`.
4. My close-keyword regex's control (the word `fixes`, a space, then an issue reference) did not match (`[sd]?` misses `es`). The control caught it and the scan was re-run with a firing control.
5. I passed `mission-worktree.sh wait` the role instead of the slot PATH: 20 polls of `failed:unknown_worktree`.
6. The context-roots census miss above. That is the third controller-instrument slip in one fire, and the one that would have shipped a red.

Frictions 6 and 1 get one process-fix line in the charter's evidence hygiene, after the 491 line: run the full `go test ./...` after the last milestone, and never edit a running gate script.

**Next:** S2b's B8 test-gap run first, then M4a, M4b, M5 and M6 (G13 rebases over #857's `episode_report.go`), unless D-WORLD-145 = B. After M1 lands, the live credentials store moves to v12, one-way, only at Mark's next attended daemon upgrade (B7).

## 493 — 2026-12-07 — row 291 `w-package-scoped-grants` S2b complete: B8 judge test gaps, M4a/M4b staged attended reuse (prepare, review, prompt, mint), M5 staged worker hydration, M6 NB-1/2/4 and dispatch cut witnesses, all still unreachable from production; judge sonnet PASS 88, 0 blocking; surviving judge mutants carried to S2c as amendment B9 [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291 S2b is done: all 8 executor runs plus B8. Package grants are still unusable end-to-end; S2c (scoped dispatch, replay, enumeration, activation) needs its own plan.

**Pick:** row 291 S2b B8 then M4a–M6, which was 492's **Next**. D-WORLD-145 is still OPEN, so its default A applies again; that is a default, not a ruling.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 132 rows (`--check` valid), 4 OPEN (D-WORLD-141, D-WORLD-142, D-WORLD-143, D-WORLD-145).
- **Since 492's record:** attended #870, #872 (report deadline, optional grading cost; touches `episode_report.go`, M6's G13 file — the anchor stayed at line 19), #875. Mid-fire, #877, #878, #879 (Surface W3 launch and directory, `episode present`) landed; no file overlap with the sprint, merged in.
- **Gate 0:** `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #845 had 0 allowlisted directives (4 comments, no watermark file, read whole). Step 6a rc 0: 0 crash notices (control 107:4). The weekly sweep was done by 490; no rotation is due (#845 was created after today's Monday 07:00 boundary).
- **Inbox:** 4 unread on `mission-world` at Gate 0, plus a fifth that arrived mid-fire; none a directive, none outranking the queue. Recorded on row 290 as items (i)–(l) and marked read (0 unread after): studio-ops on the PLE Run 2/Wave 2 merges; the PLE harness's report that #855's `allow_missing` was refused by `se_tools/list.ail` (fixed by #869 before this fire); studio-ops on swarm run 1 (5/5) and row 293 being unblocked by rc.5; and (l) cli's PLE runs 3–4 report with four asks (`ailang-verify` tool, ranged `ailang-read`, per-lane deny paths / narrowed write prefixes on a shared worktree — row 291's use case, S2c design input — and #864 `isError` forward-compat).
- **Gate 1:** base `471d3e47` (= origin/dev). 0 of the 14 skill files differ from origin. Dev's last runs green. The two open bot-authored PRs (#877, #878) were attended `feat/w3-*` work, not this loop's; both merged mid-fire.
- **Orphan traces:** none. `exec-1` held 492's `.snap/` and `plan-1` held 491's plan files, both already landed.

**Routing evidence:** base=f722366d7e820ad5de6fdcc68010176f5c8ae5b5@2026-12-07T19:07:50Z
- **Resolver:** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. Designer and planner were not needed: design r2 is quorum-reviewed and the S2b plan landed in 491.
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1` (detached at `471d3e47`, branched at the end). Five runs, each after a probe (rc 0), each a 30-min-capped `codex exec --sandbox workspace-write` with stdin closed and the directive asserted at ≥200 B. All five exited rc 0, none hit the cap:
  - B8: 64,467 tok. M4a: 106,913. M4b: 109,115. M5: 104,059. M6: 125,255.
  - The executor made no git writes. It snapshotted to `.snap/<run>/`, and the controller committed after `cmp` against the snapshot.
  - The controller split B3's M4a/M4b subtests: pre-tty refusals and the CLI cut fence in M4a; declined, review-and-approve, review-lock-held, parent-changed-during-review and incompatible-daemon-root in M4b. The judge accepted the split.
- **Evaluator:** Agent `sonnet` in slot `judge-1`, detached at `81d23105`, run in the foreground: 123,052 tok, 37 tool calls, 9.6 min. generator ≠ judge: cross-vendor.
- The standing request asked for every role as the routing table specifies, with the evaluator required. Both roles this pick needed ran on their resolved lanes, with no fallback. **The judge ran on all five run commits.** The fixture fix `5bcc2545`, the merge `9e95917b`, the CI fix `d37bc831` and amendment B9 are controller-authored, so the record judge reviews them.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` 509,809 · evaluator Agent `sonnet` 123,052 + record judge Agent `sonnet` 61,291.
- **Metered:** $0. Codex was 38.0% used of 48.6% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, observed 19:25Z). Anthropic usage was unreadable (HTTP 429).

**The landing** (PR #881, merge `576fb143`):
- **`69ea9c4e` B8** (test-only, 95 lines): `TestPackageMintTransaction/commit-error-durable-credential`, `commit-error-census-changed`, `delivery-failure`, `review-changed`; `TestPackageReservationLeaf/module-root-differs`, `ancestor-symlink`. Each kills one of 492's surviving mutants; the controller reproduced the `delivery-failure` kill first-party.
- **`90a0f873` M4a** (248 lines): private `preparePackageSessionNew` in the new `cmd/ailang-worldd/session_new_package.go`. It parses raw specs (duplicates refuse), validates the whole worker grant set before the preset check, requires an existing linked Git episode (`prepareEpisodeMint(o, reuseOnly)`; ordinary `prepareMint` passes false), a private distinct `--out`, and runs the physical review — all before any terminal. `TestPackageGrantCutCLIFence/actual-session-new` drives the real `runSessionNew`: exact reserved-scope refusal, zero terminal opens, nothing changed, with a preset rejection and an ordinary reuse control.
- **`e8ab4bf4` M4b** (249 lines): the staged prompt. Under the episode lock it reviews the physical parent and leaf (`PackageReservationReview.String()`), module-root compatibility, grants, TTL and census, then on `y` revalidates and mints through the new exported staged adapter `authority.MintStagedPackageWorker` (its only caller is the staged CLI path). The token goes only to the 0600 `--out` (`writeTokenFileWith` seam). Declined or EOF creates nothing.
- **`86a61b93` M5** (232 lines): `ResolveContext` now shares `resolveContext` with a reserved-scope callback that is a constant refusal on the public path. The unexported staged `resolvePackageWorker` validates the whole set (expired grants included) and binds `SessionBinding.PackageReservation` only for an exact episode-and-scope match; store errors stay errors. `ReadOnlyAt.ListPackageReservations` is bounded and read-only.
- **`81d23105` M6** (249 lines): `TestIsReservedGrantScopeSpelling` (U+212A fold, Unicode-space trim), `TestPackageScopedPolicyStateFence` (policy and cache fences; the scoped policy is now written by the existing atomic 0600 writer), `TestPackageScopedFileOps/delete-final-symlink`, `TestPackageGrantCutDescriptorFence/stored-selector`, `TestPackageGrantCutBrokerFence/lead-delete-selector`, and the NB-4 comment-only edits (G13 red at base → `scoped=1` in both files). The rc.5 child reproduced the pinned fixture byte-for-byte, so only its generation comment changed.
- **`5bcc2545`** fixture fix (below), **`9e95917b`** merge of dev `f722366d`, and **`d37bc831`** the CI fix (below).

**Verification** (controller, outside the sandbox, pinned rc.5, isolated `AILANG_STATE_DIR`/`TMPDIR`, from a copied gate script; each run verified in slot `check-1` while the next codex run worked in `exec-1`):
- **Per run:** B8 G2 4, G3 4, whole `host/authority`; M4a G4 6 and whole `cmd/ailang-worldd`; M4b G3/G4/G8, CTXROOTS, G12 and whole `host/authority`, `host/broker`, `cmd/ailang-worldd`; M5 G1 5, G3 5, G6 6, **G9 5** (real sockets), CTXROOTS and whole `host/authority`, `host/store`, `host/daemon`. 0 SKIP everywhere.
- **Merged tree (`6549d145`, tree-equal to the landing merge minus the fixture fix):** G1 5, G2 5, G3 5, G4 6, G5 6, G6 6, G8 4 (`replayed 42 inline rows across 6 laws`; `ratchet: 59 policy files, 82 exemptions, 0 problems`), G9 5, G10 2, G7 rc 0 (16 identities, 42 kernel, 1093 se-tools rows, package 9/9, PUB011 3), G11, G12, **G13 rc 0** (both `anchor=1 scoped=1`), CTXROOTS, SHARE, KERNEL, QUALITY (`RATCHET_PR_BASE=f722366d`). Linux cross-vet of `host/...` and `cmd/...` rc 0.
- **Full `go test ./...` on the landing head `9e95917b`, quiet rig:** rc 1 from 3 load flakes in packages this sprint did not touch: `host/surfacepage` `TestDecidePageScript` (seen in 492 too) and `host/verifygate` `TestKnownPositiveDelegates` / `TestReleaseChangeNotice` (both ended in `contract quality gate: Expecting value` — an empty JSON read under load). Re-run alone: surfacepage ok; the two verifygate tests 2/2 PASS on this tree AND 2/2 PASS on pristine `f722366d`.

**PR CI:**
- The first run on `9e95917b` was a `startup_failure` with no jobs. A GitHub Actions major outage (githubstatus) also hit dev's `2f065dab` push. A `gh run rerun` sat queued; closing and reopening the PR started a fresh `pull_request` run on the same SHA.
- That run went **red in both Go jobs** (build+test and race) on one test, `host/broker` `TestPackageScopedPolicyStateFence`: `WORLD_TOOL_AILANG_BIN must name the pinned AILANG child`. M6's new test called `t.Fatalf` when the tool-role child was unset. Only CI's `go real AILANG binary gate` job exports it (`ci.yml` `go-real-binary`), and the repo's real-binary tests skip through `toolBinary` in the other jobs. Every local gate, the executor and the judge exported the variable, so none saw it.
- **Fixed forward in `d37bc831`** (test-only, 3 lines): the test now uses `toolBinary(t)`. Re-checked with the variable unset (SKIP) and set (PASS). `host/broker`, `host/authority` and `cmd/ailang-worldd` were green with it unset.
- On `d37bc831` the race job went green, but build+test went red on `host/daemon` `TestDaemonBindsExecLongAndShutsItDown/shutdown` (`daemon teardown = {Status:abandoned}, <nil>, active=0`: the process group was not yet empty at the check). It is row 145's test, and this sprint does not touch `host/daemon`. It is a **recurring dev flake**: the same test failed on dev pushes `47775857077`, `47776637421` and `47865929214` earlier today. It passed 20/20 locally. The failed job was re-run and went green, so PR CI on `d37bc831` was 4/4 green. Dev had since gained #880 and #882 with no file overlap. The controller merged dev into the head in `check-1` (`61704a53`): build, vet and linux vet were rc 0, and `cmd/ailang-worldd`, `host/daemon`, `host/authority` and `host/broker` were green with CI's environment. #881 then merged pinned to `--match-head-commit d37bc831`.
- The arm therefore skips in `go-verify` and `go-race-verify` and runs in `go-real-binary`, like the AC4 confinement matrix. Run `47908917724`'s real-binary job ran `TestPackageScopedPolicyStateFence` and its subtests green. There is no CI gap. The record judge caught the controller's first draft, which said CI never sets the variable.

**Judge (sonnet), round 1: PASS 88/100, 0 blocking.**
- **Gates:** G2–G6, G8, G11–G13 and linux vet, all green, names-selected = PASS counts. Line caps confirmed.
- **Reachability:** caller searches found no production caller of `preparePackageSessionNew`, `MintStagedPackageWorker`, `resolvePackageWorker` or `hydratePackageWorker`. The public resolver still refuses reserved scopes, expired grants included.
- **Mutations:** every named mutation it re-ran went red (B8 ×6, CUT-CLI, PROMPT-REUSE-ONLY, PROMPT-LOCK, PROMPT-RECHECK, PHYSICAL-FACTS, MODULE, all five M5 rows, RESERVED-FOLD/TRIM, POLICY-FENCE/CACHE-FENCE/POLICY-MODE, CUT-DESCRIPTOR, CUT-BROKER, DELETE-FINAL-LINK, GATE-ID-COMMENTS), plus several of its own.
- **Deviations accepted:** the M4a/M4b split, `prepareEpisodeMint`, the three M4b exports (the plan's "no export of the staged CLI entry" holds: the CLI entry stays unexported; `MintStagedPackageWorker` is exported only because `package main` cannot reach an unexported function), the M4b mutation sites, M5's `resolveContext` refactor, M6's atomic writer.
- **Finding 3 (macOS TMPDIR) reproduced and fixed before landing** — see Frictions.
- **Surviving non-blocking mutants → plan amendment B9, carried to S2c:** (1) M4b's CLI-layer rechecks inside the staged `openWriter`/`deliver` closures (census equality, `os.SameFile` worktree identity, `isGitWorktree`, `--out` directory privacy) — the controller reproduced the census one surviving; (2) M4a's `preset != ""` and `scope == ""` branches; (4) the pre-existing `DecodeRevision` canonical re-encode check (not shipped here); (5) `review-changed` proves the outcome, not the refusing layer, and `final && !IsRegular` in DELETE-FINAL-LINK; (6) `O_EXCL` in `writeTokenFile` (defence in depth behind the `Lstat` refusal); (7) `runStagedPackageSessionNew` would trip a `deadcode` linter if CI adds one. And for S2c's review: a grep fence or `internal/` move so no future production caller can reach the staged adapter.

**Ruled out:**
- A judge round 2 for findings 1/2/4–7: all non-blocking on unreachable staged code; they are tests for S2c's first run, exactly as B8 was.
- Fixing finding 3 by changing the physical review to tolerate `/var`: the review refusing symlinked ancestors is the design (§3.3a); the defect was the fixture.
- Attributing the three full-suite reds to the sprint: each passes alone, and the verifygate pair passes alone on pristine dev too.

**Frictions (for the retro):**
1. **Six new CLI arms were green in every gate and red under a plain Mac `go test`.** The gate script, the codex sandbox and Linux CI all use a `TMPDIR` with no symlinked ancestor; the judge ran with its default environment first and saw it. Fixed in `5bcc2545`; charter process line added.
2. I launched M5 with a shell `&` inside a foreground call instead of a background task. It survived as an orphan and wrote its own rc file, which I polled; no harm, but it is the double-background shape standing rule 7 warns about.
3. The full suite under parallel load gave three reds in untouched packages again (492 had three). This makes the load-flake pattern recurrent across fires: `TestDecidePageScript` twice, plus a new verifygate pair whose symptom is an empty JSON read.
4. **The local gates exported every variable for every package; CI's jobs split them.** `WORLD_TOOL_AILANG_BIN` was exported for every local run (gate script, executor directive, judge), while only CI's real-binary job sets it. So a test that required it looked green everywhere except CI's two plain Go jobs. Charter process line extended: run the final sweep once per CI job environment. The controller's first record draft then said CI never sets it, and the record judge refuted that from `ci.yml:583`. That is another instance of quoting a check wider than it went: the controller's grep of `ci.yml` for the variable was cut at 10 lines by `| head`, before line 583.
5. **A GitHub Actions outage** cost about 40 minutes: a `startup_failure` with no jobs, and a re-run that stayed queued. Closing and reopening the PR re-triggered CI on the same SHA without changing what the judge reviewed.

**Record judge** (Agent `sonnet`, `MISSION-ROLE: evaluator`, slot `judge-1` at record head `f463f7e1`; 61,291 tok, 15 tools, 1.3 min): **FAIL 66, 1 blocking**, and it was right. The record said "CI never sets `WORLD_TOOL_AILANG_BIN`" in five places, and plan B9 item 7 invented a CI gap from it. `ci.yml:583` (`go-real-binary`) sets it, and that job ran the test green. Corrected in all five places and B9 item 7 dropped; only `d37bc831`'s commit message, which is immutable, still carries the wording. It confirmed the rest: `5bcc2545` and `d37bc831` are sound and match the repo's patterns; the merge `576fb143`'s tree equals a fresh merge of `713d6c2f` and `d37bc831`, and the dev merge `9e95917b` added nothing beyond dev's own commits, so no unreviewed product change landed; every B9 symbol exists; the token sum, PR state and CI chronology are correct, including the three earlier dev failures of the daemon test; and the 490 stamp moved intact. A round 2 was not run: the fix is a wording correction of the one finding, re-checked by grep for the phrase.

**Next:** row 291 S2c sprint PLAN (planner `codex:gpt-6.2-sol`): scoped dispatch, replay manifest with archived descriptor reference (design finding 4), enumeration, `first-write-with-missing-suffix` (design finding 6, B5), activation and QUICKSTART (B7), carrying B9 and 492's judge findings 6–7 as design questions — unless D-WORLD-145 = B. Credentials v12 reaches the live store only at Mark's next attended daemon upgrade, one-way.

## 494 — 2026-12-08 — row 291 `w-package-scoped-grants` S2c sprint plan landed: B9 test witnesses then staged descriptor shape, missing-suffix Write, scoped daemon handler, concrete ledger, archived descriptor reference and staged replay (M1–M7, all public cut witnesses green), with an S2d outline owning the single coherent enablement; judge sonnet FAIL 67 → PASS 84 after controller amendments C1–C8 [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291 now has its S2c plan. S2c ends at M7 with package grants still unusable end-to-end. S2d (D1 fixtures and docs, D2 the one enablement commit) makes the PLE harness's per-lane write prefixes usable after Mark's attended daemon upgrade.

**Pick:** row 291 S2c sprint plan, which was 493's **Next**. D-WORLD-145 is still OPEN, so its default A applies again; that is a default, not a ruling.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 132 rows (`--check` valid), 4 OPEN (D-WORLD-141, D-WORLD-142, D-WORLD-143, D-WORLD-145).
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #845: 0 allowlisted directives (6 comments, all the loop's own; no watermark file, so the whole issue was read). Step 6a rc 0: 0 crash notices and 0 transcript notices on #845 and #752 (control 107:4). No rotation is due: #845 was created after this Monday's 07:00 boundary, and 490 ran the weekly sweep.
- **Inbox:** 0 unread on `mission-world`.
- **Gate 1:** base `4ed2a9d8` (= origin/dev; local `dev` was 3 behind and 0 ahead, so state was read from origin). 0 of the 14 skill files differ from origin, in either the symlink target or the pin. Dev `4ed2a9d8`: 4/4 checks success. The one open bot-authored PR, #885 `feat/ple-ranged-read-and-verify`, is attended work, not this loop's; it was left alone.
- **Orphan traces:** none. `plan-1` held 491's already-landed plan files; `exec-1` held 493's landed sprint branch.

**Routing evidence:** base=7ebef55c2081ac3b2ff3255cf0a787c0bfefcbea@2026-12-08T00:05:05Z
- **Resolver:** planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` returned the same lane); evaluator `agent-tool sonnet declared:alias-pin`. The designer was not needed, because design r2 is quorum-reviewed. No executor runs on a planning fire.
- **Planner:** `codex:gpt-6.2-sol` in slot `plan-1`.
  - The slot was detached at `4ed2a9d8`. That is origin/dev, not local HEAD: local `dev` was 3 behind and 0 ahead, and only origin carried 493's B9 amendment.
  - Probe rc 0. The run exited rc 0 in about 20 minutes under a 30-minute cap, using 278,984 tok.
  - Directive `/tmp/codex_planner_directive_iter494.txt`, with the ≥200 B check asserted and stdin closed. One `--add-dir` beyond the recipe: the planner's scratch at `~/.ailang/state/world-iter494`.
  - Post-run checks: `jq -e` ok; no `MILESTONE_ID` or `auto-parse failed` placeholders; the plan names the design doc; no scratch in the worktree.
- **Evaluator:** Agent `sonnet`, foreground. generator ≠ judge: cross-vendor.
  - Round 1 in slot `judge-1` at `b6697cfb`: 157,339 tok, 45 tool calls, 13.5 min.
  - Round 2 in slot `judge-2` at `3efef86a`: 50,070 tok, 15 tool calls, 8.8 min.
- The standing request asked for every role as the routing table specifies, with the evaluator required. Both roles this pick needed (planner and evaluator) ran on their resolved lanes, with no fallback. The controller-authored amendments C1–C8 were reviewed as follows: the round-2 judge reviewed C1–C7, and the record judge reviews C8 and this record.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · planner `codex:gpt-6.2-sol` 278,984 · evaluator Agent `sonnet` 157,339 + 50,070 + 67,920 (record judge).
- **Metered:** $0. Codex was 38.0% used of 52.1% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, observed 23:39Z). Anthropic usage was unreadable (HTTP 429).

**The landing** (PR #887, merge `7ebef55c`): `design_docs/planned/w-package-scoped-grants-s2c-sprint-plan.md` and `sprint_w-package-scoped-grants-s2c.json` (`b6697cfb` plan, `3efef86a` amendments C1–C7, `6173db95` amendment C8). Checkpoints, with increment and then cumulative changed-line estimates:
- **M1** (146 / 146): the B9 test witnesses. These are the CLI census, same-name inode, early and late Git marker (a FIFO one-read fixture), late `--out` privacy, `O_EXCL` below both `Lstat` checks, the preset and no-scope branches, the authority `review-changed` layer, existing-directory Delete, and the canonical-revision paired experiment. Test-only.
- **M2** (176 / 322): descriptor shape through a private adapter, and a private selector-invocation branch.
- **M3** (153+2 / 477): operation-aware missing-suffix Write preflight (B5 / design finding 6) and the typed `PackageScopeDenied` refusal.
- **M4** (219 / 696): staged daemon package registry and per-(episode, scope) policy isolation.
- **M5** (210 / 906): concrete spend and per-effect provenance.
- **M6** (205 / 1,111): captured registry and archived-descriptor validation (design finding 4).
- **M7** (228 / 1,339): staged selector replay plus legacy compatibility.
- **S2d outline:** D1 covers census, help and executable docs (B7's v12 rollback floor). D2 (≈248) is the only activation: CLI, worker resolver, descriptor decode, broker dispatch, daemon, MCP/A2A and replay switch together. A handoff table names the replacement arm for each of the four cut witnesses.
- **Decisions:**
  - 492 judge finding 6: keep the folded-ancestor walk to `/`.
  - 492 judge finding 7: keep non-recursive, identity-checked cleanup, and record the residual empty-directory race.
  - B9 item 6: an AST caller census for `authority.MintStagedPackageWorker`, with one authorized CLI route after D2, and no deadcode linter.
- **Two lock domains** (design finding 5) are stated explicitly.

**Verification** (controller, outside the sandbox, pinned rc.5, isolated `AILANG_STATE_DIR` per leg, default macOS `TMPDIR` `/var/folders/...`). This ran the planner's `outside.sh` base legs on `4ed2a9d8` plus the two untracked plan files.
- **All green with 0 SKIP:**
  - Go legs: cut 50, b9 36, bind 28, physical 92, ledger 20, authority 39, census 27, rats 47, **sockets 16** (real loopback), **default-tmp 109**.
  - AILANG legs: verify-ail rc 0 (`16 required identities verified, 42 named tests pass, 1093 se-tools named tests pass`, world package 9/9 steps); `ail-write`/`edit`/`delete` check/verify/test rc 0 (36/37/41 rows).
  - Python and build legs: floor 196 (5 SKIP, pre-existing), trial 54; build, compile, vet and linux vet rc 0.
  - Flake legs: receipt, bind, confirm, flow, delegate, decide and port.
- **Two instrument reds, both bound defects in the plan's runner:**
  - `cli-package` returned rc 124 at its 240 s bound after 1,088 PASS. Alone, `go test -count=1 ./cmd/ailang-worldd` took **400 s**, rc 0.
  - `flake-notice` returned rc 124 at 75 s. Alone, `TestReleaseChangeNotice` took **112 s**, rc 0.
- **`fmt` red at base:** on pristine dev, `gofmt -l host cmd` lists **nine** files. Six are in `host/daemon` and `host/projection`, including `host/daemon/daemon.go`, whose drift is struct alignment and comment columns in lines last touched by attended Surface PRs. The other three are in `host/surface` and `host/verifygate`. The plan's scoped `fmt` leg saw six of them. CI has no gofmt step, so none of this surfaced. S2c's M4 formats `daemon.go` because it touches that file (amendment C6). The other eight are out of S2c's scope.
- **After C1, through the amended runner:**
  - `cli-package` rc 0 (2,359 PASS, 48 SKIP) at the 600 s bound; `flake-notice` rc 0; `pkg-transitionreg` rc 0 (121 PASS).
  - `pkg-broker` was rc 1 under concurrent judge load (320 s), from `TestExecProbeNet6ForeignDialIsRetriedNotRefused/raw-twice-proxy`: "every attempt's window held an accept that was not the child's".
  - Alone that test passed 5/5, and the whole package passed alone (rc 0, 270 s). The archived log already lists it as load-sensitive, and this tree is docs-only, so it is not attributable. Added by name in C8.

**PR CI:** the first run on `6173db95` (run 47944913151) was red in `go host build + test gate` alone, from `scripts/marketingcheck` `TestMarketingCaptureFakeChromeSixShots/inventory` hitting its fixed 120 s context. The PR is docs-only, the same job was green on the base `4ed2a9d8` and on both of its parents (`2348d980`, `dce3d4e3`), and the archived log and row 247/258 already record this flake class (seen once before on a docs-only PR). The re-run of the failed job went green, so PR CI was 4/4 green. #887 merged `--match-head-commit 6173db95` as `7ebef55c`. Dev CI on `7ebef55c`: **4/4 checks success**, at the first attempt.

**Judge (sonnet), round 1: FAIL 67/100, 1 blocking.**
- **Blocking:** the `cli-package` bound. The judge measured 413 s against the 240 s bound, so the leg could never pass, and it sits in the M1, M3, M4, D1 and D2 command lines. The controller had measured the same 400 s independently and did not tell the judge.
- **Non-blocking, all reproduced first-party:**
  - (1) M3 adds a `failureClasses` entry, but `host/broker/failure_test.go:27` pins the count at 11 and that test is not in M3's list.
  - (2) Whole packages that M2/M6 touch never run before M7.
  - (3) B9-CANONICAL names a committed subtest, while the prose bars the fault hook.
  - (4) The literal B9-CENSUS mutant does not compile (`go vet`: `declared and not used: latest`).
  - (5) The `package_reservation.go` citations were 8–10 lines stale.
  - (6) The M1, M7 and D2 sizes are optimistic.
  - (7) `bounded.py` orphans the process group on timeout.
- **What it confirmed:** coverage complete (nothing silently dropped); 15 premise spot-checks CONFIRMED; the cut is closed before D2, with a complete witness handoff table; B9-CENSUS (compile-safe form) and B9-CANONICAL survive today, as B9 claims; no safety finding.
- **Amendments C1–C7** (`3efef86a`):
  - C1: bounds set from the measurements (cli-package 600 s, whole 900 s, flake-notice 180 s).
  - C2: `failure_test.go` added to M3; whole-package `pkg-broker`/`pkg-transitionreg` legs added.
  - C3: the two mutant rows reworded.
  - C4: citations corrected.
  - C5: M1b/M7b split-at-green, and D2 is re-measured before S2d.
  - C6: `bounded.py` kills the whole process group (controls: a backgrounded `sleep` under a 2 s bound gives rc 124, and pass-through `exit 3` gives rc 3).
  - C7: two coverage notes carried to S2d.
- The runner lives outside the repo, so the plan pins its sha256 (`b2279ca6…`, `bounded.py` `63656c4d…`, round-1 copy `4e9e6db2…` kept beside it).

**Judge (sonnet), round 2: PASS 84/100, 0 blocking.**
- It re-measured `cli-package` under the amended bound: rc 0 in 466.5 s, against the 600 s bound.
- C1, C2, C3, C4, C6 and C7 CONFIRMED (C3's compile-safe mutant compiles and survives; C6's group kill left no orphan); C5 PLAUSIBLE.
- Non-blocking: (1) `cli-package` plus `pkg-broker` would consume about half a 30-minute executor run; (2) the JSON still carried round-1 wording for B9-CANONICAL.
- **C8** (`6173db95`, controller, reviewed by the record judge): the long whole-package and socket legs become controller legs, the flake above is named, and the JSON rows for B9-CANONICAL and B9-CENSUS are reconciled (4 JSON lines; `jq -e` ok, mutant count unchanged).

**Ruled out:**
- A round-3 judge for C8. C8 applies round 2's own non-blocking notes, moves legs from executor to controller (which adds coverage rather than removing it) and edits no scope. The record judge reviews it with this record.
- Attributing the `pkg-broker` red to this tree, which is docs-only. The red does not reproduce alone, and the test is already listed as load-sensitive.
- Fixing the gofmt drift in this fire. It is hygiene on attended code (nine files) with no CI gate, and M4 touches `daemon.go` anyway.
- Executing S2c M1 in this fire. A planning fire plus two judge rounds is this slot's budget, as in 491.

**Frictions (for the retro):**
1. **The planner's in-sandbox Go legs were all denied the build cache, and the cause was partly the controller's directive, which told it to "use the inherited `GOCACHE`" when nothing forwards it.** As a result it never measured the 400 s package, and it guessed a 240 s bound that a judge scored as BLOCKING. The cause: codex shells inherit only the `core` environment (`tools/launchd/lib/codex-env-args.sh:5-11`), and `GOCACHE` is not forwarded. Go therefore fell back to `~/Library/Caches/go-build`, which `workspace-write` denies (`codex_plan_out_iter494.log:4550`). The recipe's `--add-dir "$GOCACHE"` widens a directory the shell never uses. 491's planner escaped this only because its own scripts exported `GOCACHE`. Filed as fleet ticket `recipe:codex-role-gocache-not-forwarded` (blocking none). Charter process line added: export `GOCACHE` in every codex directive, and treat a runner's bounds as guesses until the controller's outside run measures them.
2. The controller's base run and the judge found the same bound defect independently: the controller from a measurement, the judge from the plan text plus its own run. The base run happened before the judge was spawned, and the judge was not told about it (Gate 2 rule (c)). Both readings stand, and the judge's agreement is a second instrument, not an echo.
3. A whole-package `host/broker` leg went red under concurrent judge load from a known load-sensitive probe test. Concurrent heavy legs on this rig cost a re-check every time.

**Record judge** (Agent `sonnet`, `MISSION-ROLE: evaluator`, slot `judge-2` re-pointed to record head `9a411cf8`; 67,920 tok, 10 tool calls, 1.4 min): **ACCURATE 88/100, 0 blocking**. It confirmed the STATUS move (the 491 stamp is now in the archive; 3 stamps and 11 queue rows before and after), the ledger (4 OPEN), PR #887's merge and head, run 47944913151's two attempts and its failing test, every base-gate PASS count, the planner's token count, the independence timeline (the base run at 22:43Z predates the plan commit at 22:51Z and the judge's scratch), and C8 (`jq -e` ok, 73 named mutants before and after). Its three notes were applied in the follow-up, each reproduced first. (1) The gofmt drift is nine files on dev, not one. (2) `4ed2a9d8` has two parents, not three. (3) The planner's cache denial was partly the controller's directive, which said to use the inherited `GOCACHE`.

**Next:** row 291 S2c execution: M1 (B9 witnesses, test-only), then M2–M7 under amendments C1–C8, with the executor `codex:gpt-6.2-sol` and `GOCACHE` exported in every directive. This holds unless D-WORLD-145 = B. Credentials v12 reaches the live store only at Mark's next attended daemon upgrade, and that is one-way.

## 495 — 2026-12-08 — row 291 `w-package-scoped-grants` S2c M1–M4 landed: B9 witnesses (M1 + FIFO M1b), staged selector descriptor shape and bound dispatch with the mint caller census (M2), operation-aware missing-suffix Write and typed `PackageScopeDenied` (M3), staged daemon package registry with per-(episode, scope) policy isolation (M4), all still unreachable from production; controller fix for a raw broker binding M2 put in transitionreg; judge sonnet PASS 82, 0 blocking, survivors carried as amendment C9 [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291 S2c is four of seven checkpoints in (M1–M4, plus M1b). Package grants stay unusable end to end until S2d D2.

**Pick:** row 291 S2c execution, which was 494's **Next**. D-WORLD-145 is still OPEN, so its default A applies again; that is a default, not a ruling.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 4 OPEN (D-WORLD-141, D-WORLD-142, D-WORLD-143, D-WORLD-145); `mission_decisions.sh --open` printed those four.
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #845: 0 allowlisted directives (7 comments, all the loop's own; no watermark file, so the whole issue was read). Step 6a rc 0: 0 crash notices and 0 transcript notices on #845 and #752 (control 107:4). No rotation due (#845 is this week's; 490 ran the weekly sweep).
- **Inbox:** 0 unread on `mission-world`.
- **Gate 1:** base `a9fa32e8` (= origin/dev; local `dev` was fast-forwarded from `2348d980`). 0 of the 14 skill files differ from origin in either the symlink target or the pin. Dev `a9fa32e8`: CI success, 4/4 checks. #885 `feat/ple-ranged-read-and-verify` is attended work, not this loop's; left alone.
- **Orphan traces:** none. The base delta from 494's measured base `4ed2a9d8` to `a9fa32e8` is docs-only (`git diff --name-only` outside `design_docs/` empty), so 494's outside base gates stand for this tree.

**Routing evidence:** base=a9fa32e87d54c57db9f96d1b80f28dfc7c8c5643@2026-12-08T02:09:39Z
- **Resolver:** executor `recipe codex:gpt-6.2-sol` (driver `MISSION_EXECUTOR_RESOLVED`); evaluator `agent-tool sonnet`. No designer or planner was needed: the plan is judged (494).
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1` on `sprint/world-iter495-row291-s2c`, five bounded runs (30-min cap each, probe rc 0 each), directives `/tmp/codex_directive_iter495_<M>.txt` (≥200 B asserted, stdin closed, `GOCACHE` exported per 494's process line): M1 126,383 tok, M1b 71,122, M2 125,169, M3 129,733, M4 173,633 (= 626,040). All rc 0. The controller built every commit from the verified `.snap/<M>/` copies (cmp-identical to the tree).
- **Evaluator:** Agent `sonnet`, foreground, in its own slot `judge-2` at `b715cf00`: 115,706 tok, 41 tool calls, 10.7 min. generator ≠ judge: cross-vendor.
- The standing request asked for every role as the routing table specifies, with the evaluator required. Both roles this pick needed (executor, evaluator) ran on their resolved lanes, with no fallback.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` 626,040 · evaluator Agent `sonnet` 115,706 + 58,515 (record judge).
- **Metered:** $0. Codex 39.0% used of 55.1% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, observed 03:14Z).

**The landing** (PR #889, merge 7467059e):
- **M1** `5fdad672` (148 lines, test-only): census changed after the prompt, same-name worktree inode, Git marker lost after the prompt, late `--out` privacy, preset and absent-scope refusals before the tty, `O_EXCL` on the token file, authority `review-changed`, existing-directory Delete, the canonical revision round trip. Nine mutants killed; B9-CANONICAL is equivalent on reachable inputs (paired scratch experiment, as C3 records).
- **M1b** `d231af74` (78 lines, test-only): the FIFO `git-marker-lost-before-review` arm, split from M1 by the C5 cap. Kills B9-EARLY-GIT. 20/20 repeats green outside.
- **M2** `bd311f52` (250 lines): private descriptor adapter reusing `validateFileSelector`, `Session.invokeResolved` factored out so a package-private staged branch binds the concrete scope from the live grant, transitionreg's private `validateStagedDescriptor`, and `TestPackageMintCallerCensus` (Go AST; one production reference to `MintStagedPackageWorker`, zero to `runStagedPackageSessionNew` before D2 — B9 item 6). Ten mutants killed.
- **`54969253`** (controller, 64 lines, test-only): the executor proved the transitionreg-side shape mutants only through a scratch overlay, because M2's allowed list had no transitionreg test file; the commit adds that overlay test verbatim. Controller proof: DESC-CONCRETE applied → `concrete-and-alias` fails at :58 and :61; restored sha identical.
- **M3** `f3fa003c` (222 lines): operation-aware preflight (a Write may cross a genuinely absent suffix; Edit/Delete may not; every veto still applies to the remainder), `PackageScopeDenied` as a bounded `HandlerFailure` class (the count pin moves 11 → 12, C2), four real-binary CI assertions. Seven mutants killed.
- **M4** `12d24ff1` (250 lines): staged `Daemon.packageRegistry` (no production caller; `d.binder` unchanged), `broker.StagedPackageFileTool`, per-mutation durable census re-read, (episode, scope)-keyed policy/cache, lazy read family, no process handler; five more CI assertions. Six mutants killed. Remainder at the cap: durable ledger assertions in two arms (now C9 item 5).
- **`b715cf00`** (controller fix, 25 lines across two files): see Findings 1.
- **`0e545b0a`** (controller, plan): amendment C9.
- **`b5bcd3e5`** (controller, 8 lines, test-only): M4's fixture fix for Linux; see Findings 3.

**Verification** (controller, outside the sandbox, pinned rc.5, isolated `AILANG_STATE_DIR` per leg, default macOS `TMPDIR`), through 494's runner (hashes `b2279ca6…`/`63656c4d…` re-checked before use), per checkpoint in slot `check-1`:
- **M1 `5fdad672`:** cut 50, b9 45, authority 39, physical 93, fmt-M1, floor 196 (5 SKIP, pre-existing), trial 54, default-tmp 117, **cli-package rc 0, 2,366 PASS / 48 SKIP**.
- **M1b `d231af74`:** b9 46, cut 50, default-tmp 118.
- **M2 `54969253`:** cut 50, bind 44, b9 47, rats 47, authority 40, pkg-transitionreg 128, compile, vet, linux vet, fmt-M2, default-tmp 123.
- **M3 `f3fa003c`:** cut 50, b9 49, physical 99, rats 47, child-probe 1, compile, vet, linux vet, fmt-M3, floor 196, trial 54, default-tmp 129, cli-package 2,367 PASS; **pkg-broker rc 1** (Findings 1).
- **Sprint head `b715cf00`:** cut 50, b9 49, bind 44, physical 104, authority 40, rats 47, census 27, compile, vet, linux vet, fmt-M4, pkg-transitionreg 128, **pkg-broker 1,473 PASS / 22 SKIP**, default-tmp 134; `gofmt -l` over every Go file in `a9fa32e8..HEAD` prints nothing. All targeted legs 0 SKIP.
- In-sandbox executor `rats` reds (M2, M3, M4) were all `bind: operation not permitted` in the subprocess census, as labelled; green outside each time.

**PR CI:** head `0e545b0a` went red in one job: `go real AILANG binary gate`, where all four `TestPackageScopedDispatch` arms failed with `PackageScopeDenied: entry-spelling` (Findings 3). The race, host build/test and ailang-code verify jobs were green. Head `b5bcd3e5`: 4/4 green (race, host build + test, real AILANG binary, ailang-code verify); merged `--match-head-commit`. Dev CI on `7467059e`: attempt 1 red only in `go race gate`, which was row 265's known `TestCommitInvocationReceiptIdentity` HeadConflict flake (instance 7; tree identical to the green PR head). `rerun --failed` came back green, 4/4 at attempt 2.

**Record judge (Agent `sonnet`, 58,515 tok, 11 tools):** PASS 93, 0 blocking. It verified every sha and the PR CI claims, the Linux fixture explanation, `ValidateManifest`, the token sum, the rotation, and that `packageRegistry` has no production caller. Its two wording notes are applied.

**Judge (sonnet): PASS 82/100, 0 blocking.** Rubric: scope 19/20, non-vacuity 22/30, correctness 19/20, gates/CI 15/15, standards 7/15. It searched callers of every new staged symbol and found the cut closed; re-ran all 22 named mutants in scope (all killed but B9-CANONICAL, which it reproduced as C3 records); measured the same gate counts (cut 50, b9 49, bind 44, physical 104, authority 40, rats 47); confirmed the CI assertion names exist and PASS. Non-blocking findings, all from its own mutants:
- (1) `requestFileSelector`'s live-mode guard has no killing test.
- (2) Three reply/cache checks in `StagedPackageFileTool.Execute` survive.
- (3) Four checks in the M4 mutation handler survive (scope mismatch, episode-root stability, `IsLinked`, the subroots computation). **Reproduced first-party:** with `if req.Scope != scope` disabled, all four `TestPackageScopedDispatch` arms still PASS (control PASS; restored sha identical).
- (4) B9-CANONICAL has no committed killer (sanctioned by C3).
- (5) The Write-crosses-an-absent-ancestor rule is plain Go, not an `.ail` law.
- (6) The "entry appeared after Lstat" race return survives.
- **Amendment C9** (`0e545b0a`): the next fire's first executor run is test-only and closes (1), (2), (3), (6) and M4's ledger remainder before M5; (5) goes to the S2d law census.

**Findings:**
1. **M2 put a raw broker binding outside `host/broker`, and only the controller's whole-package leg caught it.** `validateStagedDescriptor` reached the selector shape check through `(&broker.Session{}).Bind(...)`. `TestRegistryDispatchBindingBoundary/outside_broker_is_clean` forbids a `broker.Session` reference outside the broker. The executor's gates selected named tests, so the M2 run and the controller's M2 legs (which did not include `pkg-broker`, since C2 assigns it to M3/M4/M5/M7) were green. The M3 `pkg-broker` leg went red on it. Fix `b715cf00` moves `Bind`'s envelope checks into an exported, session-free `broker.ValidateManifest` (`confined.go` is outside the law-ratchet scope). Control: red on `12d24ff1`, green with the fix.
2. **That same boundary test walks the filesystem, so the executor's untracked `.snap/` copies in the slot made it red too** (`.snap/M2/host/transitionreg/transitionreg.go:291`). Deleting `.snap/` after every snapshot is committed removes it; the check slot never had one.
3. **M4's real-binary arms were red on Linux and green on macOS.** `newWSFixture` makes `ws/ep1` and `ws/EP1`. On case-insensitive APFS those are one directory. On Linux they are folded siblings, and the reservation's ancestor walk (`openPackageReservationParent` → `packageExactEntry(..., rejectFolded=true)`) refuses that alias, which is correct product behaviour. Fix `b5bcd3e5` removes `EP1` in that test only when `os.SameFile` shows it is a distinct directory. Controller proof on a case-sensitive APFS scratch volume:
   - Before the fix: red, four `entry-spelling` failures identical to CI.
   - After the fix: 5/5 PASS on three repeats, and 5/5 PASS on the default volume.
   - The module-root mutant (moduleRoot replaced by epRoot) is still killed on the case-sensitive volume, with the restored sha identical.
4. **A same-statement `export A=x B=$A` leaves `B` empty in zsh**, so the pinned-binary arms SKIP rather than fail. The judge hit it in its mutant harness and the controller hit it once reproducing judge finding (3); both re-ran with separate exports. The runner is not affected (it exports the pin first).

**Ruled out:**
- M5 in this fire. Four executor checkpoints plus a judge round is a full fire, and C9's gap run must come first.
- A second judge round for `b715cf00` and C9. The judge reviewed `b715cf00` (its OWN-VALIDATE and OWN-STAGEDFLAG mutants show the call is load-bearing), and C9 adds tests only; the record judge reviews C9's text.
- Local `ci-unset` / `ci-race-unset` / `ci-real` whole-repo legs. PR CI runs all three job profiles on the merge head.

**Frictions (for the retro):**
1. Finding 1: a checkpoint's executor legs select named tests, and C2 assigns whole-package legs by checkpoint, so a census test in a package M2 touched did not run until M3. This is the second instance of "run every touched package whole before committing a checkpoint". The first was iteration 492's `host/store` `TestProductionContextRoots`.
2. The plan gave M2 no transitionreg test path, so the executor proved transitionreg mutants in a scratch overlay and nothing committed defended them.
3. Finding 4 (zsh export expansion), twice in one fire.
4. Finding 3: every controller and executor leg ran on macOS's case-insensitive volume. A Linux-only fold-alias refusal therefore first appeared in PR CI. A case-sensitive APFS scratch image (`hdiutil create -fs "Case-sensitive APFS"`, used as `TMPDIR`) reproduces Linux for any test that touches a reservation path.

**Next:** row 291 S2c C9 test-only gap run, then M5–M7 (executor `codex:gpt-6.2-sol`, `GOCACHE` exported), unless D-WORLD-145 = B. Credentials v12 reaches the live store only at Mark's next attended daemon upgrade, and that is one-way.

## 496 — 2026-12-08 — row 291 `w-package-scoped-grants` S2c C9 + M5–M7 landed: C9 test-only gap run (nine judge survivors killed), M5 staged concrete spend and per-effect provenance, M6 archived descriptor reference with a staged verifier, M7 staged selector replay from archived evidence, all still unreachable from production; the S2c 1,500-line total cap was crossed at M6 (1,906 at M7), ruled non-blocking by the judge and re-baselined by amendment C10; judge sonnet PASS 83, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291 S2c has every planned checkpoint except M7b, which carries REPLAY-PREFLIGHT, REPLAY-LEGACY and the judge's five survivors (C10). Package grants stay unusable end to end until S2d D2.

**Pick:** row 291 S2c, which was 495's **Next** (C9, then M5–M7). D-WORLD-145 is still OPEN, so its default A applies again; that is a default, not a ruling.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 4 OPEN (D-WORLD-141, D-WORLD-142, D-WORLD-143, D-WORLD-145); `mission_decisions.sh --open` printed those four.
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #845: 0 allowlisted directives (8 comments, all the loop's own; no watermark file, so the whole issue was read). Step 6a: 0 crash notices and 0 transcript notices on #845 and #752 (control 107:4). No rotation due.
- **Inbox:** 1 unread on `mission-world`: fleet `harness-resolved` for `recipe:codex-role-gocache-not-forwarded` (fleet #2679, `f07a5b5b`, in this fire's driver pin). No queue row carried the ticket tag; the charter's iter-494 process line is updated and the message acked.
- **Gate 1:** base `9bb4c3d4` (= origin/dev = local dev). 0 of 14 skill files differ from origin. Dev `9bb4c3d4`: 4/4 checks success. #885 `feat/ple-ranged-read-and-verify` is attended work, not this loop's; left alone.
- **Orphan traces:** none; 495's slots held only its own landed branches.

**Routing evidence:** base=9bb4c3d406731dc005735b2b39b1fde491124b7d@2026-12-08T06:09:40Z
- **Resolver:** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. No designer or planner: the plan is judged (494).
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1` on `sprint/world-iter496-row291-s2c`, four bounded runs (30-min cap each, probe rc 0 each), directives `/tmp/codex_directive_iter496_<M>.txt` (≥200 B asserted, stdin closed, `GOCACHE`/`GOMODCACHE` exported in the launcher and in the directive): C9 99,767 tok, M5 140,133, M6 161,364, M7 163,536 (= 564,800). All rc 0. Every commit was built from the executor's `.snap/<M>/` copies (cmp-identical to the tree), and `.snap/` was deleted before each controller leg.
- **Evaluator:** Agent `sonnet`, foreground, in its own slot `judge-1` at `33f7458a`: 109,650 tok, 38 tool calls, 7.0 min. generator ≠ judge: cross-vendor.
- The standing request asked for every role as the routing table specifies, with the evaluator required. Both roles this pick needed (executor, evaluator) ran on their resolved lanes, with no fallback.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` 564,800 · evaluator Agent `sonnet` 109,650 + 61,682 (record judge).
- **Metered:** $0. Codex 40.0% used of 57.5% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, observed 06:10Z).

**The landing** (PR #891, merge e79dc15f):
- **C9** `81bb1796` (140 lines, test-only): kills C9-1 (replay-mode `requestFileSelector`), C9-2a/b/c (reply shape, extra key, handler-cache rebind), C9-3a/b/c/d (scope mismatch, episode-root change, unlinked worktree, nested reservation), C9-4 (the after-Lstat return, through the existing listing callback; no seam added), and C9-5's durable ledger assertions (one intent/debit/failed outcome on module-root, an empty ledger on no-process-handler).
- **M5** `29b8020e` (237 lines): the staged path appends one concrete-scope intent and debit before the handler, hashes the ORIGINAL worktree payload as the request object, and records the selector and the child-frame remainder on the effect record (`omitempty`; legacy routes pass `selector=""`). A staged budget denial also stores its request object. Kills SPEND-KEY and the five LEDGER rows.
- **M6** `4da1bb8c` (250 lines): a selector plan's `recordV2` carries the captured registry revision ref (selector plans only; legacy record bytes unchanged). transitionreg factors hash-addressed reading out of `ReadSnapshot` and adds `ReadArchivedRevision` (no head lookup). The package-private `verifyArchivedDescriptor` checks ID, source, interpreter, epoch, access and declaration. Kills ARCHIVE-LIVE-HEAD, both ARCHIVE-HASH legs, the six ARCHIVE-TUPLE fields and ARCHIVE-CAPTURE.
- **M7** `33f7458a` (250 lines): a private replay path chooses selector replay from the archived plan bytes, validates the original request object and the recorded selector/remainder, and reconstructs the broker ledger. The public `Replay` passes no archive reader. Kills REPLAY-LOOKUP, -KIND, -BYTES, -FRAME and -SCOPE. At its cap; REPLAY-PREFLIGHT and REPLAY-LEGACY go to M7b (C5).
- **`5c84f6e1`** (controller, plan): amendment C10, covering the cap re-baseline and M7b's scope.

**Verification** (controller, outside the sandbox, pinned rc.5, isolated `AILANG_STATE_DIR` per leg, default macOS `TMPDIR`), through 494's runner (hashes `b2279ca6…`/`63656c4d…` re-checked before use), per checkpoint in slot `check-1`:
- **Base `9bb4c3d4`:** cut 50, bind 44, physical 104, compile, vet, linux vet; all rc 0 (the C9 directive's gate list, baselined before it was sent).
- **C9 `81bb1796`:** cut 50, bind 45, physical 112, ledger 20, rats 47, compile, vet, linux vet, pkg-broker 1,478 / 22 SKIP, default-tmp 143; the codec selection (`Record|Golden|Codec|FailureLine` in `host/broker`) 80. **Case-sensitive APFS scratch volume** (`TMPDIR=/Volumes/cs496/t`; control: `a` and `A` are two files): `TestPackageScopedDispatch|TestPackageScopeVetoes|TestPackageScopedFileOps` 66 PASS, 2 SKIP: the pre-existing arms `case-variant` and `root-spelling` skip themselves on a case-sensitive volume, by design (`package_scope_preflight_test.go:110`, `:197`). Controller mutant C9-3a (`if req.Scope != scope` → `if false`): killed at `workspace_package_test.go:111`, restored sha identical.
- **M5 `29b8020e`:** cut 50, bind 53, ledger 21, physical 112, rats 47, compile, vet, linux vet, pkg-broker 1,486 / 22 SKIP, default-tmp 151, whole `host/coordinator` 344. Controller mutant LEDGER-REMAINDER (`rec.ResolvedRemainder` → `""` in `EncodeRecord`): builds; killed at `package_scope_ledger_test.go:94`; restored.
- **M6 `4da1bb8c`:** cut 50, bind 53, ledger 32, census 27, rats 47, compile, vet, linux vet, pkg-transitionreg 128, default-tmp 151, whole `host/coordinator` 355, `-race` on coordinator + transitionreg rc 0.
- **M7 `33f7458a`:** cut 50, ledger 39, authority 40, physical 112, rats 47, compile, vet, linux vet, pkg-broker 1,486 / 22 SKIP, pkg-transitionreg 128, default-tmp 153, comments, law-inventory, build, repo-vet, sockets 16, **cli-package 2,367 PASS / 48 SKIP**, `verify_ail.sh` rc 0, whole `host/coordinator` 362, `-race` on coordinator + transitionreg rc 0. Targeted legs 0 SKIP throughout.
- In-sandbox executor `codec`/`rats` reds (M5, M6, M7) were all loopback `bind` denials, labelled as such; green outside each time.

**PR CI:** head `5c84f6e1` 4/4 green at attempt 1 (race, host build + test, real AILANG binary, ailang-code verify); merged `--match-head-commit` as a merge commit. **Dev CI on `e79dc15f`:** 4/4 green at attempt 1 (a run was confirmed to exist for the merge SHA before polling).

**Judge (sonnet): PASS 83/100, 0 blocking.** Rubric: scope/cut/legacy bytes 19/20, cap and process 6/10, mutants and non-vacuity 17/25, correctness 17/20, gates 15/15, standards 9/10. It confirmed the cut is closed by caller search: `requestFileSelector` and `invokeResolved` have no non-test caller, and the only `replay(..., archive)` call is a test. It confirmed legacy record and plan bytes are unchanged, re-ran 25 mutants, and measured the same gate counts (cut 50, bind 53, physical 112, ledger 39, authority 40, census 27, rats 47, transitionreg 128, coordinator 362). Its findings, all non-blocking:
- (1) `broker.go:521`, the result-object integrity check, survives `false && (…)`.
- (2) `confined.go:183`, the replay-only mode guard, survives its removal.
- (3) `effectful.go:485`: replay never exercises the verifier call. **Reproduced first-party:** with `verifyArchivedDescriptor(...)` replaced by `error(nil)`, the three replay suites pass, rc 0, and the restored sha is identical.
- (4) The `coordinator.go:388` registry-ref forwarding cannot be killed while selector dispatch is closed; D2 must carry evidence for it.
- (5) The `plan.go:130` `len(declared) == 1` condition survives.
- (6) The `broker.go:477` record-selector clause is partly redundant with `validateReplayFileTarget`.
- (7) The M7b rows are missing.
- (8) The cap.
- (9) A public `Replay` of a selector-scope plan now fails earlier with a clearer reason. No such record can exist.
- **Amendment C10** (`5c84f6e1`) makes (1)–(3), (5)–(7) M7b's test-only arms, and sends (4) to S2d D2's witnesses.

**Record judge (Agent `sonnet`, 61,682 tok, 8 tools):** ACCURATE WITH CORRECTIONS, 91/100, no false statement. It re-derived every commit's line count, the cumulative totals, the token sum, every gate count, both CI verdicts (attempt 1 each) and the md5-intact rotation of 493's stamp. Its one correction, the wording of the case-sensitive SKIPs, is applied. It marked the judge's own counters, Gate 0, inbox and quota lines as controller observations with no second source.

**Findings:**
1. **The S2c total cap was crossed at M6, and no gate stopped it.** The plan caps S2c at 1,500 changed lines and says an overrun "stops at the last green boundary". `git diff --numstat a9fa32e8 33f7458a -- . ':!design_docs'` = 1,906. The cumulative totals were 1,035 after M1–M4 (the plan estimated 694), 1,171 after C9, 1,406 after M5, 1,656 after M6 and 1,906 after M7. Every executor run held its own 250-line cap, and the controller measured each increment, but not the running total. The controller found it after committing M7, did not run M7b, and put the question to the judge. The judge ruled it non-blocking: most of the overrun came from M1–M4, judged and merged while still under 1,500; every run cap held; stopping at M5 strands green, closed-switch work; and the cut is unchanged. It added that the crossing must be recorded as an explicit amendment before M7b. That amendment is C10: it re-baselines the cap to 2,060 and requires the cumulative total to be printed beside every increment from now on.
2. **The judge's survivors cluster on M6/M7 lines the executors themselves listed as having "no independent killer".** The executor's hunk-by-hunk table named them correctly. A hunk listed that way is a survivor waiting to be measured, not a disclosure that closes it.

**Ruled out:**
- M7b in this fire: the judge ruled it must not run before C10 exists, and it would have taken S2c further past its cap.
- Local `ci-unset` / `ci-race-unset` / `ci-real` whole-repo legs: PR CI runs all three job profiles on the PR head.

**Frictions (for the retro):**
1. Finding 1. A plan's sprint-total cap had no instrument; the per-run numstat was the only measured quantity.
2. The executors' "no independent killer" lists are already the survivor list. The directive should require each listed hunk to get a killing arm or a recorded reason before the snapshot is accepted.

**Next:** row 291 S2c M7b (test-only, ≤150 lines; C10 items 1–7), then the S2d plan (D1 census/docs, D2 the single enablement commit; re-measure D2 on the post-M7b tree), unless D-WORLD-145 = B. Credentials v12 reaches the live store only at Mark's next attended daemon upgrade, and that is one-way.

## 497 — 2026-12-08 — row 291 `w-package-scoped-grants` S2c M7b landed, so S2c is complete: test-only replay witnesses (REPLAY-PREFLIGHT, REPLAY-LEGACY) and killing arms for all five of the iteration-496 judge's surviving mutants, all still unreachable from production; S2c total 2,056 of the C10 cap 2,060; judge sonnet PASS 86, 0 blocking, four findings carried to the S2d plan as amendment C11 [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291 S2c is complete (M1–M7, C9 and M7b). Package grants stay unusable end to end until S2d D2.

**Pick:** row 291 S2c M7b, which was 496's **Next**. D-WORLD-145 is still OPEN, so its default A applies again; that is a default, not a ruling.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 4 OPEN (D-WORLD-141, D-WORLD-142, D-WORLD-143, D-WORLD-145); `mission_decisions.sh --open` printed those four.
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #845: 0 allowlisted directives (9 comments, all the loop's own; no watermark file, so the whole issue was read). Step 6a: 0 crash notices and 0 transcript notices on #845 and #752 (control 107:4). No rotation due (Tuesday; #845 opened after Monday's boundary, 9 comments).
- **Inbox:** 1 unread on `mission-world`: studio-ops reports that (l)'s first two asks, the `ailang-verify` MCP tool and ranged `ailang-read`, merged in #885 (`845060f5`) and are staged for the studio daemon. They need a `world-publish` pass on `world.db` after the upgrade. Recorded on row 290 as (m) and acked.
- **Gate 1:** base `ea1aeed4` (= origin/dev = local dev at 10:09Z; origin/dev moved to `61d7f963` before this fire's merge). The 28 skill files (both copies) match origin. Dev `ea1aeed4`: 4/4 checks success. Since 496's record, Mark landed #893–#896 attended (standing schedules and quotas design + S1–S4, the `episode export-patch` verb). None of them touched the charter or the files M7b changes.
- **Orphan traces:** none. 496's slots held only its own merged branches. PR #897 (`feat/exec-profile-deny-read-paths`, studio-ops PLE run 6 `deny_read`) was open at the 10:09Z base. It is attended work, not this loop's, so it was left alone, and it merged mid-fire at 10:12Z as `61d7f963`, the first parent of this fire's merge `9d4d469e`.

**Routing evidence:** base=ea1aeed4f64499b991676b09cd89e07274fb705f@2026-12-08T10:09:57Z
- **Resolver:** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. No designer or planner: the plan is judged (494) and C10 specified M7b.
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1` on `sprint/world-iter497-row291-s2c-m7b`. One bounded run (30-min cap, probe rc 0), directive `/tmp/codex_directive_iter497_M7b.txt` (≥200 B asserted, stdin closed, `GOCACHE`/`GOMODCACHE` exported in the launcher and in the directive): 137,701 tok, rc 0, about 11 minutes (controller observation). The commit was built after cmp-checking the executor's `.snap/M7b/` copies against the tree, and `.snap/` was deleted before the controller legs.
- **Evaluator:** Agent `sonnet`, background with a bounded controller poll, in its own slot `judge-1` at `b119cd81`: 57,142 tok, 17 tool calls, 4.6 min. generator ≠ judge: cross-vendor.
- The standing request asked for every role as the routing table specifies, with the evaluator required. Both roles this pick needed (executor, evaluator) ran on their resolved lanes, with no fallback.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` 137,701 · evaluator Agent `sonnet` 57,142 + 59,290 (record judge).
- **Metered:** $0. Codex 41.0% used of 60.9% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, observed 10:11Z).

**The landing** (PR #898, merge `9d4d469e`):
- **M7b** `b119cd81` (150 lines, test-only, at its 150-line cap; S2c total 1,906 + 150 = **2,056** of C10's 2,060):
  - **REPLAY-PREFLIGHT** `TestPackageScopedConcurrentBudgetReplay/removed-live-state`: a recorded `PackageScopeDenied: protected-path` refusal replays as the typed `EffectFailedError` with the same record ref after the package directory is renamed away and the fixture credential is revoked. A second archived request then gets the budget denial, which proves the refusal consumed the single unit.
  - **REPLAY-LEGACY** `TestPackageScopedReplayLegacyPlan`: a selector-free plan committed through real `Dispatch` replays with an archive reader present, and its output comes back byte-for-byte. Its record and effect bytes carry no `registryRef`, `selector` or `resolvedRemainder`.
  - Judge survivors: `corrupt-result` (`broker.go:521`), `wrong-archived-revision` (`effectful.go:485`), `multi-effect-plan` (`plan.go:130`), and the new broker test `TestPackageScopedReplayBrokerGuards` with `live-session` (`confined.go:183`) and `legacy-record` (`broker.go:477`). M7b-7 is killed directly through `ReplayFileSelector`, so it is not recorded as redundant.
- **`8d4a41dd`** (controller, plan): amendment C11, covering M7b's outcome and the four findings carried to S2d.

**Verification** (controller, outside the sandbox, pinned rc.5, isolated `AILANG_STATE_DIR` per leg, default macOS `TMPDIR`), through 494's runner (hashes `b2279ca6…`/`63656c4d…` re-checked before use):
- **Base `ea1aeed4`** (the directive's gate list, baselined before it was sent): cut 50, bind 53, physical 112, ledger 39, compile, vet, linux vet; all rc 0.
- **M7b `b119cd81`:** ledger 44 (+5), cut 50, bind 53, physical 112, rats 47, census 28, pkg-broker 1,491 / 22 SKIP, default-tmp 155, whole `host/coordinator` 369, `-race` replay selection on coordinator + broker 32, compile, vet, linux vet, gofmt clean; all rc 0, targeted legs 0 SKIP.
- **Controller reproductions of the judge's findings** (in `exec-1`, sha restored identical): with `selector := true || slices.ContainsFunc(…)`, both `TestEffectReplay` and `TestPackageScopedReplayLegacyPlan` fail, so the executor's "sole killer" claim is false for that form. `c.cfg.Binder` is read only at `coordinator.go:371` (`Dispatch`), so the arm's Binder `t.Fatal` cannot fire on replay.

**PR CI:** head `8d4a41dd` 4/4 green at attempt 1 (race, host build + test, real AILANG binary, ailang-code verify); merged `--match-head-commit` as a merge commit. **Dev CI on `9d4d469e`:** 4/4 green at attempt 2 (`gh run rerun --failed`, run 48043420878). Attempt 1 was red only on the race leg: `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` in `cmd/ailang-worldd` (`episode_finish_surface_rig_test.go:410`, "1 decisions (1 named sha256:6a7bcb85…); the record names sha256:6a7bcb85…"), a package M7b does not touch. That is **row 266 instance 11**, appended to the row. The job's two `WARNING: DATA RACE` lines are the race gate's own intentional control (`design_docs/verification/w-race-gate-blindspot/racecontrol`), not a finding. A run was confirmed to exist for the merge SHA before polling.

**Judge (sonnet): PASS 86/100, 0 blocking.** Rubric: scope & cut 18/20, mutants & non-vacuity 24/30, arm correctness 19/25, gates 15/15, standards 10/10. It re-ran all seven mutants alone (each compiled, reddened its owning arm, restored sha-identical) and two of its own: L1 `if selector || archive != nil`, killed only by the legacy arm, and T1, the harness's `corrupt-bytes` branch disabled, which showed the reshuffled harness still corrupts the request on read. It confirmed no production file changed, the public `Replay` still refuses selector plans, and the cap arithmetic. Its findings, all non-blocking:
- (1) The `true ||` form of M7b-2 is also killed by the pre-existing `TestEffectReplay`. L1 is the sole-killer form of REPLAY-LEGACY.
- (2) In `removed-live-state`, the Binder `t.Fatal` and the credential mint/revoke observe nothing. Replay takes its binder from `r.replayBinder()`, and nothing replay touches reads the private `credentials.db`. The only observing probe is the tree read, through the test-only `WORLD_REPLAY_TEST_WORKTREE` hook that the M7b-1 mutant reads. Item 1 is met in outcome (typed failure plus one-unit accounting) and only partly in its probe language.
- (3) The legacy receipt comes from today's `Dispatch` on a selector-free plan, not from a historical binary.
- (4) `multi-effect-plan` returns before replay, so it proves only that no `registryRef` is written.
- It also flagged that `git diff --numstat a9fa32e8 b119cd81` reads 7,355 because of the attended commits in between; the S2c total must be counted as 1,906 + 150.
- **Amendment C11** (`8d4a41dd`) records all four for the S2d plan; (2) becomes a D2 requirement for observing probes on the live wiring.

**Record judge (Agent `sonnet`, 59,290 tok, 12 tools):** ACCURATE WITH CORRECTIONS, 90/100. It re-derived the M7b numstat (150), the S2c total (1,815 + 91 = 1,906, plus 150 = 2,056), the 7,355 interleaved range, the merge parents, PR #898's four green checks, dev run 48043420878 attempt by attempt (attempt 1: only the race job red, on the cited test, job id and timing; attempt 2: 4/4), the two control `DATA RACE` lines, row 266's numbering (11 is correct), the byte-identical rotation of 494's stamp, every gate count in both leg logs, and the `coordinator.go:371` Binder claim. Its one correction, applied: PR #897 was not open. It merged mid-fire at 10:12Z (`61d7f963`), before this fire's PR was opened. It marked the judge's rubric and extra mutants, the controller's reproduction, Gate 0, inbox, quota and skill-drift lines as controller observations with no second source.

**Findings:**
1. **A "must never be called" probe has to be shown to fire before it counts.** Two of the arm's three probes were wired to paths replay never takes: the Binder is read only by `Dispatch`, and the credentials file is private to the test. Both looked like guards in the diff, and the executor's report described them as guards. Only the judge's question about which probe observes what exposed them. This is the same class as 496's finding 2 (the executor's own disclosure list was the survivor list): an executor's self-description of an arm is a claim until a mutant shows the arm can fail.
2. **Cumulative caps must be counted over the sprint's own commits once attended work interleaves.** `a9fa32e8..HEAD` now includes #893–#896, so the C10 running-total command reads 7,355. The correct S2c total is the sum over the sprint's checkpoints (1,906 through `33f7458a`, plus M7b's 150). C11 says so.

**Ruled out:**
- Spending M7b's last 4 lines of headroom on the judge's findings: all four are non-blocking, and (2)'s real fix (observing probes on live wiring) only exists once D2 wires the selector. C11 carries them instead.
- A second executor run for the findings: S2c is at 2,056 of 2,060.
- Calling the dev red row 266 instance 10: the row already records instance 10 (iteration 468, `447e1245`). My first grep was case-sensitive on `[Rr]ow 266 … instance` and missed the row's bold `**Instance 10 (iteration 468):**`; reading the row itself corrected it to instance 11.

**Frictions (for the retro):**
1. Finding 1. The directive asked for "must never be called" probes but not for a positive control showing each probe CAN fire on the path under test.
2. Finding 2. C10's running-total rule names a diff range that stops being sprint-only as soon as attended work lands between checkpoints.

**Next:** row 291 S2d sprint PLAN (planner `codex:gpt-6.2-sol`): D1 census/docs, then D2 as the single enablement commit, re-measured on the post-M7b tree (C5). D2 carries C10's registry-ref forwarding witnesses and C11's four findings. This runs unless D-WORLD-145 = B. Credentials v12 reaches the live store only at Mark's next attended daemon upgrade, and that is one-way.

## 498 — 2026-12-08 — dev census red fixed (PR #907) and row 291 `w-package-scoped-grants` S2d sprint plan landed (PR #908): D1 + D1b loop checkpoints, D2 the single enablement commit run attended only; judge sonnet PASS 74, 0 blocking for D1; amendments E1–E6 [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291 now has an executable S2d plan. Package grants stay unusable end to end until the attended D2.

**Pick:** two items.
- **(1) Dev was red**, which outranks the queue for the owning mission. The fix was formatting-only bookkeeping, so it allowed a second pick.
- **(2) Row 291 S2d sprint plan**, which was 497's **Next**. D-WORLD-145 is now RESOLVED = A (attended), so the plan runs on a ruling, not a default.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 0 OPEN (`mission_decisions.sh --open` printed nothing; `--check` valid, 132 rows).
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
  - #845 and #752: 0 allowlisted directives. The mission watermark `mission-world-last-seen` is LEGACY (bare timestamp).
  - Step 6a: 0 crash notices and 0 transcript notices on #845/#752 (control 107:4; no issue-scoped watermark files, so whole issues were read).
  - No rotation due (#845 opened after Monday's boundary).
- **Inbox:** 1 unread `mission-world` message, the studio-ops note that 497 left unread (#897 `deny_read`, #893/#894/#896 standing schedules, #895 `episode export-patch`, the `ailang-docs` profile staged on the studio). Recorded on row 290 as (n) and acked.
- **Attended ledger edits:** `2d2897e8` (13:08Z, between fires) resolved D-WORLD-141 = C, 142 = A, 143 = A and 145 = A, each stamped "Mark Edmondson, attended 2026-12-08". `mission_ledger_provenance.sh` read:
  - `verdict=fleet` (flip `2d2897e8`, non-squash) for 141, 142 and 145;
  - `verdict=instrument-failure` ("creation addition unavailable") for 143.
  
  On this rig the fleet bot is also the identity of Mark's attended sessions, the rows quote his rulings, and no World fire was live at 13:08Z. So the rows are **not re-opened** (log-461 precedent) and are flagged here. The 143 instrument failure is reported, not acted on.
- **Gate 1:** base `2f9d1b69` (= origin/dev = local dev). All skill files in both copies match origin. No open PRs from this account. Orphan traces: none; 497's slots held only merged branches.

**Red first (PR #907, merge `66a2c939`):**
- Dev's `go host build + test gate` was red on both attended commits (runs 48066905406 and 48067623073). `queue_census.sh` exits 2 with `duplicate row number: 1..5 (lines 1906–1912 vs 2160…3052)`. The cause is the new refill tranche's `1.`–`5.` ordered list under `## Queue`, because the census reads every `^[0-9]+\. ` line there as a row.
- **Fix `32cb3702`:** the five markers become `- (n)`; nothing else changes. The census exits 2 on origin and 0 on the fix (controls row 1 closed, row 79 open).
- PR CI 4/4. Dev `66a2c939` 4/4 green.
- The plan judge's verdict on it: formatting only, no change of meaning.

**Routing evidence:** base=2f9d1b69c5c286248f9f853bc3c599fb8a6bf831@2026-12-08T14:09:52Z
- **Resolver:** planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh`: `codex:gpt-6.2-sol declared:planner-lane-default-pin`); evaluator `agent-tool sonnet declared:alias-pin`.
- No designer: design r2 is quorum-reviewed. No executor: this pick is the plan.
- The standing request asked that every role run as the routing table specifies and that the evaluator be present. Both roles this pick needed (planner, evaluator) ran on their resolved lanes, with no fallback.
- **Planner:** `codex:gpt-6.2-sol` in slot `plan-1` (detached at `2f9d1b69`):
  - probe rc 0; directive `/tmp/codex_planner_directive_iter498.txt` (≥200 B asserted, stdin closed, `GOCACHE`/`GOMODCACHE` exported, scratch `--add-dir`);
  - 313,537 tok, rc 0, about 25 minutes; `PLAN_STATUS: PARTIAL`, because the sandbox denied 15 base legs.
- **Evaluator:** Agent `sonnet`, background, in slot `judge-1` at `2f9d1b69` with the plan files copied in: 146,757 tok, 35 tool calls, 4.8 min. generator ≠ judge: cross-vendor.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · planner `codex:gpt-6.2-sol` 313,537 · evaluator Agent `sonnet` 146,757.
- **Metered:** $0. Codex 42.0% used of 64.7% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, observed 14:46Z).

**The plan** (PR #908, merge `a1a1b286`; commit `89df7b0c`):
- **D1**, 230 lines: activation fixtures, census helpers, worker docs and static help, with prose-only production edits.
- **D1b**, 247 lines: test-only fixtures split out of D2 under C5.
- **D2**, 250 lines over 27 files: the single enablement commit.
- **Total** 727 of 750, summed over the checkpoints' own numstats.
- The planner's post-M7b scratch diff measured D2's mechanical part at 159 lines. The outline's 248 rose to 501 before the split.
- D2 is **attended-only**, from a "D2 attended execution packet": gates, mutants, candidate build from a clean clone, service upgrade, descriptor publication and the PLE mint path.
- **Cut handoff:** four arms, re-verified green at base.
- **C10:** a real registry-head move.
- **C11:**
  - (1) the `if selector || archive != nil` sole-killer form;
  - (2) seven observing live positives before replay asserts zero;
  - (3) today's Dispatch receipt kept, with its provenance stated;
  - (4) multi-effect replay.
- **C9:** host walk kept, no new `.ail` law.
- **Census now:** 20 descriptors, 13 default CLI tools, 1,147 se-tools rows (judge confirmed).
- **Planner finding:** no production Go caller of `Coordinator.Replay` exists in `cmd/` or `host/`.

**Controller base legs, outside the sandbox** (planner's runner `outside-s2d.sh` r1 `ad351c0b…`, `bounded.py` `63656c4d…`, pinned rc.5, default macOS `TMPDIR`, isolated AILANG state per leg):
- rc 0 legs: rats 71, sockets 16, default-tmp 161, cli-package 2,381/48 SKIP, pkg-daemon 1,431/10, floor 196/5, trial 54, pkg-broker 1,511/22, pkg-publish 96/1, flake-port 4, flake-net6 2, ci-real 5,494/80 (CI pass check included), ci-unset 9,342/172.
- **`whole` rc 1 is an instrument finding:**
  - `cmd/ailang-worldd` (602 s) and `host/daemon` (600 s) hit `panic: test timed out after 10m0s` with twelve packages in parallel;
  - `host/verifygate` failed only on the known flake `TestMissionConfigDefaultFlowIntegration`;
  - the same packages are green alone and inside `ci-unset`. Fixed by E6.
- `ci-race-unset` was stopped at the background task's ceiling. Its base stand-in is dev CI's race job on `66a2c939`, which succeeded.

**Judge (sonnet): PASS 74/100, 0 blocking for D1.** Rubric: spec 17/20, switch-free 16/20, sizing 8/15, mutants 14/15, census/CI 9/10, facts 5/5, packet 5/10. It ran REPLAY-LEGACY and REPLAY-MULTI-RECORD itself; each reddened only its named arm. Findings A1–A3 were reproduced by the controller and adopted:
- **E1 (A1):** D1b's 126 worker-scenario helper lines are never run before the switch. The public resolver returns `unknownSession()` (`resolver.go:138`; staged `resolvePackageWorker` at :143), and the runner's non-base `prep` list (`outside-s2d.sh:140–141`) names only D1 tests. Each helper now needs a named pre-switch test with a positive observation, or it moves to D2/D1c.
- **E2 (A2):** stop rule at each cap, the running sum printed per snapshot, a pre-authorized test-only D1c with a written re-baseline, and D2 never split.
- **E3 (A3):** the packet gets a `world-publish --dry-run` on a scratch store copy (the flag exists, `fences.go:156–161`) and states that `PublishSet` merges incrementally (`TestPublishSetGenesisThenGrowth`).
  - **Judge corrected:** its "no `version --json` emitter" claim is false. `cmd/ailang-worldd/version.go:14–38` emits `build.vcs_revision`, `vcs_modified`, `executable_sha256` and `credentials_schema`.
- **E4:** the outside base table above.
- **E5:** the non-blocking findings (test-file mutants are instrument checks; D1 help is static prose; `verify_go.sh:12` stale prose).
- **E6:** the runner's `whole` leg becomes `-timeout 35m -p 2`, bound 2,400 s (`outside-s2d.sh` `200aac47…`).

**PR CI:** head `89df7b0c` 4/4 green at attempt 2 (attempt 1: race job red only on the charter-listed load-sensitive `scripts/marketingcheck` `TestMarketingSupervisorFakeDaemonCleanup/shell-wait`, run 48097664696; `rerun --failed`). **Dev CI on `a1a1b286`:** 4/4 green at attempt 1. Attended #909 (`cb5e3ae3`) merged on top during the fire.

**Ruled out:**
- That `whole`'s rc 1 is a code red: the same packages pass alone (cli-package, pkg-daemon) and in `ci-unset` minutes later.
- That the census red came from #901–#903: the census passes on `5d9e03fe` (dev CI green) and fails only from `2d2897e8`.

**Frictions:**
1. An attended charter edit reddened dev through the census, a check that only CI runs. Charter edits outside the loop have no local census step.
2. The controller edited the runner while it was executing (line 111, +31 bytes, mid-`ci-unset`). It restored the original bytes within seconds, before bash read past the running compound command, and installed the amended runner only after stopping the run. This is the third instance of "never edit a running bash script" (iterations 492 and 498 in this mission).
3. The planner's `whole` leg inherited C1's mistake, a bound with no measurement behind it, this time in Go's own default timeout.

**Process fix:** the S2d plan's E6 and the E1 `prep` rule. No charter process line this fire: friction 1 goes to Mark as a note, because an attended habit is his to set.

**Record judge (Agent `sonnet`, 57,835 tok, 10 tools):** ACCURATE WITH CORRECTIONS, 93/100. It re-derived both PRs' head and merge SHAs, run 48097664696 attempt by attempt, dev check-runs on both merges, the two census-red dev runs, rotation integrity (3 stamps; the 495 stamp byte-identical in the archive; 6,488 lines before and after), the plan sizes and E1–E6, E3's `version --json` correction, and every base-leg number against `gates.GhnQEb/base/*.result`. Its corrections: a double period, fixed; the 602 s and 600 s figures come from Go's `FAIL` lines; the plan's superseded sandbox table stays, because E4 overrides it. It could not check the tranche notes, which the controller had verified (#899 = `1e58c636`; row 296 = `w-exec-probe-reverse-listener-hello-window-flake`).

**Next:** row 291 S2d **D1** (executor `codex:gpt-6.2-sol`; first re-measure `whole` and `ci-race-unset` on base with the E6 runner, hash `200aac47…`), then D1b after E1's `prep` list lands. D2 is attended. After row 291, the tranche orders rows 151 (D-WORLD-143 = A), 273 Phase 3 (D-WORLD-142 = A) and 269 Phase 2 split (D-WORLD-141 = C). Credentials v12 is one-way at Mark's next attended daemon upgrade.

## 499 — 2026-12-08 — row 291 `w-package-scoped-grants` S2d D1 landed (PR #915): activation fixtures, static release guidance in help and gate messages, preset-census selector controls, Quickstart §23 worker bodies; 250 lines at the checkpoint cap; issuance still refused on every public path; judge sonnet PASS 90, 0 blocking; dev red on arrival = row 266 instance 12, cleared by rerun [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291 S2d has its first loop checkpoint; D1b (test-only) is next and D2 (enablement) stays attended.

**Pick:** row 291 S2d D1, 498's **Next**.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET, so no critical-path row competes. **Ledger:** 0 OPEN (`--open` printed nothing; `--check` valid, 132 rows).
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #845: 0 allowlisted directives of 11 comments (issue-scoped watermark absent, so the whole issue was read). Step 6a: 0 crash notices and 0 transcript notices on #845/#752 (control 107:4). No rotation due. `mission-world` inbox: 0 unread.
- **Gate 1:** base `357c1940` (= origin/dev = local dev). All 14 skill files in both copies match origin. Open PRs from this account: #913 and #914, both `feat/ple-*` from the attended PLE session (not this loop's; left alone). Orphan traces: none; the slots held 498's merged branches.
- **Dev was red on arrival:** `357c1940` (the attended #912 merge) failed `go real AILANG binary gate` on `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`, "1 decisions (1 named sha256:4c08a484…); the record names sha256:4c08a484…" (run 48121009690, job 147671271366). Parent `f6e64cbb` was 4/4 green and PR #912's head `e133bda1` was 4/4 green. #912 does change `host/store/credentials.go` (plus a credentials-schema file), which the rig's real credentials store reads, and a 2-line fixture in the same package's `episode_finish_surface_test.go`, so "untouched" is not the argument; the green PR head and the green attempt 2 on the same tree are. This is **row 266 instance 12** and the first outside the race leg. `rerun --failed` made attempt 2 4/4 green. Row 266 is a hygiene row under rule (d), so the queue head stood. Row 266 now carries the source reading behind the hypothesis: `t0` is read before the first POST, and the candidate fix is one line.

**Routing evidence:** base=357c19402dc5938ff506d1a4d46de1cd7fcf617a@2026-12-08T18:09:38Z
- **Resolver:** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`.
- No designer and no planner: the S2d plan landed at 498 with its judge.
- The standing request asked that every role run as the routing table specifies and that the evaluator be present. Both roles this pick needed (executor, evaluator) ran on their resolved lanes, with no fallback.
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1` (branch `sprint/world-iter499-row291-s2d-d1` at `357c1940`). The first probe ran from `/tmp` and failed (rc 1, "Not inside a trusted directory"); re-run from the worktree, rc 0. Directive `/tmp/codex_directive_iter499_d1.txt` (≥200 B asserted, stdin closed, `GOCACHE`/`GOMODCACHE` and the run scratch `--add-dir`). 166,827 tok, rc 0, about 11 minutes; `D1_STATUS: COMPLETE`. `prep` was UNINFORMATIVE UNDER SANDBOX (loopback bind), as labelled.
- **Evaluator:** Agent `sonnet`, background, in slot `judge-1` at `6c182904`: 42,628 tok, 5 tool calls, 2.0 min. generator ≠ judge: cross-vendor. The run was short, so the controller re-ran one of its mutations itself: (d), the documented path changed in the docs only. The control passed and the mutant failed `TestPackageScopeActivationFixtures`, as the judge reported.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` 166,827 · evaluator Agent `sonnet` 42,628.
- **Metered:** $0. Codex 43.0% used of 67.6% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, observed 18:12Z).

**D1** (PR #915, merge `a98f1800`; commit `6c182904`, controller-committed for the sandboxed executor):
- `host/daemon/package_scope_surfaces_test.go` (new, 100 lines): `TestPackageScopeActivationFixtures`, the linked-worktree fixture, the staged reservation with an absent `src/` ancestor, a lead-credential MCP read, and the parser for Quickstart §23's three worker bodies (Write, Edit, Delete; `packages/san/src/example.ail`).
- `cmd/ailang-worldd`: `TestPackageWorkerHelp` (help text; fixture store and tree observed unchanged under a terminal trap), `TestPackageWorkerHostAwareness` (both generated gate copies), `TestSessionNewPresetEqualsDeclaredEffects` selector controls via `broker.Allows`, and `TestAttendedPackageMintReuse` comparing the documented argv and observing its public refusal before any terminal open.
- Production edits are prose only: eight lines of static guidance in `sessionNewHelp`, and the deny message in `hosts_awareness.go` and `mcp_stdio.go`.
- Docs: `docs/QUICKSTART.md` §23 (§9 byte-identical) and `docs/presets.md`.
- **Size:** 246+/4− = **250**, at the checkpoint cap (plan 230; the daemon fixture took 100 lines against 82). The running total is 250 of 750, so D1b 247 + D2 250 = 747. E2's stop rule binds D1b.
- The #911 overlap was only the file `session_new.go`; the edit sits in `sessionNewHelp`, clear of `ephemeralContainer`. No #912 collision.

**Base re-pin (amendment E7):** the plan's runner hard-pins base `2f9d1b69`, which is nine commits behind dev (six non-merge), so `base` legs would refuse. The controller copied the scratch directory to `~/.ailang/state/world-iter499/run-scratch` and changed line 4 only (sha256 `2830daa3…`). E7 in the plan records it.

**Controller legs outside the sandbox** (pinned rc.5, default macOS `TMPDIR`, isolated AILANG state per leg), rc / PASS / SKIP:

| Leg | base `357c1940` | D1 `6c182904` |
|---|---|---|
| cut | 0 / 50 / 0 | 0 / 50 / 0 |
| b9 | 0 / 52 / 0 | 0 / 52 / 0 |
| census | 0 / 28 / 0 | 0 / 29 / 0 |
| census-scan | 0 / 1 / 0 | 0 / 1 / 0 |
| prep | 0 / 10 / 0 | 0 / 11 / 0 |
| rats | 0 / 71 / 0 | 0 / 71 / 0 |
| sockets | 0 / 16 / 0 | 0 / 16 / 0 |
| default-tmp | 0 / 161 / 0 | 0 / 161 / 0 |
| cli-package | 0 / 2,385 / 48 (re-run alone) | 0 / 2,387 / 48 |
| pkg-daemon | 0 / 1,438 / 10 | 0 / 1,439 / 10 |
| floor | 0 / 196 / 5 | 0 / 196 / 5 |
| trial | 0 / 54 / 0 | 0 / 54 / 0 |

help, compile, vet, vet-linux, fmt-D1, comments and law-inventory were rc 0 on both. Each PASS delta is a new D1 test. The first base `cli-package` run hit its 600 s bound (rc 124, 1,896 PASS) while the executor ran concurrently; the re-run alone passed.

**Judge (sonnet): PASS 90/100, 0 blocking.** Rubric: plan 22/25, tests/mutants 24/25, safety/scope 19/20, docs 13/15, size/hygiene 12/15. Eight mutations, each restored, each reddened its named test: the help paragraph deleted; the deny text reverted in `hosts_awareness.go`, and separately in `mcp_stdio.go`; §23's Edit and Delete bodies swapped; the third body removed; the path changed in the docs only; the fixture creating `packages/san/src`; the Delete grant scope set to `worktree`. The seven cut-arm tests passed 7/7, and `TestSeToolsQuickstartPayloadsVerbatim` passed. Non-blocking:
- (1) D1 is at the cap.
- (2) "D1 builds refuse issuance" and "S2d D2 enabled" go stale at D2, so D2 must update `session_new.go`, QUICKSTART §23 and `presets.md` together.
- (3) The module-root-equals-worktree-root sentence is pinned only by a substring; its behaviour is D2's.
- (4) The host-awareness and argv checks pin wording, not behaviour (acceptable for D1).
- (5) The gate deny text is longer.

The judge did not read the design doc in full; it grepped it for "module root".

**PR CI:** head `6c182904` 4/4 green at attempt 1. **Dev CI on `a98f1800`:** 4/4 green at attempt 2. Attempt 1 (run 48136543077, job 147726475647) was red only on `go real AILANG binary gate`: `host/daemon` `TestDaemonBindsExecLongAndShutsItDown/close`, "daemon teardown = {PGID:26933 Status:abandoned}, <nil>, active=0". The attended PLE merges #913 (`13d77813`) and #914 (`61b81c49`) landed on dev between PR CI and the merge, each 4/4 green on its own, so the merge tree (`93a1974b`) is not the PR head's tree (`07ee88ab`) and its combination had no CI before dev. The test is exec-long teardown (row 145's), which D1 does not touch. On the merged tree in slot `check-1` it passed 20/20 (`-count=20`, isolated state), and `rerun --failed` made attempt 2 green. This is its second recorded instance (the first, on `/shutdown`, is in iteration 493's log entry), so under D-WORLD-109 (2) it is logged here, not filed as a row.

**Ruled out:**
- That #912 caused dev's red: the PR head was 4/4 green and attempt 2 was green on the same tree (#912 does touch the credentials store the rig uses, so this rests on the two greens, not on an untouched read set).
- That D1 opens issuance: the four cut arms pass unchanged, and `TestAttendedPackageMintReuse` observes the documented argv refused with zero terminal opens.

**Frictions:**
1. The plan's runner hard-pins its base SHA, so any dev movement between plan and checkpoint means a hand-edited runner copy. This is the second checkpoint-runner amendment in two fires (E6, E7).
2. Running base legs concurrently with the executor put `cli-package` over its 600 s bound (rc 124). Base and executor work compete for the rig.
3. The loop merged #915 with `--match-head-commit` while dev had moved two attended merges past the PR's base. `mergeStateStatus` read `CLEAN`, so the combined tree reached dev with no CI of its own. It came back green, but the check that would have caught a real interaction is a re-poll on the merge-result tree, which this fire did not run first.
4. The codex probe recipe gives no working directory; run from `/tmp` it fails "Not inside a trusted directory" (rc 1), which reads as a dead lane. Run it from the worktree.

**Process fix:** none to the charter this fire. Friction 1 is recorded as E7 with the rule for the next checkpoint (re-pin by the same one-line change and record the hash).

**Harness share (last 20):** 0/20 HARNESS of 20 tagged. **Bar-moving landings:** none possible, because no clause is UNMET.

**Next:** row 291 E1 (name a pre-switch test for every D1b helper and add them to the runner's D1b `prep` list, recording the new runner hash), then D1b (executor `codex:gpt-6.2-sol`, test-only, ≤250, E2 stop rule; re-pin the runner base per E7 if dev has moved). D2 is attended. After row 291, the tranche orders rows 151 (D-WORLD-143 = A), 273 Phase 3 (D-WORLD-142 = A) and 269 Phase 2 split (D-WORLD-141 = C).

## 500 — 2026-12-09 — row 291 `w-package-scoped-grants` S2d D1b landed (PR #917): E1 applied first (a named pre-switch test per D1b file group, in the runner's `prep` leg); test-only fixtures at 249 of 250, stopped at the E2 cap; D1c carries the rest (E8); C11-4 two-effect control impossible under L1 (E9); judge sonnet PASS 83, 0 blocking; PR race leg green at attempt 3 [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291 S2d now has D1 + D1b (499 lines). A test-only D1c is next, then the attended D2 enablement.

**Pick:** row 291 E1 then D1b, 499's **Next**.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET, so no critical-path row competes. **Ledger:** 0 OPEN (`--check` valid, 132 rows).
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #845: 0 allowlisted directives of 12 comments (the issue-scoped watermark is absent, so the whole issue was read). Step 6a: 0 crash notices and 0 transcript notices on #845/#752 (control 107:4). No rotation due. `mission-world` inbox: 0 unread.
- **Gate 1:** local dev was 4 behind; fast-forwarded to `581c161b` (= origin/dev). All 14 skill files (SKILL.md + 13 resources) in both copies match origin/dev. No open PRs from this account. Dev CI on `581c161b`: 4 checks, all green.
- **Orphan traces:** none. `plan-1` holds 498's two untracked plan files, which landed as #908.
- **Reality check:** no D1b commit on origin (`git log --grep D1b` finds only the plan). Since D1, attended #913 (`13d77813`) added a 21st se-tools tool (`world-status`); the plan's "20 names" is stale, and the directive said so. #914 touches no D1b path.

**Routing evidence:** base=581c161b8367e02f713aa4455efbccdb345a108b@2026-12-08T22:09:49Z
- **Resolver:** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`.
- No designer and no planner: the S2d plan landed at 498 with its judge, and E1 is a controller amendment by its own text. The standing request asked that every role run as the routing table specifies and that the evaluator be present. Both roles this pick needed (executor, evaluator) ran on their resolved lanes, with no fallback.
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1` (branch `sprint/world-iter500-row291-s2d-d1b` at `581c161b`). The probe ran from the worktree, rc 0. Directive `/tmp/codex_directive_iter500_d1b.txt` (7,866 B, asserted ≥200 B; stdin closed). It ran with `GOCACHE`/`GOMODCACHE` and the run scratch as `--add-dir`. 176,665 tok, rc 0, `D1B_STATUS: PARTIAL` (stopped at the cap, as E2(b) prescribes). Its `prep` was UNINFORMATIVE UNDER SANDBOX (loopback bind), as labelled.
- **Evaluator:** Agent `sonnet`, foreground, in slot `judge-1` at `df0b28fc`: 67,243 tok, 13 tool calls, 2.7 min. generator ≠ judge: cross-vendor. Because the run was short, the controller re-ran two of its mutations itself. REPLAY-MULTI-RUN survived (rc 0, control rc 0). REPLAY-LEGACY reddened `TestPackageScopedReplayLegacyPlan` (rc 1), as the judge reported.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` 176,665 · evaluator Agent `sonnet` 67,243.
- **Metered:** $0. Codex 44.0% used of 72.1% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, observed 23:35Z).

**E1, applied before D1b ran:** the runner was copied to `~/.ailang/state/world-iter500/run-scratch`. Line 4's base was re-pinned to `581c161b` (E7's one-line change). The non-base `prep` branch was split: D1 keeps its six names, and D1b/D2 add six pre-switch names over `./host/broker` as well, with a 300 s bound (sha256 `8ba755fc…`). The names were fixed in the directive before the executor ran:
- `TestPackageScopeWorkerScenarioHelpers` (daemon)
- `TestCLIPackageWorkerRigStaged` and `TestPackageWorkerExpectedNameTables` (CLI)
- `TestPackageScopeStoredSelectorFixtures` (transitionreg)
- `TestPackageScopeBindFixtures` (broker)
- `TestPackageScopedConcurrentBudgetReplay` (coordinator)

Before the run, a `git grep` found none of the five new names on origin/dev.

**D1b** (PR #917, merge `f8e8e109`; `df0b28fc`, controller-committed for the sandboxed executor), six `_test.go` files, +214/−35 = **249**:

| Helper | Called by | Positive observation |
|---|---|---|
| `mintScopeWorker` | `TestPackageScopeWorkerScenarioHelpers` | distinct same-episode worker tokens and reservations; the staged Write lands exact bytes at a previously absent target, and the world entry count is unchanged |
| `stagedPackageToolNames` | `TestPackageWorkerExpectedNameTables` | exact worker lists, including `world-status` on episode Read |
| `storedDeleteSelector` | `TestPackageScopeStoredSelectorFixtures` | the staged archive reader returns the exact selector bytes and rejects the concrete-scope variant |
| `packageDeleteSelector` | `TestPackageScopeBindFixtures` | the staged handler gets the exact concrete Delete request and debits one unit from two |
| `snapshotReplayState`, `checkPackageReplayLegacy` | both coordinator replay tests | the mixed record's real replay gives a typed divergence with nothing changed; a legal one-effect receipt from real `Dispatch` replays byte-for-byte |

`TestCLIPackageWorkerRigStaged` reuses D1's linked CLI fixture. It checks the exact mint output, one terminal open, a 0600 token file and that the prior credential row is preserved. The four cut arms and the public replay-disabled assertion are unchanged. No production file changed.

**Amendments** (`73a02c9f`, in the same PR):
- **E8:** D1b stopped at the cap. Three items move to a test-only **D1c** (≤250, the same E1 discipline): the daemon MCP/A2A worker scenario helpers, the sibling evidence through the live handler since #897, and the worker CLI tool-list rendering. The cap is re-baselined to D1 250 + D1b 249 + D1c (measured) + D2 250.
- **E9:** `effectplan.go` sets `maxPlanEffectsV1 = 1` (L1), so real `Dispatch` cannot commit the two-effect receipt C11-4 asked for. REPLAY-MULTI-RUN is unreachable, and the amendment removes it from the D2 expectations.

**Controller legs outside the sandbox** (pinned rc.5, default macOS `TMPDIR`, isolated AILANG state per leg), PASS (SKIP), all rc 0:

| Leg | base `581c161b` | D1b `df0b28fc` |
|---|---|---|
| cut / b9 / bind | 50 / 52 / 53 | 50 / 52 / 53 |
| authority / ledger / census / census-scan | 40 / 44 / 30 / 1 | 40 / 44 / 30 / 1 |
| prep | 10 (base list) | 25, all 12 required names PASS, none skipped |
| rats / sockets / default-tmp / probe-control | 71 / 16 / 161 / 2 | 71 / 16 / 161 / 2 |
| pkg-transitionreg | 128 | 129 |
| floor / trial | 196 (5) / 54 | 196 (5) / 54 |
| pkg-coordinator / pkg-broker | 371 / 1,527 (22) | 371 / 1,528 (22) |
| pkg-daemon / cli-package | 1,445 (10) / 2,391 (48) | 1,446 (10) / 2,393 (48) |

compile, vet, vet-linux, fmt-D1b, comments and law-inventory were rc 0 on both. Each PASS delta is a new D1b test; pkg-coordinator is flat because D1b changed existing coordinator tests rather than adding one. Base and current heavy legs ran one tree at a time, so 499's concurrent-load timeout did not recur.

**Judge (sonnet): PASS 83/100, 0 blocking.**
- **Rubric:** plan/E1 19/25, tests/mutants 21/25, safety/scope 19/20, deviations/docs 10/15, size/hygiene 14/15.
- **Coverage:** all 7 named tests and all 4 cut arms PASS with no skips.
- **Mutations:** 7 of 8 killed by their named test:
  - `bindFileSelector` result discarded
  - reserved-scope check disabled
  - package path index inverted
  - token mode set to 0644
  - `ailang-edit` effect changed
  - REPLAY-LEGACY
  - REPLAY-MULTI-RECORD

  The survivor is REPLAY-MULTI-RUN, explained by L1.
- **Non-blocking findings:**
  - (1) The C11-4 substitution and the D1c deferral had no amendment. Both are now fixed by E9 and E8 in this PR.
  - (2) `TestCLIPackageWorkerRigStaged` has one large compound condition, which makes a failure hard to diagnose.
  - (3) `removed-live-state` keeps only a byte assertion. Its live observers are D2's, as the plan allows.

**PR CI on `73a02c9f`:** `go race gate` was red twice. Each time the failure was in code D1b does not touch, and each package that failed in one attempt passed in the other:
- **Attempt 1** (run 48182086315): `host/daemon` `TestCommitInvocationReceiptIdentity/A_landed_uncertain_then_B_on_top`, `commit_budget_test.go:323` HeadConflict (`FAIL host/daemon 598.2 s`; broker ok). This is **row 265, instance 8**.
- **Attempt 2:** `host/broker` `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential/host/broker/exec_long.go/driver0`, "driveExecLongHostNode Start: sandbox-start: cannot identify gated sandbox process" (`exec_long.go:646`, `agentrun.ProcessIdentity` returned not-live or empty birth; daemon ok). This is the **first recorded instance**, so under D-WORLD-109 (2) it is logged here and not filed as a row.
- **Attempt 3:** green, 4/4.

The two DATA RACE blocks in each log are the gate's own `racecontrol` positive control. Locally on the D1b tree: `TestCommitInvocationReceiptIdentity` passed `-race -count=10` (rc 0), and the broker census passed `-race -count=3` (rc 0; 3 PASS, `driver0` exercised each time). Dev did not move during CI (`mergeable` CLEAN, base = `581c161b`), so the merge tree is the tested tree.

**Dev CI on `f8e8e109`:** 4/4 green at attempt 1 (`go host build + test gate`, `go race gate`, `go real AILANG binary gate`, `ailang-code verify gate`). LANDED.

**Ruled out:**
- That D1b caused either race-leg red. Neither failing test's file or package code is in the diff, each failing package passed on the other attempt on the same tree, and both pass locally under `-race`. D1b does add an ~8 s test to `host/daemon`, so "D1b adds no load to that package" is not the argument.
- That E1's tests run only in the sandbox: the outside `prep` leg required PASS for all twelve names.

**Frictions:**
1. The executor's sandbox cannot run the `prep` leg that E1 makes load-bearing (loopback bind), so E1 is only verified by the controller's outside leg. This is by design but worth naming.
2. The PR race leg needed three attempts for two different flakes, which cost about 50 minutes of wall-clock.
3. The plan's census numbers (20 names) were stale within a day of #913. The directive carried the correction; the plan text itself still says 20.

**Process fix:** none to the charter. E8 and E9 are the plan-level records.

**Harness share (last 20):** 0/20 HARNESS of 20 tagged. **Bar-moving landings:** none possible, because no clause is UNMET.

**Next:** row 291 D1c (executor `codex:gpt-6.2-sol`, test-only, ≤250). First name its pre-switch tests in the runner's `prep` leg and record the new hash (E1/E8), and re-pin the base per E7 if dev has moved. D2 is attended. After row 291, the tranche orders rows 151 (D-WORLD-143 = A), 273 Phase 3 (D-WORLD-142 = A) and 269 Phase 2 split (D-WORLD-141 = C).

## 501 — 2026-12-09 — row 291 `w-package-scoped-grants` S2d D1c landed (PR #919): daemon MCP/A2A worker route helpers, sibling read evidence through the live handler, reusable CLI tool-list rendering; test-only at 250 of 250, each helper run by a named pre-switch test (E1); cap re-baselined to 999 (E10); judge sonnet PASS 82, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 291 S2d now has D1 + D1b + D1c (749 lines). The attended D2 enablement is next.

**Pick:** row 291 D1c, 500's **Next**.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET, so no critical-path row competes. **Ledger:** 0 OPEN.
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #845: 0 allowlisted directives of 13 comments (the issue-scoped watermark is absent, so the whole issue was read). Step 6a: 0 crash notices and 0 transcript notices on #845/#752 (control 107:4). `mission-world` inbox: 0 unread (positive control: the read listing returned 143).
- **Gate 1:** local dev = origin/dev = `e9347c44`. All 28 skill files (SKILL.md + 13 resources, in both the resolved symlink copy and the pin) match origin/dev; the positive control (gate-0 at its last edit's parent) fired. No open PRs from this account. Dev CI on `e9347c44`: 4 checks, all green.
- **Orphan traces:** none. `exec-1` held 500's landed D1b branch; `record-1` held 500's landed record.
- **Reality check:** no D1c commit on origin (`git log --grep D1c` finds only 500's record and E8). A `git grep` on origin/dev found none of the three new test names (control: `TestPackageScopeWorkerScenarioHelpers` found 1). Code at `e9347c44` is byte-identical to D1b's measured tree `df0b28fc` outside `design_docs/` (`git diff --stat` empty).

**Routing evidence:** base=e9347c44a5ea7e7a3d3e4fd876072657db463299@2026-12-09T02:09:49Z
- **Resolver:** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`.
- No designer and no planner: the S2d plan landed at 498 with its judge, and E1/E8 make the pre-switch names a controller step. Both roles this pick needed ran on their resolved lanes, with no fallback. The operator's standing request (spawn every role per the routing table; evaluator required) was met.
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1` (branch `sprint/world-iter501-row291-s2d-d1c` at `e9347c44`). Probe from the worktree rc 0. Directive `/tmp/codex_directive_iter501_d1c.txt` (asserted ≥200 B; stdin closed), with `GOCACHE`/`GOMODCACHE` and the run scratch as `--add-dir`. 152,006 tok, rc 0, `D1C_STATUS: PARTIAL` — its only gap was `prep`, UNINFORMATIVE UNDER SANDBOX (loopback bind), labelled as such.
- **Evaluator:** Agent `sonnet`, foreground, in slot `judge-1` at `587e52e5`: 56,354 tok, 12 tool calls, 4.9 min. generator ≠ judge: cross-vendor.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` 152,006 · evaluator Agent `sonnet` 56,354.
- **Metered:** $0. Codex 44.0% used of 74.2% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, observed 02:11Z).

**E1, applied before D1c ran:** the runner was copied to `~/.ailang/state/world-iter501/run-scratch`. Line 4's base was re-pinned to `e9347c44` (E7's one-line change); `fmt-D1c` was added to the gofmt case with a D1c row in `milestones.json`; and three names were appended to the non-base `prep` leg's run and `require_pass` lists (sha256 `23dcb4a9…`). The names were fixed in the directive before the executor ran:
- `TestPackageScopeWorkerRouteHelpers` (daemon) — E8 item (a)
- `TestPackageScopeSiblingReadEvidence` (daemon) — E8 item (b)
- `TestCLIPackageWorkerToolListRendering` (CLI) — E8 item (c)

**D1c** (PR #919, merge `268583cb`; `587e52e5`, controller-committed for the sandboxed executor), three `_test.go` files, +244/−6 = **250**; running total D1 250 + D1b 249 + D1c 250 = **749**:

| Helper | Called by | Positive observation |
|---|---|---|
| `seMCPCallBody` (also now behind `seRig.call`) | `TestPackageScopeWorkerRouteHelpers` | exact JSON-RPC frame bytes |
| `scopeA2A` | `TestPackageScopeWorkerRouteHelpers` | exact A2A task frame; worker refused `-32001 unknown session credential`; lead twin `completed` with its invocation metadata |
| `scopeLiveMCP` | `TestPackageScopeWorkerRouteHelpers` | lead MCP write commits with its effect record, inside `S2D_LIVE_*` markers |
| `scopeRecord` | `TestPackageScopeWorkerRouteHelpers` | stored invocation ids `mcp:<ep>:…` and `a2a:<ep>:<task>`; empty registry ref |
| `replayScopeInvocations` | `TestPackageScopeWorkerRouteHelpers` | real coordinator `Replay` of both records returns the archived bytes (sha256 = output ref); head and journal unchanged |
| `scopeWorkerGrants` | both daemon tests | the staged credential's persisted grants drive the staged write handler (exact bytes on disk, head unchanged) and the live read handler |
| (fixture) | `TestPackageScopeSiblingReadEvidence` | normal sibling read returns exact bytes; `deny_read` sibling refused with the exact message; both files keep sha256 and line count |
| `cliRenderedToolNames` | `TestCLIPackageWorkerToolListRendering` | lead `tools list` parses to exactly the 13 default names; world log unchanged |

The worker's public MCP call is refused 401 `unknown session credential` and its A2A call `-32001`, with head, entry count and target absent before and after: issuance is still closed. The four cut arms and the public replay-disabled assertion are unchanged. No production file changed.

**Amendment E10** (`4342ba34`, in the same PR): D1c at 250; the sprint cap is re-baselined to D1 250 + D1b 249 + D1c 250 + D2 250 = **999**. D2 inherits two obligations: bind the printed `S2D_LIVE_*`/`S2D_REPLAY_*` markers (its probe overlay and REPLAY-PROBE), and build the CLI worker arm with its own worker rig and list.

**Controller legs outside the sandbox** (pinned rc.5, default macOS `TMPDIR`, isolated AILANG state per leg), PASS (SKIP), all rc 0:

| Leg | base `e9347c44` | D1c `587e52e5` |
|---|---|---|
| cut / b9 / bind | 50 / 52 / 53 | 50 / 52 / 53 |
| authority / ledger / census / census-scan | 40 / 44 / 30 / 1 | 40 / 44 / 30 / 1 |
| prep | 10 (base list) | 28, all 15 required names PASS, none skipped |
| rats / sockets / default-tmp / probe-control | 71 / 16 / 161 / 2 † | 71 / 16 / 161 / 2 |
| pkg-transitionreg / floor / trial | 129 / 196 (5) / 54 † | 129 / 196 (5) / 54 |
| pkg-coordinator / pkg-broker | 371 / 1,528 (22) † | 371 / 1,528 (22) |
| pkg-daemon / cli-package | 1,446 (10) / 2,393 (48) † | 1,448 (10) / 2,394 (48) ‡ |
| whole `host/verifygate` | — | ok (387 s) |

† Measured at iteration 500 on `df0b28fc`, whose code is byte-identical to `e9347c44` outside `design_docs/`; not re-run on the new SHA. ‡ `cli-package` hit the runner's 600 s bound at 1,370 PASS / 0 FAIL under rig load ~15 (other fleet work); re-run alone under a 1,500 s bound: rc 0, 2,394 PASS / 48 SKIP / 0 FAIL in 572 s. The new CLI test takes 6.6 s. compile, vet, vet-linux, fmt-D1c, comments and law-inventory were rc 0. Each PASS delta is a new D1c test.

**Judge (sonnet): PASS 82/100, 0 blocking.**
- **Rubric:** plan/E1 21/25, tests/mutants 21/25, safety/scope 19/20, deviations/docs 11/15, size/hygiene 10/15.
- **Coverage:** all three named tests and their peers (`TestPackageScopeWorkerScenarioHelpers`, `TestPackageScopedDispatch`, `TestCLIAgainstSeToolsDaemon`, `TestCLIPackageWorkerRigStaged`) PASS with no skips.
- **Mutations:** 6 of 7 killed by their named test: worker MCP on the lead token; worker A2A on the lead token; replay compared against the other record; `DenyRead` dropped (fixture); production `mcpclient.go` drops the last tool (M4); production `required:` label renamed (M4b). The survivor is deleting the four `S2D_*` markers, which no test reads yet. The controller re-ran M4 itself: mutant rc 1 (`workspace-search` missing), control rc 0.
- **Non-blocking findings:**
  - (1) The executor's report says the CLI test checks "the published manifest matched the independent 21-name expectation". It does not: it checks the lead's 13 default names and the log only. The helper is reusable; the worker arm is D2's (E10).
  - (2) The phase markers are printed, not asserted (E10).
  - (3) The helpers fit D2's `TestPackageScopedBrokerSurfaces/{mcp,a2a,replay}`; D2 must add cold-call observers.

**PR CI on `4342ba34`:** 4/4 green at attempt 1 (`go host build + test gate`, `go race gate`, `go real AILANG binary gate`, `ailang-code verify gate`). Dev did not move during CI (`mergeable` CLEAN, base = `e9347c44`), so the merge tree is the tested tree.

**Dev CI on `268583cb`:** 4/4 green at attempt 1. LANDED.

**Ruled out:**
- That the `cli-package` timeout was caused by D1c: 0 FAIL at the kill, the new test takes 6.6 s, and the alone re-run passed.
- That the `seRig.call` refactor changed request bytes: `seMCPCallBody` marshals the same map with `json.Marshal` (sorted keys), and `TestPackageScopeWorkerRouteHelpers` pins the exact bytes.

**Frictions:**
1. The executor's sandbox cannot run `prep` (loopback bind), so E1 is verified only by the controller's outside leg, as at 500.
2. The executor's report overstated one test's coverage (judge finding 1). The judge caught it because the directive named the claim as something to check against the code.
3. `cli-package` ran 572 s alone at load ~15, close to the runner's 600 s bound; under fleet load the bound is shorter than the work.

**Process fix:** none to the charter. E10 is the plan-level record.

**Harness share (last 20):** 0/20 HARNESS of 20 tagged. **Bar-moving landings:** none possible, because no clause is UNMET.

**Next:** row 291 D2 is attended (packet in the plan plus E2(c), E3, E9, E10). The loop moves on to row 151 (D-WORLD-143 = A), then 273 Phase 3 (D-WORLD-142 = A) and 269 Phase 2 split (D-WORLD-141 = C), in the tranche's order.

## 502 — 2026-12-09 — row 151 `w-agent-generated-projections` design r5/r6 landed (PR #921): D-WORLD-143 = A adopted and reconciled with #824/#879/#902; r5 and r6 quorums BLOCKED, the fourth blocked round; the controller's own SPLIT was blocked by the judge as unauthorised, so the row is PARKED needs-human-review on D-WORLD-146 with the split recommended; judge sonnet round 2 PASS 84 [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 151 (the v1.0.0 release headline, D-WORLD-81) now has a design on Mark's ruling A. Nothing is plannable until D-WORLD-146 is answered.

**Pick:** row 151, 501's **Next** (D-WORLD-143 = A, attended 2026-12-08).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET, so no critical-path row competes. **Ledger:** 0 OPEN on arrival.
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #845: 0 allowlisted directives of 14 comments (the issue-scoped watermark is absent, so the whole issue was read); #752 since the mission watermark: 0. Step 6a: 0 crash notices and 0 transcript notices on #845/#752 (control 107:4). `mission-world` inbox: 0 unread (positive control: 143 read).
- **Gate 1:** local dev `e9347c44` was 5 behind origin/dev `cba0bd4c`, so charter and log were read from origin. All 28 skill files (SKILL.md + 13 resources, in both the resolved symlink copy and the pin) match origin/dev. No open PRs from this account. Dev CI on `cba0bd4c`: 4 checks, all green.
- **Orphan traces:** none. The slots held 501's landed branches.
- **Reality check:** the design doc was r4 (`34a4e30b`), written before the ruling. Since then the attended PRs #824 (A2UI views store, Go validator and routes, merge `831fa67a`), #879, #902 and `9ffb1198` had landed. The controller measured: no catalog document and no view law in the tree (control: the `a2ui` grep finds 3 files); 0 hits for `createSurface`/`updateComponents` and for `propose_view`. #824's catalogId is a Go constant only (`views.go:30`).

**Routing evidence:** base=abb94a981e588c08b178e233aaae1ba1c1450e0a@2026-12-09T07:41:54Z (Gate 1 base `cba0bd4c…`@2026-12-09T06:09:45Z)
- **Resolver:** designer `recipe claude:claude-opus-5-5 declared:provider-pin` (the seed). The rotation's next entry after `codex:gpt-6.2-sol` (pointer file) is the GLM rung, at `pi:ollama/glm-5.4:cloud` in the driver's fallback list. It probed rc 0 and the pointer is now `pi:ollama/glm-5.4:cloud`. The planner (`codex:gpt-6.2-sol declared:planner-lane-default-pin`) and executor (`codex:gpt-6.2-sol declared:provider-pin`) were not spawned: no doc reached a plannable state. Evaluator: `agent-tool sonnet declared:alias-pin`.
- **Designer run 1 (r5):** `mission_pi_run.sh` verdict `ok`, 917 s, 104 tools; 218,587 in / 126,997 out tok (cache read 9.4M); $0 metered (Ollama subscription).
- **Designer run 2 (r6):** verdict `provider_quota` rc 19 at 1,235 s and 160 tools (Ollama 429 "session usage limit"); 299,840 in / 198,691 out tok (cache read 16.2M). The lane was recorded dead (`mission-lane-dead.sh designer`). The partial was measured under the pi rule (b) for a non-empty diff: every r5 reviewer fix was applied, and the run was cutting length (947 lines against the directive's 900) when the quota hit. The controller did not fall back. It restored one sentence the trim had cut and announced it would restore ("D-WORLD-64 stands as written") and filled §11.
- **Quorum:** `ailang design-quorum --author pi:ollama/glm-5.4:cloud` seated kimi-k3.1-pro, fable-5.2 and gpt-6.2-astra, with Z-AI sitting out.
  - r5 (`…06-28-44Z`): BLOCKED, 3 of 3 present ($0.113 kimi).
  - r6 (`…06-52-31Z`): BLOCKED, 3 of 3 present (fable, astra, gemini-4-neon in the reserve seat at $0.098; kimi absent, unreachable).
  - Controller verdict pass both rounds.
- **Evaluator:** Agent `sonnet`, foreground, its own judge slots; generator ≠ judge (Z-AI designer, Anthropic judge).
  - Round 1 at `936e4292` (`judge-1`): 83,886 tok, 24 tools, 2.7 min — **71 FAIL**, one blocking finding.
  - Round 2 at `98448e48` (`judge-2`): 38,851 tok, 6 tools — **84 PASS**, 0 blocking.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · designer `pi:ollama/glm-5.4:cloud` 345,584 + 498,531 (in+out) · evaluator Agent `sonnet` 83,886 + 38,851.
- **Metered:** $0.21 (quorum seats only). Codex 46.0% used of 78.1% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, 06:52Z).
- The operator's standing request (spawn every role per the routing table; evaluator required) was met for the roles this pick needed. The planner and executor had no plannable input, which is stated above rather than skipped silently.

**Controller measurements (first-party, at google/A2UI `238bc7c2` and origin/dev):**

| # | Claim | Command → observed |
|---|---|---|
| M0 | v1.0 `Component` shape | `jq '.["$defs"].Component' agent_to_renderer.json` → `allOf` ComponentCommon + catalog `anyComponent` + `component` ≠ `Surface`, `unevaluatedProperties: false`; ComponentCommon keys `@accessibility,@catalogId,@metadata,id`, required `id`. So #824's `type`/`props` entry is non-conformant. |
| M1 | which message carries `components` | `CreateSurfaceMessage.createSurface` keys `surfaceId, catalogId, sendDataModel, components, dataModel, metadata`, required `surfaceId`; `UpdateComponentsMessage` needs an entry with id `root`; catalogId should carry a domain prefix. `server_to_client.json` 404 at that commit. |
| M2 | #824 and zero chart series | `views.go:341` → `chart requires at least 1 series`, so r5's `"series": []` example was wrong |
| M3 | today's view write paths | `POST /surface/episode-views.json` → `persistEpisodeView` (`surface_views.go:242`, actor `agent`; func at :74); scheduler direct (`scheduler_present.go:79`); MCP via `coord.Dispatch` (`projection/mcp.go:156`) |
| M4 | binding spelling (r6 fable premise) | `DataBinding` = `{"@path"}`, `FunctionCall` = `{"@call", catalogId}` + catalog fn or `IndexSystemFunction`; control: 21 defs. r6's spelling is right; the value-depth rule is the real gap |
| M5 | sketch on the current pin | Appendix A text (sha256 `7e7e150e…`, 152 lines) on v1.0.0-rc.5: `check` clean, `ai-check -strict` verified 14/14, `test` 69 passed / 0 failed |

**The doc (PR #921, merge `abb94a98`):** `design_docs/planned/w-agent-generated-projections.md` r4 → r6. It has 969 lines and +820/−620 across `936e4292` (r5/r6) and `98448e48` (the disposition correction).
- r5 makes the v1.0 flat list the committed object under a World catalog document. It keeps the nested tree as renderer-internal, records #824/#879/#902/`9ffb1198` as DONE, and re-cuts the slices to the missing work. The slices are S1 (catalog document, `.ail` law, differential test; ≈725), S2 (v2 committed shape with read-compat; ≈1,000), S3 (renderer converter and stock projection; ≈750), S4 (agent write path; ≈1,000) and S5 (front card; ≈500).
- r6 answers r5's three rejects. It separates World-catalog conformance from a lossy stock projection (A16a/A16b) and routes S4 through the coordinator. It also adds V68–V79, two of them honestly UNMEASURED.

**Disposition (four blocked rounds: r3, r4, r5, r6).** The r6 objections span three surfaces: S1/S2 (fable: the key rule must apply at every depth of a property value), S4 (astra: the HTTP POST must route through the coordinator; gemini: probe `Coordinator.Dispatch` now, atomicity, an idempotency key) and §3.1/§3.2 (gemini: `purpose`/`title` in v2). The controller first routed a SPLIT itself. The round-1 judge blocked it: the split rule requires a reviewer to flip to pass, none did, and r6 was the single re-quorum after a revision. **The correction is PARKED needs-human-review on D-WORLD-146** (A split, recommended · B r7 · C plan S1 now), with the split kept as the recommendation. The correction is commit `98448e48`, and round 2 passed it.

**Gate 3b:** PR #921 CI on head `98448e48`. Attempt 1 went 3/4: the race leg failed on row 266's `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (`episode_finish_surface_rig_test.go:410`, same message shape as earlier instances; instance 13, on a docs-only diff). Its two DATA RACE blocks were the job's own known-positive control. `rerun --failed` gave 4/4 at attempt 2. `MERGEABLE CLEAN` with base still `cba0bd4c`; merged `--match-head-commit` → `abb94a98`. **Dev CI on `abb94a98`:** 4/4 green at attempt 1. LANDED (the doc; the row is parked).

**Ruled out:**
- That r6's binding spelling was wrong (fable r6 premise): M4 shows `@path` and `@call`.
- That the race red came from this PR: the diff is one Markdown file, and the test is row 266's known flake at its 13th instance.
- Falling back to the next designer lane after rc 19: the partial was complete for every fix, so a second lane would have repeated finished work. Gate-3 pi rule (b).

**Frictions:**
1. **Stale pin in the brief.** CLAUDE.md and the shared prompt still say v0.64.1. CI has pinned v1.0.0-rc.5 since 2026-12-07, so the designer gated the sketch on v0.64.1 and the controller re-ran it on rc.5 (M5). The doc carries a pin note.
2. **Controller routing error, caught by the judge.** The controller applied the split rule without its precondition (a reviewer flipping to pass). The judge caught it at round 1, which is the generator ≠ judge property working.
3. **Designer lane out of quota.** The Ollama Cloud session quota ran out mid-revision (rc 19). The ollama provider line reports request counts only, so `ailang mission quota` could not have predicted it.
4. **Local gate red from observatory pollution.** `verify_ail.sh` failed locally on `contract quality gate: Extra data`. It passed with an isolated `AILANG_STATE_DIR`, matching the recorded observatory-pollution pattern.

**Process fix:** none to the charter. CLAUDE.md's pin line is stale (v0.64.1 vs rc.5); it is noted here for an attended edit, because CLAUDE.md is the attended operator's file.

**Harness share (last 20):** 0/20 HARNESS of 20 tagged. **Bar-moving landings:** none possible, because no clause is UNMET.

**Next:** row 273 Phase 3 (D-WORLD-142 = A), then 269 Phase 2 split (D-WORLD-141 = C). Row 151 waits on D-WORLD-146; under A, the next row-151 iteration does the split and re-quorums the parent once.

## 503 — 2026-12-09 — row 273 `w-agent-world-context-and-messages` Phase 3 design landed (PR #930): new doc `w-agent-messages-read-and-draft` r0→r2 under D-WORLD-142 = A; the landed `ailang-messages` connector contradicts A (its read marks messages read; config admits write modes), so S1 fixes that first; r0 and r1 quorums BLOCKED 2 of 2 present; r2 applies the r1 fixes verbatim under the narrow-refinement carve-out; judge sonnet PASS 83, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 273 Phase 3 (goal D-WORLD-94: all of Mark's agent work through World) now has a plannable design. The next step is the S1 plan.

**Pick:** row 273 Phase 3, 502's **Next** (D-WORLD-142 = A, attended 2026-12-08). The refill tranche (2026-12-08) orders it after 291 D1/D1b and 151, both done or parked.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET, so no critical-path row competes. **Ledger:** 1 OPEN on arrival (D-WORLD-146, row 151).
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. Directives: #845 had 0 allowlisted of 15 comments and #752 had 0 of 46 (both watermarks absent, so both issues were read whole). Step 6a: 0 crash notices and 0 transcript notices (control 107:4). `mission-world` inbox: 0 unread (positive control: 144 listed).
- **Gate 1:** local dev = origin/dev = `5086841e`. All 14 skill files in the resolved symlink copy match origin/dev. No open PRs. Dev CI on `5086841e`: 4 checks, none failing.
- **Orphan traces:** none. The mission slots were clean. Dirty worktrees under `~/.ailang/world-ws/` and `.wt-world-iter443-*` / `.probe-world-iter362-*` are attended episode workspaces and old probes, not this mission's slots.
- **Reality check (controller):** the parent doc's §11.1 says Phase 3 gets its own doc, and its V24 says "World Go has no messages code". That is now stale. Attended PR #880 (`2f065dab`) landed `host/connector/ailang_messages.go`, a built-in `ailang-messages` MCP connector with list, read, inboxes, ack and send tools. The gateway (`host/connector/gateway.go`) has read/draft/write modes. `config.go` pins `gh-read` to read mode, but nothing pins `ailang-messages`.

**Routing evidence:** base=`5086841e758e5acf3cebd47cdaebaff8d1f256e2`@2026-12-09T10:09:43Z (Gate 1 = Gate 3 snap, no drift)
- **Resolver:** designer `recipe claude:claude-opus-5-5 declared:provider-pin` (the seed). The rotation pointer read `pi:ollama/glm-5.4:cloud`, so the next entry was `pi:ollama/kimi-k3.1-pro:cloud`. Its probe returned rc 0 with `errorMessage 429 … session usage limit` (Ollama Cloud, the same bucket glm hit at 502). It was recorded dead (`mission-lane-dead.sh designer`), and the rotation fell to its next entry, `claude:claude-opus-5-5`. The probe through `claude-role`/`claude-sub` returned `ok`. The pointer is now `claude:claude-opus-5-5`. The planner (`agent-tool opus fail-closed:no-doc` at Gate 3 time; pin `codex:gpt-6.2-sol`) and executor (`codex:gpt-6.2-sol`) were not spawned, because this iteration's deliverable is the design. Evaluator: `agent-tool sonnet declared:alias-pin`.
- **Designer run 1 (r0):** `claude-sub -p --model claude-opus-5-5`, 671 s, 93 turns. 174 in + 191,949 cache-create + 11,018,964 cache-read; 71,261 out (26,099 thinking). Subscription, so $0 metered; the CLI reported a $5.17 list-price equivalent.
- **Designer run 2 (r1):** 458 s, 46 turns. 88 in + 132,176 cache-create + 4,227,085 cache-read; 52,983 out. This is the one protocol revision the diet allows.
- **r2:** the controller applied it under the carve-out; no designer run.
- **Quorum:** `ailang design-quorum --author claude:claude-opus-5-5` (Claude benched). Seats present: `codex:gpt-6.2-astra` and `gemini-4-neon`. Absent both rounds: `oc-kimi-k3-1-pro` and `oc-glm-5-4` (unreachable, Ollama Cloud session quota). So both rounds ran at N−2, with no reviewer to restore.
  - r0 (`…10-25-40Z`): BLOCKED 2 of 2 present, gemini $0.067.
  - r1 (`…10-36-52Z`): BLOCKED 2 of 2 present, gemini $0.085.
  - Controller verdict pass both rounds.
- **Evaluator:** Agent `sonnet`, foreground, in its own judge slot (`judge-1` at `0a43c0d8`), 75,667 tok, 17 tools, 99 s. **PASS 83**, 0 blocking. Generator ≠ judge: the designer and the r2 editor were Opus, the judge Sonnet.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · designer `claude:claude-opus-5-5` 71,261 + 52,983 out (cache-read 15.2M) · evaluator Agent `sonnet` 75,667.
- **Metered:** $0.15 (quorum gemini seats only). Codex 46.0% used of 81.4% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, 10:46Z).
- The operator's standing request was met: every role this pick needed was spawned, and the evaluator was spawned and ran. The planner and executor had no plannable input until the doc landed; that is stated here, not skipped silently.

**Controller measurements (first-party, at `5086841e`, rc.5 = `109f119`):**

| # | Claim | Command → observed |
|---|---|---|
| M1 | who can reach the connector gateway | `gw.Call` only at `host/daemon/connectors.go:166`; its caller is `host/projection/mcp_connector.go:72` `invokeConnector`, from `projection/mcp.go:112`; `gatewayFor` seeds only `Mcp.Call` caps. So confined `/mcp/` sessions only. |
| M2 | `read` marks read | rc.5 `messages read --help`: `-peek  Show without marking as read`. Connector argv `{"messages","read",id,"--json"}` (`ailang_messages.go:69`): no `--peek`, and the flag sits after the positional. |
| M3 | sketch (r0/r1/r2) | r0 sha `37fd63af…`: `check` ✓, `verify` 10/10, `test` 73/73, `ai-check` rc 0; controller mutant (line 39, `*` guard) → `VIOLATION inboxNameOk` rc 1. r1 `375f540d…`: 11/11, 86/86. r2 `d80bc1d9…`: 12/12, 92/92, `ai-check` rc 0; `correlationOk` mutant → `VIOLATION correlationOk`. |
| M4 | the store's CAS (r0 objection premise) | `host/store/store.go:892` `CompareAndSetRegistryHead` (zero expected = absent head, durable tx); `GetRegistryHead` :840; no `List`/`LIKE` on heads (control: 17 Store methods); `operator_actions` lifecycle with `claimed`/`uncertain` (`operator_schema.sql:2-32`). |
| M5 | CLI store access | `cmd/ailang-worldd` opens the world store read-only everywhere except `init_seed.go:129` (`store.Open`); the daemon holds the writer lock. |
| M6 | rc.5 read failures (r1 premise, gemini) | isolated local store: absent id → rc 1, `Error: no message found with prefix '<id>'`; `-x` → rc 2. Source `internal/messaging/inbox.go` `FindMessageByPrefix`: `LIKE prefix%` `LIMIT 2`, ambiguous → its own message. |
| M7 | `--correlation` | rc.5 `messages send --help` → `-correlation string`. |
| M8 | scope matching with `:` | `gateway.go:193-205` exact-string key; no `Split` in `gateway.go` (rc 1); `validateSafeToken` refuses only a leading `-` and control characters. |

**The doc (PR #930):** `design_docs/planned/w-agent-messages-read-and-draft.md`, new, 1038 lines including Appendix A (the `messagesauthority.ail` sketch, 116 lines).
- **Authority under A.** There are three tool classes (`toolClass`). Reads are peek-only with a fixed argv, and S1 refuses content reads until S2's named-inbox scopes exist. `send_message` only ever produces a host-stamped draft (`world:<ep>`). `ack_message` is refused before any debit, and config load refuses write modes (the `gh-read` precedent).
- **Named inboxes** are `Mcp.Call` scopes (`inbox-read:<inbox>`, `inbox-draft:<inbox>`), and every fetched row is re-checked against its inbox. Not-found, ambiguous and foreign reads all get one refusal with no stderr. Output is allowlisted, wrapped as untrusted and capped.
- **Drafts** are content-addressed objects behind one global CAS index head.
- **Mark sends** with the attended `ailang-worldd messages send-draft <ref>`, typed `y`. It takes a zero-expected-CAS claim per draft through an operator-proofed daemon route *before* the runner; the fixed argv runs with `--no-envelope` and an empty cwd, on the pinned binary under a 60 s timeout. An unknown outcome is `uncertain` and never retried; `reconcile-draft` exists for that case.
- **Slices:** S1 ≈250, S2 ≈250, S3 ≈240, S4a ≈220, S4b ≈250, S5 ≈220. A proposed decision for dispatch-class inboxes is text only (§10, next free id D-WORLD-147). It is not filed yet, because only S4b needs it; it should be filed when S4b is planned.

**Disposition.**
- **r0 → r1:** both reviewers rejected on one surface, S4's single-use send (sent record after the send; no head or key; an in-memory mutex). The controller measured the premise first (M4, M5). The designer's one allowed revision then answered every point.
- **r1 → r2:** the re-quorum blocked on narrow gaps, each with a reviewer-written fix and none disputing the direction:
  - astra: S1 content reads came before named-inbox scopes;
  - gemini: a §2.5/§2.8 contradiction on read failures, `--correlation`, a send timeout, outcome-route proof and nonce, and scope-parse V-rows.
- **The carve-out applied, so the doc is not parked.** The ratified narrow-refinement carve-out (the parent doc's r2 precedent) lets the controller apply those fixes verbatim. The controller did so after measuring each premise (M6–M8), adding V34–V37 and a `correlationOk` law, with no r2 quorum.
- **The judge read the carve-out as "within the rule, narrowly".** Three fixes offered an either/or or an "e.g." and the controller chose; each choice was backed by a measurement. The judge found no change outside the six objections.

**Judge findings carried to the S1 plan (planner inputs, not edits to the judged doc):**
- **J1:** with content reads refused in S1, `TestReadMessageArgvPeeksFlagsFirst` (M1) needs an argv-builder seam that the doc does not name.
- **J2:** S1 removes the world-assistant app's `list_messages`/`read_message` until S2. That is a behaviour change, and §8/§9 must name it.
- **J3:** `messagesRefusal`'s ordering law is unenforced. The judge's mutant mF swaps the `argsOk`/`inboxOk` branches and passed `verify` and `test`. **Reproduced by the controller**: rc 0 both, 92/92. Add test rows with two facts failing at once.
- **J5:** `correlationOk` says "bytes" but uses `std/string length`; one definition is needed for the Go mirror.
- **J6:** scope §7's "never send" to the connector, or measure other confined routes (e.g. `Ailang.Run`).

**Gate 3b:** PR #930 CI on head `0a43c0d8`. Attempt 1 went 3/4: the race leg failed on row 266's `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (instance 14, on a docs-only diff). `rerun --failed` gave 4/4 at attempt 2. `MERGEABLE CLEAN` with base still `5086841e`; merged `--match-head-commit` → `4779e781`. **Dev CI on `4779e781`:** 4/4 green at attempt 1 (run 48290590016). LANDED.

**Ruled out:**
- That the landed connector cannot contradict A because no preset grants `Mcp.Call` (V09). It can be granted by hand (`--grant`, V10), and `read_message` writes read state even when it is granted read-only. So S1 is real work, not hygiene.
- Reusing `operator_actions` for the send claim. Its kind CHECK needs a credentials schema migration, and its one-active-per-episode unique index would block the episode's start or finish while a send is pending (r1 §2.6, V31).
- Parking after the r1 block. Both remaining objections met the carve-out's (a) and (b), and the judge agreed.

**Frictions:**
1. **zsh `no matches found` aborted the first quorum launch.** An `rm -f /tmp/quorum_iter503_r0.*` glob with no matches killed the `&&` chain before `design-quorum` ran, and the rc file read 1 with no artifact. The re-run used `/bin/bash -c`. This is the recorded `controller-shell-is-zsh` class.
2. **The Ollama Cloud session quota took out three lanes this iteration.** It killed the kimi designer lane and both Ollama quorum seats in both rounds. `ailang mission quota` reports Ollama request counts only, so it cannot predict this (the same as 502).
3. **The designer measured the sketch in `/tmp` and cited it by path.** The controller appended it as Appendix A so the reviewers could read it.

**Process fix:** none.

**Harness share (last 20):** 0/20 HARNESS of 20 tagged. **Bar-moving landings:** none possible, because no clause is UNMET.

**Next:** row 273 Phase 3 **S1 sprint plan** (planner `codex:gpt-6.2-sol`), carrying J1–J3, J5 and J6. Then row 269 Phase 2 split (D-WORLD-141 = C). Row 151 waits on D-WORLD-146.

## 504 — 2026-12-09 — row 273 `w-agent-messages-read-and-draft` S1 sprint plan landed (PR #932): S1a checked laws + drift test + flags-first peek argv seam, S1b admission cut + draft validation; J1–J3, J5, J6 discharged; judge sonnet PASS 81, 0 blocking, amendments E1–E6 split S1b into S1b1/S1b2 [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 273 Phase 3 (goal D-WORLD-94: all of Mark's agent work through World) now has an executable S1 plan; the next fire can run S1a.

**Pick:** row 273 Phase 3 S1 sprint plan, 503's **Next** (D-WORLD-142 = A). The refill tranche orders it after 291 D1/D1b (done; D2 attended) and 151 (parked on D-WORLD-146).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET, so no critical-path row competes. **Ledger:** 1 OPEN on arrival (D-WORLD-146).
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. Directives: #845 had 0 allowlisted of 16 comments (watermark absent, so read whole). Step 6a: 0 crash and 0 transcript notices on #845/#752 (control 107:4). `mission-world` inbox: 0 unread.
- **Gate 1:** local dev `5086841e` was 4 commits behind origin/dev `587c2936` (503's own design and record merges), so state was read from origin. All 14 skill files in both the resolved symlink copy and the pin copy match `sunholo-data/ailang` origin/dev. No open PRs. Dev CI on `587c2936`: 4 checks, all success.
- **Orphan traces:** none. No plan file for S1 on origin, no PR matching the doc, mission slots clean.

**Routing evidence:** base=`587c2936d921c84918a23f2df76f464cc86ba72d`@2026-12-09T14:09:57Z (Gate 1 = Gate 3 snap, no drift)
- **Resolver:** planner `agent-tool opus fail-closed:no-doc`; `derive-planner-lane.sh` printed "design document is missing or unreadable" because it resolved the doc against the stale main checkout, where #930 had not landed. The role's pin is `codex:gpt-6.2-sol`, so per role-spawn-routing §2 rule (a) the controller routed straight to the pin. Evaluator `agent-tool sonnet declared:alias-pin`. Executor `recipe codex:gpt-6.2-sol declared:provider-pin` (not spawned: this fire's deliverable is the plan).
- **Planner:** `codex:gpt-6.2-sol` in slot `plan-1`, detached at `587c2936` (origin/dev, not the stale local HEAD, so the design doc was visible). Probe rc 0 (`ok`). Directive `/tmp/codex_planner_directive_iter504.txt` (≥200 B asserted, stdin closed, `GOCACHE`/`GOMODCACHE` exported, scratch `--add-dir`). rc 0, ≈25 min, **256,548 tok**, `PLAN_STATUS: FINAL`. Only the two plan files changed in the slot.
- **Evaluator:** Agent `sonnet`, foreground, in slot `judge-1` at `587c2936` with the plan files copied in: 91,560 tok, 22 tool calls, 141 s. **PASS 81**, 0 blocking. generator ≠ judge: cross-vendor.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · planner `codex:gpt-6.2-sol` 256,548 · evaluator Agent `sonnet` 91,560.
- **Metered:** $0. Codex 47.0% used of 84.2% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, 14:11Z).
- The operator's standing request was met: the planner and the evaluator both ran on their resolved lanes; no designer was needed (the r2 design landed at 503) and no executor (nothing to execute until the plan lands).

**The plan (PR #932, `b9500517`):** `design_docs/planned/w-agent-messages-read-and-draft-s1-sprint-plan.md` + `sprint_w-agent-messages-read-and-draft-s1.json`.
- **S1a (≈219):** `messagesauthority.ail` S1 subset (6 laws, 56 lines; the trial sketch measured on rc.5: `check` clean, `verify` 5 verified + 1 without contracts, `test` 41/41), Go mirrors in `host/connector/messages_law.go`, a drift test that parses the sketch (decisionpacket pattern), the pure `readMessageArgv` seam (`messages read --peek --json <id>`), `verify_ail.sh` and `semantic-laws.json` wiring.
- **S1b (≈224 as planned; now S1b1 + S1b2):** content reads refused before debit and runner until S2, `ack_message` refused, `send_message` only as a draft (dispatcher arm deleted), config-load `ModeAdmitted` guard (the `gh-read` precedent), `DraftArgAllowed`/`DraftSizeOk`/`CorrelationOk`, host stamp `world:<ep>`, world-assistant README and heartbeat text.
- **Judge findings from 503:** J1 pure argv seam tested directly plus a content-tool refusal witness; J2 the connector JSON stays byte-identical, README and heartbeat change, the S1b commit names the loss until S2; J3 `messagesRefusal` and its five two-facts-failing rows move to S2, which owns that law (the swap mutant gives `test` 98/99 there); J5 correlation counts 128 code points (65 `é` = 130 bytes passes); J6 the guarantee is scoped to the built-in connector (local inventory: 12 exec profiles, 44 commands, 0 `messages send`; `Ailang.Run` argv fixed at `handlers_ailang_run.go:621`; `Ailang.CLI` 20 ops at `cli.ail:104`).
- **Planner findings:** the starter connector JSON declares tool modes while grants come from the session binding (`host/daemon/connectors.go:92–100`); the shipped `app.json` and 20 sampled presets carry 0 `Mcp.Call` grants; the current list clamp is 1/100 (`ailang_messages.go:48`), and S2 owns the 1/50 default-20 law; `CLAUDE.md:25` and `scripts/verify_go.sh:12` still name v0.64.1.

**Judge (sonnet, round 1): PASS 81** (coverage 23/25, J-discharge 22/25, feasibility 11/20, gates 16/20, honesty 9/10). Verified first-party: the trial sketch counts, the J3 swap (12 verified, 98/1), 14 `--- PASS` on the five existing connector tests, the J6 citations (12 profiles, 44 commands, 0 `messages`), the decisionpacket wiring (42 `LEG1_MODULES`, 26 bindings), and the CI matrix (`ci.yml:583` is the only `WORLD_TOOL_AILANG_BIN` export). Non-blocking: S1b's 122-line test allotment for seven new tests plus the 136-line rewrite is not credible (expects 300–400); no CI leg runs the sketch's inline tests; typed errors had no budgeted home; "default" profiles are operator-local, not repo defaults.
- **Controller amendments E1–E6 (binding, in the plan and the JSON):** E1 S1b splits into S1b1 (admission cut + its four witnesses) and S1b2 (draft validation + stamp + J2 text), each ≤250, sprint cap 450 → 700; E2 typed errors live in `ailang_messages.go`; E3 add a `verify_ail.sh` Leg 2i or stop calling the inline rows a CI gate; E4 an invalid-UTF-8 or combining-character correlation row; E5 sole-killer claims reported as observed; E6 the controller's outside base legs (below).

**Controller base legs, outside the sandbox (E6),** planner runner `outside-s1.sh` (sha256 `03aba04b…`), `bounded.py` `63656c4d…`, rc.5 pin, isolated state per leg, base slot `base-1` at `587c2936`:
- `whole` rc 0: 9,727 PASS / 91 SKIP / 0 FAIL in 1,223 s (`-timeout 12m -p 2`).
- `broker` rc 1: 1,527 PASS / 22 SKIP / 1 FAIL in 305 s. The failure is `TestExecLongTimeoutKillsProcessGroup` (`exec_long_test.go:425`: "process group … is still non-empty after 2s"), run while the judge's Go tests shared the rig. The same package passed inside `whole`, and the test alone with `-count=5` passed 5/5 (rc 0). **New load flake, instance 1** (0 prior mentions in charter, log or archive); S1 does not touch `host/broker`.
- `flake-net6` rc 0 (2 PASS); `flake-commit` rc 0 (5 PASS).

**Gate 3b:** PR #932 CI on head `b9500517`: 4/4 green at attempt 1. `MERGEABLE CLEAN`, dev unmoved since `587c2936`; merged `--match-head-commit` → `e87be4d1`. **Dev CI on `e87be4d1`:** attempt 1 went 3/4: `go host build + test gate` failed on row 259's `TestSeedRestartIgnoresASurvivingOldCopy/survivor` (`exec_seed_test.go:656`, "the old staging dir survived the restart"; row 259 numbers 7 instances in its first list and records further reds under iterations 439 and 456; this is another, on a docs-only merge; job 148396922173 log lines 1197–1199, fetched with `gh api --allow-escape-sequences`). `gh run rerun 48330380035 --failed` → attempt 2 4/4 green. LANDED (the plan).

**Follow-through (record judge):** Agent `sonnet`, read-only, on `f114d5bf`: **ACCURATE WITH CORRECTIONS 90**, 0 blocking. It verified PR #932's head/merge SHAs, run 48330380035's attempts (3/4 then 4/4), every base-leg count, the 0 prior mentions of the new broker flake, the planner's 256,548 tokens and the byte-identical STATUS 501 rotation. Nit 1 (applied): the row 259 wording understated the charter's instance list. Nit 2 (not applied): it could not find the failing test in the job log; its `gh api …/logs` fetch omitted `--allow-escape-sequences`, so `gh` refused the log, which is the Gate 1 log-reader trap. The controller's fetch with the flag shows the failure at lines 1197–1199.

**Ruled out:**
- A designer run: the r2 design landed at 503 and was judged; the plan needed no design change.
- Re-planning J3 into S1: `messagesRefusal` is not in design §9's S1 law list, so its ordering rows belong with it in S2. The judge agreed the deferral is honest.
- Treating the `broker` leg red as a base regression: `whole` ran the same package green and the test passes alone 5/5.

**Frictions:**
1. `derive-planner-lane.sh` resolves the doc against the stale main checkout (local dev behind origin), so it reports "missing or unreadable" for a doc that is on origin. Same class as role-spawn-routing §2's third arm; routed to the pin per rule (a).
2. The planner's S1b test budget (122 lines) was the plan's weakest number; the judge caught it from the existing test style (~10 lines per case). Planners size new test files from trial code but size rewrites of existing tests by guess.

**Process fix:** none.

**Harness share (last 20):** 0/20 HARNESS of 20 tagged. **Bar-moving landings:** none possible, because no clause is UNMET.

**Next:** row 273 Phase 3 **S1a** (executor `codex:gpt-6.2-sol`, one 30-minute run, E1–E6 applied), then S1b1 and S1b2. Then row 269 Phase 2 split (D-WORLD-141 = C). Row 151 waits on D-WORLD-146.

## 505 — 2026-12-09 — row 273 `w-agent-messages-read-and-draft` S1a LANDED (PR #934): `messagesauthority.ail` six laws with five Z3 contracts, Go mirrors with a 37-row parsed drift test, flags-first `messages read --peek --json <id>` seam, verify_ail Leg 2i; controller census fix for verifygate's module pins; judges sonnet PASS 90 (r1) and PASS 88 (r2, the controller's delta), 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 273 Phase 3 (goal D-WORLD-94: all of Mark's agent work through World) has its first code checkpoint. The connector now reads with `--peek`, so a granted read no longer marks a message read, and the S1 laws are checked in `.ail` and mirrored in Go. S1b1 (the admission cut) is next.

**Pick:** row 273 Phase 3 S1a, which was 504's **Next**. The refill tranche orders it after 291 D1/D1b (done; D2 attended) and 151 (parked on D-WORLD-146).
- **Clause map:** 1.0 clauses 1–7 MET; none UNMET, so no critical-path row competes.
- **Ledger:** 1 OPEN on arrival (D-WORLD-146), unchanged.
- **Gate 0:** stamped first. `gh` was `sunholo-voight-kampff`, billing CLEAN and the kill switch absent. Directives: #845 had 0 allowlisted comments of 17 (watermark absent, so the whole issue was read). Step 6a: 0 crash notices and 0 transcript notices on #845/#752 (control 107:4). The `mission-world` inbox had 0 unread. No rotation was due: #845 was created 2026-12-07 07:13Z and has 17 comments.
- **Gate 1:** local dev `5086841e` was 9 commits behind origin/dev `870a04e5` (503/504 design, plan and record merges), so state was read from origin. All 14 skill files in the resolved symlink copy match `sunholo-data/ailang` origin/dev. There were no open PRs. Dev CI on `870a04e5` was 4 checks, all success.
- **Orphan traces:** none. S1a was absent on origin (no `messagesauthority` file and no S1a commit), and the mission slots were clean. `judge-1` held 504's untracked plan copies, which the slot reset salvaged.

**Routing evidence:** base=`870a04e5a4710e1d03f6174bdbc77b5b8654289e`@2026-12-09T18:09:44Z (Gate 1 = Gate 3 snap, no drift); Gate 4 base=`01cb78b3ce2f96dd4512d9c8324f281d06b429bf`@2026-12-09T19:31:48Z
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol`; evaluator `agent-tool sonnet`. No designer was needed (r2 landed at 503) and no planner (the plan landed at 504).
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1` on `sprint/world-iter505-row273-s1a` at `870a04e5`.
  - Probe rc 0 (`ok`).
  - Directive `/tmp/codex_directive_iter505_s1a.txt` (≥200 B asserted, stdin closed, `GOCACHE` exported, `--add-dir` for the Go caches and `/tmp/w505`).
  - rc 0 in about 5.5 minutes, **119,041 tok**, `STATUS: COMPLETE`.
  - It reported 241 own lines, Leg 2i (E3), the E4 combining-character row, and five observed mutants. M23 and M23-Unicode had a sole killer; M1a and M1b were each killed by 2 tests; M32-contract produced a `VIOLATION correlationOk`.
  - The `.snap/S1a` manifest matched the tree byte for byte. The snapshot was archived to `~/.ailang/state/world-iter505/snap-S1a` and deleted before the gates ran.
- **Evaluator r1:** Agent `sonnet`, background, in slot `judge-1` at `b9ef8071`: 50,446 tok, 12 tool calls, 92 s. **PASS 90**, 0 blocking. Generator ≠ judge holds: the judge is cross-vendor.
- **Evaluator r2:** Agent `sonnet`, foreground, in slot `judge-2` at `57932937`, judging the controller's census fix and plan amendments: 57,830 tok, 18 tool calls, 19 min. **PASS 88**, 0 blocking.
- **Token use:**
  - controller `claude-opus-5-5`: tok not reported
  - executor `codex:gpt-6.2-sol`: 119,041
  - evaluator r1 Agent `sonnet`: 50,446
  - evaluator r2 Agent `sonnet`: 57,830
- **Metered:** $0. Codex was at 49.0% used of 88.4% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, 19:14Z).
- **Operator's standing request met:** the executor ran on its routing-table lane (the codex recipe; the table makes it a `provider:model` role, not an Agent-tool role). Both evaluator rounds were spawned with the Agent tool. No role failed to spawn.

**What landed (PR #934; commits `b9ef8071`, `4b40af6c`, `1d1e7571`):**
- `design_docs/sketches/messagesauthority.ail`:
  - six laws (`toolClass`, `modeAdmitted`, `draftArgAllowed`, `draftSizeOk`, `correlationOk`, `senderStamp`);
  - five Z3 contracts and 37 inline rows;
  - correlation counted in code points. The E4 row is 65 `q`+U+0301, which is 130 code points, 195 bytes and 65 graphemes, and it must be false. It pins code points where all three counts disagree.
- `host/connector/messages_law.go` holds the Go mirrors. `TestMessagesLawDrift` replays all 37 parsed rows.
- `host/connector/ailang_messages.go`: a pure `messagesArgv` seam, and `readMessageArgv` returns `messages read --peek --json <id>`. Grants and admission are unchanged until S1b1.
- `scripts/verify_ail.sh`: 43 modules, five identities required-verified, and a new Leg 2i that asserts the exact 37 names.
- `design_docs/semantic-laws.json`: 27 bindings, 21 sources, 13 scope entries; 191 bound, 0 unbound, 0 Go-only.
- `host/verifygate/module_manifest_gate_test.go`: five module-set pins moved from 44/42 to 45/43.
- The plan gained the S1a result and amendments E7–E9.

**Controller legs outside the sandbox** (runner `~/.ailang/state/world-iter505/run-scratch/outside-s1.sh`, copied from 504's with the base re-pinned, the path moved and the sketch test count raised 41 → 42; sha256 `8cec2c8a…`; `bounded.py` `63656c4d…`; rc.5 pin; isolated state per leg):
- **Evidence directories** under `~/.ailang/state/world-iter505/run-scratch/`: fast legs `outside-current.Ffc8RS`, `verify_ail` + `whole` `outside-current.HU38bL`, `verifygate` after the fix `outside-current.EaX2vv`.
- **Fast legs on `b9ef8071`, all rc 0:**
  - prompt; ail-check / verify / test / ai-check: 5 verified + 1 without contracts, 42/42, 5/5;
  - named-s1a 16 PASS; compile; vet and vet-linux; fmt; census-scan;
  - connector 109 PASS; race-connector 109 PASS;
  - lawratchet 6 PASS; semantic-share and report; instrument 14/14 arms;
  - build.
- **verify_ail** rc 0 (43 modules, Leg 2i 37/37).
- **whole** (`-timeout 12m -p 2`): rc 1, 9,702 PASS / 24 FAIL lines, **all in `host/verifygate`**: `isolated copy landed 45 files / 43 .ail files, want 44 / 42`. This is a real S1a red. The module-manifest test pins the swept set in five places. The plan's census section said "pristine marker … byte-identical", which was false. My directive's gate list omitted `verifygate`, which the plan names as a controller leg.
  - **Fix 1** moved four pins (copy count, `pristineMarker`, digest count, ai-check count). The re-run was still red: `TestModuleManifestEmptyAllowlistFailsLoudly` uses the literal `LEG1_MODULES=(…)` block as a mutation anchor (`count=0, want 1`).
  - **Fix 2** added the module line to the anchor, so the total fix is +8/−7. `verifygate` then passed: rc 0, 169 PASS / 1 SKIP, the same as base. Precedent: #913 made the same bump for `narrow.ail`.
  - Every other package in `whole` was green.
- **Base legs:** `git diff --stat 587c2936 870a04e5 -- . ':!design_docs'` is empty, so 504's base readings stand as this base's (code-identical shortcut). Those readings were whole 9,727 / 0 FAIL†, broker 1 load flake†, flake-net6 2 PASS†, flake-commit 5 PASS†. († = measured at iteration 504 on `587c2936`.)

**Size:** S1a is **256 own changed lines** (241 executor + 15 census fix) against the 250 per-checkpoint cap. That is 6 over, the overage is census rather than scope, and amendment E9 records it. The running total is **256 of 700**, so S1b1 + S1b2 get ≤444.

**Judge r1 (sonnet): PASS 90**: plan 26/30, tests 24/25, gates 20/20, honesty 9/10, code 11/15.
- It ran 13 mutants: 11 were killed, including law removal, law addition, a dropped row and flipped rows.
- It extracted Leg 2i's Python and fed it a dropped, a renamed, a failing and an added row; each exited 1.
- It confirmed the E4 counts.
- **Survivors**, both reproduced first-party by the controller in `judge-1`:
  - (2) the default-arm `unsupported ailang-messages tool %q` text is pinned by no test. A one-word mutant kept `./host/connector` green. This becomes **E7**, for S1b1.
  - (3) an exported sketch law with no `tests` rows escapes `TestMessagesLawDrift`. The controller also showed it escapes `semantic_share.sh --check`, rc 0. It is a property of the shared `sketchtest` pattern, and becomes **E8**, for S2.
- The controller also reproduced M32-contract, which the judge left unmeasured: `VIOLATION correlationOk`, and `ailang test` fails only on `correlationOk_test_3`.

**Judge r2 (sonnet): PASS 88** on the delta `b9ef8071..57932937`.
- It confirmed the five pins against the tree. Its base control was that `TestModuleManifestRejectsStrayModule` reds on `b9ef8071`. Its mutant was to revert `pristineMarker`, which turned `TestPristineControlRefusesANonIdenticalRoot` red.
- No other file pins the old count. The hit `EXACT_TOTAL_TESTS=42` is the world test count, which is unrelated.
- It ruled the 256-line overage non-blocking: nothing was trimmed and the numbers were measured and disclosed.
- **Nit (applied, `1d1e7571`):** E9's heading said "5 over", and the correct figure is 6.
- **Nit (not a change):** `TestMissionConfigDefaultFlowIntegration` timed out on its fixed 10 s budget in both of the judge's full `verifygate` runs, at load 10–25. It passed in the controller's run and in isolation for the judge. It is already named in the charter and the log.

**Gate 3b:** PR #934 CI on head `1d1e7571`: 4/4 green at attempt 1. `MERGEABLE CLEAN`, and dev was unmoved since `870a04e5`, so I merged with `--match-head-commit`, giving `01cb78b3`.
**Dev CI on `01cb78b3`:** 4/4 green at attempt 1 (the SHA-pinned poll; check-runs 4, all success). LANDED.

**Follow-through (record judge):** Agent `sonnet`, read-only, on `88303103`: **ACCURATE WITH CORRECTIONS 92**, 0 blocking. It verified PR #934's head, merge and three commits (`git rev-list --count` 3); the 256 / 241 / 15 line counts; both CI runs (4/4, attempt 1: `48383432650`, `48386937826`); the `whole` log (9,702 PASS / 24 FAIL, the only failing package `host/verifygate`); the `verifygate` re-run (169 / 1 / 0); E7–E9 on `01cb78b3`; and the STATUS rotation. Correction 1 (name the evidence directories) is applied above. Corrections 2–3 note that the judge token counts and the cross-vendor attestation are the controller's word. Its remark that the commit trailer should name a different model is wrong for this session and was not applied.

**Ruled out:**
- Trimming S1a to fit 250. E1 forbids trimming an assertion, and the 15 lines are census pins the module addition forces.
- Re-running the base legs. The base is code-identical to 504's.
- Treating the `verifygate` red as a flake. It is deterministic: every failure names the module count.
- Treating the `gofmt -l host/verifygate` hit on `ail_binary_gate_test.go` as S1a's. That file is byte-identical to base, and CI runs no gofmt over it. It is recorded as a base finding.

**Frictions:**
1. **My executor directive's gate list dropped `verifygate`.** The plan lists it as an S1a *controller* leg, and I copied only the executor half. The red surfaced 25 minutes later in my own `whole` leg rather than in the executor's run. The plan's census section was also wrong about the pristine marker. Two instruments missed the same coupling, and the `whole` leg is what caught it.
2. **A census fix needs its own re-run.** My first pin bump moved four of five pins. Only the re-run of the package found the literal anchor.
3. The executor finished in about 5.5 minutes for 241 lines. That was fast enough to distrust, but its report held up under both judges and the controller's reproductions.

**Process fix:** amendment E9 binds the S1 sprint: any checkpoint that adds or removes an `.ail` module moves the five `verifygate` pins in the same commit and runs the `verifygate` leg before its snapshot. There is no charter edit.

**Harness share (last 20):** 0/20 HARNESS of 20 tagged. **Bar-moving landings:** none possible, because no clause is UNMET.

**Next:** row 273 Phase 3 **S1b1**: the admission cut, with E7 pinning the dispatcher default. The executor is `codex:gpt-6.2-sol`, and the budget is ≤250 lines, with S1b1 + S1b2 ≤444. Then S1b2, then row 269 Phase 2 split (D-WORLD-141 = C). Row 151 waits on D-WORLD-146. S1 goes live only with an attended daemon restart.

## 506 — 2026-12-09 — row 273 `w-agent-messages-read-and-draft` S1b1 LANDED (PR #936): the admission cut — config guard, gateway preflight refusing write-class tools and content reads before scope/budget, ack/send dispatch deleted with a typed default (E7); 346 own lines, 96 over the 250 cap, judge sonnet PASS 84 ruled it forced test migration → E10 sprint cap 700 → 900 [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Row 273 Phase 3 (goal D-WORLD-94: all of Mark's agent work through World) now enforces A's authority boundary in code: through the built-in `ailang-messages` connector, only inbox discovery reaches the runner, acknowledgments refuse, and `send_message` can only produce a draft. S1b2 (draft validation, sender stamp, assistant text) is next.

**Pick:** row 273 Phase 3 S1b1, which was 505's **Next**.
- **Clause map:** 1.0 clauses 1–7 MET; none UNMET, so no critical-path row competes.
- **Ledger:** 1 OPEN on arrival (D-WORLD-146), unchanged.
- **Gate 0:** stamped first. `gh` was `sunholo-voight-kampff`, billing CLEAN, kill switch absent. Directives: #845 had 0 allowlisted comments of 19 (watermark absent, so the whole issue was read). Step 6a: 0 crash and 0 transcript notices on #845/#752 (control 107:4). The `mission-world` inbox had 0 unread. No rotation was due (#845 created 2026-12-07).
- **Gate 1:** local dev `5086841e` was 16 behind origin `ba63acac` with 0 ahead; fast-forwarded. All 14 resolved skill files match `sunholo-data/ailang` origin/dev. No open PRs. Dev CI on `ba63acac`: 4 checks, all success.
- **Orphan traces:** none. No S1b1 commit or PR existed; all eight mission slots were clean.

**Routing evidence:** base=`ba63acac9c1bda27fe91fcc58e7135815b9dec99`@2026-12-09T22:09:47Z (Gate 1 = Gate 3 snap, no drift); Gate 3b target `5a9aba75933d3d60cc9714516a860a32b6a9fd44`@2026-12-09T23:14:09Z (the drift is this iteration's own merge, 3 commits).
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. No designer and no planner were needed (the plan landed at 504).
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1` on `sprint/world-iter506-row273-s1b1` at `ba63acac`.
  - Probe rc 0 (`ok`).
  - Directive `/tmp/codex_directive_iter506_s1b1.txt` (≥200 B asserted, stdin closed, `GOCACHE` exported, `--add-dir` for the Go caches). Its gate list was run by the controller on base first, outside the sandbox: all green.
  - rc 0 in about 9 minutes (22:12:35Z → 22:21:25Z), **111,491 tok**, `STATUS: PARTIAL`, solely for the cap (346 > 250). All gates green in-sandbox and all seven mutants killed.
  - The `.snap/S1b1` manifest matched the tree byte for byte. The snapshot was archived to `~/.ailang/state/world-iter506/snap-S1b1` and deleted before the gates ran.
- **Evaluator:** Agent `sonnet`, foreground, in slot `judge-1` at `0db768f7`: 63,849 tok, 8 tool calls, 97 s. **PASS 84**, 0 blocking. Generator ≠ judge holds: the judge is cross-vendor.
- **Token use:**
  - controller `claude-opus-5-5`: tok not reported
  - executor `codex:gpt-6.2-sol`: 111,491
  - evaluator Agent `sonnet`: 63,849
- **Metered:** $0. Codex was at 50.0% used of 90.9% allowed, resetting 2026-12-10T09:08Z (`ailang mission quota`, 22:10Z).
- **Operator's standing request met:** the executor ran on its routing-table lane (the codex recipe; the table makes it a `provider:model` role, not an Agent-tool role). The evaluator was spawned with the Agent tool. No role failed to spawn.

**What landed (PR #936; commits `0db768f7`, `74f54838`; merge `5a9aba75`):**
- `host/connector/config.go` (+3): `ParseConfig` applies `!ModeAdmitted(toolName, tool.Mode)` for `TransportAilangMessages` after generic mode validation, wrapping `MessagesWriteRefused`.
- `host/connector/gateway.go` (+6): `Gateway.Call` calls `messagesCallRefusal(toolName, spec.Mode)` for this transport before the allowlist, scope and budget branches.
- `host/connector/ailang_messages.go` (+19/−44):
  - sentinels `MessagesWriteRefused` and `MessagesContentReadRefused`;
  - `messagesCallRefusal`: write refusal when `!ModeAdmitted`, content-read refusal for `list_messages`/`read_message`;
  - the `ack_message` and `send_message` arms are deleted from `messagesArgv`; its default is `tool %q: MessagesWriteRefused` (E7);
  - `unsupportedMessagesTool` removed.
- `host/connector/ailang_messages_test.go` (+170/−104):
  - new tests `TestMessagesNeverAcks`, `TestMessagesConfigRefusesWriteModes`, `TestMessagesS1RefusesContentReads` and `TestCallAilangMessagesNeverDispatchesSend`;
  - one shared helper, `assertMessagesRefused` (typed error, nil record, zero runner calls, unchanged budget);
  - the four existing connector tests migrated to `list_inboxes`.
- The plan gained the S1b1 result and amendments E10–E12.

**Controller legs outside the sandbox** (runner `~/.ailang/state/world-iter506/run-scratch/outside-s1.sh`, copied from 505's with the base re-pinned, the path moved and a `named-s1b1` leg added; sha256 `fafd5495…`; `bounded.py` `63656c4d…`; rc.5 pin; isolated state per leg):
- **Base legs on `ba63acac`, all rc 0:** named-base 14; connector 109; compile, vet, vet-linux, fmt, census-scan; schedule-template 1 (`outside-base.wlr4BX`). `whole` rc 0: 9,729 PASS, 91 SKIP, 0 FAIL in 1,311 s (`outside-base.5PjVTi`).
- **Current legs on `0db768f7`, all rc 0 (`outside-current.GR3tDl`):**
  - named-s1b1: 15 PASS (11 names);
  - connector 108; race-connector 108;
  - schedule 8; schedule-template 1; projection 159; connector-consumers 7;
  - compile, vet, vet-linux, fmt, census-scan; build; lawratchet 6; semantic-share.
- **`whole` on `0db768f7` (`outside-current.dF8VKi`):** rc 1, with 0 `--- FAIL` lines. The only failing package was `cmd/ailang-worldd`, which hit the 12-minute package timeout (`panic: test timed out after 12m0s`, running `TestOperatorStartChanged` (3s)). The other 48 packages were `ok`, against 49 at base.
  - The run overlapped the base `whole` run and the judge's mutation runs. At base the same package took 572 s, 80% of the 12-minute budget.
  - Control: `cmd/ailang-worldd` alone on `0db768f7` was **rc 0, 2,394 PASS, 0 FAIL in 465 s** (load 10.1 at start, printed in the wrapper output `/tmp/worldd_alone_iter506_0db768f.log`) (`worldd-alone.OJ5TNI`). The red is load, not S1b1.
- **Mutant M3 reproduced by the controller** in `judge-1`: `TestMessagesConfigRefusesWriteModes` was the only failure, and the restore was byte-identical with `git status` empty.

**Size:** S1b1 is **346 own changed lines** (+198/−148) against the 250 per-checkpoint cap: 96 over. Production code is +28/−44 and the rest is test migration. The running total is **602**. Amendment E10 re-baselines the sprint cap from 700 to **900**, so S1b2 gets ≤298.

**Judge (sonnet): PASS 84** (tests 20/20, lint 10/10, acceptance 27/30, code quality 11/15, documentation 8/15, design fidelity 8/10).
- It reproduced nine mutants: the seven S1b1 rows plus an untyped default and a disabled preflight. M2b, M3, S1-SEND, M31-list, M31-read and E7 each had a sole killer, and M2a was killed by three tests.
- **Cap ruling:** the overage is not scope creep. It is E1's forced migration of the existing tests, and none of it belongs to S1b2. Holding 700 would leave S1b2 98 lines and force it to drop assertions, so the judge recommends about 900. This becomes **E10**.
- **Dropped assertions:** none lost silently. The three `send_message` diagnostics (missing inbox, missing body, leading-dash inbox) were deleted and handed to S1b2. So was the `send_message` title, `from` and body argv evidence. Both become **E11(a)** and **E11(b)**.
- **Non-blocking findings:**
  - (3) The preflight runs before the allowlist check, so an unlisted tool on this transport now returns `MessagesWriteRefused` instead of "not allowlisted", and no test pins it. The controller had read the same placement in the diff. This becomes **E11(c)**: one gateway row in S1b2.
  - (2) and (5) The direct transport's list and read arms remain as the S2 seam, and the end-to-end gateway argv check for them is gone until S2. This becomes **E12**.

**Gate 3b:** PR #936 CI on head `74f54838`: 4/4 green at attempt 1 (SHA-pinned poll). `MERGEABLE CLEAN`, and dev was unmoved since `ba63acac`, so I merged with `--match-head-commit`, giving `5a9aba75`.
**Dev CI on `5a9aba75`:** 3/4 at attempt 1 (run 48428426913): `go race gate` red on one test in a package S1b1 does not touch — `host/broker` `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential/host/broker/exec_long.go/driver0`, "driveExecLongHostNode Start: sandbox-start: cannot identify gated sandbox process" (`exec_long.go:646`); the two DATA RACE blocks are the gate's own `racecontrol` positive control. The same tree passed that gate on the PR head `74f54838` (dev did not move, so the merge tree is the tested tree). The record first called this the **second recorded instance**, after iteration 500's. That was wrong. Iteration 493's record merge `4ed2a9d8` (run 47920884392 attempt 1, job 146983224129, 2026-12-07) failed on the same test with the same message, and its job log confirms it, but it was never written into this log. That makes iteration 500's "first recorded instance" wrong too. This is at least the **third observed instance**, so under D-WORLD-109 (2) it is filed as **row 297** `w-exec-long-sandbox-start-identity-flake` (follow-up record PR). Locally on the merge tree, the census test passed `-race -count=3` (rc 0, 3 PASS, `driver0` exercised each time). Re-ran the failed job: **4/4 green at attempt 2**. LANDED.

**Follow-through (record judge):** Agent `sonnet`, read-only, on the uncommitted record over `5a9aba75`: **ACCURATE 95**, 0 corrections of fact. It verified PR #936's head, merge and two commits; the 346 / +198 / −148 split; both CI runs (PR 4/4; dev run 48428426913 attempt 1 red on the broker `driver0` test, attempt 2 green); the first flake instance at iteration 500; every leg count in the four `results` files, the `worldd-alone` log and the broker census log; E10–E12 and their arithmetic; and the STATUS rotation (3 stamps, 503 archived). Correction 1 (cite where the load figure is printed) is applied above. Its note that the DATA RACE blocks were not tied to `racecontrol` is answered by the job log itself (`design_docs/verification/w-race-gate-blindspot/racecontrol/main.go:16`). The judge and executor token counts and the cross-vendor attestation are the controller's word.
**Ruled out:**
- Trimming S1b1 to fit 250. E1 forbids trimming an assertion, and the judge ruled nothing could move to S1b2 without leaving S1b1 red or unwitnessed.
- Splitting S1b1 into two commits after the fact. The plan keeps each cut with its witness in one commit, and the migration is forced by the dispatcher deletion itself.
- Treating the `whole` red as S1b1's. The package passes alone on the same tree, faster than base, and no test failed.
- Holding the 700 cap. It would force S1b2 to drop assertions (judge's ruling).

**Frictions:**
1. **The plan's checkpoint sizing was wrong a second time.** S1a was 6 over the cap (census) and S1b1 96 over (test migration). The 504 judge's estimate of 300–400 lines for all of S1b was itself low: S1b1 alone is 346. Migration estimates for rewritten table tests run low by roughly 2×, because a modified line is charged as one addition plus one deletion.
2. **I overlapped two `whole` runs** (base and current) to save wall clock. The current run's `cmd/ailang-worldd` then crossed its 12-minute budget. It cost one 8-minute control run. Run the `whole` legs one after the other, or raise `cmd/ailang-worldd`'s timeout in the runner when they must overlap.

**Process fix:** none to the charter. Amendment E10 records the re-baseline in the sprint plan. Friction 2 is a note for the runner: next fire's copy can serialize the `whole` legs.

**Harness share (last 20):** 0/20 HARNESS of 20 tagged (iteration 489 was an orphan credited inside 490). **Bar-moving landings:** none possible, because no clause is UNMET.

**Next:** row 273 Phase 3 **S1b2**: draft key, size and correlation validation, the `world:<ep>` sender stamp, README and heartbeat text (J2), plus E11(a)–(c). Executor `codex:gpt-6.2-sol`, ≤298 lines. Then S2, then row 269 Phase 2 split (D-WORLD-141 = C). Row 151 waits on D-WORLD-146. S1 goes live only with an attended daemon restart.
