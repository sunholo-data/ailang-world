# World mission dashboard — iteration 476 (2026-12-03)

- **This fire:** **row 243 V4 S15 LANDED** (PR #806, merge `46ddcf38`). These were judge-475's carries, and this is the last carry sprint for row 243. Judge **PASS 90** at round 1, 0 blocking.
  - **Chrome version check:** `marketing_capture.py chrome-version` now gives Chrome a private `CFFIXED_USER_HOME`, like the shots do. Real Chrome measured: `--version` writes nothing to any Library even without it, so this makes the rule uniform rather than fixing a leak.
  - **Herdr read-back:** a new row drives a real store read conflict, so passing `nil` instead of the read error now fails a test.
  - **Shot profile:** a symlinked-TMPDIR row now catches a dropped `.resolve()`.
  - **Docs:** the S14 plan now cites design §4.4/S12 for the single observation.
- **Row 243 is done for the loop:** V4's planned sprints S1–S12 landed at iteration 473, and S13–S15 closed the judges' notes. From now on a judge's non-blocking notes are logged, not turned into sprints (D-WORLD-109 (2)). Your attended live herdr run and the no-terminal exit episode are still yours.
- **CI:** PR CI 3/3 at attempt 1; merge CI 3/3 green at attempt 1 (run 47029239562) → LANDED.
- **DECISIONS FOR MARK:** none open (0 OPEN rows of 127).
- **Next loop work:** **row 287** `w-real-binary-tests-in-ci`. It is tagged for the loop and needs no design, and it fixes the 25 se-tools test reds every sprint carries. After it come 269 Phase 2, 272 and 273. Comment on #752 to change the order. Row 274 stays with your attended session (PR #801 left alone).
- **New row 289:** the `host/verifygate` default-flow test fails under local load against a fixed 10 s deadline (base and stage alike). It is a hygiene row under rule (d).
- **Bar:** 1.0 clauses 1–7 MET; no UNMET clause.
- **Routing this fire (undegraded):**
  - Planner: codex gpt-6.2-sol, one round (205k tokens).
  - Executor: codex, 56k tokens, first attempt.
  - Judge: Agent sonnet, 47k tokens. Cross-vendor. Metered spend: $0.00.
- **Bookkeeping thread:** #752 (week of 2026-11-30).
