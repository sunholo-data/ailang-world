# Reduce the cost of the race job · row 323e · iteration 602
Implement S1 then S2 on `2081b479` plus design `ec5c13c6`. Each must pass alone. Count additions + deletions including tests, hard cap 250 each. Use [the sprint JSON](sprint_w-race-package-cost-cure.json) for verbatim source blocks under each milestone’s `instructions` and runnable `commands`. All source references use base lines. Command IDs and file keys are separate. D = design_docs/planned/w-race-package-cost-cure.md, CI = .github/workflows/ci.yml, charter = design_docs/world-mission.md.
W = scripts/verify_go.sh · J = host/verifygate/race_job_gate_test.go · M = host/verifygate/mission_config_gate_test.go · R = scripts/test_race_leg_bounds.sh · C = host/store/race_scope_control_test.go · P = scripts/race_cost.py · Y = scripts/test_race_cost.py
Keep all ordinary tests. Exclude only the two translated-C packages from race instrumentation. Accept that even a race with one participant there can escape (D:20,45–47). Keep driver and World instrumented. No GOFLAGS, production, schema, law, dependency, shard, charter or workflow edits. Preserve W:312–398 including the nested GOTOOLCHAIN control, CI:300,312,357 and CI:550–557.

## Planner corrections
- D:70 budgets 45 lines for C. The supplied V9g file is 61 (`gofmt` on stdin → identical, 61 lines). Keep it verbatim. The SQLite import is already registered at host/store/store.go:35. Use `go vet -race -tags world_race_control ./host/store` for both build constraints.
- J:109 matches the column-one wrapper **with L**. Indent the scope invocation. M:479–492,522–549 checks substrings and sequence, which allow intervening lines. Add exact-line counting and an explicit adjacency assertion in the repaired branch only. Leave M:412–441 and the four-space Python timeout print and exit W:205–206 intact.
- W:21,179–208,228–242 uses errexit and a Python stdin heredoc. Never send program text or data via child stdin. Under `||` explicitly guard setup, capture and cleanup. In a fresh inner Bash enable strict mode again. `/bin/bash --version` → 3.2.57. A strict array/shift probe printed both flags and `^TestWorldRaceControlLocal$` separately. Use populated indexed arrays, quoted expansions and no GNU timeout. Validate Bash 5 in CI.
- D:30,36 gives no actual post-kill drain implementation. W:191–206 bounds ps at 2s then kills the group. Budget 10s reserve including ps, bounded direct-child reap and finite output snapshots. No new EOF wait. D:98–106 reports a **red** slow run despite maximum 459.929s. The 120s marketing timeout is at scripts/marketingcheck/capture_test.go:25, the inventory assertion at :366. Do not waive it.
- Charter:62–64,89,6664 governs the gate and exit. Historical command quotes at charter:3060,3598,3635,6594 and design_docs/planned/w-daemon-race-package-timeout-headroom{,-sprint-plan}.md:285 and :684 stay historical. `rg -n 'go test .*race' docs README*` → zero. Keep the banner W:405 pinned by M:484.

### Reader and census inventory
Use host/verifygate/ for bare Go filenames. Only J and M move Go pins. Keep the following readers green.
- J:16–51,75–134,138–150 TestRaceLegRunsInItsOwnJob (split, call and diagnostics), TestRaceBoundsAreOrdered (step and shell), TestVerifyGoRefusesUnknownLegs (rc 2). M:553 TestVerifyGoProductCheckSequence. R:19–136 calls W. M:479 pins the R invocation.
- M:93–196,206–298,311–407 TestMissionConfigRealCharter, TestMissionConfigRejectsBadLedger, TestMissionConfigBlockingTimeoutClassified, TestMissionConfigBashSyntax, TestMissionConfigDefaultFlowIntegration, TestActiveWiringHasNoDriverConsumers, TestRetirementCompleteness (walks W, R, C and both Python files), TestRetiredModeIsRefused. Keep all existing dispatch paths before preflight. evidence_manifest_gate_test.go:90–106,169–229 TestEvidenceNamedManifestRejectsUnpinnedTest copies W and rewrites its manifest.
- toolchain_pin_gate_test.go:115–281,1090–1127,1191–1198,1278–1295,1322–1335,1431–1440 TestGoToolchainPinsAgreeAndMatchJobList, TestMiscompileInstrumentStepIsGatedInCI, TestRaceControlFloorStaysBelowRootToolchain, TestP1NeedleSetIsInertUnderRenameAndCatchesReversal. Keep one observed toolchain binding. CI readers also include ail_binary_gate_test.go:699 TestZ3PinDeclaredOnceAndInstalledInBothJobs and dispatch_lever_gate_test.go:274,325,420 TestOnBlockTriggerParserShapes, TestOnBlockControlNeedle, TestEveryWorkflowDeclaresDispatchLever.
- host/pins/manifest_test.go:226 TestCIInstallsMatchManifest and scan_test.go:42–85,151–161,254–294,306–386 TestReleaseLiteralsExplainedByManifest (tracked W, CI and new P, excludes R/Y/C), TestReleaseLiteralScanCatchesInjectedLiterals (CI). host/runbook/runbook_stageb_test.go:351–411 TestNoCIStepOrScriptReachesThePublishEntrypoint scans CI and both shells. scripts/test_world_contract_history.py:15–40 controls() checks CI event wiring.
- `rg 'verify_go|test_race_leg_bounds|ci\.yml|go-race-verify' scripts/{floor,trial}` → only floor/canary.py:95 docstring. CI:112,458,462 names one root test and discovers only floor and trial. Run Y explicitly from R in S2 via W:404 and CI:557.
- C excluded by host/store/context_roots_test.go:154–163,259–285, context_read_test.go:377–397, deadline_guard_test.go:194–199, operatoraction_drift_test.go:220–228, onboarding_transition_drift_test.go:266–273. No Store methods for deadline_guard_test.go:22–43,121–142 or no_wrappers_test.go:9–23. No policy change (host/lawratchet/lawratchet.go:107). Tracked C adds 61 Go test lines plus net J/M deltas (scripts/semantic_share.sh:41–46,201–203).
- Count C even with tags off in TestSubprocessSinkGate (subprocess_sink_gate_test.go:326–369), TestNoParallelWriteForkPackagesOutsideVerifygate (forklocked_write_test.go:622–645,717), TestApprovalTestIsTestOnly (host/approval/approvaltest/signer_test.go:86–142), TestDaemonConstructorCallerInventory (host/daemon/startup_callers_test.go:25–45,136–178). Expect one more Go file, no new sinks, parallel tests, approval imports or startup calls.

## S1 · Scope the exclusion and prove detection
W +55/−2, C +61, J +23/−3, M +6/−1, R +88/−2. **241/250** (+233/−8). Run B D L F X V G U T A N P H K R S and controller gates below. No parser dependency.
- **AC4** Create C from JSON S1 verbatim. Under L require credentials_binding_test.go three times and race_scope_control_test.go only in the second list. Also check tag alone without -race excludes C. Keep SQL preflight n=2 and joins. Local must detect shared++ beside SQLite. Blob must detect a writer against driver binding a 4096-byte slice.
- **AC1** After W:165 add `VERIFY_GO_RACE_SCOPE_TIMEOUT_S=90` and `readonly -a race_gcflags=(-gcflags=modernc.org/sqlite/lib=-race=false -gcflags=modernc.org/libc=-race=false)`. After :171 refuse effective L above `$((70*60 - VERIFY_GO_RACE_SCOPE_TIMEOUT_S - 600 - 10))` with rc 2 and `verify_go.sh: FATAL: leg + scope + 600s + 10s exceeds 4200s`. Append `, scope ${VERIFY_GO_RACE_SCOPE_TIMEOUT_S}s` before closing quote at :230. Keep numeric, lower and default-flow checks.
- **AC2–4** Insert the following before W:240. The inner single quotes keep the end anchor literal until Bash receives the script. Save each status immediately, print the files after return even on 124 and fail on scratch errors.
```bash
check_race_scope() {
  local scope_dir rc=0 f
  scope_dir=$(mktemp -d "${TMPDIR:-/tmp}/race-scope.XXXXXX") || return 1
  run_race_leg "$VERIFY_GO_RACE_SCOPE_TIMEOUT_S" /bin/bash -c '
    set -euo pipefail
    d=$1
    shift
    rc=0
    go list -deps -race modernc.org/sqlite >"$d/list.out" 2>"$d/list.err" || rc=$?
    echo "$rc" >"$d/list.rc"
    [ "$rc" = 0 ] || exit "$rc"
    for dep in modernc.org/sqlite/lib modernc.org/libc; do
      grep -Fx "$dep" "$d/list.out" || { echo "missing dependency: $dep" >&2; exit 1; }
    done
    for test in TestWorldRaceControlLocal TestWorldRaceControlBlob; do
      out="$d/$test.out"
      rc=0
      GORACE="halt_on_error=1 exitcode=66" go test ./host/store -race -count=1 -tags world_race_control -timeout 30s "$@" -run "^${test}$" >"$out" 2>&1 || rc=$?
      echo "$rc" >"$d/$test.rc"
      [ "$rc" != 124 ] || exit 124
      [ "$rc" = 1 ] && [ "$(grep -Fxc "WARNING: DATA RACE" "$out")" = 1 ] &&
        grep -Fq "/host/store.$test" "$out" || { echo "invalid race report: $test" >&2; exit 1; }
      if grep -Eq "^panic:|^--- FAIL:|\[build failed\]|\[no tests to run\]" "$out"; then exit 1; fi
      if [ "$test" = TestWorldRaceControlBlob ]; then
        grep -Fq "modernc.org/sqlite.(*conn).bindBlob" "$out" || exit 1
      fi
    done
  ' scope "$scope_dir" "${race_gcflags[@]}" || rc=$?
  for f in list.out list.err TestWorldRaceControlLocal.out TestWorldRaceControlBlob.out; do
    if [ -f "$scope_dir/$f" ]; then cat "$scope_dir/$f" || { [ "$rc" != 0 ] || rc=1; }; fi
  done
  rm -rf "$scope_dir" || { [ "$rc" != 0 ] || rc=1; }
  if [ "$rc" = 124 ]; then echo "verify_go.sh: FATAL: race scope timed out" >&2; fi
  return "$rc"
}
if [ "${1:-}" = "--race-scope-check" ]; then
  [ "$#" = 1 ] || exit 2
  check_race_scope || exit $?
  exit 0
fi
```
- Replace W:407 with `run_race_leg "$VERIFY_GO_RACE_TIMEOUT_S" go test ./... -count=1 -race -timeout "${VERIFY_GO_RACE_PKG_TIMEOUT_S}s" "${race_gcflags[@]}"` and on the **very next line** bare `check_race_scope`, then original `fi`. Keep both commands unguarded under W:21,403. A failed leg must stop immediately. Warm-cache scope success alone permits the final banner.
- J:51 set raceLegCall to that entire first line as a raw string. Keep J:109–112. Insert JSON J block after :108 for exact declaration, consumer, shift, loop, command, reference and bound pins. At :131 use `if j*60 < ciLeg+s+stepMarginS+10 || stepMarginS < 5*preLegMaxS {` and update error values. Retain all other checks including P+60+A=3460. In M:485 add `"check_race_scope",` after raceLegCall, extend :525 with `|| needle == "check_race_scope"` inside repaired condition and require `strings.Contains(src, "\n"+raceLegCall+"\ncheck_race_scope\nfi\n")` at :487.
- **AC6** R:20 append `, scope 90s` inside expected. Keep R1 default 3500, R2 accept 3460, R3 reject 3459, R4 reject 15m, R5 exit 3, R6 group listing/reap and R7 stalled ps/reap (R:31–135). Replace :136 with JSON R block and S1 footer. Require 3501 rejection, then PATH stub success and refusals for 124, compile rc 1, empty rc 0, double, wrong stack and missing bindBlob. In a copy reducing only S to 3, hang list, Local and Blob in independent subshells. For each demand exact call prefix, readiness, partial line, scope diagnostic, rc 124 within 8s and grandchild gone. Keep separate PID files, cleanup, 12s watchdog and join every PID.

|AC · mutant|Exact edit|One killer|Required failure|
|---|---|---|---|
|1 · third|W · Append -gcflags=fmt=-race=false inside the array|J|unique declaration|
|1 · lib|W · Replace modernc.org/sqlite/lib by all in the array|J|unique declaration|
|1 · libc|W · Replace modernc.org/libc by all in the array|J|unique declaration|
|1 · duplicate|W · Repeat the readonly declaration verbatim|J|exactly one declaration|
|1 · reset|W · Insert race_gcflags=() below declaration|J|three references|
|1 · filter|W · Append -run Foo to full call|J|whole call equality|
|1 · leg|W · Delete final array expansion from full call|J|whole call equality|
|1 · short|W · Change S=90 to 89|J|S pin|
|1 · long|W · Change S=90 to 101|J|S pin and ordering|
|1 · upper|W · Change 70*60 to 70*60+1 in upper check|R1 upper boundary|3501 refused|
|2 · scope|W · Drop array expansion after "$scope_dir"|J|scope footer|
|2 · args|W · Drop "$@" from inner test|J|test command|
|2 · omit|W · Delete bare check_race_scope|M|adjacency|
|2 · early|W · Swap bare check_race_scope with full call|M|adjacency|
|2 · conditional|W · Prefix bare check_race_scope with true && |M|adjacency|
|3 · all|W · Use only -gcflags=all=-race=false in array|Local|no report|
|3 · store|W · Append -gcflags=github.com/sunholo-data/ailang-world/host/store=-race=false inside array|Local|no report|
|3 · driver|W · Append -gcflags=modernc.org/sqlite=-race=false inside array|Blob|no Blob report after Local|
|3 · safeL|C · Change for range 2 to for range 1|Local|no report|
|3 · safeB|C · Change blob[0]++ to _ = blob[0]|Blob|no report|
|3 · renameL|C · Suffix Local function name with Gone|Local|no tests, rc 0|
|3 · renameB|C · Suffix Blob function name with Gone|Blob|no tests, rc 0|
|3 · count|W · Replace report count = 1 with -ge 1|R12 double|two reports refused|
|3 · stack|W · Replace named stack grep with true|R12 wrong|wrong name refused|
|3 · bind|W · Replace bindBlob grep with true|R12 driver|missing driver frame refused|
|4 · dependency|W · Replace modernc.org/libc with modernc.org/absent in dep loop only|membership|missing dependency: modernc.org/absent|
|4 · tag|C · Remove && world_race_control from build line|L|ordinary file set grows|
|6 · unbounded|W · Remove run_race_leg "$VERIFY_GO_RACE_SCOPE_TIMEOUT_S" prefix|R11 list|watchdog instead of 124 and reaped child|
|6 · late|W · Insert if [ "${HANG:-}" = Blob ]; then VERIFY_GO_RACE_SCOPE_TIMEOUT_S=10; fi inside check_race_scope before launch|R12 Blob|8s ceiling, run Blob alone|
|6 · rc124|W · Delete inner [ "$rc" != 124 ] guard|R12 timeout|124 must survive|
|7 · names|Q · In Q append -skip '^TestCredentialsBindingNeedsProjectAndDigest$' only to b invocation|names|missing store name (host/store/credentials_binding_test.go:179)|
|7 · coverage|E · Drop both -gcflags arguments in E arm b only|objdump|translated packages must have zero sites|

## S2 · Report cost while preserving the gate verdict
W +63/−6, P +36, Y +40, R +70/−1, J +2/−2. **220/250** (+211/−9). Run all S1 commands plus Y and repeat controller gates. Implement P/Y before enabling capture.
- **AC5** Use JSON P and Y. Read a fixed binary snapshot with replacement decoding for parsing only. Match complete terminal fields under `github.com/sunholo-data/ailang-world/` (go.mod:1). Print daemon, worldd, broker and verifygate in that order. Print other timed rows above 70%. Use Decimal on raw seconds, independent strict >70% and heavy >750s warnings before display rounding. Keep FAIL timing even after panic.
- Y must compare whole ordered output for full paths and tabs. Require `race-cost host/daemon ok 1050.000s 70.0% of 1500s` plus only row warning, worldd FAIL 1050.001s and broker panic then FAIL 1500.113s with both warnings. Check verifygate cached, absent with near miss, no files, build failed, timed no-run and exactly 750s. Require `::warning::race-cost <pkg> <status> unavailable` for unusable heavy rows, status missing when absent. Check other 1051s warning and ignore other no files.
- **AC6** Replace W:179–208 with JSON wrapper. Initialize empty race_log, shadow locally in cost function. Pass `python3 - "$race_log" "$@" <<'PYTHON'` with path, bound and child argv from indexes 1,2,3 onward. Keep W:234–238 and R5–R7 unchanged. Empty path inherits both streams and retains bounded wait. On capture failure print `::warning::race-cost capture unavailable`, still run the child and warn for all four missing rows.
- Print nproc then launch in a new session. Use getconf _NPROCESSORS_ONLN then unavailable as fallbacks. Send both streams to one regular file, read through a separate binary handle. Wait up to min(0.1s, monotonic remaining), copy to snapshot size in 65536-byte chunks and flush stdout.buffer. Copy once more on exit and after group SIGKILL with ≤2s direct-child reap. Never follow a detached writer. Save rc before parser, warn on parser error even after rc 0, unlink and return original rc.
- Insert cost dispatch before W:240, shift and invoke the same wrapper. At W:407 and J:51,109 replace only `run_race_leg` by `run_race_leg_with_cost`, retain anchors, arguments and adjacency. R:13–16 add detached PID cleanup on EXIT. Replace S1 footer with JSON S2 R block. Use watchdog and files throughout.
- R8 requires streamed line before marker release, split UTF-8 intact, 256 KiB burst ending LAST before summary, rc 3 and forced parser rc 7 preserving 0 and 3. R13 forces mktemp failure and checks original warning, missing rows and rc 3. R10 and R9 require readiness, 124 by 9s for bound 2 and four missing warnings. R10 proves a live detached sleep 600 holding stdout. R9 requires KILLTAIL appended by ps stub after polling stops. Never wait for pipe EOF.

|AC · mutant|Exact edit|One killer|Required failure|
|---|---|---|---|
|1 · cost|W · Change full call back to run_race_leg|J|unique cost call|
|5 · round|P · Change seconds * 10 > bound * 7 to seconds * 10 >= bound * 7|cached|no daemon 70% warning|
|5 · fail|P · Remove "FAIL", from allowed statuses|cached|both FAIL durations|
|5 · cache|P · Replace (cached) duration with 0.000s before storing row|cached|unavailable|
|5 · empty|P · Set rows[pkg[len(prefix):]] = ("ok","0.000s",3) for status ? after assignment|empty|unavailable|
|5 · build|P · Skip lines containing [build failed]|build|FAIL unavailable|
|5 · omit|P · Insert if pkg not in rows: continue before status unpack|absent|missing warning|
|5 · row|P · Change seconds > 750 to seconds >= 750|limits|no gate warning|
|5 · other|P · Drop or high from print condition|limits|other 1051.000s row|
|6 · buffer|W · Replace periodic copy_new() with pass|R8 stream|release before exit|
|6 · burst|W · Delete copy_new() immediately before sys.exit(rc)|R8 stream|LAST before summary|
|6 · green|W · Prefix parser invocation with [ "$rc" = 0 ] && |R8 stream|cost after exit 3|
|6 · status|W · Replace final cost return "$rc" with return 0|R8 stream|rc 3|
|6 · parser|W · Replace parser failure echo with return 7|R8 parser 0|rc 0|
|6 · mask|W · Replace parser failure echo with { echo "::warning::race-cost parser failed"; rc=0; }|R8 parser 3|rc 3|
|6 · drain|W · Delete copy_new() after p.wait(timeout=2)|R9|KILLTAIL|
|6 · pipe|W · Replace cost launch with (race_log=; run_race_leg "$@") 2>&1 \| tee "$race_log" \|\| rc=$? when race_log is nonempty|R10|detached PID and 9s ceiling|
|6 · discard|W · Insert exec >/dev/null after capture warning in mktemp failure block|R13 no capture|race warning preserved|

## Commands and evidence
- Use JSON environment per leg, independent commands side by side. From root export AILANG_BIN and WORLD_PKG_AILANG_BIN as `$HOME/.pinned-ailang/v1.0.0/ailang`, GOCACHE as `$HOME/.cache/ailang-mission-go` before isolating HOME. Require named passes, silent format/vet, no skips. Run K before diagnostic S. Require S rc 0, both matches and both attributed reports. For each table row mutate one throwaway copy (AC7 mutates only the controller command, already edited in the mutant entry), run JSON command, require the specific failure, undo and repeat green. J = TestRaceBoundsAreOrdered, M = TestVerifyGoProductCheckSequence, Local/Blob/membership = real S, names = controller list comparison. Never count unrelated failures, missing tools, cold bounds or grep alone as kills.
- Controller on real base/stage checkouts before PR and each gate (charter:65–85,88) run Z floor/trial, O whole touched packages and broker guard, CI:384–422 instruments, I via CI jobs. Recheck O timeouts ≥1.5× pristine. Keep Git-writing fixtures outside planner (M:175–182, scripts/floor/test_run.py:42–58, scripts/trial/test_trial.py:153–155). Socket results are UNINFORMATIVE UNDER SANDBOX.
- **AC7 controller only** Use the unflagged a control against D:21,98–101 (962.324s >750 on slow class, 655.073s >400 AWS). Run JSON Q list comparisons and E instrumentation checks on darwin/arm64 and linux/amd64. Require identical nonempty package/name multisets, five positive arm-a counts then only lib and libc zero in b (D:20). Record runner class, cores, load, run/job IDs, all terminal package times, failures and skips. Measure pre-leg start through W:406 and suite delta on both heads. Keep added suite time under 60s, parallelize if >15s. Preserve 600 ≥ 5×110 and check measured pre-leg ×5 ≤600 (prior max 108.56s, design_docs/planned/w-daemon-race-package-timeout-headroom.md:780).
- Gate S1 on green race then warm scope within 90s (V9e, D:30,105). If exceeded stop, rederive S and pins within L+S+600+10 ≤4200 without increasing L/J or sacrificing margin. Require green slow-class arm b and AWS reading after S2 (M8, D:106), identical ordinary names and either both daemon/worldd ≤400s AWS or every binary ≤750s on slowest measured runner. Reopen sharding if still above 750s. Keep limits fixed.
## Untouched baseline and open checks
- `git log -2 --format=%H` (shortened) ec5c13c6 over 2081b479. Go 1.26.6 darwin/arm64. B → 1500/1900/3500, D → libc, sqlite/lib and sqlite, L (base expects C absent in all modes) → credentials_binding_test.go only ×3, K → ok 1.539s [no tests to run]. F/V silent rc 0. G 15 PASS 4.218s, U 4 PASS 10.492s, T 5 PASS 1.590s (71/0/7, 67 roots, 519 files), A ok 4.521s (1438 files, 60 starts, zero violations), N 3 PASS, P 5 PASS (76 policy files, 101 exemptions, zero problems), H 214/0/0 and 248416 Go test lines.
- R → R1–5 ok, R6 rc 124 and reaped but ps denied, suite rc 1 at 10.357s, R7 unreached. Isolated Bash 3.2 rehearsal with proposed blocks, timing new arms only via `time ( … )` after R5, omitting R6/7. S1 4.609s, combined 10.213s, all new arms green (initial sequential subset with R1–5 took 15.649s). No full-suite timing, Bash 5, installed C, real scope, mutation campaign or CI certification here.

## Result (iteration 602)

LANDED in #1199, merge `1cc0e5e7`: S1, S2 and a small follow-up commit after the code judge (PASS 91). The follow-up lets a child that has already exited count as exited at the deadline, and adds the arms R14, R12 `green` and R12 `listrc` for three mutants that had survived. Scope control on CI: 4.7 s of its 90 s on an Azure runner (run 51251141143, job 158310574225). The steps before the leg took 63 s of 120 s.

## Controller amendments
Plan judge (Sonnet) PASS 90, no blocking finding. These win over older text.
- E1 (S1, R12). Add one stub that prints a valid single report with the right stack plus a `--- FAIL:` line and rc 1; it must be refused. Its mutant is removing the `^panic:|^--- FAIL:|…` guard.
- E2 (S1). Print only the two matched dependency lines, not all of `list.out`. On a failed list, print `list.err`.
- E3 (S1 and S2). The timed arms R9 to R12 retry once when the stub was not ready before the bound, in the way R6 and R7 already do (base R:100–117). A retry never hides a wrong rc or a missing diagnostic.
- E4 (S2). The new arms R8, R9, R10 and R13 run side by side as independent subshells and are joined by PID. Pre-leg time may not pass 120 s on the slowest runner (600 ≥ 5 × 120). If CI measures more than 110 s, `preLegMaxS` moves to the measured ceiling, at most 120; above 120, arms move to run side by side with R6 and R7.
- E5 (S2). If writing to stdout fails in the copy loop, the wrapper kills the child's process group before it exits. The R8 stub also writes one line to stderr and the arm requires it in the output.
- E6 (known limit, no code). In a package compiled with `-race=false`, `sync/atomic` calls become plain instructions the detector cannot see. libc uses them, so an ordering made only through libc is unknown to the detector. That can cause a false report, never a missed one in our code. None appeared in two full CI race runs and one full local run of the two heavy packages. A report whose only link is libc is read with this in mind.
