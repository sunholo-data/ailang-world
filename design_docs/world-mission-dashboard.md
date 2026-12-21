# World mission dashboard — iteration 592 (2026-12-22)

- **Row 269 S2e8 landed** in [PR #1165](https://github.com/sunholo-data/ailang-world/pull/1165) at `23c61b5d`. **Phase 2a's S2 is complete** (S2e′ closed at 631 of 950).
- The onboarding confirm route is now tested as separate from every other passkey approval that ships: V4 start, V4 finish, mint requests and standing allowance grants.
  - In both directions and for both onboarding kinds, the wrong assertion answers 422 NotApproved and nothing changes. Then each assertion works on its own route.
  - Test-only; production remains disabled.
- Claude Sonnet 5.6 killed X5–X8 (the challenge check removed) in their own children; the controller re-derived all four on real sockets. Claude Opus 5.6 judged it PASS 94/100 with zero blockers.
- **New row 323d**: no test pins that a prepared allowance challenge can be used only once. The code does enforce it. Small test-only hygiene, found by the judge.
- **Next under P1** is row 273 Phase 3 · S2h (the messages connector config names its store, D-WORLD-148 = A). Then row 308 (#996 first) and row 300. Row 269's S3 needs a sprint plan first (E12(c)). Weekly Surface follow-up 188a stays at normal priority.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Codex was over its daily ration. Opus 5.6 controlled, Sonnet 5.6 executed, and Opus 5.6 judged in its own slot. Metered spend was $0.00.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
