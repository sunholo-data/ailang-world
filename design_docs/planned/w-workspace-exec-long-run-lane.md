# w-workspace-exec-long-run-lane — long `workspace-exec` runs as a recorded start / collect pair, on a snapshot, inside the frozen D7 deadlines

**Status**: **r3** — 2026-12-04, iteration 482. Queue row 145. **r3 is the narrow-refinement carve-out** (controller-applied, the r2 re-quorum reviewers' own proposed fixes verbatim, on controller measurements H43–H44; §12 round r2): S1-M4 admits only `(start, cost 1)` and `(collect, cost 0)`; the private gitdir's index is built by `read-tree` from a `base_sha` captured **before** the clone, never copied from the live index. r2 answered the r1 pick-time quorum (BLOCKED, artifact `w-workspace-exec-long-run-lane-2026-12-04T01-42-53Z`, §12): a **launch gate** so no command runs before its process identity is durable (§4.11 A12), and a **private gitdir** so neither the child nor the broker's host-side git probes can touch, or be confused by, the live linked worktree's gitdir (§4.11 A13). Both rest on first-party measurements (H36–H41), not on S1 tests. r1 (2026-12-04, `e1193145`) revised r0 (2026-10-19, base `78f2860`) in place so that a sprint planner can plan the **remaining loop scope** directly from §6.
- **Designer (r1, r2):** `claude:claude-opus-5-5` — rotation fallback after `pi:ollama/kimi-k3:cloud` hit the Ollama weekly limit.
- **Base (r1):** ailang-world `dev` at `1e5851af`. Every H1–H35 row of §3 was measured there.
- **Base (r2):** branch `sprint/world-iter482-row145-exec-long` at `8e6337f9` (= `1e5851af` + this doc + the controller's H36–H38 probes; `git diff 1e5851af -- host cmd` is empty, so every r1 `file:line` still holds). H36–H38 were run by the controller; H39–H42 by the r2 designer.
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

**Estimate (r2, remaining loop scope)**: two slices, S1 ≈ 2 250 (r1: 1 700; + the private gitdir and the launch gate) and S2 ≈ 1 800 (r1: 1 750; + one real-srt gate test) changed lines including tests (§6). Each milestone ≤ ~250 LOC of new logic; S1 now has seven milestones (S1-M1, M1b, M2, M2b, M3, M4, M5); S2-M1/M2 also carry a byte-identical copy of exec.ail's contracted core (§6.2), which is copy, not new logic.

**Probe conditions**:
- r0's V-rows were run first-party on 2026-10-19 at `78f2860`; their scripts are banked in `design_docs/verification/world-row145-design-2026-10-19/`.
- r1's H-rows were run first-party on 2026-12-04 at `1e5851af` in a clean worktree. Only read-only commands, the targeted `go test ./host/broker -run 'TestExecLong|TestExecProfileLongTimeout'`, and the pinned `ailang check / ai-check / test` on a scratch sketch (since deleted) were run. No daemon was started or reached; no store, state dir or worktree outside this checkout was written.
- No full test suite was run for r1.
- r1 claims one `.ail` text: the §6.2 sketch, checked with the pinned binary (H24).
- r2's H36–H38 were run by the controller with the real `@anthropic-ai/sandbox-runtime@0.0.78` (its `dist/cli.js` sha256 `3c3092bd…d96e` = `ExecSandboxCLISHA256`, `host/broker/exec_sandbox.go:29`); the scripts and outputs are committed in `design_docs/verification/world-row145-design-2026-12-04/`. r2's H39–H41 were run by the designer with the same srt install, in `/private/tmp/iter482-probe{39,40}` fixtures and a scratch Go program; their scripts are reproduced in full in §3.4 (the designer may edit only this doc), and the scratch dir was deleted. No daemon, store or state dir was touched; no `go test` was run for r2.
- r2 changes no `.ail` text.

## 0. What r2 changes (answers the r1 quorum, §12)

| section | change |
|---|---|
| header | r2 status, r2 base `8e6337f9`, estimate |
| §3 | **§3.3 H36–H42 added** (controller H36–H38; designer H39–H42); **§3.4** H39–H41 scripts |
| §4.4 | Start's steps reordered: run intent → artifacts → gated spawn → durable identity → release |
| §4.10 | A11 rewritten with the measured result; points to A13 |
| §4.11 (new) | **A12 launch gate and run states** (astra); **A13 snapshot git isolation for the child and the host-side probes** (gemini) |
| §4A | rows for 4.4 "live worktree never written" and r0 M0 updated with H36–H39 |
| §5 | P-b: orphan survival measured (H37), no longer "presumed" |
| §6.1 | S1 re-cut into S1-M1, **M1b** (private gitdir), M2 (durable registry + states), **M2b** (launch gate), M3 (Recover per state), M4, M5; S1-AC2/AC3 rewritten; **S1-AC9, S1-AC10** added; test plan rows added/rewritten |
| §6.2 / §6.3 | S2-M5 adds `TestExecLongSrtLaunchGate` and lists the existing, never-CI-run `TestExecSrtIndexWriteRefused` (H42) in `ci.yml:273-276` |
| §9 | R-145-6 and R-145-7 rewritten as measured; **R-145-10…R-145-12** added |
| §12 | r1 quorum round recorded |
| §8 | unchanged, RULED |

## 0.1 What r1 changed (history)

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

### 3.3 r2 rows (base `8e6337f9`, 2026-12-04)

H36–H38 were run by the controller (scripts and full outputs in `design_docs/verification/world-row145-design-2026-12-04/`). H39–H41 were run by the r2 designer; the scripts are in §3.4. All srt arms use the real srt 0.0.78 `cli.js` whose sha256 equals `ExecSandboxCLISHA256` (`exec_sandbox.go:29`). Every settings file mirrors `renderExecSettings` (`exec_settings.go:91-125`) as `Start` calls it (`exec_long.go:480-490`): `denyRead=[operatorHome, stateDir, workspaceRoot]`, `allowRead=[snapshot, cache]`, `allowWrite=[snapshot, cache]`. In each fixture the source repo sits under the stand-in operator home (`$P/home/repo`) and the episode worktree under the stand-in workspace root (`$P/ws/ep1`), which is World's layout.

| H | claim | command (as run) | observed (trimmed) | control |
|---|---|---|---|---|
| H36 | **The child, under the fence as rendered, can neither read nor write the live linked worktree's gitdir** | `h36.sh`: `git worktree add` → `cp -c -R` clone; inside the clone, under srt, `git rev-parse --git-dir; git status --short; git add; git commit` | snapshot `.git` file: `gitdir: …/home/repo/.git/worktrees/ep1` (unchanged by the clone). **Arm 1 (as rendered):** four × `fatal: not a git repository: (null)`, `[rc=128]`; `ARM1 VERDICT: live gitdir UNCHANGED` (sha256 of the gitdir's `index` and `HEAD`) | **Arm 2 (reads allowed, writes still fenced):** `rev-parse` → `…/.git/worktrees/ep1`, `status` → `?? b.txt`, `git add` → `fatal: Unable to create '…/.git/worktrees/ep1/index.lock': Operation not permitted`, `ARM2 VERDICT: live gitdir UNCHANGED`. **Arm 3 (no sandbox):** `git add` in the clone → `ADDED`, `ARM3 VERDICT: live gitdir CHANGED`, and the live worktree shows `AD d.txt` |
| H37 | **A long run's process group survives a `kill -9` of the process that spawned it** | `h37.sh`: the parent spawns a child that calls `setpgrp` (as `Setpgid`, `exec_long.go:547`), then the parent is `kill -9`ed | `[own-pgid] VERDICT: child ALIVE after parent kill -9 (ppid now 1)` | `[same-pgid]` arm: also `ALIVE … (ppid now 1)`. Instrument: `kill -0 $parent` is checked after the kill and never printed `INSTRUMENT FAILURE` |
| H38 | **A stdin launch gate holds the command under real srt until released, and exits without running it on EOF, including when the only holder of the write end is `kill -9`ed** | `h38.sh`: `node cli.js --settings s.json -- /bin/sh -c "$GATE" world-exec /usr/bin/touch <marker>`, where `GATE='IFS= read -r g \|\| exit 125; [ "$g" = go ] \|\| exit 125; /usr/bin/env -i "$@"; exit $?'` (the trampoline of `handlers_exec.go:108` with a one-line gate prefixed) | **Arm B** (`</dev/null`): `rc=125`, `command did NOT run`. **Arm C** (stdin is a FIFO whose only writer is `bash -c 'exec 3>fifo; exec sleep 60'`, then `kill -9`ed while the child waits): `child waiting at gate (alive) before kill: yes` → `child exited rc=125` → `command did NOT run` | **Arm A** (`printf 'go\n' \|`): `rc=0`, `command RAN`. Instrument note (controller): the first Arm C run held the write end in **two** processes (a forked `sleep` inherited fd 3), so the child kept waiting; the committed script `exec`s the `sleep` so the holder is a single process. The gate is therefore only as strong as "the daemon is the sole holder of the write end" (H42 b) |
| H39 | **The broker's host-side git probes on a linked-worktree snapshot READ the live gitdir; with `GIT_OPTIONAL_LOCKS=0` they do not write it; a concurrent live commit makes them report changes the run never made; `GIT_INDEX_FILE` alone does not fix that; a private gitdir does** | `h39.sh` (§3.4): the delta probe's exact `status` argv and environment (`worktree_delta.go:274-283, 356`: `gitEnv()`, `-c core.fsmonitor=false -c core.quotePath=false status --porcelain=v1 -z --untracked-files=all --ignored=no --ignore-submodules=all`), run on the clone; arms P1, P1c, R, F1, F2 | **P1 (today's probe):** `rev-parse --absolute-git-dir` → `…/home/repo/.git/worktrees/ep1` (live gitdir is read); live `index`/`HEAD` sha `9a01473ccedd 9b002b02a766 -> 9a01473ccedd 9b002b02a766` (not written). **R (run writes nothing; live worktree commits an edit of `a.txt` and stages `new.txt` between the before and after probes):** before `[]` HEAD `751eeffdb331`; after `[ M a.txt\|AD new.txt\|]` HEAD `f972d25aad7a` → the delta would list `a.txt` modified and `new.txt` deleted, and the protected check would add `head-moved` (`exec_protected_check.go:66-67`). **F1 (`GIT_INDEX_FILE`=private copy only):** after `[M  a.txt\|]` → still wrong (HEAD is read live). **F2 (private gitdir: `commondir` → live common dir, `HEAD` = base sha recorded at snapshot time, `index` = private copy; `GIT_DIR` + `GIT_WORK_TREE` explicit):** before `[]` / after `[]`, HEAD `751eeffdb331` both times; live fingerprint unchanged across each probe (`cb5bcf7eabb3 → cb5bcf7eabb3`, `211dcd4929d8 → 211dcd4929d8`) | **P1c (positive control, `GIT_OPTIONAL_LOCKS` unset):** live index `9a01473ccedd -> ef719cb0fd04` — a host-side `git status` on the snapshot *does* write the live index when optional locks are on. **F2 positives:** after the run writes `run.txt` and edits `keep.txt`: `[ M keep.txt\|?? run.txt\|]`; `rev-parse --show-toplevel` = the snapshot (the `gitSnapshot` guard, `worktree_delta.go:333-339`, still holds); a `filter.x.clean` set in the live repo config is visible (`config --get-regexp ^filter\.` → `filter.x.clean`, rc=0), so the filter refusal (`worktree_delta.go:346-351`, `exec_protected_check.go:11-25`) still fires; `ls-tree -r <base>` resolves objects through `commondir` (`a.txt keep.txt`); with a live `index.lock` present the F2 probe still answers rc=0 |
| H40 | **`go test` and `go build` work inside the fence on a linked-worktree snapshot; `-buildvcs=false` is not needed there** | `h40.sh` (§3.4): a module committed in a linked worktree, cloned; under srt with H36 arm-1 settings and `TMPDIR`/`GOCACHE`/`GOPATH`/`HOME` in the cache (as `execWorldEnv` pins them, V19), `GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0` | **T1** `go test -count=1 ./...` → `ok scratch/ok 0.145s`, `[rc=0]`. **B1** `go build ./cmd/hello` (default `-buildvcs=auto`) → `[rc=0]`, 0 `vcs` lines in `go version -m`. **B2** `-buildvcs=false` → `[rc=0]`, 0 `vcs` lines | **B0** (same build unsandboxed in the linked snapshot): `[rc=0]`, **0** `vcs` lines — Go does not stamp a linked worktree at all, fence or not. **B3** (a plain repo with a `.git` *directory*, cloned the same way): unsandboxed 4 `vcs` lines, fenced 4 `vcs` lines — stamping works when there is something to stamp. First run, recorded: without `TMPDIR` in the cache every arm failed `mkdir /tmp/go-build…: operation not permitted` — the fence is live |
| H41 | Cost of one durable registry write on the rig (temp file + `Sync` + `rename` + directory `Sync`) | scratch Go program (§3.4), 30 samples in `os.MkdirTemp` | `durable write x30: min 8.338542ms p50 9.984667ms max 15.513709ms` | — (a cost, not a claim about behaviour; the volume was 96 % full) |
| H42 | Code facts r2 relies on | (a) `sed -n 194,196p host/broker/handlers_exec.go` ; `sed -n 480,490p host/broker/exec_long.go` ; `sed -n '70,74p;111,116p' host/broker/exec_settings.go` ; `sed -n 638,650p host/broker/handlers_exec_srt_test.go` ; `grep -n TestExecSrtIndexWrite .github/workflows/ci.yml` (b) `grep -n 'CloseOnExec\|O_CLOEXEC' $(go env GOROOT)/src/os/pipe_unix.go $(go env GOROOT)/src/os/pipe2_unix.go` (c) `grep -n 'Stdin' host/broker/exec_long.go` ; `sed -n 950,954p host/broker/exec_long.go` (d) `sed -n '503,519p;830,842p' host/broker/exec_long.go` ; `sed -n 274,283p host/broker/worktree_delta.go` ; `sed -n 46,67p host/broker/exec_protected_check.go` ; `sed -n 56p host/broker/exec_protected_record.go` (e) `sed -n 435,440p host/broker/exec_long.go` | (a) **parity:** the short handler renders `renderExecSettings{Worktree: cfg.Worktree …}` — the *live* linked worktree (`handlers_exec.go:194`); `Start` renders the same function with `Worktree: snapshotCanon` (`exec_long.go:480-481`); both get `DenyRead [OperatorHome, StateDir, WorkspaceRoot]`, `AllowWrite [Worktree, Cache]` (`exec_settings.go:113-115`) and the deny name `.git` under the worktree (`exec_settings.go:71`). The existing short-lane test `TestExecSrtIndexWriteRefused` ("linked-worktree metadata is outside the sandbox's allowWrite", `handlers_exec_srt_test.go:638-639`) pins arm 2's refusal for the short lane — **but it is not in CI's real-srt list** (0 hits in `ci.yml`; control: `TestExecSrtWorktreeDelta` is listed at `ci.yml:276`). (b) `os.Pipe`: `pipe2_unix.go:16` `syscall.Pipe2(p[0:], syscall.O_CLOEXEC)`; `pipe_unix.go:23-24` `syscall.CloseOnExec` on both ends (darwin). (c) `Start` sets no `cmdExec.Stdin` (0 hits; control: `cmdExec.Stdout`/`Stderr` set at `:544-545`), so today the child's stdin is `/dev/null`; `buildExecLaunch` hard-wires `execTrampoline` (`:950-953`). (d) both host-side probes run on the snapshot: `beginWorktreeDelta(ctx, snapshotCanon)` `:504`, `captureProtectedBaseline(…, snapshotCanon, …)` `:513`, `checkProtectedInRoot(ctx, snapshotCanon, …)` `:518` and again at `:835`, `run.probe.finish` `:841`; every git call uses `gitEnv()` (`worktree_delta.go:274-276`) with no `GIT_DIR`/`GIT_WORK_TREE`/`GIT_INDEX_FILE`, so git discovers the gitdir from the snapshot's `.git` file; the protected check compares `HEAD` to the baseline and adds `head-moved` (`exec_protected_check.go:66-67`); the baseline reads `rev-parse HEAD` (`exec_protected_record.go:56`). (e) the first run artifact today is `os.MkdirAll(runDir)` at `:436` | — (code reads) |

### 3.4 r2 designer scripts (H39–H41), reproduced in full

The designer may edit only this doc, so the scripts are kept here rather than banked beside H36–H38. They expect the srt install at `/tmp/iter482-srt` that H36 uses.

<details><summary><code>h39.sh</code> — host-side probes on a linked-worktree snapshot</summary>

```bash
#!/bin/bash
set -u
P=/private/tmp/iter482-probe39; rm -rf "$P"; mkdir -p "$P/home" "$P/ws" "$P/cache/runs/r1"
REPO="$P/home/repo"; WT="$P/ws/ep1"; SNAP="$P/cache/runs/r1/tree"; RUN="$P/cache/runs/r1"
G="git -c user.email=p@x -c user.name=p"
git init -q "$REPO"; echo a > "$REPO/a.txt"; echo k > "$REPO/keep.txt"; $G -C "$REPO" add . ; $G -C "$REPO" commit -q -m base
git -C "$REPO" worktree add -q "$WT" -b ep1
cp -c -R "$WT" "$SNAP"
GD="$REPO/.git/worktrees/ep1"
fp() { shasum -a 256 "$GD/index" "$GD/HEAD" | awk '{print substr($1,1,12)}' | tr '\n' ' '; }
GENV=(env -i PATH=/usr/bin:/bin:/opt/homebrew/bin LC_ALL=C GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_OPTIONAL_LOCKS=0 GIT_TERMINAL_PROMPT=0)
NOLOCKENV=(env -i PATH=/usr/bin:/bin:/opt/homebrew/bin LC_ALL=C GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_TERMINAL_PROMPT=0)
st() { "$@" git -C "$SNAP" -c core.fsmonitor=false -c core.quotePath=false status --porcelain=v1 -z --untracked-files=all --ignored=no --ignore-submodules=all | tr '\0' '|'; }
echo "snapshot .git file: $(cat "$SNAP/.git")"
echo "== P1 (probe as today, gitEnv incl. GIT_OPTIONAL_LOCKS=0) on the snapshot"
b=$(fp); echo "  rev-parse --git-dir: $("${GENV[@]}" git -C "$SNAP" rev-parse --absolute-git-dir)"
echo "  status: [$(st "${GENV[@]}")]"; a=$(fp); echo "  live gitdir fp $b -> $a"; [ "$a" = "$b" ] && echo "  P1 VERDICT: live gitdir NOT written (but it is READ: git-dir above)" || echo "  P1 VERDICT: live gitdir WRITTEN"
echo "== P1c (positive control: same status WITHOUT GIT_OPTIONAL_LOCKS=0)"
b=$(fp); echo "  status: [$(st "${NOLOCKENV[@]}")]"; a=$(fp); echo "  live gitdir fp $b -> $a"; [ "$a" = "$b" ] && echo "  P1c VERDICT: live gitdir NOT written" || echo "  P1c VERDICT: live gitdir WRITTEN (index refresh) by a host-side status on the snapshot"
echo "== R (race): the run writes nothing; the LIVE worktree edits+commits a.txt and stages new.txt between the before and after probes"
s0=$(st "${GENV[@]}"); h0=$("${GENV[@]}" git -C "$SNAP" rev-parse HEAD)
echo z >> "$WT/a.txt"; $G -C "$WT" commit -q -am live-edit; echo n > "$WT/new.txt"; git -C "$WT" add new.txt
s1=$(st "${GENV[@]}"); h1=$("${GENV[@]}" git -C "$SNAP" rev-parse HEAD)
echo "  before status [$s0] HEAD ${h0:0:12}"; echo "  after  status [$s1] HEAD ${h1:0:12}"
[ "$s0" = "$s1" ] && echo "  R VERDICT: snapshot probe output STABLE" || echo "  R VERDICT: snapshot probe output CHANGED although the run wrote nothing"
[ "$h0" = "$h1" ] && echo "  R VERDICT: snapshot HEAD stable" || echo "  R VERDICT: snapshot HEAD MOVED with the live branch (protected check would say head-moved)"
echo "== F1 (GIT_INDEX_FILE private copy only) — reset fixture"
git -C "$WT" reset -q --hard HEAD~1; rm -f "$WT/new.txt"; rm -rf "$SNAP"; cp -c -R "$WT" "$SNAP"
cp "$GD/index" "$RUN/index.priv"; base=$(git -C "$WT" rev-parse HEAD)
s0=$(st "${GENV[@]}" GIT_INDEX_FILE="$RUN/index.priv")
echo z >> "$WT/a.txt"; $G -C "$WT" commit -q -am live-edit; echo n > "$WT/new.txt"; git -C "$WT" add new.txt
s1=$(st "${GENV[@]}" GIT_INDEX_FILE="$RUN/index.priv")
echo "  before [$s0]"; echo "  after  [$s1]"; [ "$s0" = "$s1" ] && echo "  F1 VERDICT: STABLE" || echo "  F1 VERDICT: CHANGED (HEAD still read from the live gitdir)"
echo "== F2 (private gitdir: commondir -> live common dir, HEAD = recorded base sha, index = private copy; GIT_DIR+GIT_WORK_TREE explicit) — reset fixture"
git -C "$WT" reset -q --hard HEAD~1; rm -f "$WT/new.txt"; rm -rf "$SNAP" "$RUN/gitdir"; cp -c -R "$WT" "$SNAP"
base=$(git -C "$WT" rev-parse HEAD); PG="$RUN/gitdir"; mkdir -p "$PG"
printf '%s\n' "$REPO/.git" > "$PG/commondir"; printf '%s\n' "$base" > "$PG/HEAD"; cp "$GD/index" "$PG/index"
F2=("${GENV[@]}" GIT_DIR="$PG" GIT_WORK_TREE="$SNAP")
lb=$(fp); s0=$(st "${F2[@]}"); h0=$("${F2[@]}" git -C "$SNAP" rev-parse HEAD); la=$(fp)
echo "  live fp across before-probe: $lb -> $la"
echo z >> "$WT/a.txt"; $G -C "$WT" commit -q -am live-edit; echo n > "$WT/new.txt"; git -C "$WT" add new.txt
lb=$(fp); s1=$(st "${F2[@]}"); h1=$("${F2[@]}" git -C "$SNAP" rev-parse HEAD); la=$(fp)
echo "  live fp across after-probe:  $lb -> $la"
echo "  before [$s0] HEAD ${h0:0:12}"; echo "  after  [$s1] HEAD ${h1:0:12}"
[ "$s0" = "$s1" ] && [ "$h0" = "$h1" ] && echo "  F2 VERDICT: STABLE (status and HEAD)" || echo "  F2 VERDICT: CHANGED"
echo "  F2 positive: the run writes run.txt and edits keep.txt in the snapshot"
echo r > "$SNAP/run.txt"; echo kk >> "$SNAP/keep.txt"; echo "  after-run status [$(st "${F2[@]}")]"
git -C "$REPO" config filter.x.clean cat
echo "  config --get-regexp ^filter\\. via private gitdir: [$("${F2[@]}" git -C "$SNAP" config --null --get-regexp '^filter\.' | tr '\0' '|')] rc=$?"
git -C "$REPO" config --unset filter.x.clean
echo "  F2 ls-tree via private gitdir (objects through commondir): $("${F2[@]}" git -C "$SNAP" ls-tree -r --name-only "$base" | tr '\n' ' ')"
touch "$GD/index.lock"; echo "  status rc: $(st "${F2[@]}" >/dev/null; echo $?) out=[$(st "${F2[@]}")]"; rm -f "$GD/index.lock"
# separately run: env -i PATH=… GIT_DIR=$PG GIT_WORK_TREE=$SNAP git -C $SNAP rev-parse --show-toplevel  →  /private/tmp/iter482-probe39/cache/runs/r1/tree
```
</details>

<details><summary><code>h40.sh</code> — Go inside the fence on a linked-worktree snapshot</summary>

```bash
#!/bin/bash
set -u
SRT=/tmp/iter482-srt/node_modules/@anthropic-ai/sandbox-runtime/dist/cli.js
P=/private/tmp/iter482-probe40; rm -rf "$P"; mkdir -p "$P/home" "$P/ws" "$P/state" "$P/cache/gocache" "$P/cache/gopath" "$P/cache/tmp"
REPO="$P/home/repo"; WT="$P/ws/ep1"; SNAP="$P/cache/runs/r1/tree"
G="git -c user.email=p@x -c user.name=p"
git init -q "$REPO"; mkdir -p "$REPO/cmd/hello" "$REPO/ok"
printf 'module scratch\n\ngo 1.21\n' > "$REPO/go.mod"
printf 'package main\n\nfunc main() { println("hi") }\n' > "$REPO/cmd/hello/main.go"
printf 'package ok\n\nfunc Two() int { return 2 }\n' > "$REPO/ok/ok.go"
printf 'package ok\n\nimport "testing"\n\nfunc TestTwo(t *testing.T) { if Two() != 2 { t.Fatal("two") } }\n' > "$REPO/ok/ok_test.go"
$G -C "$REPO" add . ; $G -C "$REPO" commit -q -m base
git -C "$REPO" worktree add -q "$WT" -b ep1; mkdir -p "$(dirname "$SNAP")"; cp -c -R "$WT" "$SNAP"
GOBIN=$(command -v go)
cat > "$P/s.json" <<J
{"filesystem":{"denyRead":["$P/home","$P/state","$P/ws"],"allowRead":["$SNAP","$P/cache"],"allowWrite":["$SNAP","$P/cache"],"denyWrite":[]},"network":{"allowedDomains":[],"deniedDomains":[]}}
J
ENVS="HOME=$P/cache TMPDIR=$P/cache/tmp GOCACHE=$P/cache/gocache GOPATH=$P/cache/gopath GOTOOLCHAIN=local CGO_ENABLED=0 GOPROXY=off GOTELEMETRY=off PATH=$(dirname "$GOBIN"):/usr/bin:/bin"
run() { (cd "$SNAP" && node "$SRT" --settings "$P/s.json" -- /bin/sh -c "/usr/bin/env -i $ENVS $*" 2>&1 | tail -4; echo "  [rc=${PIPESTATUS[0]}]"); }
echo "== T1"; run go test -count=1 ./...
echo "== B1"; run go build -o "$P/cache/hello" ./cmd/hello
echo "== B2"; run go build -buildvcs=false -o "$P/cache/hello2" ./cmd/hello
echo "== B0"; (cd "$SNAP" && env -i $ENVS go build -o "$P/cache/hello0" ./cmd/hello; echo "  [rc=$?]")
for b in hello0 hello hello2; do echo "  $b vcs lines: [$(go version -m "$P/cache/$b" | grep -c 'vcs')]"; done
echo "== B3"; PLAIN="$P/home/plain"; SNAP2="$P/cache/runs/r2/tree"; mkdir -p "$(dirname "$SNAP2")"
cp -R "$REPO" "$PLAIN"; rm -rf "$PLAIN/.git"; git init -q "$PLAIN"; $G -C "$PLAIN" add .; $G -C "$PLAIN" commit -q -m base
cp -c -R "$PLAIN" "$SNAP2"; sed "s|$SNAP|$SNAP2|g" "$P/s.json" > "$P/s2.json"
(cd "$SNAP2" && env -i $ENVS go build -o "$P/cache/plain0" ./cmd/hello; echo "  unsandboxed rc=$? vcs lines: [$(go version -m "$P/cache/plain0" | grep -c vcs)]")
(cd "$SNAP2" && node "$SRT" --settings "$P/s2.json" -- /bin/sh -c "/usr/bin/env -i $ENVS go build -o $P/cache/plain1 ./cmd/hello" 2>&1 | tail -3; echo "  fenced rc=${PIPESTATUS[0]} vcs lines: [$(go version -m "$P/cache/plain1" 2>/dev/null | grep -c vcs)]")
```
</details>

<details><summary>H41 — durable-write cost (Go)</summary>

```go
// for i in 0..29: open tmp 0600 O_TRUNC; Write; f.Sync(); Close; os.Rename(tmp, r.json);
// open dir; d.Sync(); Close — record time.Since(t0); print min / p50 / max of the 30.
```
</details>

### 3.5 r3 rows (controller, 2026-12-04, for the r2 re-quorum objections)

Scripts and full outputs: `design_docs/verification/world-row145-design-2026-12-04/h43.sh`, `h43.out.txt` (real `@anthropic-ai/sandbox-runtime@0.0.78`, `dist/cli.js` sha256 = `ExecSandboxCLISHA256`).

| # | claim | command | observed |
|---|---|---|---|
| H43 | after the launch gate consumes `go\n` and the write end closes, the launched command sees an immediately-EOF stdin (as `/dev/null` gave it before) | `printf 'go\n' \| node cli.js --settings s.json -- /bin/sh -c "$GATE" world-exec /bin/sh -c 'wc -c'`; control `printf 'go\nXYZ'` | `stdin_bytes_after_release=0`, rc=0; control `stdin_bytes_after_release=3` (the instrument reads stdin) |
| H44a | the private index can be built with **no** live index file | linked worktree, `rm <gitdir>/index`; `GIT_DIR=pg git read-tree $base`; `git status --porcelain` with `GIT_DIR=pg GIT_WORK_TREE=snap` | live status with index removed `?? a.txt ?? b.txt D  a.txt D  b.txt`; `read-tree rc=0`; private status `[]` |
| H44b | `base_sha` captured before the clone + `read-tree` is immune to a live stage + commit between capture and clone | capture `base`; live `add` + `commit` a.txt; `cp -c -R`; private gitdir; status before/after a run write | before `[ M a.txt ]`, after `[ M a.txt ?? run.txt ]` → delta = `run.txt`; copied-index control: `M  a.txt` staged against pinned HEAD (live HEAD `0dfa3675` vs pinned `c6f700fd`) |
| H44d | an unborn HEAD is detectable | `git worktree add --orphan`; `git rev-parse --verify HEAD` | rc=128 |
| H44e | today's live probe does not refuse on an unborn HEAD; a symbolic private HEAD to a never-existing ref with no index lists the same | live `git status --porcelain --untracked-files=all`; private `HEAD`=`ref: refs/world-exec/unborn`, no index | live `[?? x.txt]`; private before `[?? x.txt]`, after `[?? run.txt ?? x.txt]` |

## 4. Design (r0, RULED by D-WORLD-84 — kept; r1 amendments in §4.10; r2 amendments in §4.11)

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
- **r2 order of Start (§4.11 A12, A13)** — the r0 steps above stay; r2 fixes where the durable records and the gate sit among them:
  1. gate profile and grammar; verify the stack; `prepareCache` (the shared episode cache is not a run artifact);
  2. **persist the run intent** `<state>/exec-runs/<ep>/<run_id>.json` `status:"intent"` naming every artifact the run will create (temp + `Sync` + rename + directory `Sync`) — *before* the first run artifact (today `os.MkdirAll(runDir)`, `exec_long.go:436`, H42 e);
  3. **for a linked worktree, capture `base_sha` BEFORE cloning** (r3, A13 step 2); snapshot the worktree; **build the private gitdir** `<state>/exec-runs/<ep>/<run_id>.gitdir/` with its index from `read-tree base_sha` (A13 step 3, r3); digest; render settings; take the before probes **through the private gitdir**;
  4. **spawn the gated child**: the trampoline is `execLongTrampoline` = the H38 gate prefixed to `execTrampoline`; its stdin is the read end of an `os.Pipe` whose write end only the daemon holds;
  5. **persist `gated`** with `pid`, `pgid`, `birth` (`agentrun.ProcessIdentity`, H15);
  6. **persist `running`**;
  7. **release**: write `go\n` to the pipe and close the write end;
  8. register in memory, start the supervisor, return.
- A failure, refusal or a done ctx at any step from 4 to 7 kills the group, closes the write end, reaps it, removes the staged artifacts and the registry entry, and returns. The command never ran, because the release (step 7) is the last step. H41 puts the three durable writes at ≈ 30 ms (p50 ≈ 10 ms each) out of the 10 s handler cap.

### 4.5 Bounds and concurrency

- Wall clock `long_timeout_ms` from spawn → group kill → `timed_out`. Same head/tail capture and 64 MiB runaway kill (V13). Terminal results written to the run registry (§4.7).
- One running long run per episode; a process-wide pool `--exec-long-max-concurrent`, outside procbound's 8 slots (V12).

### 4.6 `worktree_delta` and the protected-path proof

- Delta taken on the snapshot between start and end of run. Protected proof: every protected file in the snapshot is byte-identical to the start.

### 4.7 Restart, cleanup, cancellation

- **Run registry:** `<state>/exec-runs/<ep>/<run_id>.json` (0600), written at spawn: `{pgid, pid, process start time, snapshot path, deadline, start_entry}` plus the terminal result once there is one. *(Amended §4.11 A12: written as `intent` before the first run artifact, then `gated` and `running` before the release; never only "at spawn".)*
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
| A6 | Start overrunning its ctx | not considered | no `ctx.Err()` check; copy fallback and digest ignore ctx (H13) | **fix in S1**: thread ctx into `copySnapshotTree` / `computeSnapshotDigest` (S1-M1); refuse (and clean up) if `ctx.Err() != nil` immediately before `cmdExec.Start()` (`exec_long.go:549`) **and, r2, again before the release** (S1-M2b, §4.11 A12) | AC1 (no call exceeds D7) and G5 (no unexplained run): a spawn after the caller's deadline is a run nobody holds an id for that still occupies the episode slot for up to 30 min |
| A7 | terminal runs held forever | not considered | `m.runs` is never pruned (H12) | **fix in S1**: drop terminal runs from memory 24 h after they end (r0 §4.7's retention); the registry keeps answering; registry files older than 24 h after end are deleted at `Recover` | G4 (bounded) |
| A8 | `wait_ms` out of range | 0–8 000 | the manager clamps (`:642-647`) | the **plan refuses** outside 0–8 000 (sketch `waitMsOk`, §6.2; descriptor `minimum/maximum`); the Go clamp stays as defence in depth | D-145-6 = A says ≤ 8 s; refusing is the se-tools convention (never silently drop) |
| A9 | real srt | M2: "real srt for one run" | stub node + fake srt only (H14) | **S2-M5** adds one real-srt long run on CI linux (copy fallback path, since `cp -c` is darwin-only, `exec_long.go:977`) and lists it in `ci.yml:273-276` | confinement parity is G2 |
| A10 | grants and presets | "the `session new` preset" | n/a | **opt-in only**, as rows 272/273: `Workspace.ExecLong` is **not** added to `sePresetGrants` (`session_new.go:151-162`), so `--preset se-tools` and `episode start`'s default set stay the twelve default tools (H16, H19). An operator grants it with `--grant Workspace.ExecLong=worktree:N` (accepted by `parseGrant` today, H16) or a preset's `grants` list. A preset or `session new` holding `Workspace.ExecLong` without a profile is refused/noted exactly like `Workspace.Exec` (`preset.go:448-449`, `session_new.go:683-684`). Apps (`host/appmanifest`) do not get it in this row | the task's constraint (default set unchanged); D-145-1 = A gives the effect "its own grant", which opt-in honours |
| A11 | linked-worktree snapshots | not considered | APFS `cp -c -R` copies a linked worktree's `.git` **file** unchanged (H36). **Measured r2:** the *child*, under the fence as rendered, can neither read nor write the live gitdir (H36 arm 1). Even with reads re-opened it cannot write it (arm 2). The *broker's host-side probes* on the snapshot do read it: they follow the `.git` file to the live gitdir (H39 P1), and they would write the live index without `GIT_OPTIONAL_LOCKS=0` (P1c). When the live worktree commits or stages during the run, they report changes the run never made, and the protected check adds `head-moved` (H39 R). r1's fallback, `GIT_INDEX_FILE` for the probe only, does **not** fix this (H39 F1). #783 tests only a `git init` repo (H14) | **superseded by §4.11 A13** (private gitdir for every host-side probe; the child's isolation stated with parity to the short lane) | G2/G3: "never changes the live worktree" and "the delta is what the run wrote" must hold for the real episode layout |

### 4.11 r2 amendments (the r1 quorum's two objections, §12)

Neither amendment changes an effect, a tool shape, the long-capable rule, the snapshot rule, the limits, polling or loopback, so both stay inside D-WORLD-84. A12 is the mechanism behind G5 ("no orphan process and no unexplained run"). A13 is the mechanism behind D-145-4 = A ("the live worktree is never written by a long run") and G3 (a truthful delta).

#### A12 — launch gate and run states (answers codex:gpt-6.2-astra)

**The defect r1 had.** S1-M2 wrote the registry *after* `cmdExec.Start()`. A daemon death between the two leaves a child that runs the command, and nothing records its pid, process group or birth. H37 shows such a group outlives the daemon (reparented to pid 1), so G5 and S1-AC2 were broken.

**The gate.** H38 measured the mechanism under real srt.
- `execLongTrampoline = "IFS= read -r g || exit 125; [ \"$g\" = go ] || exit 125; " + execTrampoline`.
- `buildExecLaunch` (`exec_long.go:950-953`) gains a trampoline parameter. The short lane keeps passing `execTrampoline` and is byte-unchanged. The gate is part of the `sh -c` script the daemon builds, never part of the profile's argv, so no profile can remove or satisfy it.
- `cmdExec.Stdin` = the read end of `os.Pipe()`. The parent closes its copy of the read end after `Start` and keeps only the write end.
- **Sole-writer guarantee.** `os.Pipe` creates both ends close-on-exec (`pipe2(O_CLOEXEC)` on linux, `CloseOnExec` on darwin; H42 b). `os/exec` dup2s only the read end, as the child's fd 0. Nothing else the daemon spawns (`runBounded` git probes, short exec children, other long runs) inherits the write end. The write end must **never** be placed in `ExtraFiles` or created with `syscall.Pipe` without `CloseOnExec`. `TestExecLongLaunchGateSoleWriter` pins this: H38's instrument note shows a second holder defeats the gate.
- **Release** = write `go\n`, then close the write end. The pipe buffers the line, so the release does not wait for srt to boot. A child that reads anything but `go`, or reaches EOF, exits 125 without running the command (H38 B, C).

**The bounded timeout the reviewer asks for.**
- *Daemon alive:* the gated child is bounded by `Start`'s ctx. If the ctx is done, or any step between spawn and release fails, `Start` kills `-pgid`, closes the write end, reaps under the existing `reapAfterKill` bound (`pipeCloseGrace`, ≤ 2 s, H27), removes the staged artifacts and the registry entry, and returns. A gated child is never left waiting while the daemon is alive.
- *Daemon dead:* the kernel closes the daemon's fds, the gate reads EOF and exits 125 (H38 C, measured < 10 s at 0.5 s polling).
- **No shell-side timeout is needed, and none is added.** EOF is the timeout. A `read -t` would add a second clock that can only fire after the daemon is already gone, which EOF already covers.

**States and what `Recover` does with each.** Writes are durable: temp + `Sync` + rename + directory `Sync`; H41: p50 ≈ 10 ms each. The ordering rule is persist-before-act, so a record never understates what happened.

| status | written | carries | the command may have run? | `Recover` |
|---|---|---|---|---|
| `intent` | before the first run artifact | `run_id, episode, command, argv, staged: {run_dir, settings_path, gitdir}`, `created_at_ms` | **no**: release follows `running` | no pid to signal; any child spawned before the crash got no release and exits 125 on EOF (H38 C). Remove the staged artifacts (confined, R-145-8) → `abandoned` / "daemon restarted before launch" |
| `gated` | after `Start()`, before `running` | + `pid, pgid, birth`, `spawned_at_ms` | **no**: release follows `running` | `kill -pgid` **only if** `processIdentity(pid) == (birth, true)`; wait `procbound.GroupEmpty` bounded; remove the artifacts → `abandoned` / "daemon restarted before launch". Killing is safe: the child waits at the gate and would exit 125 by itself |
| `running` | after `gated`, **before** the release byte | + `started_at_ms, cap_ms, deadline_ms` | yes, or exited 125 at the gate if the daemon died between this write and the release | as r1: kill on birth match; remove the artifacts → `abandoned` / "daemon restarted" |
| `finished` / `timed_out` / `cancelled` / `abandoned` | by `superviseRun` before `close(run.done)`, or by `Shutdown`/`Recover` | + `reason, elapsed_ms, result?` | — | load into the read-only index; delete when ended > 24 h ago |

- Stray `.*.tmp` files in `exec-runs/<ep>/` (a crash during a write) are removed by `Recover`.
- No artifact can exist without at least an `intent` entry naming it, because `intent` precedes the first `MkdirAll`.

**Why two writes (`gated`, then `running`) and not one.** With one write before the release, a crash between `Start()` and that write would leave an `intent` entry while a gated child is alive. That child would still exit on EOF, but `Recover` could not kill it or check its group, which is the reviewer's exact concern. With `gated` written first, every child that might ever receive a release has a durable identity, and every `gated` entry provably never ran its command.

#### A13 — snapshot git isolation for the child AND the host-side probes (answers gemini-4-carbon)

**(a) The child — isolated by the rendered fence. This is a statement of fact, not a new mechanism.**
- *Writes:* `allowWrite` is `[snapshot, cache]` (`exec_settings.go:115`), and the live gitdir `<repo>/.git/worktrees/<ep>` is in neither. So `git add`/`commit` inside a long run fail `index.lock: Operation not permitted`, wherever the source repo lives (H36 arm 2).
- *Reads:* the source repo lives under the operator home, which is in `denyRead` (`exec_settings.go:113`). So git inside a long run cannot even resolve the gitdir: `fatal: not a git repository: (null)` (H36 arm 1). Reads would be re-opened only by a profile `read_root` that covers the source repo, as `testExecIndexWrites` does on purpose (`handlers_exec_srt_test.go:662`). Writes stay refused even then (arm 2).
- *Its own pointer:* the snapshot's `.git` file is a World deny name (`exec_settings.go:71`, rendered against the snapshot), so the child cannot redirect it.
- **Parity with the short lane.** Both lanes call `renderExecSettings` and differ only in `Worktree`: the live linked worktree for the short lane (`handlers_exec.go:194`), the snapshot for the long one (`exec_long.go:480-481`). The short lane's `.git` file names the same live gitdir under the same `denyRead`. So git is exactly as unavailable inside a long run as inside a short one. The short lane's own real-srt pin of this, `TestExecSrtIndexWriteRefused` (`handlers_exec_srt_test.go:638-650`), exists but is **not in CI's real-srt list** (H42 a). S2-M5 adds it beside the new long-lane test.
- **Residual for profiles (measured, H40):** `go test` and `go build` work inside a long run on a linked-worktree snapshot. Go never VCS-stamps a linked worktree, fenced or not (B0: 0 `vcs` lines), so `-buildvcs=false` is **not** needed. Commands that themselves call git (`git describe`, a `make` target using `git rev-parse`, `verify_ail.sh` steps that read git) fail inside the lane, as they do in the short lane today. `verify_ail.sh`'s behaviour in the lane is **UNMEASURED** and goes to attended M6.

**(b) The broker's host-side probes — a private gitdir per run.**
- **The defect (H39).** Every host-side git call (`beginWorktreeDelta`, `captureProtectedBaseline`, `checkProtectedInRoot` before and after, `probe.finish`; H42 d) runs unsandboxed on the snapshot. With no `GIT_DIR`, git follows the snapshot's `.git` file to the **live** gitdir:
  - it reads the live index and HEAD (P1);
  - it would write the live index if `GIT_OPTIONAL_LOCKS=0` were ever dropped (P1c, positive control);
  - when the episode commits or stages during the run, the after-probe compares the unchanged snapshot to the moved index/HEAD and reports phantom `modified`/`deleted` paths plus `head-moved` (R).
- **The mechanism (H39 F2), at Start step 3,** when the live worktree's `.git` is a regular file:
  1. resolve the live gitdir and common dir with `git rev-parse --absolute-git-dir --git-common-dir` (read-only, `gitEnv`) against the **live** worktree;
  2. read the base commit **before cloning the worktree** (r3, gemini-4-carbon r2 fix (2) verbatim: "capture `base_sha` BEFORE cloning, clone the worktree, and construct `$PG/index` deterministically from `git --git-dir=$PG --work-tree=$SNAP read-tree $base_sha`"): `git rev-parse --verify HEAD` → `base_sha`;
  3. after the clone, create `<state>/exec-runs/<ep>/<run_id>.gitdir/` (0700) holding `commondir` (absolute live common dir) and `HEAD` (`base_sha`, detached), then build `index` with `GIT_DIR=<private gitdir> GIT_WORK_TREE=<snapshot> git read-tree <base_sha>` — **the live index is never read or copied** (r2's byte copy is withdrawn: copied after the clone it could reflect live staging the snapshot's files do not, the torn state gemini-4-carbon named). Measured (H44): a live linked worktree with **no index file** gives a clean private status (H44a); a live stage + commit **between the `base_sha` capture and the clone** leaves the changed path in both the before and the after listing, so the delta is only the run's own write (H44b; the copied-index control shows the skew, `M  a.txt` staged against the pinned HEAD). **Unborn HEAD** (`rev-parse --verify HEAD` rc=128, H44d): gemini-4-carbon's fix (1) asks to match today's behaviour — measured, today's probe does *not* refuse on an unborn HEAD, it lists every file untracked (`worktree_delta.go:265-269` takes the git basis whenever `.git` exists) — so the private gitdir gets a symbolic `HEAD` (`ref: refs/world-exec/unborn`, a ref that never exists) and **no index**, which lists exactly as today (H44e: before `[?? x.txt]`, after `[?? run.txt ?? x.txt]`);
  4. record `base_sha` and the gitdir path in the `intent` entry's `staged` set.
- Every host-side git call for that run gets `GIT_DIR=<private gitdir>` and `GIT_WORK_TREE=<snapshot>` on top of `gitEnv()`, which keeps `GIT_OPTIONAL_LOCKS=0`.
- **What this gives (H39 F2):**
  - before and after outputs are stable across a live commit + stage;
  - HEAD is pinned at `base_sha`;
  - the live gitdir fingerprint is unchanged by each probe;
  - the run's own writes still show (`[ M keep.txt|?? run.txt|]`);
  - `--show-toplevel` is the snapshot, so `gitSnapshot`'s guard (`worktree_delta.go:333-339`) holds;
  - repo filters are still seen through `commondir`, so the filter refusals still fire;
  - a live `index.lock` does not disturb it.
- **Why the private gitdir lives in the state dir, not the run dir.** The run dir `<cache>/runs/<id>/` is inside the child's `allowWrite` (`exec_long.go:430-438` + `exec_settings.go:115`). A private gitdir there would let the child rewrite `commondir`/`HEAD`/`index`, i.e. steer an *unsandboxed* host git. The state dir is in the child's `denyRead` and outside its `allowWrite` (`exec_settings.go:113-115`).
- **Why not `GIT_INDEX_FILE` alone** (r1's fallback and the reviewer's example): H39 F1 shows HEAD is still read live (`[M  a.txt|]` after a live commit). **Why not rewrite the snapshot's `.git` file:** it is a deny name for the child, but the host would then still trust a file inside the child's writable tree; an explicit `GIT_DIR` makes the snapshot's `.git` irrelevant to the host.
- A plain repo (`.git` is a directory) is cloned with the snapshot, so it is already private. The code path stays as #783 has it, and `TestExecLongPlainRepoSnapshotUnchanged` keeps it covered.
- The protected baseline: when `req.Baseline` comes from the short handler (`exec_long.go:508-510`), it was captured on the live worktree at handler build time, as today. Both the before and after checks of the long run now read HEAD = `base_sha`, so a live commit during the run no longer produces `head-moved`. A commit *before* the start still does, exactly as in the short lane.
- **Cleanup.** The private gitdir is a staged artifact. `superviseRun` removes it with the snapshot (`exec_long.go:850-851`); `Recover` removes it under the R-145-8 confinement (`<state>/exec-runs/<ep>/`).
- Residuals: R-145-10 (gc of `base_sha`), R-145-11 (git inside a lane with re-opened reads sees the live state).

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
| 4.4 step 6 detached spawn under Setpgid | DONE, but **ungated**: the command starts before any record exists (§4.11 A12) | `:541-553`; no `Stdin` (H42 c) | H3, H37, H42 |
| 4.4 live worktree never written | DONE (plain repo) / PARTIAL (linked worktree) | test `exec_long_test.go:342-343`. Linked worktree: the child is fenced off the live gitdir (H36), but the host-side probes read the live gitdir and report phantom changes under a concurrent live commit (H39 R) → §4.11 A13, S1-M1b | H14, H23, H36, H39 |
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
| M0 premises (clone time on other repos, Linux reflink/copy, orphan survival after `kill -9`, srt cwd in the cache) | PARTIAL (r2) | orphan survival **measured** (H37: own-group child alive after parent `kill -9`, ppid 1); linked-worktree git behaviour under the fence and on the host **measured** (H36, H39, H40); srt-in-cache becomes S2-M5's real-srt test; other-repo clone times and Linux reflink stay in attended M6 (R-145-1) |
| M1 profile field + flags, startup refusals, digest | PARTIAL | field, parse-time cap and digest DONE (H33, H3); `serve` flags and startup-level refusal tests MISSING (H5, H31) → S1-M5 |
| M2 run table, pool, start/collect/cancel, fake-node tests | DONE; "real srt for one run" MISSING | H3, H14 → S2-M5 |
| M3 delta + protected proof on the snapshot; terminal shape | DONE (plain repo) | H3; linked-worktree case → S1-M1b (§4.11 A13; H39 showed the probes misreport under a concurrent live commit) |
| M4 registry + sweep; kill-9, abandoned, PID-reuse tests | MISSING | H12, H15 → S1-M2/M2b/M3 |
| M5 transitions, descriptors, wiring, enumeration, docs, preset | MISSING | H4, H5, H9, H19 → S1-M4/M5 + S2 |
| M6 attended re-measure | out of loop scope | Mark's |
| AC1 no call exceeds D7 | PARTIAL | `wait_ms` clamp and cancel floor stay inside 10 s (`:642-693`); Start overrun not guarded (H13) → S1-M1 (copy/digest ctx) + S1-M2b (ctx bounds spawn → release) |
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
| P-b | What `ExecLongManager.Shutdown()` does to in-flight runs, and what is left | kills each active group, marks it `abandoned` / "daemon restarted" **in memory**, deletes `<cache>/runs/<id>` and `<state>/exec/<ep>.<proj>.<id>.srt.json`, waits for supervisors (≤ ~2 s each); nothing durable records any run, so after a restart every id is `not-found`; after `kill -9` nothing runs at all, and the process group (own `Setpgid`) **survives, measured** (H37: alive, reparented to pid 1; r0 had only assumed it, H30) — so today a daemon `kill -9` leaves every long run executing with nothing able to find it | H11, H12, H27, H30, H37 | S1-M2/M2b/M3: durable run states + launch gate + `Recover` (§4.11 A12); S1-M3's subprocess test keeps H37 as its non-vacuity precondition (the group must be alive after the helper dies before `Recover` runs) |
| P-c | How `Workspace.Exec` is granted | `--preset se-tools` (10 grants incl. Exec); `episode start` default drops Exec unless profile-bound; `preset init --se-tools --profile` adds Exec budget 600; preset refuses Exec without profile; `session new` notes a bound profile without Exec; `--grant` takes any effect | H16 | §4.10 A10: ExecLong opt-in; mirror the two profile checks |
| P-d | How `workspace-exec` is recorded and replayed | the effect's request payload and result are effect records; replay re-runs the plan phase, answers every effect from its record with a nil-registry replay binder, and compares output bytes — no handler runs | H17 | collect's replay can never re-poll or re-spawn: S2-M5's replay test proves zero spawns |
| P-e | Published / default se-tools counts and where asserted | 17 published, 12 default; asserted at `setools_package_test.go:262`, `setools_e2e_test.go:51-59`, `cliwalk_e2e_test.go:36-45`, `setools_manifest_test.go` (`want` map), verifygate `:96/:221/:231/:335`, `verify_ail.sh:840/:907`, `test_arms.py:71`, QUICKSTART `:672/:903` | H19, H20 | S2: published 17 → 19; default stays 12 (§6.3) |
| P-f (r2) | What a linked-worktree snapshot exposes, to the child and to the host-side probes | child: the live gitdir cannot be read under `denyRead`, nor written under `allowWrite`, as in the short lane (H36, H42 a); host probes: read the live gitdir; do not write it only because of `GIT_OPTIONAL_LOCKS=0`; give phantom deltas and `head-moved` under a concurrent live commit; `GIT_INDEX_FILE` alone does not fix it; a private gitdir does (H39) | H36, H39, H40, H42 | §4.11 A13; S1-M1b |
| r0 | APFS clone sub-second at World's size | measured r0 (V18); not re-measured | V18 | unchanged |
| r0 | Collect at cost 0 allowed | still true at HEAD, plan law included | H18 | unchanged |

## 6. Milestones

### 6.0 r0 sketch (history)

r0's M0–M6 are kept by name in §4A.2, which records what #783 did with each. The loop scope below replaces them for planning.

### 6.1 Slice S1 — persistence, restart and the daemon-side handler (no new tool)

**Goal:** the manager survives the daemon's lifecycle honestly (G5, AC1, AC5, AC7) and the daemon can serve a `Workspace.ExecLong` effect — but no transition is published, so the default and published tool sets are untouched. **Independently landable:** every census in §6.3 is unchanged by S1.

**Estimate (r2):** ≈ 2 250 changed lines (≈ 1 100 production, ≈ 1 150 tests). r1 was 1 700; r2 adds the private gitdir (S1-M1b) and the launch gate (S1-M2b). r1's S1-M1 and S1-M2 are each split so that no milestone exceeds ~250 LOC.

| M | scope (files) | ≤ LOC | done when |
|---|---|---|---|
| S1-M1 | **Start hardening + retention** (`host/broker/exec_long.go`): ctx into `copySnapshotTree` (`:1016`, check `ctx.Err()` per entry) and `computeSnapshotDigest` (`:1089`); terminal runs dropped from `m.runs` 24 h after `elapsed` end (lazy sweep in `Start`/`Collect`, clock seam). *(r1's pre-spawn `ctx.Err()` check moves into S1-M2b, where the ctx bounds the whole spawn → release window.)* | 120 | the S1-M1 rows of the test plan pass |
| S1-M1b | **Snapshot git isolation** (§4.11 A13; `exec_long.go`, `worktree_delta.go`, `exec_protected_check.go`, `exec_protected_record.go`): a `gitScope{root, gitDir, workTree}` threaded through `runWorktreeGit` (`worktree_delta.go:279`), `gitSnapshot`/`configuredGitFilters`, `protectedGitPreflight` (`exec_protected_check.go:11`), `checkProtected` (`:38`) and `captureProtectedBaseline` (`exec_protected_record.go:29`). The zero scope = today's env exactly, so the short lane is byte-unchanged. For a linked worktree, `Start` resolves the live gitdir/common dir and `base_sha` **before the clone** (r3) and, after it, builds `<state>/exec-runs/<ep>/<run_id>.gitdir/{commondir,HEAD}` (0700/0600) and the `index` by `read-tree <base_sha>` under `GIT_DIR`/`GIT_WORK_TREE` (r3; the live index is never read); an unborn HEAD gets a symbolic `HEAD` to `refs/world-exec/unborn` and no index (H44e). Every snapshot probe passes `GIT_DIR`/`GIT_WORK_TREE`. The gitdir is removed with the snapshot (`:850-851`) and on every Start failure path | 200 | the S1-M1b rows pass; `TestExecSrtWorktreeDelta`, `TestExecSrtProtectedWrites` and every `TestExecProtected*`/`TestProtected*`/`TestWorktreeDelta*` pass unedited |
| S1-M2 | **Durable run registry and states** (new `host/broker/exec_long_registry.go`): schema `world/exec-long-run/v1` at `<state>/exec-runs/<ep>/<run_id>.json` (dir 0700, file 0600). One `writeRunRecord` = temp + `f.Sync()` + rename + directory `Sync()` (H41: p50 ≈ 10 ms). Statuses `intent` → `gated` → `running` → terminal, with the fields of §4.11 A12's table. Writes happen at Start steps 2, 5 and 6 (§4.4 r2 order), as terminal in `superviseRun` before `close(run.done)` (`:853-860`), and as `abandoned` in `Shutdown`. **Any write failure at steps 2–6 → the Start failure path** (kill, close, reap, remove artifacts and entry); no unrecorded run | 200 | the registry rows of the test plan pass |
| S1-M2b | **Launch gate** (`exec_long.go`, `handlers_exec.go`): `execLongTrampoline` (§4.11 A12); `buildExecLaunch(cli, settings, env, argv, trampoline)`, with the short lane passing `execTrampoline`; `os.Pipe` → `cmdExec.Stdin` = read end, closed in the parent after `Start`; release = `go\n` + close, only after `running` is durable. **The ctx bounds spawn → release:** `ctx.Err()` is checked before `Start()` (r1's A6 check) and again before the release; a done ctx takes the Start failure path. Two seams: `beforeGatedRecord` and `beforeRelease` (test-only hooks, nil in production; not a new `context.Background()` root, so H32's census is unchanged). The write end is never in `ExtraFiles` | 220 | the launch-gate rows pass, incl. the two `kill -9` crash tests |
| S1-M3 | **Recover per state + collect after restart** (`exec_long_registry.go`): `(*ExecLongManager).Recover(stateDir) (ExecLongRecovery, error)`. Per non-terminal entry, by status (§4.11 A12 table): `intent` → no signal, remove staged artifacts; `gated`/`running` → `birth, live := processIdentity(pid)` (seam, default `agentrun.ProcessIdentity`), kill `-pgid` **only if** `live && birth == entry.birth`, wait `procbound.GroupEmpty` bounded; each ends `abandoned`, reason "daemon restarted before launch" (`intent`/`gated`) or "daemon restarted" (`running`). Artifacts (`snapshot_dir`, `settings_path`, `gitdir`) are deleted **only if** each lies under `<state>/exec-cache/<ep>/`, `<state>/exec/` or `<state>/exec-runs/<ep>/` respectively, else left and reported. Stray `.*.tmp` files are removed. Every entry is loaded into a read-only index, so `Collect` on a known id returns its registry status/result (ownership from the entry's `episode`). Entries ended > 24 h ago are deleted. A malformed entry is reported and skipped, never fatal | 240 | restart rows pass, incl. the real `kill -9` subprocess test |
| S1-M4 | **`ExecLongHandler`** (new `host/broker/handlers_exec_long.go`): `Execute(ctx, req, payload)` requires `req.Effect == EffectWorkspaceExecLong && req.Scope == WorkspaceScope`; **r3 (codex:gpt-6.2-astra r2 fix verbatim): "admit only `(start, 1)` and `(collect, 0)` before invoking either manager method"** — a crossed pair (`op:start` with `req.Cost != 1`, `op:collect` with `req.Cost != 0`) is a refusal with zero manager calls, so D-145-1's one-unit charge per start is enforced by the broker, not only by the shipped plans; strict payload decode: `{"op":"start","command":…,"args"?:[…]}` or `{"op":"collect","run_id":…,"wait_ms"?:0..8000,"cancel"?:bool}` — any other key or op is a refusal; start → `mgr.Start(ctx, execHandler.LongStartRequest(command, args))`; collect → `mgr.Collect(ctx, episode, …)`; `*ExecLongRefusalError` → `{"ok":false,"refused":why}` (the `execRefusal` shape, `handlers_exec.go:96`); success → the response JSON; `ExecLongUnconfiguredHandler` refuses with `NoExecProfileRefusal` when exec is off | 200 | handler rows pass |
| S1-M5 | **Daemon wiring** (`host/daemon/daemon.go` Config `:278-302`; `cmd/ailang-worldd/main.go` beside `:643`; `host/daemon/workspace.go` `:85`, `:153-170`, `:255-277`, `:633`; `host/daemon/daemon.go:1343`, `:1352`; `host/why/why.go:862`): `--exec-long-max-ms`, `--exec-long-max-concurrent` → `Config.ExecLongMaxMS/ExecLongMaxConcurrent` (beside `ExecMaxOutputBytes`, `daemon.go:302`) → `ExecStartupConfig.LongMax*` (and into the `:257` early-return test); manager built after `StartExec` with `st.LongMaxTimeoutMS/LongMaxConcurrent`; `Recover(w.stateDir)` before serving, its report on the error log; `Shutdown()` in `Daemon.Shutdown` and `Daemon.Close`; `workspaceEffects` gains `EffectWorkspaceExecLong`; `reg[EffectWorkspaceExecLong]` = a per-episode `ExecLongHandler` wrapping the episode's `*broker.ExecHandler` from `execHandler` (a refusal handler passes through); `why` marks `execResult` for a `Workspace.ExecLong` effect whose result carries `result`; extend `context_roots_test.go:113-114` if a new `context.Background()` root appears (H32) | 200 | wiring rows pass; `go test ./host/daemon ./cmd/ailang-worldd -run 'ExecLong'` green |

**S1 acceptance criteria**

- **S1-AC1** (AC1): `Start` never spawns, and never releases, after its ctx is done. With a clone seam that sleeps past the ctx deadline, `Start` returns an error, `ActiveCount()` is 0 and no `runs/<id>` dir, settings file, private gitdir or registry entry remains. With the ctx cancelled at the `beforeRelease` seam, the same holds, the group is empty and the command's marker file is absent.
- **S1-AC2** (G5, r2): no command runs before its identity is durable.
  - The `intent` entry exists before the first run artifact.
  - Every spawned child has a durable `gated` entry whose `pid/pgid/birth` match it, and a durable `running` entry, **before** the release byte is written. The event order recorded through the seams is exactly `intent, mkdir, spawn, gated, running, release`.
  - A write failure at `intent`, `gated` or `running` leaves no live group, no staged artifact, no entry, and the marker file absent.
- **S1-AC3** (AC5, r2): crash recovery at every stage.
  - **(a) Crash after release:** after a real `kill -9` of a helper process holding a manager mid-run, the group is first observed **alive** (H37 precondition). A fresh manager's `Recover` then leaves the group empty, removes the snapshot, settings and private gitdir, and `Collect(id)` returns `abandoned` / "daemon restarted" with no result.
  - **(b) Crash before the identity is published** (the reviewer's test): the helper pauses at `beforeGatedRecord` and is `kill -9`ed. The command marker is never created, the group printed by the helper becomes empty within 10 s (the gate's EOF exit, H38 C), and the entry on disk is `intent`. `Recover` removes every staged artifact and marks the run `abandoned` / "daemon restarted before launch".
  - **(c) Crash while gated:** the helper pauses at `beforeRelease`. Then `Recover` kills the group on a birth match, the marker is never created, and the reason is "daemon restarted before launch".
- **S1-AC4** (PID reuse): an entry whose `pid` is live with a **different** birth is marked `abandoned` and **not** signalled.
- **S1-AC5** (restart): a run that finished before the restart is collected afterwards with its full terminal result, from the registry.
- **S1-AC6** (AC7): `Collect` of another episode's id refuses `wrong-episode` both in memory and from the registry.
- **S1-AC7** (wiring): `serve --exec-long-max-ms 0` and `--exec-long-max-concurrent 0`/negative refuse at startup with the flag named; the long flags without a profile refuse with `needs --exec-profile` (`exec_startup.go:143`); `Daemon.Shutdown` leaves no long-run group alive.
- **S1-AC9** (A13, linked worktree, r2): the fixture is `git worktree add` of a committed repo. While a run is in flight, the test itself edits and commits a tracked file in the **live** worktree, stages a new file there, and then records the live fingerprint *F*: sha256 of the live gitdir's `index` and `HEAD`, plus the resolved branch ref (`HEAD` is a symref, so its own bytes do not move on commit, H39). The run's command writes one file in the snapshot. Then:
  - (i) the live fingerprint after the run's terminal probes equals *F*;
  - (ii) `worktree_delta` lists exactly the run's file — no phantom `modified`/`deleted` from the live commit;
  - (iii) the protected record has no `head-moved`;
  - (iv) the private gitdir sits under `<state>/exec-runs/<ep>/` (outside the rendered `allowWrite`) and is gone after the run.
- **S1-AC10** (A12 sole writer, r2): a gated child exits 125 without running its command when the manager's process dies, even though that process spawned another long-lived child after the gated one.
- **S1-AC8** (S1 adds no tool): every census in §6.3 is byte-unchanged; `TestSessionNewPresetEqualsDeclaredEffects` and `TestSeToolsPlansAdmittedByPlanLaw` pass unedited.

**S1 test plan** (each row names the production mutation it kills)

| test (file) | asserts | kills the mutation |
|---|---|---|
| `TestExecLongStartRefusesAfterDeadline` (`exec_long_test.go`) | clone seam sleeps past ctx; Start errors; `ActiveCount()==0`; no `runs/<id>`, settings, gitdir or entry | deleting the pre-spawn `ctx.Err()` check |
| `TestExecLongCopyFallbackHonoursCtx` | cancelled ctx stops `copySnapshotTree` early (copied < whole tree) | ignoring ctx inside the copy walk |
| `TestExecLongTerminalRunsArePruned` | clock seam +24 h → id answers from registry, gone from `m.runs` | removing the retention sweep (memory grows) |
| **r2** `TestExecLongLinkedWorktreeConcurrentLiveCommit` (S1-M1b; replaces r1's `…LeavesLiveIndex`) | S1-AC9 (i)–(iii): live edit + commit + stage during the run; live fingerprint *F* unchanged by the run and its probes; delta = the run's one file; no `head-moved` | probes that follow the snapshot's `.git` file (phantom `modified a.txt` / `deleted new.txt`, H39 R); `GIT_INDEX_FILE`-only isolation (H39 F1); dropping `GIT_OPTIONAL_LOCKS=0` from the scoped env (live index rewritten, H39 P1c) |
| **r2** `TestExecLongSnapshotGitdirOutsideFence` | S1-AC9 (iv): private gitdir path under `<state>/exec-runs/<ep>/`; not covered by any `allowWrite` entry of the run's rendered settings; `commondir`/`HEAD`/`index` present during the run, all gone after it and after a refused Start | placing the gitdir in the child-writable run dir; leaking it on the failure path |
| **r2** `TestExecLongSnapshotProbeHonoursRepoFilters` | `filter.x.clean` in the live repo config → the long run's delta and protected record carry `WorktreeFilterRefused` | a private gitdir without `commondir` (repo config invisible) |
| **r2** `TestExecLongPlainRepoSnapshotUnchanged` | a `.git` *directory* repo → no private gitdir is built; delta and the live-index assertion of `exec_long_test.go:342-355` unchanged | applying the linked-worktree path to plain repos |
| **r2** `TestExecLongIntentBeforeArtifacts` (S1-M2) | seams record the event order `intent, mkdir, spawn, gated, running, release`; at `mkdir` the `intent` file is already on disk with every staged path | writing `intent` after `MkdirAll`; omitting a staged path |
| `TestExecLongRegistryGatedRecord` (r1's `…WrittenAtSpawn`, rewritten) | at `beforeRelease`: file `status=running`, preceded by `gated`; mode 0600, dir 0700; `pid`, `pgid`, `birth` equal the child's | writing identity after release / with 0644 / without `birth` |
| `TestExecLongRegistryWriteFailureKillsRun` (r2: table over `intent`, `gated`, `running`) | each injected write error → `Start` errors, group empty, marker absent, no staged artifact, no entry | ignoring any one of the three write errors |
| **r2** `TestExecLongDurableWriteSyncs` | `writeRunRecord` through a file-op seam calls `Sync` on the temp file and on the directory, and renames last | dropping either `Sync` (a crash could publish an empty file) |
| `TestExecLongRegistryTerminalRewrite` | after finish, file `status=finished` with `result.exit_code` | skipping the terminal rewrite in `superviseRun` |
| `TestExecLongShutdownPersistsAbandoned` | after `Shutdown`, file `status=abandoned`, reason "daemon restarted" | `Shutdown` updating memory only |
| **r2** `TestExecLongGateHoldsUntilRelease` (S1-M2b, stub srt that passes stdin through like H38) | at `beforeRelease` the marker is absent and the child is alive; after release it runs and finishes 0; argv contains the gate script before `world-exec` and the profile argv after it | dropping `Stdin`; releasing before `running`; a profile argv able to skip the gate |
| **r2** `TestExecLongStartDeadlineKillsGatedChild` | ctx cancelled at `beforeRelease` → Start errors, group empty (`procbound.GroupEmpty`), marker absent, no artifacts, no entry | ignoring ctx after the spawn |
| **r2** `TestExecLongCrashBeforePublicationNeverRuns` (subprocess, the reviewer's test) | helper pauses at `beforeGatedRecord`, prints pgid + marker path, is `SIGKILL`ed → marker never created; group empty within 10 s; entry `intent`; fresh `Recover` → `runs/<id>`, settings and gitdir gone, entry `abandoned` / "daemon restarted before launch" | spawning without the gate; persisting identity after release; `Recover` skipping `intent` entries |
| **r2** `TestExecLongCrashWhileGatedNeverRuns` (subprocess) | helper pauses at `beforeRelease` (`gated` + `running` durable) and is `SIGKILL`ed → `Recover` kills on a birth match, marker never created, `abandoned` / "daemon restarted before launch" | writing the release byte before `running` is durable |
| **r2** `TestExecLongLaunchGateSoleWriter` (subprocess) | helper starts a gated run, pauses at `beforeRelease`, then starts a long-lived sibling via `os/exec` (`sleep 60`), prints both pids, and is `SIGKILL`ed → the gated child exits 125 within 10 s with the marker absent, **while the sibling is still alive** (non-vacuity: the sibling is checked alive first) | a write end without close-on-exec (`syscall.Pipe` + no `CloseOnExec`) or passed in `ExtraFiles` — the H38 instrument failure |
| `TestExecLongRecoverAfterKill9` (subprocess: re-exec the test binary as a helper that builds a manager, starts a `sleep`-like child **past the release**, prints pid/pgid, then is `SIGKILL`ed) | precondition: group alive after the helper dies (H37; the test fails, not skips, if it is not); fresh `Recover` → group empty, snapshot + settings + gitdir gone, `Collect` → `abandoned` / "daemon restarted" | removing the kill from `Recover`; removing the snapshot delete |
| `TestExecLongRecoverPIDReuseGuard` | identity seam returns `(other-birth, true)` for a `gated` and for a `running` entry → both `abandoned`, `killGroup` seam never called | comparing pid only (no birth check) |
| `TestExecLongRecoverDeadPID` | identity `("", false)` → `abandoned`, no kill | killing whenever the entry is non-terminal |
| `TestExecLongRecoverRefusesOutsideStatePaths` | entries with `snapshot_dir: "/tmp/x"` and `gitdir: "/tmp/y"` → both survive; reported | deleting registry-named paths without confinement |
| **r2** `TestExecLongRecoverRemovesTempFiles` | a `.<id>.json.tmp` beside a good entry → removed; the good entry recovered | leaving torn writes behind |
| `TestExecLongRecoverMalformedEntry` | junk JSON beside a good entry → good one recovered, junk reported | aborting `Recover` on the first bad file |
| `TestExecLongCollectFromRegistryAfterRestart` | finished run, new manager + `Recover` → full result; other episode → `wrong-episode` | `Collect` reading memory only; ownership check skipped on the registry path |
| `TestExecLongHandlerDispatch` (`handlers_exec_long_test.go`) | `op:start` → start JSON; `op:collect` → collect JSON; **r3:** table over both valid pairs `(start, 1)`, `(collect, 0)` and both crossed pairs `(start, 0)`, `(collect, 1)` — each crossed pair → `{"ok":false,"refused":…}` and **zero** calls on a counting manager seam | swapping/merging the two op branches; **dropping the `req.Cost` admission check (astra r2)** |
| **r3** `TestExecLongPrivateIndexMissingLiveIndex` (S1-M1b) | linked-worktree fixture with the live gitdir's `index` removed (H44a) → Start succeeds; private before-status is empty; the delta lists only the run's write | reading/copying the live `index` (fails on `ErrNotExist`) |
| **r3** `TestExecLongPrivateIndexStagingSkew` (S1-M1b) | a seam between the `base_sha` capture and the clone stages and commits a tracked file in the live worktree (H44b) → the delta lists only the run's write, no `head-moved`, and the private `HEAD` equals the pre-clone `base_sha` | capturing `base_sha` after the clone; copying the live index instead of `read-tree` |
| **r3** `TestExecLongPrivateGitdirUnbornHead` (S1-M1b) | orphan-branch linked worktree with no commit (H44d) → Start succeeds; private `HEAD` is the symbolic `refs/world-exec/unborn`, no index; before/after list as today's live probe does (H44e) | refusing on unborn HEAD (a behaviour change from today); `read-tree` on an empty `base_sha` |
| `TestExecLongHandlerRefusesUnknownKeysAndOps` | `{"op":"start","cwd":"/"}`, `{"op":"poll"}`, missing `op` → `{"ok":false,"refused":…}` with nothing spawned | lenient payload decode |
| `TestExecLongHandlerMisroutedEffect` | `Workspace.Exec` or scope `episode` → `HandlerFailure` | dropping the effect/scope gate |
| `TestServeExecLongFlags` (`cmd/ailang-worldd/quickstart_exec_test.go`, beside the `--exec-max-output-bytes` bad-value arm at `:62`, H34) | `--exec-long-max-ms 0`, `--exec-long-max-concurrent -1` exit usage naming the flag; with no profile, `needs --exec-profile` | flags parsed but not forwarded to `StartExec` |
| `TestDaemonBindsExecLongAndShutsItDown` (`host/daemon`) | registry has `Workspace.ExecLong`; a started run's group is empty after `d.Shutdown()`; registry says `abandoned` | not calling `mgr.Shutdown()` from `Daemon.Shutdown`/`Close` |
| `TestDaemonRecoversExecLongAtStartup` (`host/daemon`) | pre-seeded non-terminal registry entry → after daemon start it is `abandoned` | not calling `Recover` in `configureExec` |
| `TestWhyMarksExecLongResult` (`host/why`) | a `Workspace.ExecLong` effect with a terminal result → link `ExecResult=true`, delta shown | `why.go:862` left at `Workspace.Exec` only |

### 6.2 Slice S2 — the two tools end to end (opt-in)

**Goal:** `workspace-exec-start` / `workspace-exec-collect` are published se-tools transitions, granted only by an explicit `Workspace.ExecLong` grant, proven against the real srt on CI linux and through MCP, replayable with zero spawns, documented. **Depends on S1.** **Estimate (r2):** ≈ 1 800 changed lines (two `.ail` modules ≈ 700 incl. ≈ 300 lines of byte-identical shared core; descriptors ≈ 220; Go tests ≈ 600 (r1 550, + `TestExecLongSrtLaunchGate`); census and gate edits ≈ 150; docs ≈ 130).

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
| S2-M5 | end-to-end proofs: real-srt long run (broker, CI linux), **the launch gate under real srt on linux** (bubblewrap's stdin pass-through is measured only on darwin, H38; R-145-12), MCP start → collect through the daemon with real interpreter and tool binary (host/daemon), replay byte-equal with zero spawns, budget (start debits 1, collect debits 0), short `workspace-exec` still runs while the long pool is full; add the names to `ci.yml:273-276` (real-srt) — **including the existing `TestExecSrtIndexWriteRefused`**, the short-lane parity pin that CI never names today (H42 a) — and `ci.yml:593-633` (real-binary) | 250 | the S2 test plan passes; CI lists name every new real test |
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
| `TestExecLongSrtConfinementMatrix` (`host/broker`, real srt) | write-outside / read-`$HOME` / network each fail; **r2:** `git status` inside the run on a linked-worktree snapshot fails rc=128 and the live gitdir fingerprint is unchanged (H36 arm 1) | dropping the read fence or deny names from the rebased settings |
| **r2** `TestExecLongSrtLaunchGate` (`host/broker`, real srt, CI linux) | a gated launch whose write end is closed without release → exit 125, marker absent; positive arm: released → marker present, exit 0 (H38 A/B on linux) | srt/bwrap not passing stdin through (gate would block or skip) |
| **r2** `TestExecSrtIndexWriteRefused` (existing, `handlers_exec_srt_test.go:639`; listed, not edited) | short-lane parity: `git update-index`/`commit` in a linked worktree refused at `index.lock` | the short-lane fence regressing unseen on CI |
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
| H | `.github/workflows/ci.yml:273-276` real-srt list (not touched by #812/#814; the row-140 precedent for srt-backed tests) | — | + `TestExecLongSrtStartCollect`, `TestExecLongSrtConfinementMatrix`, `TestExecLongSrtLaunchGate` (r2), and the existing `TestExecSrtIndexWriteRefused` (r2, H42 a) | S2-M5 |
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
| AC2 244 s suite through start/collect | S2-AC3 (CI, short sleep past the cap) + S1-AC9 (r2: live tree and delta correct under concurrent live commits) + **M6 attended** (the real 244 s / ~155 s suite) |
| AC3 confinement with negative controls | S2-AC3 |
| AC4 bounds | #783 (H3) + S2-AC6 |
| AC5 `kill -9` restart | S1-AC3 (a)–(c), S1-AC4, S1-AC2 (r2: no command before durable identity) |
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
- **R-145-5** (new): **Start's snapshot + digest can outlive the handler cap** on a large tree (H13). S1-M1 and S1-M2b make it refuse instead of spawning (or releasing) late, but a big tree then simply cannot start; the size cap (R-145-1) is the only lever. The digest of every file is O(tree bytes); not measured beyond V18's 73 MB.
- **R-145-6** (r1; **measured r2**): **linked-worktree snapshots point at the live gitdir.**
  - The *child* is fenced off it: no reads under `denyRead`, no writes outside `allowWrite` (H36 arms 1–2), with parity to the short lane (H42 a).
  - The *broker's host-side probes* were not fenced off it: they read it, and gave phantom deltas and `head-moved` under a concurrent live commit (H39 R). `GIT_INDEX_FILE` alone does not fix this (H39 F1).
  - Closed by §4.11 A13 (private gitdir, H39 F2) and pinned by S1-AC9. What remains is R-145-10 and R-145-11.
- **R-145-7** (r1; **measured r2**): **a long run's process group survives a daemon `kill -9`** (H37: alive, ppid 1). It is no longer an assumption. Closed by §4.11 A12 (durable identity before release) plus `Recover`. S1-AC3 (a) keeps H37 as a failing precondition, not a skip.
- **R-145-8** (new): the registry names filesystem paths that `Recover` deletes. S1-M3 confines deletion to `<state>/exec-cache/<ep>/`, `<state>/exec/` and (r2, the private gitdir) `<state>/exec-runs/<ep>/`. A tampered registry file can at worst cause a refused delete, never a delete elsewhere. The state dir is operator-owned and already trusted by every other World store.
- **R-145-9** (new): the live daemon is not restarted and the transitions are not republished by the sprint. Until Mark does both, an attended agent cannot see the tools; S2's MCP tests run on test daemons only.
- **R-145-10** (r2): the private gitdir pins `base_sha` only through its own `HEAD`. `git gc` in the live repo does not see that `HEAD` (it is not under `.git/worktrees/`). A history rewrite plus an aggressive prune during a run could therefore remove the base objects. The after-probe then fails with an error that is *recorded* (`worktree_delta.error`, a protected `err`), never a silent wrong answer. Git's default prune grace (2 weeks) is far beyond the 30-min cap.
- **R-145-11** (r2): a profile whose `read_roots` re-opens the source repo lets git *inside* the run read the live gitdir (H36 arm 2). It then reports against the live, moving index/HEAD rather than the snapshot's base. Writes stay refused. This matches the short lane; profiles should not rely on git inside a long run. `verify_ail.sh`'s behaviour in the lane is UNMEASURED and goes to attended M6.
- **R-145-12** (r2): the launch gate is measured under srt on darwin only (H38). Linux bubblewrap's stdin pass-through is proven first by S2-M5's `TestExecLongSrtLaunchGate` on CI. Until then, the linux arm of G5 rests on the `os/exec` contract, not on a measurement. If bubblewrap did not pass stdin through, the gate would read EOF and every long run would exit 125 without running. That is a loud failure (no command runs), never a silent un-gated launch.

## 10. Dependants (r0, unchanged)

- **Row 196** (loop executors through World) cannot run the loop's own gate through World without this lane: P1, 244–518 s. Row 145's charter text names it the "Gate for R1 step 3 (the loop on World)".
- **Row 198** (`episode report`) should count a long run once: start, then terminal collect (join by `run_id`, §4.10 A2).
- **Row 188** (desktop) is where D-145-6 B's push signal would show.

## 11. Planner checklist (r1, r2)

1. Plan **S1** first; it lands alone (S1-AC8). S2 starts from S1's merge.
2. Keep `go test` green per milestone: in S2 the census edits of §6.3 travel in the same commit as the descriptor/module that changes the count (S2-M1/M2 carry group G, S2-M3 carries A–E).
3. Re-measure `EXACT_SE_TESTS` and the verifygate counts from the shipped modules; do not compute them from this doc.
4. Validate every `.ail` against `~/.pinned-ailang/v0.64.1/ailang` (`AILANG_BIN` and `WORLD_PKG_AILANG_BIN`), never a dev build.
5. Out of scope: M6, `world-publish transitions`, restarting the live daemon, loopback (D-145-7), Linux reflink.
6. (r2) Order within S1: M1 → M1b → M2 → M2b → M3 → M4 → M5. M1b precedes M2 because the `intent` entry names the private gitdir among its staged paths. M2 precedes M2b because the gate releases only after `running` is durable. M3 needs both, because it recovers every state.

## 12. Quorum verification log

### Round r1 — 2026-12-04, pick-time design quorum, **BLOCKED**

- **Artifact:** `w-workspace-exec-long-run-lane-2026-12-04T01-42-53Z`.
- **Seats:**
  - `codex:gpt-6.2-astra` **reject**;
  - `gemini-4-carbon` **reject**;
  - `glm` **ABSENT** (unreachable);
  - `kimi` **ABSENT** (unreachable);
  - `fable` **benched** (same vendor as the author).
- Two present, both reject. Neither disputes the design direction.

| reviewer | round | claim checked | command | observed | verdict |
|---|---|---|---|---|---|
| codex:gpt-6.2-astra | r1 | "S1-M2 starts the command before its recovery record is durable": a daemon death between `cmdExec.Start()` and the registry rename leaves a running child with no pid/pgid/birth. Neither `TestExecLongRecoverAfterKill9` nor `TestExecLongRegistryWriteFailureKillsRun` covers that window | r1 §6.1 S1-M2 text ("written after `cmdExec.Start()` succeeds"); `exec_long.go:549`; H37 (orphan survival); H42 c (no `Stdin`) | **Upheld.** The window exists in r1's design, and H37 shows the orphan keeps running | **r2 answer:** the reviewer's fix applied as written, using H38's measured mechanism (§4.11 A12): `intent` persisted before any run artifact; the child spawned behind a stdin launch gate inside the daemon-built trampoline; `gated` (pid, pgid, `agentrun.ProcessIdentity` birth) and `running` durable *before* the release byte; a per-state `Recover`. Bounded timeout: `Start`'s ctx while the daemon lives, EOF when it dies (H38 C), and explicitly no shell-side timer. The reviewer's crash test is `TestExecLongCrashBeforePublicationNeverRuns` (S1-AC3 b), plus `…CrashWhileGatedNeverRuns` (c) and `…LaunchGateSoleWriter` (S1-AC10, the H38 instrument lesson). S1-M2 split into M2 + M2b |
| gemini-4-carbon | r1 | A11 / P-b / R-145-6 / R-145-7 defer behavioural verification to sprint tests: (1) whether the sandboxed long-run *child* in a linked-worktree snapshot can mutate the live gitdir/index/HEAD; (2) A11's `GIT_INDEX_FILE` fallback does not cover the child; (3) the host-side delta probe on the snapshot reads/locks the *live* gitdir while the episode keeps editing; (4) orphan survival after `kill -9` is assumed | H36 (controller), H37 (controller), H39 (designer, with positive control P1c and negative arm R), H40 (designer), H42 a/d | **Upheld on (3) and (4); (1) and (2) measured.** (1) The child cannot read or write the live gitdir under the fence as rendered (H36 arm 1), and cannot write it even with reads opened (arm 2), with parity to the short lane (H42 a). (2) is therefore moot for the child, but `GIT_INDEX_FILE` also fails for the *probe* (H39 F1). (3) The probe reads the live gitdir and reports phantom changes plus `head-moved` under a live commit (H39 R); it does not write the live gitdir only because of `GIT_OPTIONAL_LOCKS=0` (P1 vs P1c). (4) The group survives (H37) | **r2 answer:** §3.3 H36–H42; "assumed / proven by S1 test" wording removed from A11, P-b, R-145-6, R-145-7. §4.11 A13: the child's isolation stated and cited; host-side probes run through a private gitdir in the state dir (`commondir` + `HEAD`=`base_sha` + private `index`; `GIT_DIR`/`GIT_WORK_TREE`; `GIT_OPTIONAL_LOCKS=0` kept), measured stable under a concurrent live commit (H39 F2). The new S1-M1b and S1-AC9 assert the live fingerprint and the delta under a concurrent live edit + commit + stage. The residual for profiles is measured: `go test`/`go build` work and `-buildvcs=false` is not needed (H40) |

### Round r2 — 2026-12-04, re-quorum, **BLOCKED** → r3 narrow-refinement carve-out

- **Artifact:** `w-workspace-exec-long-run-lane-2026-12-04T02-02-12Z` ($0.188).
- **Seats (same as r1):** `codex:gpt-6.2-astra` **reject**; `gemini-4-carbon` **reject**; `oc-glm-5-3` and `oc-kimi-k3` **ABSENT** (unreachable); `fable` benched (author vendor).
- **Disposition:** both objections carry a concrete reviewer-authored `proposed_fix` and neither disputes the design direction (completeness: a missing admission check; determinism: an index-capture race and a missing-file case). Per the ratified narrow-refinement carve-out the controller applied the fixes verbatim as r3 and routes to planning without a third quorum round. Objection surfaces by round (Gate-2 rule (a)): r1 = registry durability (S1-M2) + linked-worktree premises (A11); r2 = handler cost admission (S1-M4) + private-index capture (A13). No reviewer flipped to pass, and the objections did not localise onto one surface across rounds, so the SPLIT rule does not apply.

| reviewer | round | claim checked | command | observed | verdict |
|---|---|---|---|---|---|
| codex:gpt-6.2-astra | r2 | S1-M4 checks only `req.Effect`/`req.Scope`, never `req.Cost == 1` before `mgr.Start`, so the broker does not enforce D-145-1's one-unit charge per start; H18's plan-law check does not inspect `payload.op`, and the S2 budget test would pass with the handler check missing | r2 §6.1 S1-M4 text; H18 | **Upheld** (the r2 row names no cost check) | **r3:** S1-M4 admits only `(start, 1)` and `(collect, 0)` before either manager method; `TestExecLongHandlerDispatch` covers both valid and both crossed pairs, each crossed pair a refusal with zero manager calls (the reviewer's fix verbatim) |
| gemini-4-carbon | r2 | A13 step 3 copies `<live-gitdir>/index`, which (1) fails when the live worktree has no index and (2) races live staging between the clone and the copy (torn state → phantom delta); also: verify the launched command gets an immediately-EOF stdin after the gate | H43, H44a–e (controller) | **Upheld on (1) and (2); stdin measured fine.** H44a: a missing live index is real and `read-tree` needs none; H44b: the copy shows the skew, `read-tree` from a pre-clone `base_sha` does not; H44e: today's probe does not refuse on unborn HEAD, so r3 mirrors that rather than refusing; H43: 0 stdin bytes after release | **r3:** `base_sha` captured before the clone; the private index built by `read-tree base_sha` (the live index never read); unborn HEAD → symbolic private HEAD, no index, same listing as today; three new S1-M1b rows (missing index, staging skew, unborn HEAD) |
