# World mission dashboard — iteration 603 (2026-12-23)

- **Saving a profile proposal from the browser: planned, and the first part is in**: [PR #1202](https://github.com/sunholo-data/ailang-world/pull/1202) at `b332c78b` (row 269, S3a).
  - S3 will let you save a proposed exec profile from the Repos page with your passkey.
  - S3a is the storage: one approval can publish at most one file, and success is recorded only for the exact file that was written.
  - Nothing uses it yet. The feature is switched on only in the last of six parts.
- **Two flaky CI tests cured**: rows 200 and 297, [PR #1201](https://github.com/sunholo-data/ailang-world/pull/1201) at `528c9e76`. Together they had failed more than a dozen runs that had nothing to do with them.
- **Yours, attended**: one upgrade of the Studio service brings row 321 (scheduled Claude carries the shared token), early episode ends (320b), honest finishes (320a) and rows 308(a) to (d). Then one real scheduled Claude run, checking that the login file and keychain entry do not change.
- **Row 266 needs your scope grant.** It is a flaky test that keeps failing CI, this iteration too. The cause is now proven and the fix is two lines in the test. A comment on #1149 saying "granted: row 266" is enough.
- **Coming to you later**: the S3 plan adds an attended command that installs the policy file for proposals, and S3d will ask how a proposal with an unknown outcome may be released.
- **Next**: S3b of row 269 (checkout path checks and the policy file), then the S3 sprint plan of row 273.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Opus 5.6 controlled, GPT-6.3 Astra planned, GPT-6.2 Sol executed, Sonnet 5.6 judged. Metered spend was $0.00.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
