# World mission dashboard — iteration 574 (2026-12-20)

- **This fire: row 269 S2d3b landed** (PR #1121, merge `d2fa7885`). S2d3 is complete, and S2d stands at 673 of 1,000.
  - Re-estimated at 1.74× (≈145), it routed whole and landed at 113 lines.
  - It adds the onboarding draft store write after the unchanged off switch, and deletes the interim `501 NotWired` arm (E5(a)). It ends in exactly one `wr.RequestOnboardingDraft(`, with the kind's trusted destination, followed by the 200 status projection.
  - It adds the `draft` child: each kind gets its own temp dir, the stored row is read back read-only, and V4's tables are checked unchanged.
  - Production still refuses every kind with 503, because `New` never sets `onboardingDirs`.
- **Executor:** `claude:claude-sonnet-5-5` (codex over its daily ration), 440 s, 17 turns. The fence was 14/14 rc 0 at the first pass.
- **Runner:** re-pinned to `a18801ea`, with three new checks: `named-s2d3b`, an exactly-one-call check, and `build-pair` covering the new file. Each base control fired (rc 3).
  - Two instrument defects were found and fixed. `daemon-hunk` is now anchored to `fdf35317`, and the probe prefix is the exported `ZzProbe`.
  - Two commit-fence reds were load flakes that are also red on the base (`TestDecidePageScript`, and row 289's `TestMissionConfigDefaultFlowIntegration`).
- **Judge:** `pi:openrouter/minimax/minimax-m3`, cross-vendor, $0.40: **PASS 100**, 0 blocking. It killed all 12 mutants, but on a recorder-patched rig, because pi denies `bind()`. Its raw log matches its summary.
  - The controller re-killed P4, O1, O6 and P1 on the real `httptest` rig. It ruled X8 (the raw store path) equivalent, since `New` already canonicalizes the path.
  - **Amendment E6** binds S2d4.
- **CI:** PR #1121 was 4/4 green at attempt 1, on both `fd9bc829` and the head `52535aa7`. Dev CI on the merge `d2fa7885` was 4/4 green at attempt 1 (run 50579804966).
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1;
  - ranking row 259 (`host/broker` flake), row 200 (worktree-filter flake) and the dev race and load flakes (rows 145, 265, 266, 289, 297, 299);
  - the uncommitted section9 / MCP workbench edits in the main checkout touch `host/daemon/daemon.go`, and S2d3a changed that file. Rebase before landing them.
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 **S2d4**: family, path and body over HTTP, and O04 transport. Re-estimate at 1.74×; apply E6(a)–(b); add a `named-s2d4` leg with a base control.
  2. Then S2d5, S2d6, S2d′ and S2e; then row 273 S2h, row 308 (#996 first) and row 300.
  3. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `claude:claude-sonnet-5-5` (resolver `recipe … declared:provider-pin`, codex over ration); judge `pi:openrouter/minimax/minimax-m3` (`reroute … generator-equals-judge`); $0.40 metered of $5.
- **Housekeeping:**
  - Keep-markers: `world-iter574` (S2 runner, now with the S2d3b legs) and `world-iter569` (plan trials).
  - Invoke the runner with `bash`, and never edit it while it runs. Copy `run-scratch/probe/` with it, and read leg verdicts from the `.rc` files.
  - Run local gates with an isolated `AILANG_STATE_DIR`. Don't run the judge's mutation sweep beside the full fence.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
