# Real AILANG binary tests in CI

Iteration 477, planner codex:gpt-6.2-sol, queue row 287 (subsumes row 271). The attended 2026-11-30 queue row is the spec. The detached base is `03be0f57934eeb61cfe1c6c08663c2c0e790e854` (`origin/dev`). The sprint lands the parallel real-binary CI job. The controller checks the job on this merge and tracks the second consecutive green merge for the row’s exit.

## Baseline and row 271 decision

The controller’s pristine run used the three v0.64.1 roles and the five-package command below. `base_realbin.rc` returned 1 at 2026-12-03 05:29:23 UTC. The log birth-to-receipt span was **1,023 s** (17m03s). The package totals were broker 249.857 s, daemon 336.169 s, projection 13.838 s, worldd 408.979 s and pins 0.445 s, summing to 1,009.288 s. The complete authoritative red set is **14 top-level tests** and its 14 failed child rows. The log hash and both name lists are in `baseline.json` in the scratch manifest. No additional top-level baseline red surfaced.

**Yes.** Read-only sessions are intended to see exactly `ailang-read`, `workspace-list` and `workspace-search`. The row 228 design assigns both new tools one recorded `Workspace.Read` effect and keeps read confinement at the policy-tool boundary. Their descriptors use the `Workspace.Read@worktree` access requirement at cost 0 and declare the effect at cost 1. Both projection surfaces call `allowedDescriptors`, which uses the session snapshot and `Request.Allowed`. That method checks descriptor access through `broker.Allows`, including effect, scope, expiry and budget. [Row 228 design §3.1](w-agent-search-and-read-cap.md#31-workspace-search-and-workspace-list) · `design_docs/planned/w-agent-search-and-read-cap.md:103`, `packages/se-tools/transitions.json:839`, `packages/se-tools/transitions.json:928`, `host/projection/mcp.go:74`, `host/projection/projection.go:254`, `host/projection/projection.go:401`, `host/transitionreg/bind.go:132`, `host/broker/decide.go:96`.

## M1 — Restore exact se-tools expectations

**48 changed lines across three files.** Pin the 12 published IDs independently of the manifest in `cmd/ailang-worldd/cliwalk_e2e_test.go`. Sort the changes’ IDs, compare the full slice, and require `PublishSet` success. The CLI wire census still requires 12 and names each tool. The grant set for the live descriptor test gives it 10 of the 12 tools, omitting `ailang-delete` and `workspace-exec` because those effects lack grants. In `host/daemon/setools_descriptor_test.go` assert the exact ten names and keep duplicate rejection and full manifest description/input/output equality. Retain the historical `TestSeToolsDescriptorLiveExactEight` identity for existing selectors. In `host/daemon/setools_e2e_test.go` require the three exact Read-only names from both MCP and the ordered A2A card. The refused MCP write and successful reads still run.

Each table row expands to the listed exact selectors. Mutants edit a private copy of `packages/se-tools/transitions.json` that both real publishers read. **DROP-SEARCH** removes the `workspace-search` transition. **ADD-READ-TOOL** clones it under a new ID `workspace-extra` and publishes 13. **RENAME-SEARCH** replaces its ID at the same cardinality. The daemon mutant copies also set the fixture publisher’s exact setup count to 11 or 13 so the deliberate cardinality reaches the wire assertion. The stage publisher census and all projection expectations stay pinned. Each trial publishes through the real rig. A build error, publication error, skipped row, or unrelated assertion gives no mutation credit.

| Exact row | Mutants | Assertion |
|---|---|---|
| `TestSeToolsDescriptorLiveExactEight` | `DROP-SEARCH`, `ADD-READ-TOOL`, `RENAME-SEARCH` | Live exact count and pinned name membership |
| `TestSeToolsMCPVisibilityFollowsGrants` | `DROP-SEARCH`, `ADD-READ-TOOL` | Exact Read-only MCP names |
| `TestSeToolsA2AEndToEnd` | `DROP-SEARCH`, `ADD-READ-TOOL` | Exact Read-only A2A skill IDs |
| `TestCLIAgainstSeToolsDaemon` | `DROP-SEARCH`, `ADD-READ-TOOL`, `RENAME-SEARCH` | Published IDs equal the twelve names |
| `TestCLINoGenesisIsNoWorldHead` | `DROP-SEARCH` | Same publication assertion before the no-genesis CLI call |
| `TestDemoSeedReadTestCheck` | `DROP-SEARCH` | Same publication assertion before the seeded tool calls |
| `TestDemoSeedRejectsToolReportRefusals/real-refusal-arms` | `DROP-SEARCH` | Same publication assertion before the real refusal arms |
| `TestDemoSeedProofStage/{success,missing,directory,short,long,safe-refusal,lost-response-after-commit}` | One `DROP-SEARCH` per listed child | Same publication assertion before each S4 scenario |
| `TestDemoSeedApprovalPacket/{single-approval,no-human-budget,extra-effect-refused}` | One `DROP-SEARCH` per listed child | Same publication assertion before each S5 scenario |
| `TestDemoSeedWhyNamedLinks/real-stack` | `DROP-SEARCH` | Same publication assertion before the real why chain |
| `TestDemoSeedManifestReferences/real-stack` | `DROP-SEARCH` | Same publication assertion before reading the real manifest |
| `TestDemoSeedEndToEnd` | `DROP-SEARCH` | Same publication assertion before the full seed |
| `TestDemoSeedRosterKindMismatchRefuses/real-store` | `DROP-SEARCH` | Same publication assertion before the real roster check |
| `TestMarketingStillRoutes` | `DROP-SEARCH` | Same publication assertion before marketing route checks |

The mutated Go test fails at `live exact census:`, `Read-only tools/list =`, `Read-only skills =` or `PublishSet IDs:` as applicable. The complete ID appends the exact selector name to the mutant family. All 28 M1 variants are **PENDING-OUTSIDE**.

## M2 — Keep scanner traffic out of request witnesses

**309 changed lines across 14 files.** Audit listener sites in all five packages. The broker and daemon mocks cover publishing, reconciliation, benchmark Net, the two real Net listeners, and MCP timing/completion witnesses. The CLI mocks cover demo A2A, episode report, CLI/quickstart commits, MCP list/head and approve decision routes. `mock-sites.txt` lists the original 81 TCP/HTTP listener construction sites. The audit followed handler and mux values to the recorder. Projection fixtures use response recorders in-process. Pins has no HTTP listener fixture. Real daemon proxies that tally particular routed operations, such as the S4/S5 demo and browser observers, scope their observations to those routes. The controller’s baseline log also recorded `close of closed channel` in the late-body MCP listener. That listener closed its one-shot completion channel for any incoming route.

A shared `host/testhttp` helper sends `GET /` with `User-Agent: SunholoHome/1.0`, waits for the response and requires 404 and the same count before and after. The method/path or request header is checked before logging, timing or closing a witness. Bucket requests use the production reconciler’s `Accept: application/json` (`host/broker/registry_reconcile.go:489`). This retains wrong-method observability on identified client requests. The existing recovery positive control sends the same header and still proves the bucket witness increments. The second Net listener uses a distinct redirect path, retaining a positive control for a followed GET and the zero-request assertion for the blocked hop.

| Counting mock and exact row | Named mutant | What fires |
|---|---|---|
| Validator, `TestPublisherErrorRedactsTheSecretAndKeepsTheMarker` | `COUNT-ALL-VALIDATOR` | GET changes request count. Redaction marker and exactly one credential-bearing POST remain pinned. |
| Bucket, `TestBoundedAbsenceResolvesNotPublishedWithoutAPost` | `COUNT-ALL-BUCKET` | GET changes request count. Control/target counts remain exact. |
| Bucket positive arm, `TestRecoveryReportsTheIndeterminatePublishWithoutDispatchingAnyHandler` | `BUCKET-POSITIVE-NO-ACCEPT` | The explicit control fails to add one bucket request. |
| Net named listener, `TestNetMocksIgnoreScanner/named-listener` | `COUNT-ALL-NAMED-NET` | GET changes the named listener’s count. |
| Net second listener, `TestNetMocksIgnoreScanner/second-listener` | `COUNT-ALL-SECOND-NET` | GET changes the second listener’s count. |
| Net positive arm, `TestAilangRunCapsOnTheToolBinary` | `DROP-REDIRECT-WITNESS` | A GET at the redirect destination fails its status and recorded-route control. |
| Benchmark server, `TestSeToolsRunBenchmarkTasksEndToEnd` | `COUNT-ALL-BENCH` | GET changes request count. Exactly one task POST remains required. |
| MCP timing wrapper, `TestMCPPostBudgetProductionConstants/{single,batch}` | `WRITE-WITNESS-ON-SCAN-SINGLE`, `WRITE-WITNESS-ON-SCAN-BATCH` | GET enters the timing recorder before the program runs. |
| MCP late body, `TestMCPLateBodySocketResidual` | `CLOSE-DONE-ON-SCAN` | GET advances the completion witness before the program runs. |
| A2A fake, `TestDemoSeedApprovalControls/approval-refusal-stops` | `COUNT-ALL-DEMO-A2A` | GET increments the dispatch count, still exactly one for the deliberate refusal. |
| Episode report fake, `TestEpisodeReportJSONAndTableLoopback` | `COUNT-ALL-REPORT` | GET increments the recorded paths. Existing report and unknown-episode results still bind. |
| Commit-token recorder, `TestTokenNeverPrinted` | `COUNT-ALL-CLI-COMMITS` | GET changes the count. Both existing commit auth arms retain their exact counts. |
| MCP fake, `TestToolsList` | `CATCH-ALL-MCP-HEAD` | GET enters the head recorder. The original CLI list still checks its RPC query and response. |
| Quickstart commit recorder, `TestQuickstartSection9FlagsMatchTheCLI` | `COUNT-ALL-QUICKSTART-COMMITS` | GET changes the count. Exact request wire and one commit remain required. |
| Approve mux, `TestApproveDecideFlagRules` | `CATCH-ALL-DECIDE-GET` | GET advances the decision fetch count. The existing refusal cases still require zero fetches. |
| Probe request, `TestScannerProbe/request` | `SCANNER-WRONG-AGENT` | The transport sees the wrong User-Agent. |
| Probe count, `TestScannerProbe/count` | `SCANNER-IGNORE-COUNT` | An unexpected increment is accepted. |
| Probe status, `TestScannerProbe/status` | `SCANNER-IGNORE-404` | A non-404 response is accepted. |

All 16 M2 listener variants are **PENDING-OUTSIDE**. The three in-process transport variants run in the sandbox. The new fixtures are `host/testhttp/scanner.go` and `host/testhttp/scanner_test.go`. `git check-ignore` found no applicable pattern for these files or the two planning artifacts. **No `git add -f` entries.** Include both fixture files in the M2 commit.

## M3 — Make skipped real-binary tests fail CI

**112 changed lines across five files.** Add `go-real-binary` in `.github/workflows/ci.yml` on `ubuntu-24.04`, parallel to `go-verify`. Reference the floor installer’s existing run block by YAML anchor. It still checks the downloaded checksum, the manifest tarball and binary digests, and the executable version. The extra `GITHUB_ENV` value supplies the verified path to all three roles. Create distinct state and cache directories under `RUNNER_TEMP`. Run the five packages serially with the 40m Go test timeout and `-v` for evidence. Reuse `go-verify`’s existing checksum-verified Z3 installer as well. The demo proof producer needs it to discharge the real contracts (`cmd/ailang-worldd/demo_proof_test.go:189`). A subsequent step requires 34 exact PASS lines and rejects SKIP for those names from the same run. The list includes all 14 M1 top-level tests and all 14 affected child rows, tool/interpreter checks, broker real-tool confinement and Net tests, the daemon benchmark, and the real REST proof round trip. The child checks ensure that a passing parent with a skipped real arm is red. GitHub supports YAML anchor reuse in a workflow. [GitHub Actions changelog](https://github.blog/changelog/2025-09-18-actions-yaml-anchors-and-non-public-workflow-templates/)

Set the CI job ceiling to **40 minutes** using `ceil(2 × 1023 s / 60) + 5 = 40`. Doubling budgets for Linux throughput and the real CLI/demo work reached after M1. The five extra minutes cover checkout, Go setup, and tool installation. This keeps the original Go timeout and satisfies rule 3m’s 1.5× observed package floor. The stage must demonstrate the run and its 34 PASS markers on Ubuntu before counting the merge.

`TestMarketingChromeSixShots` skips at `cmd/ailang-worldd/marketing_chrome_test.go:52` when `WORLD_CHROME` is empty, as configured for this job. The browser driver has the same opt-in at `cmd/ailang-worldd/passkey_page_driver_test.go:74`. Chrome-less `TestMarketingStillRoutes` is independently required by name. Darwin-only PTY and browser confinement files are excluded on Linux by `cmd/ailang-worldd/launch_tty_darwin_test.go:1` and the `_darwin_test.go` suffix. Real SRT is separately exercised by `go-verify`. Its conditional fixture names the missing SRT node modules at `host/daemon/exec_startup_test.go:59`. The job keeps those optional integrations separate from its mandatory real AILANG sentinels. Both host/pins CI install and release-inventory assertions still run. Update the exact four-job census and per-job Go pin roster in `host/verifygate/toolchain_pin_gate_test.go` and `mission_config_gate_test.go`. The pinned-Z3 guard in `ail_binary_gate_test.go` requires the existing three literal installer definitions plus the new job’s reference to the shared installer.

| Exact workflow control | Named mutants | What fires |
|---|---|---|
| `ci pass`, installer reuse and export | `CI-LOCAL-INSTALL`, `CI-NO-PIN-EXPORT` | The job consumes the original checksum-verified floor installer and its exported path. |
| `ci pass`, job timeout | `CI-WRONG-BOUND` | Job metadata agrees with the measured ceiling for the parallel Ubuntu job. |
| `ci pass`, solver reuse | `CI-LOCAL-SOLVER` | The resolved Z3 installer matches the original checksum-verified installer. |
| `TestGoToolchainPinsAgreeAndMatchJobList` | `CI-MISNAMED-REALBIN`, `CI-NO-REALBIN-GO-PIN` | Job roster, per-job Go pin and matched whole-file pin census are exact. |
| `TestActiveWiringHasNoDriverConsumers` | `CI-UNEXPECTED-JOB` | The active workflow has exactly four jobs. |
| `TestZ3PinDeclaredOnceAndInstalledInBothJobs` | `CI-NO-SOLVER-ALIAS` | The live proof job uses the shared solver step. |
| `ci pass`, full command and runtime wiring | `CI-NO-TOOL-ROLE`, `CI-SHARED-CACHE`, `CI-MISSING-PACKAGE` | The offline Go driver checks argv, all three pin paths and two private directories. |
| `ci failing` | `CI-MASK-TEST-FAIL` | Fake Go returns 37 even with PASS-shaped output. The suite step must preserve 37. |
| `ci absent` | `CI-ACCEPT-MISSING-SENTINEL` | Go returns 0 with one required sentinel missing. The evidence step must fail. |
| `ci duplicate` | `CI-ACCEPT-DUPLICATE-SKIP` | Go returns 0 with both PASS and SKIP for the same sentinel. The evidence step must fail. |

## Acceptance and controller execution

Use `S="$HOME/.ailang/state/world-iter477/plan-scratch"` in the snippets below. All Bash fences are run with `/bin/bash`. Each acceptance and mutant invocation resolves the pin as `$HOME/.pinned-ailang/v0.64.1/ailang` before using a private HOME. It passes the pin as `AILANG_BIN`, `WORLD_PKG_AILANG_BIN` and `WORLD_TOOL_AILANG_BIN`. Keep `GOPATH` and `GOMODCACHE` pointed at the real `~/go`, the build cache in scratch, and HOME, TMPDIR, AILANG state and AILANG cache private under iteration 477. Run controller legs sequentially. An observed sandbox denial is **UNINFORMATIVE UNDER SANDBOX**.

| Gate | Command and evidence |
|---|---|
| Whole real-binary suite, plain | `go test -timeout 40m -count=1 -p 1 ./host/broker ./host/daemon ./host/projection ./cmd/ailang-worldd ./host/pins`. **PENDING-OUTSIDE**. Stage requires zero reds across the five packages. |
| Repo guards | `go test -count=1 ./host/verifygate/ -timeout 20m -json` and `go test -count=1 -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/ -timeout 10m -json`. **PENDING-OUTSIDE**. Go JSON retains named results. |
| Fast paired legs | `/bin/bash "$S/fast.sh" M3` runs `go build ./... && go test -run '^$' ./...`, `go vet ./host/broker ./host/daemon ./cmd/ailang-worldd ./host/verifygate ./host/testhttp` (base selects its four existing packages), pinned `./scripts/verify_ail.sh`, and the pins inventory control. |
| Named Go mutations | `/bin/bash "$S/named-mutants.sh" M1 outside` and `/bin/bash "$S/named-mutants.sh" M2 outside`. **PENDING-OUTSIDE**. The driver requires an exact PASS in the unmutated stage and the intended failure in the mutated copy. |
| Rehearsable mutations | `/bin/bash "$S/named-mutants.sh" M2 fast`, `/bin/bash "$S/named-mutants.sh" M3 fast`, and `/bin/bash "$S/named-mutants.sh" M3 ci`. The workflow controls parse actual YAML and drive the resolved installer, suite and proof steps with isolated offline executables. |
| Merge | Record each required CI job status and its 34 real-binary PASS markers against the merge SHA. The controller records the next consecutive green merge for row 287. |

Run `/bin/bash "$S/outside.sh" M3` before the executor. It runs both arms of the three outside acceptance commands and records `PAIRED <leg> base_red=[...] stage_red=[...] new_red=[...]`, with base-only and shared reds. Base-only and shared reds keep the paired exit zero. A new named red or instrument failure sets the exit nonzero after all legs are attempted. Use `/bin/bash "$S/outside.sh" zero-realbin "$GATE_LOG_ROOT"` with the printed `PAIRED_LOG_ROOT` to enforce the separate zero-stage-red requirement. Run both outside mutant commands on the compiled stages before starting the executor. Preserve their ledgers.

`hunk-mutants.json` indexes each compiled diff hunk to its named row IDs. The runner saves `mutants.ledger` under its printed output directory. Reports distinguish `KILLED`, `SURVIVED` and instrument errors. Review both the result and the exact assertion before calling an outside row verified.

The archive inventory shim supplies the tracked base list and staged fixture additions only for `git -C <archive> ls-files -z` in the pins-capable legs. Other Git invocations execute system Git. A missing tracked inventory is an instrument error. Known load-sensitive rows are `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` under race load and `TestMissionConfigDefaultFlowIntegration`’s 10 s fixture (row 289). Record appearances and attribute new-stage-only failures with an idle rerun. Missing package terminals, Go timeouts and unclassified process failures are instrument errors. Run the literal five-package command in a real checkout for the merge job, which gets actual Git metadata.

## Executor and cumulative snapshots

The hashed compiled artifacts are under `$S`. Verify `TOOLS.sha256` first using the checksum below. The following patches are incremental. The stage directories and .snap STATUS files are cumulative.

| Increment | SHA-256 |
|---|---|
| `M1.patch` | `215e5cf369f3cf63d52d9e0a320bc85723a1287d7d100968c20bb2eff033816f` |
| `M2.patch` | `56338e884403f1c0bae2ab932cf340eb3a8209233f1eeed7bdae6a40007333d9` |
| `M3.patch` | `bf0e2ef67cd534a4b0520b278da14862cc75288c99ce4300fe4a76c9469e9611` |
| `TOOLS.sha256` | `8f5464c05cc5f276d0b73da0bf6091ce6b4c6a18b36e8248c99af14550f4cdfe` |

In the assigned detached worktree with the plan and its JSON present, extract the Bash apply fence and run it.

```bash
#!/bin/bash
set -euo pipefail
S="$HOME/.ailang/state/world-iter477/plan-scratch"
P="$PWD/design_docs/planned/w-real-binary-tests-in-ci-sprint-plan.md"
/bin/bash "$S/extract.sh" "$P" 'bash apply' "$S/executor-apply.sh"
/bin/bash "$S/executor-apply.sh"
```

 The apply script checks the exact base SHA and detached state, then applies each checked patch with `/usr/bin/patch -p1 -E`. Reject offsets, fuzz and rejects. Verify stage bytes and modes, execute the corresponding nonempty commit fence, and require its positive PASS count. The executor writes `$HOME/.ailang/state/world-iter477/.snap/M1`, `M2`, `M3` with `STATUS` lines of the form `<status> <path>`, `DELETED` and `MANIFEST.sha256`. Restore each snapshot into a pristine archive and verify `diff -r` with the reference stage.

The controller owns commits. For each commit boundary restore the desired milestone, require the relevant outside evidence and run `/bin/bash "$S/pre-commit.sh" M1 "$WT"` with the appropriate milestone. `changed-M1`, `changed-M2`, and `changed-M3` list the cumulative inventories. Use the incremental file lists in the JSON when staging each commit, including the two new M2 fixtures. The plan and JSON follow the controller’s plan commit boundary.

### Rehearsal

macOS Bash 3.2 extracted the apply and commit fences. Incremental patch rc values were M1 0, M2 0 and M3 0. Each cumulative restored tree matched the independent staged reference with `diff -r` rc 0. STATUS and manifest counts were 3, 17 and 21. The three commit fences printed PASS counts 2, 4 and 15 with three extracted lines each. The empty-fence control returned rc 1.

The final paired fast run passed the compile fence, touched-package vet, pinned AILANG gate and tracked pins inventory on both arms. The Ubuntu workflow passed actionlint and the seven Go packages cross-compiled for linux/amd64. The offline workflow controls measured the 34-marker positive arm, the missing and skipped arms, the contradictory PASS/SKIP arm, and the original nonzero Go exit. The paired-gate controls continued after base-only and shared reds and rejected new-red and instrument arms. Local receipts record 17 named kills and zero survivors. Forty-four real-listener mutation variants and the outside acceptance commands remain **PENDING-OUTSIDE**.

Receipts are `apply-final.log`, `paired-fast-final.log`, `linux-compile.log`, `gate-selfcheck.log`, `mutants-fast.log`, `mutants-verifygate.log` and `mutants-ci.log` in `$S`. The first compile attempt used the shared Go build cache. The final gates and rehearsal use the iteration-local copy.

## Appendix T — Bash fences

```bash apply
#!/bin/bash
set -euo pipefail
S="$HOME/.ailang/state/world-iter477/plan-scratch"
test "$(shasum -a 256 "$S/TOOLS.sha256" | cut -d' ' -f1)" = '8f5464c05cc5f276d0b73da0bf6091ce6b4c6a18b36e8248c99af14550f4cdfe'
exec /bin/bash "$S/apply.sh"
```

```bash commit-M1
#!/bin/bash
set -euo pipefail
exec python3 -B "$2/commit-check.py" M1 "$1"
```

```bash commit-M2
#!/bin/bash
set -euo pipefail
exec python3 -B "$2/commit-check.py" M2 "$1"
```

```bash commit-M3
#!/bin/bash
set -euo pipefail
exec python3 -B "$2/commit-check.py" M3 "$1"
```
