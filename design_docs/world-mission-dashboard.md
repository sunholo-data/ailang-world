# World mission dashboard — iteration 515 (2026-12-11)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). **S2e1 has landed** (PR #965, merge `0ea60a90`).
  - The messages connector now checks every row it reads. A row counts only if its `to_inbox` field is exactly the granted inbox: no case folding, no trimmed spaces, no look-alike keys.
  - Reading a message from another inbox returns a typed "not in granted inbox" refusal. A list quietly drops other inboxes' rows, counts them, and keeps the order.
  - Content reads still refuse. Nothing is live until an attended daemon restart.
- **Real output checked:** the loop read the real `ailang messages` output shape (pinned rc.5, the shared store, read-only, keys and types only, no message text kept). The fixtures now match that shape.
  - One finding for later: a real "no such message" error comes after six lines of Observatory disk-size warnings. Amendment **E37** makes the S2f error classifier look past them, so a missing message and another inbox's message stay indistinguishable.
- **Judge (sonnet):** PASS 93, 0 blocking, 34 mutation checks. The loop re-ran four of them itself.
- **CI:**
  - PR #965: 4/4 at attempt 1.
  - Dev `0ea60a90`: 4/4 at attempt 1 (run 48770710808) → LANDED.
- **Sprint size:** 1,317 of 1,500 lines. S2e2 is allocated 142 plus about 16 for E36, which brings the total to about 1,475.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?**
    - A (recommended) the connector config names the store.
    - B forward the daemon's storage variables.
    - C local-only.
    - Default: S2a–S2g proceed fixture-only; S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **FYI, not a decision yet:** the S2 cap choice (raise the cap, or move S2h to S3). The loop will propose it, with a judge, after S2e2 and before S2f. Comment on the bookkeeping issue if you want to steer it.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart. Also row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 S2e2 (allowlist, wrapping, redaction, E36 overflow witness), then the cap amendment, then S2f1 with E37.
  2. Row 269 Phase 2 split (D-WORLD-141 = C).
  3. Row 300 (PLE stateRoot cache, measure first).
  4. Hygiene rows 266, 297, 298 and 299.
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - executor `codex:gpt-6.2-sol` (110,868 tok);
  - judge Agent `sonnet` (48,436 + 74,085 tok, one resume);
  - $0 metered.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
