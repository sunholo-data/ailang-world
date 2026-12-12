# World mission dashboard — iteration 518 (2026-12-12)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). **S2f2 has landed** (PR #972, merge `f58a47d1`), which closes S2f.
  - The three read tools now refuse any argument they do not know. The inbox must be sent exactly right: no trimming, no number-for-string. A message id may not contain spaces.
  - Every bad argument is refused before the messages CLI is ever started.
  - One limit rule now drives both the CLI call and the output: default 20, max 50, safe for huge or fractional numbers.
  - The "no such message" check now uses the exact id the CLI was given, so absent and foreign stay indistinguishable (E39).
  - Content reads still refuse. Nothing is live until an attended daemon restart.
- **Judge (sonnet):** PASS 87, 0 blocking, about 75 of its own mutation checks. Production was correct on every input it tried.
  - Its survivors are missing test rows: empty strings, non-ASCII spaces, limit boundaries. Amendment **E40** puts them in S2g1, because this step used exactly its 250-line cap.
- **Sprint size:** 250 lines this step (cap 250), sprint 1,988 of 2,470. At allocation the remaining steps reach 2,641, so a judged cap amendment is due before S2g2 if S2g1 goes over 235 lines, and before S2h either way.
- **CI:** PR #972 attempt 1 was 3/4 on known flake row 265 (`TestCommitInvocationReceiptIdentity`, untouched package, green locally at base and head), then 4/4 on re-run. Dev `f58a47d1` 4/4 at attempt 1 → LANDED. Local whole `go test ./...` 10,063 PASS / 0 fail.
- **Fleet replies:** three harness tickets resolved by the fleet. Row 263 is closed (D-FLEET-45 = B, no change).
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?**
    - A (recommended) the connector config names the store.
    - B forward the daemon's storage variables.
    - C local-only.
    - Default: S2a–S2g proceed fixture-only; S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart. Also row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 S2g1: shared named-call authorization checked directly while the public refusal still stands, plus E40's rows.
  2. Then S2g2 (cap amendment first if S2g1 > 235), then S2h after D-WORLD-148.
  3. Row 269 Phase 2 split (D-WORLD-141 = C).
  4. Row 300 (PLE stateRoot cache, measure first).
  5. Hygiene rows 265/266 (race flakes), 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `codex:gpt-6.2-sol` (117,286 tok); judge Agent `sonnet` (108,243 tok); $0 metered. Harness share over the last 20 iterations: 0/20.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
