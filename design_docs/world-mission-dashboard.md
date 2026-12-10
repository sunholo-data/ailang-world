# World mission dashboard — iteration 511 (2026-12-10)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). **S2c1 landed** (PR #956, merge `49e31657`).
  - A messages draft now needs a grant that names its inbox: `connector:<connector>:inbox-draft:<inbox>`. The old whole-tool `send_message` grant, the broad `read` grant, another connector's grant and padded or wildcard names all refuse with a typed `MessagesScopeRefused`.
  - The checks run in the law's order (arguments, inbox, grant, budget, size). The grant check and the budget debit happen under one lock. The host `from` stamp is applied only after a draft is authorized.
  - Reads are unchanged, and content reads are still refused. Nothing is live until an attended daemon restart.
- **Judges (sonnet):** round 1 FAIL 68. Its one blocking finding was a hard-coded connector-name prefix that survived the suite, because every test connector had the production name. The controller added a renamed-connector row. Round 2 PASS 80, 0 blocking. Three small witnesses (concurrency, first-colon projection, whole-map checks) move to S2c2 as amendment E32.
- **CI:** PR #956 4/4 at attempt 1; dev `49e31657` 4/4 at attempt 2 (row-259 flake at attempt 1, rerun green).
- **Inbox:** two PLE-harness perf notes. Binary reads (#954) and the docparse flags (#947) had already shipped. Their stateRoot stat-cache request is filed as **row 300** (to be measured before routing).
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?**
    - A (recommended) the connector config names the store.
    - B forward the daemon's storage variables.
    - C local-only.
    - Default: S2a–S2g proceed fixture-only; S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart. Also row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 S2c2 executor (named read-scope staging plus the E32(b) witnesses), then S2d…S2g.
  2. Row 269 Phase 2 split (D-WORLD-141 = C).
  3. Row 300 (PLE stateRoot cache, measure first).
  4. Rows 297, 298 and 299 (hygiene).
- **Sprint size:** S2 is at 454 of 1,500 lines, projected about 1,472.
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - executor `codex:gpt-6.2-sol` (133,282 tok);
  - judges Agent `sonnet` (96,063 + 52,546 tok);
  - $0 metered.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
