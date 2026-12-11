# World mission dashboard — iteration 516 (2026-12-11)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). **S2e2 has landed** (PR #968, merge `a4c5a895`), so S2e is complete.
  - A message the connector returns now carries only a fixed set of fields. Sender is shown as "claimed", and the payload size is a byte count. Nothing else from the store record passes through.
  - Title and body come back wrapped as `{"untrusted_text": …}`, so an agent sees them as untrusted data rather than instructions. Every field has configured secrets redacted.
  - A new test proves the real runner stops a child that floods output and then hangs, inside 5 seconds.
  - Content reads still refuse. Nothing is live until an attended daemon restart.
- **Sprint cap:** S2e2 came in at 188 lines and took the sprint to 1,505, crossing its 1,500 cap. Amendment **E38**, which the judge reviewed, re-baselines the cap to **2,470**. The other option, moving S2h to S3, was rejected because it cannot undo a crossing that has already happened. The 250-line cap per step is unchanged. The judge expects at least one more cap amendment before S2 ends.
- **Judge (sonnet):** PASS 90, 0 blocking, 24 valid mutation checks, all caught. The loop re-ran the two overflow mutants and one redaction mutant itself.
- **CI:**
  - PR #968: attempt 1 was 3/4, failing on the known flake `TestOperatorWorktreeWindow` in an untouched package. It passed 3/3 locally at base and head, and the re-run went 4/4.
  - Dev `a4c5a895`: 4/4 at attempt 2 (run 48815003256) → LANDED. Attempt 1 hit two recorded flakes in untouched packages (row 299 and `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`); both pass locally at base and head.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?**
    - A (recommended) the connector config names the store.
    - B forward the daemon's storage variables.
    - C local-only.
    - Default: S2a–S2g proceed fixture-only; S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart. Also row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 S2f1: the E37 miss classifier past the Observatory preamble, miss fixtures and the payload byte cap, with judge NB3 (invalid UTF-8 byte count).
  2. Then S2f2, S2g1 and S2g2.
  3. Row 269 Phase 2 split (D-WORLD-141 = C).
  4. Row 300 (PLE stateRoot cache, measure first).
  5. Hygiene rows 266, 297, 298 and 299.
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - executor `codex:gpt-6.2-sol` (104,514 tok);
  - judge Agent `sonnet` (65,773 tok);
  - $0 metered. Harness share over the last 20 iterations: 0/20.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
