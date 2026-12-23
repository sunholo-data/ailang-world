# World mission dashboard — iteration 602 (2026-12-23)

- **The two slowest race-test packages take less than half the time**: [PR #1199](https://github.com/sunholo-data/ailang-world/pull/1199) at `1cc0e5e7`. Row 323e is complete.
  - Most of the time went into race-checking SQLite's C code, which is third-party and was never the target. That part is now left out.
  - All World code is still checked. Two deliberate races must be reported after every green run, or the job is red.
  - On the slow Azure `westus` class `host/daemon` went from 962 s to 417 s and `cmd/ailang-worldd` from 862 s to 385 s; on AWS from 655 s to 267 s and from 536 s to 220 s. The whole job is about 20 % shorter (1358 s to 1084 s, and 895 s to 731 s).
- **Yours, attended**: one upgrade of the Studio service brings row 321 (scheduled Claude carries the shared token), early episode ends (320b), honest finishes (320a) and rows 308(a) to (d). Then one real scheduled Claude run, checking that the login file and keychain entry do not change.
- **Row 266 needs your scope grant.** It is a flaky test that has turned dev red several times. The likely fix is one line in the test.
- **Next**: the S3 sprint plans of rows 269 and 273.
- **New hygiene row**: 323j, a marketing capture test with a fixed 120 s deadline that fails on slow runners.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Opus 5.6 controlled, GPT-6.2 Sol designed and executed, GPT-6.3 Astra planned, Sonnet 5.6 judged. Metered spend was $0.46.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
