# World mission dashboard — iteration 514 (2026-12-11)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). **S2d2 has landed** (PR #963, merge `db056597`), which finishes S2d.
  - The messages connector now reads at most 4 MiB of output from its archived `ailang` binary. If the output is larger, it stops the process and returns a typed "output too large" error, with nothing passed through.
  - Every other failure, including a failed command that still printed valid JSON, is a plain "store unavailable" with no diagnostic text. Diagnostics are kept internally for later error classification.
  - Content reads still refuse. Nothing is live until an attended daemon restart.
- **Judge (sonnet):** PASS 76, 0 blocking.
  - It found two places where the code is right but no test would notice it breaking: the default runner going back to unbounded reads, and the overflow no longer stopping the process.
  - The controller reproduced both and wrote a 15-line test that catches them. The checkpoint was already at 249 of its 250-line cap, so amendment **E36** puts that test in S2e2, before any content read can switch on.
- **CI:**
  - PR #963: 4/4 at attempt 1.
  - Dev `db056597`: 4/4 at attempt 1 (run 48731986245) → LANDED.
- **Sprint size:** 1,098 of 1,500 lines. S2e1 is allocated 245, S2e2 142 plus about 16 for E36.
  - If S2e1 lands above 244, the cap decision (raise the cap, or move S2h to S3) comes before S2e2 instead of before S2f.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?**
    - A (recommended) the connector config names the store.
    - B forward the daemon's storage variables.
    - C local-only.
    - Default: S2a–S2g proceed fixture-only; S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **FYI, not a decision yet:** the S2 cap choice (raise the cap or move S2h to S3). The loop will propose it, with a judge, at S2e2 or S2f. Comment on the bookkeeping issue if you want to steer it.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart. Also row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 S2e1, then (if needed) the cap amendment, then S2e2 with E36.
  2. Row 269 Phase 2 split (D-WORLD-141 = C).
  3. Row 300 (PLE stateRoot cache, measure first).
  4. Hygiene rows 266, 297, 298 and 299.
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - executor `codex:gpt-6.2-sol` (95,626 tok);
  - judge Agent `sonnet` (53,603 tok);
  - $0 metered.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
