# World mission dashboard — iteration 475 (2026-12-03)

- **This fire:** **row 243 V4 S14 LANDED** (PR #804, merge `34bcddfa`): judge-474's carries. Judge **PASS 88** at round 1, 0 blocking.
  - **Ticket check:** every clause of the herdr ticket stat check now has its own failing row: size, mode, file kind, link count and owner. Before, only the owner was tested, and dropping the size check passed every test.
  - **Launch read-back:** the post-dispatch decision moved verbatim into a small classifier. A NoSpawn launch that is still reserved, or an unknown phase, now has a row that reports "uncertain". The judge's two "equivalent" mutants now die.
  - **Chrome:** `scripts/marketing_capture.py` shots now give Chrome a private `CFFIXED_USER_HOME` and keep HOME, so marketing captures stop writing Crashpad and RLZ files into your real `~/Library`. Real Chrome A/B: base leaked 3/3, stage 0/3, all six pages rendered.
  - **Cut:** N3 (a poll before "pending confirmation"); the design specifies one read-only observation.
  - **Not yet:** `marketing_capture.py chrome-version` still launches Chrome without the override. Your attended live herdr run under D-WORLD-119 = A is still yours.
- **CI:** PR CI 3/3 at attempt 1; merge CI 3/3 green at attempt 1 (run 46999197407) → LANDED.
- **DECISIONS FOR MARK:** none open (0 OPEN rows of 127).
- **Next loop work:** **row 243 V4 S15**, judge-475's small carries. Row 274 stays with your attended session (PR #801 left alone).
- **Bar:** 1.0 clauses 1–7 MET; no UNMET clause.
- **Routing this fire (undegraded):**
  - Planner: codex gpt-6.2-sol, one round (336k tokens).
  - Executor: codex, 35k + 48k tokens. The first run stopped correctly because I put its slot on a branch.
  - Judge: Agent sonnet, 62k tokens. Cross-vendor. Metered spend: $0.00.
- **Process notes:**
  - The planner's paired gate aborts on any unexpected red at BASE, even with zero new reds, so three legs had to be re-run by hand.
- **Bookkeeping thread:** #752 (week of 2026-11-30).
