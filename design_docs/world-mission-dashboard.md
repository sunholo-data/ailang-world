# World mission dashboard — iteration 572 (2026-12-19)

- **This fire: row 269 S2d2b landed** (PR #1116, merge `95affad7`).
  - S2d2b is the second half of S2d2's pre-declared split. It ran whole at its 1.74× re-estimate (≈138).
  - It adds the onboarding status projection (`onboardingStatusFor`) and refusal map (`onboardingError`), and `const onboardingPath`.
  - It also lands amendment E3(b): a preset NUL in `model`, and a 64/65-character preset profile.
  - Nothing calls the new functions yet; S2d3 wires the route.
  - Size: 144 lines. S2d stands at 421 of 1,000.
- **Executor:** codex `gpt-6.2-sol`, 575 s, 19/19 mutants killed.
- **Runner:** re-pinned to `12f55eca`, with a new `named-s2d2b` leg. Its base control fired (rc 3, `projection` and `errors` only). `families()` now covers the S2d legs, which had checked only one of the eight proof families since 570. The fence and all 27 commit-fence legs were rc 0 outside the sandbox.
- **Judge:** Agent `sonnet`: **PASS 96**, 0 blocking. 49 compiled mutants killed; its one compile error was reported as one (E3(c) worked), and its raw log matches its summary. **Amendment E4** binds S2d3: reuse the const, pin exact reason texts, "invalid onboarding draft".
- **CI:** PR #1116 attempt 1 hit row 259's `host/broker` flake (0 lines changed); attempt 2 was 4/4 green. Dev on the merge: attempt 1 hit row 266 and row 254 flakes in the race leg (0 lines changed; tree = the green PR head); attempt 2 4/4 green.
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1;
  - ranking row 259 (`host/broker` seed-restart flake, now also hitting PR CI), row 200 (the worktree-filter flake) and the dev race flakes (rows 145, 265, 266, 289, 297, 299).
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 **S2d3**: family wrapper, POST write, production-off switch. Re-estimate at 1.74×; the S2d3a/S2d3b split is expected. Wire runner edits 2, 5 and 6 plus a `named-s2d3a` leg with a base control.
  2. Then S2d4, S2d′ and S2e; then row 273 S2h, row 308 (#996 first) and row 300.
  3. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor codex `gpt-6.2-sol` (resolver `recipe codex:gpt-6.2-sol declared:provider-pin`); judge Agent `sonnet` (`agent-tool sonnet declared:alias-pin`); $0 metered.
- **Housekeeping:**
  - Keep-markers: `world-iter572` (S2 runner, now with the `named-s2d2b` leg) and `world-iter569` (plan trials).
  - Invoke the runner with `bash` (the copy is not executable). Copy `run-scratch/probe/` with it, and read leg verdicts from the `.rc` files.
  - `rg` is not installed on this host. Don't run the judge's mutation sweep beside the full fence.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
