# World mission dashboard — iteration 598 (2026-12-22)

- **Row 308(d) is complete in code**: each confined agent gets a link to its own review page, in [PR #1182](https://github.com/sunholo-data/ailang-world/pull/1182) at `d1de1955`. Row 308 is now complete.
  - The agent is asked to end its final message with the link, so you can go straight to Finish.
  - The Herdr panel shows the selected episode's link, and `o` opens it.
  - With no public address configured, the link says it only opens on the World machine. If the daemon supplies none, that is said too.
  - **Not live yet.** One upgrade of the Studio service brings rows 308(a) to (d). Agents need new sessions afterwards.
- **Row 266 needs your scope grant.** One flaky test keeps turning CI red, again today on dev. The likely fix is one line in the test. The charter lets the loop take it only with a grant.
- **Optional**: add `Workspace.ExecLong` to the presets `world`, `worldd`, `world-agy`, `world-agy-interactive` and `world-ui-polish-codex`. Each edit needs a new passkey grant.
- All five live schedules are still overdue: every next-run time read from the service at 16:30Z was in the past. Four wait for a review of their last episode (`docs-mission`, `aipla-ux`, `symbiosis-mission`, `world-ui-polish`). `daneel-roadmap` has no standing allowance (597's reading, not re-checked).
- **Next** in Mark's 2026-12-15 order: row 300. Row 273's S3 and row 269's S3 each need a sprint plan first.
- **Race job time** on dev: `host/daemon` 582.307 s, `cmd/ailang-worldd` 513.164 s, limit 1500 s. Row 323e holds the cure.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Opus 5.6 controlled, GPT-6.2 Sol designed and executed, GPT-6.3 Astra planned, Sonnet 5.6 judged. Metered spend was $0.36.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
