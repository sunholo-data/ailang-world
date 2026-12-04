# w-workspace-exec-long-run-lane — long `workspace-exec` runs as a recorded start / collect pair, on a snapshot, inside the frozen D7 deadlines

**Status**: **r1** — 2026-12-04, iteration 482. Queue row 145. Revised in place from r0 (2026-10-19, base `78f2860`) so that a sprint planner can plan the **remaining loop scope** directly from §6. No quorum on r1 yet (§12).
- **Designer (r1):** `claude:claude-opus-5-5` — rotation fallback after `pi:ollama/kimi-k3:cloud` hit the Ollama weekly limit.
- **Base (r1):** ailang-world `dev` at `1e5851af`. Every H-row of §3 was measured there.
- **RULED (Mark, attended 2026-10-19, D-WORLD-84):** all A (D-145-1…7) — every recommendation accepted ("thank you yes go with all recommendations"); ledger PR #317. §8 is kept as ruled text; r1 re-asks nothing.
- **Re-gated (D-WORLD-131, 2026-11-28):** row 145 runs "after row 274 M2". Row 274 M2 is merged, so the gate is open.
- **Already built (attended):** PR #783 (merge `6031cd45`, branch `feat/row145-long-run-exec`), "Row 145 Workspace.ExecLong profile and async ExecLongManager core" — 8 files, +2 079 / −22 (H2). §4A maps every r0 element to what it built.
- **Out of the loop slice:** r0 M6 (the attended re-measure: an episode runs `go test ./...` and `verify_ail.sh` through the lane), republishing transitions (`world-publish transitions`) and restarting the live daemon. All three are Mark's, never the sprint's.
- **Direction (r0, unchanged):**
  - Row 145 was re-tagged an evidence row, attended on 2026-10-19 (Mark: "is our 9 second timeout too harsh?" → "yeah sounds good"). Its cost is measured as friction #15 (PR #311).
  - D-140-4 = A (D-WORLD-62, 2026-10-03) named this lane as the follow-up for runs longer than the handler cap.
- **Extends:** row 140 `w-workspace-exec-toolchain-effect.md` (§4.3 profile, §4.4 settings, §4.5 handler, §4.7 replay); row 184 `w-toolchain-worktree-delta.md` (`worktree_delta`); row 156 `w-exec-protected-test-paths.md` (the protected-path proof).
- **Rig (r1 measurements):** macOS (darwin/arm64), go1.26.6, AILANG v0.64.1 commit `f43d12e` at `~/.pinned-ailang/v0.64.1/ailang` (H24). r0's rig (srt 0.0.78, AILANG v0.54.15) is kept for the V-rows. **Linux is not measured** by r1 either; CI's linux bubblewrap job is where S2's real-srt arm runs (H21).

**Clauses**:
- 3: a long run is a brokered, budgeted, recorded effect like any other;
- 4: the floor's World arm and the dogfood corpus need full suites;
- the north star: the mission loop runs its own gate through World (row 196).

**Estimate (r1, remaining loop scope)**: two slices, S1 ≈ 1 700 and S2 ≈ 1 750 changed lines including tests (§6). Each milestone ≤ ~250 LOC of new logic; S2-M1/M2 also carry a byte-identical copy of exec.ail's contracted core (§6.2), which is copy, not new logic.

**Probe conditions**:
- r0's V-rows were run first-party on 2026-10-19 at `78f2860`; their scripts are banked in `design_docs/verification/world-row145-design-2026-10-19/`.
- r1's H-rows were run first-party on 2026-12-04 at `1e5851af` in a clean worktree. Only read-only commands, the targeted `go test ./host/broker -run 'TestExecLong|TestExecProfileLongTimeout'`, and the pinned `ailang check / ai-check / test` on a scratch sketch (since deleted) were run. No daemon was started or reached; no store, state dir or worktree outside this checkout was written.
- No full test suite was run for r1.
- r1 claims one `.ail` text: the §6.2 sketch, checked with the pinned binary (H24).

## 0. What r1 changes

| section | change |
|---|---|
| header | r1 status, base, designer, D-WORLD-84 / D-WORLD-131 / PR #783 |
| §3 | r0 V1–V20 kept (base `78f2860`); **H1–H35 added** (base `1e5851af`) |
| §4 | r0 design kept as ruled; **§4.10 r1 amendments**: deviations of #783 judged, new defaults stated |
| §4A (new) | **Built so far**: every r0 §4.1–4.8 element and every M1–M5 / AC1–AC7 item mapped to `file:line`, PARTIAL or MISSING |
| §5 | premises re-measured at HEAD (P-a…P-e) |
| §6 | r0 milestone sketch kept as history; **the loop slices S1 and S2** with milestones, ACs and mutation-named test plans; **§6.3 enumeration sites derived from row 273 S1/S2** |
| §7 | r0 AC1–AC7 kept, each mapped to the slice that proves it |
| §8 | unchanged, RULED |
| §9 | risks updated; R-145-5…R-145-9 added |
| §12 (new) | quorum verification log (empty) |

## 1. Why (measured, r0 — base `78f2860`)

- **P1 — World's own gate does not fit in 9 s, by more than an order of magnitude.**
  - In episode w190, the unsandboxed graders took:
    - `go test ./...`: **244.0 s**;
    - the v0.54.15 tool gate (`-p 1`, 5 packages): **518.5 s**;
    - `verify_ail.sh`: **25.9 s**;
    - `go vet`: 1.4 s (V1).
  - w139t: 243.8 s, 486.7 s and 25.1 s respectively (V1).
  - 14 of 29 Go packages each take more than 9 s on their own, from `host/daemon` at 242.6 s down to `host/store` at 13.9 s (V2).
  - The row text says `verify_ail.sh` takes "minutes". The measurement is 25–26 s, but that is still 3× the cap.
- **P2 — Other projects' "fast" suites do not fit either.** platform-source's `test-fast` ran 3,913 tests in 46.1 s (`real 51.6 s`) (V3).
- **P3 — The cap shapes agent behaviour, and its cost shows up as a second round.**
  - w190 made 91 `workspace-exec` calls, each a narrow `-run` filter. 4 of them still timed out (V4).
  - It listed as "could not run here" exactly the tests behind its two red graders: the verifygate gate arms (>9 s); `TestSeToolsManifestPublishes`; the cliwalk/demo e2e tests.
  - Fixing those took a second World round (friction #15, V5).
- **P4 — Half of what w190 could not run is not about time.** The cliwalk/demo and daemon MCP e2e tests bind a loopback port, which srt denies under World's settings. 3 of w190's 91 exec results show `bind: operation not permitted` (V4, V6). A long-run lane alone does not make them runnable (§4.9, D-145-7).
- **P5 — The frozen deadline chain leaves no room for a synchronous fix.**
  - `HandlerCap` 10 s with 6 s headroom (`host/coordinator/effectful.go:47-48`, re-read at HEAD: H28); `invokeDeadline` 20 s and `writeTimeout` 30 s (`host/daemon/daemon.go:99-100`); `ExecMaxTimeoutMS = HandlerCap − 1 s` (`host/broker/exec_profile.go:30-33`).
  - Raising them was option B of D-140-4 and was rejected. So the run must outlive the call that starts it.
- **r1 note:** the task brief quotes World's own `go test ./...` at ~155 s (D-WORLD-131 context); r0 measured 244 s in w190. Either figure is > 15× the 10 s cap; r1 does not re-measure it (that is M6, attended).

## 2. Goals and non-goals (r0, unchanged)

**Goals**
- G1: an agent can run a profile command for up to an operator-set wall clock (minutes, not seconds) without any World call exceeding the D7 deadlines.
- G2: a long run is as confined as a short one: the same srt settings shape, no network, the read fence, the deny names, row 156's protected paths.
- G3: it is as recorded as a short one. The start and every collect commit entries; the final result carries the row-140 `execResult` fields plus `worktree_delta` and the protected-path proof. Replay never re-executes.
- G4: it is bounded: per-run wall clock (operator); per-episode concurrency; a process-wide pool that does not starve short calls; output head and tail, as now; a grant budget.
- G5: a daemon restart leaves no orphan process and no unexplained run.

**Non-goals**
- Network for long runs (D-140-2 stands).
- Streaming partial output to the agent (§9 R-145-3).
- Changing `HandlerCap`, `invokeDeadline` or `writeTimeout`.
- Loopback (D-145-7 = A).

## 3. Verification log

### 3.1 r0 rows (base `78f2860`, 2026-10-19) — kept verbatim

| V | what | evidence |
|---|---|---|
| V1 | Grader wall times: w190 `go-vet` 1 384 ms, `tool-gate-v0.54.15` 518 493 ms, `go-test-all` 243 961 ms, `verify-ail` 25 907 ms; w139t 19 617 / 486 693 / 243 790 / 25 130 ms | `~/.ailang/state/trial-2026-10-16/evidence/ailang-world/episodes/{w190,w139t}.json` `graders[].duration_ms` |
| V2 | 29 package lines in w190's `go test ./...`; 14 take > 9 s: daemon 242.6, broker 164.0, verifygate 156.1, ailang-worldd 110.7, capsule 87.0, transitionreg 74.1, coordinator 72.6, world-publish 72.0, replay 57.8, pkgproj 54.4, archive 46.6, evidence 29.8, projection 15.9, store 13.9 s | `q3_w190_go_test_all_packages.out.txt` (copied from the grader's stdout) |
| V3 | platform-source `test-fast`: `9 failed, 3913 passed, 50 skipped … in 46.11s`, `real 51.61` | `~/.ailang/state/trial-2026-10-16/trial/tps-e-base-testfast.txt` (tail) |
| V4 | w190: 91 `workspace-exec` calls, 91 results; 4 `timed_out:true`; 3 `bind: operation not permitted` | `q2_w190_exec.py` → `q2_w190_exec.out.txt` |
| V5 | w190's own summary lists `TestSeToolsManifestPublishes`, the confinement matrix, the verifygate gate arms and `verify_ail.sh` as unrunnable; round 2 was needed for exactly those count anchors | w190 transcript `result` event; friction #15 (PR #311) |
| V6 | srt 0.0.78 under World-shaped settings with `allowLocalBinding:false`: `bind` → `PermissionError [Errno 1]`; connecting to 127.0.0.1:47330 fails | `q1_run.sh` → `q1_run.out.txt` |
| V7 | Same settings with `allowLocalBinding:true`: bind ok, a connect to its own loopback server works (200) — **and an unauthenticated connect to the World daemon at 127.0.0.1:47330 succeeds**; external HTTPS still fails | `q1_run.out.txt` |
| V8 | The daemon's GET routes pass through unauthenticated (declared residual R1); only `POST /v1/commit` is protected | `host/daemon/daemon.go:965-971` (`isProtected`) at `78f2860` |
| V9 | World renders `network: {allowedDomains: [], deniedDomains: []}` and never sets `allowLocalBinding` | `host/broker/exec_settings.go:44-47, 116` at `78f2860` |
| V10 | The short handler: verify the stack → `prepareCache` → `beginWorktreeDelta` → `runBounded` with `execTimeout = min(profile timeout, ctx deadline)` → head/tail capture → `execResult` | `host/broker/handlers_exec.go:210-297` at `78f2860` |
| V11 | Children run in their own process group (`Setpgid: true`), killed as a group on the deadline (`syscall.Kill(-pgid, SIGKILL)`) | `host/broker/handlers.go:144, 167` at `78f2860` |
| V12 | `procbound.MaxOutstanding = 8` is process-wide; a 9th is refused at once (`ErrCleanupBacklog`) | `host/procbound/procbound.go:26-33` |
| V13 | Capture keeps 8 KiB head + 56 KiB tail per stream; the runaway kill is 64 MiB per stream (`DefaultExecMaxOutputBytes`) | `host/broker/handlers.go:271-272`; `handlers_exec.go:76-78` at `78f2860` |
| V14 | The broker allows cost 0 (`withinEffectBudget: cost >= 0 && cost <= budget`) | `host/broker/decide.go:113-115` (re-read at HEAD: H18) |
| V15 | `workspace-exec` declares one `Workspace.Exec@worktree` effect, cost 1; the plan cannot see the profile | `packages/se-tools/transitions.json`; `packages/se-tools/se_tools/exec.ail` header |
| V16 | AG-UI emits only committed entries; the CUSTOM name table is closed (`world.entry.committed`) | `host/agui/agui.go:1-16` |
| V17 | No MCP progress notifications exist in the daemon | `grep` over `host/daemon`, `host/projection` (non-test): 0 hits |
| V18 | APFS clone (`cp -c -R`) of episode worktree w190 (73 MB, 4 856 files): 0.78 / 0.75 / 0.75 s | `q4_clone.sh` → `q4_clone.out.txt` |
| V19 | `execWorldEnv` already pins `TMPDIR` (and HOME, caches) for exec children | `host/broker/exec_profile.go:52` at `78f2860` |
| V20 | Replay returns the recorded output and never re-executes (row 140 §4.7) | `w-workspace-exec-toolchain-effect.md:334-338` |

### 3.2 r1 rows (base `1e5851af`, 2026-12-04)

Every H-row was run in this worktree at `1e5851af`. "Control" is a known-positive in the same file set, recorded beside every empty result.

| H | claim | command (as run) | observed (trimmed) |
|---|---|---|---|
| H1 | Sizes of #783's broker files | `wc -l host/broker/exec_long.go host/broker/exec_profile.go host/broker/exec_startup.go host/broker/exec_long_test.go` | `1160` / `596` / `725` / `821` (3302 total) |
| H2 | What #783 changed | `git show --stat 6031cd45` | 8 files, `2079 insertions(+), 22 deletions(-)`: `exec_long.go` +1160, `exec_long_test.go` +815, `exec_profile.go` 52, `exec_startup.go` 46, `execargs.go` 13, `handlers_exec.go` 6, `registry_publish_test.go` +4, `host/store/context_roots_test.go` +5. PR body: "Verified: `host/lawratchet`, `TestExecLong*`/`TestExecProfile*` (`-race`), `go vet ./...`, `go build ./...`: PASS" (`gh pr view 783 --json body`) |
| H3 | #783's tests pass at HEAD; there are 8 | `go test ./host/broker -run 'TestExecLong\|TestExecProfileLongTimeout' -count=1 -v` | `--- PASS:` TestExecProfileLongTimeout, TestExecLongStartCollectFinished, TestExecLongTimeoutKillsProcessGroup, TestExecLongCancelKillsProcessGroup, TestExecLongConcurrencyCaps, TestExecLongCrossEpisodeRefusal, TestExecLongShutdownAbandonsAndCleansUp, TestExecLongFallbackCopyAndOutputCapture; `ok … host/broker 2.597s` |
| H4 | `NewExecLongManager` is constructed only in a test | `git grep -n 'NewExecLongManager'` ; control `git grep -n 'NewExecHandler(' -- '*.go' ':!*_test.go'` | 3 hits: `exec_long.go:229` (comment), `exec_long.go:230` (func), `exec_long_test.go:106`. Control: 3 hits incl. `host/daemon/workspace.go:679` (the daemon builds the short handler) |
| H5 | The `--exec-long-*` flags are not registered on `serve` | `git grep -n 'exec-long-max' -- '*.go'` ; control `git grep -n '"exec-max-output-bytes"' -- '*.go'` | 11 hits, all in `host/broker/` (`exec_long.go`, `exec_profile.go`, `exec_startup.go`), **0 in `cmd/`**. Control: `cmd/ailang-worldd/main.go:643` (`fs.Func("exec-max-output-bytes", …)`) |
| H6 | `ExecStartupConfig.LongMax*` is set by nothing outside the broker | `git grep -n 'LongMaxTimeoutMS\|LongMaxConcurrent' -- '*.go' ':!host/broker/*'` ; control same pattern `-- 'host/broker/*.go' ':!*_test.go' \| wc -l` | 0 hits outside the broker; control 29 hits inside it |
| H7 | The daemon's exec startup passes six fields and early-returns without the long fields | `sed -n 254,277p host/daemon/workspace.go` | `:255-256` `broker.ExecStartupConfig{ProfileFiles…, ProfilesDir…, EpisodeProjects…, SandboxDir…, Node…, MaxOutputBytes…}`; `:257` returns nil when none of those six is set; `:268` `broker.StartExec(ctx, sc)`; `:273-275` builds `workspaceExec{…maxOutputBytes: st.MaxOutputBytes, operatorHome: st.OperatorHome}` — no manager field |
| H8 | Daemon lifecycle hooks | `sed -n 1338,1360p host/daemon/daemon.go` ; `grep -n 'drainErr := d.Shutdown()\|defer func() { _ = d.Close() }()\|workspace.configureExec(ctx, cfg)' host/daemon/daemon.go` | `Shutdown()` `:1343` closes `exec.toolState` then `drain`; `Close()` `:1352` closes `toolState`, surface follow, template maintenance, store. `:888` `configureExec`; `:1428` `defer d.Close()`; `:1501` `drainErr := d.Shutdown()` on ctx done |
| H9 | The episode registry binds ten effect names; Workspace.ExecLong is not one | `sed -n 70,86p host/daemon/workspace.go` ; `grep -n 'reg\[broker.EffectWorkspaceExec\]' host/daemon/workspace.go` ; control `git grep -n 'EffectWorkspaceExecLong' -- '*.go' ':!host/broker/*'` | `:85` `workspaceEffects = ailangToolEffects (9) + EffectWorkspaceExec`; `:633` `reg[broker.EffectWorkspaceExec] = w.execHandler(…)`. `EffectWorkspaceExecLong` outside broker: 0 hits; inside: `exec_long.go:47` `const EffectWorkspaceExecLong = "Workspace.ExecLong"` |
| H10 | A handler sees only `{Effect, Scope, Cost, Now}`; one effect serving several tools dispatches on scope or payload `op` | `sed -n 24,29p host/broker/decide.go` ; `sed -n 23,53p host/daemon/episode_context.go` | `EffectRequest struct { Effect, Scope string; Cost, Now int64 }`. `workspaceReadRouter.Execute` switches on `req.Scope` (`:29-39`); `episodeContextHandler` decodes `fields["op"]` and switches `case "episode_status"` (`:47-53`) |
| H11 | `Shutdown()` today: kill, mark `abandoned` in memory, delete snapshot and settings, wait | `sed -n 714,744p;794,861p host/broker/exec_long.go` ; `grep -n 'snapDir\|settingsPath\|Abandoned' host/broker/exec_long_test.go` | `:717-744` flips `shuttingDown`, waits `startingWg`, sends `ExecLongStatusAbandoned` on each active run's `cancelCh`, `wg.Wait()`. `superviseRun` `:794-801` → `status=abandoned, reason="daemon restarted"`, `reapAfterKill` (killGroup + ≤ 2×`pipeCloseGrace`); `:806` no result for abandoned; `:850-851` `removeSnapshotDir(run.snapshotDir)`, `os.Remove(run.settingsPath)`. Test `exec_long_test.go:597-600` asserts both gone; `:611` asserts `abandoned`, `Result == nil`, non-empty reason |
| H12 | Run state is memory-only; nothing persists a run; terminal runs are never pruned | `git grep -n 'exec-runs' -- '*.go' \| wc -l` ; control `git grep -n '"exec-cache"' -- '*.go' \| wc -l` ; `git grep -n 'delete(m.runs' -- host/broker` ; control `git grep -n 'm.runs\[runID\] = run' -- host/broker` ; `sed -n 649,657p host/broker/exec_long.go` | `exec-runs` 0 vs `exec-cache` 21. `delete(m.runs` 0 vs insertion 1 (`exec_long.go:619`). `Collect` of an unknown id → `ExecLongRefusalNotFound` "unknown long run" (`:650-657`) — so after a restart every earlier run id is `not-found`, not `abandoned` |
| H13 | `Start` never re-checks its ctx before spawning; the copy fallback and the digest take no ctx | `grep -c 'ctx.Err()' host/broker/exec_long.go` ; control `grep -c 'ctx.Err()' host/broker/handlers_exec.go` ; `grep -n 'func computeSnapshotDigest\|func copySnapshotTree' host/broker/exec_long.go` ; `sed -n 986,1011p host/broker/exec_long.go` | 0 vs control 1. `copySnapshotTree(src, dst string, maxBytes int64)` `:1016` and `computeSnapshotDigest(root string)` `:1089` have no ctx parameter; only `cloneAPFS` is bounded (8 s `execLongSnapshotTimeout`, `:995-1003`). The spawn is `cmdExec.Start()` at `:549` |
| H14 | #783's tests use a stub node and a fake srt tree, and a plain `git init` repo; no real-srt long-run test exists | `grep -n 'stubNode(t\|fakeSrtTree(t' host/broker/exec_long_test.go` ; `grep -c 'Srt' host/broker/exec_long_test.go` ; control `grep -n 'func TestExecSrt' host/broker/*_test.go \| wc -l` ; `grep -n '"init"' host/broker/exec_long_test.go` | `:41` `stubNode(t, base)`, `:42` and `:764` `fakeSrtTree(t, "0.0.0-test", …)`; `Srt` 2 (both `fakeSrtTree`) vs control 14 `TestExecSrt*` funcs; `:724` `runGit("init")` (not `git worktree add`) |
| H15 | A PID-reuse guard already exists in the repo and the broker may import it | `sed -n 1,30p host/agentrun/process_{darwin,linux,other}.go` ; `go list -f '{{join .Imports "\n"}}' ./host/agentrun \| grep ailang-world` ; same for `./host/broker` | `agentrun.ProcessIdentity(pid) (string, bool)`: darwin `unix.SysctlKinfoProc` → `"<sec>.<usec>"` birth, false for zombie (`process_darwin.go:10-24`); linux `/proc/<pid>/stat` field 19 + `boot_id`; other `("", false)`. agentrun imports only `host/childenv`, `host/procbound`; broker imports `childenv, hashref, pkgproj, procbound, store` — no cycle |
| H16 | How `Workspace.Exec` is granted today (P-c) | `sed -n 150,162p cmd/ailang-worldd/session_new.go` ; `sed -n 425,437p cmd/ailang-worldd/episode.go` ; `sed -n 446,450p;570,580p cmd/ailang-worldd/preset.go` ; `sed -n 683,685p cmd/ailang-worldd/session_new.go` ; `sed -n 513,530p cmd/ailang-worldd/session.go` ; `sed -n 124,129p host/appmanifest/manifest.go` | `sePresetGrants` (10, incl. `Workspace.Exec@worktree`) = `--preset se-tools`; `episodeStartGrants` drops `Workspace.Exec` unless `withExec` (`episode.go:430`); `preset.go:448-449` "Workspace.Exec requires a preset profile"; `preset.go:577-578` `preset init --se-tools --profile` adds `Workspace.Exec` budget 600; `session_new.go:683-684` note when `--profile` binds but no Exec grant; `parseGrant` takes any `EFFECT=SCOPE:BUDGET` (`session.go:513`); app `allowedEffects` = 10 names, no `Workspace.ExecLong` |
| H17 | Replay answers every effect from its record; no handler runs (P-d) | `sed -n 380,392p host/coordinator/effectful.go` ; `sed -n 34,38p host/broker/binder.go` | `Replay` "the plan's requests are answered by a replay session over the recorded effect records (no handler runs)"; `OpenReplayBinder` "Its handler registry is nil and its mode is Replay: every request is answered from recordRefs and no handler is ever dispatched" |
| H18 | A declared cost-0 effect is legal end to end | `sed -n 323,328p host/transitionreg/transitionreg.go` ; `grep -n 'LawL3\|is not a declared effect' host/coordinator/effectplan.go` ; `sed -n 98,114p design_docs/sketches/effectplan.ail` ; `sed -n 113,115p host/broker/decide.go` | `validateRequirement` rejects only `Cost < 0`; plan law L3 = `(effect, scope, cost) ∈ DeclaredEffects` (`effectplan.go:50, :204`), exact-triple equality (`effectplan.ail:102`); `withinEffectBudget: cost >= 0 && budget >= 0 && cost <= budget` |
| H19 | Tool-count censuses at HEAD (P-e) | `python3 -c 'json.load(open("packages/se-tools/transitions.json"))'` (count, ids) ; `grep -n -A4 '^var seDefaultToolNames\|^var seToolNames' host/daemon/setools_e2e_test.go` ; same for `cliDefaultSeToolNames\|cliSeToolNames` in `cmd/ailang-worldd/cliwalk_e2e_test.go` ; `grep -n 'len(manifest) != 17' host/coordinator/setools_package_test.go` ; `grep -n 'files != 38\|ailFiles != 36\|got != 36\|across 36' host/verifygate/module_manifest_gate_test.go` ; `grep -n '^EXACT_SE_TESTS\|^SE_TEST_MODULES' scripts/verify_ail.sh` ; `grep -n 'twelve default' docs/QUICKSTART.md` | 17 descriptors, last `world-history`; default 12 names (`setools_e2e_test.go:51-54`, `cliwalk_e2e_test.go:36-39`); published 17 (`setools_e2e_test.go:56-59`, `cliwalk_e2e_test.go:41-45`); `setools_package_test.go:262` `!= 17`; verifygate `:96` `38`/`36`, `:221` marker "across 36 module(s)", `:231` `38`, `:335` `36`; `verify_ail.sh:840` 17 modules, `:907` `EXACT_SE_TESTS=911`; QUICKSTART `:672` "twelve default-grant", `:903` "confirm the twelve default `world_*` names" |
| H20 | What the last comparable additions touched | `git diff --stat 8bde8441^1 8bde8441` ; `git diff --stat 51b5e804^1 51b5e804` | row 273 S2 (#814): 39 files, +5942/−58; row 273 S1 (#812): 39 files, +4204/−90. File lists in §6.3 |
| H21 | CI's two name-by-name sentinels | `sed -n 590,640p .github/workflows/ci.yml` ; `sed -n 266,290p .github/workflows/ci.yml` | real-binary loop `:593-633` asserts each name `--- PASS` and not `SKIP` (`:634-640`; `TestWorldHistoryMCP` at `:601`); real-srt linux step `:266-288` lists `TestExecSrt*` (`:273-276`) and greps each `--- PASS` (`:283-285`) |
| H22 | `why` marks exec results only for `Workspace.Exec` | `sed -n 850,872p host/why/why.go` | `:862` `execResult = d.Effect == broker.EffectWorkspaceExec` |
| H23 | The worktree-delta probe runs git with optional locks off | `grep -n 'GIT_OPTIONAL_LOCKS' host/broker/worktree_delta.go` | `:276` `"GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0"` |
| H24 | The §6.2 AILANG sketch checks and verifies on the pinned binary | `~/.pinned-ailang/v0.64.1/ailang --version` ; `ailang prompt > /tmp/…` ; in `./.scratch-iter482`: `ailang check se_tools/exec_long_sketch.ail` ; `ailang ai-check se_tools/exec_long_sketch.ail` ; `ailang test --format json se_tools/exec_long_sketch.ail` | `AILANG v0.64.1 Commit: f43d12e`; prompt 3052 lines read (program structure, contracts, testing); check `✓ No errors found!` rc=0; ai-check `"outcome": "verified", "obligations": 5, "verified": 5, "counterexample": 0, "inconclusive": 0` rc=0; test `"passed_tests": 30, "failed_tests": 0` (23 named inline tests + 7 property tests). Scratch dir deleted after copying |
| H25 | The law inventory and the ratchet do not cover exec_long.go or packages/ sources | `python3` over `design_docs/semantic-laws.json` (`sources`, `ratchet.scope`) ; `grep -n se_tools design_docs/semantic-laws.json` | `sources`: 19 (15 `design_docs/`, 4 `world/`), none under `packages/`; the only se_tools binding is `world_history.ail` (`:5`); `ratchet.scope` lists 11 globs, `host/broker/exec_long.go` not among them |
| H26 | Two publication tests hard-code declared cost 1 for every se-tool | `grep -n 'want cost 0 and cost 1' host/coordinator/setools_package_test.go` ; `grep -n 'Cost: 1}}' cmd/world-publish/setools_manifest_test.go` | `setools_package_test.go:303`; `setools_manifest_test.go:91` `declared := []transitionreg.EffectRequirement{{Effect: effect, Scope: scope, Cost: 1}}` |
| H27 | Shutdown's per-run wait is bounded well inside the drain | `git grep -n 'pipeCloseGrace *=' -- host/broker` ; `grep -n 'shutdownTimeout *=' host/daemon/daemon.go` | `handlers.go:149` `pipeCloseGrace = time.Second` (reap waits ≤ 2 s); `daemon.go:128` `shutdownTimeout = 10 * time.Second` |
| H28 | The handler cap is unchanged | `grep -n 'HandlerCap *=' host/coordinator/effectful.go` | `:47` `HandlerCap = 10 * time.Second` |
| H29 | `Collect` returns the full terminal result on every call | `sed -n 695,711p host/broker/exec_long.go` | `if run.result != nil { resCopy := *run.result; resp.Result = &resCopy }` — no "already delivered" state |
| H30 | r0's M0 premises were never banked | `ls design_docs/verification/ \| grep -i 145` ; `ls design_docs/verification/world-row145-design-2026-10-19/` | one dir; only `q1_*`–`q4_*` (r0's design probes), no M0 outputs |
| H31 | The startup flags have no startup-level tests; `ValidateLongTimeoutCap` has no production caller | `git grep -n 'exec-long-max\|LongMaxTimeoutMS:\|LongMaxConcurrent:' -- '*_test.go' \| wc -l` ; control `git grep -n 'exec-max-output-bytes' -- '*_test.go' \| wc -l` ; `git grep -n 'ValidateLongTimeoutCap(' -- '*.go' ':!*_test.go' \| wc -l` | 0 vs control 5; 1 (its own definition, `exec_profile.go:162`) |
| H32 | Census pins #783 already added, which any new root or spawn site must extend | `grep -n '"host/broker/exec_long.go' host/store/context_roots_test.go host/broker/registry_publish_test.go` | `context_roots_test.go:113` `exec_long.go\|Start\|Background: 1`, `:114` `superviseRun\|Background: 1`; `registry_publish_test.go:1210` `"host/broker/exec_long.go": {driveExecLongHostNode, driveExecLongChild}` |
| H33 | Profile field and digest coverage | `grep -n 'LongTimeoutMS int' host/broker/execargs.go` ; `grep -n 'ExecLongMaxTimeoutMS = ' host/broker/exec_profile.go` ; `sed -n 200,208p host/broker/exec_long_test.go` | `execargs.go:54` `LongTimeoutMS int \`json:"long_timeout_ms,omitempty"\``; `exec_profile.go:37` `ExecLongMaxTimeoutMS = 1_800_000`; test `:206-207` fails if "profile digest did not cover long_timeout_ms" |
| H34 | The `serve` exec flags have a fixed-list doc/CLI test and a bad-value test; neither names the long flags | `git grep -n 'exec-max-output-bytes' -- '*_test.go'` ; `sed -n 94,135p cmd/ailang-worldd/quickstart_exec_test.go` | 5 hits, all `quickstart_exec_test.go` (`:41`, `:62-64` bad values, `:103`, `:122`); `TestQuickstartSection10FlagsMatchTheCLI` (`:94`) checks a fixed list of five flags against `serve --help` and QUICKSTART §10's serve line — adding flags to `serve` does not red it |
| H35 | Every existing test S1/S2 extend or model on exists at HEAD | `git grep -n -E 'func (TestSeToolsDescriptorCompaction\|TestProjection_NoDeadlineTampering\|TestExecSrtConfinementMatrix\|…\|TestExecSrtMCPEndToEnd)\(' -- '*_test.go'` ; `grep -n '^func GroupEmpty' host/procbound/procbound.go` | 15 of 15 found: `episode_test.go:377` TestEpisodeStartDefaultGrantsAndAllowedTools, `:428` TestEpisodeToolEffectsMatchTheManifest; `mcp_stdio_test.go:381` checkAgyToolGates; `quickstart_attended_test.go:30`; `session_new_test.go:263` TestSessionNewPresetEqualsDeclaredEffects; `setools_manifest_test.go:25` TestSeToolsManifestPublishes; `handlers_exec_srt_test.go:267` TestExecSrtConfinementMatrix; `setools_descriptor_test.go:238` TestSeToolsDescriptorCompaction; `setools_package_test.go:253` TestSeToolsPlansAdmittedByPlanLaw, `:526` TestSeToolsSharedCoreIsByteIdentical; `exec_e2e_srt_test.go:143/210/253` TestExecSrtMCPEndToEnd / MCPGrantAndBudget / ReplayIsByteEqual; `host/daemon/setools_descriptor_test.go:16` TestSeToolsDescriptorLiveExactEight; `projection_test.go:1561` TestProjection_NoDeadlineTampering. `procbound.GroupEmpty` at `procbound.go:98` |

## 4. Design (r0, RULED by D-WORLD-84 — kept; r1 amendments in §4.10)

### 4.1 Two new tools, one new effect

- **`workspace-exec-start`** `{command, args?}`: the same argument grammar as `workspace-exec` (V15), resolved against the same profile; only commands the profile marks long-capable (§4.3) are admitted; returns `{run_id, status:"running", snapshot_digest, started_at_ms, cap_ms}` within the handler cap (§4.4).
- **`workspace-exec-collect`** `{run_id, wait_ms?, cancel?}`: returns `{run_id, status, elapsed_ms}`, where `status` is one of `running`, `finished`, `timed_out`, `cancelled` or `abandoned`; once terminal, it also returns the full row-140 `execResult` (V10) with `worktree_delta` and the protected-path proof (§4.6); `wait_ms` (0–8 000, default 0) long-polls *inside* the handler budget; `cancel:true` kills the run's process group (V11) and returns `cancelled`.
- **Effect:** both tools run on a new effect, **`Workspace.ExecLong`**, scope `worktree`, with its own grant (D-145-1). Start costs 1. Collect costs 0 (allowed, V14/H18) but **still commits an entry**. `run_id` is minted by the handler: 128 random bits, hex, bound to the episode.
- **Why not reuse `workspace-exec`:** its record and descriptor promise a complete result in one call (V15); a separate effect lets the operator grant short calls freely and long runs sparingly.

### 4.2 Records and replay

- **Start record:** request `{command, args}`; output `{run_id, snapshot_digest, argv, profile, sandbox, cap_ms}`.
- **Collect record:** request `{run_id, wait_ms, cancel}`; output the status object. *(r0 also proposed `start_entry` / `result_entry` refs — amended in §4.10 A2/A3.)*
- **Replay** returns each recorded output and never re-executes or re-polls (V20, H17).

### 4.3 Profile and operator caps

- A command gains an optional `long_timeout_ms`; without it the command is not long-capable. `timeout_ms` keeps its ≤ 9 000 meaning.
- New `serve` flags: `--exec-long-max-ms` (default 1 800 000 = 30 min) and `--exec-long-max-concurrent` (default 2).
- The profile digest covers the new field.

### 4.4 Start inside the cap: snapshot, then detach

1. gate the profile and grammar; 2. verify srt, `argv0` and the settings digests; 3. `prepareCache`; 4. **snapshot the worktree** into `<cache>/runs/<run_id>/tree`; 5. render that run's srt settings rebased onto the snapshot; 6. spawn under `Setpgid` without waiting; 7. return.
- The clone took 0.75 s on a 73 MB / 4 856-file World worktree (V18).
- **A long run never changes the live worktree** (D-145-4 = A).
- Off APFS the clone falls back to a full copy capped by a size limit; over the limit, start refuses with the measured size.

### 4.5 Bounds and concurrency

- Wall clock `long_timeout_ms` from spawn → group kill → `timed_out`. Same head/tail capture and 64 MiB runaway kill (V13). Terminal results written to the run registry (§4.7).
- One running long run per episode; a process-wide pool `--exec-long-max-concurrent`, outside procbound's 8 slots (V12).

### 4.6 `worktree_delta` and the protected-path proof

- Delta taken on the snapshot between start and end of run. Protected proof: every protected file in the snapshot is byte-identical to the start.

### 4.7 Restart, cleanup, cancellation

- **Run registry:** `<state>/exec-runs/<ep>/<run_id>.json` (0600), written at spawn: `{pgid, pid, process start time, snapshot path, deadline, start_entry}` plus the terminal result once there is one.
- **On `serve` startup**, for every non-terminal entry: kill the group if `pid` still has the recorded start time (PID-reuse guard); mark it `abandoned` with reason `daemon restarted`; delete the snapshot.
- **Collect** of an `abandoned` run returns that status, no partial output.
- **Snapshots** are deleted at the terminal collect or 24 h after the run ends. *(Amended §4.10 A4.)*

### 4.8 How the agent waits

- Polling `collect` with `wait_ms ≤ 8 000` (D-145-6 = A); ≈ 30 collect entries for a 244 s suite. The descriptor tells agents to start, keep working, then collect.

### 4.9 Loopback is a separate question (D-145-7 = A)

- srt's `allowLocalBinding:true` makes `httptest`-style tests work but also lets the sandboxed command reach every loopback service including the World daemon's unauthenticated reads (V6–V8). Kept denied; a separate row.

### 4.10 r1 amendments (deviations of #783 judged, and defaults for what r0 left open)

Each default below stays inside D-WORLD-84: none changes an effect, a tool shape, the long-capable rule, the snapshot rule, the concurrency limits, the polling model or loopback. Mark's ruled decisions are D-145-1…7 only; §4.2/§4.7 record shapes were r0 design text, not ruled options.

| # | topic | r0 | #783 / HEAD | r1 default | why it is inside D-WORLD-84 |
|---|---|---|---|---|---|
| A1 | how one effect serves two tools | not said | n/a (no handler) | the plan's effect payload carries `"op":"start"` or `"op":"collect"`; one `Workspace.ExecLong` handler dispatches on it, like `episodeContextHandler` (H10). Both scopes stay `worktree` | D-145-1 = A fixes one effect, scope `worktree`; a handler sees only `{Effect,Scope,Cost,Now}` (H10), so the tool identity must ride in the payload |
| A2 | joining start and terminal collect | `start_entry` ref in the terminal collect | the manager cannot know entry refs: the start's entry commits *after* its handler returns (H10 request fields) | the join key is `run_id`: it is in the start's recorded **result** and in every collect's recorded **request**. `why` on a collect entry links the start by `run_id` within the episode (S2-M5, `why.go:862`, H22) | record shape only; replay is unaffected (H17) |
| A3 | repeating the terminal streams | exactly one collect carries the result; later ones carry `result_entry` | every terminal collect returns the full result (H29) | **accept #783**: after a run is terminal an agent stops polling, so repeats are rare; a lost first answer still leaves the agent its result. Bounded by the 8 KiB + 56 KiB per-stream capture (V13) | log volume only (R-145-2) |
| A4 | when a snapshot is deleted | at terminal collect, or 24 h after end | at run end, after `worktree_delta` and the protected proof are taken (H11 `:850-851`) | **accept #783** — stricter (less disk), and nothing after the run reads the snapshot | D-145-4 = A is about which tree runs; deletion time is housekeeping |
| A5 | collect after a restart | registry holds terminal results | memory only; unknown id → `not-found` (H12) | **fix in S1**: registry per §4.7; on restart `Recover` loads it; a known `run_id` answers from it (`abandoned` or its terminal result) | G5 / AC5 require it |
| A6 | Start overrunning its ctx | not considered | no `ctx.Err()` check; copy fallback and digest ignore ctx (H13) | **fix in S1**: thread ctx into `copySnapshotTree` / `computeSnapshotDigest`; refuse (and clean up) if `ctx.Err() != nil` immediately before `cmdExec.Start()` (`exec_long.go:549`) | AC1 (no call exceeds D7) and G5 (no unexplained run): a spawn after the caller's deadline is a run nobody holds an id for that still occupies the episode slot for up to 30 min |
| A7 | terminal runs held forever | not considered | `m.runs` is never pruned (H12) | **fix in S1**: drop terminal runs from memory 24 h after they end (r0 §4.7's retention); the registry keeps answering; registry files older than 24 h after end are deleted at `Recover` | G4 (bounded) |
| A8 | `wait_ms` out of range | 0–8 000 | the manager clamps (`:642-647`) | the **plan refuses** outside 0–8 000 (sketch `waitMsOk`, §6.2; descriptor `minimum/maximum`); the Go clamp stays as defence in depth | D-145-6 = A says ≤ 8 s; refusing is the se-tools convention (never silently drop) |
| A9 | real srt | M2: "real srt for one run" | stub node + fake srt only (H14) | **S2-M5** adds one real-srt long run on CI linux (copy fallback path, since `cp -c` is darwin-only, `exec_long.go:977`) and lists it in `ci.yml:273-276` | confinement parity is G2 |
| A10 | grants and presets | "the `session new` preset" | n/a | **opt-in only**, as rows 272/273: `Workspace.ExecLong` is **not** added to `sePresetGrants` (`session_new.go:151-162`), so `--preset se-tools` and `episode start`'s default set stay the twelve default tools (H16, H19). An operator grants it with `--grant Workspace.ExecLong=worktree:N` (accepted by `parseGrant` today, H16) or a preset's `grants` list. A preset or `session new` holding `Workspace.ExecLong` without a profile is refused/noted exactly like `Workspace.Exec` (`preset.go:448-449`, `session_new.go:683-684`). Apps (`host/appmanifest`) do not get it in this row | the task's constraint (default set unchanged); D-145-1 = A gives the effect "its own grant", which opt-in honours |
| A11 | linked-worktree snapshots | not considered | APFS `cp -c -R` copies a linked worktree's `.git` **file**, so git inside the snapshot reads the live worktree's gitdir/index; the delta probe runs with `GIT_OPTIONAL_LOCKS=0` (H23); #783 tests only a `git init` repo (H14) | **S1-M1 adds a linked-worktree fixture test** pinning that (a) the live worktree's index bytes are unchanged by a long run and (b) the delta still reports only what the run wrote; if (a) fails, the fix is to set `GIT_INDEX_FILE` to a copy inside the run dir for the probe only | G2/G3: "never changes the live worktree" must hold for the real episode layout |

## 4A. Built so far — r0 vs HEAD `1e5851af`

Status: **DONE** = implemented and tested at the cited lines; **PARTIAL** = implemented, gap named; **MISSING** = absent (each MISSING has a paired control in §3.2).

### 4A.1 r0 §4 design elements

| r0 element | status | where (HEAD) / what is missing | evidence |
|---|---|---|---|
| 4.1 effect name `Workspace.ExecLong` | PARTIAL | const `exec_long.go:47`; **not bound** in the daemon registry (`workspace.go:85`, `:633`) | H9 |
| 4.1 `workspace-exec-start` / `-collect` tools | MISSING | no `.ail`, no descriptor (`transitions.json` has 17, none `-start`/`-collect`) | H19 |
| 4.1 start response `{run_id, status, snapshot_digest, started_at_ms, cap_ms}` (+argv, profile, sandbox) | DONE (manager level) | `ExecLongStartResponse` `exec_long.go:157-166`, returned `:627-636` | H3 |
| 4.1 collect `{run_id, status, elapsed_ms}` + terminal `execResult` | DONE (manager level) | `ExecLongCollectResponse` `:169-175`; `Collect` `:641-712` | H3 |
| 4.1 status set running/finished/timed_out/cancelled/abandoned | DONE | consts `:74-80`; `superviseRun` `:778-802` | H3, H11 |
| 4.1 `wait_ms` 0–8 000 long-poll inside the cap | DONE (clamped, not refused — §4.10 A8) | `:642-647`, `:685-693` | H3 |
| 4.1 `cancel:true` kills the group → `cancelled` | DONE | `:669-684`, `:794-801` | H3 (`TestExecLongCancelKillsProcessGroup`) |
| 4.1 run id 128 random bits hex, episode-bound | DONE | `mintExecLongRunID` `:885-891`; ownership `:658-664` | H3 (`TestExecLongCrossEpisodeRefusal`) |
| 4.1 start cost 1 / collect cost 0, collect recorded | MISSING | needs descriptors + plans (S2); cost 0 is legal end to end | H18 |
| 4.2 start/collect records | MISSING | needs the handler (S1-M4) and transitions (S2) | H9, H19 |
| 4.2 `start_entry` / `result_entry` | DEVIATION, accepted | §4.10 A2, A3 | H29 |
| 4.2 replay never re-executes / re-polls | MISSING (inherits) | follows from the replay binder once records exist (H17); proven by S2-M5's replay test | H17 |
| 4.3 `long_timeout_ms` per command, absent = short-only | DONE | `execargs.go:54`; parse `exec_profile.go` `parseExecCommand` | H33, H3 |
| 4.3 operator ceiling refused at load | DONE (parse) / PARTIAL (serve) | `ParseExecProfileWithLongMax`, `StartExec` `exec_startup.go:158-171`; **flags not on `serve`** | H5, H6, H31 |
| 4.3 `--exec-long-max-concurrent` | PARTIAL | `ExecStartupConfig.LongMaxConcurrent` `exec_startup.go:44`; not on `serve`, not fed to any manager | H5, H6 |
| 4.3 digest covers the field | DONE | test `exec_long_test.go:206-207` | H33 |
| 4.4 steps 1–3 (grammar, stack verify, cache) | DONE | `exec_long.go:267-354`, `:430-433` | H3 |
| 4.4 step 4 snapshot (APFS clone, copy fallback, size cap) | DONE | `snapshotWorktreeDir` `:976-984`, `cloneAPFS` `:986-1011`, `copySnapshotTree` `:1016-1085` | H3 (`TestExecLongFallbackCopyAndOutputCapture`) |
| 4.4 snapshot inside the handler cap | PARTIAL | only `cloneAPFS` is ctx-bounded; copy/digest are not; no pre-spawn ctx check (§4.10 A6) | H13 |
| 4.4 step 5 rebased srt settings | DONE (stub-tested) | `renderExecSettings{Worktree: snapshotCanon…}` `:479-501` | H14 (no real srt) |
| 4.4 step 6 detached spawn under Setpgid | DONE | `:541-553` | H3 |
| 4.4 live worktree never written | DONE (plain repo) / PARTIAL (linked worktree) | test `exec_long_test.go:342-343`; §4.10 A11 | H14, H23 |
| 4.5 wall clock → `timed_out` | DONE | `:624-625`, `:786-789` | H3 |
| 4.5 head/tail capture + 64 MiB kill | DONE | `:533-539`, `:790-793` | H3 |
| 4.5 one run per episode | DONE | `:369-375` | H3 (`TestExecLongConcurrencyCaps`) |
| 4.5 pool outside procbound | DONE | `:376-383`; test asserts `procbound.Outstanding() == 0` (`exec_long_test.go:504-506`) | H3 |
| 4.6 `worktree_delta` on the snapshot | DONE | `:503-504`, `:840-842`; test `exec_long_test.go:345-355` | H3 |
| 4.6 protected proof on the snapshot | DONE | `:505-520`, `:830-839`; test `exec_long_test.go:751-756` | H3 |
| 4.7 run registry | MISSING | `exec-runs` 0 hits vs `exec-cache` 21 | H12 |
| 4.7 startup sweep + PID-reuse guard | MISSING | no caller; helper exists (`agentrun.ProcessIdentity`) | H12, H15 |
| 4.7 collect of `abandoned` | PARTIAL | in-process `Shutdown` only (`:794-801`); after a restart → `not-found` | H11, H12 |
| 4.7 snapshot deletion | DONE (deviation A4) | `:850-851` | H11 |
| 4.7 Shutdown leaves no process | PARTIAL | `Shutdown` kills and reaps (`:717-744`) but **no daemon calls it** | H4, H8 |
| 4.8 polling descriptor text | MISSING | S2 descriptors | H19 |

### 4A.2 r0 milestones and acceptance criteria

| r0 item | status | detail / evidence |
|---|---|---|
| M0 premises (clone time on other repos, Linux reflink/copy, orphan survival after `kill -9`, srt cwd in the cache) | MISSING | nothing banked (H30). Orphan survival becomes an executable test in S1-M3; srt-in-cache becomes S2-M5's real-srt test; other-repo clone times and Linux reflink stay in attended M6 (R-145-1) |
| M1 profile field + flags, startup refusals, digest | PARTIAL | field, parse-time cap and digest DONE (H33, H3); `serve` flags and startup-level refusal tests MISSING (H5, H31) → S1-M5 |
| M2 run table, pool, start/collect/cancel, fake-node tests | DONE; "real srt for one run" MISSING | H3, H14 → S2-M5 |
| M3 delta + protected proof on the snapshot; terminal shape | DONE (plain repo) | H3; linked-worktree case → S1-M1 (A11) |
| M4 registry + sweep; kill-9, abandoned, PID-reuse tests | MISSING | H12, H15 → S1-M2/M3 |
| M5 transitions, descriptors, wiring, enumeration, docs, preset | MISSING | H4, H5, H9, H19 → S1-M4/M5 + S2 |
| M6 attended re-measure | out of loop scope | Mark's |
| AC1 no call exceeds D7 | PARTIAL | `wait_ms` clamp and cancel floor stay inside 10 s (`:642-693`); Start overrun not guarded (H13) → S1-M1 |
| AC2 244 s suite through start/collect, live tree byte-identical, delta only the run's writes | PARTIAL | manager-level, stub node (H3, H14); end-to-end is S2-M5 + attended M6 |
| AC3 confinement with negative controls | MISSING | no real-srt long run (H14) → S2-M5 |
| AC4 bounds: timed_out, second start refuses, pool `max+1` refuses, short calls still run while pool full | PARTIAL | first three DONE (H3); "short `workspace-exec` still runs while pool full" untested at daemon level → S2-M5 |
| AC5 `kill -9` mid-run → `abandoned`, no group, snapshot removed | MISSING | → S1-M3 |
| AC6 replay zero spawns | MISSING | → S2-M5 |
| AC7 cross-episode run id refuses | DONE (manager) | H3; through MCP → S2-M5 |

## 5. Premises (r1, re-measured at `1e5851af`)

| id | premise | status at HEAD | evidence | design consequence |
|---|---|---|---|---|
| P-a | Where the daemon builds the broker's exec handler and where an `ExecLongManager` would be constructed and shut down | the short handler is built per episode in `execHandler` (`workspace.go:651-692`, `NewExecHandler` `:679`); exec startup runs once in `configureExec` (`workspace.go:254-285`, called at `daemon.go:888`); **no `ExecLongManager` is constructed outside tests**; `Daemon.Shutdown` (`daemon.go:1343`) and `Close` (`:1352`) close only `exec.toolState` | H4, H7, H8 | S1-M5 constructs one process-wide manager in `configureExec` after `StartExec` (`workspace.go:268`), stores it on `workspaceExec`, runs `Recover` there (before `Listen`), and calls `Shutdown()` from both `Daemon.Shutdown` and `Daemon.Close` before `toolState.Close()` |
| P-b | What `ExecLongManager.Shutdown()` does to in-flight runs, and what is left | kills each active group, marks it `abandoned` / "daemon restarted" **in memory**, deletes `<cache>/runs/<id>` and `<state>/exec/<ep>.<proj>.<id>.srt.json`, waits for supervisors (≤ ~2 s each); nothing durable records any run, so after a restart every id is `not-found`; after `kill -9` nothing runs at all and the process group (own `Setpgid`) is presumed to survive (r0 §5 "assumed"; H30: not measured) | H11, H12, H27, H30 | S1-M2/M3: registry + `Recover`; S1-M3's subprocess test measures orphan survival instead of assuming it |
| P-c | How `Workspace.Exec` is granted | `--preset se-tools` (10 grants incl. Exec); `episode start` default drops Exec unless profile-bound; `preset init --se-tools --profile` adds Exec budget 600; preset refuses Exec without profile; `session new` notes a bound profile without Exec; `--grant` takes any effect | H16 | §4.10 A10: ExecLong opt-in; mirror the two profile checks |
| P-d | How `workspace-exec` is recorded and replayed | the effect's request payload and result are effect records; replay re-runs the plan phase, answers every effect from its record with a nil-registry replay binder, and compares output bytes — no handler runs | H17 | collect's replay can never re-poll or re-spawn: S2-M5's replay test proves zero spawns |
| P-e | Published / default se-tools counts and where asserted | 17 published, 12 default; asserted at `setools_package_test.go:262`, `setools_e2e_test.go:51-59`, `cliwalk_e2e_test.go:36-45`, `setools_manifest_test.go` (`want` map), verifygate `:96/:221/:231/:335`, `verify_ail.sh:840/:907`, `test_arms.py:71`, QUICKSTART `:672/:903` | H19, H20 | S2: published 17 → 19; default stays 12 (§6.3) |
| r0 | APFS clone sub-second at World's size | measured r0 (V18); not re-measured | V18 | unchanged |
| r0 | Collect at cost 0 allowed | still true at HEAD, plan law included | H18 | unchanged |

## 6. Milestones

### 6.0 r0 sketch (history)

r0's M0–M6 are kept by name in §4A.2, which records what #783 did with each. The loop scope below replaces them for planning.

### 6.1 Slice S1 — persistence, restart and the daemon-side handler (no new tool)

**Goal:** the manager survives the daemon's lifecycle honestly (G5, AC1, AC5, AC7) and the daemon can serve a `Workspace.ExecLong` effect — but no transition is published, so the default and published tool sets are untouched. **Independently landable:** every census in §6.3 is unchanged by S1.

**Estimate:** ≈ 1 700 changed lines (≈ 850 production, ≈ 850 tests).

| M | scope (files) | ≤ LOC | done when |
|---|---|---|---|
| S1-M1 | **Start hardening + retention + linked worktree** (`host/broker/exec_long.go`): ctx into `copySnapshotTree` (`:1016`, check `ctx.Err()` per entry) and `computeSnapshotDigest` (`:1089`); `if err := ctx.Err(); err != nil` → refuse `deadline` and clean up, placed immediately before `cmdExec.Start()` (`:549`); terminal runs dropped from `m.runs` 24 h after `elapsed` end (lazy sweep in `Start`/`Collect`, clock seam); linked-worktree fixture test (§4.10 A11) | 150 | the four S1-M1 rows of the test plan pass |
| S1-M2 | **Run registry write path** (new `host/broker/exec_long_registry.go`): schema `world/exec-long-run/v1` at `<state>/exec-runs/<ep>/<run_id>.json` (dir 0700, file 0600, temp + rename); fields `{run_id, episode, command, argv, pid, pgid, birth (agentrun.ProcessIdentity), snapshot_dir, settings_path, started_at_ms, cap_ms, deadline_ms, status, reason, elapsed_ms, result?}`; written after `cmdExec.Start()` succeeds and before `Start` returns — **if the write fails, kill the group and return an error** (no unrecorded run); rewritten terminal in `superviseRun` before `close(run.done)` (`:853-860`); `Shutdown` persists `abandoned` | 220 | registry rows of the test plan pass |
| S1-M3 | **Recover + collect after restart** (`exec_long_registry.go`): `(*ExecLongManager).Recover(stateDir) (ExecLongRecovery, error)` — for each non-terminal entry: `birth, live := processIdentity(pid)` (seam, default `agentrun.ProcessIdentity`); kill `-pgid` **only if** `live && birth == entry.birth`; wait `procbound.GroupEmpty` bounded; mark `abandoned` / "daemon restarted"; delete `snapshot_dir` and `settings_path` **only if** each lies under `<state>/exec-cache/<ep>/` resp. `<state>/exec/` (else leave it and report); load all entries into a read-only index so `Collect` on a known id returns its registry status/result (ownership from the entry's `episode`); delete entries ended > 24 h ago; a malformed entry is reported and skipped, never fatal | 230 | restart rows pass, incl. the real `kill -9` subprocess test |
| S1-M4 | **`ExecLongHandler`** (new `host/broker/handlers_exec_long.go`): `Execute(ctx, req, payload)` requires `req.Effect == EffectWorkspaceExecLong && req.Scope == WorkspaceScope`; strict payload decode: `{"op":"start","command":…,"args"?:[…]}` or `{"op":"collect","run_id":…,"wait_ms"?:0..8000,"cancel"?:bool}` — any other key or op is a refusal; start → `mgr.Start(ctx, execHandler.LongStartRequest(command, args))`; collect → `mgr.Collect(ctx, episode, …)`; `*ExecLongRefusalError` → `{"ok":false,"refused":why}` (the `execRefusal` shape, `handlers_exec.go:96`); success → the response JSON; `ExecLongUnconfiguredHandler` refuses with `NoExecProfileRefusal` when exec is off | 200 | handler rows pass |
| S1-M5 | **Daemon wiring** (`host/daemon/daemon.go` Config `:278-302`; `cmd/ailang-worldd/main.go` beside `:643`; `host/daemon/workspace.go` `:85`, `:153-170`, `:255-277`, `:633`; `host/daemon/daemon.go:1343`, `:1352`; `host/why/why.go:862`): `--exec-long-max-ms`, `--exec-long-max-concurrent` → `Config.ExecLongMaxMS/ExecLongMaxConcurrent` (beside `ExecMaxOutputBytes`, `daemon.go:302`) → `ExecStartupConfig.LongMax*` (and into the `:257` early-return test); manager built after `StartExec` with `st.LongMaxTimeoutMS/LongMaxConcurrent`; `Recover(w.stateDir)` before serving, its report on the error log; `Shutdown()` in `Daemon.Shutdown` and `Daemon.Close`; `workspaceEffects` gains `EffectWorkspaceExecLong`; `reg[EffectWorkspaceExecLong]` = a per-episode `ExecLongHandler` wrapping the episode's `*broker.ExecHandler` from `execHandler` (a refusal handler passes through); `why` marks `execResult` for a `Workspace.ExecLong` effect whose result carries `result`; extend `context_roots_test.go:113-114` if a new `context.Background()` root appears (H32) | 200 | wiring rows pass; `go test ./host/daemon ./cmd/ailang-worldd -run 'ExecLong'` green |

**S1 acceptance criteria**

- **S1-AC1** (AC1): `Start` never spawns after its ctx is done; with a clone seam that sleeps past the ctx deadline, `Start` returns an error, `ActiveCount()` is 0 and no `runs/<id>` dir remains.
- **S1-AC2** (G5): every spawned run has a registry file whose `pid/pgid/birth` match the live child; a registry write failure leaves no live group.
- **S1-AC3** (AC5): after a real `kill -9` of a process holding a manager mid-run, a fresh manager's `Recover` leaves the group empty, the snapshot and settings removed, and `Collect(id)` returns `abandoned` / "daemon restarted" with no result.
- **S1-AC4** (PID reuse): an entry whose `pid` is live with a **different** birth is marked `abandoned` and **not** signalled.
- **S1-AC5** (restart): a run that finished before the restart is collected afterwards with its full terminal result, from the registry.
- **S1-AC6** (AC7): `Collect` of another episode's id refuses `wrong-episode` both in memory and from the registry.
- **S1-AC7** (wiring): `serve --exec-long-max-ms 0` and `--exec-long-max-concurrent 0`/negative refuse at startup with the flag named; the long flags without a profile refuse with `needs --exec-profile` (`exec_startup.go:143`); `Daemon.Shutdown` leaves no long-run group alive.
- **S1-AC8** (S1 adds no tool): every census in §6.3 is byte-unchanged; `TestSessionNewPresetEqualsDeclaredEffects` and `TestSeToolsPlansAdmittedByPlanLaw` pass unedited.

**S1 test plan** (each row names the production mutation it kills)

| test (file) | asserts | kills the mutation |
|---|---|---|
| `TestExecLongStartRefusesAfterDeadline` (`exec_long_test.go`) | clone seam sleeps past ctx; Start errors; `ActiveCount()==0`; no `runs/<id>` | deleting the pre-spawn `ctx.Err()` check |
| `TestExecLongCopyFallbackHonoursCtx` | cancelled ctx stops `copySnapshotTree` early (copied < whole tree) | ignoring ctx inside the copy walk |
| `TestExecLongTerminalRunsArePruned` | clock seam +24 h → id answers from registry, gone from `m.runs` | removing the retention sweep (memory grows) |
| `TestExecLongLinkedWorktreeLeavesLiveIndex` | fixture via `git worktree add`; live `.git/worktrees/<n>/index` bytes and live tree identical before/after; delta lists only `created.txt` | a probe that writes the shared index / a snapshot that mutates the live gitdir |
| `TestExecLongRegistryWrittenAtSpawn` | file exists before `Start` returns; mode 0600, dir 0700; `pid`, `pgid`, `birth` equal the child's | writing the registry after return / with 0644 / without `birth` |
| `TestExecLongRegistryWriteFailureKillsRun` | read-only `exec-runs` dir → `Start` errors and the group is empty | ignoring the registry write error |
| `TestExecLongRegistryTerminalRewrite` | after finish, file `status=finished` with `result.exit_code` | skipping the terminal rewrite in `superviseRun` |
| `TestExecLongShutdownPersistsAbandoned` | after `Shutdown`, file `status=abandoned`, reason "daemon restarted" | `Shutdown` updating memory only |
| `TestExecLongRecoverAfterKill9` (subprocess: re-exec the test binary as a helper that builds a manager, starts a `sleep`-like child, prints pid/pgid, then is `SIGKILL`ed) | group alive after the helper dies (**measures r0's assumed premise**); fresh `Recover` → group empty, snapshot + settings gone, `Collect` → `abandoned` | removing the kill from `Recover`; removing the snapshot delete |
| `TestExecLongRecoverPIDReuseGuard` | identity seam returns `(other-birth, true)` → entry `abandoned`, `killGroup` seam never called | comparing pid only (no birth check) |
| `TestExecLongRecoverDeadPID` | identity `("", false)` → `abandoned`, no kill | killing whenever the entry is non-terminal |
| `TestExecLongRecoverRefusesOutsideStatePaths` | entry with `snapshot_dir: "/tmp/x"` → that dir survives; reported | deleting registry-named paths without confinement |
| `TestExecLongRecoverMalformedEntry` | junk JSON beside a good entry → good one recovered, junk reported | aborting `Recover` on the first bad file |
| `TestExecLongCollectFromRegistryAfterRestart` | finished run, new manager + `Recover` → full result; other episode → `wrong-episode` | `Collect` reading memory only; ownership check skipped on the registry path |
| `TestExecLongHandlerDispatch` (`handlers_exec_long_test.go`) | `op:start` → start JSON; `op:collect` → collect JSON | swapping/merging the two op branches |
| `TestExecLongHandlerRefusesUnknownKeysAndOps` | `{"op":"start","cwd":"/"}`, `{"op":"poll"}`, missing `op` → `{"ok":false,"refused":…}` with nothing spawned | lenient payload decode |
| `TestExecLongHandlerMisroutedEffect` | `Workspace.Exec` or scope `episode` → `HandlerFailure` | dropping the effect/scope gate |
| `TestServeExecLongFlags` (`cmd/ailang-worldd/quickstart_exec_test.go`, beside the `--exec-max-output-bytes` bad-value arm at `:62`, H34) | `--exec-long-max-ms 0`, `--exec-long-max-concurrent -1` exit usage naming the flag; with no profile, `needs --exec-profile` | flags parsed but not forwarded to `StartExec` |
| `TestDaemonBindsExecLongAndShutsItDown` (`host/daemon`) | registry has `Workspace.ExecLong`; a started run's group is empty after `d.Shutdown()`; registry says `abandoned` | not calling `mgr.Shutdown()` from `Daemon.Shutdown`/`Close` |
| `TestDaemonRecoversExecLongAtStartup` (`host/daemon`) | pre-seeded non-terminal registry entry → after daemon start it is `abandoned` | not calling `Recover` in `configureExec` |
| `TestWhyMarksExecLongResult` (`host/why`) | a `Workspace.ExecLong` effect with a terminal result → link `ExecResult=true`, delta shown | `why.go:862` left at `Workspace.Exec` only |

### 6.2 Slice S2 — the two tools end to end (opt-in)

**Goal:** `workspace-exec-start` / `workspace-exec-collect` are published se-tools transitions, granted only by an explicit `Workspace.ExecLong` grant, proven against the real srt on CI linux and through MCP, replayable with zero spawns, documented. **Depends on S1.** **Estimate:** ≈ 1 750 changed lines (two `.ail` modules ≈ 700 incl. ≈ 300 lines of byte-identical shared core; descriptors ≈ 220; Go tests ≈ 550; census and gate edits ≈ 150; docs ≈ 130).

**The contract the plans emit** (fixed in S1-M4, mirrored by S2's plans):
- start: one effect `{"id":"e1","effect":"Workspace.ExecLong","scope":"worktree","cost":1,"payload":{"op":"start","command":C,"args"?:[…]}}`;
- collect: one effect `{…,"effect":"Workspace.ExecLong","scope":"worktree","cost":0,"payload":{"op":"collect","run_id":R,"wait_ms"?:W,"cancel"?:B}}` — absent keys omitted (exec.ail's `optKv` convention);
- descriptors: start `access {Workspace.ExecLong, worktree, 0}`, `declaredEffects [{…, cost 1}]`; collect `access {…, 0}`, `declaredEffects [{…, cost 0}]` (legal, H18).

**AILANG sketch (checked, H24)** — the new contracted laws S2-M1/M2 add on top of exec.ail's repeated core; copied verbatim from the checked scratch file:

```ailang
module se_tools/exec_long_sketch

-- Row 145 r1 sketch (NOT a shipped module): the contracted pure core the
-- slice's workspace-exec-start / workspace-exec-collect transitions add on top
-- of exec.ail's repeated core (noDotDotSegment, pathOk, inputKeyAllowed,
-- commandIdByteOk, commandIdOk, argOk, argsOk). D-145-1 = A, D-145-2 = A.

-- L-ARGS for workspace-exec-collect: run_id, wait_ms, cancel; nothing else.
export func collectArgKeyAllowed(k: string) -> bool ! {}
ensures { result == (k == "run_id" || k == "wait_ms" || k == "cancel") }
tests [
  ("run_id", true),
  ("wait_ms", true),
  ("cancel", true),
  ("command", false),
  ("runId", false),
  ("op", false)
]
{
  k == "run_id" || k == "wait_ms" || k == "cancel"
}

-- run_id is 128 random bits as lowercase hex (mintExecLongRunID): one byte.
export func runIdByteOk(c: int) -> bool ! {}
ensures { result == ((c >= 48 && c <= 57) || (c >= 97 && c <= 102)) }
tests [
  (48, true),
  (57, true),
  (97, true),
  (102, true),
  (103, false),
  (65, false),
  (47, false)
]
{
  (c >= 48 && c <= 57) || (c >= 97 && c <= 102)
}

-- run_id length: exactly 32 bytes.
export func runIdLengthOk(n: int) -> bool ! {}
ensures { result == (n == 32) }
tests [
  (32, true),
  (31, false),
  (33, false),
  (0, false)
]
{
  n == 32
}

-- wait_ms: 0..8000 (ExecLongMaxWaitMS); the plan refuses outside, the Go
-- clamp in ExecLongManager.Collect stays as defence in depth.
export func waitMsOk(w: int) -> bool ! {}
ensures { result == (w >= 0 && w <= 8000) }
tests [
  (0, true),
  (8000, true),
  (8001, false),
  (-1, false)
]
{
  w >= 0 && w <= 8000
}

-- D-145-1 = A: start costs 1; collect costs 0 and is still recorded.
export func execLongCost(isStart: bool) -> int ! {}
ensures { result >= 0, result <= 1, result == (if isStart then 1 else 0) }
tests [
  (true, 1),
  (false, 0)
]
{
  if isStart then 1 else 0
}
```

In the shipped modules `execLongCost` becomes each module's literal cost (start 1, collect 0); `collectArgKeyAllowed` is collect's `argKeyAllowed` (the name the shared-core gate expects, `verify_ail.sh:337`); start's `argKeyAllowed` is exec.ail's (`command`/`args`). The sprint must re-run `ailang check`, `ai-check` and `test` on the shipped files with the pinned v0.64.1 binary.

| M | scope | ≤ LOC (new logic) | done when |
|---|---|---|---|
| S2-M1 | `packages/se-tools/se_tools/exec_start.ail` (module `se_tools/exec_start`), modelled on `exec.ail`: shared core copied byte-identically (held by `TestSeToolsSharedCoreIsByteIdentical`, `setools_package_test.go:526`), the start plan with `"op":"start"`, cost 1, `main` tests pinning plan/refusal bytes; **plus its verify-gate manifests** (§6.3 group G) so the module is never a stray | 220 (+ ≈ 150 copied core) | `verify_ail.sh` green; module in `REQUIRED_VERIFIED` and `SE_TESTS` |
| S2-M2 | `exec_collect.ail` (module `se_tools/exec_collect`): the sketch's `collectArgKeyAllowed` (as `argKeyAllowed`), `runIdByteOk`, `runIdLengthOk`, `waitMsOk`; `"op":"collect"`, cost 0; refusals for bad `run_id` / `wait_ms` / non-bool `cancel`; plus its verify-gate manifests | 220 (+ ≈ 150 copied core) | as S2-M1 |
| S2-M3 | two descriptors in `packages/se-tools/transitions.json` (titles, polling guidance in the description: "start, keep working, collect with wait_ms ≤ 8000"; schemas with `run_id` `^[0-9a-f]{32}$`, `wait_ms` 0–8000; output schemas from `ExecLongStartResponse` / `ExecLongCollectResponse`) **and every census of §6.3 groups A–D in the same commit** (published 17 → 19; default stays 12) | 250 | `go test ./host/coordinator ./host/daemon ./cmd/...  -run 'SeTools\|Descriptor\|Preset\|EpisodeTool'` green |
| S2-M4 | grants and agent surface (§6.3 groups E–F): `worldToolAccess` rows; preset refusal "Workspace.ExecLong requires a preset profile" (beside `preset.go:448`); `session new` note (beside `session_new.go:683`); tool map line "Long runs -> workspace-exec-start / workspace-exec-collect (requires Workspace.ExecLong)" in `hosts_awareness.go:10-17` and `scripts/trial/trial.py:181-188` and `scripts/trial/testdata/launch_vectors.json`; both agy gate allow-lists (`hosts_awareness.go:247`, `mcp_stdio.go:416`) | 150 | grant/gate rows pass |
| S2-M5 | end-to-end proofs: real-srt long run (broker, CI linux), MCP start → collect through the daemon with real interpreter and tool binary (host/daemon), replay byte-equal with zero spawns, budget (start debits 1, collect debits 0), short `workspace-exec` still runs while the long pool is full; add the names to `ci.yml:273-276` (real-srt) and `ci.yml:593-633` (real-binary) | 250 | the S2 test plan passes; CI lists name every new real test |
| S2-M6 | docs: a QUICKSTART section after the `workspace-exec` section (`docs/QUICKSTART.md:1093-`): profile `long_timeout_ms`, the two `serve` flags, `--grant Workspace.ExecLong=worktree:N`, a curl start/collect walk, the restart behaviour (`abandoned`), the loopback limit (D-145-7); `docs/presets.md:55-58` "Workspace.ExecLong requires profile"; QUICKSTART's "twelve default" sentences stay (`:672`, `:903`); if §10's `serve` line shows the two long flags, extend both flag lists of `TestQuickstartSection10FlagsMatchTheCLI` (`quickstart_exec_test.go:103`, `:122`, H34) | 130 | `TestQuickstartAttendedStepsBoxMatchesSection9` unchanged and green |

**S2 acceptance criteria**

- **S2-AC1** (opt-in): with the default grants (`--preset se-tools` or `episode start`), `tools/list` shows exactly the twelve default tools; with `Workspace.ExecLong@worktree` added, it shows both new tools; with only that grant, it shows only them.
- **S2-AC2** (published): `world-publish` of the checked-in manifest yields exactly 19 names, `workspace-exec-start` at declared cost 1, `workspace-exec-collect` at declared cost 0, both `Workspace.ExecLong@worktree`.
- **S2-AC3** (AC2/AC3, CI linux): a real-srt long run of a profile command that writes a file and sleeps past `HandlerCap` finishes through start/collect; the live worktree is byte-identical; `worktree_delta` names only the written file; a write outside the snapshot, a read of `$HOME`, and a network connect each fail (negative controls, mirroring `TestExecSrtConfinementMatrix`).
- **S2-AC4** (AC6): replaying the start and every collect invocation returns byte-equal outputs and spawns nothing (spawn counter seam = 0).
- **S2-AC5** (budget): a grant of budget 1 admits one start and unlimited collects; a second start refuses on budget.
- **S2-AC6** (AC4): with the long pool full, a short `workspace-exec` call in another episode still returns its result.
- **S2-AC7** (AC7 via MCP): a collect with another episode's `run_id` returns a refusal.
- **S2-AC8**: every new real test is named in the matching CI list and passes there without SKIP.

**S2 test plan**

| test (file) | asserts | kills the mutation |
|---|---|---|
| `exec_start.ail` `main` inline tests (`ailang test`) | exact plan bytes incl. `"op":"start"`, cost 1; refusal for `cwd` key | plan emitting cost 0 / dropping `op` / admitting unknown keys |
| `exec_collect.ail` `main` + law inline tests | exact plan bytes, cost 0; refusals for 31-char / uppercase `run_id`, `wait_ms` 8001 / −1, `cancel:"yes"` | lenient `run_id` or `wait_ms` law; cost 1 on collect |
| `verify_ail.sh` `REQUIRED_VERIFIED` for both modules | each listed law `verified` by Z3 | a law edited outside the decidable fragment (becomes skipped) |
| `TestSeToolsPlansAdmittedByPlanLaw` (cases for both ids; cost 0 special-cased for collect at `:303`) | plan admitted by L3 against the descriptor triple | descriptor cost ≠ plan cost |
| `TestSeToolsSharedCoreIsByteIdentical` | the copied core is byte-identical | a drifted local copy of `pathOk` etc. |
| `TestSeToolsManifestPublishes` (`world-publish`, collect cost 0 special-cased at `:91`) | 19 names, effects and costs | a missing or mis-scoped descriptor |
| `TestSeToolsDescriptorCompaction` (`descriptorAddedIDs` + two `checkAddedDescriptor` cases) | schemas, triples, `transitionFnFile`, polling sentence in the description | descriptor drift |
| `TestSessionNewPresetEqualsDeclaredEffects` (ExecLong bucketed as opt-in like `history`) | `sePresetGrants` still equals the non-opt-in declared set | adding ExecLong to `sePresetGrants` (default-set change) |
| `TestEpisodeStartDefaultGrantsAndAllowedTools` (+ ExecLong arm) / `TestEpisodeToolEffectsMatchTheManifest` | default = 12 names; + ExecLong → both; only ExecLong → only the two | `worldToolAccess` rows missing or wrong effect |
| `TestPresetRefusesExecLongWithoutProfile` (`cmd/ailang-worldd`) | preset with ExecLong and no profile refuses | omitting the profile check |
| `TestAgyGatesAdmitExecLongTools` (`mcp_stdio_test.go`, via `checkAgyToolGates`) | both names `allow`, `exec-long-unlisted` `deny` | names missing from either gate's case list |
| `scripts/floor/test_arms.py` `WorldArmToolSet` | exact served set minus EIGHT incl. both; their access/declared triples | manifest/arm drift |
| `TestExecLongSrtStartCollect` (`host/broker`, real srt, CI linux) | S2-AC3 positives + live tree identical | settings rendered against the live worktree instead of the snapshot |
| `TestExecLongSrtConfinementMatrix` (`host/broker`, real srt) | write-outside / read-`$HOME` / network each fail | dropping the read fence or deny names from the rebased settings |
| `TestExecLongMCPEndToEnd` (`host/daemon`, real interpreter + tool binary) | start → `running`; collect with `wait_ms` → `finished` + result; entries committed for both | handler not bound / op dispatch swapped |
| `TestExecLongMCPGrantAndBudget` (`host/daemon`) | S2-AC5; S2-AC7 | collect declared cost 1; ownership unchecked |
| `TestExecLongReplayIsByteEqual` (`host/daemon`) | S2-AC4, spawn counter 0 | a replay path that dispatches the handler |
| `TestExecLongPoolFullShortExecStillRuns` (`host/daemon`) | S2-AC6 | long runs admitted through `procbound` |
| CI `ci.yml` greps | each new real test `--- PASS`, not `SKIP` | a test that silently skips on CI |

### 6.3 Enumeration sites — derived from row 273 S1 (#812, `51b5e804`) and S2 (#814, `8bde8441`)

Derivation: H20's two diffstats (39 files each). Files specific to those tools' own logic (`world_history.go`, `episode_context.go`, `worktree_diff.go`, `credentials.go`, projection wire-input, `coordinator.go` `WireInput`, `failure.go`, their design/sprint docs, `semantic-laws.json` binding) are **not** enumeration sites for row 145. Everything else they touched is listed here with the S2 milestone that edits it. "Count" = the exact value after S2.

| group | site (HEAD line) | touched by #812/#814 | row 145 edit | when |
|---|---|---|---|---|
| A descriptors | `packages/se-tools/transitions.json` | both | +2 entries | S2-M3 |
| A | `packages/se-tools/se_tools/exec_start.ail`, `exec_collect.ail` (new) | both (new `.ail`) | new | S2-M1/M2 |
| B published-name censuses | `host/daemon/setools_e2e_test.go:56-59` `seToolNames` | both | +2 (19) | S2-M3 |
| B | `cmd/ailang-worldd/cliwalk_e2e_test.go:41-45` `cliSeToolNames` | both | +2 (19) | S2-M3 |
| B | `host/coordinator/setools_package_test.go:262` `len(manifest) != 17`; `seToolsCases` (`:164-`) | both | `!= 19`, +2 cases; collect cost 0 at `:303` | S2-M3 |
| B | `cmd/world-publish/setools_manifest_test.go` `want` map (`:60-67`), scope switch (`:82-89`), `declared … Cost: 1` (`:91`) | both | +2, cost 0 for collect | S2-M3 |
| B | `host/coordinator/setools_descriptor_test.go:25` `descriptorAddedIDs` + `checkAddedDescriptor` cases | both | +2 ids, +1 case | S2-M3 |
| C default-set censuses (**must stay unchanged**) | `setools_e2e_test.go:51-54` `seDefaultToolNames`; `cliwalk_e2e_test.go:36-39`; QUICKSTART `:672`, `:903`; `quickstart_attended_test.go:76` | S1 touched `:76` | **no edit** (12) — any diff here is a review block | — |
| D grant/visibility tests | `cmd/ailang-worldd/episode_test.go` `TestEpisodeStartDefaultGrantsAndAllowedTools` (`:377`), `TestEpisodeToolEffectsMatchTheManifest` (`:428`) | both | + ExecLong arms | S2-M3 |
| D | `cmd/ailang-worldd/session_new_test.go:263` `TestSessionNewPresetEqualsDeclaredEffects` | both | bucket `Workspace.ExecLong` as opt-in | S2-M3 |
| D | `host/daemon/setools_descriptor_test.go` `TestSeToolsDescriptorLiveExactEight` grants | both | + ExecLong grant if its exact count covers all published tools | S2-M3 |
| D | `cmd/ailang-worldd/preset_test.go` | S1 | + refusal test | S2-M4 |
| E grant wiring | `cmd/ailang-worldd/episode.go:142-160` `worldToolAccess` | both | +2 rows `{Workspace.ExecLong, worktree}` | S2-M3 (with the descriptors: `TestEpisodeToolEffectsMatchTheManifest` re-derives it) |
| E | `cmd/ailang-worldd/preset.go:448`; `session_new.go:683` | — (row 140 precedent) | ExecLong-without-profile refusal / note | S2-M4 |
| E | `session_new.go:151-162` `sePresetGrants`; `episode.go:425-437` | — | **no edit** (opt-in, §4.10 A10) | — |
| F agent surface | `cmd/ailang-worldd/hosts_awareness.go:10-17` `worldToolMap` and `:247` gate case | both | +1 map line; +2 names | S2-M4 |
| F | `cmd/ailang-worldd/mcp_stdio.go:416` gate case; `mcp_stdio_test.go` | both | +2 names; `TestAgyGatesAdmitExecLongTools` | S2-M4 |
| F | `scripts/trial/trial.py:181-188` `WORLD_TOOL_MAP`; `scripts/trial/testdata/launch_vectors.json` (3 `expected` strings) | both | +1 line each | S2-M4 |
| F | `scripts/floor/test_arms.py:66-96` | both | +2 names and triples | S2-M3 |
| G verify gate | `scripts/verify_ail.sh:177-` `LEG1_MODULES` (se-tools entries `:193-209`) | both | +2 paths | S2-M1/M2 |
| G | `scripts/verify_ail.sh:338-430` `REQUIRED_VERIFIED` | S2 | +2 entries (SE_CORE + new laws) | S2-M1/M2 |
| G | `scripts/verify_ail.sh:840` `SE_TEST_MODULES`; `SE_TESTS` dict (`:854-877`); `:907` `EXACT_SE_TESTS=911` | both | +2 modules; new exact total (measured by the sprint, not guessed) | S2-M1/M2 |
| G | `host/verifygate/module_manifest_gate_test.go:96` (`38`/`36`), `:221` marker (`36`), `:231` (`38`), `:335` (`36`), the listing (`:607-626`) | both | `40`/`38`, `38`, `40`, `38`, +2 lines | S2-M1/M2 |
| H CI sentinels | `.github/workflows/ci.yml:593-633` real-binary list | both | + `TestExecLongMCPEndToEnd`, `TestExecLongMCPGrantAndBudget`, `TestExecLongReplayIsByteEqual` | S2-M5 |
| H | `.github/workflows/ci.yml:273-276` real-srt list (not touched by #812/#814; the row-140 precedent for srt-backed tests) | — | + `TestExecLongSrtStartCollect`, `TestExecLongSrtConfinementMatrix` | S2-M5 |
| I docs | `docs/QUICKSTART.md` | both | new section | S2-M6 |
| I | `docs/presets.md:55-58` | — | one sentence | S2-M6 |
| I | `cmd/ailang-worldd/quickstart_exec_test.go:62` (bad-value arm), `:103`/`:122` (flag lists) | — (row 140 precedent for `serve` flags) | `--exec-long-*` bad values (S1-M5); flag lists only if the §10 line shows them (S2-M6) | S1-M5 / S2-M6 |
| J daemon registry | `host/daemon/workspace.go:85`, `:633`; `host/daemon/daemon.go` | both (their handlers) | ExecLong binding | **S1-M5** |
| J | `host/store/context_roots_test.go:113-114`; `host/broker/registry_publish_test.go:1210` | — (#783 precedent) | extend only if S1 adds a Background root or a spawn site; `agentrun.ProcessIdentity` spawns nothing (H15) | S1 |
| K law inventory | `design_docs/semantic-laws.json` | S2 (a Go drift test existed) | **no edit required**: no Go code repeats the new laws (the Go clamp is defence in depth, not a law mirror); `sources` covers no `packages/` file and the ratchet scope excludes `exec_long.go` (H25). If the sprint adds a Go mirror of `waitMsOk`, it adds a binding + drift test then | — |

## 7. Acceptance criteria (r0, mapped)

| r0 AC | proven by |
|---|---|
| AC1 no call exceeds D7; `TestProjection_NoDeadlineTampering` and budget pins unchanged | S1-AC1 + those existing tests unedited |
| AC2 244 s suite through start/collect | S2-AC3 (CI, short sleep past the cap) + **M6 attended** (the real 244 s / ~155 s suite) |
| AC3 confinement with negative controls | S2-AC3 |
| AC4 bounds | #783 (H3) + S2-AC6 |
| AC5 `kill -9` restart | S1-AC3, S1-AC4 |
| AC6 replay zero spawns | S2-AC4 |
| AC7 foreign run id refuses | #783 (H3) + S1-AC6 + S2-AC7 |

## 8. Decisions for Mark — RULED (D-WORLD-84, 2026-10-19: all A)

Kept as ruled; r1 adds no decision. Every r1 default in §4.10 is stated inside these rulings.

- **D-145-1 — Effect and budget.** **A (ruled):** a new effect, `Workspace.ExecLong`, with its own grant. Start costs 1; collect costs 0 and is recorded. (B: reuse `Workspace.Exec` with start costing K; C: reuse at cost 1.)
- **D-145-2 — Tool shape.** **A (ruled):** two tools, `workspace-exec-start` and `workspace-exec-collect` (with `wait_ms` and `cancel`). (B: three tools; C: one tool with `mode`.)
- **D-145-3 — Which commands may run long.** **A (ruled):** only those whose profile entry sets `long_timeout_ms` ≤ `--exec-long-max-ms` (default 30 min). (B: any command at one cap.)
- **D-145-4 — Which tree a long run sees.** **A (ruled):** an APFS snapshot at start, so the live worktree is never written by a long run. (B: live tree + `tree_changed_during_run`; C: live tree, writes refused while running.)
- **D-145-5 — Concurrency.** **A (ruled):** one long run per episode, and a process-wide pool of 2 outside procbound's 8. (B: N per episode.)
- **D-145-6 — Completion signal.** **A (ruled):** polling only in v1 (`collect` with `wait_ms` ≤ 8 s). (B: a daemon-written "run finished" entry + AG-UI CUSTOM name.)
- **D-145-7 — Loopback for test commands.** **A (ruled):** keep it denied, and file a separate row (premise V7/V8; candidate fixes: authenticate the GET routes then a per-command opt-in; per-episode network namespaces; loopback tests stay operator-run graders). (B/C: allow an opt-in now.)

## 9. Risks and residuals

- **R-145-1** (r0): a very large worktree may not clone fast off APFS; the copy fallback refuses over 512 MiB (`DefaultExecLongSnapshotMaxBytes`, `exec_long.go:63`) rather than blocking. Other repos' clone times and Linux reflink (r0 M0) were never measured (H30); they move to attended M6. #783 does not try `cp --reflink=auto` on Linux (`snapshotWorktreeDir` tries clone only on darwin, `:977`).
- **R-145-2** (r0, updated by §4.10 A3): polling commits ≈ 30 entries per 4-minute run, and every terminal collect repeats up to 2 × 64 KiB of stream text. Row 198's report should group a run's collects by `run_id`.
- **R-145-3** (r0): no partial output while running.
- **R-145-4** (r0): loopback tests stay operator-only until D-145-7's separate row lands; M6 measures what that leaves out.
- **R-145-5** (new): **Start's snapshot + digest can outlive the handler cap** on a large tree (H13). S1-M1 makes it refuse instead of spawning late, but a big tree then simply cannot start; the size cap (R-145-1) is the only lever. The digest of every file is O(tree bytes); not measured beyond V18's 73 MB.
- **R-145-6** (new): **linked-worktree snapshots share the live gitdir** (§4.10 A11). S1-M1's test decides whether `GIT_INDEX_FILE` isolation is needed; until it runs this is unproven.
- **R-145-7** (new): **`kill -9` orphan survival is still an assumption** until S1-M3's subprocess test runs (H30). If the child does *not* survive (e.g. srt reaps on parent death), `Recover` is still correct (dead pid → `abandoned`, no kill).
- **R-145-8** (new): the registry names filesystem paths that `Recover` deletes. S1-M3 confines deletion to `<state>/exec-cache/<ep>/` and `<state>/exec/`; a tampered registry file can at worst cause a refused delete, never a delete elsewhere. The state dir is operator-owned and already trusted by every other World store.
- **R-145-9** (new): the live daemon is not restarted and the transitions are not republished by the sprint. Until Mark does both, an attended agent cannot see the tools; S2's MCP tests run on test daemons only.

## 10. Dependants (r0, unchanged)

- **Row 196** (loop executors through World) cannot run the loop's own gate through World without this lane: P1, 244–518 s. Row 145's charter text names it the "Gate for R1 step 3 (the loop on World)".
- **Row 198** (`episode report`) should count a long run once: start, then terminal collect (join by `run_id`, §4.10 A2).
- **Row 188** (desktop) is where D-145-6 B's push signal would show.

## 11. Planner checklist (r1)

1. Plan **S1** first; it lands alone (S1-AC8). S2 starts from S1's merge.
2. Keep `go test` green per milestone: in S2 the census edits of §6.3 travel in the same commit as the descriptor/module that changes the count (S2-M1/M2 carry group G, S2-M3 carries A–E).
3. Re-measure `EXACT_SE_TESTS` and the verifygate counts from the shipped modules; do not compute them from this doc.
4. Validate every `.ail` against `~/.pinned-ailang/v0.64.1/ailang` (`AILANG_BIN` and `WORLD_PKG_AILANG_BIN`), never a dev build.
5. Out of scope: M6, `world-publish transitions`, restarting the live daemon, loopback (D-145-7), Linux reflink.

## 12. Quorum verification log

| reviewer | round | claim checked | command | observed | verdict |
|---|---|---|---|---|---|
