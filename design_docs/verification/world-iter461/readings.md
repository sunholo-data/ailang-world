# Iteration 461 readings — row 243 V4 S11d

Base `452705eab278898d493e02e70afedd7bb88fb92a`; branch `sprint/world-iter461-row243-v4s11d`: plan `89a1de43`, M1 `f78c6893` (215), M2 `e34d5dbe` (1,062; `git diff -M --numstat 452705ea e34d5dbe -- cmd host docs app design_docs/sketches`); PR #766, merge `21e9bb6a`.

| Reading | Result | Where (rig, `~/.ailang/state/world-iter461/`) |
|---|---|---|
| Pristine base fail sets (16 legs) | cmd-plain 11, daemon-plain 5 (load ~55), daemon-race 3, verifygate 1, broker 1, rest 0 | `base/legs.txt` |
| Round trip plan → fresh export | `diff -r` rc 0, M1 and M2 (cmd host docs scripts sketches) | `ctl-roundtrip/` |
| Controller stem derivation | 48/48 in planner list; fabricated name absent | `ctl-stem.txt` |
| M1 outside named mutants | 12/12 judge-460 survivors KILLED; must-live 2 SURVIVED; `UNEXPECTED 0` | `ctl_os_M1-focused.log` |
| M2 outside named mutants | 33 KILLED, 3 must-live SURVIVED, 2 INSTRUMENT-FAILURE re-read as KILLED at the named row | `ctl_os_M2-focused.log` |
| M2 whole fail sets | cmd-plain 11=11, daemon-plain 3⊆5, daemon-race 3=3, store 0/0; cmd-race `TestWorldContextAndStatusline` killed under load, 3/3 alone at stage and base | `ctl_os_M2-whole.log` |
| Chrome paired | M2 cmd 3/3 vs 3/3, daemon 3/3 vs 3/3 (load 3–9) | `ctl_os_M2-chrome.log` |
| Broker guard attribution | `TestExecFailureClassesReachTheRecord` FAIL at base with a 105-char TMPDIR, ok with default and 57-char | `commit_M1c.log`, `commit-M2-gate.cmd` |
| Executor | `FINAL_APPLY_RC 0`; manifests 4/4, 23/23; `cmp` equal | `exec-logs/apply.log` |
| Judge (sonnet) | PASS 84, 0 blocking | `evaluator-r1.md`, `judge/mutants.ledger` |
| Judge gap reproduced | `!detached` fence removed → `TestOperatorFinishRouteWorker` rc 0, 13 cleanup rows pass | `ctl-judgerepro/mut.log` |
| PR #766 CI | 3/3 success at attempt 1 on `e34d5dbe` (base `bfe698dd`) | `ci_pr766_heade34d5db.verdict` |
| Merge CI | run 46457998662 on `21e9bb6a` **3/3 success** at attempt 1 (verify, Go build+test, race) → **LANDED** | `ci_merge_21e9bb6.verdict` |
