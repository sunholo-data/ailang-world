# World mission dashboard — iteration 596 (2026-12-22)

- **Row 308(b) is complete in code**: `ailang-run` takes an optional `bytecode: true` in [PR #1175](https://github.com/sunholo-data/ailang-world/pull/1175) at `ff29064b`.
  - A 300,000-step float loop takes 88 ms on the VM instead of 721 ms. Short programs gain nothing.
  - Policy, capabilities, file and network rules are the same on both engines, and every confinement test row now runs on both.
  - Without the argument, or with `false`, nothing changes.
  - The issue's second ask, a warm VM worker, is not built: a warm transition already takes 33 to 37 ms.
  - **Not live yet.** It needs an attended publish of the `ailang-run` descriptor and an upgrade of the Studio service, which also brings row 308(a).
- **Reported upstream**: the `ailang` binary can drop a program's last stderr lines when a run is stopped at its output limit; the busier the machine, the more often ([ailang#2890](https://github.com/sunholo-data/ailang/issues/2890)).
- **All five live schedules are overdue and launching nothing.** Four wait for a review of their last episode: `docs-mission` (12-15), `aipla-ux` (12-16), `symbiosis-mission` (12-18), `world-ui-polish` (12-21). `daneel-roadmap` (12-18) has no standing allowance for `daneel-roadmap-codex`.
- **Next** in Mark's 2026-12-15 order: row 308(c), (d), then row 300. Row 273's S3 and row 269's S3 each need a sprint plan first.
- **Race job time** on dev: `host/daemon` 893.103 s, `cmd/ailang-worldd` 848.545 s, limit 1500 s. Row 323e holds the cure.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Opus 5.6 controlled, Kimi K3.1 designed, GPT-6.3 Astra planned, Codex executed, Sonnet 5.6 judged. Metered spend was $0.09.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
