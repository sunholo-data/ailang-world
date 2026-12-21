# World mission dashboard — iteration 588 (2026-12-21)

- **Row 269 S2e5b landed** in [PR #1157](https://github.com/sunholo-data/ailang-world/pull/1157) at `001eeefa`. PR CI passed 4/4 on attempt 1. All four [dev checks](https://github.com/sunholo-data/ailang-world/actions/runs/50826312151) passed on attempt 1.
- The onboarding confirm route's clock and writer now have real-HTTP tests:
  - Both clock samples are taken under `humanMu`, and the lock is released after every response.
  - Expiry between the read and the CAS, equality at first use, a clock behind creation, and projected expiry each answer 409 Expired with nothing changed.
  - A held writer answers 503 Busy with `Retry-After: 1` for a valid proof, but 422 for a forged one.
  - An unreadable enrolment and an interrupted CAS each answer 503 Disconnected with the counter unchanged.
  - Test-only; production remains disabled.
- Claude Sonnet 5.5 killed all nine planned mutants, and the controller re-derived J12, J14 and J17 on real sockets. Claude Opus 5.5 judged it PASS 92/100 with zero blockers.
- **S2e5 closes; S2e′ at 182 of 950.** **Next under P1** is S2e′ · S2e6 (`confirmReplay`, `confirmLost`, `confirmDouble`, planned 155). Copy `world-iter588/run-scratch/outside-s2.sh` with its dependencies and `ci-base.json`. Add `named-s2e6`, and apply E8(c).
- Then S2e7–S2e8, row 273 S2h, row 308 (#996 first) and row 300. Weekly Surface follow-up 188a stays at normal priority.
- **New hygiene row 323c**: the 5 s exit wait in `host/broker`'s exec-long release test fails under host load. This is its third instance.
- **Dev red, attributed.** The attended licence commit `09a9c50d` hit the race leg's 2000 s bound (`host/verifygate` still running). That commit changed licence and readme files only, and it passed on rerun. This is the second instance at that bound; a row is due at the third.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Codex and OpenRouter were both over their daily rations. Opus controlled, Sonnet executed, and Opus judged in its own slot. Metered spend was $0.00.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
