# Iteration 464 — readings (row 243 V4 S11g)

Base `a103a9842835d80a4de80127f77a8b82d872fa66`. Branch `sprint/world-iter464-row243-v4s11g`: plan `af3ec0bc`, M1 `d7e733fe`, M2 `78bcc8b9`. PR #773, merge `ba93cdc5`.

## Dev CI on `a103a984` (Gate 1)
- Run 46550297921 attempt 1: `go host build + test gate` job 142311588404 FAIL `cmd/world-publish` `TestAppsVerbSlowConfirmation` (`apps_test.go:208`, "compare and set registry head outcome is uncertain … context deadline exceeded"); `go race gate` job 142311589002 FAIL `cmd/ailang-worldd` `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (`episode_finish_surface_rig_test.go:410`, "1 decisions (1 named sha256:6bde2753…); the record names sha256:6bde2753…"). Parent `38467434` run 46546302549 3/3 success. Attempt 2 (`rerun --failed`) 3/3 success.

## Pristine-base fail sets (`base-1`, `a103a984`)
| Leg | Fails | Seconds |
|---|---|---|
| store-plain / store-race | 0 / 0 | 17 / 55 |
| cmd-plain | 11 (row-271 real-binary e2e) | 357 |
| cmd-race (plan supplement) | 0 | 559.2 (package) |
| daemon-plain | 3 (`TestSeToolsA2AEndToEnd`, `…DescriptorLiveExactEight`, `…MCPVisibilityFollowsGrants`) | 375 |
| daemon-race | 4 (the three plus `TestSeToolsRunBenchmarkTasksEndToEnd`) | 832 |
| broker-plain | 1 (`TestAilangRunCapsOnTheToolBinary`, load) | 426 |
| verifygate-plain | 0 | 332 |
| authority, agentrun, verbs, surfacepage (plain+race), checkrun-race, worktree (plain+race), lawratchet | 0 each | — |

## Controller outside legs (planner stage trees)
- Round trip: `diff -r` rc 0 for M1 and M2 (cmd, host, docs, scripts, design_docs/sketches).
- Stem check: 22/22 controller-derived tests in the planner's 394-selector list; fabricated negative control absent.
- M1 focused: GATE_RESULT issue=0. Race pairs cmd/ailang-worldd −4.02 / +7.07 / +4.61 s; host/daemon +0.33 / +0.31 / −0.21 s. `v2-expiry-selector-admits-dispatched` KILLED at `TestOperatorFinishRouteWorker/push/dispatched-unproven/at-expiry`; UNEXPECTED 0. Guards 9/9 rc 0.
- M2 focused: GATE_RESULT issue=0. Race pairs cmd +11.05 / +14.14 / +12.01 s (min 11.05, cap 12); daemon −0.42 / +0.04 / +2.35 s. 11 outside mutants KILLED at named rows (`rejection-runner-typed-refusal-dropped`, `rejection-runner-missing-proof-counts`, `rejection-runner-ignores-cas-conflict`, `rejection-runner-stale-heartbeat`, `rejection-remedy-dropped`, CLI/card failed-state and projection mutants, `v2-expiry-selector-admits-dispatched`); UNEXPECTED 0.
- M2 whole vs base: cmd-plain 11 = base, cmd-race 0 = base (552.4 s), daemon-plain 3 = base, daemon-race 4 = base, store-plain/race 0, worktree-plain/race 0; guards rc 0.
- M2 Chrome paired: cmd/ailang-worldd base 2/3 vs stage 3/3; host/daemon 3/3 vs 3/3.
- Executor snapshots: manifests 5/5 and 17/17; `cmp` to `st-M1`/`st-M2` 5/5 and 17/17; worktree = `st-M2`.
- Trees: `d7e733fe^{tree}` = candidate `86699536^{tree}` = `2dab28d4`; `78bcc8b9^{tree}` = candidate `0d9d7370^{tree}` = `09c1c5f7`.
- Commit gates: M1 accept rc 0; M2 accept 0 and guards 0 (verifygate, broker, lawratchet, broker-named, lifecycle, derivation, semantic-share, semantic-arms, verify-ail).
- Secret scan: committed files as a `git archive` tar `verdict=clean scanned=19 hits=0 control=ok`; PR body `clean hits=0`.

## Judge (Agent sonnet) — PASS 88, 0 blocking
- Report: `$HOME/.ailang/state/world-iter464/evaluator-r1.md`; ledger `…/judge/mutants.ledger`.
- Controller reproduction: `j464-nff-accepts-remote-prefix` (edit count 1, hash changed, `go vet` ok) → `go test -run '^TestPushIsolatedDefinitiveRejection$' ./host/worktree/` rc 0 unmutated and rc 0 mutated: SURVIVED, carried to S11h.

## Gate 3b
PR #773 CI 3/3 at attempt 1 on head `78bcc8b9` (run 46573815997: verify, Go build+test, race; race `cmd/ailang-worldd` 599.0 s, `host/daemon` 559.7 s against the 900 s bound), then `MERGEABLE CLEAN` with `origin/dev` still at `a103a984` and merged `--match-head-commit` → `ba93cdc5`; merge CI run 46576022834 on `ba93cdc5` **3/3 success** at attempt 1 (race `cmd/ailang-worldd` 341.6 s, `host/daemon` 373.7 s) → **LANDED**.
