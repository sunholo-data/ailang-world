# World mission dashboard — iteration 522 (2026-12-12)

- **This fire:** row 269 Phase 2a **S1 sprint plan landed** (PR #980, merge `5b8996fe`): `design_docs/planned/w-ui-profile-propose-and-presets-s1-sprint-plan.md`.
  - S1 adds `profile preview`, a terminal command that prints the exact profile bytes `profile init` would write. It runs no program and writes no file. S3 will reuse its generator for the browser proposal card.
  - It has four checkpoints of ≤250 lines each, about 932 lines in total, under a 1,000 cap. The design said 350–500; the planner's full scratch trial measured 813.
  - Preview and init share one extracted seam, so the two cannot drift apart. A test runs the new QUICKSTART line verbatim.
- **How it got there:** codex was over ration, so Opus planned it. The Sonnet judge gave PASS 80 with 0 blocking, but found nine untested branches; the controller reproduced two. They became witness rows E1–E10. A fresh Sonnet judge then confirmed every new row kills its mutant: PASS 90, 0 blocking.
- **CI:** PR #980 was 3/4 at attempt 1. The race leg hit its 15-minute timeout on a slow runner; the PR is docs only. It went 4/4 at attempt 2. Dev `5b8996fe`: 4/4 at attempt 1 → LANDED.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?** A (recommended) the connector config names the store · B forward the daemon's storage variables · C local-only · default: S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart (E42(f) stderr check at the first live grant). Also row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1.
- **Next loop work:**
  1. Row 269 S1a executor run (law floor), then S1b, S1c, S1d.
  2. Row 273 S2h after D-WORLD-148.
  3. Row 269 Phase 2b activation design (try a live load first; size from a trial).
  4. Row 300 (measure first); hygiene rows 303, 265/266, 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** planner Agent `opus` (246,035 tok); judges Agent `sonnet` (94,434 + 52,530 tok); $0 metered. Harness share 0/20.
- **Stale pin note:** CLAUDE.md still names v0.64.1; the gate pin is v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
