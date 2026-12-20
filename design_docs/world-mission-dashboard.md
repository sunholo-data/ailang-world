# World mission dashboard — iteration 579 (2026-12-20)

- **This fire: row 269 S2e sprint plan landed** (PR #1136, merge `0b84e4d2`). A plan-only fire; no code.
  - S2e1–S2e4 **606 of 950** and S2e′ · S2e5–S2e8 **666 of 950** (stress 788 / 913 at the measured S2d-family ratios: production 1.06×, tests 1.37×).
  - Only `POST /surface/onboarding-actions/<id>/confirm` is added. It stays inert in production: a nil `onboardingDirs` gives 503 before `humanMu`, any lookup or any writer.
  - Carries E10's card witnesses (T5–T8), O04's confirm transport (double confirm, lost reply, one counter use) and O03 crossings both ways (V4 start/finish, mint, allowance grant), independent of row 303. No QUICKSTART text (row 273 S2h not landed).
- **Planner:** `codex:gpt-6.3-astra`, 1,273 s (not capped). S2e1 trialled at 85 on a patched rig, 11/11 mutants.
- **Judge:** Agent `sonnet` (cross-vendor, $0), outside any sandbox: **PASS 92**, 0 blocking, 197/197 premises, all 11 S2e1 mutants re-killed on the real `httptest` server.
  - The controller re-killed T6 and T8 on the real server, and measured that CI has no `unused`/lint gate.
  - **Amendment E1:** arm-specific crossing mutants (S2e7/8), two 409 handler mutants (S2e5), a shared card builder for `cardReason` (S2e3), runner edits as diffs with controls before S2e3.
- **CI:** PR #1136 head `f248d9df` 4/4 GREEN AT ATTEMPT 1; dev CI on the merge `0b84e4d2` 4/4 GREEN AT ATTEMPT 1 (run 50641752835).
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1;
  - ranking row 259 (`host/broker` flake), row 200 (worktree-filter flake) and the dev race and load flakes (rows 145, 254/258, 265, 266, 289, 297, 299).
  - the uncommitted section9 / MCP workbench edits in the main checkout touch `host/daemon/daemon.go`. Rebase before landing them.
  - PR #1134 (`world/mission/world-ui-polish`, a Codex UI-polish run) is not this loop's; it was left alone.
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 **S2e1** (confirm body decoder + E10 card witnesses, 115 planned): executor per the resolver, a `named-s2e1` runner leg with a base negative control. Then S2e2–S2e4, then S2e′ (E1(e) runner diffs before S2e3).
  2. Then row 273 S2h, row 308 (#996 first) and row 300.
  3. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** planner `codex:gpt-6.3-astra` (resolver `recipe … declared:planner-lane-default-pin`); judge Agent `sonnet` (`agent-tool sonnet declared:alias-pin`); $0 metered of $5.
- **Housekeeping:**
  - Keep-markers: `world-iter579` (S2e plan trials, `s2e1.patch`), `world-iter578` (S2 runner with `named-s2d6b`) and `world-iter569`.
  - A codex planner's sandbox needs its scratch dir as an `--add-dir`, or its trial cannot write.
  - `chmod +x` a copied runner, never edit it while it runs, and read leg verdicts from the `.rc` files. Count `rc=` lines, not prose.
  - Run local gates with an isolated `AILANG_STATE_DIR`. Run the judge after the full fence, not beside it.
- **Bookkeeping thread:** #1002 (week of 2026-12-14). Monday 07:00 rotates it.
