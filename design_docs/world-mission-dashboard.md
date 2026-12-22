# World mission dashboard — iteration 600 (2026-12-23)

- **Scheduled episodes can now end soon after their agent exits, in code**: [PR #1195](https://github.com/sunholo-data/ailang-world/pull/1195) at `90172e77`. Row 320 is complete.
  - Before, an episode held its slot until its session ran out; 97 % of that time was after the agent had exited.
  - It ends early only when nothing can still be running or writing. Otherwise it waits as before, and the schedules data says why.
  - **Not live yet.** One upgrade of the Studio service brings this, honest finishes (320a) and rows 308(a) to (d).
- **One flaky test is cured** (row 265, [PR #1194](https://github.com/sunholo-data/ailang-world/pull/1194)). It had turned dev red twice that day.
- **Row 266 needs your scope grant.** Another flaky test sometimes turns CI red. The likely fix is one line in the test.
- **Schedules**: at the last reading, in iteration 599, four of the five waited for a review of their last episode, and one had last failed.
- **Next**: row 321 (scheduled Claude agents carry the token). Then row 269's S3 and row 273's S3, each needing a sprint plan first.
- **Race job time** on dev: `host/daemon` 636 s, `cmd/ailang-worldd` 535 s, limit 1500 s. Row 323e holds the cure.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Opus 5.6 controlled, Kimi K3 designed, GPT-6.3 Astra planned, GPT-6.2 Sol executed, Sonnet 5.6 judged. Metered spend was $0.04.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
