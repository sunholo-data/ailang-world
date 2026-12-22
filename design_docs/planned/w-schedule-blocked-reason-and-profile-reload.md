# w-schedule-blocked-reason-and-profile-reload — a schedule that should have run says why; a load-failed exec profile is retried

**Status:** Draft r0 (2026-12-22, iteration 594, unattended designer). Awaits controller review, then a sprint plan.
**Item:** issue #996, charter row 308(a). One sprint, two milestones. No charter row is added or closed here.
**Estimated:** M1 ≈ 270 changed lines (≈ 172 production and docs, ≈ 98 test). M2 ≈ 265 (≈ 146, ≈ 120). Total ≈ 535.
**Measurement base:** controller iteration 594 M1–M6 (§ Problem), code read at `e2b28846`, two throwaway tests (V10, deleted after the run).

## Conclusion first

The 2.5 day silence of `aipla-ux` was most likely the **unreported awaiting-review wait**, not the missing exec profile. The run that ended 12-11 20:26 CET left the schedule awaiting review (M2); the tick skips such a schedule with no log line and no record (M3, V10); four live schedules show exactly that state today (M4). This is an inference from M1–M4: the 12-11 record state no longer exists, so no one can re-read it.
The missing exec profile is a **real second defect**. A launch against a left-out profile fails before the session is minted and counts to the breaker (M1). Had the profile stayed left out, every following launch would have failed the same way, because nothing reloads a profile that failed to load without a restart (M6, V10).

## Problem as measured

- M1 (controller): run `sched-20261211t042557z-968e5119` started 12-11 05:25:57 CET, outcome `failed`, reason "episode launch failed before session mint (check launch log)". The launch log says the daemon left exec profile `cphu-aipla-app` out at startup (`read_roots ... EvalSymlinks: too many links`). The recorded reason does not name the profile.
- M2 (controller): run `sched-20261211t072601z-cf45b1d9` started 08:26:01, finished `ok` at 20:26:31 CET. Its PR `cphu-aipla-app#13` was created 2026-12-11T19:26:36Z and merged 2026-12-13T20:30:08Z.
- M3 (code, re-checked in V1–V3): the tick exits at three points with no log line and no record: awaiting review (`surface_schedules.go:538-548`), a refused `EvaluateDue` (`:550-553`, the reason is discarded by `due, _ :=`), a refused allowance (`:554-556`).
- M4 (controller): 4 of 5 live schedules have `next_run` in the past, `last_outcome ok`, breaker 0, `awaiting_review_episode` set: `aipla-ux` since 12-16, `docs-mission` since 12-15, `symbiosis-mission` since 12-18, `world-ui-polish` since 12-21.
- M5 (code, V5): `schedule list` (text and `--json`) omits `awaiting_review_episode`, delivery status and PR. The Surface JSON has `awaiting_review_episode` (`surface_schedules.go:39`).
- M6 (code, V6–V8): the re-probe is one shot, 3 s after start, and covers only profiles whose probe ran out of time. A profile that fails to **load** is put in `Excluded` with no profile kept, so nothing can retry it.

## Design

### A. A schedule that should have run records why (M1)

**Record.** `ScheduleRecord` gains `blocked` (`host/schedule/store.go`): `kind`, `detail`, `since_unix`, all `omitempty`. Schema string unchanged (`world/schedules-store/v1`).
Kinds: `awaiting_review`, `overlap`, `cooldown`, `quota`, `allowance`, `exec_profile`, `preset_drift`, `breaker_limit`, `no_next_run`.

**One writer.** `Store.SetBlocked(id, kind, detail, now) (changed bool, err error)`. Kind `""` means "not blocked" and clears. The store saves **only when kind or detail differs** from what is stored; `since_unix` is the time of that change. `RecordStart` clears `blocked`. This is the law `blockChanged`.

**No numbers in kind or detail.** The cooldown reason carries "(37s remaining)" (`quota.go:203`) and the quota reason carries "(3/3)" (`quota.go:146`). They change every tick or every run. So the detail is a stable fact instead: cooldown → `cooldown_until_unix`; quota → the window name (`daily`, `weekly`, `monthly`); allowance → its class; `exec_profile` → the project; `awaiting_review` and `overlap` → the episode. Result: no write and no log line per 30 s tick.

**The tick decides.** `EvaluateDue` returns `(due bool, ref DueRefusal)` where `DueRefusal{Kind, Detail, Text}`; `Text` is today's sentence, so the 7 test sites change one word each. Three refusals are never a block: `not_due`, `paused`, `event`.
The tick records a block at its three silent exits, and logs **only when `SetBlocked` reports a change**:
`ailang-worldd: scheduler <id> not launched: <kind> <detail> (since <RFC3339>)`.
- Awaiting review: kind `awaiting_review`, detail the episode. The line adds the PR URL when `last_pr_url` is set and `last_delivery_status` is a PR state. This is recorded only when the schedule is not paused and is overdue (law `scheduleOverdue`: `next_run_at_unix > 0 && now >= next_run_at_unix`).
- `EvaluateDue` refusal: the refusal's kind and detail, under the same `scheduleOverdue` condition. `EvaluateDue` checks overlap, breaker and quota **before** the trigger time (`store.go:414-442`), so without the condition a schedule that is not yet due but has used its quota would read as blocked. When the schedule is not overdue the tick calls `SetBlocked` with kind `""`.
- Allowance refused (`checkStandingAllowanceForPreset`): kind `allowance`, detail the class (`AllowanceRequired`, `AllowanceDrift`, `AllowanceExhausted`, `Internal`).

**Not a block.** A schedule that is not yet due. A paused schedule (`paused` and `pause_reason` already say it; a stored block is cleared on the next tick after a pause). An event schedule: it has no next run, its refusal is `event`, and `scheduleOverdue(0, now)` is false, so it is never blocked. A failed launch (spawn error, or a crash before the session is minted): it stays a failed run and counts to the breaker as today.

### B. The tick checks the preset's exec profile before it launches (M2)

The preset names its profile in `profile` (`cmd/ailang-worldd/preset.go:70`). The daemon already reads that field for the allowance view (`surface_allowances.go:144-149`). A new `d.presetProfile(preset)` reads `<presetsDir>/<preset>.json` the same way.
`d.execProfileLeftOut(project)` reads `d.workspace.healthProfiles()` (`workspace.go:230`). That is the same data `/v1/health` gives `episode start`, whose check is `x.Project == r.prof.Project` (`episode.go:588`). The tick runs inside the daemon, so it reads it in process rather than over HTTP.
After the allowance check and before `spawnScheduledEpisode`: if the preset's profile project is left out, the tick records kind `exec_profile` with the project as detail, and does not launch.
**This does not count to the breaker.** That departs from the issue's ask 1 on purpose. The wait clears by itself once C loads the profile. A count would trip a 2-failure breaker within two ticks and auto-pause the schedule, which then needs a manual resume: a new form of the stall the issue reports.
**Unknown state → launch as today.** Exec off (`d.workspace` nil or `exec` nil), no presets dir, preset unreadable, or a preset with no `profile`. Then a left-out profile fails the launch before the session is minted and counts, as in M1.

### C. Load-failed directory profiles are retried while the daemon runs (M2)

**Startup keeps the bytes' digest.** `loadExecProfileFileWithLongMax` is split right after its one `os.ReadFile` (`exec_startup.go:618`): a new `loadExecProfileBytes(file, abs, data, ...)` holds the rest, and the flagged `--exec-profile` path calls it unchanged. `loadExecProfilesDir` reads each candidate's bytes once, hands them to the loader, and on a load failure stores their sha256 in a new `ExecProfileExclusion.StartupSHA256`.
Only that branch (`exec_startup.go:395-396`) gets a digest. A file that cannot be read, a wrong-stem file and a duplicate project get none, so they are **never retried**. A file renamed to `*.json` after startup is a new file: it has no startup digest and is never admitted. That is the safety rule in its shortest form.

**One loader for the retry.** `broker.RetryExcluded(x ExecProfileExclusion, h ExecHostPaths, forbidden []namedRoot, longMaxMS int) (*ExecProfile, string, error)` reads the file again. If its sha256 differs from `StartupSHA256`, or the file is gone, it returns the error `changed since startup; restart serve to load it` and no profile. Otherwise it runs `loadExecProfileBytes` on the bytes it just read. It returns the profile, or the reason the profile still fails.

**The loop.** `startExcludedLoadRetry()` is called beside `startOutOfTimeReprobe()` (`daemon.go:1096`). A goroutine ticks every `excludedLoadRetryInterval` (60 s), stops on `d.aguiStop`, and exits when its set is empty. The set is `workspaceExec.retryLoads` (by project), filled in `configureExec` from the `Excluded` entries that carry a `StartupSHA256`.
One pass (`retryExcludedLoads`), per entry:
1. Loaded: staged into `outOfTimeProfiles` and `outOfTimeSources` under the lock, logged once (`loaded on retry; probing`).
2. Still failing, with a reason different from the stored one: `excluded` and `excludedWhy` get the new reason, logged once per distinct reason.
3. Bytes changed, file gone, or the project already loaded: dropped from the set, logged once.

Then the pass calls the existing `reprobeOutOfTimeProfiles()` **unchanged**. It probes with the startup budget (30 s to 3 min), registers the profile with `toolState.RegisterProfile`, records its source and removes the exclusion (`workspace.go:371-422`). Nothing is copied. A new `reprobeMu` on `workspaceExec` makes the one-shot and a pass run one at a time.

**Bounds and endings.**
- Work: one read, one sha256 and one parse per pending profile per 60 s; at most one probe batch per pass; a profile is probed at most once per daemon life.
- Probe failure: the profile stays excluded with the probe's reason and leaves the set. No further probe until a restart (no hot loop). A probe abort does the same and clears what the pass staged.
- Shutdown: `aguiStop` ends the loop at the next tick; the existing watcher cancels an in-flight probe; an interrupted probe promotes nothing.
- `Only` (the single-profile default) is not recomputed: a hot-admitted profile never becomes every episode's default.
- `--exec-profile` files still refuse startup unchanged (`exec_startup.go:224-237`).
- The pass takes no `context`, so the context-root census does not move (`context_roots_test.go:102`).

### D. Surfaces say what blocked means (M1)

- `schedule list --json`: the item gains `blocked {kind, detail, since_unix}`.
- `schedule list` text: a second indented line per blocked schedule: `blocked since <RFC3339>: <kind> <detail>`.
- `schedule --help`: one sentence: "blocked: the schedule was due and was not launched; kind and detail say why (awaiting_review, overlap, cooldown, quota, allowance, exec_profile)".
- `docs/QUICKSTART.md`: a short "Standing schedules" paragraph with the `schedule list` line. Schedules are not in the quickstart today (V9), so this is their first entry there; the rest of the schedule walkthrough is a follow-up, out of scope.
- Surface JSON `schedules[]`: the item gains `blocked`. The Surface UI text for it is not in this sprint: `app.js` is PR #1150's file.

## Files

| Milestone | File | Change | Lines |
|---|---|---|---|
| M1 | `host/schedule/store.go` | `blocked` field; `DueRefusal`; `EvaluateDue` returns it; `SetBlocked`; `RecordStart` clears | 45 |
| M1 | `host/schedule/block.go` (new) | `BlockState`, kinds, `ScheduleOverdue`, `BlockChanged` | 30 |
| M1 | `design_docs/sketches/scheduleblock.ail` (new) | the two laws with `ensures` and inline rows | 30 |
| M1 | `design_docs/semantic-laws.json` | one binding row | 5 |
| M1 | `scripts/verify_ail.sh`, `host/verifygate/module_manifest_gate_test.go` | sketch listed; totals and marker move as in `b0808e8b` | 10 |
| M1 | `host/daemon/surface_schedules.go` | three record points; one log line; Surface field | 32 |
| M1 | `cmd/ailang-worldd/schedule.go` | `--json` field, text line, help | 12 |
| M1 | `docs/QUICKSTART.md` | "Standing schedules" paragraph | 8 |
| M1 test | `host/schedule/block_test.go` (new) | sketch replay; `SetBlocked` write-on-change, since, clear | 30 |
| M1 test | `host/schedule/store_test.go` | 7 `EvaluateDue` sites read `ref.Text` | 8 |
| M1 test | `host/daemon/surface_schedules_test.go` | AC1–AC4 | 45 |
| M1 test | `cmd/ailang-worldd/schedule_test.go` | AC9 | 15 |
| M2 | `host/broker/exec_startup.go` | `loadExecProfileBytes` split; `StartupSHA256`; `RetryExcluded` | 45 |
| M2 | `host/daemon/workspace.go` | `retryLoads`, `reprobeMu`, loop, one pass, fill at startup | 70 |
| M2 | `host/daemon/daemon.go` | one call | 1 |
| M2 | `host/daemon/surface_schedules.go` | `presetProfile`, `execProfileLeftOut`, the check | 30 |
| M2 test | `host/broker/exec_startup_retry_test.go` (new) | AC6–AC8 | 40 |
| M2 test | `host/daemon/workspace_retry_test.go` (new) | AC7, probe failure, shutdown | 55 |
| M2 test | `host/daemon/surface_schedules_test.go` | AC5 | 25 |

Both milestones sit about 15 to 20 lines over the 250 guide. If the planner holds 250 hard: in M1 drop the text-list test and keep the `--json` test (−8) and fold the quickstart paragraph to its `schedule list` line (−4); in M2 keep the startup reason until the load succeeds and drop the new-reason update (−10).

## Conflict Surface

- **Row 269 (exec profile activation):** out of scope. C admits only the bytes startup read; it never activates a proposal.
- **Row 296 (`host/broker` probe flake):** C's promotion test runs no real probe arm (it replaces `broker.ProbeExecProfilesEach` through a package seam), so it adds no reverse-listener timing.
- **Row 317 (parked schedule notifications):** out of scope. 317 will notify on this field; `blocked.kind` and `blocked.since_unix` are the names it reads.
- **Row 320 (episode ends at agent exit):** touches the same `runSchedulerTick` reconciliation branch. A's edits are below it (lines 538–556) and add lines only; merge A first or rebase 320 onto it.
- **Row 322 (writer-lock race):** B adds a check between the allowance check and the spawn; 322 changes the spawn's failure path. Same function, adjacent lines.
- **PR #1150** (`aa4197e7`) touches `host/surfacepage/app/app.js` and one test only (V11). This design does not touch them. **PR #1027** (`384dd6b7`) touches `design_docs/world-mission.md` and one planned doc only. This design does not touch them.
- **`host/store/context_roots_test.go`** pins every `context.Background` root by `file|func|Background` count (`:102`) and fails on any difference (`:251`). C adds no root. If the executor needs one, they add a pinned row with a reason.
- **`host/lawratchet`:** `host/schedule/*.go` is not in `ratchet.scope`, so the new pure functions need no exemption (V12). The sketch binding below is given anyway.
- **Verify gate coupling:** a new sketch moves `scripts/verify_ail.sh` totals and the marker in `host/verifygate/module_manifest_gate_test.go` (`git show --stat b0808e8b`, V13). It does not touch the S8 package golden files.

## Why is this not a package?

The decision is two functions over an integer and two strings, consumed inside the host's 30 s tick to gate a file write and a log line. A package call would put the archived interpreter on the scheduler's path for every tick, for no semantic gain. The semantic source stays `.ail` (next section); the Go mirror is about 30 lines in `host/schedule` and 30 in the tick. Nothing else is added to `world/` or the kernel.

## Where is its `.ail` law?

- **Law:** `scheduleOverdue(nextRunAtUnix, nowUnix)` and `blockChanged(prevKind, prevDetail, nextKind, nextDetail)` in `design_docs/sketches/scheduleblock.ail`, each with `ensures` and inline rows.
- **Feasibility:** a throwaway sketch with these two laws and a third (`blockSince`) type-checked, verified 3 of 3 obligations in Z3 and passed 16 of 16 inline rows on the pinned v1.0.0 binary (V14). The sketch was deleted after the run.
- **Drift test:** `host/schedule/block_test.go` `TestScheduleBlockSketchDrift` loads the sketch with `host/sketchtest` and replays its rows through the Go mirrors. That is the `host/approval/narrow_test.go:13-37` pattern, which the inventory binds at `design_docs/semantic-laws.json` (`source`, `laws`, `test`, `func`, `go`).
- **Mutant:** change one expected value in a sketch row; the replay fails.

## Acceptance criteria

Each criterion names the mutant that makes it fail and the test that fires.

| # | Criterion | Mutant | Killed by |
|---|---|---|---|
| AC1 | A schedule awaiting review past `next_run` is `blocked.kind = awaiting_review` with the episode as detail | remove the record call at the awaiting-review exit | `TestSchedulerTickRecordsBlockedReason` (`surface_schedules_test.go`): `Blocked.Kind == ""` |
| AC2 | Three ticks, one write, one log line | `SetBlocked` saves on every call; tick logs on every tick | same test: file bytes after tick 1 equal bytes after tick 3; `strings.Count(log, "not launched") == 1` |
| AC3 | A schedule not yet due is not blocked | record without `scheduleOverdue` | same test, two not-due cases (nothing refuses; daily quota used up): `Blocked.Kind == ""` in both |
| AC4 | A cooldown block writes once across two ticks | detail = `ref.Text` | `TestSetBlockedCooldownDetailIsStable` (`block_test.go`): write count 1 |
| AC5 | Preset's profile left out: no launch, no run record, breaker 0, `blocked.kind = exec_profile` | remove the pre-launch check | `TestSchedulerTickBlocksOnExcludedExecProfile`: launcher calls 0, `Runs` length 0 |
| AC6 | Bytes changed since startup are never admitted | `RetryExcluded` skips the sha256 compare | `TestRetryExcludedAdmitsOnlyStartupBytes` (`exec_startup_retry_test.go`): edited file returns an error |
| AC7 | Same bytes and a repaired path load and are promoted without a restart | the pass never stages a loaded profile | `TestRetryExcludedLoadsPromotesWithoutRestart` (`workspace_retry_test.go`): `healthProfiles()` lists the project, exclusion gone |
| AC8 | A wrong-stem file is never retried | give every exclusion a digest | `TestRetryExcludedSkipsWrongStemAndUnreadable`: `retryLoads` empty |
| AC9 | `schedule list --json`, the text list and the Surface JSON carry `blocked` | drop the CLI field | `cmd/ailang-worldd/schedule_test.go`: `blocked.kind` in JSON; `surface_schedules_test.go`: `blocked` in the GET body |
| AC10 | A file written before this change opens; an old daemon's save drops `blocked` without error | bump the schema string | `TestStoreOpensFileWithoutBlockedField` (`store_test.go`) |

## Compatibility of schedules.json with an older daemon

- New daemon, old file: `blocked` is absent, so it is the zero value and nothing is blocked until the first tick decides.
- Old daemon, new file: `loadLocked` decodes with plain `json.Unmarshal` (`store.go:138`), so `blocked` is ignored; the old daemon's next save drops it. Nothing else in the record changes.
- Rollback is safe for the same reason: `blocked` is derived state, rebuilt by the next tick, never an input to a launch decision.
- M2 changes no file format: `StartupSHA256` is in memory only.

## Rollout

Nothing is live until an attended upgrade of the Studio service (`ailang-worldd service upgrade --binary <candidate>` through the Herdr workflow in `AGENTS.md`). Until then the four schedules in M4 stay as they are. The operator can see the state today only in `/surface/schedules.json` (`awaiting_review_episode`) or in `schedules.json`. `schedule resume` clears the awaiting-review state and relaunches on the next tick, but it bypasses the review the episode is waiting for, so it is the operator's call after review, not a fix.

## Alternatives considered

- **Count a left-out profile to the breaker (the issue's ask 1).** Rejected: it auto-pauses the schedule in two ticks and needs a manual resume (B).
- **Make the tick call `/v1/health` over HTTP, as `episode start` does.** Rejected: the tick is inside the daemon; the same data is a method call away.
- **Retry every excluded profile, including probe failures and wrong-stem files.** Rejected: a probe is not cheap, and a wrong-stem or renamed file is a new profile that needs a restart.
- **Watch the profiles directory with a file watcher.** Rejected: a watcher admits files that appear after startup unless it also keeps a startup digest, and it adds a platform dependency. The fixed 60 s pass with the digest rule gives the same result with less.
- **Store the reason sentence.** Rejected: sentences with numbers go stale and force a write per tick; kind and detail are stable and render at read time.
- **No `.ail` law; exempt the two functions.** Rejected: the pinned verifier expresses them (V14), so S3 asks for the sketch.

## Verification Log

| # | Claim | Command (cwd = repo root unless stated) | Observed |
|---|---|---|---|
| V1 | The tick discards the due reason | `grep -n 'due, _ := d.schedules.EvaluateDue\|if rec.AwaitingReviewEpisode != "" {\|checkStandingAllowanceForPreset(ctx, rec.Spec.Preset\|schedulerTickInterval = ' host/daemon/surface_schedules.go` | `30: schedulerTickInterval = 30 * time.Second`; `538: if rec.AwaitingReviewEpisode != "" {`; `550: due, _ := d.schedules.EvaluateDue(...)`; `554: if _, _, _, ok := d.checkStandingAllowanceForPreset(...); !ok {`; `783` (the `run-now` handler, not the tick) |
| V2 | The three exits log and record nothing | `read host/daemon/surface_schedules.go` offset 421; `sed -n '538,548p'` on the same file | 545–546: `} else { continue }`; 551–553: `if !due { continue }`; 554–556: `continue` with no `Fprintf` or `Record*` |
| V3 | `EvaluateDue` has one production caller | `grep -rn 'EvaluateDue(' host/ cmd/ \| grep -v _test.go` | `host/schedule/store.go:389` (definition); `host/daemon/surface_schedules.go:550` (caller). Control: 7 test sites in `host/schedule/store_test.go` |
| V4 | The tick never reads profile state | `grep -n -i 'execprofile' host/daemon/surface_schedules.go` | `353` and `354` only: the two lines that forward `--exec-profiles-dir` to the spawned command. Control: `grep -c 'AwaitingReviewEpisode' host/daemon/surface_schedules.go` = 4 |
| V5 | The CLI item omits the review state | `grep -c 'AwaitingReviewEpisode\|LastDeliveryStatus\|LastPRURL' cmd/ailang-worldd/schedule.go` | 0. Control, same pattern on `host/daemon/surface_schedules.go`: 8 |
| V6 | The re-probe is one shot and probe-only | `grep -n 'var outOfTimeReprobeDelay\|func (d \*Daemon) startOutOfTimeReprobe\|func (d \*Daemon) reprobeOutOfTimeProfiles\|broker.ProbeExecProfilesEach(ctx, cfg, pending)' host/daemon/workspace.go` | `321: var outOfTimeReprobeDelay = 3 * time.Second`; `326`; `342`; `371`. `grep -n 'd.startOutOfTimeReprobe()' host/daemon/daemon.go` = `1096`. No test names `reprobeOutOfTimeProfiles` (`grep -rln 'reprobeOutOfTimeProfiles\|outOfTimeReprobeDelay' host/daemon/*_test.go` empty; control `grep -rl 'runSchedulerTick' host/daemon/*_test.go` = 2 files) |
| V7 | Only probe-out-of-time profiles are kept for a retry | `grep -n 'st.OutOfTimeProfiles = append\|func loadExecProfilesDir\|case err != nil:\|data, err := os.ReadFile(abs)' host/broker/exec_startup.go` | `327` (inside `if spent {` at `323`); `361`; `395`; `618` |
| V8 | A load failure keeps no profile | `read host/broker/exec_startup.go` offset 361, limit 100 | `exclude := func(why string) { st.Excluded = append(st.Excluded, ExecProfileExclusion{File: file, Project: stem, Reason: why}) }`; `case err != nil: exclude(err.Error())`. No profile is stored |
| V9 | Schedules are not in the quickstart | `grep -c 'ailang-worldd schedule' docs/QUICKSTART.md` | 0. Control: `grep -c 'episode start' docs/QUICKSTART.md` = 20. Only user doc: `apps/world-assistant/README.md:67-69` |
| V10 | A load failure is never retried; the awaiting-review skip is silent | throwaway `go test ./host/broker/ -run TestZZ594LoadFailureIsNeverRetainedForRetry -count=1 -v` and `go test ./host/daemon/ -run TestZZ594AwaitingReviewSkipsSilently -count=1 -v` (env per brief; both files deleted, `git status --short` empty after) | broker: `excluded: map[cphu:... read_roots: ".../loop-a" does not resolve: EvalSymlinks: too many links]`, `OutOfTimeProfiles=0 ... Profiles=map[]`, `after repair: err=<nil> loaded=1`. daemon: `next_run_in_past=true last_outcome="ok" breaker.failures=0 awaiting="sched-20261211t072601z-cf45b1d9"`, `launched=0 errLog.bytes=0 errLog="" runs=1` |
| V11 | The two open PRs do not touch these files | `git ls-remote origin 'refs/pull/1150/head' 'refs/pull/1027/head'`; `git diff --name-only <merge-base> <head>` | #1150 head `aa4197e7` (base `08efa002`): `host/surfacepage/app/app.js`, `host/surfacepage/assistant_workbench_test.go`. #1027 head `384dd6b7` (base `6429012d`): `design_docs/planned/w-website-claims-roadmap.md`, `design_docs/world-mission.md`. `gh pr view` failed (TLS), so titles come from `git log -1` |
| V12 | `host/schedule` is outside the law ratchet | `python3` over `design_docs/semantic-laws.json` | `ratchet.scope` has no `host/schedule` glob; `EvaluateQuota` and `EvaluateCircuitBreaker` are exempt entries in `host/approval/quota.go` |
| V13 | A new sketch moves the gate totals | `git show --stat --format='%h %s' b0808e8b` | 6 files: the sketch, `design_docs/semantic-laws.json`, `scripts/verify_ail.sh` (35 lines), `host/verifygate/module_manifest_gate_test.go` (15 lines), two Go files |
| V14 | The pinned verifier expresses the law | `$HOME/.pinned-ailang/v1.0.0/ailang ai-check sketches/zz594scheduleblock.ail` (cwd `design_docs`); same binary `test` | `"outcome": "verified", "obligations": 3, "verified": 3, "counterexample": 0`; `check.passed: true`; `Passed: 16, Failed: 0`. File deleted after the run |
| V15 | The context-root census is exact | `grep -n 'reprobeOutOfTimeProfiles\|Background' host/store/context_roots_test.go`; `sed -n '236,262p'` on the same file | `:102 "host/daemon/workspace.go\|reprobeOutOfTimeProfiles\|Background": 1`; `:251 if !reflect.DeepEqual(got, contextRootPins)` fails the test |
| V16 | The preset names its profile in `profile`; `episode start` matches the project | `grep -n -F 'json:"profile,omitempty"' cmd/ailang-worldd/preset.go`; `grep -n 'x.Project == r.prof.Project' cmd/ailang-worldd/episode.go`; `sed -n '144,149p' host/daemon/surface_allowances.go` | `preset.go:70`; `episode.go:588`; `surface_allowances.go:144-149` decode `Profile string \`json:"profile"\`` |
| V17 | The store decodes leniently; the schema is v1 | `grep -n 'json.Unmarshal(raw, &parsed)\|StoreSchema = ' host/schedule/store.go` | `:138`; `:24 "world/schedules-store/v1"` |
| V18 | A pre-mint crash counts as a failed run | `grep -n 'episode launch failed before session mint' host/daemon/surface_schedules.go` | `:532` passes `false` to `RecordFinish` |
| V19 | M1–M4 live state | controller, iteration 594 (commands not passed to the designer; recorded as given) | M1–M4 in § Problem. Not re-read: the designer may not read `~/.ailang` |
