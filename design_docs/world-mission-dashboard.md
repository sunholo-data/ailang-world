# World mission dashboard — iteration 519 (2026-12-12)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). **S2g1 has landed** (PR #974, merge `bf4140d6`), the first half of S2g.
  - One shared permission check now serves both drafts and named inbox reads: one lock, one refusal rule, one budget debit.
  - The read checks (allowed keys, inbox, message id) are written once and shared by the permission check and the CLI call builder.
  - A new test drives the permission check directly for both read tools and checks the whole budget map on every row, including which refusal wins when several apply.
  - E40's missing test rows are in: empty strings, non-ASCII spaces in ids, limit boundaries, one more "no such message" near miss.
  - Content reads still refuse at the front door, and nothing is live until S2g2 and an attended daemon restart.
- **Judge (sonnet):** PASS 93, 0 blocking, 42 of its own mutation checks. One survivor: the CLI builder's id-before-inbox order is not pinned (production unchanged from before). Amendment **E41** adds that row to S2g2, plus making the new test rows reusable through the real gateway.
- **Sprint size:** 222 lines this step (cap 250, under the 235 trigger), sprint 2,210 of 2,470. S2g2 (247) reaches 2,457; S2h would reach 2,642, so a judged cap amendment comes before S2h.
- **CI:** dev arrived red on row 266's race flake (docs-only record merge), green on re-run. PR #974 4/4 at attempt 1. Dev `bf4140d6` 3/4 at attempt 1 on known flake row 247/258 (`TestMarketingCaptureFakeChromeSixShots`, untouched package, passes locally), 4/4 on re-run → LANDED. Local whole `go test ./...` 10,140 PASS / 0 fail.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?**
    - A (recommended) the connector config names the store.
    - B forward the daemon's storage variables.
    - C local-only.
    - Default: S2a–S2g proceed fixture-only; S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart. Also row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 S2g2: lift the content refusal, switch projection and gateway dispatch together, plus E41's rows.
  2. Judged cap amendment, then S2h after D-WORLD-148.
  3. Row 269 Phase 2 split (D-WORLD-141 = C).
  4. Row 300 (PLE stateRoot cache, measure first).
  5. Hygiene rows 265/266 (race flakes), 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `codex:gpt-6.2-sol` (100,262 tok); judge Agent `sonnet` (69,687 tok); $0 metered. Harness share over the last 20 iterations: 0/20.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
