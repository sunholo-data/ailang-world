# World mission dashboard — iteration 537 (2026-12-15)

- **This fire:** row 269 Phase 2a **S2a′1 landed** (PR #1016, merge `4de0cf41`). Before it acts on a confirmed onboarding action, a runner can now recheck it. The recheck refuses:
  - an expired action
  - an approver revoked since confirmation
  - a passkey counter the confirmation never recorded
  - a non-passkey format
  - a different or invalid frozen action

  Assertions signed for operator, mint or verb messages are refused by the onboarding judge, and the reverse also holds. All 20 signed fields are bound.
  - 221 lines against S2a′'s 250 cap (4 under the 225 split point). **Phase 2a's pure law is complete.**
- **Judge:** Sonnet via the Agent tool, in its own slot. It is a different vendor from the codex `gpt-6.2-sol` executor. One round: **PASS 92, 0 blocking**.
  - Every planned mutant was killed. Two real test gaps remain:
    - The recheck's approver clock is not pinned.
    - The proof's credential-ID copy is not witnessed.
  - Neither causes a wrong decision in the shipped code. The controller reproduced both and checked the proposed rows both ways. Amendment E17 binds them to S2b's first checkpoint.
- **CI:** PR #1016 4/4 green at attempt 1; dev CI on merge `4de0cf41` 4/4 green at attempt 1.
- **Row 309 closed:** the fleet fixed the iteration-state prune (ailang #2758, `742e731f`): a `.mission-keep` marker now protects a live plan's scratch. `world-iter536` and `world-iter537` are marked.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148 — which messages store should the connector read?**
    - A (recommended): the connector config names the store.
    - B: forward the daemon's storage variables.
    - C: local-only.
    - Default: S2h and live named-read grants wait.
  - **D-WORLD-146 (row 151, after four blocked rounds):**
    - A (recommended): split the S4 write path out.
    - B: revise once more.
    - C: plan S1 now.
    - Default: parked.
- **Attended, yours:**
  - Rows 273 S1/S2 go live only with an attended daemon restart (E42(f) stderr check at the first live grant).
  - Row 291 D2.
  - The credentials v12 one-way upgrade.
  - Row 290 PLE follow-ups.
  - Row 145.
  - Row 150 A1.
- **Next loop work:**
  1. Plan row 269 S2b: store, credentials migration 14, sibling tables, admission/dedupe/cap/expiry and the transition law. About 1,230 lines, plus E17's two rows.
  2. Row 273 S2h, after D-WORLD-148.
  3. Row 269 Phase 2b activation design.
  4. Row 308 (sweep batch; #996 first), row 300 (measure first), and hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - Executor codex `gpt-6.2-sol` (125 k tok).
  - Judge Agent `sonnet` (70 k tok).
  - Metered $0. Nothing over ration. Harness share 0/20.
- **Housekeeping:**
  - The mission Go cache is 55 GB (notice threshold 40 GB; never auto-cleaned).
  - Row 289's verifygate flake recurred once under load in the `all` leg.
- **Bookkeeping thread:** #1002 (week of 2026-12-14); predecessor #845 closed.
