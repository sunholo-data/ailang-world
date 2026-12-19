# World mission dashboard — iteration 571 (2026-12-19)

- **This fire: row 269 S2d2a landed** (PR #1114, merge `1a8e09b4`).
  - S2d2 was split at its 1.74× re-estimate (≈250 > 225) into the pre-declared S2d2a and S2d2b.
  - S2d2a adds `preset-create` draft input to `decodeOnboardingDraft`:
    - nine closed keys;
    - the name is capped at `verbs.MaxPresetName`;
    - no server-side remote default;
    - the target is `<name>.json`.
  - It also lands amendment E2: the zero draft on every error (asserted by `obRefused`), and 64/65-character projects.
  - Nothing calls the decoder yet.
  - Size: 95 lines. S2d stands at 277 of 1,000.
- **Executor:** codex `gpt-6.2-sol`, 439 s. The plan mutants M7–M18 were all killed (15/15). The E2(a) mutant survives the base `obRefused`, so the new assertion earns its place.
- **Runner:** re-pinned to `f5487feb`, with a new `named-s2d2a` leg. Its base control fired (rc 3, `preset-create` only). The fence and all 27 commit-fence legs were rc 0 outside the sandbox.
- **Judge:** Agent `sonnet`: **PASS 95**, 0 blocking. Its log showed its M7 was a compile error that it counted as a kill. I re-ran M7 and it is a real kill (`json :101`). Its two findings are bound to S2d2b as **amendment E3**: a preset NUL case in `model` and a 65-character preset profile. E3(c) adds a compile-status line per mutant to judge directives.
- **CI:** PR #1114 4/4 green at attempt 1 (run 50535900604). Dev on the merge `1a8e09b4`: 2/4 at attempt 1 (row 247 and row 259 flakes; 0 lines in those packages; tree = the green PR head), `rerun --failed` → attempt 2 4/4 green (run 50537953844).
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1;
  - ranking row 259 (`host/broker` seed-restart flake), row 200 (the worktree-filter flake) and the dev race flakes (rows 145, 265, 266, 289, 297, 299).
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 **S2d2b executor**: status projection and refusal map, plus E3(b). Re-estimate at 1.74× (≈138). Add the `named-s2d2b` runner leg with a base control.
  2. Then S2d3–S2d4, S2d′ and S2e; then row 273 S2h, row 308 (#996 first) and row 300.
  3. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor codex `gpt-6.2-sol` (resolver `recipe codex:gpt-6.2-sol declared:provider-pin`); judge Agent `sonnet` (`agent-tool sonnet declared:alias-pin`); $0 metered.
- **Housekeeping:**
  - Keep-markers: `world-iter571` (S2 runner, now with the `named-s2d2a` leg) and `world-iter569` (plan trials).
  - Invoke the runner with `bash` (the copy is not executable). Copy `run-scratch/probe/` with it, and read leg verdicts from the `.rc` files.
  - `rg` is not installed on this host. Don't run the judge's mutation sweep beside the full fence.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
