# World mission dashboard — iteration 599 (2026-12-22)

- **Scheduled runs now finish honestly, in code**: [PR #1189](https://github.com/sunholo-data/ailang-world/pull/1189) at `0568dff1` (row 320a).
  - A run counts as ok only if its agent ended cleanly. Before, any run whose session ran out counted as ok.
  - Failed work under auto-merge becomes a draft PR and waits for your review. Before, it could merge itself on green CI.
  - Run-now can answer "the previous episode is being finished; try again in a minute".
  - **Not live yet.** One upgrade of the Studio service brings this and rows 308(a) to (d).
- **Still open, row 320b**: scheduled episodes hold their slot long after the agent has exited (97 % of held time in the 55 runs measured). Its design is not approved yet and is next.
- **Row 300 is closed without code.** The slow file calls the PLE harness reported were fixed by #1009 and #1012.
- **Row 266 needs your scope grant.** One flaky test sometimes turns CI red. The likely fix is one line in the test.
- **Schedules**: at the last reading today four of the five waited for a review of their last episode, and one had last failed.
- **Next** in the holiday order: row 320b, then row 321. Row 273's S3 and row 269's S3 each need a sprint plan first.
- **Race job time** on dev: `host/daemon` 669.472 s, `cmd/ailang-worldd` 624.453 s, limit 1500 s. Row 323e holds the cure.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Opus 5.6 controlled, GLM 5.3 designed, GPT-6.3 Astra planned, GPT-6.2 Sol executed, Sonnet 5.6 judged. Metered spend was $0.10.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
