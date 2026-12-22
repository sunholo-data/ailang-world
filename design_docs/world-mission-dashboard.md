# World mission dashboard — iteration 595 (2026-12-22)

- **Row 308(a) is complete in code**: M2 to M4 landed in [PR #1172](https://github.com/sunholo-data/ailang-world/pull/1172) at `0cc78d00`, after M1 in #1170.
  - An exec profile left out at startup because a host path did not resolve is retried every minute for 24 hours. Once the path is repaired it loads, is probed and serves, with no restart.
  - Only the bytes startup read can be admitted. An edited profile file still needs a restart.
  - A due schedule waits as `exec_profile` only while that retry is live. After that it launches, fails and counts as before.
  - **Not live yet.** It needs the next attended upgrade of the Studio service, which also brings M1's reasons in `schedule list`.
- **All five live schedules are overdue and launching nothing.** Four wait for a review of their last episode: `docs-mission` (12-15), `aipla-ux` (12-16), `symbiosis-mission` (12-18), `world-ui-polish` (12-21). `daneel-roadmap` (12-18) has no standing allowance for `daneel-roadmap-codex`.
- **Next** in Mark's 2026-12-15 order: row 308(b), (c), (d), then row 300. Row 273's S3 and row 269's S3 each need a sprint plan first.
- **Race job time** on dev: `host/daemon` 755.897 s, `cmd/ailang-worldd` 731.882 s, limit 1500 s. Row 323e holds the cure.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Opus 5.6 controlled, Codex executed, Sonnet 5.6 judged. Metered spend was $0.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
