# World iteration 451 — readings (row 243 V4 S9d)

All readings are first-party controller measurements unless marked otherwise. Paths under `~/.ailang/state/world-iter451/` are
rig-local scratch and are not published.

## Gate 0–2
- Kill switch absent (`mission-world.disabled`); `gh` = `sunholo-voight-kampff`; billing tripwire CLEAN.
- `mission_directives.sh --issue 635`: 0 allowlisted directives (39 comments; LEGACY watermark `2026-08-17T06:15:12Z`).
- Step 6a rc 0: 0 crash notices (control 107:4 ok; `#574` watermark absent → DEGRADED single-watermark read); 5 transcript-scan notices
  in the window (four already reported by iterations 446–450, plus `world-1795875747-15818`).
- Skill: all 14 files (SKILL.md + 13 resources) byte-identical between `origin/dev` and the resolved symlink target.
- Local `dev` `9a40fe68` behind `origin/dev` `db8601b0`; state read from origin. Gate-1 base `db8601b0…` recorded.
- Ledger valid, 116 rows, 1 OPEN (D-WORLD-122). Clause map: 1.0 clauses 1–7 MET. Pick = record-450 Next, row 243 V4 S9d.
- `git diff --stat 9b11c617 db8601b0 -- cmd host docs app` → empty; S9c Appendix P M2 dry-run rc 0.

## Routing
- Resolver: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`; executor `recipe codex:gpt-6.2-sol declared:provider-pin`;
  evaluator `agent-tool sonnet declared:alias-pin`; designer not needed. Codex probe rc 0.
- Tokens: planner 648,115; executor 45,554; judge 122,321.

## Baseline (pristine db8601b0, outside)
- 0 fails: store/authority/agentrun plain+race, verifygate, verbs, broker, surfacepage plain+race, checkrun-race, worktree-race.
- cmd-plain 12 (11 row-271 e2e + `TestOperatorWorktreeWindow` at load ~28); daemon-plain 4; daemon-race 5.

## Outside stage legs (before the executor)
- M1 focused (1,936 s): accept outside/race/1777 OK; `RACE_BUDGET cmd added_min=9.53s cap=15s`, `daemon 0.49s`.
  Named 166: 137 KILLED, 4 EQUIVALENT-PROVEN, 5 SURVIVED (declared live: e25, j35, three m1-sibling-*), 20 SKIPPED (M2).
  41 + e12 → 39 KILLED, 3 EQUIVALENT-PROVEN (runner-elig-launch-version, runner-drift-preset-decode, runner-heartbeat-owner).
- M2 focused (791 s): accept OK; `RACE_BUDGET cmd 2.22s`, `daemon 0.44s`; named 20/20 KILLED; guards OK.
- M2 chrome (505 s): `TestOperatorStartWalkthroughInChrome` PASS 3.15 s; guard sweep red on load-sensitive
  `TestMissionConfigDefaultFlowIntegration` only.

## Executor and commits
- `FINAL_APPLY_RC 0`; snapshots 3/0/3, 6/0/6; `cmp`-equal 3/3, 6/6.
- M1 `5925552f` NUMSTAT 750, non-test production diff 0 lines; M2 `688c11e5` NUMSTAT 908; both `COMMIT_GUARDS_OK` first attempt.

## Controller sweep (688c11e5)
- base-extra rc 0 (360 s); `gates.sh … M2 outside` 2,200 s; only `compare-broker-plain NEW FAIL SET` =
  `TestAilangRunCapsOnTheToolBinary` (load-sensitive) → `GATE_RESULT issue=1 pending=0`; tree clean after.

## Judge (Agent sonnet) — PASS 88, 0 blocking
- 40 survivor ids hand-applied: all killed in their targeted rows. 3 equivalences confirmed by doubles + siblings.
- Own M2 mutants 12: x10 (read-only open → read-write) and x4 (raw error) survive. Controller reproduced x10 at
  `operator_finish_runner.go:361` and found `:152` (S9c) survives the same way.
- Race: cmd +3.8 s (min 10.78 / 10.81 s), daemon +0.4 s; whole cmd race 350.9 s, daemon race 477.1 s.

## Merge check
- Scratch merge `dc3977db` + `688c11e5`: build, vet, test-compile, finish/commit/QUICKSTART/app tests in cmd and daemon — rc 0.

## Gate 3b
- PR #722 on `688c11e5`: CI 3/3 (event `pull_request`) → MERGEABLE/CLEAN, `origin/dev` `dc3977db` unmoved → merged `--match-head-commit` → **`abedb3b9`**. merge CI 3/3 at attempt 2 (run 46193220734; attempt 1 red on `host/broker TestSeedRestartIgnoresASurvivingOldCopy/survivor` only — a charter-listed load-sensitive test in a package S9d does not touch, green on the parent `dc3977db` and 5/5 locally on the identical merge tree; `rerun --failed` → all three jobs success) **LANDED.**
