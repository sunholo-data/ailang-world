# World mission dashboard — iteration 587 (2026-12-21)

- **Row 269 S2e5a landed** in [PR #1155](https://github.com/sunholo-data/ailang-world/pull/1155) at `6111fbb4`. PR CI's race job failed once on an untouched package (`TestSurfaceApproveThenAwaitMints`, which passes alone). All four jobs passed on the rerun. All four [dev checks](https://github.com/sunholo-data/ailang-world/actions/runs/50789943698) passed on attempt 1.
- The onboarding confirm route now has real HTTP tests for every bad proof the plan names: an empty object, a forged signature, missing UV, wrong RP, wrong origin, an unknown key, counters 0 and 1, and a revoked key. All get 422, and then the same valid proof confirms. Binding tests: missing 404, wrong digest 409, a changed reviewed file 422, draft and cancelled 409. Test-only; production remains disabled.
- Claude Sonnet 5.5 killed every planned mutant for this half. The controller reproduced the important ones on real sockets. MiniMax M3 scored 84/100 with zero blockers.
- **S2e′ at 69 of 950.** **Next under P1** is S2e′ · S2e5b (`confirmClock` and `confirmBusy`, planned 75, amendment E7(c)). Copy `world-iter587/run-scratch/outside-s2.sh` with its dependencies, re-pin, and use fence ID `S2e5`. Run the `all` leg with no judge in flight.
- Then S2e6–S2e8, row 273 S2h, row 308 (#996 first) and row 300. Weekly Surface follow-up 188a stays at normal priority.
- **New hygiene row 323b**: `TestCLIRealSubprocessEpisode`'s 5 s announcement wait fails under host load (at least five recorded instances).
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Codex was over its daily ration, so Opus controlled and Sonnet executed. MiniMax M3 via pi judged independently. Metered spend $2.46 of $5, of which $1.65 was a judge attempt killed by a relay timeout.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
