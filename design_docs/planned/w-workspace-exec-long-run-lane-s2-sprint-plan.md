# Row 145 S2 sprint plan — Workspace.ExecLong start and collect

**PLAN_STATUS: FINAL · Outcome A · iteration 483**

The staged outcome covers all six sprint milestones from the ratified [r3 design](w-workspace-exec-long-run-lane.md) after S1 merge 2ee0152d and fixes 8a8f699c and aadda04a. D-WORLD-84 ruled all A. Quorum rounds r1 and r2 were BLOCKED. The controller ratified r3 with the reviewers' verbatim fixes under the narrow-refinement carve-out. Parent `5191913f5a0cc915236680e79c26d2244291141b`. Planner and executor use `codex:gpt-6.2-sol`, resolved via `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`. Scratch is `$HOME/.ailang/state/world-iter483/plan-scratch` (`$S`). The controller owns commits and runs the outside gates before starting the executor.

## 1. Stages and scope

| Stage | Design | Increment | Incremental numstat | Changed lines excluding copied core | Cumulative numstat | Fast positive count | Commit positive count |
|---|---|---|---|---|---|---|---|
| M1 | S2-M1 | Start capsule and verify manifests | +406/−9 | 178 | 3 · +406/−9 | 18 | 82 |
| M2 | S2-M2 | Collect capsule and verify manifests | +310/−9 | 230 | 4 · +707/−9 | 18 | 61 |
| M3 | S2-M3 | Publish both descriptors and synchronize the censuses | +215/−13 | 228 | 16 · +922/−22 | 18 | 5 |
| M4 | S2-M4 | Opt-in profile checks and agent launch guidance | +70/−9 | 79 | 24 · +992/−31 | 21 | 6 |
| M5a | S2-M5 | Real srt start/collect and confinement | +204/−0 | 204 | 25 · +1196/−31 | 21 | 4 |
| M5b | S2-M5 | Real srt stdin gate and Linux CI sentinels | +46/−3 | 49 | 26 · +1242/−34 | 21 | 4 |
| M5c | S2-M5 | MCP discovery, ownership and budget | +187/−2 | 189 | 28 · +1429/−36 | 21 | 4 |
| M5d | S2-M5 | Replay, pool isolation and real-binary CI sentinels | +84/−0 | 84 | 28 · +1513/−36 | 21 | 4 |
| M5e | S2-M5 | Join collects to starts in why | +134/−1 | 135 | 31 · +1647/−37 | 31 | 4 |
| M6 | S2-M6 | QUICKSTART and preset documentation | +50/−0 | 50 | 32 · +1697/−37 | 32 | 3 |

Final compiled diff **1,734 changed lines** (+1,697/−37, 32 files) against the design's ≈1,800. 326 copied shared-core lines put new logic/census/test/docs changes at 1,408. The capsules account for 690 lines, including 326 lines of copied core. The two descriptors take 99 lines through compact scalar schemas; the M6 guide adds 50 lines by using the existing profile setup. The why lookup and its independent tests are included in the compiled count. The incremental file lists and patch digests are in the companion JSON. M3 is atomic across descriptors, grant mirror and census. M5 is split into five tested increments and includes A2's why join.

- **M1.** Standalone start capsule with short argument grammar, op=start, scope worktree and cost 1. Absent args and explicit empty args remain distinct. Profile and long-capable admission stay at the S1 handler.
- **M2.** Standalone collect capsule admits exactly run_id, wait_ms and cancel. Run id is 32 lowercase hex bytes. The polling interval is integer 0–8000, optional fields remain absent when omitted, and the plan declares op=collect at cost 0.
- **M3.** Publish both descriptors together with registry/CLI expectation arrays, the Claude allow table and the floor's independent census. Access cost is zero for both. The seventeen old descriptors remain byte-identical as JSON entries. The two existing QUICKSTART publication confirmations move with the count.
- **M4.** Follow the existing preset profile refusal path and add a session-new note for a long grant without a profile. Mirror the agent guidance in Go and Python and update both agy allow cases. The profile flags already ship in S1.
- **M5a–M5e.** Real srt verifies snapshot and confinement, measures launch-gate stdin propagation and adds the short index-write parity sentinel. MCP verifies grants, accounting, replay and short-lane availability. The daemon test fixture uses the real interpreter and tool binary with a deterministic srt pass-through fixture; real confinement is in the broker's separately pinned-srt tests. Why resolves a checked start result by the collect request's run_id within the same episode and the existing read budget.
- **M6.** The short exec guide is followed by the opt-in profile/grant and start/collect walk. The doc fixture executes both shell fences with a synthetic curl response, exact request bodies and matching run_id. The attended live service measurements, publication and restart and S1 carries F3/F4/F5/R1-F2 are outside this sprint.

The two capsules use pure Z3 contracts and produce effect plans. S1 owns the record/release/recovery sequence, private gitdir and strict handler. The stage diff has zero kernel lines, new production subprocess sites, production context roots and production test-hook fields. Test commits use Fixture <fixture@invalid> on temporary repositories. Listener endpoints are ephemeral. Refusal arms check the class plus the applicable unchanged registry, workspace, grant or launch state. The only intentional durable changes on admitted refusals are the broker's recorded invocation and its declared accounting.


## 2. Acceptance and mutation witnesses

| Criterion | Stage | Test and witness | Named mutants |
|---|---|---|---|
| S2-AC1 | M3/M4/M5c | Profiled episode defaults and the se-tools preset hold twelve. Adding ExecLong adds exactly two. Long-only yields the two tools. CLI authority and MCP tools/list both assert exact arrays. | C08–C11, D03, F01 |
| S2-AC2 | M3 | world-publish admits exactly nineteen descriptors, both worktree access cost 0, distinct declared costs 1 and 0, exact source and args schemas. | C01–C06 |
| S2-AC3 | M5a/M5b | A release file is written only after the test-sized three-second Start context expires. Real srt completes the held run, pins the live settings file to the exact snapshot and cache write roots, preserves the live digest, reports just the new file and supplies both protected-phase attestations. The matrix proves an inside write, refused outside write, synthetic HOME read and fixture TCP connect, then checks the linked Git refusal and fingerprint. | E01, E02, E03, E06 |
| S2-AC4 | M5d/M5e | Start, pre-release running collect and terminal collect replay from exact stored bytes, with no added launch-log lines, no new entries and unchanged run-record bytes. The earlier running poll distinguishes replay from a live terminal poll. | F04, G01–G05 |
| S2-AC5 | M5c | Start records debit 1→0. Three zero-budget terminal polls reproduce the result and retain 0→0. A second start records budget denial and the only original run and launch remain. | B01, C03, F03 |
| S2-AC6 | M5d | One active run fills the explicit test pool. The second episode's long start gets the pool refusal with no new run record. Its short exec succeeds and the process-wide short slots remained available. | F05 |
| S2-AC7 | M5c | A foreign collect with cancel returns the ownership refusal, records a zero-cost collect and leaves the owner's in-flight registry bytes and active count unchanged. | F02 |
| S2-AC8 | M5b/M5d | Linux srt list adds three long tests plus existing short index-write parity. Real-binary list adds the four MCP tests. Each sentinel requires PASS and forbids SKIP. Fixture logs exercise the real sentinel shell. | E04, E05, F06 |

| r3 §6.2 test-plan row | Stage | Named failure oracle |
|---|---|---|
| Start main | M1 | A01–A05 pin exact effect bytes, grammar and zero-effect refusal. Test vector main_test_18 pins the cwd refusal. |
| Collect main and laws | M2 | B01–B11 pin op, 0 cost, lower hex and length, upper/lower waits, integer-token shape, boolean cancel, optional fields and unknown-key refusals. Each malformed arm asserts exact refusal bytes with zero planned effects. |
| Mandatory Z3 identities / module and named test inventories | M1/M2 | A06–A09, B12–B15. A removed start contract and a collect contract made unsuitable for verification hit the required proof gate. |
| TestSeToolsPlansAdmittedByPlanLaw | M3 | C03 pins the collect descriptor cost. C04 reaches the L3 rejection using a plan/descriptor mismatch. |
| TestSeToolsSharedCoreIsByteIdentical | M3 | C07 changes a shared path-core byte; copied path, key and eligible constructor/grammar blocks are compared byte-for-byte. |
| TestSeToolsManifestPublishes | M3 | C01 and C02 detect missing names or wrong scopes; collect cost is independent in the publisher witness. |
| TestSeToolsDescriptorCompaction | M3 | C05/C06 pin wait bounds and polling guidance alongside exact input schema, triples, entry source and required output keys. |
| TestSessionNewPresetEqualsDeclaredEffects | M3 | C09 adds ExecLong to the default grant block; the opt-in partition comparison fails. |
| TestEpisodeStartDefaultGrantsAndAllowedTools and TestEpisodeToolEffectsMatchTheManifest | M3 | C08/C09 detect scope and default drift. CLI and daemon name witnesses C10 and C11 independently follow the manifest. |
| TestPresetRefusesExecLongWithoutProfile | M4 | D01 makes the no-profile branch admit. The test checks the refusal class, empty workspace and sessions, no TTY fence and no daemon access. |
| TestAgyGatesAdmitExecLongTools | M4 | D03 installed and staged mutants remove one accepted name each. The fabricated name is denied and the fixtures stay unchanged. |
| Floor WorldArmToolSet | M3 | C12 mutates the declared collect cost; exact manifest/arm comparison catches it. The arm is still eight tools. |
| TestExecLongSrtStartCollect | M5a | E01 rebases settings to the live tree; the held-run write-root census distinguishes the defect even though the snapshot also lies underneath the writable cache. |
| TestExecLongSrtConfinementMatrix | M5a | E02 drops the fixture operator-home read fence; the exact refusal marker and fixture digest assertions distinguish refusal from successful access. |
| TestExecLongSrtLaunchGate | M5b | E03 removes stdin delivery; EOF still exits 125 without a marker, but the release arm must exit 0 with the marker. In Linux CI lost stdin is a failure, even if the same test passed on Darwin. |
| TestExecSrtIndexWriteRefused | M5b | E06 makes source roots writable; the unchanged index/HEAD witness fails. E04 independently drops the CI list entry. |
| TestExecLongMCPEndToEnd | M5c/M5e | F01 unbinds the S1 handler and G05 drops the named why link; start/collect must both commit; run_id links the collect to the right start. |
| TestExecLongMCPGrantAndBudget | M5c | F02/F03 bypass ownership or deny zero-cost collect at zero budget. The deny and ownership arms pin applicable record accounting and unchanged run state. |
| TestExecLongReplayIsByteEqual | M5d | F04 puts live dispatch behind the replay invocation. The committed-output and spawn controls catch it. |
| TestExecLongPoolFullShortExecStillRuns | M5d | F05 reserves a short subprocess slot until long-run completion. The visible pool and short execution witness detects it. |
| Matching CI PASS and no SKIP | M5b/M5d | E04, E05 and F06 change lists or the skip predicate. A complete log passes. Removing PASS or adding SKIP is rejected. |
| Additional shipped surfaces | M3/M4/M5e/M6 | C13 publication phrase, D02 session-note refusal path, D04–D06 Go/Python/golden launch context, G01–G05 join-key/scope/wiring, H01/H02 documentation payload and profile prerequisite. |

Full IDs, stage source paths, line anchors, exact replacement bytes, fixture commands and firing assertions are in `$S/named-mutants.json`. Edits to pre-existing S1 logic are counterfactual instruments anchored to their new witness test or sentinel. Executor patches contain the measured stage bytes. An unapplied edit, failed compile or missing named assertion is an instrument failure. Outside mutants are compiled under workspace-write and classified after execution of their explicit witness past that boundary.


## 3. Enumeration and unchanged defaults

These are base HEAD lines, including transitive readers. The complete raw output is in `$S/census-{default,published,indirect}.txt`. The control grep found `workspace-list` at packages/se-tools/transitions.json:853 and returned 1 for the fabricated id. The raw counts were 672, 775 and 114. The executable `$S/census.py` compares the group-C blocks against exact parent bytes and independently checks 12 defaults, 17→19 published, and unchanged original descriptors, kernel and app grants. The catalogue append anchor is `packages/se-tools/transitions.json:1290`. New capsule files have no parent line; both are listed in the incremental JSON manifests.

```bash
n='ailang-check|ailang-cli|ailang-delete|ailang-edit|ailang-read|ailang-run|ailang-write|builtins-search|examples-search|workspace-exec|workspace-list|workspace-search'
grep -rInE "(^|[^[:alnum:]_-])($n)([^[:alnum:]_-]|$)" cmd host packages/se-tools scripts .github/workflows docs/QUICKSTART.md docs/presets.md
grep -rInE "(^|[^[:alnum:]_-])($n|skill-list|skill-read|episode-status|workspace-diff|world-history)([^[:alnum:]_-]|$)" cmd host packages/se-tools scripts .github/workflows docs/QUICKSTART.md docs/presets.md
grep -n '"id": "workspace-list"' packages/se-tools/transitions.json
grep -n '"id": "iter483-fabricated-census-control"' packages/se-tools/transitions.json
```

| Group | Site at 5191913f | Effect |
|---|---|---|
| A | `packages/se-tools/transitions.json:639,853,1204` | two descriptors appended |
| A | `packages/se-tools/se_tools/exec.ail:1,366` | start model |
| A | `packages/se-tools/se_tools/world_history.ail:1,163` | collect integer-token model |
| B | `host/daemon/setools_e2e_test.go:56,241` | published 19 in publish fixture |
| B | `cmd/ailang-worldd/cliwalk_e2e_test.go:41,204` | published 19 |
| B | `host/coordinator/setools_package_test.go:164,262,301,526` | 19 cases, costs, core |
| B | `cmd/world-publish/setools_manifest_test.go:60,68,69,81,91` | 19 exact names/scope/cost tuples |
| B | `host/coordinator/setools_descriptor_test.go:25,54,238` | added IDs and schemas |
| B | `host/coordinator/setools_exec_test.go:40,41,93` | transitive manifest consumer |
| B | `host/coordinator/capsule_template_test.go:74,80` | transitive plan census |
| B | `host/daemon/templates_test.go:58,125` | transitive template census |
| C | `host/daemon/setools_e2e_test.go:51,248` | default names/grants unchanged |
| C | `cmd/ailang-worldd/cliwalk_e2e_test.go:36,232` | default names unchanged |
| C | `docs/QUICKSTART.md:672,903` | default count unchanged |
| C | `cmd/ailang-worldd/quickstart_attended_test.go:76` | default literal unchanged |
| C | `cmd/ailang-worldd/session_new.go:151` | default grant table unchanged |
| C | `cmd/ailang-worldd/episode.go:424` | default grant function unchanged |
| D | `cmd/ailang-worldd/episode_test.go:377,428` | default/additive/long-only and mirror tests |
| D | `cmd/ailang-worldd/session_new_test.go:263,279` | separate ExecLong opt-in bucket |
| D | `host/daemon/setools_descriptor_test.go:16,18` | all-published grant |
| D | `cmd/ailang-worldd/preset_test.go:209,456` | precedent, new refusal beside existing coverage |
| E | `cmd/ailang-worldd/episode.go:142,162` | two rows atomic with descriptors |
| E | `cmd/ailang-worldd/preset.go:449` | profile refusal |
| E | `cmd/ailang-worldd/session_new.go:684` | session note |
| F | `cmd/ailang-worldd/hosts_awareness.go:10,247` | tool map and installed agy gate |
| F | `cmd/ailang-worldd/mcp_stdio.go:416` | staged agy gate |
| F | `cmd/ailang-worldd/mcp_stdio_test.go:377,381` | two-gate test harness |
| F | `scripts/trial/trial.py:181,187` | Python tool map |
| F | `scripts/trial/testdata/launch_vectors.json:31,61,73,82,88,112,113` | seven strings across contexts and encoded value |
| F | `scripts/floor/test_arms.py:66,73,93,94` | floor stays 8, eleven extensions |
| G | `scripts/verify_ail.sh:177,200,337,338,418,840,854,862,907` | module and named proof/vector counts |
| G | `host/verifygate/module_manifest_gate_test.go:96,221,231,335,505,614` | 40 total / 38 .ail, markers, empty-list fixture |
| H | `.github/workflows/ci.yml:266,276,574,588,604` | four real-srt and four real-binary names |
| I | `docs/QUICKSTART.md:230,783,1380,1493` | two 19-name confirmations and long section |
| I | `docs/presets.md:58` | new opt-in/profile sentence |
| I | `cmd/ailang-worldd/quickstart_exec_test.go:41,62,64,94,103,122` | flag lists unchanged |
| J | `host/daemon/workspace.go:85,659` | S1 registry, unchanged |
| J | `host/store/context_roots_test.go:113,114` | production context-root guard, unchanged |
| J | `host/broker/registry_publish_test.go:1210` | subprocess driver map, unchanged |
| K | `design_docs/semantic-laws.json:33` | inventory unchanged |

## 4. Modified existing tests and fixture expectations

| Existing test or shared test fixture | Why it moves |
|---|---|
| host/coordinator/setools_package_test.go — TestSeToolsPlansAdmittedByPlanLaw, TestSeToolsSharedCoreIsByteIdentical, shared seToolsCases | Nineteen exact named cases; special-case collect cost zero; start shares the short command grammar; collect holds the copied path, key and refusal/parser core. Transitive warm/cold coverage in TestCapsuleWarmEqualsColdForSeTools picks up both cases. |
| host/coordinator/setools_descriptor_test.go — TestSeToolsDescriptorCompaction via descriptorAddedIDs and checkAddedDescriptor | Two more checked descriptors. Their schemas, source path, hint and effect triples are independently expected. |
| host/daemon/setools_e2e_test.go — shared seToolNames and publishSeTools | Published manifest consumer expects nineteen. The separate seDefaultToolNames and seGrantEffects blocks stay byte-identical. TestDaemonStartReportsMissingTemplates also consumes the positive list. |
| host/daemon/setools_descriptor_test.go — TestSeToolsDescriptorLiveExactEight | Keep historical selector, grant ExecLong only in the all-published fixture and preserve exact equality. |
| cmd/ailang-worldd/cliwalk_e2e_test.go — cliSeToolNames used by TestCLIAgainstSeToolsDaemon | Exact published list grows to nineteen. cliDefaultSeToolNames is unchanged. |
| cmd/world-publish/setools_manifest_test.go — TestSeToolsManifestPublishes | New name/triple expectations, preserve all original assertions. |
| cmd/ailang-worldd/episode_test.go — TestEpisodeStartDefaultGrantsAndAllowedTools | Tests explicit long-only and additive paths and obtains the full published set from the union. TestEpisodeToolEffectsMatchTheManifest exercises the additional rows without an assertion edit. |
| cmd/ailang-worldd/session_new_test.go — TestSessionNewPresetEqualsDeclaredEffects | Independent opt-in bucket for the two long tools and the same exact ten profiled grants. |
| host/verifygate/module_manifest_gate_test.go — shared pristine copy, digest count and marker, TestModuleManifestRejectsStrayModule, TestModuleManifestEmptyAllowlistFailsLoudly | The isolated root and counted gate output increase one file for each new module. The exact old-list replacement anchor is updated atomically. |
| scripts/floor/test_arms.py — WorldArmToolSet.test_the_served_tools_left_out_are_the_reviewed_extensions | Eleven reviewed extensions outside the original eight; asserts both long triples. |
| scripts/trial/testdata/launch_vectors.json — shared expectations for TestLaunchSharedVectors and Python launch tests | All seven context strings, including the separately JSON-encoded environment value, agree with the new tool-map text. |
| host/daemon/workspace_exec_test.go — stubExecSandbox fixture helper | Optional test-only launch log. Existing callers pass no optional value and run byte-equivalent script logic. |
| host/why/why_exec_long_test.go and cmd/ailang-worldd/{mcp_stdio,preset,episode}_test.go | Add new named cases. Earlier assertions in these files are preserved. |
| cmd/ailang-worldd/quickstart_attended_test.go, cmd/ailang-worldd/quickstart_exec_test.go, host/broker/handlers_exec_srt_test.go | Unmodified census and parity fixtures. The existing §10 serve line still has its original flag list. |


## 5. Verification and CI consumers

Pinned AILANG v0.64.1, commit f43d12e. The language reference was saved to `$S/ailang-prompt.txt` before authoring. In package root, both shipped modules passed `check`, `ai-check --strict` and `test --format json`. Start had eight verified identities and 79 named vectors; collect had seven verified identities and 58 named vectors. Findings are in `$S/exec_{start,collect}.{check,ai-check,test}.log`. The JSON aggregate includes verifier/property rows; manifests use the explicit named tests array.

| Stage | Required module files in isolated verifygate fixture | AIL files and ai-check marker | EXACT_SE_TESTS |
|---|---:|---:|---:|
| Parent | 38 | 36 | 911 |
| M1 | 39 | 37 | 990 |
| M2 onward | 40 | 38 | 1,048 |

Pinned `verify_ail.sh` logs for the parent, M1 and M2 and the final module-manifest gate observe the moved counts. Kernel contract floor remains 16 verified identities and 42 named vectors. See `$S/final-compile-recut.log` for native and GOOS=linux vet, gofmt and `go test -run '^$'` on every stage's touched Go packages. The fast contexts and broker guard are explicit selectors. The supplemental stem sweep logs active Go discoveries and pending listener cases per stage in `$S/stem-sweep.log`. The broker guard's fixture listener denial occurs after its structural census and some workers have run and is treated as PENDING-OUTSIDE.

`$S/stem-list.txt` records CamelCase Episode, Preset, SessionNew, HostsAwareness, MCPStdio, Why and WhyExecLong hits plus consumers of affected symbols and golden context. The fabricated TestExecLongFabricatedStemControl483 is MISSING. Full stage gates select the stem families; the short apply gate includes the directly affected off-listener census tests and attempts the listener gates. Any selector interrupted by a verified permission denial remains in the outside whole package or exact test leg. Whole-package timeout bounds use the slower recorded iteration 479/482 paired measurements (not a fast test's runtime): cmd/ailang-worldd 1000s from 624.374s, cmd/world-publish 140s from 53.819s, host/coordinator 160s from 58.291s, host/daemon 950s from 503.24s, host/verifygate 650s from 366.373s, host/broker 925s from 514.776s and host/why 30s from the current 0.368s stage arm (0.283s parent). The whole why package passed both arms locally in `$S/why-whole-local-pair.log`.

- .github/workflows/ci.yml:28 Contract exemption ratchet may only decrease — CI-ONLY (reads the push/PR Git ancestry; world contract exemption inputs byte-identical).
- .github/workflows/ci.yml:113 Kernel contract and PUB011 mutation controls — outside paired kernel-mutation-controls; uses fixture package sources, no checkout metadata.
- .github/workflows/ci.yml:116 Verify all .ail modules — fast verify-ail at every stage; paired outside verify-ail.
- .github/workflows/ci.yml:226 Row 140 srt confinement matrix (linux bubblewrap) — CI-ONLY environment provisioning (pinned srt, Node, bubblewrap, seccomp); outside on Darwin uses the same archived CLI pin.
- .github/workflows/ci.yml:266 Row 140 Workspace.Exec real-srt tests, verbose (linux bubblewrap) — fast sentinel census; outside real-srt and race-1777-broker; CI is the Linux stdin pass-through arbiter. The three long names and existing index-write name enter one list.
- .github/workflows/ci.yml:303 go build + test gate — CI-ONLY verify_go.sh (Git metadata, host/pins); native/Linux go vet and test-compile fences on each stage; outside paired whole touched packages and guards.
- .github/workflows/ci.yml:316 Fork-locked write tests, verbose — outside whole verifygate, CI-ONLY kernel writer/exec assertion on Linux.
- .github/workflows/ci.yml:339 Subprocess cleanup tests, verbose — outside whole broker; CI-ONLY complete exact Linux matrix including host/procbound, host/proctest and host/capsule. Tests and policies unchanged.
- .github/workflows/ci.yml:356 worldd benchmark smoke gate — outside paired benchmark smoke for the rebuilt daemon and CLI. Claim structure and off-rig recorder gates at :359/:363 consume unchanged claims and recorder.
- .github/workflows/ci.yml:380 Gate-1 range instrument suite — outside paired script (own fixture Git repos, no checkout metadata); instrument inputs unchanged.
- .github/workflows/ci.yml:384 Queue census instrument suite — outside paired script (fixture Git objects only); instrument inputs unchanged.
- .github/workflows/ci.yml:388 Queue census (live charter, controlled) — CI-ONLY (charter Git metadata; charter unchanged).
- .github/workflows/ci.yml:397 Semantic-share instrument suite — CI-ONLY checkout-dependent control.
- .github/workflows/ci.yml:401 Law inventory matches the tree (semantic share) — CI-ONLY Git ls-files; added package laws, no semantic inventory binding or new Go law mirror.
- .github/workflows/ci.yml:405 Law ratchet — fast on M5e/M6, outside paired at all requested stages.
- .github/workflows/ci.yml:409 Gate-0 self-notice instrument suite — outside paired script (fixture-only); input byte-unchanged.
- .github/workflows/ci.yml:413 Refuse a personal email in the loop-written surface — CI-ONLY Git ls-files, consumes modified scripts.
- .github/workflows/ci.yml:417 Personal-email gate self-test — CI-ONLY checkout metadata control.
- .github/workflows/ci.yml:451 Floor harness suite — fast on every stage and outside pair; the floor remains 8.
- .github/workflows/ci.yml:457 Trial runner suite — fast on every stage and outside pair; both launches and the Go/Python/golden vector agreement.
- .github/workflows/ci.yml:545 go -race gate — CI-ONLY verify_go.sh and host/pins Git metadata; controlled outside race-1777 arms use GOMAXPROCS=1 and two owned stress workers.
- .github/workflows/ci.yml:574 Run the five real-binary packages — CI-ONLY full job because host/pins reads Git metadata; outside pair real-binary-mcp and whole touched packages.
- .github/workflows/ci.yml:588 Assert real-binary tests executed — fast sentinel census, outside exact MCP PASS/no SKIP, four added names verified on CI.
- .github/workflows/ci.yml:146 SSHSIG cross-check, :290 row 149 workbench live script, :352 compiler reproducer — unrelated source selections unchanged; CI still arbitrates them.



**Local verification.** The final full fast gate reports FAST_FULL M6 PASS count=82. Under workspace-write the real listener, srt socket and listener-backed harness/guard arms are UNINFORMATIVE UNDER SANDBOX. The deterministic in-process HTTP control completed all four new MCP scenarios with no listener and uses the same real pins, transition bytes, broker and why walk. The first in-process race attempt exhausted its outer bound during cold compilation; the warmed rerun completed all 12 named observations under GOMAXPROCS=1 with two busy workers and a 1777 parent. See `$S/inprocess-mcp-race-rerun.log`. The unmodified deadline pin passed at host/projection/projection_test.go:1561. The external race verdict, actual listening fixtures and Linux bubblewrap remain pending. A stub-runtime probe ran the new held-run settings assertion against a live-tree settings rebase. It failed at the exact write-root witness. The earlier rehearsal was superseded at M5a, leaving its log at `$S/apply-superseded.log`; the current rehearsal uses the strengthened patch.

**Mutations.** 56 local KILLED / 56 local rows, 12 compiled PENDING-OUTSIDE / 12 deferred. The live ledger is `$S/mutants.ledger`; any original instrument error and its rerun remain visible there. A01 is the firing control. Stage acceptance uses the final verdict per named id.

| Stage | Mutant | Witness | Firing assertion | Verdict |
|---|---|---|---|---|
| M1 | `A01-start-cost` | `main_test_1` | `fail` | KILLED |
| M1 | `A02-start-op` | `main_test_1` | `fail` | KILLED |
| M1 | `A03-start-unknown` | `main_test_18` | `fail` | KILLED |
| M1 | `A04-start-args` | `main_test_2` | `fail` | KILLED |
| M1 | `A05-start-command` | `main_test_8` | `fail` | KILLED |
| M1 | `A06-start-module` | `LEG1_MODULES` | `LEG1_MODULES allowlist` | KILLED |
| M1 | `A07-start-contract` | `REQUIRED_VERIFIED/argsOk` | `argsOk) MISSING` | KILLED |
| M1 | `A08-start-named-test` | `SE_TESTS/main_test_24` | `main_test_24=MISSING` | KILLED |
| M1 | `A09-pristine-module-count` | `TestModuleManifestRejectsStrayModule` | `pristine isolated control missing` | KILLED |
| M2 | `B01-collect-cost` | `main_test_1` | `fail` | KILLED |
| M2 | `B02-collect-op` | `main_test_1` | `fail` | KILLED |
| M2 | `B03-id-length` | `main_test_4` | `fail` | KILLED |
| M2 | `B04-id-alphabet` | `main_test_6` | `fail` | KILLED |
| M2 | `B05-wait-upper` | `main_test_10` | `fail` | KILLED |
| M2 | `B06-wait-lower` | `main_test_11` | `fail` | KILLED |
| M2 | `B07-cancel-type` | `main_test_14` | `fail` | KILLED |
| M2 | `B08-wait-type` | `main_test_12` | `fail` | KILLED |
| M2 | `B09-omit-optionals` | `main_test_2` | `fail` | KILLED |
| M2 | `B10-default-in-payload` | `main_test_1` | `fail` | KILLED |
| M2 | `B11-collect-op-arg` | `main_test_16` | `fail` | KILLED |
| M2 | `B12-collect-module` | `LEG1_MODULES` | `LEG1_MODULES allowlist` | KILLED |
| M2 | `B13-collect-verify` | `REQUIRED_VERIFIED/waitMsOk` | `waitMsOk)` | KILLED |
| M2 | `B14-exact-se-total` | `EXACT_SE_TESTS` | `got 1048` | KILLED |
| M2 | `B15-copy-census` | `TestModuleManifestRejectsStrayModule` | `isolated copy landed` | KILLED |
| M3 | `C01-missing-start` | `TestSeToolsManifestPublishes` | `unexpected descriptor` | KILLED |
| M3 | `C01-missing-collect` | `TestSeToolsManifestPublishes` | `unexpected descriptor` | KILLED |
| M3 | `C02-start-scope` | `TestSeToolsManifestPublishes` | `want` | KILLED |
| M3 | `C03-collect-declared-cost` | `TestSeToolsPlansAdmittedByPlanLaw/workspace-exec-collect` | `descriptor triples` | KILLED |
| M3 | `C04-l3-plan-cost` | `TestSeToolsPlansAdmittedByPlanLaw/workspace-exec-collect` | `parsePlan refused` | KILLED |
| M3 | `C05-wait-schema` | `TestSeToolsDescriptorCompaction` | `descriptor input` | KILLED |
| M3 | `C06-guidance` | `TestSeToolsDescriptorCompaction` | `polling guidance` | KILLED |
| M3 | `C07-shared-path-core` | `TestSeToolsSharedCoreIsByteIdentical` | `path core differs` | KILLED |
| M3 | `C08-claude-access` | `TestEpisodeToolEffectsMatchTheManifest` | `tool table` | KILLED |
| M3 | `C09-default-opt-in` | `TestSessionNewPresetEqualsDeclaredEffects` | `preset` | KILLED |
| M3 | `C10-cli-names` | `TestCLIAgainstSeToolsDaemon` | `PublishSet IDs` | PENDING-OUTSIDE |
| M3 | `C11-daemon-names` | `TestSeToolsDescriptorLiveExactEight` | `published se-tools names` | PENDING-OUTSIDE |
| M3 | `C12-floor-triple` | `test_the_served_tools_left_out_are_the_reviewed_extensions` | `AssertionError` | KILLED |
| M3 | `C13-publish-count` | `TestQuickstartAttendedStepsBoxMatchesSection9` | `does not give the phrase` | KILLED |
| M4 | `D01-profile-required` | `TestPresetRefusesExecLongWithoutProfile` | `profile refusal` | KILLED |
| M4 | `D02-session-note` | `TestSessionNewExecLongWithoutProfileNotes` | `session new note` | KILLED |
| M4 | `D03-agy-installed` | `TestAgyGatesAdmitExecLongTools` | `want allow` | KILLED |
| M4 | `D03-agy-staged` | `TestAgyGatesAdmitExecLongTools` | `want allow` | KILLED |
| M4 | `D04-host-map` | `TestLaunchSharedVectors` | `context` | KILLED |
| M4 | `D05-python-map` | `test_world_context_text_matches_hosts_init` | `AssertionError` | KILLED |
| M4 | `D06-shared-vector` | `TestLaunchSharedVectors` | `context` | KILLED |
| M5a | `E01-real-srt-live-settings` | `TestExecLongSrtStartCollect` | `settings do not fence the held snapshot` | PENDING-OUTSIDE |
| M5a | `E02-real-srt-read-fence` | `TestExecLongSrtConfinementMatrix` | `confinement refusal read` | PENDING-OUTSIDE |
| M5b | `E03-srt-stdin-eof` | `TestExecLongSrtLaunchGate` | `real srt stdin gate` | PENDING-OUTSIDE |
| M5b | `E04-ci-short-index` | `CI real-srt sentinel TestExecSrtIndexWriteRefused` | `CI sentinel missing or duplicated` | KILLED |
| M5b | `E04-ci-launch-gate` | `CI real-srt sentinel TestExecLongSrtLaunchGate` | `CI sentinel missing or duplicated` | KILLED |
| M5b | `E05-ci-real-srt-skip` | `CI real-srt PASS/no-SKIP guard` | `CI sentinel misclassified TestExecSrtIndexWriteRefused` | KILLED |
| M5b | `E06-index-fence` | `TestExecSrtIndexWriteRefused` | `sandbox allowed metadata write` | PENDING-OUTSIDE |
| M5c | `F01-long-binding` | `TestExecLongMCPEndToEnd` | `start did not return a running snapshot` | PENDING-OUTSIDE |
| M5c | `F02-owner-check` | `TestExecLongMCPGrantAndBudget` | `foreign collect refusal` | PENDING-OUTSIDE |
| M5c | `F03-zero-budget-collect` | `TestExecLongMCPGrantAndBudget` | `terminal collect` | PENDING-OUTSIDE |
| M5d | `F04-live-replay` | `TestExecLongReplayIsByteEqual` | `differs from committed output` | PENDING-OUTSIDE |
| M5d | `F05-share-short-pool` | `TestExecLongPoolFullShortExecStillRuns` | `long pool or short-process slots` | PENDING-OUTSIDE |
| M5d | `F06-ci-MCPEndToEnd` | `CI real-binary sentinel TestExecLongMCPEndToEnd` | `CI sentinel missing or duplicated` | KILLED |
| M5d | `F06-ci-MCPGrantAndBudget` | `CI real-binary sentinel TestExecLongMCPGrantAndBudget` | `CI sentinel missing or duplicated` | KILLED |
| M5d | `F06-ci-ReplayIsByteEqual` | `CI real-binary sentinel TestExecLongReplayIsByteEqual` | `CI sentinel missing or duplicated` | KILLED |
| M5d | `F06-ci-PoolFullShortExecStillRuns` | `CI real-binary sentinel TestExecLongPoolFullShortExecStillRuns` | `CI sentinel missing or duplicated` | KILLED |
| M5e | `G01-why-episode` | `TestWhyExecLongStartJoinsByRunIDAndEpisode` | `start join:` | KILLED |
| M5e | `G02-why-id` | `TestWhyExecLongStartJoinsByRunIDAndEpisode` | `start join:` | KILLED |
| M5e | `G03-why-op` | `TestWhyExecLongStartJoinsByRunIDAndEpisode` | `non-collect request joined` | KILLED |
| M5e | `G04-why-terminal` | `TestWhyExecLongStartJoinsByRunIDAndEpisode` | `start join:` | KILLED |
| M5e | `G05-why-wire-link` | `TestExecLongMCPEndToEnd` | `why collect link` | PENDING-OUTSIDE |
| M6 | `H01-docs-request` | `QUICKSTART fixture wire` | `CalledProcessError` | KILLED |
| M6 | `H02-preset-doc` | `QUICKSTART preset grant` | `AssertionError` | KILLED |

## 6. Premises checked at HEAD

- P-d holds. host/coordinator/effectful.go:391 loads the record and compares exact output on replay. The recorded request is the length-prefixed envelope plus canonical JSON at host/broker/broker.go:401. host/broker/binder.go:37 opens replay mode with a nil registry. The immutable join uses the start effect's stored result and the collect effect's stored request.
- P-e holds. The pristine parent publishes seventeen, defaults to twelve and gates 911 package vectors. The final stage publishes nineteen, defaults to twelve and gates 1,048. The live all-tool test retains its historical “ExactEight” name.
- S1 changed the design's original locations. The effect binds at host/daemon/workspace.go:659 after per-state recovery at :279–282. host/daemon/daemon.go:303–304 carries the caps and :1359–1366 shuts down the manager. cmd/ailang-worldd/main.go:659–660 already declares both serve flags. The handler cost checks are in host/broker/handlers_exec_long.go. The manager response definitions start at host/broker/exec_long.go:162,174. host/broker/exec_long.go:526,586,602 renders against the snapshot and feeds stdin at the launch site. host/why/why.go:537 already displays nested terminal proof and delta; the start-entry join belongs to this slice.
- The prior “3 expected strings” inventory is incomplete. scripts/trial/testdata/launch_vectors.json:31,61,73,82,88,112,113 contains seven carriers, including a context and a string encoded a second time. M4 updates all seven.
- At this HEAD the short setup line is docs/QUICKSTART.md:1374,1380 and omits the long flags. M6 describes the flags separately after short exec and leaves both flag-list assertions unchanged.
- The design group's real-binary list named three tests. The controller directive includes TestExecLongPoolFullShortExecStillRuns; M5d adds all four after .github/workflows/ci.yml:604. The real-srt list and its PASS predicate move at :276 and :284. Publishing now asks for nineteen at both docs/QUICKSTART.md:230,783, despite those locations being outside the original design census table. M3 updates those phrases atomically with the descriptors.
- macOS real srt 0.0.78 was found at /private/tmp/iter482-srt/node_modules with CLI digest 3c3092bd26b3924046f38d793c716b513dde619cf792ec50b181e2c7cd40d96e. The shell's Node was v26.13.0. Both actual srt and loopback bind operations were denied. R-145-12 remains a Linux measurement.


## 7. Controller and executor fences

The controller runs `/bin/bash "$S/outside-in-copy.sh" M6` and `/bin/bash "$S/named-mutants.sh" ALL outside` on the planner's bytes before starting the executor. The reference commands, srt installation and CI-only checkout consumers are in `$S/pending-outside.txt`. The copy wrapper invokes the exact outside.sh runner on byte-identical exports, so CI instruments can write fixture scratch without changing the shipped stage trees. A genuinely missing runtime leg cites its CI step. Paired arms log base and stage red sets. The real-binary witness rejects absent tests, failed compilation and surviving mutants. No live service or external account is used.

The executor extracts the single fence below. It checks the checksum manifest itself, detached parent and allowed plan-only descendant, the clean tree, exact incremental application with forbidden fuzz/offset diagnostics and fast acceptance. Snapshots contain cumulative product bytes, STATUS, DELETED and MANIFEST.sha256. The controller's mutation/outside tools have a separate checksum manifest. The same fence with PLAN_APPLY_MODE=rehearsal applies to a fresh archive with isolated snapshot destination.

```bash apply
set -euo pipefail
S="$HOME/.ailang/state/world-iter483/plan-scratch"
if [ "$(/usr/bin/shasum -a 256 "$S/TOOLS.sha256" | cut -d' ' -f1)" != '2d5f932d749cd5528e00a9fe9fa9b45b740cd87a04a42c172d8b3c0090f74c09' ]; then
  printf 'TOOLS manifest digest mismatch\nFINAL_APPLY_RC 2\n'
  exit 2
fi
exec /bin/bash "$S/apply.sh"
```


For each stage use its commit fence and `/bin/bash "$S/pre-commit.sh" M<k> <tree>`. Pre-commit verifies byte identity with the corresponding cumulative stage and requires positive fresh acceptance. The planner records the decisions above; the executor applies patches mechanically.

```bash commit-M1
set -euo pipefail
S="${HOME}/.ailang/state/world-iter483/plan-scratch"
source "$S/env.sh"
exec python3 -B "$S/commit-check.py" M1 "${1:-$PWD}"
```

```bash commit-M2
set -euo pipefail
S="${HOME}/.ailang/state/world-iter483/plan-scratch"
source "$S/env.sh"
exec python3 -B "$S/commit-check.py" M2 "${1:-$PWD}"
```

```bash commit-M3
set -euo pipefail
S="${HOME}/.ailang/state/world-iter483/plan-scratch"
source "$S/env.sh"
exec python3 -B "$S/commit-check.py" M3 "${1:-$PWD}"
```

```bash commit-M4
set -euo pipefail
S="${HOME}/.ailang/state/world-iter483/plan-scratch"
source "$S/env.sh"
exec python3 -B "$S/commit-check.py" M4 "${1:-$PWD}"
```

```bash commit-M5a
set -euo pipefail
S="${HOME}/.ailang/state/world-iter483/plan-scratch"
source "$S/env.sh"
exec python3 -B "$S/commit-check.py" M5a "${1:-$PWD}"
```

```bash commit-M5b
set -euo pipefail
S="${HOME}/.ailang/state/world-iter483/plan-scratch"
source "$S/env.sh"
exec python3 -B "$S/commit-check.py" M5b "${1:-$PWD}"
```

```bash commit-M5c
set -euo pipefail
S="${HOME}/.ailang/state/world-iter483/plan-scratch"
source "$S/env.sh"
exec python3 -B "$S/commit-check.py" M5c "${1:-$PWD}"
```

```bash commit-M5d
set -euo pipefail
S="${HOME}/.ailang/state/world-iter483/plan-scratch"
source "$S/env.sh"
exec python3 -B "$S/commit-check.py" M5d "${1:-$PWD}"
```

```bash commit-M5e
set -euo pipefail
S="${HOME}/.ailang/state/world-iter483/plan-scratch"
source "$S/env.sh"
exec python3 -B "$S/commit-check.py" M5e "${1:-$PWD}"
```

```bash commit-M6
set -euo pipefail
S="${HOME}/.ailang/state/world-iter483/plan-scratch"
source "$S/env.sh"
exec python3 -B "$S/commit-check.py" M6 "${1:-$PWD}"
```


Round-trip: 10/10 empty `diff -r` results at `$S/round-trip.log`. Rehearsal: `FINAL_APPLY_RC 0` at `$S/apply-rehearsal.log`.

