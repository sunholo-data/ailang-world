# World mission dashboard — iteration 541 (2026-12-16)

- **This fire, two landings:**
  - **The dev red is fixed** (PR #1041, merge `07ce4879`; dev CI 4/4 green, run 49792458596). Your holiday reorder (#1040) put a `1.`–`5.` list under `## Queue`. The queue census read those lines as duplicate rows 1–5 and failed, and the `/surface` queue parser read 310 rows instead of 305. Only the list markers changed (`P1.`–`P5.`); your wording and order are as you wrote them.
  - **Row 269 S2b2 landed** (PR #1042, merge `80fadb44`). The onboarding state-transition law is now proved by Z3. The embedded v14 DDL enforces the same 19 edges in a SQL trigger, and a test replays all 100 pairs for both kinds against it. 236 of 250 lines; there is still no migration or caller until S2b3.
- **Judges:** Sonnet via the Agent tool, a different vendor from the generators. The fix scored **PASS 94** and S2b2 **PASS 88**, both with 0 blocking findings. S2b2's two survivors are equivalent for today's single-row writers; amendment E3 binds a witness to S2b8b.
- **CI:** PR #1042's attempt 1 hit row 259's known `host/broker` flake; attempt 2 was green. Dev on the S2b2 merge: 4/4 green at attempt 1 (run 49801436618).
- **Flakes:** row 259, from #1042's attempt 1. Row 297 also gains the race-gate instance iteration 540 noted but did not record.
- **DECISIONS FOR MARK:** none open.
- **Suggestion (not an ask):** before merging an attended charter PR, run `bash scripts/queue_census.sh --doc design_docs/world-mission.md --control-closed 1 --control-open 79`. It takes seconds.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 294 §7 (`D-PROXY-1..4`, unblocks 323 M2);
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1.
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 S2b3: migration 14, the 12-site ripple and E2's 16 witnesses (≈161).
  2. Then S2b4–S2b7, then S2b8a/b as sub-sprint S2b′.
  3. Then row 273 S2h, row 308 (#996 first) and row 300.
  4. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor codex `gpt-6.2-sol` (179 k tokens). Two judges, Agent `sonnet` (36 k + 62 k tokens). $0 metered. Nothing over ration.
- **Housekeeping:** the mission Go cache is 60 GB (the notice threshold is 40 GB, and it is never cleaned automatically). Keep-markers are on `world-iter539` and `world-iter541`.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
