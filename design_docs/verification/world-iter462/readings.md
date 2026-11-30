# Iteration 462 — readings (row 243 V4 S11e)

Base `9ce168900d177209a583cbb14cf249f76f50fc21`. Branch `sprint/world-iter462-row243-v4s11e`: plan `9639e739`, M1 `42870e6b`, M2 `37f66304`. PR #769, merge `ffbcb1a8`.

| Reading | Result | Where |
|---|---|---|
| Pristine baseline (load 2–6) | cmd-plain 11 e2e; daemon-plain 3; daemon-race 3; all else 0 | `~/.ailang/state/world-iter462/base/legs.txt` |
| Round trip plan → fresh export | `diff -r` rc 0, M1 and M2, cmd/host/docs/scripts/sketches | `ctl-roundtrip/` |
| Stem check | 11/11 in the planner list; fabricated name absent | `ctl-stem.txt` |
| Executor snapshots | manifests 3/3, 15/15; `cmp` to stages 3/3, 15/15 | `snap/` |
| M1 outside focused | accept outside/1777/race OK; named `UNEXPECTED 0` | `ctl_os_M1-focused.log` |
| M2 named mutants (outside) | 10 KILLED + must-live SURVIVED; `UNEXPECTED 0` | `ctl_nm_M2.log` |
| M2 whole vs base | cmd-plain 11=11; daemon-plain 3=3; store-race 0; daemon-race re-run 3=3 | `ctl_os_M2-whole.log`, `ctl-attrib/daemon-race-stage.*` |
| Load attributions | WorktreeWindow 2/2 stage + 2/2 base alone; ConvertedStore M5a/M5b 2/2 + 2/2, whole store rc 0; CLIRealSubprocessEpisode alone -race PASS; MissionConfigDefaultFlowIntegration red 2/2 at base | `ctl-attrib/` |
| M2 commit gate | 6 runs; final: stems 0 new; broker two tests alone rc 0; lawratchet, subprocess-site, law drift, semantic_share (+arms), verify_ail rc 0 | `commit_M2.try{1..5}.log`, `commit_M2.log` |
| Judge tree identity | `542998e8^{tree}` = `37f66304^{tree}` = `b9e8e1d5` | controller |
| Judge | PASS 82, 0 blocking | `evaluator-r1.md`, `judge/mutants.ledger` |
| RouteWorker `-race` alone | stage PASS 65.9 s, base PASS 37.7 s (load ~21–23) | `ctl-attrib/rw-race-*.raw` |
| Chrome legs | NOT RUN (load); CI skips Chrome | — |
| CI | PR #769 CI 3/3 at attempt 1 on head `37f66304` (verify, Go build+test, race; race `cmd/ailang-worldd` 533.8 s, `host/daemon` 508.4 s against the 900 s bound), then `MERGEABLE CLEAN` and merged `--match-head-commit` → `ffbcb1a8`; merge CI run 46513488774 on `ffbcb1a8` **3/3 success** at attempt 1 → **LANDED**. | GitHub Actions |

Paths are under `~/.ailang/state/world-iter462/` on the rig (not tracked).
