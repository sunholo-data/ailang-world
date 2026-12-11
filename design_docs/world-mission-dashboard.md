# World mission dashboard — iteration 517 (2026-12-11)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). **S2f1 has landed** (PR #970, merge `e988b115`).
  - When the messages CLI reports "no such message" for a read, the connector now returns exactly the same refusal it gives for a message in someone else's inbox. An agent can no longer tell "absent" from "not yours".
  - That holds even when the CLI prints its Observatory warning lines first. Only the four exact miss messages rc.5 can print are accepted. Any other failure stays a plain "store unavailable" with no CLI text attached.
  - A read whose body is over 64 KiB is refused, after the inbox check. Lists are unchanged.
  - Content reads still refuse. Nothing is live until an attended daemon restart.
- **Judge (sonnet):** PASS 82, 0 blocking, 42 of its own mutation checks. Production was correct on every input it tried.
  - Its survivors are missing test rows, not bugs.
  - One real latent issue: a padded message id is compared untrimmed. That would make absent and foreign distinguishable again once reads go live. My directive's wording caused it.
  - Amendment **E39** fixes both in S2f2, the step that already owns id validation.
- **Sprint size:** 233 lines this step (cap 250), sprint 1,738 of 2,470. At allocation the remaining steps reach 2,539, so another judged cap amendment is due before S2h.
- **CI:** PR #970 4/4 at attempt 1; dev `e988b115` 4/4 at attempt 1 (run 48851173374) → LANDED. Local whole `go test ./...` 10,022 PASS / 0 fail.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?**
    - A (recommended) the connector config names the store.
    - B forward the daemon's storage variables.
    - C local-only.
    - Default: S2a–S2g proceed fixture-only; S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart. Also row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 S2f2: effective read id/inbox validation, limit conversion, exact argv witnesses, plus E39 (one id for argv and classifier, per-arm rows).
  2. Then S2g1 and S2g2; cap amendment before S2h.
  3. Row 269 Phase 2 split (D-WORLD-141 = C).
  4. Row 300 (PLE stateRoot cache, measure first).
  5. Hygiene rows 266, 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - executor `codex:gpt-6.2-sol` (97,681 tok);
  - judge Agent `sonnet` (87,063 tok);
  - $0 metered. Harness share over the last 20 iterations: 0/20.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
