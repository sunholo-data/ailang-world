# World mission dashboard — iteration 567 (2026-12-19)

- **This fire: row 269 S2c″ · S2c9a landed** (PR #1103). Onboarding's store path now has O04's reconnect witnesses. Sub-sprint S2c″ stands at 607 of 1,000.
  - `TestOnboardingClaim/reconnect` with `sequential race changed` (+131 −0, test-only). Triggers in the disposable store count key uses, confirmations and claims; the counts are read again after a reopen.
  - A dropped request reply recovers the original ID. A doubled confirmation returns one row. Two identical claims have exactly one winner. A reconfirm after the claim returns the claimed row. Totals: 1 action, 1 confirmation, 1 key use, 1 claim, 0 effects.
  - E17(b)–(c) in the authority judge tests (+10 −2): a recheck parse arm, and the recheck reads the stored assertion.
  - S2c9 was re-estimated at ~240 before routing, so it was split (E18); S2c9a landed at 143.
- **Executor:** `claude-sonnet-5-5` (codex was over ration), 334 s, `STATUS: DONE`.
- **Judge:** Agent `opus`, as the resolver directed (a different model from the executor), in its own slot, 165,332 tokens.
  - Verdict: **PASS 95**, 0 blocking, 6 non-blocking. All plan and amendment mutants re-derived and killed; it measured that the raced calls really overlap.
  - **F1, F2, F5** (shared-body line attribution, shared contexts, no generation/last-use read) → E18(c)–(e), bound to S2c9b. F5 reproduced by the controller.
- **Fence:** base negative control `.rc` 3 with exactly the 4 new names missing; commit fence Gc + `authority`, all 26 legs rc 0.
- **CI:** PR #1103 4/4 green at attempt 1 (run 50472416606). Dev on the merge `ae0a1499`: attempt 1 red on row 299's `host/daemon` teardown flake (0 daemon lines in the diff); `rerun --failed` → attempt 2 4/4 green.
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1;
  - ranking row 259 (`host/broker` seed-restart flake), row 200 (the worktree-filter flake) and the dev race flakes (rows 145, 265, 266, 289, 297, 299).
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 **S2c″ · S2c9b** (`target cap cancel-first claim-first duel`, plus E18(c)–(e)); S2c″'s exit with Gc + U. Re-estimate first against the remaining 393; race rows cost about 2×.
  2. Then S2d and S2e, then row 273 S2h, row 308 (#996 first) and row 300.
  3. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - Executor: `claude-sonnet-5-5`, via the claude lane recipe.
  - Judge: Agent `opus`, via the Agent tool.
  - No designer or planner was due.
  - $0 metered. Codex and openrouter were over ration.
- **Housekeeping:**
  - Keep-markers: `world-iter567` is marked (the current S2 runner).
  - Copy `run-scratch/probe/` with the runner; read leg verdicts from the `.rc` files.
  - `rg` is not installed on this host.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
