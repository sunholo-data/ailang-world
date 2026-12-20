# World mission dashboard — iteration 573 (2026-12-20)

- **This fire: row 269 S2d3a landed** (PR #1119, merge `52e96b9d`).
  - At its 1.74× re-estimate S2d3 was over the cap (≈262 > 250), so the pre-declared split routed. S2d3a ran whole (≈160).
  - It wires the onboarding route family into `Handler()`: POST-only dispatch, decode 400, and a production-off switch. Production refuses every kind with `503 OnboardingDisabled`, because `New` never sets `onboardingDirs`.
  - It also lands E4(b): exact reasons for every refusal class. A new `off` child proves the switch leaves nothing behind.
  - Size: 139 lines, `daemon.go` +4/−1. S2d stands at 560 of 1,000.
- **Executor:** `claude:claude-sonnet-5-5` (codex over its daily ration), 200 s. Every mutant killed except 4, which S2d4 owns.
- **Runner:** re-pinned to `96656126`, with three new checks: `named-s2d3a`, `daemon-hunk`, and route-literal / no-production-switch. Each base control fired and named exactly the missing piece. The fence and all 43 commit-fence legs were rc 0 outside the sandbox.
- **Judge:** `pi:openrouter/minimax/minimax-m3`, cross-vendor, $0.75: **PASS 97**, 0 blocking. Of 21 mutants, 16 were killed; 1 survivor is equivalent and 4 are owned by S2d4/S2d5. Its raw log matches its summary. The controller re-killed P2, P3 and O5 on the real rig and refuted its "P2 unmeasurable" note. **Amendment E5** binds S2d3b.
- **CI:** PR #1119 was 4/4 green at attempt 1, on both `452128b5` and the head `6756c9ad`. Dev on the merge was 4/4 green at attempt 1. No flakes this fire.
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1;
  - ranking row 259 (`host/broker` flake), row 200 (worktree-filter flake) and the dev race flakes (rows 145, 265, 266, 289, 297, 299);
  - the uncommitted section9 / MCP workbench edits in the main checkout touch `host/daemon/daemon.go`, which this PR also changed by two lines. Rebase before landing them.
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 **S2d3b**: store write and the `draft` child. Re-estimate at 1.74×; apply E5(a)–(c); runner edits 5 and 6; add a `named-s2d3b` leg with a base control.
  2. Then S2d4, S2d5, S2d6, S2d′ and S2e; then row 273 S2h, row 308 (#996 first) and row 300.
  3. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `claude:claude-sonnet-5-5` (resolver `recipe … declared:provider-pin`, codex over ration); judge `pi:openrouter/minimax/minimax-m3` (`reroute … generator-equals-judge`); $0.75 metered of $5.
- **Housekeeping:**
  - Keep-markers: `world-iter573` (S2 runner, now with the S2d3a legs) and `world-iter569` (plan trials).
  - Invoke the runner with `bash`. Copy `run-scratch/probe/` with it, and read leg verdicts from the `.rc` files.
  - Run local gates with an isolated `AILANG_STATE_DIR`. Don't run the judge's mutation sweep beside the full fence.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
