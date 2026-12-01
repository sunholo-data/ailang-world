# Iteration 463 — readings (row 243 V4 S11f)

Base `ffbcb1a8c3ad1b10b77402cfbdd3f2ee8744dc91`. Branch `sprint/world-iter463-row243-v4s11f`: plan `73149bb8`, M1 `4fb10fa8`, M2 `b69c7945`.

## Pristine-base fail sets (`base-1`)
| Leg | Fails | Seconds |
|---|---|---|
| store-plain / store-race | 0 / 0 | 165 / 110 |
| cmd-plain | 11 (row-271 real-binary e2e) | 586 |
| cmd-race (supplement) | 0 | 519.8 (package) |
| daemon-plain | 3 (`TestSeToolsA2AEndToEnd`, `…DescriptorLiveExactEight`, `…MCPVisibilityFollowsGrants`) | 633 |
| daemon-race | 4 (the three plus `TestSeToolsRunBenchmarkTasksEndToEnd`) | 868 |
| broker-plain | 0 | 367 |
| verifygate-plain | 1 (`TestMissionConfigDefaultFlowIntegration`) | 457 |
| authority, agentrun, verbs, surfacepage (plain+race), checkrun-race, worktree (plain+race), lawratchet | 0 each | — |

## Controller outside legs (planner stage trees)
- Round trip: `diff -r` rc 0 for M1 and M2 (cmd, host, docs, scripts, design_docs/sketches).
- Stem check: 18/18 controller-derived tests in the planner's 376-selector list; fabricated negative control absent.
- M1 focused: GATE_RESULT issue=0. Race pairs cmd/ailang-worldd deltas +2.86 / −3.72 / −5.16 s; host/daemon +0.53 / −0.06 / −0.48 s. `j462-card-state-widened` KILLED at `TestOperatorFinishCardState`; UNEXPECTED 0. Guards 8/8 rc 0.
- M2 focused: GATE_RESULT issue=0. Race pairs cmd −8.96 / +1.04 / −11.12 s; daemon −0.04 / −0.89 / −0.05 s. `j462-card-state-widened`, `expiry-cli-projection-bypassed`, `expiry-card-projection-bypassed` KILLED; UNEXPECTED 0.
- M2 Chrome (3 paired runs): cmd base 2/3, stage 2/3 (`TestVerbBarEpisodeReportInChrome`, `TestVerbBarWhyInChrome` red on both sides); daemon 3/3 vs 3/3.
- M2 whole vs base: cmd-plain =, cmd-race = (523.3 s), daemon-race = (566.5 s package), store-plain =, store-race = (62.2 s); daemon-plain + `TestSeToolsRunBenchmarkTasksEndToEnd`.

## Attribution (alone, paired)
| Test | Base | Stage |
|---|---|---|
| `host/daemon TestSeToolsRunBenchmarkTasksEndToEnd` | FAIL / PASS / FAIL | PASS / PASS / PASS |
| `host/broker TestExecProtectedCheckTimeout` | PASS / PASS | PASS / PASS |
| `host/broker TestIndeterminatePublishAppendsNoOutcomeAndIsNeverRetried` | PASS / PASS | PASS / PASS |

## Commits
- M1 `4fb10fa8`: plan commit gate passed first time; tree `5b6fef6b` = judge candidate `8880858b`.
- M2 `b69c7945`: plan commit gate — nine guards rc 0 (verifygate, broker, lawratchet, broker-named, lifecycle, derivation, semantic-share, semantic-arms, verify-ail); acceptance red only on the attributed se-tools test; committed on the controller's recorded gate. Tree `cf3208f7` = judge candidate `b9a42195`. Numstat 560 (562 unfiltered).

## Judge (sonnet) — PASS 84, 0 blocking
Report: `$HOME/.ailang/state/world-iter463/evaluator-r1.md`; ledger `judge/mutants.ledger` (93 lines).

## Record PR #770 (iteration 462)
Attempts 1–4 red on `go host build + test` (docs-only head `f2d9d1fc`): `TestMarketingSupervisorFakeDaemonCleanup/shell-hup`, `TestSeedRestartIgnoresASurvivingOldCopy/survivor`, `TestWorktreeSnapshotRefusesAConfiguredFilter`, `TestSeedRestartIgnoresASurvivingOldCopy/survivor`. Attempt 5 3/3 → merged `ad590619`. Merge CI run 46528534306: attempt 1 race red `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`; attempt 2 3/3.

## Gate 3b
PR #771 CI 3/3 at attempt 1 on head `b69c7945` (run 46544522882: verify, Go build+test, race; race `cmd/ailang-worldd` 342.9 s, `host/daemon` 374.5 s against the 900 s bound), then `MERGEABLE CLEAN` with `origin/dev` at `ad590619` (the docs-only iteration-462 record) and merged `--match-head-commit` → `38467434`; merge CI run 46546302549 on `38467434` **3/3 success** at attempt 1 (race `cmd/ailang-worldd` 334.5 s, `host/daemon` 370.8 s) → **LANDED**.
