# World mission dashboard — iteration 570 (2026-12-19)

- **This fire: row 269 S2d1 landed** (PR #1111, merge `133215f3`). It adds the strict profile draft decoder, `decodeOnboardingDraft` in new `host/daemon/surface_onboarding_actions.go`.
  - The body is closed, `{kind, operationId, input}`, and strict at both levels.
  - The checkout must be absolute and clean; the project must match the episode-id pattern.
  - The target is `<project>.proposed.json`, and the input is re-encoded in a stable order.
  - Only `profile-propose` is accepted until S2d2. Nothing calls the decoder yet; the route arrives in S2d3.
  - It also lands `TestOnboardingRequest` and E19(b)'s F1–F4 rider on the claim test.
  - Size: 182 of 200 planned; S2d stands at 182 of 1,000.
- **Executor:** codex `gpt-6.2-sol`, 561 s, back in ration. The production file and the rider match the planner's trial byte for byte. 20/20 plan mutants were killed, and the rider's three new kills survive on the base test.
- **Runner:** re-pinned to `b0592789`, with new `named-s2d1` and `v4-daemon` legs. Both base negative controls fired (rc 3). The fence and all 21 commit-fence legs were rc 0 when re-run outside the sandbox.
- **Judge:** Agent `sonnet`, in its own slot: **PASS 93**, 0 blocking. Its two real findings were controller-reproduced and bound to S2d2 as **amendment E2**: a zero draft on every error, and 64/65-character projects.
- **CI:** PR #1111 4/4 green at attempt 1 (run 50524955250). Dev on the merge `133215f3`: 4/4 green at attempt 1 (run 50526683416).
- **Fleet:** row 323a was resolved by the fleet (#2845: the resolver's `evaluator --generator`).
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1;
  - ranking row 259 (`host/broker` seed-restart flake), row 200 (the worktree-filter flake) and the dev race flakes (rows 145, 265, 266, 289, 297, 299).
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 **S2d2 executor**: preset input, status projection and refusal map, plus E2. Re-estimate at 1.74× tests and split into S2d2a/b if it is over 225. Add the `named-s2d2` runner leg with a base control.
  2. Then S2d3–S2d4, S2d′, S2e; then row 273 S2h, row 308 (#996 first) and row 300.
  3. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor codex `gpt-6.2-sol` (resolver `recipe codex:gpt-6.2-sol declared:provider-pin`); judge Agent `sonnet` (`agent-tool sonnet declared:alias-pin`); $0 metered.
- **Housekeeping:**
  - Keep-markers: `world-iter570` (S2 runner, now with the `named-s2d1` and `v4-daemon` legs) and `world-iter569` (plan trials).
  - Invoke the runner with `bash` (the copy is not executable). Copy `run-scratch/probe/` with it, and read leg verdicts from the `.rc` files.
  - `rg` is not installed on this host. Don't run the judge's mutation sweep beside the full fence.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
