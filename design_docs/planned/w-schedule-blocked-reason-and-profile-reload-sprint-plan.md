# Iteration 594 · Schedule blocks and bounded profile recovery

Implement issue #996, row 308(a), approved r2 in [the design](w-schedule-blocked-reason-and-profile-reload.md), including both quorum rounds and the cause amendment (lines 189–199). Base 5a051c27. Worktree only. No Git writes, messages, live state, activation or UI edits.
Four design milestones, five increments, each required to pass its own gates. Split M1 at the store boundary for writer coordination and lifecycle tests. Budget additions plus deletions including tests and formatting. Measure each increment against the previous one, cap 250, split again before overflow. Controller commits.
One owner per AC (world-mission.md:1584–1597). Earlier tests in a later AC are prerequisites. Each mutation below edits production unless marked drift. A later test may mutate a file from an earlier increment. Mutations never enter the shipped line count. Spaced slash-separated alternatives are individual mutations, always with the one killer on that row. The AC number identifies its owner only in the ownership list. Place tests in their milestone’s listed test files by package. Use block_test.go for the two law and stability tests, store_test.go for the remaining store tests. Use workspace_retry_test.go for retry worker tests, surface_schedules_test.go for tick and HTTP tests. Test functions take (t *testing.T) with no return. Run each separately, demand the named assertion fail, restore just that edit, rerun green. Never count build errors, skips or zero matches.

## Controller amendments

- **CA1, delivery in two sprints.** M1a and M1b ship first, as one PR. They cover the silence issue #996 reports and need nothing from M2 to M4. M2, M3 and M4 are the second sprint, in a later iteration, against the same design and plan. `exec_profile` is documented in the help text in M1b only if M4 ships with it: M1b's help and QUICKSTART list the six kinds it can write, and M4 adds the seventh.
- **CA2, budget.** The allocations sit 2 to 7 lines under the 250 cap. If an increment would pass 250, split it at a test boundary into its own increment and say so. Never trim a test to fit.

## Judge rulings (plan judge, round 1: FAIL 72, one blocking finding)

These win over the older text below, in the increment sections and in the sprint JSON.

- **JR1 (blocking B1, M1a and M1b): no lock file, no flock, no forced load.** Drop `beginWriteLocked`, the `.lock` file, the `os.SameFile` check, the `expected` snapshot argument and the test `TestStoreBlockWriterIsolation` with its two rows. Every store method keeps the `reloadIfChangedLocked` call it has today. The reason: a forced load makes `EvaluateDue` answer "not due" on a corrupt file, where today it keeps the cached records and launches, and the tick would say nothing. That is the silent stall #996 reports. The lost update between the CLI and the daemon exists today and the approved design does not claim to fix it. A block written over a fresh pause is cleared by the next tick.
- **JR2 (M1a): `SetBlocked(id, kind, detail string, now time.Time) (bool, error)`.** Under `s.mu`: `reloadIfChangedLocked`, missing ID gives `ErrNotFound`, empty kind means the zero value, no `BlockChanged` means `false, nil` with no write, otherwise save once and restore the old record on a save error. `TestStoreBlockLifecycle` also covers: a removed ID gives `ErrNotFound` and is not re-created, and a pause written by a second Store is visible to the next `SetBlocked`. **A file that does not parse is never overwritten by a block:** when the reload failed (the file's mtime or size still differs from what is loaded), `SetBlocked` returns that load error, `false`, and writes nothing. An operator's broken hand edit then stays for them to fix. The tick logs `ailang-worldd: scheduler record block <id> failed: <err>` once per distinct text, through JR3's map. Mutant: save anyway; killed by `TestStoreBlockLifecycle` (file bytes unchanged, error returned).
- **JR3 (M1b): a refusal the tick cannot name is still logged.** When `EvaluateDue` answers false with an empty kind, the tick logs `ailang-worldd: scheduler <id> not evaluated: <text>` once per distinct text for that schedule (an in-memory map on the daemon, used only by the tick, entry deleted when the schedule evaluates again), and clears a stored block so that an old reason does not stay. The one exception is a schedule that no longer exists: no line, entry deleted. This covers an invalid breaker or quota policy and an unsupported trigger. Test `TestSchedulerTickLogsUnnamedRefusal`: an invalid policy, three ticks, one line, old block gone. A corrupt `schedules.json` with cached records still launches a due schedule, as today. Mutants: drop the line; log on every tick; keep the old block.
- **JR4 (M1b): help and QUICKSTART list six kinds**: awaiting_review, overlap, cooldown, quota, breaker_limit, allowance. `TestScheduleCLIBlocked` pins those six. M4 adds `exec_profile` to `cmd/ailang-worldd/schedule.go`, its test and QUICKSTART, and runs L.
- **JR5 (M1a): CI runs the sketch's rows.** `scripts/verify_ail.sh` gets a named test leg for `scheduleblock.ail`, in the shape of the latest existing sketch leg (Legs 2c to 2j), with its count pinned.
- **JR6 (M1b): the AC17 mutants act at the call site**: skip the `recordScheduleBlock` call at the paused refusal, and at the not-due refusal. Removing one condition inside the helper is not the mutant.
- **JR7 (M4): the AC11 "accept path" arm** must put the path string in both the exclusion list and the pending set, or the mutant is equivalent.

Round 2: PASS 84, no blocking finding. Its small points, applied:

- **JR8 (M1b): one map entry per schedule and line type.** Drop the "not evaluated" entry when `EvaluateDue` next names a result or answers due. Drop the "record block failed" entry only when `SetBlocked` next returns no error. Test arm in `TestSchedulerTickLogsUnnamedRefusal`: a corrupt file with a cached, quota-refused schedule, three ticks, one "record block failed" line. Mutant: drop the entry whenever the schedule evaluates.
- **JR9 (M1a): the load error.** `reloadIfChangedLocked` returns its load error; existing callers ignore it as today; `SetBlocked` uses it. An in-memory store (empty path) has none.
- **JR10 (M1b): the map is a field on `Daemon`** in `host/daemon/daemon.go`, which joins M1b's files. The D and R patterns gain `Logs`. Expect M1b to split in two (CA2): the store's refusals first, then the tick and views.
- **JR11: fixtures.** The corrupt bytes differ in size from the loaded file and the block kind passed is a changed one. The invalid policy is written into the file by hand, since `Upsert` validates.

## Result of the first delivery (iteration 594)

M1a and M1b landed in PR #1170, merge `7e79f33f`, as four increments of 229, 249, 243 and 213 changed lines (CA2). The store lifecycle tests moved from M1a to M1b, and the tick and views became M1c and M1d. Code judge PASS 89, zero blocking.

- **JR12, first increment of the second delivery.** From the code judge: (1) the "record block failed" line repeats on every tick when the directory cannot be written, because the error names a random temp file: build the once-only key from the unwrapped cause and still print the full error; (2) `ErrNotFound` from `SetBlocked` returns without a line, and entries of both line types are dropped for a removed schedule; (3) a cancelled context records no block (a shutdown during a tick can store `allowance Internal`); (4) pin the removed-during-tick check, which no test kills today. One test arm and one mutant each.
- **Correction to JR1.** A CLI pause that lands between a block write's reload and its rename is lost, and the next tick does not bring it back. The window is short and opens only when a reason changes. Every other write from the daemon has the same window today.

## Result of the second delivery (iteration 595)

JR12, M2, M3 and M4 landed in PR #1172, merge `0cc78d00`, as fourteen increments under the 250-line cap (CA2): M2-0, M2a to M2c, M3a to M3d, M4a to M4c, M2-J, M4-J and M4-K. Row 308(a) is complete.

- **JR13 (M2-J), from the M2 judge (PASS 91).** A retry that applies no forbidden roots to `argv[0]` or a cache seed now fails a test. A profile with several bad commands is classified in sorted command order, and a permanent error wins, so its startup digest no longer depends on map order.
- **JR14 (M4-J), from the controller's reading of M3.** The probe budget running out vetoed promotion, as if it were a shutdown, so one slow profile blocked a sibling whose probe had passed. Only the stop signal vetoes now.
- **JR15 (M4-K), from the M3/M4 judge.** A retry refuses a file that is no longer a regular file, because a pipe would block the read and stop every other retry. Startup is unchanged there: `--exec-profile` may be a pipe. The help text now covers the startup re-probe and a failed probe. Three surviving mutants gained tests: the 5 minute deadline wiring, the lock in the pending lookup, and the loop's stop case.
- **Judge, M3 and M4:** FAIL 78 on `a6a13880` with one blocking defect (the probe budget veto, JR14); after M4-J and M4-K, PASS 92 with none blocking on `d4c0244f`. Restoring the veto at either site now fails a test.
- **Live check:** on a private daemon with the real sandbox, a profile left out for a missing read root was loaded and probed 62 s after the directory was created, with no restart.
- **Left as it is.** The retry probes with the sandbox and node found at startup. If node is upgraded within the 24 hours and the old binary is gone, a repaired profile fails its one probe and needs a restart. Neither background worker is joined on `Close`, so that a stuck read cannot hold up shutdown. A file swapped for a pipe between the retry's type check and its read, or a hung mount, can still hold one pass; the 24 hour deadline still releases waiting schedules. Under an outer container a load failure has no digest, so it is not retried, although the help text does not say so. The veto at commit and the return at the top of the promotion loop cover for each other in the tests: only removing both fails one.

## Commands and untouched baseline

From root in zsh or bash, fresh isolation per leg. Run C on every increment and the letters beside its heading. Require clean gofmt on touched Go files.
```sh
export AILANG_BIN="$HOME/.pinned-ailang/v1.0.0/ailang" GOCACHE="$HOME/.cache/ailang-mission-go"
export WORLD_PKG_AILANG_BIN="$AILANG_BIN"
iso=$(mktemp -d "$TMPDIR/plan594.XXXXXXXX") || exit 1
export AILANG_STATE_DIR="$iso/state" AILANG_CACHE_DIR="$iso/cache"
mkdir -p "$AILANG_STATE_DIR" "$AILANG_CACHE_DIR"
go test -count=1 -run '^$' ./host/{schedule,broker,daemon,verifygate,store,lawratchet} ./cmd/ailang-worldd # C
go test -count=1 ./host/schedule ./host/lawratchet # S
go test -count=1 -run '^TestModuleManifest(RejectsStrayModule|EmptyAllowlistFailsLoudly)$' ./host/verifygate # V
go test -count=1 -run '^TestProduction(ContextRoots|GoSurface)$' ./host/store # G
go test -count=1 -run '^Test(SchedulerTick(Behavior|Pause|Zero|Records|Clears|Blocks|Does|Launches|Run|Refusals)|SurfaceSchedules|RetryExcludedLoads|RetryPass|Reprobe|ExcludedLoad|HotAdmitted)' ./host/daemon # D
go test -count=1 -run '^Test(ExecProfilesDir|CheckExecReadRoots|ParseExecProfileProbe|RetryExcluded|LoadErrorClass|StartExecOuterContainer)' ./host/broker # B
go test -count=1 -run '^TestScheduleCLI' ./cmd/ailang-worldd # L
go test -race -count=1 -run '^Test(SchedulerTick(Behavior|Pause|Zero|Records|Clears|Blocks|Does|Launches|Run|Refusals)|RetryExcludedLoads|RetryPass|Reprobe|ExcludedLoad|HotAdmitted)' ./host/daemon # R
bash scripts/semantic_share.sh --check # H
./scripts/verify_ail.sh # A
go test -race -count=1 -run '^TestExecTool(RegisterProfile|ConcurrentCallersShareOneProbe)' ./host/broker # T
go test -race -count=1 -run '^Test(Store|SetBlocked|ScheduleBlock)' ./host/schedule # F
```
At 5a051c27 before edits, `git status --short` empty before and after. C gave seven ok [no tests to run]. S schedule 0.428s and lawratchet 0.893s, V 28.768s, G 0.399s, D 0.626s, B 0.246s, L 0.373s, R 2.298s, T 2.012s and F 1.602s all ok. H silent exit 0. A printed “44 modules” and “verify gate PASSED: 16 required identities verified, 42 named tests pass, 1195 se-tools named tests pass”.
New tests, future sketch and mutants are unmeasured. D/R use handler recorders (host/daemon/surface_approve_rig_test.go:39–47,112–120). Socket legs including real probes are **UNINFORMATIVE UNDER SANDBOX** (host/broker/exec_probe.go:303–314,756–766). Controller verifies those outside. Avoid the Git-writing CI fixture (host/daemon/scheduler_delivery_test.go:40–66,1064).
For each named killer use its package with `go test -count=1 -timeout 60s -run '^TestName$' -v`, adding `-race` for concurrent cases. Use the complete name and select individual table cases where shown. For a stall use entered/release/done channels with cleanup release and bounded receive, never sleep. No wall-clock interval waits.

## Planner corrections

Line references below use the base tree. S = host/schedule/store.go, D = host/daemon/surface_schedules.go, W = host/daemon/workspace.go, O = host/daemon/daemon.go, L = host/broker/exec_startup.go, P = host/broker/exec_profile.go, T = host/broker/exec_tools.go, C = cmd/ailang-worldd/schedule.go, Q = host/approval/quota.go.

|Path and evidence|Required result|
|---|---|
|D:469–480 nil store, empty list, cancelled before next item|Leave unvisited records alone. Preserve the existing cancellation point.|
|D:481–536 live or unminted inside 15s, minted completion with delivery/review, zero-session failure, inactive non-running|All fall through. Refresh rec after reconciliation including failure (S:496–506 can pause). Overdue live/grace can block overlap. Clear obsolete overlap on finish, then re-evaluate.|
|D:538–548,409–421 and host/daemon/scheduler_delivery.go:161–215|Finished/cleaned or merged/closed CI clears review and falls through, so replace with current reason or clear. Still waiting must also clear for paused, future or event.|
|D:550–556 and S:397–444|Due refusal and allowance refusal each replace or clear. Drift pauses in the call. Overlap, breaker and quotas precede time. Event can hit an earlier guard. Never rely on event refusal alone.|
|D:557–565 and S:449–532|Spawn error skips RecordStart. Clear in RecordFinish too, retain counted failure. Success clears in RecordStart. Keep the existing record-start error line. A failed disk write cannot promise a durable clear.|
|C:246–254,320–326,371–377 and S:235–261,277–291,311–316|Clear in upsert, pause, resume and review change. Remove deletes the record. Resume recomputes next (S:541–564), so immediate relaunch is conditional. Keep count on upsert, enabling a lowered breaker limit.|
|C:417–474 and D:748–809|CLI run-now records start before wrapper and finish either way. Surface run-now can reconcile first, records start only after spawn. Clear on these transitions. Manual refusals and Surface spawn error make no new scheduled decision, retain last tick unless reconciled.|
|S:80–87,155–170,233–246,567–612|The mutex is per Store. Stat/reload then whole-file rename permits lost updates today. A block change creates extra windows at previously read-only exits, even for an unrelated CLI edit. Equal size/mtime can hide a rename. Serialize cooperating writers and reject stale tick snapshots. Older binaries remain uncoordinated.|
|P:152–159,315–324,348–350,457–459,550–589 versus r2 V27|Parsing already stats and hashes command and probe executables. Distinguish their path failures from byte validation. Exercise L:633,636 separately after parse. L:710–722 owns the read-root error.|
|T:35–54,170–216 and W:378–399|RegisterProfile itself resolves and stats paths and writes cfg.Profiles (shared via L:297, W:306). Split preparation from publication so even registration I/O runs unlocked.|
|O:1094–1096,1477–1508 and W:364–378,409–424|Close alone need not trigger the HTTP shutdown callback. Signal before tool teardown. Abort currently bypasses cleanup. A slow worker must never own the scheduler's read lock.|
|L:225,240,272–298,333–338 and W:203–211,306–309|Outer container lacks promotion infrastructure. Preserve nil Only even for a lone recovery until restart. A retry probe uses the background budget at W:355–362.|

## M1a · Block laws and safe store updates

**Owns AC10** · Run C, S, F, G, H, V, A · +229 −15 = 244 lines (244 cumulative).

`design_docs/sketches/scheduleblock.ail` 17 · `scripts/verify_ail.sh` 2 · `design_docs/semantic-laws.json` 2 · `host/verifygate/module_manifest_gate_test.go` 15 · `host/schedule/block.go` 20 · `host/schedule/store.go` 96 · `host/schedule/block_test.go` 58 · `host/schedule/store_test.go` 34.

Before authoring, read pinned `"$AILANG_BIN" prompt` and inspect `"$AILANG_BIN" builtins list` (baseline line counts 3022 and 412). Add module sketches/scheduleblock. Give each pure export an exact equivalence ensures first, then rows and implementation. From design_docs run pinned `ai-check sketches/scheduleblock.ail` and `test sketches/scheduleblock.ail`. Require both identities verified, zero errors and ten passing rows.

Mirror scheduleOverdue with `ScheduleOverdue(nextRunAtUnix, nowUnix int64) bool` for positive next and now >= next (zero, negative, early, equal, late). Mirror blockChanged with `BlockChanged(prevKind, prevDetail, nextKind, nextDetail string) bool` for either difference (empty equal, populated equal, kind only, detail only, clear). Use int and string inputs and bool outputs in the sketch.

In block.go define `BlockState{Kind string, Detail string, SinceUnix int64}` with kind, detail, since_unix (each omitempty). Add value `Blocked BlockState` tagged `json:"blocked,omitzero"` to ScheduleRecord and use the same value/tag in both views. Keep world/schedules-store/v1 (S:24,138–147).

Add `(*Store).beginWriteLocked() (release func(), err error)`. Under s.mu skip disk for empty path. MkdirAll parent 0700, open persistent path+".lock" 0600, syscall.Flock LOCK_EX (descriptor ownership precedent host/store/writer_lock_unix.go:13–26,35–55), force loadLocked, close on error or deferred release after save. Never unlink the lock or lock the replaced inode.

Replace reload at S:233,256,272,306,327,395,455,487 with that guard, returning each method's zero result and error on failure (EvaluateDue returns false and error text, typed in M1b). Keep ordinary reads cheap, retain os.FileInfo on load/save, add !os.SameFile to S:168 and reset on absence. No lock spans a launch.

Implement `(*Store).SetBlocked(id, kind, detail string, now time.Time, expected ...ScheduleRecord) (bool,error)`. The optional single snapshot extends r2 for stale decisions. Under same guard refuse missing with ErrNotFound, skip mismatched expected via reflect.DeepEqual, normalize empty kind to zero. Only on BlockChanged set nonempty SinceUnix=now.Unix(), save once, restore old record on error, return true only on success. Leave UpdatedAtUnix alone. The older writer compatibility check concerns the JSON schema only. Do not claim that mixed versions cooperate on the lock.

Zero Blocked in Upsert, SetPaused both ways, changed SetAwaitingReview, drift pause, RecordStart and RecordFinish in their existing save. Never recreate removed IDs. In block_test.go replay sketchtest.Load and Replay with quoted names, Int/Str and exact 10 (host/sketchtest/sketchtest.go:107–135,165–181). Use store_test.go:testSpec (16–37) and real temp stores.

Gate edits (correction to r2 lines 100–101,132). Insert scheduleblock.ail between policylaw and storejournal in LEG1_MODULES and the literal old at host/verifygate/module_manifest_gate_test.go:591–636. Pin both bare names in REQUIRED_VERIFIED. Keep EXACT_TOTAL_VERIFIED=16, EXACT_TOTAL_TESTS=42, EXACT_SE_TESTS=1195 (scripts/verify_ail.sh:182–228,351,478–510,869,1004). No kernel golden change.

In that manifest test update checks and diagnostics at 96–97 (files 47, ailFiles 45), 221 (`pristineMarker = "✓ 16/16 required world/ identities verified across 45 module(s)"`), 231–232 (files 47), 335–336 (ai-check lines 45).

Add a bindings entry (source sketch path, laws explicit pair, test block_test.go, func TestScheduleBlockSketchDrift, go block.go, all paths repo-relative) and sources entry (path, role mirrored) per design_docs/semantic-laws.json:31,53. Leave ratchet.scope and exempt unchanged (:66, host/lawratchet/lawratchet.go:190–214,253–266). H checks quoted names, sources and bindings without a count pin (scripts/semantic_share.sh:42–45,87–113,156–182,216). `bash scripts/semantic_share.sh` gave bound_laws 205, unbound_laws 0, go_only_groups 0. Expect 207/0/0, line totals derive from tracked files after controller commit.

|Check|Mutate|Single killer|Required observation|
|---|---|---|---|
|drift|scheduleblock.ail · flip one expected row of each law|`TestScheduleBlockSketchDrift`|row mismatch for that export|
|law|block.go · use > at equality / ignore detail / ignore kind|`TestScheduleBlockSketchDrift`|equal-time / detail-only / kind-only row differs|
|AC4 prerequisite|store.go · always save / reset since / skip detail change / skip clear / resave empty|`TestSetBlockedCooldownDetailIsStable`|same cooldown twice, new deadline, clear twice give T F T T F, exact since then zero and same inode on repeats. Add real EvaluateDue in M1b|
|AC10|store.go · bump schema / make blocked non-optional / reject unknown fields|`TestStoreOpensFileWithoutBlockedField`|literal v1 opens, zero omitted. Save block, decode and re-encode via legacy-shaped struct without Blocked, reopen with original spec/run intact and no block. Include unknown field in old fixture|
|lifecycle|store.go · omit clear independently at upsert / pause / resume / review set / review clear / start / finish success / finish failure|`TestStoreBlockLifecycle`|seed before each operation and reopen, zero block. Remove then stale SetBlocked returns ErrNotFound, no resurrection|
|writers|store.go · skip flock / skip reload / skip inode check / ignore expected / accept missing|`TestStoreBlockWriterIsolation`|hold beginWriteLocked, second fd LOCK_NB must contend. Two stores, equal-size equal-mtime replacement, CLI pause and sibling edit visible, stale snapshot cannot reblock or overwrite, deleted ID stays gone. Hold the snapshot across a CLI update to the same ID while still overdue, with unchanged timestamp, not just removal|
|errors|store.go · save on corrupt input|`TestStoreBlockWriterIsolation`|malformed reload returns error, changed false, file untouched|

## M1b · Refusal order, tick and both views

**Owns AC1, AC2, AC3, AC4, AC9, AC17** · Run C, S, F, D, L, R · +222 −24 = 246 lines (490 cumulative).

`host/schedule/store.go` 41 · `host/schedule/store_test.go` 31 · `host/schedule/block_test.go` 9 · `host/daemon/surface_schedules.go` 35 · `host/daemon/surface_schedules_test.go` 94 · `cmd/ailang-worldd/schedule.go` 6 · `cmd/ailang-worldd/schedule_test.go` 22 · `docs/QUICKSTART.md` 8.

Add `DueRefusal{Kind, Detail, Text string}` in S. Change only `(*Store).EvaluateDue(id, currentPresetSHA string, activeLive bool, now time.Time) (bool, DueRefusal)`. Preserve every sentence in Text. Adapt D:550 and host/schedule/store_test.go:126,145,150,175,310,330,338 (Contains and %q diagnostics use reason.Text).

Preserve S:397–444 order. Lock/load failure or missing → empty kind with Text (no write). Pause with or without reason → paused. Awaiting → awaiting_review/episode. Live → overlap/ActiveEpisode. Call EvaluateCircuitBreaker once, preserve drift pause save. Check invalid policy before assigning a kind. Classify paused or breaker-paused first, then positive future CooldownUntilUnix → cooldown/decimal deadline, reached positive MaxConsecutiveFailures → breaker_limit/decimal limit, invalid → empty. Use facts, never parse Text (Q:189–208).

Then EvaluateQuota → quota/q.Window (daily, weekly, monthly in Q:113–157), event → event, zero or future → not_due, unsupported → empty with Text, due → true with zero refusal. Invalid records must never create a new kind.

In D add `(*Daemon).recordScheduleBlock(rec schedule.ScheduleRecord, kind, detail string, now time.Time)`. Clear on rec.Paused, event trigger, !ScheduleOverdue, paused, event or not_due. Pass rec to SetBlocked. On error log `ailang-worldd: scheduler record block %s failed: %v\n`. Only on changed nonempty log `ailang-worldd: scheduler %s not launched: %s %s (since %s)%s\n` with ID, kind, detail, now.UTC().Format(time.RFC3339), suffix.

Use empty suffix except awaiting_review with nonempty LastPRURL and status draft_pr, downgraded_to_draft, awaiting_ci, auto_merge_armed or merged (host/daemon/scheduler_delivery.go:328–427). Append one space and URL there only. S:335–341 retains old URLs. Keep URL out of detail.

Refresh rec via Get after active completion (continue if removed). Record awaiting_review at D:546 before continue, ref.Kind/Detail at 552 (skip empty errors), allowance/class from second return at 554–555. Launch next. Never pre-clear at top of tick. Set surfaceScheduleItem and buildSurfaceScheduleItem at D:33,569. JSON paths schedules[].blocked and CLI [i].blocked (C:69–95,121–125).

Map in makeScheduleCLIItem. After C:149 print `  blocked since %s: %s %s\n` for nonempty kind with formatUnixOrNone (C:477–482). Add to scheduleHelp verbatim “blocked: the schedule was due and was not launched; kind and detail say why (awaiting_review, overlap, cooldown, quota, breaker_limit, allowance, exec_profile)”.

Add Standing schedules to QUICKSTART with scratch file and both list forms. Execute verbatim with `go build -o "$iso/ailang-worldd" ./cmd/ailang-worldd` and `export PATH="$iso:$PATH"`. Use `dir=$(mktemp -d "$TMPDIR/schedule.XXXXXXXX")`, `ailang-worldd schedule add --file apps/world-assistant/heartbeat.schedule.json --presets-dir "$dir" --schedules-file "$dir/schedules.json"` then `ailang-worldd schedule list --schedules-file "$dir/schedules.json"` and repeat with --json. Show one blocked output example explicitly labelled illustrative.

Reuse setupEpisodeLaunchRig, seedStandingAllowance, lockedLog and fake launcher (host/daemon/surface_episode_launch_test.go:33–90, startup_under_load_test.go:31–46, surface_schedules_test.go:196–227). Keep review worktree present for waiting, absent for cleanup. Exercise allowance exhaustion with the draw at surface_episode_launch_test.go:185–228. Use separate fixtures for allowance drift with PauseOnDrift off and Internal with missing DB path.

In TestStoreDueRefusals use in-memory records for unreachable or invalid states. Add unknown-trigger and invalid breaker controls. Keep the two existing launch diagnostics at D:559,564 verbatim. Validate JSON by raw keys as well as typed values.

|Check|Mutate|Single killer|Required observation|
|---|---|---|---|
|AC1|surface_schedules.go · omit waiting write / omit PR suffix / append stale PR|`TestSchedulerTickRecordsBlockedReason`|overdue waiting stores exact episode and since, zero launches, exact log with PR and no URL for delivery_failed. Cover all five PR statuses and empty URL|
|AC2|store.go · save unchanged|`TestSchedulerTickRecordsBlockedReason`|hold file open after first tick to prevent inode reuse. Three advancing ticks, first inode replaced, first to second and third os.SameFile, equal bytes and unchanged since|
|AC2|surface_schedules.go · log unchanged / log clear|`TestSchedulerTickRecordsBlockedReason`|one not launched line across three ticks, clearing adds none|
|AC3|surface_schedules.go · record quota without overdue check / record waiting without overdue check / persist not_due directly|`TestSchedulerTickRecordsBlockedReason`|future with daily quota full / review / idle has zero block|
|AC4|store.go · substitute countdown Text for deadline|`TestSetBlockedCooldownDetailIsStable`|two EvaluateDue calls a second apart yield same decimal detail and one save|
|order|store.go · mislabel missing / paused plain / paused with reason / awaiting / overlap / breaker paused / drift / cooldown / lowered limit / quota / event / no next / future / unsupported / due / invalid breaker / omit drift clear / reorder overlap and drift / reorder breaker and quota / reorder cooldown and limit|`TestStoreDueRefusals`|table checks bool, Kind, Detail and Text for each. Seed drift with old block and require persisted paused plus clear. Exercise weekly and monthly separately. Invalid breaker never produces a limit. Check direct overlap before drift, breaker before quota, and cooldown before lowered limit|
|refusals|surface_schedules.go · skip due record for overlap / quota / breaker_limit / cooldown|`TestSchedulerTickBehavior`|extend live and daily fixtures (surface_schedules_test.go:239–276), add failure then lower limit and active cooldown, exact kind/detail for all four|
|refusals|surface_schedules.go · discard class separately for AllowanceRequired / AllowanceDrift / AllowanceExhausted / Internal|`TestSchedulerTickRefusals`|due fixture persists allowance plus each exact class, launcher untouched|
|AC9|surface_schedules.go · omit Surface mapping / leak zero|`TestSurfaceSchedulesGetAndUsage`|GET checks all three nested fields on seeded item, absent when clear|
|AC9|schedule.go · omit CLI mapping / text line / help sentence|`TestScheduleCLIBlocked`|decode array, pin all three fields, indented UTC line and exact help, clear item has neither line nor key|
|AC17|surface_schedules.go · omit clear at paused refusal / record waiting while paused / omit not_due clear / ignore explicit event guard / bypass review cleanup|`TestSchedulerTickClearsStaleBlock`|second Store pause then inject stale block, paused with and without review, future stale, event with earlier refusal and forced past timestamp, cleaned future review. Tick, reopen, zero and review cleared where finished|
|lifecycle|surface_schedules.go · skip spawn-error finish / skip successful start / clear on manual refusal|`TestSchedulerTickRunTransitions`|seed block then force launcher error → failed count one and clear, success → running and clear. Surface run-now denied retains, accepted clears (surface_schedules_test.go:158–184). Use getSurfaceSchedules to confirm old reason gone after start|
|guards|surface_schedules.go · handle cancelled item / skip grace / retain overlap after completion|`TestSchedulerTickRunTransitions`|nil store safely returns, pre-cancelled context preserves seeded block, due inside grace records overlap, completion at grace clears or replaces it|

## M2 · Retry only identical, admissible directory bytes

**Owns AC6, AC13** · Run C, B, T, G, D · +218 −29 = 247 lines (737 cumulative).

`host/broker/exec_startup.go` 120 · `host/broker/exec_profile.go` 20 · `host/broker/exec_startup_retry_test.go` 81 · `host/daemon/workspace.go` 11 · `host/daemon/workspace_retry_test.go` 15.

Add EnvDependent bool to ExecStartupError and ExecProfileError, StartupSHA256 string (lowercase hex, empty absent, JSON "-") to ExecProfileExclusion. Store `ExecStartup.LoadInputs ExecLoadInputs` with Paths ExecHostPaths, forbidden []namedRoot, LongMaxTimeoutMS int and sources map[string]string. In loadExecProfilesDir build the inputs from its arguments and st.LongMaxTimeoutMS so direct fixture calls also work. Capture normalized L:161–187 inputs in StartExec, clone sources after applyProbe. Keep all existing function types and diagnostic strings.

Extract `readExecProfile(file string, forbidden []namedRoot) ([]byte,error)` from L:604–621 including Abs, EvalSymlinks and placement before single read. Use it for flagged, directory and retry. Split `loadExecProfileBytes(file string, data []byte, in ExecLoadInputs) (*ExecProfile,error)` at L:622, passing parsed result into `checkExecProfilePaths(file string,p *ExecProfile,in ExecLoadInputs) error` for L:626–660. Drop unused abs here. Keep flagged load fatal (L:224–237).

Use `repairableHostPath(path string) bool` with os.Stat on original spelling. Return true only on success or errors.Is ENOENT, ENOTDIR, EACCES, ELOOP. Default false including EINVAL and ENAMETOOLONG. Mark L:633,636,652,655 through this helper and L:717 via ExecProfileError, propagate through L:643 and 624 using errors.As. Never classify by message.

At P:550–576 keep relative-with-slash and '=' policy permanent. For executable lookup failure retain a repairable candidate only among legal spellings, handling bare-name PATH alternatives. Use `type argvPathError struct{ error }` as marker for eligible resolution failures, propagate to ExecProfileError at P:350,459. Preserve hash I/O failure classification by actual cause, default permanent. All structural validation, placement and readRootOk denials remain permanent.

Keep L:361–389 skips. Replace switch with `admitDirProfile(stem string,p *ExecProfile,err error,loaded map[string]*ExecProfile,sources map[string]string) string`. Return err.Error first, then original stem mismatch and duplicate strings (L:398,400), else empty. Directory exclusion File remains original absolute file, Project stem. Only readable EnvDependent load failure outside outer mode with no configured stem gets a digest of those exact bytes. No digest for probe failures, proposed/new files, duplicates or known wrong stems.

Implement `RetryExcluded(x ExecProfileExclusion,in ExecLoadInputs,loaded map[string]*ExecProfile) (*ExecProfile,string,error)`. Missing digest, unreadable/gone or unequal SHA → nil, empty, error `changed since startup; restart serve to load it`. Treat profile-file placement refusal as terminal before reading any bytes. Parse only matching buffer, apply same admission. Return nil, empty and typed load error or permanent admission error, else profile, x.File, nil. Never rescan directory.

At W:371 introduce per-workspace `probeEach func(context.Context,broker.ExecProbeConfig,[]*broker.ExecProfile)([]error,error)` default broker.ProbeExecProfilesEach. On global abort clear both staging fields under e.mu before returning, retain exclusions and `ailang-worldd: background exec re-probe aborted: %v\n`. Extend cleanup in M3.

Use dirFixture/writeDirProfile (host/broker/exec_profiles_dir_test.go:18–44) and profileJSON (exec_profile_test.go:36–61), remove unrelated roots/seeds. For post-parse argv checks mutate the parsed fixture's path before checkExecProfilePaths. Give every negative a valid sibling or positive control.

|Check|Mutate|Single killer|Required observation|
|---|---|---|---|
|AC6|exec_startup.go · skip digest / hash wrong bytes / allow absent digest / ignore gone file|`TestRetryExcludedAdmitsOnlyStartupBytes`|pin startup hash, repair then accept original bytes, reject whitespace-only edit, empty digest and unlink with exact error. Repoint profile to forbidden same-byte file and require refusal|
|AC6|exec_startup.go · skip placement / ignore cap / bypass duplicate on retry|`TestRetryExcludedAdmitsOnlyStartupBytes`|reject forbidden same-byte symlink retarget, lower test cap below command timeout and inject loaded project separately. Nil profile and matching reason|
|AC8 prerequisite|exec_startup.go · digest wrong stem / unreadable / duplicate / outer / swallow flagged failure|`TestRetryExcludedSkipsWrongStemAndUnreadable`|wrong name, dangling file, duplicate including broken same stem and outer exclusion have empty digest. Flagged invalid profile fails startup|
|AC14 prerequisite|exec_profile.go · mark JSON / unknown field / bad project / invalid command / invalid probe / slash path / equals policy repairable / drop command path mark / drop probe path mark|`TestLoadErrorClassDecidesRetry`|each refuses permanently, no digest. Remove marker on missing command or probe instead and require positive digest|
|AC14 prerequisite|exec_startup.go · remove the mark separately at 633 / 636 / 643 / 652 / 655 / 717|`TestLoadErrorClassDecidesRetry`|argv loop, non-executable, root loop, missing seed and file seed true. Invalid and overlong false. Assert error types, both flags for root and directory digest|
|AC14 prerequisite|exec_startup.go · use EvalSymlinks cause / omit ENOENT / omit ENOTDIR / omit EACCES / omit ELOOP / accept EINVAL / accept ENAMETOOLONG / mark unreadable / mark chain placement / mark literal root policy / mark resolved root policy / mark seed placement|`TestLoadErrorClassDecidesRetry`|Stat loop yes, 300-byte component and NUL no, missing, non-directory parent, inaccessible parent and wrong type yes. L:620,639,712,719,658 no digest|
|AC13|workspace.go · retain profiles / retain sources / promote after abort|`TestReprobeAbortClearsOutOfTimeProfiles`|stub batch error, both fields nil, exclusion present, loaded absent, exact abort line. Add pending=false in M3|

## M3 · Bounded load passes and serialized promotion

**Owns AC7, AC8, AC16** · Run C, B, T, D, G, R · +235 −13 = 248 lines (985 cumulative).

`host/daemon/workspace.go` 128 · `host/daemon/daemon.go` 4 · `host/broker/exec_tools.go` 27 · `host/broker/exec_tools_round2_test.go` 8 · `host/daemon/workspace_retry_test.go` 81.

Add W vars excludedLoadRetryInterval=60*time.Second, excludedLoadRetryMaxPending=24*time.Hour, outOfTimePendingMax=5*time.Minute. Reuse outOfTimeReprobeDelay=3s. Use `d.approveNow() int64` (O:949–960) throughout daemon and cfg.ApprovalClock with time.Now().Unix fallback at configureExec. Freeze clock function itself, advance atomic seconds in tests.

In workspaceExec add reprobeMu sync.Mutex, loadInputs broker.ExecLoadInputs, retryLoads map[string]retryLoad, outOfTimeDeadlineUnix int64 and `retryOne func(broker.ExecProfileExclusion,broker.ExecLoadInputs,map[string]*broker.ExecProfile)(*broker.ExecProfile,string,error)` default broker.RetryExcluded. Define `retryLoad{x broker.ExecProfileExclusion, deadlineUnix int64}`. At W:306–317 copy inputs, seed only digest entries with common now+int64(excludedLoadRetryMaxPending/time.Second) (86400). No recomputation of paths, cap or Only.

At O:1096 call `(*Daemon).startExcludedLoadRetry()` after startOutOfTimeReprobe. Synchronously set startup deadline now+int64(outOfTimePendingMax/time.Second) (300) in the latter before spawning. Nil/off/empty starts nothing. Capture durations before goroutines. On O:1492 signal nonnil aguiStop via existing Once before closing tools, including Close without Shutdown. Never join a stuck read while closing.

Start ticker at excludedLoadRetryInterval, defer Stop, select stop or tick, exit when `(*Daemon).retryExcludedLoads() bool` reports no entries remaining (true means more work). Check stop before work and after blocking operations. Lock reprobeMu once across whole pass including probe. At W:337 take same mutex around existing call. Neither re-enter nor take it under e.mu. Keep W:342 method name, no new context roots. contextRootPins["host/daemon/workspace.go|reprobeOutOfTimeProfiles|Background"] stays 1 (host/store/context_roots_test.go:102,251).

Under e.mu.RLock clone retryLoads and byProject (maps.Clone), release, iterate sorted keys. Skip expired before I/O, otherwise call retryOne unlocked. Re-lock per result and check stop, still present, now >= deadline, already loaded, admission/error, success in that order. Never stage stale work. Use e.mu for every concurrent access to exclusions, staging, deadlines, sources and projects. Log after release.

Expired → delete and log once, retain reason. Failure → synchronize excluded slice and excludedWhy, log only changed reasons. Keep only EnvDependent, dropping all terminal cases once even when reason repeats. Successful admission → append and initialize nil outOfTimeSources under lock, retain retryLoads through probe as deadline authority. Probe at most one batch after pass, including any outstanding startup entries. Never extend a staged deadline.

In `(*Daemon).execProfileRetryPending(project string,nowUnix int64) bool` nil-safe RLock only. If in retryLoads return nowUnix < deadlineUnix directly, even when staged. Else require matching outOfTimeProfiles entry and nowUnix < outOfTimeDeadlineUnix. Ignore historical OutOfTime flags.

For T:170–218 extract `(*ExecToolState).PrepareProfile(p *ExecProfile) (func(commit bool),error)`. Compute entries before returning closure. Take s.mu before e.mu for publication by having PrepareProfile acquire s.mu after I/O and return a mandatory finish function. Reject closed state before returning success. Finish exactly once, publishing only on true, always unlocking s.mu. Prepare one profile at a time outside e.mu. Never take s.mu under e.mu. Keep RegisterProfile wrapper (T:170, host/broker/exec_tools_round2_test.go:432, W:384 replaces direct call). Preserve nil wrapper no-op, use real tool state in promotion tests. Protect resolveOnce snapshot with s.mu.RLock and reject stale sandbox pointer before snapshot and publish (T:442–452,633,761–781), avoiding lost registration during re-check.

W:342–424 keep snapshot, budget clamp 20s/profile into [30s,3m] and cancel watcher. Probe and prepare successful registrations with e.mu released. On stop/cancellation admit nothing. For each result under e.mu check stop and wall clock again immediately before commit. Call finish(false) on any veto after preparation. Expired load retries never commit, startup-only successes may commit after five minutes. Commit tools before byProject and sources, remove promoted exclusions from both views. Keep failed probe or registration reason in both, preserving probe OutOfTime. After commit or a terminal failure, remove that project from staging in the same critical section as deletion from retryLoads, so the five-minute branch cannot revive it. Always clear both staging fields and delete staged retries, including abort, deadline-only and stop returns. On abort keep prior reason. No second probe.

Exact lines with prefix `ailang-worldd: exec profile %q ` and newline, one per transition using `loaded on retry; probing`, `load retry given up`, `load retry failed: %s` (changed transient), `load retry stopped: %s` (terminal, including already loaded), `re-probed ok after startup` (W:399). Use M2 abort line for batch error. Keep startup exclusion output (W:428–432).

In workspace_retry_test.go use `retryFixture(t *testing.T) (*Daemon,string,*lockedLog)` returning missing root to repair. Use loadRig(t,false) with sole proj.json read_roots missing, fake clock and no initial probe candidates (host/daemon/startup_under_load_test.go:51–84, host/broker/exec_probe.go:291–314). Use mustWSDaemon for startup wiring. For manual passes call configureExec on a fixture without starting loops, set per-instance stubs before any goroutine, use real tool state. Never replace a seam on a running worker. For malformed or mismatched stems remove the ep1 mapping as needed (L:254–270). Require fixture prerequisites, never credit a skip. For orchestration tests use testing/synctest.Test and Wait with channels and virtual ticker time. No mutable global function swaps.

|Check|Mutate|Single killer|Required observation|
|---|---|---|---|
|AC7|workspace.go · skip seed / lose forbidden roots / skip stage / skip register / omit source / leave excluded / leave excludedWhy|`TestRetryExcludedLoadsPromotesWithoutRestart`|repair same bytes, single probe, loaded project and file, accepted tool, mapped profileFor works, neither exclusion nor pending, second pass inert. New sibling ignored. Assert captured inputs also reject a repaired root pointing into workspace|
|AC7|exec_tools.go · publish during prepare|`TestExecToolRegisterProfileResolves`|while owning s.mu inspect s.profiles directly before finish(true), then resolve successfully. Never call a locking accessor until finish. Keep original wrapper control|
|AC8|workspace.go · seed empty digest / stage repaired mismatch / retain terminal entry|`TestRetryPassRefusesRepairedWrongStem`|include wrong, unreadable and broken foo.json declaring bar, only broken seeded. Repair, neither foo nor bar loaded, no probe, exclusion with stem reason, queue empty|
|AC8|exec_startup.go · remove shared stem check after repair|`TestRetryPassRefusesRepairedWrongStem`|health still reports foo mismatch, no bar registration. Also rerun TestRetryExcludedSkipsWrongStemAndUnreadable|
|AC16|workspace.go · assign e.profile on promotion|`TestHotAdmittedProfileIsNeverDefault`|one already loaded plus promoted and lone promoted, unbound unmapped profileFor refuses, explicit binding works|
|cleanup|workspace.go · retain retry on probe error / on abort / on register failure / omit reason sync / leave staging after success|`TestRetryPassTerminalProbe`|inject error per profile, batch abort and closed tool state separately, no re-probe, both reason views agree, no pending. Success control clears staging. Verify no handoff gap in pending during a staged probe|
|shutdown|daemon.go · omit Close stop signal|`TestReprobeShutdown`|Close without HTTP shutdown while stub waits for ctx.Done, observe cancellation and join worker, no promotion|
|locking|workspace.go · omit pass mutex / omit one-shot mutex / relock recursively / publish after stop|`TestReprobeShutdown`|block one-shot inside stub, trigger pass, require no concurrent entry, verify locked via TryLock, release then single pass, in a separate arm stop during second probe and return mock success. Bound completion. Deadlock needs no race detector, concurrent health reads during promotion require -race|

## M4 · Wait only for a live recovery opportunity

**Owns AC5, AC11, AC12, AC14, AC15** · Run C, S, B, L, T, D, G, R, H, V, A · +242 −1 = 243 lines (1228 cumulative).

`host/daemon/surface_schedules.go` 30 · `host/daemon/surface_schedules_test.go` 126 · `host/daemon/workspace_retry_test.go` 51 · `host/broker/exec_tools_round2_test.go` 26 · `host/broker/exec_startup_retry_test.go` 10.

In D add `(*Daemon).presetProfile(preset string) string` with D:140–155 name/dir/local path guards, read preset JSON, decode profile as in host/daemon/surface_allowances.go:131–149. Return empty on unknown, invalid project (broker.ExecProjectOk at P:50–54) or error. Compare exactly, never build a path from the project. This matches cmd/ailang-worldd/preset.go:70,451, session_new.go:366–383 and episode.go:588.

Add `(*Daemon).execProfileLeftOut(project string) bool` checking exact project in d.workspace.healthProfiles() exclusions (W:230–244), no lock across pending query. After allowance success at D:556 only, require nonempty project AND excluded AND execProfileRetryPending(project,nowUnix). Then recordScheduleBlock with exec_profile/project and continue, otherwise proceed to existing spawn. No run-now policy change. Only the M1b log. Never increment the breaker for waiting.

In surface_schedules_test.go add `profileTickRig(t *testing.T,d *Daemon) (time.Time,*int)` with demo-preset.json containing profile proj, matching recomputed SHA for spec and allowance (the base fixture lacks profile, host/daemon/surface_episode_launch_test.go:19–43). Use approvalRig over d, 7-day grant, 600s interval due at test clock, breaker limit two, no minted session. Count via d.episodeLauncher. For every counted arm require one start, no failure at +14, failed run and count one at +15 (D:165,486,532), no block. Use explicit times without sleeping.

Run both deadline states at deadline−1 and equality with atomic fake clock and shared channels. Hold retryOne before real read or probeEach before success. Tick in another goroutine and require return before release, then join and inspect staging, tool and health state. Require zero probes on late read and one on late probe. A missing lock can race only under overlap, run R too. Rerun M2 classification rows under B for AC14. Extend T with the held recheck below.

Place AC12 and AC15 tick suites in surface_schedules_test.go, terminal and loop tests in workspace_retry_test.go. Use an interval of virtual time in synctest, with a stub signaling a channel, to check start, first pass, stop and exit. Fail if the loop is still alive at bubble exit. For concurrent worker tests avoid real timers and real network. Restore every duration override only after joining workers.

|Check|Mutate|Single killer|Required observation|
|---|---|---|---|
|AC5|surface_schedules.go · ignore load pending / ignore startup pending / bypass allowance priority|`TestSchedulerTickBlocksOnExcludedExecProfile`|each pending state twice, exact exec_profile/proj since, one line, zero launches, Runs and failures. Missing allowance wins. On promotion next tick launches and clears|
|AC11|surface_schedules.go · block all exclusions / omit left-out condition / fail closed on unknown / compare by substring / treat missing dir as blocked / treat unreadable preset as blocked / treat invalid JSON as blocked / treat missing field as blocked / accept path / use loaded list|`TestSchedulerTickDoesNotBlockOnNonRetryableExclusion`|terminal, pending without exclusion, exec off, absent directory, unreadable or malformed preset, missing profile, path and different project each reach counted arm. For substring arm mark only a longer project excluded and seed exact pending separately. Recompute grants for edited preset fixtures. Include loaded-only project with synthetic pending as a control|
|AC11|surface_schedules.go · skip pre-mint failure / clear breaker|`TestSchedulerTickDoesNotBlockOnNonRetryableExclusion`|first post-grace count one, second interval and grace auto-pause at two|
|AC12|workspace.go · renew deadlines per pass / keep expired / log every pass / load expired|`TestExcludedLoadRetryGivesUpAfterMaxPending`|still broken before 86400, exactly at limit no read, empty retryLoads, exclusion retained, two passes one give-up line. Next tick launches. Shorten the package limit in a separate row and assert the same inclusive boundary|
|AC14|exec_startup.go · digest malformed JSON / overlong read root / suppress loop mark|`TestLoadErrorClassDecidesRetry`|expand M2 fixtures with paired same-site paths, positive loop only and no digest for either permanent input|
|AC14|workspace.go · enqueue zero digest on malformed / overlong input|`TestSchedulerTickDoesNotBlockOnByteDeterminedLoadError`|seed actual malformed and overlong directory exclusions via startup, no pending, counted arm for each|
|AC15|workspace.go · ignore load deadline / use <= / take reprobeMu in lookup / hold e.mu across retryOne / hold e.mu across probeEach|`TestSchedulerTickLaunchesPastDeadlineWithStalledRetry`|both waits before cutoff return without launch, at cutoff tick completes before release and counts. Deadlock fails bounded receive even without -race|
|AC15|workspace.go · stage late read / commit late probe / apply startup deadline to staged load|`TestSchedulerTickLaunchesPastDeadlineWithStalledRetry`|release worker after grace, no late stage or registration, no retry or staging residue, health still excluded. Stage before load cutoff but after startup cutoff as positive pending control|
|AC15|workspace.go · ignore five-minute cutoff / suppress late startup promotion|`TestSchedulerTickLaunchesPastDeadlineWithStalledRetry`|hold startup probe, wait at 299, launch at 300 and count after grace, release and allow startup-only promotion. Set a distinct cap in the shortened-load case so the startup window cannot mask expiry|
|endings|workspace.go · retry changed bytes / gone / already loaded / permanent error / drop transient / relog same reason|`TestRetryPassReasons`|two passes per case, terminal queue empty with one stop line, transient stays with original deadline, changed reason logged once and visible through both views|
|loop|workspace.go · keep ticking after empty / run after stop / omit ticker|`TestExcludedLoadLoop`|synctest virtual first interval triggers one controlled read, completion stops future calls, stop before first tick causes none|
|locking|exec_tools.go · publish old tool snapshot after registration|`TestExecToolRegisterProfileDuringRecheck`|hold changed-node probe like host/broker/exec_tools_round2_test.go:153–178, register new project, release. Stale flight interrupted, both projects retained. Run T|
