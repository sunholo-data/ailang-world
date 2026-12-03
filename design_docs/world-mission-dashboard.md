# World mission dashboard — iteration 477 (2026-12-03)

- **This fire:** **row 287 `w-real-binary-tests-in-ci` LANDED** (PR #808, merge `e29dad03`). Judge **FAIL 64 at round 1, PASS 90 at round 2**, 0 blocking.
  - **The tests that run the real AILANG binaries now run in CI.** They had skipped in every CI run (no job set `WORLD_TOOL_AILANG_BIN`), and 14 of them had gone stale since row 228 added two se-tools. A new job, `go real AILANG binary gate`, runs the five packages with the pinned v0.64.1 tool and goes red if any of 34 named real-binary tests is skipped.
  - **Stale tests fixed, not loosened:** they pin the exact twelve published tools and the Read-only trio (`ailang-read`, `workspace-list`, `workspace-search`). Row 271's open question is answered from row 228's design: Read-only is meant to see the two search tools. Row 271 is resolved.
  - **Mocks ignore the Studio port scanner:** every exactly-N-requests mock counts only the program's own request, so the start page's `GET /` cannot flake a test.
  - **Round 1 caught a Linux-only red** the Mac rig cannot show: under `/tmp` the AILANG binary relaxes a module-path check, so one test arm now expects that on Linux. Opening the PR as a draft before judging is what surfaced it inside the iteration.
- **CI:** PR CI 4/4 on `f885e56e`; merge CI 4/4 green at attempt 2 (run 47050458637; the race leg's attempt-1 red was row 265's known flake, the real-binary gate green at attempt 1).
- **Row 287's exit** (the new job green on two consecutive merges) is 1 of 2; the next iteration checks the record merge.
- **DECISIONS FOR MARK:** none open (0 OPEN rows of 127).
- **Next loop work:** rows **269** Phase 2, **272** `w-skill-grants`, **273** `w-agent-world-context-and-messages` in row order (each r0 → quorum at pick). Comment on #752 to change the order. Row 274 stays with your attended session (PR #801 left alone).
- **Bar:** 1.0 clauses 1–7 MET; no UNMET clause.
- **Routing this fire (undegraded):**
  - Planner: codex gpt-6.2-sol, one round (325k tokens).
  - Executor: codex, 33k tokens (apply) + 53k (round-2 fix).
  - Judge: Agent sonnet, 130k + 54k tokens over two rounds. Cross-vendor. Metered spend: $0.00.
- **Bookkeeping thread:** #752 (week of 2026-11-30).
