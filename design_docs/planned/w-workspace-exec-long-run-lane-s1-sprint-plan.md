# Row 145 S1 sprint plan — Workspace.ExecLong

**PLAN_STATUS: FINAL · Outcome A · iteration 482**

[Design r3](w-workspace-exec-long-run-lane.md) records both 2/2 BLOCKED rounds and the two reviewer-authored fixes applied under the ratified narrow-refinement carve-out. The exact parent is `2d9ee18dad3f8fd09c2ec8a4dc5b758a6cd537cf`. Planner and executor use `codex:gpt-6.2-sol`. Scratch is `$HOME/.ailang/state/world-iter482/plan-scratch` (`$S`).

## 1. Outcome and staged changes

S1 makes the #783 manager durable, gates the launched program on durable process identity, isolates snapshot Git probes and wires the daemon effect. S2 owns the transition, descriptor, grant, documentation and real-srt releases. M6 remeasurement is attended. Outcome B requires a measured bottom cut. Every S1 design milestone is included.

| Stage | Design | Increment | Cumulative patch / Git numstat | Fast / commit PASS counts |
|---|---|---|---|---|
| M1 | S1-M1 | Copy and digest cancellation, pre-spawn guard and terminal retention · +91/−9 | 3 files · +91/−9 (100) / Git +91/−9 | 36 / 24 |
| M1b | S1-M1b | Private Git directory and scoped host probes · +139/−13 | 7 files · +230/−22 (252) / Git +230/−22 | 81 / 24 |
| M1b-a | S1-M1b | Linked worktree isolation and fence witnesses · +201/−0 | 8 files · +431/−22 (453) / Git +431/−22 | 89 / 28 |
| M1b-b | S1-M1b | Missing index, staging skew and unborn HEAD witnesses · +58/−0 | 8 files · +489/−22 (511) / Git +489/−22 | 95 / 31 |
| M2 | S1-M2 | Run record codec and durable publication primitive · +162/−0 | 10 files · +651/−22 (673) / Git +651/−22 | 97 / 32 |
| M2b | S1-M2b | Publish lifecycle and launch gate atomically · +112/−19 | 11 files · +754/−32 (786) / Git +754/−32 | 111 / 32 |
| M2b-a | S1-M2b | Stdin, ready-gate and cancellation witnesses · +138/−0 | 13 files · +892/−32 (924) / Git +892/−32 | 118 / 35 |
| M2b-b | S1-M2b | Publication order, refusal cleanup and deadline witnesses · +156/−0 | 14 files · +1048/−32 (1080) / Git +1048/−32 | 130 / 41 |
| M3 | S1-M3 | Per-state recovery, path confinement and registry collect · +230/−8 | 15 files · +1278/−40 (1318) / Git +1277/−39 | 130 / 41 |
| M3-a | S1-M3 | Recovery, retention and ownership witnesses · +185/−0 | 16 files · +1463/−40 (1503) / Git +1462/−39 | 142 / 47 |
| M3-b | S1-M3 | Re-executed crash fixture · +226/−0 | 17 files · +1689/−40 (1729) / Git +1688/−39 | 142 / 47 |
| M3-c | S1-M3 | Four fail-loud SIGKILL and launch-gate witnesses · +64/−0 | 18 files · +1753/−40 (1793) / Git +1752/−39 | 150 / 51 |
| M4 | S1-M4 | Strict daemon effect handler and crossed-cost dispatch · +225/−0 | 20 files · +1978/−40 (2018) / Git +1977/−39 | 152 / 52 |
| M4-a | S1-M4 | Strict payload and misrouting refusal witnesses · +48/−0 | 20 files · +2026/−40 (2066) / Git +2025/−39 | 157 / 55 |
| M5 | S1-M5 | Daemon binding, startup and shutdown, and serve flags · +123/−29 | 26 files · +2149/−69 (2218) / Git +2148/−68 | 176 / 59 |
| M5-a | S1-M5 | Daemon lifecycle witnesses and why projection · +160/−3 | 29 files · +2309/−72 (2381) / Git +2308/−71 | 204 / 63 |

The compiled cumulative diff changes **2,381 lines**, including 962 production and 1,419 test lines, 131 over the r2 estimate of 2,250. Production is 138 lines below the r2 production estimate. Tests are 269 lines above the r2 test estimate and include the r3 index cases and crossed-cost arms, process re-exec fixtures, and independent recovery and fence witnesses. The patch cap is applied per physical stage. Independent Git numstat gives +2,308/−71. Git aligns one repeated line differently in M3.

- M1 threads the caller context through chunked copy and digest reads, checks cancellation before spawn, and uses an explicit clock input for the 24-hour hot-map sweep.
- M1b scopes the broker Git environment while preserving its exact short-lane argv and environment. The private gitdir lives under `exec-runs/<episode>`. It reads objects and config through `commondir`, pins private HEAD to the pre-clone commit and uses `read-tree` for the index. The unborn private HEAD is symbolic and starts without an index. The child retains the existing rendered fence.
- M2 adds the record codec and a single temp-file, file-sync, rename, directory-sync writer. M2b uses it for intent before artifacts, gated identity and running before release, and terminal results after the probes and cleanup. The daemon owns the sole writer and sends exactly `go\n`. The two pause events ride with the caller context. A cancelled or failed Start kills and reaps its child and clears the reservation and staged paths.
- M3 opens the persisted index at startup, uses the recorded PID birth before signalling, bounds group emptiness waits, confines artifact paths and reports malformed or out-of-bound rows. It indexes terminal records for post-restart collect and removes expired records and torn temps. Expired in-memory entries can still be collected from disk until the restart sweep.
- M4 binds only `Workspace.ExecLong@worktree` and admits `(start,1)` and `(collect,0)` before calling the manager. The two payload objects have exact keys, strict JSON scalar types and no duplicate keys or trailing object.
- M5 forwards the two serve flags through startup, recovers before the daemon serves and shuts down the one manager from both lifecycle methods. Why unwraps a terminal collect to show its delta and protected proof. The internal daemon effect registry grows from ten to eleven.

## 2. Acceptance and named mutations

Tests use the fake stack and stub node. Git fixtures use temporary repos and an explicit `Fixture <fixture@invalid>` identity. Refusal arms check their error class and reservation, artifact, process or call-count state as applicable. The clone-deadline witness cancels with a deadline cause so it needs no elapsed-time assumption. Crash tests require a live owned helper and independently check SIGKILL, exit or orphan survival before recovery. Cleanup is bounded and checks process birth before signalling a fixture group.

| Design criterion | Witnesses and named mutant numbers |
|---|---|
| S1-AC1 | Deadline/cancellation before spawn and release (01–02, 22–24). |
| S1-AC2 | Intent and artifacts, gating and publication order, exact state, sync, modes, PID birth and write failures (17–21, 25–32). |
| S1-AC3(a), (b), (c) | Post-release orphan, intent EOF, and gated birth-match crash recovery (43–47). |
| S1-AC4 | Reused and dead PIDs are never signalled (35–36). |
| S1-AC5 | Durable terminal and abandoned writes, full restart collect and retention (03, 33–34, 40, 42). |
| S1-AC6 | Foreign collects from both hot and persisted state preserve record bytes and return wrong-episode (41). |
| S1-AC7 | Flag validation and forwarding, missing-profile refusal, daemon binding, recovery and both teardown methods (59–64). |
| S1-AC8 | Exact catalogue, grants, enumerations and CI sentinels, plus the pristine and altered census controls (66). |
| S1-AC9 | Linked worktree fingerprint, delta and protected proof; fence and cleanup; absent index, staging skew and unborn HEAD (04–16). |
| S1-AC10 | Existing gate stdin behavior and sole-writer SIGKILL case, including live sibling and exact exit 125 (19–21, 48–49). |

The mutation ledger records the changed source location, one-match edit, compile result, pristine result, named failing assertion and log. `$S/mutation-anchor-audit.log` confirms all 65 product edits intersect an added or changed Git hunk. Failed edit or compile instrumentation is distinct from survival and from a sandbox denial.

| Stage | Named mutant | Exact test | Local verdict |
|---|---|---|---|
| M1 | `01-copy-ctx` | `TestExecLongCopyFallbackHonoursCtx` | KILLED |
| M1 | `02-digest-ctx` | `TestExecLongCopyFallbackHonoursCtx` | KILLED |
| M1 | `03-prune` | `TestExecLongTerminalRunsArePruned` | KILLED |
| M1b-a | `04-follow-linked-pointer` | `TestExecLongLinkedWorktreeConcurrentLiveCommit` | KILLED |
| M1b-a | `05-index-only` | `TestExecLongLinkedWorktreeConcurrentLiveCommit` | KILLED |
| M1b-a | `06-optional-locks` | `TestExecLongLinkedWorktreeConcurrentLiveCommit` | KILLED |
| M1b-a | `07-gitdir-writable` | `TestExecLongSnapshotGitdirOutsideFence` | KILLED |
| M1b-a | `08-gitdir-leak` | `TestExecLongSnapshotGitdirOutsideFence` | KILLED |
| M1b-a | `09-gitdir-terminal-leak` | `TestExecLongSnapshotGitdirOutsideFence` | KILLED |
| M1b-a | `10-gitdir-no-common` | `TestExecLongSnapshotProbeHonoursRepoFilters` | KILLED |
| M1b-a | `11-plain-private` | `TestExecLongPlainRepoSnapshotUnchanged` | KILLED |
| M1b-b | `12-missing-live-index` | `TestExecLongPrivateIndexMissingLiveIndex` | KILLED |
| M1b-b | `13-index-skew` | `TestExecLongPrivateIndexStagingSkew` | KILLED |
| M1b-b | `14-capture-after-clone` | `TestExecLongPrivateIndexStagingSkew` | KILLED |
| M1b-b | `15-unborn-refused` | `TestExecLongPrivateGitdirUnbornHead` | KILLED |
| M1b-b | `16-unborn-read-tree` | `TestExecLongPrivateGitdirUnbornHead` | KILLED |
| M2 | `17-drop-file-sync` | `TestExecLongDurableWriteSyncs` | KILLED |
| M2 | `18-drop-dir-sync` | `TestExecLongDurableWriteSyncs` | KILLED |
| M2b-a | `19-stdin-unwired` | `TestExecLongGateHoldsUntilRelease` | KILLED |
| M2b-a | `20-profile-bypasses-gate` | `TestExecLongGateHoldsUntilRelease` | KILLED |
| M2b-a | `21-release-before-running` | `TestExecLongGateHoldsUntilRelease` | KILLED |
| M2b-a | `22-cancel-after-spawn` | `TestExecLongStartDeadlineKillsGatedChild` | KILLED |
| M2b-b | `23-pre-spawn-ctx` | `TestExecLongStartChecksCtxImmediatelyBeforeSpawn` | KILLED |
| M2b-b | `24-digest-refusal-class` | `TestExecLongStartRefusesAfterDeadline` | KILLED |
| M2b-b | `25-intent-after-mkdir` | `TestExecLongIntentBeforeArtifacts` | KILLED |
| M2b-b | `26-intent-path-omitted` | `TestExecLongIntentBeforeArtifacts` | KILLED |
| M2b-b | `27-missing-gated-birth` | `TestExecLongRegistryGatedRecord` | KILLED |
| M2b-b | `28-record-mode` | `TestExecLongRegistryGatedRecord` | KILLED |
| M2b-b | `29-skip-gated-state` | `TestExecLongRegistryGatedRecord` | KILLED |
| M2b-b | `30-drop-intent-write-error` | `TestExecLongRegistryWriteFailureKillsRun/intent` | KILLED |
| M2b-b | `31-drop-gated-write-error` | `TestExecLongRegistryWriteFailureKillsRun/gated` | KILLED |
| M2b-b | `32-drop-running-write-error` | `TestExecLongRegistryWriteFailureKillsRun/running` | KILLED |
| M2b-b | `33-drop-terminal-write` | `TestExecLongRegistryTerminalRewrite` | KILLED |
| M2b-b | `34-shutdown-memory-only` | `TestExecLongShutdownPersistsAbandoned` | KILLED |
| M3-a | `35-pid-reuse` | `TestExecLongRecoverPIDReuseGuard` | KILLED |
| M3-a | `36-dead-pid-signal` | `TestExecLongRecoverDeadPID` | KILLED |
| M3-a | `37-outside-path-delete` | `TestExecLongRecoverRefusesOutsideStatePaths` | KILLED |
| M3-a | `38-keep-temp-registry` | `TestExecLongRecoverRemovesTempFiles` | KILLED |
| M3-a | `39-stop-on-malformed` | `TestExecLongRecoverMalformedEntry` | KILLED |
| M3-a | `40-memory-only-collect` | `TestExecLongCollectFromRegistryAfterRestart` | KILLED |
| M3-a | `41-registry-owner-bypass` | `TestExecLongCollectFromRegistryAfterRestart` | KILLED |
| M3-a | `42-keep-expired-record` | `TestExecLongCollectFromRegistryAfterRestart` | KILLED |
| M3-c | `43-fail-to-signal-orphan` | `TestExecLongRecoverAfterKill9` | KILLED |
| M3-c | `44-leak-recovered-snapshot` | `TestExecLongRecoverAfterKill9` | KILLED |
| M3-c | `45-ignore-intent-on-recover` | `TestExecLongCrashBeforePublicationNeverRuns` | KILLED |
| M3-c | `46-publish-identity-after-release` | `TestExecLongCrashBeforePublicationNeverRuns` | KILLED |
| M3-c | `47-gated-restart-reason` | `TestExecLongCrashWhileGatedNeverRuns` | KILLED |
| M3-c | `48-extra-writer` | `TestExecLongLaunchGateSoleWriter` | KILLED |
| M3-c | `49-pipe-no-close-on-exec` | `TestExecLongLaunchGateSoleWriter` | KILLED |
| M4 | `50-free-start` | `TestExecLongHandlerDispatch/free-start` | KILLED |
| M4 | `51-paid-collect` | `TestExecLongHandlerDispatch/paid-collect` | KILLED |
| M4 | `52-swap-dispatch` | `TestExecLongHandlerDispatch/start` | KILLED |
| M4-a | `53-unknown-collect-key` | `TestExecLongHandlerRefusesUnknownKeysAndOps` | KILLED |
| M4-a | `54-duplicate-keys` | `TestExecLongHandlerRefusesUnknownKeysAndOps` | KILLED |
| M4-a | `55-op-not-closed` | `TestExecLongHandlerRefusesUnknownKeysAndOps` | KILLED |
| M4-a | `56-wait-upper-cap` | `TestExecLongHandlerRefusesUnknownKeysAndOps` | KILLED |
| M4-a | `57-effect-scope-admission` | `TestExecLongHandlerMisroutedEffect` | KILLED |
| M4-a | `58-manager-refusal-wire` | `TestExecLongHandlerRefusalWire` | KILLED |
| M5 | `59-flag-values` | `TestServeExecLongFlags` | KILLED |
| M5-a | `60-drop-startup-caps` | `TestDaemonExecLongFlagsRequireProfile` | KILLED |
| M5-a | `61-effect-binding` | `TestDaemonBindsExecLongAndShutsItDown/shutdown` | KILLED |
| M5-a | `62-no-manager-shutdown` | `TestDaemonBindsExecLongAndShutsItDown/shutdown` | KILLED |
| M5-a | `63-no-manager-close` | `TestDaemonBindsExecLongAndShutsItDown/close` | KILLED |
| M5-a | `64-no-startup-recover` | `TestDaemonRecoversExecLongAtStartup` | KILLED |
| M5-a | `65-why-short-only` | `TestWhyMarksExecLongResult` | KILLED |
| M5-a | `66-census-byte-drift` | `census.sh` against altered fixture | KILLED |

Local mutation total is **66 killed**, including the static census firing control. Compiled sandbox-pending IDs are zero. The controller repeats the seven crash mutations in its outside lane. See `$S/mutants.ledger`, `$S/named-mutant-ids.txt` and `$S/named-mutants.json`.

## 3. Census and existing tests

Grep scanned all twelve default names and all seventeen published names, including their `world_*` spellings. `$S/census.sh` compares the exact matched line bytes and separately compares all 48 canonical files and manifests. The searches found 677 default lines, 780 published lines and 113 indirect census lines. The expected published positive is the single `workspace-list` ID. The fabricated `world_iter482_fabricated_census_control` is MISSING. A deliberately drifted default fixture gives `CENSUS_MOVED`.

```bash
grep -rInE 'ailang-check|ailang-cli|ailang-delete|ailang-edit|ailang-read|ailang-run|ailang-write|builtins-search|examples-search|workspace-exec|workspace-list|workspace-search|skill-list|skill-read|episode-status|workspace-diff|world-history' cmd host packages/se-tools scripts .github/workflows docs
bash "$S/census.sh" "$S/st-M5-a"
grep -nE 'TestExec(SrtWorktreeDelta|SrtIndexWriteRefused|Long)|TestSeToolsDescriptorLiveExactEight|TestWorldHistoryMCP' .github/workflows/ci.yml
```

No published, default or grant census site moved. Key locations are `host/daemon/setools_e2e_test.go:51`, `cmd/ailang-worldd/cliwalk_e2e_test.go:36`, `host/coordinator/setools_package_test.go:262`, `cmd/world-publish/setools_manifest_test.go:60`, `scripts/verify_ail.sh:907` and `docs/QUICKSTART.md:672`. `$S/census-sites.txt` and the three full grep inventories preserve file and line evidence. The CI real-srt and real-binary sentinel lists are byte-exact to the parent.

| Modified existing test | Why it changed |
|---|---|
| `host/broker/exec_long_test.go / TestExecLongFallbackCopyAndOutputCapture` | Pass the same caller context into the copy fixture. All old assertions stay. |
| `host/daemon/workspace_test.go / TestWorkspaceRegistryRefusesEpisodesOutsideTheGrammarAndRoot`, shared `wantWorkspaceEffects` | Exact internal registry includes the newly bound eleventh effect. Existing refused-episode and cache assertions stay. |
| `host/daemon/workspace_layout_test.go / requireOnlyExec`, `TestWorkspacePackageCacheCoversLock` and `TestWorkspacePackageCacheLockFIFOIsRefusedPromptly` | Expect precisely both exec effects under AILANG construction refusal. The previous workspace execution, failure and time-bound assertions stay. |
| `cmd/ailang-worldd/quickstart_exec_test.go` | Appends `TestServeExecLongFlags`. All pre-existing tests and flag lists stay byte-identical. |

`$S/stem-list.txt` names matching exact and prefix stems per cumulative touched file. `TestExecLongFabricatedStemControl482` is MISSING in the inventory and the Go test-list results. `TestMain` is identified as the harness entry point. The final stage discovers 114 broker, 66 daemon, 10 CLI and 7 why selected stem tests. Exact unedited tool census, plan-law and context-root tests are wired into the local and paired outside gates.

## 4. Verification evidence and premise corrections

- Go test compilation, native vet, Linux/amd64 vet and gofmt pass for every compiled increment. The final tree also passes `go build ./...`, both context-root tests, the frozen projection deadline test, all six law-ratchet tests and 48 unedited short-lane Git and protected-path cases. The final stub crash slice passes all four cases under `-race -count=3` (12 passes).
- AILANG v0.64.1 prompt was loaded first. The pinned `verify_ail.sh` passed 16 world proof identities, 42 named world tests, 911 named se-tools tests and all nine world-package steps. S1 changes zero `.ail` or `world/` lines. No production subprocess site, context root or test-hook field is added.
- §4.4 step 3 puts base capture after the initial intent. A13 step 4 needs that capture in the same intent. Start captures the base using read-only Git before publishing intent, then creates artifacts. This keeps both the complete initial record and the pre-clone base without an extra registry write.
- S1-AC3(c) and the §6.1 test row put the before-release pause after the running write and expect the gated reason. The A12 persisted-state table distinguishes those states. The gated test pauses before the running write, verifies a live birth match and checks the before-launch reason. The sole-writer test pauses before release with running durable, verifies exit 125 and checks the running-state reason.
- H39 P1c measures index writes when a probe follows the live gitdir. Discarding optional locks in the scoped path can refresh the private index. The scoped environment witness pins the required setting and the linked-worktree test separately checks the actual live fingerprint.
- `TestExecProtectedCheckTimeout/reserve-after-before` is in `host/broker/exec_protected_record_test.go:657`, where the outside flake pair runs it. The row-289 verifygate and row-265 finish-confirm controls run on both base and stage as well. A loaded local pair reproduced the unedited short-lane group readiness failure on both base and stage. The Git clean-filter control passed three fresh attempts on both after a single pre-probe red. The runner gives each command an isolated HOME as well as an isolated AILANG state and cache. The existing real-srt matrix creates a decoy before checking its pin.

## 5. Outside acceptance

The controller uses the archived parent and the specified cumulative stage. `outside.sh` pairs each touched whole package at a rounded-up 1.5× measured bound and prints `PAIRED <leg> base_red=[…] stage_red=[…] new_red=[…]`. The warm-cache why package measured 0.335 s and passed its paired base/stage leg with empty red sets. The host/broker, host/daemon and CLI bounds are seeded by the previous outside package measurements in `$S/outside-times.json`. The controller probe’s existing srt install matches the row-140 SHA-256 pin. The remaining exact commands and Linux-only conditions are in `$S/ci-inventory.txt`.

```bash
S="$HOME/.ailang/state/world-iter482/plan-scratch"
WORLD_EXEC_SRT_NODE_MODULES=/private/tmp/iter482-srt/node_modules \
WORLD_EXEC_NODE="$(command -v node)" \
bash "$S/outside.sh" M5-a "$S/st-M5-a"
```

PENDING — controller to measure: paired Go packages, loopback and real-binary census, broker subprocess credential guard, the complete floor and trial suites, pinned short-lane real-srt parity, known flakes, CI consuming legs, and outside repetition of the SIGKILL rows and mutations. Loopback or process sandbox denials are uninformative. The CLI announcement EOF was independently reproduced as a denied ephemeral bind on base and stage. Both cmd-touching stages discovered 201 floor tests and 54 trial tests. Their loopback arms are pending outside. See `$S/pending-outside.txt` for the stage-level record. Large snapshots remain bounded by the copy cap and Start deadline. Git object pruning during a run can still yield a recorded probe error. The Linux real-srt launch-gate witness belongs to S2.

## 6. Executor contract

Use the clean detached parent or a detached descendant whose only changes are the two plan files. The fence verifies the sealed manifest and applies increments with `/usr/bin/patch --batch --forward -p1 -E`. Offsets, fuzz and rejects fail. Each stage runs fast acceptance, then writes `STATUS`, `DELETED` and `MANIFEST.sha256` under `$HOME/.ailang/state/world-iter482/.snap/M<k>/`. Snapshots omit both plan files and restore byte-identically against the compiled stage. Required markers are `APPLY_OK M<k>`, `ACCEPT_OK M<k> fast`, `SNAPSHOT_OK M<k>` and `FINAL_APPLY_RC 0`. The JSON contains exact incremental files and hashes.

```bash apply
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
if [ "$(/usr/bin/shasum -a 256 "$S/TOOLS.sha256" | cut -d' ' -f1)" != '2352009b53f16a6005f3caa87b5e5e6a727c1c770e3b0f419728b9c26092432b' ]; then
  printf 'TOOLS manifest digest mismatch\nFINAL_APPLY_RC 2\n'
  exit 2
fi
exec /bin/bash "$S/apply.sh"
```

Per-stage commit acceptance extracts exactly one fence, verifies the cumulative tree against the stage, runs fresh focused checks and requires a positive `COMMIT M<k> PASS count=`.

```bash commit-M1
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M1 "${1:-$PWD}"
```

```bash commit-M1b
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M1b "${1:-$PWD}"
```

```bash commit-M1b-a
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M1b-a "${1:-$PWD}"
```

```bash commit-M1b-b
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M1b-b "${1:-$PWD}"
```

```bash commit-M2
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M2 "${1:-$PWD}"
```

```bash commit-M2b
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M2b "${1:-$PWD}"
```

```bash commit-M2b-a
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M2b-a "${1:-$PWD}"
```

```bash commit-M2b-b
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M2b-b "${1:-$PWD}"
```

```bash commit-M3
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M3 "${1:-$PWD}"
```

```bash commit-M3-a
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M3-a "${1:-$PWD}"
```

```bash commit-M3-b
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M3-b "${1:-$PWD}"
```

```bash commit-M3-c
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M3-c "${1:-$PWD}"
```

```bash commit-M4
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M4 "${1:-$PWD}"
```

```bash commit-M4-a
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M4-a "${1:-$PWD}"
```

```bash commit-M5
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M5 "${1:-$PWD}"
```

```bash commit-M5-a
set -euo pipefail
S="$HOME/.ailang/state/world-iter482/plan-scratch"
exec python3 -B "$S/commit-check.py" M5-a "${1:-$PWD}"
```

The extracted rehearsal returned `FINAL_APPLY_RC 0`. 16/16 independently exported incremental round trips have empty `diff -r` output. Source logs are `$S/round-trip.log` and `$S/apply-rehearsal.log`. The controller owns repository commits.
