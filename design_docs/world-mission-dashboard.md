# World mission dashboard — iteration 591 (2026-12-21)

- **Row 269 S2e7b landed** in [PR #1163](https://github.com/sunholo-data/ailang-world/pull/1163) at `7c0bc214`. S2e7 is closed.
- The onboarding and V4 confirm routes now refuse each other's **finish** assertions, with real-HTTP tests for both onboarding kinds:
  - The V4 row is a real finish: a published finish review under readiness both, requested with the verb review's own argv and catalogue generation and no task.
  - A finish assertion inside an otherwise-correct onboarding body answers 422 NotApproved. So does an onboarding assertion under the finish row's digest. Nothing changes on either side.
  - The shared crossing helper now checks that each V4 row really is the kind it claims, and that the assertion that crossed is the one its own route accepts.
  - Test-only; production remains disabled.
- Claude Sonnet 5.5 killed X3 and X4 (the challenge check removed) in their own children; the controller re-derived both on real sockets. Claude Opus 5.5 judged it PASS 93/100 with zero blockers and killed three mutants of its own.
- **S2e′ at 467 of 950.** **Next under P1** is S2e′ · S2e8 (mint and allowance crossings, one run). Copy `world-iter591/run-scratch/outside-s2.sh` with its dependencies; `named-s2e8` must be added to the runner (E11(d)). Assert the key unused before each crossing (E11(b)).
- Then row 273 S2h, row 308 (#996 first) and row 300. Weekly Surface follow-up 188a stays at normal priority.
- **Red, attributed.** Dev CI on 590's record merge `02f0b579` failed once on row 259's broker seed-restart flake. It passed 5/5 alone, and attempt 2 passed 4/4.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Codex was over its daily ration. Opus controlled, Sonnet executed, and Opus judged in its own slot. Metered spend was $0.00.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
