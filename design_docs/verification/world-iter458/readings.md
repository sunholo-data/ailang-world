# World iteration 458 — readings (row 243 V4 S11b)

All readings are first-party controller measurements unless marked otherwise. Paths under `~/.ailang/state/world-iter458/` are
rig-local scratch and are not published.

## Gate 0–2
- Kill switch absent (`mission-world.disabled`); `gh` = `sunholo-voight-kampff`; billing tripwire CLEAN.
- `mission_directives.sh --issue 635`: 0 allowlisted directives (48 comments; LEGACY watermark `2026-08-17T06:15:12Z`).
- Step 6a rc 0: 0 crash notices (control 107:4 ok; `#574` watermark absent → DEGRADED single-watermark read); 5 transcript-scan
  notices in the window, the same five iterations 451–457 reported (fires `world-1795730668-41608`, `world-1795769251-75944`,
  `world-1795786215-30397`, `world-1795842267-52962`, `world-1795875747-15818`); key names in the private controlplane notice only.
- `mission-world` inbox: 0 unread (control: the read listing returns 115 rows). No rotation at Gate 0 (#635 opened 2026-11-23; the
  boundary is Monday 2026-11-30 07:00 local, after this fire's Gate 0 at 00:37 local).
- Skill: all 14 files (SKILL.md + 13 resources) byte-identical between `origin/dev` and the resolved symlink target.
- Main checkout `dev` `43fe9dfb`, 20 behind `origin/dev` `a9c6c39f`; state read from origin. Gate-1 base
  `a9c6c39fe69dbe817ddb5f946a93f974f666e7ff@2026-11-29T23:38:28Z`. Dev CI on `a9c6c39f`: 3/3 success (check-runs total 3).
- Ledger valid, 125 rows, 0 OPEN. Clause map: 1.0 clauses 1–7 MET. Pick = record-457 Next, row 243 V4 S11b (D-WORLD-130 loop track).
- No `s11b`/`iter458` branch, worktree or PR; `git log origin/dev --grep S11b` names only record 457.
- Open own-account PRs #741 (docs) and #745 (row 275 S3, attended) are not this mission loop's.
- `git diff --stat 04ad1e5d a9c6c39f -- cmd host docs app` empty; control `git diff --stat c0e597a6 04ad1e5d -- cmd host docs app`
  17 files, +700/−34.

## Routing
- Resolver (followed verbatim): designer `recipe claude:claude-opus-5-5 declared:provider-pin` (not used, no new doc); planner
  `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor
  `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`.
- Codex ration before the planner: 24.0% used / 26.5% allowed; after it 25.0% / 27.4%. Probe rc 0 (`ok`).
- Tokens: planner r1 562,024 (~51 min), planner r2 119,317 (~3 min), executor r1 51,626, executor r2 56,999, evaluator Agent sonnet
  160,628 (47 tool calls, ~29 min). Metered $0.00.

## Baseline (pristine `a9c6c39f`, outside, isolated state, v0.64.1)
store / authority / agentrun plain+race 0; verifygate 0 (171 s); verbs 0; broker 1 (`TestExecProbeNet6ForeignDialIsRetriedNotRefused`,
258 s); surfacepage plain+race 0; checkrun race 0; worktree race 0; cmd-plain 11 (the row-271 e2e set); daemon-plain 3; daemon-race 4
(the three SeTools e2e + `TestSeToolsRunBenchmarkTasksEndToEnd`; 1,011 s under load 13–21).

## Planner round 1 → outside legs → round 2
- Round 1 (rc 0): outcome A, M1 143 / M2 459 / M3 1,295. Controller round trip `diff -r` rc 0 for cmd/host/docs at all three stages.
- Outside `st-M1 M1 focused` (before any commit): `accept outside` red — `TestOperatorFinishRouteWorker` parent FAIL at the new row
  `push/foreign-start-remote`: `git --git-dir=<bare> update-ref refs/heads/world/ep 8f931524…` exit 128, "trying to write ref … with
  nonexistent object" (the row set the bare remote's ref to `card.SHA` before the object was pushed there). The run was stopped.
- Controller fix measured on a scratch copy of `st-M1`: push `card.SHA` to the bare first → whole route test rc 0 (11.3 s); with the fix,
  `j-remote-check-dropped` FAILS at `push/foreign-start-remote` (`<nil>, want finish outcome uncertain …`).
- Round 2 (rc 0): planner applied that fix to all three stages and audited the other 20 PENDING-OUTSIDE rows (none found). M1 patch
  differs from round 1 in that row only; M2 byte-identical; M3 only in hunk offsets. Round trip `diff -r` rc 0 at all three stages.

## Executor (round 2) and commits
- `FINAL_APPLY_RC 0`; `SNAPSHOT_FILES` M1 3/0/3, M2 10/0/10, M3 21/0/21; manifests ok; `cmp` 3/3, 10/10, 21/21 equal to `st-M<k>`.
- Plan `1f165cf1`; M1 `1e6d549e` (NUMSTAT 145; `ACCEPT_OK M1 outside` + `outside-1777` + broker subprocess guard); M2 `a4a233bf`
  (461; same gates); M3 `6efbe9f3` (1,297; `ACCEPT_OK` outside/1777, `COMMIT_GUARDS_OK`). `git archive 6efbe9f3` vs `st-M3`: `diff -r`
  rc 0 for cmd, host, docs.

## Outside legs on the corrected stages
- M1 focused: accept outside / race / 1777 OK; named 63 lines — the five judge-457 ids KILLED at their rows (`j-env-dropped`
  `TestPushIsolatedPassesAllowlistedEnv`, `j-lock-early` `push/once`, `j-select-owner` `foreign-push-owner`, `j-remote-check-dropped`
  `push/foreign-start-remote`, `j-receipt-before` `push/receipt-before`), must-live `s11b-live-push` SURVIVED, `UNEXPECTED 0`;
  verifygate 0 = base 0; broker subprocess guard rc 0 → `GATE_RESULT issue=0`.
- M2 focused: accept legs OK; verifygate 0; broker guard rc 0 → `GATE_RESULT issue=0`.
- M3 focused: accept legs OK; named 57 KILLED, 3 must-live SURVIVED (`s11b-live-push`, `s11b-live-view`, `s11b-live-pr`),
  3 INSTRUMENT-FAILURE (`s11b-pr-label-removed`, `s11b-pr-label-resume`, `s11b-pr-second-create`) → `GATE_RESULT issue=1`.
  Controller re-measured the three by their exact `mutants.json` edits on a copy of `st-M3` (unmutated control rc 0, hashes changed,
  restored by hash): each FAILS at its intended row (`pr/label-removed`, `pr/label-unproven`, `pr/lost-empty-after-expiry`). The
  ledger named doubly nested subtests (`pr/label-lost-reply/pr/label-removed`, …) that do not exist: an instrument naming error, not a
  survivor.
- M3 Chrome, 3 paired readings (load 6–7): start walkthrough base 3/3, stage 3/3; finish walkthrough base 3/3, stage 3/3; finish under a
  1777 TMPDIR parent PASS.

## Controller whole compare (`outside.sh st-M3 M3 whole`)
`GATE_RESULT issue=0 pending=0`: cmd-plain 11 = base 11; cmd-race 0 vs paired base 0; daemon-plain 3 = 3; daemon-race 3 ⊆ 4; store
plain/race, verifygate, surfacepage, worktree race, checkrun race 0; broker 0 ⊆ 1; broker subprocess guard rc 0. Race bounds: cmd
338.5 s, daemon 431.4 s (≤ 900 s).

## Judge (Agent sonnet, eval worktree at `6efbe9f3`)
PASS 85 (27/24/18/9/7), 0 blocking. Report `~/.ailang/state/world-iter458/evaluator-r1.md`, ledger `judge/mutants.ledger` (71 lines:
48 KILLED, 23 SURVIVED incl. 3 controls; 4 compile INSTRUMENT-FAILUREs redone). Judge-457's five re-applied to the M1 tree: KILLED;
M1 production diff empty. Planner re-runs: 9 kills and 2 must-lives reproduce (incl. `s11b-pr-second-create` KILLED at
`pr/lost-empty-after-expiry`). Census 145 / 461 / 1,297 reproduced.
- Controller re-measured the judge's "equivalent in practice" pair (`jr1-runner-observed-gate-dropped`,
  `jr1-store-select-observed-dropped`) as a double mutant on a copy of `st-M3`: drop the runner's `j.PushPhase != "observed"` AND the
  store's `p.phase='observed' AND p.version=3` → `pr/unobserved-push` FAILS (another check refuses with a different class; no PR is
  created). EQUIVALENT-PROVEN.

## Gate 3b
- Secret scan of the 23 branch files + PR body: `verdict=clean values=18 scanned=24 hits=0 control=ok`.
- PR #750 CI run 46336876642 attempt 1 on `6efbe9f3`: verify gate and host build + test success; race gate FAILURE — the race
  detector's known-positive control (expected) and `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`
  (`episode_finish_surface_rig_test.go:410`, "1 decisions (1 named sha256:cf25f6e7…); the record names sha256:cf25f6e7…") —
  row 266's fifth instance. The test file is not in the diff. Local `-race -count=5` on the base worktree (`a9c6c39f`) 5/5 PASS and on
  the sprint head (`6efbe9f3`) 5/5 PASS (load 2.3–2.5). `gh run rerun --failed` → attempt 2: **3/3 success** (race, host build + test, verify).
- `MERGEABLE CLEAN`, `origin/dev` `a9c6c39f` unmoved → merged `--match-head-commit` **`f253d311878e8db89cb0338485b2161c0cddd666`**; merge CI run 46340501191 attempt 1: race, host build + test and ailang-code verify gates all success → **LANDED**.
