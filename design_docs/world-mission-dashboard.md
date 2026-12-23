# World mission dashboard — iteration 601 (2026-12-23)

- **Claude agents started by the World daemon now carry the shared token, in code**: [PR #1197](https://github.com/sunholo-data/ailang-world/pull/1197) at `3587867f`. Row 321 is complete.
  - Before, a scheduled Claude had no token and used the login that every other Claude on the machine can refresh away.
  - Without a usable token nothing starts. The schedule shows `claude_token` and how to fix it, and recovers by itself.
  - No live schedule uses Claude today, so nothing was broken.
- **Yours, attended**: one upgrade of the Studio service brings this, early episode ends (320b), honest finishes (320a) and rows 308(a) to (d). Then one real scheduled Claude run, checking that the login file and keychain entry do not change.
- **Not covered**: the operator runner, a separate service that is not installed here. Filed as row 323h.
- **Row 266 needs your scope grant.** Its flaky test turned dev red once more, on a docs-only merge. The likely fix is one line in the test.
- **Next**: row 323e, make the slow race tests cheaper. Its trigger was met on this PR: `host/daemon` took 655 s on an AWS runner, and the line is 650 s. Then row 269's S3 and row 273's S3, each needing a sprint plan first.
- **Race job time** on dev: `host/daemon` 962 s, `cmd/ailang-worldd` 862 s, limit 1500 s.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Opus 5.6 controlled and designed, GPT-6.3 Astra planned, GPT-6.2 Sol executed, Sonnet 5.6 judged. Metered spend was $0.46.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
