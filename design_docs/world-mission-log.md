# Ailang World Mission — iteration log

Append-only. One entry per outer-loop iteration. Newest at the bottom.

---

> **Older entries are ARCHIVED.** This file holds the newest 20. The full record of every
> iteration is in `world-mission-log-archive.md`, and a one-line index of ALL of them —
> the thing to grep before picking work, so the loop never repeats itself — is in
> `world-mission-index.md`.

## 432 — 2026-11-25 — row 243 V4 sprint 5b LANDED (PR #659, merge `5d3b0581`): the terminal `session mint` takes the per-episode lock, an atomic operator mint (sealed runner-recheck proof; start, credential and observed receipt in one transaction) with no production caller, and the attended resolver `service runner reconcile-mint`; worktree, files and the paired-process consumer split to S5c; nothing dispatches; 1,400 lines; judge sonnet PASS 84 [PRODUCT]

**Pick:** row 243 V4 sprint 5b, the Next named by record 431.
- **Re-measured at pick** (`origin/dev` `f8d8e3ad`): no V4 S5b plan, branch, PR or worktree; product diff `ab520385..f8d8e3ad` empty; quorum reader rc 0 (r2 `…T10-24-51Z` PROCEED 3/3, `absent_reviewers` = `[]`); design unchanged since `8dc91744`; ledger valid, 0 OPEN of 107. Carried premise re-measured: `session.go:299` calls `authority.Mint` with 0 `terminalEpisodeLock` hits in `session.go`.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. Row 243 serves D-WORLD-94 and moves no clause; it is the only loop-routable build row.
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. 0 allowlisted directives on #635 (9 comments). Step 6a rc 0 (0 crash, 0 transcript notices on #635/#574; `-prev` watermark absent → single-watermark read). `mission-world` inbox: 0 unread.

**Gate 1:** local `dev` `af7a610c` behind `origin/dev` `f8d8e3ad` — read state from origin; did not touch the main checkout (Mark's untracked drafts). Base `f8d8e3ad…@2026-11-25T03:18:33Z`, recorded from the World clone with the driver script's absolute path. Skill drift 0 (SKILL.md + 13 resources). Dev check-runs 3/3 green.

**Planner** (`codex:gpt-6.2-sol`, workspace-write, background, 90-min cap, ~63 min (03:21 → 04:24 UTC), **479,066 tok**; resolver `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`, `derive-planner-lane.sh` same; probe rc 0 from the sprint worktree). Plan `w-world-address-bar-verbs-v4s5b-sprint-plan.md` + JSON committed `8f7764ec`. M1 95 / M2 1,400 cumulative (M2 alone 1,305; `git diff -M --numstat f8d8e3ad HEAD -- cmd host docs app`; exactly the cap). It split again by measurement: worktree reservation, no-overwrite task/token/MCP publication, full live-input reconstruction and the paired-process consumer/drain go to **S5c** (measured floor 378 lines including the 132-line S3b bank; full size unmeasured). **123/123 named mutant kills** (the iteration-429 retro rule held a third time); 44 whole-package CLI rows and 3 legacy rows UNMEASURED IN SANDBOX. Premises (§1.4): F1 a legacy opaque episode cannot become an operator action; F2 re-measured on a base export — `service runner cancel` leaves an owned uncertain row unchanged; F7 S5 supplies `sha256:`-tagged profile and task digests.
- **Controller round trip** (`ctl_roundtrip.sh M1 M2`) on a fresh `git archive f8d8e3ad`: every `diff -r` vs `st-M*` rc 0.
- **False-green (5) pre-check:** every new `os.WriteFile`/`os.Remove`/`os.Chmod` is in a `_test.go` under a fixture root; the production token read is `O_RDONLY|O_NOFOLLOW|O_NONBLOCK`; the gate script's `observe()` only reads.

**Executor** (`codex:gpt-6.2-sol`, 45-min cap, 2 min, **59,843 tok**; resolver `recipe codex:gpt-6.2-sol declared:provider-pin`). M1, M2 each `ACCEPT_OK` (PASS 16/132, 0 FAIL, 0 SKIP); snapshots byte-equal to the planner's stages (2/15 files); `commit_ms.sh` re-ran each acceptance outside the sandbox → `b01125ee` (95), `6e354749` (1,400); committed tree = `st-M2`.

**Gates** on `6e354749` (plan §6, outside the sandbox, 1,259 s): every leg rc 0 — `pkg-cmd-ailang-worldd` 240 s, `race-cmd-ailang-worldd` 347 s, store/authority/approval race, inventories, routes, `mint-quickstart`, scope, callers — **except `verify_go` rc 1** (545 s) on `TestSeToolsRunBenchmarkTasksEndToEnd` in `host/daemon` ("the mock saw [GET, POST] … want exactly the one POST"). `git diff --stat f8d8e3ad HEAD -- host/daemon` is empty, the test passes alone at head (5.52 s), and it is on the directive's load-sensitive list (red in iteration 430's sweep too). Observation of the real LaunchAgents, `~/.ailang-world`, the real credentials store and the launchctl count: identical before and after.

**Evaluator r1** (Agent `sonnet`, foreground, ~40 min, 114,085 tok; resolver `agent-tool sonnet declared:alias-pin`; own worktree `.wt-world-iter432-row243-v4s5b-eval`; directive posed questions — `session mint` ordering, transaction atomicity, proof forgeability, binding of every signed field, the resolver's revoke safety on today's installations, inertness, the S5b/S5c split, Linux portability — without controller verdicts; sequenced behind the sweep's `ALL_DONE` marker): **PASS 84**, 0 blocking (correctness 26/30, tests 24/30, security 18/20, standards 9/10, scope 7/10). It re-measured 17 of the plan's UNMEASURED CLI rows, all killed behaviourally; must-die L-FENCE killed, must-live `0600`→`0o600` survived; M1 non-vacuous against its own `session.go` hunk. Non-blocking findings: (1) untested defence-in-depth guards — the controller audited its 76-line ledger: the first batch ran mint mutants against `./host/store` while the tests live in `host/authority` (judge-flagged); all were re-run correctly and killed except `E-TX-STORE-ID`, `E-TX-KIND` and `E-RES-STORE-ID` (whole-package SURVIVED) and `E-RES-EPISODE-CONFLICT`, `E-RES-REREAD`, `E-RES-REGULAR`, `E-RES-TOKENPATH-BASE` (named/broad runs only). **Controller-reproduced `E-TX-KIND`:** dropping `|| row.Kind != "start"` at `host/store/operator_mint.go:115` leaves `go test ./host/authority/ ./host/store/` green, and neither `proof.Bind` nor `decodeOperatorMintAction` requires `start` — so it is the transaction's only start-kind gate, correct and untested. All seven are latent while `CommitOperatorMint`'s only caller, `authority.MintOperatorStart`, has no production caller; (2) no explicit test of `reconcile-mint` refusing on a machine with no installed runner (the judge read it refusing before any write); (3) Appendix C carriage of J-PRINT-AGENT, J-DOUBLE-OVERRIDE-APPEND and J-OWN-UID unconfirmed — **closed by the controller** (Appendix C bullets "Legacy parity survivors, 8 measured fixture lines" and "J-OWN-UID"); (4) the resolver holds the episode lock across the human prompt (intended; blocks other terminal operations on that episode meanwhile).

**Gate 3b:** PR #659 head `6e354749` attempt 1 **3/3 success** (no row 267 hit). `origin/dev` unmoved; PR `MERGEABLE CLEAN`; merged `--match-head-commit 6e354749` → `5d3b0581`; merge CI 3/3 success. **LANDED.**

**Routing evidence:** base=f8d8e3ad27b8442e1cd62674052b0392f03089a6@2026-11-25T03:18:33Z (Gate 1; sprint worktree created from the same SHA, snap = gate1). Gate 4 base=5d3b0581d32c4a086594c67f9afda0f95cf52f9b@2026-11-25T05:25:31Z (drift = this merge only).
- Controller `claude:claude-opus-5-5` (tok: not reported) · designer not spawned (plan-only fire on a reviewed design; rotation pointer unchanged) · planner `codex:gpt-6.2-sol` (479,066 tok) · executor `codex:gpt-6.2-sol` (59,843 tok) · evaluator Agent `sonnet` (114,085 tok). **Every required role spawned; none failed to spawn.**
- The run prompt asked for the Agent tool for every role "exactly as the skill's routing table specifies"; the resolver named the cross-provider codex recipe for planner and executor (the Agent tool is not a valid path for a `recipe` role), so those ran under the codex recipe and the evaluator used the Agent tool. No role ran inline; every code change was authored by the executor from the planner's compiled patches and judged by the evaluator.
- Judge independence: **cross-vendor** (OpenAI planner + executor, Anthropic judge).
- Metered: **$0.00** (no quorum, no metered lane).

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. Row 243 V4: S1, S2, S2b, S3, S4, S4b, S5, S5b landed. Every terminal provisioning and mint path now refuses an operator-owned episode; the atomic mint and its attended recovery exist and are unreachable from production. S5c (worktree, files, paired-process consumer) is next.

**Ruled out:**
- **A round 2 for the seven judge survivors:** each guard is present and correct (one reproduced first-party), and none is reachable — `CommitOperatorMint` has no production caller, so the resolver can find no receipt on a real installation either. Killing tests are owed before S5c gives the transaction a caller, and row 243 carries them by name. Iteration 431 carried its three survivors the same way.
- **Treating the `verify_go` red as the sprint's:** untouched package, passes alone at head, on the load-sensitive list, red in iteration 430's sweep as well; PR and merge CI green.
- **Row 268's first draft "iterations 430 and 431":** iteration 431's ticket evidence names iteration 424 as instance 1; corrected before commit.

**Retro:**
- **The planner retro rule held a third time** (123/123 named kills; 0 blocking). Keep it.
- **The judge's first mutant batch targeted the wrong package** (the mint tests live in `host/authority`, the code in `host/store`), so half its ledger read SURVIVED until re-run. Instance 1; for S5c, name the package each named test lives in beside every production file in the judge directive.
- **Row 267 did not hit this PR** (3/3 on attempt 1); its count stays 5.

**Next:** V4 S5c planner — the S5b plan's Appendix C (worktree reservation and attended disposition, no-overwrite task/token/MCP publication, full live-input reconstruction, paired-process consumer/drain with its four named process pins, S3b), carrying judge-432's seven survivors as must-kill tests before any production caller of `CommitOperatorMint`, S5's two parity survivors, J-OWN-UID, Z-ABSENT-ANY and Z-WAIT-READBUDGET.

**Gate 5 bookkeeping:** rotation not due (#635 opened 2026-11-23T07:34Z; next 2026-11-30). Weekly external-issue sweep not due (424 ran it for this week). Idle fingerprint NOT recorded (this fire picked and landed). Harness share last 20: 0/20 (20 tagged). Last 3 landings (432, 431, 430) move no clause; no clause is UNMET → no DRIFT line. Row 268 records iteration 431's fleet ticket in the queue.

**Record judge** (Agent `sonnet`, ~42 s, 56,023 tok): **PASS**, no false facts; one wording caution (M2's 1,400 is cumulative, not per-milestone) applied before push.

## 433 — 2026-11-25 — row 243 V4 sprint 5c LANDED (PR #661, merge `3a6e98a7`): killing tests for five of the seven judge-432 survivors and both S5 parity survivors, and the live-input reconstruction of a signed headless start (`reconstructOperatorStart`, no production caller); worktree reservation, file publication and the paired-process consumer split to S5d/S5e/S5f; nothing dispatches; 401 lines; judge sonnet PASS 87 [PRODUCT]

**Pick:** row 243 V4 sprint 5c, the Next named by record 432.
- **Re-measured at pick** (`origin/dev` `606f6e2c`): no V4 S5c plan, branch, PR or worktree; product diff `5d3b0581..606f6e2c` empty; quorum reader rc 0 (r2 `…T10-24-51Z` PROCEED 3/3, `absent_reviewers` = `[]`); design unchanged since `8dc91744`; ledger valid, 0 OPEN of 107. Carried premise re-measured: `MintOperatorStart` has no production caller (`git grep` rc 1 outside its definition).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. Row 243 serves D-WORLD-94 and moves no clause; it is the only loop-routable build row.
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. 0 allowlisted directives on #635 (10 comments). Step 6a rc 0 (0 crash, 0 transcript notices on #635/#574; `-prev` watermark absent → single-watermark read). `mission-world` inbox: 0 unread.

**Gate 1:** local `dev` `af7a610c` behind `origin/dev` `606f6e2c` — read state from origin; did not touch the main checkout (Mark's untracked drafts). Base `606f6e2c…@2026-11-25T07:20:23Z`. Skill drift 0 (14 files) at both the resolved symlink target and the pin worktree. Dev check-runs 3/3 green.

**Routing:** the driver's codex probe timed out (rc 124 after 120 s) for planner and executor, so the resolver returned planner `agent-tool opus fail-closed:env-pin` (derive-planner-lane same), executor `recipe claude:claude-haiku-5-5 declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. Followed verbatim; no codex re-probe.

**Planner** (Agent `opus`, foreground, ~27 min, **272,409 tok**). Plan `w-world-address-bar-verbs-v4s5c-sprint-plan.md` + JSON committed `987cfaf6`. M1 91 (tests only) / M2 401 cumulative (`git diff -M --numstat 606f6e2c HEAD -- cmd host docs app`). It took a small, complete, effect-free sprint and cut the rest by measurement: worktree reservation with its attended disposition (S5d; 59-line probe plus the 132-line S3b bank), file publication (S5e; 53), and the consumer/drain with the four process pins (S5f/S6; 72) — 316 measured probe lines, full sizes unmeasured. **40/40 named mutant kills** (four first survived and were strengthened or retargeted); `E-RES-EPISODE-CONFLICT` and `E-RES-REREAD` need an interleaving between the resolver's first read and its lock, so they are carried to the paired-process sprint. Premises F1–F5 (§1.4): `E-TX-KIND` is killable only by refusal order; a profile-less exec preset is already refused by the seam; a paired daemon+runner upgrade passes `checkDaemon` and is caught by the new `served_build` fact; nothing yet produces the signed resolution facts, so M2 defines the list the catalogue must sign.
- **Controller round trip** (`ctl_roundtrip.sh M1 M2`) on a fresh `git archive 606f6e2c`: every `diff -r` vs `st-M*` rc 0.

**Executor** (`claude-haiku-5-5` via `claude-role`/`claude-sub`, probe rc 0, 9 turns; tokens in 18 / out 3,934 / cache read 325,864 / cache create 29,529). M1, M2 each `ACCEPT_OK` (PASS 117 / 137, 0 FAIL); snapshots byte-equal to the planner's stages; `commit_ms.sh` → `5e884ac5` (91), `272d8591` (401).

**Gates** on `272d8591` (plan §6, 1,257 s): **all 31 legs rc 0** — incl. `pkg-cmd-ailang-worldd` 263 s, `race-cmd-ailang-worldd` 389 s, `verify_go` 488 s, inventories, routes, `start-input`, scope and callers. Observation of the real LaunchAgents, `~/.ailang-world`, the credentials store and the launchctl count: identical before and after.

**Evaluator r1** (Agent `sonnet`, foreground, ~35 min, 99,087 tok; own worktree `.wt-world-iter433-row243-v4s5c-eval`; the directive named the package holding each production file's killing tests, per iteration 432's retro, and posed questions without controller verdicts): **PASS 87**, 0 blocking (correctness 26/30, tests 24/30, security 19/20, standards 9/10, scope 9/10). 45-line ledger: 31 own-id mutants and 11 plan rows; must-die `N-LOOP-DISABLED2` killed, must-live `N-SWAP-EQ-OPERANDS-LIVE` survived. All seven M1 kills (five judge-432 survivors, two parity survivors) confirmed behaviourally in the right package; F1 confirmed; no existing assertion weakened; the FIFO/directory refusals are portable. Non-blocking: (1) no test pins that `workspace`/`hosts` reach the seam — `workspaceRoot: ""` at `operator_start_input.go:20` survived the whole `cmd/ailang-worldd` package; (2) five more named-only survivors (`N-STORE-RAW-CRED`, `N-WORKTREE-DERIVED`, `N-ATTEMPT-ZERO`, `N-CLOCK-CONST`, `N-RES-ABS`) judged equivalent or fixture-bound, none a signed-field comparison; (3) `ID`/`Argv`/`Options`/`Review` are derived from signed fields, not re-read (acceptable); (4) `-race` `cmd/ailang-worldd` 389 s against the 480 s bound; (5) the planner's `NV-M2` does not vet — the judge's `N-LOOP-DISABLED2` replaces it.
- **Controller whole-package replay** of the planner's 38 CLI rows: **38/38 KILLED** (`mutate.py --whole-only --jobs 2` on the planner's `st-M1`/`st-M2` copies, 08:16–09:49 UTC, ~92 min, finishing after the PR merge at 08:46 UTC, ledger `plan-scratch/whole.1w2fc5ww/ledger.jsonl`); each row's failing tests are its own named family (`TestOperatorStartChanged`/`TestOperatorStartFacts`, `TestOperatorMintRecovery`/`TestOperatorMintTokenReadback`, `TestPresetStartRead*`), no unrelated failure. `NV-M2` compiles under `go test` (it fails only `go vet`'s unreachable-code check, as the judge found) and is killed.

**Gate 3b:** PR #661 head `272d8591` attempt 1 **3/3 success**. `origin/dev` had moved to `f8fb3ac1` (attended #650, row 228; 0 shared files; the PR run tested the merge ref). `MERGEABLE CLEAN`; merged `--match-head-commit 272d8591` → `3a6e98a7`. Merge CI attempt 1 red on the race gate: `FAIL host/daemon 480.136s` and `FAIL host/verifygate 480.038s` (8-minute timeouts; neither package touched; parent `f8fb3ac1` green) — row 267 instance 6; attempt 2 **3/3 success**. **LANDED.**

**Routing evidence:** base=606f6e2c57c79e98975153f055e213df143638d0@2026-11-25T07:20:23Z (Gate 1; sprint worktree from the same SHA, snap = gate1). Gate 4 base=3a6e98a7fbeaf0382458cd83e056b3aa666f5a65@2026-11-25T08:46:57Z (drift = #650 + this merge).
- Controller `claude:claude-opus-5-5` (tok: not reported) · designer not spawned (plan-only fire on a reviewed design; rotation pointer unchanged) · planner Agent `opus` (272,409 tok) · executor `claude:claude-haiku-5-5` (3,952 in+out; 355,393 cache) · evaluator Agent `sonnet` (99,087 tok). **Every required role spawned; none failed to spawn.**
- The run prompt asked for the Agent tool for every role "exactly as the skill's routing table specifies"; the resolver named the Agent tool for planner and evaluator and the `claude:` CLI recipe for the executor, so the executor ran as a nested `claude-sub -p` and the other two as Agent sub-agents. No role ran inline; every code change was authored by the planner as compiled patches, applied by the executor and judged by the evaluator.
- Judge independence: **model-level only, FLAGGED** — planner opus, executor haiku, judge sonnet are all Anthropic, because the codex lane was down at the driver (D-WORLD-48: prefer a different provider; independence is a nice-to-have when none has quota).
- Metered: **$0.00** (no quorum, no metered lane; the haiku run is subscription OAuth with API keys stripped).

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. Row 243 V4: S1, S2, S2b, S3, S4, S4b, S5, S5b, S5c landed. The mint transaction's defence-in-depth guards now have killing tests (5 of 7), and a signed headless start can be checked against its live inputs before any effect; both remain unreachable from production. S5d (worktree reservation with its attended disposition) is next.

**Ruled out:**
- **Folding worktree reservation into S5c to use the cap's headroom (999 lines):** the planner measured only probes for the reservation, publication and consumer, each needing injected failures at every step boundary and its own attended remedy; landing a new uncertain outcome with unmeasured recovery breaks the binding resolver gate.
- **A round 2 for judge-433's `workspace`/`hosts` forwarding gap:** non-blocking, inert while `reconstructOperatorStart` has no caller; carried as an S5d pre-caller must-kill.
- **Treating the merge's race red as the sprint's:** neither `host/daemon` nor `host/verifygate` touched; PR merge-ref run and parent push run green; attempt 2 green.

**Retro:**
- **The planner retro rule held a fourth time** (40/40 named kills; 0 blocking), now on an Opus planner rather than codex. Keep it.
- **Naming the test package beside each production file in the judge directive worked** (iteration 432's retro): the judge ran every survivor mutant in the package holding its test, and no ledger re-run was needed. Keep it.
- **`rotate-log --index-only` targets the registry's `workdir` (the main checkout), and Gate 4's `$PWD/missions` form does not apply to a repo with no `missions/`:** regenerated through a scratch registry copy instead; filed as fleet ticket `skill:rotate-log-index-only-targets-registry-workdir` (row 270, blocking none).
- **Timestamps: `ls -lT` prints local time.** The record judge caught a mixed local/UTC window in the first draft; read artifact times with `date -u -r <file>`.
- **Row 267 hit a merge again, this time with `host/verifygate` timing out in the same run** — instance 6, the first with two packages over 480 s at once.

**Next:** V4 S5d planner — worktree reservation with its attended worktree disposition in the same patch, and the S3b bank; carrying judge-433's `workspace`/`hosts` forwarding test and named-only survivors, `E-RES-EPISODE-CONFLICT`/`E-RES-REREAD` (paired-process sprint, before any production caller of `MintOperatorStart`), J-OWN-UID, Z-ABSENT-ANY and Z-WAIT-READBUDGET.

**Gate 5 bookkeeping:** rotation not due (#635 opened 2026-11-23T07:34Z; next 2026-11-30). Weekly external-issue sweep not due (424 ran it for this week). Idle fingerprint NOT recorded (this fire picked and landed). Harness share last 20: 0/20 (20 tagged). Last 3 landings (433, 432, 431) move no clause; no clause is UNMET → no DRIFT line.

**Record judge** (Agent `sonnet`, ~2 min, 89,065 tok): **FAIL on three minor facts**, all corrected before push — the executor's 40 s is wall time (19 s API), the mutant replay window is 08:16–09:49 UTC (it finished after the merge), and the judge's finding 2 lists five equivalent survivors, not eight; plus row 267's "five instances" sentence relabelled "instances 1–5". Every SHA, size, count, score and CI conclusion checked matched.

## 434 — 2026-11-25 — row 243 V4 sprint 5d LANDED (PR #666, merge `bb214516`): the S3b step bank, the start-input forwarding pins, and a signed start's worktree reservation with an independent Git readback and the attended `service runner reconcile-worktree` in the same patch (`reserveOperatorStartWorktree`, no production caller); file publication and the paired-process consumer stay in S5e/S5f; nothing dispatches; 1,397 lines; judge sonnet PASS 84 [PRODUCT]

**Pick:** row 243 V4 sprint 5d, the Next named by record 433.
- **Re-measured at pick** (`origin/dev` `68c36735`): no S5d plan, branch, PR or worktree; quorum reader rc 0 (r2 `…T10-24-51Z` PROCEED 3/3, `absent_reviewers` = `[]`); design unchanged since `8dc91744`; ledger valid, 0 OPEN of 107. Carried premises re-measured: no production caller of `MintOperatorStart` or `reconstructOperatorStart` (positive control `authority.RecheckVerb` present); `host/store/operator_steps.go` absent. Product delta since S5c = attended row-269 Phase 1 (#664, #665, 11 files): it shares one file with S5d, `cmd/ailang-worldd/main.go` (row 269's hunk and S5d's one-line help edit are separate, per the planner's preflight); the rest is outside S5d's files.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. Row 243 serves D-WORLD-94 and moves no clause; it is the only loop-routable build row.
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. 0 allowlisted directives on #635 (12 comments). Step 6a rc 0 (0 crash, 0 transcript notices on #635/#574; `-prev` watermark absent → single-watermark read). `mission-world` inbox: 0 unread.

**Gate 1:** local `dev` = `origin/dev` = `68c36735`. Base `68c36735…@2026-11-25T11:18:33Z`. Skill drift 0 (14 files) at both the resolved symlink target and the pin worktree. **Dev check-runs: race gate red** at `68c36735` and at `d6bc362f` (both attended row-269 commits), each `FAIL host/daemon` at 480 s on a slow runner (`host/verifygate` 425–442 s vs ~300–345 s on green neighbours) — row 267 instances 7 and 8; parent `2fbf6966` green; `gh run rerun 45600281525 --failed` → 3/3 green. Kept the pick (the red is row 267's known class, not this mission's code).

**Routing:** resolver planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`, executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`; codex probe rc 0. Followed verbatim. Designer not spawned (reviewed design, no new doc).

**Planner** (`codex exec`, sandboxed, ~48 min, **435,121 tok**). Plan `w-world-address-bar-verbs-v4s5d-sprint-plan.md` + JSON committed `5d170ecd`. M1 280 / M2 1,397 cumulative (`git diff -M --numstat 68c36735 HEAD -- cmd host docs app`; the cap is 1,400). It kept reservation, Git effect, readback and the attended disposition in one milestone (the binding resolver gate) and put the S3b bank plus the judge-433 forwarding pins in M1. 222-row ledger: 220 named kills (32 `host/store` rows also whole-package; 188 CLI whole-package rows sandbox-uninformative), 2 inherited equivalents.
- **Controller round trip** (`ctl_roundtrip.sh M1 M2`) on a fresh `git archive 68c36735`: every `diff -r` vs `st-M*` rc 0.
- **Controller out-of-sandbox replay** of the 188 CLI named rows (`mutate.py --named-only --jobs 3`, ~4 min): **188/188 KILLED**. `mutate.py` calls a row KILLED only on a `--- FAIL: <named test>` line with no sandbox bind-denial text, so a whole-package re-run of a named kill is redundant; the 188-row whole-package replay the plan's §7 lists (`whole-mutants.sh`; controller estimate ~4.5 h at `--jobs 3`, from the 257 s `pkg-cmd-ailang-worldd` leg) was not run. The 2 equivalents' whole-package runs in the planner's git-less archive copies were uninformative (the baseline red below); the judge decided them.

**Executor** (`codex exec`, sandboxed, ~3 min, 72,886 tok). M1, M2 each `ACCEPT_OK` (PASS 41 / 121, 0 FAIL); snapshots 5/0/5 and 14/0/14, byte-equal to the planner's stages; `commit_ms.sh` → `2ee5468e` (280), `875fcce2` (1,397).

**Gates** on `875fcce2` (plan §6, 1,256 s): every S5d leg rc 0 — `pkg-host-store`, `race-host-store`, `s5d-accept`, `added-cli-race` (35 s), `start-input`, `mint-quickstart`, inventories, routes, scope, callers. Observation of the real LaunchAgents, `~/.ailang-world`, the credentials store and the launchctl count: identical before and after. **Red, pre-existing:** `pkg-cmd-ailang-worldd`, `race-cmd-ailang-worldd` and `verify_go` on 14 real-binary e2e tests that still expect 10 se-tools after attended #650 (row 228) made it 12 — reproduced at base `68c36735` in a pristine worktree; iteration 433's `verify_go` (pre-#650) was rc 0; CI skips these tests without both real binaries. Filed as **row 271**.

**Evaluator r1** (Agent `sonnet`, foreground, ~69 min, 120,246 tok; own worktree `.wt-world-iter434-row243-v4s5d-eval`; sequenced on the gate sweep's ALL_DONE marker): **PASS 84**, 0 blocking (correctness 26/30, tests 22/30, security 18/20, standards 9/10, scope 9/10). 86-line ledger; 12 plan rows re-measured (all killed behaviourally), 58 own ids; must-die `CTL-DIE-ORDER` killed, must-live `CTL-LIVE-MSG` survived. Confirmed: the lock fd is held across every effect (`TestOperatorStartOnce`'s `LOCK_NB` probe kills the early-release and reservation-after-add mutants); the reservation commits and its writer closes before Git; readback is independent; every `uncertain` outcome exits through `reconcile-worktree`; the remedy text runs verbatim; nothing removes Git evidence; the two inherited survivors are equivalent on the whole package. Non-blocking: (1) store reservation guards (`host/store/operator_worktree.go:30-41`: kind, headless, store path, approver, challenge, claimed state) survive their named tests — kind on the whole package; (2) readback common-dir, `.git` link shape and registration-count checks have no killing test; (3) reconcile tamper checks survive named runs; (4) no reconcile test on an already-created step; (5) receipt-size tested only at max+1; (6) race cost ~38 s against the plan's 28.9 s.
- **Controller reproduction** of two judge survivors (edit asserted by `git diff --stat` + `go vet`, restored clean): `J-ST-KIND` survives `go test ./host/store/` and the CLI worktree set; `J-W-STORECHK` (`operator_worktree.go:37`) survives the CLI worktree set. Both inert; carried to S5e M1.

**Gate 3b:** PR #666 head `875fcce2` attempt 1 **3/3 success** (run 45625696797). `origin/dev` unchanged; `MERGEABLE CLEAN`; merged `--match-head-commit 875fcce2` → `bb214516`. Merge CI run 45628783011 attempt 1 red on one test only: `FAIL host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor` (a known load-sensitive test; `host/broker` unchanged since base; the merge tree equals the green PR head's tree); `gh run rerun --failed` → attempt 2 **3/3 success**. **LANDED.**

**Routing evidence:** base=68c3673579b53326a2c5d4d7bc62b9d3bb7a1105@2026-11-25T11:18:33Z (Gate 1; sprint worktree from the same SHA, snap = gate1). Gate 4 base=bb214516b20865a8f59df46113011a0df1bd0c33 (drift = this merge only).
- Controller `claude:claude-opus-5-5` (tok: not reported) · designer not spawned (plan-only fire on a reviewed design; rotation pointer unchanged) · planner `codex:gpt-6.2-sol` (435,121 tok) · executor `codex:gpt-6.2-sol` (72,886 tok) · evaluator Agent `sonnet` (120,246 tok) · record judge Agent `sonnet` (101,021 tok). **Every required role spawned; none failed to spawn.**
- The run prompt asked for the Agent tool for every role "exactly as the skill's routing table specifies"; the resolver named the codex recipe for planner and executor and the Agent tool for the evaluator, so planner and executor ran as `codex exec` and the judge as an Agent sub-agent. No role ran inline; every code change was authored by the planner as compiled patches, applied by the executor and judged by the evaluator.
- Judge independence: **cross-vendor** (OpenAI planner/executor, Anthropic judge).
- Metered: **$0.00** (no quorum, no metered lane; codex runs on the OpenAI subscription plan).

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. Row 243 V4: S1, S2, S2b, S3, S4, S4b, S5, S5b, S5c, S5d landed. A signed start can now reserve and create its worktree under the episode lock with an attended way out of every uncertain result; it remains unreachable from production. S5e (judge-434 guard tests, then file publication with its attended disposition) is next.

**Ruled out:**
- **Running the plan's 188-row whole-package CLI replay (controller estimate ~4.5 h at `--jobs 3`):** each row's named kill was a real `--- FAIL` of the named test, which the whole package contains; the controller re-ran all 188 named rows outside the sandbox instead (188/188).
- **A round 2 for the judge's guard survivors:** the sprint sits at 1,397 of 1,400 and the survivors are on a path with no production caller; S5b → S5c set the precedent of a survivor-pin M1 in the next sprint.
- **Treating the 14 e2e reds as this sprint's:** identical at base in a pristine worktree, `host/daemon` byte-identical to base, and iteration 433's pre-#650 `verify_go` green.
- **Treating dev's race reds as a pick-changer:** row 267's signature (8-minute `host/daemon` timeout on a slow runner), parent green, attempt 2 green.

**Retro:**
- **The planner retro rule held a fifth time** (220/220 named kills; 0 blocking), back on codex.
- **A whole-package mutant run in a `git archive` copy is uninformative for `cmd/ailang-worldd` now** — the 14 real-binary e2e tests red there anyway (row 271), so every mutant reads "REVIEW FAILURE". Until row 271 lands, decide CLI whole-package survivors in a git worktree, against a recorded baseline fail set (the judge did exactly that).
- **`mission-worktree.sh add` returns before the checkout exists.** I wrote into the record path straight after `add` printed rc 0; my `mkdir -p` made `git worktree add` fail rc 128 and the helper cleaned up, deleting the copied file. Re-ran `add`, then `wait` until `ready`, then wrote. Standing rule 7's launched-not-done clause, met first-hand; no new rule needed — call `wait` every time.
- **A stale count in a CI-skipped test is invisible to CI by construction.** #650 passed CI with 14 real-binary tests broken on the rig; only a local `verify_go` sees them. Worth knowing for attended merges that touch `packages/se-tools`.
- **Row 267 hit dev twice on attended commits** (instances 7 and 8, ~20 h, 8 instances).

**Next:** V4 S5e planner — M1 killing tests for judge-434's reservation-path survivors (store guards, readback shape/common-dir, reconcile tamper checks, receipt-size boundary) before any production caller of `reserveOperatorStartWorktree`; then no-overwrite task/token/MCP publication with its attended file disposition; carry `E-RES-EPISODE-CONFLICT`/`E-RES-REREAD`, J-OWN-UID, Z-ABSENT-ANY, Z-WAIT-READBUDGET and the four process pins to S5f/S6. Row 271 (a test-expectation fix plus one design read) is small and keeps the loop's local `verify_go` usable.

**Gate 5 bookkeeping:** rotation not due (#635 opened 2026-11-23T07:34Z; next 2026-11-30). Weekly external-issue sweep not due (424 ran it for this week). Idle fingerprint NOT recorded (this fire picked and landed). Harness share last 20: 0/20 (20 tagged). Last 3 landings (434, 433, 432) move no clause; no clause is UNMET → no DRIFT line.

**Record judge** (Agent `sonnet`, ~3 min, 101,021 tok): **FAIL on two facts**, both corrected before push — the judge report was missing from `design_docs/verification/world-iter434/` (the first copy was lost when the record worktree's first `add` failed), and "product delta … outside S5d's files" was false at file granularity (both touch `main.go`). Two imprecisions also corrected: which commit added which `host/daemon` test lines (row 267), and the 188-row replay's duration is a controller estimate. One finding refuted by measurement: `OperatorStep` exists as a method (`host/store/operator_steps.go:72`). Every SHA, size, token count, mutant count, score, timing and CI conclusion it checked matched.

## 435 — 2026-11-25 — row 243 V4 sprint 5e LANDED (PR #669, merge `2df9dc80`): reservation-path pre-caller pins — killing tests for the judge-434 survivors (store reservation and disposition guards, receipt at the limit, Git readback shape and common dir, recovery tamper and observed-step refusals, a locked re-read seam) before anything calls `reserveOperatorStartWorktree`; file publication measured at 1,462 cumulative lines and kept whole for the next sprint; nothing dispatches; 495 lines; judge sonnet PASS 89 [PRODUCT]

**Pick:** row 243 V4 sprint 5e, the Next named by record 434.
- **Re-measured at pick** (`origin/dev` `ec4565ec`): no S5e plan, branch, PR or worktree; quorum reader rc 0 (r2 `…T10-24-51Z` PROCEED 3/3, `absent_reviewers` = `[]`); design unchanged since `8dc91744`; ledger 107 rows, 0 OPEN. No product change since S5d (`git diff --name-only bb214516 ec4565ec -- cmd host docs app` = 0). Production callers of `reserveOperatorStartWorktree`/`reconstructOperatorStart`/`MintOperatorStart`: definitions plus the one internal call (positive control `authority.RecheckVerb` present).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. Row 243 serves D-WORLD-94 and moves no clause; it is the loop-routable build row.
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. 0 allowlisted directives on #635 (13 comments). Step 6a rc 0 (0 crash, 0 transcript notices on #635/#574). `mission-world` inbox: 0 unread.

**Gate 1:** local `dev` 6 behind `origin/dev` (iteration 434's sprint and record), fast-forwarded on a clean tracked tree; `dev` = `origin/dev` = `ec4565ec`. Base `ec4565ec…@2026-11-25T15:19:03Z`. **Skill drift:** 13 of 14 files identical to `origin/dev`; the running `resources/gate-2-pick.md` carries an uncommitted 2-line reviewer-pool edit in the ailang main checkout (astra/carbon/fable seats, dated 2026-11-25) — followed as the running copy; no quorum ran, so it did not bind. Dev CI 3/3 green.

**Routing:** resolver planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`, executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`; codex probe rc 0. Followed verbatim. Designer not spawned (reviewed design, no new doc).

**Planner** (`codex exec`, sandboxed, ~41 min, **363,768 tok**). Plan `w-world-address-bar-verbs-v4s5e-sprint-plan.md` + JSON committed `0d3e1020`. It built and measured both halves, then shipped **M1 alone (495 lines)**: the file-publication milestone (task/token/MCP, private no-replace install, independent readback, attended `reconcile-files`) prototyped green on its focused tests at **967 incremental / 1,462 cumulative**, 62 over the cap, and stays whole in Appendix C rather than split from its disposition. All 30 judge-434 survivor rows reproduced at base; at M1 31/31 named kills (10/10 store rows whole-package too), 4 equivalents with stated invariants.
- **Controller round trip** on a fresh path and a fresh `git archive ec4565ec`: `diff -r` vs `st-M1` rc 0 (cmd, host, docs).

**Executor** (`codex exec`, sandboxed, ~2–3 min, 50,092 tok): patch clean, `ACCEPT_OK` (87 PASS / 0 FAIL), snapshot 5/0/5, every file byte-equal to the planner's stage; `commit_ms.sh` → `fd17279f` (495).

**Controller baseline + gates.** Pristine detached base checkout at `ec4565ec`: plain and race `cmd/ailang-worldd` fail sets = row 271's 11 CLI tests exactly. **The plan's `verify_go` leg was an instrument failure** — it runs `GOFLAGS=-json ./scripts/verify_go.sh`, which turns `go env` into JSON and kills `verify_go.sh` at its toolchain check before any test; the JSON parser then read an empty fail set from a 1.9 KB log. Ran a controller copy of `gates.sh` (2 lines: plain `verify_go`, a text fail-set parser with a firing control). Gates on `fd17279f` (1,497 s): 32 legs rc 0, CLI plain/race fail sets equal to base; `verify_go` = row 271's 14 plus three charter-listed load-sensitive tests (`TestSeToolsRunBenchmarkTasksEndToEnd`, `TestSeToolsRunReplayIsByteEqual`, `TestMissionConfigDefaultFlowIntegration`), each rc 0 alone at head in untouched packages; real-path observation unchanged.

**Evaluator r1** (Agent `sonnet`, foreground, ~55 min, 111,756 tok; own worktree; sequenced on `ALL_DONE`): **PASS 89**, 0 blocking (correctness 27/30, tests 25/30, security 19/20, standards 9/10, scope 9/10). 58-line ledger, 25 own ids; must-die controls killed, must-live survived; 14 plan rows re-measured, all killed behaviourally; all four equivalents accepted with the masking invariant checked in code; per-hunk non-vacuity confirmed for all three production hunks; the start-kind move is behaviour-preserving (decode already enforced `a.Kind == row.Kind`); the reader seam is reachable only with the real reader; no existing test edited; numstat 495; new CLI tests +6.85 s under `-race`; agreed the gate copy's `verify_go` verdict is sound. Non-blocking: (1) `row.Owner != at.Runner.Nonce` (`host/store/operator_worktree.go:31`) unpinned — survives whole `host/store` and whole `cmd/ailang-worldd` (fail set = base); (2) dropping `addErr != nil` at `cmd/ailang-worldd/operator_worktree.go:101` survives whole cmd (a successful add with an absent readback would read "stopped: absent" instead of uncertain); (3) store empty identity, expiry `>=`, read-state filter, `count = 1`, dispose SQL `kind = 'start'`, and `readRunnerWorktree` signed-kind/repo-abs/common-abs/re-read-error survive named runs (store ones whole `host/store` too); (4) `exact != 1` → `< 1` and `inspect`'s `IsAbs(raw)` probably equivalent.
- **Controller reproduction** of finding 1 (judge worktree, edit asserted, restored clean): `go test -count=1 ./host/store/` rc 0 with the owner guard disabled. Inert today; carried.

**Gate 3b:** PR #669 head `fd17279f` 3/3 success. `origin/dev` had moved to `e6606ffe` (attended #667, episode GC; no file overlap); `MERGEABLE CLEAN`; merged `--match-head-commit fd17279f` → `2df9dc80`. Merge CI run 45665379388 attempt 1: race gate red, `FAIL host/daemon 480.080s` running `TestWorkbenchTimelinePaging`, `host/verifygate` 414.9 s — row 267's signature (instance 9); parent `e6606ffe` race green (`host/daemon` 346.5 s); S5e touches nothing in `host/daemon` (the PR-head run's `host/daemon` already took 445.7 s); `gh run rerun --failed` → attempt 2 **3/3 success** (run 45665379388 attempt 2). **LANDED.**.

**#667 × row 243 (found this iteration, code reading):** attended #667's `RunEpisodeGC` (inside `serve` 2 min after boot, then every 6 h) removes any directory under the workspace root (default `~/.ailang/world-ws`, the episode worktree root) that is ≥72 h old, has no live session and is clean with no unmerged commits. It reads no operator action or step row. A reserved or `uncertain` operator worktree — the evidence `reconcile-worktree` reads back — would qualify (inferred, not run: a fresh operator worktree's HEAD is the base it was cut from, so `checkWorktreeUnsafe`'s merged-into-`dev`/`main`/`@{u}` test passes). Latent while `reserveOperatorStartWorktree` has no production caller; carried as a row-243 pre-caller gate.

**Routing evidence:** base=ec4565ec5eedfed693f9ea5f2c78b89b63bf432e@2026-11-25T15:19:03Z (Gate 1; sprint worktree from the same SHA). Gate 4 base=2df9dc802ecd1e69dfa45f38cb404a92cb027c57@2026-11-25T17:30:07Z (drift = attended #667 + this merge).
- Controller `claude:claude-opus-5-5` (tok: not reported) · designer not spawned (plan-only fire on a reviewed design; rotation pointer unchanged) · planner `codex:gpt-6.2-sol` (363,768 tok) · executor `codex:gpt-6.2-sol` (50,092 tok) · evaluator Agent `sonnet` (111,756 tok) · record judge Agent `sonnet` (84,764 tok; PASS, 0 errors, 6 imprecisions corrected or noted). **Every required role spawned; none failed to spawn.**
- The run prompt asked for the Agent tool for every role "exactly as the skill's routing table specifies"; the resolver named the codex recipe for planner and executor and the Agent tool for the evaluator, so planner and executor ran as `codex exec` and the judge as an Agent sub-agent. No role ran inline.
- Judge independence: **cross-vendor** (OpenAI planner/executor, Anthropic judge).
- Metered: **$0.00** (no quorum, no metered lane).

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. Row 243 V4: S1–S5d and S5e (M1) landed. The worktree reservation path now has killing tests for its judge-434 survivors, still with no production caller. File publication (sprint S5e2, measured 967 lines on top of M1) is next.

**Ruled out:**
- **The plan's 25-row whole-package CLI replay (~25 × 4–6 min):** every named kill was a real `--- FAIL` of the named test outside a bind denial, and the named tests need no socket; the judge re-ran 14 rows and the equivalents itself. Whole-package runs stayed for survivors only.
- **A round 2 for judge-435's unpinned guards:** all sit on a path with no production caller; the first caller is S5f's consumer, and the next sprint's M1 takes them (the S5b→S5c, S5d→S5e precedent).
- **Splitting file publication to fit the cap** (e.g. task + token now, MCP later): the planner's measured full shape needs the admission matrix and linked-directory refusal, and the reviewed design gives no approval to split Claude's three-file bundle.
- **Treating the extra `verify_go` reds or the merge race red as this sprint's:** all in packages S5e does not touch, each passing alone or on the parent.

**Retro:**
- **A planner's gate script can be wrong in a way that reads green.** `GOFLAGS=-json` broke `verify_go.sh` before any test ran, and an empty fail set looked like a clean baseline. Caught only because the leg's rc (1) disagreed with its empty fail set. Next directive: name `verify_go.sh`'s text output as the thing to parse, and require each fail-set parser to show a firing control.
- **The planner reused the controller's round-trip path for its rehearsal**, so the controller's run refused ("export dir already exists"). Fresh path per invocation (standing rule 7's stale-artifact clause); the directive should give the planner its own path.
- **A split decided by measurement held up:** the planner prototyped the whole publication slice, found it 62 lines over, and kept the disposition with its effect rather than squeezing it. The judge called that defensible.
- **Attended merges can change a loop row's safety premises without touching its files:** #667's GC shares the episode worktree root with operator reservations. Worth a pre-caller gate, not an alarm.
- **Row 267 hit a merge again** (instance 9; the PR-head run's `host/daemon` was 445.7 s of 480).

**Next:** V4 S5e2 planner — M1 killing tests for judge-435's survivors (owner guard `host/store/operator_worktree.go:31`, `addErr` absent disposition `cmd/ailang-worldd/operator_worktree.go:101`, store identity/expiry/read-state/count/dispose-kind, `readRunnerWorktree` kind/abs/re-read-error); then file publication with its attended `reconcile-files` disposition in one milestone (planner-measured 967 lines on M1; prototype in `~/.ailang/state/world-iter435/plan-scratch/st-M2`). Before S5f's consumer (the first production caller): episode GC must not remove a worktree with a non-terminal operator step. Row 271 stays small and keeps local `verify_go` readable.

**Gate 5 bookkeeping:** rotation not due (#635 opened 2026-11-23T07:34Z; next 2026-11-30 07:00 local). Weekly external-issue sweep not due. Idle fingerprint NOT recorded (this fire picked and landed). Harness share last 20: 0/20 (20 tagged). Last 3 landings (435, 434, 433) move no clause; no clause is UNMET → no DRIFT line.

## 436 — 2026-11-25 — row 243 V4 sprint 5e2 LANDED (PR #672, merge `d9c24a3b`): killing tests for the judge-435 reservation-path survivors (owner, empty identity and exact expiry at reservation; uncertain read state and duplicate-row count; the dispose kind CAS; success-then-absent stays uncertain with its executed remedy; signed kind, absolute repo/common dir, locked re-read error and relative registration in the attended resolver); tests only, no production change; file publication re-measured at 1,259 incremental / 1,464 with M1 and kept whole a second time; #667's GC measured to qualify reserved and published operator worktrees; 205 lines; judge sonnet PASS 84 [PRODUCT]

**Pick:** row 243 V4 sprint 5e2, the Next named by record 435.
- **Re-measured at pick** (`origin/dev` `5cac9316`): no S5e2 plan, branch, PR or worktree; quorum reader rc 0 (r2 `…T10-24-51Z` PROCEED, `absent_reviewers` = `[]`); design unchanged since `8dc91744`; ledger 107 rows, 0 OPEN. No product change since S5e (`git diff --name-only 2df9dc80 5cac9316 -- cmd host docs app` = 0). Attended #667 overlaps the S5e publication prototype in `cmd/ailang-worldd/episode.go` (directive told the planner to re-base, not apply blind).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. Row 243 serves D-WORLD-94 and moves no clause; it is the loop-routable build row.
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. 0 allowlisted directives on #635 (14 comments). Step 6a rc 0 (0 crash, 0 transcript notices on #635/#574). `mission-world` inbox: 0 unread.

**Gate 1:** `dev` = `origin/dev` = `5cac9316`. Base `5cac9316…@2026-11-25T19:17:43Z`. **Skill drift:** pin copy identical to `origin/dev` on all 14 files; the running copy differs only in `resources/gate-2-pick.md` — the same uncommitted 2-line reviewer-pool edit iteration 435 recorded; followed as the running copy; no quorum ran, so it did not bind. Dev CI 3/3 green.

**Routing:** resolver planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`, executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`; codex probe rc 0. Followed verbatim. Designer not spawned (reviewed design, no new doc).

**Planner** (`codex exec`, sandboxed, ~30 min, **322,946 tok**). Plan `w-world-address-bar-verbs-v4s5e2-sprint-plan.md` + JSON committed `81ebfd7e`. **M1 alone (205 lines, tests only, three existing test files).** M2 — file publication with its attended `reconcile-files` — was re-based onto `5cac9316` (pure rebase 967 / 1,172 cumulative) and then hardened to close S5e Appendix C's listed gaps: **1,259 incremental / 1,464 cumulative**, 64 over the cap, kept whole in Appendix C rather than shipped without its disposition. All 13 judge-435 survivors reproduced at base; at M1 11 KILLED by named behavioural tests (all six store rows also whole `host/store`, per the planner's ledger), 2 measured equivalents with stated masking invariants. A scratch probe (`TestDeferredFilePublicationGCProbe`) found #667's GC treats both a reserved and a fully published operator worktree as a removal candidate at an injected 73 h age.
- **Controller round trip** on a fresh path and a fresh `git archive 5cac9316`: `diff -r` vs `st-M1` rc 0 (cmd, host, docs).

**Controller baseline** (plan §7 `baseline-controller.sh`, on the sprint worktree at the plan-only commit; load ~15–16 during the run, from sibling missions): plain and race `cmd/ailang-worldd` fail sets = row 271's 11 CLI tests exactly. `verify_go` (plain, text-parsed, with a firing parser control — iteration 435's `GOFLAGS=-json` lesson applied by the planner) = row 271's 14 plus `TestWorldContextAndStatusline` and `TestMissionConfigDefaultFlowIntegration`, each rc 0 alone at base. The script's `set -e` stopped at that diff before writing the base files, so the controller copied the three measured sets by hand.

**Executor** (`codex exec`, sandboxed, ~2 min, 57,392 tok): patch clean, `ACCEPT_OK` (101 PASS / 0 FAIL), snapshot 3/0/3, every file byte-equal to the planner's stage; `commit_ms.sh` → `3795994c` (205).

**Gates on `3795994c`** (plan `gates.sh`, 1,500 s): 33 of 34 legs rc 0 — CLI plain/race fail sets equal to base, `linux-vet`, inventories, routes, scope, callers; real-path observation before = after. `verify_go` = base set plus `host/daemon TestSeToolsRunBenchmarkTasksEndToEnd`. **Attributed by negative control, not by its charter "load-sensitive" label:** `host/daemon` is byte-identical base..head; run alone and interleaved, it failed 3/4 in the sprint worktree, 1/3 in the judge's worktree (same head) and 1/4 in a pristine base worktree, always `the mock saw ["GET  " "POST value123 application/json"]` — an extra empty GET reaching the test's mock server. A rig flake that exists at base.

**Evaluator r1** (Agent `sonnet`, foreground, ~57.5 min, 113,874 tok; own worktree; sequenced on the gate sweep's rc file): **PASS 84**, 0 blocking (correctness 26/30, tests 25/30, security 19/20, standards 10/10, scope 4/10). 52-line ledger, 39 ids not in the plan. All 13 judge-435 survivors re-run: 11 KILLED by named runtime tests against the real store, real Git and the real CLI; `Q-RB-EXACT` and `Q-R-SIGNEDKIND` SURVIVED the whole package with fail set = base, and both masking invariants checked in code (`exact` increments only inside the delimiter-appending branch; a signed finish is never headless). Must-die controls killed, must-live survived. Zero production `.go` changed; no existing assertion weakened; race cost ≈ +0.08 s (the planner's +3.5 s did not reproduce). Non-blocking (judge's numbering): (1) **publication deferred a second time although M2 alone (1,259) fits the cap** — "a third deferral should be refused"; (2) five pre-existing store guards survive whole `host/store`: heartbeat lower bound (`operator_worktree.go:59`), `episode_starts`/`session_credentials` NOT EXISTS (`:56`), read `phase = 'reserved'` (`:89`), read other-kind NOT EXISTS (`:90`), dispose other-kind NOT EXISTS (`:138`); (3) `signed_kind` is a non-discriminating regression pin, since its mutant is equivalent; (4) the race-delta mismatch; (5) two of its own equivalents lack a whole-package run. On #667: the GC claim holds (caveats: the probe stubs `IsActive` false; the published arm needs the deferred M2 code).
- **Controller reproduction** of finding 2 (judge worktree, edit asserted, restored clean): `ReadOperatorWorktree` without `AND phase = 'reserved'` → `go test -count=1 ./host/store/` rc 0. Inert today; carried.

**Gate 3b:** PR #672 head `3795994c` 3/3 success. `origin/dev` had moved to `90e97b1f` (attended #671, row 224 standing session allowances; no file overlap with S5e2; its own dev push CI run 45697364842 was red on row 267's signature — race job `FAIL host/daemon 480.082s`); `MERGEABLE CLEAN`; merged `--match-head-commit 3795994c` → `d9c24a3b`. Merge CI run 45705517790 attempt 1: **3/3 success**. **LANDED.**

**Routing evidence:** base=5cac9316b755bf4b5b33263448366ec877926c8b@2026-11-25T19:17:43Z (Gate 1; sprint worktree from the same SHA). Gate 4 base=d9c24a3bf3b94674f57e305096fb5c04665f3525@2026-11-25T21:34:19Z (drift = attended #671 + this merge).
- Controller `claude:claude-opus-5-5` (tok: not reported) · designer not spawned (plan-only fire on a reviewed design; rotation pointer unchanged) · planner `codex:gpt-6.2-sol` (322,946 tok) · executor `codex:gpt-6.2-sol` (57,392 tok) · evaluator Agent `sonnet` (113,874 tok) · record judge Agent `sonnet` (88,394 tok; PASS, 0 errors, 6 imprecisions corrected: load figure, the intermediate dev red, a run count, the judge's finding numbering, one non-killing test name in row 243, and an unattributed planner claim). **Every required role spawned; none failed to spawn.**
- The run prompt asked for the Agent tool for every role "exactly as the skill's routing table specifies"; the resolver named the codex recipe for planner and executor and the Agent tool for the evaluator, so planner and executor ran as `codex exec` and the judge as an Agent sub-agent. No role ran inline.
- Judge independence: **cross-vendor** (OpenAI planner/executor, Anthropic judge).
- Metered: **$0.00** (no quorum, no metered lane).

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. Row 243 V4: S1–S5e and S5e2 (M1) landed. The worktree reservation path now has killing tests for every judge-435 survivor (two measured equivalents), still with no production caller. No publication code has landed.

**Ruled out:**
- **Attributing `TestSeToolsRunBenchmarkTasksEndToEnd` to this sprint, or dismissing it on its charter label alone:** the label was not evidence; the interleaved base runs were (it fails at base too, with the same stray-GET signature).
- **A round 2 for judge-436's store survivors:** all five sit on a path with no production caller and pre-date S5e2; the next sprint takes them before the first caller (the S5b→S5c … S5e→S5e2 precedent).
- **Re-planning this fire to ship M2 alone:** the directive set M1-first; the planner measured both and the M1 pins are what M2 builds on. The judge's point stands for the NEXT sprint, not as a reason to discard a measured, green M1.
- **Trusting the baseline script's absence of base files as "no base":** its `set -e` stopped at a known load-sensitive diff; the measured sets were copied by hand and named as such.

**Retro:**
- **Two consecutive sprints deferred publication by measuring it together with a pin milestone.** Each sprint's M1 (495, then 205) was judged correct, and each time M1 + M2 crossed the cap while M2 alone would have fit. Next directive: **M2 is the sprint — publication + `reconcile-files` alone (planner-measured 1,259)**, with any new pins only if they fit beside it, never ahead of it.
- **A charter "load-sensitive" label is a claim.** This time the listed test failed ALONE, unloaded, 3 of 4 runs at head; only a base control showed it was not ours. The signature (an extra empty GET on a loopback mock) suggests something on the rig dialling ephemeral ports — worth a row-267-style tracking note rather than a blanket label.
- **A planner's baseline script with `set -e` loses its own output on the first expected diff.** Ask for "record, then compare" ordering in the next directive.
- **I backgrounded a CI poller with `&` inside a foreground call** (rule 7's double-background); caught at once, killed, relaunched under a fresh verdict path. No harm; noting it so the habit stays visible.

**Next:** V4 S5e3 planner — **file publication + attended `reconcile-files` as the sprint's whole scope** (start from `~/.ailang/state/world-iter436/plan-scratch/st-M2` and `M2-deferred.patch`, 1,259 incremental on `5cac9316`; re-base onto the current head — attended #671 merged since), closing its Appendix C matrix (flag bits, timing, refusal branches, Linux behaviour). Judge-436's five store survivors and #667's GC skip for non-terminal operator steps stay pre-caller gates before S5f's first production caller. Row 271 stays small and keeps local `verify_go` readable.

**Gate 5 bookkeeping:** rotation not due (#635 opened 2026-11-23T07:34Z; next 2026-11-30 07:00 local). Weekly external-issue sweep not due. Idle fingerprint NOT recorded (this fire picked and landed). Last 3 landings (436, 435, 434) move no clause; no clause is UNMET → no DRIFT line.

## 437 — 2026-11-26 — row 243 V4 sprint 5e3 LANDED (PR #674, merge `22bb7804`): signed start file publication with independent readback and the attended `service runner reconcile-files` as one milestone — the task, in-memory mint token and Claude MCP bundle installed privately with exclusive no-replace under the episode lock after one S3b reservation, read back before the step is observed; #671's allowance origin refused; no production caller; 1,650 lines under the directive's safe-unit exception; judge sonnet PASS 79 [PRODUCT]

**Pick:** row 243 V4 sprint 5e3, the Next that record 436 named.
- **Re-measured at pick** (`origin/dev` `eaa202b1`):
  - No S5e3 plan, branch, PR or worktree existed.
  - Quorum reader rc 0: r2 `…T10-24-51Z` PROCEED, `absent_reviewers` = `[]`. Design unchanged since `8dc91744`.
  - Ledger 107 rows, 0 OPEN.
  - Attended #671 (`90e97b1f`) shares 4 files with the deferred publication patch (`comm -12`, positive control firing). The directive told the planner to re-base rather than apply blind, and to decide the allowance credential origin with a test.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. Row 243 serves D-WORLD-94 and moves no clause; it is the loop-routable build row.
- Claim sent to `controlplane` before routing.

**Gate 0:**
- Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch absent.
- 0 allowlisted directives on #635 (16 comments).
- Step 6a rc 0: 0 crash and 0 transcript notices on #635/#574.
- `mission-world` inbox: 0 unread.

**Gate 1:**
- Local `dev` was 5 behind (S5e2 plan, M1, #672 merge, record 436 and the #673 merge). Fast-forwarded; `dev` = `origin/dev` = `eaa202b1`. Base `eaa202b1…@2026-11-25T23:18:25Z`.
- **Skill drift:** the running copy and the pin copy are each identical to `origin/dev` on all 14 files.
- Dev CI 3/3 green.

**Routing:**
- Resolver: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`, executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. Followed verbatim.
- Codex probe: rc 0 from the worktree. A first probe from `/tmp` returned rc 1 on codex's trusted-directory check — the wrong CWD, an instrument error, not a lane failure.
- Designer not spawned (reviewed design, no new doc).

**Directive (controller's call, stated in it):** publication and its disposition are the WHOLE sprint and may not be deferred a third time — the S5e2 judge wrote "a third deferral should be refused". The minimum safe unit may exceed the 1,400 cap up to 1,650 rather than split publication from `reconcile-files`. Optional store pins go AFTER it, only if they fit.

**Planner** (`codex exec`, sandboxed, ~47 min, **430,131 tok**). Plan `w-world-address-bar-verbs-v4s5e3-sprint-plan.md` + JSON committed `d34c358b`.
- **M1 alone: 1,650 lines** (1,625+/25−, 16 files).
  - The pure rebase over #671 reproduced the inherited 1,259; hardening the S5e2 Appendix C gates added 391.
  - The #671 origin is refused before reservation through the real `GrantAllowance`/`MintFromAllowance` producer (`TestOperatorFileAllowanceOrigin`).
- Mutants: 95 of 98 named KILLED, 3 MASKED (`F-CREATE-NOFOLLOW`, `R-POST-PARENT`, `S-WORKTREE-PHASE`). The planner's own diff census lists 122 AUDIT lines with no independent mutation measurement.
- The optional store pins were moved to Appendix C (zero capacity left).
- **Controller round trip** on a fresh `git archive eaa202b1`: `diff -r` against `st-M1` rc 0 (cmd, host, docs).

**Executor** (`codex exec`, sandboxed, ~2.5 min, 77,895 tok):
- Patch clean, `ACCEPT_OK` (320 PASS / 0 FAIL). Snapshot 16/0/16, every file byte-equal to the planner's stage.
- `commit_ms.sh` reran acceptance outside the sandbox and committed `de608652` (1,650).

**Controller baseline** (`baseline-controller.sh`, in a pristine detached base worktree per the iter-295 rule):
- CLI plain and race fail sets = row 271's 11 exactly.
- **`verify_go` came back with 60 failures — an INSTRUMENT FAILURE, not a base.** The plan's `gate-bin/git` PATH wrapper ran `exec "$WORLD_GATE_GIT"`, and tests that scrub their child env drop that variable. Every `git` they spawned died `exec: : not found` (43 extra `host/broker` failures; the CLI failures were identical in both runs).
- Fixed in scratch with a real-git fallback: the original gives rc 127 under `env -i`, the fixed copy rc 0. The contaminated files are kept.
- Re-recorded the base `verify_go` alone: 18 = row 271's 14 plus four tests on the known load-sensitive list (two of them also charter-listed).

**Gates on `de608652`** (plan `gates.sh`, 1,622 s, fixed wrapper, rig observation on):
- Every leg rc 0 except `compare-verify_go` (below). CLI plain/race fail sets = base. Linux vet ok. Inventories, callers and file race (48 s) ok. Real-path observation before = after.
- `compare-verify_go` rc 1 only because head had one FEWER failure (`host/broker TestExecProtectedCheckTimeout` passed). No new failure.

**Evaluator r1** (Agent `sonnet`, background, own worktree, sequenced on `gates-final.rc`, ~119 min, 133,078 tok): **PASS 79**, 0 blocking.
- Scores: correctness 26/30, tests 20/30, security 18/20, standards 8/10, scope 7/10.
- What holds:
  - No write without a reservation, no overwrite or symlink follow, no observe without readback.
  - The only reachable production path is the attended verb, and its remedy text is executed verbatim.
  - The allowance refusal uses the real producer.
  - The 3 masks are genuine on the whole package (fail set = base).
  - 11 of 11 sampled planner KILLs confirmed. The planner's `S-LATE-APPROVAL` fails `go vet`; a vet-clean variant is killed.
  - The 1,650 exception was earned.
- What does not: of 32 valid mutants of its own, 9 were killed and 23 survive their named tests (about two thirds). Non-blocking, ranked:
  1. The N04/N12 directory-swap windows. Both fail safe to `uncertain`.
  2. N33/N34 mask each other. No test shows `reconcile-mint` refusing once a files reservation exists.
  3. The store admission predicates in `host/store/operator_files.go` (N22–N31) have no `host/store` test and survive whole `host/store`.
  4. N15.
  5. Whole-package CLI race at 95% of the 480 s bound locally.
  6. The `gate-bin/git` wrapper should not exist as a gate input.
- **Controller reproduction** of finding 3 (judge worktree, edit asserted, restored clean): dropping `now >= row.ExpiresAt ||` at `host/store/operator_files.go:191` gives `go test ./host/store/` rc 0 and the CLI file tests rc 0. Inert today (no caller); carried.

**Gate 3b:**
- PR #674 head `de608652`, run 45731365295. Attempt 1 race red: `FAIL host/daemon 480.093s` (row 267) with `cmd/ailang-worldd` at **477.565 s**. Re-run failed → attempt 2 3/3 (`cmd/ailang-worldd` 262.975 s).
- `origin/dev` unchanged, `MERGEABLE CLEAN`. Merged `--match-head-commit de608652` → `22bb7804`, tree-identical to the head.
- Merge run 45743770171, attempt 1, red on two jobs:
  - `host/broker TestSeedRestartIgnoresASurvivingOldCopy` (charter-listed load-sensitive);
  - `FAIL host/daemon 480.125s` (row 267), with `cmd/ailang-worldd` at **468.977 s**.
  - Both packages are byte-identical to the base.
- Re-run failed → **attempt 2 3/3 success** (`cmd/ailang-worldd` 259.477 s). **LANDED.**

**Routing evidence:** base=eaa202b1d23f601ce597f063034a061b5bf5dea3@2026-11-25T23:18:25Z (Gate 1; sprint worktree from the same SHA). Gate 4 base=22bb78042d52dde832e2a8a2c4f2a652364db702@2026-11-26T03:11:45Z (drift = this merge).
- Roles and tokens: controller `claude:claude-opus-5-5` (tok: not reported) · designer not spawned (plan-only fire on a reviewed design; rotation pointer unchanged) · planner `codex:gpt-6.2-sol` (430,131 tok) · executor `codex:gpt-6.2-sol` (77,895 tok) · evaluator Agent `sonnet` (133,078 tok) · record judge Agent `sonnet` (102,710 tok; FAIL on imprecisions only — no wrong SHA, run id, token or line count; corrected before commit: the contaminated-set arithmetic, "every leg rc 0", which load-sensitive tests are charter-listed, the judge's survivor count (23 of 32, not ~22), the Gate-1 behind count, a line count and a two-run "typical" range). **Every required role spawned; none failed to spawn.**
- The run prompt asked for the Agent tool for every role "exactly as the skill's routing table specifies". The resolver named the codex recipe for planner and executor and the Agent tool for the evaluator, so planner and executor ran as `codex exec` and the judge as an Agent sub-agent. No role ran inline.
- Judge independence: **cross-vendor** (OpenAI planner/executor, Anthropic judge).
- Metered: **$0.00** (no quorum, no metered lane).

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. Row 243 V4: S1–S5e3 landed.
- A signed start's files can now be published, read back and, when uncertain, resolved by attended review — all still dormant behind the S5f/S6 and #667 GC gates.
- Publication, deferred twice, has landed.

**Ruled out:**
- **Banking the first base `verify_go` set (60).** The 44 `host/broker` `exec: : not found` lines were the gate's own wrapper, not the repo. A comparison against it would have hidden any real `git`-spawning regression at head.
- **Attributing either CI red to S5e3.** Neither `host/daemon` nor `host/broker` changed. The merge tree equals the green PR head, and both re-runs went 3/3.
- **Calling `cmd/ailang-worldd`'s 477.6/469.0 s pure noise.** The same head ran 263/259 s on normal runners, so the slow runner explains most of it. But this sprint adds ~51 s locally, and the package is now within 11 s of the bound on a slow runner. Recorded on row 267 as a new package at risk.
- **A round 2 for judge-437's survivors.** All sit on paths with no production caller, and the S5b→S5e2 precedent takes such pins in the next sprint, before the first caller.

**Retro:**
- **A gate script that puts a wrapper on `PATH` is an instrument that the code under test can defeat.** Tests that scrub their child env silently dropped the wrapper's variable. The 60-line base set was internally consistent and would have made a head comparison look "equal". It was caught only because 60 against a 16–18 history did not look like a baseline. Next directive: no PATH shims in checkout-mode gates — the archive bridge only where an archive is the input.
- **The planner's 95/98 overstated the coverage; the judge's own sample came back about 2/3 surviving.** A planner ledger enumerates the mutants it thought of. The 122 AUDIT lines it disclosed were where the judge found the survivors. Next directive: every AUDIT line in a diff census needs a measured disposition or goes in Appendix C as a named pin.
- **CI race headroom for `cmd/ailang-worldd` is now a constraint on row 243 itself.** New pins go in `host/store`, where the judge also says the store predicates belong.

**Next:** V4 S5e4 planner — pre-caller pins before S5f's first production caller:
- judge-437's store admission predicates as `host/store` tests (N22–N31; N31 reproduced);
- the N33/N34 `reconcile-mint`-after-files-reservation refusal;
- judge-436's five `operator_worktree.go` store survivors;
- N04/N12/N15 if a seam is cheap;
- the #667 GC operator-step-aware skip, measured.

Keep `cmd/ailang-worldd` race time flat. Row 271 stays small.

**Gate 5 bookkeeping:**
- Rotation not due (#635 opened 2026-11-23T07:34Z; next 2026-11-30 07:00 local). Weekly external-issue sweep not due.
- Idle fingerprint NOT recorded (this fire picked and landed).
- Harness share 0/20. The last 3 landings (437, 436, 435) move no clause; no clause is UNMET → no DRIFT line.

## 438 — 2026-11-26 — row 243 V4 sprint 5e4 LANDED (PR #676, merge `e554db6b`): the pre-caller pins — `host/store` behavioural tests kill all sixteen judge-437/436 store survivor edits (eight file-admission predicates N22–N31, N33/N34 — each now with a sole killer — and judge-436's six worktree-store edits), and #667's episode GC skips any worktree whose episode has an unresolved operator step on the daemon pass and the `episode gc` CLI, failing safe; no production caller; 929 lines; judge sonnet PASS 88 [PRODUCT]

**Pick:** row 243 V4 sprint 5e4, the Next that record 437 named.
- **Re-measured at pick** (`origin/dev` `684069f2`): no S5e4 plan, branch, PR or worktree existed; design r1 reviewed (r2 PROCEED 3/3); ledger 107 rows, 0 OPEN.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. Row 243 serves D-WORLD-94 and moves no clause; it is the loop-routable build row.
- Claim sent to `controlplane` before routing (`inbox_1795665451823_88ce66ef`).

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent; 0 allowlisted directives on #635 (17 comments); step 6a rc 0 (0 crash, 0 transcript notices; control 107:4).
- **Inbox:** two fleet `harness-resolved` replies. Row 268 (`skill:mission-base-relative-path-records-driver-repo`, fleet #2466 `fcc3d3481`) and row 270 (`skill:rotate-log-index-only-targets-registry-workdir`, fleet #2471 `92bc214ba`) are marked RESOLVED upstream. Row 270's flag is not yet reachable: the rig's `ailang` v0.62.0-dirty still rejects `--workdir`, so this record used the scratch-registry recipe again.

**Gate 1:** local `dev` 5 behind (record #675), only untracked files in the main checkout, fast-forwarded; base `684069f2…@2026-11-26T03:55:33Z`. Skill drift: resolved symlink and pin copy each byte-identical to `origin/dev` on all 14 files. Dev CI 3/3 green.

**Routing:**
- Resolver (followed verbatim): planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`, executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. Codex probe rc 0 from the sprint worktree. Designer not spawned (reviewed design, no new doc).
- Controller `claude-opus-5-5` (session) · planner `codex:gpt-6.2-sol` (465,015 tok) · executor `codex:gpt-6.2-sol` (59,934 tok) · evaluator Agent `sonnet` (112,169 tok). Planner and executor are cross-provider recipes, not Agent-tool spawns, because the resolver returned `recipe` for both; the evaluator is the Agent tool. judge-independence: cross-vendor.

**Directive (controller's):** M1 store pins, M2 the files fence, M3 the GC skip, M4 optional; ≤ 1,400 lines; pins in `host/store` because CI race for `cmd/ailang-worldd` (477.6 s on a slow runner) and `host/daemon` (480.0x s) sit at the 480 s bound (figures carried from row 267 and record 437, not measured this fire); at most one pure in-process GC test in `host/daemon`; no PATH shims (iteration 437's `gate-bin/git` lesson); mutation counts on both the diff-anchored set and every named judge survivor.

**Planner** (~68 min). Plan + JSON `7f7ff262`.
- M1 320 (`host/store/operator_s5e4_test.go`), M2 52 (`operator_mint_s5e4_test.go`), M3 557 (new `host/store/operator_episode_gc.go` + test, `host/daemon/auto_gc.go` + `auto_gc_s5e4_test.go`, `cmd/ailang-worldd/episode_gc.go` + test). **929** changed lines (`-- cmd host docs app`).
- M4 (N04/N12/N15) prototyped and killed in scratch, 82 lines and +4.4 s focused CLI race: parked in Appendix C.
- Ledgers: 37 diff-anchored mutants killed in named tests; all 15 required judge edits killed in named tests and whole `host/store`. Survivors: N01 (mask — no observed mint receipt) and the parked M4 ids.
- Premise corrected: N33/N34 pass `fileStage=false` at base; each mutant flips its own call to `true`.

**Controller round trip:** `ctl_roundtrip.sh M1 M2 M3` → `diff -r` rc 0 for cmd, host and docs at every milestone.

**Executor** (~5 min): three clean patches; `ACCEPT_OK` M1 20/0, M2 24/0, M3 55/0; snapshots 1/0/1, 2/0/2, 9/0/9, all `cmp`-equal to the stages. Controller commits M1 `4f8ff2be`, M2 `54cb1b96`, M3 `1b78d779` (NUMSTAT 320 → 372 → 929).

**Controller baseline** (pristine `684069f2` worktree with the planner running; load 4–6, spiking to 17 during the CLI race leg and 9 during `verify_go`): `host/store` race 0 fails; `host/daemon` race the 3 row-271 tests; `cmd/ailang-worldd` plain the 11 row-271 tests. **Instrument failure, discarded:** base `cmd/ailang-worldd` race and plain `verify_go.sh` hit `panic: test timed out after 10m0s` (verify_go in three packages), so those fail sets were truncated. CI arbitrated whole-package race and `verify_go`.

**Gates** on `1b78d779` (no PATH shims, `-timeout 20m`): build, vet, Linux vet, test compile, nine inventories, `verify_ail.sh`, GC probe (reserved and published worktrees now skipped as `non-terminal operator step`), caller census = base — all rc 0. `host/store` plain/race 0 fails; CLI plain fail set = base; daemon race = base + `TestSeToolsRunBenchmarkTasksEndToEnd` (charter-listed load-sensitive; passes alone at head, 8.3 s). `gofmt` flags `host/daemon/daemon.go`, untouched and flagged at base too. Whole-package mutant replay (28 ids) not run: every id has a named killer, the survivors are N01 and the parked M4 ids, and the replay would take about four hours (UNMEASURED).

**Evaluator** (Agent `sonnet`, foreground, ~34 min, own worktree at `1b78d779`, clean at the end): **PASS 88**, 0 blocking (28/25/19/9/7).
- All 16 judge-437/436 survivor edits (N22–N25, N27–N29, N31, N33, N34, and judge-436's six) killed by named `host/store` tests and whole `host/store`. N01 confirmed as a mask.
- GC policy judged correct: a reserved step, or any non-`operation` step under an action with no `terminal_at`, protects; `operation` rows are alias identity rows (schema CHECK: observed, no owner, no receipt). The CLI cannot be steered to an unrelated store; the daemon uses `d.credentialsPath`; no new context root.
- 31 own M3 mutants: all daemon and CLI arms killed; store S6 a must-live equivalent; **S9 (drop `files`) and S10 (drop `mint`) survive whole `host/store`** — the lookup's test table holds only `worktree`-kind rows.
- Finding 2: an absent, pre-v10, locked or unresolvable credentials store makes GC skip every worktree (fail-safe, reason reported) — a doc line would help.
- **Controller reproduction of S9:** `s.kind NOT IN ('operation','files')` at `host/store/operator_episode_gc.go:23` → `go test -count=1 ./host/store/` ok 12.171 s. Survives; carried to S5f.

**Gate 3b:** PR #676 CI 3/3 on attempt 1 (race job: `cmd/ailang-worldd` 262.9 s, `host/daemon` 355.8 s, `host/broker` 280.8 s, `host/store` 62.8 s). `origin/dev` unchanged; `MERGEABLE CLEAN`; merged `--match-head-commit` → `e554db6b` (tree-identical). Merge CI on `e554db6b` (run 45765797616): 3/3 success on attempt 1. **LANDED.**

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4: S1–S5e4 landed; every pre-caller store survivor edit the S5e2/S5e3 judges carried (16) is now killed, and GC no longer removes a worktree an unresolved operator effect needs. Still dormant: no production caller.

**Ruled out:** a third executor round to add the S9/S10 lookup rows before landing — the production SQL is correct today, the gap is a test-table one, and it is carried as a named pin before S5f's first caller rather than buying a re-judge; running the 28-id whole-package replay (about four hours, every id already has a named killer).

**Next:** V4 S5f — the paired-process consumer and drain with the first production caller, carrying the S9/S10 lookup-table pins, N04/N12/N15, `E-RES-EPISODE-CONFLICT`, `E-RES-REREAD`, J-OWN-UID, Z-ABSENT-ANY, Z-WAIT-READBUDGET and the four process pins.

**Gate 5 bookkeeping:**
- Rotation not due (#635 opened 2026-11-23T07:34Z; next 2026-11-30 07:00 local). Weekly external-issue sweep not due.
- Idle fingerprint NOT recorded (this fire picked and landed).
- Harness share 0/20. The last 3 landings (438, 437, 436) move no clause; no clause is UNMET → no DRIFT line.

## 439 — 2026-11-26 — row 243 V4 sprint 5f LANDED (PR #681, merge `886648ab`): the staged seams and pins the first production caller needs — judge-438's S9/S10 GC kind rows, the attended mint resolver's injected lock (E-RES-EPISODE-CONFLICT and E-RES-REREAD killed), a dormant start selector with a lock-scoped candidate visit, a signed `launch_binary_sha256` start fact, and a heartbeat that no longer advances `catalogue_generation` on an identical payload; the caller moves to S5f2; 578 lines; judge sonnet PASS 86 [PRODUCT]

**Pick:** row 243 V4 sprint 5f, the Next that record 438 named.
- **Re-measured at pick** (`origin/dev` `9610f5de`): no S5f plan, branch, PR or worktree existed; design r1 reviewed (r2 PROCEED 3/3); ledger 107 rows, 0 OPEN.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. Row 243 serves D-WORLD-94 and moves no clause; it is the loop-routable build row.
- Claim sent to `controlplane` before routing (`inbox_1795679938770_f891b6f0`).

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent; 0 allowlisted directives on #635 (18 comments); step 6a: 0 crash, 0 transcript notices (control 107:4); `mission-world` inbox 0 unread.

**Gate 1:** local `dev` = `origin/dev` = `9610f5de`; only untracked files in the main checkout; base `9610f5de…@2026-11-26T07:55:39Z`. Skill drift: resolved symlink and pin copy each byte-identical to ailang `origin/dev` on every file. Dev CI 3/3 green.

**Routing evidence:**
- Resolver (followed verbatim): planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`, executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. Codex probe rc 0 from the sprint worktree. Designer not spawned (reviewed design, no new doc).
- Controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` (382,611 tok; **rc=1**, see below) · executor `codex:gpt-6.2-sol` (65,180 tok) · evaluator Agent `sonnet` (108,428 tok). Planner and executor are cross-provider recipes because the resolver returned `recipe` for both; the evaluator is the Agent tool. judge-independence: cross-vendor. metered=$0.00.

**Directive (controller's):** S5f = the paired-process consumer and drain with the first production caller; M1 S9/S10, M2 E-RES-*, M3 caller + drain + four process pins and the carried J-OWN-UID/Z-*/`session revoke`/GC exclusion, M4 optional; ≤ 1,400 lines with a safe-unit exception to 1,650; "a production caller without its four process pins is not a safe unit"; if it could not fit, a pinned dormant seam with the caller in Appendix C at a MEASURED size; total added `cmd/ailang-worldd` race ≤ 12 s (row 267).

**Planner** (~36 min). **Lane outcome rc=1:** codex printed `WROTE …sprint-plan.md and sprint_….json`, then `ERROR: This content was flagged for possible cybersecurity risk` (twice) and ended with no final message.
- **Disposition:** a measured partial, not a fallback. The JSON parses, no placeholder text, the planner's own stage checks are rc 0 for all three stages, and the controller round trip reproduces every stage. A kimi fallback would have restarted planning from nothing. Plan + JSON committed `fab82ec3`.
- Scope: M1 20, M2 98, M3 **578** cumulative (`-- cmd host docs app`). The caller is S5f2 in Appendix C. §1.4 measured three prerequisites absent at HEAD: the upgrade path refuses while a runner is installed and cannot drain a pair; the dormant worktree/files helpers open their own lock descriptor; and every heartbeat advanced `catalogue_generation`, which invalidated a signed mint/worktree CAS on the next tick.
- Left "pending" in the plan (§1.5 race receipts, §4 mutation table, §6, §7) — measured by the controller and the judge, below. Appendix C names no S5f2 size; the controller measured the prototype `proto-S5f2-current` at **1,082** cumulative lines without the four process pins.

**Controller round trip:** `ctl_roundtrip.sh M1 M2 M3` → `diff -r` rc 0 for M1 and M2; the M3 patch is byte-identical to `st-M3-refined`, not the earlier `st-M3` draft, which the plan's §4.1 still names.

**Executor** (~3 min): three clean patches; `ACCEPT_OK` M1 22/0, M2 46/0, M3 83/0; snapshots 1/0/1, 4/0/4, 17/0/17, all `cmp`-equal to the stages. Controller commits M1 `c5ab7d18`, M2 `cabe66c7`, M3 `0ed2ab53` (NUMSTAT 20 → 98 → 578).

**Controller mutants:** all 45 `mutants.json` specs run outside the sandbox against their named tests → 44 KILLED; D-SELECT-LIMIT (`LIMIT 1` dropped) SURVIVED, pre-declared EQUIVALENT. No whole-package replay.

**Gates** on `0ed2ab53` (no PATH shims, `-timeout 20m`; base fail sets reused from iteration 438's `1b78d779` head, whose code tree equals `9610f5de`): build, vet, Linux vet, test compile, inventories, `verify_ail.sh`, GC probe — rc 0. Caller census = base once the planner script got its missing 4th argument; negative control fires. `host/store` plain/race 0 fails; CLI plain = base 11; daemon race = base minus the load-sensitive `TestSeToolsRunBenchmarkTasksEndToEnd`. `gofmt` flags untouched `host/daemon/daemon.go`, as at base.

**Evaluator** (Agent `sonnet`, foreground, ~39 min, own worktree at `0ed2ab53`, clean at the end): **PASS 86**, 0 blocking (27/26/18/8/7).
- S9, S10, E-RES-EPISODE-CONFLICT and E-RES-REREAD each killed by a named behavioural test; 11 controller-KILLED ids re-run, all killed.
- The catalogue CASE terms read the pre-update row; `catalogue_generation` is read by the mint and worktree CAS and `ReadOperatorHeartbeat`, and nothing relied on it advancing every tick.
- 21 own mutants: J02 must-die killed; J07/J19/J21 equivalents; **J01 (`catalogue IS ?` → `= ?`) survives whole `host/store`**; J05 (drop the visit's `defer db.Close()`) survives the named selectors.
- Non-blocking: Appendix C has no measured size and the plan still reads "pending"; S5f2 needs a compatibility rule for starts signed before `launch_binary_sha256`; the dormant selector is a justified staged seam.
- **Controller reproduction of J01:** `catalogue IS ?` → `catalogue = ?` in `host/store/operator_runner.go` → `go test -count=1 ./host/store/` ok 12.439 s. Survives; production SQL is correct; carried to S5f2.

**Gate 3b:** PR #681 attempt 1 RED on `go host build + test` only: `host/broker TestSeedRestartIgnoresASurvivingOldCopy/survivor` ("the old staging dir survived the restart"). It is charter-listed load-sensitive; `host/broker` is untouched by this sprint (`git diff --stat 9610f5de 0ed2ab53 -- host/broker` empty); iteration 437 hit the same test on merge CI. Attempt 2 3/3 (race job: `cmd/ailang-worldd` 269.4 s, `host/daemon` 357.1 s, `host/verifygate` 328.9 s, `host/broker` 275.0 s, `host/store` 63.4 s). `origin/dev` had moved to `419cca9d` (attended #678, #679; no file overlap); `MERGEABLE CLEAN`; merged `--match-head-commit` → `886648ab`. Merge CI on `886648ab` (run 45796678393): attempt 1 RED on the race job only — `panic: test timed out after 8m0s` in `host/daemon` (480.140 s; untouched by this sprint), with `cmd/ailang-worldd` at 464.950 s on that slow runner; attempt 2 **3/3 success** (`cmd/ailang-worldd` 265.2 s, `host/daemon` 355.8 s, `host/verifygate` 324.9 s, `host/broker` 272.2 s). **LANDED.**

**Found:** dev went red mid-iteration on the two attended merges — `6ac6d966` (#678: race `FAIL host/daemon 480.077s`) and `419cca9d` (#679: race `FAIL cmd/ailang-worldd 480.232s`, `host/daemon 480.103s`, `host/verifygate 480.049s`, `panic: test timed out after 8m0s`). `419cca9d`'s race job attempt 2 was green (`6ac6d966` was not re-run), so it is row 267's slow-runner class, not a regression; recorded on row 267. With this merge's attempt 1, and attended #680's `0033ca11` after it (`FAIL host/daemon 480.110s`), it is four consecutive `dev` merges red at attempt 1 on the race bound; the broker flake (row 259) also hit the docs-only record PR #682; filed **D-WORLD-121** (take row 267 before S5f2? A recommended; default B = the attended order).

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4: S1–S5f landed. Every pin record 438 owed before the caller except the process pins is now killed. The catalogue-generation churn that would have refused every signed mint is fixed. Still dormant: no production caller.

**Ruled out:** falling back to the kimi planner on the codex rc=1 — the plan existed, compiled and round-tripped, so a restart would only have re-bought it on a weaker lane; a third executor round for J01/J05 — the production SQL is correct, the gaps are a test row and a handle close, carried as named S5f2 pins rather than buying a re-judge; re-recording base fail sets — iteration 438's head is code-identical to `9610f5de`.

**Next:** V4 S5f2 — the first production caller with its four process pins, the episode fd borrowed across the worktree/files helpers, the attended paired drain, J01's NULL-catalogue row, J05, a compatibility rule for pre-digest signed starts, J-OWN-UID, terminal `session revoke` exclusion, the activation-vs-GC exclusion and N04/N12/N15. Row 267 goes first only if Mark answers D-WORLD-121 = A; either way S5f2's directive must report its added `cmd/ailang-worldd` race seconds against the 480 s bound.

**Gate 5 bookkeeping:**
- Rotation not due (#635 opened 2026-11-23T07:34Z; next 2026-11-30 07:00 local). Weekly external-issue sweep not due.
- Idle fingerprint NOT recorded (this fire picked and landed).
- Harness share 0/20 (20 rows, 20 tagged). The last 3 landings (439, 438, 437) move no clause; no clause is UNMET → no DRIFT line.

## 440 — 2026-11-26 — row 243 V4 sprint 5f2 LANDED (PR #685, merge `150d0d96`): the activation prerequisites — judge-439 J01/J05 pins, the runner's borrowed per-episode lock description across the worktree and files helpers, activation-vs-GC exclusion in either lock order (a live GC change, fail-safe), N04/N12/N15 publication-window pins, and a round-2 fix for three existing refusal arms the borrow contract had broken; activation moves to S5f3; 1,476 lines; judge sonnet round 1 FAIL 67, round 2 PASS 77 [PRODUCT]

**Pick:** row 243 V4 sprint 5f2, the Next that record 439 named.
- **D-WORLD-121** (row 267 before S5f2?) is still OPEN and unanswered. Its default is "B, from the next fire" (this fire), so the groomed order stood.
- **Re-measured at pick** (`origin/dev` `b5f41458`): no S5f2 plan, branch, PR or worktree existed. The design r1 was reviewed (quorum r2 PROCEED 3/3). Ledger 108 rows, 1 OPEN.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. Row 243 serves D-WORLD-94.
- Claim `inbox_1795694365193_283d84da`.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent; 0 allowlisted directives on #635 (19 comments); step 6a: 0 crash, 0 transcript notices (control 107:4); `mission-world` inbox 0 unread.

**Gate 1:** local `dev` was 3 behind `origin/dev`, so the record was read from origin. Base `b5f41458…@2026-11-26T11:56:44Z`. Skill drift: resolved symlink and pin copy byte-identical to ailang `origin/dev` on all 14 files. Dev CI 3/3 green at `b5f41458`.

**Routing evidence:**
- Resolver (followed verbatim): planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`, executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. Designer not spawned (reviewed design). Codex probe rc 0.
- The operator's standing request was to spawn all roles with the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, which makes the Agent tool not a valid path for them, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool both rounds. No role failed to spawn.
- Controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` (914,431 tok) · executor `codex:gpt-6.2-sol` (run 1 ~75k tok, stopped on the controller's own directive defect; run 2 75,210 tok; round 2 104,364 tok) · evaluator Agent `sonnet` (r1 128,239 tok; r2 64,235 tok, fresh instance). judge-independence: cross-vendor. metered=$0.00.

**Directive (controller's):** S5f2 = activation, i.e. the first production caller in `operator-runner` mode, with its prerequisites, in priority order:
- M1: J01/J05.
- M2: the borrowed episode fd.
- M3: the activation-vs-GC exclusion.
- M4: the caller, its drain, the four process pins, J-OWN-UID, terminal `session revoke`, and N04/N12/N15 if they fit.
- Cap 1,400, with the 1,650 exception only for the complete activation unit. "A production caller without its four process pins and its drain is NOT a safe unit."
- Race budget: `cmd/ailang-worldd` ≤ 12 s, `host/daemon` ≤ 5 s.

**Planner** (~68 min, rc 0). Plan + JSON `4dd16433`.
- M1 73, M2 647, M3 1,292, and M4p (N04/N12/N15) at **1,400** cumulative.
- **Activation moves to S5f3** (Appendix C). The compiled partial prototype is 1,984 cumulative, and its 410-line core plus M1–M3 alone is 1,702, over 1,650.
- §1.4 premises found false: the upgrade path refuses a loaded companion; two prototype durable states were refused by all three attended remedies; the CLI GC override bypassed workspace binding; terminal revoke lacked episode exclusion.
- Focused race deltas: +3.28 s CLI, +1.12 s daemon.
- Controller round trip `diff -r` rc 0 for all four milestones.

**Executor:** run 1 applied M1 and stopped correctly. My directive demanded an `ACCEPT_OK` marker carried over from iteration 439's `accept.sh`; this plan's `accept.sh` signals by exit code. That is false-green rule (4): the gate list I typed was never baselined. I reset the worktree, corrected the directive, and re-ran. Run 2 delivered four clean milestones, with `accept.sh` exit 0 each time and snapshots `cmp`-equal to the stages. Controller commits: M1 `9094d9db`, M2 `1bd64507`, M3 `651077c2`, M4p `c4fb23f6`.

**Baseline instrument note:** the first base recording ran co-loaded with the planner, and `daemon-race`, `cmd-race` and `verify_go` hit Go's default 10-minute timeout. I discarded them and re-recorded `daemon-race` plus `host/worktree` and `host/store` plain with `-timeout 20m` (`base2/`). `cmd-race` and `verify_go` were left to CI.

**Gates** on `c4fb23f6` (no PATH shims):
- Clean legs: build, vet, Linux vet, test compile, inventories, `verify_ail`, GC probe, caller census (four start definitions, zero production callers) and lock census.
- `host/store` and `host/worktree` plain and race: 0 fails.
- `gofmt` red only on untouched `host/daemon/daemon.go` (red at base too).
- **`cmd-plain` added `TestOperatorStartCollisions` and `TestOperatorFilePublicationAdmission`.**
- The `daemon-race` drift (five tests) passes alone at head and at base: load.
- Named-mutant replay of all 102 specs on each milestone's own stage: **101 KILLED**. `D-LOCK-NO-NONBLOCK` SURVIVED and is a declared equivalent. The 70 whole-package comparisons were not run.

**Evaluator round 1** (Agent `sonnet`, ~70 min, own worktree): **FAIL 67** (23/14/16/8/6).
- **B1:** M2 changed the start/files test helpers to borrow the lock before the function under test. That made `TestOperatorStartCollisions/held` and `/missing_lock` and `TestOperatorFilePublicationAdmission/lock_held` red or dead. Controller-reproduced: they FAIL at `c4fb23f6` and PASS at `b5f41458`.
- What held: M2's verification, M3's non-blocking acquire, both lock orders, fail-safe skips, and start-path inertness.
- Non-blocking: N1 `J-RR-FORCE` survives; N2 `episode gc --credentials-db` for a non-default workspace skips all; N3 GC leaves persistent lock sidecars; N4 tests pin error wording.

**Round 2** (codex, test files only, 80 lines) → `c7c08e5b`.
- The three arms again drive the production helpers: a non-holder description, a sidecar unlinked after borrow, and another episode's description. Each kills a named `Verify` mutation.
- `TestRemoveRegisteredRefusesLockedOrDirty` kills `--force`.
- Controller gates: `cmd-plain` = base plus two load-flaked git-fixture tests, which pass alone. The changed cmd tests pass alone under `-race` (57.3 s).
- **Evaluator round 2** (fresh Agent `sonnet`, ~29 min): **PASS 77** (23/25/16/8/5), 0 blocking. B1, N1 and N6 CLOSED; N2 and N3 accepted; its own five mutants were each killed.

**Gate 3b:**
- PR #685 CI on `c7c08e5b` was 3/3 at attempt 1. Race: `cmd/ailang-worldd` 273.2 s, `host/daemon` 360.3 s.
- `origin/dev` had moved to `91d1cabf` (attended #683/#684, no overlap). `MERGEABLE CLEAN`; merged `--match-head-commit` → `150d0d96`.
- Merge CI (run 45852708959): **3/3 at attempt 1**. Race: `cmd/ailang-worldd` 351.0 s, `host/daemon` 409.3 s. **LANDED.**

**Found:**
- The sandboxed planner could not run whole `cmd/ailang-worldd` (socket denials), and its 70 "whole comparisons" were too slow for the controller to replay. The only thing that caught a regression of existing tests was the controller's whole-package fail-set comparison. Keep it in every gate sweep.
- GC now creates a persistent per-episode lock sidecar on every installation (N3).
- This is the third consecutive sprint to defer the caller: S5f → S5f2 → S5f3.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4: S1–S5f2 landed.
- Every activation prerequisite the S5f record listed except the drain, recovery matrix, revoke exclusion and J-OWN-UID is now in.
- The GC path is exclusion-safe against a future runner.
- Still dormant: no production caller.

**Ruled out:**
- A third executor round for N2/N3: both are accepted, documented behaviour, carried as S5f3 notes.
- Whole-package replay of the 70 daemon/cmd mutants: at ~5–10 min each it would take hours. The named replay plus two independent judges' own mutants covered the diff.
- Treating the five daemon-race additions as regressions: all pass alone at head and at base.
- Dropping M4p to stay under the cap for the round-2 fix: M4p was judged and green, and the 76-line overage is a test-only repair the judge accepted.

**Next:** V4 **S5f3 — activation**. The first production caller in `operator-runner` mode carries:
- the attended paired drain and rollback, and the reconcile/disposition matrix (plan Appendix C);
- signed-executable compatibility for starts signed before `launch_binary_sha256`;
- terminal `session revoke` exclusion and J-OWN-UID;
- the four process pins;
- judge N2 (CLI `--credentials-db` scope) and N3 (lock-sidecar lifecycle) as design notes.

The judge measured about 584 lines over this head, so it fits one sprint. Its directive must report added `cmd/ailang-worldd` race seconds against the 480 s bound (D-WORLD-121 still open).

**Gate 5 bookkeeping:**
- Rotation not due (#635 opened 2026-11-23; next 2026-11-30 07:00 local). Weekly external-issue sweep not due.
- Idle fingerprint NOT recorded (this fire picked and landed).
- The last 3 landings (440, 439, 438) move no clause. No clause is UNMET, so there is no DRIFT line.

## 441 — 2026-11-26 — row 243 V4 sprint 5f3 LANDED (PR #687, merge `a50b0d72`): the last dormant prerequisites for the first production caller — terminal `session revoke` exclusion with J-OWN-UID, the seven durable-window dispositions with pre-digest signed-start compatibility, and the attended paired upgrade/drain/rollback (a live change to `service upgrade`); outcome B ends the deferral chain with a measured schedule: the caller is the single remaining sprint S5f4 (917 lines); 1,527 lines; judge sonnet round 1 FAIL 71, round 2 PASS 83 [PRODUCT]

**Pick:** row 243 V4 sprint 5f3, the Next that record 440 named.
- **D-WORLD-121** (row 267 first?) is still OPEN. Its default B applied, so the groomed order stood.
- **Re-measured at pick** (`origin/dev` `2f573488`): no S5f3 plan, branch, PR or worktree existed. Four start-path declarations and zero callers. Zero process-pin test names, with positive control `operator_upgrade_test.go:13`.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. Row 243 serves D-WORLD-94.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent; 0 allowlisted directives on #635 (21 comments, LEGACY watermark); step 6a: 0 crash and 0 transcript notices (control 107:4); `mission-world` inbox 0 unread.

**Gate 1:** local `dev` was 9 behind `origin/dev`, so the record was read from origin. Base `2f573488…@2026-11-26T16:26:44Z`. Skill drift: resolved symlink and pin copy byte-identical to ailang `origin/dev` on all 14 files. Dev CI at `2f573488` was in progress at Gate 1; parent `150d0d96` 3/3 green.

**Routing evidence:**
- Resolver (followed verbatim): planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`, executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. Designer not spawned (reviewed design). Codex probe rc 0.
- The operator's standing request was to spawn every role with the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, which makes the Agent tool not a valid path for them, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool both rounds, and was resumed by name for a round-3 addendum. No role failed to spawn.
- Controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` (599,391 tok) · executor `codex:gpt-6.2-sol` (run 1 73,830 tok; round 2 157,191 tok; round 3 68,031 tok) · evaluator Agent `sonnet` (r1 149,830 tok; r2 fresh instance 63,389 tok; r3 addendum 66,062 tok). judge-independence: cross-vendor. metered=$0.00.

**Directive (controller's):** S5f3 = activation, but this time the plan had to END the deferral. Either (A) the complete safe unit lands within 1,650, or (B), only if the measured unit exceeds 1,650, the dormant prerequisites land in a fixed priority order with a measured schedule whose last sprint is the caller and fits ≤ 1,400. Priority: (1) terminal revoke exclusion + J-OWN-UID, (2) the durable-window matrix + pre-digest compatibility, (3) the paired drain/upgrade, (4) the caller. It also required a §5 table for every modified existing test (the iteration-440 B1 lesson). Race budget: `cmd/ailang-worldd` ≤ 12 s, `host/daemon` ≤ 5 s.

**Planner** (~78 min, rc 0). Plan + JSON `ce74776b`.
- **Outcome B.** The compiled activation prototype `st-M4` measured 2,302 cumulative, over 1,650.
- S5f3 = M1 289, M2 686, M3 1,385 cumulative. Appendix C: S5f4 = the caller, 917 on M3.
- Race: S5f3 +3.88 s CLI, +0 s daemon. S5f4 +10.96 s CLI.
- 65/65 diff-anchored and 3/3 carried mutants killed. The only existing test edited was `TestOperatorServiceUpgrade` (one added arm).
- Controller round trip `diff -r` rc 0 for M1, M2 and M3.

**Executor:**
- Run 1 applied M1 and M2 with `ACCEPT_OK`, then stopped correctly when M3's in-sandbox acceptance went red on `TestOperatorServiceStartup/gate/*` (`context deadline exceeded`).
- Outside the sandbox: that test passed `-count=3` at base and at head, and `accept.sh M3 fast` printed `ACCEPT_OK` (60 PASS). So the sandbox invented the red (false-green 3). I took the M3 snapshot with the plan's own `snapshot.sh` (18/18, cmp-equal to the stage).
- `commit_ms.sh` attempt 1 refused M1 on the existing `TestSessionRevokeByEpisode`: its setup mint hit a deadline at 6.15 s. `-count=5` passed at base (0.10–3.53 s) and at M1, so that was load. The retry committed M1 `7b7acdf6`, M2 `b56285dc` and M3 `211524ae` (NUMSTAT 289 → 686 → 1,385, exactly the plan's).

**Baseline instrument note:** base `daemon-race` timed out at 20 minutes twice (co-loaded with the planner, then alone after it). There was no valid local daemon base, and CI arbitrated it. The sprint has no `host/daemon` diff.

**Gates** on `211524ae` (no PATH shims):
- Clean legs: build, vet, Linux vet, test compile, five inventories, `verify_ail`, GC probe, caller census (zero non-declaration hits) and `accept.sh M3 race`.
- `host/store` and `host/authority` plain and race: 0 fails.
- **`cmd-plain` added `TestSessionRootBudgets`**, plus four git-fixture tests that pass alone (load).
- `host/verifygate` was not in the sweep.

**Evaluator round 1** (Agent `sonnet`, ~87 min, own worktree): **FAIL 71** (22/15/17/8/9).
- **B1:** M1 renamed the revoke deadline root, so the existing source guard `TestSessionRootBudgets` went red deterministically. Controller-reproduced: PASS at base, FAIL at head. The plan's §1.2 had claimed the root "stays".
- Non-blocking:
  - a refused upgrade left a loaded companion stopped, silently;
  - `service runner stop|uninstall` refuses without a service record;
  - the process census matches on name only;
  - 8 survivors on the live upgrade path and 2 whole-store survivors.
- 8 of 8 planner kills re-confirmed.

**Round 2** (codex, 169 lines, 37 of them production) → `81789324`.
- `runSessionRevoke` names its root `revokeCtx` again; the guard is unchanged.
- `upgradeFailureNext` appends the `service runner start` remedy when a previously loaded companion is left stopped.
- New tests kill six of the judge's exact edits: J-ROLLBACK-SCHEMA, J-RESTART-LOADED, J-PROMPT-HASHES, J-POST-CENSUS, J-DISPOSE-OWNER and J-RECOVERY-SINGLE-STEP.
- Controller round-2 gates: every leg green. The `cmd-plain` set equals the base count, and the one swap (`TestOperatorWorktreeWindow`) passes alone at base and head (7.66 / 7.67 s).
- **Evaluator round 2** (fresh Agent `sonnet`, ~9 min): **PASS 83** (27/25/18/8/5), 0 blocking. B1 and N1 CLOSED: the guard re-detects the round-1 form. All six kills reproduced. Its O-DROP-LOADED survives.

**Round 3** (CI-found):
- PR #687 CI on `81789324` was red in both Go jobs on one test: `host/verifygate TestSubprocessSinkGate`. M3's `operator_pair_upgrade_test.go:81` used a bare `bytes.Buffer` as a subprocess stderr sink. Locally PASS at base, FAIL at head.
- Codex fix, test-only, 2 lines (`syncBuffer`) → `ed135376`, 1,527 lines.
- The round-2 judge, resumed by name, confirmed the diff and the gate. PASS 83 stands.

**Gate 3b:**
- PR #687 on `ed135376`: attempt 1 red only on the race job's 480 s bound (`host/daemon` 480.134 s, no diff; `cmd/ailang-worldd` 478.231 s). Attempt 2 was 3/3 (275.1 s / 358.2 s).
- `MERGEABLE CLEAN`; merged `--match-head-commit` → `a50b0d72`.
- Merge CI attempt 1: red only on the race bound again (`host/daemon` 480.095 s, `panic: test timed out after 8m0s`; `cmd/ailang-worldd` 443.9 s). Attempt 2: **3/3** (`cmd/ailang-worldd` 273.9 s, `host/daemon` 358.8 s). **LANDED.**

**Found:**
- **Two reds in one sprint came from whole-repo gates my sweep did not run.** One was a whole-package `cmd` guard (B1); the other was a static `host/verifygate` scan over every test file. The planner and executor ran named selectors only, and my gate sweep covered touched packages only. Rule 3g says to derive the CI command list instead of remembering it. Next time, add `host/verifygate` (or the whole CI list) to the controller sweep.
- The race bound fired on both the PR head and the merge, each time on the untouched `host/daemon`. That makes six instances.
- Outcome B gave the first measured end to the deferral chain: S5f4 is the caller, at 917 lines.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4: S1–S5f3 landed.
- Every activation prerequisite is now in.
- The caller is planned and measured as one sprint (S5f4).
- Still dormant: no production caller.

**Ruled out:**
- Fixing the four remaining judge survivors (J-FROM-BINARY, J-BUDGET-EXPIRED, J-RUNNER-STOP-CANON, J-REVOKE-MISSINGSTAT) in round 2. They would have kept growing a sprint already over the cap; they are carried to S5f4.
- Treating `TestOperatorServiceStartup`, `TestSessionRevokeByEpisode`, `TestOperatorWorktreeWindow` or the daemon-race drift as regressions. Each passes alone at base and head, and none has a diff on its path.
- Editing the `TestSessionRootBudgets` guard to match: the production root was restored instead.

**Next:** V4 **S5f4 — activation, the first production caller**:
- `runOperatorRunner` takes one confirmed start per tick through `operator_preparation.go`, ending at prepared-awaiting-S6;
- restart adoption and the attended gap remedies;
- `TestOperatorFirstManagedEpisodeProcess` and `TestOperatorCurrentOwnerProcessRecovery`.

The planner must re-measure `world-iter441/plan-scratch/M4.patch` on `a50b0d72` first. Its gates must include whole `cmd/ailang-worldd` and `host/verifygate`, and the added CLI race (~11 s) must be reported against the bound. **Row 267 first** if Gate 1 finds `dev` red: under D-WORLD-121's default B, a red tip triggers it.

**Gate 5 bookkeeping:**
- Rotation not due (#635 opened 2026-11-23; next 2026-11-30 07:00 local). Weekly external-issue sweep not due.
- Idle fingerprint NOT recorded (this fire picked and landed).
- The last 3 landings (441, 440, 439) move no clause. No clause is UNMET, so there is no DRIFT line.

## 442 — 2026-11-27 — row 243 V4 sprint 5f4 LANDED (PR #689, merge `c3504c56`): ACTIVATION — the first production caller of the operator start path: the installed `operator-runner` now visits at most one confirmed start per bounded tick through `operator_preparation.go` (kernel lock → episode lock → candidate re-read → lifecycle exclusion across stop check and claim → worktree reservation + Git readback → atomic start/session/mint → file publication) and stops at durable prepared-awaiting-S6, with read-only restart adoption of the seven durable windows, the attended `service runner reconcile-start` remedy and the partial-files orphan revoke; the deferral chain is closed; 1,617 lines; judge sonnet round 1 FAIL 68, round 2 PASS 85 [PRODUCT]

**Pick:** row 243 V4 sprint 5f4, the Next that record 441 named.
- **D-WORLD-121** (row 267 first?) is still OPEN. Its default B applied: dev's tip `ad1a482c` finished 3/3 green at attempt 1, so the red-tip trigger did not fire.
- **Re-measured at pick** (`origin/dev` `ad1a482c`): no S5f4 plan, branch, PR or worktree existed. Four start-path declarations and zero callers. Iteration 441's `M4.patch` applied to a fresh export except 1 of 1 hunk in `host/store/operator_start_recovery_test.go`.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. Row 243 serves D-WORLD-94.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent; 0 allowlisted directives on #635 (22 comments, LEGACY watermark); step 6a: 0 crash and 0 transcript notices (control 107:4); `mission-world` inbox 0 unread.

**Gate 1:** local `dev` was 11 behind `origin/dev`, so the record was read from origin. Base `ad1a482c…@2026-11-26T22:07:18Z`. Skill drift: resolved symlink and pin copy byte-identical to ailang `origin/dev` on all 14 files. Dev CI at `ad1a482c` 3/3 green at attempt 1.

**Routing evidence:**
- Resolver (followed verbatim): planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`, executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. Designer not spawned (reviewed design). Codex probe rc 0.
- The operator's standing request was to spawn every role with the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, which makes the Agent tool not a valid path for them, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool: round 1, a fresh round-2 instance, and that instance resumed by name for a round-3 addendum. No role failed to spawn.
- Controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` (609,798 tok) · executor `codex:gpt-6.2-sol` (run 1 70,401 tok; round 2 231,842 tok; round 3 tok: not captured) · evaluator Agent `sonnet` (r1 91,556 tok; r2 fresh instance 74,419 tok; r3 addendum 83,213 tok). judge-independence: cross-vendor. metered=$0.00.

**Directive (controller's):** the caller lands in S5f4. (A) the complete unit within 1,400 (safe-unit exception to 1,650); if the rebased unit measured over 1,650, only the attended remedies could move to a follow-up, never the caller. It carried judge-441's notes to decide, required a §5 table for every edited existing test, a §1.2 list of every whole-repo guard the diff touches, whole `host/verifygate` on every stage, and whole `cmd/ailang-worldd` by fail set. Race budget: `cmd/ailang-worldd` ≤ 12 s, `host/daemon` ≤ 5 s.

**Planner** (~84 min, rc 0). Plan + JSON `48b4a9ec`.
- **Outcome A**, one milestone: the rebased prototype compiled at 917; M1 measured **1,391**, including both attended remedies. Zero activation lines deferred.
- 136 diff-anchored kills + 1 equivalent (`D-OWNED-LIMIT`); all five carried judge-441 ids killed by named tests.
- §1.4: the prototype read a catalogue generation the live loop never fills, so M1 re-reads the durable heartbeat.
- Race: lowest focused sample 12.73 s, 0.73 s over budget, with samples to 58 s under load. Daemon +0.
- Controller round trip `diff -r` rc 0 for `cmd`, `host`, `docs`.

**Executor:** codex applied M1 cleanly, `ACCEPT_OK` (125 PASS), snapshot 14/0/14 cmp-equal to the stage.
- `commit_ms.sh` attempt 1 REFUSED: the NEW `TestOperatorFirstManagedEpisodeProcess` failed at 24.99 s (`production tick failed: 0 operator start blocked`) beside existing git-fixture 30 s timeouts. Alone it passed `-count=3` (3.3–6.1 s). The retry committed **M1 `1602bc5b`**. I recorded it as a candidate load-sensitivity for the judge rather than retrying past it.

**Baseline instrument note:** base `cmd-plain` and `daemon-race` at `-timeout 20m` both timed out under planner co-load (the third iteration running). A second base `cmd-plain` at `-timeout 45m` completed (696 s, 13 fails) and was the comparator.

**Gates** on `1602bc5b` (no PATH shims): gofmt, build, vet, Linux vet, test compile, `verify_ail`, caller census (four call sites in `operator_preparation.go`, one entry in `operator_runner.go`), `host/store` and `host/verbs` plain/race all clean; whole `cmd/ailang-worldd` 0 new fails against base; `accept.sh M1 race` red only on existing `TestOperatorBorrowedWorktreeGitProcess/during_git` (load).

**Evaluator round 1** (Agent `sonnet`, ~65 min, own worktree): **FAIL 68** (25/13/16/8/6).
- **B1:** the new test ran the real loop under a real `budgetContext(22 * time.Second)`. With `GOMAXPROCS=1 -race` and 32 busy loops it failed at 43.70 s with the controller's exact message. A new test must not be load-sensitive.
- Non-blocking survivors: J08 (post-prompt `before != after` in `reconcileOperatorStart`) and J09 (companion-unloaded check), both past the broad selector; J04, J10, J19 past the five new tests; J18 killed only by existing load-sensitive tests.
- No double-effect hole across the seven windows; lock order holds; nothing of S6 reachable; 11 sampled planner ids re-confirmed.

**Round 2** (codex, 250 lines over 15 files) → `c1f848de`.
- The tick budget is the named constant `operatorPreparationBudget` (22 s). A test-only `serviceEnv.operatorBudget` (zero in production) raises the tick, its child budgets and the per-git cap together, via a context key and a new exported `host/worktree.WithCommandTimeout`.
- New pins kill J04/J19 (`TestOperatorStartMintRecoveryRemedies`), J08/J09 (`TestOperatorAttendedStartDisposition`), J10 (`TestOperatorFirstManagedEpisodeProcess`) and J18 (`TestOperatorPreparationRechecksHeartbeatAfterWorktree`).
- Controller round-2 gates: every leg rc 0 except `accept-race` (existing `TestOperatorTerminalRevokeExclusion/durable_owner`, a 4 s mint-fixture deadline under load); whole `cmd/ailang-worldd` 0 new; `host/worktree` 0 fails.
- **Evaluator round 2** (fresh Agent `sonnet`, ~37 min): **PASS 85** (28/25/18/8/6), 0 blocking. B1 CLOSED: the contended reproduction passed 79.24 / 76.59 / 28.88 s. All six ids killed.
- Its non-blocking notes: the production budgets are pinned only by constant equality (its J21, 22 s → 1 s, and J22, +1 h on the zero-override path, both survive); `WithCommandTimeout` is an unclamped exported seam with no production caller; one override value replaces every child budget; 1,601 lines is over the 1,400 cap.

**Round 3** (CI-found):
- PR #689 CI on `c1f848de` was red in both Go jobs on ubuntu-24.04, on the five new activation tests, each under a second: `private session directory: path writable by others`. `runnerPath` walks ancestors up to the injected home and refuses `perm & 0022`. The fixture's sessions directory and fake agent sat outside the runner home, so on Linux the walk reached `/tmp` (1777); macOS's private temp root hid it.
- Reproduced on macOS with `TMPDIR` under `/private/tmp` (1777): both messages; PASS without it.
- Codex, test-only, 16 lines: the shared start-rig fixture creates the agent directory and sessions under the runner home → `f250e9f8`, 1,617 lines. The round-2 judge, resumed by name, re-read the diff (no assertion weakened, no refusal-proving test moved), re-ran the seven tests with and without the override and re-killed J08 and J18: PASS 85 stands.

**Gate 3b:**
- PR #689 on `f250e9f8`: **3/3 at attempt 1** (race `cmd/ailang-worldd` 283.984 s, `host/daemon` 358.156 s). `MERGEABLE CLEAN`; merged `--match-head-commit` → `c3504c56`.
- Merge `c3504c56` CI: **3/3 at attempt 1** (run 45931571443; race `cmd/ailang-worldd` 374.780 s, `host/daemon` 421.681 s — a slower runner, under the 480 s bound). **LANDED.**

**Found:**
- **Two of three reds this sprint came from wall-clock or platform assumptions in NEW tests, not from the code.** The 22 s real tick budget made the first activation test load-sensitive; macOS's private temp root hid a Linux-only refusal. My local gates cannot see the second at all; a `TMPDIR` under a 1777 parent reproduces it on macOS in under a second. That reproduction belongs in the controller sweep for any test that drives `runnerPath`.
- The race bound did NOT fire this landing (PR race 3/3 at attempt 1); `cmd/ailang-worldd` rose about 9 s against S5f3's normal-runner PR reading (275.1 → 284.0 s).
- The deferral chain is closed: the runner prepares an approved start on its own and stops at prepared-awaiting-S6.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4: S1–S5f4 landed. The installed runner now prepares a confirmed start (worktree, session credential, private files) and stops at prepared-awaiting-S6. Still unbuilt: the agent launch (S6) and the browser route (S7).

**Ruled out:**
- Retrying the first commit attempt's red past the judge: the failing test was NEW, so "load" was a finding against the test, not a flake to wave through.
- Changing `runnerPath` or any production permission check for the Linux red: the refusal is correct; the fixture was wrong.
- Pinning the production budgets behaviourally (judge-442 J21/J22) inside round 3: carried as a note, below.

**Next:** V4 **S6 — launch**: the agent spawn reservation, the launch receipt and launch recovery from prepared-awaiting-S6, per reviewed design §8 (reviewed 890 raw / 1,202 calibrated). Carry judge-442's notes: behavioural pins for the production tick/heartbeat/reconcile budgets (J21/J22 survive), clamp or narrow `worktree.WithCommandTimeout`, and the stuck-owned-action tick alternation. Gates must include a `TMPDIR`-under-1777 run of every new test that drives `runnerPath`, whole `cmd/ailang-worldd` and `host/verifygate`. **Row 267 first** if Gate 1 finds `dev` red (D-WORLD-121 default B).

**Gate 5 bookkeeping:**
- Rotation not due (#635 opened 2026-11-23; next 2026-11-30 07:00 local). Weekly external-issue sweep not due.
- Idle fingerprint NOT recorded (this fire picked and landed).
- Harness share over the last 20 log headlines: 0/20 tagged HARNESS (20 tagged).
- The last 3 landings (442, 441, 440) move no clause. No clause is UNMET, so there is no DRIFT line.

## 443 — 2026-11-27 — row 267 LANDED (PR #691, merge `6447e776`): the CI race leg's bounds are derived from the measured slow runners — per-package 900 s (was 8m), start allowance 995 s, an ordering guard (leg ≥ per-package + Go's 60 s backup kill + allowance = 1955 s), leg 2000 s, step 40 min — and the leg wrapper names what it kills and kills the whole process group; arms R1–R7 and `TestRaceBoundsAreOrdered`; 379 lines; judge sonnet round 1 FAIL 74, round 2 FAIL 77, round 3 PASS 79 [HARNESS]

**Pick:** row 267, not the record-442 Next (row 243 V4 S6).
- Dev's tip `6420426e` (the docs-only record merge #690) went red at attempt 1 on the race job's 480 s per-package bound: `cmd/ailang-worldd` 480.085 s and `host/daemon` 480.072 s, each `panic: test timed out after 8m0s` (run 45936239736). The attempt-2 re-run was green.
- **D-WORLD-121** is still OPEN. Its default B says row 267 runs when Gate 1 finds `dev`'s tip red, under the standing red-dev rule, and that happened. This mission owns the repo.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. Row 267 is clause-2 hygiene: World's own CI, not the fleet's loop harness.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (25 comments), read against both watermarks; the older one governs.
- Step 6a rc 0: 0 crash notices (control 107:4) and 1 transcript-scan notice, for fire `world-1795730668-41608` with 2 key/file hits. The key names are only in the private controlplane notice.
- `mission-world` inbound inbox: 0 unread.

**Gate 1:** local `dev` was 26 behind and was fast-forwarded (untracked files only). Base `6420426e…@2026-11-27T04:01:52Z`. Skill drift: both copies byte-identical to ailang `origin/dev` on 14/14 files.

**Routing evidence:**
- The resolver was followed verbatim: designer `recipe claude:claude-opus-5-5 declared:provider-pin`, planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`, executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. Probes: claude-sub rc 0, codex rc 0.
- The operator's standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the designer, planner and executor, so they ran as `claude-sub -p` and `codex exec` recipes. The REQUIRED judge ran on the Agent tool: round 1, a fresh round-2 instance, and that instance resumed by name for round 3. No role failed to spawn.
- Token use:
  - Controller `claude-opus-5-5` (session; tok: not reported).
  - Designer `claude:claude-opus-5-5`: r0 64,345 output tokens, ~3.0M cache-read; r1 20,352 output.
  - Planner `codex:gpt-6.2-sol`: 398,347 tok.
  - Executor `codex:gpt-6.2-sol`: 55,613, then 85,755 (round 2a), 76,961 (2b) and 80,169 (2c).
  - Evaluator Agent `sonnet`: r1 96,298 tok; r2 fresh instance 58,002; r3 resumed, 73,942 cumulative.
- judge-independence: cross-vendor. Metered spend: quorum r1 $0.34 and r2 $0.40, so $0.74 against the $5 cap.

**Evidence:** `race_table.txt` lists one row per race-job attempt over the last 40 CI runs: 51 complete attempts, 18 of which hit the 480 s cap, all on slow runners. The runner speed index k reaches 1.585.

**Design** (`w-daemon-race-package-timeout-headroom.md`). The designer's first launch failed in 1 s because `--add-dir` is variadic and swallowed the prompt; the fix was `--`.
- r0 `8256a83e`: option A, a fixed larger per-package bound with strict layer ordering.
- Quorum r1 (gemini-4-carbon, oc-glm-5-3, oc-kimi-k3) BLOCKED 3/3. Before routing the revision I measured C1–C4:
  - C1: the readers of `verify_go.sh`.
  - C2: the plain leg passes no `-timeout`.
  - C3: `ps` does not truncate a 146-character argv under a pipe on darwin.
  - C4: the start allowance.
- r1 `4c76f7c0`.
- Quorum r2: glm PASS, kimi REJECT (the censored `host/daemon` slow tail; fix A 995, L 2000), astra REJECT (an unbounded `ps` before the kill). Both gave concrete fixes and neither disputed the direction, so r2 `c50264d6` is the controller's application of their verbatim fixes under the narrow-refinement carve-out.
- **FLAG:** round 2 seated astra in place of round 1's gemini, because I passed a four-model `--reviewers` pool. The rule is the same three seats every round.

**Planner** (~60 min, rc 0). Plan + JSON `915ba9c0`.
- One milestone, 351 lines, 24 named kills, 0 observed survivors.
- Daemon per-k falls with k across the uncapped mid-class runs (Pearson −0.583), so the r2 values are conservative.
- R6 was UNINFORMATIVE under the sandbox (real `ps` denied).
- Controller round trip `diff -r` rc 0 on all four directories.

**Executor:** codex applied the patch verbatim; snapshot 6/0/8, cmp-equal to the stage.
- `commit_ms.sh` → **M1 `234ac3f6`**. The commit-time test ran outside the sandbox: `PASS 7/7 arms` and whole `host/verifygate` ok (556.7 s).
- Controller gates (outside the sandbox):
  - `accept.sh` `ACCEPT_OK`.
  - `verifygate`/`pins`: no new failures.
  - Whole-repo plain: 37 fails against base 49. The 11 "new" failures are all in packages M1 does not touch and that read none of its files. Alone, 10 of 11 pass; `TestOperatorFilesReconcile` (charter load list) fails alone too.
- PR CI on `234ac3f6`: 3/3 at attempt 1.

**Judge round 1** (~20 min): **FAIL 74**.
- **B1:** R6 is load-flaky, 3/14 under a concurrent `go test` (`grandchild PID control missing`). I reproduced it at 2/10 with 12 spinners.
- Non-blocking survivors: G5 (SIGKILL→SIGTERM), G14 (`|| true` on the arms step), G21 (a doubled wait); the X07/X08 ledger rows are mis-attributed.
- The numbers re-derive from the raw logs.
- **The judge SIGKILLed PIDs 96794/96825.** They were the divergence watchdog and the rig-lock heartbeat subshells of an unrelated GPU finetune run (`ailang/tools/finetune/pilot5_run.sh`, parent 340), and it took them for its own leaks. Training (96824) kept running. I restored both loops verbatim from `pilot5_run.sh:47–50` and `:176`, detached, so the GPU rig lock keeps its heartbeat (the steal threshold is 6 h). The round-2 and round-3 directives forbid killing any process the judge did not start.

**Round 2:** codex, test-only, in a separate worktree so my running gates were not disturbed.
- 2a, readiness + 10 s bound + pins: G5/G14/G21 killed, but contention failed 2/20 (`probe never signaled readiness`). Measured: a freshly written script costs 0.191 s median to exec under load, against 0.006 s for inline `sh -c`.
- 2b, inline probe: 1/40. The fresh judge r2 gave **FAIL 77** (2/32).
- 2c: retry ONLY an attempt that never became ready (≤ 3, each logged), with every product assertion failing at once. Results: 0/40 with 0 retries; `notready` fails after 3; 72 lines.
- Committed → **`b2b44792`**, 379 lines in total.

**Judge round 3** (resumed): **PASS 79** (31/18/18/12), 0 blocking.
- 1 failure in 37 loaded runs, and it was not the readiness race: R6's outer wall window overran at load ~31 (26 s against < 20 s).
- The retry cannot mask a defect: G5, G21, N3 and N8 each fail on a ready attempt with no retry.

**Gate 3b:**
- PR #691 on `b2b44792`: **3/3 at attempt 1**. The race log shows `── legs: race (race bounds: per-package 900s, leg 2000s)`, `PASS 7/7 arms` (R6 passing with Linux procps `ps`, which is AC7), and `-race -timeout 900s (leg bound 2000s)`. `MERGEABLE CLEAN`; merged `--match-head-commit` → `6447e776`.
- Merge `6447e776` CI: **3/3 at attempt 1** (run 45963259258). The runner was slow-class (`host/store` 86.649 s): `cmd/ailang-worldd` 422.919 s, `host/daemon` 452.341 s, `host/verifygate` 393.993 s, with `PASS 7/7 arms`. That is AC8 observation 1/10, green, though no package passed 480 s this time. **LANDED.**

**Found:**
- **A judge that runs contention loops kills by pattern unless told not to,** and on a shared rig the pattern matched someone else's job. The fix is one line in the directive (kill only PIDs you started). It is now in this iteration's round-2/3 directives and in the Gate 5 process fix.
- **Two of the first fix's three instruments were wrong in the same direction:** a fixed wall bound and a freshly written probe file both depended on the rig's speed. Only a precondition-aware arm was load-independent.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 267 is landed: the race job no longer pays a re-run on the slow-runner class (AC8, the first 10 post-merge attempts, stays observational).

**Ruled out:**
- Retrying the race leg or dropping packages from `-race` (design constraint 1).
- An in-run calibration bound (design §3 B): `host/store` finishes too late and does not order the slow tail.
- A fixed larger R6 bound alone, which still failed 1/40 at 10 s (2b).

**Next:** row 243 **V4 S6 — launch** (spawn reservation, launch receipt, launch recovery from prepared-awaiting-S6; design §8), carrying judge-442's notes (J21/J22 budget pins, the `worktree.WithCommandTimeout` clamp). Carry the judge-443 residual: compare R6/R7 against the wrapper's own reported elapsed time rather than the arm's outer clock (a test-only follow-up, logged here rather than filed as a row, per D-WORLD-109 (2)).

**Gate 5 bookkeeping:** Rotation not due (#635 opened 2026-11-23; next 2026-11-30 07:00 local). Weekly external-issue sweep not due. Idle fingerprint NOT recorded (this fire picked and landed). Harness share over the last 20 log headlines: 1/20 tagged HARNESS (20 tagged), this iteration's row 267 (World's own CI; picked under the red-dev rule, not loop-harness work). The last 3 landings (443, 442, 441) move no clause; no clause is UNMET, so there is no DRIFT line. One process fix (charter Repo Profile: roles kill only PIDs they started); no skill edit (one instance).

## 444 — 2026-11-27 — row 243 V4 sprint 6 LANDED (PR #695, merge `00b4ec55`): LAUNCH — the installed operator runner resumes a durable prepared-awaiting-S6 start under the episode lock, reserves the launch while holding lifecycle exclusion, rechecks session, approver, signed binary and launch dir at dispatch, and runs one supervised confined headless agent with a birth-identity process receipt, a bounded cap and scrubbed history; the worker spawn is `host/agentrun.StartWorker` with a scrubbed env; 1,888 lines; judge sonnet round 1 PASS 73, round 2 PASS 80 [PRODUCT]

**Pick:** row 243 V4 S6, the record-443 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** 1 OPEN, D-WORLD-121, moot since row 267 landed (the loop cannot resolve it).
- **Design:** V4 r1 is reviewed (quorum r2 PROCEED 3/3, no absent seat).
- **Prior attempts:** no S6 commit, PR or orphan worktree existed.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (26 comments) and #574 (44 comments).
- Step 6a at the default `--gh-timeout 5` returned rc 2 (`gh timed out after 5s`; a direct read took 1.2 s), which is an instrument failure, not a verdict. Re-run at 30 s: rc 0.
- That re-run found 0 crash notices (control 107:4) and 1 transcript-scan notice, fire `world-1795730668-41608`, 2 hits. The key names are only in the private controlplane notice.

**Gate 1:** local `dev` == `origin/dev` == `b2b0ebab`. Skill drift: 14/14 byte-identical, and the positive control fires. Dev CI on `b2b0ebab` was 3/3.

**Routing evidence:**
- The resolver was followed verbatim:
  - planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`;
  - executor `recipe codex:gpt-6.2-sol declared:provider-pin`;
  - evaluator `agent-tool sonnet declared:alias-pin`;
  - no designer.
- Codex probe rc 0.
- The operator's standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool: round 1, then resumed by name for round 2. No role failed to spawn.
- Token use:
  - Controller `claude-opus-5-5` (session; tok: not reported).
  - Planner `codex:gpt-6.2-sol`: 656,730 tok.
  - Executor `codex:gpt-6.2-sol`: 76,995, then 155,961 (round 2).
  - Evaluator Agent `sonnet`: r1 161,452 tok; r2 resumed, 179,347 cumulative.
- judge-independence: cross-vendor. Metered: $0.00.

**Planner** (~87 min, rc 0). Plan + JSON `4b567e9a`.
- Outcome A: M1 512, M2 1,650. That is the safe-unit exception, exactly at its ceiling.
- Controller re-measure: cmd 1,054 + host 582 + docs 14 = 1,650.
- Round trip: `diff -r` rc 0 on both milestones.
- Planner ledger: 49 literal + 42 conditional + 8 carried kills, 0 named survivors. It reported 153 source anchors without a completed mutation result.
- **Ruled out by measurement:** the controller's directive cited an E3 raw path that no longer exists (`~/.ailang/state/world-iter429/e3.out`). The tracked reading is `design_docs/verification/world-iter429/readings.md`.

**Executor:** codex applied both patches verbatim.
- `ACCEPT_OK M1 fast` (29 PASS) and `ACCEPT_OK M2 fast` (40 PASS). Snapshots are 20/34 paths, cmp-equal to the planner stages.
- `commit_ms.sh` produced **M1 `6398a4a2`** and **M2 `808ce248`**. M2's commit gate ran whole `host/verifygate`: `ok` 510 s.

**Controller gates (outside the sandbox):**
- Clean: gofmt, build, vet, linux vet, test-compile, `verify_ail`.
- New tests with `TMPDIR` under a 1777 parent and at `-count=3`: 0 fails.
- store, verbs, worktree, agentrun, authority: 0 new against base.
- `accept.sh M2 race`: first run rc 1 on `TestOperatorStartOnce/worktree`, a git 30 s fixture deadline under load. Re-run: `ACCEPT_OK`.
- Whole `cmd/ailang-worldd` plain on M1/M2 had extra fails: `TestDemoSeedCommitFailures`, `TestDemoSeedPreflightRefusals`, `TestOperatorWorktreeWindow`, `TestOperatorFilePublicationAdmission`. All pass alone at head, so they are load.
- Local whole-package race legs truncated at 15 min for base and head alike; CI arbitrates.
- Whole-package mutants: 9 of the planner's 25 (the non-cmd ids) replayed, 9 KILLED.

**Judge round 1** (~57 min): **PASS 73** (25/17/16/8/7), 0 blocking.
- Launch safety holds: there is no second child, restart never adopts a live process, the pre-exec rechecks are present, and scrubbing was tested through real child output.
- Survivors:
  - T1: the real worker/supervisor path is never executed (J16, J17).
  - T2: J09 (signed-binary hash recheck), J10 (launch dir) and J22 (`Before` error).
  - T3: J25 (`Started` error leaves the group alive).
- I reproduced J09 (`if false && …`; launch selector `ok` 5.6 s) and T1 (0 test references, against production references at `operator_launch.go:212,215,268` and `main.go:396`).
- Reachability: `store.Credentials.ConfirmOperatorAction` has no non-test caller, so the launch is dormant until S7. On that basis I chose to land.

**Gate 3b, round 1:** PR #695 on `808ce248` was **RED** on both legs, on one test only: `host/broker TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential` ("14 files … but 13 have drivers").
- The worker re-exec `exec.Command` at `operator_launch.go:217` was undriven and set no `cmd.Env`, so the worker inherited the runner's whole environment.
- Dev `b2b0ebab` was 3/3 green, so the red belongs to this sprint.

**Round 2:** codex wrote 250 lines → **`b40e2f48`**.
- `agentrun.StartWorker` sets `cmd.Env = childenv.Scrubbed(os.Environ())` and Setpgid. `cmd/` now has 0 exec sites.
- `driveAgentrunWorker` was added to the guard's driver list.
- New tests:
  - `TestOperatorLaunchDispatchRechecks/{binary_digest,nonempty_directory}`;
  - `TestRunObservedBeforeRefusalPreventsStart`;
  - `TestRunObservedStartedRefusalKillsGroup`;
  - `TestStartWorkerEnvironmentAndFiles`.
- Controller re-run outside the sandbox: full guard `ok` 24.2 s.

**Judge round 2** (resumed): **PASS 80** (26/24/17/9/4), 0 blocking.
- All five pin mutants were re-run, and each fails its named test. The new tests take 0.00–0.01 s, with no wall-time dependence.
- Scope scored 4/10: round 2 took the sprint to **1,888**, past the 1,650 exception. **FLAG.**

**Gate 3b, round 2:**
- PR on `b40e2f48`: **3/3 at attempt 1** (run 45999595851). Race times: `cmd/ailang-worldd` 287.9 s, `host/daemon` 356.3 s, `host/verifygate` 325.5 s, `host/broker` 278.3 s.
- Merged `--match-head-commit` → **`00b4ec55`**.
- Merge CI: **3/3 at attempt 1** (run 46001578504; race `cmd/ailang-worldd` 291.0 s, `host/daemon` 358.6 s, `host/verifygate` 323.0 s, `host/broker` 275.5 s). **LANDED.**

**Found:**
- **Rule 3g, third consecutive instance:** a whole-repo guard outside the touched packages caught this sprint.
  - 441: `TestSessionRootBudgets` / `TestSubprocessSinkGate`.
  - 442: the Linux fixture.
  - 444: the `host/broker` AC10(a) guard.
  - My controller sweep ran only the packages the diff touched. A launch sprint adds an exec site, and the repo has a guard for exactly that.
- **The guard and the judge found the same hole independently.** The judge's T1 ("the worker path is never executed") and the CI red ("an undriven subprocess site") pointed at the same line, `operator_launch.go:217`.
- **My own instrument error:** a Python one-liner `open(a,"w").write(open(a).read()+…)` truncated `world-mission-status-archive.md` before reading it, which is an 874-line mass deletion. `git diff --stat` caught it before commit, and the file was restored from git. A shell heredoc with unquoted backticks also corrupted the first draft of the row-243 text.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4 now runs a start through to a supervised agent launch. It stays dormant until S7's confirmation routes.

**Ruled out:**
- Landing on judge r1 PASS 73 without round 2: CI made round 2 mandatory.
- Splitting round 2 into a separate PR: the red blocked the merge.
- Replaying the 16 `cmd/ailang-worldd` whole-package mutants locally: about 15 min each, so the judge sampled them by named selectors instead (8 killed).

**Next:** row 243 **V4 S7**: the inert request and guarded action confirmation routes, plus the status/Needs-you projection (design §8). It carries the judge-444 notes:
- `runOperatorLaunchWorker` and the supervisor cap (J17) are unexecuted by tests. Pin them in S7, before the path becomes reachable.
- J06.
- No attended settle verb for a stuck launch row (a worker death leaves the episode fenced).
- The agent child inherits lock fds 3/4.
- S7's gates add whole `host/broker`.

**Gate 5 bookkeeping:**
- Rotation is not due (#635 opened 2026-11-23; next 2026-11-30 07:00 local). The weekly external-issue sweep is not due.
- Harness share over the last 20 headlines: 1/20 HARNESS (row 267, iteration 443).
- The last 3 landings (444, 443, 442) move no clause, and no clause is UNMET, so there is no DRIFT line.
- One process fix: the charter guardrail "gate sweeps include whole `host/broker` when the diff adds an exec site". No skill edit.

## 445 — 2026-11-27 — row 243 V4 sprint 7 LANDED (PR #700, merge `6836c9a9`): INERT OPERATOR REQUESTS — outcome B, because the whole compiled S7 measured 1,892 lines (> 1,650). This sprint lands the launch-worker pins (J06/J17/J18, T1), the `review` outcome on `GET /surface/verb.json`, the inert `POST /surface/operator-actions` behind every `approvalRoute` guard, the escaped card, `status.json` and the Needs-you count. The confirm URL stays 404 until S7b (517 lines, compiled). 1,559 lines; judge sonnet round 1 FAIL 68 (B1), round 2 PASS 85 [PRODUCT]

**Pick:** row 243 V4 S7, the record-444 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** 0 OPEN. Attended groom #697 (`216c4c42`) resolved D-WORLD-121 as moot mid-iteration, and filed rows 272/273 "after row 243 V4".
- **Design:** V4 r1 is reviewed (quorum r2 PROCEED 3/3).
- **Prior attempts:** no S7 commit, branch, PR or orphan worktree existed.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (28 comments; LEGACY watermark).
- Step 6a rc 0: 0 crash notices (control 107:4).
- 2 transcript-scan notices in window: fire `world-1795730668-41608` (2 hits, already reported by 444) and fire `world-1795769251-75944` (1 hit, whole-file fallback). The key names are only in the private controlplane notice.

**Gate 1:**
- Local `dev` was 2 behind; `origin/dev` = `a83d40a6`, read from origin.
- Skill drift: 14/14 byte-identical.
- Dev CI on `a83d40a6` was in progress; parent `2b3ba7af` green.
- Only own-account PR: #617 (`ui/live-branch-heads`, attended, not this loop's).

**Routing evidence:**
- The resolver was followed verbatim:
  - planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`;
  - executor `recipe codex:gpt-6.2-sol declared:provider-pin`;
  - evaluator `agent-tool sonnet declared:alias-pin`;
  - no designer.
- Codex probe rc 0.
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool: round 1, then resumed by name for round 2. No role failed to spawn.
- Token use:
  - Controller `claude-opus-5-5` (session; tok: not reported).
  - Planner `codex:gpt-6.2-sol`: 995,656 tok.
  - Executor `codex:gpt-6.2-sol`: 73,587, then 177,288 (round 2).
  - Evaluator Agent `sonnet`: r1 150,245 tok; r2 resumed, 173,014 cumulative.
- judge-independence: cross-vendor. Metered: $0.00.

**Baseline** (controller, pristine `a83d40a6`, outside the sandbox, while the planner ran): store/authority/worktree/verbs 0 fails; verifygate 1; broker 4; cmd 17; daemon-race 16 (load-inflated).

**Planner** (~95 min, rc 0). Plan + JSON `d29214c3`.
- **Outcome B:** the complete compiled candidate measured 1,892 lines.
- M1 173: the real `runOperatorLaunchWorker` e2e with a fake child, the supervisor cap, the birth guards, and a QUICKSTART `uncertain` note.
- M2 1,226 (1,399 cumulative): the inert routes.
- S7b: the compiled M3, 517 lines, in Appendix P (not applied).
- Controller round trip: `diff -r` rc 0 for M1 and M2.
- Planner corrected the inherited `OperatorAction` read census (six → seven).

**Executor:** codex applied M1/M2 verbatim.
- `ACCEPT_OK M1/M2 fast`; snapshots 5/29 paths, cmp-equal to the stages.
- Planner `outside.sh` on st-M2 outside the sandbox: `ACCEPT_OK M2 outside` + `outside-race`.
- Commits: **M1 `80af7f36`**, **M2 `e27c93ef`**.

**Controller gates and two commit-gate reds:**
- **M2 attempt 1** refused on `TestOperatorAdmissionHTTP` (`context deadline exceeded` `:332`, 11.02 s). It passes 10/10 alone. I reproduced it 1/5 under `GOMAXPROCS=2 -race` beside whole `host/store` (`:357`), which makes it a load-sensitive NEW test. Routed to the judge as O2.
- **M2 attempt 2** refused on 4 guard fails absent from the base set. All are attributed, none to the diff:
  - verifygate `TestKnownPositiveDelegates` / `TestReleaseChangeNotice`: also red ALONE at base, and green at head with an isolated `AILANG_STATE_DIR`. **My wrapper (`commit-guards.sh`) did not isolate ailang state; the baseline did.**
  - broker `TestExecProtectedCheckTimeout`: red alone at base too.
  - broker `TestExecProtectedDetectsCreation`: 2/2 alone at head.
  - M2 was then committed on `accept M2 outside`.
- **Sweep on `e27c93ef`:** clean on gofmt, build, vet, linux vet, test-compile, `verify_ail`, the callers census and accept outside-race.
  - store/verbs/approval/authority/verifygate: 0 new.
  - broker: 1 new (`TestExecProtectedCheckTimeout`, base-red alone).
  - **`daemon-new-repeat` RED: `TestSurfaceVerbOutcomes`** (my selector `TestSurfaceVerb.*` caught it; the judge found it independently).

**Judge round 1** (~74 min): **FAIL 68** (22/14/17/8/7).
- **B1 BLOCKING:** M2's `operatorVerb` changed the public answers for plain `episode start w1` (terminal → `refused`, "--preset is required", though the CLI accepts a plain start) and for `episode finish`. That broke the EXISTING `TestSurfaceVerbOutcomes` + `verb-route.golden.json`; the plan never named the test. Reproduced first-party: `ok` at base, FAIL at head.
- O2 was diagnosed as the fixture sharing one 5 s writer context across 15 fsynced commits.
- Catalogue guards J11–J15 untested (survived).
- J29 (cap SIGTERM) and dedup J23/J24, J07/J08 survived.
- Reachability SOUND: request 0 → 1 (`handleOperatorRequest`); confirm/judge 0; claim runner-only; confirm URL 404.
- All 16 planner PENDING listener-bound mutants killed outside the sandbox.

**Round 2:** codex wrote 226 lines → **`eb762a2e`**.
- `operatorVerb` owns only the supported headless start and the legacy `never` tuples; everything else falls through to the old switch. The test and golden are unedited.
- The pending-cap fixture now does one write per row.
- New pins:
  - `TestOperatorReviewRefusesForgedCatalogue/{Store,Agent}`;
  - `TestOperatorLaunchWorker/catalogue/{BuildDigest,Agent,RemoteCredentials}`;
  - SIGTERM asserted;
  - `TestOperatorReplayConflicts/{Argv,Generation}`;
  - `TestOperatorAdmissionBoundaries/PendingProjection`.
- The executor reported 11/11 mutation drills killed.
- Controller gates outside the sandbox: all clean.
  - Daemon selector `-count=3` and `-race -count=2` rc 0.
  - F1 contention 5/5 PASS.
  - cmd new tests `-count=3` and 1777 rc 0; store 0 new; surfacepage/verbs rc 0.
  - Whole `host/daemon` plain: 2 not in the base set, `TestA2AInvokeDeadlineClosesSocket` and `TestRegistryPhaseHasItsOwnClock`. Both pass 3/3 alone at head AND at base, so they are load.

**Judge round 2** (resumed): **PASS 85** (28/26/18/8/5), 0 blocking.
- B1, O2, finding 2 and J29 CLOSED. The judge's own edits for J11–J15, J29, J23, J24, J07 and J08 were all killed.
- Still surviving, non-blocking: J01 (equivalent), J02, J10, J06, J18, J19, J22. None reaches a confirm/claim/mint/launch.
- Scope 5/10: 1,559 > 1,400, under the 1,650 exception that the measured 1,892 complete unit justifies. **FLAG.**

**Gate 3b:** PR #700 on `eb762a2e`: **3/3 at attempt 1** (run 46044386173; race `cmd/ailang-worldd` 503.4 s, `host/daemon` 513.2 s, `host/verifygate` 486.6 s, `host/broker` 404.6 s — a slow runner, all under the 900 s bound). `mergeable` re-read MERGEABLE/CLEAN on that head; merged `--match-head-commit` → **`6836c9a9`**. Merge CI: **3/3 at attempt 1** (run 46046770928; race `cmd/ailang-worldd` 284.9 s, `host/daemon` 363.2 s, `host/verifygate` 324.9 s, `host/broker` 279.0 s). **LANDED.**

**Found:**
- **Rule 3g at its fourth consecutive instance, and the first one caught IN-SWEEP:** the existing whole-package test `TestSurfaceVerbOutcomes` in the touched package. The planner's §5 modified-tests table listed `TestSurfaceVerbIsReadOnly` and missed its sibling. My sweep caught it only because I widened the selector to `TestSurfaceVerb.*`. Together with 444's process fix, that argues for running every test in each touched package whose name shares the touched file's stem.
- **Instrument error, mine:** `commit-guards.sh` (the planner's wrapper, run by me) did not isolate `AILANG_STATE_DIR`, so two verifygate tests went red at head and base alike. The baseline and the gate sweep both isolate it. One wasted guard cycle (~15 min).
- **A design-grounded answer the plan changed silently:** a CLI-valid plain `episode start` became `refused` on the bar. Design §4.1 says existing non-operator commands keep their classifications.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4 now has a browser-reachable INERT request path. The S6 launch is still dormant: no production caller of `ConfirmOperatorAction`.

**Ruled out:**
- Landing on the M2 commit's own gate after a single retry without diagnosis: the flake was reproduced and fixed in round 2.
- Re-deciding the plain-start answer: design §4.1 fixes it.
- Running all 25 whole-package mutants: the judge resolved 16 listener-bound ids plus its own 17.

**Next:** row 243 **V4 S7b**: apply the compiled M3 from the S7 plan's Appendix P (517 lines, re-measure on the S7 merge). It registers `POST …/confirm` with its key-ceremony, replay and counter pins and live process readback, making the S6 launch reachable. Carry:
- the judge-445 survivors J06 (launch NoSpawn projection) and J22 (card digest recheck), to pin when confirm lands; J02/J10/J18/J19 noted;
- the planner's S7b gate commands (`gates.sh st-M3`, `outside.sh … M3`, `whole-mutants.sh … mutant-follow-up-ids.txt`);
- every gate sweep runs every test in each touched package whose file stem matches a touched file, plus whole `host/broker` and `host/verifygate` with an isolated `AILANG_STATE_DIR`.

**Gate 5 bookkeeping:**
- Rotation is not due (#635 opened 2026-11-23; next 2026-11-30 07:00 local). The weekly external-issue sweep is not due.
- Harness share over the last 20 headlines: 1/20 HARNESS (row 267, iteration 443).
- The last 3 landings move no clause, and no clause is UNMET, so there is no DRIFT line.

## 446 — 2026-11-27 — row 243 V4 sprint 7b LANDED (PR #703, merge `26b6947f`): CONFIRMATION ACTIVATION — `POST /surface/operator-actions/{id}/confirm` behind every `approvalRoute` guard, the exact key ceremony on the card, every design §5.2 refusal with read-back no-change pins, exact-artifact replay with one counter advance, one transaction for counter use and the state flip, a confirmation lock, and live process birth readback for the status projection; the first browser POST that can make one confined headless start claimable by the installed runner; one milestone, 1,263 lines; judge sonnet PASS 76 [PRODUCT]

**Pick:** row 243 V4 S7b, the record-445 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 108 rows, 0 OPEN.
- **Design:** V4 r1 reviewed (quorum reader rc 0, r2 `…T10-24-51Z` PROCEED 3/3, `absent_reviewers` `[]`).
- **Re-measured at `88fea1e9`:** the store `ConfirmOperatorAction` had no production caller (3-line grep: the two definitions and `judge_operator.go:66`); no S7b plan, branch, PR or worktree.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (31 comments; LEGACY watermark); 0 on #574 and #1 since the mission-scoped watermark.
- Step 6a rc 0: 0 crash notices (control 107:4). 3 transcript-scan notices in the window: fires `world-1795730668-41608` (2 hits) and `world-1795769251-75944` (1 hit), both reported before, and `world-1795786215-30397` (3 hits, new). Key names are only in the private controlplane notice.
- `mission-world` inbox: 0 unread.

**Gate 1:**
- Local `dev` was 8 behind (the 445 record); fast-forwarded to `88fea1e9` (the main checkout holds only untracked files).
- Skill drift: the pin worktree matched origin on all 14 files. The symlinked copy differed on `resources/gate-5-retro.md` only (one line, origin adds two idle-fingerprint inputs); Gate 5 followed origin's version.
- Dev CI on `88fea1e9` (record-only) was in progress; the code parent `6836c9a9` was 3/3.
- No open own-account PRs.

**Routing evidence:**
- Resolver followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` the same); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer. Codex probe rc 0.
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool, foreground. No role failed to spawn.
- Token use: controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` 625,032 · executor `codex:gpt-6.2-sol` 74,383 (r1) + 74,396 (r2) · evaluator Agent `sonnet` 84,346.
- Judge independence: cross-vendor. Metered: $0.00.
- Base `88fea1e9a8422b12a059eb1ecfc9c10c5b7b4e7d` (Gate 1 and Gate 3 snap agree, no drift). The sprint and base worktrees used a plain `git worktree add` rather than `mission-worktree.sh`; completeness was asserted after the add (7,474 files each = `git ls-tree` count, `status` clean).

**Baseline** (controller, pristine `88fea1e9`, outside the sandbox, isolated `AILANG_STATE_DIR`, while the planner ran): store/authority/agentrun plain+race and verbs 0 fails; verifygate 1; broker 3; cmd 15; daemon-plain 20; daemon-race 8.

**Planner** (~78 min, rc 0). Plan + JSON `81813d6d`.
- One milestone **M1**, +1,191/−72 = **1,263** (cap 1,400).
- Re-based the stale S7 Appendix P M3 prototype (517 lines, compiled against the pre-round-2 stage): `operator_catalogue_test.go` hunk 2 rejected because the landed catalogue subtests occupy the old EOF, so the literal-task pin moved into `TestOperatorStartBrowser`; `surface_operator.go` −4 and `surface_operator_test.go` +62 offsets.
- Planner census: `JudgeOperatorAction` 0 → 1 and store `ConfirmOperatorAction` 0 → 1, both in `handleOperatorConfirm`.
- Own ledger 120 ids, 0 non-equivalent named survivors; carried J06/J22 (`TestOperatorConfirmProjection`) and J02/J10/J18/J19 (`TestOperatorConfirmationAdmissionNeighbours`) killed by exact edit. These are planner-reported, with route rows judged on an in-process recorder because the sandbox denies loopback.
- Controller round trip on a fresh `git archive 88fea1e9`: `diff -r` rc 0 for cmd, host, docs.

**Executor:**
- **Round 1** stopped before applying anything, correctly. The plan's own §7 block ran `grab "````bash $tool"`; inside double quotes bash treats the backticks as command substitutions, so `accept.sh` extracted to 0 bytes.
- The controller verified a single-quoted form against the planner's scratch copies (3 × `cmp`, patch `cmp`-equal) and re-sent the block with only those two lines changed.
- **Round 2:** patch clean; `ACCEPT_OK M1 fast` (257 PASS, 0 FAIL); snapshot 22 STATUS / 1 DELETED / 21 manifest, 21/21 `cmp`-equal to the planner's stage.

**Commit gate and attributed reds:**
- `ACCEPT_OK M1 outside` on all three attempts.
- The planner's `commit-guards.sh` (whole verifygate + broker) refused twice on broker fails absent from the base set, a different set each time: six tool-binary subprocess timeouts, then three names. `host/broker` imports `host/store`, which M1 changes, so the package argument does not clear them.
- Interleaved alone reruns: the base FAILED `TestAilangRunCapsOnTheToolBinary` once and every name passed on both sides at least once; head failed `TestExecProtectedCheckTimeout` once at 42.6 s against 34.2–34.7 s passes. Negative control fired, so these are load.
- Committed on `accept … outside` alone (the 445 precedent): **M1 `1aa6badc`**, `NUMSTAT 1263`; committed tree = snapshot.

**Controller gates on the stage, outside the sandbox:**
- OK: gofmt, build, vet, linux vet, nine route/header/writer/dependency/subprocess inventories, `verify_ail`, callers, t1777.
- Fail sets vs base: store/agentrun 0 → 0; verifygate 1 → 0; broker 3 → 1 new (`TestAilangToolConfinementMatrix`, the attempt-1 class); cmd 15 → 12 (1 new); daemon-plain 20 → 12 (4 new). All five new cmd/daemon names passed alone at head AND at base.
- The accept legs failed on git-fixture worktree tests (`git … commit … timed out after 30s`) while the judge mutated in parallel. Alone, only `TestOperatorStartCollisions` failed at head. The A/B then had base 8.00 s PASS, head 7.90 s PASS, **base 104.74 s FAIL**, head 76.75 s PASS: rig I/O contention, not M1.
- UNMEASURED locally: whole `cmd/ailang-worldd -race` (the pristine leg itself hit Go's 15 m timeout on the 11 known-red e2e tests) and whole `host/daemon -race` (the controller's background sweep hit the 2 h tool ceiling). CI's race job measured both.
- The three added daemon tests under `-race`, alone, `-count=2`: ~4.7 s per run (plan budget 12 s).

**Judge** (Agent `sonnet`, foreground, ~100 min): **PASS 76** (26/22/17/9/8), 0 blocking.
- Reachability sound: one production caller each of the judge and the store CAS, in `handleOperatorConfirm`; the handler owns no claim, mint, worktree or spawn.
- Refusals asserted by read-back snapshots (row, counters, credentials file, world DB, zero effects/starts/sessions); rollback uses real SQLite triggers; `humanMu` held across read, judge and write (removal killed).
- Own mutants: 18 valid, 15 killed (daemon kills on the real `httptest` listener), 7 survived: E15 the store `BackupEligible` drift check untested; E16/E29 shadowed checks; E10 the judge-time lifetime check shadowed; E19 the darwin zombie check; E24/E27 near-equivalent. Must-live control survived.
- One load flake in the PRE-EXISTING S7 test `TestOperatorAdmissionHTTP` (`surface_operator_test.go:410`, the 5 s per-row write); controller read the diff: the default budget is unchanged and the new tests inject their own.
- Not done by the judge: the six carried ids by exact edit and the planner's recorder-judged route ids on the real listener. Its sequencing file never appeared (the controller sweep's tool ceiling), so it waited ~80 min and then measured on a quiet rig.

**Gate 3b:** PR #703 on `1aa6badc`: **3/3 at attempt 1** (run 46080358867; race `cmd/ailang-worldd` 289.7 s, `host/daemon` 367.3 s, `host/verifygate` 321.6 s, `host/broker` 280.0 s). `origin/dev` had moved to `8805fd7a` (#702, attended: `episode finish` infers `--preset`, a herdr finish key, a surfacefollow fix): 0 of M1's 22 files shared. `mergeable` re-read MERGEABLE/CLEAN on that head; merged `--match-head-commit` → **`26b6947f`**. Merge CI: 3/3 at attempt 1 (run 46081726459, a slow-class runner; race `cmd/ailang-worldd` 511.1 s, `host/daemon` 539.8 s, `host/verifygate` 491.9 s, `host/broker` 422.1 s, all under the 900 s bound). **LANDED.**

**Found:**
- **The planner's own §7 command block was never executed as written.** It rehearsed through its `roundtrip.sh`, not through the block it handed the executor, so a quoting defect that extracted nothing reached the executor. Rule 3e(a) aimed at the plan's apply block; instance 1. The executor stopping instead of improvising was correct.
- **A whole-package local race comparison for `cmd/ailang-worldd` cannot complete on this rig.** The pristine leg itself hit Go's 15 m timeout, so the planner's `gates.sh … outside` comparison is truncated by construction. A local race sweep should `-skip` the 11 known-red e2e tests.
- **Gate legs and the judge's mutation runs contend.** Every broker/cmd/daemon red this iteration came from running two heavy sweeps at once, and every one cleared alone, with base-side failures as controls. Instance 2 of the 430 retro note; instance 3 is a process change.
- **An attended `service upgrade` rewrote the real `~/.ailang-world/service.json` at 20:46:25** while the planner's read-only observation ran. Attributed by process tree to a herdr pane; nothing in the loop touched it.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4 now has a browser path from review to an approved, claimable start: the S6 launch is reachable for the first time. S8 (the app bar bindings and Chrome) is next; Mark's no-terminal exit episode stays attended.

**Ruled out:**
- Attributing the broker/cmd/daemon whole-package reds to M1: each name passed alone at head; the base failed the same names under the same load.
- A round 2 for the judge's survivors: none is blocking and none can make an action claimable; E15 and E19 are carried.
- Re-planning the cmd-race comparison mid-iteration: CI's race job measured it (289.7 s).

**Next:** row 243 **V4 S8**, the app bar bindings and Chrome (design §8, 1,161 calibrated). Carry:
- the judge-446 survivors E15 (`BackupEligible` drift) and E19 (darwin zombie birth), plus re-running the six carried ids on the real listener;
- the plan apply block is EXECUTED verbatim by the planner before handing it over;
- local race sweeps `-skip` the 11 known-red e2e tests, and gates never run while the judge mutates.

**Gate 5 bookkeeping:**
- Rotation is not due (#635 opened 2026-11-23; next 2026-11-30 07:00 local). The weekly external-issue sweep is not due.
- Harness share over the last 20 headlines: 1/20 HARNESS (row 267, iteration 443), 20/20 tagged.
- The last 3 landings move no clause, and no clause is UNMET, so there is no DRIFT line.

## 447 — 2026-11-28 — row 243 V4 sprint 8 LANDED (PR #705, merge `85ed2234`): THE FIRST BROWSER SLICE — the standalone operator-action card (key gestures, read-only status reconnect, typed links) and the app bar bindings (read-only Enter review, explicit request, frozen-request reconnect, link allowlist), with a live-Chrome fake Sol start at 390 × 844 that runs the QUICKSTART walkthrough verbatim; the walkthrough's first real run found six defects the sandboxes could not see, fixed in rounds 2–3; 1,268 lines; judge sonnet PASS 85 [PRODUCT]

**Pick:** row 243 V4 S8, the record-446 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 108 rows, 0 OPEN at pick; this record adds D-WORLD-122 (OPEN).
- **Design:** V4 r1 reviewed (quorum reader rc 0, r2 `…T10-24-51Z` PROCEED 3/3, `absent_reviewers` `[]`).
- **S8's design gates (§8 "119 A/B, S7, E5 and #604 sequencing"), re-measured:** 119 = A; S7/S7b landed; PR #604 MERGED 2026-11-18 (`65108353`), so sequencing is resolved against post-merge dev; **E5 needs Mark's chosen preset and has never run.** The loop cannot choose it, so S8 ran on a FAKE Sol preset with E5's loop-runnable half (W25/W32) in planning, and D-WORLD-122 asks Mark for the preset before S11.
- **Re-measured at `0e32a8d7`:** `app.js` had 0 `operator-actions` references; no S8 plan, branch, PR or worktree.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (33 comments; LEGACY watermark) and none since the mission-scoped watermark.
- Step 6a rc 0: 0 crash notices (control 107:4). The 3 transcript-scan notices in the window are the three iteration 446 reported (fires `world-1795730668-41608`, `world-1795769251-75944`, `world-1795786215-30397`); none new.
- `mission-world` inbox: nothing addressed to this mission. Weekly sweep not due (424 ran it); no rotation (#635 created after Monday's boundary, 33 comments).

**Gate 1:** local `dev` = `origin/dev` = `0e32a8d7`. Skill drift: the pin matched origin on all 14 files; the symlinked copy differed on `resources/gate-5-retro.md` only (one line, the idle-fingerprint input list) — Gate 5 followed origin. Dev CI 3/3 green. No open own-account PRs.

**Routing evidence:**
- Resolver followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` the same); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer. Codex probe rc 0; codex 14.0% used / 25.9% allowed.
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, background, polled in-turn). No role failed to spawn.
- Token use: controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` 727,578 · executor `codex:gpt-6.2-sol` 48,945 (r1) + 90,445 (r2) + 44,953 (r3) · evaluator Agent `sonnet` 124,233.
- Judge independence: cross-vendor. Metered: $0.00.
- Base `0e32a8d7de0bb524678a3c443400cf05d6ec47eb` (Gate 1 and Gate 3 snap agree). Sprint and base worktrees via `mission-worktree.sh` (7,485 files each = `git ls-tree`, clean); the judge's detached worktree via a backgrounded plain add (7,495 files, clean).

**Baseline** (controller, pristine `0e32a8d7`, outside the sandbox, isolated `AILANG_STATE_DIR`, while the planner ran): store/authority/agentrun plain+race, verifygate and verbs 0 fails; broker 4; cmd 14; daemon-plain 14; daemon-race 10.

**Planner** (~77 min, rc 0). Plan + JSON `cc16e985`, outcome A: M1 510, M1+M2 1,269 (cap 1,400).
- It **executed its own §7 apply block verbatim** against a fresh archive (`APPLY_ACCEPT_SNAPSHOT_OK M1 fast` / `M2 fast`, six `ROUNDTRIP_OK`), the iteration-446 carry.
- Planner-reported (not first-party): census 1 → 1 → 1 for the four operator CAS/judge entry points; 171 diff mutants (145 named kills, 26 outside-only); E15/E19 killed; every route and Chrome result UNINFORMATIVE UNDER SANDBOX.
- Controller round trip on a fresh `git archive 0e32a8d7`: `diff -r` rc 0 for cmd, host and docs at both stages.

**Executor round 1** (~6 min): the §7 block verbatim with `TOOLS=$STATE/exec-tools` (the block's own parameter, so planner scratch stayed untouched: 17/17 hashes unchanged). `ACCEPT_OK M1 fast`, `ACCEPT_OK M2 fast`; snapshots 11/0/11 and 16/0/16, all `cmp`-equal to the planner's stages.

**Commit gate:** M1 `ACCEPT_OK M1 outside` → **M1 `86f40c81`** (510). M2 attempt 1 REFUSED: `TestOperatorStartWalkthroughInChrome` `operator_browser_chrome_test.go:193: EOF`, `driver: signal: killed` at 120 s, reproduced alone on a quiet rig. The existing Chrome controls passed at base and on the M2 tree, so the harness and page load were fine.

**Diagnosis (controller, scratch copy, outside the sandbox):** the walkthrough had never run anywhere — both sandboxes deny Chrome.
- **F1 (harness):** the test set `HOME` to an empty temp dir BEFORE starting Chrome; CDP `Page.navigate` then never returned (traced), while the server answered `/surface` in 1.5 ms.
- **F2 (product):** after a lost POST and reload the restore worked (Reconnect, task read-only, request in sessionStorage), but `boot()`'s last line (`app.js:4022`) took focus to `#root`.
- **F3 (product):** the card's external stylesheet was blocked by the inherited `surfaceCSP` (`style-src 'unsafe-inline'` only; violation recorded); the card was 1,025 px wide at 390 px. Fix as the app shell does: inline one `<style>`; the CSS route removed; `surfaceCSP` unchanged.
- **F4/F5 (harness):** two card checks wanted `scrollWidth===390`; a vertical scrollbar gives 375 with nothing overflowing → `<=innerWidth`.
- **F6 (harness):** the driver JSON-stringifies a Promise to `{}`; read the fetch result in two steps.
- With F1–F6 the walkthrough PASSED in scratch (15.2 s).

**Executor rounds 2–3:** round 2 applied F1–F6 as specified (the controller's diff of the snapshot vs the plan's M2: exactly those six, 60 lines, 5 files). **The controller's own F2 spec was wrong** — `#verb` is absent on an ordinary load, so `$('verb').contains` would throw at the end of every `boot()` — caught on review; round 3 changed that one token to `$('verb')?.contains`.

**M2 final gate:** `ACCEPT_OK M2 outside`, `CHROME operator-chrome RAN=1 SKIP=0`, `CHROME chrome-controls RAN=2 SKIP=0`; `commit-guards.sh` refused on two verifygate names (`TestFixtureDiscrimination`, `TestMissionConfigDefaultFlowIntegration`; broker no new fails). Verifygate imports no other World package and S8 touches no script; alone, head PASS (57 s) and base FAIL 3 (80 s) — load. Committed on the outside receipts (the 445/446 precedent): **M2 `8e341d9b`**, NUMSTAT 1,268.

**Controller sweep** (fresh archive of `8e341d9b`; whole-package record legs skipped for time, left to CI and `commit-guards`): every cheap leg and inventory OK, verify_ail OK; `accept` rc 1 only because Chrome did not START within the driver's 30 s wait (load ≈4.8), while `accept-race` and the 1777 leg (same walkthrough) passed. That failed start orphaned a Chrome, which the controller identified by profile path and stopped. E15/E19 killed named and whole; the rest of `whole-mutants.sh` stopped (each id runs whole `host/daemon`, ~19 min).

**Judge** (Agent `sonnet`, ~54 min): **PASS 85** (27/22/18/9/9), 0 blocking.
- Reachability sound: no page path creates or confirms an action without an explicit click; the census adds no caller; every new navigation passes the anchored allowlist.
- 24 of its own mutants killed (JS only by executing it), 9 survived; 6/6 planner outside-only ids killed on the walkthrough; E15/E19 and J02/J06/J10/J18/J19 killed on the real listener (J22's original edit no longer compiles; variant J22b killed). Chrome PASS twice, 0 SKIP.
- Survivors / notes (non-blocking): a DELAYED auto-click on reload or on the card (C-09/C-10/C-10b) survives the walkthrough — no such product code, a test gap; Chrome-only DOM wiring (C-01 liveness argument, C-02 draft body); the card's `state !== 'requested'` guard (S8-14) is defence in depth; an outstanding draft overrides a freshly reviewed panel.

**Gate 3b:** PR #705 on `8e341d9b`:
- Attempts 1 and 2 RED on `host/daemon TestA2AInvokeDeadlineClosesSocket` only (`invoke_e2e_test.go:412`); it passed 3/3 alone locally.
- No S8 path: the only daemon production change is a route and an approval-clock seam used only by `surface_approve.go`, and S8's daemon tests sort after the A2A file.
- **CI negative control:** `gh workflow run CI --ref dev` at base `0e32a8d7` and head attempt 3, same window — both host jobs green. Base 2/2, head 1/3; no other failure in the last 40 runs. Recorded as a flake, instances named below.
- 3/3 at attempt 3 → MERGEABLE/CLEAN, `origin/dev` unmoved → merged `--match-head-commit` → **`85ed2234`**. Merge CI: 3/3 at attempt 1 (run 46106233909) → **LANDED**.

**Found:**
- **A browser gate that only runs outside the sandbox is first executed at the commit gate, so a plan can be internally consistent and still fail on first contact.** The planner's 171-mutant ledger, its own verbatim §7 run and the executor's acceptance were all green, while the walkthrough held three product defects (focus, CSP-blocked CSS, overflow) and three harness defects. Process fix below.
- **The shared CDP driver leaks Chrome when its 30 s start wait expires** (it never learns the PID); a 16-day-old orphan of `TestPasskeyPageRecordsTheFixtures` is the same class. Not ours to kill; reported.
- `TestA2AInvokeDeadlineClosesSocket` flake instances: 445 (local whole-package, load), 447 CI attempts 1 and 2 at one SHA. Logged per D-WORLD-109 (2); one more instance makes it a row under 258.
- The judge's own daemon `-race` selector saw `TestWorkspaceProtectedPolicyRequests` fail once (passes alone 4.6 s; no S8 code on its path).

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4 now has its first browser slice: from the address bar, through review, request and key approval on the card, to one confined fake launch observed in a real Chrome. S9 (verified private F1 entry and auth readiness) is next. D-WORLD-122 (Mark's Sol preset) is owed before S11.

**Ruled out:**
- Attributing the A2A CI red to S8: no production path; base green twice in the same window; head green at attempt 3.
- Attributing the verifygate commit-guard fails to S8: no dependency, base fails alone.
- Landing M1 alone after M2's first red: M1's card page had no Chrome coverage of its own, and the design gates every page change on live Chrome.
- A CSP change for the card stylesheet: inlining matches the app shell and leaves `surfaceCSP` unchanged.

**Next:** row 243 **V4 S9** — verified private F1 entry and auth readiness, frozen manifest, sandboxed checks and local commit journal (design §8, 1,215 calibrated; waits on 120 = A ✓, E2 read-level PASS (W33), S8 ✓). Carry:
- judge-447 C-09/C-10/C-10b (delayed auto-click) and C-01/C-02;
- the process fix (the controller runs the plan's outside-only browser/listener legs on the planner's stage BEFORE the executor);
- D-WORLD-122 before S11.

## 448 — 2026-11-28 — row 243 V4 sprint 9 LANDED (PR #707, merge `c1869819`), outcome B: THE FIRST FINISH SLICE — public finish keeps F1 first and its typed tty path unchanged, a sealed prep-proof preflight guards the NEW private finish entry, the runner's attended install gains the E2-equivalent finish readiness probe, and the frozen finish manifest, no-follow worktree digest, repo-config fence and exact local-commit readback land with no caller yet; S9b (1,400 lines) compiled in the plan; 1,399 lines; judge sonnet PASS 74 [PRODUCT]

**Pick:** row 243 V4 S9, the record-447 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 109 rows, 1 OPEN (D-WORLD-122, Mark's Sol preset for E5 — an S11 input, not S9's).
- **Design:** V4 r1 reviewed (quorum reader rc 0, r2 `…T10-24-51Z` PROCEED 3/3, `absent_reviewers` `[]`).
- **S9's design gates (§8 "119 A/B and 120 A/B, E2, S8"), re-measured:** D-WORLD-119 and D-WORLD-120 RESOLVED (A); E2 read-level PASS (W33); S8 landed (`85ed2234`). No S9 plan, branch, PR or worktree existed.
- **Verified at `9a40fe68`:** `runEpisodeFinishWith` at `episode_finish.go:63`, the F1 comment at `:92`; `cmd host docs app` byte-identical to `85ed2234`.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (34 comments; LEGACY watermark), none since the mission-scoped watermark.
- Step 6a rc 0: 0 crash notices (control 107:4). The 3 transcript-scan notices in the window are the three iterations 446 and 447 reported; none new.
- `mission-world` inbox: nothing unread. Weekly sweep not due; no rotation (next Monday 2026-11-30).

**Gate 1:** local `dev` = `origin/dev` = `9a40fe68`. Skill drift: the pin matched origin; the symlinked copy differed on `resources/gate-5-retro.md` only (the idle-fingerprint input list) — Gate 5 followed origin. Dev CI 3/3 green. No open own-account PRs.

**Routing evidence:**
- Resolver followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` the same); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer. Codex probe rc 0; codex 15.0% used / 25.9% allowed.
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, foreground). No role failed to spawn.
- Token use: controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` 819,311 · executor `codex:gpt-6.2-sol` 133,203 · evaluator Agent `sonnet` 120,903.
- Judge independence: cross-vendor. Metered: $0.00.
- Base `9a40fe68e45cd9b5c787aecd716b047327bddb22` (Gate 1 and Gate 3 snap agree). Sprint, base, judge and record worktrees via `mission-worktree.sh`.

**Baseline** (controller, pristine `9a40fe68`, outside the sandbox, isolated `AILANG_STATE_DIR`, while the planner ran): store/authority/agentrun plain+race, verifygate and verbs 0 fails; broker 6; cmd 13; daemon-plain 4; daemon-race 14. Base-extra: checkrun/worktree/surfacepage plain+race 0; whole `cmd -race` timed out (the known local limit).

**Planner** (~96 min, rc 0). Plan + JSON `a1a08bae`, **outcome B**: compiled whole 2,799 lines; S9 = M1 621 → M2 1,399 (cap 1,400); M3 = S9b, 1,400 incremental, compiled in Appendix P with its activation gates listed.
- Executed its own §7 block verbatim on a fresh export (`APPLY_ACCEPT_SNAPSHOT_OK` M1/M2/M3, `FINAL_APPLY_RC 0`).
- S9/S10 boundary: S9b ends at a `local-commit-done` receipt with an empty `v3_id`; S10 issues the V3 `VerbRequest`.
- Controller round trip on a fresh `git archive 9a40fe68`: `diff -r` rc 0 for cmd, host and docs at both stages. Destructive-write scan of the plan scripts: clean.

**Outside legs on the planner's stage, before the executor (the iteration-447 process fix, first use):** M2 `outside`, `outside-race` (cmd added 8.35 s, cap 15 s) and `outside-1777` all `ACCEPT_OK`. M1: one fail, `TestOperatorFinishAuthInstall` in the 1777 leg (3.30 s, "could not bootstrap the companion"); alone 3/3 and in its leg 2/2 PASS. Not reproduced, so the executor started and the judge got it as a mandatory question.

**Executor** (~9 min): the §7 block verbatim with `TOOLS=$STATE/exec-tools`, M1 and M2 only. `ACCEPT_OK` ×2; snapshots 9/0/9 and 15/0/15, `cmp`-equal to the planner's stages.

**Commit gates:**
- **M1 `9a04073e`** on `ACCEPT_OK M1 outside` (621).
- M2 attempt 1 REFUSED: `INSTRUMENT FAILURE cmd-finish-stems truncated` at the 240 s bound in an EXISTING finish test, while the controller's own whole `cmd -race` base leg ran beside it. The controller stopped its own sweep driver.
- M2 attempt 2 (quiet rig): `ACCEPT_OK M2 outside`, then `commit-guards.sh` REFUSED `truncated commit guard` — it runs whole verifygate+broker with no `-timeout`, so broker hit Go's 10 m default (pristine 730 s). Verifygate's two fails (`TestMissionConfigDefaultFlowIntegration`, `TestProtectedGitCandidateEquivalence`) are unreachable from S9: `go list -deps ./host/verifygate` has none of the touched packages. Whole broker with `-timeout 20m` at the stage: 3 fails outside the base 6, each PASS 2/2 alone at head and at base.
- **M2 `c9cabdfd`** on `ACCEPT_OK M2 outside` (the 445–447 precedent), NUMSTAT 1,399.

**Controller sweep** on `c9cabdfd` (outside the sandbox): gofmt, build, vet, linux vet, `go test -run '^$' ./...`, every guard inventory (store, CLI writer sites/session roots/production deadlines, boundary, daemon, `TestSubprocessSinkGate`, the broker subprocess-site guard), `CALLER_CENSUS_OK`, `verify_ail.sh`, checkrun/worktree/store race (store 44.6 s vs base 43 s) — all rc 0.

**Judge** (Agent `sonnet`, ~66 min): **PASS 74** (25/18/16/6/9), 0 blocking.
- Reachability sound: no production caller of the private entry or the local-commit primitive; push/PR/label/V3 put unchanged. F1 now precedes flag parsing (exact `--help`/`-h` exempt): a bad flag with no tty now gets the F1 refusal — stricter; no existing assertion weakened.
- 66 own mutants + 9 planner ids; all 8 re-run planner mutants died; no static-only kill.
- Survivors / notes (non-blocking): ~290 M2 lines have no test or caller until S9b; the install pinning-skip scope (skipping `git` or everything when `finish_remotes` is set survives); the private-entry `Kind=="finish"` and `ConfirmOnSurface` checks (controller-reproduced: removing the kind check, `cmp`-confirmed, leaves `TestOperatorFinishNoProof|F1|TTYParity` ok); digest content, walk/name/byte bounds, `config.worktree`/alternates fence; commit branch check, post-commit recheck, update-ref CAS, author line.
- O1: the new test passed 25/25 under 32 CPU hogs; the EXISTING `TestOperatorServiceStartup` failed 8/25 under the same load with the identical message — a 1 s real-time heartbeat-write budget in `runnerTick` shared by every `start` test. O3: store race base 109.2 s vs head 40.3 s — contention, no S9 delta.

**Gate 3b:** PR #707 on `c9cabdfd`: CI 3/3 at attempt 1 → MERGEABLE/CLEAN, `origin/dev` unmoved → merged `--match-head-commit` → **`c1869819`**. Merge CI: 3/3 at attempt 1 (run 46129639435) → **LANDED**.

**Found:**
- **The iteration-447 process fix worked as designed on first use:** the outside legs ran on the planner's stage before any executor round; the only red was attributed before the executor started, at no round cost.
- **The controller's own sweeps contended with its commit gate** (instance 3 after 446/447), and the plan's `commit-guards.sh` lacks `-timeout` for a package that needs 12 minutes here. Process fix below.
- **A shared 1 s real-time heartbeat budget in `runnerTick`** makes every `start`-path service test load-sensitive (judge: `TestOperatorServiceStartup` 8/25 under load). Pre-existing; the S9 test inherits it. Candidate row under 258 if it reaches CI.
- `TestA2AInvokeDeadlineClosesSocket` did not recur this iteration.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4 now has its first finish slice: F1 is pinned for every public finish, the runner can tell an operator at install that finish is blocked on GitHub auth while start still works, and the evidence primitives a no-terminal local commit needs exist. S9b, compiled, activates them.

**Ruled out:**
- Attributing the M2 commit-gate refusals to S9: attempt 1 was the controller's own contention (passes on a quiet rig); attempt 2 was a missing `-timeout`, verifygate cannot reach S9, and the three broker fails pass alone at head and at base.
- A planner round 2 for `TestOperatorFinishAuthInstall`: not reproduced in 5 alone runs and 2 leg runs; the judge attributed it to a pre-existing shared budget.
- Landing M3 (S9b) in this sprint: it would take the sprint to 2,799 lines, and the plan lists open activation gates.

**Next:** row 243 **V4 S9b** — apply the plan's compiled Appendix P M3 (re-measure on `c1869819`): prep admission and claim, pinned sandboxed checks with reservations, commit reservation and reconcile, redacted status and the taskless prep review. Carry:
- judge-448 survivors as named pins (private-entry `Kind=="finish"`/`ConfirmOnSurface`, install pinning-skip scope, digest content and bounds, commit branch/CAS/author);
- give `commit-guards.sh` and every whole-package plan leg an explicit `-timeout` (process fix);
- D-WORLD-122 before S11.

## 449 — 2026-11-28 — row 243 V4 sprint 9b LANDED (PR #709, merge `d9635675`), outcome B: the finish proof scope, the install tool pins and the local Git boundary are pinned, and the private check and commit journal runs end to end in fixtures to a durable `local-commit-done` receipt — still with no production caller; S9c (1,243 lines) compiled in the plan; 1,218 lines; judge sonnet PASS 78 [PRODUCT]

**Pick:** row 243 V4 S9b, the record-448 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 109 rows, 1 OPEN (D-WORLD-122, Mark's Sol preset for E5 — an S11 input; default B, fakes).
- **Design:** V4 r1 reviewed (quorum reader rc 0, r2 `…T10-24-51Z` PROCEED 3/3, `absent_reviewers` `[]`).
- **Verified at `77dca5ed`:** `cmd host docs app` byte-identical to `c1869819`; the iteration-448 `M3.patch` dry-run applies rc 0 with no offset/fuzz/reject; `frozen.Kind != "finish"` at `operator_finish_preflight.go:23`. No S9b plan, branch, PR or worktree existed.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (36 comments; LEGACY watermark).
- Step 6a rc 0: 0 crash notices (control 107:4). 4 transcript-scan notices in the window: the three iterations 446–448 reported, plus one new for iteration 448's fire `world-1795842267-52962` (3 hits; key names in the private controlplane notice only).
- `mission-world` inbox: nothing unread. Weekly sweep not due; no rotation (next Monday 2026-11-30).

**Gate 1:** local `dev` `9a40fe68` 2 behind `origin/dev` `77dca5ed` (448's record); read from origin. Skill drift: the symlinked copy differed on `resources/gate-5-retro.md` only (as in 448) — Gate 5 followed origin. Dev CI 3/3 green. No open own-account PRs.

**Routing evidence:**
- Resolver followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` against the V4 doc (a doc-less resolver call first printed `agent-tool opus fail-closed:no-doc`; re-run with the doc, and `derive-planner-lane.sh` agreed — no opus spawn attempted); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer. Codex probe rc 0; codex 17.0% used / 25.9% allowed.
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, foreground). No role failed to spawn.
- Token use: controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` 538,978 · executor `codex:gpt-6.2-sol` 118,719 · evaluator Agent `sonnet` 105,809.
- Judge independence: cross-vendor. Metered: $0.00.
- base=d9635675ec6ea746542a435ad658baf212cbd346@2026-11-28T13:22:40Z (Gate 4 record). Gate 1 and Gate 3 snap `77dca5edc8206a1791743ebb3c64512f051c52f3` agree. Sprint, base, judge and record worktrees via `mission-worktree.sh`.

**Baseline** (controller, pristine `77dca5ed`, outside the sandbox, isolated `AILANG_STATE_DIR`, while the planner ran): store/authority/agentrun plain+race and verbs 0 fails; verifygate 1; broker 4; cmd 16; daemon-plain 8; daemon-race 10 (974 s).

**Planner** (~67 min, rc 0). Plan + JSON `3d8c0bd5`, **outcome B**: rebased whole 2,461 lines; S9b = M1 401 → M2 1,218; M3 = S9c activation, 1,243 incremental, compiled in Appendix P with five activation gates (real-listener admission and route-to-worker, the integrated eligibility/drift matrix, two-way terminal/runner exclusion, privacy absence, whole-package gates and ledgers).
- Executed its own §7 block verbatim (`APPLY_ACCEPT_SNAPSHOT_OK` M1/M2/M3, `FINAL_APPLY_RC 0`).
- Corrected five inherited premises: a phantom path counted against the 257-name cap; an unverified author header in the commit primitive; a loose content-addressed object accepted as check evidence without a matching World log entry; invalid SQL bindings in judge-448's `e-store-commit-once`; an empty workspace in the inherited boot catalogue (S9c).
- Controller round trip on a fresh `git archive 77dca5ed`: `diff -r` rc 0 for cmd, host and docs at both stages. Destructive-write scan of the plan scripts: clean.

**Outside legs on the planner's stage, before the executor (process fix 447, second use):** M1 `outside`, `outside-race` (`added=3.84s cap=15s`) and `outside-1777` all `ACCEPT_OK`. M2 `outside` and `outside-1777` `ACCEPT_OK`; `outside-race` every assertion PASS but `RACE_BUDGET added=111.61s cap=15s` (load ~5, `corespotlightd` ~140% CPU, a `godot` job). Re-run alone 3/3: 6.52 s, 6.43 s, 6.71 s, each `ACCEPT_OK M2 outside-race`. Handed to the judge as O1; the executor started on that basis.

**Executor** (~5 min): the §7 block verbatim with `TOOLS=$STATE/exec-tools`, M1 and M2 only. `ACCEPT_OK` ×2; snapshots 5/0/5 and 10/0/10, `cmp`-equal to the planner's stages; all 17 tools `cmp`-equal.

**Commit gates (quiet rig — the 448 process fix held; no controller sweep beside either gate):**
- **M1 `5717be11`** on `ACCEPT_OK M1 outside` (401), first attempt.
- **M2 `f11d09c7`** on `ACCEPT_OK M2 outside` + `COMMIT_GUARDS_OK` (whole verifygate + broker, `-timeout 20m`, no new fail vs base), first attempt, NUMSTAT 1,218.

**Controller sweep** on `f11d09c7` (outside the sandbox, finished before the judge ran anything): gofmt, build, vet, linux vet, `go test -run '^$' ./...`, every guard inventory, `TestSubprocessSinkGate`, the broker subprocess-site guard, `CALLER_CENSUS_OK` (local-commit 0; push/label/view-PR/create-PR/V3-put 1 each), `verify_ail.sh`, checkrun/worktree/store race (store 42 s) — all rc 0.

**Judge** (Agent `sonnet`, ~55 min): **PASS 78** (25/21/17/7/8), 0 blocking.
- Reachability sound: no production caller of the private worker, private entry or local-commit seam; claim/push/PR/label/V3-put unchanged; nothing new exported. A signed start and a finish without confirm-on-surface are refused with a no-change read-back (j01/j02 killed); the ID-vs-CAS check is redundant (j03 survived), as judge-448 said.
- 35 own mutants; all 19 judge-448 survivor edits the plan pinned are now killed, including `e-store-commit-once`. Survivors (non-blocking): j14 resume from a reserved-but-unobserved commit (controller-reproduced: replacing `return w.reconcileCommit(j.CommitKey)` at `operator_finish_local.go:101` with an error leaves every `TestOperatorFinish*`/`TestOperatorCommit*` ok); j08 earlier check-receipt World-evidence recheck on resume; j13 `commit-failed` recorded without an input recheck first; j16 reconcile config re-read; j19 evidence SemanticID; j12, j17, j25.
- O1: not reproduced on a quiet rig; the new tests inject a 3-minute budget, a clock and a fake check runner, so load slows them but does not change their verdicts. Whole `cmd` race delta and scratch hostile-repo cases UNMEASURED by the judge.
- Landing: safe; the second consecutive sprint shipping production code with no production caller — accepted as dead weight owned by S9c.

**Gate 3b:** PR #709 on `f11d09c7`: CI 3/3 at attempt 1 (run 46148073561) → MERGEABLE/CLEAN, `origin/dev` unmoved → merged `--match-head-commit` → **`d9635675`**. Merge CI: 3/3 at attempt 1 (run 46149287254; race `cmd/ailang-worldd` 292.3 s, `host/daemon` 366.1 s, all under the 900 s bound) → **LANDED**.

**Found:**
- **A single per-test race-budget reading is load-dominated on this rig** (instance 2 after 448's planner-reported 98.11 s contended M3 timing; this iteration's planner also saw 24/176/142 s): 111.61 s vs 6.4–6.7 s quiet for the same bytes, assertions green every time. The plan's `RACE_BUDGET` gate fails the leg on one reading, which reads as a red that is not a code defect. Process fix below.
- **Two consecutive slices (S9, S9b) shipped production code with no production caller.** Each is tested in fixtures and owned by the next slice, and the judge accepted it twice; S9c must activate it, not split again behind another uncalled layer.
- The iteration-448 process fix (no controller sweep beside a commit gate; explicit `-timeout` on whole-package legs) worked on first use: both commit gates passed first time.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4's no-terminal finish now has its whole local worker — proof scope, pinned tools, bounded capture, sandboxed checks with reservations and an exact, reconciled local commit — exercised end to end in fixtures. S9c, compiled, puts it behind the bar and the card.

**Ruled out:**
- Attributing the M2 `outside-race` overshoot to S9b: 3/3 quiet re-runs at 6.4–6.7 s on the same stage bytes, and the judge found no wall-time dependence in the new tests.
- A planner round 2 for the race overshoot: not a plan defect.
- Landing M3 (S9c) in this sprint: 2,461 lines cumulative, and its activation gates are open.

**Next:** row 243 **V4 S9c** — apply the plan's compiled Appendix P M3 (re-measure on `d9635675`): prep admission over the real listener, runtime readiness and eligibility before claim, the claim and the worker caller, the taskless review, `checks`/`localCommit`/`finish-status`, with its five activation gates. Carry:
- judge-449 survivors as named pins (j14 reserved-commit resume, j08 earlier-receipt evidence recheck, j13 input recheck before `commit-failed`, j16, j19);
- the race-budget process fix below;
- S9c must ACTIVATE the S9/S9b worker; if it cannot fit, cut so the caller and every gate it needs land together rather than another uncalled layer;
- D-WORLD-122 before S11.

## 450 — 2026-11-28 — row 243 V4 sprint 9c LANDED (PR #716, merge `9b11c617`), outcome B: THE NO-TERMINAL LOCAL FINISH IS SWITCHED ON — bar review → Request approval → signed card → enrolled key → runner proof, Git readiness, flock and eligibility → claim → the S9/S9b check-and-commit journal → typed `local-commit-done` receipt, no remote effect; 1,399 lines; judge sonnet PASS 84 → re-ruled 77 non-blocking on 41 controller-measured named survivors, S10 gated on a test-only S9d [PRODUCT]

**Pick:** row 243 V4 S9c, the record-449 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 109 rows at pick, 1 OPEN (D-WORLD-122, default B, fakes). After the mid-iteration fetch: 113 rows, 2 OPEN (D-WORLD-122; D-WORLD-129, row 274, filed by an attended session).
- **Verified at `91befdab`:** `cmd host docs app` byte-identical to `d9635675`; the iteration-449 `M3.patch` dry-run rc 0, no offset/fuzz/reject.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (37 comments; LEGACY watermark).
- Step 6a rc 0: 0 crash notices (control 107:4). 4 transcript-scan notices in the window, the same four fires iterations 446–449 reported (`world-1795730668-41608`, `world-1795769251-75944`, `world-1795786215-30397`, `world-1795842267-52962`); none new. Key names are in the private controlplane notice only.
- No rotation (#635 created 2026-11-23; next Monday 2026-11-30).

**Gate 1:** local `dev` `9a40fe68` 2 behind `origin/dev` `91befdab`; read from origin. Skill drift: the symlinked copy differed on `resources/gate-5-retro.md` only (as in 448/449); followed origin. Dev CI 3/3 green. No open own-account PRs.

**Routing evidence:**
- Resolver followed verbatim against the V4 doc: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer. Codex probe rc 0.
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool (`sonnet`, foreground), and was resumed twice by `SendMessage` with new controller evidence. No role failed to spawn.
- Token use: controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` 494,248 · executor `codex:gpt-6.2-sol` 57,489 · evaluator Agent `sonnet` 97,258 (r1), re-rulings as reported 106,952 and 111,761.
- Judge independence: cross-vendor. Metered: $0.00.
- The size cap was 1,400 with a directive-granted extension to ≤ 1,800 only if no activated cut fit; it was not needed.
- Worktrees via `mission-worktree.sh` (sprint, base, judge `eval/world-iter450-r1`, record).

**Baseline** (pristine `91befdab`, outside the sandbox, isolated `AILANG_STATE_DIR`, during the planner): store/authority/agentrun plain+race, verbs, broker, surfacepage plain+race, checkrun/worktree race 0; verifygate 1; cmd-plain 11 (the row-271 e2e set); daemon-plain 3; daemon-race 5.

**Planner** (~50 min, rc 0). **Outcome B:**
- S9c = M1, the activation, 1,399 lines.
- S9d = M2, the read-only `service runner finish-status ACTION-ID` mirror, 57 lines, compiled but not applied.
- §7 executed verbatim (`APPLY_ACCEPT_SNAPSHOT_OK M1/M2`, `FINAL_APPLY_RC 0`); controller round trip `diff -r` rc 0 for cmd, host and docs at both stages; destructive-write scan of the plan scripts clean.
- It corrected three inherited-draft defects: already-committed paths missing from attribution, the reserved restart bypassing the worker, and check-evidence locators exposed in status.
- It reported zero named survivors, with its listener rows "compiled, verdicts pending".

**Outside legs on the planner's stage before the executor (447 fix, third use):**
- Focused: `ACCEPT_OK M1 outside` / `outside-race` / `outside-1777`; `RACE_BUDGET cmd min=12.47s cap=15s`, `daemon 0.60s cap=12s`.
- Chrome: `TestOperatorStartWalkthroughInChrome` PASS.

**Executor** (~8 min): `FINAL_APPLY_RC 0`; snapshot 21/0/21, manifest verified, 21/21 `cmp`-equal to the stage; tools 22/22 `cmp`-equal.

**Commit gate (quiet rig, no controller sweep beside it):** **M1 `e69298f4`** on `ACCEPT_OK M1 outside` + `COMMIT_GUARDS_OK`, first attempt, NUMSTAT 1,399.

**Controller sweep** on `e69298f4`, sequential:
- The pristine skip-11 cmd race base-extra: 427 s.
- The planner's whole `gates.sh … M1 outside` (2,824 s): gofmt, build, vet, linux vet, test-compile, every guard inventory, subprocess sink/sites, js-syntax, verify_ail, the caller census, and accept outside/race/1777 all OK.
- Whole cmd, daemon, verifygate, broker and surfacepage, plain and race: all 8 compares OK against base fail sets, `GATE_RESULT issue=0 pending=0`.
- Whole cmd race 415.5 s pristine vs 425.7 s head (two distinct runs, checked: different files and loads).
- One controller error, corrected: the first sweep also queued the named mutants beside the judge's window. It was stopped one minute in and restarted without them, and its orphaned base-extra child was awaited.

**Judge** (Agent `sonnet`, ~70 min): **PASS 84** (26/24/17/9/8), 0 blocking.
- **Reachability is exactly the runner path:** confirmed rows → proof judge → Git auth → non-blocking flock → `finishInputs` → claim → worker. Claim 1 → 2, private entry 0 → 1, local commit 0 → 1. No new push/PR/label/V3-put caller; the route test sees `verb_requests`=0, no finish record and an unchanged bare remote. The public CLI was checked by grep only (UNMEASURED by fuzzing).
- **QUICKSTART:** `TestOperatorFinishAdmission` drives the printed command verbatim.
- **Judge-449 pins:** j08, j13, j14, j16 and j19 re-applied and killed by their named tests.
- **Its own mutants:** 14 of 21 survived (e01, e04, e06–e09, e12–e14, e16, e17, e20–e24).
- **Race:** cmd ≈ 8.8 s and daemon 0.54 s, single readings at load about 6.
- No existing test was weakened.

**Named mutants, first outside run** (controller, after the judge's verdict, while PR CI ran remotely; overlay-based, tree untouched): 124 ids → **80 killed, 41 SURVIVED, 1 live control, 2 S9d skips**.
- The plan's `named-mutants.sh` first crashed (`args[@]: unbound variable`, bash 3.2), and was re-run as its exact `mutate.py` call.
- Survivors:
  - 16 `runner-elig-*`
  - 6 `runner-drift-*`
  - `runner-effect-{clock,inputs,key}`
  - `runner-observe-after-expiry`, `runner-old-observation`
  - `runner-manifest-protected`, `runner-catalogue-{fresh,approve-size,bound}`, `runner-heartbeat-{owner,ready}`, `runner-life-{quiet,pair}`
  - `route-finish-store`, `route-protected-and-unattributed`, `route-operation-generation-conflict`, `route-confirm-without-surface`
  - `status-definite-failure`, `status-finish-auth`
- The controller reproduced judge e12 first-party: removing `|| len(m.Unattributed) != 0` at `operator_finish_runner.go:278` leaves every `TestOperatorFinish*`/`TestOperatorCommit*` ok (21.0 s); the tree was restored byte-identical. The worker guard at `operator_finish_local.go:93` and the route guard at `surface_operator.go:56` remain.

**Judge re-rulings** (resumed with that evidence; code trace, execution UNMEASURED):
- **RE-RULING 1: PASS 78, non-blocking.** Each traced survivor drops a re-check, not the only guard: `prep.claimed()`, `boundManifest`, the signed-snapshot compare in `w.inputs()` before every check and the commit, the `git.commit` config check and the store CAS still refuse an unapproved commit. What is lost is post-claim drift and expiry detection inside one claimed local run. The plan's gates 2 and 5 were not met as written.
- **RE-RULING 2: PASS 77, non-blocking.** `route-operation-generation-conflict` returns the first card instead of a 409, with no second action. `route-finish-store` is still refused at confirm and in the runner. `status-definite-failure` shows a misleading message on a failed local commit, but `localCommit` stays empty.
- **Hard precondition:** S10 (the first remote effect) must not start until a test-only follow-up kills these survivors.

**Gate 3b:**
- PR #716 on `e69298f4` got 0 runs; `mergeable` → **CONFLICTING/DIRTY**. Cause: attended row-274 merges #711–#713 to `dev` (`91befdab..4bac6fe1`) also appended to `docs/QUICKSTART.md` §21. Read before any dropped-event lever; none was fired.
- Rebased: resolved as base + the S9c `###` subsection + the attended `## 22`. Product diff byte-identical to `e69298f4` outside QUICKSTART, QUICKSTART added lines identical, NUMSTAT 1,399.
- Re-checked the rebased head `f45da2a9` outside the sandbox: build, vet, linux vet, test-compile, js-syntax, `ACCEPT_OK M1 outside`, QUICKSTART/verb/parity/app tests in cmd and daemon, verbs/appmanifest/surfacepage, verify_ail — all rc 0.
- Force-pushed with lease; the stale poller on `e69298f4` was killed.
- PR CI 3/3 on `f45da2a9` (event `pull_request`) → `MERGEABLE CLEAN`, `origin/dev` unmoved → merged `--match-head-commit` → **`9b11c617`**. Merge CI: merge CI 3/3 at attempt 1 (run 46169801018; race `cmd/ailang-worldd` 528.9 s, `host/daemon` 532.0 s, `host/verifygate` 534.5 s, `host/broker` 422.3 s, all under the 900 s bound — broker and verifygate, untouched by S9c, rose by similar amounts, i.e. runner variance). → **LANDED**.

**Found:**
- **Named-mutant rows a sandboxed planner cannot run were unmeasured, and nothing ran them before the verdict.** The 447 fix moved acceptance legs to the planner's stage but not mutant rows, so a "zero survivors" ledger with 0 of 74 outside rows executed reached the executor, the commit gate and the judge. The first outside run found 41, and the plan's own gate 5 was unmet at landing. Process fix below.
- The plan's `named-mutants.sh` crashes on macOS bash 3.2 (empty-array expansion under `set -u`) — an instrument failure that reads as "nothing ran".
- Attended sessions merged to `dev` mid-iteration (rows 274/275, new D-WORLD-123..129). The record and rebase absorbed them; the `mergeable`-first rule caught the conflict at the first missing-runs reading.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4 now has its first operator-visible no-terminal finish: a reviewed, key-approved local commit made by the runner, with checks and the commit SHA in status. Pushing, the PR and the finish record remain S10/S11.

**Ruled out:**
- Holding the merge for a round-2 test milestone. The judge, given every survivor, ruled it non-blocking with a precondition on S10; the effect is local, opt-in and fake-preset only.
- A dropped `pull_request` event (`mergeable` read first: CONFLICTING).
- Treating the identical 427 s cmd race readings as one run (415.5 s vs 425.7 s, distinct files).
- The 1,800 cap extension (M1 fit at 1,399).

**Next:** row 243 **V4 S9d** — a TEST-ONLY milestone that kills the 41 named survivors and judge-450 e12. Use a table-driven route-worker test with one perturbation before the claim (expect no claim and zero checks or outcomes) and one between the claim and the first check (expect refusal before the check, which needs a post-claim hook). Add the compiled Appendix P M2 `finish-status` mirror. Re-run the named set outside on the planner's stage under the process fix below. **S10 must not start until S9d lands.** D-WORLD-122 before S11.

## 451 — 2026-11-28 — row 243 V4 sprint 9d LANDED (PR #722, merge `abedb3b9`): THE S10 PRECONDITION IS MET — a test-only M1 kills 39 of the 41 S9c named survivors plus judge-450 e12 and proves the other 3 equivalent by double mutants; M2 applies the compiled read-only `service runner finish-status` mirror; 908 lines; judge sonnet PASS 88, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S9d, the record-450 Next (judge-450's hard precondition for S10).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 116 rows at pick, 1 OPEN (D-WORLD-122, default B, fakes). D-WORLD-129 was resolved by an attended session before this fire; D-WORLD-130/131 (daily OS v1 regroom) were filed and resolved A by attended sessions DURING it — row 243 V4 stays first, row 274 follows it.
- **Verified at `db8601b0`:** `git diff --stat 9b11c617 db8601b0 -- cmd host docs app` empty; S9c's compiled Appendix P M2 extracted (122 lines) and `/usr/bin/patch -p1 -E --dry-run` rc 0, no offset/fuzz/reject.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (39 comments; LEGACY watermark).
- Step 6a rc 0: 0 crash notices (control 107:4). 5 transcript-scan notices in the window: the four fires iterations 446–450 reported plus `world-1795875747-15818` (iteration 450's own fire, a whole-file fallback; key names in the private controlplane notice only). None for this fire's predecessor gap.
- No rotation (#635 created 2026-11-23; next Monday 2026-11-30).

**Gate 1:** local `dev` `9a40fe68` behind `origin/dev` `db8601b0`; read from origin. Skill drift: all 14 skill files byte-identical to origin (resolved symlink). Dev CI at `db8601b0`: race and verify `success`, host gate pending (docs-only merge). Open own-account PR #715 attributed to the attended row-274 session (not this loop's), left alone.

**Routing evidence:**
- Resolver followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc). Codex probe rc 0.
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool (`sonnet`, foreground). No role failed to spawn.
- Token use: controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` 648,115 · executor `codex:gpt-6.2-sol` 45,554 · evaluator Agent `sonnet` 122,321.
- Judge independence: cross-vendor (Anthropic sonnet vs OpenAI codex author). Metered: $0.00.
- Worktrees via `mission-worktree.sh` (sprint, base, judge `eval/world-iter451-r1`, merge-check, record).

**Baseline** (pristine `db8601b0`, outside the sandbox, isolated `AILANG_STATE_DIR`, during the planner): store/authority/agentrun plain+race, verifygate, verbs, broker, surfacepage plain+race, checkrun/worktree race 0; cmd-plain 12 (the 11 row-271 e2e + load-sensitive `TestOperatorWorktreeWindow`, under load ~28); daemon-plain 4; daemon-race 5.

**Planner** (~70 min, rc 0):
- M1 test-only, 750 lines (`operator_finish_route_test.go` +610/−3, `operator_finish_tree_test.go` +36, `surface_operator_finish_test.go` +101); M2 158 (S9c's compiled mirror + its route-test assertions); zero production hooks — the post-claim perturbation uses the existing verified-claim and worker seams.
- §7 executed verbatim (`APPLY_ACCEPT_SNAPSHOT_OK M1/M2`, `FINAL_APPLY_RC 0`); controller round trip `diff -r` rc 0 for cmd, host and docs at both stages.
- The 41 survivors' `path/old/new/occurrence/package` byte-identical to iteration 450's `mutants.json` (controller-checked); only a `required_subtest` was added, which makes a kill stricter.
- It found one premise false: a wrong-store request answers 503 `RunnerUnavailable` (removing the check exposes the store's 400), and the row pins the observed behaviour.

**Outside legs on the planner's stage BEFORE the executor (iteration-450 process fix, first use):**
- M1 focused: `ACCEPT_OK M1 outside` / `outside-race` / `outside-1777`; `RACE_BUDGET cmd min=9.53s cap=15s`, `daemon 0.49s cap=12s` (one reading each). Named, 166 ids (1,936 s): **137 KILLED, 4 EQUIVALENT-PROVEN, 5 SURVIVED — all declared `live` controls (e25, j35, m1-sibling-{completed-launch, finish-preset-name, cas-heartbeat-owner}), 20 M2 skips.** Of the 41 + e12: 39 KILLED, 3 EQUIVALENT-PROVEN.
- M2 focused: accept legs OK; `RACE_BUDGET cmd 2.22s`, `daemon 0.44s`; named 20/20 `s9d-cli-*` KILLED.
- M2 chrome: `TestOperatorStartWalkthroughInChrome` PASS (3.15 s).
- Guard sweeps (whole verifygate + broker): red once on `host/broker TestAilangRunCapsOnTheToolBinary` (M1 stage) and once on `host/verifygate TestMissionConfigDefaultFlowIntegration` (chrome leg), clean on the M2 focused run — both on the load-sensitive list, neither package depends on an S9d file.

**Executor** (~5 min): `FINAL_APPLY_RC 0`; snapshots 3/0/3 and 6/0/6, manifests verified, `cmp`-equal 3/3 and 6/6 to the stages (controller re-checked).

**Commit gates (no sweep beside them):** **M1 `5925552f`** (NUMSTAT 750; non-test production diff empty) and **M2 `688c11e5`** (NUMSTAT 908), each on `ACCEPT_OK … outside` + `COMMIT_GUARDS_OK`, first attempt.

**Controller sweep** on `688c11e5` (judge worktree bytes): pristine skip-11 cmd race base-extra (360 s), then whole `gates.sh … M2 outside` (2,200 s): every compare OK except `compare-broker-plain NEW FAIL SET` = `TestAilangRunCapsOnTheToolBinary` → `GATE_RESULT issue=1`. Attributed load-sensitive (3 of 6 guard/whole runs this iteration; PASS alone 2/2 in the judge's re-runs; on the charter's load-sensitive list). Whole cmd race 350.9 s, daemon race 477.1 s (judge's reading).

**Judge** (Agent `sonnet`, ~61 min): **PASS 88** (28/26/18/9/7), 0 blocking.
- Hand-applied 40 survivor ids (not via `mutate.py`): all killed in the row that targets the branch, on a refusal assertion; the S10-precondition set fully covered.
- The 3 equivalences: each sibling guard refuses the same input at the same or an earlier boundary; doubles fail their required subtest; siblings alone survive.
- Non-vacuity: weakening single state legs left every credited mutant dying (each is double-guarded by class and state); a discriminating claim-then-refuse mutant is caught only by the state assertion, so the "no claim / unchanged row" leg is load-bearing. Counter, effect-trace and bare-HEAD legs not individually discriminated.
- M1 test-only confirmed; 4 existing lines removed, all strengthened. Census unchanged with a firing control. QUICKSTART command run exactly as printed.
- Race: cmd +3.8 s for both M1 and M2 (minimum readings 10.78 s / 10.81 s — the planner's "M2 lower than M1" was noise), daemon +0.4 s.
- Own M2 mutants 12: 8 killed, 2 live controls lived, **2 real survivors: x10** (finish-status's read-only credentials open → read-write) and **x4** (raw lookup error instead of the "missing" error). **May S10 start? Yes**, carrying x10.
- Controller reproduced x10 first-party (the M2 open at `operator_finish_runner.go:361` → `OpenCredentials`: `TestOperatorFinishRouteWorker` ok 7.2 s) and found the pre-existing S9c open at `:152` survives the same way; tree restored byte-identical.

**Gate 3b:**
- Attended merges #718–#724 moved `dev` `db8601b0` → `dc3977db` mid-iteration (row 274 M1b-2/3, row 188 N3 desktop shell, QUICKSTART §22, the D-WORLD-130/131 regroom). Overlap with S9d: `docs/QUICKSTART.md` only, auto-merged; `mergeable` → `MERGEABLE CLEAN`.
- Controller merge-check on a scratch merge of `dc3977db` + `688c11e5`: build, vet, full test-compile, and the finish/commit/QUICKSTART/app tests in cmd and daemon — all rc 0.
- PR #722 CI 3/3 on `688c11e5` → re-read `MERGEABLE CLEAN`, `origin/dev` unmoved → merged `--match-head-commit` → **`abedb3b9`**. merge CI 3/3 at attempt 2 (run 46193220734; attempt 1 red on `host/broker TestSeedRestartIgnoresASurvivingOldCopy/survivor` only — a charter-listed load-sensitive test in a package S9d does not touch, green on the parent `dc3977db` and 5/5 locally on the identical merge tree; `rerun --failed` → all three jobs success) → **LANDED**.

**Found:**
- **The 450 process fix worked on first use.** Running the named set outside on the planner's stage before the executor turned the planner's 41 `PENDING-OUTSIDE` rows into measured verdicts before anything was committed; the judge then spent its time on independent re-application and non-vacuity instead of discovering survivors.
- Controller error, corrected: the plan's §7 requires the executor to start at base with the plan files untracked; the controller committed them first (`d182027b`), then reset its own sprint branch to base before the executor ran, and re-committed the plan afterwards (`6eebc17b`).
- `TestAilangRunCapsOnTheToolBinary` was red in 3 of 6 broker runs on this loaded rig (load 8–32). It is already on the load-sensitive list; noting the rate.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4's no-terminal local finish now has every runner/route/status re-check pinned by a behavioural test, and a second read surface (`service runner finish-status`). S10 (the first remote effect) is unblocked.

**Ruled out:**
- Treating the 5 named-run `SURVIVED` lines as survivors: all five are declared `live` controls (must-live by design).
- Attributing the broker/verifygate guard reds to S9d: neither package imports an S9d file, the tests are on the load-sensitive list, and both passed on re-run and in both commit gates.
- A rebase before merge: `MERGEABLE CLEAN` plus a green local merge-check; merge CI is the certifying run.

**Next:** row 243 **V4 S10** — the linked V3 card, proof and pre-dispatch fence (the first remote-effect slice). Carry judge-451 x10 (assert read-only mode on both finish-runner credential opens) and x4, and judge-447 C-09/C-10/C-10b/C-01/C-02. D-WORLD-122 now reads RESOLVED A (`V4_PRESET_FILE=~/.ailang-world/presets/worldd.json`, attended, PR #725 merged during this fire); `mission_ledger_provenance.sh --id D-WORLD-122` returned rc 2 (`creation addition unavailable`) — an instrument failure, not a verdict — so nothing here acted on it; re-run provenance before S11's E5 probe. Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 452 — 2026-11-29 — row 243 V4 sprint 10 LANDED (PR #729, merge `3b9bc360`), outcome B: the linked-card gate is live on every V3 confirmation and the frozen linked V3 finish card record lands with no production caller; the carried judge findings x10, x4 and C-01/C-02/C-09/C-10/C-10b are pinned behaviourally; runner issuance, restart windows, read-back/own bytes, F6 and the Chrome second gesture move to S10b; 592 lines; judge sonnet PASS 88 [PRODUCT]

**Pick:** row 243 V4 S10, the record-451 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 124 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `3f75717b`): no S10 plan, branch, PR or worktree. `git diff --stat abedb3b9 3f75717b -- cmd host docs app` was empty, and `abedb3b9` is an ancestor. Quorum reader rc 0 (r2 PROCEED 3/3).
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (40 comments; LEGACY watermark).
- Step 6a rc 0: 0 crash notices (control 107:4). The 5 transcript-scan notices in the window are the same five iteration 451 reported (none new). Key names are in the private controlplane notice only.
- `mission-world` inbox: 0 unread. No rotation (#635 opened 2026-11-23; next Monday 2026-11-30).

**Gate 1:**
- Local `dev` `9a40fe68` was behind `origin/dev` `3f75717b`, so state was read from origin. The main checkout (Mark's untracked drafts) was not touched.
- Base `3f75717b…@2026-11-28T22:57:42Z`.
- Skill drift 0: all 14 files at the resolved symlink target match origin.
- Dev check-runs 3/3 green.
- Open own-account PR #727 is the attended row-275 session's; it was left alone.

**Routing evidence:**
- **Degraded fire.** `MISSION_ROUTING_NOTE`: the codex lane `gpt-6.2-sol` is over its daily ration (probe rc 75) for both planner and executor.
- Resolver output, followed verbatim:
  - planner `agent-tool opus fail-closed:env-pin` (`derive-planner-lane.sh` agreed);
  - executor `recipe claude:claude-haiku-5-5 declared:provider-pin`;
  - evaluator `agent-tool sonnet declared:alias-pin`;
  - no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table named the Agent tool for planner and evaluator and the `claude:` CLI recipe for the executor, so the executor ran as a nested `claude-sub -p` via `claude-role` (probe rc 0). **Every required role spawned; none failed to spawn; the REQUIRED judge ran on the Agent tool, foreground.**
- Token use:
  - controller `claude-opus-5-5` (session; tok: not reported);
  - planner Agent `opus`: 420,376 (165 tool calls, ~86 min);
  - executor `claude:claude-haiku-5-5`: 2 turns, in 6 / out 874 / cache read 64,526 / cache create 1,714;
  - evaluator Agent `sonnet`: 99,209 (32 tool calls, ~9 min).
- Judge independence: **model-level only, FLAGGED.** Planner opus, executor haiku and judge sonnet are all Anthropic because the codex lane was out of ration (D-WORLD-48: a different provider is preferred, not required).
- Metered: **$0.00** (no quorum, no metered lane; the haiku run is subscription OAuth with the API keys stripped).
- Worktrees came from `mission-worktree.sh`: sprint, base, judge `eval/world-iter452-r1`, merge-check and record.

**Baseline** (pristine `3f75717b`, outside the sandbox, isolated `AILANG_STATE_DIR`, during the planner):
- 0 failures: store, authority and agentrun plain and race; verifygate; verbs; broker; surfacepage plain and race; checkrun race; worktree race.
- cmd-plain 11 (the row-271 e2e tests); daemon plain 3; daemon race 3.

**Planner** (Agent `opus`, unsandboxed, foreground). Plan and JSON committed as `ecdb1566` after the executor ran.

Outcome B:
- S10 = M1 73 (test-only) + M2 519 = **592**, far under the 1,400 cap.
- The cut was set by evidence, not by lines: four design premises measured false at this base (plan §1.5).
  - The runner's auth probe runs the label lookup and discards the result (`operator_finish_auth.go:81-91`), but the V3 scope needs it (`episode_finish.go:422-430`).
  - Two canonical finish argv orderings exist (`host/approval/operator_action.go:95-110` vs `episode_finish_surface.go:51-69`).
  - `NextOperatorFinish` never revisits a committed action (`host/store/operator_finish.go:84-92`).
  - C-02 cannot be observed on the served page.
- Landing issuance without its restart recovery would have cut a recovery gate, so issuance is specified, not compiled, as **S10b** (plan §8).

What S10 lands:
- **M1** pins x10 by holding the real writer lock, so a read-write open fails. That covers both targeted opens plus the consume-path open.
- M1 pins x4 with a scan error that is not "not found", C-09/C-10/C-10b with 1 s settle windows, and C-01/C-02 by running the served `app.js` in Chrome.
- **M2** adds `LinkOperatorFinishCard` and the `OperatorFinishCard` read-back, with no production caller.
- M2 also adds the **live** gate `ErrOperatorCardUnlinked`: the daemon read before any decision (C8b) and `ConsumeVerbRequest`'s transaction (schema ≥ 10).

Measured by the planner itself (it was unsandboxed, so no row is `PENDING-OUTSIDE`):
- Named ledger: M1 9 KILLED + 2 must-live. M2 42 KILLED, 1 EQUIVALENT-PROVEN (triple `s10-link-commit-decode`), 3 must-live.
- Whole compares on the M2 stage: all equal base (`GATE_RESULT issue=0`). Whole race cmd 392.7 s, daemon 526.3 s.
- Race added (minimum of 3 paired readings): cmd 0.00 s, daemon 1.39 s.
- Chrome PASS. §7 executed verbatim → `FINAL_APPLY_RC 0`.
- **Controller round trip** (`ctl_roundtrip.sh M1 M2`) on a fresh `git archive 3f75717b`: `diff -r` rc 0 for cmd, host and docs at both stages.
- Two `SURVIVED` lines in the M2 ledger are the singles of the triple equivalence, and the `WRONG-ROW` line is its sibling, killed at its own `commit-failed` row. All three are as the plan declares.

**Executor** (`claude-haiku-5-5`, ~1 min): `FINAL_APPLY_RC 0`. Snapshots 2/0/2 and 7/0/7, manifests verified, and every file `cmp`-equal to the planner's stages (checked by the controller).

**Commit gates:**
- **M1 `e5a81edb`** (NUMSTAT 73; non-test diff empty).
- **M2 `7d12c827`** (NUMSTAT 592).
- Each passed `ACCEPT_OK … outside` + `outside-1777` + the Chrome walkthrough + the broker subprocess test; M2 also printed `COMMIT_GUARDS_OK` (whole verifygate + broker). Both first attempt.
- HEAD files `cmp`-equal to the M2 snapshot.

**Judge** (Agent `sonnet`, ~9 min): **PASS 88** (27/27/18/8/8), 0 blocking.
- All four premises REAL at the cited lines.
- The live gate is existing-user safe:
  - Standalone V3 cards confirm and consume unchanged in every row.
  - Schema-9 stores are unaffected.
  - A linked card whose action was cancelled, expired, went uncertain, changed owner or changed `v3_id` is refused 409 at both layers with no state change. A store error returns 500.
- Carried findings each killed in the targeted row. Its report lists 29 of its own M2 mutants (j01–j28 plus j09b): 26 killed, including the j16 must-die control, and 3 survived (j06, j09, j14), judged equivalent or unreachable. Its chat summary said 25 / 22; the file is the record.
- Residuals for S10b:
  - The C14-then-cancel window: the world decision is recorded but the V3 row stays unconsumed, and `cancelled-before-consume` asserts only credentials state.
  - A delayed click past the 1 s settle window survives (1500 ms).
  - C-01/C-02 share one conjoined assertion.
- **May this land? Yes.**

**Controller re-measured the judge** (a 9-minute, 32-call judgement is short for 29 mutants):
- Its on-disk log disagrees with its report in three places:
  - j06 "SURVIVED" with the edit **never applied** (`count 0`);
  - j07 shows `APPLY-FAIL`, but the report credits it KILLED;
  - j21–j28 left no file.
- The controller ran its own five mutants on the judge worktree. The unmutated control was rc 0.
  - j07's intent (owner bind → always true): KILLED at `owner`.
  - j22 (C8b off): KILLED at `cancelled`.
  - j28 (guard query error swallowed): KILLED at `store-error`, HTTP 200.
  - A linked-count mutant (`linked > 1`): KILLED at `cancelled`.
  - j06 applied properly (`'confirmed'` added to the link state set): **SURVIVED**. A `confirmed` action cannot yet hold an observed commit step, so this is defence in depth and non-blocking; carried to S10b.
- Tree restored clean. The judge's conclusions hold; its instrument did not.

**Gate 3b:**
- Attended PR #727 (row 275 S1: law inventory + semantic-share CI check; touches `host/broker` and `host/store/store.go`) merged mid-iteration → `dev` `1d032152`. No file overlap with S10.
- Controller merge-check on a scratch merge of `1d032152` + `7d12c827`: all rc 0. It covered build, vet, full test-compile, whole `host/store`, focused daemon and cmd, Chrome, both semantic-share steps and `verify_ail.sh`.
- PR #729 attempt 1 red on `host/broker TestSeedRestartIgnoresASurvivingOldCopy/survivor` only (`exec_seed_test.go:656`).
  - It is on the charter's load-sensitive list, and it is the same subtest as iteration 451's merge attempt 1.
  - `exec_seed*.go` is untouched by S10 and by #727, the test passed 5/5 locally on the merge tree, and `1d032152` is green.
  - `rerun --failed` → attempt 2 **3/3**.
- `MERGEABLE CLEAN`, `origin/dev` unmoved → merged `--match-head-commit` → **`3b9bc360`**. merge CI 3/3 at attempt 1 (run 46209912391: race, host build + test and ailang-code verify gates all success) → **LANDED.**

**Found:**
- **An unsandboxed planner closes the 450 process gap by construction.** Every named row was measured on the stage before the executor, with nothing deferred.
- **The judge's mutation instrument can report a survivor for an edit that never applied.** Its `mut.sh` prints `count 0` and the verdict line in an order that reads as SURVIVED, and transcript-only results leave no ledger. This is instance 1. The fix would be a judge-directive rule: a non-applied edit is INSTRUMENT FAILURE, and every mutant result goes to a file. Recorded here, not yet a process change (one instance).
- `TestSeedRestartIgnoresASurvivingOldCopy/survivor` has now gone red on GitHub in two consecutive iterations (451 merge attempt 1, 452 PR attempt 1), each time green on rerun. It is already on the load-sensitive list; noting the rate.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved.
- Row 243 V4's finish now has a durable record for the linked V3 card and a fence on every V3 confirmation.
- The runner that issues and reads back the card (S10b) is next; then S11, the first remote write.

**Ruled out:**
- **Landing the runner issuance in S10 to use the cap's headroom:** three premises it depends on are false at this base, and landing it without its restart recovery would cut a gate the design forbids cutting.
- **Attributing PR CI's broker red to S10 or #727:** no S10 or #727 file in `exec_seed*`, 5/5 locally on the merge tree, parent green, rerun green.
- **Taking the judge's j06/j07 entries as measured:** re-measured first-party above.

**Next:** row 243 **V4 S10b** (plan §8):
- runner issuance: the first `LinkOperatorFinishCard` caller, one new `PutVerbRequest` caller;
- restart windows, with a selector that revisits committed actions;
- read-back and own bytes;
- the F6 pre-dispatch fence;
- the Chrome second gesture.

Settle premises 1–3 with tests first. Carry judge-452's C14-then-cancel residual (assert the world store), the C-01/C-02 split, a continuous settle check and the j06 defence-in-depth note. Re-run D-WORLD-122 provenance before S11's E5 probe. Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 453 — 2026-11-29 — row 243 V4 sprint 10b LANDED (PR #731, merge `fb2d1a1c`), outcome B, round 2: the runner issues the linked V3 finish card after its local commit and recovers both restart windows across a new runner process without superseding a live competitor; the four S10 premises are settled with tests and judge-452's residuals closed; read-back, F6 and the Chrome second gesture move to S10c; 1,117 lines; judge sonnet FAIL 66 → PASS 86 [PRODUCT]

**Pick:** row 243 V4 S10b, the record-452 Next and the head of the D-WORLD-130 loop track (243 V4 → 274 M1b-3 → …).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 124 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `64018078`): no S10b plan, branch, PR or worktree; `git diff --stat 3b9bc360 64018078 -- cmd host docs app` empty. Design r1 quorum r2 PROCEED 3/3 stands (the S10 plan §8 is the scope).
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (42 comments; LEGACY watermark).
- Step 6a rc 0: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, the same five iterations 451–452 reported (fires `world-1795730668-41608`, `world-1795769251-75944`, `world-1795786215-30397`, `world-1795842267-52962`, `world-1795875747-15818`); key names are in the private controlplane notice only.
- `mission-world` inbox: 0 unread. No rotation (#635 opened 2026-11-23; next Monday 2026-11-30).

**Gate 1:**
- The main checkout `dev` was 66 behind `origin/dev`; fast-forwarded with `merge --ff-only` after confirming none of Mark's four untracked paths exists in origin (they are untouched). Base `64018078…@2026-11-29T02:57:57Z`.
- Skill drift 0: all 14 files at the resolved symlink target match origin.
- Dev check-runs 3/3 green on `64018078`. No open own-account PR.

**Routing evidence:**
- **Degraded fire.** `MISSION_ROUTING_NOTE`: codex `gpt-6.2-sol` over its daily ration (probe rc 75) for planner and executor.
- Resolver output, followed verbatim: planner `agent-tool opus fail-closed:env-pin` (`derive-planner-lane.sh` agreed); executor `recipe claude:claude-haiku-5-5 declared:provider-pin` (probe rc 0); evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies": planner and evaluator ran on the Agent tool (foreground, then resumed by `SendMessage` for round 2), the executor as the table's `claude:` CLI recipe via `claude-role`. **Every required role spawned; none failed to spawn; the REQUIRED judge ran in both rounds.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner Agent `opus` 484,748 (r1, 187 tool calls, ~103 min) + 103,516 (r2, 43 calls, ~43 min); executor `claude:claude-haiku-5-5` r1 2 turns, in 6 / out 1,088 / cache read 64,860 / cache create 1,906; r2 in 6 / out 1,259 / cache read 75,678 / cache create 21,042; evaluator Agent `sonnet` 171,201 (r1, 66 calls, ~42 min) + 26,043 (r2, 7 calls, ~4 min).
- Judge independence: **model-level only, FLAGGED** (opus planner, haiku executor, sonnet judge, all Anthropic; D-WORLD-48 prefers, does not require, a different provider).
- Metered: **$0.00** (no quorum, no metered lane; the haiku runs are subscription OAuth with the API keys stripped).
- Worktrees from `mission-worktree.sh`: sprint, base, judge `eval/world-iter453-r1`, record.

**Baseline** (pristine `64018078`, outside the sandbox, isolated `AILANG_STATE_DIR`): 0 failures in store, authority and agentrun plain and race, verifygate, verbs, broker, surfacepage plain and race, checkrun race, worktree race; cmd-plain 11 (row-271 e2e); daemon plain 3; daemon race 3.

**Planner round 1** (Agent `opus`, unsandboxed, foreground) → plan `e603d810` (committed after the executor), **outcome B**:
- **M1** (401): premise 1 — the pinned readiness probe returns the label observation from its one `gh label list` call (`TestOperatorFinishAuth`, six label rows); premise 2 — one canonical V3 finish argv, the CLI's (`TestOperatorFinishVerbArgv`); premise 3 — the bounded selector `NextOperatorFinishCard` (`TestNextOperatorFinishCard`, 15 rows); premise 4 — the journal → `finishCheckResult` body adapter with byte parity against the terminal render (`TestOperatorFinishBodyChecks`). Judge-452: `cancelled-before-consume` asserts exactly one orphan world decision and a 409 retry (C14-then-cancel accepted under design §9 RV1/RV2, inert because readers reach a decision only through the consumed row's `decision_ref`); C-01/C-02 split into named reads; a continuous 20 ms × 2 s settle kills 1500 ms and transient clicks; j06 EQUIVALENT-PROVEN by `double-j06` (a confirmed action has no owner by schema CHECK).
- **M2** (500; 901 cumulative): runner issuance after `local-commit-done` (freeze → `LinkOperatorFinishCard` → the one new `PutVerbRequest`), restart re-put of an absent row from frozen bytes, write refusals keep the commit, status names the card, QUICKSTART line run as printed.
- Two premises found false while compiling: the PR title is the commit subject (`operator_finish_manifest.go:61-62`); `PutVerbRequest` supersedes the episode's pending request (`host/store/verb_requests.go:136`).
- Its ledgers: M2 77 ids, 72 KILLED, 1 EQUIVALENT-PROVEN, 2 must-live. Race added (min of 3): cmd +3.65 s, daemon +0.05 s. Chrome PASS (+2.34 s from the 2 s settles). §7 executed verbatim → `FINAL_APPLY_RC 0`. **Controller round trip** on a fresh `git archive 64018078`: `diff -r` rc 0 for cmd, host and docs at both stages.

**Executor r1** (`claude-haiku-5-5`): `FINAL_APPLY_RC 0`; snapshots 13/0/13 and 16/0/16, manifests ok, every file `cmp`-equal to the stages. **M1 `7092255e`** (NUMSTAT 401) and **M2 `1a314398`** (901), each on `ACCEPT_OK … outside` + `outside-1777` + Chrome + the broker subprocess test, M2 `COMMIT_GUARDS_OK` (semantic_share 10/10); HEAD files `cmp`-equal to the snapshots. PR #731 CI 3/3 on `1a314398`.

**Judge round 1** (Agent `sonnet`, ~42 min): **FAIL 66** (13/21/15/9/8).
- **Blocking:** restart windows do not survive a real runner restart — `NextOperatorFinishCard` filtered `owner = h.Owner.Nonce`, a `rand.Text()` drawn per process start (`operator_runner.go:86`); the tests restarted with the same nonce. Fails closed, but S10b item 2 was not delivered and the QUICKSTART restart sentence was false.
- **Controller verified it first-party:** the selector SQL (`operator_finish_card.go:145-160`), its only caller (`cmd/…/operator_finish_card.go:65`), and that the only `SET owner` in `host/store` is the claim (`operator_cas.go:147`, `state='confirmed'` only).
- Non-blocking: first issuance superseded a pending request for the episode; the re-put competitor check was a separate read from the put; status stale after a key confirms; survivors (selector `ExpiresAt-1`, ordering, put timestamp, Protected).
- Its ledger: 65 mutants, 41 KILLED, 11 SURVIVED, 13 INSTRUMENT-FAILURE — every edit hash- and pattern-checked first (the 452 instrument rule, first use; no non-applied edit was scored).

**Round 2** (planner resumed by `SendMessage`, ~43 min) → plan `c7d2a6dd`, **M3** (304 lines against `1a314398`; cumulative 1,117):
- Selector by the action's recorded owner, as `NextOperatorFinish` does; `liveRunner` inside both the link and the put writers, so only the kernel-lock holder's live heartbeat may act; a dead owner's action is recovered under its recorded owner; nothing rewrites owner or generation. The route test restarts with a new nonce before first issuance and before each re-put.
- `linkedCardPut` inside `PutVerbRequest`'s transaction, before the supersede, through the same single call site: a linked card is refused (`ErrVerbRequestCompetitor`) over a live unconsumed competitor; standalone puts still supersede; an expired competitor no longer holds a re-put (a defect M2's selector had).
- Truthful issued-card status ("…the runner does not read it back yet"), QUICKSTART run as printed.
- M3 ledger 94 ids: 87 KILLED, 1 EQUIVALENT-PROVEN, 3 must-live, 0 instrument failures; one real survivor **`m3-link-err`** (drop the link's error return, then put). Census: `PutVerbRequest` stays 2, `operatorCardLive` 2 → 3. Race added (min of 3): cmd 0.00 s, daemon +1.51 s. `apply-r2` rehearsal `FINAL_APPLY_RC 0`; whole compares stopped at the controller's request for slot time (cmd-plain 11 = base; daemon plain/race 4 = base + load-sensitive `TestSeToolsRunBenchmarkTasksEndToEnd`; cmd-race, verifygate and broker whole left PENDING; CI ran them).
- **Executor r2** `FINAL_APPLY_RC 0`, 17/17 `cmp`-equal. **M3 `6addb5f5`** on `ACCEPT_OK` outside/1777, Chrome, `COMMIT_GUARDS_OK` (semantic_share 10/10), NUMSTAT 1,117.

**Judge round 2** (resumed, ~4 min): **PASS 86** (25/25/18/9/9), 0 blocking. Restart fixed (its round-1 probe is now the repo's own test); `liveRunner` mutants in either writer and an any-live-owner mutant die; seven competitor-guard mutants die; `m3-link-err` confirmed a regression hazard, not a live bug (an ignored link error would put an unlinked card that supersedes); 16 own mutants, 12 KILLED, 3 SURVIVED (`m3-link-err`, two judged equivalent), 1 compile failure not counted. UNMEASURED: a schema-9 put through the guard, a real second runner process. **May this land? Yes.**

**Controller re-measured the judge** (a 4-minute, 7-call round is short): on the judge worktree, unmutated controls rc 0; competitor check off → KILLED `TestPutLinkedVerbRequest/live-competitor`; put-writer `liveRunner` off → KILLED `card/live-owner-not-stolen`; owner filter restored → KILLED on every `card/*` row; tree restored clean. The verdict holds.

**Gate 3b:** PR #731 on `6addb5f5` CI 3/3 at attempt 1 (longest package times cmd 302.7 s, daemon 372.3 s, under the 900 s race bound) → `MERGEABLE CLEAN`, `origin/dev` `64018078` unmoved → merged `--match-head-commit` → **`fb2d1a1c`**. Merge CI 3/3 at attempt 1 (run 46235442976: race, host build + test and ailang-code verify gates all success) → **LANDED.**

**Found:**
- **The judge-452 instrument rule held on first use:** both judges recorded non-applied or non-compiling edits as INSTRUMENT-FAILURE (13 in round 1, 1 in round 2) instead of scoring them.
- **Same-nonce restart tests are a vacuous class.** A test that "restarts" by re-running the loop in one process keeps the per-process identity, so it cannot see an identity-scoped selector. The round-2 tests change the nonce. Instance 1; recorded, not yet a process change.
- **Resuming the round-1 roles by `SendMessage` made round 2 cheap** (planner ~43 min, judge ~4 min) because both kept their context; the controller's re-measure is what makes a short judge round trustworthy.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4's no-terminal finish now issues its linked V3 card durably after the local commit and recovers across a runner restart; S10c (read-back, F6, Chrome) then S11 (the first remote write) remain.

**Ruled out:**
- **Landing round 1 on CI green:** the judge's blocker was real (verified first-party) and contradicted the QUICKSTART text.
- **Adopting a dead owner's action by rewriting owner/generation:** S10's linked-card gate requires the action and card owners to match; recovery under the recorded owner with a live-heartbeat check matches existing start recovery (planner-cited `operator_start_recovery.go:190-191, 206`; the judge accepted it).
- **Taking the 4-minute round-2 verdict as measured:** re-measured with three controller mutants above.

**Next:** row 243 **V4 S10c** (plan §8): read-back with the runner's own bytes (`pollVerbRequest`, `authority.RecheckVerb`, `readBackFinishDecision` through `OperatorFinishCard`), the F6 pre-dispatch fence, and the linked card in Chrome as a second key gesture; plan items 1–2 with S11's push reservation. Carry `m3-link-err` (a link-only failure row, or require the link receipt before the put), the untested Protected field, and the judge's UNMEASURED schema-9 and second-process items. Re-run D-WORLD-122 provenance before S11's E5 probe. Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 454 — 2026-11-29 — row 243 V4 sprint 10c LANDED (PR #733, merge `0c1e09e3`), outcome B: the runner reads back the confirmed linked V3 finish card with its own frozen bytes, runs the F6 pre-dispatch fence and writes one durable local push reservation (no remote effect); judge-453's carried findings closed (`m3-link-err` killed, Protected pinned, schema-9 put pinned); the Chrome second gesture moves to S10d; 735 lines; judge sonnet PASS 86 [PRODUCT]

**Pick:** row 243 V4 S10c, the record-453 Next and the head of the D-WORLD-130 loop track (243 V4 → 274 M1b-3 → …).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 124 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `d32a3bf9`): no S10c plan, branch, PR or worktree; `git diff --stat fb2d1a1c d32a3bf9 -- cmd host docs app` empty. Design r1 quorum r2 PROCEED 3/3 stands (the S10b plan §8 is the scope).
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (43 comments; LEGACY watermark).
- Step 6a rc 0: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, the same five iterations 451–453 reported (fires `world-1795730668-41608`, `world-1795769251-75944`, `world-1795786215-30397`, `world-1795842267-52962`, `world-1795875747-15818`); key names are in the private controlplane notice only.
- `mission-world` inbox: 0 unread. No rotation (#635 opened 2026-11-23; next Monday 2026-11-30).

**Gate 1:**
- The main checkout `dev` was 2 behind `origin/dev`; fast-forwarded with `merge --ff-only` after confirming none of the four untracked paths exists in origin (they are untouched). Base `d32a3bf9…@2026-11-29T07:27:50Z`.
- Skill drift 0: all 14 files at the resolved symlink target match origin.
- Dev check-runs on `d32a3bf9`: verify gate success, the other two pending at read (the record merge). No open own-account PR.

**Routing evidence:**
- **Degraded fire.** `MISSION_ROUTING_NOTE`: codex `gpt-6.2-sol` over its daily ration (probe rc 75) for planner and executor.
- Resolver output, followed verbatim: planner `agent-tool opus fail-closed:env-pin` (`derive-planner-lane.sh` agreed); executor `recipe claude:claude-haiku-5-5 declared:provider-pin` (probe rc 0, `ok`); evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies": planner and evaluator ran on the Agent tool (foreground), the executor as the table's `claude:` CLI recipe via `claude-role`. **Every required role spawned; none failed to spawn; the REQUIRED judge ran.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner Agent `opus` 431,981 (173 tool calls, ~69 min); executor `claude:claude-haiku-5-5` 3 turns, in 6 / out 1,428 / cache read 75,325 / cache create 21,044; evaluator Agent `sonnet` 138,060 (47 calls, ~16 min).
- Judge independence: **model-level only, FLAGGED** (opus planner, haiku executor, sonnet judge, all Anthropic; D-WORLD-48 prefers, does not require, a different provider).
- Metered: **$0.00** (no quorum, no metered lane; the haiku run is subscription OAuth with the API keys stripped).
- Worktrees from `mission-worktree.sh`: sprint, base, judge `eval/world-iter454-r1`, record.

**Baseline** (pristine `d32a3bf9`, outside the sandbox, isolated `AILANG_STATE_DIR`): 0 failures in store, authority and agentrun plain and race, verifygate (306 s), verbs, broker (265 s), surfacepage plain and race, checkrun race, worktree race; cmd-plain 11 (row-271 e2e); daemon plain 3; daemon race 4 (the three SeTools reds plus load-sensitive `TestSeToolsRunBenchmarkTasksEndToEnd`).

**Planner** (Agent `opus`, unsandboxed, foreground, ~69 min) → plan `eb353bda`, **outcome B**:
- **Durable outcome decided first: (i) the push reservation.** Schema 10 already admits a `push` step in phase `reserved` with no receipt (`host/store/operator_schema.sql:49-61`), so no migration; the existing `ReserveOperatorStep` cannot serve because it requires `state IN ('claimed','running') AND expires_at > now` (`host/store/operator_steps.go:36`) — both verified first-party by the controller.
- **M1** (88): `putFinishCard` reads the link receipt back and puts that receipt's row (`m3-link-err` KILLED by the new `card/link-conflict`, a link-only failure forced by a concurrent generation move); `card/protected-freeze` pins Protected in prompt and body; `TestOperatorFinishLinkedCardSchema9` pins the standalone supersede on a real schema-9 store (`s10c-guard-v9` KILLED). A real second runner process stays UNMEASURED, with its bound stated (plan §1.5).
- **M2** (657; 735 cumulative): `issueFinishCard` → `readBackFinishCard` (`pollVerbRequest` with a `verbOwn` built only from `OperatorFinishCard` → `authority.RecheckVerb` → `readBackFinishDecision` over the card's own scope) → `finishPreDispatchFence` (remote, branch, HEAD = card SHA, subject = title, recomputed body) under the episode lock → `ReserveOperatorFinishPush` (one transaction: the awaiting action at its CAS under its recorded owner, the frozen `v3-card` receipt, the V3 row's own bytes/digest/challenge/expiry approved by the named key with the named decision; one `push` step `<request>@<decision>`; generation +1; admitted only while `now < card.ExpiresAt`). The selector stops offering the card once reserved (`readback/once`). The journal projection shows `push`; `finishRefusal` names the two new classes; status and QUICKSTART print the verified line.
- **Premise found false:** "read-back must accept an approval whose recorded scope (+900 s) is older than the card" — the card lives 600 s (`host/approval/verb.go:25`) and the scope +900 s from the same freeze clock (`cmd/ailang-worldd/episode_finish.go:429`), so the scope always outlives the card (controller-verified at both lines; judge confirmed, including the re-put path).
- Census (base → M2, positive control `injected=1`): `ReserveOperatorFinishPush`, `readBackFinishCard`, `finishPreDispatchFence` 0→1; `pollVerbRequest` 1→2; `readBackFinishDecision` 1→2; `OperatorFinishCard` 1→2; `liveRunner` 2→3; `PutVerbRequest` 2, `finishReusableApproval` 1, `authority.RecheckVerb` 1 and every push/label/PR/record/detach/revoke seam unchanged; subprocess and context-root sites 90, identical list.
- Its ledger: 69 ids — 55 KILLED, 5 EQUIVALENT-PROVEN multis (7 single halves survive alone, as required), 2 must-live, 0 instrument failures on the final run. Race added (min of 3): cmd +0.00 s, daemon +0.00 s. Chrome: M2 changes no browser input (6/8 stage vs 7/8 base passes; every failure the same pre-finish load-dependent step at `operator_browser_chrome_test.go:224`). §7 executed verbatim → `FINAL_APPLY_RC 0`. **Controller round trip** on a fresh `git archive d32a3bf9`: `diff -r` rc 0 for cmd, host and docs at both stages.

**Executor** (`claude-haiku-5-5`): `FINAL_APPLY_RC 0`; snapshots 4/0/4 and 13/0/13, manifests ok, every file `cmp`-equal to the stages. **M1 `a4528e9a`** (NUMSTAT 88) on `ACCEPT_OK … outside` + `outside-1777` + the broker subprocess test. **M2 `48efbb48`** (735): attempt 1 **refused** on `COMMIT_GUARDS NEW FAIL SET: host/broker TestPublisherErrorRedactsTheSecretAndKeepsTheMarker` — the fake validator saw a stray `GET /` with no key beside the expected POST (`registry_publish_test.go:1533`); attributed before retrying: the test passes 3/3 alone on the M2 tree and 2/2 on base, and the extra request is a loopback interleaving, not a store behaviour (broker imports `host/store`, but S10c adds only a writer and a journal kind). Attempt 2, unchanged: `ACCEPT_OK` outside/1777, `COMMIT_GUARDS_OK` (semantic_share 10/10). HEAD files `cmp`-equal to the snapshot. PR #733 CI 3/3 on `48efbb48`.

**Judge** (Agent `sonnet`, ~16 min): **PASS 86** (26/26/18/8/8), 0 blocking.
- Own bytes: served-row digest, challenge and expiry substitutions each KILLED in their named rows; `revoked-key` pins the current-key recheck; `finishReusableApproval` stays 1.
- F6: remote, branch, HEAD and body each killed by their own row; F6 removed entirely killed; title not independently killable (equivalent: HEAD = card SHA pins the subject).
- Carried findings hand-applied: `m3-link-err` KILLED (incl. `card/link-conflict`), Protected dropped from prompt and body each KILLED, schema-9 boundary KILLED; the second-process UNMEASURED bound judged honest.
- Premise confirmed; `readback/reserved` restarts with a new nonce and reserves in the card's last second; owner-rewrite mutant dies.
- Its ledger: 63 lines, 45 KILLED, 12 SURVIVED (equivalent/redundant plus 2 must-live), 6 INSTRUMENT-FAILURE (compile errors, each redone as a compiling variant). Non-vacuity: generation assertion load-bearing; M2 read-back stubbed (M1 kept) fails >13 named rows. Race added 0.7–2.3 s on the route worker. numstat M1 88, M2 735.
- Non-blocking carries: **N1** a confirmed card that expires before read-back leaves the action `awaiting-pr-confirmation` with no re-review step and a status line that still promises a read-back (commit kept, fails closed); **N2** a reserved push has no deadline of its own — S11 must re-check the card expiry and re-run F6 at dispatch and push the exact `card.SHA`; **N3** F6 title equivalent; **N4** `TestOperatorFinishRouteWorker` lets read-only `GET /v1/objects/*` reach the real daemon (narrow relaxation); **N5** `gofmt -l` flags `host/daemon/surface_conversation.go` (not in this diff).

**Controller re-measured the judge** (on the judge worktree, unmutated controls rc 0): reservation once-guard dropped → KILLED `reserved`; reservation expiry check removed and made `>` → each KILLED `expired`; F6 HEAD compare neutered → KILLED `f6-head-*`; F6 body compare off → KILLED `f6-body`; `v.outcome='approved'` dropped from the reservation WHERE → SURVIVED, **equivalent** by the schema CHECK `(outcome IS 'approved') = (approved_by IS NOT NULL AND … decision_ref IS NOT NULL)` (`host/store/credentials_schema.sql:132`); one first attempt was an INSTRUMENT-FAILURE (anchor matched twice), re-anchored. Tree restored clean. N1 reproduced by reading: pre-existing class (an expired unconfirmed S10b card was already never re-put); S10c adds the confirmed-but-late case; carried, not blocking.

**Gate 3b:** PR #733 on `48efbb48` CI 3/3 at attempt 1 → `MERGEABLE CLEAN`, `origin/dev` `d32a3bf9` unmoved → merged `--match-head-commit` → **`0c1e09e3`**. merge CI 3/3 at attempt 1 (run 46246847248: race, host build + test and ailang-code verify gates all success) → **LANDED.**

**Found:**
- **The durable-outcome question fit in the plan's §1.5 with evidence**: no migration was needed because schema 10 already reserved the step kind — measuring the schema before choosing (ii) saved a table rebuild.
- **A new load-sensitive broker test**: `TestPublisherErrorRedactsTheSecretAndKeepsTheMarker` reds when a stray loopback `GET /` reaches its fake validator during a whole-package run. Instance 1; recorded for the charter's load-sensitive list.
- **Controller slip, recorded:** the sprint branch was pushed before the Public-publish secret scan; the scan run immediately after on the exact pushed files was clean (15 files, hits 0, control ok). The PR body was scanned before publishing.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4's no-terminal finish now verifies the confirmed PR card with its own bytes, fences the worktree and durably admits the first remote write; S10d (Chrome) then S11 (the push, label, PR and record) remain.

**Ruled out:**
- **Option (ii), a new receipt step:** needs a schema-11 table rebuild for a receipt the design does not name, while schema 10 already holds the push reservation slot.
- **Reusing `ReserveOperatorStep`:** it requires an unexpired preparation proof and a claimed/running action; an awaiting action has normally outlived it.
- **Retrying the M2 commit gate blind:** attributed first (alone 3/3 on M2, 2/2 on base).
- **Taking the 16-minute judge round as measured:** re-measured with six controller mutants above.

**Next:** row 243 **V4 S10d** (plan §8, ≈ 330): the `confirmHref` status field and the action card's confirm link (asset hashes and CSP re-pinned), the live-Chrome finish flow with the V3 card as the second key gesture and its expiry row, judge-447 C-01's on-page form, QUICKSTART run as printed. Carry judge-454 N1 (a confirmed card that expires before read-back: truthful status and a re-review path) and N4; S11 must carry N2 (re-check card expiry and F6 at dispatch, push exactly `card.SHA`) and the UNMEASURED second runner process. Re-run D-WORLD-122 provenance before S11's E5 probe. Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 455 — 2026-11-29 — row 243 V4 sprint 10d LANDED (PR #738, merge `ebc24f84`), outcome B: a linked finish card that expires before read-back now expires its action (judge-454 N1: owner freed, commit kept, truthful re-review status) and the route test proxies only its two named objects (N4); the action card gains its confirm link (`confirmHref`); the live-Chrome second gesture moves to S10e; 585 lines; judge sonnet PASS 89 [PRODUCT]

**Pick:** row 243 V4 S10d, the record-454 Next and the head of the D-WORLD-130 loop track (243 V4 → 274 M1b-3 → …).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 124 rows, 0 OPEN (at pick; #737 later added D-WORLD-138 by an attended session).
- **Re-measured at pick** (`origin/dev` `1d7191ea`): no S10d plan, branch, PR or worktree; `0c1e09e3` is an ancestor and `git diff 0c1e09e3 1d7191ea -- cmd host docs app` is empty. Design r1 quorum r2 PROCEED 3/3 stands (`absent_reviewers` []); the S10c plan §8 is the scope.
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (44 comments; LEGACY watermark).
- Step 6a rc 0: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, the same five iterations 451–454 reported (fires `world-1795730668-41608`, `world-1795769251-75944`, `world-1795786215-30397`, `world-1795842267-52962`, `world-1795875747-15818`); key names are in the private controlplane notice only.
- `mission-world` inbox: 0 unread. No rotation (#635 opened 2026-11-23; next Monday 2026-11-30).

**Gate 1:**
- Main checkout `dev` = `origin/dev` = `1d7191ea`. Base `1d7191ea…@2026-11-29T11:27:57Z`.
- Skill drift 0: all 14 files at the resolved symlink target match origin.
- Dev check-runs on `1d7191ea`: 3/3 success. No open own-account PR.

**Routing evidence:**
- **Degraded fire.** `MISSION_ROUTING_NOTE`: codex `gpt-6.2-sol` over its daily ration (probe rc 75) for planner and executor.
- Resolver output, followed verbatim: planner `agent-tool opus fail-closed:env-pin` (`derive-planner-lane.sh` agreed); executor `recipe claude:claude-haiku-5-5 declared:provider-pin` (probe rc 0, `ok`); evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies": planner and evaluator ran on the Agent tool (foreground), the executor as the table's `claude:` CLI recipe via `claude-role`. **Every required role spawned; none failed to spawn; the REQUIRED judge ran.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner Agent `opus` 434,733 (175 tool calls, ~80 min); executor `claude:claude-haiku-5-5` 3 turns, in 4 / out 1,687 / cache read 43,043 / cache create 21,177; evaluator Agent `sonnet` 107,718 (38 calls, ~28 min).
- Judge independence: **model-level only, FLAGGED** (opus planner, haiku executor, sonnet judge, all Anthropic; D-WORLD-48 prefers, does not require, a different provider).
- Metered: **$0.00** (no quorum, no metered lane; the haiku run is subscription OAuth with the API keys stripped).
- Worktrees from `mission-worktree.sh`: sprint, base, judge `eval/world-iter455-r1`, merge-check `check/world-iter455-merge` (never pushed), record.

**Baseline** (pristine `1d7191ea`, outside the sandbox, isolated `AILANG_STATE_DIR`): 0 failures in store, authority and agentrun plain and race, verifygate (358 s), verbs, broker (319 s), surfacepage plain and race, checkrun race, worktree race; cmd-plain 11 (row-271 e2e); daemon plain 4; daemon race 3 (835 s).

**Planner** (Agent `opus`, unsandboxed, foreground, ~80 min) → plan `b31a7df8`, **outcome B**:
- **N1 decided first, with evidence:** the action expires with its card. `ExpireOperatorFinishCard` is one CAS UPDATE `awaiting-pr-confirmation` → terminal `expired`, owner NULL (frees the episode), `terminal_at` = the card's `ExpiresAt`, generation +1, guarded by id/digest/generation/owner/kind/state/`v3_id`, the exact `v3-card` receipt, no `push` step and `now >= ExpiresAt`. The selector gains one disjunct; the runner sends an expired card to the expiry before any V3 read, so it is never re-put, read back or reserved. Finish-status and the action card print "…expired before the push was admitted; review the finish again for a fresh confirmation". Automatic re-issue rejected: it is not an explicit review, and `LinkOperatorFinishCard` admits only claimed/running actions with a NULL `v3_id`.
- **N4:** the route test's fake daemon proxies only a GET of the decision and its request; `readback/objects-narrow` with mutants `s10d-n4-method`/`s10d-n4-path` KILLED.
- **M2:** `confirmHref` on the operator status, set only for an awaiting finish action whose own linked card is unexpired, well-formed and still pending with matching bytes; fifteen `link/*` rows; `card.js` anchored allowlist pinned by node tests over the served bytes.
- **Premises found false:** judge-447 C-01's liveness mutant at `app.js:1562` is already killed in Chrome by `operator_browser_chrome_test.go:450` (only the finish-panel form at `app.js:3557` remains, S10e); no `card.js`/card-page hash pin exists.
- Census (base → M2, positive control `injected=1`): `ExpireOperatorFinishCard`, `expireFinishCard` 0→1; `ConfirmHref =` 0→1; `liveRunner` 3→4; `PutVerbRequest` 2, `finishReusableApproval` 1, `ReserveOperatorFinishPush` 1 and every push/label/PR/record/detach/revoke seam unchanged; subprocess and context-root sites 90.
- Its ledger: 70 ids — 60 KILLED, 4 EQUIVALENT-PROVEN doubles (4 single halves survive alone, as required), 2 must-live, 0 instrument failures on the final run. Chrome (3 paired): base 2/3, stage 2/3, both failures at the known pre-card step `:224`. Race added (min): cmd +0.08 s, daemon +0.00 s. §7 executed verbatim → `FINAL_APPLY_RC 0`. **Controller round trip** on a fresh `git archive 1d7191ea`: `diff -r` rc 0 for cmd, host and docs at both stages.
- **Why outcome B:** not the cap (585 of 1,400) — the Chrome second gesture needs the finish route-worker rig joined to the passkey browser harness plus ≥3 paired readings per stage, too risky to compile and measure in one slot. S10e ≈ 300 (plan §8).

**Executor** (`claude-haiku-5-5`): `FINAL_APPLY_RC 0`; snapshots 12/0/12 and 15/0/15, manifests ok, every file `cmp`-equal to the stages. **M1 `c2c43907`** (NUMSTAT 412) on `ACCEPT_OK … outside` + `outside-1777` + the broker subprocess test (first launch an INSTRUMENT FAILURE: the wrapper called an absent `/opt/homebrew/bin/timeout`, rc 127, nothing ran; re-run under `bounded.py`). **M2 `f335b564`** (585): `ACCEPT_OK` outside/1777, appmanifest, `COMMIT_GUARDS_OK` at attempt 1.

**Controller whole compare** (`outside.sh st-M2 M2 whole`): `GATE_RESULT issue=0 pending=0` — cmd-plain 11/11, daemon-plain 3 vs 4, daemon-race 3/3, store, verifygate, broker, surfacepage and cmd-race all 0. Race bounds cmd 465.3 s, daemon **846.9 s** (≤ 900 s at load ~10–12; CI read 413.1 s).

**Judge** (Agent `sonnet`, ~28 min): **PASS 89** (27/25/19/9/9), 0 blocking.
- N1: terminal `expired` with the owner freed is right for an unconfirmed card and for a confirmed one not yet read back; commit, card step and V3 row kept; the linked card can no longer be consumed.
- Expiry vs reservation race, probed with a temporary test in all three orders: expire then stale reserve → conflict, no change; reserve then expire → conflict, no change; the boundary second is partitioned with no gap or overlap.
- Confirm link: computed by the daemon only for the action's own live linked card, never echoed; `card.js` allowlist anchored; the page CSP is `script-src 'self'`.
- C-01 premise confirmed (its own `app.js:1562` mutant killed in Chrome on this rig, 8 s).
- Its ledger: 72 lines — 50 KILLED, 16 SURVIVED (5 equivalent, 2 real gaps, the rest weakening probes, redone edits and controls), 6 INSTRUMENT-FAILURE each redone. Six non-vacuity probes: each row is its mutant's sole killer. No existing assertion weakened.
- Non-blocking carries: **J56** the route test's fake daemon call to `proxied` is unpinned (a revert to the old prefix proxy survives); **J49** the `card.js` allowlist test has no `//surface/confirm/…` case (defence in depth); the "review the finish again" path — a successor finish on an already-committed worktree after expiry — is never exercised.

**Controller re-measured the judge** (judge worktree, unmutated controls rc 0): confirm-link expiry check dropped → KILLED `TestOperatorFinishRouteWorker/link/expired`; `ExpireOperatorFinishCard`'s no-push guard dropped → KILLED `TestOperatorFinishCardExpiry/reserved`; J56 reproduced SURVIVED. Tree restored clean.

**Mid-iteration:** #735 (episode fix), #736 (row 275 S1b, `host/approval`, `host/daemon`, semantic-laws) and #737 (row 274 docs, D-WORLD-138) merged from attended sessions → `dev` moved twice. Overlap with S10d's 17 files: 0 (control 14/14). Scratch merge onto `1c2863a0` (never pushed): build, vet, test-compile, store, surfacepage, approval, daemon and cmd focused, `semantic_share.sh` + its test, `verify_ail.sh` all rc 0; `gofmt -l` lists only `host/daemon/surface_conversation.go`, identical on pristine base (judge-454 N5).

**Gate 3b:** secret scan of the 17 branch files and the PR body clean (hits 0, control ok) before the push. PR #738 attempt 1 on `f335b564`: verify gate and host build + test success, race gate red on `host/broker TestSeedRestartIgnoresASurvivingOldCopy/survivor` only (`exec_seed_test.go:656`) — charter load-sensitive list, red on GitHub at iterations 451 and 452; S10d touches 0 broker/`exec_seed*` files; 3/3 locally under `-race`. `rerun --failed` → attempt 2 **3/3** on `f335b564` → `MERGEABLE CLEAN` → merged `--match-head-commit` **`ebc24f84`**; merge CI 3/3 at attempt 1 (run 46271228423: race, host build + test and ailang-code verify gates all success) → **LANDED.**

**Found:**
- **The Chrome second gesture has now moved three sprints running** (S10c → S10d → S10e), each time with the cap unspent and a sound stated reason. Each landing was independently useful (S10d closed a real stuck-state), but this is the critical-path tell for the remaining V4 work: S10e must be scoped as the Chrome walkthrough alone, so that it cannot be displaced by carried findings again.
- **The controller's own wrapper assumed GNU `timeout`.** Gate 3b says there is none on the rig; the skill's prose was right and the controller's command was not. Caught by the rc 127 and the absent log, before anything was banked.
- **`TestSeedRestartIgnoresASurvivingOldCopy/survivor`** red on GitHub for the third time (451, 452, 455), always green on rerun and locally. Recorded as instance 3 for the charter's load-sensitive list.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4's no-terminal finish no longer strands an action whose card expired, and the action card now links straight to the PR confirmation. S10e (the Chrome second gesture) then S11 (the push, label, PR and record) remain.

**Ruled out:**
- **Automatic re-issue on expiry:** not an explicit review, and `LinkOperatorFinishCard` refuses an action that already holds a `v3_id`.
- **A `card.js` hash pin:** none exists to re-pin, and the page CSP is `script-src 'self'`.
- **Attributing the PR race red to S10d:** 0 broker files touched, 3/3 green locally under `-race`, the same subtest as 451 and 452.
- **Taking the 28-minute judge round as measured:** re-measured with three controller mutants above.

**Next:** row 243 **V4 S10e** (plan §8, ≈ 300): the live-Chrome second gesture from the action card's confirm link through the virtual authenticator to the verified/reserved line, the Chrome expiry row, judge-447 C-01's finish-panel form (`app.js:3557`) and the QUICKSTART walkthrough run as printed. Carry judge-455 J56 and J49, and prove a successor finish after an expired card. S11 carries N2 (re-check card expiry and F6 at dispatch, push exactly `card.SHA`), N3 and the UNMEASURED second runner process. Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 456 — 2026-11-29 — row 243 V4 sprint 10e LANDED (PR #746, merge `7abc656`), outcome A: the live-Chrome second gesture is built and measured after three moves — Chrome taps the action card's confirm link, the virtual authenticator confirms the linked V3 card, the runner reads it back to the verified line with the link gone; the Chrome expiry row, C-01's finish panel, the QUICKSTART second gesture as printed and judge-455 J56/J49; test + docs only, 424 lines; judge sonnet PASS 88 [PRODUCT]

**Pick:** row 243 V4 S10e, the record-455 Next and the head of the D-WORLD-130 loop track (243 V4 → 274 M1b-3 → …).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 125 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `f0bb39ec`): no S10e plan, branch, PR or worktree; `git log origin/dev --grep S10e` names only record 455 and the S10d plan. Design r1 quorum r2 PROCEED 3/3 stands; the S10d plan §8 is the scope.
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (46 comments; LEGACY watermark).
- Step 6a rc 0: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, the same five iterations 451–455 reported (fires `world-1795730668-41608`, `world-1795769251-75944`, `world-1795786215-30397`, `world-1795842267-52962`, `world-1795875747-15818`); key names are in the private controlplane notice only.
- `mission-world` inbox: 0 unread. No rotation (#635 opened 2026-11-23; next Monday 2026-11-30).

**Gate 1:**
- Main checkout `dev` `48723697` was 6 behind `origin/dev` `f0bb39ec`; state read from origin. Base `f0bb39ec…@2026-11-29T15:39:05Z`.
- Skill drift 0: all 14 files at the resolved symlink target match origin.
- Dev check-runs on `f0bb39ec`: 3/3 success. Own-account open PRs #739, #740, #741, #743, #744 are attended sessions' (none carries a later record).

**Base drift (Gate 3):** the pre-worktree read returned `43fe9dfb` — attended PR #743 (row 275 S2: AILANG v0.64.1 for every role but tool) merged after Gate 1. `mission-base.sh drift gate1` rc 1 (4 commits). It touches 0 operator-finish files (`cmd/ailang-worldd` demo/cli/marketing tests, `host/*` pin tests, scripts), so the pick stands; the sprint is based on `43fe9dfb` and every gate exports `AILANG_BIN=WORLD_PKG_AILANG_BIN=~/.pinned-ailang/v0.64.1/ailang` (tool pin unchanged at v0.54.15). Dev CI on `43fe9dfb` 3/3.

**Routing evidence:**
- **Degraded fire.** `MISSION_ROUTING_NOTE`: codex `gpt-6.2-sol` over its daily ration (probe rc 75) for planner and executor.
- Resolver output, followed verbatim: planner `agent-tool opus fail-closed:env-pin` (`derive-planner-lane.sh` agreed); executor `recipe claude:claude-haiku-5-5 declared:provider-pin` (probe rc 0, `ok`); evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies": planner and evaluator ran on the Agent tool (foreground), the executor as the table's `claude:` CLI recipe via `claude-role`. **Every required role spawned; none failed to spawn; the REQUIRED judge ran.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner Agent `opus` 385,486 (227 tool calls, ~59 min); executor `claude:claude-haiku-5-5` 2 turns, in 4 / out 1,333 / cache read 42,846 / cache create 20,656, 71 s; evaluator Agent `sonnet` 93,576 (27 calls, ~20 min).
- Judge independence: **model-level only, FLAGGED** (opus planner, haiku executor, sonnet judge, all Anthropic; D-WORLD-48 prefers, does not require, a different provider).
- Metered: **$0.00** (no quorum, no metered lane; the haiku run is subscription OAuth with the API keys stripped).
- Worktrees from `mission-worktree.sh`: sprint, base, judge `eval/world-iter456-r1`, record.

**Baseline** (pristine `43fe9dfb`, outside the sandbox, isolated `AILANG_STATE_DIR`, v0.64.1): 0 failures in store, authority and agentrun plain and race, verifygate (179 s), verbs, surfacepage plain and race, checkrun race, worktree race; broker 1 (`TestRunBoundedHeadTailTimeoutKeepsPartialOutput`, 381 s); cmd-plain 11 (row-271 e2e); daemon plain 3; daemon race 3 (493 s).

**Planner** (Agent `opus`, unsandboxed, foreground, ~59 min) → plan `231c7fcf`, **outcome A**, Chrome-first as record 455 required:
- **M1 (317):** `TestOperatorFinishWalkthroughInChrome` (`operator_finish_chrome_test.go`, new). The finish review is entered on the bar; the first gesture moves the passkey counter 1→2 with one WebAuthn get on the action's challenge; a runner turn claims, checks and commits, another issues the card; **Refresh status** shows the confirm link; Chrome taps it and the virtual authenticator confirms the V3 card (counter 2→3); a runner turn reads it back, and the same action card shows the verified line with the link gone. Counts, CSP violations, the bare remote and the remote-write trace are asserted unchanged at every step. The expiry row runs on the injected clock: the link shows at `ExpiresAt-1`, is gone at `ExpiresAt` with the S10d expired line and an empty daemon `confirmHref`, and returns when the clock is restored. The route test's setup moved into `newFinishRoute`; route subtests 127 base = 127 M1.
- **M2 (107 more, 424 cumulative):** judge-447 C-01's finish-panel form (stale panel's **Request approval** after a newer line: no POST, no action row, no navigation) KILLED in Chrome, pure C-01 re-run KILLED; QUICKSTART's second-gesture walkthrough (18 lines) run as printed; judge-455 **J56** pinned at its use site (`readback/objects-use-site`, 128 subtests); **J49** `'/'+v` protocol-relative case in `TestOperatorCardLinkAllowlist`.
- **0 production lines.** Census: every S10d §1.4 row equal on base, M1 and M2 (injected-caller control fires); production-files-changed 0 (control 1); test hooks 0; subprocess and context-root sites 90.
- Chrome paired readings (uptime 3.5–12.3): M2 start base 3/3 vs stage 3/3, finish 3/3, 1777 pass; M1 start 3/3 vs 2/3 (the known `:224` first-bar-entry step at load 7.8), finish 3/3.
- Its ledger: 16 ids — 15 KILLED, 1 must-live (`s10e-live-poll`), 0 instrument failures; every Chrome mutant paired with a control (28 of 29 controls passed). Race added (min of 3): cmd +0.02 s, daemon +0.00 s; the Chrome test is a counted skip under `-race`. §7 executed verbatim twice → `FINAL_APPLY_RC 0`. **Controller round trip** on a fresh `git archive 43fe9dfb`: `diff -r` rc 0 for cmd, host and docs at both stages, every diff file 0 bytes.
- **Premise found false (planner, controller read the line):** the S10d expired status line and QUICKSTART say "review the finish again for a fresh confirmation", but a fresh finish review is refused on a committed worktree with no uncommitted path (`cmd/ailang-worldd/operator_finish_manifest.go:33`, `len(tree.Paths) == 0` → `errOperatorFinishReview`; the planner's probe saw `"@finish":{}`). M3 (the successor finish) is therefore an S11 production change, not built here.
- CI: every Chrome test skips unless `WORLD_CHROME` is set; `ci.yml` sets neither `WORLD_CHROME` nor `WORLD_REQUIRE_PASSKEY_BROWSER`.

**Executor** (`claude-haiku-5-5`): `FINAL_APPLY_RC 0`; snapshots 3/0/3 and 5/0/5, manifests ok, every file `cmp`-equal to the stages. **M1 `f1ed5c28`** (NUMSTAT 317) on `ACCEPT_OK … outside` + `outside-1777` + the broker subprocess-site test. **M2 `91cae9fa`** (424): `ACCEPT_OK` outside/1777, appmanifest, `SEMANTIC_SHARE_OK`, `COMMIT_GUARDS_OK` at attempt 1.

**Controller whole compare** (`outside.sh st-M2 M2 whole`): `GATE_RESULT issue=0 pending=0` — cmd-plain 11/11, daemon-plain 3/3, daemon-race 3/3, broker 0 vs 1, store, verifygate, surfacepage and cmd-race all 0. Race bounds cmd 446.2 s, daemon 682.1 s (≤ 900 s, at load ~4–9).

**Judge** (Agent `sonnet`, ~20 min): **PASS 88**, 0 blocking.
- The walkthrough is real: Chrome taps the `operator-confirm` anchor `card.js` renders from `confirmHref`; `confirm.js` sends the second POST itself, signed by the virtual authenticator; the read-back line lands on the same card; link-gone is a DOM check (`hidden` and no `href`).
- Helper move: `newFinishRoute` is NOT byte-identical to base as its comment says — it gains the J56 capture/refused hook on the default arm; 128 subtests vs base 127, the only addition `readback/objects-use-site`.
- Expiry row read from the DOM after `card.js`'s own refresh; `j-daemon-expiry-le` (`<=`) KILLED.
- Its ledger (34 lines, paired controls and load on every Chrome row): 7 Chrome KILLED at their own assertion (wrong `href` source, `href` kept, never re-hide, wrong POST path, wrong POST digest, `<=` expiry, verified-line text); 4 survive Chrome and are KILLED by `TestOperatorFinishRouteWorker` (outcome guard, `bytes.Equal` guard, runner `>=`→`>`, state guard); 2 must-live survive; `j-app-live-noconnected` (liveness reduced to `current()`) SURVIVED, claimed equivalent ("`el.isConnected` redundant given `current()`") but not double-mutant proven; C-01 (both), J56, J49 KILLED. Instrument failures (a control flake, one compile) recorded as such and redone.
- Non-vacuity: dropping the link-gone check, the expiry row and both verified-line checks each lets its mutant survive.
- Unmutated Chrome: 3 clean runs 6.9–7.4 s; about 96% over ~27 runs at load 5–10, the one failure at the first bar entry (test-side wait).
- Existing tests: none weakened. Census: no production file changed (positive control over a prior range fires). Numstat 317 / 424. Race: min added ≈ −1 s (noise).
- Successor finish: premise true by reading (runtime probe UNMEASURED by the judge); carrying it to S11 with the sentence as is is acceptable because the push is not built and the commit is retained.
- Non-blocking carries: the successor finish; a sturdier first-bar-entry wait; correct the helper's "moved unchanged" comment; a Chrome row for a decided-but-unread card.

**Controller re-measured the judge** (judge worktree at `91cae9fa`, own script `ctl-mut/ctlmut.sh`, each mutant paired with an unmutated control at the same load, controls rc 0): `card.js:70` confirm link never shown → KILLED at `operator_finish_chrome_test.go:234`; `surface_operator_read.go:159` verified line's condition never true → KILLED at `:288`. Tree restored clean.

**Mid-iteration:** attended PR #739 (service install `--replace`, `--workspace-package-cache`, candidate nomination) merged after PR #746's CI → `dev` moved to `4a8f1396`. Overlap with S10e's 7 files: `docs/QUICKSTART.md` only, different hunks (control: the moved list intersects itself at 7); `MERGEABLE CLEAN`. Scratch merge onto `4a8f1396` (`4dd9ec09`, never pushed): build, vet, test-compile of `./cmd/... ./host/...`, every QUICKSTART-reading cmd group (Quickstart, OperatorFinish, Service, …), the daemon QUICKSTART readers, broker quickstart, surfacepage, appmanifest and world-publish TTY all rc 0; both Chrome walkthroughs re-run with `-v` → `--- PASS` (start 6.9 s, finish 5.7 s).

**Gate 3b:** secret scan of the 7 branch files and the PR body clean (scanned 8, hits 0, control ok) before the push — the first scan call under zsh read `scanned=1` (unsplit `$files`) and was re-run under `/bin/bash`. PR #746 CI 3/3 at attempt 1 on `91cae9fa` (verify gate, host build + test, race gate all success) → `MERGEABLE CLEAN` → merged `--match-head-commit` **`7abc656`**; merge CI 3/3 at attempt 1 (run 46290896974: race, host build + test and ailang-code verify gates all success) → **LANDED.**

**Found:**
- **The Chrome second gesture finally landed**, scoped first as record 455 required. With M1 fixed as the undisplaceable milestone, the planner landed outcome A at 424 of 1,400 lines; the carried findings rode along rather than displacing it.
- **The S10d expired status line makes a promise the product refuses.** "Review the finish again" cannot be followed on a committed worktree (`operator_finish_manifest.go:33`). It stays as printed until S11 makes it true or rewords it; S11 must do one or the other.
- **`TestSeedRestartIgnoresASurvivingOldCopy/survivor`** (row 259): iterations 451, 452 and 455 (PR #738 attempt 1 and record merge `f0bb39ec` attempt 1) are added to its instance list; it is already a 258-class hygiene row, so no new row.
- **Shell traps, both caught by their own controls:** the secret scan's `scanned=1` under zsh, and the first `_test.go:` line of every Chrome failure is a `t.Logf` (`:104`), not the failing assertion — read the `--- FAIL` neighbour.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4's no-terminal finish now has its whole browser path measured in a real browser: two key gestures on one stable action URL, a commit, a linked V3 card and a verified read-back, stopping before the push. S11 (push, label, PR, record, and a true "review again") remains.

**Ruled out:**
- **Building the successor finish (M3) as test-only:** the review is refused on a committed worktree; it needs a production change.
- **Treating the judge's `j-app-live-noconnected` survivor as a test gap without proof either way:** recorded as a claimed, unproven equivalence.
- **Attributing the base broker red `TestRunBoundedHeadTailTimeoutKeepsPartialOutput` to S10e:** red on pristine `43fe9dfb`; the sprint touches 0 broker files; stage broker 0.
- **Taking the 20-minute judge round as measured:** re-measured with two controller mutants above.

**Next:** row 243 **V4 S11** — the push from S10c's reservation (read the exact remote ref first, push the approved `card.SHA` non-force, re-check the card expiry and F6 at dispatch: judge-454 N2), the label, the PR and the record; make the expired line's "review the finish again" true (the successor finish on a committed worktree) or reword it; the real second runner process; N3. Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 457 — 2026-11-29 — row 243 V4 sprint 11 LANDED (PR #748, merge `04ad1e5`), outcome B: the no-terminal finish makes its first remote write — the runner pushes exactly `card.SHA` from the S10c reservation (exact remote ref read, F6 and the card expiry re-checked at dispatch, write-ahead dispatch step, non-force, observed receipt, read-only reconciliation after a crash or lost reply); the expired line no longer promises a refused review; label/PR/record to S11b; 734 lines; judge sonnet PASS 84 [PRODUCT]

**Pick:** row 243 V4 S11, the record-456 Next and the head of the D-WORLD-130 loop track (243 V4 → 274 M1b-3 → …).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 125 rows, 0 OPEN (`mission_decisions.sh --check` / `--open`).
- **Re-measured at pick** (`origin/dev` `c0e597a6`): no S11 plan, branch, PR or worktree; `git log origin/dev --grep S11` names only record 456 and the S10e plan. Design r1 (quorum r2 PROCEED 3/3) stands; the S10e plan §8 and the record-456 Next are the scope. D-WORLD-120 = A and D-WORLD-122 = A are RESOLVED.
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (47 comments; LEGACY watermark).
- Step 6a rc 0: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, the same five iterations 451–456 reported (fires `world-1795730668-41608`, `world-1795769251-75944`, `world-1795786215-30397`, `world-1795842267-52962`, `world-1795875747-15818`); key names are in the private controlplane notice only.
- `mission-world` inbox: 0 unread (control: the read list returns rows). No rotation (#635 opened 2026-11-23; next Monday 2026-11-30).

**Gate 1:**
- Main checkout `dev` `43fe9dfb` was 11 behind `origin/dev` `c0e597a6`; state read from origin. Base `c0e597a6…@2026-11-29T19:38:51Z`.
- Skill drift 0: all 14 files at the resolved symlink target match origin.
- Dev check-runs on `c0e597a6`: 3/3 success. Own-account open PRs #741 and #745 are attended sessions' (neither carries a later record). #745 (row 275 S3) adds an operator-action drift test bound to `host/store`; S11 changes no operator-action state or transition, so they do not interact.
- Attended PR #744 (merged before this fire) moved the **tool** pin to v0.64.1: every gate this iteration exports `WORLD_TOOL_AILANG_BIN=~/.pinned-ailang-tools/v0.64.1/ailang` (456 used v0.54.15).

**Routing evidence:**
- **Degraded fire.** `MISSION_ROUTING_NOTE`: codex `gpt-6.2-sol` over its daily ration (probe rc 75) for planner and executor.
- Resolver output, followed verbatim: planner `agent-tool opus fail-closed:env-pin` (`derive-planner-lane.sh` agreed); executor `recipe claude:claude-haiku-5-5 declared:provider-pin` (probe via `claude-role` rc 0, `ok`; scope kept 1, stripped 7); evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies": planner and evaluator ran on the Agent tool (foreground), the executor as the table's `claude:` CLI recipe via `claude-role`. **Every required role spawned; none failed to spawn; the REQUIRED judge ran.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner Agent `opus` 367,293 (133 tool calls, ~70 min); executor `claude:claude-haiku-5-5` 2 turns, in 4 / out 1,515 / cache read 43,294 / cache create 21,371, 103 s; evaluator Agent `sonnet` 111,902 (45 calls, ~27 min).
- Judge independence: **model-level only, FLAGGED** (opus planner, haiku executor, sonnet judge, all Anthropic; D-WORLD-48 prefers, does not require, a different provider).
- Metered: **$0.00** (no quorum, no metered lane; the haiku run is subscription OAuth with the API keys stripped).
- Worktrees from `mission-worktree.sh`: sprint, base, judge `eval/world-iter457-r1`, record.

**Baseline** (pristine `c0e597a6`, outside the sandbox, isolated `AILANG_STATE_DIR`, v0.64.1 for all four roles): 0 failures in store, authority and agentrun plain and race, verifygate (163 s), verbs, broker (257 s; 456's `TestRunBoundedHeadTailTimeoutKeepsPartialOutput` red did not recur), surfacepage plain and race, checkrun race, worktree race; cmd-plain 11 (row-271 e2e); daemon plain 3; daemon race 3 (626 s).

**Planner** (Agent `opus`, unsandboxed, foreground, ~70 min) → plan `ad90ca1f`, **outcome B** (cut from the bottom only, not for size — 734 of 1,400):
- **M1 (698, 15 files, ≈290 production):** `runFinishTurn` → `finishTurn` → `consumeFinish`, then `pushFinish` when that has nothing to do. Select an awaiting action whose push is reserved (`NextOperatorFinishPush`); take the episode lock; read `refs/heads/<branch>` through the runner's isolated git with the credential setup factored out of the readiness probe (`remoteBoundary`); refuse with no write if the branch is on the remote at another commit; re-run F6 (now 2 callers); `BeginOperatorFinishPush` (push step v1→2, refused at or after the card's `ExpiresAt`) BEFORE the network call; push exactly `card.SHA` non-force through `worktree.PushIsolated` (shares `worktree.Push`'s private `push()`); record the observed receipt (v3: state, remote, ref, sha, before). Crash before the dispatch step → the next turn may push while the card is fresh; after it → the next turn only reads the ref (at `card.SHA` → recorded; anything else → uncertain, never a second push). Rows `push/expired`, `push/expires-at-dispatch`, `push/remote-moved`, `push/pre-dispatch-fence`, `push/dispatched-unproven`, `push/race-rejected`, `push/lost-response-reconciled`, `push/once`, each asserting the refusal class and unchanged bare-remote refs, push log, state, card rows and status line. The verified line ("the runner does not push yet", no longer true) now says the push is admitted until the card expires. **No schema change** (schema 10 admits the push phases/versions); **no operator-action state or transition change** (the action stays `awaiting-pr-confirmation`).
- **M3 (36 more, 734 cumulative):** the S10d expired line now says the commit stays local and unpushed and the World app does not offer a fresh finish review for a committed worktree yet; `finish-status`, the daemon's action card, QUICKSTART, the expiry rows and the Chrome test move together; each expiry row measures that the finish inputs pass but the review is refused (`errOperatorFinishReview`) and none is offered.
- **M2 cut — premises found false (controller read both):** `ViewPR` runs `gh pr view <branch> --json url,number,isDraft,state` (`cmd/ailang-worldd/episode_finish_dispatch.go:101`), which cannot match the exact head repo/ref/commit and base across states that design §3.3 requires; the runner-side `record-observed` admission (design §4.3 step 6) does not exist (`grep -rn record-observed cmd host` 0; control `Phase: "record"` 3 hits). Building M2 now would mean weaker reconciliation or a second PR implementation.
- Census (positive controls fire): `worktree.PushIsolated` 0/1/1, `BeginOperatorFinishPush` new with one caller; `worktree.Push`, `seam.Push`, `CreateLabel`, `ViewPR`, `CreatePR`, `Phase:"record"` 1 and `finishDetach`, `revoke()` 2, all at base; 9 production files; hooks 0; subprocess and context-root inventory 90 = 90.
- Its ledger: 27 ids on the M3 stage — 26 KILLED, 1 must-live (`s11-live-begin-budget`), 0 survivors, 0 instrument failures (`UNEXPECTED 0`, `MUTANT_TREE_RESTORED`). Race added (min of 3): cmd +0.94 s (M1), daemon +0.00 s. Chrome paired: finish walkthrough 3/3 base vs 3/3 stage at M1 and M3; start walkthrough M3 base 2/3 vs stage 3/3. `commit-guards.sh` rehearsal 1 red on broker `TestWorktreeSnapshotRefusesAConfiguredFilter` at its own positive control (`worktree_delta_test.go:432`, stat-cache timing; 6/6 alone), rehearsal 2 `COMMIT_GUARDS_OK`. §7 executed verbatim → `FINAL_APPLY_RC 0`. **Controller round trip** on a fresh `git archive c0e597a6`: `diff -r` rc 0 for cmd, host and docs at both stages.

**Executor** (`claude-haiku-5-5`): `FINAL_APPLY_RC 0`; `SNAPSHOT_FILES M1 status=15 deleted=0 manifest=15`, `M3 status=17 … manifest=17`; manifests ok, every snapshot file `cmp`-equal to the planner's stages. **Plan `ad90ca1f`**; **M1 `a91eecaf`** (NUMSTAT 698) on `ACCEPT_OK M1 outside` + `outside-1777` + the broker subprocess-site test; **M3 `8e7dd4b8`** (734): `ACCEPT_OK` outside/1777, appmanifest, `SEMANTIC_SHARE_OK`, `COMMIT_GUARDS_OK` at attempt 1. **Controller fix `e72e99a9`** (after PR CI, below; numstat still 734 — the file is new at base).

**Controller whole compare** (`outside.sh st-M3 M3 whole`): `GATE_RESULT issue=1 pending=0` — cmd-plain 11/11, daemon-race 3/3, store plain/race, verifygate, broker, surfacepage, worktree race and cmd race all ⊆ base; daemon-plain added `TestSeToolsRunBenchmarkTasksEndToEnd`. Attribution (paired, alone, interleaved): stage 2/3, base 3/3; the failing reading is `setools_run_e2e_test.go:216` "the mock saw [`GET  ` `POST value123 application/json`], want exactly the one api_call_json POST" — a stray request reaching the test's loopback mock, the same signature iteration 454 recorded for broker `TestPublisherErrorRedactsTheSecretAndKeepsTheMarker`; the test is on the charter's load-sensitive list; S11's only daemon diff is 7 lines of status text in `surface_operator_read.go`. Verdict: environment, not S11. Race bounds cmd 537.5 s, daemon 707.7 s (≤ 900 s).

**Judge** (Agent `sonnet`, ~27 min, run in parallel with the whole compare): **PASS 84** (25/22/18/9/10), 0 blocking.
- Push safety: exact `card.SHA`, no force, approved remote/branch (F6, the worktree config fence, `start.Remote == m.Remote`); expiry compared Go-side on the injected clock in the same call as the UPDATE, which requires the exact V3 card receipt; the dispatch step is written before `PushIsolated`; version 2 is never re-begun; every crash point fails closed. Cost of the design: a definitively rejected push is also "uncertain" forever.
- `PushIsolated` and `Push` share one private `push()`; `remoteBoundary` is the single credential-env source for the readiness probe, the ls-remote and the push; the broker subprocess guard passes.
- Refusal rows observe before/after; the refs and push-log comparisons are redundant with other assertions (vacuating them leaves the named mutants killed).
- 24 own mutants (none in `mutants.json`, all in `judge/mutants.ledger`): 17 KILLED; 2 intended controls (`j-moved-msg-text` must-live, `j-skip-push-always`); **5 SURVIVED, real test gaps:** `j-lock-early` (episode lock released before the push), `j-env-dropped` (no test asserts the scrubbed env reaches the push child), `j-select-owner` (the push selector's owner clause), `j-remote-check-dropped` (`start.Remote != m.Remote`), `j-receipt-before` (the receipt's `Before` never asserted). The daemon verified-line mutant survives `host/daemon` and is killed only by the cmd route test.
- Planner ids re-run: `s11-receipt-after-dispatch`, `s11-push-head`, `s11-force`, `s11-reconcile-unproven` KILLED; `s11-live-begin-budget` survives as must-live. All reproduce.
- M3 non-vacuity: reverting the production reword fails `readback/expired`, `readback/expired-pending`, `card/restart-expired`. The new "no fresh review is offered" assertions were not mutated (UNMEASURED).
- M2 cut justified; after a push the card shows "pushed to refs/heads/X … the runner does not open the pull request yet" and the action stays awaiting-pr-confirmation; the receipt keeps remote/ref/SHA/before, so S11b can recover. Both reworded lines are truthful (the expired state is computed only when no push was reserved). No existing assertion weakened. Census and numstat (698 / 734) reproduce. Race: `TestOperatorFinishRouteWorker` + `TestOperatorFinishPrepExpiry` under `-race` +10.3 s at minimum (base 24.6 s, head 34.9 s, load 9–12, 2 paired readings) — inside the 15 s cap, and larger than the planner's whole-package +0.94 s (different instrument: two named tests vs the package delta).

**Controller re-measured the judge** (judge worktree at `8e7dd4b8`, own script `ctl-mut/ctlmut.sh`, unmutated controls rc 0 for the route test and the broker guard, edits hash-checked): `push-base-sha` (`card.SHA` → `start.Base.SHA` in `PushIsolated`) → KILLED at `TestOperatorFinishRouteWorker/push/once`; `env-dropped` (`childenv.Scrubbed(env)` → `childenv.Scrubbed(nil)` in `host/worktree/push.go:22`) → **SURVIVES** both the route test and `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential`. Production passes the scrubbed env correctly; nothing pins it. The judge filed it non-blocking; the controller agrees it is a guard gap, not a defect, and puts it first in S11b. Tree restored clean.

**Gate 3b:** secret scan of the 19 branch files and the PR body clean (`scanned=20 hits=0 control=ok`) before the push. PR #748 CI on `8e7dd4b8` red on host build + test and the race gate (`TestOperatorFinishRouteWorker`: `git commit-tree` with no author identity at `operator_finish_push_test.go:38`; the Linux runner cannot auto-detect one, macOS derives it from the host name, so every local gate was green) → controller fix `e72e99a9` (one test line, the route test's own `-c user.name=Fixture -c user.email=fixture@invalid` pattern from `:356`; all eight `push/*` rows pass plain and `-race`, the remote-moved mutant still KILLED at its row; judge addendum: fixture-only, no other identity-dependent git call, PASS 84 stands) → PR CI 3/3 on `e72e99a9` (verify gate, host build + test, race gate all success) → `MERGEABLE CLEAN` → `MERGEABLE` → merged `--match-head-commit` **`04ad1e5`**; merge CI 3/3 at attempt 1 (run 46316601374: race, host build + test and ailang-code verify gates all success) → **LANDED.**

**Found:**
- **The no-terminal finish now writes to a remote, and only after both key gestures and the read-back.** Write-ahead dispatch plus read-only reconciliation means a crash or a lost reply can leave a push "uncertain" but can never push twice or push anything other than the approved commit.
- **Two design premises were false at this base**, and they decided the cut: the one PR lookup cannot reconcile the exact head ref/commit, and `record-observed` does not exist. Both are S11b's first production work after the test gaps.
- **A judge PASS carried five real test gaps**, one of them security-relevant (the push child's scrubbed env). The controller reproduced it surviving the broker subprocess guard too — that guard proves a child env is *scrubbed*, and `Scrubbed(nil)` is scrubbed, so it cannot see a dropped allowlist.
- **Every local gate was blind to git identity.** The new remote-moved fixture ran `git commit-tree` with no author; macOS git derives one from the host name, the Linux runner cannot, so planner, executor, controller and judge were all green and CI was the first reader. Not reproducible locally without editing the rig's system gitconfig (the rig sets its own temp `HOME`; `worktree.Env` strips `GIT_*`), which the controller declined; the CI log is the reproduction. Fixed in one test line; a portable rule for S11b's fixtures: every commit-creating git call in a test passes an explicit identity.
- **`TestSeToolsRunBenchmarkTasksEndToEnd` stray-GET red:** a second test with the "stray loopback request reaches a test mock" signature (after 454's broker publisher test). Recorded here; not filed as a row this iteration.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4's no-terminal finish now runs from the bar through two key gestures, a commit, a linked V3 card, a verified read-back and a push of exactly the approved commit. It stops before the label, the PR and the record (S11b).

**Ruled out:**
- **Re-routing the CI fix through a planner round:** a one-line, test-only fixture identity; the controller wrote it, verified it (all eight `push/*` rows plain and `-race`, the remote-moved mutant still KILLED), and the same judge reviewed the delta (addendum: fixture-only, verdict stands).
- **Building M2 on the existing `ViewPR`:** it returns url/number/isDraft/state only; the design's reconciliation needs the exact head ref/commit and base.
- **Attributing `TestSeToolsRunBenchmarkTasksEndToEnd` to S11:** stray request at the mock, 2/3 alone on stage vs 3/3 base, no S11 code on its path.
- **Treating the judge's `j-env-dropped` survivor as covered by the broker subprocess guard:** re-measured — it survives that guard.
- **Running a round 2 for the five test gaps:** the judge found no blocking defect and every gap is a missing guard over correct production code; they lead S11b instead.

**Next:** row 243 **V4 S11b** — judge-457's five test gaps first (the push child's scrubbed env, the lock held across the push, the selector's owner clause, the remote-equality refusal, the receipt's `before`); then extend the one `ViewPR` seam for exact head/commit/base reconciliation; M2 (label, PR and exact URL, read-only reconciliation of an uncertain `gh` reply); the finish record via `record-observed`, detach and revoke; a status line for a dispatched-but-unproven push and a terminal transition for an admitted push whose card expired undispatched; distinguish a definitively rejected push from an unproven one; the successor finish; the real second runner process; N3; judge-456's carries. Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 458 — 2026-11-30 — row 243 V4 sprint 11b LANDED (PR #750, merge `f253d31`), outcome A: after an observed push the runner creates the label and opens the PR (draft or ready per the card) as write-ahead steps, validates the exact URL and head/base/OID, and reconciles an uncertain `gh` reply read-only without a second create; one `ViewPR` for terminal and runner; judge-457's five test gaps killed; 1,297 lines; judge sonnet PASS 85 [PRODUCT]

**Pick:** row 243 V4 S11b, the record-457 Next and the head of the D-WORLD-130 loop track (243 V4 → 274 M1b-3 → …).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 125 rows, 0 OPEN (`mission_decisions.sh --check` / `--open`).
- **Re-measured at pick** (`origin/dev` `a9c6c39f`): no S11b plan, branch, PR or worktree; `git log origin/dev --grep S11b` names only record 457. `git diff --stat 04ad1e5d a9c6c39f -- cmd host docs app` empty (control `c0e597a6..04ad1e5d` 17 files). Design r1 (quorum r2 PROCEED 3/3) stands; S11 plan §8 and the record-457 Next are the scope.
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (48 comments; LEGACY watermark).
- Step 6a rc 0: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, the same five iterations 451–457 reported (fires `world-1795730668-41608`, `world-1795769251-75944`, `world-1795786215-30397`, `world-1795842267-52962`, `world-1795875747-15818`); key names in the private controlplane notice only.
- `mission-world` inbox: 0 unread (control: 115 read rows). No rotation at Gate 0 (boundary Monday 2026-11-30 07:00 local; Gate 0 ran 00:37).

**Gate 1:**
- Main checkout `dev` `43fe9dfb` was 20 behind `origin/dev` `a9c6c39f`; state read from origin. Base `a9c6c39fe69dbe817ddb5f946a93f974f666e7ff@2026-11-29T23:38:28Z`.
- Skill drift 0: all 14 files at the resolved symlink target match origin.
- Dev check-runs on `a9c6c39f`: 3/3 success. Own-account open PRs #741 (docs) and #745 (row 275 S3) are attended sessions'; neither carries a later record. S11b adds no operator-action state or transition, so #745's drift test is untouched.

**Routing evidence:**
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty. Codex ration 24.0% used / 26.5% allowed at Gate 3 (25.0% / 27.4% after the planner); probe rc 0.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool (`sonnet`, foreground). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` 562,024 (r1, ~51 min) + 119,317 (r2, ~3 min) · executor `codex:gpt-6.2-sol` 51,626 (r1, superseded) + 56,999 (r2) · evaluator Agent `sonnet` 160,628 (47 calls, ~29 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Worktrees from `mission-worktree.sh`: sprint, base, judge `eval/world-iter458-r1`, record.
- base=f253d311878e8db89cb0338485b2161c0cddd666@2026-11-30T02:39:01Z

**Baseline** (pristine `a9c6c39f`, outside the sandbox, isolated `AILANG_STATE_DIR`, v0.64.1): store, authority, agentrun plain and race 0; verifygate 0 (171 s); verbs 0; broker 1 (`TestExecProbeNet6ForeignDialIsRetriedNotRefused`, new to the base list); surfacepage plain and race 0; checkrun race 0; worktree race 0; cmd-plain 11 (row-271 e2e); daemon plain 3; daemon race 4 (the three SeTools e2e plus `TestSeToolsRunBenchmarkTasksEndToEnd`; 1,011 s under load 13–21).

**Planner** (`codex:gpt-6.2-sol`, sandboxed, r1 ~51 min rc 0) → **outcome A**: M1 143 (test-only), M2 459, M3 1,295 of 1,400.
- **M1 (3 files, production diff empty):** `TestPushIsolatedPassesAllowlistedEnv` (fake git records the env the push child receives), `TestOperatorFinishPushReservation/foreign-push-owner`, and route rows `push/once` (a child test binary re-opens the episode lock during the fake push and must see `EWOULDBLOCK`), `push/foreign-start-remote`, `push/receipt-before`, `push/busy`.
- **M2 (10 files):** `ViewPR` extended to the design §3.3 query (head repository/ref/OID, base, state, title/body digests, draft, labels, unique identity) through one decoder for terminal and runner; `host/checkrun.RunOutput` captures that call's complete stdout under a bounded limit (refused when exceeded; the shared 400-byte head would have truncated it); `operator_finish_auth` routes its `gh` calls through the same dispatch with `GH_PROMPT_DISABLED=1`, `GIT_TERMINAL_PROMPT=0`.
- **M3 (21 files):** `finishRemote` after an observed push: label then PR as reserved → dispatched → observed steps (schema 10 already admits `label` and `pull-request`; no migration, no operator-action state change), each dispatch written before `gh`; exact URL and head/base/OID validation; read-only reconcile of an uncertain reply; the card, `finish-status` and QUICKSTART gain the pending / checking / ready lines; `CreateLabel`, `ViewPR`, `CreatePR` 1 → 2 callers (one new runner caller each, one `ViewPR` definition); push, record, detach and revoke at base.
- Sandbox ledger 41 kills, 2 must-live, 20 PENDING-OUTSIDE; §7 verbatim `FINAL_APPLY_RC 0`; controller round trip `diff -r` rc 0 at all three stages.

**Outside legs on the planner's stages BEFORE any commit (iteration-450 process fix) — caught a red fixture:**
- `st-M1 M1 focused`: `TestOperatorFinishRouteWorker` failed at the new row `push/foreign-start-remote`, which set the bare remote's ref to `card.SHA` with `update-ref` before that object existed there (git rc 128, "nonexistent object"; `t.Fatal` in the helper took down the parent test). In the sandbox this row was PENDING-OUTSIDE, so no one had run it. The run was stopped (only the controller's own PIDs).
- Controller measured a fix on a scratch copy (push `card.SHA` to the bare first, as the sibling `push/receipt-before` does): the whole route test rc 0, and `j-remote-check-dropped` then dies at that row.
- **Planner round 2** (codex, ~3 min, rc 0) applied it to all three stages and audited the other 20 PENDING-OUTSIDE rows for the same fixture class (none). M1 changed in that row only (145), M2 byte-identical (461), M3 only hunk offsets (1,297). Round trip `diff -r` rc 0 again; §7 `FINAL_APPLY_RC 0`.
- Corrected stages: **M1** `GATE_RESULT issue=0` — the five judge-457 ids KILLED at their named rows, `UNEXPECTED 0`, verifygate 0, broker guard rc 0. **M2** `issue=0`. **M3** named 57 KILLED, 3 must-live SURVIVED, 3 `INSTRUMENT-FAILURE` → `issue=1`; the controller re-ran those three by their exact edits (control rc 0, hashes changed, restored by hash): each FAILS at its intended row (`pr/label-removed`, `pr/label-unproven`, `pr/lost-empty-after-expiry`) — the ledger named doubly nested subtests that do not exist, an instrument naming error. **Chrome** paired (load 6–7): start and finish walkthroughs 3/3 base, 3/3 stage; finish under a 1777 parent PASS.

**Executor** (`codex:gpt-6.2-sol`, r2): `FINAL_APPLY_RC 0`; snapshots 3/0/3, 10/0/10, 21/0/21, manifests ok, `cmp`-equal 3/3, 10/10, 21/21 to the stages (controller re-checked). The r1 executor run (before the defect was found) was discarded and the worktree reset to base.

**Commits:** plan **`1f165cf1`**; **M1 `1e6d549e`** (NUMSTAT 145) and **M2 `a4a233bf`** (461) each on `ACCEPT_OK … outside` + `outside-1777` + the broker subprocess guard; **M3 `6efbe9f3`** (1,297) on the same plus `COMMIT_GUARDS_OK`. `git archive 6efbe9f3` = `st-M3` (`diff -r` rc 0).

**Controller whole compare** (`outside.sh st-M3 M3 whole`, after the stage legs): `GATE_RESULT issue=0 pending=0` — cmd-plain 11 = base, cmd-race 0 vs paired base 0, daemon plain 3 = 3, daemon race 3 ⊆ 4, store, verifygate, surfacepage, worktree, checkrun 0, broker 0 ⊆ 1, subprocess guard rc 0; race bounds cmd 338.5 s, daemon 431.4 s.

**Judge** (Agent `sonnet`, ~29 min, own worktree at `6efbe9f3`): **PASS 85** (27/24/18/9/7), 0 blocking.
- Remote-write safety: no path to a label or PR before the push is observed, after `ExpiresAt`, against another repo/base/head/OID, in the wrong draft mode, twice, or after an uncertain reply without the read-only reconcile; dispatch is written before every `gh` call; every crash point re-reads GitHub and never creates twice.
- Judge-457's five re-applied to the M1 tree: all KILLED; M1 production diff empty. Planner ids re-run: 9 kills and 2 must-lives reproduce. Census and numstat (145 / 461 / 1,297) reproduce. Race +3.5 s / +4.4 s on the touched tests (≤ 15 s). Every commit-creating git call in new tests passes an explicit identity.
- Own ledger 71 lines: 48 KILLED, 23 SURVIVED (3 controls). Non-blocking carries: a ready card is never exercised at the runner level (the route fixture only has a draft card); no lock witness across the label/PR calls; dropping `finishPreDispatchFence` in `finishRemote` survives; nothing pins `RunOutput`'s nil-env scrubbing; the PR URL compare is exact-case (fails closed: a case-differing remote leaves a real PR "unproven"); a card expiring between the observed label and the PR dispatch reads "pull request pending" forever; the ready line's "finish record and cleanup pending" is an S11c promise; the terminal `gh pr view` argv changed shape (strengthened test, unverified against a real `gh`).
- **Controller re-measured** the judge's "equivalent in practice" pair as a double mutant (runner `j.PushPhase != "observed"` and store `p.phase='observed' AND p.version=3` both dropped, on a copy of `st-M3`): `pr/unobserved-push` FAILS — EQUIVALENT-PROVEN; nothing creates a PR.

**Gate 3b:** secret scan of the 23 branch files and the PR body clean (`scanned=24 hits=0 control=ok`). PR #750 CI run 46336876642 attempt 1 on `6efbe9f3`: verify gate and host build + test success; race gate red on `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` only ("1 decisions … the record names …", the race detector's two DATA RACE reports are its own known-positive control) — **row 266's fifth instance**; the file is not in the diff; locally `-race -count=5` 5/5 at base and 5/5 at the sprint head → `gh run rerun --failed` → attempt 2 **3/3** → `MERGEABLE CLEAN`, `origin/dev` unmoved → merged `--match-head-commit` **`f253d31`**; merge CI 3/3 at attempt 1 (run 46340501191: race, host build + test and ailang-code verify gates all success) → **LANDED.**

**Found:**
- **The no-terminal finish now reaches GitHub's pull request**, still gated on both key gestures, the V3 read-back and an observed push, with write-ahead steps so a lost reply is reconciled by reading, never by a second create.
- **The iteration-450 process fix paid for itself again:** running the planner's PENDING-OUTSIDE rows outside the sandbox before any commit found a fixture that could never have passed (a ref pointed at an object the bare remote did not hold). A sandboxed planner cannot see this class; it cost one ~3-minute planner round and nothing landed red.
- **A planner ledger can report `INSTRUMENT-FAILURE` for a kill:** three ids named subtests by a doubled path that `go test` never prints. The instrument was honest (it refused to call them KILLED), and re-running the exact edits showed all three die at their rows.
- **Row 266** (`TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` CI `-race` flake) recurred for the fifth time, the first on a product tree; base and head were 5/5 locally.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4's no-terminal finish now runs from the bar through two key gestures, a commit, a linked V3 card, a verified read-back, a push of exactly the approved commit, the label and the pull request with its exact URL. It stops before the finish record, detach and revoke (S11c).

**Ruled out:**
- **Committing on the round-1 plan and fixing the fixture after:** the red was in the plan's own new row; the outside rule sends it back before commit, and the planner's fix was one test row.
- **Treating the three M3 `INSTRUMENT-FAILURE` ids as survivors or as kills on the ledger's word:** re-measured by exact edit; all three die at their intended rows.
- **Attributing the race-gate red to S11b:** the failing test file is untouched, the sprint's `operator_finish_auth` change does not reach the decision count, base and head are 5/5 locally under `-race`, and row 266 already records four instances.
- **A round 2 for the judge's survivors:** 0 blocking; every survivor is a missing guard over production code the judge and the controller read as correct (the observed-push pair EQUIVALENT-PROVEN by double mutant); they lead S11c.

**Next:** row 243 **V4 S11c** — first the judge-458 test gaps (a ready-card runner row, a lock witness across the label/PR calls, the F6 re-check in `finishRemote`, `RunOutput`'s nil-env scrubbing, a case-insensitive or canonicalised PR URL compare, and a status line or terminal transition for a card that expires between the observed label and the PR dispatch); then `record-observed`, detach and revoke (which make the ready line's "finish record and cleanup pending" true); the dispatched-but-unproven push line; undispatched expiry and definitive push rejection; the successor finish; the real second runner process; N3; the start-to-PR Chrome pin; judge-456's carries. Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 459 — 2026-11-30 — row 243 V4 sprint 11c BUILT, NOT LANDED: judge sonnet FAIL 62 — the terminal `episode finish` no longer refuses a reused approval with a non-done outcome (B1, reproduced), and 16 of 26 judge mutants survive on `record-observed` guards (B2); branch `sprint/world-iter459-row243-v4s11c` pushed at `97981f54` (1,398 lines, outcome B: judge-458 gaps, case-tolerant PR URL + truthful status, M3a finish record); round 2 owed; rig disk hit 100% mid-iteration [PRODUCT]

**Pick:** row 243 V4 S11c, the record-458 Next and the head of the D-WORLD-130 loop track (243 V4 → 274 M1b-3 → …).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 125 rows, 0 OPEN (`mission_decisions.sh --check` / `--open`).
- **Re-measured at pick** (`origin/dev` `63c88ded`): no S11c plan, branch, PR or worktree; `git log origin/dev --grep S11c` names only the S11b plan. `git diff --stat f253d311 63c88ded -- cmd host docs app` empty (control `a9c6c39f..f253d311` 21 files). Design r1 (quorum r2 PROCEED 3/3) stands; S11b plan §8 and the record-458 Next are the scope.
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (49 comments; LEGACY watermark `2026-08-17T06:15:12Z`; the mission-scoped watermark `2026-10-27` is newer, so the older one governs).
- Step 6a rc 0: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, the same five iterations 451–458 reported; key names in the private controlplane notice only.
- `mission-world` inbox: 0 unread. Gate 0 ran 04:38 local, before the Monday 07:00 rotation boundary; the rotation ran at Gate 5.

**Gate 1:**
- Main checkout `dev` `43fe9dfb` was behind `origin/dev` `63c88ded`; state read from origin. Base `63c88ded5b01ab5830d3e7728d46639e9cafe60e@2026-11-30T03:39:16Z`.
- Skill drift 0: all 14 files at the resolved symlink target match origin.
- Dev check-runs on `63c88ded`: 3/3 success. Own-account open PRs #741 (docs) and #745 (row 275 S3) are attended sessions'; neither carries a later record.

**Routing evidence:**
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty. Codex ration 26.0% used / 29.8% allowed at Gate 3 (28.0% / 33.4% after the executor); probe rc 0.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool (`sonnet`, foreground). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` 551,845 (r1, ~68 min) + 231,819 (r2, ~20 min) · executor `codex:gpt-6.2-sol` 64,694 · evaluator Agent `sonnet` 152,985 (71 calls, ~35 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Worktrees from `mission-worktree.sh`: sprint, base, judge `eval/world-iter459-r1`, record.

**Baseline** (pristine `63c88ded`, outside, isolated `AILANG_STATE_DIR`, v0.64.1): store, authority, agentrun plain and race 0; verifygate 0 (176 s); verbs 0; broker 0 (264 s; 458's `TestExecProbeNet6ForeignDialIsRetriedNotRefused` did not recur); surfacepage plain and race 0; checkrun race 0; worktree race 0; cmd-plain 11 (row-271 e2e); daemon plain 3; daemon race 3 (the three SeTools e2e).

**Planner** (`codex:gpt-6.2-sol`, sandboxed, r1 ~68 min rc 0) → **outcome B**: M1 389 (test-only), M2 550, M3 = M3a 1,400 of 1,400.
- **M1 (6 files, production diff empty):** rows for judge-458's 12 survivors — `TestOperatorFinishReadyRoute/pr/ready` (a READY card's PR without `--draft`), a lock witness across the label and PR calls, `pr/f6-detached`, `TestCheckrunCompleteOutputScrubsInheritedEnv`, the PR link refused in cmd and on the daemon card, and repository-scope, title-digest, step-owner, stale-writer, receipt-state and dispatch-cwd rows.
- **M2 (12 files):** one PR URL parser folding only the owner/repo ASCII case (literal `https://github.com/`, exact `/pull/`, one canonical number compared with the PR's own number); a terminal line for a card that expires after the observed label and before the PR dispatch; closed/merged exact PRs show their state. Read projection only.
- **M3a (24 files):** `record-observed` on the existing private operator-proof handler, a durable dispatch receipt (record step v2, v3 + record ref; schema 10 unchanged), one W28 transaction (`CommitFinishRecord`) for the immutable record and both registry heads — which the terminal record path now shares — and the "finish recorded" line after read-back. No operator-action state or transition change (PR #745 untouched). Detach and revoke measured and carried to S11d.
- Sandbox ledger 17 kills, 3 must-live, 33 PENDING-OUTSIDE; §7 verbatim `FINAL_APPLY_RC 0`; controller round trip `diff -r` rc 0 at all three stages.

**Outside legs on the planner's stages BEFORE the executor (iteration-450 process fix) — caught two survivors:**
- M1 focused `GATE_RESULT issue=0` (53 ids, `UNEXPECTED 0`, only must-lives survive; 946 s); M2 likewise (1,153 s).
- M3 focused `GATE_RESULT issue=1`, `UNEXPECTED 2`: the planner's own `s11c-record-key-expiry-at-write` (runner verifies the card with the current clock instead of `evidence.StartedAt`) and `s11c-record-daemon-historical-key` (daemon `RecheckVerb` `Now: now` instead of `actual.StartedAt`) survived the whole `TestOperatorFinishRouteWorker` although the fixture clock was past both deadlines. M3 Chrome paired 3/3 vs 3/3.
- **Planner round 2** (codex, ~20 min, rc 0): diagnosis (b) — both historical-clock branches are redundant (`CheckConfirmation` reads the clock only for the clock-behind check and revocation; the dispatch journal requires `consumedAt <= startedAt < cardExpiry`), so both are removed; `lost-reply-once` drops only an HTTP 200; `CommitFinishRecord` success rows read back the payload. M1 and M2 byte-identical; M3 1,398. Round trip `diff -r` rc 0 again.
- **Rig disk hit 100% during the round-2 M3 run** (`/System/Volumes/Data` 223 MiB free, falling ~25 MB/min with World's runs stopped; a pristine-base race reading failed "no space left on device"). The run was stopped (World's own PIDs) and discarded; a grep showed no other reading this iteration touched by ENOSPC. Sizes: `~/Library/Caches/go-build` 220 GB (only 8 entries older than 3 days, so age-trim frees nothing), `~/.ollama` 119 GB, `~/dev/sunholo-data` 89 GB, World's own `~/.ailang/state/world-iter438..457` 54 GB. World deleted only its own regenerable artifacts: 7 clean merged worktrees (457/458) via `git worktree remove`, 3,656 cache/state/export/stage-tree dirs and 312 full repo-tree copies under `world-iter438..457` (logs, ledgers, reports and `rt-*` ledgers kept) → 36 GiB free. Fleet ticket `disk-full:rig-data-volume` (blocking item).
- Re-run on the round-2 stage: M3 focused `GATE_RESULT issue=0` (52 ids, `UNEXPECTED 0`, only the 4 must-live controls survive; 1,396 s); Chrome paired start and finish 3/3 vs 3/3, finish under a 1777 parent PASS.

**Executor** (`codex:gpt-6.2-sol`): `FINAL_APPLY_RC 0`; snapshots 6/0/6, 12/0/12, 24/0/24, manifests ok, `cmp`-equal 6/6, 12/12, 24/24 to the stages (controller re-checked).

**Commits (on the pushed branch, not merged):** plan **`411e35c3`**; **M1 `f1a84cbc`** (NUMSTAT 389) and **M2 `032a1609`** (550) each on `ACCEPT_OK … outside` + `outside-1777` + the broker subprocess guard; **M3 `97981f54`** (1,398) on the same plus `COMMIT_GUARDS_OK`. `git archive 97981f54` = `st-M3` (`diff -r` rc 0).

**Judge** (Agent `sonnet`, ~35 min, own worktree at `97981f54`, restored): **FAIL 62**.
- **B1 (blocking):** `host/daemon` `TestEpisodeFinishRecordReuseAndSingleUse` FAILS at `97981f54` (`episode_finish_m3_test.go:66: record push-failed: 200 want 409`) and PASSES at base. In `host/daemon/episode_finish.go` `usedHead` is now empty unless the outcome is `done`, so the 409 on a consumed approval is skipped for `push-failed`, `pr-failed` and `ambiguous`: after a done finish the same approval replays with a non-done outcome, returns 200 and moves the episode head off the done record (an operator proof is still required). The planner's focused `DAEMON_RECORD` selector omitted this test.
- **Controller reproduced B1** first-party (base rc 0, head rc 1, same line), and the controller's whole compare on `st-M3` shows exactly that one new fail: daemon-plain `{TestEpisodeFinishRecordReuseAndSingleUse}` ∪ base 3; cmd-plain 11 = base; cmd-race 0 vs paired base 0 (753 s).
- **B2:** 16 of the judge's 26 production mutants SURVIVE: daemon `RecheckVerb` dropped, approver-identity match dropped, mismatching-used-record repair guard (`tx-repair-expect-any`), `outcome == done` in `verifyObservedFinish`, the daemon's `MatchesObserved`, the runner's read-back match and `ref != output.Record`, non-observed evidence allowed, `liveRunner` before the POST and in the receipt write, the episode lock released early, the receipt CAS in `AdvanceOperatorFinishRecord`, the runner's dispatch-state and push-SHA/card checks, `/pulls/` accepted. Two first-run "kills" came from the B1 red and were re-run with it skipped (survive); the ledger notes it.
- **Held:** the round-2 clock removal is sound; dispatch-after-expiry and never-dispatched refused (killed, planner's id reproduces); revoked approver refused in production (no test); one W28 transaction with one cutoff, CAS repair from the original predecessor, refused over a newer episode head; all 12 judge-458 survivors die at named rows on the M1 tree, M1 production diff empty; 22 URL probes (host case, userinfo, port, query, fragment, trailing slash, `/pull/07`, overflow, Kelvin sign, Arabic-Indic digit, …) refused, owner/repo case accepted; nothing claims detach/revoke happened; census 389 / 550 / 1,398; race on the route tests +2.2 s minimum (readings +5.7 / +2.2 / +22.1 s on a loaded rig).
- Report `~/.ailang/state/world-iter459/evaluator-r1.md`, ledger `judge/mutants.ledger` (84 lines).

**Gate 3b:** not reached — nothing merged. The sprint branch was secret-scanned (`scanned=27 hits=0 control=ok`) and pushed; no PR opened.

**Found:**
- **A real single-use regression in a shared finish path, caught by the judge and by the whole compare, not by any focused gate.** M3a moved the terminal `episode finish` record path onto the new `CommitFinishRecord` and, in doing so, stopped refusing a reused approval for non-done outcomes. The planner's focused selector covered the new record tests but not the existing `TestEpisodeFinish*` family of the file it rewrote — the iteration-445 stem rule ("every test whose name contains the touched file's stem") would have named it (`EpisodeFinish` ⊂ `episode_finish.go`).
- **The iteration-450 rule paid again:** outside legs found two named survivors before any commit; round 2 found the branches redundant rather than unpinned, and the judge confirmed that reading.
- **The rig ran out of disk.** The Go build cache alone is 220 GB and fully live; World's own old scratch held 54 GB. A disk-full reading looks like a red in pristine code.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4 S11c is built on a pushed branch, not on `dev`: judge-458's gaps are closed, the PR URL compare tolerates owner/repo case, and the runner can record an observed PR — once B1 and B2 are fixed and re-judged.

**Ruled out:**
- **Landing on a controller one-line fix for B1:** B2 leaves security-relevant guards (`RecheckVerb`, approver identity, stale runner, the episode lock, the receipt CAS) unpinned, the judge scored 62 < 70 on both, and a fix round plus re-judge plus CI did not fit the remaining ~1 h 40 min of the slot.
- **Treating B1 as a known red:** base passes it in the base worktree and in the baseline (daemon-plain base set is exactly the three SeTools tests).
- **Trimming the Go build cache by age:** only 8 entries were older than 3 days; it is a live cache shared by every mission, so it was left alone and ticketed.
- **Counting the contaminated round-2 run:** its failures carry "no space left on device"; it was discarded and re-run.

**Next:** row 243 **V4 S11c round 2** on `sprint/world-iter459-row243-v4s11c` (`97981f54`; resume, do not re-plan from scratch) — fix B1 (look up the used head for every outcome, return 409 when it exists, pass it to `CommitFinishRecord` only for `done`); put `TestEpisodeFinishRecordReuseAndSingleUse` and every `TestEpisodeFinish*` / stem-matched test of each touched file into the focused selectors; add behavioural rows for judge-459's survivors (revoked approver, approver identity, `RecheckVerb`, the mismatching-used-record repair guard, `outcome == done`, `MatchesObserved`, the runner read-back and `ref != output.Record`, `liveRunner` before the POST and in the write, the episode lock, the receipt CAS, dispatch state, push SHA/card, `/pulls/`); re-run the outside legs and the whole compare, re-judge, then land. S11d: detach and revoke, then the S11b §8 remainder. Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 460 — 2026-11-30 — row 243 V4 sprint 11c LANDED (PR #757, merge `75cadb8b`), round 2: the terminal `episode finish` again refuses a reused approval for every outcome (judge-459 B1 fixed) and judge-459's 16 surviving `record-observed` guards die at named behavioural rows; S11c (judge-458 gaps, case-tolerant PR URL, `record-observed` + one W28 transaction) lands; 436 lines round 2, 1,778 cumulative; judge sonnet FAIL 62 → PASS 85 [PRODUCT]

**Pick:** row 243 V4 S11c round 2, the record-459 Next (resume on `sprint/world-iter459-row243-v4s11c` at `97981f54`; do not re-plan).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 126 rows (an attended D-WORLD-139 landed during this fire), 0 OPEN.
- **Re-measured at pick** (`origin/dev` `85c662d1`): no merged S11c; the branch head `97981f54` and its worktree are clean; `git diff 63c88ded 85c662d1 -- cmd host docs app` empty, so judge-459's base reading still describes dev.
- Claim sent to `controlplane` before routing.

**Gate 0:**
- Stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives (2 comments, both the loop's own).
- Step 6a rc 0: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, all on #635 and the same five iterations 451–459 reported; key names in the private controlplane notice only.
- `mission-world` inbox: 0 unread.

**Gate 1:**
- Main checkout `dev` `43fe9dfb` was behind `origin/dev` `85c662d1`, so state was read from origin. Base `85c662d15dddec995bded78487bff072672d6b9b@2026-11-30T08:48:02Z`.
- Skill drift: all 14 files at the resolved symlink target match origin.
- Dev check-runs on `85c662d1`: 3/3 success.
- Own-account open PRs #741 and #745 were attended sessions'; both merged to dev during this fire (`5b470a1b`). They share no file with this sprint, which changes no operator-action state.

**Routing evidence:**
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0.
- Resolver output, followed verbatim:
  - planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed);
  - executor `recipe codex:gpt-6.2-sol declared:provider-pin`;
  - evaluator `agent-tool sonnet declared:alias-pin`;
  - no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool (`sonnet`, foreground). **Every required role spawned; none failed to spawn.**
- **One controller instrument defect.** The first executor launch exited rc 1 at once ("No such file or directory"): the run script, copied from iteration 459 by `sed s/world-iter459/world-iter460/`, had also rewritten the worktree path. Fixed and relaunched; not a lane failure. `commit_ms.sh` carried the same defect, caught by reading it before use.
- Token use:
  - controller `claude-opus-5-5` (session; tok: not reported);
  - planner `codex:gpt-6.2-sol` 306,107 (~24 min);
  - executor `codex:gpt-6.2-sol` 44,928;
  - evaluator Agent `sonnet` 98,947 (30 calls, ~30 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.

**Planner** (`codex:gpt-6.2-sol`, sandboxed, ~24 min, rc 0) → plan `56945b3f` (a `## Round 2 (iteration 460) — M4` part appended to the S11c plan), **M4** 436 lines vs `97981f54` (6 files), 1,778 cumulative.
- **B1:** `host/daemon/episode_finish.go` looks up `world/episode-finish-used/<approval>` for every outcome. A consumed approval on a terminal request returns 409 as at base. The used head goes to `CommitFinishRecord` only for `done`. This is the only production change (+18/−20).
- **B2:** one behavioural row per judge-459 survivor, plus `pr-failed`/`ambiguous` rows in `TestEpisodeFinishTerminalApprovalReuse`. The new tests live in `operator_finish_record_guards_test.go` and `episode_finish_round2_test.go`, and in the store `repair-foreign-used` row.
- **Size:** the controller accepted that round-2 fix rows take the sprint past the 1,400 first-round cap (1,778), rather than splitting already-judged code into another PR. The judge was told and scored scope on merit.
- Census unchanged apart from the handler; no schema, `.ail`, subprocess-site, context-root or operator-action change. `FINAL_APPLY_RC 0` from its own block.

**Controller (outside the sandbox, before the executor):**
- **B1 reproduced first-party:** base `63c88ded` rc 0, `97981f54` rc 1 (`episode_finish_m3_test.go:66: record push-failed: 200 want 409`).
- **Round trip:** `diff M4` from the plan onto a fresh `git archive 97981f54` is `diff -r` rc 0 against `st-M4` for cmd, host and docs.
- **Focused outside leg** (874 s): accept outside / race / 1777 all `ACCEPT_OK`; daemon race budget +0.09 s. Named mutants: **all 16 judge-459 survivors KILLED** at the plan's rows, the planner's `m4-terminal-used-lookup-done-only` and `m4-terminal-non-done-consumes` KILLED, two must-live controls SURVIVED; `UNEXPECTED 0`, `GATE_RESULT issue=0`.
- **Whole leg in parallel** (1,329 s), each equal to its base: cmd-plain 11 = base 11; daemon-plain 3 = 3; daemon-race 3 = 3 (503 s ≤ 900); verifygate 0; broker subprocess-site 0. `GATE_RESULT issue=0`. cmd-race was not run locally; CI ran it.
- **Chrome leg skipped:** M4 changes no UI, asset or status line.

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK M4`, `ACCEPT_OK M4 fast`, `SNAPSHOT_OK M4`, `FINAL_APPLY_RC 0`; manifest 6/6, `cmp` 6/6 to `st-M4` (controller re-checked).

**Commits:** plan **`56945b3f`**; **M4 `9b34e482`** through the plan's `commit-M4` gate (accept outside + 1777, `COMMIT_GUARDS_OK`), NUMSTAT 436 vs `97981f54` / 1,778 vs `63c88ded`. HEAD files `cmp`-equal to the snapshot. Secret scan `scanned=8 hits=0 control=ok`.

**Stem check (iteration-459 process fix), run LATE:** the rule wants the controller to derive it before the executor. This fire delegated it to the planner's directive and ran it after the commit, before merge. Result: all 8 `TestEpisodeFinish*` tests are in M4's `DAEMON_RECORD`, and a fabricated name reads MISSING. The whole daemon compare had already matched the base fail set.

**Judge** (Agent `sonnet`, ~30 min, own worktree `eval/world-iter460-r1` at `9b34e482`, restored): **PASS 85**, 0 blocking.
- B1 fixed: every `TestEpisodeFinish*` passes (8). Reverting only the handler change fails the old test and the new `pr-failed`/`ambiguous` rows.
- All 16 exact judge-459 edits re-applied: each KILLED at its named row, rows behavioural.
- Its own 19 mutants: 8 KILLED, 10 SURVIVED, 1 compile failure re-anchored.
  - The survivors are untested guards in M3a code, not regressions.
  - Main survivor: the daemon's used-head-only repair wiring has no route or daemon row (store only).
  - The `Base.SHA`/`ReportSHA256`/`Draft` field guards in `verifyObservedFinish` have no row.
- Planner ids reproduce, and six judge-459 ids on M4's files are still KILLED. `j459-terminal-used-always` is an INSTRUMENT-FAILURE (its anchor was rewritten).
- Non-vacuity shown, existing tests only extended, census 436 / 1,778 (control 1,398), no commit-creating git in new tests, race within noise.
- Report `~/.ailang/state/world-iter460/evaluator-r1.md`, ledger `judge/mutants.ledger` (52 lines).
- **Controller re-measured:** on the judge worktree, unmutated `TestEpisodeFinish*` rc 0. Deleting the done-only clear (non-done records consume the used head) → KILLED by `TestEpisodeFinishRecordReuseAndSingleUse` and `TestEpisodeFinishOperatorProofAC11`. Restored clean.

**Gate 3b:** PR #757 CI on `9b34e482` attempt 1: verify and host build+test SUCCESS, race FAILURE on `cmd/world-publish` `TestAppsVerbSlowConfirmation` ("put object outcome is uncertain … context deadline exceeded" under its 50 ms per-phase budget; attended row-274 code outside this diff; the log's two DATA RACE blocks are the gate's own race control). Locally `-race -count=10` passes 10/10 at head and base under load ~14; attempt 2 3/3 SUCCESS. Dev moved 18 files during the fire (#741, #745, #754–#756, #758, incl. `docs/QUICKSTART.md`), so the controller updated the PR branch with dev (head `85e61f4c`, tree identical to its local `git merge-tree`) and re-ran CI: 3/3 SUCCESS. Merged `75cadb8b` (dev had taken #759, row 275 S5, in between; whole `host/store` at the merge rc 0). **Merge CI run 46404798577 attempt 1: 3/3 success.**

**Found:**
- **Round 2 by a fresh planner was fast and sufficient.** One codex run, ~24 min, killed all 16 survivors with no outside-leg surprise. Iteration 459's planner context was gone, so the directive carried the judge report and its mutant file instead. Those two artifacts were enough.
- **Copying a previous iteration's scripts with a blanket `sed` on the iteration number also rewrites the reused worktree path** (`.wt-world-iter459-…`). One relaunch cost ~1 min. Instance 1; recorded, not a process change.
- **Dev moved 18 files under the PR in one fire** (attended row 275 S3–S5, the OS-after-files docs, the trajectory panel removal), including `docs/QUICKSTART.md`, which many finish tests read. A PR green on a stale merge ref says nothing about the merge, so the branch was updated with dev and CI re-run on that exact tree before merging; one more attended merge still slipped in before the merge button, and merge CI covered it.
- **New CI timing flake, instance 2 within this fire (also red on the docs-only record PR #762, race attempt 1):** `cmd/world-publish` `TestAppsVerbSlowConfirmation` (attended row 274 M1b-2) gives each store phase 50 ms and failed under CI `-race` with "context deadline exceeded"; 10/10 locally at head and base under load ~14, green on re-run. Not World loop code and not this iteration's item (one item per iteration); recorded for whoever owns row 274 M1b-2 next, with the measured cause: a fixed 50 ms per-phase store budget is tighter than a CI race runner's put.
- **The stem rule is written for the controller, and a controller under time pressure delegates it.** The planner did the job correctly here, but the rule's point is an independent check. Running it late (after the executor) still caught nothing missing.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. On `dev`:
- the runner records an observed PR's finish through `record-observed` and one W28 transaction;
- the PR URL compare tolerates owner/repo case;
- the terminal finish's single-use guarantee is restored.

**Ruled out:**
- **Splitting M1+M2 into their own PR and parking M3a for S11d:** judge-459 found M1 and M2 sound and B1 small. Re-judging the same code twice would cost a CI and a judge round for no new evidence.
- **Re-planning S11c from scratch:** M1–M3a were judged sound apart from B1/B2.
- **Running the Chrome leg on M4:** no UI or asset change.

**Next:** row 243 **V4 S11d**:
- detach and revoke after the record, with a terminal action state for the finished action;
- judge-460's carries: a route-level row for the used-head repair wiring, rows for the `Base.SHA`/`ReportSHA256`/`Draft` field guards in `verifyObservedFinish`;
- then the S11b §8 remainder (dispatched-but-unproven push line, undispatched expiry, definitive push rejection, successor finish, second runner process, N3, start-to-PR Chrome).

Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 461 — 2026-11-30 — row 243 V4 sprint 11d LANDED (PR #766, merge `21e9bb6a`), round 1: after the observed World record the runner detaches exactly the finished worktree and revokes exactly the frozen episode credentials (reserved → dispatched → observed, each read back) and one CAS ends the finish action in `succeeded`; judge-460's 12 surviving guards die at named behavioural rows; the operator-action AILANG law gains the finish row; M1 215 + M2 → 1,062 lines; judge sonnet PASS 84, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11d, the record-460 Next (a fresh plan).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 127 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `452705ea`): no S11d commit, plan, branch or PR. S11c merged as `75cadb8b`; `git diff --stat 75cadb8b 452705ea -- cmd host docs app` = 6 files, +807/−0, all row-275 law drift tests and `host/lawratchet`.
- Design `w-world-address-bar-verbs-v4` quorum: PROCEED, 3/3 pass, `absent_reviewers` empty.
- Claim sent to `controlplane` before routing.

**Gate 0:**
- Stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives.
- Step 6a: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, all on #635, the same five earlier fires that iterations 451–460 reported. Key names are in the private controlplane notice only.
- **Attended ruling acknowledged:** D-WORLD-140 = **B** (*"lets do 140 - B and we send a message to ailang to help do so"*). It was recorded directly in the ledger at `6edbbf14` (PR #761, 13:25, between fires; created `ded68d7a`). `mission_ledger_provenance.sh` reads `verdict=fleet` (non-squash). On this rig the fleet bot is also the identity of Mark's attended sessions, and no World fire was live at 13:25, so the row is **not re-opened**. It is flagged here for the record. Row 286 is ordered after rows 274 M2 and 276 and was not this fire's pick.

**Gate 1:**
- The main checkout is on the attended `feat/surface-apps-lane` with uncommitted work, so it was not touched; state was read from origin.
- Base `452705eab278898d493e02e70afedd7bb88fb92a@2026-11-30T12:48:31Z`.
- Skill drift: all 14 files at the resolved symlink target match origin.
- Dev check-runs on `452705ea`: verify success, Go build+test and race pending at read; the parents `e1c1045f` and `72393ac7` are 3/3 success.
- No own-account open PR.

**Routing evidence:**
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0.
- Resolver output, followed verbatim:
  - planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed);
  - executor `recipe codex:gpt-6.2-sol declared:provider-pin`;
  - evaluator `agent-tool sonnet declared:alias-pin`;
  - no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool (`sonnet`, foreground). **Every required role spawned; none failed to spawn.**
- **First World fire on worktree slots** (skill `e5336c1b1`, landed 10:21 today): sprint `exec-1` on `sprint/world-iter461-row243-v4s11d`, pristine `base-1`, `judge-1` at the M2 commit, `record-1`. Every acquire was `ready` within one 20–30 s wait.
- Token use:
  - controller `claude-opus-5-5` (session; tok: not reported);
  - planner `codex:gpt-6.2-sol` 489,433 (~55 min);
  - executor `codex:gpt-6.2-sol` 59,527;
  - evaluator Agent `sonnet` 153,529 (52 tool calls, ~28 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.

**Baseline** on pristine `452705ea` (`base-1`). Every leg was 0 except:
- cmd-plain 11 (row-271 real-binary e2e);
- daemon-plain 5 under load ~55 (the 3 SeTools e2e tests, plus `TestAGUISlowReaderCutIsResumable` and `TestSeToolsRunBenchmarkTasksEndToEnd`);
- daemon-race 3;
- verifygate 1 (`TestMissionConfigDefaultFlowIntegration`);
- broker 1 (`TestExecProtectedCheckTimeout`).

**Planner** (`codex:gpt-6.2-sol`, sandboxed, ~55 min, rc 0) → plan `89a1de43`, **outcome A**.
- **M1, test-only, 215 lines:** a named behavioural row for each of judge-460's 12 survivors. The used-head-only repair through `record-observed` and the forged `Base.SHA`/report digest/draft requests are rows under `pr/record-observed`; the terminal `done` without a PR number is a `TestEpisodeFinishTerminalApprovalReuse` row. `^TestEpisodeFinish` is the permanent daemon selector.
- **M2, 1,062 cumulative (1,064 unfiltered, +1 line in `scripts/verify_ail.sh`):**
  - **Freeze:** one atomic `actionID:targets` row freezes the worktree, linked admin, ref, finished SHA, record ref and the episode's exact credential IDs before the first cleanup dispatch.
  - **Steps:** `actionID:detach` and `actionID:revoke` cleanup steps go v1 reserved → v2 dispatched → v3 observed.
  - **Detach:** `update-ref --no-deref HEAD <sha> <sha>`, after checking the raw HEAD; a moved HEAD or a different ref blocks.
  - **Revoke:** the shared loop with an explicit frozen ID list, ownership checked, absence read back.
  - **Terminal:** one CAS, `awaiting-pr-confirmation → succeeded`, only on exact record and targets receipts plus both observed steps.
  - **Law:** `operatoraction.ail` +1 `allowed` row, `countAllowed` 9 → 10, the cleaned status line. The pinned `ailang prompt` was read before the edit.
  - Schema 0; context roots and subprocess sites equal the base.
- **False premise caught:** the directive said the card shows "finish record and cleanup pending". Base says "finish recorded" (`docs/QUICKSTART.md:2302`), and the plan kept that text.

**Controller (outside the sandbox):**
- **Round trip:** `diff M1`/`diff M2` from the plan onto a fresh `git archive 452705ea` is `diff -r` rc 0 against `st-M1`/`st-M2` for cmd, host, docs, scripts and sketches.
- **Stem check (iteration-459 process fix), run BEFORE the executor this time:** the controller's own stem derivation (48 tests across the touched files) is 48/48 in the planner's list; a fabricated name reads absent.
- **M1 focused:** accept outside / 1777 / race OK. Named mutants: **all 12 judge-460 survivors KILLED** at their named rows, the 2 must-live controls SURVIVED, `UNEXPECTED 0`.
- **M2 focused:** accept outside / 1777 / race OK. Named: 33 KILLED, 3 must-live SURVIVED, 2 `INSTRUMENT-FAILURE`. Both failed at the named row:
  - `cleanup-revoke-refreshes-ids` failed with exactly the expected text, and the judge independently KILLED it;
  - `cleanup-terminal-never-completes` (`AND 2=` → `AND 3=`) failed one assertion earlier, on the terminal CAS conflict.

  The controller reads both as KILLED.
- **M2 whole**, against the base fail sets:
  - cmd-plain 11 = 11; daemon-plain 3 ⊆ 5; daemon-race 3 = 3; store 0/0;
  - cmd-race: one new fail, `TestWorldContextAndStatusline` (`world-context: signal: killed`, `hosts_awareness_test.go`, a file M2 does not touch). It passed 3/3 alone under `-race` at the stage and at the base.
- **Chrome:** M2 paired 3/3 vs 3/3 for cmd and daemon at load 3–9. M1 read cmd 2/3 at base vs 1/3 at stage at load ~40. M2's stage contains M1's changes, so its clean reading supersedes M1's.
- **Guard-instrument defect** (the plan's `commit-guards.sh`):
  - It put `TMPDIR` under a ~95-char scratch path. At that length `host/broker` `TestExecFailureClassesReachTheRecord` truncates its reason with "…" and **fails at the pristine base too**. With a 57-char path, base and stage both pass.
  - The other guard reds (`TestAilangRunCapsOnTheToolBinary`, `TestExecProbeNet6ForeignDialIsRetriedNotRefused`) are listed load-sensitive. They sit in a package with 0 changed files, and each passed alone at M1 and at the base.

**Executor** (`codex:gpt-6.2-sol`, run in parallel with the outside legs): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1 and M2 and `FINAL_APPLY_RC 0`. Manifests 4/4 and 23/23; `cmp` 4/4 and 23/23 to the stages (controller re-checked). One deviation: it set `REHEARSAL_ROOT` so the acceptance logs went to `exec-logs`. That is harmless.

**Commits:**
- plan **`89a1de43`**;
- **M1 `f78c6893`** (215);
- **M2 `e34d5dbe`** (1,062; guards rc 0 on that run).

M1's first two gate runs refused on the guard-instrument reds above. The third ran the broker attribution plus the subprocess-site, law, lawratchet and semantic_share checks, after accept outside/1777 had already passed on the identical tree. Secret scan `scanned=27 hits=0 control=ok`; no closing keywords.

**Judge** (Agent `sonnet`, ~28 min, own slot `judge-1` at `e34d5dbe`, restored): **PASS 84**, 0 blocking.
- **M1:** production diff empty; all 12 judge-460 exact edits KILLED at their named rows; rows behavioural (refusal class, POST count, read log, byte-equal world and credential DBs).
- **M2:** read line by line. Nothing happens before the observed record; `succeeded` is reachable only through the exact-bytes CAS; the PR link is kept. The new law row is exactly the finish `awaiting → succeeded` row. Mutating the Go site's from-state is KILLED by `TestOperatorActionLifecycleLaw`, and widening the law is KILLED by the AILANG inline test. The `verify_ail.sh` change is only 8 → 9. `verify_ail`, `semantic_share` and `lawratchet` passed.
- **Mutants:** 9 planner ids re-run as expected. 28 of its own: 11 KILLED (incl. the must-die control), 13 SURVIVED (incl. the must-live control). The survivors mostly duplicate a store CAS or an exact-byte check.
- **Real row gap:** `detach-observed-reattached-allowed` — the `!detached` fence on an already-observed detach has no row.
- Non-vacuity shown; no existing assertion weakened; census 215 / 1,062; no commit-creating git in new tests; `pr/cleanup` race 5.3–7.0 s, `TestSessionRevokeByEpisode` green alone.
- **Controller re-measured the gap:** with the fence removed, the whole `TestOperatorFinishRouteWorker` is rc 0 and all 13 cleanup rows pass. The gap is confirmed and carried. The code guards the case; only the row is missing.

**Gate 3b:**
- Dev moved during the fire: attended #765 (surface apps lane, `host/surfacepage` only, no file shared with this sprint).
- PR #766 opened on base `bfe698dd`. CI **3/3 at attempt 1** (verify, Go build+test, race), then `MERGEABLE CLEAN` and merged `--match-head-commit` → **`21e9bb6a`**.
- Merge CI: run 46457998662 on `21e9bb6a` **3/3 success** at attempt 1 (verify, Go build+test, race) → **LANDED**.

**Found:**
- **The plan's guard script reds for its own location.** A long `TMPDIR` truncates a broker error message at the base too. It cost two commit-gate runs (~25 min). Instance 1 for this test; it is the iteration-133 location class (*the location you run a check FROM is part of the instrument*), now in path length rather than `/tmp`.
- **The rig was loaded to ~55 by other sessions' work for most of the fire.** Load-sensitive tests flipped in both directions (`TestAGUISlowReaderCutIsResumable` red at base, `TestWorldContextAndStatusline` red at stage, M1 Chrome 2/3 vs 1/3). Each was settled by an alone re-run or a low-load pair, never by rc.
- **The planner checked a premise in the directive and found it false**: the "cleanup pending" line did not exist. That is rule 3b(v) working in the right direction.
- **Slots worked** on their first World fire: four slot trees, all ready at once, none cold-built from scratch.
- The background-task time limit stopped a long chained outside job (focused M1+M2 and two Chrome legs) after the M1 Chrome leg. The M2 Chrome leg was re-run on its own. Chain fewer legs per background call.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`:
- the finish runner cleans up exactly what it finished and ends the action in `succeeded`;
- judge-460's guards are pinned;
- the lifecycle law covers the new transition.

**Ruled out:**
- Running the M1 commit gate a third time in full: accept outside/1777 had passed on the identical tree. Only the guard step was in question, and its reds were measured at the base.
- Treating `TestWorldContextAndStatusline` as M2's: the failure is a subprocess kill in a file M2 does not touch, and it passed 3/3 alone at both trees.
- Blocking on the judge's re-attached-HEAD gap: it is a missing row, not a missing guard (reproduced). It is carried to S11e.

**Next:** row 243 **V4 S11e**:
- judge-461's carries: a row for HEAD re-attached after the observed detach and before the revoke; a >500-credential revoke row or a cap refusal; a stronger premature-success mutant (`0<`); pin or delete the redundant runner guards;
- then the unproven already-dispatched push line, undispatched expiry, definitive push rejection, the successor finish, the second runner process, N3, start-to-PR Chrome.

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter461/readings.md`.

## 462 — 2026-11-30 — row 243 V4 sprint 11e LANDED (PR #769, merge `ffbcb1a8`), round 1: judge-461's surviving guards die at named behavioural rows (test-only M1); a 501-credential witness proves the finish cleanup freezes and revokes every episode credential; a dispatched-but-unproven push now says so on the CLI and the card through one projection bound to a new AILANG derivation; M1 529 + M2 → 780 lines; judge sonnet PASS 82, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11e, the record-461 Next (a fresh plan).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 127 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `9ce16890`): no S11e commit, plan, branch, PR or worktree; S11d merged as `21e9bb6a`; the four mission slots were clean.
- Design `w-world-address-bar-verbs-v4` quorum artifact present (PROCEED 3/3, 2026-11-18).
- Claim sent to `controlplane` before routing.

**Gate 0:**
- Stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives (4 comments, all the loop's own).
- Step 6a: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, all on #635, the same five earlier fires that iterations 451–461 reported. Key names are in the private controlplane notice only.
- Inbox: no unread `mission-world` messages; the two old unread rows on other inboxes predate this fire and were handled by earlier iterations.

**Gate 1:**
- Base `9ce168900d177209a583cbb14cf249f76f50fc21@2026-11-30T17:00:15Z`. The main checkout is 6 behind origin with attended untracked work, so it was not touched; state was read from origin.
- Skill drift: all 14 files match origin at both the resolved symlink target and the pin worktree.
- Dev check-runs on `9ce16890` (docs-only record): verify success at read, Go build+test and race pending; `21e9bb6a` was 3/3 at merge (iteration 461).
- No own-account open PR.

**Routing evidence:** base=ffbcb1a8c3ad1b10b77402cfbdd3f2ee8744dc91@2026-11-30T21:08:33Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, background, polled to completion). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner `codex:gpt-6.2-sol` 497,857 (~52 min); executor `codex:gpt-6.2-sol` 45,657 (~3 min); evaluator Agent `sonnet` 122,029 (44 tool calls, ~38 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter462-row243-v4s11e`, pristine `base-1`, `judge-1` (detached candidate), `record-1`.

**Baseline** on pristine `9ce16890` (`base-1`, load 2–6): every leg 0 except cmd-plain 11 (row-271 real-binary e2e), daemon-plain 3 and daemon-race 3 (the `TestSeTools*` real-binary tests). verifygate and broker were 0 at this load.

**Planner** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `9639e739`, **outcome A**.
- **M1, test-only, 529 lines:** a behavioural row for each judge-461 survivor — `detach-observed-reattached`, the writer's owner re-check, record-ref/commit/start-base/config/manifest-ref mismatches, targets version, detach owner and old-SHA compare, reserved version, two-action ordering, partial reserve count, wrong-step-owner advance, revoke of an absent id, a read-back error (a disposable SQLite trigger; no production hook) — and the stronger `0<` premature-success mutant replacing the weak one.
- **M2, 780 cumulative (784 unfiltered):** `TestOperatorFinishCleanupCredentialFreeze` (501 credentials through the real store; both cap mutants die there); `OperatorFinishJournal.PushStatus` shared by `operator_finish_runner.go` and `surface_operator_read.go`; `operatoraction.ail` +17 lines (`finishPushLine` and three examples), bound by `TestOperatorDerivationLaws`; `scripts/verify_ail.sh` pinned count; QUICKSTART example run as printed. Schema 0; context roots and subprocess sites equal the base.
- **False premise caught:** the directive said the cleanup freeze used the 500-capped `ListSessions`. It uses `ListEpisodeSessions` (`LIMIT -1`, `operator_finish_cleanup.go:103`); the capped call is `finishProfile` (`episode_finish_operator.go:123`). The carry became a witness, not a fix.

**Controller (outside the sandbox):**
- **Round trip:** `diff M1`/`diff M2` from the plan onto a fresh `git archive 9ce16890` is `diff -r` rc 0 against `st-M1`/`st-M2` for cmd, host, docs, scripts and sketches.
- **Stem check** (before the executor): the controller's own derivation (11 tests across the touched files) is 11/11 in the planner's list; a fabricated name reads absent.
- **M1 focused:** accept outside / 1777 / race OK; named mutants `UNEXPECTED 0` (every judge-461 survivor KILLED, must-live controls SURVIVED).
- **M2 named** (re-run after the first job hit the 2 h background cap): 10 KILLED incl. both `push-*-projection-bypassed`, must-live SURVIVED, `UNEXPECTED 0`. Accept outside-1777 and outside-race OK.
- **M2 whole** vs base fail sets: cmd-plain 11 = 11; daemon-plain 3 = 3; store-race 0. daemon-race timed out at 45 m under load (INSTRUMENT FAILURE) and was re-run: 3 = 3, 0 new. store-plain's `TestConvertedStoreMethodsM5a/M5b` (timing bounds) passed 2/2 alone on stage and base and the whole package passed at load ~20. cmd-race's `TestCLIRealSubprocessEpisode` (`build subprocess binary: signal: killed`) passed alone under `-race`; base cmd-race itself took 1,350 s at load 79–95.
- **Not run:** the plan's Chrome legs (load 30–195 most of the fire; CI skips Chrome). Recorded as unmeasured.

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1 and M2 and `FINAL_APPLY_RC 0`; manifests 3/3 and 15/15; `cmp` to the stages 3/3 and 15/15 (controller re-checked).

**Commits:** plan **`9639e739`**; **M1 `42870e6b`** (529; the plan's commit gate passed first time); **M2 `37f66304`** (780).
- **M2's commit gate took six runs.** The plan's gate failed three times: twice its pristine-base focused leg hit the 20 m test timeout at load 96–195, and once the stage leg's only red was `TestOperatorWorktreeWindow` (paired alone 2/2 stage vs 2/2 base, and 2/2 beside the new M2 tests). The controller then gated on the stage only: stem selectors 0 new vs base; `host/verifygate` `TestMissionConfigDefaultFlowIntegration` red 2/2 at the PRISTINE BASE too at load 25–34; broker `TestAilangRunCapsOnTheToolBinary`/`TestExecProtectedCheckTimeout` passed alone (0 M2 files in `host/broker`); then lawratchet, the subprocess-site test, both operator law drift tests, `semantic_share.sh --check`, the semantic-share arms and pinned `verify_ail.sh` all rc 0.
- Secret scan `scanned=17 hits=0 control=ok`; no closing keywords.

**Judge** (Agent `sonnet`, ~38 min, own slot `judge-1` at candidate `542998e8` = M1 + the executor's M2 snapshot; the controller proved `542998e8^{tree}` = `37f66304^{tree}` = `b9e8e1d5`): **PASS 82**, 0 blocking.
- **M1:** production diff empty; all 18 judge-461 exact edits and the stronger premature-success mutant KILLED at their named rows; rows behavioural (refusal class plus a 5-way unchanged-state snapshot); the read-back fault adds no production hook.
- **M2:** the 501 witness mints through the real store API and checks every credential frozen in order and revoked; both cap mutants die there; a resumed credential stays live, consistent with design §3.3. The new line cannot appear for an undispatched or observed push; `"L" + line[1:]` is safe (`PushStatus` always begins "local commit"); both projection bypasses KILLED; QUICKSTART run as printed.
- **Law:** mutating `PushStatus` is KILLED by `TestOperatorDerivationLaws`; mutating the `.ail` body survives the Go drift test but `ailang test` kills it (`finishPushLine_test_2`); `allowed`/`countAllowed` unchanged; the `verify_ail.sh` change is one pinned count.
- **Mutants:** 28 of its own: 17 KILLED; 12 survivors duplicate store/runner pre-conditions (cleanup CAS digest/receipt/version predicates, runner dispatch-receipt and start-remote fences, frozen-step owner); 2 equivalent by reading; its must-die control `ctl-must-die-stateguard` (complete from a non-awaiting state) SURVIVED — a row gap.
- Non-vacuity shown; no existing assertion weakened; census 780 / control 529; fixture identity explicit; the 501 witness `-race` 13.4 / 15.7 / 4.0 s at load (budget 12 s, minimum inside).
- **Judge finding reproduced by the controller:** "`TestOperatorFinishRouteWorker` failed in 2 of 3 `-race` runs at load 55–60" — re-run alone under `-race` at load ~23: PASS at stage (65.9 s) and at base (37.7 s). Not reproduced; the stage-vs-base gap is one noisy pair and is carried for CI's race time to decide.

**Gate 3b:** PR #769 CI 3/3 at attempt 1 on head `37f66304` (verify, Go build+test, race; race `cmd/ailang-worldd` 533.8 s, `host/daemon` 508.4 s against the 900 s bound), then `MERGEABLE CLEAN` and merged `--match-head-commit` → `ffbcb1a8`; merge CI run 46513488774 on `ffbcb1a8` **3/3 success** at attempt 1 → **LANDED**.

**Found:**
- **`commit-guards.sh` runs under `set -e`, so its first red guard silently skips every guard after it.** Two of M2's gate runs ended at verifygate and then broker, and the law, lawratchet, semantic-share and `verify_ail` guards had not run at all. Only reading which `.rc` files existed showed it. Instance 1.
- **The plan's commit gate re-measures the pristine base inside every commit,** so a load spike kills the gate for the BASE tree, not the change (two 20 m timeouts). Instance 1 for that shape.
- **A judge on a candidate commit saves a round trip:** building M1 + the executor's M2 snapshot as a detached commit in the judge slot let the judge start ~25 min before the gated M2 commit existed; identical trees were proven by tree hash.
- **The planner refuted a premise the controller wrote** (the 500-cap freeze). Rule 3b(v) working in the right direction, second iteration running.
- Another session held the rig at load 95–195 for about two hours; the 2 h background-task cap killed the focused-legs job mid-M2.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: judge-461's guards are pinned; the cleanup provably covers more than 500 episode credentials; an operator sees a dispatched-but-unproven push as such, on the CLI and the card, and the line is AILANG law.

**Ruled out:**
- Fixing the credential cap in production: the freeze already enumerates completely; a witness pins it.
- Treating `TestOperatorWorktreeWindow`, `TestConvertedStoreMethodsM5a/M5b`, `TestCLIRealSubprocessEpisode`, `TestMissionConfigDefaultFlowIntegration` or the two broker tests as M2's: each passed alone or failed at the pristine base too, in packages or files M2 does not touch.
- Blocking on the judge's RouteWorker `-race` reds: not reproduced alone at stage under `-race`.
- Running the Chrome legs at load 30–195: three paired readings would not be informative; recorded as unmeasured.

**Next:** row 243 **V4 S11f**:
- judge-462's carries: a row for completing from a non-awaiting state; rows for the cleanup CAS digest/receipt/version predicates, the runner dispatch-receipt and start-remote fences and the frozen-step owner; a cheaper 501-credential witness (or a race-budget note);
- then undispatched push expiry, definitive push rejection, the successor finish, the second runner process, N3, start-to-PR Chrome, the judge-456 carries.

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter462/readings.md`.

## 463 — 2026-11-30 — row 243 V4 sprint 11f LANDED (PR #771, merge `38467434`), round 1: judge-462's surviving guards die at named behavioural rows (test-only M1, 161); an admitted push whose card expired before it was dispatched now expires through the existing `awaiting-pr-confirmation → expired` transition and says so on the CLI and the card through one projection bound to the `finishPushLine` AILANG law (M2, 560 cumulative); judge sonnet PASS 84, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11f, the record-462 Next (a fresh plan).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 127 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `ffbcb1a8`): no S11f commit, plan, branch, PR or worktree.
- Design `w-world-address-bar-verbs-v4` quorum artifact present (PROCEED 3/3, 2026-11-18).
- Claim sent to `controlplane` before routing.

**Gate 0:**
- Stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives (5 comments, all the loop's own).
- Step 6a: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, all on #635, the same five earlier fires that iterations 451–462 reported. Key names are in the private controlplane notice only.
- No rotation due: #752 was created after this week's Monday 07:00 local boundary.

**Gate 1:**
- Base `ffbcb1a8c3ad1b10b77402cfbdd3f2ee8744dc91@2026-11-30T22:18:14Z`. The main checkout was 10 behind origin with attended untracked work, so it was not touched; state was read from origin and from the open record branch.
- Skill drift: all 14 files match origin at both the resolved symlink target and the pin worktree.
- Dev CI on `ffbcb1a8` 3/3.
- **Iteration 462's record was not on `dev`:** PR #770 (docs only) was red on `go host build + test` at attempts 1–4, each time a different charter-listed load-sensitive test: `TestMarketingSupervisorFakeDaemonCleanup/shell-hup` (a1), `TestSeedRestartIgnoresASurvivingOldCopy/survivor` (a2, a4; row 259), `TestWorktreeSnapshotRefusesAConfiguredFilter` (a3). Attempt 5 went 3/3; merged `--match-head-commit f2d9d1fc` → `ad590619`. Merge CI attempt 1 red on the race job only (`TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`, row 266); `rerun --failed` → attempt 2 3/3.

**Routing evidence:** base=38467434ab5ddf3c20fda6747e40508d77cc7efd@2026-12-01T00:47:37Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0; codex 36.0% used / 45.4% allowed.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, background, completed with a full report). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner `codex:gpt-6.2-sol` 643,726 (~41 min); executor `codex:gpt-6.2-sol` 91,815 (~4 min); evaluator Agent `sonnet` 142,537 (52 tool calls, ~28 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter463-row243-v4s11f`, pristine `base-1`, `judge-1` (detached candidates), `record-1`.

**Baseline** on pristine `ffbcb1a8` (`base-1`, load 8–67): every leg 0 except cmd-plain 11 (row-271 real-binary e2e), daemon-plain 3 and daemon-race 4 (`TestSeTools*`), verifygate-plain 1 (`TestMissionConfigDefaultFlowIntegration`). cmd-race 0 at 519.8 s (recorded once by the plan's supplement script).

**Planner** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `73149bb8`, **outcome A**.
- **M1, test-only, 161 lines:** a behavioural row for each judge-462 survivor — `complete-not-awaiting` (the judge's own must-die control), `reserve-wrong-action-digest`, `complete-step-receipt`, `complete-step-version`, `next-record-version`, `advance-targets-version`, `advance-detach-receipt` (host/store); `record-dispatch-push`, `record-dispatch-pr`, `start-remote-mismatch`, `frozen-sha`, `frozen-owner` (runner); `TestOperatorFinishCardState`.
- **501 witness:** left as is with every assertion; `MintSession` owns its transaction and no batch API exists, so no honest cheaper form. Measured `-race` 3.48–9.93 s at stage (budget 12 s).
- **M2, 560 cumulative (562 unfiltered):** `finishCardCanExpire` lets the card-expiry selector and CAS expire an action whose ONLY push step is the linked approved decision's undispatched v1 reservation under the action's owner; a dispatched, observed, foreign-owner or mismatched push still blocks. Reuses `awaiting-pr-confirmation → expired` (no new `allowed` row; `countAllowed` 10; 12 state-update sites unchanged). `PushStatus` gains the expired-undispatched line, shared by the CLI and the card; `operatoraction.ail` `finishPushLine` +3 inline rows (`verify_ail.sh` pin 3 → 6). `TestOperatorFinishExpiryDispatchRace` (both orders and concurrent). Schema unchanged.
- **Moved to S11g:** definitive push rejection (83 measured boundary lines; a real bare-repo non-fast-forward probe exits 1 with git's rejection class in 0.37 s), the successor finish, the second runner process, N3, start-to-PR Chrome, judge-456's carries.
- **Premises corrected:** `reserved-not-expired` lives in `operator_finish_readback_test.go:291` and the real rejection row starts at `operator_finish_push_test.go:221`, not the files the S11e plan named.

**Controller (outside the sandbox):**
- **Round trip:** `diff M1`/`diff M2` from the plan onto a fresh `git archive ffbcb1a8` is `diff -r` rc 0 against `st-M1`/`st-M2` for cmd, host, docs, scripts and sketches.
- **Stem check:** the controller's own derivation (18 tests across the touched files) is 18/18 in the planner's 376-selector list; a fabricated name reads absent.
- **M1 focused:** acceptance OK; race pairs cmd min −5.16 s, daemon −0.48 s; outside mutant `j462-card-state-widened` KILLED at `TestOperatorFinishCardState`, `UNEXPECTED 0`; guards 8/8 rc 0.
- **M2 focused:** acceptance OK; race pairs cmd min −11.12 s, daemon −0.89 s; `expiry-cli-projection-bypassed` and `expiry-card-projection-bypassed` KILLED at `readback/reserved-expired`, `UNEXPECTED 0`; guards rc 0.
- **M2 Chrome:** paired base vs stage, cmd 2/3 vs 2/3 (`TestVerbBarEpisodeReportInChrome`, `TestVerbBarWhyInChrome` red on both sides), daemon 3/3 vs 3/3.
- **M2 whole** vs base fail sets: cmd-plain, cmd-race (523.3 s), daemon-race, store-plain, store-race equal. daemon-plain added `TestSeToolsRunBenchmarkTasksEndToEnd` — alone at the pristine base FAIL/PASS/FAIL, at stage PASS ×3 (a se-tools mock e2e test: "the mock saw [POST, GET], want exactly the one POST"). The whole leg's guard run added broker `TestExecProtectedCheckTimeout` and `TestIndeterminatePublishAppendsNoOutcomeAndIsNeverRetried`; M2 changes 0 broker files and both pass 2/2 alone at base and at stage.

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1 and M2 and `FINAL_APPLY_RC 0`; manifests 3/3 and 18/18; `cmp` to the stages 3/3 and 18/18 (controller re-checked).

**Commits:** plan **`73149bb8`**; **M1 `4fb10fa8`** (161; the plan's commit gate passed first time); **M2 `b69c7945`** (560).
- **M2's commit gate:** all nine guards rc 0 (verifygate, broker, lawratchet, broker subprocess sites, lifecycle and derivation laws, semantic share and its arms, pinned `verify_ail.sh`) — the S11f `commit-guards.sh` runs every guard and prints a full table, fixing iteration 462's `set -e` defect. Its acceptance leg's only red was the attributed `TestSeToolsRunBenchmarkTasksEndToEnd`. The controller committed on a recorded gate over those logs (`commit-M2-recorded.cmd`, every leg rc 0 except daemon = base set + that one test). The first version of that gate demanded a `FAIL SET OK` line per leg, which outright-passing legs never print; it refused, and was fixed to read the per-leg `.rc` files.
- Secret scan `scanned=20 hits=0 control=ok`; PR body `hits=0`; no closing keywords.

**Judge** (Agent `sonnet`, ~28 min, own slot `judge-1` at candidates M1 `8880858b` / M2 `b9a42195`; the controller proved `4fb10fa8^{tree}` = `5b6fef6b` and `b69c7945^{tree}` = `cf3208f7`, each equal to its candidate): **PASS 84**, 0 blocking.
- **M1:** production diff empty; every judge-462 edit KILLED at its named row and passing unmutated; `j462-ctl-must-die-stateguard` KILLED at `complete-not-awaiting`; rows behavioural (refusal class plus byte-identical state).
- **M2:** an ad hoc store test showed a second push, a dispatched v2, an observed v2 and a v3 push all refused with `ErrOperatorConflict`, store bytes unchanged; a push with no owner is blocked by a schema CHECK. Expiry keeps the commit, `v3_id`, approval, receipts and the v3-card step; after expiry the runner cannot dispatch. The race has one winner in every order. The new line appears only for an expired v1 reservation; CLI and card share `PushStatus`; QUICKSTART run as printed.
- **Law:** pinned `verify_ail.sh` rc 0 (isolated state), `semantic_share.sh --check` rc 0, lawratchet ok, both drift tests pass; Go `PushStatus` mutants die at `TestOperatorDerivationLaws`; an `.ail` text mutant dies under `ailang test`.
- **Mutants:** 23 production + 5 `.ail`; M2 fence/boundary/projection/status mutants KILLED, must-die KILLED. Survivors: 3 equivalent or redundant M2 (`v3link`, `phase-ne-observed`, `status-phase-dropped`); 8 predicates in the M1-pinned cleanup code no M1 row names (the owner ones real, the phase ones mostly equivalent by phase/version coupling); 3 `.ail` variants (`version == 1 → >= 1`, `version == 2 → >= 2`, `phase == "reserved"` dropped in the expired branch).
- Planner-ledger re-runs 11, all KILLED at named rows; must-live `expiry-sql-live-spacing` SURVIVED as labelled. Non-vacuity shown (3 weakenings). No existing assertion weakened (`readback/reserved-not-expired` became `reserved-expired` by design; the never-expire-a-dispatched-push guarantee survives at store level). Census 560 / control 161. No new commit-creating git call in tests. `-race`: `readback/reserved-expired` 0.21 s, M1 rows ≤ 0.11 s each, credential freeze 3.08 s; daemon +0.
- **Judge finding reproduced by the controller:** the `.ail` `phase == "reserved"` survivor — every `expired = true` inline row is (reserved, 1), ("", 0) or (reserved, 2), so the mutant passes all six; carried.
- **Judge hygiene:** its `/tmp` cleanup ran `rm -rf /tmp/j[A-Za-z0-9]*`, which can delete other sessions' `/tmp/j…` entries. Not measured what else it removed.

**Gate 3b:** PR #771 CI 3/3 at attempt 1 on head `b69c7945` (run 46544522882: verify, Go build+test, race; race `cmd/ailang-worldd` 342.9 s, `host/daemon` 374.5 s against the 900 s bound), then `MERGEABLE CLEAN` with `origin/dev` at `ad590619` (the docs-only iteration-462 record) and merged `--match-head-commit` → `38467434`; merge CI run 46546302549 on `38467434` **3/3 success** at attempt 1 (race `cmd/ailang-worldd` 334.5 s, `host/daemon` 370.8 s) → **LANDED**.

**Found:**
- **A docs-only record PR needed five CI attempts,** each red a different charter-listed load-sensitive test. One more datum for rows 254/258/259 and the cost of load-sensitive tests on records.
- **The recorded-gate fallback is itself an instrument:** my first version refused on a format assumption (a line only printed on partial failure). Rule 3a aimed at the controller's own gate, caught by its refusal.
- **The S11f guard script runs every guard** and prints rc per guard, so the iteration-462 `set -e` defect is closed for this sprint's gates.
- **The judge's broad `/tmp` glob** is a hazard on a shared rig; the evaluator directive should forbid glob deletes outside its own named dirs.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: judge-462's guards are pinned; an admitted push on an expired card no longer sticks — the action expires keeping its commit and evidence, and the CLI and card say so, as AILANG law.

**Ruled out:**
- Treating `TestSeToolsRunBenchmarkTasksEndToEnd` as M2's: red 2 of 3 alone at the pristine base, green 3 of 3 at stage; M2's daemon change is one card projection.
- Treating broker `TestExecProtectedCheckTimeout` / `TestIndeterminatePublishAppendsNoOutcomeAndIsNeverRetried` as M2's: 0 broker files changed; 2/2 alone at both base and stage.
- A cheaper 501-credential witness: no batch mint API; the planner kept every assertion and claimed no timing credit.

**Next:** row 243 **V4 S11g**:
- judge-463's carries: pin the cleanup-CAS owner predicates (record owner in the selector and shared const, step owner in Complete, targets owner in Advance); a cmd-level row for a v2 push at expiry; law rows for (observed, 1, expired) and the `>=` version variants; decide whether the `v3link` predicate needs a row;
- then definitive push rejection, the successor finish, the second runner process, N3, start-to-PR Chrome, the judge-456 carries.

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter463/readings.md`.

## 464 — 2026-12-01 — row 243 V4 sprint 11g LANDED (PR #773, merge `ba93cdc5`), round 1: judge-463's surviving guards die at named behavioural rows (M1, 125: owner predicates on the cleanup record, step and targets rows; the linked V3 predicate; a runner row for a dispatched push at card expiry; two `finishPushLine` law rows); a definitively rejected push now ends the finish action in `failed` through a new `awaiting-pr-confirmation → failed` transition bound to the operator-action AILANG law, while every ambiguous push outcome stays unproven (M2, 559 cumulative); judge sonnet PASS 88, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11g, the record-463 Next (a fresh plan).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 127 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `a103a984`): no S11g commit, plan, branch, PR or worktree.
- Design `w-world-address-bar-verbs-v4` quorum artifact present (PROCEED 3/3, 2026-11-18).
- Claim sent to `controlplane` before routing.

**Gate 0:**
- Stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives (6 comments, all the loop's own).
- Step 6a: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, all on #635, the same five earlier fires that iterations 451–463 reported. Key names are in the private controlplane notice only.
- No rotation due: #752 was created after this week's Monday 07:00 local boundary.

**Gate 1:**
- Base `a103a9842835d80a4de80127f77a8b82d872fa66@2026-12-01T02:17:23Z`. The main checkout was 18 behind origin with attended untracked work, so it was not touched; state was read from origin.
- Skill drift: all 14 files match origin at both the resolved symlink target and the pin worktree.
- **Dev CI red on `a103a984`** (the docs-only iteration-463 record merge), run 46550297921 attempt 1: `go host build + test gate` failed on `cmd/world-publish` `TestAppsVerbSlowConfirmation` ("compare and set registry head outcome is uncertain … context deadline exceeded") and `go race gate` on row 266's `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (same message shape as its earlier instances). The parent `38467434` was 3/3 green. `gh run rerun --failed` → attempt 2 **3/3 success**. Both are charter-listed load flakes on a docs-only tree; neither outranked the queue.

**Routing evidence:** base=ba93cdc503720461f2274b890948609087ebf847@2026-12-01T04:41:36Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0; codex 37.0% used / 48.7% allowed.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, background, completed with a full report). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner `codex:gpt-6.2-sol` 417,011 (~38 min); executor `codex:gpt-6.2-sol` 58,529 (~3 min); evaluator Agent `sonnet` 119,078 (43 tool calls, ~16.5 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter464-row243-v4s11g`, pristine `base-1`, `judge-1` (detached candidates), `record-1`.

**Baseline** on pristine `a103a984` (`base-1`, load 2–24): every leg 0 except cmd-plain 11 (row-271 real-binary e2e), daemon-plain 3 and daemon-race 4 (`TestSeTools*`), broker-plain 1 (`TestAilangRunCapsOnTheToolBinary`, charter-listed load). verifygate-plain 0 this time. cmd-race 0 at 559.2 s (the plan's supplement script).

**Planner** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `af3ec0bc`, **outcome A**.
- **M1, 125 lines (Go production diff empty; +5/−1 sketch):** `TestOperatorFinishCleanupCAS` rows `next-record-owner`, `reserve-record-owner`, `complete-step-owner`, `complete-record-owner`, `advance-targets-owner` kill the five judge-463 owner survivors; the three phase survivors are EQUIVALENT-PROVEN by `*-plus-receipt` double mutants (receipt equality ties phase); `TestOperatorFinishAdmittedExpiry/approved-unlinked-request` kills `j463-e-v3link-dropped`; `j463-e-status-phase-dropped` dies at `TestOperatorDerivationLaws`; `finishPushLine` inline rows 7/8 for (observed, 1, expired) and (reserved, 3, expired) kill the three `.ail` survivors; `TestOperatorFinishRouteWorker/push/dispatched-unproven/at-expiry` drives a v2 push at card expiry through a runner turn (no expiry, one read-only remote lookup, unchanged evidence).
- **M2, 559 cumulative (563 unfiltered; sketch +21/−11):** `host/worktree` keeps the push child's exit code and stderr apart; a push is a typed rejection only on exit 1 with git's exact `<sha> -> <branch> (non-fast-forward)` or `(pre-receive hook declined)` status, untruncated and not timed out; everything else stays unproven. `FailOperatorFinishPush` CAS (id, digest, generation, owner, kind, state, push step) moves `awaiting-pr-confirmation → failed`; `operatoraction.ail` gains that `allowed` row (`countAllowed` 10 → 11) and the `failed` branch of `finishPushLine` (pin 6 → 8 → 9). Line: "local commit SHA retained; PR confirmation REQUEST verified; push rejected; the runner stopped before opening a pull request". Real non-fast-forward and pre-receive-hook fixtures. Schema unchanged.
- **Moved to S11h:** the successor finish (measured seams: 9-line empty-path gate, 91-line local prep, 31-line fresh-card freeze), the second runner process, N3, start-to-PR Chrome, the judge-456 carries.
- **Premises corrected by the planner:** receipt equality accounts for cleanup phase equivalence; the linked V3 request needs its own predicate; the Go projection distinguishes the proposed version variants. The controller baseline lacked a cmd-race leg (supplied by the plan's script).

**Controller (outside the sandbox):**
- **Round trip:** `diff M1`/`diff M2` from the plan onto a fresh `git archive a103a984` is `diff -r` rc 0 against `st-M1`/`st-M2` for cmd, host, docs, scripts and sketches.
- **Stem check:** the controller's own derivation (22 tests across the touched files) is 22/22 in the planner's 394-selector list; a fabricated name reads absent.
- **M1 focused:** GATE_RESULT issue=0; acceptance rc 0; `v2-expiry-selector-admits-dispatched` KILLED at `push/dispatched-unproven/at-expiry`, UNEXPECTED 0; race pairs cmd −4.02 / +7.07 / +4.61 s, daemon +0.33 / +0.31 / −0.21 s; guards 9/9 rc 0.
- **M2 focused:** GATE_RESULT issue=0; 11 outside mutants KILLED at named `push/definitively-rejected*`, `push/race-rejected` and `at-expiry` rows, UNEXPECTED 0; race pairs cmd +11.05 / +14.14 / +12.01 s (min 11.05 under the 12 s cap), daemon −0.42 / +0.04 / +2.35 s.
- **M2 whole** vs base fail sets: cmd-plain, cmd-race (552.4 s), daemon-plain, daemon-race, store-plain, store-race, worktree-plain, worktree-race all equal; guards rc 0.
- **M2 Chrome:** paired base vs stage, cmd 2/3 vs 3/3, daemon 3/3 vs 3/3.

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1 and M2 and `FINAL_APPLY_RC 0`; manifests 5/5 and 17/17; `cmp` to the stages 5/5 and 17/17 (controller re-checked, and the worktree equals `st-M2`).

**Commits:** plan **`af3ec0bc`**; **M1 `d7e733fe`** (125; the plan's commit gate passed first time); **M2 `78bcc8b9`** (559; commit gate accept 0, all nine guards rc 0 — verifygate, broker, lawratchet, broker subprocess sites, lifecycle and derivation laws, semantic share and its arms, pinned `verify_ail.sh`).
- Secret scan of the committed files (as a tar) `scanned=19 hits=0 control=ok`; PR body `hits=0`; no closing keywords.

**Judge** (Agent `sonnet`, ~16.5 min, own slot `judge-1` at candidates M1 `86699536` / M2 `0d9d7370`; the controller proved `d7e733fe^{tree}` = `86699536^{tree}` = `2dab28d4` and `78bcc8b9^{tree}` = `0d9d7370^{tree}` = `09c1c5f7`): **PASS 88**, 0 blocking.
- **M1:** every judge-463 survivor re-applied from its spec: the owner, v3link, status-phase and `.ail` edits die at their named rows; the phase singles survive as claimed and their `+receipt` doubles die while `+version` doubles survive, so the equivalence holds (rests on writer invariants; no schema CHECK found). Go production diff 0 lines. The v2-at-expiry row asserts no expiry, read-only reconciliation and unchanged evidence.
- **M2:** classification needs no timeout, untruncated stderr, exit exactly 1 and the exact status line; real `git push` against a bare repo with a real pre-receive hook; after rejection the commit and approval evidence stay, no re-dispatch, no PR path; the store CAS is fenced on id, digest, generation, owner, kind, state and the push step; the new line shows only for the rejected case on both card and CLI; the QUICKSTART line is driven as printed.
- **Law:** the new SQL site is bound (changing its target state fails `TestOperatorActionLifecycleLaw`); Go `PushStatus` mutants die at `TestOperatorDerivationLaws`; `.ail` mutants die under `ailang test`; `verify_ail.sh` changes only pins; `verify_ail.sh`, `semantic_share.sh --check`, `host/lawratchet` pass.
- **Mutants:** 18 Go + 9 `.ail` of its own; must-die KILLED, must-live SURVIVED. 13 planner-ledger ids re-run outside the sandbox (six M2), all as labelled. Non-vacuity: two of three weakenings flipped a credited kill (the third was still killed by another row).
- **Survivors carried to S11h (test strength; production correct):** `nff-accepts-remote-prefix` (no fixture shows a `remote:` line cannot supply the client status), `nff-prefix-match`, `hook-sha-dropped` (same ref with another reason or SHA), `lc-all-dropped`, `exit-not-128`, `status-failed-first` (failed with a non-v2 version is unreachable), `store-kind-dropped`, `store-version-not1` (redundant with state and step predicates).
- **Judge finding reproduced by the controller:** `nff-accepts-remote-prefix` applied (count 1, hash changed, vet ok) → `TestPushIsolatedDefinitiveRejection` rc 0 mutated and unmutated; carried.
- Race: `TestOperatorFinishRouteWorker` 58.95 / 61.30 s against 51.76 s at base (+7 to +9 s); no `host/daemon` test added.

**Gate 3b:** PR #773 CI 3/3 at attempt 1 on head `78bcc8b9` (run 46573815997: verify, Go build+test, race; race `cmd/ailang-worldd` 599.0 s, `host/daemon` 559.7 s against the 900 s bound), then `MERGEABLE CLEAN` with `origin/dev` still at `a103a984` and merged `--match-head-commit` → `ba93cdc5`; merge CI run 46576022834 on `ba93cdc5` **3/3 success** at attempt 1 (race `cmd/ailang-worldd` 341.6 s, `host/daemon` 373.7 s) → **LANDED**.

**Found:**
- **`TestAppsVerbSlowConfirmation` reached its third recorded instance** (iteration 460 twice on race legs, now dev HEAD `a103a984` on the plain host build+test leg) → filed as row 288 per D-WORLD-109 (2).
- **S11g's cmd race cost sits near its cap:** M2 focused race deltas 11.05 / 14.14 / 12.01 s (min under the 12 s plan cap), judge +7 to +9 s on `TestOperatorFinishRouteWorker`. Whole-package cmd race at stage 552.4 s against 559.2 s at base, so package headroom against the 900 s CI bound is unchanged.
- **A zsh word-split trap reached the secret scan:** an unquoted multi-line `$files` became one path and the scanner answered `instrument-failure scanned=0` (rc 0 on the second form); scanning a `git archive` tar of the same files gave `clean scanned=19`. The scanner failed closed, as designed.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: judge-463's guards are pinned; a push git definitively rejects now ends the finish in `failed`, keeping the commit and evidence, and the CLI and card say so, as AILANG law; every ambiguous push outcome stays unproven.

**Ruled out:**
- Treating dev's red on `a103a984` as a regression: docs-only tree, parent `38467434` 3/3 green, both failing tests charter-listed load flakes, attempt 2 3/3 green.
- Treating `nff-accepts-remote-prefix` as a production defect: production requires the exact ` ! [rejected] ` prefix, which a hook's `remote:`-prefixed line cannot match; only the test pin is missing.

**Next:** row 243 **V4 S11h**:
- judge-464's carries: rejection-classifier fixtures for a `remote:`-prefixed spoof line, the same ref with another reason, and another SHA; the `LC_ALL` and exit-128 predicates; decide the redundant store `kind`/`version` predicates;
- then the successor finish, the second runner process, N3, start-to-PR Chrome, the judge-456 carries.

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter464/readings.md`.

## 465 — 2026-12-01 — row 243 V4 sprint 11h LANDED (PR #775, merge `7ef6ef48`), round 1, outcome B: judge-464's eight rejection-classifier and store survivors die at named real-git behavioural rows or are proven redundant (M1, 128: a hook-forged `remote:` status line, another rejection reason and another SHA stay unproven, the push child runs under `LC_ALL=C`, an exit other than 1 stays unproven, a reserved-v1 failed `PushStatus` row bound to `finishPushLine`, a reserved-v3 refusal in `FailOperatorFinishPush`); the successor finish's two clean-worktree admission refusals are pinned by selectable rows (M2a, 213 cumulative); Go production diff empty; judge sonnet PASS 86, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11h, the record-464 Next (a fresh plan).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 127 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `e2800306`): no S11h commit, plan, branch, PR or worktree; the exec/base/judge/record slots were clean (iteration 464's state, committed and merged).
- Design `w-world-address-bar-verbs-v4` quorum artifact present (round 2 PROCEED 3/3, 2026-11-18; round 1 blocked 1 reject / 2 pass).
- Claim sent to `controlplane` before routing.

**Gate 0:**
- Stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives (9 comments, all the loop's own).
- Step 6a: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, all on #635, the same five earlier fires that iterations 451–464 reported. Key names are in the private controlplane notice only.
- No rotation due: #752 was created after this week's Monday 07:00 local boundary.

**Gate 1:**
- Base `e2800306b1c905d21d01b2feb3d5745c228f8cf6@2026-12-01T06:17:26Z`. The main checkout was 19 behind origin with attended untracked work, so it was not touched; state was read from origin.
- Skill drift: all 14 files match origin at both the resolved symlink target and the pin worktree.
- Dev CI on `e2800306` (run 46579594895): 3/3 success; `check-runs` total 3, all green.
- Open PR from the fleet account: #768 `fix/commit-applyrevision-requires` (an attended `world/core` fix, not a mission branch) — left alone.

**Routing evidence:** base=7ef6ef4886c95055a31794a7e1ed120c72878dbb@2026-12-01T08:18:04Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0; codex 38.0% used / 52.0% allowed.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, background, completed with a full report). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner `codex:gpt-6.2-sol` 373,368 (~26 min); executor `codex:gpt-6.2-sol` 58,178 (~3 min); evaluator Agent `sonnet` 120,866 (50 tool calls, ~19.4 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter465-row243-v4s11h`, pristine `base-1`, `judge-1` (detached candidates), `record-1`.

**Baseline** on pristine `e2800306` (`base-1`, load 3–21), now with a cmd-race leg (iteration 464's gap): every leg 0 except cmd-plain 11 (row-271 real-binary e2e), daemon-plain 4 (three `TestSeTools*` + `TestSeToolsRunBenchmarkTasksEndToEnd`), daemon-race 3, broker-plain 1 (`TestWorktreeSnapshotRefusesAConfiguredFilter`, charter-listed load) and verifygate-plain 1 (`TestMissionConfigDefaultFlowIntegration`, charter-listed load). cmd-race 0 at 495 s.

**Planner** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `3ba7585a`, **outcome B**.
- **M1, 128 lines (Go production diff empty):** real `git push` against local bare repos with real pre-receive hooks. `remote-spoof` (a hook echoes a forged ` ! [rejected] <sha> -> <branch> (non-fast-forward)`; git relays it as `remote: …` plus its own `(hook declined)` client status) kills `nff-accepts-remote-prefix`; `fetch-first` (git's real other reason) kills `nff-prefix-match`; `pre-receive/wrong-sha` kills `hook-sha-dropped`; `child-locale` (the real child observes `LC_ALL=C`) kills `lc-all-dropped`; `other-exit` (a wrapper keeping git's real rejection stderr but exiting 2) kills `exit-not-128`; `finishPushLine_test_10` (reserved v1, failed) kills `status-failed-first` via `TestOperatorDerivationLaws`; `TestFailOperatorFinishPush/reserved-version-three` kills `store-version-not1`; `store-kind-dropped` REDUNDANT (the kind+state double dies at `start-with-foreign-push`). `verify_ail.sh` pin 9 → 10. The plan records that the S11g phase-vs-receipt equivalence rests on writer invariants (no schema CHECK).
- **M2a, 213 cumulative:** `TestOperatorFinishSuccessorAdmissionRefused/empty-review` and `/signed-empty-preparation` pin the two clean-worktree refusals at a retained HEAD (refusal class plus unchanged HEAD, action, steps, receipts, card); `newFinishFixture` gains an explicit identity.
- **Cut to S11i, with measured seams:** the full successor (the 41-line catalogue freezer, 90-line private preparation, 75-line claim/revalidation, 31-line card freeze, 17-line dedup block need the new action's observed commit and check journal); N3 (4-line HEAD guard and 3-line title guard; both existing fixtures move HEAD, so a title-only row and double are still due).
- **Premise found false (by the judge, reproduced by the controller):** the plan's "no pre-existing test kills it" for `empty-review` — the existing `TestOperatorFinishRouteWorker` expiry rows (`operator_finish_expiry_test.go:101`) also kill the dropped `len(tree.Paths) == 0`; the new row is a ~1 s selectable witness of a guard the 59 s route-worker test already pins.

**Controller (outside the sandbox):**
- **Round trip:** `diff M1`/`diff M2a` from the plan onto a fresh `git archive e2800306` is `diff -r` rc 0 against `st-M1`/`st-M2a` for cmd, host, docs, scripts and sketches; the Go production diff is empty (only `_test.go`, the sketch and the pin differ from base).
- **Stem check:** the controller's own derivation (41 tests across the touched files and stems) is 41/41 in the planner's 355-name list; a fabricated name reads absent. (The first attempt was an instrument failure — a sed delimiter collision printed `derived=0` — and was redone in Python before any verdict.)
- **M1 focused:** GATE_RESULT issue=0; all 14 named mutants as labelled (must-die KILLED, must-live and raw-only controls SURVIVED), UNEXPECTED 0; guards rc 0.
- **M2a focused:** GATE_RESULT issue=0; 17 named mutants as labelled, UNEXPECTED 0; cmd race pairs +1.03 / +0.29 / +0.32 s; guards rc 0.
- **M2a whole** vs base fail sets: cmd-plain (11 = 11), cmd-race (0; 651 s at load ~20 vs 495 s base), daemon-plain (3 vs base 4, base-only load flake), daemon-race (3 = 3), store and worktree plain and race all equal.
- **Chrome:** M1 cmd 3/3 vs 3/3, daemon base 3/3 vs stage 2/3 — the red is `TestSurfaceLiveChrome`'s `TempDir RemoveAll cleanup: … profile/Default: directory not empty` at load 21, and `host/daemon` is byte-identical between base and M1; M2a cmd 3/3 vs 3/3, daemon base 2/3 vs stage 3/3.

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1 and M2a and `FINAL_APPLY_RC 0`; manifests 4/4 and 6/6; `cmp` to the stages 4/4 and 6/6 (controller re-checked).

**Commits:** plan **`3ba7585a`**; **M1 `e24a0337`** (128; commit gate accept 0, nine guards rc 0); **M2a `8c91ad19`** (213; attempt 1 refused on `host/broker` `TestProtectedGitFilterPreflight/no-filter` — "open …/spawns: no such file or directory" at 18.7 s inside the loaded whole package; alone 2/2 green at stage and base in 1.8 s, `host/broker` byte-identical; attempt 2 accept 0, all nine guards rc 0).
- Tree equality: `e24a0337^{tree}` = candidate `eaf4d512^{tree}` = `91c223d4`; `8c91ad19^{tree}` = candidate `7e96c2db^{tree}` = `b0b0de58`.
- Secret scan of the committed files (as a tar) and the PR body `scanned=9 hits=0 control=ok`; no closing keywords.

**Judge** (Agent `sonnet`, ~19.4 min, own slot `judge-1` at candidates M1 `eaf4d512` / M2a `7e96c2db`): **PASS 86**, 0 blocking.
- **M1:** every judge-464 survivor re-applied from its exact spec edit dies at its named row (unmutated green); `child-locale` observes the real child's environment; `other-exit`'s exit-2 wrapper is synthetic but a fair witness; `store-kind-dropped` redundant (double run by the judge); the `.ail` row is bound to Go (mutating its expected text fails `ailang test` and `TestOperatorDerivationLaws`).
- **`remote-spoof` fixture:** the raw hook stderr is padded; the raw-only check lets the remote-prefix mutant survive, and the kill uses the same real stderr relayed with only that line's trailing spaces stripped (`/usr/bin/sed`). The judge rates it fair; its Linux portability is UNMEASURED (CI is the reading).
- **M2a:** `signed-empty-preparation` unique among the tests it ran; `empty-review` not unique (above).
- **Law:** `verify_ail.sh`, `semantic_share.sh --check`, `host/lawratchet` pass; `verify_ail.sh` changes only the pin.
- **Mutants:** 16 own production mutants plus controls; one unexpected survivor, `o3` (the non-fast-forward match ignoring the SHA; only the pre-receive branch has a wrong-SHA row). 16 planner ids re-run outside the sandbox, all as labelled. Non-vacuity: weakening `child-locale`, `empty-review` or `signed-empty-preparation` lets its credited mutant survive.
- **Found, not attributed to the sprint:** `TestOperatorFinishRouteWorker` fails when run inside one `-run` set with the finish stem list ("refusals drew randomness 0 times, want 9"); alone it passes — an order dependence in the base suite.
- **Judge finding reproduced by the controller:** `o3` applied (count 1, vet ok) → `TestPushIsolatedDefinitiveRejection` rc 0 mutated and unmutated; carried. Race: new cmd test 0.65 / 0.46 s under load ~11; `TestPushIsolatedDefinitiveRejection` 6.96 s.

**Gate 3b:** PR #775 CI 3/3 at attempt 1 on head `8c91ad19` (run 46603696104: verify, Go build+test, race; race `cmd/ailang-worldd` 346.4 s, `host/daemon` 373.6 s against the 900 s bound), then `MERGEABLE CLEAN` with `origin/dev` still at `e2800306` and merged `--match-head-commit` → `7ef6ef48` (tree identical to the head); merge CI run 46605645024 attempt 1 red on the race job only, at row 266's `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (instance 8, same message shape); `rerun --failed` → attempt 2 **3/3 success** (race `cmd/ailang-worldd` 594.9 s, `host/daemon` 551.8 s) → **LANDED**.

**Found:**
- **Two first-instance load reds, both attributed by paired alone runs:** `host/broker` `TestProtectedGitFilterPreflight/no-filter` (spawn file absent at 18.7 s under whole-package load; 1.8 s alone 2/2 at stage and base) and `host/daemon` `TestSurfaceLiveChrome` (`TempDir` cleanup races Chrome's profile writes; base also went 2/3 on the same set an hour later). Neither reaches row-filing (D-WORLD-109 (2) files at the third instance).
- **A base-suite order dependence** in `TestOperatorFinishRouteWorker` (judge; unattributed, not reproduced by the controller) — noted for the S11i planner, who will run that test beside the new successor rows.
- **Row 266 instance 8:** the merge CI race leg went red at attempt 1 on `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (same message shape) on a tree identical to the 3/3-green PR head; appended to row 266.
- **A controller breach of the iter-448 Repo Profile rule:** M2a's commit gate attempt 1 (08:31–08:44 local) started while the controller's own M2a Chrome leg was still running (it finished ~08:40), and the judge had only just stopped; its one red (`TestProtectedGitFilterPreflight`, 18.7 s in-package vs 1.8 s alone) is consistent with that contention and cost one ~13-minute re-run. Next time: start a commit gate only after `ctl_outside_all.done` exists and no judge is running.
- **The baseline now includes cmd-race** (495 s at load ~6); S11h adds ≈0.3–1 s to it.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: the push-rejection classifier is pinned against a hook-forged status line, another reason, another SHA, a non-C locale and a non-1 exit, all from real git; the failed status line and the failed CAS have their remaining rows; the successor finish's two admission refusals have selectable witnesses.

**Ruled out:**
- Treating the M2a commit-gate `host/broker` red as the sprint's: M2a touches no broker file, the identical tree was green in M1's gate, and the test passed 2/2 alone at stage and base.
- Treating the M1 Chrome daemon 2/3 as the sprint's: `host/daemon` and `host/surfacepage` are byte-identical between base and M1, the failure is a `TempDir` cleanup error rather than an assertion, and the base itself read 2/3 on the M2a Chrome run.
- Treating `o3` as a production defect: production compares the whole `<sha> -> <branch> (non-fast-forward)` status for equality; only the test row is missing.

**Next:** row 243 **V4 S11i**:
- the full successor finish (fresh card, receipt carry; seams measured in the S11h plan §1.2);
- a non-fast-forward wrong-SHA classifier row (judge-465 `o3`);
- then the second runner process, N3 (title-only row and double), start-to-PR Chrome, the judge-456 carries.

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter465/readings.md`.

## 467 — 2026-12-01 — row 243 V4 sprint 11i LANDED (PR #777, merge `0495f586`), round 1, outcome B: judge-465's `o3` survivor dies at a real-git `non-fast-forward/wrong-sha` row and the positive row asserts git's exact status (M1, 8, Go test only); card expiry and definitive push rejection refuse to certify a terminal no-effect boundary when the action has any later label/PR/record/cleanup step, and rejection also requires the exact linked approved decision and a single push reservation (M2a, 194 cumulative, two `host/store` production files); judge sonnet PASS 88, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11i, the record-465 Next — a restart of iteration 466.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** 127 rows, 0 OPEN (`mission_decisions.sh --check`).
- **Iteration 466 died mid-planner (orphan, credited here).** Its fire (`world-1796120193-…`, 11:16 local) claimed S11i, acquired `exec-1` on `sprint/world-iter466-row243-v4s11i` and started the codex planner; the planner log stops at 11:27 with a stub plan (2,368 B, every section `PENDING`) and the rig rebooted around 14:43 (driver log rotated; `uptime` 12 min at this fire's Gate 0). Attribution by residue: no commit, no push, no PR, no record; `/tmp` (its directive) was wiped by the reboot, so this fire recovered the directive from the planner's own codex log and re-ran the planner from scratch on the same base. The slot's untracked stubs were salvaged by `acquire`.
- Design `w-world-address-bar-verbs-v4` quorum artifact present (round 2 PROCEED 3/3, 2026-11-18). Claim sent to `controlplane` before routing.

**Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #752: 0 allowlisted directives (12 comments, all the loop's own). Step 6a: 0 crash notices (control 107:4); 5 transcript-scan notices, all on #635, the same five earlier fires iterations 451–465 reported (key names only in the private controlplane notice). No rotation due.

**Gate 1:** base `f22cecf237aa2a69e2357d2fbb97eeb0c6899fcc@2026-12-01T13:55:28Z`. The main checkout was 31 behind origin with attended uncommitted work (surface apps lane), so it was not touched; state read from origin. Open PRs: #768 (attended `world/core` fix) only — left alone.
- **Dev CI on `f22cecf2` (run 46613714154) was RED and outranked the queue; settled as known flakes, all three reds verified first-hand from the job logs:** attempt 1 — race job `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (row 266, instance 9) and the host build+test job's post-test `curl: (22) … error: 618` downloading a release asset (its `go test` passed); attempt 2 (re-run by iteration 466) — race job `cmd/world-publish` `TestAppsVerbSlowConfirmation` (row 288, instance 4: "put revision: store: put object outcome is uncertain … context deadline exceeded", a different store phase from instance 3's registry-head CAS); this fire re-ran `--failed` → attempt 3 **3/3 success**. The race job's two `WARNING: DATA RACE` lines are its deliberate `racecontrol` positive control, not a finding.

**Routing evidence:** base=f22cecf237aa2a69e2357d2fbb97eeb0c6899fcc@2026-12-01T13:57:25Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0 (43.0% used / 58.2% allowed at driver start).
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, background, completed with a full report on disk). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner `codex:gpt-6.2-sol` 470,713 (~43 min); executor `codex:gpt-6.2-sol` 46,429 (~3 min); evaluator Agent `sonnet` 90,337 (30 tool calls, ~7.6 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter467-row243-v4s11i`, pristine `base-1`, `judge-1` (detached candidates), `record-1`.

**Baseline** on pristine `f22cecf2` (`base-1`, load 3–25, groups A and B overlapped): cmd-plain 11 (row-271 real-binary e2e), daemon-plain 3, daemon-race 3, every other leg 0; cmd-race 0 at 643 s; verifygate 0 (156 s); broker 0 (269 s).

**Planner** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `96dec93b`, **outcome B**.
- **M1, 8 lines (Go production diff empty):** `TestPushIsolatedDefinitiveRejection/non-fast-forward/wrong-sha` — a wrapper runs real `git push … <base>:refs/heads/<branch>` (hooks off) so git's own ` ! [rejected] <base> -> <branch> (non-fast-forward)` line names the base while the classifier is asked about the tip; it stays unproven and kills `o3`. The positive row now asserts the full `<sha> -> <branch> (non-fast-forward)` status and `exit status 1`.
- **Carries:** `empty-review` re-described as a fast selectable witness of a guard the RouteWorker expiry rows already pin (`s11i-inherited-empty-review-route` KILLED at `TestOperatorFinishRouteWorker/card/restart-expired` with the whole-root selector); the RouteWorker order dependence is reproduced and carried with counts (a slash-filtered selector runs 0 RouteWorker children and draws randomness 0 of 9 times; the full root draws 9).
- **M2a, 194 cumulative (two production files):** new SQL fragment `finishNoLaterRemoteStep` ANDed into `finishCardCanExpire` and `FailOperatorFinishPush`; the latter also joins `verb_requests` on the action's `v3_id` with `outcome='approved'` and `identity = request_id||'@'||decision_ref`, and requires exactly one push step. New `TestOperatorFinishTerminalEvidence` (171 lines). No transition, state, status line, `.ail` or schema change.
- **Cut to S11j, measured:** the full successor (a 262-line scratch successor trial, 450 with its witness, reached `awaiting-pr-confirmation` with a fresh card at the retained SHA through an in-process mux); **a false fixture premise found** — the route tests' `/v1/commit` stub (`operator_finish_route_test.go:221-228`) echoes `selectedHead` without persisting an object or membership row, so a successor needs a real-history fixture; N3 (a 78-line scratch witness killed the title omission at exact HEAD).

**Controller (outside the sandbox):**
- **Round trip:** `diff M1`/`diff M2a` from the plan onto a fresh `git archive f22cecf2` is `diff -r` rc 0 against `st-M1`/`st-M2a` for cmd, host, docs, scripts and sketches.
- **Stem check:** the controller's own derivation (13 tests stem-matched to the 4 touched Go files) is 13/13 in the planner's 264-name list; a fabricated name reads absent.
- **M1 focused:** GATE_RESULT issue=0 — acceptance, route-order and named legs rc 0; `j465-o3-nff-sha-dropped` KILLED at `non-fast-forward/wrong-sha`, both must-live controls SURVIVED; guards rc 0.
- **M2a focused:** GATE_RESULT issue=0 — 12 named M2a mutants KILLED at their named `TestOperatorFinishTerminalEvidence` rows, the comment must-live SURVIVED; cmd race pairs (route tests, unchanged code) +3.04 / +0.66 s and a third reading; guards rc 0.
- **M2a whole** vs base fail sets: cmd-plain (11 = 11), cmd-race (0; 367 s), daemon-plain (3 = 3), daemon-race (3 = 3; 439 s), store and worktree plain and race 0.
- **Chrome paired:** M1 cmd 3/3 vs 3/3, daemon 3/3 vs 3/3; M2a cmd base 2/3 vs stage 2/3, daemon 3/3 vs 3/3 (`cmd/ailang-worldd` untouched by M2a).

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1 and M2a and `FINAL_APPLY_RC 0`; manifests 1/1 and 4/4; `cmp` to the stages 1/1 and 4/4 (controller re-checked).

**Commits:** plan **`96dec93b`**; **M1 `fe68f127`** (8; commit gate accept 0, guards 0); **M2a `88fe72ac`** (194; accept 0; guards all rc 0: verifygate, broker whole and subprocess-site test, lawratchet, both operator law drift tests, semantic share and its arms, `verify_ail.sh`).
- Tree equality: `fe68f127^{tree}` = candidate `6abe9c71^{tree}` = `133f76ca`; `88fe72ac^{tree}` = candidate `1376b810^{tree}` = `8c54b933`.
- Secret scan of the committed files (as a tar) and the PR body `scanned=7 hits=0 control=ok`; no closing keywords.
- **Controller slip, self-corrected:** the plan was first committed before the executor ran, but the plan's §7 block asserts `HEAD == base` with the plan files untracked; the controller undid its own commit in its own slot (`reset --mixed`, plan files byte-identical by recorded sha256) and re-committed the plan after the executor.

**Judge** (Agent `sonnet`, ~7.6 min, own slot `judge-1` at candidates M1 `6abe9c71` / M2a `1376b810`): **PASS 88**, 0 blocking (Correctness 28, Tests 27, Security 18, Standards 9, Scope 6).
- **`o3`:** judge-465's exact edit re-applied dies at `non-fast-forward/wrong-sha`; the fixture's rejection line is genuine git output; a fair witness of "git's status names another SHA".
- **M2a:** each predicate killed at a named row asserting the conflict class and unchanged state. **No legitimate path refused:** `ReserveOperatorFinishPush` writes `card.Request+"@"+decision` (`operator_finish_card.go:284`) and admits only `outcome='approved' AND decision_ref=?` (:272); `verb_requests.go:38` forces `decision_ref` on approval; label/PR steps are reserved only after an observed push, which already blocked expiry (reserved v1) and rejection (reserved v2). Defence in depth, design §3.3/§4.3, not scope creep in its view.
- **Mutants:** 17 own production mutants, every edit asserted applied and compiled; survivors `count<=1` and `coalesce(decision_ref,'')` argued equivalent, and its first JOIN edit added a never-firing disjunct (its own instrument; `l2` JOIN-to-any-request KILLED at `failed/unlinked-approval`). 14 planner ids re-run outside the sandbox, all as labelled. Non-vacuity 5/5. Laws: no `.ail` change; lawratchet, semantic share, both drift tests pass. Race: store test 1.8–2.0 s, worktree test 4.2–5.0 s at load ~11.
- **Findings:** a subtest-filtered `-run` of `TestOperatorFinishRouteWorker` fails unmutated (judge-465's order dependence; the controller's outside route-order leg shows the same 0-of-9 draw); outcome B is measured, not hand-waved, but the successor is now deferred twice — **S11j must not cut it again without a measured reason**.

**Gate 3b:** PR #777 CI 3/3 at attempt 1 on head `88fe72ac` (run 46688969827: verify, Go build+test, race; race `cmd/ailang-worldd` 347.0 s, `host/daemon` 375.5 s against the 900 s bound). While the sprint ran, attended PR #768 (`world-core`, 14 files, disjoint from this diff — `comm -12` empty) merged as `23f24871`, whose dev CI hit row 265's race flake (instance 4; `rerun --failed` issued). #777 stayed `MERGEABLE CLEAN` and merged `--match-head-commit` → `0495f586`; merge CI run 46692435336 **3/3 success at attempt 1** (race `cmd/ailang-worldd` 348.4 s, `host/daemon` 375.7 s) → **LANDED**.

**Found:**
- **Orphan iteration 466** (above): a reboot killed a fire mid-planner; its only durable residue was the codex log, which carried the whole directive. Worth knowing: `/tmp` directives do not survive a reboot, the state-dir copy of the planner log does.
- **Row 266 instance 9** (dev `f22cecf2` attempt 1) and **row 288 instance 4** (attempt 2, a different store phase: `put object` rather than the registry-head CAS) appended to their rows.
- **A post-test `curl: (22) … 618`** in the host build+test job (attempt 1) — first instance; green on re-run. Not row-filed (D-WORLD-109 (2) files at the third instance).

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: the push-rejection classifier is pinned against a wrong-SHA non-fast-forward status from real git; a finish action can only end `expired` or `failed` when nothing remote followed its push reservation and the rejection is bound to the action's own approved decision — the exact evidence a retried (successor) finish will need.

**Ruled out:**
- Treating dev's red on `f22cecf2` as a code regression: `f22cecf2` is docs-only over the green `7ef6ef48`, all three reds are charter-listed or infrastructure, and attempt 3 is 3/3 green.
- Treating the M2a tightening as refusing a legitimate expiry or rejection: the judge traced every writer and schema check (above), and the base expiry/rejection rows still pass unchanged in whole `host/store` plain and race.
- Treating the judge's surviving `l` mutant as a test gap: its own edit added a disjunct that never fires; the substantive JOIN mutant (`l2`) is killed.

**Next:** row 243 **V4 S11j**:
- the full successor finish (fresh card, receipt carry) on a real-history fixture instead of the `/v1/commit` stub (measured in the S11i plan §1.2) — not to be cut a third time without a measured reason;
- then the second runner process, N3 (title-only row and double), start-to-PR Chrome, the judge-456 carries, and the RouteWorker order dependence (selectable subtests).

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter467/readings.md`.

## 468 — 2026-12-01 — row 243 V4 sprint 11j LANDED (PR #786, merge `2f5d6d57`), round 1, outcome A: every `TestOperatorFinishRouteWorker` subtest is selectable by `-run` with per-row exact draw deltas (M1, 100, test only); the successor finish — an expired or definitively failed finish with a retained commit retried as a new signed action on one fresh V3 card at the exact retained HEAD, source proof checked and receipts carried in one SQLite transaction, no second check or commit, old authority inert — with an executable QUICKSTART walkthrough over real World history (M2, 1,286 cumulative); N3 title-only fence witness (M3, 1,370, test only); judge sonnet PASS 80, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11j, the record-467 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** 127 rows, 0 OPEN (`mission_decisions.sh --check`).
- No S11j plan, branch, PR or worktree at pick (`git log origin/dev --grep S11j` names only the 467 record; PR search none; all four slots clean).
- Design `w-world-address-bar-verbs-v4` quorum artifact present (round 2 PROCEED 3/3, 2026-11-18).
- **Controller lapse:** the controlplane claim (required when a sibling holds a dirty shared tree) was sent after routing (~21:20), not before.

**Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #752: 0 allowlisted directives (14 comments, all the loop's own). Step 6a: 0 crash notices (control 107:4); 5 transcript-scan notices, all on #635, the same five earlier fires iterations 451–467 reported (key names only in the private controlplane notice). `mission-world` inbox: 0 unread. No rotation due.
- **Weekly external-issue sweep** (first run found since the 2026-11-30 rotation): 0 orphans of 1 open issue enumerated (#752 itself, charter 0 / log 10 / archive 0 / dashboard 1); positive control fired, negative control fired.

**Gate 1:** base `ffc2a7aa4af4114195a34a4c05b1ada4b8b128cd@2026-12-01T17:48:01Z`. Skill drift check: no copy differs from origin. The main checkout was 39 behind origin with attended uncommitted work, so it was not touched; state read from origin. No open PRs from this account. Dev CI on `ffc2a7aa` (run 46698669633) 3/3 success at attempt 1.

**Routing evidence:** base=2f5d6d57ec31b4dcede14608b7243f1451f2af13@2026-12-01T22:21:25Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, foreground, full report on disk). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner `codex:gpt-6.2-sol` 603,336 (~68 min); executor `codex:gpt-6.2-sol` 56,310 (~3 min); evaluator Agent `sonnet` 133,405 (57 tool calls, ~34 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter468-row243-v4s11j`, pristine `base-1`, `judge-1` (detached candidates), `record-1`.

**Baseline** on pristine `ffc2a7aa` (`base-1`, groups A and B overlapped): cmd-plain 11 (row-271 real-binary e2e), cmd-race 1 (`TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`, row 266) at 739 s, daemon-plain 3, daemon-race 4 (the three SeTools e2e plus `TestSeToolsRunBenchmarkTasksEndToEnd`), broker-plain 1 (`TestAilangRunCapsOnTheToolBinary`, load), every other leg 0.

**Planner** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `1cd41001`, **outcome A** (1,370 of the 1,400 cap).
- **M1, 100 lines (test only):** the base's parent-level draw aggregate (`operator_finish_issue_test.go:218–222`) is replaced by each refusal row's own exact draw delta, including zero; the continuation fixture (read-back, push, PR/label, record, detach, revoke) runs once in its named row or in parent setup when filtered out. Planner recorder audit: 215 selectors pass.
- **M2, 1,286 cumulative:** admission (`host/store/operator_finish_successor.go`, 218 lines) admits only the newest committed terminal boundary of the episode in `expired` (frozen expiry, no push or exactly one linked reserved v1 push) or `failed` (exact linked approved v2 push with recorded definitive rejection), and refuses every later label/PR/record/cleanup step; the runner (`cmd/ailang-worldd/operator_finish_successor.go`, 77 lines) re-derives the review from the retained HEAD, tree, checks and World membership, claims and carries in one transaction, and the existing card freeze issues one fresh V3 request. Four `operatoraction.ail` lines (361, 365, 367, 382) drop the expired line's "no fresh review yet" clause; `countAllowed` start 13 / finish 11 and `finishPushLine` 10 unchanged; schema 10 unchanged.
- **Premises found false (planner, with file:line):** a pre-check report hash cannot be matched because the preceding MCP check legitimately advances the episode report (the successor signs the current report and matches the pinned checks instead); `git diff` on a dirty fixture rewrote index bytes even with `GIT_OPTIONAL_LOCKS=0` (hence `diff.autoRefreshIndex=false` with NUL numstat); moving only the aggregate leaves filtered rows starved of the reservation fixture.
- **M3, 84 lines (test only):** `readback/f6-title-only` holds HEAD at the retained SHA with a signed different title; `readback/f6-head-title` is the double.

**Controller (outside the sandbox):**
- **Premise check:** the judge-467 selector reproduced rc 1 at `ffc2a7aa` ("drew randomness 0 times, want 9") before the planner ran.
- **Round trip:** `diff M1/M2/M3` from the plan onto a fresh `git archive ffc2a7aa` is `diff -r` rc 0 against `st-M1/M2/M3` for cmd, host, docs, scripts and sketches.
- **Stem check:** the controller's own derivation (36 tests stem-matched to the touched Go files) is 36/36 in the planner's 388-name list; a fabricated name reads absent.
- **M1 focused:** acceptance, route-order, cmd race and named legs rc 0 (`s11j-extra-draw-root`, `-filtered`, `s11i-inherited-empty-review-route` KILLED; the comment must-live SURVIVED); guards red on `host/verifygate TestMissionConfigDefaultFlowIntegration/valid_ledger` only, at load ≈21 while the judge ran — charter-listed load flake, M1 does not touch `host/`, and the same guard passed in M2's cumulative tree and in the M3 commit gate.
- **M2 focused:** GATE_RESULT issue=0 — 62 named mutants KILLED at their rows, the must-live SURVIVED, 0 instrument failures; guards all rc 0.
- **M3 focused:** named legs as labelled (2 KILLED, 2 must-live SURVIVED), guards rc 0; acceptance red on `host/daemon TestSeToolsRunBenchmarkTasksEndToEnd` only ("the mock saw [\"GET  \" \"POST …\"]"). Attribution: M3's `host/` tree is byte-identical to M2's, which passed the same selector; alone, the stage export failed 2 of 4 while the stage worktree passed 3 of 3 and the pristine base failed 1 of 3 with the identical extra-`GET` symptom (and is in the base daemon-race fail set) — a pre-existing, charter-listed flake.
- **cmd race budget** (paired base/stage package time, route tests plus the new walkthrough): minimums M1 −15.95 s (noisy, judge running), M2 +5.68 s (13.04/5.68/15.27), M3 +2.47 s (7.16/2.47/17.84) against the 12 s cap.
- **Chrome paired (M3):** cmd 3/3 vs 3/3, daemon 3/3 vs 3/3.
- **M3 whole** vs base fail sets: cmd-plain (11 = 11), cmd-race (0 ⊂ 1; 468 s), daemon-plain (3 = 3), daemon-race (3 ⊂ 4; 547 s), store plain 0 and race 0 (84 s), worktree and surfacepage plain and race 0. The outside task hit the tool's 2-hour background cap after store-plain; the five remaining legs were re-run with the plan's own helpers (GATE_RESULT 0).

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1, M2 and M3 and `FINAL_APPLY_RC 0`; manifests 7/7, 25/25, 25/25; `cmp` to the stages equal.

**Commits:** plan **`1cd41001`** (committed after the executor ran); **M1 `8d861421`** (100; accept 0); **M2 `2798e798`** (1,286; accept 0); **M3 `dd1df882`** (1,370; accept 0; guards: attempt 1 refused only on the two attributed flakes (`TestSeToolsRunBenchmarkTasksEndToEnd` in the daemon acceptance leg; `TestMissionConfigDefaultFlowIntegration` in whole verifygate) at load ≈30; attempt 2: accept 0 and every guard rc 0 (verifygate whole, broker whole and its subprocess-site test, lawratchet, both operator law drift tests, semantic share and its arms, pinned `verify_ail.sh`)).
- Tree equality: `8d861421^{tree}` = candidate `4efeb2d9^{tree}` = `01d9e1b5`; `2798e798^{tree}` = `d2f142cd^{tree}` = `7a91996d`; `dd1df882^{tree}` = `98754218^{tree}` = `d85248d1`.
- Closing-keyword scan of every commit message and the PR body: 0 hits (control fired).

**Judge** (Agent `sonnet`, ~34 min, own slot `judge-1` at candidates M1 `4efeb2d9` / M2 `d2f142cd` / M3 `98754218`): **PASS 80**, 0 blocking.
- **M2 admission and authority:** `succeeded`, `uncertain`, `cancelled` (with and without commit), an expired action with a dispatched push, a failed action with a later step, another episode and a non-newest boundary all refuse with unchanged evidence at named rows; moved HEAD and dirty tree die at `walkthrough/head` and `walkthrough/dirty-worktree`; the old card cannot dispatch for either action; claim and carry are one transaction (`rollback` row kills `s11j-carry-atomic`); no second check or commit.
- **Rule 3k:** `TestOperatorFinishRetainedWalkthrough` reads `docs/QUICKSTART.md` itself and executes each printed line; the fresh-review remedy is withheld unless the live catalogue verifies; the history fixture is genuine (`store.Open` + `Commit` before the daemon opens).
- **Mutants:** 38 own (22 KILLED, 14 SURVIVED, controls as labelled, 4 non-compiling redone); 11 planner ids re-run outside the sandbox, all as labelled; non-vacuity 4/4. Laws, census (1,370; control 100), subprocess-site and context-root guards pass; no schema change.
- **Non-blocking (test-strength gaps, carried to S11k):** `freshReview` fail-open mutant survives (no cmd row sends an unproven boundary through it; production refuses every non-`ErrOperatorMissing` error — read by the controller at `operator_finish_successor.go:12–21`); `verifyRetainedFinish`'s `DeepEqual` re-derivation unexercised; `!i.baseMatches`, `local-sha`, `local-phase` survivors; the remedy can show for an older expired action while the newest boundary is another action; no deletion-only or mode-only dirty-tree row (production code reports them — hand-tested by the judge); new cmd tests cost about +12–20 s of test time under `-race` at load 7–11 (the controller's paired package-time minimum is +2.47 s).
- `verify_ail.sh` exited 1 in the judge's environment on `contract quality gate: Extra data`, identical at the pristine base; the planner's and the commit gate's isolated-state runs are rc 0 (the observatory-DB pollution class).

**Gate 3b:** PR #786 CI 3/3 at attempt 1 on head `dd1df882` (run 46755507095: verify, Go build+test, race; race `cmd/ailang-worldd` 617.6 s, `host/daemon` 568.2 s, `host/store` 156.3 s against the 900 s bound), with `origin/dev` at `1fa399aa` (attended PRs #780, #783, #784, #785 merged during the sprint; `comm -12` against this diff empty). `1fa399aa`'s own dev CI was red on row 288 (instance 5); this fire's `rerun --failed` made it 3/3 green before the merge. #786 was `MERGEABLE CLEAN` and merged `--match-head-commit` → `2f5d6d57`; merge CI run 46758796562 **3/3 success at attempt 1** (race `cmd/ailang-worldd` 351.6 s, `host/daemon` 377.0 s) → **LANDED**.

**Found:**
- **`TestSeToolsRunBenchmarkTasksEndToEnd`** reproduces at the pristine base outside the race job (1 of 3 alone, extra empty `GET` to its mock) — the charter lists it as load-sensitive; it is not load-only.
- **The Bash tool's 2-hour background cap** bounds a controller outside-leg batch; a sequential focused+Chrome+whole batch for a three-milestone sprint exceeded it (≈2 h 6 min). Split the batch across two background calls.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: a finish that expired or was definitively rejected can be retried as a fresh signed review of the same retained commit, with its checks carried rather than re-run, and the old approval cannot authorize anything.

**Ruled out:**
- Treating the M3 daemon red as the sprint's: M3 does not change `host/`, M2's identical daemon tree passed, and the pristine base fails the same way.
- Treating the M1 verifygate red as the sprint's: M1 changes only `cmd/` tests, and the same guard is green in M2's cumulative tree and the M3 commit gate.
- Treating the judge's +12–20 s cmd race reading as a budget breach: it is the new tests' own duration; the plan's budget is the paired package wall-time delta, whose minimum is +2.47 s (cmd-race whole 468 s against the 900 s bound).

**Next:** row 243 **V4 S11k**: the judge-468 test carries (`freshReview` unproven-boundary row, `DeepEqual` re-derivation, base/local-sha/local-phase, newest-boundary remedy, deletion/mode-only dirty rows, trim new cmd race time), then the second runner process, start-to-PR Chrome and the judge-456 carries.

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter468/readings.md`.
