# World mission dashboard — iteration 531 (2026-12-14)

- **This fire:** row 269 Phase 2a **S2a3 landed** (PR #999, merge `d0c25185`). The onboarding action can now refuse a malformed request with the law's class: schema, strings, id, kind, intent presence, review and the 128 KiB cap.
  - The proven refusal law picks every class. The Go code only records which checks failed.
  - Control characters are refused in every field. The review text alone may contain line breaks, as the existing operator reviews do.
  - A third golden pins a preset whose optional fields are all zero (amendment E9).
  - 194 lines against a 250 cap. S2a is at 636 of 1,500.
- **Judge:** MiniMax M3 via pi, in its own slot (a different vendor from the executor). One round: **PASS 98, 0 blocking.**
  - It re-ran 10 gates and 24 mutants it derived itself. Every mutant that is not equivalent was killed.
  - It checked one amendment (E9(c)) outside the real test; the controller then ran it through the test, and it holds.
  - One forward note becomes amendment E10: the "early return" mutant can't be told apart yet, and S2a4a must kill it.
- **How it got there:** a Sonnet executor via claude-sub, one run (269 s), $0 metered; codex is over ration. Judge $0.64 metered. 17 controller test legs were green at the head.
- **CI:** PR #999 attempt 1 was red only on row 266's known race-job flake (instance 22, a package this change doesn't touch); attempt 2 was 4/4 green. Dev on the merge: 4/4 green at attempt 2 (attempt 1's race-job red was three known timing tests in untouched packages; same tree as the green PR head).
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?** A (recommended): the connector config names the store · B: forward the daemon's storage variables · C: local-only · default: S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151, after four blocked rounds): A (recommended): split the S4 write path out · B: revise once more · C: plan S1 now · default: parked.
- **Attended, yours:**
  - Rows 273 S1/S2 go live only with an attended daemon restart (E42(f) stderr check at the first live grant).
  - Row 291 D2.
  - The credentials v12 one-way upgrade.
  - Row 290 PLE follow-ups.
  - Row 145.
  - Row 150 A1.
- **Next loop work:**
  1. Row 269 S2a4a executor run (binding, paths and artifact checks with their rows, about 95 lines, plus E2's `/` row and E10(a)).
  2. S2a4b–S2a8, then the S2b plan.
  3. Row 273 S2h, after D-WORLD-148.
  4. Row 269 Phase 2b activation design.
  5. Row 300 (measure first); hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `claude:claude-sonnet-5-5` (1.15 M tok, mostly cache reads); judge `pi:openrouter/minimax/minimax-m3` (8.94 M tok, $0.64); metered $0.64. Over ration: codex. Harness share 0/20.
- **Housekeeping:** the mission Go cache is 48 GB (notice threshold 40 GB; never auto-cleaned). CLAUDE.md still names v0.64.1; the gate pin is v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07); it rotates after 07:00 today.
