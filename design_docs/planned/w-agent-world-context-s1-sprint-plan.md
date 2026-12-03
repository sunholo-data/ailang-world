# Row 273 S1 sprint plan — episode context and workspace diff

**PLAN_STATUS: FINAL** · **Outcome A** · iteration 479 · queue row 273, sprint S1.  
**Planner and executor** `codex:gpt-6.2-sol` (`recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`).  
**Parent** `4310ddab10631ce3b74085958d69c0540cdec72a`, detached.  
**Design** [r2](w-agent-world-context-and-messages.md), especially §0.1, §3–§10 and V01–V34. S2 (`world-history`) and Phase 3 (messages) remain deferred. The r2 review resolutions govern S1.

## 1. Decision and scope

Deliver `episode-status` and `workspace-diff` under the exact `Workspace.Read/episode` opt-in. Access costs zero and the declared effect costs one. The bound handler receives the episode and worktree from the daemon. The recorded start SHA supplies the diff basis. Status projects start, live sessions, grants and finish through an output field allowlist. Diff lists at most 256 changes in byte order or gives one literal-path patch. Patch caps, absent start, invalid base, unknown op, configured filters, inaccessible reads, missing paths and untracked patches have explicit refusals.

The twelve default tool IDs are `ailang-check`, `ailang-cli`, `ailang-delete`, `ailang-edit`, `ailang-read`, `ailang-run`, `ailang-write`, `builtins-search`, `examples-search`, `workspace-exec`, `workspace-list` and `workspace-search`. The published set adds `skill-list`, `skill-read` and the two S1 tools. The default `session new --preset se-tools` has the same ten effect/scope pairs, and `preset init --se-tools` still serializes its nine unprofiled grants with their existing budgets. The floor retains its exact eight.

The candidate fits the design estimate of about 1,500–2,000 changed lines. The final tree has 35 files and 1,998 changed lines (+1,935/−63). The split is 1,011 Go test lines, 464 production Go lines, 452 package lines and 71 gate, vector and runbook lines. The lower milestones and M3 verification each have independent gates. Outcome B is a bottom cut only if a measured constraint requires it. This plan has no cut. A sandbox denial has status `PENDING-OUTSIDE` and remains a required gate before execution.

## 2. Cumulative patch milestones

| ID | Deliverable | Incremental numstat | Cumulative numstat |
|---|---|---:|---:|
| M1 | Contracted se-tools plans and descriptors | +460 / −2 | 4 files, +460 / −2 (462) |
| M2 | Broker diff, daemon scope router and witnesses | +1236 / −4 | 16 files, +1696 / −6 (1702) |
| M3 | Harness mirrors, exact censuses, sentinels and QUICKSTART | +243 / −61 | 35 files, +1935 / −63 (1998) |

- **M1** adds the two package capsules, appends the two descriptor rows and binds the module set, proved identities and exact inline test names. The diff module also pins the shared SE_CORE path predicate. Both capsules prove the existing call-envelope key rule.
- **M2** binds the read scope router and the daemon projection. The worktree helper uses the existing `runWorktreeGit` process lifecycle and scrubbed environment. It uses Git's literal pathspec mode, confirms the exact leaf in Git's view, and refuses parent Git discovery. Status caps store work at 10 seconds. Diff uses one 30-second budget for the recorded-base read and all Git calls, inside the caller's own deadline.
- **M3** binds both agy allowlists, Claude's `worldToolAccess`, Codex's discovery and guidance, the trial mirror and vectors, the floor, published and default censuses, the verifygate controls, CI's real-binary sentinels, and QUICKSTART. Each new sentinel must have a PASS with no SKIP in the actual CI assertion step.

No `world/` kernel lines, new production subprocess launch sites, production `context.Background()` roots, production test-hook fields or default grant changes. All new Git fixtures live under `t.TempDir()` and each commit command carries `-c user.name=Fixture -c user.email=fixture@invalid`. Direct clock boundary tests supply fixed seconds or an already-expired deadline. The in-process MCP fixture exercises the actual route with a fixed, far-future grant and assertions independent of the current time. Tests in the acceptance wrapper receive a disposable HOME and state/cache directories. The two example MCP bodies run against a fixture handler without a listening socket.

## 3. Acceptance and named mutations

For a refusal below the witness checks the concrete refusal and unchanged domain state. The direct host tests compare selected start/finish records, sessions, spend, Git HEAD/index/status and journal state as applicable. A pre-admission refusal has no dispatch. An admitted failed read records the one debit and a failed effect receipt with its bounded refusal reason, and leaves the worktree and attended records unchanged.

| Stage | Mutant | Exact witness | Firing assertion | Local verdict |
|---|---|---|---|---|
| M1 | `A01-plan-status` | `main_test_5` | `main_test_5` | KILLED |
| M1 | `A02-plan-diff` | `main_test_6` | `main_test_6` | KILLED |
| M1 | `A03-membership` | `verify_ail.sh Leg-1 module membership` | `differs from the LEG1_MODULES allowlist` | KILLED |
| M1 | `A04-proof-name` | `verify_ail.sh REQUIRED_VERIFIED` | `budgetLeft` | KILLED |
| M1 | `A05-inline-identities` | `verify_ail.sh SE_TEST_MODULES` | `main_test_12=MISSING` | KILLED |
| M1 | `A06-manifest-access` | `manifest-proof.py Workspace.Read/episode` | `descriptor triple` | KILLED |
| M1 | `A07-capsule-refusal` | `main_test_6` | `main_test_6` | KILLED |
| M1 | `A08-diff-unknown-key` | `main_test_9` | `main_test_9` | KILLED |
| M2 | `M1-budget` | `host/daemon TestEpisodeStatusBudgetMatchesSeedGrants` | `budget or expiry drift` | KILLED |
| M2 | `M2-live-edge` | `host/daemon TestEpisodeStatusBudgetMatchesSeedGrants` | `budget or expiry drift` | KILLED |
| M2 | `M2-live-drift` | `host/daemon TestEpisodeContextLawDrift` | `grantLive Go twin disagrees` | KILLED |
| M2 | `M3-episode-identity` | `host/daemon TestEpisodeStatusReportsOnlyItsOwnEpisode` | `own episode isolation` | KILLED |
| M2 | `M4-status-no-args` | `host/daemon TestEpisodeStatusRefusesAnyArgument` | `want episode_status/EpisodeContextArgumentsRefused` | KILLED |
| M2 | `M5-driver` | `host/broker TestWorktreeDiffRunsNoExternalDiffOrTextconv` | `configured diff.fixture.command ran` | KILLED |
| M2 | `M5-textconv` | `host/broker TestWorktreeDiffRunsNoExternalDiffOrTextconv` | `configured diff.fixture.textconv ran` | KILLED |
| M2 | `M6-filters` | `host/broker TestWorktreeDiffRefusesConfiguredFilter` | `want zero result and filter configured; snapshot refused` | KILLED |
| M2 | `M7-bad-base` | `host/broker TestWorktreeDiffRefusesBadBase` | `bad base reached git` | KILLED |
| M2 | `M8-traversal` | `host/broker TestWorktreeDiffRefusesTraversalPaths` | `want zero result and InvalidWorkspacePath` | KILLED |
| M2 | `M9-host-fields` | `host/daemon TestEpisodeStatusOmitsHostPathsAndCredentials` | `status leaked host field` | KILLED |
| M2 | `M10-store-timeout` | `host/daemon TestEpisodeStatusStoreTimeoutIsTypedRefusal` | `want episode_status/EpisodeContextUnavailable` | KILLED |
| M2 | `M11-head-fallback` | `host/daemon TestWorkspaceDiffRefusesWithoutStartRecord` | `want workspace_diff/NoEpisodeBaseRefusal` | KILLED |
| M2 | `M12-scope-descriptor` | `host/daemon TestEpisodeContextToolsAbsentUnderWorktreeReadOnly` | `worktree-only tools/list` | KILLED |
| M2 | `M13-unknown-scope` | `host/daemon TestWorkspaceReadRouterDispatchesByScope` | `unknown scope: out=worktree` | KILLED |
| M2 | `M14-list-cap` | `host/broker TestWorktreeDiffCapsAndFlagsTruncation` | `cap: listed=256 total=257 truncated=false` | KILLED |
| M2 | `M14-patch-cap` | `host/broker TestWorktreeDiffPatchOverCapRefuses` | `want zero result and WorkspacePatchOverCap` | KILLED |
| M2 | `M16-unknown-op` | `host/daemon TestEpisodeContextRefusesUnknownOp` | `want read/not in this effect's op allowlist` | KILLED |
| M2 | `M17-untracked-empty-success` | `host/daemon TestWorkspaceDiffUntrackedPathIsExplicit` | `want workspace_diff/UntrackedPatchUnavailable` | KILLED |
| M2 | `M18-missing-empty-success` | `host/daemon TestWorkspaceDiffMissingPathRefuses` | `want workspace_diff/PathNotInBaseOrWorktreeRefusal` | KILLED |
| M2 | `B01-list-order` | `host/broker TestWorktreeDiffListsAddedModifiedDeletedAndUntracked` | `changes =` | KILLED |
| M2 | `B09-literal-path` | `host/broker TestWorktreeDiffLiteralPathAndSymlink` | `single symlink patch` | KILLED |
| M2 | `B09-parent-discovery` | `host/broker TestWorktreeDiffLiteralPathAndSymlink` | `want zero result and WorkspaceDiffUnavailable` | KILLED |
| M2 | `B10-canceled-diff` | `host/broker TestWorktreeDiffHonorsCanceledCall` | `canceled diff changed state or returned wrong refusal` | KILLED |
| M2 | `B11-no-stage` | `host/broker TestWorktreeDiffListsAddedModifiedDeletedAndUntracked` | `diff changed git state` | KILLED |
| M2 | `B12-immutable-base` | `host/daemon TestWorkspaceDiffUsesRecordedBaseNotInput` | `recorded base patch` | KILLED |
| M2 | `B13-source-parsing` | `host/broker TestWorktreeDiffLawDrift` | `maxCharsOk:` | KILLED |
| M2 | `B14-wire-reason` | `host/daemon TestEpisodeContextRefusalReachesMCP` | `refusal did not reach MCP` | KILLED |
| M2 | `B15-ledger-charge` | `host/daemon TestEpisodeContextToolsEndToEnd` | `episode tool 0` | KILLED |
| M2 | `B16-router-binding` | `host/daemon TestEpisodeContextToolsEndToEnd` | `episode tool 0` | KILLED |
| M2 | `B17-failure-class-census` | `host/broker TestFailureLineBoundsAndSanitises` | `FailureLine("episode-context-refusal"` | KILLED |
| M3 | `M15-agy-headless` | `cmd/ailang-worldd TestAgyGatesAdmitEpisodeContextTools` | `episode gate` | KILLED |
| M3 | `M15-agy-interactive` | `cmd/ailang-worldd TestAgyGatesAdmitEpisodeContextTools` | `episode gate` | KILLED |
| M3 | `M12-scope-mirror` | `cmd/ailang-worldd TestEpisodeToolEffectsMatchTheManifest` | `tool table` | KILLED |
| M3 | `C01-default-census` | `cmd/ailang-worldd TestEpisodeStartDefaultGrantsAndAllowedTools` | `default allowed tools` | KILLED |
| M3 | `C02-opt-in-grants` | `cmd/ailang-worldd TestSessionNewPresetEqualsDeclaredEffects` | `opt-in episode descriptors` | KILLED |
| M3 | `C03-publication-census` | `cmd/world-publish TestSeToolsManifestPublishes` | `unexpected descriptor` | KILLED |
| M3 | `C04-checked-census` | `host/coordinator TestSeToolsDescriptorCompaction` | `manifest/floor census` | KILLED |
| M3 | `C05-scope-cases` | `host/coordinator TestSeToolsPlansAdmittedByPlanLaw` | `want cost 0 and cost 1 in scope episode` | KILLED |
| M3 | `C06-live-census` | `host/daemon TestSeToolsDescriptorLiveExactEight` | `live exact census` | PENDING-OUTSIDE |
| M3 | `C07-cli-census` | `cmd/ailang-worldd TestCLIAgainstSeToolsDaemon` | `PublishSet IDs` | PENDING-OUTSIDE |
| M3 | `C08-verify-marker` | `host/verifygate TestModuleManifestRejectsStrayModule` | `pristine isolated control missing` | KILLED |
| M3 | `C09-verify-empty-arm` | `host/verifygate TestModuleManifestEmptyAllowlistFailsLoudly` | `copied-script mutation anchor count=0, want 1` | KILLED |
| M3 | `C10-golden-vector` | `cmd/ailang-worldd TestLaunchSharedVectors` | `base-and-grants: <nil>` | KILLED |
| M3 | `C11-trial-mirror` | `test_world_context_text_matches_hosts_init` | `AssertionError` | KILLED |
| M3 | `C12-floor-extension` | `test_the_served_tools_left_out_are_the_reviewed_extensions` | `AssertionError` | KILLED |
| M3 | `C13-ci-sentinel` | `ci-proof.py three non-skipped sentinels` | `real-binary sentinel census drift` | KILLED |
| M3 | `C14-quickstart-payload` | `host/daemon TestEpisodeContextToolsEndToEnd` | `episode tool 1` | KILLED |
| M3 | `C15-quickstart-publish` | `cmd/ailang-worldd TestQuickstartAttendedStepsBoxMatchesSection9` | `does not give the phrase` | KILLED |
| M3 | `C16-quickstart-default-count` | `cmd/ailang-worldd TestQuickstartAttendedStepsBoxMatchesSection9` | `default tool census does not name twelve` | KILLED |

`$S/named-mutants.json` pins the exact edits. Each edit must match once, overlap the cumulative product diff, and clear the compiler for its language. A mutation must fail the exact witness and assertion marker. A missing edit, build error, missing test or unrelated red is `INSTRUMENT-FAILURE`. The harness exercises a zero-match control, a repeated-match control and a real firing control. `$S/named-mutant-ids.txt` carries the expected final dispositions and ends in `ALL_DONE`. The run ledger is `$S/mutants.ledger`.

The §6 threat rows have the following witnesses.

| Threat | Acceptance rows and discriminating assertion |
|---|---|
| T1 — cross-episode state | M3-episode-identity, M4-status-no-args and B12-immutable-base. A sees only its two sessions, grants and base, and an argument cannot select B or a caller-provided base. |
| T2 — Git config or attributes invoking commands | M5-driver, M5-textconv and M6-filters. Both hostile local drivers have marker files which must stay absent. The filter refusal keeps the Git state and returns its typed reason. The broker subprocess guard checks the inherited Git launch path and scrubbed credential. |
| T3 — flag/ref/path injection | M7-bad-base, M8-traversal and B09-literal-path. The bad base never calls the Git resolver, even for uppercase or nonhex at length 40. Unsafe paths are refused and a glob-shaped real name selects one file. |
| T4 — host secrets in status | M9-host-fields. The remote URL, repo and task paths, check argv/cwd, allowance ID, token and credential hash stay absent, while the check name is returned. |
| T5 — outside reads | B09-literal-path and B09-parent-discovery. A symlink patch shows its link text, not the target's bytes. A nested non-repo cannot discover the parent repo. B01-list-order checks ignored exclusions and the committed deletion basis. |
| T6 — bounds and charging | M14-list-cap, M14-patch-cap, M10-store-timeout, B10-canceled-diff and B15-ledger-charge. The list pins 256 of 257 and explicit total/truncation. Patch overage refuses whole output. Clock injection and the broker guard cover deadlines and the inherited bounded runner. The MCP receipt and next-call budget check the one-unit debit. |
| T7 — empty successes disguising failure | M6, M7, M10, M11, M16, M17, M18 and B14-wire-reason. Each tests the concrete refusal. The missing-file witness has a clean tracked-file empty-patch control. |
| T8 — scope widening | M12-scope-descriptor, M12-scope-mirror, C01-default-census and C02-opt-in-grants. Worktree-only MCP tools/list and direct calls refuse both names. The full/default/name-and-scope censuses independently constrain the mirrors. |
| T9 — diff bytes interpreted as actions | B11-no-stage and M5. The fixture checks that returning a patch leaves the Git index, HEAD and status intact. |

## 4. Exact census and scope witnesses

The base audit searched all twelve default names and all fourteen previously published names. It also searched readers of the manifest, count constants, gate lookups and inline-module names. The raw results and this grep command are in `$S/census-{default,published,indirect}.txt` and `$S/census.sh`.

```bash
n='ailang-read|ailang-write|ailang-edit|ailang-delete|ailang-check|ailang-run|builtins-search|examples-search|ailang-cli|workspace-exec|workspace-search|workspace-list'
git grep -nE "$n" -- cmd host packages/se-tools scripts .github/workflows docs/QUICKSTART.md
git grep -nE "$n|skill-list|skill-read" -- cmd host packages/se-tools scripts .github/workflows docs/QUICKSTART.md
git grep -c '"id": "workspace-list"' -- packages/se-tools/transitions.json
git grep -n '"id": "iter479-fabricated-census-control"' -- packages/se-tools/transitions.json
```

The measured base results are 732 default-name hits, 773 published-name hits and 115 indirect hits. The positive control found exactly one `workspace-list` ID. The fabricated ID returned grep rc 1 and read **MISSING**. The audited locations below are in the cumulative M3 export. The raw inventory retains single-tool fixtures and unrelated call sites for review.

| File and lines | Witness |
|---|---|
| `packages/se-tools/transitions.json:1089,1134` | two append-only episode descriptors |
| `scripts/verify_ail.sh:198,207,424,425,838,871,872,904` | Leg 1 members, identities, inline banks and total |
| `cmd/ailang-worldd/episode.go:160,161` | Claude manifest mirror |
| `cmd/ailang-worldd/mcp_stdio.go:416` | agy staged gate |
| `cmd/ailang-worldd/hosts_awareness.go:15,246` | agy installed gate and Codex/agy guidance |
| `cmd/ailang-worldd/mcp_stdio_test.go:373` | both gate copies plus deny control |
| `cmd/ailang-worldd/episode_test.go:377,420` | default 12, opt-in 2, all 16 and exact scope/triple order |
| `cmd/ailang-worldd/cliwalk_e2e_test.go:36,41,204,218` | published 16 and default CLI 12 |
| `cmd/ailang-worldd/session_new_test.go:263,295` | default ten effect/scope pairs plus exact opt-ins |
| `cmd/ailang-worldd/preset_test.go:456,507` | preset init exact serialized default grants and budgets |
| `cmd/world-publish/setools_manifest_test.go:66,85` | publisher named set and exact grants |
| `host/coordinator/setools_descriptor_test.go:25,123` | append census and exact proposed access/declared schema |
| `host/coordinator/setools_package_test.go:198,199,261,538` | plan/capsule exact cases and shared core |
| `host/coordinator/setools_exec_test.go:42` | transitive manifest cardinality |
| `host/daemon/setools_e2e_test.go:51,56,242,649,650` | exact publication and default sets |
| `host/daemon/setools_descriptor_test.go:16,49` | byte-equivalent live descriptors for all 16 |
| `host/daemon/setools_run_e2e_test.go:176,177` | existing default-grant witness stays twelve |
| `host/daemon/templates_test.go:125` | existing exact template inventory consumer grows to 16 |
| `host/broker/failure_test.go:27,34` | closed failure class census and typed output |
| `host/verifygate/module_manifest_gate_test.go:96,221,231,335,612,621` | isolated file counts, marker and exact copied allowlist |
| `scripts/floor/test_arms.py:73,86` | extension set gains exactly two, floor stays eight |
| `scripts/trial/trial.py:186` | guidance mirror |
| `scripts/trial/testdata/launch_vectors.json:31,61,73,82,88,112,113` | shared context and TOML vectors |
| `.github/workflows/ci.yml:601,602,603` | three real-binary execution sentinels |
| `docs/QUICKSTART.md:230,783,903,980` | both attended publish phrases and new payloads |
| `cmd/ailang-worldd/quickstart_attended_test.go:30` | both sections checked against manifest length |

The M3 fast gate selects every census and manifest test from `$S/test-census.txt`, including the two CMD assertions prior iteration 478 missed. Focused loopback/PTY denials are captured per test, and the runner retries the rest of the batch to prevent a listener panic from hiding later test names. `$S/stem-list.txt` records each touched Go file, every case-insensitive CamelCase stem match and tests from the corresponding source-file family. The stage-specific sets are checked against `go test -list '^Test'` and executed. The fabricated `TestIter479_FabricatedStemNegativeControl` must read **MISSING**. Non-Go product files have their gate witness in this section and §3.

## 5. Existing assertions modified or re-bound

| Stage | Existing test file or fixture | Test | Assertion update |
|---|---|---|---|
| M2 | `host/broker/failure_test.go` | TestFailureLineBoundsAndSanitises | Raise the exact closed-class count to eleven and bind the episode refusal line. Retain all former bounding and rejection cases. |
| M2 | `host/daemon/setools_e2e_test.go` | publishSeTools fixture | Publish and assert sixteen exact names. Existing default names and default visibility assertions retain the independent twelve-name fixture. |
| M3 | `cmd/ailang-worldd/cliwalk_e2e_test.go` | TestCLIAgainstSeToolsDaemon, TestCLINoGenesisIsNoWorldHead via publishSeToolsCLI | PublishSet fixture expects sixteen. The established CLI default census and no-genesis refusal still run. |
| M3 | `cmd/ailang-worldd/episode_test.go` | TestEpisodeStartDefaultGrantsAndAllowedTools | Assert exact default names from the independent list, default plus skills, all named opt-ins and the episode-only launch. |
| M3 | `cmd/ailang-worldd/preset_test.go` | TestPresetInitSeToolsModeAndModel | Pin each original grant and budget. Give the fixture commit its explicit identity. Check the invalid-mode refusal class and absence of an output preset. |
| M3 | `cmd/ailang-worldd/session_new_test.go` | TestSessionNewPresetEqualsDeclaredEffects | Assert the two episode descriptors independently of the unchanged ten default grant pairs and previous skill scope. |
| M3 | `cmd/world-publish/setools_manifest_test.go` | TestSeToolsManifestPublishes | Add the two exact published IDs and scope/cost triples. Keep publish/republish and all prior keys. |
| M3 | `host/coordinator/setools_descriptor_test.go` | TestSeToolsDescriptorCompaction via descriptor helpers | Add exact new descriptor IDs, source, arguments and gate triples. The immutable baseline and old compaction ceilings remain asserted. |
| M3 | `host/coordinator/setools_package_test.go` | TestSeToolsPlansAdmittedByPlanLaw, TestSeToolsSharedCoreIsByteIdentical | Two exact capsule cases and argument refusals. For the new scope, compare shared input core and diff path core. The established plan-block equality runs on all prior copies. |
| M3 | `host/coordinator/setools_exec_test.go` | TestSeToolsExecDescriptor via seToolsCases | The unchanged test picks up the expanded independent case list. |
| M3 | `host/daemon/setools_descriptor_test.go` | TestSeToolsDescriptorLiveExactEight | Expand fixture grants to the two opt-ins and retain complete wire-schema equality. Historical sentinel name remains stable. |
| M3 | `host/daemon/templates_test.go` | TestDaemonStartReportsMissingTemplates via seToolNames | Run the unchanged template assertions on sixteen exact names. |
| M3 | `host/verifygate/module_manifest_gate_test.go` | TestModuleManifestRejectsStrayModule, TestModuleManifestEmptyAllowlistFailsLoudly and shared pristine helpers | Move exact module and isolated copy counts to 35 and 37. The literal empty-arm mutation selects the full new allowlist. |
| M3 | `scripts/floor/test_arms.py` | test_the_served_tools_left_out_are_the_reviewed_extensions | Add both exact episode triples to the extension set. Keep the exact eight floor tools and existing exclusion assertions. |
| M3 | `scripts/trial/testdata/launch_vectors.json` | TestLaunchSharedVectors and test_launch_shared_vectors | Rebind the shared context bytes and JSON-quoted TOML value to the new guidance line. |
| M3 | `cmd/ailang-worldd/quickstart_attended_test.go` | TestQuickstartAttendedStepsBoxMatchesSection9 | Retain the count-bound publish phrases and check the corrected twelve-tool default guidance. |
| M3 | `docs/QUICKSTART.md` | TestQuickstartAttendedStepsBoxMatchesSection9; TestEpisodeContextToolsEndToEnd | Update both counted prompts. Extract the two opt-in payloads verbatim and execute them on the new fixture. |

## 6. Verification and controller acceptance

- Loaded the pinned AILANG v0.64.1 language prompt before authoring. Both modules passed direct `check`, `verify` and `test`. The repository sweep pins 35 modules, 16 proved world identities, 42 world named tests, and 783 named se-tools tests across 16 capsules. The new capsule contract sets contain 5 and 7 identities, including the shared envelope key law.
- M1 Go test compilation plus native and Linux vet passed. The staged Go files are gofmt-clean. See `$S/compile-M1.log`.
- M1 full fast gate `FAST_FINAL M1 selected=5 pending=1 skipped=0`. See `$S/fast-M1-verified.log` and the gate log root in its first line.
- M1 named mutation run `MUTANTS M1 local KILLED=8 PENDING-OUTSIDE-compiled=0 count=8`. See `$S/mutants-M1-final.log`.
- M2 Go test compilation plus native and Linux vet passed. The staged Go files are gofmt-clean. See `$S/compile-M2-final.log`.
- M2 full fast gate `FAST_FINAL M2 selected=180 pending=20 skipped=0`. See `$S/fast-M2-verified.log` and the gate log root in its first line.
- M2 named mutation run `MUTANTS M2 local KILLED=31 PENDING-OUTSIDE-compiled=0 count=31`. See `$S/mutants-M2-final.log`.
- M3 Go test compilation plus native and Linux vet passed. The staged Go files are gofmt-clean. See `$S/compile-M3-final.log`.
- M3 full fast gate `FAST_FINAL M3 selected=381 pending=35 skipped=2`. See `$S/fast-M3-sealed.log` and the gate log root in its first line.
- M3 named mutation run `MUTANTS M3 local KILLED=16 PENDING-OUTSIDE-compiled=2 count=18`. See `$S/mutants-M3-final.log`.
- Whole-package coordinator pair passed, with empty base, stage and new red sets. The world-publish pair hit a `/dev/tty` sandbox denial in both arms. That is `PENDING-OUTSIDE`. See `$S/paired-offline-classified.log`.
- PENDING-OUTSIDE — controller to measure: `bash "$S/outside.sh" M3 "$S/st-M3"`. The local loopback preflight returned 75 (`Operation not permitted`), so the remaining whole-package pairs and outside mutants require the controller environment. See `$S/outside-probe.log`.
- Re-ran the final agy, preset-init and QUICKSTART CMD witnesses after tightening their fixture state and refusal assertions. See `$S/final-cli-refusal-state.log`.
- Latest disposition across 58 named mutants: KILLED=56, PENDING-OUTSIDE=2. The last two M3 refusal-state witnesses were rerun with the final tests. See `$S/mutants.ledger`, `$S/mutants-M3-c16.log` and `$S/mutants-M3-gate-state.log`.
- `TestRunAnnouncesResolvedListenAddress` reported a pre-announcement EOF on both arms. The independent bind control was denied. Its listener assertion remains `PENDING-OUTSIDE`.
- The precise pending listener, PTY and subprocess cases are in `$S/pending-outside.txt`. Intentional existing skips are logged separately.
- The optional local pristine verifygate sweep captured the row 289 fixture timeouts and then reached its 13-minute package instrument bound. The 25-minute paired verifygate leg remains controller work. See `$S/paired-verifygate-local.log` and its raw package log.
- Rehearsal from a fresh archive with the actual apply fence. `APPLY_LOG_ROOT /Users/voightkampff/.ailang/state/world-iter479/plan-scratch/apply.Ms70FB`, `ROUND_TRIP_OK M1 stage diff-r=0 restored diff-r=0`, `ROUND_TRIP_OK M2 stage diff-r=0 restored diff-r=0`, `ROUND_TRIP_OK M3 stage diff-r=0 restored diff-r=0`, `FINAL_APPLY_RC 0`. See `$S/apply-rehearsal-final.log`.
- Each extracted commit fence verified its cumulative stage bytes and returned a positive count. `COMMIT M1 PASS count=2 extracted_lines=3`, `COMMIT M2 PASS count=2 extracted_lines=3`, `COMMIT M3 PASS count=7 extracted_lines=3`.
- Independent `git diff --no-index --numstat` measures M3 +1,931/−59 (1,990 lines). The patch generator pairs four changed lines differently in each direction. Both measurements use the same compared bytes. See `$S/numstat-M3.log`.

Start from the verified scratch path.

```bash
S="$HOME/.ailang/state/world-iter479/plan-scratch"
bash "$S/outside.sh" M3 "$S/st-M3"
```

The controller runs that command outside the sandbox **before the executor**. The paired whole-package legs are `cmd/ailang-worldd`, `cmd/world-publish`, `host/broker`, `host/coordinator`, `host/daemon` and `host/verifygate`. Projection and pins complete the real-binary package set, the remaining packages complete `go test ./...`, and the script also pairs trial vectors, the store context census and the known finish-confirm race case. Each whole package uses `go test -count=1` with an explicit 25-minute test timeout and a bounded parent process. The outside script runs the compiled listener mutants after the package pairs. Each measured leg prints `PAIRED <leg> base_red=[...] stage_red=[...] new_red=[...]`. An empty selection, compile failure, unexplained terminal output, missing real-binary sentinel or a new red fails the instrument.

Known timing baselines in the pairs are `host/verifygate TestMissionConfigDefaultFlowIntegration` (row 289), `host/broker TestExecProtectedCheckTimeout/reserve-after-before` and `cmd/ailang-worldd TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` under `-race` (row 265). An isolated rerun uses the matching third-argument leg label, keeps both arms' evidence and runs without a concurrent sweep or commit gate.

Measured premise corrections:

- `cmd/ailang-worldd/preset.go:564` implements `preset init --se-tools`. Its separate grant array is pinned by the preset fixture. Named launch presets write the base in `episode_preset.go:301`; the legacy direct `episode.go:362` mint path does not write that start record. QUICKSTART uses a named launch preset for the diff example.
- The broker records a reason only for `HandlerFailure` at base `host/broker/broker.go:299` and the coordinator attaches it in `host/coordinator/effectful.go:197`. A bare `AilangToolRefusalError` loses its public reason along that path. The candidate wraps the same typed error in a bounded `episode-context-refusal` and tests the MCP reason and durable receipt. This adds one member to the existing closed validator vocabulary. Older readers of a newly written refusal record may reject that member.
- `TestProductionContextRoots` is the store's exact test at `host/store/context_roots_test.go:147`; CMD has `TestSessionRootBudgets` at `cmd/ailang-worldd/session_budget_test.go:9`. The protected-check flake is in `host/broker/exec_protected_record_test.go:544,657`.
- The design's patch argv is the baseline. An exact leaf requires Git's global literal-pathspec handling and a base/index presence check because `--` only ends option parsing. Those additional reads share the same outer context and runner.

## 7. Mechanical application and commit gates

The controller has the patches and frozen tools in `$S`. The executor runs one fence from the clean detached checkout at the parent, or a detached descendant whose net diff contains only these two plan files. The fence verifies `TOOLS.sha256`, rejects patch offsets/fuzz/rejects, applies increments in order and writes cumulative `STATUS`, `DELETED` and `MANIFEST.sha256` under `$HOME/.ailang/state/world-iter479/.snap/M<k>/`. The plan files are excluded from snapshots. Each milestone must print `APPLY_OK M<k>`, `ACCEPT_OK M<k> fast` and `SNAPSHOT_OK M<k>`. The final line must read `FINAL_APPLY_RC 0`.

```bash apply
set -euo pipefail
S="$HOME/.ailang/state/world-iter479/plan-scratch"
if [ "$(/usr/bin/shasum -a 256 "$S/TOOLS.sha256" | cut -d' ' -f1)" != 'a547cb52b21e1def5e16f4ddc4c3cf0a68d94b42cba02d9000caa61a6c6c8d37' ]; then
  printf 'TOOLS manifest digest mismatch\nFINAL_APPLY_RC 2\n'
  exit 2
fi
exec /bin/bash "$S/apply.sh"
```

Run `bash "$S/pre-commit.sh" M<k> <tree>` against that milestone's cumulative tree. The tool uses the checksummed fence copy for archive exports. Its output must contain a positive `COMMIT M<k> PASS count=` and `STAGE_INVENTORY_OK`. Each fence also runs directly with the tree as its first argument. The sprint JSON lists the incremental paths for each commit.

```bash commit-M1
set -euo pipefail
S="$HOME/.ailang/state/world-iter479/plan-scratch"
exec python3 -B "$S/commit-check.py" M1 "${1:-$PWD}"
```

```bash commit-M2
set -euo pipefail
S="$HOME/.ailang/state/world-iter479/plan-scratch"
exec python3 -B "$S/commit-check.py" M2 "${1:-$PWD}"
```

```bash commit-M3
set -euo pipefail
S="$HOME/.ailang/state/world-iter479/plan-scratch"
exec python3 -B "$S/commit-check.py" M3 "${1:-$PWD}"
```

After landing, republish and restart through the existing attended workflow from design §10.
