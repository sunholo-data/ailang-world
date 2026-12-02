# Iteration 469 — controller readings (row 243 V4 S11k)

Base `bab76fa924f02168e774e3db5a3685a2ff233cf7`. Plan `78a76af5`, M1 `a041eacc`, M2 `c5a8f09d` (PR #788, merge `fadbff8e`). Test only; production diff empty.

## Pristine baseline (`base-1`, isolated AILANG state, pinned v0.64.1)

| Leg | rc | fails | secs |
|---|---|---|---|
| store-plain / store-race | 0 / 0 | 0 / 0 | 17 / 69 |
| authority, agentrun, verbs, surfacepage (plain) | 0 | 0 | 2 / 16 / 1 / 4 |
| surfacepage-race, checkrun-race | 0 | 0 | 11 / 2 |
| worktree-plain / worktree-race | 0 / 0 | 0 / 0 | 6 / 8 |
| lawratchet-plain | 0 | 0 | 1 |
| cmd-plain | 1 | 11 (row-271 real-binary e2e) | 397 |
| cmd-race | 0 | 0 | 625 |
| daemon-plain | 1 | 3 (`TestSeTools*` e2e) | 394 |
| daemon-race | 1 | 4 (the three plus `TestSeToolsRunBenchmarkTasksEndToEnd`) | 512 |
| broker-plain | 0 | 0 | 344 |
| verifygate-plain | 1 | 1 (`TestMissionConfigDefaultFlowIntegration`) | 270 |

## Premise check at base (`judge-base-repro`)

Each of judge-468's 13 surviving mutants, re-applied at `bab76fa9`, SURVIVED the base selectors (`TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker` for cmd; `TestOperatorFinishRetainedSource|…SuccessorClaim|…RetryReady` for store).

## Outside-sandbox legs on the planner's stage trees

| Stage / mode | Result |
|---|---|
| M1 focused | GATE_RESULT 0: 13 named KILLED at their rows (`cmd-missing-failopen` … `retry-action-id-cli-card`), must-live SURVIVED, mutant-parser control fired |
| M2 focused | GATE_RESULT 0: `m2-runner-lock`, `m2-episode-lock` KILLED at `handoff/after-exit`, `m2-live-owner` KILLED at `after-kill`, `m2-must-live` SURVIVED; guards rc 0 |
| M2 chrome (paired, 3 readings) | cmd 2/3 vs 2/3; daemon 2/3 vs 3/3 (first-bar-entry `asks:[]` flake, load ≈12.8) — GATE_RESULT 0 |
| M3 focused | focused rc 0; cmd race min +2.78 s |
| M4 whole vs base sets | GATE_RESULT 0; every leg equal to or inside base; race cmd 587.6 s, daemon 593.6 s, store 64.9 s, surfacepage 8.6 s |
| M4 chrome | **GATE_RESULT 1**: `TestOperatorStartToPRInChrome/lost-reply-reconnect` 3/3 red at stage (`:89 EOF`, driver killed ~120 s), base 3/3 green → M3/M4 cut to S11l |

## cmd race budget (paired base/stage package seconds; cap 12 s on the minimum)

| Stage | readings (delta s) | minimum |
|---|---|---|
| prior S11j cost (for reference) | +15.49 / +8.04 / +18.90 | +8.04 |
| M1 | +3.86 / +15.55 / +2.59 | +2.59 |
| M2 | +14.23 / +10.13 / −1.96 | −1.96 |
| M3 | +16.42 / +24.34 / +2.78 | +2.78 |

## Commit gates

M1 `a041eacc`: accept 0, guards 0, `COMMIT_TEST_OK`. M2 `c5a8f09d`: accept 0, `COMMIT_GUARDS_OK` (verifygate fail set within base), `COMMIT_TEST_OK`. Trees equal the judge's candidates (`8062ab09`, `8e7df93d`).

## Judge

`$HOME/.ailang/state/world-iter469/evaluator-r1.md` (not committed; summarised in the log entry): PASS 87, 0 blocking; 20 own mutants; 20 planner ids re-run; non-vacuity 3/3.
