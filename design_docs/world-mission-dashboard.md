# World mission dashboard — iteration 589 (2026-12-21)

- **Row 269 S2e6 landed** in [PR #1159](https://github.com/sunholo-data/ailang-world/pull/1159) at `3175f848`. PR CI passed 4/4 on attempt 1. Dev CI on the merge passed 4/4 on attempt 1.
- The onboarding confirm route's O04 behaviour now has real-HTTP tests for both kinds:
  - An exact retry returns the stored projection and writes nothing: at a later clock, after a dropped reply, and past expiry (as `expired`).
  - A different valid assertion, a different outer digest and a whitespace-only change each answer 409 Conflict with no second key use.
  - Two identical confirms raced together both answer 200, with one key use and one confirmation (ten rounds per kind).
  - Test-only; production remains disabled.
- Claude Sonnet 5.5 killed all nine planned mutants; the controller re-derived R6, R2b and its own C1 on real sockets. Claude Opus 5.5 judged it PASS 94/100 with zero blockers.
- **S2e′ at 357 of 950.** **Next under P1** is S2e′ · S2e7a (`startIn`, `startOut`, the declared split). Copy `world-iter589/run-scratch/outside-s2.sh` with its dependencies, `ci.sh` and `ci-base.json`; add the S2e7 legs and fence-JSON entries (E9(d)), and apply E9(c).
- Then S2e7b, S2e8, row 273 S2h, row 308 (#996 first) and row 300. Weekly Surface follow-up 188a stays at normal priority.
- **Carried red, attributed.** 588's record PR race leg failed row 259's broker seed-restart test and, for the first time, `TestRunACPClientLifecycleAndTranscript`. The diff was docs only, and the rerun passed.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Codex and OpenRouter were both over their daily rations. Opus controlled, Sonnet executed, and Opus judged in its own slot. Metered spend was $0.00.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
