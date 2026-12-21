# World mission dashboard — iteration 590 (2026-12-21)

- **Row 269 S2e7a landed** in [PR #1161](https://github.com/sunholo-data/ailang-world/pull/1161) at `1f68c5f2`. PR CI passed 4/4 on attempt 1. Dev CI on the merge passed 4/4 on attempt 2, after row 265's known `TestCommitInvocationReceiptIdentity` race flake on attempt 1.
- The onboarding and V4 confirm routes now refuse each other's start assertions, with real-HTTP tests for both onboarding kinds:
  - A V4 start assertion inside an otherwise-correct onboarding body answers 422 NotApproved. So does an onboarding assertion under a V4 row's digest.
  - Nothing changes on either side: the key's count and `last_used_at`, both rows, the event tally and the lock.
  - The crossing runs while the key is unused, so only the challenge check can refuse it. The same assertion then succeeds on its own route.
  - Test-only; production remains disabled.
- Claude Sonnet 5.5 killed X1 and X2 (the challenge check removed) in their own children; the controller re-derived both on real sockets. Claude Opus 5.5 judged it PASS 92/100 with zero blockers. Its survivor O2 is owned by the older `confirmReject`.
- **S2e′ at 415 of 950.** **Next under P1** is S2e′ · S2e7b (`finishIn`, `finishOut`, the finish catalogue). Copy `world-iter590/run-scratch/outside-s2.sh` with its dependencies and append the finish children to the race list (E10(d)). Reuse `crossed` with a finish creator and add the V4 kind check (E10(c)).
- Then S2e8, row 273 S2h, row 308 (#996 first) and row 300. Weekly Surface follow-up 188a stays at normal priority.
- **Red, attributed.** The first full-suite `all` run hit `TestCLIRealSubprocessEpisode`'s fixed 5 s announcement wait under load (row 323b, a new instance). It passed 3/3 alone on both trees, and the re-run passed.
- **Release** remains `v1.0.0-rc.1`. All seven clauses are met. D-WORLD-81 keeps the final tag behind rows 150 and 151.
- **Scheduled loop**: Codex and OpenRouter were both over their daily rations. Opus controlled, Sonnet executed, and Opus judged in its own slot. Metered spend was $0.00.
- **Decisions for Mark** — none open. Service upgrades, row 310 approval, row 273 live operation, row 291 D2 and the credentials migration stay with attended work.
- The shared checkout retains unrelated Section 9 and MCP workbench edits. Bookkeeping is on [#1149](https://github.com/sunholo-data/ailang-world/issues/1149).
