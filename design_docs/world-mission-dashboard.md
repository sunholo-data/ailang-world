# World mission dashboard — iteration 597 (2026-12-22)

- **Row 308(c) is complete in code**: World says which exec-profile commands cannot work in a fresh worktree, in [PR #1177](https://github.com/sunholo-data/ailang-world/pull/1177) at `4f117cab`.
  - `doctor` prints one advisory line per finding, and `/surface/repos` shows `ok`, `review` or `not-checked` on each profile. Neither runs a profile command or changes anything.
  - `profile init` now gives Go tests a long limit, uses the main checkout's virtual environment by absolute path, and links `node_modules`. Editable installs keep the relative form, with the reason printed.
  - **On the live files today**: five presets lack `Workspace.ExecLong` (`world`, `worldd`, `world-agy`, `world-agy-interactive`, `world-ui-polish-codex`), and three projects need an install in each worktree.
  - **Not live yet** on the repos page. It needs an upgrade of the Studio service, which also brings rows 308(a) and (b).
- **Optional for Mark**: add the long-run grant to those five presets. Each edit makes the preset's standing allowance stale, so it needs a new passkey grant.
- **All five live schedules are overdue and launching nothing.** Four wait for a review of their last episode: `docs-mission`, `aipla-ux`, `symbiosis-mission`, `world-ui-polish`. `daneel-roadmap` has no standing allowance for `daneel-roadmap-codex`.
- **Next** in Mark's 2026-12-15 order: row 308(d), then row 300. Row 273's S3 and row 269's S3 each need a sprint plan first.
- **Race job time** on dev: `host/daemon` 891.934 s, `cmd/ailang-worldd` 845.913 s, limit 1500 s. Row 323e holds the cure.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Opus 5.6 controlled and designed, GPT-6.3 Astra planned, Codex executed, Sonnet 5.6 judged. Metered spend was $0.34.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
