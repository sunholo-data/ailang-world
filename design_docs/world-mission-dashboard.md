# World mission dashboard — iteration 593 (2026-12-22)

- **Row 273 S2h landed** in [PR #1168](https://github.com/sunholo-data/ailang-world/pull/1168) at `9a254006`: the messages connector config names the store it opens (D-WORLD-148 = A).
  - The tool gets that store and no other. With none named, every read refuses and says which setting is missing. Drafts still work.
  - **Not live yet.** At the next attended upgrade: restart the daemon first, then add `messages_store` to the installed connector config, then run the check in QUICKSTART §8. Until then, reads through the upgraded daemon refuse.
- **The race gate limits were raised** in [PR #1167](https://github.com/sunholo-data/ailang-world/pull/1167) at `e3c9e9d1`. Dev went red on a docs-only merge because `host/daemon` had outgrown its 900 s limit on slow runners. Now 1500 s per package and 3500 s for the leg.
- **New row 323e**: make `host/daemon` and `cmd/ailang-worldd` cheaper to test under `-race`. The new limits last about a month at the average growth rate, but only days at yesterday's.
- **Filed upstream**: [ailang#2885](https://github.com/sunholo-data/ailang/issues/2885). `ailang messages inboxes` reports zero unread when it cannot open the store.
- **Next** in Mark's 2026-12-15 order: row 308 (#996 first), then row 300. Row 273's S3 and row 269's S3 each need a sprint plan first. Weekly Surface follow-up 188a stays at normal priority.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Codex was over its daily ration. Opus 5.6 controlled and planned, Sonnet 5.6 executed, and Sonnet 5.6, Opus 5.6 and MiniMax M3 judged. Metered spend was $1.76.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
