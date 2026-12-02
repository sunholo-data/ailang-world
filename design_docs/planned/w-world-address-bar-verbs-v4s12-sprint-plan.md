# Sprint S12 — row 243, address-bar verbs V4

Iteration 473 resumed this plan after the iteration-472 reboot. Planner and executor `codex:gpt-6.2-sol`. Resolver `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`. The workspace-write sandbox applies to both. Design `design_docs/planned/w-world-address-bar-verbs-v4.md` r1, quorum r2 PROCEED 3/3 on 2026-11-18. D-WORLD-119 A is resolved in the charter, `design_docs/world-mission.md:1085`. Sprint scope follows design §4.4 at 152–154, §5.3 at 240–242, §6 at 332–339, §7 at 353–364, §8 at 389, and E4 at 560–580.

## 0. Scope and outcome

**Outcome A candidate.** M1, M2 and M3 fit the cap and the executor rehearses the cumulative patches. Controller acceptance remains pending for the socket, HTTP and Chrome rows before execution. The release makes the optional, configured herdr start use the same signed start and durable launch machinery as headless. A fresh dedicated pane is part of attended runner setup.

**Iteration 473 reruns.** M3 whole-package store gate (`go_leg store store-plain 300 -timeout 4m ./host/store/`) returned test rc 0 and gate rc 0 with zero new failures. The 9 unfinished M3 named-mutant compile checks returned rc 0. Their runtime rows remain PENDING-OUTSIDE. Logs are under `$HOME/.ailang/state/world-iter473/`.

| M | Title | Gate |
|---|---|---|
| M1 | Fixed herdr adapter and single-use ticket | Named blockers, exact argv, signed destination and pane reservation, private ticket, shared dispatch grant and receipt |
| M2 | Lost reply, restart and TTY | Exact receipt adoption or durable uncertainty, no replay, fake window and QUICKSTART walkthrough |
| M3 | Judge-471 carries and fixture isolation | Test-only outcome oracle, workbench mock keychain, fixture-local Git maintenance configuration |

## 1. Measurements

### 1.1 Base and provenance

| Item | Reading |
|---|---|
| Worktree | `/Users/voightkampff/.ailang-slots/ailang-world/world/plan-1` detached, exact B `99f843a02b476e54cec5b89469ef426928dd92df`, initially clean. S11m merge `ea65c895` (#793), record merge #794 and 3/3 B CI are controller attestations. |
| Inputs | V4 r1 scope, cryptographic admission, interactive hand-off, threat table, placement and E4. Controller E4 readings 1–11 and zero-byte replies. Judge-471 evaluator in full, judge-469 survivor ledger, and S11m plan, scripts and commit format. |
| Scratch | `$HOME/.ailang/state/world-iter472/plan-scratch` = `$S`. `st-base` is a pristine B export. `st-M1` through `st-M3` are cumulative source exports. Rehearsals use `rt-*`. State alias `$STATE/p` resolves to `plan-scratch`, so test cache, state and per-command sticky TMPDIR env paths are 60 characters. |
| Baseline | `$STATE/baseline.A.done` and `baseline.B.done` both report ALL_DONE for B. `$STATE/base/legs.txt` and per-leg `.fails` and `.rc` are immutable inputs. cmd plain has the 11 row-271 reds, cmd race with skip has zero, daemon plain and race have the same three e2e reds. Store, surfacepage, broker, lawratchet and verifygate plain sets are empty. The herdr plugin baseline returns rc 0 (shell test, outside Go parser). |
| Environment | Go legs pin AILANG v0.64.1, the separate tool release, node and SSH-keygen requirement. Each test run uses private AILANG state and cache. No Go JSON flags. Commands target scoped fakes. |

### 1.2 Size and cut

Scope command `git diff -M --numstat 99f843a02b476e54cec5b89469ef426928dd92df HEAD -- cmd host docs app design_docs/sketches integrations`. Archive comparison has zero renames. The unfiltered column includes the two added ratchet exemptions.

| M | Paths | +/- (filtered) | Filtered changed | Unfiltered changed | Sketch lines | Increment (filtered) |
|---|---:|---:|---:|---:|---:|---:|
| M1 | 29 | +875 / −42 | 917 | 919 | 0 | 917 |
| M2 | 31 | +1268 / −42 | 1310 | 1312 | 0 | 393 |
| M3 | 38 | +1328 / −70 | 1398 | 1400 | 0 | 88 |

````text numstat-M1
4	0	cmd/ailang-worldd/doctor_hosts.go
9	1	cmd/ailang-worldd/episode_launch_interactive.go
6	0	cmd/ailang-worldd/main.go
1	0	cmd/ailang-worldd/operator_catalogue.go
267	0	cmd/ailang-worldd/operator_herdr.go
183	0	cmd/ailang-worldd/operator_herdr_test.go
49	4	cmd/ailang-worldd/operator_launch.go
5	0	cmd/ailang-worldd/operator_preparation.go
14	12	cmd/ailang-worldd/operator_service.go
8	3	cmd/ailang-worldd/operator_start_input.go
1	1	cmd/ailang-worldd/operator_worktree_reconcile.go
1	0	cmd/ailang-worldd/testdata/herdr-e4/empty.json
1	0	cmd/ailang-worldd/testdata/herdr-e4/metadata.json
1	0	cmd/ailang-worldd/testdata/herdr-e4/missing.out
1	0	cmd/ailang-worldd/testdata/herdr-e4/restart.json
2	0	design_docs/semantic-laws.json
8	3	host/agentrun/agentrun.go
31	5	host/daemon/surface_operator.go
4	1	host/daemon/surface_operator_confirm.go
77	0	host/daemon/surface_operator_herdr_test.go
14	0	host/daemon/surface_operator_read.go
1	1	host/store/operator_files.go
92	0	host/store/operator_herdr_test.go
32	2	host/store/operator_launch.go
5	3	host/store/operator_mint.go
47	4	host/store/operator_review.go
1	1	host/store/operator_worktree.go
1	1	host/surfacepage/app/app.js
11	0	host/surfacepage/app_operator_test.go
TOTAL	877	42	919
````

````text numstat-M2
4	0	cmd/ailang-worldd/doctor_hosts.go
9	1	cmd/ailang-worldd/episode_launch_interactive.go
6	0	cmd/ailang-worldd/main.go
1	0	cmd/ailang-worldd/operator_catalogue.go
297	0	cmd/ailang-worldd/operator_herdr.go
193	0	cmd/ailang-worldd/operator_herdr_test.go
313	0	cmd/ailang-worldd/operator_herdr_window_test.go
54	4	cmd/ailang-worldd/operator_launch.go
5	0	cmd/ailang-worldd/operator_preparation.go
14	12	cmd/ailang-worldd/operator_service.go
8	3	cmd/ailang-worldd/operator_start_input.go
1	1	cmd/ailang-worldd/operator_worktree_reconcile.go
1	0	cmd/ailang-worldd/testdata/herdr-e4/empty.json
1	0	cmd/ailang-worldd/testdata/herdr-e4/metadata.json
1	0	cmd/ailang-worldd/testdata/herdr-e4/missing.out
1	0	cmd/ailang-worldd/testdata/herdr-e4/restart.json
2	0	design_docs/semantic-laws.json
25	0	docs/QUICKSTART.md
8	3	host/agentrun/agentrun.go
31	5	host/daemon/surface_operator.go
4	1	host/daemon/surface_operator_confirm.go
87	0	host/daemon/surface_operator_herdr_test.go
14	0	host/daemon/surface_operator_read.go
1	1	host/store/operator_files.go
92	0	host/store/operator_herdr_test.go
32	2	host/store/operator_launch.go
5	3	host/store/operator_mint.go
47	4	host/store/operator_review.go
1	1	host/store/operator_worktree.go
1	1	host/surfacepage/app/app.js
11	0	host/surfacepage/app_operator_test.go
TOTAL	1270	42	1312
````

````text numstat-M3
4	0	cmd/ailang-worldd/doctor_hosts.go
9	1	cmd/ailang-worldd/episode_launch_interactive.go
6	0	cmd/ailang-worldd/main.go
1	0	cmd/ailang-worldd/operator_catalogue.go
6	2	cmd/ailang-worldd/operator_finish_retained_test.go
6	1	cmd/ailang-worldd/operator_finish_route_test.go
297	0	cmd/ailang-worldd/operator_herdr.go
193	0	cmd/ailang-worldd/operator_herdr_test.go
313	0	cmd/ailang-worldd/operator_herdr_window_test.go
54	4	cmd/ailang-worldd/operator_launch.go
5	0	cmd/ailang-worldd/operator_preparation.go
14	12	cmd/ailang-worldd/operator_service.go
9	2	cmd/ailang-worldd/operator_start_finish_chrome_test.go
8	3	cmd/ailang-worldd/operator_start_input.go
1	1	cmd/ailang-worldd/operator_worktree_reconcile.go
2	3	cmd/ailang-worldd/passkey_page_driver_confine_darwin_test.go
1	0	cmd/ailang-worldd/testdata/herdr-e4/empty.json
1	0	cmd/ailang-worldd/testdata/herdr-e4/metadata.json
1	0	cmd/ailang-worldd/testdata/herdr-e4/missing.out
1	0	cmd/ailang-worldd/testdata/herdr-e4/restart.json
1	4	cmd/ailang-worldd/testdata/passkey_cdp.mjs
2	0	design_docs/semantic-laws.json
25	0	docs/QUICKSTART.md
8	3	host/agentrun/agentrun.go
11	5	host/broker/exec_long_test.go
31	5	host/daemon/surface_operator.go
4	1	host/daemon/surface_operator_confirm.go
87	0	host/daemon/surface_operator_herdr_test.go
14	0	host/daemon/surface_operator_read.go
25	11	host/daemon/workbench_live_chrome_test.go
1	1	host/store/operator_files.go
92	0	host/store/operator_herdr_test.go
32	2	host/store/operator_launch.go
5	3	host/store/operator_mint.go
47	4	host/store/operator_review.go
1	1	host/store/operator_worktree.go
1	1	host/surfacepage/app/app.js
11	0	host/surfacepage/app_operator_test.go
TOTAL	1330	70	1400
````

The design's calibrated 945 lines predate the carries and the measured surface, configuration, ticket and fixture seams. No cut is needed for the 1,400-line cap. If an outside gate sends the plan back, M1 stays. Any later size or CI cut starts at M3, then M2.

### 1.3 Race budgets and timings

CI per-package cap is 900 s in `scripts/verify_go.sh`. Judge-471 records recent cmd race at 350–620 s and daemon at 375–380 s. At B, `rg -n WORLD_CHROME .github` gave zero lines and `rg -c 'go test' .github/workflows/ci.yml` reported ten. Measured non-Chrome new-row time is direct added test body time in three `-race -v` readings. The minimum of the summed new test rows decides headroom. The outside pass includes the listener-dependent rows.

````text race-readings
RACE cmd/ailang-worldd 1 13:30  3 users, load averages: 2.99 4.45 4.86
--- PASS: TestOperatorHerdrUnavailable (0.12s)
--- PASS: TestOperatorHerdrHandoffAdapter (0.27s)
--- PASS: TestOperatorHerdrTerminalFence (1.20s)
RACE host/daemon 1 13:30  3 users, load averages: 3.88 4.56 4.90
--- PASS: TestWorkbenchChromeUsesMockKeychain (0.11s)
RACE host/store 1 13:30  3 users, load averages: 3.83 4.52 4.88
--- PASS: TestOperatorHerdrHandoff (0.30s)
RACE host/surfacepage 1 13:30  3 users, load averages: 3.76 4.50 4.87
--- PASS: TestOperatorHerdrBar (0.08s)
RACE cmd/ailang-worldd 2 13:31  3 users, load averages: 3.70 4.47 4.86
--- PASS: TestOperatorHerdrUnavailable (0.13s)
--- PASS: TestOperatorHerdrHandoffAdapter (0.27s)
--- PASS: TestOperatorHerdrTerminalFence (1.19s)
RACE host/daemon 2 13:31  3 users, load averages: 3.56 4.43 4.84
--- PASS: TestWorkbenchChromeUsesMockKeychain (0.10s)
RACE host/store 2 13:31  3 users, load averages: 3.56 4.43 4.84
--- PASS: TestOperatorHerdrHandoff (0.19s)
RACE host/surfacepage 2 13:31  3 users, load averages: 3.56 4.43 4.84
--- PASS: TestOperatorHerdrBar (0.05s)
RACE cmd/ailang-worldd 3 13:31  3 users, load averages: 3.44 4.39 4.82
--- PASS: TestOperatorHerdrUnavailable (0.13s)
--- PASS: TestOperatorHerdrHandoffAdapter (0.27s)
--- PASS: TestOperatorHerdrTerminalFence (1.19s)
RACE host/daemon 3 13:31  3 users, load averages: 3.24 4.33 4.80
--- PASS: TestWorkbenchChromeUsesMockKeychain (0.10s)
RACE host/store 3 13:31  3 users, load averages: 3.24 4.33 4.80
--- PASS: TestOperatorHerdrHandoff (0.18s)
RACE host/surfacepage 3 13:31  3 users, load averages: 3.14 4.29 4.78
--- PASS: TestOperatorHerdrBar (0.06s)
RACE_DELTA cmd-ailang-worldd new-row-seconds [1.5899999999999999, 1.5899999999999999, 1.5899999999999999] min 1.5899999999999999 cap 12 mode fast
RACE_TEST cmd-ailang-worldd TestOperatorHerdrUnavailable [0.12, 0.13, 0.13] min 0.12
RACE_TEST cmd-ailang-worldd TestOperatorHerdrHandoffAdapter [0.27, 0.27, 0.27] min 0.27
RACE_TEST cmd-ailang-worldd TestOperatorHerdrTerminalFence [1.2, 1.19, 1.19] min 1.19
RACE_DELTA host-daemon new-row-seconds [0.11, 0.1, 0.1] min 0.1 cap 10 mode fast
RACE_TEST host-daemon TestWorkbenchChromeUsesMockKeychain [0.11, 0.1, 0.1] min 0.1
RACE_DELTA host-store new-row-seconds [0.3, 0.19, 0.18] min 0.18 cap None mode fast
RACE_TEST host-store TestOperatorHerdrHandoff [0.3, 0.19, 0.18] min 0.18
RACE_DELTA host-surfacepage new-row-seconds [0.08, 0.05, 0.06] min 0.05 cap None mode fast
RACE_TEST host-surfacepage TestOperatorHerdrBar [0.08, 0.05, 0.06] min 0.05
RACE_DONE

RACE host/agentrun 1 base 13:48  3 users, load averages: 35.70 23.97 14.37
--- PASS: TestRunObservedBeforeRefusalPreventsStart (0.09s)
--- PASS: TestRunObservedStartedRefusalKillsGroup (30.31s)
RACE host/agentrun 1 stage 13:48  3 users, load averages: 35.31 25.18 15.20
--- PASS: TestRunObservedBeforeRefusalPreventsStart (0.00s)
--- PASS: TestRunObservedStartedRefusalKillsGroup (30.07s)
RACE host/agentrun 2 stage 13:49  3 users, load averages: 31.71 25.54 15.74
--- PASS: TestRunObservedBeforeRefusalPreventsStart (0.00s)
--- PASS: TestRunObservedStartedRefusalKillsGroup (0.04s)
RACE host/agentrun 2 base 13:49  3 users, load averages: 31.98 25.70 15.85
--- PASS: TestRunObservedBeforeRefusalPreventsStart (0.01s)
--- PASS: TestRunObservedStartedRefusalKillsGroup (0.03s)
RACE host/agentrun 3 base 13:49  3 users, load averages: 31.98 25.70 15.85
--- PASS: TestRunObservedBeforeRefusalPreventsStart (0.01s)
--- PASS: TestRunObservedStartedRefusalKillsGroup (0.01s)
RACE host/agentrun 3 stage 13:49  3 users, load averages: 33.58 26.13 16.06
--- PASS: TestRunObservedBeforeRefusalPreventsStart (0.02s)
--- PASS: TestRunObservedStartedRefusalKillsGroup (0.07s)
RACE host/broker 1 base 13:49  3 users, load averages: 32.81 26.10 16.11
--- PASS: TestExecLongFallbackCopyAndOutputCapture (1.79s)
RACE host/broker 1 stage 13:50  3 users, load averages: 58.23 34.06 19.63
--- PASS: TestExecLongFallbackCopyAndOutputCapture (1.83s)
RACE host/broker 2 stage 13:51  3 users, load averages: 90.38 45.43 24.52
--- PASS: TestExecLongFallbackCopyAndOutputCapture (1.20s)
RACE host/broker 2 base 13:51  3 users, load averages: 88.99 45.89 24.80
--- PASS: TestExecLongFallbackCopyAndOutputCapture (1.64s)
RACE host/broker 3 base 13:51  3 users, load averages: 84.15 46.27 25.19
--- PASS: TestExecLongFallbackCopyAndOutputCapture (2.29s)
RACE host/broker 3 stage 13:51  3 users, load averages: 84.37 46.94 25.55
--- PASS: TestExecLongFallbackCopyAndOutputCapture (2.38s)
RACE_DELTA host-agentrun {'base': [30.4, 0.04, 0.02], 'stage': [30.07, 0.04, 0.09000000000000001]} min_delta 0.02
RACE_DELTA host-broker {'base': [1.79, 1.64, 2.29], 'stage': [1.83, 1.2, 2.38]} min_delta -0.44
RACE_OTHER_DONE
````

`TestOperatorHerdrWindow` and `TestOperatorHerdrSurface` are PENDING-OUTSIDE. Exact command `/bin/bash "$S/race.sh" "$S/st-M3" "$S/race-outside" outside`. The last diagnostics took 8.11 s for the window after bypassing the denied marker bind in `rt-window`, and 2.41 s for the route with in-process recording in `rt-surface`. These diagnoses used `-race` and the real store or mux. They leave the native outside timings pending. Full cmd and daemon comparisons remain PENDING-OUTSIDE — controller to measure with `/bin/bash "$S/outside.sh" "$S/st-M3" M3 whole`.

### 1.4 Production diff

````text production-diff
CENSUS_CONTROL toolprobe.OutputEnv(ctx, h.Binary ...)
CENSUS exec command sites: 15 -> 15
CENSUS context roots: 70 -> 70
CENSUS action-state update sites: 14 -> 14
CENSUS herdr adapter toolprobe caller: 0 -> 1
CENSUS herdr ticket exclusive open: 0 -> 1
CENSUS herdr ticket consume unlink: 0 -> 1
CENSUS herdr handoff reservation key: 0 -> 2
CENSUS herdr typed pane run: 0 -> 1
CENSUS herdr pane metadata write: 0 -> 1
CENSUS dispatchOperatorHerdr call: 0 -> 1
CENSUS interactive worker call: 0 -> 1
CENSUS_OK
````

The process launch uses `host/toolprobe/toolprobe.go:43–54`, the existing AC10 `exec.CommandContext` site. The adapter passes the pinned binary address, the named session, explicit argv, an allowlist of HOME and system PATH, and a bounded context. `OutputEnv` applies `childenv.Scrubbed`. The existing AC10 map at `host/broker/registry_publish_test.go:1220–1234` drives the same site through `driveToolprobeOutput` at 1381–1388. M1 adds a cmd-level fake that observes that exact binary path and argv. The TTY path also uses the existing agentrun exec site. Zero new `exec.Command*` sites, context roots, lifecycle SQL update sites, registry writes or production test-hook fields.

| Effect | Base callers for herdr | S12 production caller |
|---|---:|---|
| Fake-verified herdr client invocation path | 0 | 1, `operatorHerdrConfig.command` calls `OutputEnv` |
| Reserve scoped tuple | 0 | 1, existing `ReserveOperatorLaunch` transaction reserves the added `herdr-handoff` step |
| Observe scoped tuple | 0 | 1, existing `RecordOperatorLaunch` observes it in the same transaction as start receipt |
| Write ticket | 0 | 1, `dispatchOperatorHerdr` uses exclusive create inside the private spool |
| Remove ticket | 0 | 1, the shared spawn hook removes it after the grant CAS |
| Metadata and pane dispatch writes | 0 / 0 | 1 / 1, `dispatchOperatorHerdr` and `runHerdrPane` |
| New action/mint/registry authorities | 0 | 0, same request, confirmation, claim, worktree, mint, spawn grant and receipt callers |

The final stage also passes `go build ./...` (rc 0). The positive census control finds the new `toolprobe.OutputEnv(ctx, h.Binary ...)` call and both schema-10 step sites. The census includes all production source beneath `cmd` and `host`, including context roots. The subprocess guard separately inventories the physically executed sites by Go source.

### 1.5 Premises checked (first, before any row)

| # | Premise | Reading at B or controller observation |
|---|---|---|
| P1 | Parser and runtime switch | `host/verbs/operator.go:59–67,195–210` parses the form and gates it on A plus `HandoffProven`. `host/daemon/surface_operator.go:24` sets A/A and leaves proof false. Also headless-only at admission 29, confirmation `surface_operator_confirm.go:96`, review `host/store/operator_review.go:59–68`, worktree/mint/files `operator_worktree.go:38`, `operator_mint.go:132`, `operator_files.go:40`, lifecycle `cmd/ailang-worldd/operator_start_input.go:18`, launch `operator_launch.go:55`, and JS `host/surfacepage/app/app.js:1955`. Merely flipping a bit could never make the flow work. |
| P2 | W13 current interactive lines | W13's historical 300–322/517 references have moved. Current B `episode_launch.go:44–68` chooses mode, 322–333 opens the TTY, 373–379 checks a live session and caps wall time, 408–440 selects the checked host and exact argv, 554 runs it. `episode_launch_interactive.go:19–41` checks controlling terminal and duplicates pollable stdin on macOS, 43–65 verifies installed host files. Reuse these seams. |
| P3 | Launcher authority | `operator_launch.go:155–211,373–477` uses live runner ownership and effects. `host/store/operator_launch.go:47,78,96,229` is reserve, read, grant, receipt. The installed worker for headless receives the same secret over stdin and locks over FDs at `operator_launch.go:278–315`. S12 routes through the same proof checks and receipt, with TTY-side lock acquisition against the durable reservation. |
| P4 | Plugin confinement | W08 at design 658–663. Popup fallback calls `world_open_plain` at `integrations/herdr/ailang-world/bin/world-agent-popup:85`, implemented at `lib/world.sh:446–465`. Correct metadata form is at popup 186–190 and lib 453–465. S12 uses the metadata form, with no popup or fallback dependency. |
| P5 | E4 success acknowledgement and reboot identities | Design §4.4 at 154 and E4 at 573–580 require reliable evidence. E4 readings 3/9/10 show empty success `run.json` and `run2.out`, restart with the same pane id and a new terminal id, and echo can impersonate output. `snap3.json` and `snap4.json` pin terminal id and metadata absence. World settles solely on its exact receipt and snapshot tuple. |
| P6 | Provisioning and measured shapes | W22 at 742–747 records help for tab creation and split. E4 captured `ws.json` for `workspace create`, with no captured reply for adding a pane inside a configured workspace. Design E4 at 562–579 itself uses an existing known pane. Choose an operator-provisioned, dedicated idle pane marked `run=ready`. Each exact tuple is one-use in schema 10. A missing workspace or pane refuses before mint, and no create verb participates in dispatch. Automated pane allocation requires a new captured contract. |
| P7 | Interactive permission boundary | E4 row 7 establishes inherited `HERDR_*` including live socket location. The worker reads only `HERDR_PANE_ID` as a claimed locator, then verifies configured pane, current snapshot, terminal and run metadata. Existing fixed launch environment at B `operator_launch.go:356–359` feeds the confined host under a private launcher profile, and passes no `HERDR_*` to the agent. |
| P8 | Workbench shared driver and Git | `host/daemon/workbench_live_chrome_test.go:59–84` owns its own Chrome command. B inherits HOME and has no `--use-mock-keychain`, so no mock keychain boundary is selected. Judge-471 did not observe real keychain operations. `host/broker/exec_long_test.go:704–745` seeds the fixture Git repo. The production fallback copier at `exec_long.go:1016–1056` walks and stats live paths, so that path can encounter a disappeared maintenance lock as well. This sprint changes only fixture configuration. |
| P9 | AILANG and schema | Schema 10 `host/store/operator_schema.sql:47–60` already admits `herdr-handoff`/ `launch` with reserved and observed phases, and unique step identity. No state transition, schema migration or law-derived existing status line changes. Zero lines in `design_docs/sketches/operatoraction.ail` change. `countAllowed` at 251–260 is start 13, finish 11, launch 0. Both drift tests pass. `startActionShape` still binds the existing headless Action method. The two new catalogue/adapter methods have written inventory exemptions and route assertions. |
| P10 | Sandbox and archive instruments | The real window received `listen unix herdr.sock: bind: operation not permitted`. AC10's real httptest listener received `listen tcp6 [::1]:0: bind: operation not permitted`. Both are UNINFORMATIVE UNDER SANDBOX. `semantic_share.sh:39–42` needs Git tracked inventory, so the archive rehearsal supplies the pinned planner Git directory and stage worktree read-only. Repaired semantic commands returned rc 0. |

````text laws-inline-counts
countAllowed_test_1 pass sketches/operatoraction.ail:253:3
countAllowed_test_2 pass sketches/operatoraction.ail:254:3
countAllowed_test_3 pass sketches/operatoraction.ail:255:3
operatoraction.ail total_tests=202 vacuous_skips=0
VERIFY_AIL_RC 0
````

## 2. Milestones and gates

### M1 — Fixed herdr adapter and one-use ticket

The runner publishes a redacted preflight record with its existing immutable catalogue. The daemon recognizes the candidate grammar for blocker reporting, and permits review/insertion only for a live trusted catalogue with destination and binding. A separate read-before-claim and the existing pre-effect check before mint revalidate the destination and pinned setup. The signature binds `Headless=false`, exact canonical argv and the added sorted `launch_destination` and `launch_herdr_config` facts. The config digest includes the owner-validated herdr executable pin and current generated confined wrapper identity. World checks version 0.9.3 and protocol 22 using the live snapshot. The adapter uses `runnerPath` and executable hash each time. The configured named socket has an owner-validated directory chain and expected socket type. The runner retains the approved default headless configuration path.

The existing launch reservation transaction stores the distinct `herdr-handoff` tuple step and the existing `launch` step. Its step identity for launch is `action-id:hex(sha256(secret))`. The hand-off's uniqueness key is `session/workspace/pane/terminal`, with action ID and owner in the step row. Both durable reservations precede ticket, metadata and pane run. The dedicated pane must have one matching workspace and one matching pane with exact terminal and `run=ready`. The metadata sets `run=<action-id>` and the adapter reads it back before dispatch.

| Call | Exact argv after the pinned absolute executable | Evidence |
|---|---|---|
| Snapshot | `--session SESSION api snapshot` | `snap0.json` empty, `snap3.json` token observation, `snap4.json` replacement terminal. Version and protocol from all snapshots. |
| Metadata | `--session SESSION pane report-metadata PANE --source ailang-world --token run=ACTION` | Empty `meta.json` and `snap3.json` readback. E4 row 8 and checked-in popup 186–190. |
| Dispatch | `--session SESSION pane run PANE '<installed World path, shell-quoted if needed> operator-herdr-worker ACTION'` | Exactly one command argument after pane ID. `run.json` and `run2.out` are 0-byte success. `runbad.out` is the rc 1 missing-pane reply. |
| Confirmation evidence | Same snapshot call plus local World launch receipt | `read.txt` and `wait.json` show command echo, so neither is used as a receipt. `session-after-stop.json` records layout without token persistence. |

Ticket format is exactly 32 random bytes, with no task, credential, config or serialized argv. The path is `<approved-install-root>/operator-runner/<oa-id>.herdr-ticket`, with a 0700 owned spool and an exclusive 0600 regular file. The file avoids symlinks, non-regular objects and hard links on open. The ticket is valid only for the exact reserved run, owner, signed action and current start/session, with lifetime bounded by action expiry and live credential expiry. The kernel episode/lifecycle locks and the existing one-time launch step CAS grant authorize exactly one child; the grant consumes the file before exec. A reservation with undispatched or uncertain execution remains fenced. The ticket cannot be lifted from the typed command, which carries only the validated action id alongside the fixed internal verb.

The confined worker requires a controlling TTY. It reopens the installed config, verifies World build, reserved page identity, exact action, worktree, task, approvals and live `/v1/session/self`. The child uses the existing installed `codex-world` wrapper and interactive argv, plus fixed HOME/PATH and the credential in child-only `WORLD_SESSION`. The herdr socket and `HERDR_*` fields do not cross that boundary. The worker uses the earlier interactive foreground TTY behavior and existing spawn/started hooks. Private launch history records mode and redacted argv and marks a missing transcript in this path. Interactive wall time is bounded by the signed launch cap and current session TTL.

### M2 — Window, TTY and verbatim runbook

Read-only recovery runs exactly once after a pane call. An empty rc 0 reply, transport rc 1, missing pane, changed terminal, missing metadata, absent receipt or mismatched World receipt cannot approve more dispatch. A matching observed hand-off step and exact World launch executable/run/PID/birth, joined to the current pane and terminal plus run metadata, permits adoption. This is safe even if the worker has already finished and the validated launch step now carries terminal outcome. The browser independently displays the durable launch result as it arrives. Existing `recoverOwnedStart` detects the reserved launch and hands off to `launch-status`, preserving step/receipt evidence without unlocking replay. Stale and foreign ticket checks run before spawn and the grant transaction checks the key and live credential again.

The test drives the prepared callback directly under the real episode lock using `activationTestContext`, a pinned fixture clock, the migrated DB and test signer. This avoids `runnerTick` and its 1 s budget, and avoids the startup/revoke scheduling dependencies in `TestOperatorServiceStartup` and `TestSessionRevokeByEpisode`. Positive PTY and no-controlling-terminal checks use the existing stdlib-only `host/ptytest`. A passive synthetic socket marker lives under the fixture HOME. It accepts no clients, and the herdr executable is the logged fake.

### M3 — Carries

| Carry | Disposition |
|---|---|
| Judge-471 (a) | The driver already supplied scratch HOME and mock keychain and the judge observed no writes to the supplied dummy HOME even when HOME inheritance changed. The new comments describe those inputs and observed storage/cleanup, without claiming OS keychain or inherited HOME reach was measured. |
| Judge-471 (b) | EQUIVALENT-PROVEN in the existing Chrome fixture for p14/p16/p18. Helpers exited when the browser PID died. The S11m double control `m3-pid-kill+no-drain` distinguished the combined change. This observational equivalence makes no general claim for independent descendants. |
| Judge-471 (c) | The Chrome start-to-PR oracle adds StdoutOk, CompileOk, nonempty distinct stdout/stderr heads and GraderVersion to the existing wire and receipt comparison. The fake workspace-exec reply follows `episode_finish.go:713–736`, generated with Go JSON. The seeded canonical World commit now uses the same fixture input bytes, preserving the existing full-wire comparison through `seedRetainedFinishHistory`. Each outcome field has its own PENDING-OUTSIDE edit. |
| Workbench Chrome | Test-only `startWorkbenchChrome` now passes a scratch HOME and `--use-mock-keychain`. `TestWorkbenchChromeUsesMockKeychain` observes both in an actual fake child, and both mutants were killed. The three real Chrome callers are paired outside. |
| Broker Git | The named exec-long fixture disables `maintenance.auto` and `gc.auto` in its temporary repository's local config. It asserts both values and the original protected-file result. Two killed mutants. The production fallback copier has the same class of walk/stat race on live repositories. Production snapshot behavior is outside this sprint. |

## 3. Operator output

Before S12 the interactive form had the design E4 refusal in the parser and the surface could provide a terminal route. A ready review now displays `Confined herdr SESSION/WORKSPACE/PANE/TERMINAL · codex MODEL, cap DURATION`. Its action card reports `herdr pane SESSION/WORKSPACE/PANE/TERMINAL`. A reserved launch without observation displays `launch fenced; inspect ailang-worldd service runner launch-status ACTION` alongside the destination. The headless review and existing finish lines retain their bytes.

| Blocker | Bar line and request response |
|---|---|
| Executable missing, unsafe or changed | `herdr blocked: executable; use a terminal or add --headless` |
| Socket absent, unsafe or disconnected | `herdr blocked: socket; use a terminal or add --headless` |
| Wrong version, protocol or undecodable snapshot | `herdr blocked: version; use a terminal or add --headless` |
| Wrong workspace or pane tuple, or missing run marker | `herdr blocked: workspace or pane metadata; use a terminal or add --headless` |
| Confined installation unavailable | `herdr blocked: confinement; use a terminal or add --headless` |

`TestOperatorHerdrUnavailable` pins the adapter blockers, `TestOperatorHerdrSurface` pins bar, 503 `RunnerUnavailable` and no-effect evidence in the daemon's real mux, and `TestOperatorHerdrBar` executes the shipped JS. From M2, `TestOperatorHerdrSurface` reads and submits the actual printed QUICKSTART bar command, then requests and confirms with an enrolled fixture SSH key. Review and stored signed action assertions cover destination and mode.

## 4. Acceptance, guards and fail sets

````text guards-M3
GUARD_RC lawratchet 0
GUARD_RC operator-laws 0
GUARD_RC cmd-roots 0
GUARD_RC store-roots 0
GUARD_RC broker-subprocess 1 (raw rc, UNINFORMATIVE UNDER SANDBOX, PENDING-OUTSIDE)
GUARD_RC semantic-check 0
GUARD_RC semantic-test 0
GUARD_RC census 0
PENDING-OUTSIDE verifygate broker: /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/guards.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 <OUT> all
````

All controller legs below remain PENDING-OUTSIDE.

| Controller leg | Exact command and fixture audit |
|---|---|
| M1 live surface and stems | `/bin/bash "$S/outside.sh" "$S/st-M1" M1 focused`. Daemon uses `newOperatorHTTP` real mux and httptest bind. Its approval rig creates isolated World and schema 10 credential stores, publishes the catalogue and enrols its deterministic SSH key before signing the returned digest and nonce. The fake codex marker is checked. No episode, publication, bare remote, herdr process, object or prior action is needed to request and confirm. |
| M2 live window and docs | `/bin/bash "$S/outside.sh" "$S/st-M2" M2 focused`. Window reuses `operatorActivationFixtureWithAgent`, which seeds repo, real dev and feature refs, pinned profile/preset, credentials and installed service with fixture HOME. It recreates the inert action with the existing fixture signer, claims and mints through the real path, asserts the token and worktree. Setup creates its scratch socket marker before the first preflight. Checked-in capture files supply snapshot, missing pane and restart. Before fake metadata accepts, a read-only `/usr/bin/sqlite3` query of the fixture database requires both reserved rows. The PTY child reads only the installed fake Codex wrapper and its own session. The live surface reads the installed QUICKSTART marker after M2. |
| M3 cumulative live focused | `/bin/bash "$S/outside.sh" "$S/st-M3" M3 focused`. Same dependencies, plus literal stage assets and JSON fixtures enumerated by the stem gate. |
| M3 Chrome | `/bin/bash "$S/outside.sh" "$S/st-M3" M3 chrome`. Both packages use pinned Chrome and `WORLD_REQUIRE_PASSKEY_BROWSER=1` for three paired readings. Start-to-PR seeds a fresh World head at entry 1 and canonical check commit at entry 2 before opening daemon.New. Its local bare remote is cloned from the fixture repo and the fake gh/git wire and V3 objects are populated by the existing production helpers. The fixture's seed and actual fake SSE outputs agree. The controller's synthetic login/HOME must isolate system keychain reach in the pristine no-mock workbench leg. |
| M3 whole and guards | `/bin/bash "$S/outside.sh" "$S/st-M3" M3 whole`. Compares against recorded B fail sets and emits rc per leg. Broker and verifygate have explicit 20m test timeouts. Cmd and daemon whole runs have 45m timeouts. Cmd race uses the exact 11-test row-271 skip. |
| M3 race | `/bin/bash "$S/race.sh" "$S/st-M3" "$S/race-outside" outside`. Three readings per selected package with uptime. Window and surface fixture audit above applies. |
| Named mutants | `/bin/bash "$S/named-mutants.sh" "$S/st-M3" M3 outside`. Controller can run any exact id after `outside`. Full pending commands and audited selector mapping are in §5.1. |

Every whole package result is a fail-set comparison with the recorded base. Every parser emits a positive control, and missing package output/nonzero with an empty set or a timeout is an instrument failure. The known load reds remain outside the scope of source changes. The raw AC10 result is UNINFORMATIVE UNDER SANDBOX, due to the pre-existing listener. The compile fence and safe selected gates run inside the sandbox.

## 5. Ledgers

### 5.1 Named mutants

An edit must match exactly once and change the byte hash, then pass the test compile fence. All 23 PENDING-OUTSIDE edits compiled across iterations 472 and 473. Their socket, HTTP-listener, herdr-socket and Chrome runtime rows remain PENDING-OUTSIDE. A test failure counts only with a FAIL at the exact named selector. When its expected failure moves to an earlier assertion in that same row the ledger captures that first assertion. Every pending row has a command, audited fixture and outside disposition. Intentional must-live controls change a comment. A historical equivalence retains its proof boundary.

````text mutants.disposition.ledger
RAW_LEDGER /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/rt-mut-r32ezlck/mutants.ledger
PENDING_COMPILE_LEDGER_472 /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/rt-mut-cl5q_wnv/mutants.ledger
PENDING_COMPILE_LEDGER_473 /Users/voightkampff/.ailang/state/world-iter473/named-compile.W5rS4f/rt-mut-6n6z_lrn/mutants.ledger
m1-missing-executable KILLED TestOperatorHerdrUnavailable/executable 	^TestOperatorHerdrUnavailable$/^executable$	first failure at named row: operator_herdr_test.go:94: want executable blocker, got {Destination: Binding: Block:workspace or pane metadata}
m1-missing-socket KILLED TestOperatorHerdrUnavailable/socket 	^TestOperatorHerdrUnavailable$/^socket$	first failure at named row: operator_herdr_test.go:99: want socket blocker, got {Destination: Binding: Block:confinement}
m1-version-unchecked KILLED TestOperatorHerdrUnavailable/version 	^TestOperatorHerdrUnavailable$/^version$	first failure at named row: operator_herdr_test.go:124: snapshot: "workspace or pane metadata", want "version"
m1-workspace-unchecked KILLED TestOperatorHerdrUnavailable/workspace 	^TestOperatorHerdrUnavailable$/^workspace$	first failure at named row: operator_herdr_test.go:124: snapshot: "", want "workspace or pane metadata"
m1-herdr-environment-leak KILLED TestOperatorHerdrUnavailable/ready 	^TestOperatorHerdrUnavailable$/^ready$	first failure at named row: operator_herdr_test.go:124: snapshot: "socket", want ""
m1-ticket-mode-public KILLED TestOperatorHerdrHandoffAdapter 	^TestOperatorHerdrHandoffAdapter$	first failure at named row: operator_herdr_test.go:166: ticket mode: &{oa-0123456789abcdef0123456789abcdef.herdr-ticket 32 420 {592995939 63931812554 0x101c5d7c0} {16777231 33188 1 623267927 501 20 0 [0 0 0 0] {1796215754 592776939} {1796215754 592995939} {1796215754 
m1-ticket-overwrite KILLED TestOperatorHerdrHandoffAdapter 	^TestOperatorHerdrHandoffAdapter$	first failure at named row: operator_herdr_test.go:173: second dispatch must stop on the existing ticket: herdr hand-off uncertain; inspect the reserved pane and launch receipt
m1-opaque-id-bypass KILLED TestOperatorHerdrHandoffAdapter 	^TestOperatorHerdrHandoffAdapter$	first failure at named row: operator_herdr_test.go:186: invalid id reached herdr
m1-metadata-flags-before-pane KILLED TestOperatorHerdrHandoffAdapter 	^TestOperatorHerdrHandoffAdapter$	first failure at named row: operator_herdr_test.go:179: fixed fake herdr argv = "--session w472e4 pane report-metadata --source ailang-world --token run=oa-0123456789abcdef0123456789abcdef w1:p1\n", want "--session w472e4 pane report-metadata w1:p1 --source ailang-wor
m1-typed-argv-changed KILLED TestOperatorHerdrHandoffAdapter 	^TestOperatorHerdrHandoffAdapter$	first failure at named row: operator_herdr_test.go:179: fixed fake herdr argv = "--session w472e4 pane report-metadata w1:p1 --source ailang-world --token run=oa-0123456789abcdef0123456789abcdef\n--session w472e4 api snapshot\n--session w472e4 pane run w1:p1 /Users/vo
m1-pane-reservation-dropped KILLED TestOperatorHerdrHandoff 	^TestOperatorHerdrHandoff$	first failure at named row: operator_herdr_test.go:55: pane must be durably reserved before send: {Phase: Owner: Version:0 Receipt:[]} store: operator action missing
m1-receipt-dropped KILLED TestOperatorHerdrHandoff 	^TestOperatorHerdrHandoff$	first failure at named row: operator_herdr_test.go:78: exact World receipt: {Phase:reserved Owner:runner Version:1 Receipt:[]} <nil>
m1-grant-spawn-read-rejects-handoff KILLED TestOperatorHerdrHandoff 	^TestOperatorHerdrHandoff$	first failure at named row: operator_herdr_test.go:61: mint evidence unavailable or later effect reserved: sql: no rows in result set
m1-history-mode-unchecked KILLED TestOperatorHerdrHandoff 	^TestOperatorHerdrHandoff$	first failure at named row: operator_herdr_test.go:85: refusal = <nil>, want store: operator action conflicts with existing work; durable rows unchanged = false
m1-unbound-worktree KILLED TestOperatorHerdrHandoff 	^TestOperatorHerdrHandoff$	first failure at named row: operator_herdr_test.go:33: store: operator action conflicts with existing work
m1-unbound-mint KILLED TestOperatorHerdrHandoff 	^TestOperatorHerdrHandoff$	first failure at named row: operator_herdr_test.go:33: store: operator action conflicts with existing work
m1-unbound-files KILLED TestOperatorHerdrHandoff 	^TestOperatorHerdrHandoff$	first failure at named row: operator_herdr_test.go:38: store: operator action conflicts with existing work
m1-js-rejects-herdr KILLED TestOperatorHerdrBar 	^TestOperatorHerdrBar$	first failure at named row: app_operator_test.go:227: exit status 1
s12-m1-must-live SURVIVED TestOperatorHerdrHandoff 	^TestOperatorHerdrHandoff$	
m1-card-preflight-elided PENDING-OUTSIDE TestOperatorHerdrSurface/executable 	^TestOperatorHerdrSurface$/^executable$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m1-card-preflight-elided
m1-blocker-hidden PENDING-OUTSIDE TestOperatorHerdrSurface/socket 	^TestOperatorHerdrSurface$/^socket$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m1-blocker-hidden
m1-post-blocker-hidden PENDING-OUTSIDE TestOperatorHerdrSurface/version 	^TestOperatorHerdrSurface$/^version$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m1-post-blocker-hidden
m1-policy-still-headless PENDING-OUTSIDE TestOperatorHerdrSurface/executable 	^TestOperatorHerdrSurface$/^executable$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m1-policy-still-headless
m1-mode-unsigned PENDING-OUTSIDE TestOperatorHerdrSurface 	^TestOperatorHerdrSurface$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m1-mode-unsigned
m1-card-destination-hidden PENDING-OUTSIDE TestOperatorHerdrSurface 	^TestOperatorHerdrSurface$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m1-card-destination-hidden
m1-confirm-refuses-interactive PENDING-OUTSIDE TestOperatorHerdrSurface 	^TestOperatorHerdrSurface$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m1-confirm-refuses-interactive
m2-send-before-reserve PENDING-OUTSIDE TestOperatorHerdrWindow 	^TestOperatorHerdrWindow$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m2-send-before-reserve
m2-pane-run-repeated PENDING-OUTSIDE TestOperatorHerdrWindow/lost-reply-no-receipt 	^TestOperatorHerdrWindow$/^lost-reply-no-receipt$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m2-pane-run-repeated
m2-empty-reply-confirmed PENDING-OUTSIDE TestOperatorHerdrWindow 	^TestOperatorHerdrWindow$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m2-empty-reply-confirmed
m2-ignore-terminal-id PENDING-OUTSIDE TestOperatorHerdrWindow/lost-reply-exact-receipt/other-terminal 	^TestOperatorHerdrWindow$/^lost-reply-exact-receipt$/^other-terminal$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m2-ignore-terminal-id
m2-ignore-metadata PENDING-OUTSIDE TestOperatorHerdrWindow/lost-reply-exact-receipt/missing-tokens 	^TestOperatorHerdrWindow$/^lost-reply-exact-receipt$/^missing-tokens$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m2-ignore-metadata
m2-ignore-exact-receipt PENDING-OUTSIDE TestOperatorHerdrWindow/lost-reply-exact-receipt 	^TestOperatorHerdrWindow$/^lost-reply-exact-receipt$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m2-ignore-exact-receipt
m2-stale-ticket PENDING-OUTSIDE TestOperatorHerdrWindow/stale-ticket 	^TestOperatorHerdrWindow$/^stale-ticket$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m2-stale-ticket
m2-foreign-ticket PENDING-OUTSIDE TestOperatorHerdrWindow/foreign-ticket 	^TestOperatorHerdrWindow$/^foreign-ticket$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m2-foreign-ticket
m2-ticket-retained PENDING-OUTSIDE TestOperatorHerdrWindow/lost-reply-exact-receipt 	^TestOperatorHerdrWindow$/^lost-reply-exact-receipt$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m2-ticket-retained
m2-agent-inherits-herdr PENDING-OUTSIDE TestOperatorHerdrWindow/lost-reply-exact-receipt 	^TestOperatorHerdrWindow$/^lost-reply-exact-receipt$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m2-agent-inherits-herdr
m2-worker-tty-bypass KILLED TestOperatorHerdrTerminalFence 	^TestOperatorHerdrTerminalFence$	first failure at named row: operator_herdr_window_test.go:311: tty-free real child: --- FAIL: TestOperatorHerdrTerminalFence (0.00s)
s12-m2-must-live SURVIVED TestOperatorHerdrHandoffAdapter/missing-pane 	^TestOperatorHerdrHandoffAdapter$/^missing-pane$	
m3-workbench-real-keychain KILLED TestWorkbenchChromeUsesMockKeychain 	^TestWorkbenchChromeUsesMockKeychain$	first failure at named row: workbench_live_chrome_test.go:120: Chrome child HOME and argv: "/Users/voightkampff/.ailang/state/world-iter472/p/r.z0Dtzb/t/TestWorkbenchChromeUsesMockKeychain3278945146/002/home\n--headless=new\n--no-first-run\n--no-default-browser-check\
m3-workbench-inherits-home KILLED TestWorkbenchChromeUsesMockKeychain 	^TestWorkbenchChromeUsesMockKeychain$	first failure at named row: workbench_live_chrome_test.go:120: Chrome child HOME and argv: "/Users/voightkampff/.ailang/state/world-iter472/p/r.mDxVyb/t/TestWorkbenchChromeUsesMockKeychain4102887231/001\n--headless=new\n--use-mock-keychain\n--no-first-run\n--no-defaul
m3-git-auto-maintenance KILLED TestExecLongFallbackCopyAndOutputCapture/protected-path-check-on-git-snapshot 	^TestExecLongFallbackCopyAndOutputCapture$/^protected-path-check-on-git-snapshot$	first failure at named row: exec_long_test.go:728: snapshot fixture still permits automatic Git maintenance
m3-git-auto-gc KILLED TestExecLongFallbackCopyAndOutputCapture/protected-path-check-on-git-snapshot 	^TestExecLongFallbackCopyAndOutputCapture$/^protected-path-check-on-git-snapshot$	first failure at named row: exec_long_test.go:728: snapshot fixture still permits automatic Git maintenance
p9 PENDING-OUTSIDE TestOperatorStartToPRInChrome/lost-reply-reconnect 	^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside p9
m3-compile-ok PENDING-OUTSIDE TestOperatorStartToPRInChrome/lost-reply-reconnect 	^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m3-compile-ok
m3-stdout-head PENDING-OUTSIDE TestOperatorStartToPRInChrome/lost-reply-reconnect 	^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m3-stdout-head
m3-stderr-head PENDING-OUTSIDE TestOperatorStartToPRInChrome/lost-reply-reconnect 	^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m3-stderr-head
p11 PENDING-OUTSIDE TestOperatorStartToPRInChrome/lost-reply-reconnect 	^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside p11
m3-chrome-must-live PENDING-OUTSIDE TestOperatorStartToPRInChrome/lost-reply-reconnect 	^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$	compiled; /bin/bash /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/named-mutants.sh /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/st-M3 M3 outside m3-chrome-must-live
p12 EQUIVALENT-PROVEN TestPasskeyBrowserConfinement 	^TestPasskeyBrowserConfinement$	Judge 471 p12/p19: removing HOME or inheriting it left the supplied dummy HOME empty with the mock keychain. The test claims only the observed footprint.
p19 EQUIVALENT-PROVEN TestPasskeyBrowserConfinement 	^TestPasskeyBrowserConfinement$	Same HOME observation as p12, no claim of observing an OS keychain.
p14 EQUIVALENT-PROVEN TestPasskeyBrowserConfinement 	^TestPasskeyBrowserConfinement$	Judge 471 found helpers exit following browser PID kill under this real Chrome row. This is equivalence in the existing browser fixture only.
p16 EQUIVALENT-PROVEN TestPasskeyBrowserConfinement 	^TestPasskeyBrowserConfinement$	Same measured outcome when dropping the drain. The combined m3-pid-kill+no-drain control in S11m killed the pair.
p18 EQUIVALENT-PROVEN TestPasskeyBrowserConfinement 	^TestPasskeyBrowserConfinement$	Judge 471 found node chrome.kill and group kill observationally equivalent in normal close.
own-steps-cap EQUIVALENT-PROVEN TestOperatorFinishRetainedSource/step-cap-33 	^TestOperatorFinishRetainedSource$/^step-cap-33$	S11l's two-arm proof (single survives and own-steps-cap-double dies).
own-tree-fields-lt2 KILLED TestOperatorFinishMalformedNumstat/two-fields 	^TestOperatorFinishMalformedNumstat$/^two-fields$	first failure at named row: operator_finish_tree_test.go:92: malformed numstat panicked instead of returning the worktree fence: runtime error: index out of range [2] with length 2
own-liveRunner-gen-only KILLED TestOperatorRunnerProcessHandoff/after-kill/same-generation-other-nonce 	^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-generation-other-nonce$	first failure at named row: operator_runner_process_test.go:415: stale-runner: expected pid 36071 and stale-runner, got {PID:36071 Result:ok Error: Heartbeat:{Owner:{Nonce: Generation:0} Protocol:0 Build: Readiness: SeenAt:0 CatalogueGeneration:0 Catalogue:[]} Step:{A
own-claim-stale-window KILLED TestOperatorRunnerProcessHandoff/after-kill/stale-claim-window 	^TestOperatorRunnerProcessHandoff$/^after-kill$/^stale-claim-window$	first failure at named row: operator_runner_process_test.go:375: stale claim did not refuse with unchanged evidence: <nil>
own-steps-cap-double KILLED TestOperatorFinishRetainedSource/step-cap-33 	^TestOperatorFinishRetainedSource$/^step-cap-33$	first failure at named row: operator_finish_successor_test.go:80: 33 carried steps did not refuse with unchanged evidence: <nil>
last-kind EQUIVALENT-PROVEN TestOperatorFinishRetainedSource/expired/last-kind-boundary 	^TestOperatorFinishRetainedSource$/^expired$/^last-kind-boundary$	Judge-469 double kind exchange: SQL demands a commit; if the final step is different, the prior checks-only loop rejects the earlier commit.
local-phase EQUIVALENT-PROVEN TestOperatorFinishRetainedWalkthrough/local-reserved-phase 	^TestOperatorFinishRetainedWalkthrough$/^local-reserved-phase$	Judge-469 double removes phase and non-empty SHA fence. Reserved journal phases carry no commit SHA.
own-claim-owner-precheck EQUIVALENT-PROVEN TestOperatorRunnerProcessHandoff/after-exit 	^TestOperatorRunnerProcessHandoff$/^after-exit$	The claim SQL still enforces owner IS NULL; proven with repeated judge-469 fork.
own-reconcile-new-owner EQUIVALENT-PROVEN TestOperatorRunnerProcessHandoff/after-kill 	^TestOperatorRunnerProcessHandoff$/^after-kill$	Judge-469 measured action owner and replacement value equal by construction.
m1-must-live SURVIVED TestOperatorFinishRetainedWalkthrough/post-check-report 	^TestOperatorFinishRetainedWalkthrough$/^post-check-report$	Historical must-live comment was an intentional survivor.
own-m1-must-live SURVIVED TestOperatorFinishRetainedWalkthrough/review-config 	^TestOperatorFinishRetainedWalkthrough$/^review-config$	Historical must-live comment was an intentional survivor.
m2-must-live SURVIVED TestOperatorRunnerProcessHandoff/after-kill 	^TestOperatorRunnerProcessHandoff$/^after-kill$	Historical must-live comment was an intentional survivor.
own-m2-must-live SURVIVED TestOperatorRunnerProcessHandoff/after-kill 	^TestOperatorRunnerProcessHandoff$/^after-kill$	Historical must-live comment was an intentional survivor.
````

````text named-mutant-ids.txt
m1-missing-executable
m1-missing-socket
m1-version-unchecked
m1-workspace-unchecked
m1-herdr-environment-leak
m1-ticket-mode-public
m1-ticket-overwrite
m1-opaque-id-bypass
m1-metadata-flags-before-pane
m1-typed-argv-changed
m1-pane-reservation-dropped
m1-receipt-dropped
m1-grant-spawn-read-rejects-handoff
m1-history-mode-unchecked
m1-unbound-worktree
m1-unbound-mint
m1-unbound-files
m1-js-rejects-herdr
s12-m1-must-live
m1-card-preflight-elided
m1-blocker-hidden
m1-post-blocker-hidden
m1-policy-still-headless
m1-mode-unsigned
m1-card-destination-hidden
m1-confirm-refuses-interactive
m2-send-before-reserve
m2-pane-run-repeated
m2-empty-reply-confirmed
m2-ignore-terminal-id
m2-ignore-metadata
m2-ignore-exact-receipt
m2-stale-ticket
m2-foreign-ticket
m2-ticket-retained
m2-agent-inherits-herdr
m2-worker-tty-bypass
s12-m2-must-live
m3-workbench-real-keychain
m3-workbench-inherits-home
m3-git-auto-maintenance
m3-git-auto-gc
p9
m3-compile-ok
m3-stdout-head
m3-stderr-head
p11
m3-chrome-must-live
p12
p19
p14
p16
p18
own-steps-cap
own-tree-fields-lt2
own-liveRunner-gen-only
own-claim-stale-window
own-steps-cap-double
last-kind
local-phase
own-claim-owner-precheck
own-reconcile-new-owner
m1-must-live
own-m1-must-live
m2-must-live
own-m2-must-live
````

### 5.2 Existing tests modified

| Milestone | File | Change |
|---|---|---|
| M1 | `host/surfacepage/app_operator_test.go` | Adds JS-executing review and POST checks for the exact interactive spelling, including omitted and extra flag refusals. |
| M2 | `cmd/ailang-worldd/operator_herdr_test.go` | The new M1 adapter test covers empty success and the captured missing-pane rc 1 as separate isolated fakes. It expects the extra read after the run. |
| M2 | `host/daemon/surface_operator_herdr_test.go` | Submits the exact printed QUICKSTART command through the same HTTP rig. |
| M3 | `operator_start_finish_chrome_test.go`, `operator_finish_route_test.go`, `operator_finish_retained_test.go` | Preserve existing wire/object and finish assertions and make the Chrome row's fixture outputs observable. Canonical seeded history gains optional test output. |
| M3 | `passkey_page_driver_confine_darwin_test.go`, `testdata/passkey_cdp.mjs` | Correct comments to the measured HOME and process footprint. Existing assertions and Chrome flags are retained. |
| M3 | `host/daemon/workbench_live_chrome_test.go` | Private HOME and mock keychain in the test driver. Added actual fake-child argv test. Existing trace/navigation assertions retained. |
| M3 | `host/broker/exec_long_test.go` | Repo-local maintenance controls with explicit Git identity. Existing protected-file result remains asserted. |

### 5.3 Stem selectors

The inventory is generated against each stage from its actual changed paths and separate asset/runbook/finish pins. Full files `$S/stem-list-M1.txt`, `$S/stem-list-M2.txt`, and controller input `$S/stem-list.txt` (M3). `TestS12FabricatedStemControl` must read MISSING. Whole-package CI still gates corresponding test sources.

````text stem-check-M3
STEM_LIST cmd/ailang-worldd named=629
STEM_LIST host/agentrun named=14
STEM_LIST host/appmanifest named=9
STEM_LIST host/broker named=440
STEM_LIST host/daemon named=456
STEM_LIST host/store named=296
STEM_LIST host/surfacepage named=98
MISSING host/surfacepage TestS12FabricatedStemControl (negative control)
STEM_PRESENCE_OK
````

````text stem-list.txt
cmd/ailang-worldd TestApproveCardNetworkDeadlines
cmd/ailang-worldd TestApproveCardPasskeyDeadline
cmd/ailang-worldd TestApproveDecideWebAuthnLinkInChrome
cmd/ailang-worldd TestApprovePageInChrome
cmd/ailang-worldd TestApprovePageRefusesASwappedRequest
cmd/ailang-worldd TestApprovePageSSHSIGInChrome
cmd/ailang-worldd TestApprovePageShowsAHostileValueAsText
cmd/ailang-worldd TestClientCallIsBounded
cmd/ailang-worldd TestClientVerbsAgainstLiveDaemon
cmd/ailang-worldd TestConfirmPageConfirmsWithAPasskeyInChrome
cmd/ailang-worldd TestConfirmPageShowsTheFinishPromptInChrome
cmd/ailang-worldd TestDecidePageApproveWithPasskey
cmd/ailang-worldd TestDecidePageFailsClosed
cmd/ailang-worldd TestDecidePageSSHSIGPaste
cmd/ailang-worldd TestDemoPublishManifestAbsent
cmd/ailang-worldd TestDemoSeedApprovalBudgetControl
cmd/ailang-worldd TestDemoSeedApprovalControls
cmd/ailang-worldd TestDemoSeedApprovalPacket
cmd/ailang-worldd TestDemoSeedAuthenticatedCommits
cmd/ailang-worldd TestDemoSeedCommitFailures
cmd/ailang-worldd TestDemoSeedEndToEnd
cmd/ailang-worldd TestDemoSeedHelpPreparation
cmd/ailang-worldd TestDemoSeedM4bBoundaryControls
cmd/ailang-worldd TestDemoSeedManifestReferences
cmd/ailang-worldd TestDemoSeedPacketControls
cmd/ailang-worldd TestDemoSeedPacketObjectControls
cmd/ailang-worldd TestDemoSeedPreflightRefusals
cmd/ailang-worldd TestDemoSeedProofStage
cmd/ailang-worldd TestDemoSeedReadTestCheck
cmd/ailang-worldd TestDemoSeedRejectsToolReportRefusals
cmd/ailang-worldd TestDemoSeedRequiredIdentities
cmd/ailang-worldd TestDemoSeedRosterKindMismatchRefuses
cmd/ailang-worldd TestDemoSeedRosterPageControls
cmd/ailang-worldd TestDemoSeedToolGuardControls
cmd/ailang-worldd TestDemoSeedWhyNamedLinks
cmd/ailang-worldd TestDoctorDaemonDownSaysNothingListening
cmd/ailang-worldd TestDoctorExecToolMoved
cmd/ailang-worldd TestDoctorHostScrubsEnvironmentAndDetectsDrift
cmd/ailang-worldd TestDoctorJSONClassesAndExitCodes
cmd/ailang-worldd TestDoctorQuickIsFast
cmd/ailang-worldd TestDoctorSessionValidExpiredRevoked
cmd/ailang-worldd TestDoctorStaysReadOnly
cmd/ailang-worldd TestEpisodeFinishBytesAC8
cmd/ailang-worldd TestEpisodeFinishCredentialsMismatch
cmd/ailang-worldd TestEpisodeFinishDeclineAC7
cmd/ailang-worldd TestEpisodeFinishDispatchAC9AC11AC12
cmd/ailang-worldd TestEpisodeFinishOutcomesAC10
cmd/ailang-worldd TestEpisodeFinishProtected
cmd/ailang-worldd TestEpisodeFinishRecordFailureKeepsSession
cmd/ailang-worldd TestEpisodeFinishRevokeFailureF10
cmd/ailang-worldd TestFinishConfirmOnSurfaceInChrome
cmd/ailang-worldd TestFinishProductionGHArgv
cmd/ailang-worldd TestFinishPromptIsTheGolden
cmd/ailang-worldd TestFinishRepository
cmd/ailang-worldd TestHostTranscriptPathClaude
cmd/ailang-worldd TestHostTranscriptPathCodexMidnightAndAmbiguity
cmd/ailang-worldd TestHostTranscriptRefusesSymlink
cmd/ailang-worldd TestHostTranscriptSizeCap
cmd/ailang-worldd TestHostTranscriptSizeChild
cmd/ailang-worldd TestHostTranscriptStageRemoved
cmd/ailang-worldd TestLaunchInteractiveClaudeAC10
cmd/ailang-worldd TestLaunchInteractiveCodexAC10
cmd/ailang-worldd TestLaunchInteractiveMissingAndNoTask
cmd/ailang-worldd TestLaunchInteractiveRefusals
cmd/ailang-worldd TestLaunchInteractiveScrub
cmd/ailang-worldd TestLaunchInteractiveSecondAfterHeadless
cmd/ailang-worldd TestLaunchInteractiveWallCapIsSessionLeft
cmd/ailang-worldd TestMarketingDocumentedServeSelectsStill
cmd/ailang-worldd TestNeedsYouListsPendingRequests
cmd/ailang-worldd TestNeedsYouNotifiesOnlyWhenAskedOnce
cmd/ailang-worldd TestOperatorFakePresetEligibility
cmd/ailang-worldd TestOperatorFileAllowanceOrigin
cmd/ailang-worldd TestOperatorFilePublicationAdmission
cmd/ailang-worldd TestOperatorFileReadbackMetadata
cmd/ailang-worldd TestOperatorFilesReconcile
cmd/ailang-worldd TestOperatorFinishCardState
cmd/ailang-worldd TestOperatorFinishPushChildLock
cmd/ailang-worldd TestOperatorFinishReadyRoute
cmd/ailang-worldd TestOperatorFinishRetainedWalkthrough
cmd/ailang-worldd TestOperatorFinishRouteWorker
cmd/ailang-worldd TestOperatorFinishWalkthroughInChrome
cmd/ailang-worldd TestOperatorHerdrHandoffAdapter
cmd/ailang-worldd TestOperatorHerdrTerminalFence
cmd/ailang-worldd TestOperatorHerdrUnavailable
cmd/ailang-worldd TestOperatorHerdrWindow
cmd/ailang-worldd TestOperatorLaunchCrashWindow
cmd/ailang-worldd TestOperatorLaunchDispatchRechecks
cmd/ailang-worldd TestOperatorLaunchExit
cmd/ailang-worldd TestOperatorMintRecovery
cmd/ailang-worldd TestOperatorMintRecoveryArgs
cmd/ailang-worldd TestOperatorMintRecoveryLockedRead
cmd/ailang-worldd TestOperatorMintTokenReadback
cmd/ailang-worldd TestOperatorRunnerKernelLock
cmd/ailang-worldd TestOperatorServiceCancelConfirmation
cmd/ailang-worldd TestOperatorServiceConfig
cmd/ailang-worldd TestOperatorServiceEnvironment
cmd/ailang-worldd TestOperatorServiceFence
cmd/ailang-worldd TestOperatorServiceOwnership
cmd/ailang-worldd TestOperatorServicePair
cmd/ailang-worldd TestOperatorServiceStartup
cmd/ailang-worldd TestOperatorServiceUpgradePairFence
cmd/ailang-worldd TestOperatorServiceWriteScope
cmd/ailang-worldd TestOperatorSpawnRefused
cmd/ailang-worldd TestOperatorStartBrowser
cmd/ailang-worldd TestOperatorStartChanged
cmd/ailang-worldd TestOperatorStartCollisions
cmd/ailang-worldd TestOperatorStartFacts
cmd/ailang-worldd TestOperatorStartForwarding
cmd/ailang-worldd TestOperatorStartOnce
cmd/ailang-worldd TestOperatorStartToPRInChrome
cmd/ailang-worldd TestOperatorStartWalkthroughInChrome
cmd/ailang-worldd TestOperatorStatusDisconnected
cmd/ailang-worldd TestOperatorWorktreeDispositionCAS
cmd/ailang-worldd TestOperatorWorktreeWindow
cmd/ailang-worldd TestPasskeyBrowserConfinement
cmd/ailang-worldd TestPasskeyFixtureGeneratorRefuses
cmd/ailang-worldd TestPasskeyPageAbortsAPendingCeremony
cmd/ailang-worldd TestPasskeyPageInChrome
cmd/ailang-worldd TestPasskeyPageRecordsTheFixtures
cmd/ailang-worldd TestProfileInitAilangAndLifecycle
cmd/ailang-worldd TestProfileInitGoRepo
cmd/ailang-worldd TestProfileInitHelp
cmd/ailang-worldd TestProfileInitPackageJSON
cmd/ailang-worldd TestProfileInitPythonUvRepo
cmd/ailang-worldd TestProfileInitQuickstartLineMatchesTheCLI
cmd/ailang-worldd TestProfileInitRefusals
cmd/ailang-worldd TestProfileInitShapesMatchTheMeasuredProfiles
cmd/ailang-worldd TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain
cmd/ailang-worldd TestProfileInitWritesOnceExclusively
cmd/ailang-worldd TestQuickstartAttendedStepsBoxMatchesSection9
cmd/ailang-worldd TestQuickstartRunnerMintRecovery
cmd/ailang-worldd TestQuickstartSection10FlagsMatchTheCLI
cmd/ailang-worldd TestQuickstartSection11FlagsMatchTheCLI
cmd/ailang-worldd TestQuickstartSection18CardMatchesThePage
cmd/ailang-worldd TestQuickstartSection18FlagsMatchTheCLI
cmd/ailang-worldd TestQuickstartSection19MatchesTheBar
cmd/ailang-worldd TestQuickstartSection20MatchesTheFinishFlag
cmd/ailang-worldd TestQuickstartSection22RunsVerbatim
cmd/ailang-worldd TestQuickstartSection9FlagsMatchTheCLI
cmd/ailang-worldd TestQuickstartServiceSectionMatchesTheCLIHelp
cmd/ailang-worldd TestRunExitCodes
cmd/ailang-worldd TestRunRefusesAnAmbientRegistryCredential
cmd/ailang-worldd TestRunnerPathRefusalClasses
cmd/ailang-worldd TestServeExamplesDirDefault
cmd/ailang-worldd TestServeExecFlagsReachTheDaemonConfig
cmd/ailang-worldd TestServeProofFlags
cmd/ailang-worldd TestServeRunCapsFlags
cmd/ailang-worldd TestServeWorkbenchStillFlag
cmd/ailang-worldd TestServeWorkspaceFlags
cmd/ailang-worldd TestSessionMintGrantsExpireWithTheSession
cmd/ailang-worldd TestSurfaceHeadLaneStripInChrome
cmd/ailang-worldd TestSurfaceHeadOnDragsBetweenThreadsAtDisplayedTimeInChrome
cmd/ailang-worldd TestSurfaceHeadOnInspectsExactStateInChrome
cmd/ailang-worldd TestSurfaceHeadOnOpensOlderRecordedPaneInChrome
cmd/ailang-worldd TestSurfaceHeadOnPreviewsRecordedNodeInChrome
cmd/ailang-worldd TestSurfaceHeadOnReleasesGroundDragOverCardInChrome
cmd/ailang-worldd TestSurfaceHeadOnRenderedBuildingsConvergeInChrome
cmd/ailang-worldd TestSurfaceHeadOnSettlesPartialDragInChrome
cmd/ailang-worldd TestSurfaceHeadOnSharesNowCardWithTimelineInChrome
cmd/ailang-worldd TestSurfaceHeadOnTravelsHistoryInChrome
cmd/ailang-worldd TestSurfaceHeadOnUsesSameSceneInChrome
cmd/ailang-worldd TestSurfaceHeadOnUsesSharedRecordedTimeInChrome
cmd/ailang-worldd TestSurfaceHeadsCentersTimelineSelectionInChrome
cmd/ailang-worldd TestSurfaceRecordKindsUseConsistentMarkersInChrome
cmd/ailang-worldd TestVerbBarEpisodeReportInChrome
cmd/ailang-worldd TestVerbBarWhyInChrome
cmd/ailang-worldd TestVerbRouteWhyIsTheCLIs
cmd/ailang-worldd TestWhyBarAdmissionIsTheCLIs
host/agentrun TestAgentrunForwardsSIGTERM
host/agentrun TestAgentrunWallCapKillsDescendants
host/agentrun TestRunObservedBeforeRefusalPreventsStart
host/agentrun TestRunObservedStartedRefusalKillsGroup
host/agentrun TestStartWorkerEnvironmentAndFiles
host/appmanifest TestAllShippedExamplesAreValid
host/appmanifest TestNarrowGrants
host/appmanifest TestParseIsClosed
host/appmanifest TestReadCatalog
host/appmanifest TestShippedExampleIsValid
host/appmanifest TestValidateRefusals
host/broker TestExecLongCancelKillsProcessGroup
host/broker TestExecLongConcurrencyCaps
host/broker TestExecLongCrossEpisodeRefusal
host/broker TestExecLongFallbackCopyAndOutputCapture
host/broker TestExecLongShutdownAbandonsAndCleansUp
host/broker TestExecLongStartCollectFinished
host/broker TestExecLongTimeoutKillsProcessGroup
host/broker TestExecProfileLongTimeout
host/broker TestQuickstartProtectedContract
host/broker TestQuickstartSection10ProfilesLoad
host/daemon TestAGUIBudgetDerivation
host/daemon TestAGUIClientDisconnectReturns
host/daemon TestAGUIEntryValueEqualsLogRoute
host/daemon TestAGUIGlobalCap
host/daemon TestAGUIGoldenRun
host/daemon TestAGUIInputErrors
host/daemon TestAGUIQuickstartControl
host/daemon TestAGUIRESTGapCrossed
host/daemon TestAGUIReadPostureMatchesLog
host/daemon TestAGUIReadStoreSeam
host/daemon TestAGUIRejectsGET
host/daemon TestAGUIResumeExact
host/daemon TestAGUISeesDirectStoreCommit
host/daemon TestAGUISeveranceResumable
host/daemon TestAGUIShutdownEndsRuns
host/daemon TestAGUISlowBodyNeverTruncates
host/daemon TestAGUISlowReaderCutIsResumable
host/daemon TestAGUIStockClientStateResume
host/daemon TestAGUIStoreErrorIsRunError
host/daemon TestApprovalRoutesRefuseForeignHost
host/daemon TestApprovalRoutesRegistered
host/daemon TestApprovePageRoutes
host/daemon TestConfirmPageAssetsServed
host/daemon TestConfirmRoutesRegistered
host/daemon TestConfirmationCardServed
host/daemon TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish
host/daemon TestDecidePageAssets
host/daemon TestDecidePageFieldTable
host/daemon TestExecStartupRefusalTable
host/daemon TestLiveScriptContract
host/daemon TestMCPAmbientExportsAbsent
host/daemon TestMCPCrossSurfaceExactSet
host/daemon TestMCPQuickstartPayloadsVerbatim
host/daemon TestMCPToolsListMatchesAgentCard
host/daemon TestOperatorAdmissionHTTP
host/daemon TestOperatorCardAssets
host/daemon TestOperatorConfirmHTTP
host/daemon TestOperatorConfirmProjection
host/daemon TestOperatorConfirmationAdmissionNeighbours
host/daemon TestOperatorFinishAdmission
host/daemon TestOperatorFinishCardRejectsForeignPRLink
host/daemon TestOperatorFinishLinkedCard
host/daemon TestOperatorHerdrSurface
host/daemon TestOperatorLinksProjection
host/daemon TestOperatorReplayConflicts
host/daemon TestOperatorReviewRefusesForgedCatalogue
host/daemon TestPasskeyPageRoutes
host/daemon TestQuickstartDecisionPacketSection
host/daemon TestRequestsJSONConfirmations
host/daemon TestRequestsJSONConfirmationsGolden
host/daemon TestSeToolsA2AEndToEnd
host/daemon TestSeToolsA2APostEffectFailureIsMapped
host/daemon TestSeToolsE2EBinaryVersions
host/daemon TestSeToolsExamplesSearchWithoutCorpusRefuses
host/daemon TestSeToolsMCPEndToEnd
host/daemon TestSeToolsMCPPostEffectFailureIsLogged
host/daemon TestSeToolsMCPVisibilityFollowsGrants
host/daemon TestSeToolsModuleRootResolvesBareImports
host/daemon TestSeToolsPackageCacheResolvesRegistryImports
host/daemon TestSeToolsQuickstartPayloadsVerbatim
host/daemon TestSeToolsSurfaceTaggedInLog
host/daemon TestSeToolsWorkspaceExecWithoutProfileRefuses
host/daemon TestSupportedWorkbenchQueryTruthTable
host/daemon TestSurfaceAppRoutes
host/daemon TestSurfaceBlobSecurityAndMediaContract
host/daemon TestSurfaceEpisodeBlobServesOnlyVerifiedCommittedOutputs
host/daemon TestSurfaceFollowChrome
host/daemon TestSurfaceFontRoute
host/daemon TestSurfaceLiveChrome
host/daemon TestSurfacePage
host/daemon TestSurfaceScriptRoute
host/daemon TestSurfaceSecurityHeaders
host/daemon TestWorkbenchChromeUsesMockKeychain
host/daemon TestWorkbenchErrorPageInert
host/daemon TestWorkbenchLiveChromeDrill
host/daemon TestWorkbenchLiveCursorCrossesGap
host/daemon TestWorkbenchLiveCursorIsResumable
host/daemon TestWorkbenchLiveQuickstartControl
host/daemon TestWorkbenchLiveScriptRoute
host/daemon TestWorkbenchLiveScriptTag
host/daemon TestWorkbenchLiveStoreError
host/daemon TestWorkbenchNextLinkOverflowGuard
host/daemon TestWorkbenchObjectGrade
host/daemon TestWorkbenchObjectProvenanceWalk
host/daemon TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive
host/daemon TestWorkbenchPacketRefusals
host/daemon TestWorkbenchPacketValidated
host/daemon TestWorkbenchPagingProbeStoreError
host/daemon TestWorkbenchPayloadPreviewBound
host/daemon TestWorkbenchRefusalBranches
host/daemon TestWorkbenchRendersSeededWorldAndTimeline
host/daemon TestWorkbenchRouteIsReadOnly
host/daemon TestWorkbenchSecurityHeaders
host/daemon TestWorkbenchSelectedEntry
host/daemon TestWorkbenchStillAllRegions
host/daemon TestWorkbenchTimelineBound
host/daemon TestWorkbenchTimelinePaging
host/daemon TestWorkbenchWorldPane
host/daemon TestWorkspaceExecEpisodeSelectsItsProfile
host/store TestDisposeOperatorUncertainStepGuards
host/store TestOperatorFinishPushStatus
host/store TestOperatorHerdrHandoff
host/store TestOperatorLaunchProcessStatus
host/store TestOperatorLaunchReceiptLaw
host/store TestOperatorLaunchSession
host/store TestOperatorMintStoreFilesFence
host/store TestOperatorStepReceiptAtLimit
host/store TestReadOperatorWorktreeGuards
host/store TestReserveOperatorWorktreeGuards
host/surfacepage TestA2UIBundleEmbeddedInSurfaceAssets
host/surfacepage TestA2UIRendererAndAppModeStrip
host/surfacepage TestAddressHintsArePinned
host/surfacepage TestApproveModelAdmission
host/surfacepage TestApproveModelBodyGrammar
host/surfacepage TestApproveModelCard
host/surfacepage TestApproveModelRefusesWhatDoesNotDecode
host/surfacepage TestApproveModelSummaries
host/surfacepage TestConfirmCardGolden
host/surfacepage TestConfirmPageAssets
host/surfacepage TestConfirmPageFailsClosed
host/surfacepage TestConfirmPageFieldTable
host/surfacepage TestConfirmPageMessage
host/surfacepage TestConfirmPageRendersText
host/surfacepage TestConfirmPageShowsRefusals
host/surfacepage TestConfirmPageStates
host/surfacepage TestConfirmPageSubmitsAPasskey
host/surfacepage TestConfirmPageSubmitsAnSSHSIG
host/surfacepage TestConfirmationCard
host/surfacepage TestConfirmationCardWire
host/surfacepage TestConfirmedWire
host/surfacepage TestDecideModelListsATwoPacketRequestRefused
host/surfacepage TestDecideModelListsPendingDecisionsOnly
host/surfacepage TestDecideModelTruncation
host/surfacepage TestGlyphsSevenBranes
host/surfacepage TestHeadCameraUsesTimelineGeometry
host/surfacepage TestHistoricalHeadSliceRetainsTheScene
host/surfacepage TestLayoutDeterministic
host/surfacepage TestLayoutGolden
host/surfacepage TestLayoutRigFacts
host/surfacepage TestLinksAndBadges
host/surfacepage TestNeedsYouConfirmationEmbeddedNewline
host/surfacepage TestNeedsYouConfirmationsNonArray
host/surfacepage TestNeedsYouListsConfirmations
host/surfacepage TestNeedsYouListsDecisions
host/surfacepage TestNodeTrajectoryLoadsLazilyAndVerifiesLocalTranscript
host/surfacepage TestOperatorBarStartReview
host/surfacepage TestOperatorCardLinkAllowlist
host/surfacepage TestOperatorCardStatusDisconnected
host/surfacepage TestOperatorDuplicateTap
host/surfacepage TestOperatorFinishBarReview
host/surfacepage TestOperatorHerdrBar
host/surfacepage TestOperatorLinkAllowlist
host/surfacepage TestOperatorLiteralTask
host/surfacepage TestOperatorOtherVerbParity
host/surfacepage TestOperatorPanelLatest
host/surfacepage TestOperatorPanelNetwork
host/surfacepage TestOperatorReconnect
host/surfacepage TestOperatorReviewDetachedLiveness
host/surfacepage TestPreviewScriptMatchesEmbeddedBundle
host/surfacepage TestRelativeTimeBoundaries
host/surfacepage TestSurfaceAppFollow
host/surfacepage TestSurfaceAppMatchesWorkingCopy
host/surfacepage TestSurfaceAppNoRootAttributeSelector
host/surfacepage TestSurfaceAppPure
host/surfacepage TestSurfaceAppShellAssembly
host/surfacepage TestSurfaceAppTextIsSelectable
host/surfacepage TestSurfaceAppVerbs
host/surfacepage TestSurfaceDisplayTitle
host/surfacepage TestSurfaceModelDeterministic
host/surfacepage TestSurfaceModelGolden
host/surfacepage TestSurfaceModelLive
host/surfacepage TestSurfaceModelRules
host/surfacepage TestSurfaceModelServiceLine
host/surfacepage TestSurfaceModelTitles
host/surfacepage TestSurfaceModelToday
host/surfacepage TestSurfaceStackModelGolden
host/surfacepage TestSurfaceStackModelRules
host/surfacepage TestVerbDecidePrefixBoundary
````

### 5.4 Explicit git identity

| Live fixture call | Identity |
|---|---|
| M2 window, inherited `newEpisodeFixture` init commit at `cmd/ailang-worldd/session_new_test.go:43` | `-c user.email=se@example.invalid -c user.name=se` |
| M2 window, inherited `newPresetFixture` feature commit at `cmd/ailang-worldd/preset_test.go:57` | `-c user.email=test@example.invalid -c user.name=test` |
| M3 broker fixture `runGit("commit", "-m", "init")` | `-c user.name=Fixture -c user.email=fixture@invalid` |
| M3 existing Chrome route | Inherited init and feature commands above. Existing worktree finish commits use the explicitly approved fixture committer `Fixture Operator <fixture@example.invalid>` and the pinned fixture Git wrapper. The outcome changes add no commit-creating command. |

## 6. Tools

The tools are stored under `$S` and use Bash 3.2. The apply fence extracts its execution dependencies from this plan. Outside tools compare against `$STATE/base` and do not rerun recorded whole-package base legs.

````bash env.sh
# shellcheck shell=bash
export PATH=/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang"
export WORLD_PKG_AILANG_BIN="$AILANG_BIN" WORLD_REQUIRE_SSH_KEYGEN=1 WORLD_EXEC_NODE=/opt/homebrew/bin/node
export WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.64.1/ailang"
export GOCACHE="$HOME/.cache/ailang-mission-go" GOPROXY=off GIT_OPTIONAL_LOCKS=0
unset GOFLAGS GH_TOKEN GITHUB_TOKEN GH_CONFIG_DIR SSH_AUTH_SOCK
unset AILANG_REGISTRY_API_KEY AILANG_REGISTRY_VALIDATOR AILANG_REGISTRY_API AILANG_REGISTRY
unset WORLD_PASSKEY_RECORD_DIR TMPDIR GOTMPDIR
while IFS='=' read -r name rest; do
  case "$name" in HERDR_*) unset "$name";; esac
done < <(/usr/bin/env)
STATE="$HOME/.ailang/state/world-iter472"
S="$STATE/plan-scratch"
B=99f843a02b476e54cec5b89469ef426928dd92df
BOUNDED="$S/bounded.py"
CHROME_BIN="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
ROW271='^(TestCLIAgainstSeToolsDaemon|TestCLINoGenesisIsNoWorldHead|TestDemoSeedApprovalPacket|TestDemoSeedEndToEnd|TestDemoSeedManifestReferences|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedWhyNamedLinks|TestMarketingStillRoutes)$'

isolated() (
  tree=$1 secs=$2
  shift 2
  alias_dir="$STATE/p"
  test -L "$alias_dir" && test "$(readlink "$alias_dir")" = plan-scratch || exit 2
  dir=$(mktemp -d "$alias_dir/r.XXXXXX") || exit 2
  trap 'rm -rf -- "$dir"' EXIT
  mkdir -m700 "$dir/s" "$dir/c" "$dir/h" || exit 2
  export AILANG_STATE_DIR="$dir/s" AILANG_CACHE_DIR="$dir/c"
  printf 'STATE_LENGTH %s CACHE_LENGTH %s\n' "${#AILANG_STATE_DIR}" "${#AILANG_CACHE_DIR}"
  [ "${#AILANG_STATE_DIR}" -le 60 ] && [ "${#AILANG_CACHE_DIR}" -le 60 ] || exit 2
  if [ "${PLAN_PRIVATE_HOME:-0}" = 1 ]; then export HOME="$dir/h" CFFIXED_USER_HOME="$dir/h"; fi
  cd "$tree" || exit 2
  if [ "${PLAN_STICKY_TMP:-0}" = 1 ]; then
    mkdir "$dir/t" && chmod 1777 "$dir/t" || exit 2
    printf 'TMPDIR_LENGTH %s\n' "$(printf %s "$dir/t" | wc -c | tr -d ' ')"
    env TMPDIR="$dir/t" python3 "$BOUNDED" "$secs" "$@"
  else
    python3 "$BOUNDED" "$secs" "$@"
  fi
)

gotest() {
  local tree=$1 secs=$2
  shift 2
  isolated "$tree" "$secs" go test -count=1 "$@"
  local rc=$?
  printf 'RC=%s\n' "$rc"
  return "$rc"
}
````

````bash accept.sh
#!/bin/bash
set -euo pipefail
TOOL=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOL/env.sh"
T=$1 M=$2 mode=$3
[ "$mode" = fast ] || exit 2
case "$M" in
  M1) cmd='^TestOperatorHerdr(Unavailable|HandoffAdapter)$';;
  M2|M3) cmd='^TestOperatorHerdr(Unavailable|HandoffAdapter|TerminalFence)$';;
  *) exit 2;;
esac
logs=${EXEC_LOG_ROOT:-$S}
mkdir -p "$logs"
export PLAN_STICKY_TMP=1
unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
pkgs='./cmd/ailang-worldd ./host/agentrun ./host/daemon ./host/store ./host/surfacepage'
if [ "$M" = M3 ]; then pkgs="$pkgs ./host/broker"; fi
# Package words are fixed above.
gotest "$T" 300 -timeout 5m -run '^$' $pkgs
isolated "$T" 600 go vet $pkgs
GOOS=linux isolated "$T" 600 go vet $pkgs
gofmt_bad=$(cd "$T" && awk '/\.go$/' "$TOOL/changed-$M" | xargs gofmt -l)
test -z "$gofmt_bad" || { printf '%s\n' "$gofmt_bad"; exit 1; }
"$WORLD_EXEC_NODE" --check "$T/host/surfacepage/app/app.js"
if [ "$M" = M3 ]; then "$WORLD_EXEC_NODE" --check "$T/cmd/ailang-worldd/testdata/passkey_cdp.mjs"; fi

focus() {
  local pkg=$1 selector=$2 name=$3
  local log="$logs/accept-$M-$name.log"
  gotest "$T" 240 -timeout 4m -v -run "$selector" "./$pkg/" > "$log"
  cat "$log"
  grep -q '^--- PASS: ' "$log"
  if grep -q -- '--- SKIP' "$log"; then exit 2; fi
}
focus cmd/ailang-worldd "$cmd" cmd
focus host/store '^(TestOperatorHerdrHandoff|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws)$' store
focus host/surfacepage '^TestOperatorHerdrBar$' surfacepage
if [ "$M" = M3 ]; then
  focus host/daemon '^TestWorkbenchChromeUsesMockKeychain$' daemon
  focus host/broker '^TestExecLongFallbackCopyAndOutputCapture$/^protected-path-check-on-git-snapshot$' broker
fi
printf 'ACCEPT_OK %s fast\n' "$M"
````

````bash snapshot.sh
#!/bin/bash
# snapshot.sh TREE M1|M2|M3. Cumulative snapshot of every file added or changed since the base
# export (repo-relative), plus DELETED, STATUS and MANIFEST.sha256. The two plan files and .git are
# excluded. SNAP_BASE names the base export; SNAP_PARENT overrides $STATE/snap. SNAPSHOT_OK <M> last.
set -euo pipefail
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
case "$M" in M1|M2|M3) ;; *) exit 2;; esac
BASE=${SNAP_BASE:?SNAP_BASE must name the base export}
[ -d "$BASE/cmd" ] || { echo "no base export $BASE"; exit 2; }
D="${SNAP_PARENT:-$STATE/snap}/$M"
[ ! -e "$D" ] && mkdir -p "$D" || { echo "snapshot already exists: $D"; exit 2; }
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s12-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s12.json
list() (cd "$1" && find . -path ./.git -prune -o -type f -print | sed 's|^\./||' | grep -vxF -e "$PLAN1" -e "$PLAN2" | LC_ALL=C sort)
list "$BASE" > "$D/.base"
list "$T" > "$D/.tree"
[ -s "$D/.base" ] && [ -s "$D/.tree" ] || { echo "empty file list"; exit 2; }
: > "$D/STATUS"
comm -13 "$D/.base" "$D/.tree" | while IFS= read -r f; do echo "A $f" >> "$D/STATUS"; done
python3 - "$BASE" "$T" "$D" >> "$D/STATUS" <<'PYTHON' || exit 2
from pathlib import Path
from filecmp import cmp
import sys
base, tree, snapshot = map(Path, sys.argv[1:])
old = set((snapshot / ".base").read_text().splitlines())
new = set((snapshot / ".tree").read_text().splitlines())
for name in sorted(old & new):
    if not cmp(base / name, tree / name, shallow=False):
        print("M", name)
PYTHON
comm -23 "$D/.base" "$D/.tree" > "$D/DELETED"
rm -f "$D/.base" "$D/.tree"
LC_ALL=C sort -k2 -o "$D/STATUS" "$D/STATUS"
while read -r st f; do
  mkdir -p "$D/$(dirname "$f")" && cp -p "$T/$f" "$D/$f" || exit 2
done < "$D/STATUS"
: > "$D/MANIFEST.sha256"
if [ -s "$D/STATUS" ]; then
  (cd "$D" && awk '{print $2}' STATUS | xargs shasum -a 256 > MANIFEST.sha256) || exit 2
  (cd "$D" && shasum -a 256 -c MANIFEST.sha256 > /dev/null) || { echo "manifest does not verify"; exit 2; }
fi
echo "SNAPSHOT_FILES $M status=$(wc -l < "$D/STATUS" | tr -d " ") deleted=$(wc -l < "$D/DELETED" | tr -d " ") manifest=$(wc -l < "$D/MANIFEST.sha256" | tr -d " ")"
echo "SNAPSHOT_OK $M"
````

````bash compare.sh
# shellcheck shell=bash
# Loaded by outside and guards after env.sh; all artifact files are per-leg.
go_leg() {
  local name=$1 base=$2
  shift 2
  local raw="$O/$name.log" rc status=0
  gotest "$T" "$@" > "$raw" 2>&1
  rc=$?
  printf '%s\n' "$rc" > "$O/$name.rc"
  if grep -qE 'panic: test timed out|BOUND EXCEEDED' "$raw"; then
    echo "GUARD $name rc=$rc INSTRUMENT-FAILURE timeout"
    return 2
  fi
  if ! python3 "$S/failset.py" "$raw" "$rc" > "$O/$name.fails" 2> "$O/$name.parser"; then
    cat "$O/$name.parser"
    echo "GUARD $name rc=$rc INSTRUMENT-FAILURE parse"
    return 2
  fi
  cat "$O/$name.parser"
  case "$base" in
    -) base=/dev/null;;
    *)
      if [ ! -f "$STATE/base/$base.fails" ]; then
        echo "GUARD $name rc=$rc INSTRUMENT-FAILURE missing recorded $base"
        return 2
      fi
      base="$STATE/base/$base.fails";;
  esac
  LC_ALL=C sort -u "$base" > "$O/$name.base"
  LC_ALL=C sort -u "$O/$name.fails" -o "$O/$name.fails"
  LC_ALL=C comm -13 "$O/$name.base" "$O/$name.fails" > "$O/$name.new"
  if [ -s "$O/$name.new" ]; then status=1; cat "$O/$name.new"; fi
  printf 'GUARD %s rc=%s base=%s new=%s verdict=%s\n' "$name" "$rc" "$base" \
    "$(wc -l < "$O/$name.new" | tr -d ' ')" "$status"
  return "$status"
}

plain_leg() {
  local name=$1 secs=$2
  shift 2
  isolated "$T" "$secs" "$@" > "$O/$name.log" 2>&1
  local rc=$?
  echo "$rc" > "$O/$name.rc"
  printf 'GUARD %s rc=%s\n' "$name" "$rc"
  return "$rc"
}

summary() {
  local leg rc
  for leg in "$@"; do
    rc=NOT-RUN
    if [ -f "$O/$leg.rc" ]; then read -r rc < "$O/$leg.rc"; fi
    printf 'GUARD_RC %s %s\n' "$leg" "$rc"
    if [ "$rc" = NOT-RUN ]; then bad=1; fi
  done
}
````

````bash guards.sh
#!/bin/bash
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$S/compare.sh"
T=$1 O=$2 mode=${3:-all}
case "$mode" in all|light) ;; *) exit 2;; esac
mkdir -p "$O" || exit 2
unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
export PLAN_STICKY_TMP=1
bad=0
go_leg lawratchet lawratchet-plain 300 -timeout 3m ./host/lawratchet/ || bad=1
go_leg operator-laws - 300 -timeout 3m -v -run '^(TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws)$' ./host/store/ || bad=1
go_leg cmd-roots - 300 -timeout 3m -v -run '^TestSessionRootBudgets$' ./cmd/ailang-worldd/ || bad=1
go_leg store-roots - 300 -timeout 3m -v -run '^TestProductionContextRoots$' ./host/store/ || bad=1
go_leg broker-subprocess - 1200 -timeout 20m -v -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/ || bad=1
# semantic_share asks Git for the tracked inventory. An archive has no .git,
# so point its read-only Git commands at the planner's pinned base index.
if [ -e "$T/.git" ]; then
  plain_leg semantic-check 300 /bin/bash scripts/semantic_share.sh --check || bad=1
  plain_leg semantic-test 300 /bin/bash scripts/test_semantic_share.sh || bad=1
else
  wt=/Users/voightkampff/.ailang-slots/ailang-world/world/plan-1
  gd=$(git -C "$wt" rev-parse --absolute-git-dir) || exit 2
  [ "$(git -C "$wt" rev-parse HEAD)" = "$B" ] || exit 2
  plain_leg semantic-check 300 env GIT_DIR="$gd" GIT_WORK_TREE="$T" /bin/bash scripts/semantic_share.sh --check || bad=1
  plain_leg semantic-test 300 env GIT_DIR="$gd" GIT_WORK_TREE="$T" /bin/bash scripts/test_semantic_share.sh || bad=1
fi
if [ "$mode" = all ]; then
  go_leg verifygate verifygate-plain 1250 -timeout 20m ./host/verifygate/ || bad=1
  go_leg broker broker-plain 1250 -timeout 20m ./host/broker/ || bad=1
fi
python3 "$S/census.py" "$S/st-base" "$T" > "$O/census.log" 2>&1
rc=$?
printf '%s\n' "$rc" > "$O/census.rc"
cat "$O/census.log"
[ "$rc" = 0 ] || bad=1
summary lawratchet operator-laws cmd-roots store-roots broker-subprocess semantic-check semantic-test census
if [ "$mode" = all ]; then
  summary verifygate broker
else
  printf 'PENDING-OUTSIDE verifygate broker: /bin/bash %s/guards.sh %s <OUT> all\n' "$S" "$T"
fi
[ "$bad" = 0 ] && echo GUARDS_OK
exit "$bad"
````

````bash stem-check.sh
#!/bin/bash
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$S/compare.sh"
T=$1 list=$2 O=$3
mkdir -p "$O" || exit 2
unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
export PLAN_STICKY_TMP=1
bad=0
test -s "$list" || exit 2
for pkg in $(awk '{print $1}' "$list" | LC_ALL=C sort -u); do
  safe=${pkg//\//-}
  name="$O/$safe.list"
  gotest "$T" 190 -timeout 3m -list '^Test' "./$pkg/" > "$name" 2>&1 || bad=1
  while read -r p test; do
    if [ "$p" = "$pkg" ] && ! grep -Fxq "$test" "$name"; then
      printf 'MISSING %s %s\n' "$pkg" "$test"
      bad=1
    fi
  done < "$list"
  if [ "$pkg" = host/surfacepage ]; then
    if grep -Fxq TestS12FabricatedStemControl "$name"; then bad=1
    else echo 'MISSING host/surfacepage TestS12FabricatedStemControl (negative control)'; fi
  fi
  pattern=$(awk -v p="$pkg" '$1==p{print $2}' "$list" | paste -sd'|' -)
  ctl=-
  case "$pkg" in
    cmd/ailang-worldd) ctl=cmd-plain;;
    host/daemon) ctl=daemon-plain;;
    host/broker) ctl=broker-plain;;
  esac
  go_leg "stem-$safe" "$ctl" 1000 -timeout 15m -v -run "^($pattern)\$" "./$pkg/" || bad=1
done
[ "$bad" = 0 ] && echo STEM_PRESENCE_OK
echo STEM_CHECK_DONE
exit "$bad"
````

````bash race.sh
#!/bin/bash
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$1 O=$2 mode=${3:-fast}
mkdir -p "$O" || exit 2
unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
export PLAN_STICKY_TMP=1
bad=0
for reading in 1 2 3; do
  for pkg in cmd/ailang-worldd host/daemon host/store host/surfacepage; do
    case "$pkg" in
      cmd/ailang-worldd)
        selector='^TestOperatorHerdr(Unavailable|HandoffAdapter|TerminalFence)$'
        if [ "$mode" = outside ]; then selector='^TestOperatorHerdr'; fi;;
      host/daemon)
        selector='^TestWorkbenchChromeUsesMockKeychain$'
        if [ "$mode" = outside ]; then selector='^(TestWorkbenchChromeUsesMockKeychain|TestOperatorHerdrSurface)$'; fi;;
      host/store) selector='^TestOperatorHerdrHandoff$';;
      host/surfacepage) selector='^TestOperatorHerdrBar$';;
    esac
    raw="$O/${pkg//\//-}-$reading.log"
    printf 'RACE %s %s ' "$pkg" "$reading"
    uptime
    if [ "$pkg" = cmd/ailang-worldd ]; then
      gotest "$T" 260 -race -v -timeout 4m -skip "$ROW271" -run "$selector" "./$pkg/" > "$raw" 2>&1 || bad=1
    else
      gotest "$T" 260 -race -v -timeout 4m -run "$selector" "./$pkg/" > "$raw" 2>&1 || bad=1
    fi
    grep -E '^--- (PASS|FAIL|SKIP):' "$raw" || bad=1
  done
done
python3 - "$O" "$mode" <<'PY' || bad=1
from pathlib import Path
import re, sys
root, mode = Path(sys.argv[1]), sys.argv[2]
bad = False
for package, cap in [("cmd-ailang-worldd", 12), ("host-daemon", 10), ("host-store", None), ("host-surfacepage", None)]:
    rows = {}
    totals = []
    for k in range(1, 4):
        raw = (root / f"{package}-{k}.log").read_text()
        names = re.findall(r"^--- PASS: (\w+) \((\d+\.\d+)s\)$", raw, re.M)
        if not names or "--- SKIP" in raw or "RC=0\n" not in raw:
            bad = True
        totals.append(sum(float(s) for _, s in names))
        for test, secs in names:
            rows.setdefault(test, []).append(float(secs))
    print("RACE_DELTA", package, "new-row-seconds", totals, "min", min(totals), "cap", cap, "mode", mode)
    for test, readings in rows.items():
        print("RACE_TEST", package, test, readings, "min", min(readings))
    bad |= cap is not None and min(totals) > cap
sys.exit(bad)
PY
echo RACE_DONE
exit "$bad"
````

````bash race-other.sh
#!/bin/bash
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$1 O=$2
mkdir -p "$O" || exit 2
unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
export PLAN_STICKY_TMP=1
bad=0
for pkg in host/agentrun host/broker; do
  case "$pkg" in
    host/agentrun) selector='^TestRunObserved(BeforeRefusalPreventsStart|StartedRefusalKillsGroup)$';;
    host/broker) selector='^TestExecLongFallbackCopyAndOutputCapture$/^protected-path-check-on-git-snapshot$';;
  esac
  for i in 1 2 3; do
    if [ "$((i % 2))" -eq 1 ]; then sides='base stage'; else sides='stage base'; fi
    for side in $sides; do
      tree="$S/st-base"
      if [ "$side" = stage ]; then tree="$T"; fi
      raw="$O/${pkg//\//-}-$i-$side.log"
      printf 'RACE %s %s %s ' "$pkg" "$i" "$side"
      uptime
      gotest "$tree" 250 -race -v -timeout 4m -run "$selector" "./$pkg/" > "$raw" 2>&1 || bad=1
      grep -E '^--- (PASS|FAIL|SKIP):' "$raw" || bad=1
    done
  done
done
python3 - "$O" <<'PY' || bad=1
from pathlib import Path
import re,sys
o=Path(sys.argv[1])
for pkg in ("host-agentrun","host-broker"):
    sides={}
    for side in ("base","stage"):
        totals=[]
        for i in range(1,4):
            text=(o/f"{pkg}-{i}-{side}.log").read_text()
            names=re.findall(r"^--- PASS: \w+ \(([\d.]+)s\)$",text,re.M)
            if not names or "RC=0\n" not in text: raise SystemExit(2)
            totals.append(sum(map(float,names)))
        sides[side]=totals
    print("RACE_DELTA",pkg,sides,"min_delta",round(min(sides["stage"])-min(sides["base"]),3))
PY
echo RACE_OTHER_DONE
exit "$bad"
````

````bash chrome-pair.sh
#!/bin/bash
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
base=$1 stage=$2 pkg=$3 list=$4 n=$5 out=$6
test "$n" -ge 3 && test -s "$list" || exit 2
mkdir -p "$out" || exit 2
names=$(paste -sd'|' "$list")
export WORLD_CHROME="$CHROME_BIN" WORLD_REQUIRE_PASSKEY_BROWSER=1 PLAN_PRIVATE_HOME=1 PLAN_STICKY_TMP=1
bad=0
for k in $(seq 1 "$n"); do
  if [ $((k % 2)) = 1 ]; then order="base stage"; else order="stage base"; fi
  for side in $order; do
    tree=$base
    if [ "$side" = stage ]; then tree=$stage; fi
    raw="$out/$k-$side.log"
    uptime | tee "$out/$k-$side.uptime"
    start=$(date +%s)
    gotest "$tree" 2650 -timeout 42m -v -run "^($names)\$" "./$pkg/" > "$raw" 2>&1
    rc=$?
    fail="$out/$k-$side.fails"
    if ! python3 "$S/failset.py" "$raw" "$rc" > "$fail"; then bad=1; fi
    if grep -Eq -- '--- SKIP|panic: test timed out|BOUND EXCEEDED' "$raw"; then
      echo "INSTRUMENT-FAILURE $pkg $side $k skip/timeout"
      bad=1
    fi
    printf 'READING %s %s %s secs=%s rc=%s\n' "$pkg" "$k" "$side" "$(($(date +%s)-start))" "$rc"
  done
  LC_ALL=C comm -13 "$out/$k-base.fails" "$out/$k-stage.fails" > "$out/$k.new"
  if [ -s "$out/$k.new" ]; then cat "$out/$k.new"; bad=1; fi
done
echo PAIRS_DONE
exit "$bad"
````

````bash outside.sh
#!/bin/bash
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$S/compare.sh"
T=$1 M=$2 mode=${3:-focused}
case "$M" in M1|M2|M3) ;; *) exit 2;; esac
O=$(mktemp -d "$S/out-$M-$mode.XXXXXX") || exit 2
export PLAN_STICKY_TMP=1
unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
echo "OUTSIDE_LOG_ROOT $O"
bad=0
case "$mode" in
  focused)
    go_leg herdr-surface - 310 -timeout 5m -v -run '^TestOperatorHerdrSurface$' ./host/daemon/ || bad=1
    if [ "$M" != M1 ]; then
      go_leg herdr-window - 310 -timeout 5m -v -run '^TestOperatorHerdrWindow$' ./cmd/ailang-worldd/ || bad=1
    fi
    /bin/bash "$S/stem-check.sh" "$T" "$S/stem-list-$M.txt" "$O/stem" || bad=1
    ;;
  whole)
    /bin/bash "$S/guards.sh" "$T" "$O/guards" all || bad=1
    go_leg cmd-plain cmd-plain 2800 -timeout 45m ./cmd/ailang-worldd/ || bad=1
    go_leg cmd-race cmd-race 2800 -race -timeout 45m -skip "$ROW271" ./cmd/ailang-worldd/ || bad=1
    go_leg daemon-plain daemon-plain 2800 -timeout 45m ./host/daemon/ || bad=1
    go_leg daemon-race daemon-race 2800 -race -timeout 45m ./host/daemon/ || bad=1
    summary cmd-plain cmd-race daemon-plain daemon-race
    ;;
  chrome)
    for pkg in cmd/ailang-worldd host/daemon; do
      file="$S/chrome-${pkg//\//-}.txt"
      /bin/bash "$S/chrome-pair.sh" "$S/st-base" "$T" "$pkg" "$file" 3 "$O/${pkg//\//-}" || bad=1
    done
    ;;
  *) exit 2;;
esac
echo ALL_DONE
exit "$bad"
````

````bash named-mutants.sh
#!/bin/bash
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$1 M=$2 mode=${3:-fast}
case "$M" in M1|M2|M3) ;; *) exit 2;; esac
case "$mode" in fast|outside) ;; *) exit 2;; esac
if [ "$#" -ge 3 ]; then shift 3; else shift 2; fi
exec python3 "$S/mut.py" "$T" "$M" "$mode" "$@"
````

````bash rehearse.sh
#!/bin/bash
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
R="$S/rehearsals.txt"
: > "$R"
bad=0
run() {
  local name=$1 expected=$2
  shift 2
  "$@" > "$S/$name.rehearse.log" 2>&1
  local rc=$?
  printf 'BASH_REHEARSAL %s rc=%s expected=%s\n' "$name" "$rc" "$expected" | tee -a "$R"
  if [ "$rc" != "$expected" ]; then bad=1; fi
}
for script in env.sh accept.sh snapshot.sh compare.sh guards.sh stem-check.sh outside.sh race.sh chrome-pair.sh named-mutants.sh apply.sh commit-M1.sh commit-M2.sh commit-M3.sh rehearse.sh; do
  run "$script-syntax" 0 /bin/bash -n "$S/$script"
done
test -f "$S/stem-negative.log" && grep -q '^MISSING host/surfacepage TestS12FabricatedStemControl' "$S/stem-negative.log" || bad=1
printf '%s\n' 'host/surfacepage TestOperatorHerdrBar' > "$S/stem-rehearse-one.txt"
run stem-check-runtime 0 /bin/bash "$S/stem-check.sh" "$S/st-M3" "$S/stem-rehearse-one.txt" "$S/stem-rehearse-one"
run chrome-pair-reject-two-pairs 2 /bin/bash "$S/chrome-pair.sh" "$S/st-base" "$S/st-M3" host/daemon "$S/chrome-host-daemon.txt" 2 "$S/chrome-rehearse"
run outside-reject-unknown-mode 2 /bin/bash "$S/outside.sh" "$S/st-M3" M3 rehearsal-sandbox
run env-isolated-runtime 0 /bin/bash -c '. "$1/env.sh"; isolated "$2" 30 /usr/bin/true' repro "$S" "$S/st-M3"
for m in M1 M2 M3; do
  run "commit-$m-fast-runtime" 0 env PLAN_COMMIT_REHEARSE=1 /bin/bash "$S/commit-$m.sh" "$S/st-$m"
done
printf 'BASH_REHEARSAL apply.sh extracted-verbatim %s\n' "$(grep '^FINAL_APPLY_RC' "$S/apply-rehearse.log" | tail -1)" | tee -a "$R"
printf 'BASH_REHEARSAL accept.sh snapshot.sh runtime %s\n' "$(grep -c '^ROUND_TRIP_OK' "$S/apply-rehearse.log") stages passed" | tee -a "$R"
printf 'BASH_REHEARSAL named-mutants.sh runtime %s\n' "$(grep '^NAMED_MUTANTS_MATCH' "$S/named-fast.log")" | tee -a "$R"
printf 'BASH_REHEARSAL race.sh runtime %s\n' "$(grep '^RACE_DONE' "$S/race-fast.log")" | tee -a "$R"
printf '%s\n' 'BASH_REHEARSAL guards.sh and compare.sh light rc=1 (AC10 loopback UNINFORMATIVE UNDER SANDBOX, all other rc=0)' | tee -a "$R"
exit "$bad"
````

````python bounded.py
import os, signal, subprocess, sys
p = subprocess.Popen(sys.argv[2:], start_new_session=True)
try:
    sys.exit(p.wait(timeout=int(sys.argv[1])))
except subprocess.TimeoutExpired:
    os.killpg(p.pid, signal.SIGKILL)
    p.wait()
    print("BOUND EXCEEDED", file=sys.stderr)
    sys.exit(124)
````

````python failset.py
import re
import sys
from pathlib import Path

prefix = 'github.com/sunholo-data/ailang-world/'
def parse(lines):
    pending = []
    tests = set()
    packages = set()
    for line in lines:
        m = re.match(r'^--- FAIL: ([^/\s]+) \(', line)
        if m:
            pending.append(m[1])
        m = re.match(r'^(FAIL|ok)\s+(' + re.escape(prefix) + r'\S+)', line)
        if m:
            pkg = m[2].removeprefix(prefix)
            packages.add(pkg)
            if m[1] == 'FAIL':
                if not pending:
                    raise ValueError('unattributed package failure: ' + pkg)
                tests.update((pkg, t) for t in pending)
            elif pending:
                raise ValueError('test failure without matching failed package')
            pending.clear()
    if pending:
        raise ValueError('test failure with no package summary')
    return tests, packages

control, _ = parse(['--- FAIL: TestParserPositive (0.00s)', 'FAIL\t' + prefix + 'host/store\t0.001s'])
if control != {('host/store', 'TestParserPositive')}:
    sys.exit('fail-set parser control failed')
print('FAILSET_CONTROL host/store TestParserPositive', file=sys.stderr)
tests, packages = parse(Path(sys.argv[1]).read_text(errors='replace').splitlines())
if not packages or (int(sys.argv[2]) != 0 and not tests):
    sys.exit('INSTRUMENT FAILURE: no package summary or nonzero rc with empty fail set')
for pkg, name in sorted(tests):
    print(pkg, name)
````

````python stem-inventory.py
"""List named tests by changed stem and independent pinned-surface readers."""
import re
import sys
from pathlib import Path
tree, changed = map(Path, sys.argv[1:])
items = changed.read_text().splitlines()
if not items:
    raise SystemExit("empty changed inventory")
out = set()
def tests(p):
    return re.findall(r"^func (Test\w+)\(t \*testing\.T\)", p.read_text(), re.M)
for item in items:
    path = Path(item)
    parent = path.parent
    if "testdata" in path.parts:
        parent = Path(*path.parts[:path.parts.index("testdata")])
    elif path.suffix == ".js" and str(parent) == "host/surfacepage/app":
        parent = parent.parent
    stem = re.sub(r"_(darwin|linux)$", "", path.stem.removesuffix("_test"))
    for source in (tree / parent).glob("*_test.go"):
        other = source.name.removesuffix("_test.go")
        if other == stem or other.startswith(stem + "_"):
            out.update((str(parent), t) for t in tests(source))
# Tests that read the runbook, pin CSS/JS/hash/assets, and exercise finish status
# bind at packages other than docs and app. Keep an affirmative path for each.
for zone in ("cmd", "host", "scripts"):
    for source in (tree / zone).rglob("*_test.go"):
        raw = source.read_text()
        parent = str(source.parent.relative_to(tree))
        pins = re.search(r"QUICKSTART\.md|TestFinishProductionGHArgv|local commit.{0,50}retained|Finish outcome uncertain|PR confirmation.{0,50}(issued|verified|expired)|Finish retained", raw)
        assets = parent == "host/surfacepage" and re.search(r"AppScript|app\.js|card\.js|OperatorCardScript|Content-Security-Policy|sha256|golden|SHA256", raw)
        assets = assets or parent == "host/daemon" and re.search(r"Content-Security-Policy|AppScript|app\.js|card\.js|OperatorCardScript", raw)
        chrome = any(Path(x).name == "passkey_cdp.mjs" for x in items) and parent == "cmd/ailang-worldd" and "startPasskeyBrowser" in raw
        if pins or assets or chrome:
            out.update((parent, t) for t in tests(source))
for pkg, test in sorted(out):
    print(pkg, test)
````

````python census.py
"""Compare production process and authority roots. The herdr caller is the positive control."""
import re
import sys
from pathlib import Path
base, tree = map(Path, sys.argv[1:])
scans = {
    "exec command sites": r"(?:\bexec|\bosexec)\.Command(?:Context)?\(",
    "context roots": r"(?<![\w.])context\.(?:Background|TODO)\(",
    "action-state update sites": r"UPDATE operator_actions\s+SET state",
    "herdr adapter toolprobe caller": r"return toolprobe\.OutputEnv\(ctx, h\.Binary",
    "herdr ticket exclusive open": r"os\.OpenFile\(path, os\.O_WRONLY\|os\.O_CREATE\|os\.O_EXCL\|syscall\.O_NOFOLLOW, 0600\)",
    "herdr ticket consume unlink": r"os\.Remove\(e\.herdrTicket\(row\.ID\)\)",
    "herdr handoff reservation key": r'Kind: "herdr-handoff", Identity: mintFact\(a, "launch_destination"\), Version: 1',
    "herdr typed pane run": r'call\(ctx, "pane", "run", job\.config\.Herdr\.Pane',
    "herdr pane metadata write": r'call\(ctx, "pane", "report-metadata", h\.Pane',
    "dispatchOperatorHerdr call": r"return e\.dispatchOperatorHerdr\(",
    "interactive worker call": r"return realServiceEnv\(\)\.runOperatorHerdrWorker\(",
}
def prod(root):
    return "\n".join(p.read_text() for sub in ("cmd", "host") for p in (root / sub).rglob("*.go")
                     if not p.name.endswith("_test.go") and "testdata" not in p.parts)
before, after = prod(base), prod(tree)
operator = (tree / "cmd/ailang-worldd/operator_herdr.go").read_text()
if not re.search(scans["herdr adapter toolprobe caller"], operator):
    raise SystemExit("positive control missing")
print("CENSUS_CONTROL toolprobe.OutputEnv(ctx, h.Binary ...)")
for name, pat in scans.items():
    a, b = [len(re.findall(pat, x)) for x in (before, after)]
    print(f"CENSUS {name}: {a} -> {b}")
    expected = 0 if name in ("exec command sites", "context roots", "action-state update sites", "herdr ticket exclusive open") else 2 if name == "herdr handoff reservation key" else 1
    # Exclusive-open pattern is shared by other exact file writers. Scope the
    # positive assertion to this new adapter; the whole count is still reported.
    if name == "herdr ticket exclusive open":
        if len(re.findall(pat, operator)) != 1:
            raise SystemExit(name)
    elif b-a != expected:
        raise SystemExit(name)
print("CENSUS_OK")
````

````python mut.py
"""Measure exact staged edits on a disposable tree and restore bytes after each edit."""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

source, milestone, mode, *only = sys.argv[1:]
source = Path(source).resolve()
scratch = Path(__file__).resolve().parent
rules = json.loads((scratch/"named-mutants.json").read_text())
selected = [r for r in rules if r["stage"] <= milestone and (not only or r["id"] in only)]
if not selected or len({r["id"] for r in rules}) != len(rules):
    raise SystemExit("missing rows or duplicate ids")
if only and set(only) != {r["id"] for r in selected}:
    raise SystemExit("requested mutant not selected")
work = Path(tempfile.mkdtemp(prefix="rt-mut-", dir=scratch))
tree = work/"tree"
shutil.copytree(source, tree, symlinks=True, ignore=shutil.ignore_patterns(".git"))
logs = work/"logs"
logs.mkdir()
ledger = work/"mutants.ledger"
print("MUTANT_LEDGER", ledger, flush=True)

def digest(b):
    return hashlib.sha256(b).hexdigest()

def fx(package, selector, chrome=False):
    env = dict(os.environ, PLAN_STICKY_TMP="1")
    env.pop("WORLD_CHROME", None)
    env.pop("WORLD_REQUIRE_PASSKEY_BROWSER", None)
    if chrome:
        env.update(WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
                   WORLD_REQUIRE_PASSKEY_BROWSER="1", PLAN_PRIVATE_HOME="1")
    return subprocess.run(
        ["/bin/bash","-c",'. "$1/env.sh"; shift; gotest "$@"',"mutant",str(scratch),
         str(tree),"340","-timeout","5m","-v","-run",selector,"./"+package+"/"],
        env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
    )

def outcome(output, rc, name, test_mode):
    statuses = re.findall(r"^\s*--- (PASS|FAIL|SKIP): (\S+) \(",output,re.M)
    row = [(s,n) for s,n in statuses if n == name]
    if "panic: test timed out" in output or "BOUND EXCEEDED" in output or not row:
        return "INSTRUMENT-FAILURE"
    if any(s == "SKIP" for s,n in statuses):
        return "INSTRUMENT-FAILURE" if test_mode == "chrome" else "SKIPPED"
    if rc and any(s == "FAIL" for s,_ in row):
        return "KILLED"
    if rc == 0 and any(s == "PASS" for s,_ in row):
        return "SURVIVED"
    return "INSTRUMENT-FAILURE"

assert outcome("=== RUN   TestParser\n--- FAIL: TestParser (0.00s)",1,"TestParser","fast") == "KILLED"
assert outcome("=== RUN   TestParser\n--- PASS: TestParser (0.00s)",0,"TestParser","fast") == "SURVIVED"
assert outcome("FAIL package [build failed]",1,"TestParser","fast") == "INSTRUMENT-FAILURE"
print("MUTANT_PARSER_CONTROL fired killed-lived-build",flush=True)
bad = 0
for r in selected:
    id, pkg, name, selector = (r[key] for key in ("id","pkg","name","selector"))
    saved = {}
    detail = ""
    if r["mode"] == "historical":
        status = r["expect"]
        detail = r["reason"]
    else:
        status = "INSTRUMENT-FAILURE"
        try:
            changed = {}
            for file, prior, replacement in r["edits"]:
                path = tree/file
                if path not in saved:
                    saved[path] = path.read_bytes()
                    changed[path] = saved[path].decode()
                n = changed[path].count(prior)
                if n != 1:
                    raise ValueError(f"{file} pattern_count={n}")
                changed[path] = changed[path].replace(prior, replacement,1)
            for path, body in changed.items():
                path.write_text(body)
                if digest(saved[path]) == digest(path.read_bytes()):
                    raise ValueError(f"{path} hash unchanged")
            c = fx(pkg,"^$")
            (logs/(id+".compile")).write_text(c.stdout)
            if c.returncode:
                raise ValueError("uncompiled edit (see .compile)")
            if mode != "outside" and r["mode"] in ("outside","chrome"):
                status = "PENDING-OUTSIDE"
                detail = f'compiled; /bin/bash {scratch}/named-mutants.sh {source} {milestone} outside {id}'
            else:
                run = fx(pkg,selector,r["mode"] == "chrome")
                (logs/(id+".log")).write_text(run.stdout)
                status = outcome(run.stdout,run.returncode,name,r["mode"])
                if status == "SURVIVED" and r["expect"] == "EQUIVALENT-PROVEN":
                    status, detail = "EQUIVALENT-PROVEN", r["reason"]
                if status == "KILLED":
                    msgs = [x.strip() for x in run.stdout.splitlines() if re.search(r"\.go:\d+:|AssertionError|panic:",x)]
                    if msgs:
                        detail = "first failure at named row: "+msgs[0][:240]
        except (ValueError,OSError) as exc:
            detail = str(exc)
        finally:
            for path, orig in saved.items():
                path.write_bytes(orig)
                assert digest(orig) == digest(path.read_bytes())
    line = f"{id} {status} {name}"
    print(line,flush=True)
    with ledger.open("a") as out:
        out.write(f"{line} \t{selector}\t{detail}\n")
    if status != "PENDING-OUTSIDE" and status != r["expect"]:
        print(f"MUTANT_MISMATCH {id} expected={r['expect']} detail={detail}",flush=True)
        bad = 1
if not bad:
    print("NAMED_MUTANTS_MATCH",flush=True)
print("ALL_DONE",flush=True)
raise SystemExit(bad)
````

````python make-mutants.py
import json
from pathlib import Path
import sys
S=Path(sys.argv[1])
m=[]
cmd="cmd/ailang-worldd"
host="host/store"
http="host/daemon"
surf="host/surfacepage"
def row(stage, id, pkg, name, file, a, b, mode="fast", expect="KILLED", reason=""):
    selector="/".join(f"^{bit}$" for bit in name.split("/"))
    edits=[[file,a,b]] if file else []
    m.append(dict(stage=stage, id=id, pkg=pkg, name=name, selector=selector, mode=mode, expect=expect, reason=reason, edits=edits))
p=f"{cmd}/operator_herdr.go"
u="TestOperatorHerdrUnavailable"
a="TestOperatorHerdrHandoffAdapter"
h="TestOperatorHerdrHandoff"
v="TestOperatorHerdrSurface"
w="TestOperatorHerdrWindow"
row("M1","m1-missing-executable",cmd,u+"/executable",p,"if h == nil || !h.executable(c) {","if h == nil {")
row("M1","m1-missing-socket",cmd,u+"/socket",p,"if !h.socket(c) {","if false && !h.socket(c) {")
row("M1","m1-version-unchecked",cmd,u+"/version",p,'reply.Result.Snapshot.Version != "0.9.3"','reply.Result.Snapshot.Version == "0.0.0"')
row("M1","m1-workspace-unchecked",cmd,u+"/workspace",p,"if workspaces != 1 || panes != 1 {","if false && (workspaces != 1 || panes != 1) {")
row("M1","m1-herdr-environment-leak",cmd,u+"/ready",p,'"PATH=" + runnerSystemPath}', '"PATH=" + runnerSystemPath, "HERDR_SOCKET_PATH=fake-leak"}')
row("M1","m1-ticket-mode-public",cmd,a,p,"syscall.O_NOFOLLOW, 0600)","syscall.O_NOFOLLOW, 0644)")
row("M1","m1-ticket-overwrite",cmd,a,p,"os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW","os.O_CREATE|syscall.O_NOFOLLOW")
row("M1","m1-opaque-id-bypass",cmd,a,p,"if h == nil || !verbs.ValidOperatorActionID(id) {","if h == nil {")
row("M1","m1-metadata-flags-before-pane",cmd,a,p,'"report-metadata", h.Pane, "--source", "ailang-world", "--token", "run="+id','"report-metadata", "--source", "ailang-world", "--token", "run="+id, h.Pane')
row("M1","m1-typed-argv-changed",cmd,a,p,'+" operator-herdr-worker "+id','+" operator-herdr-worker --other "+id')
row("M1","m1-pane-reservation-dropped",host,h,f"{host}/operator_launch.go",'''if !a.Options.Headless {
		key := OperatorStepKey{Action: current.CAS''','''if false && !a.Options.Headless {
		key := OperatorStepKey{Action: current.CAS''')
row("M1","m1-receipt-dropped",host,h,f"{host}/operator_launch.go",'if terminal == "succeeded" && !a.Options.Headless {','if terminal == "succeeded" && a.Options.Headless {')
row("M1","m1-grant-spawn-read-rejects-handoff",host,h,f"{host}/operator_mint.go","launchStage && !a.Options.Headless,","launchStage && a.Options.Headless,")
row("M1","m1-history-mode-unchecked",host,h,f"{host}/operator_launch.go","history.Mode != mode","false && history.Mode != mode")
row("M1","m1-unbound-worktree",host,h,f"{host}/operator_worktree.go","!admittedOperatorStart(action)","!action.Options.Headless")
row("M1","m1-unbound-mint",host,h,f"{host}/operator_mint.go","!admittedOperatorStart(a)","!a.Options.Headless")
row("M1","m1-unbound-files",host,h,f"{host}/operator_files.go","!admittedOperatorStart(action)","!action.Options.Headless")
row("M1","m1-js-rejects-herdr",surf,"TestOperatorHerdrBar",f"{surf}/app/app.js","argv.length === 7 || (argv.length === 8 && argv[7] === '--headless')","argv.length === 8 && argv[7] === '--headless'")
row("M1","s12-m1-must-live",host,h,f"{host}/operator_launch.go","// consumes the exact prepared snapshot","// uses the exact prepared snapshot",expect="SURVIVED")
row("M1","m1-card-preflight-elided",http,v+"/executable",f"{http}/surface_operator.go",'if herdr.Block != "" {','if false && herdr.Block != "" {',"outside")
row("M1","m1-blocker-hidden",http,v+"/socket",f"{http}/surface_operator.go","errors.Is(err, errOperatorFinishChanges), errors.As(err, &herdr):","errors.Is(err, errOperatorFinishChanges), false && errors.As(err, &herdr):","outside")
row("M1","m1-post-blocker-hidden",http,v+"/version",f"{http}/surface_operator.go","case errors.As(err, &herdr):","case false && errors.As(err, &herdr):","outside")
row("M1","m1-policy-still-headless",http,v+"/executable",f"{http}/surface_operator.go","p.HandoffProven = true","p.HandoffProven = false","outside")
row("M1","m1-mode-unsigned",http,v,f"{host}/operator_review.go","Headless: herdr == nil","Headless: true","outside")
row("M1","m1-card-destination-hidden",http,v,f"{http}/surface_operator_read.go",'if fact.Name == "launch_destination" {','if fact.Name == "bad_destination" {',"outside")
row("M1","m1-confirm-refuses-interactive",http,v,f"{http}/surface_operator_confirm.go",'return f.Name == "launch_destination" && f.Value != ""','return f.Name == "unavailable_destination" && f.Value != ""',"outside")
row("M2","m2-send-before-reserve",cmd,w,f"{cmd}/operator_launch.go","return db.ReserveOperatorLaunch(ctx, current, job.secret, in.proof, src.clock)","return nil","outside")
row("M2","m2-pane-run-repeated",cmd,w+"/lost-reply-no-receipt",p,"return observeOperatorHerdr(ctx, job, call)",'''_, _ = call(ctx, "pane", "run", job.config.Herdr.Pane, shellQuote(e.paths.Binary)+" operator-herdr-worker "+id)
	return observeOperatorHerdr(ctx, job, call)''',"outside")
row("M2","m2-empty-reply-confirmed",cmd,w,p,'if err != nil || launch.Phase != "observed" || launch.NoSpawn {\n\t\treturn errOperatorHerdrUncertain','if err != nil || launch.Phase != "observed" || launch.NoSpawn {\n\t\treturn nil',"outside")
row("M2","m2-ignore-terminal-id",cmd,w+"/lost-reply-exact-receipt/other-terminal",p," && p.Terminal == h.Terminal","", "outside")
row("M2","m2-ignore-metadata",cmd,w+"/lost-reply-exact-receipt/missing-tokens",p,' && p.Tokens["run"] == run',"","outside")
row("M2","m2-ignore-exact-receipt",cmd,w+"/lost-reply-exact-receipt",p,'receipt.Status != "launched"','receipt.Status == "launched"',"outside")
row("M2","m2-stale-ticket",cmd,w+"/stale-ticket",p,"e.terminal.now() >= row.ExpiresAt","e.terminal.now() > row.ExpiresAt","outside")
row("M2","m2-foreign-ticket",cmd,w+"/foreign-ticket",p,'launch.Key.Identity != id+":"+strings.TrimPrefix(serviceHash(job.secret[:]), "sha256:")','launch.Key.Identity == "impossible"',"outside")
row("M2","m2-ticket-retained",cmd,w+"/lost-reply-exact-receipt",f"{cmd}/operator_launch.go","return os.Remove(e.herdrTicket(row.ID))","return nil","outside")
row("M2","m2-agent-inherits-herdr",cmd,w+"/lost-reply-exact-receipt",f"{cmd}/operator_launch.go","env := launchOperatorEnvironment(c, in.token)",'env := append(launchOperatorEnvironment(c, in.token), "HERDR_SOCKET_PATH="+os.Getenv("HERDR_SOCKET_PATH"))',"outside")
row("M2","m2-worker-tty-bypass",cmd,"TestOperatorHerdrTerminalFence",p,'if err != nil {\n\t\treturn serviceMessage(out, "herdr blocked: terminal"','if false && err != nil {\n\t\treturn serviceMessage(out, "herdr blocked: terminal"')
row("M2","m2-no-adoption",cmd,w+"/lost-reply-exact-receipt",p,"return observeOperatorHerdr(ctx, job, call)","_ = observeOperatorHerdr(ctx, job, call)\n\treturn errOperatorHerdrUncertain","outside",expect="SURVIVED",reason="The fake delivers the receipt after runHerdrPane returns; the row calls the same read-only reconciler explicitly. A comment-only control also runs on M2.")
# The normal path may return uncertain before asynchronous receipt delivery; that return is
# intentionally outside the adopt oracle. Keep a conventional must-live comment control.
m.pop()
row("M2","s12-m2-must-live",cmd,a+"/missing-pane",p,"A transport error cannot prove non-execution.","A transport failure cannot prove non-execution.",expect="SURVIVED")
row("M3","m3-workbench-real-keychain",http,"TestWorkbenchChromeUsesMockKeychain",f"{http}/workbench_live_chrome_test.go",' "--use-mock-keychain",','')
row("M3","m3-workbench-inherits-home",http,"TestWorkbenchChromeUsesMockKeychain",f"{http}/workbench_live_chrome_test.go",'"HOME="+filepath.Join(root, "home"),','"HOME="+os.Getenv("HOME"),')
row("M3","m3-git-auto-maintenance", "host/broker","TestExecLongFallbackCopyAndOutputCapture/protected-path-check-on-git-snapshot","host/broker/exec_long_test.go",'runGit("config", "--local", "maintenance.auto", "false")','runGit("config", "--local", "maintenance.auto", "true")')
row("M3","m3-git-auto-gc", "host/broker","TestExecLongFallbackCopyAndOutputCapture/protected-path-check-on-git-snapshot","host/broker/exec_long_test.go",'runGit("config", "--local", "gc.auto", "0")','runGit("config", "--local", "gc.auto", "1")')
chrome="TestOperatorStartToPRInChrome/lost-reply-reconnect"
for id, old, new in [
    ("p9","StdoutOk: passed,","StdoutOk: false,"),
    ("m3-compile-ok","CompileOk: passed,","CompileOk: false,"),
    ("m3-stdout-head","StdoutHead: clipOutcomeHead(r.Stdout)","StdoutHead: clipOutcomeHead(\"\")"),
    ("m3-stderr-head","StderrHead: clipOutcomeHead(r.Stderr)","StderrHead: clipOutcomeHead(\"\")"),
    ("p11",'GraderVersion: "trial-grader/1"','GraderVersion: "trial-grader/0"'),
]:
    row("M3",id,cmd,chrome,f"{cmd}/episode_finish.go",old,new,"chrome")
row("M3","m3-chrome-must-live",cmd,chrome,f"{cmd}/testdata/passkey_cdp.mjs","a scratch HOME","a private HOME","chrome",expect="SURVIVED")
for ident, expected, why in [
    ("p12", "EQUIVALENT-PROVEN", "Judge 471 p12/p19: removing HOME or inheriting it left the supplied dummy HOME empty with the mock keychain. The test claims only the observed footprint."),
    ("p19", "EQUIVALENT-PROVEN", "Same HOME observation as p12, no claim of observing an OS keychain."),
    ("p14", "EQUIVALENT-PROVEN", "Judge 471 found helpers exit following browser PID kill under this real Chrome row. This is equivalence in the existing browser fixture only."),
    ("p16", "EQUIVALENT-PROVEN", "Same measured outcome when dropping the drain. The combined m3-pid-kill+no-drain control in S11m killed the pair."),
    ("p18", "EQUIVALENT-PROVEN", "Judge 471 found node chrome.kill and group kill observationally equivalent in normal close."),
]:
    row("M3",ident,cmd,"TestPasskeyBrowserConfinement",None,None,None,"historical",expected,why)

# Judge-469 survivors, exact historical edits; input paths deliberately retain iter470/469.
history=Path.home()/".ailang/state/world-iter470/plan-scratch/mutants.json"
for d in json.loads(history.read_text()):
    if d["id"] not in ("own-steps-cap","own-steps-cap-double","own-tree-fields-lt2","own-liveRunner-gen-only","own-claim-stale-window"):
        continue
    stage="M1"
    name="/".join(i for i in [d["test"],d.get("subtest","")] if i)
    reason="S11l's two-arm proof (single survives and own-steps-cap-double dies)." if d["id"]=="own-steps-cap" else "Judge-469 carry; inherited row."
    row(stage,d["id"],d["package"],name,None,None,None,expect=d["expected"],reason=reason)
    m[-1]["edits"]=[[e["path"],e["old"],e["new"]] for e in d["edits"]]
for id,name,why in [
    ("last-kind","TestOperatorFinishRetainedSource/expired/last-kind-boundary","Judge-469 double kind exchange: SQL demands a commit; if the final step is different, the prior checks-only loop rejects the earlier commit."),
    ("local-phase","TestOperatorFinishRetainedWalkthrough/local-reserved-phase","Judge-469 double removes phase and non-empty SHA fence. Reserved journal phases carry no commit SHA."),
    ("own-claim-owner-precheck","TestOperatorRunnerProcessHandoff/after-exit","The claim SQL still enforces owner IS NULL; proven with repeated judge-469 fork."),
    ("own-reconcile-new-owner","TestOperatorRunnerProcessHandoff/after-kill","Judge-469 measured action owner and replacement value equal by construction."),
    ("m1-must-live","TestOperatorFinishRetainedWalkthrough/post-check-report","Historical must-live comment was an intentional survivor."),
    ("own-m1-must-live","TestOperatorFinishRetainedWalkthrough/review-config","Historical must-live comment was an intentional survivor."),
    ("m2-must-live","TestOperatorRunnerProcessHandoff/after-kill","Historical must-live comment was an intentional survivor."),
    ("own-m2-must-live","TestOperatorRunnerProcessHandoff/after-kill","Historical must-live comment was an intentional survivor."),
]:
    row("M1",id,cmd,name,None,None,None,"historical","SURVIVED" if "must-live" in id else "EQUIVALENT-PROVEN",why)

(S/"named-mutants.json").write_text(json.dumps(m,indent=2)+"\n")
(S/"named-mutant-ids.txt").write_text("\n".join(d["id"] for d in m)+"\n")
````

````python mkpatch.py
"""mkpatch.py OLD_TREE NEW_TREE CHANGED_LIST OUT.patch: unified diffs (a/ b/ labels, -N for new
files) over the listed repo-relative files, and a numstat on stdout (added deleted path)."""
import subprocess, sys
from pathlib import Path
old, new, lst, out = Path(sys.argv[1]), Path(sys.argv[2]), Path(sys.argv[3]), Path(sys.argv[4])
files = [l for l in lst.read_text().splitlines() if l]
if not files:
    sys.exit("empty changed list")
parts, total = [], [0, 0]
for f in files:
    a, b = old / f, new / f
    if a.exists() and b.exists() and a.read_bytes() == b.read_bytes():
        continue
    r = subprocess.run(["diff", "-u", "-N", "--label", "a/" + f, "--label", "b/" + f,
                        str(a) if a.exists() else "/dev/null", str(b)], capture_output=True, text=True)
    if r.returncode not in (0, 1):
        sys.exit("diff failed: " + f)
    if not r.stdout:
        continue
    add = sum(1 for l in r.stdout.splitlines() if l.startswith("+") and not l.startswith("+++ "))
    dele = sum(1 for l in r.stdout.splitlines() if l.startswith("-") and not l.startswith("--- "))
    total[0] += add; total[1] += dele
    print("%d\t%d\t%s" % (add, dele, f))
    parts.append(r.stdout)
out.write_text("".join(parts))
print("TOTAL\t%d\t%d\t%d" % (total[0], total[1], total[0] + total[1]))
````

````json named-mutants.json
[
  {
    "stage": "M1",
    "id": "m1-missing-executable",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrUnavailable/executable",
    "selector": "^TestOperatorHerdrUnavailable$/^executable$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if h == nil || !h.executable(c) {",
        "if h == nil {"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-missing-socket",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrUnavailable/socket",
    "selector": "^TestOperatorHerdrUnavailable$/^socket$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if !h.socket(c) {",
        "if false && !h.socket(c) {"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-version-unchecked",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrUnavailable/version",
    "selector": "^TestOperatorHerdrUnavailable$/^version$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "reply.Result.Snapshot.Version != \"0.9.3\"",
        "reply.Result.Snapshot.Version == \"0.0.0\""
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-workspace-unchecked",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrUnavailable/workspace",
    "selector": "^TestOperatorHerdrUnavailable$/^workspace$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if workspaces != 1 || panes != 1 {",
        "if false && (workspaces != 1 || panes != 1) {"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-herdr-environment-leak",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrUnavailable/ready",
    "selector": "^TestOperatorHerdrUnavailable$/^ready$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "\"PATH=\" + runnerSystemPath}",
        "\"PATH=\" + runnerSystemPath, \"HERDR_SOCKET_PATH=fake-leak\"}"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-ticket-mode-public",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrHandoffAdapter",
    "selector": "^TestOperatorHerdrHandoffAdapter$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "syscall.O_NOFOLLOW, 0600)",
        "syscall.O_NOFOLLOW, 0644)"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-ticket-overwrite",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrHandoffAdapter",
    "selector": "^TestOperatorHerdrHandoffAdapter$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW",
        "os.O_CREATE|syscall.O_NOFOLLOW"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-opaque-id-bypass",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrHandoffAdapter",
    "selector": "^TestOperatorHerdrHandoffAdapter$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if h == nil || !verbs.ValidOperatorActionID(id) {",
        "if h == nil {"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-metadata-flags-before-pane",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrHandoffAdapter",
    "selector": "^TestOperatorHerdrHandoffAdapter$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "\"report-metadata\", h.Pane, \"--source\", \"ailang-world\", \"--token\", \"run=\"+id",
        "\"report-metadata\", \"--source\", \"ailang-world\", \"--token\", \"run=\"+id, h.Pane"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-typed-argv-changed",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrHandoffAdapter",
    "selector": "^TestOperatorHerdrHandoffAdapter$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "+\" operator-herdr-worker \"+id",
        "+\" operator-herdr-worker --other \"+id"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-pane-reservation-dropped",
    "pkg": "host/store",
    "name": "TestOperatorHerdrHandoff",
    "selector": "^TestOperatorHerdrHandoff$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/store/operator_launch.go",
        "if !a.Options.Headless {\n\t\tkey := OperatorStepKey{Action: current.CAS",
        "if false && !a.Options.Headless {\n\t\tkey := OperatorStepKey{Action: current.CAS"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-receipt-dropped",
    "pkg": "host/store",
    "name": "TestOperatorHerdrHandoff",
    "selector": "^TestOperatorHerdrHandoff$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/store/operator_launch.go",
        "if terminal == \"succeeded\" && !a.Options.Headless {",
        "if terminal == \"succeeded\" && a.Options.Headless {"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-grant-spawn-read-rejects-handoff",
    "pkg": "host/store",
    "name": "TestOperatorHerdrHandoff",
    "selector": "^TestOperatorHerdrHandoff$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/store/operator_mint.go",
        "launchStage && !a.Options.Headless,",
        "launchStage && a.Options.Headless,"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-history-mode-unchecked",
    "pkg": "host/store",
    "name": "TestOperatorHerdrHandoff",
    "selector": "^TestOperatorHerdrHandoff$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/store/operator_launch.go",
        "history.Mode != mode",
        "false && history.Mode != mode"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-unbound-worktree",
    "pkg": "host/store",
    "name": "TestOperatorHerdrHandoff",
    "selector": "^TestOperatorHerdrHandoff$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/store/operator_worktree.go",
        "!admittedOperatorStart(action)",
        "!action.Options.Headless"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-unbound-mint",
    "pkg": "host/store",
    "name": "TestOperatorHerdrHandoff",
    "selector": "^TestOperatorHerdrHandoff$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/store/operator_mint.go",
        "!admittedOperatorStart(a)",
        "!a.Options.Headless"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-unbound-files",
    "pkg": "host/store",
    "name": "TestOperatorHerdrHandoff",
    "selector": "^TestOperatorHerdrHandoff$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/store/operator_files.go",
        "!admittedOperatorStart(action)",
        "!action.Options.Headless"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-js-rejects-herdr",
    "pkg": "host/surfacepage",
    "name": "TestOperatorHerdrBar",
    "selector": "^TestOperatorHerdrBar$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/surfacepage/app/app.js",
        "argv.length === 7 || (argv.length === 8 && argv[7] === '--headless')",
        "argv.length === 8 && argv[7] === '--headless'"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "s12-m1-must-live",
    "pkg": "host/store",
    "name": "TestOperatorHerdrHandoff",
    "selector": "^TestOperatorHerdrHandoff$",
    "mode": "fast",
    "expect": "SURVIVED",
    "reason": "",
    "edits": [
      [
        "host/store/operator_launch.go",
        "// consumes the exact prepared snapshot",
        "// uses the exact prepared snapshot"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-card-preflight-elided",
    "pkg": "host/daemon",
    "name": "TestOperatorHerdrSurface/executable",
    "selector": "^TestOperatorHerdrSurface$/^executable$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/daemon/surface_operator.go",
        "if herdr.Block != \"\" {",
        "if false && herdr.Block != \"\" {"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-blocker-hidden",
    "pkg": "host/daemon",
    "name": "TestOperatorHerdrSurface/socket",
    "selector": "^TestOperatorHerdrSurface$/^socket$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/daemon/surface_operator.go",
        "errors.Is(err, errOperatorFinishChanges), errors.As(err, &herdr):",
        "errors.Is(err, errOperatorFinishChanges), false && errors.As(err, &herdr):"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-post-blocker-hidden",
    "pkg": "host/daemon",
    "name": "TestOperatorHerdrSurface/version",
    "selector": "^TestOperatorHerdrSurface$/^version$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/daemon/surface_operator.go",
        "case errors.As(err, &herdr):",
        "case false && errors.As(err, &herdr):"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-policy-still-headless",
    "pkg": "host/daemon",
    "name": "TestOperatorHerdrSurface/executable",
    "selector": "^TestOperatorHerdrSurface$/^executable$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/daemon/surface_operator.go",
        "p.HandoffProven = true",
        "p.HandoffProven = false"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-mode-unsigned",
    "pkg": "host/daemon",
    "name": "TestOperatorHerdrSurface",
    "selector": "^TestOperatorHerdrSurface$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/store/operator_review.go",
        "Headless: herdr == nil",
        "Headless: true"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-card-destination-hidden",
    "pkg": "host/daemon",
    "name": "TestOperatorHerdrSurface",
    "selector": "^TestOperatorHerdrSurface$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/daemon/surface_operator_read.go",
        "if fact.Name == \"launch_destination\" {",
        "if fact.Name == \"bad_destination\" {"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "m1-confirm-refuses-interactive",
    "pkg": "host/daemon",
    "name": "TestOperatorHerdrSurface",
    "selector": "^TestOperatorHerdrSurface$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/daemon/surface_operator_confirm.go",
        "return f.Name == \"launch_destination\" && f.Value != \"\"",
        "return f.Name == \"unavailable_destination\" && f.Value != \"\""
      ]
    ]
  },
  {
    "stage": "M2",
    "id": "m2-send-before-reserve",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrWindow",
    "selector": "^TestOperatorHerdrWindow$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_launch.go",
        "return db.ReserveOperatorLaunch(ctx, current, job.secret, in.proof, src.clock)",
        "return nil"
      ]
    ]
  },
  {
    "stage": "M2",
    "id": "m2-pane-run-repeated",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrWindow/lost-reply-no-receipt",
    "selector": "^TestOperatorHerdrWindow$/^lost-reply-no-receipt$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "return observeOperatorHerdr(ctx, job, call)",
        "_, _ = call(ctx, \"pane\", \"run\", job.config.Herdr.Pane, shellQuote(e.paths.Binary)+\" operator-herdr-worker \"+id)\n\treturn observeOperatorHerdr(ctx, job, call)"
      ]
    ]
  },
  {
    "stage": "M2",
    "id": "m2-empty-reply-confirmed",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrWindow",
    "selector": "^TestOperatorHerdrWindow$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if err != nil || launch.Phase != \"observed\" || launch.NoSpawn {\n\t\treturn errOperatorHerdrUncertain",
        "if err != nil || launch.Phase != \"observed\" || launch.NoSpawn {\n\t\treturn nil"
      ]
    ]
  },
  {
    "stage": "M2",
    "id": "m2-ignore-terminal-id",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrWindow/lost-reply-exact-receipt/other-terminal",
    "selector": "^TestOperatorHerdrWindow$/^lost-reply-exact-receipt$/^other-terminal$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        " && p.Terminal == h.Terminal",
        ""
      ]
    ]
  },
  {
    "stage": "M2",
    "id": "m2-ignore-metadata",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrWindow/lost-reply-exact-receipt/missing-tokens",
    "selector": "^TestOperatorHerdrWindow$/^lost-reply-exact-receipt$/^missing-tokens$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        " && p.Tokens[\"run\"] == run",
        ""
      ]
    ]
  },
  {
    "stage": "M2",
    "id": "m2-ignore-exact-receipt",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrWindow/lost-reply-exact-receipt",
    "selector": "^TestOperatorHerdrWindow$/^lost-reply-exact-receipt$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "receipt.Status != \"launched\"",
        "receipt.Status == \"launched\""
      ]
    ]
  },
  {
    "stage": "M2",
    "id": "m2-stale-ticket",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrWindow/stale-ticket",
    "selector": "^TestOperatorHerdrWindow$/^stale-ticket$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "e.terminal.now() >= row.ExpiresAt",
        "e.terminal.now() > row.ExpiresAt"
      ]
    ]
  },
  {
    "stage": "M2",
    "id": "m2-foreign-ticket",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrWindow/foreign-ticket",
    "selector": "^TestOperatorHerdrWindow$/^foreign-ticket$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "launch.Key.Identity != id+\":\"+strings.TrimPrefix(serviceHash(job.secret[:]), \"sha256:\")",
        "launch.Key.Identity == \"impossible\""
      ]
    ]
  },
  {
    "stage": "M2",
    "id": "m2-ticket-retained",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrWindow/lost-reply-exact-receipt",
    "selector": "^TestOperatorHerdrWindow$/^lost-reply-exact-receipt$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_launch.go",
        "return os.Remove(e.herdrTicket(row.ID))",
        "return nil"
      ]
    ]
  },
  {
    "stage": "M2",
    "id": "m2-agent-inherits-herdr",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrWindow/lost-reply-exact-receipt",
    "selector": "^TestOperatorHerdrWindow$/^lost-reply-exact-receipt$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_launch.go",
        "env := launchOperatorEnvironment(c, in.token)",
        "env := append(launchOperatorEnvironment(c, in.token), \"HERDR_SOCKET_PATH=\"+os.Getenv(\"HERDR_SOCKET_PATH\"))"
      ]
    ]
  },
  {
    "stage": "M2",
    "id": "m2-worker-tty-bypass",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrTerminalFence",
    "selector": "^TestOperatorHerdrTerminalFence$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if err != nil {\n\t\treturn serviceMessage(out, \"herdr blocked: terminal\"",
        "if false && err != nil {\n\t\treturn serviceMessage(out, \"herdr blocked: terminal\""
      ]
    ]
  },
  {
    "stage": "M2",
    "id": "s12-m2-must-live",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrHandoffAdapter/missing-pane",
    "selector": "^TestOperatorHerdrHandoffAdapter$/^missing-pane$",
    "mode": "fast",
    "expect": "SURVIVED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "A transport error cannot prove non-execution.",
        "A transport failure cannot prove non-execution."
      ]
    ]
  },
  {
    "stage": "M3",
    "id": "m3-workbench-real-keychain",
    "pkg": "host/daemon",
    "name": "TestWorkbenchChromeUsesMockKeychain",
    "selector": "^TestWorkbenchChromeUsesMockKeychain$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/daemon/workbench_live_chrome_test.go",
        " \"--use-mock-keychain\",",
        ""
      ]
    ]
  },
  {
    "stage": "M3",
    "id": "m3-workbench-inherits-home",
    "pkg": "host/daemon",
    "name": "TestWorkbenchChromeUsesMockKeychain",
    "selector": "^TestWorkbenchChromeUsesMockKeychain$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/daemon/workbench_live_chrome_test.go",
        "\"HOME=\"+filepath.Join(root, \"home\"),",
        "\"HOME=\"+os.Getenv(\"HOME\"),"
      ]
    ]
  },
  {
    "stage": "M3",
    "id": "m3-git-auto-maintenance",
    "pkg": "host/broker",
    "name": "TestExecLongFallbackCopyAndOutputCapture/protected-path-check-on-git-snapshot",
    "selector": "^TestExecLongFallbackCopyAndOutputCapture$/^protected-path-check-on-git-snapshot$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/broker/exec_long_test.go",
        "runGit(\"config\", \"--local\", \"maintenance.auto\", \"false\")",
        "runGit(\"config\", \"--local\", \"maintenance.auto\", \"true\")"
      ]
    ]
  },
  {
    "stage": "M3",
    "id": "m3-git-auto-gc",
    "pkg": "host/broker",
    "name": "TestExecLongFallbackCopyAndOutputCapture/protected-path-check-on-git-snapshot",
    "selector": "^TestExecLongFallbackCopyAndOutputCapture$/^protected-path-check-on-git-snapshot$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "host/broker/exec_long_test.go",
        "runGit(\"config\", \"--local\", \"gc.auto\", \"0\")",
        "runGit(\"config\", \"--local\", \"gc.auto\", \"1\")"
      ]
    ]
  },
  {
    "stage": "M3",
    "id": "p9",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorStartToPRInChrome/lost-reply-reconnect",
    "selector": "^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$",
    "mode": "chrome",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/episode_finish.go",
        "StdoutOk: passed,",
        "StdoutOk: false,"
      ]
    ]
  },
  {
    "stage": "M3",
    "id": "m3-compile-ok",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorStartToPRInChrome/lost-reply-reconnect",
    "selector": "^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$",
    "mode": "chrome",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/episode_finish.go",
        "CompileOk: passed,",
        "CompileOk: false,"
      ]
    ]
  },
  {
    "stage": "M3",
    "id": "m3-stdout-head",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorStartToPRInChrome/lost-reply-reconnect",
    "selector": "^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$",
    "mode": "chrome",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/episode_finish.go",
        "StdoutHead: clipOutcomeHead(r.Stdout)",
        "StdoutHead: clipOutcomeHead(\"\")"
      ]
    ]
  },
  {
    "stage": "M3",
    "id": "m3-stderr-head",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorStartToPRInChrome/lost-reply-reconnect",
    "selector": "^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$",
    "mode": "chrome",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/episode_finish.go",
        "StderrHead: clipOutcomeHead(r.Stderr)",
        "StderrHead: clipOutcomeHead(\"\")"
      ]
    ]
  },
  {
    "stage": "M3",
    "id": "p11",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorStartToPRInChrome/lost-reply-reconnect",
    "selector": "^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$",
    "mode": "chrome",
    "expect": "KILLED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/episode_finish.go",
        "GraderVersion: \"trial-grader/1\"",
        "GraderVersion: \"trial-grader/0\""
      ]
    ]
  },
  {
    "stage": "M3",
    "id": "m3-chrome-must-live",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorStartToPRInChrome/lost-reply-reconnect",
    "selector": "^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$",
    "mode": "chrome",
    "expect": "SURVIVED",
    "reason": "",
    "edits": [
      [
        "cmd/ailang-worldd/testdata/passkey_cdp.mjs",
        "a scratch HOME",
        "a private HOME"
      ]
    ]
  },
  {
    "stage": "M3",
    "id": "p12",
    "pkg": "cmd/ailang-worldd",
    "name": "TestPasskeyBrowserConfinement",
    "selector": "^TestPasskeyBrowserConfinement$",
    "mode": "historical",
    "expect": "EQUIVALENT-PROVEN",
    "reason": "Judge 471 p12/p19: removing HOME or inheriting it left the supplied dummy HOME empty with the mock keychain. The test claims only the observed footprint.",
    "edits": []
  },
  {
    "stage": "M3",
    "id": "p19",
    "pkg": "cmd/ailang-worldd",
    "name": "TestPasskeyBrowserConfinement",
    "selector": "^TestPasskeyBrowserConfinement$",
    "mode": "historical",
    "expect": "EQUIVALENT-PROVEN",
    "reason": "Same HOME observation as p12, no claim of observing an OS keychain.",
    "edits": []
  },
  {
    "stage": "M3",
    "id": "p14",
    "pkg": "cmd/ailang-worldd",
    "name": "TestPasskeyBrowserConfinement",
    "selector": "^TestPasskeyBrowserConfinement$",
    "mode": "historical",
    "expect": "EQUIVALENT-PROVEN",
    "reason": "Judge 471 found helpers exit following browser PID kill under this real Chrome row. This is equivalence in the existing browser fixture only.",
    "edits": []
  },
  {
    "stage": "M3",
    "id": "p16",
    "pkg": "cmd/ailang-worldd",
    "name": "TestPasskeyBrowserConfinement",
    "selector": "^TestPasskeyBrowserConfinement$",
    "mode": "historical",
    "expect": "EQUIVALENT-PROVEN",
    "reason": "Same measured outcome when dropping the drain. The combined m3-pid-kill+no-drain control in S11m killed the pair.",
    "edits": []
  },
  {
    "stage": "M3",
    "id": "p18",
    "pkg": "cmd/ailang-worldd",
    "name": "TestPasskeyBrowserConfinement",
    "selector": "^TestPasskeyBrowserConfinement$",
    "mode": "historical",
    "expect": "EQUIVALENT-PROVEN",
    "reason": "Judge 471 found node chrome.kill and group kill observationally equivalent in normal close.",
    "edits": []
  },
  {
    "stage": "M1",
    "id": "own-steps-cap",
    "pkg": "host/store",
    "name": "TestOperatorFinishRetainedSource/step-cap-33",
    "selector": "^TestOperatorFinishRetainedSource$/^step-cap-33$",
    "mode": "fast",
    "expect": "EQUIVALENT-PROVEN",
    "reason": "S11l's two-arm proof (single survives and own-steps-cap-double dies).",
    "edits": [
      [
        "host/store/operator_finish_successor.go",
        "len(steps) == 0 || len(steps) > 32",
        "len(steps) == 0"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "own-tree-fields-lt2",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorFinishMalformedNumstat/two-fields",
    "selector": "^TestOperatorFinishMalformedNumstat$/^two-fields$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Judge-469 carry; inherited row.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_finish_tree.go",
        "len(fields) != 3",
        "len(fields) < 2"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "own-liveRunner-gen-only",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorRunnerProcessHandoff/after-kill/same-generation-other-nonce",
    "selector": "^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-generation-other-nonce$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Judge-469 carry; inherited row.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_finish_card.go",
        "err != nil || live.Owner != h.Owner {",
        "err != nil || live.Owner.Generation != h.Owner.Generation {"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "own-claim-stale-window",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorRunnerProcessHandoff/after-kill/stale-claim-window",
    "selector": "^TestOperatorRunnerProcessHandoff$/^after-kill$/^stale-claim-window$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Judge-469 carry; inherited row.",
    "edits": [
      [
        "host/store/operator_cas.go",
        "runner.Generation, runner.Nonce, now-10, now,",
        "runner.Generation, runner.Nonce, now-100000, now,"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "own-steps-cap-double",
    "pkg": "host/store",
    "name": "TestOperatorFinishRetainedSource/step-cap-33",
    "selector": "^TestOperatorFinishRetainedSource$/^step-cap-33$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Judge-469 carry; inherited row.",
    "edits": [
      [
        "host/store/operator_finish_successor.go",
        "len(steps) == 0 || len(steps) > 32",
        "len(steps) == 0"
      ],
      [
        "host/store/operator_steps.go",
        "kind <> 'operation') < 32",
        "kind <> 'operation') < 33"
      ]
    ]
  },
  {
    "stage": "M1",
    "id": "last-kind",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorFinishRetainedSource/expired/last-kind-boundary",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^last-kind-boundary$",
    "mode": "historical",
    "expect": "EQUIVALENT-PROVEN",
    "reason": "Judge-469 double kind exchange: SQL demands a commit; if the final step is different, the prior checks-only loop rejects the earlier commit.",
    "edits": []
  },
  {
    "stage": "M1",
    "id": "local-phase",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorFinishRetainedWalkthrough/local-reserved-phase",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^local-reserved-phase$",
    "mode": "historical",
    "expect": "EQUIVALENT-PROVEN",
    "reason": "Judge-469 double removes phase and non-empty SHA fence. Reserved journal phases carry no commit SHA.",
    "edits": []
  },
  {
    "stage": "M1",
    "id": "own-claim-owner-precheck",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorRunnerProcessHandoff/after-exit",
    "selector": "^TestOperatorRunnerProcessHandoff$/^after-exit$",
    "mode": "historical",
    "expect": "EQUIVALENT-PROVEN",
    "reason": "The claim SQL still enforces owner IS NULL; proven with repeated judge-469 fork.",
    "edits": []
  },
  {
    "stage": "M1",
    "id": "own-reconcile-new-owner",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorRunnerProcessHandoff/after-kill",
    "selector": "^TestOperatorRunnerProcessHandoff$/^after-kill$",
    "mode": "historical",
    "expect": "EQUIVALENT-PROVEN",
    "reason": "Judge-469 measured action owner and replacement value equal by construction.",
    "edits": []
  },
  {
    "stage": "M1",
    "id": "m1-must-live",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorFinishRetainedWalkthrough/post-check-report",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^post-check-report$",
    "mode": "historical",
    "expect": "SURVIVED",
    "reason": "Historical must-live comment was an intentional survivor.",
    "edits": []
  },
  {
    "stage": "M1",
    "id": "own-m1-must-live",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorFinishRetainedWalkthrough/review-config",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^review-config$",
    "mode": "historical",
    "expect": "SURVIVED",
    "reason": "Historical must-live comment was an intentional survivor.",
    "edits": []
  },
  {
    "stage": "M1",
    "id": "m2-must-live",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorRunnerProcessHandoff/after-kill",
    "selector": "^TestOperatorRunnerProcessHandoff$/^after-kill$",
    "mode": "historical",
    "expect": "SURVIVED",
    "reason": "Historical must-live comment was an intentional survivor.",
    "edits": []
  },
  {
    "stage": "M1",
    "id": "own-m2-must-live",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorRunnerProcessHandoff/after-kill",
    "selector": "^TestOperatorRunnerProcessHandoff$/^after-kill$",
    "mode": "historical",
    "expect": "SURVIVED",
    "reason": "Historical must-live comment was an intentional survivor.",
    "edits": []
  }
]
````

````text changed-M1
cmd/ailang-worldd/doctor_hosts.go
cmd/ailang-worldd/episode_launch_interactive.go
cmd/ailang-worldd/main.go
cmd/ailang-worldd/operator_catalogue.go
cmd/ailang-worldd/operator_herdr.go
cmd/ailang-worldd/operator_herdr_test.go
cmd/ailang-worldd/operator_launch.go
cmd/ailang-worldd/operator_preparation.go
cmd/ailang-worldd/operator_service.go
cmd/ailang-worldd/operator_start_input.go
cmd/ailang-worldd/operator_worktree_reconcile.go
cmd/ailang-worldd/testdata/herdr-e4/empty.json
cmd/ailang-worldd/testdata/herdr-e4/metadata.json
cmd/ailang-worldd/testdata/herdr-e4/missing.out
cmd/ailang-worldd/testdata/herdr-e4/restart.json
design_docs/semantic-laws.json
host/agentrun/agentrun.go
host/daemon/surface_operator.go
host/daemon/surface_operator_confirm.go
host/daemon/surface_operator_herdr_test.go
host/daemon/surface_operator_read.go
host/store/operator_files.go
host/store/operator_herdr_test.go
host/store/operator_launch.go
host/store/operator_mint.go
host/store/operator_review.go
host/store/operator_worktree.go
host/surfacepage/app/app.js
host/surfacepage/app_operator_test.go
````

````text changed-M2
cmd/ailang-worldd/doctor_hosts.go
cmd/ailang-worldd/episode_launch_interactive.go
cmd/ailang-worldd/main.go
cmd/ailang-worldd/operator_catalogue.go
cmd/ailang-worldd/operator_herdr.go
cmd/ailang-worldd/operator_herdr_test.go
cmd/ailang-worldd/operator_herdr_window_test.go
cmd/ailang-worldd/operator_launch.go
cmd/ailang-worldd/operator_preparation.go
cmd/ailang-worldd/operator_service.go
cmd/ailang-worldd/operator_start_input.go
cmd/ailang-worldd/operator_worktree_reconcile.go
cmd/ailang-worldd/testdata/herdr-e4/empty.json
cmd/ailang-worldd/testdata/herdr-e4/metadata.json
cmd/ailang-worldd/testdata/herdr-e4/missing.out
cmd/ailang-worldd/testdata/herdr-e4/restart.json
design_docs/semantic-laws.json
docs/QUICKSTART.md
host/agentrun/agentrun.go
host/daemon/surface_operator.go
host/daemon/surface_operator_confirm.go
host/daemon/surface_operator_herdr_test.go
host/daemon/surface_operator_read.go
host/store/operator_files.go
host/store/operator_herdr_test.go
host/store/operator_launch.go
host/store/operator_mint.go
host/store/operator_review.go
host/store/operator_worktree.go
host/surfacepage/app/app.js
host/surfacepage/app_operator_test.go
````

````text changed-M3
cmd/ailang-worldd/doctor_hosts.go
cmd/ailang-worldd/episode_launch_interactive.go
cmd/ailang-worldd/main.go
cmd/ailang-worldd/operator_catalogue.go
cmd/ailang-worldd/operator_finish_retained_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_herdr.go
cmd/ailang-worldd/operator_herdr_test.go
cmd/ailang-worldd/operator_herdr_window_test.go
cmd/ailang-worldd/operator_launch.go
cmd/ailang-worldd/operator_preparation.go
cmd/ailang-worldd/operator_service.go
cmd/ailang-worldd/operator_start_finish_chrome_test.go
cmd/ailang-worldd/operator_start_input.go
cmd/ailang-worldd/operator_worktree_reconcile.go
cmd/ailang-worldd/passkey_page_driver_confine_darwin_test.go
cmd/ailang-worldd/testdata/herdr-e4/empty.json
cmd/ailang-worldd/testdata/herdr-e4/metadata.json
cmd/ailang-worldd/testdata/herdr-e4/missing.out
cmd/ailang-worldd/testdata/herdr-e4/restart.json
cmd/ailang-worldd/testdata/passkey_cdp.mjs
design_docs/semantic-laws.json
docs/QUICKSTART.md
host/agentrun/agentrun.go
host/broker/exec_long_test.go
host/daemon/surface_operator.go
host/daemon/surface_operator_confirm.go
host/daemon/surface_operator_herdr_test.go
host/daemon/surface_operator_read.go
host/daemon/workbench_live_chrome_test.go
host/store/operator_files.go
host/store/operator_herdr_test.go
host/store/operator_launch.go
host/store/operator_mint.go
host/store/operator_review.go
host/store/operator_worktree.go
host/surfacepage/app/app.js
host/surfacepage/app_operator_test.go
````

````text chrome-cmd-ailang-worldd.txt
TestApproveDecideWebAuthnLinkInChrome
TestApprovePageInChrome
TestApprovePageSSHSIGInChrome
TestConfirmPageConfirmsWithAPasskeyInChrome
TestConfirmPageShowsTheFinishPromptInChrome
TestFinishConfirmOnSurfaceInChrome
TestMarketingChromeSixShots
TestOperatorFinishWalkthroughInChrome
TestOperatorStartToPRInChrome
TestOperatorStartWalkthroughInChrome
TestPasskeyBrowserConfinement
TestPasskeyPageInChrome
TestSurfaceHeadLaneStripInChrome
TestSurfaceHeadOnDragsBetweenThreadsAtDisplayedTimeInChrome
TestSurfaceHeadOnInspectsExactStateInChrome
TestSurfaceHeadOnOpensOlderRecordedPaneInChrome
TestSurfaceHeadOnPreviewsRecordedNodeInChrome
TestSurfaceHeadOnReleasesGroundDragOverCardInChrome
TestSurfaceHeadOnRenderedBuildingsConvergeInChrome
TestSurfaceHeadOnSettlesPartialDragInChrome
TestSurfaceHeadOnSharesNowCardWithTimelineInChrome
TestSurfaceHeadOnTravelsHistoryInChrome
TestSurfaceHeadOnUsesSameSceneInChrome
TestSurfaceHeadOnUsesSharedRecordedTimeInChrome
TestSurfaceHeadsCentersTimelineSelectionInChrome
TestSurfaceRecordKindsUseConsistentMarkersInChrome
TestVerbBarEpisodeReportInChrome
TestVerbBarWhyInChrome
````

````text chrome-host-daemon.txt
TestSurfaceFollowChrome
TestSurfaceLiveChrome
TestWorkbenchLiveChromeDrill
````

## 7. Executor and snapshot contract

Start at B with exactly the plan files untracked. The block asserts the full SHA and a clean scoped product tree. It runs only the sandbox fast gates and writes cumulative STATUS, DELETED and MANIFEST.sha256. The controller runs outside focused, race, Chrome and mutant gates on the stage trees before the executor. Run from the worktree root.

````bash extract-apply
PLAN=design_docs/planned/w-world-address-bar-verbs-v4s12-sprint-plan.md
awk -v marker='````bash apply' '$0==marker{f=1;next} f && $0=="````"{exit} f{print}' "$PLAN" | /bin/bash
````

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=99f843a02b476e54cec5b89469ef426928dd92df
STATE="$HOME/.ailang/state/world-iter472"
S="$STATE/plan-scratch"
WT=$(git rev-parse --show-toplevel)
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s12-sprint-plan.md"
trap 'r=$?; printf "FINAL_APPLY_RC %s\n" "$r"' EXIT
head=$(git -C "$WT" rev-parse HEAD)
test "$head" = "$B"
printf 'APPLY_START_HEAD %s BASE %s\n' "$head" "$B"
test -z "$(git -C "$WT" status --porcelain --untracked-files=all -- cmd host docs app design_docs/sketches scripts integrations)"
test -f "$PLAN"
case "${PLAN_APPLY_MODE:-executor}" in
  rehearsal)
    mkdir -p "$S/rt-apply"
    R=$(mktemp -d "$S/rt-apply/run.XXXXXX")
    T="$R/export"
    SNAPROOT="$R/snap"
    mkdir "$T"
    git -C "$WT" archive "$B" | tar -xf - -C "$T"
    ;;
  executor)
    T="$WT"
    mkdir -p "$STATE/exec-logs"
    R=$(mktemp -d "$STATE/exec-logs/apply.XXXXXX")
    SNAPROOT="$STATE/snap"
    ;;
  *) exit 2;;
esac
export EXEC_LOG_ROOT="$R/logs"
BASE="$R/base"
TOOLS="$R/tools"
mkdir "$BASE" "$TOOLS" "$EXEC_LOG_ROOT"
git -C "$WT" archive "$B" | tar -xf - -C "$BASE"
printf 'APPLY_LOG_ROOT %s\nAPPLY_TREE %s\n' "$R" "$T"
extract() {
  awk -v marker="$1" '
    $0 == marker { ++n; on=1; next }
    on && $0 == "````" { on=0; ++complete; next }
    on { print }
    END { if (n != 1 || complete != 1 || on) exit 2 }
  ' "$PLAN" > "$2"
  test -s "$2"
}
fence='````'
for name in env.sh accept.sh snapshot.sh; do
  extract "${fence}bash $name" "$TOOLS/$name"
done
for m in M1 M2 M3; do
  extract "${fence}text changed-$m" "$TOOLS/changed-$m"
  extract "${fence}diff $m" "$R/$m.patch"
  (cd "$T" && umask 022 && /usr/bin/patch -p1 -E < "$R/$m.patch") | tee "$R/patch-$m.log"
  if grep -Eiq 'offset|fuzz|FAILED|reject|malformed' "$R/patch-$m.log"; then exit 2; fi
  echo "APPLY_OK $m"
  /bin/bash "$TOOLS/accept.sh" "$T" "$m" fast | tee "$R/accept-$m.log"
  grep -Fxq "ACCEPT_OK $m fast" "$R/accept-$m.log"
  SNAP_BASE="$BASE" SNAP_PARENT="$SNAPROOT" /bin/bash "$TOOLS/snapshot.sh" "$T" "$m" | tee "$R/snapshot-$m.log"
  grep -Fxq "SNAPSHOT_OK $m" "$R/snapshot-$m.log"
  { awk '{print $2}' "$SNAPROOT/$m/STATUS"; cat "$SNAPROOT/$m/DELETED"; } | LC_ALL=C sort > "$R/changed-$m"
  cmp "$TOOLS/changed-$m" "$R/changed-$m"
  if [ "${PLAN_APPLY_MODE:-executor}" = rehearsal ]; then
    diff -r "$T" "$S/st-$m" > "$R/roundtrip-$m.diff"
    echo "ROUND_TRIP_OK $m diff-r=0"
  fi
done
)
````

````bash commit-M1
#!/bin/bash
set -u
M=M1
TOOLS="$HOME/.ailang/state/world-iter472/plan-scratch"
. "$TOOLS/env.sh"
T=${1:-$(git rev-parse --show-toplevel)}
O=$(mktemp -d "$S/commit-$M.XXXXXX") || exit 2
bad=0
measure() {
  name=$1
  shift
  "$@" > "$O/$name.log" 2>&1
  rc=$?
  echo "$rc" > "$O/$name.rc"
  [ "$rc" = 0 ] || bad=1
}
measure acceptance env EXEC_LOG_ROOT="$O" /bin/bash "$S/accept.sh" "$T" "$M" fast
if [ "${PLAN_COMMIT_REHEARSE:-0}" = 1 ]; then
  cat "$O/acceptance.rc"
  echo "PENDING-OUTSIDE commit $M focused/whole/chrome as applicable"
  exit "$bad"
fi
measure focused /bin/bash "$S/outside.sh" "$T" "$M" focused
if [ "$M" = M3 ]; then
  measure chrome /bin/bash "$S/outside.sh" "$T" "$M" chrome
  measure race /bin/bash "$S/race.sh" "$T" "$O/race" outside
  measure guards /bin/bash "$S/guards.sh" "$T" "$O/guards" all
fi
printf 'COMMIT_RESULTS %s logs=%s\n' "$M" "$O"
for leg in acceptance focused chrome race guards; do
  rc=NOT-RUN
  if [ -f "$O/$leg.rc" ]; then read -r rc < "$O/$leg.rc"; fi
  if [ "$M" = M3 ] || [ "$leg" = acceptance ] || [ "$leg" = focused ]; then
    printf 'COMMIT_GUARD %s %s\n' "$leg" "$rc"
    if [ "$rc" = NOT-RUN ]; then bad=1; fi
  fi
done
[ "$bad" = 0 ] && echo "COMMIT_TEST_OK $M"
exit "$bad"
````

````bash commit-M2
#!/bin/bash
set -u
M=M2
TOOLS="$HOME/.ailang/state/world-iter472/plan-scratch"
. "$TOOLS/env.sh"
T=${1:-$(git rev-parse --show-toplevel)}
O=$(mktemp -d "$S/commit-$M.XXXXXX") || exit 2
bad=0
measure() {
  name=$1
  shift
  "$@" > "$O/$name.log" 2>&1
  rc=$?
  echo "$rc" > "$O/$name.rc"
  [ "$rc" = 0 ] || bad=1
}
measure acceptance env EXEC_LOG_ROOT="$O" /bin/bash "$S/accept.sh" "$T" "$M" fast
if [ "${PLAN_COMMIT_REHEARSE:-0}" = 1 ]; then
  cat "$O/acceptance.rc"
  echo "PENDING-OUTSIDE commit $M focused/whole/chrome as applicable"
  exit "$bad"
fi
measure focused /bin/bash "$S/outside.sh" "$T" "$M" focused
if [ "$M" = M3 ]; then
  measure chrome /bin/bash "$S/outside.sh" "$T" "$M" chrome
  measure race /bin/bash "$S/race.sh" "$T" "$O/race" outside
  measure guards /bin/bash "$S/guards.sh" "$T" "$O/guards" all
fi
printf 'COMMIT_RESULTS %s logs=%s\n' "$M" "$O"
for leg in acceptance focused chrome race guards; do
  rc=NOT-RUN
  if [ -f "$O/$leg.rc" ]; then read -r rc < "$O/$leg.rc"; fi
  if [ "$M" = M3 ] || [ "$leg" = acceptance ] || [ "$leg" = focused ]; then
    printf 'COMMIT_GUARD %s %s\n' "$leg" "$rc"
    if [ "$rc" = NOT-RUN ]; then bad=1; fi
  fi
done
[ "$bad" = 0 ] && echo "COMMIT_TEST_OK $M"
exit "$bad"
````

````bash commit-M3
#!/bin/bash
set -u
M=M3
TOOLS="$HOME/.ailang/state/world-iter472/plan-scratch"
. "$TOOLS/env.sh"
T=${1:-$(git rev-parse --show-toplevel)}
O=$(mktemp -d "$S/commit-$M.XXXXXX") || exit 2
bad=0
measure() {
  name=$1
  shift
  "$@" > "$O/$name.log" 2>&1
  rc=$?
  echo "$rc" > "$O/$name.rc"
  [ "$rc" = 0 ] || bad=1
}
measure acceptance env EXEC_LOG_ROOT="$O" /bin/bash "$S/accept.sh" "$T" "$M" fast
if [ "${PLAN_COMMIT_REHEARSE:-0}" = 1 ]; then
  cat "$O/acceptance.rc"
  echo "PENDING-OUTSIDE commit $M focused/whole/chrome as applicable"
  exit "$bad"
fi
measure focused /bin/bash "$S/outside.sh" "$T" "$M" focused
if [ "$M" = M3 ]; then
  measure chrome /bin/bash "$S/outside.sh" "$T" "$M" chrome
  measure race /bin/bash "$S/race.sh" "$T" "$O/race" outside
  measure guards /bin/bash "$S/guards.sh" "$T" "$O/guards" all
fi
printf 'COMMIT_RESULTS %s logs=%s\n' "$M" "$O"
for leg in acceptance focused chrome race guards; do
  rc=NOT-RUN
  if [ -f "$O/$leg.rc" ]; then read -r rc < "$O/$leg.rc"; fi
  if [ "$M" = M3 ] || [ "$leg" = acceptance ] || [ "$leg" = focused ]; then
    printf 'COMMIT_GUARD %s %s\n' "$leg" "$rc"
    if [ "$rc" = NOT-RUN ]; then bad=1; fi
  fi
done
[ "$bad" = 0 ] && echo "COMMIT_TEST_OK $M"
exit "$bad"
````

````text executor-rehearsal
APPLY_START_HEAD 99f843a02b476e54cec5b89469ef426928dd92df BASE 99f843a02b476e54cec5b89469ef426928dd92df
APPLY_LOG_ROOT /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/rt-apply/run.zd5KOc
APPLY_TREE /Users/voightkampff/.ailang/state/world-iter472/plan-scratch/rt-apply/run.zd5KOc/export
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=29 deleted=0 manifest=29
SNAPSHOT_OK M1
ROUND_TRIP_OK M1 diff-r=0
APPLY_OK M2
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=31 deleted=0 manifest=31
SNAPSHOT_OK M2
ROUND_TRIP_OK M2 diff-r=0
APPLY_OK M3
ACCEPT_OK M3 fast
SNAPSHOT_FILES M3 status=38 deleted=0 manifest=38
SNAPSHOT_OK M3
ROUND_TRIP_OK M3 diff-r=0
FINAL_APPLY_RC 0
````

````text bash-3.2-rehearsals
BASH_REHEARSAL env.sh-syntax rc=0 expected=0
BASH_REHEARSAL accept.sh-syntax rc=0 expected=0
BASH_REHEARSAL snapshot.sh-syntax rc=0 expected=0
BASH_REHEARSAL compare.sh-syntax rc=0 expected=0
BASH_REHEARSAL guards.sh-syntax rc=0 expected=0
BASH_REHEARSAL stem-check.sh-syntax rc=0 expected=0
BASH_REHEARSAL outside.sh-syntax rc=0 expected=0
BASH_REHEARSAL race.sh-syntax rc=0 expected=0
BASH_REHEARSAL chrome-pair.sh-syntax rc=0 expected=0
BASH_REHEARSAL named-mutants.sh-syntax rc=0 expected=0
BASH_REHEARSAL apply.sh-syntax rc=0 expected=0
BASH_REHEARSAL commit-M1.sh-syntax rc=0 expected=0
BASH_REHEARSAL commit-M2.sh-syntax rc=0 expected=0
BASH_REHEARSAL commit-M3.sh-syntax rc=0 expected=0
BASH_REHEARSAL rehearse.sh-syntax rc=0 expected=0
BASH_REHEARSAL stem-check-runtime rc=0 expected=0
BASH_REHEARSAL chrome-pair-reject-two-pairs rc=2 expected=2
BASH_REHEARSAL outside-reject-unknown-mode rc=2 expected=2
BASH_REHEARSAL env-isolated-runtime rc=0 expected=0
BASH_REHEARSAL commit-M1-fast-runtime rc=0 expected=0
BASH_REHEARSAL commit-M2-fast-runtime rc=0 expected=0
BASH_REHEARSAL commit-M3-fast-runtime rc=0 expected=0
BASH_REHEARSAL apply.sh extracted-verbatim FINAL_APPLY_RC 0
BASH_REHEARSAL accept.sh snapshot.sh runtime 3 stages passed
BASH_REHEARSAL named-mutants.sh runtime NAMED_MUTANTS_MATCH
BASH_REHEARSAL race.sh runtime RACE_DONE
BASH_REHEARSAL guards.sh and compare.sh light rc=1 (AC10 loopback UNINFORMATIVE UNDER SANDBOX, all other rc=0)
BASH_REHEARSAL race-other.sh-syntax rc=0 expected=0
BASH_REHEARSAL race-other.sh runtime rc=0
````

## 8. Later sprint

The product hand-off targets an attended pre-provisioned pane. Automated pane allocation inside the configured workspace requires its own captured reply and no-replay proof. The attended live no-fallback run remains under D-WORLD-119 A. A possible live-repo copy race is recorded at `host/broker/exec_long.go:1016–1056`; this sprint repaired the measured fixture only. Browser group-kill equivalence is scoped to the current Chrome fixture. A later test could distinguish independent descendants and observe OS-level keychain transactions in an isolated environment.

## Appendix P. Compiled patches

Patches below are incremental against B and then the immediately preceding stage. The apply harness enforces the cumulative changed-file set and verifies every snapshot's SHA-256 manifest. The rehearsal compares full trees with `diff -r` at every milestone.

### M1 — Fixed herdr adapter and single-use ticket

````diff M1
--- a/cmd/ailang-worldd/doctor_hosts.go
+++ b/cmd/ailang-worldd/doctor_hosts.go
@@ -122,6 +122,10 @@
 			r.add(markOK, "host", host+" at "+bin+": "+firstLine(string(version)), "")
 		}
 	}
+	doctorHostFiles(r, host, dir)
+}
+
+func doctorHostFiles(r *doctorReport, host, dir string) {
 	data, err := os.ReadFile(filepath.Join(dir, "hosts.json"))
 	var manifest hostsManifest
 	fix := "ailang-worldd hosts init --out-dir " + shellQuote(dir) + " --replace"
--- a/cmd/ailang-worldd/episode_launch_interactive.go
+++ b/cmd/ailang-worldd/episode_launch_interactive.go
@@ -45,9 +45,17 @@
 	if err != nil {
 		return "", err
 	}
+	return checkedLaunchLauncher(agent, dir, addr, doctorHost)
+}
+
+func launchLauncherFiles(agent, dir, addr string) (string, error) {
+	return checkedLaunchLauncher(agent, dir, addr, doctorHostFiles)
+}
+
+func checkedLaunchLauncher(agent, dir, addr string, check func(*doctorReport, string, string)) (string, error) {
 	next := "ailang-worldd hosts init --out-dir " + shellQuote(dir) + " --addr http://" + addr + " --replace"
 	var output bytes.Buffer
-	doctorHost(&doctorReport{w: &output}, agent, dir)
+	check(&doctorReport{w: &output}, agent, dir)
 	var failures []string
 	for _, line := range strings.Split(output.String(), "\n") {
 		if strings.HasPrefix(line, string(markWarn)) || strings.HasPrefix(line, string(markFail)) {
--- a/cmd/ailang-worldd/main.go
+++ b/cmd/ailang-worldd/main.go
@@ -390,6 +390,12 @@
 			return exitUsage
 		}
 		return runOperatorRunner(rest[1:], stderr, realServiceEnv())
+	}
+	if rest[0] == "operator-herdr-worker" {
+		if addrGiven {
+			return exitUsage
+		}
+		return realServiceEnv().runOperatorHerdrWorker(rest[1:], stderr, daemon.CurrentBuild().ExecutableSHA256, os.Getenv("HERDR_PANE_ID"))
 	}
 	if rest[0] == "operator-launch-worker" {
 		if addrGiven {
--- a/cmd/ailang-worldd/operator_catalogue.go
+++ b/cmd/ailang-worldd/operator_catalogue.go
@@ -35,6 +35,7 @@
 			}
 		}
 	}
+	items[store.OperatorHerdrCatalogueKey] = e.herdrReview(ctx, c, "ready")
 	if len(c.FinishRemotes) != 0 {
 		src.workspace = r.Workspace
 		finishCtx, stop := e.operatorContext(4 * time.Second)
--- a/cmd/ailang-worldd/operator_herdr.go
+++ b/cmd/ailang-worldd/operator_herdr.go
@@ -0,0 +1,267 @@
+package main
+
+import (
+	"context"
+	"encoding/json"
+	"errors"
+	"io"
+	"os"
+	"path/filepath"
+	"regexp"
+	"strings"
+	"syscall"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/store"
+	"github.com/sunholo-data/ailang-world/host/toolprobe"
+	"github.com/sunholo-data/ailang-world/host/verbs"
+)
+
+type operatorHerdrConfig struct {
+	Binary    string `json:"binary"`
+	Digest    string `json:"digest"`
+	Session   string `json:"session"`
+	Workspace string `json:"workspace"`
+	Pane      string `json:"pane"`
+	Terminal  string `json:"terminal"`
+}
+
+type operatorHerdrCommand func(context.Context, ...string) ([]byte, error)
+
+func (h operatorHerdrConfig) destination() string {
+	return strings.Join([]string{h.Session, h.Workspace, h.Pane, h.Terminal}, "/")
+}
+
+var herdrPart = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_:-]{0,63}$`)
+
+func (h operatorHerdrConfig) snapshot(ctx context.Context, call operatorHerdrCommand, run string) error {
+	raw, err := call(ctx, "api", "snapshot")
+	if err != nil {
+		return errors.New("socket")
+	}
+	var reply struct {
+		Result struct {
+			Type     string
+			Snapshot struct {
+				Version    string
+				Protocol   int
+				Workspaces []struct {
+					ID string `json:"workspace_id"`
+				}
+				Panes []struct {
+					Workspace string `json:"workspace_id"`
+					Pane      string `json:"pane_id"`
+					Terminal  string `json:"terminal_id"`
+					Tokens    map[string]string
+				}
+			}
+		}
+	}
+	if len(raw) > 1<<20 || json.Unmarshal(raw, &reply) != nil || reply.Result.Type != "session_snapshot" ||
+		reply.Result.Snapshot.Version != "0.9.3" || reply.Result.Snapshot.Protocol != 22 {
+		return errors.New("version")
+	}
+	var workspaces, panes int
+	for _, w := range reply.Result.Snapshot.Workspaces {
+		if w.ID == h.Workspace {
+			workspaces++
+		}
+	}
+	for _, p := range reply.Result.Snapshot.Panes {
+		if p.Workspace == h.Workspace && p.Pane == h.Pane && p.Terminal == h.Terminal && p.Tokens["run"] == run {
+			panes++
+		}
+	}
+	if workspaces != 1 || panes != 1 {
+		return errors.New("workspace or pane metadata")
+	}
+	return nil
+}
+
+func (h operatorHerdrConfig) command(c runnerConfig) operatorHerdrCommand {
+	return func(ctx context.Context, args ...string) ([]byte, error) {
+		if !h.executable(c) {
+			return nil, errors.New("executable")
+		}
+		env := []string{"HOME=" + c.Home, "PATH=" + runnerSystemPath}
+		return toolprobe.OutputEnv(ctx, h.Binary, c.Home, env, append([]string{"--session", h.Session}, args...)...)
+	}
+}
+
+func (h operatorHerdrConfig) executable(c runnerConfig) bool {
+	st, err := os.Lstat(h.Binary)
+	return err == nil && st.Mode().Perm()&0100 != 0 && h.Digest != "" &&
+		runnerPath(c.Home, h.Binary, c.UID, false, 0) == nil && serviceFileHash(h.Binary) == h.Digest
+}
+
+func (h operatorHerdrConfig) socket(c runnerConfig) bool {
+	path := filepath.Join(c.Home, ".config", "herdr", "sessions", h.Session, "herdr.sock")
+	st, err := os.Lstat(path)
+	return err == nil && st.Mode().Type() == os.ModeSocket && int(st.Sys().(*syscall.Stat_t).Uid) == c.UID &&
+		runnerPath(c.Home, filepath.Dir(path), c.UID, true, 0) == nil
+}
+
+func (e serviceEnv) herdrReview(ctx context.Context, c runnerConfig, run string) store.OperatorHerdrReview {
+	h := c.Herdr
+	if h == nil || !h.executable(c) {
+		return store.OperatorHerdrReview{Block: "executable"}
+	}
+	for _, id := range []string{h.Session, h.Workspace, h.Pane, h.Terminal} {
+		if !herdrPart.MatchString(id) {
+			return store.OperatorHerdrReview{Block: "workspace or pane metadata"}
+		}
+	}
+	if !h.socket(c) {
+		return store.OperatorHerdrReview{Block: "socket"}
+	}
+	if err := h.snapshot(ctx, h.command(c), run); err != nil {
+		return store.OperatorHerdrReview{Block: err.Error()}
+	}
+	wrapper, err := e.herdrWrapper(c)
+	if err != nil {
+		return store.OperatorHerdrReview{Block: "confinement"}
+	}
+	raw, _ := json.Marshal(h)
+	return store.OperatorHerdrReview{Destination: h.destination(), Binding: serviceHash(append(raw, serviceFileHash(wrapper)...))}
+}
+
+func (e serviceEnv) herdrWrapper(c runnerConfig) (string, error) {
+	hosts := filepath.Join(c.Home, ".ailang-world", "hosts")
+	wrapper := filepath.Join(hosts, "bin", "codex-world")
+	binary := resolveDoctorTool("codex", append(append([]string(nil), c.ToolDirs...), "/usr/bin", "/bin"))
+	if runnerPath(c.Home, wrapper, c.UID, false, 0) != nil || binary == "" || c.Executables[binary] == "" ||
+		serviceFileHash(binary) != c.Executables[binary] {
+		return "", errors.New("confinement")
+	}
+	return launchLauncherFiles("codex", hosts, c.Address)
+}
+
+func (e serviceEnv) checkHerdr(ctx context.Context, c runnerConfig, a approval.OperatorAction, run string) error {
+	r := e.herdrReview(ctx, c, run)
+	if r.Block != "" {
+		return errors.New("herdr blocked: " + r.Block)
+	}
+	if r.Destination != operatorFileFact(a, "launch_destination") || r.Binding != operatorFileFact(a, "launch_herdr_config") {
+		return errors.New("herdr blocked: destination or configuration changed")
+	}
+	return nil
+}
+
+func (e serviceEnv) herdrTicket(id string) string {
+	return filepath.Join(filepath.Dir(e.runnerPaths().Log), id+".herdr-ticket")
+}
+
+func (e serviceEnv) dispatchOperatorHerdr(ctx context.Context, job operatorLaunchJob, call operatorHerdrCommand) error {
+	h := job.config.Herdr
+	id := job.row.ID
+	if h == nil || !verbs.ValidOperatorActionID(id) {
+		return store.ErrOperatorInput
+	}
+	path := e.herdrTicket(id)
+	if err := runnerPath(job.config.Home, filepath.Dir(path), job.config.UID, true, 0700); err != nil {
+		return err
+	}
+	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
+	if err != nil {
+		return err
+	}
+	_, err = f.Write(job.secret[:])
+	if err := errors.Join(err, f.Close()); err != nil {
+		return err
+	}
+	if _, err := call(ctx, "pane", "report-metadata", h.Pane, "--source", "ailang-world", "--token", "run="+id); err != nil {
+		return errOperatorHerdrUncertain
+	}
+	if err := h.snapshot(ctx, call, id); err != nil {
+		return errOperatorHerdrUncertain
+	}
+	return e.runHerdrPane(ctx, job, call)
+}
+
+var errOperatorHerdrUncertain = errors.New("herdr hand-off uncertain; inspect the reserved pane and launch receipt")
+
+func (e serviceEnv) runHerdrPane(ctx context.Context, job operatorLaunchJob, call operatorHerdrCommand) error {
+	id := job.row.ID
+	// E4 found zero stdout on success. A transport error cannot prove non-execution.
+	if serviceFileHash(e.paths.Binary) != job.config.Executables[e.paths.Binary] {
+		return errOperatorHerdrUncertain
+	}
+	_, _ = call(ctx, "pane", "run", job.config.Herdr.Pane, shellQuote(e.paths.Binary)+" operator-herdr-worker "+id)
+	return errOperatorHerdrUncertain
+}
+
+func (e serviceEnv) runOperatorHerdrWorker(args []string, out io.Writer, build, pane string) int {
+	if len(args) != 1 || !verbs.ValidOperatorActionID(args[0]) {
+		return exitUsage
+	}
+	tty, err := openLaunchTerminal()
+	if err != nil {
+		return serviceMessage(out, "herdr blocked: terminal", "a controlling TTY is required", "", exitUsage)
+	}
+	defer tty.Close()
+	proc, stop := serveSignalContext()
+	defer stop()
+	if err := e.executeHerdrWorker(proc, args[0], out, build, pane, tty); err != nil {
+		return serviceMessage(out, "herdr blocked: ticket or live launch binding", "inspect the action card and reserved pane", "", exitUsage)
+	}
+	return exitOK
+}
+
+func (e serviceEnv) executeHerdrWorker(proc context.Context, id string, out io.Writer, build, pane string, tty *os.File) error {
+	c, _, err := e.installedRunner()
+	if err != nil || c.Herdr == nil || build != c.Executables[e.paths.Binary] || pane != c.Herdr.Pane {
+		return store.ErrOperatorConflict
+	}
+	ctx, cancel := e.operatorContext(operatorLaunchBudget)
+	defer cancel()
+	ro, err := store.OpenCredentialsReadOnly(c.Credentials)
+	if err != nil {
+		return err
+	}
+	defer ro.Close()
+	row, err := ro.OperatorAction(ctx, id, e.terminal.now())
+	if err != nil || row.State != "running" || !verbs.EpisodeIDPattern.MatchString(row.Episode) {
+		return store.ErrOperatorConflict
+	}
+	ep, err := openRunnerLock(store.OperatorEpisodeLockPath(c.Credentials, row.Episode), 0)
+	if err != nil {
+		return err
+	}
+	defer ep.Close()
+	life, err := runnerLifecycleLock(filepath.Dir(e.paths.Record))
+	if err != nil {
+		return err
+	}
+	defer life.Close()
+	h, err := ro.OperatorHeartbeat(ctx)
+	if err != nil || h.Owner.Nonce != row.Owner || !h.Available(build, "start", e.terminal.now()) {
+		return store.ErrOperatorRunner
+	}
+	_, a, err := ro.ReadOperatorSpawnInput(ctx, id)
+	if err != nil || a.Options.Headless {
+		return store.ErrOperatorConflict
+	}
+	if err := e.checkHerdr(ctx, c, a, id); err != nil {
+		return err
+	}
+	path := e.herdrTicket(id)
+	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
+	if err != nil {
+		return err
+	}
+	defer f.Close()
+	st, err := f.Stat()
+	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 || st.Size() != 32 ||
+		int(st.Sys().(*syscall.Stat_t).Uid) != c.UID || st.Sys().(*syscall.Stat_t).Nlink != 1 {
+		return store.ErrOperatorConflict
+	}
+	job := operatorLaunchJob{config: c, row: row, locks: [3]*os.File{nil, ep, life}, tty: tty}
+	if _, err := io.ReadFull(f, job.secret[:]); err != nil {
+		return err
+	}
+	launch, err := ro.ReadOperatorLaunch(ctx, id)
+	if err != nil || launch.Key.Identity != id+":"+strings.TrimPrefix(serviceHash(job.secret[:]), "sha256:") {
+		return store.ErrOperatorConflict
+	}
+	return e.executeOperatorLaunch(proc, job, out)
+}
--- a/cmd/ailang-worldd/operator_herdr_test.go
+++ b/cmd/ailang-worldd/operator_herdr_test.go
@@ -0,0 +1,183 @@
+package main
+
+import (
+	"context"
+	"errors"
+	"io"
+	"os"
+	"path/filepath"
+	"reflect"
+	"strings"
+	"testing"
+)
+
+const herdrAction = "oa-0123456789abcdef0123456789abcdef"
+
+func herdrCapture(t *testing.T, name string) []byte {
+	t.Helper()
+	raw, err := os.ReadFile(filepath.Join("testdata", "herdr-e4", name))
+	if err != nil {
+		t.Fatal(err)
+	}
+	return raw
+}
+
+// The fake accepts the measured CLI argv only. A successful metadata write or
+// pane run emits nothing, matching meta.json and run.json in the E4 captures.
+func fakeOperatorHerdr(t *testing.T, home string) *operatorHerdrConfig {
+	t.Helper()
+	for _, kv := range os.Environ() {
+		if key, _, _ := strings.Cut(kv, "="); strings.HasPrefix(key, "HERDR_") {
+			t.Setenv(key, "")
+			if err := os.Unsetenv(key); err != nil {
+				t.Fatal(err)
+			}
+		}
+	}
+	for _, name := range []string{"empty.json", "metadata.json", "restart.json", "missing.out"} {
+		if err := os.WriteFile(filepath.Join(home, name), herdrCapture(t, name), 0600); err != nil {
+			t.Fatal(err)
+		}
+	}
+	body := `#!/bin/sh
+set -eu
+[ "$0" = "$HOME/fake-herdr" ] || exit 41
+if /usr/bin/env | /usr/bin/grep -E '^(HERDR_|AILANG_REGISTRY_API_KEY=)' >/dev/null; then exit 42; fi
+printf '%s\n' "$*" >>"$HOME/herdr.calls"
+[ "$1/$2" = "--session/w472e4" ] || exit 43
+shift 2
+case "$*" in
+  'api snapshot')
+    [ "$#" = 2 ] || exit 46
+    if [ -f "$HOME/snapshot" ]; then
+      /bin/cat "$HOME/snapshot"
+    else
+      /usr/bin/sed "s/abc123/$(/bin/cat "$HOME/run-token")/" "$HOME/metadata.json"
+    fi;;
+  'pane report-metadata w1:p1 --source ailang-world --token run=oa-0123456789abcdef0123456789abcdef')
+    [ "$#" = 7 ] || exit 46
+    printf '%s\n' 'oa-0123456789abcdef0123456789abcdef' >"$HOME/run-token";;
+  "pane run w1:p1 $HOME/ailang-worldd operator-herdr-worker oa-0123456789abcdef0123456789abcdef")
+    [ "$#" = 4 ] || exit 46
+    case "$(/bin/cat "$HOME/run-mode" 2>/dev/null || :)" in
+      missing) printf 'missing\n' >"$HOME/run-observed"; /bin/cat "$HOME/missing.out" >&2; exit 1;;
+      lost) printf 'lost\n' >"$HOME/run-observed"; exit 1;;
+      '') printf 'empty\n' >"$HOME/run-observed";;
+      *) exit 44;;
+    esac;;
+  *) exit 45;;
+esac
+`
+	path := filepath.Join(home, "fake-herdr")
+	if err := os.WriteFile(path, []byte(body), 0700); err != nil {
+		t.Fatal(err)
+	}
+	if err := os.WriteFile(filepath.Join(home, "run-token"), []byte("ready\n"), 0600); err != nil {
+		t.Fatal(err)
+	}
+	return &operatorHerdrConfig{Binary: path, Digest: serviceFileHash(path), Session: "w472e4", Workspace: "w1", Pane: "w1:p1", Terminal: "term_661a55834f43d1"}
+}
+
+func TestOperatorHerdrUnavailable(t *testing.T) {
+	home := t.TempDir()
+	c := runnerConfig{Home: home, UID: os.Getuid(), Herdr: fakeOperatorHerdr(t, home)}
+	e := serviceEnv{}
+	ctx := activationTestContext(t)
+	t.Run("executable", func(t *testing.T) {
+		missing := c
+		missing.Herdr = &operatorHerdrConfig{Binary: filepath.Join(home, "absent")}
+		if got := e.herdrReview(ctx, missing, "ready"); got.Block != "executable" {
+			t.Fatalf("want executable blocker, got %+v", got)
+		}
+	})
+	t.Run("socket", func(t *testing.T) {
+		if got := e.herdrReview(ctx, c, "ready"); got.Block != "socket" {
+			t.Fatalf("want socket blocker, got %+v", got)
+		}
+	})
+	for _, row := range []struct{ name, capture, edit, want string }{
+		{"version", "metadata.json", "0.9.4", "version"},
+		{"workspace", "empty.json", "", "workspace or pane metadata"},
+		{"ready", "metadata.json", "ready", ""},
+	} {
+		t.Run(row.name, func(t *testing.T) {
+			raw := string(herdrCapture(t, row.capture))
+			if row.name == "version" {
+				raw = strings.ReplaceAll(raw, "0.9.3", row.edit)
+			} else if row.edit != "" {
+				raw = strings.ReplaceAll(raw, "abc123", row.edit)
+			}
+			path := filepath.Join(home, "snapshot")
+			if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
+				t.Fatal(err)
+			}
+			err := c.Herdr.snapshot(ctx, c.Herdr.command(c), "ready")
+			got := ""
+			if err != nil {
+				got = err.Error()
+			}
+			if got != row.want {
+				t.Fatalf("snapshot: %q, want %q", got, row.want)
+			}
+		})
+	}
+	t.Run("confinement", func(t *testing.T) {
+		if wrapper, err := e.herdrWrapper(c); err == nil || wrapper != "" {
+			t.Fatalf("unconfined launcher accepted: %q %v", wrapper, err)
+		}
+	})
+	raw, err := os.ReadFile(filepath.Join(home, "herdr.calls"))
+	if err != nil || string(raw) != strings.Repeat("--session w472e4 api snapshot\n", 3) {
+		t.Fatalf("expected the fake binary with read-only argv: %q %v", raw, err)
+	}
+}
+
+func TestOperatorHerdrHandoffAdapter(t *testing.T) {
+	home := t.TempDir()
+	c := runnerConfig{Home: home, UID: os.Getuid(), Herdr: fakeOperatorHerdr(t, home)}
+	e := serviceEnv{paths: servicePaths{Home: home, Record: filepath.Join(home, "service.json"), Binary: filepath.Join(home, "ailang-worldd")}}
+	if err := os.WriteFile(e.paths.Binary, []byte("fixture, never executed by this fake"), 0700); err != nil {
+		t.Fatal(err)
+	}
+	c.Executables = map[string]string{e.paths.Binary: serviceFileHash(e.paths.Binary)}
+	if err := os.Mkdir(filepath.Dir(e.runnerPaths().Log), 0700); err != nil {
+		t.Fatal(err)
+	}
+	job := operatorLaunchJob{config: c, secret: [32]byte{31, 5}}
+	job.row.ID = herdrAction
+	ctx := activationTestContext(t)
+	call := c.Herdr.command(c)
+	if err := e.dispatchOperatorHerdr(ctx, job, call); !errors.Is(err, errOperatorHerdrUncertain) {
+		t.Fatalf("empty run output cannot confirm hand-off: %v", err)
+	}
+	path := e.herdrTicket(herdrAction)
+	st, err := os.Lstat(path)
+	if err != nil || st.Mode().Perm() != 0600 {
+		t.Fatalf("ticket mode: %v %v", st, err)
+	}
+	ticket, err := os.ReadFile(path)
+	if err != nil || !reflect.DeepEqual(ticket, job.secret[:]) {
+		t.Fatalf("ticket did not contain exact one-time grant: %v", err)
+	}
+	if err := e.dispatchOperatorHerdr(ctx, job, call); !errors.Is(err, os.ErrExist) {
+		t.Fatalf("second dispatch must stop on the existing ticket: %v", err)
+	}
+	log, err := os.ReadFile(filepath.Join(home, "herdr.calls"))
+	want := "--session w472e4 pane report-metadata w1:p1 --source ailang-world --token run=" + herdrAction + "\n" +
+		"--session w472e4 api snapshot\n--session w472e4 pane run w1:p1 " + shellQuote(e.paths.Binary) + " operator-herdr-worker " + herdrAction + "\n"
+	if err != nil || string(log) != want {
+		t.Fatalf("fixed fake herdr argv = %q, want %q: %v", log, want, err)
+	}
+	run, err := os.ReadFile(filepath.Join(home, "run-observed"))
+	if err != nil || string(run) != "empty\n" {
+		t.Fatalf("fake must exercise the empty-success arm: %q %v", run, err)
+	}
+	puts := func(context.Context, ...string) ([]byte, error) {
+		t.Fatal("invalid id reached herdr")
+		return nil, io.EOF
+	}
+	job.row.ID += "; false"
+	if err := e.dispatchOperatorHerdr(ctx, job, puts); err == nil {
+		t.Fatal("invalid opaque id accepted")
+	}
+}
--- a/cmd/ailang-worldd/operator_launch.go
+++ b/cmd/ailang-worldd/operator_launch.go
@@ -33,6 +33,7 @@
 	config runnerConfig
 	row    store.OperatorActionRow
 	wall   time.Duration
+	tty    *os.File
 	secret [32]byte
 	locks  [3]*os.File // runner, episode, lifecycle
 }
@@ -52,7 +53,7 @@
 		return in, err
 	}
 	in.digest = digest
-	if !a.Options.Headless || a.Store != c.Credentials || c.Backend != "headless" ||
+	if a.Store != c.Credentials || c.Backend != "headless" ||
 		filepath.Base(in.binary) != "codex" || c.Executables[in.binary] != in.digest ||
 		!slices.Contains(c.PresetNames, a.Options.Preset) || operatorFileFact(a, "served_address") != c.Address {
 		return in, store.ErrOperatorConflict
@@ -137,6 +138,14 @@
 	in.prompt = launchPrompt(a.Task, commands)
 	in.argv = launchArgv(start.Agent, start.Model, in.prompt, in.dir, "", c.Address, contextText, "", nil)
 	in.argv[0] = in.binary
+	if !a.Options.Headless {
+		wrapper, err := e.herdrWrapper(c)
+		if err != nil {
+			return in, err
+		}
+		in.argv = interactiveLaunchArgv(wrapper, start.Agent, start.Model, "", contextText, in.prompt, in.dir, nil)
+		in.wall = min(in.wall, time.Duration(self.SecondsLeft)*time.Second)
+	}
 	for _, arg := range in.argv {
 		if strings.Contains(arg, in.token) {
 			return in, store.ErrOperatorConflict
@@ -160,6 +169,11 @@
 	files, a, err := ro.ReadOperatorFiles(ctx, row.ID)
 	if err != nil {
 		return err
+	}
+	if !a.Options.Headless {
+		if err := e.checkHerdr(ctx, c, a, "ready"); err != nil {
+			return err
+		}
 	}
 	if err := e.proveOldTerminalQuiet(); err != nil {
 		return err
@@ -201,6 +215,13 @@
 		return db.ReserveOperatorLaunch(ctx, current, job.secret, in.proof, src.clock)
 	}); err != nil {
 		return err
+	}
+	if !a.Options.Headless {
+		// The TTY worker takes its own episode and lifecycle locks. The
+		// durable launch and pane reservations already exclude replay.
+		lifecycle.Close()
+		episode.Close()
+		return e.dispatchOperatorHerdr(ctx, job, c.Herdr.command(c))
 	}
 	if e.operatorSupervisor != nil {
 		return e.operatorSupervisor(job, log)
@@ -391,6 +412,9 @@
 	if err != nil {
 		return err
 	}
+	if a.Options.Headless != (job.tty == nil) {
+		return store.ErrOperatorConflict
+	}
 	lock := filepath.Join(in.sessions, row.Episode+".launch.lock")
 	if err := launchLockCheck(lock); err != nil {
 		return err
@@ -433,7 +457,11 @@
 	var writer *store.Credentials
 	granted := false
 	started := time.Time{}
-	hooks := agentrun.LaunchHooks{Files: job.locks[:2],
+	locks := job.locks[:2]
+	if job.tty != nil {
+		locks = job.locks[1:2]
+	}
+	hooks := agentrun.LaunchHooks{Files: locks,
 		Before: func() error {
 			var err error
 			writer, err = store.OpenCredentials(runnerDB(c.Credentials))
@@ -451,6 +479,9 @@
 			}
 			err = writer.AuthorizeOperatorSpawn(ctx, row.ID, job.secret, in.proof, e.terminal.now)
 			granted = err == nil
+			if granted && job.tty != nil {
+				return os.Remove(e.herdrTicket(row.ID))
+			}
 			return err
 		},
 		Started: func(pid int) error {
@@ -474,7 +505,14 @@
 	if run == nil {
 		run = agentrun.RunObserved
 	}
-	result, runErr := run(proc, in.argv, in.dir, launchOperatorEnvironment(c, in.token), stdout, stderr, in.wall, hooks)
+	env := launchOperatorEnvironment(c, in.token)
+	var result agentrun.Result
+	var runErr error
+	if job.tty != nil {
+		result, runErr = agentrun.RunInteractiveObserved(proc, in.argv, in.dir, env, job.tty, in.wall, hooks)
+	} else {
+		result, runErr = run(proc, in.argv, in.dir, env, stdout, stderr, in.wall, hooks)
+	}
 	if writer != nil {
 		writer.Close()
 	}
@@ -489,7 +527,14 @@
 	}
 	r.Exit = result.ExitCode
 	r.Status = operatorLaunchExitStatus(proc, result)
-	history := operatorLaunchHistory(in, r, row.Episode, stdout, stderr, started, time.Now())
+	var history store.EpisodeLaunch
+	if job.tty != nil {
+		history = store.EpisodeLaunch{Mode: "interactive", StartedAt: started.UTC().Format(time.RFC3339),
+			EndedAt: time.Now().UTC().Format(time.RFC3339), Exit: r.Exit, FinishReason: r.Status,
+			Host: in.argv[0], ArgvRedacted: redactLaunchArgv(in.argv, in.prompt, in.token), TranscriptState: "missing"}
+	} else {
+		history = operatorLaunchHistory(in, r, row.Episode, stdout, stderr, started, time.Now())
+	}
 	if history.FinishReason == "output-failed" {
 		r.Status = "failed"
 	}
--- a/cmd/ailang-worldd/operator_preparation.go
+++ b/cmd/ailang-worldd/operator_preparation.go
@@ -71,6 +71,11 @@
 				return errOperatorDraining
 			default:
 			}
+			if !action.Options.Headless {
+				if err := e.checkHerdr(ctx, c, action, "ready"); err != nil {
+					return err
+				}
+			}
 			if serviceFileHash(binary) != sha {
 				return &approval.BindingError{Field: "launch_binary_sha256"}
 			}
--- a/cmd/ailang-worldd/operator_service.go
+++ b/cmd/ailang-worldd/operator_service.go
@@ -25,22 +25,24 @@
 Install, stop, cancel, orphan mint revocation, worktree and file disposition and uninstall require typed y. Start uses the approved configuration.
 Config JSON keys: home, uid, address, world, credentials, executables (absolute path to sha256 digest), preset_names, tool_dirs, backend ("headless").
 Optional finish readiness keys: finish_remotes (approved GitHub URLs), finish_ssh_socket (approved login agent socket), finish_https_helper ("gh" or "osxkeychain"). Pin gh, git and any separate HTTPS helper.
+Optional interactive destination: herdr (binary, digest, session, workspace, pane, terminal).
 The World service must already be running. Use absolute, canonical paths and include its installed binary in executables.
 `
 
 type runnerConfig struct {
-	Home              string            `json:"home"`
-	UID               int               `json:"uid"`
-	Address           string            `json:"address"`
-	World             string            `json:"world"`
-	Credentials       string            `json:"credentials"`
-	Executables       map[string]string `json:"executables"`
-	PresetNames       []string          `json:"preset_names"`
-	ToolDirs          []string          `json:"tool_dirs"`
-	Backend           string            `json:"backend"`
-	FinishRemotes     []string          `json:"finish_remotes,omitempty"`
-	FinishHTTPSHelper string            `json:"finish_https_helper,omitempty"`
-	FinishSSHSocket   string            `json:"finish_ssh_socket,omitempty"`
+	Herdr             *operatorHerdrConfig `json:"herdr,omitempty"`
+	Home              string               `json:"home"`
+	UID               int                  `json:"uid"`
+	Address           string               `json:"address"`
+	World             string               `json:"world"`
+	Credentials       string               `json:"credentials"`
+	Executables       map[string]string    `json:"executables"`
+	PresetNames       []string             `json:"preset_names"`
+	ToolDirs          []string             `json:"tool_dirs"`
+	Backend           string               `json:"backend"`
+	FinishRemotes     []string             `json:"finish_remotes,omitempty"`
+	FinishHTTPSHelper string               `json:"finish_https_helper,omitempty"`
+	FinishSSHSocket   string               `json:"finish_ssh_socket,omitempty"`
 }
 
 func (e serviceEnv) runnerPaths() servicePaths {
--- a/cmd/ailang-worldd/operator_start_input.go
+++ b/cmd/ailang-worldd/operator_start_input.go
@@ -15,7 +15,7 @@
 // action signs. It derives the task only from the signed task bytes.
 func operatorStartFacts(ctx context.Context, signed approval.OperatorAction, attempt store.OperatorMintAttempt,
 	presets, profiles, workspace, hosts string, clock func() int64, readPreset presetStartReader) (store.OperatorMintInput, []approval.OperatorResolved, error) {
-	if signed.Kind != "start" || !signed.Options.Headless {
+	if signed.Kind != "start" || !signed.Options.Headless && operatorFileFact(signed, "launch_destination") == "" {
 		return store.OperatorMintInput{}, nil, store.ErrOperatorConflict
 	}
 	read, err := readPreset(ctx, signed.Options.Preset, presets, profiles, presetStartInput{
@@ -72,8 +72,13 @@
 		return store.OperatorMintInput{}, nil, &approval.BindingError{Field: "launch_binary_sha256"}
 	}
 	facts := []approval.OperatorResolved{{Name: "launch_binary", Value: read.launchBinary},
-		{Name: "launch_binary_sha256", Value: digest},
-		{Name: "launch_wall", Value: read.launchWall.String()}, {Name: "mcp_path", Value: mcp}}
+		{Name: "launch_binary_sha256", Value: digest}}
+	if !signed.Options.Headless {
+		for _, name := range []string{"launch_destination", "launch_herdr_config"} {
+			facts = append(facts, approval.OperatorResolved{Name: name, Value: operatorFileFact(signed, name)})
+		}
+	}
+	facts = append(facts, approval.OperatorResolved{Name: "launch_wall", Value: read.launchWall.String()}, approval.OperatorResolved{Name: "mcp_path", Value: mcp})
 	facts = append(facts, mint...)
 	facts = append(facts, approval.OperatorResolved{Name: "served_address", Value: read.preset.Daemon.Addr},
 		approval.OperatorResolved{Name: "served_build", Value: string(build)},
--- a/cmd/ailang-worldd/operator_worktree_reconcile.go
+++ b/cmd/ailang-worldd/operator_worktree_reconcile.go
@@ -36,7 +36,7 @@
 	if err != nil {
 		return key, target, "", err
 	}
-	if signed.Store != credentials || signed.Kind != "start" || !signed.Options.Headless ||
+	if signed.Store != credentials || signed.Kind != "start" || !signed.Options.Headless && operatorFileFact(signed, "launch_destination") == "" ||
 		!verbs.EpisodeIDPattern.MatchString(signed.Episode) || filepath.Base(path) != signed.Episode ||
 		target.Action != id || target.Path != path || target.Branch != "world/"+signed.Episode ||
 		!filepath.IsAbs(target.Repo) || !filepath.IsAbs(target.Common) {
--- a/cmd/ailang-worldd/testdata/herdr-e4/empty.json
+++ b/cmd/ailang-worldd/testdata/herdr-e4/empty.json
@@ -0,0 +1 @@
+{"id":"cli:api:snapshot","result":{"snapshot":{"agents":[],"layouts":[],"panes":[],"protocol":22,"tabs":[],"version":"0.9.3","workspaces":[]},"type":"session_snapshot"}}
--- a/cmd/ailang-worldd/testdata/herdr-e4/metadata.json
+++ b/cmd/ailang-worldd/testdata/herdr-e4/metadata.json
@@ -0,0 +1 @@
+{"id":"cli:api:snapshot","result":{"snapshot":{"agents":[],"focused_pane_id":"w1:p1","focused_tab_id":"w1:t1","focused_workspace_id":"w1","layouts":[{"area":{"height":40,"width":120,"x":0,"y":0},"focused_pane_id":"w1:p1","panes":[{"focused":true,"pane_id":"w1:p1","rect":{"height":40,"width":120,"x":0,"y":0}}],"splits":[],"tab_id":"w1:t1","workspace_id":"w1","zoomed":false}],"panes":[{"agent_status":"unknown","cwd":"/private/tmp/w472e4/home/ws","focused":true,"foreground_cwd":"/private/tmp/w472e4/home/ws","pane_id":"w1:p1","revision":1,"scroll":{"max_offset_from_bottom":0,"offset_from_bottom":0,"viewport_rows":40},"tab_id":"w1:t1","terminal_id":"term_661a55834f43d1","tokens":{"run":"abc123"},"workspace_id":"w1"}],"protocol":22,"tabs":[{"agent_status":"unknown","focused":true,"label":"1","number":1,"pane_count":1,"tab_id":"w1:t1","workspace_id":"w1"}],"version":"0.9.3","workspaces":[{"active_tab_id":"w1:t1","agent_status":"unknown","focused":true,"label":"w472-fixture","number":1,"pane_count":1,"tab_count":1,"workspace_id":"w1"}]},"type":"session_snapshot"}}
--- a/cmd/ailang-worldd/testdata/herdr-e4/missing.out
+++ b/cmd/ailang-worldd/testdata/herdr-e4/missing.out
@@ -0,0 +1 @@
+{"error":{"code":"pane_not_found","message":"pane w9:p9 not found"},"id":"cli:request"}
--- a/cmd/ailang-worldd/testdata/herdr-e4/restart.json
+++ b/cmd/ailang-worldd/testdata/herdr-e4/restart.json
@@ -0,0 +1 @@
+{"id":"cli:api:snapshot","result":{"snapshot":{"agents":[],"focused_pane_id":"w1:p1","focused_tab_id":"w1:t1","focused_workspace_id":"w1","layouts":[{"area":{"height":40,"width":120,"x":0,"y":0},"focused_pane_id":"w1:p1","panes":[{"focused":true,"pane_id":"w1:p1","rect":{"height":40,"width":120,"x":0,"y":0}}],"splits":[],"tab_id":"w1:t1","workspace_id":"w1","zoomed":false}],"panes":[{"agent_status":"unknown","cwd":"/private/tmp/w472e4/home/ws","focused":true,"foreground_cwd":"/private/tmp/w472e4/home/ws","pane_id":"w1:p1","revision":0,"scroll":{"max_offset_from_bottom":0,"offset_from_bottom":0,"viewport_rows":40},"tab_id":"w1:t1","terminal_id":"term_661a55b0ebf9e1","workspace_id":"w1"}],"protocol":22,"tabs":[{"agent_status":"unknown","focused":true,"label":"1","number":1,"pane_count":1,"tab_id":"w1:t1","workspace_id":"w1"}],"version":"0.9.3","workspaces":[{"active_tab_id":"w1:t1","agent_status":"unknown","focused":true,"label":"w472-fixture","number":1,"pane_count":1,"tab_count":1,"workspace_id":"w1"}]},"type":"session_snapshot"}}
--- a/design_docs/semantic-laws.json
+++ b/design_docs/semantic-laws.json
@@ -54,6 +54,8 @@
     "note": "Row 275 ratchet (D-WORLD-127), enforced by host/lawratchet: every exported pure function in a scope file is named by a binding's drift test or exempted here with a reason; a stale exemption fails too.",
     "scope": ["host/approval/*.go", "host/coordinator/*.go", "host/broker/decide.go", "host/broker/decision_law.go", "host/broker/execargs.go", "host/broker/finish_confirm.go", "host/broker/publish_op.go", "host/broker/registry_publish.go", "host/broker/recover.go", "host/store/operator_*.go", "host/store/journal.go"],
     "exempt": [
+      {"go": "host/store/operator_review.go", "func": "OperatorHeartbeat.HerdrReview", "why": "codec and rendering: bounds and decodes the wire catalogue and selects a named preflight message, exercised by TestOperatorHerdrSurface"},
+      {"go": "host/store/operator_review.go", "func": "OperatorStartReview.HerdrAction", "why": "adapter: reuses the bound headless start action construction and appends the measured herdr terminal destination and runner binding, pinned by TestOperatorHerdrSurface"},
       {"go": "host/approval/admit.go", "func": "Verdict.String", "why": "rendering: the name of a bound admitVerdict result"},
       {"go": "host/approval/admit_words.go", "func": "AdmissionRefusal", "why": "rendering: operator-facing words for a bound law's verdict, pinned by its own tests (S1b, TestAdmissionRefusalWords)"},
       {"go": "host/approval/admit_words.go", "func": "VerdictRefusal", "why": "rendering: operator-facing words for a bound law's verdict, pinned by its own tests (S1b, TestAdmissionRefusalWords)"},
--- a/host/agentrun/agentrun.go
+++ b/host/agentrun/agentrun.go
@@ -58,10 +58,15 @@
 // RunInteractive runs in the terminal foreground group. Terminal signals already
 // reach the child; only SIGTERM is forwarded. Cancellation kills only its pid.
 func RunInteractive(ctx context.Context, argv []string, dir string, env []string, tty *os.File, timeout time.Duration) (Result, error) {
+	return RunInteractiveObserved(ctx, argv, dir, env, tty, timeout, LaunchHooks{})
+}
+
+// RunInteractiveObserved uses the same foreground TTY with durable spawn hooks.
+func RunInteractiveObserved(ctx context.Context, argv []string, dir string, env []string, tty *os.File, timeout time.Duration, hooks LaunchHooks) (Result, error) {
 	if tty == nil {
 		return Result{ExitCode: -1, Reason: "exit"}, errors.New("agentrun: terminal required")
 	}
-	return run(ctx, argv, dir, env, tty, tty, tty, timeout, LaunchHooks{})
+	return run(ctx, argv, dir, env, tty, tty, tty, timeout, hooks)
 }
 
 func run(ctx context.Context, argv []string, dir string, env []string, stdout, stderr, tty *os.File, timeout time.Duration, hooks LaunchHooks) (Result, error) {
@@ -150,9 +155,9 @@
 	if tty != nil {
 		var exit *exec.ExitError
 		if errors.As(err, &exit) || runCtx.Err() != nil {
-			return r, nil
+			return r, receiptErr
 		}
-		return r, err
+		return r, errors.Join(err, receiptErr)
 	}
 	// A child that backgrounds descendants must not leave them running.
 	killErr := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
--- a/host/daemon/surface_operator.go
+++ b/host/daemon/surface_operator.go
@@ -28,7 +28,7 @@
 var errOperatorFinishAuth = errors.New("finish blocked: github-auth; repair PATH, GitHub login or Git credential helper in attended service-runner setup and re-run readiness")
 
 func supportedOperatorAction(in *verbs.OperatorIntent) bool {
-	return in != nil && (in.Kind == "start" && in.Headless || in.Kind == "finish")
+	return in != nil && (in.Kind == "start" || in.Kind == "finish")
 }
 
 func (d *Daemon) operatorActionForIntent(ctx context.Context, db *store.Credentials, in *verbs.OperatorIntent, task string, now int64) (store.OperatorHeartbeat, approval.OperatorAction, error) {
@@ -37,6 +37,14 @@
 		if err != nil {
 			return h, approval.OperatorAction{}, err
 		}
+		if !in.Headless {
+			herdr := h.HerdrReview()
+			if herdr.Block != "" {
+				return h, approval.OperatorAction{}, operatorHerdrBlock(herdr.Block)
+			}
+			a, err := entry.HerdrAction(in.Episode, task, h.CatalogueGeneration, herdr)
+			return h, a, err
+		}
 		a, err := entry.Action(in.Episode, task, h.CatalogueGeneration)
 		return h, a, err
 	}
@@ -58,10 +66,24 @@
 	}
 	a, err := entry.Action(h.CatalogueGeneration, in.Ready)
 	return h, a, err
+}
+
+type operatorHerdrBlock string
+
+func (b operatorHerdrBlock) Error() string {
+	return "herdr blocked: " + string(b) + "; use a terminal or add --headless"
+}
+
+// The speculative parse finds the interactive form for blocker reporting.
+// Only the live catalogue permits a review or insertion for that form.
+func operatorVerbCandidate(argv []string) verbs.OperatorAnswer {
+	p := operatorPolicy
+	p.HandoffProven = true
+	return verbs.AdmitOperator(argv, p)
 }
 
 func (d *Daemon) operatorVerb(r *http.Request, argv []string, out *verbAnswer) bool {
-	a := verbs.AdmitOperator(argv, operatorPolicy)
+	a := operatorVerbCandidate(argv)
 	switch a.Class {
 	case verbs.OperatorNever:
 		return out.Class == string(verbs.Never) // Lookup already supplied the refusal.
@@ -75,12 +97,13 @@
 		if err == nil {
 			defer ro.Close()
 			h, action, err := d.operatorActionForIntent(ctx, ro, a.Intent, "", d.approveNow())
+			var herdr operatorHerdrBlock
 			switch {
 			case err == nil:
 				out.Outcome, out.Reason, out.Argv, out.Text = "review", "", action.Argv, action.Review
 				out.CatalogueGeneration = h.CatalogueGeneration
 				return true
-			case errors.Is(err, errOperatorFinishAuth), errors.Is(err, errOperatorFinishChanges):
+			case errors.Is(err, errOperatorFinishAuth), errors.Is(err, errOperatorFinishChanges), errors.As(err, &herdr):
 				out.Outcome, out.Reason, out.CLI = "terminal", err.Error(), a.CLI
 				return true
 			}
@@ -205,9 +228,9 @@
 		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "send argv, operationId, catalogueGeneration and a task of 1–8192 UTF-8 bytes")
 		return
 	}
-	a := verbs.AdmitOperator(body.Argv, operatorPolicy)
+	a := operatorVerbCandidate(body.Argv)
 	if a.Class != verbs.OperatorReview || !supportedOperatorAction(a.Intent) || (a.Intent.Kind == "start") != (body.Task != "") {
-		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "review a supported headless start with a task or a finish without a task")
+		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "review a supported start with a task or a finish without a task")
 		return
 	}
 	if body.CatalogueGeneration <= 0 || !store.ValidOperatorOperationID(body.OperationID) {
@@ -281,7 +304,10 @@
 }
 
 func (d *Daemon) operatorError(w http.ResponseWriter, err error) {
+	var herdr operatorHerdrBlock
 	switch {
+	case errors.As(err, &herdr):
+		writeApprovalRefusal(w, http.StatusServiceUnavailable, "RunnerUnavailable", herdr.Error())
 	case errors.Is(err, errOperatorFinishAuth), errors.Is(err, errOperatorFinishChanges):
 		writeApprovalRefusal(w, http.StatusConflict, "RunnerUnavailable", err.Error())
 	case isOlderStore(err), errors.Is(err, store.ErrOperatorRunner):
--- a/host/daemon/surface_operator_confirm.go
+++ b/host/daemon/surface_operator_confirm.go
@@ -8,6 +8,7 @@
 	"encoding/json"
 	"errors"
 	"net/http"
+	"slices"
 	"strings"
 
 	"github.com/sunholo-data/ailang-world/host/approval"
@@ -93,7 +94,9 @@
 		d.operatorError(w, pathErr)
 		return
 	}
-	supported := a.Kind == "start" && a.Options.Headless || a.Kind == "finish" && a.Options.ConfirmOnSurface
+	supported := a.Kind == "start" && (a.Options.Headless || slices.ContainsFunc(a.Resolution, func(f approval.OperatorResolved) bool {
+		return f.Name == "launch_destination" && f.Value != ""
+	})) || a.Kind == "finish" && a.Options.ConfirmOnSurface
 	if err != nil || !supported || a.ID != id || a.Episode != row.Episode || a.Kind != row.Kind || a.Store != served ||
 		!bytes.Equal(row.Digest, digest[:]) || body.Digest != hex.EncodeToString(row.Digest) || len(row.Challenge) != 32 {
 		d.operatorError(w, store.ErrOperatorConflict)
--- a/host/daemon/surface_operator_herdr_test.go
+++ b/host/daemon/surface_operator_herdr_test.go
@@ -0,0 +1,77 @@
+package daemon
+
+import (
+	"encoding/hex"
+	"encoding/json"
+	"net/url"
+	"strings"
+	"testing"
+	"time"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
+	"github.com/sunholo-data/ailang-world/host/hashref"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+func TestOperatorHerdrSurface(t *testing.T) {
+	f := newOperatorHTTP(t, time.Minute)
+	entry, err := f.h.StartReview("sol")
+	if err != nil {
+		t.Fatal(err)
+	}
+	set := func(h store.OperatorHerdrReview) {
+		f.h.Catalogue = opJSON(map[string]any{"sol": entry, store.OperatorHerdrCatalogueKey: h})
+		f.publish()
+	}
+	b := opRequest(1)
+	b.Argv = approval.OperatorArgv("start", "ep-1", approval.OperatorOptions{Preset: "sol"})
+	bar := func() verbAnswer {
+		t.Helper()
+		w := f.do("GET", "/surface/verb.json?q="+url.QueryEscape(strings.Join(b.Argv, " ")), nil, nil)
+		var a verbAnswer
+		if err := json.Unmarshal(w.Body.Bytes(), &a); w.Code != 200 || err != nil {
+			t.Fatalf("bar: %d %q %v", w.Code, w.Body, err)
+		}
+		return a
+	}
+	for _, block := range []string{"executable", "socket", "version", "workspace or pane metadata", "confinement"} {
+		t.Run(block, func(t *testing.T) {
+			set(store.OperatorHerdrReview{Block: block})
+			before := f.evidence()
+			a := bar()
+			want := "herdr blocked: " + block + "; use a terminal or add --headless"
+			if a.Outcome != "terminal" || a.Reason != want || a.CLI == "" || f.evidence() != before {
+				t.Fatalf("preflight refusal: %+v", a)
+			}
+			resp := f.do("POST", operatorPath, opJSON(b), nil)
+			f.refuse(before, resp, 503, "RunnerUnavailable")
+			if !strings.Contains(resp.Body.String(), want) {
+				t.Fatalf("POST lost blocker: %s", resp.Body)
+			}
+		})
+	}
+	const destination = "w472e4/w1/w1:p1/term_661a55834f43d1"
+	binding := hashref.SumSHA256([]byte("fixture reviewed configuration")).String()
+	set(store.OperatorHerdrReview{Destination: destination, Binding: binding})
+	a := bar()
+	if a.Outcome != "review" || !strings.Contains(a.Text, "Confined herdr "+destination) {
+		t.Fatalf("review omitted the exact destination: %+v", a)
+	}
+	b.CatalogueGeneration = a.CatalogueGeneration
+	key := approvaltest.NewSigner(45)
+	f.enrolSSH("fixture-ssh", key)
+	s := f.request(b)
+	row := f.row(s.ID)
+	var signed approval.OperatorAction
+	if signed, err = approval.DecodeOperatorAction(row.Action); err != nil || signed.Options.Headless ||
+		!strings.Contains(signed.Review, destination) || !strings.Contains(string(row.Action), binding) {
+		t.Fatalf("signed destination or mode: %+v %v", signed, err)
+	}
+	msg := opMessage(t, [32]byte(row.Digest), [32]byte(row.Challenge), row.ExpiresAt)
+	post := f.do("POST", s.Href+"/confirm", sshBody(hex.EncodeToString(row.Digest), key.Sign(approval.OperatorActionNamespace, msg)), nil)
+	card := f.do("GET", s.Href, nil, nil)
+	if post.Code != 200 || f.row(s.ID).State != "confirmed" || !strings.Contains(card.Body.String(), "herdr pane "+destination) {
+		t.Fatalf("interactive confirmation or card: %d %q", post.Code, card.Body)
+	}
+}
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -128,6 +128,20 @@
 			return
 		}
 	}
+	if row.Kind == "start" && status.Href != "" {
+		if a, err := approval.DecodeOperatorAction(row.Action); err == nil && !a.Options.Headless {
+			for _, fact := range a.Resolution {
+				if fact.Name == "launch_destination" {
+					line := "herdr pane " + fact.Value
+					if status.Reason != "" {
+						line += " · " + status.Reason
+					}
+					status.Reason = line
+					break
+				}
+			}
+		}
+	}
 	// S10d (judge-454 N1): an expired linked card keeps its commit and its status line.
 	if status.Href != "" && row.Kind == "finish" && (row.Owner != "" || row.State == "expired" || row.State == "succeeded" || row.State == "failed") {
 		cas := store.OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
--- a/host/store/operator_files.go
+++ b/host/store/operator_files.go
@@ -37,7 +37,7 @@
 		return state, action, err
 	}
 	action, err = decodeOperatorMintAction(row)
-	if err != nil || !action.Options.Headless {
+	if err != nil || !admittedOperatorStart(action) {
 		return state, action, ErrOperatorConflict
 	}
 	err = tx.QueryRowContext(ctx, `SELECT w.identity, s.start_json, c.credential_id, c.episode_id, c.grants_json,
--- a/host/store/operator_herdr_test.go
+++ b/host/store/operator_herdr_test.go
@@ -0,0 +1,92 @@
+package store
+
+import (
+	"encoding/json"
+	"errors"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+)
+
+func TestOperatorHerdrHandoff(t *testing.T) {
+	digest := "sha256:" + hex64("fixture codex")
+	destination := "w472e4/w1/w1:p1/term_661a55834f43d1"
+	facts := []approval.OperatorResolved{
+		{Name: "launch_binary_sha256", Value: digest},
+		{Name: "launch_destination", Value: destination},
+		{Name: "launch_herdr_config", Value: "sha256:" + hex64("fixture runner configuration")},
+	}
+	f := newOperatorPinFixtureWithFacts(t, false, facts, startRecoveryTestContext(t))
+	id := f.in.Attempt.CAS.ID
+	row := getOperator(t, f.c, id, pinNow)
+	a, err := approval.DecodeOperatorAction(row.Action)
+	if err != nil {
+		t.Fatal(err)
+	}
+	a.Options.Headless = false
+	a.Argv = approval.OperatorArgv(a.Kind, a.Episode, a.Options)
+	f.proof = signOperatorPinAction(t, f.c, row, a)
+	f.in.Attempt.CAS.Digest, err = approval.OperatorSignatureDigest(a)
+	if err != nil {
+		t.Fatal(err)
+	}
+	f.mint(t)
+	now := func() int64 { return pinNow }
+	for _, value := range []string{"files-identity", OperatorFilesPublished} {
+		files, _, err := f.c.ReadOperatorFiles(f.ctx, id)
+		if err != nil {
+			t.Fatal(err)
+		}
+		if err := f.c.RecordOperatorFiles(f.ctx, files, value, f.proof, now); err != nil {
+			t.Fatal(err)
+		}
+	}
+	ready, err := f.c.ReadOperatorStartRecovery(f.ctx, id)
+	if err != nil || ready.Window != OperatorStartPrepared {
+		t.Fatalf("ready = %+v, %v", ready, err)
+	}
+	secret := [32]byte{1}
+	if err := f.c.ReserveOperatorLaunch(f.ctx, ready, secret, f.proof, now); err != nil {
+		t.Fatal(err)
+	}
+	key := OperatorStepKey{Action: ready.CAS, Kind: "herdr-handoff", Identity: destination, Owner: ready.Owner}
+	step, err := f.c.OperatorStep(f.ctx, key)
+	if err != nil || step.Phase != "reserved" || step.Version != 1 || len(step.Receipt) != 0 {
+		t.Fatalf("pane must be durably reserved before send: %+v %v", step, err)
+	}
+	before := f.snapshot(t)
+	f.assertRefused(t, before, f.c.ReserveOperatorLaunch(f.ctx, ready, secret, f.proof, now), ErrOperatorConflict)
+	f.assertRefused(t, before, f.c.AuthorizeOperatorSpawn(f.ctx, id, [32]byte{2}, f.proof, now), ErrOperatorConflict)
+	if _, _, err := f.c.ReadOperatorSpawnInput(f.ctx, id); err != nil {
+		t.Fatal(err)
+	}
+	if err := f.c.AuthorizeOperatorSpawn(f.ctx, id, secret, f.proof, now); err != nil {
+		t.Fatal(err)
+	}
+	f.assertRefused(t, f.snapshot(t), f.c.AuthorizeOperatorSpawn(f.ctx, id, secret, f.proof, now), ErrOperatorConflict)
+	launch, err := f.c.ReadOperatorLaunch(f.ctx, id)
+	if err != nil {
+		t.Fatal(err)
+	}
+	receipt := OperatorLaunchReceipt{Run: id, Executable: digest, PID: 42, Birth: "fixture observed", Status: "launched"}
+	if err := f.c.RecordOperatorLaunch(f.ctx, launch, receipt, nil, now()); err != nil {
+		t.Fatal(err)
+	}
+	observed, err := f.c.OperatorStep(f.ctx, key)
+	var got OperatorLaunchReceipt
+	if err != nil || observed.Phase != "observed" || observed.Version != 2 || json.Unmarshal(observed.Receipt, &got) != nil || got != receipt {
+		t.Fatalf("exact World receipt: %+v %v", observed, err)
+	}
+	launch, err = f.c.ReadOperatorLaunch(f.ctx, id)
+	if err != nil {
+		t.Fatal(err)
+	}
+	receipt.Status = "stopped"
+	f.assertRefused(t, f.snapshot(t), f.c.RecordOperatorLaunch(f.ctx, launch, receipt, &EpisodeLaunch{Mode: "headless"}, now()), ErrOperatorConflict)
+	if err := f.c.RecordOperatorLaunch(f.ctx, launch, receipt, &EpisodeLaunch{Mode: "interactive"}, now()); err != nil {
+		t.Fatal(err)
+	}
+	if _, _, err := f.c.ReadOperatorSpawnInput(f.ctx, id); !errors.Is(err, ErrOperatorConflict) {
+		t.Fatalf("completed ticket replay: %v", err)
+	}
+}
--- a/host/store/operator_launch.go
+++ b/host/store/operator_launch.go
@@ -64,9 +64,16 @@
 	if err != nil || current != reviewed || current.Window != OperatorStartPrepared {
 		return ErrOperatorConflict
 	}
-	if _, _, err := operatorSpawnInput(ctx, tx, row, proof, now, false); err != nil {
+	_, a, err := operatorSpawnInput(ctx, tx, row, proof, now, false)
+	if err != nil {
 		return err
 	}
+	if !a.Options.Headless {
+		key := OperatorStepKey{Action: current.CAS, Owner: current.Owner, Kind: "herdr-handoff", Identity: mintFact(a, "launch_destination"), Version: 1}
+		if err := reserveOperatorStep(ctx, tx, key, now); err != nil {
+			return err
+		}
+	}
 	if err := reserveOperatorStep(ctx, tx, operatorLaunchKey(current, handoff), now); err != nil {
 		return err
 	}
@@ -178,6 +185,19 @@
 	}
 	if s.Phase == "reserved" && (s.Key.Version == 1 || s.Key.Version == 2) && len(raw) == 0 && s.Key.Owner == row.Owner &&
 		(row.State == "running" || row.State == "uncertain") {
+		a, err := decodeOperatorMintAction(row)
+		if err != nil {
+			return s, row, ErrOperatorConflict
+		}
+		if !a.Options.Headless {
+			var exact bool
+			err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM operator_action_steps
+				WHERE action_id=? AND kind='herdr-handoff' AND identity=? AND owner=? AND phase='reserved' AND version=1)`,
+				id, mintFact(a, "launch_destination"), row.Owner).Scan(&exact)
+			if err != nil || !exact {
+				return s, row, ErrOperatorConflict
+			}
+		}
 		return s, row, nil
 	}
 	if s.Phase != "observed" || json.Unmarshal(raw, &s.Receipt) != nil || s.Receipt.Run != id ||
@@ -243,6 +263,10 @@
 	if err != nil || decodeErr != nil || s != reviewed || r.Run != row.ID || r.Executable != mintFact(a, "launch_binary_sha256") {
 		return ErrOperatorConflict
 	}
+	mode := "headless"
+	if !a.Options.Headless {
+		mode = "interactive"
+	}
 	var terminal string
 	switch s.Phase {
 	case "reserved":
@@ -256,7 +280,7 @@
 		}
 	case "observed":
 		if s.Receipt.Status != "launched" || r.PID != s.Receipt.PID || r.Birth != s.Receipt.Birth ||
-			history == nil || history.Mode != "headless" || history.Exit != r.Exit {
+			history == nil || history.Mode != mode || history.Exit != r.Exit {
 			return ErrOperatorConflict
 		}
 		switch r.Status {
@@ -275,6 +299,12 @@
 	if err := operatorChangedOne(change, err); err != nil {
 		return err
 	}
+	if terminal == "succeeded" && !a.Options.Headless {
+		key := OperatorStepKey{Action: s.Key.Action, Owner: s.Key.Owner, Kind: "herdr-handoff", Identity: mintFact(a, "launch_destination"), Version: 1}
+		if err := observeOperatorStep(ctx, tx, key, raw); err != nil {
+			return err
+		}
+	}
 	if terminal != "" {
 		change, err = tx.ExecContext(ctx, `UPDATE operator_actions SET state=?,owner=NULL,terminal_at=?,generation=generation+1
 			WHERE id=? AND digest=? AND generation=? AND owner=? AND state='running'`,
--- a/host/store/operator_mint.go
+++ b/host/store/operator_mint.go
@@ -129,7 +129,7 @@
 	if err != nil {
 		return err
 	}
-	if a.Store != c.lock.dbPath || !a.Options.Headless {
+	if a.Store != c.lock.dbPath || !admittedOperatorStart(a) {
 		return ErrOperatorConflict
 	}
 	b, err := proof.Bind(a, [32]byte(row.Challenge), row.ExpiresAt, row.Artifact)
@@ -264,8 +264,10 @@
 	err = db.QueryRowContext(ctx, `SELECT version, receipt FROM operator_action_steps WHERE kind = 'mint'
 		AND identity = ? AND action_id = ? AND phase = 'observed' AND owner = ?
 		AND NOT EXISTS (SELECT 1 FROM operator_action_steps WHERE action_id = ? AND kind NOT IN ('operation','worktree','mint') AND NOT (? AND kind = 'files')
-		AND NOT (? AND kind = 'launch' AND phase='reserved'))`,
-		id, id, row.Owner, id, fileStage, launchStage).Scan(&r.StepVersion, &receipt)
+		AND NOT (? AND kind = 'launch' AND phase='reserved')
+		AND NOT (? AND kind = 'herdr-handoff' AND phase='reserved' AND identity=? AND owner=?))`,
+		id, id, row.Owner, id, fileStage, launchStage, launchStage && !a.Options.Headless,
+		mintFact(a, "launch_destination"), row.Owner).Scan(&r.StepVersion, &receipt)
 	if err != nil {
 		return OperatorMintReceipt{}, fmt.Errorf("mint evidence unavailable or later effect reserved: %w", err)
 	}
--- a/host/store/operator_review.go
+++ b/host/store/operator_review.go
@@ -21,6 +21,29 @@
 	Binary, BinaryDigest, Wall, Committer string
 }
 
+const OperatorHerdrCatalogueKey = "_herdr"
+
+type OperatorHerdrReview struct {
+	Destination, Binding, Block string
+}
+
+func (h OperatorHeartbeat) HerdrReview() OperatorHerdrReview {
+	var catalogue map[string]json.RawMessage
+	var v OperatorHerdrReview
+	if len(h.Catalogue) <= 16*approval.MaxOperatorActionBytes && json.Unmarshal(h.Catalogue, &catalogue) == nil &&
+		json.Unmarshal(catalogue[OperatorHerdrCatalogueKey], &v) == nil {
+		switch v.Block {
+		case "executable", "socket", "version", "workspace or pane metadata", "confinement":
+			return OperatorHerdrReview{Block: v.Block}
+		case "":
+			if v.Destination != "" && operatorLaunchDigest(v.Binding) {
+				return v
+			}
+		}
+	}
+	return OperatorHerdrReview{Block: "executable"}
+}
+
 func (h OperatorHeartbeat) StartReview(preset string) (OperatorStartReview, error) {
 	var catalogue map[string]OperatorStartReview
 	if len(h.Catalogue) > 16*approval.MaxOperatorActionBytes || json.Unmarshal(h.Catalogue, &catalogue) != nil {
@@ -33,9 +56,22 @@
 	return v, nil
 }
 
+func admittedOperatorStart(a approval.OperatorAction) bool {
+	return a.Options.Headless || mintFact(a, "launch_destination") != "" && operatorLaunchDigest(mintFact(a, "launch_herdr_config"))
+}
+
 // Action derives the only browser-start envelope from the published inputs.
 // The initially empty ID is assigned only by the request writer.
 func (v OperatorStartReview) Action(episode, task string, generation int64) (approval.OperatorAction, error) {
+	return v.action(episode, task, generation, nil)
+}
+
+// HerdrAction attaches the destination and configuration digest from the runner's preflight.
+func (v OperatorStartReview) HerdrAction(episode, task string, generation int64, herdr OperatorHerdrReview) (approval.OperatorAction, error) {
+	return v.action(episode, task, generation, &herdr)
+}
+
+func (v OperatorStartReview) action(episode, task string, generation int64, herdr *OperatorHerdrReview) (approval.OperatorAction, error) {
 	start := v.Start
 	start.Episode, start.Branch = episode, "world/"+episode
 	start.Task = &StartTask{
@@ -50,22 +86,29 @@
 	}
 	worktree := filepath.Join(v.Workspace, episode)
 	facts := []approval.OperatorResolved{{Name: "launch_binary", Value: v.Binary},
-		{Name: "launch_binary_sha256", Value: v.BinaryDigest}, {Name: "launch_wall", Value: v.Wall}, {Name: "mcp_path"}}
+		{Name: "launch_binary_sha256", Value: v.BinaryDigest}}
+	mode := "Headless"
+	if herdr != nil {
+		mode = "Confined herdr " + herdr.Destination + " ·"
+		facts = append(facts, approval.OperatorResolved{Name: "launch_destination", Value: herdr.Destination},
+			approval.OperatorResolved{Name: "launch_herdr_config", Value: herdr.Binding})
+	}
+	facts = append(facts, approval.OperatorResolved{Name: "launch_wall", Value: v.Wall}, approval.OperatorResolved{Name: "mcp_path"})
 	facts = append(facts, mint...)
 	facts = append(facts, approval.OperatorResolved{Name: "served_address", Value: v.Address},
 		approval.OperatorResolved{Name: "served_build", Value: v.Build}, approval.OperatorResolved{Name: "served_interpreter", Value: v.Interpreter},
 		approval.OperatorResolved{Name: "worktree_path", Value: worktree})
 	var review strings.Builder
-	fmt.Fprintf(&review, "Episode %s from %s (%s)\nRepository %s\nRemote %s = %s\nBase %s @ %s\nNew worktree %s on %s\nHeadless %s %s, cap %s\nCommitter %s\nProfile %s %s\nSession %ds\n",
+	fmt.Fprintf(&review, "Episode %s from %s (%s)\nRepository %s\nRemote %s = %s\nBase %s @ %s\nNew worktree %s on %s\n%s %s %s, cap %s\nCommitter %s\nProfile %s %s\nSession %ds\n",
 		episode, start.Preset.Name, start.Preset.SHA256, start.Repo, start.Remote.Name, start.Remote.URL, start.Base.Branch, start.Base.SHA, worktree, start.Branch,
-		start.Agent, start.Model, v.Wall, v.Committer, v.Profile.Project, v.Profile.Digest, start.TTLS)
+		mode, start.Agent, start.Model, v.Wall, v.Committer, v.Profile.Project, v.Profile.Digest, start.TTLS)
 	for _, check := range start.Checks {
 		fmt.Fprintf(&review, "Check %s (%s)\n", check.Name, check.Sandbox)
 	}
 	for _, grant := range v.Grants {
 		fmt.Fprintf(&review, "Grant %s %s budget %d\n", grant.Effect, grant.Scope, grant.Budget)
 	}
-	o := approval.OperatorOptions{Preset: start.Preset.Name, Headless: true}
+	o := approval.OperatorOptions{Preset: start.Preset.Name, Headless: herdr == nil}
 	return approval.OperatorAction{Schema: approval.OperatorActionSchema, Kind: "start", Episode: episode, Store: v.Store,
 		Argv: approval.OperatorArgv("start", episode, o), Options: o, Task: task, Review: review.String(), Resolution: facts}, nil
 }
--- a/host/store/operator_worktree.go
+++ b/host/store/operator_worktree.go
@@ -35,7 +35,7 @@
 	if err != nil {
 		return key, err
 	}
-	if c.lock == nil || action.Store != c.lock.dbPath || !action.Options.Headless {
+	if c.lock == nil || action.Store != c.lock.dbPath || !admittedOperatorStart(action) {
 		return key, ErrOperatorConflict
 	}
 	b, err := proof.Bind(action, [32]byte(row.Challenge), row.ExpiresAt, row.Artifact)
--- a/host/surfacepage/app/app.js
+++ b/host/surfacepage/app/app.js
@@ -1952,7 +1952,7 @@
         typeof argv[3] !== 'string' || !EPISODE_ID.test(argv[3]) || argv[4] !== '--preset' ||
         typeof argv[5] !== 'string' || !PRESET_ID.test(argv[5]) || argv[5] === 'se-tools' ||
         !Number.isSafeInteger(catalogueGeneration) || catalogueGeneration <= 0) return false;
-    if (argv[2] === 'start') return argv.length === 8 && argv[6] === '--launch' && argv[7] === '--headless';
+    if (argv[2] === 'start') return argv[6] === '--launch' && (argv.length === 7 || (argv.length === 8 && argv[7] === '--headless'));
     return argv[2] === 'finish' && argv[6] === '--confirm-on-surface' &&
       (argv.length === 7 || (argv.length === 8 && argv[7] === '--ready'));
   }
--- a/host/surfacepage/app_operator_test.go
+++ b/host/surfacepage/app_operator_test.go
@@ -222,3 +222,14 @@
 assert.equal(link,href);
 `)
 }
+
+func TestOperatorHerdrBar(t *testing.T) {
+	runOperatorBar(t, `
+const handoff = argv.slice(0,7);
+assert.deepEqual(review({argv:handoff}).review.argv,handoff);
+assert.equal((await app.operatorRequestControl(review({argv:handoff}).review,io).submit('literal')).href,href);
+assert.deepEqual(posts[0].argv,handoff);
+assert.equal(review({argv:[...handoff,'--interactive']}).review,undefined);
+assert.equal(review({argv:handoff.slice(0,6)}).review,undefined);
+`)
+}
````

### M2 — The hand-off window and TTY confinement

````diff M2
--- a/cmd/ailang-worldd/operator_herdr.go
+++ b/cmd/ailang-worldd/operator_herdr.go
@@ -187,7 +187,31 @@
 		return errOperatorHerdrUncertain
 	}
 	_, _ = call(ctx, "pane", "run", job.config.Herdr.Pane, shellQuote(e.paths.Binary)+" operator-herdr-worker "+id)
-	return errOperatorHerdrUncertain
+	return observeOperatorHerdr(ctx, job, call)
+}
+
+func observeOperatorHerdr(ctx context.Context, job operatorLaunchJob, call operatorHerdrCommand) error {
+	h, id := job.config.Herdr, job.row.ID
+	if err := h.snapshot(ctx, call, id); err != nil {
+		return errOperatorHerdrUncertain
+	}
+	ro, err := store.OpenCredentialsReadOnly(runnerDB(job.config.Credentials))
+	if err != nil {
+		return errOperatorHerdrUncertain
+	}
+	defer ro.Close()
+	launch, err := ro.ReadOperatorLaunch(ctx, id)
+	if err != nil || launch.Phase != "observed" || launch.NoSpawn {
+		return errOperatorHerdrUncertain
+	}
+	step, err := ro.OperatorStep(ctx, store.OperatorStepKey{Action: launch.Key.Action, Kind: "herdr-handoff", Identity: h.destination()})
+	var receipt store.OperatorLaunchReceipt
+	if err != nil || step.Phase != "observed" || step.Version != 2 || step.Owner != launch.Key.Owner ||
+		json.Unmarshal(step.Receipt, &receipt) != nil || receipt.Run != id || receipt.Executable != launch.Receipt.Executable ||
+		receipt.PID != launch.Receipt.PID || receipt.Birth != launch.Receipt.Birth || receipt.Status != "launched" {
+		return errOperatorHerdrUncertain
+	}
+	return nil
 }
 
 func (e serviceEnv) runOperatorHerdrWorker(args []string, out io.Writer, build, pane string) int {
@@ -223,6 +247,9 @@
 	if err != nil || row.State != "running" || !verbs.EpisodeIDPattern.MatchString(row.Episode) {
 		return store.ErrOperatorConflict
 	}
+	if e.terminal.now() >= row.ExpiresAt {
+		return store.ErrOperatorExpired
+	}
 	ep, err := openRunnerLock(store.OperatorEpisodeLockPath(c.Credentials, row.Episode), 0)
 	if err != nil {
 		return err
@@ -233,6 +260,12 @@
 		return err
 	}
 	defer life.Close()
+	if lock, err := openRunnerLock(c.Credentials+".operator-runner.lock", 0); err == nil {
+		lock.Close()
+		return store.ErrOperatorRunner
+	} else if !errors.Is(err, syscall.EWOULDBLOCK) {
+		return store.ErrOperatorRunner
+	}
 	h, err := ro.OperatorHeartbeat(ctx)
 	if err != nil || h.Owner.Nonce != row.Owner || !h.Available(build, "start", e.terminal.now()) {
 		return store.ErrOperatorRunner
@@ -241,9 +274,6 @@
 	if err != nil || a.Options.Headless {
 		return store.ErrOperatorConflict
 	}
-	if err := e.checkHerdr(ctx, c, a, id); err != nil {
-		return err
-	}
 	path := e.herdrTicket(id)
 	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
 	if err != nil {
--- a/cmd/ailang-worldd/operator_herdr_test.go
+++ b/cmd/ailang-worldd/operator_herdr_test.go
@@ -49,6 +49,7 @@
 case "$*" in
   'api snapshot')
     [ "$#" = 2 ] || exit 46
+    [ ! -f "$HOME/snapshot-fail" ] || exit 1
     if [ -f "$HOME/snapshot" ]; then
       /bin/cat "$HOME/snapshot"
     else
@@ -56,8 +57,11 @@
     fi;;
   'pane report-metadata w1:p1 --source ailang-world --token run=oa-0123456789abcdef0123456789abcdef')
     [ "$#" = 7 ] || exit 46
+    if [ -f "$HOME/herdr-store" ]; then
+      [ "$(/usr/bin/sqlite3 -readonly "$(/bin/cat "$HOME/herdr-store")" "SELECT count(*) FROM operator_action_steps WHERE kind IN ('launch','herdr-handoff') AND phase='reserved'")" = 2 ] || exit 47
+    fi
     printf '%s\n' 'oa-0123456789abcdef0123456789abcdef' >"$HOME/run-token";;
-  "pane run w1:p1 $HOME/ailang-worldd operator-herdr-worker oa-0123456789abcdef0123456789abcdef")
+  "pane run w1:p1 $HOME/ailang-worldd operator-herdr-worker oa-0123456789abcdef0123456789abcdef"|"pane run w1:p1 $HOME/.ailang-world/bin/ailang-worldd operator-herdr-worker oa-0123456789abcdef0123456789abcdef")
     [ "$#" = 4 ] || exit 46
     case "$(/bin/cat "$HOME/run-mode" 2>/dev/null || :)" in
       missing) printf 'missing\n' >"$HOME/run-observed"; /bin/cat "$HOME/missing.out" >&2; exit 1;;
@@ -133,7 +137,13 @@
 }
 
 func TestOperatorHerdrHandoffAdapter(t *testing.T) {
+	t.Run("empty-success", func(t *testing.T) { testOperatorHerdrAdapter(t, "", "empty") })
+	t.Run("missing-pane", func(t *testing.T) { testOperatorHerdrAdapter(t, "missing", "missing") })
+}
+
+func testOperatorHerdrAdapter(t *testing.T, mode, observed string) {
 	home := t.TempDir()
+	seedStartFixtureFile(t, filepath.Join(home, "run-mode"), []byte(mode))
 	c := runnerConfig{Home: home, UID: os.Getuid(), Herdr: fakeOperatorHerdr(t, home)}
 	e := serviceEnv{paths: servicePaths{Home: home, Record: filepath.Join(home, "service.json"), Binary: filepath.Join(home, "ailang-worldd")}}
 	if err := os.WriteFile(e.paths.Binary, []byte("fixture, never executed by this fake"), 0700); err != nil {
@@ -164,13 +174,13 @@
 	}
 	log, err := os.ReadFile(filepath.Join(home, "herdr.calls"))
 	want := "--session w472e4 pane report-metadata w1:p1 --source ailang-world --token run=" + herdrAction + "\n" +
-		"--session w472e4 api snapshot\n--session w472e4 pane run w1:p1 " + shellQuote(e.paths.Binary) + " operator-herdr-worker " + herdrAction + "\n"
+		"--session w472e4 api snapshot\n--session w472e4 pane run w1:p1 " + shellQuote(e.paths.Binary) + " operator-herdr-worker " + herdrAction + "\n--session w472e4 api snapshot\n"
 	if err != nil || string(log) != want {
 		t.Fatalf("fixed fake herdr argv = %q, want %q: %v", log, want, err)
 	}
 	run, err := os.ReadFile(filepath.Join(home, "run-observed"))
-	if err != nil || string(run) != "empty\n" {
-		t.Fatalf("fake must exercise the empty-success arm: %q %v", run, err)
+	if err != nil || string(run) != observed+"\n" {
+		t.Fatalf("fake must exercise its requested run arm: %q %v", run, err)
 	}
 	puts := func(context.Context, ...string) ([]byte, error) {
 		t.Fatal("invalid id reached herdr")
--- a/cmd/ailang-worldd/operator_herdr_window_test.go
+++ b/cmd/ailang-worldd/operator_herdr_window_test.go
@@ -0,0 +1,313 @@
+package main
+
+import (
+	"bytes"
+	"encoding/json"
+	"errors"
+	"io"
+	"net"
+	"net/http"
+	"os"
+	"os/exec"
+	"path/filepath"
+	"reflect"
+	"slices"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
+	"github.com/sunholo-data/ailang-world/host/authority"
+	"github.com/sunholo-data/ailang-world/host/ptytest"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+func herdrSocketMarker(t *testing.T, c runnerConfig) {
+	t.Helper()
+	dir := filepath.Join(c.Home, ".config", "herdr", "sessions", c.Herdr.Session)
+	if err := os.MkdirAll(dir, 0700); err != nil {
+		t.Fatal(err)
+	}
+	pwd, err := os.Getwd()
+	if err != nil {
+		t.Fatal(err)
+	}
+	t.Chdir(dir) // Keep sockaddr_un within its length limit. No process connects.
+	sock, err := net.ListenUnix("unix", &net.UnixAddr{Name: "herdr.sock", Net: "unix"})
+	t.Chdir(pwd)
+	if err != nil {
+		t.Fatal(err)
+	}
+	sock.SetUnlinkOnClose(false)
+	t.Cleanup(func() { _ = sock.Close() })
+}
+
+func prepareHerdrWindow(t *testing.T) (*operatorLaunchRig, operatorLaunchJob) {
+	t.Helper()
+	agent := `#!/bin/sh
+set -eu
+[ -t 0 ] && [ -t 1 ] && [ -t 2 ]
+[ "$CODEX_HOME" = "$HOME/.ailang-world/hosts/codex" ]
+[ -n "$WORLD_SESSION" ]
+if /usr/bin/env | /usr/bin/grep '^HERDR_' >/dev/null; then exit 91; fi
+printf '%s\n' tty-confined >>"$HOME/agent-ran"
+`
+	r, c, h, runner := operatorActivationFixtureWithAgent(t, agent)
+	ctx := activationTestContext(t)
+	f := &operatorLaunchRig{worktreeStartRig: r, c: c, h: h, runner: runner, ctx: ctx, now: r.src.clock()}
+	r.src.clock = func() int64 { return f.now }
+	r.env.terminal.now = r.src.clock
+	t.Setenv("HOME", c.Home)
+	f.c.Herdr = fakeOperatorHerdr(t, c.Home)
+	f.c.ToolDirs = append([]string{r.bin}, c.ToolDirs...)
+	herdrSocketMarker(t, f.c)
+	if rc := runHosts([]string{"init", "--addr", "http://" + c.Address}, io.Discard, io.Discard); rc != exitOK {
+		t.Fatalf("fixture hosts init: %d", rc)
+	}
+	raw, err := json.Marshal(f.c)
+	if err != nil {
+		t.Fatal(err)
+	}
+	paths := r.env.runnerPaths()
+	if err := r.env.atomic(paths.Record, raw, 0600); err != nil {
+		t.Fatal(err)
+	}
+	if err := r.env.atomic(paths.Plist, []byte(runnerPlist(paths, f.c, raw)), 0600); err != nil {
+		t.Fatal(err)
+	}
+	herdr := r.env.herdrReview(ctx, f.c, "ready")
+	if herdr.Block != "" || herdr.Destination != f.c.Herdr.destination() {
+		t.Fatalf("installed fake did not pass preflight: %+v", herdr)
+	}
+	f.db, err = store.OpenCredentialsReadOnly(c.Credentials)
+	if err != nil {
+		t.Fatal(err)
+	}
+	t.Cleanup(func() { _ = f.db.Close() })
+
+	// Recreate the fixture's inert request with the real signer before claim.
+	r.exec(t, "DELETE FROM operator_action_steps; DELETE FROM operator_actions")
+	r.action.Options.Headless = false
+	r.action.Argv = approval.OperatorArgv("start", r.action.Episode, r.action.Options)
+	r.action.Resolution = append(r.action.Resolution,
+		approval.OperatorResolved{Name: "launch_destination", Value: herdr.Destination},
+		approval.OperatorResolved{Name: "launch_herdr_config", Value: herdr.Binding})
+	slices.SortFunc(r.action.Resolution, func(l, r approval.OperatorResolved) int { return strings.Compare(l.Name, r.Name) })
+	if err := runnerWrite(c.Credentials, func(db *store.Credentials) error {
+		request := store.OperatorRequest{Action: r.action, OperationID: strings.Repeat("2", 32),
+			Challenge: [32]byte{51}, CreatedAt: f.now, ExpiresAt: f.now + 600}
+		row, err := db.RequestOperatorAction(ctx, request, f.now)
+		if err != nil {
+			return err
+		}
+		cas := operatorPreparationCAS(row)
+		message, err := approval.OperatorActionMessage(cas.Digest, request.Challenge, row.ExpiresAt)
+		if err != nil {
+			return err
+		}
+		artifact := approvaltest.NewSigner(51).Sign(approval.OperatorActionNamespace, message)
+		proof, err := authority.JudgeOperatorAction(ctx, db, authority.OperatorJudgeInput{
+			Action: r.action, Digest: cas.Digest, BytesDigest: cas.Digest, Challenge: request.Challenge,
+			CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt, Now: f.now,
+		}, artifact)
+		if err != nil {
+			return err
+		}
+		_, err = db.ConfirmOperatorAction(ctx, cas, artifact, proof, f.now)
+		return err
+	}); err != nil {
+		t.Fatal(err)
+	}
+	if err := r.env.prepareOperatorStart(ctx, f.c, h.Owner, h.Build, r.src, nil, runner, store.OpenOperatorEpisodeLock); err != nil {
+		t.Fatal(err)
+	}
+	f.readPrepared(t)
+	health := r.env.client.Transport
+	r.env.client.Transport = serviceTransport(func(req *http.Request) (*http.Response, error) {
+		if req.URL.Path != "/v1/session/self" {
+			return health.RoundTrip(req)
+		}
+		if req.URL.Host != c.Address || req.Header.Get("Authorization") != "Bearer "+f.token {
+			t.Error("worker lost its exact live credential binding")
+			return nil, errors.New("wrong credential")
+		}
+		data, _ := json.Marshal(f.self)
+		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
+	})
+	seedStartFixtureFile(t, filepath.Join(c.Home, "run-mode"), []byte("lost"))
+	seedStartFixtureFile(t, filepath.Join(c.Home, "herdr-store"), []byte(c.Credentials))
+	row, err := f.db.OperatorAction(ctx, r.action.ID, f.now)
+	if err != nil {
+		t.Fatal(err)
+	}
+	job := operatorLaunchJob{config: f.c, row: row}
+	pending, err := f.db.ReadOperatorStartRecovery(ctx, row.ID)
+	if err != nil {
+		t.Fatal(err)
+	}
+	ep, err := store.OpenOperatorEpisodeLock(c.Credentials, row.Episode)
+	if err != nil {
+		t.Fatal(err)
+	}
+	t.Cleanup(func() { _ = ep.Close() })
+	if err := r.env.launchPreparedOperatorStart(ctx, f.c, h, r.src, nil, runner, io.Discard, f.db, row, pending, ep); !errors.Is(err, errOperatorHerdrUncertain) {
+		t.Fatalf("lost response with no receipt: %v", err)
+	}
+	if got := string(readStartFixtureFile(t, filepath.Join(c.Home, "run-observed"))); got != "lost\n" {
+		t.Fatalf("fake did not enter the lost reply arm: %q", got)
+	}
+	return f, job
+}
+
+func TestOperatorHerdrWindow(t *testing.T) {
+	f, job := prepareHerdrWindow(t)
+	c, id, e := job.config, job.row.ID, f.env
+	path := e.herdrTicket(id)
+	ticket := readStartFixtureFile(t, path)
+	call := c.Herdr.command(c)
+	observations := func(t *testing.T) [4]any {
+		log := string(readStartFixtureFile(t, filepath.Join(c.Home, "herdr.calls")))
+		var effects []string
+		for _, line := range strings.Split(strings.TrimSpace(log), "\n") {
+			if !strings.HasSuffix(line, " api snapshot") {
+				effects = append(effects, line)
+			}
+		}
+		return [4]any{activationEvidence(t, f.worktreeStartRig), effects, serviceFileHash(path), serviceFileHash(filepath.Join(c.Home, "run-token"))}
+	}
+	unchanged := func(t *testing.T, before [4]any) {
+		t.Helper()
+		if !reflect.DeepEqual(before, observations(t)) {
+			t.Fatal("refusal changed git, action/credential/receipt state, effect log, ticket, or pane metadata")
+		}
+	}
+	t.Run("lost-reply-no-receipt", func(t *testing.T) {
+		before := observations(t)
+		if len(before[1].([]string)) != 2 {
+			t.Fatalf("want exactly one metadata write and one pane run: %v", before[1])
+		}
+		if s := f.receipt(t); s.Phase != "reserved" || s.Key.Version != 1 {
+			t.Fatalf("missing receipt must stay fenced: %+v", s)
+		}
+		replay := func(*store.Credentials, store.OperatorActionRow, store.OperatorStartRecovery, *store.OperatorEpisodeLock) error {
+			t.Fatal("runner tried to redispatch a reserved hand-off")
+			return nil
+		}
+		err := e.recoverOwnedStart(f.ctx, f.db, c, f.h, f.src, job.row, nil, []operatorPreparedLaunch{replay})
+		var need operatorRecoveryNeeded
+		if !errors.As(err, &need) || !strings.Contains(need.command, "launch-status "+id) {
+			t.Fatalf("lost reply recovery: %v", err)
+		}
+		unchanged(t, before)
+	})
+	snapshot := filepath.Join(c.Home, "snapshot")
+	for _, row := range []struct{ name, capture string }{
+		{"restart", "restart.json"}, {"missing-pane", "empty.json"},
+		{"missing-metadata", "metadata.json"},
+	} {
+		t.Run(row.name, func(t *testing.T) {
+			raw := herdrCapture(t, row.capture)
+			if row.name == "missing-metadata" {
+				raw = bytes.Replace(raw, []byte(`{"run":"abc123"}`), []byte("null"), 1)
+			}
+			seedStartFixtureFile(t, snapshot, raw)
+			t.Cleanup(func() { _ = os.Remove(snapshot) })
+			before := observations(t)
+			if err := observeOperatorHerdr(f.ctx, job, call); !errors.Is(err, errOperatorHerdrUncertain) {
+				t.Fatalf("replacement/absent pane was trusted: %v", err)
+			}
+			unchanged(t, before)
+		})
+	}
+	t.Run("socket-down", func(t *testing.T) {
+		flag := filepath.Join(c.Home, "snapshot-fail")
+		seedStartFixtureFile(t, flag, []byte("down"))
+		t.Cleanup(func() { _ = os.Remove(flag) })
+		before := observations(t)
+		if err := observeOperatorHerdr(f.ctx, job, call); !errors.Is(err, errOperatorHerdrUncertain) {
+			t.Fatalf("unavailable snapshot: %v", err)
+		}
+		unchanged(t, before)
+	})
+	master, tty, err := ptytest.Open()
+	if err != nil {
+		t.Fatal(err)
+	}
+	t.Cleanup(func() { master.Close(); tty.Close() })
+	build := c.Executables[e.paths.Binary]
+	worker := func() error { return e.executeHerdrWorker(f.ctx, id, io.Discard, build, c.Herdr.Pane, tty) }
+	t.Run("foreign-ticket", func(t *testing.T) {
+		seedStartFixtureFile(t, path, make([]byte, 32))
+		t.Cleanup(func() { seedStartFixtureFile(t, path, ticket) })
+		before := observations(t)
+		log := filepath.Join(c.Home, "herdr.calls")
+		calls := serviceFileHash(log)
+		if err := worker(); !errors.Is(err, store.ErrOperatorConflict) || serviceFileHash(log) != calls {
+			t.Fatalf("foreign grant or adapter reached: %v", err)
+		}
+		unchanged(t, before)
+	})
+	t.Run("stale-ticket", func(t *testing.T) {
+		now := f.now
+		f.now = job.row.ExpiresAt
+		t.Cleanup(func() { f.now = now })
+		before := observations(t)
+		if err := worker(); !errors.Is(err, store.ErrOperatorExpired) {
+			t.Fatalf("expiry boundary: %v", err)
+		}
+		unchanged(t, before)
+	})
+	t.Run("lost-reply-exact-receipt", func(t *testing.T) {
+		t.Setenv("HERDR_SOCKET_PATH", filepath.Join(c.Home, "cannot-use-agent-socket"))
+		if err := worker(); err != nil {
+			t.Fatal(err)
+		}
+		s := f.receipt(t)
+		if s.Receipt.Status != "stopped" || s.Receipt.PID <= 0 || s.Receipt.Birth == "" ||
+			string(readStartFixtureFile(t, filepath.Join(c.Home, "agent-ran"))) != "tty-confined\n" {
+			t.Fatalf("confined TTY child did not produce its exact receipt: %+v", s)
+		}
+		before := observations(t)
+		if err := observeOperatorHerdr(f.ctx, job, call); err != nil {
+			t.Fatalf("committed exact receipt could not be adopted after reply loss: %v", err)
+		}
+		if err := worker(); !errors.Is(err, store.ErrOperatorConflict) {
+			t.Fatalf("replayed grant: %v", err)
+		}
+		for _, row := range []struct{ name, old, new string }{
+			{"other-terminal", c.Herdr.Terminal, "term_661a55b0ebf9e1"},
+			{"missing-tokens", `{"run":"abc123"}`, "null"},
+		} {
+			t.Run(row.name, func(t *testing.T) {
+				raw := strings.Replace(string(herdrCapture(t, "metadata.json")), row.old, row.new, 1)
+				seedStartFixtureFile(t, snapshot, []byte(strings.ReplaceAll(raw, "abc123", id)))
+				t.Cleanup(func() { _ = os.Remove(snapshot) })
+				if err := observeOperatorHerdr(f.ctx, job, call); !errors.Is(err, errOperatorHerdrUncertain) {
+					t.Fatalf("exact World receipt with stale pane metadata: %v", err)
+				}
+				unchanged(t, before)
+			})
+		}
+		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
+			t.Fatalf("consumed ticket retained: %v", err)
+		}
+		unchanged(t, before)
+	})
+}
+
+func TestOperatorHerdrTerminalFence(t *testing.T) {
+	if os.Getenv("WORLD_HERDR_NO_TTY_FIXTURE") == "1" {
+		var out bytes.Buffer
+		if rc := (serviceEnv{}).runOperatorHerdrWorker([]string{herdrAction}, &out, "fixture", "w1:p1"); rc != exitUsage ||
+			!strings.Contains(out.String(), "controlling TTY is required") {
+			t.Fatalf("tty-free worker: %d %q", rc, &out)
+		}
+		return
+	}
+	cmd := exec.CommandContext(activationTestContext(t), os.Args[0], "-test.run=^TestOperatorHerdrTerminalFence$")
+	cmd.Env = []string{"HOME=" + t.TempDir(), "WORLD_HERDR_NO_TTY_FIXTURE=1"}
+	ptytest.WithoutControllingTerminal(cmd)
+	if out, err := cmd.CombinedOutput(); err != nil {
+		t.Fatalf("tty-free real child: %s %v", out, err)
+	}
+}
--- a/cmd/ailang-worldd/operator_launch.go
+++ b/cmd/ailang-worldd/operator_launch.go
@@ -415,6 +415,11 @@
 	if a.Options.Headless != (job.tty == nil) {
 		return store.ErrOperatorConflict
 	}
+	if job.tty != nil {
+		if err := e.checkHerdr(ctx, c, a, row.ID); err != nil {
+			return err
+		}
+	}
 	lock := filepath.Join(in.sessions, row.Episode+".launch.lock")
 	if err := launchLockCheck(lock); err != nil {
 		return err
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2199,7 +2199,32 @@
 Close the page and reopen the same card URL to read the outcome and **Episode report**. Use
 **Refresh status** to reconnect if status reads fail. **Back to World** returns to the World surface.
 If the request response was lost, **Reconnect** in the review panel retries the same frozen request.
+
+### Hand off one confined launch to herdr
+
+Use the attended runner configuration's optional `herdr` object. Pin the absolute
+owner-controlled executable and its `sha256:` digest in `binary` and `digest`. Use a
+named session and a dedicated, idle pane. Copy its exact `session`, `workspace`,
+`pane` and `terminal` identifiers from herdr. Set the pane metadata token
+`run=ready` under source `ailang-world` after checking the pane is idle. Use a fresh
+configured destination for another hand-off. The approved Codex and its current
+`hosts init` installation must be available to the runner.
 
+Open the World surface. In the address bar enter the following and press Enter.
+
+<!-- operator-herdr-browser-fixture -->
+```text
+episode start ep-1 --preset sol --launch
+```
+
+Check the exact herdr destination, enter the task, request the action and confirm
+the scoped review with an enrolled key. The action card names the destination
+as `session/workspace/pane/terminal`. If preflight reports a blocker, use an
+attended terminal or add `--headless` for a new review. When a hand-off is
+uncertain, inspect the action card and the reserved pane. The existing receipt
+can advance the card after a lost reply. A herdr restart requires a fresh pane
+configuration and the original reservation remains fenced.
+
 ### Prepare a local finish in the World app
 
 Use the fake finish preset with its explicit committer and fake GitHub URL.
--- a/host/daemon/surface_operator_herdr_test.go
+++ b/host/daemon/surface_operator_herdr_test.go
@@ -4,6 +4,7 @@
 	"encoding/hex"
 	"encoding/json"
 	"net/url"
+	"os"
 	"strings"
 	"testing"
 	"time"
@@ -24,11 +25,20 @@
 		f.h.Catalogue = opJSON(map[string]any{"sol": entry, store.OperatorHerdrCatalogueKey: h})
 		f.publish()
 	}
+	raw, err := os.ReadFile("../../docs/QUICKSTART.md")
+	if err != nil {
+		t.Fatal(err)
+	}
+	_, tail, ok := strings.Cut(string(raw), "<!-- operator-herdr-browser-fixture -->\n```text\n")
+	line, _, closed := strings.Cut(tail, "\n```")
+	if !ok || !closed || line == "" || strings.Contains(line, "\n") {
+		t.Fatal("herdr walkthrough command missing or malformed")
+	}
 	b := opRequest(1)
 	b.Argv = approval.OperatorArgv("start", "ep-1", approval.OperatorOptions{Preset: "sol"})
 	bar := func() verbAnswer {
 		t.Helper()
-		w := f.do("GET", "/surface/verb.json?q="+url.QueryEscape(strings.Join(b.Argv, " ")), nil, nil)
+		w := f.do("GET", "/surface/verb.json?q="+url.QueryEscape(line), nil, nil)
 		var a verbAnswer
 		if err := json.Unmarshal(w.Body.Bytes(), &a); w.Code != 200 || err != nil {
 			t.Fatalf("bar: %d %q %v", w.Code, w.Body, err)
````

### M3 — Judge-471 carries

````diff M3
--- a/cmd/ailang-worldd/operator_finish_retained_test.go
+++ b/cmd/ailang-worldd/operator_finish_retained_test.go
@@ -23,10 +23,14 @@
 	"github.com/sunholo-data/ailang-world/host/store"
 )
 
-func seedRetainedFinishHistory(t *testing.T, path string, rep daemon.EpisodeReport, check store.StartCheck, head string) []byte {
+func seedRetainedFinishHistory(t *testing.T, path string, rep daemon.EpisodeReport, check store.StartCheck, head string, output ...checkrun.Result) []byte {
 	t.Helper()
 	ctx := activationTestContext(t)
-	raw := recordFixtureJSON(t, finishOutcome(rep, check, checkrun.Result{}, true))
+	result := checkrun.Result{}
+	if len(output) != 0 {
+		result = output[0]
+	}
+	raw := recordFixtureJSON(t, finishOutcome(rep, check, result, true))
 	canonical, _, err := parseTaskOutcome(raw)
 	if err != nil {
 		t.Fatal(err)
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -93,6 +93,7 @@
 	}
 
 	rep, h := finishFixtureReport(start), finishFixtureHead()
+	suppliedHistory := expectedCommit != nil
 	if history && expectedCommit == nil {
 		if srv != nil {
 			t.Fatal("seed retained finish history before opening the supplied daemon")
@@ -206,7 +207,11 @@
 				}
 				checks++
 				w.Header().Set("Content-Type", "text/event-stream")
-				fmt.Fprintf(w, "data: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"content\":[{\"type\":\"text\",\"text\":%q}]}}\n\n", `{"exit_code":0}`)
+				result := []byte(`{"exit_code":0}`)
+				if suppliedHistory {
+					result, _ = json.Marshal(map[string]any{"exit_code": 0, "stdout": fixtureCheckOutput, "stderr": fixtureCheckDiagnostic})
+				}
+				fmt.Fprintf(w, "data: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"content\":[{\"type\":\"text\",\"text\":%q}]}}\n\n", result)
 			case "/v1/episodes/" + start.Episode + "/finish":
 				if r.Method != http.MethodPost || recordGate == nil {
 					t.Errorf("unexpected finish record operation: %s %s", r.Method, r.URL.Path)
--- a/cmd/ailang-worldd/operator_start_finish_chrome_test.go
+++ b/cmd/ailang-worldd/operator_start_finish_chrome_test.go
@@ -15,11 +15,15 @@
 
 	"github.com/sunholo-data/ailang-world/host/approval"
 	"github.com/sunholo-data/ailang-world/host/broker"
+	"github.com/sunholo-data/ailang-world/host/checkrun"
 	"github.com/sunholo-data/ailang-world/host/daemon"
 	"github.com/sunholo-data/ailang-world/host/hashref"
 	"github.com/sunholo-data/ailang-world/host/store"
 )
 
+const fixtureCheckOutput = "fixture check output"
+const fixtureCheckDiagnostic = "fixture check diagnostic"
+
 func TestOperatorStartToPRInChrome(t *testing.T) {
 	b := startPasskeyBrowser(t)
 	t.Setenv("HOME", t.TempDir())
@@ -34,7 +38,8 @@
 			t.Fatal("browser preset missing its one pinned sandboxed check")
 		}
 		// The fixture writer is closed before daemon.New takes writer authority.
-		expectedCommit := seedRetainedFinishHistory(t, c.World, finishFixtureReport(&start), start.Checks[0], finishFixtureHead())
+		expectedCommit := seedRetainedFinishHistory(t, c.World, finishFixtureReport(&start), start.Checks[0], finishFixtureHead(),
+			checkrun.Result{Stdout: fixtureCheckOutput, Stderr: fixtureCheckDiagnostic})
 		h = publishBrowserCatalogue(t, r, c, h, entry)
 		r.exec(t, "DELETE FROM operator_action_steps; DELETE FROM operator_actions")
 		ctx := activationTestContext(t)
@@ -180,7 +185,9 @@
 		if err := json.Unmarshal(posted.Objects[0].Payload, &written); err != nil || prepared.Checks[0] != want ||
 			hashref.SumSHA256(posted.Objects[0].Payload).String() != want.Ref || written.EpisodeID != start.Episode ||
 			written.Agent != start.Agent || written.Task != check.Name || written.Label != "episode-finish" || written.Arm != "world" ||
-			written.Run != 1 || written.Outcome.Class != "PASS" || !slices.Equal(written.Grading.Argv, check.Argv) {
+			written.Run != 1 || written.Outcome.Class != "PASS" || !slices.Equal(written.Grading.Argv, check.Argv) ||
+			!written.Outcome.StdoutOk || !written.Outcome.CompileOk || written.Grading.GraderVersion != "trial-grader/1" ||
+			written.Outcome.StdoutHead != fixtureCheckOutput || written.Outcome.StderrHead != fixtureCheckDiagnostic {
 			t.Fatalf("World evidence differs from the runner's own write: receipt %+v, want %+v; outcome %+v (%v)",
 				prepared.Checks[0], want, written, err)
 		}
--- a/cmd/ailang-worldd/passkey_page_driver_confine_darwin_test.go
+++ b/cmd/ailang-worldd/passkey_page_driver_confine_darwin_test.go
@@ -1,8 +1,7 @@
 package main
 
-// S11m M3 (judge-470 carry): what keeps the shared Chrome driver (testdata/passkey_cdp.mjs,
-// startPasskeyBrowser) away from the HOME it inherits, and that a forced budget expiry reaps the
-// whole Chrome process tree. Gated like every passkey browser test.
+// Assert private page storage, no writes in the supplied test HOME, and observed process
+// cleanup after forced expiry. Gated like every passkey browser test.
 
 import (
 	"context"
--- a/cmd/ailang-worldd/testdata/passkey_cdp.mjs
+++ b/cmd/ailang-worldd/testdata/passkey_cdp.mjs
@@ -12,10 +12,7 @@
 const dir = process.argv[2];
 const profile = path.join(dir, 'profile');
 fs.mkdirSync(profile);
-// Chrome never sees the HOME the test inherited: its own HOME is under argv[2], and the mock
-// keychain keeps its storage key out of any keychain (S11m M3; with a fresh HOME and the real
-// keychain, macOS Chrome stalls on the first page). Its own process group lets the test reap
-// every helper with one signal.
+// Give Chrome a scratch HOME, a mock keychain, and a process group owned by this driver.
 const home = path.join(dir, 'home');
 fs.mkdirSync(home);
 const chrome = spawn(process.env.WORLD_CHROME, ['--headless=new', '--remote-debugging-port=0', '--user-data-dir=' + profile,
--- a/host/broker/exec_long_test.go
+++ b/host/broker/exec_long_test.go
@@ -712,15 +712,21 @@
 		if err := os.MkdirAll(wt, 0o755); err != nil {
 			t.Fatal(err)
 		}
-		runGit := func(args ...string) {
-			cmd := exec.Command("git", append([]string{"-C", wt}, args...)...)
-			cmd.Env = append(gitEnv(), "GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
-				"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com")
-			if out, err := cmd.CombinedOutput(); err != nil {
+		runGit := func(args ...string) string {
+			cmd := exec.Command("git", append([]string{"-C", wt, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid"}, args...)...)
+			cmd.Env = gitEnv()
+			out, err := cmd.CombinedOutput()
+			if err != nil {
 				t.Fatalf("git %v: %v\n%s", args, err, out)
 			}
+			return strings.TrimSpace(string(out))
 		}
 		runGit("init")
+		runGit("config", "--local", "maintenance.auto", "false")
+		runGit("config", "--local", "gc.auto", "0")
+		if runGit("config", "--get", "maintenance.auto") != "false" || runGit("config", "--get", "gc.auto") != "0" {
+			t.Fatal("snapshot fixture still permits automatic Git maintenance")
+		}
 		if err := os.WriteFile(filepath.Join(wt, "foo_test.go"), []byte("package foo\n"), 0o644); err != nil {
 			t.Fatal(err)
 		}
--- a/host/daemon/workbench_live_chrome_test.go
+++ b/host/daemon/workbench_live_chrome_test.go
@@ -56,16 +56,16 @@
 	err    error
 }
 
-func startWorkbenchChrome(t *testing.T, chrome, url string, jsOff bool) {
+func startWorkbenchChrome(t *testing.T, chrome, url string, jsOff bool) <-chan struct{} {
 	t.Helper()
 	root := t.TempDir()
-	for _, dir := range []string{"cache", "tmp", "profile"} {
+	for _, dir := range []string{"cache", "tmp", "profile", "home"} {
 		if err := os.Mkdir(filepath.Join(root, dir), 0700); err != nil {
 			t.Fatal(err)
 		}
 	}
 	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
-	args := []string{"--headless=new", "--no-first-run", "--no-default-browser-check", "--disable-background-networking", "--user-data-dir=" + filepath.Join(root, "profile")}
+	args := []string{"--headless=new", "--use-mock-keychain", "--no-first-run", "--no-default-browser-check", "--disable-background-networking", "--user-data-dir=" + filepath.Join(root, "profile")}
 	if jsOff {
 		args = append(args, "--blink-settings=scriptEnabled=false")
 	}
@@ -73,15 +73,11 @@
 	cmd := exec.CommandContext(ctx, chrome, args...)
 	for _, e := range os.Environ() {
 		key := strings.SplitN(e, "=", 2)[0]
-		// HOME is deliberately NOT overridden: on macOS headless Chrome with a
-		// relocated HOME never loads its URL (measured iteration 245: zero
-		// requests with HOME set, one without). --user-data-dir isolates the
-		// profile instead.
-		if key != "XDG_CACHE_HOME" && key != "TMPDIR" && key != "TMP" && key != "TEMP" {
+		if key != "HOME" && key != "XDG_CACHE_HOME" && key != "TMPDIR" && key != "TMP" && key != "TEMP" {
 			cmd.Env = append(cmd.Env, e)
 		}
 	}
-	cmd.Env = append(cmd.Env, "XDG_CACHE_HOME="+filepath.Join(root, "cache"), "TMPDIR="+filepath.Join(root, "tmp"), "TMP="+filepath.Join(root, "tmp"), "TEMP="+filepath.Join(root, "tmp"))
+	cmd.Env = append(cmd.Env, "HOME="+filepath.Join(root, "home"), "XDG_CACHE_HOME="+filepath.Join(root, "cache"), "TMPDIR="+filepath.Join(root, "tmp"), "TMP="+filepath.Join(root, "tmp"), "TEMP="+filepath.Join(root, "tmp"))
 	logPath := filepath.Join(root, "chrome.log")
 	log, err := os.Create(logPath)
 	if err != nil {
@@ -94,8 +90,8 @@
 		log.Close()
 		t.Fatal(err)
 	}
-	done := make(chan error, 1)
-	go func() { done <- cmd.Wait() }()
+	done := make(chan struct{})
+	go func() { _ = cmd.Wait(); close(done) }()
 	t.Cleanup(func() {
 		cancel()
 		<-done
@@ -105,8 +101,26 @@
 			t.Logf("Chrome log: %s", b)
 		}
 	})
+	return done
 }
 
+func TestWorkbenchChromeUsesMockKeychain(t *testing.T) {
+	root := t.TempDir()
+	t.Setenv("HOME", root)
+	path := filepath.Join(root, "fake-chrome")
+	data := "#!/bin/sh\nprintf '%s\n' \"$HOME\" \"$@\" >\"${0%/*}/seen\"\n"
+	if err := os.WriteFile(path, []byte(data), 0700); err != nil {
+		t.Fatal(err)
+	}
+	<-startWorkbenchChrome(t, path, "about:blank", false)
+	raw, err := os.ReadFile(filepath.Join(root, "seen"))
+	home, flags, _ := strings.Cut(string(raw), "\n")
+	if err != nil || home == root || filepath.Base(home) != "home" ||
+		!strings.Contains("\n"+flags, "\n--use-mock-keychain\n") {
+		t.Fatalf("Chrome child HOME and argv: %q %v", raw, err)
+	}
+}
+
 func waitWorkbenchChromeTrace(t *testing.T, events <-chan workbenchChromeTrace, method string, cursor int64) {
 	t.Helper()
 	guard := time.NewTimer(20 * time.Second)
````
