# Iteration 468 — controller readings (row 243 V4 S11j)

Base `ffc2a7aa4af4114195a34a4c05b1ada4b8b128cd`. Plan `1cd41001`, M1 `8d861421`, M2 `2798e798`, M3 `dd1df882` (PR #786, merge `2f5d6d57`).

## Pristine baseline (`base-1`, isolated AILANG state, pinned v0.64.1; groups A and B overlapped)

| Leg | rc | fails | secs |
|---|---|---|---|
| store-plain / store-race | 0 / 0 | 0 / 0 | 15 / 61 |
| authority, agentrun, verbs, surfacepage (plain) | 0 | 0 | 2 / 17 / 0 / 4 |
| surfacepage-race, checkrun-race | 0 | 0 | 9 / 2 |
| worktree-plain / worktree-race | 0 / 0 | 0 / 0 | 6 / 12 |
| lawratchet-plain | 0 | 0 | 1 |
| cmd-plain | 1 | 11 (row-271 real-binary e2e) | 424 |
| cmd-race (row-271 `-skip`) | 1 | 1 (`TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`, row 266) | 739 |
| daemon-plain | 1 | 3 (`TestSeTools*` e2e) | 408 |
| daemon-race | 1 | 4 (the three plus `TestSeToolsRunBenchmarkTasksEndToEnd`) | 521 |
| broker-plain | 1 | 1 (`TestAilangRunCapsOnTheToolBinary`, load) | 316 |
| verifygate-plain | 0 | 0 | 251 |

## Premise check at base

`go test -count=1 -run '^TestOperatorFinishRouteWorker$/^card$/^restart-expired$' ./cmd/ailang-worldd/` → rc 1, `operator_finish_route_test.go:284: refusals drew randomness 0 times, want 9` (judge-467 non-blocking 3, reproduced before the planner ran).

## Outside-sandbox legs on the planner's stage trees

| Stage / mode | Result |
|---|---|
| M1 focused | acceptance, route-order, cmd race budget, named rc 0 (3 KILLED, must-live SURVIVED); guards: verifygate `TestMissionConfigDefaultFlowIntegration/valid_ledger` red at load ≈21 (judge running), every other guard rc 0 |
| M2 focused | GATE_RESULT 0: acceptance, race budget, 62 named KILLED + must-live SURVIVED (0 instrument failures), all guards rc 0 |
| M3 focused | named 2 KILLED + 2 must-live SURVIVED; guards rc 0; acceptance red only on `host/daemon TestSeToolsRunBenchmarkTasksEndToEnd` (load ≈53) |
| M3 chrome (paired, 3 readings) | cmd 3/3 vs 3/3; daemon 3/3 vs 3/3 |
| M3 whole vs base sets | cmd-plain 11 = 11 (332 s); cmd-race 0 ⊂ 1 (468 s); daemon-plain 3 = 3 (379 s); daemon-race 3 ⊂ 4 (547 s); store plain/race 0 (15 / 84 s); worktree plain/race 0; surfacepage plain/race 0 |

The outside batch ran past the Bash tool's 2-hour background cap after store-plain; store-race, worktree and surfacepage legs were re-run with the plan's own `measure_go`/`against_base` (GATE_RESULT 0).

## cmd race budget (paired base/stage package seconds; route tests + the new walkthrough; cap 12 s on the minimum)

| Stage | readings (delta s) | minimum |
|---|---|---|
| M1 | −15.95 / +26.06 / +0.94 | −15.95 (judge running; noisy) |
| M2 | +13.04 / +5.68 / +15.27 | +5.68 |
| M3 | +7.16 / +2.47 / +17.84 | +2.47 |

## `TestSeToolsRunBenchmarkTasksEndToEnd` attribution (alone, one process at a time)

| Tree | runs | failed | symptom |
|---|---|---|---|
| stage export `st-M3` | 4 | 2 | `the mock saw ["GET  " "POST value123 application/json"]` |
| stage worktree `exec-1` (M3 bytes) | 3 | 0 | — |
| pristine base `base-1` | 7 | 1 | identical extra empty `GET` |

M3's `host/` tree is byte-identical to M2's (`diff -rq` silent), and M2's focused acceptance passed the same daemon selector.

## Commit gates

| Commit | Gate | Result |
|---|---|---|
| M1 `8d861421` | accept (outside) | rc 0 |
| M2 `2798e798` | accept (outside) | rc 0 |
| M3 `dd1df882` attempt 1 | accept + commit-guards | refused: `host/daemon TestSeToolsRunBenchmarkTasksEndToEnd` (base-reproduced flake) and `host/verifygate TestMissionConfigDefaultFlowIntegration` (load-listed), load ≈30 |
| M3 `dd1df882` attempt 2 | accept + commit-guards | accept 0; verifygate, broker, broker subprocess-site, lawratchet, lifecycle and derivation laws, semantic share and arms, `verify_ail.sh` all rc 0 |

Tree equality with the judged candidates: `01d9e1b5`, `7a91996d`, `d85248d1` (M1, M2, M3).
